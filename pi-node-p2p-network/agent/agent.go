package main

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"runtime"
	"sync"
	"time"
)

const (
	MasterPublicKeyHex = "YOUR_OFFLINE_ROOT_MASTER_PUBLIC_KEY_HEX"
	AdminPiWallet      = "GADMIN_PI_WALLET_ADDRESS_FOR_BEACON_AND_RENEWAL"
	DataDir            = "/data"
	KeyFile            = "/data/node_identity.key"
	PeersCacheFile     = "/data/peers_cache.json"
	ChainFileA         = "/data/chain_A.dat"
	ChainFileB         = "/data/chain_B.dat"
	PacketSize         = 128
)

type PeerNode struct {
	NodeID    string `json:"node_id"`
	PubKey    string `json:"pub_key"`
	Endpoint  string `json:"endpoint"`
	ExpiredAt int64  `json:"expired_at"`
}

type ShardInfo struct {
	ID    string     `json:"id"`
	Type  string     `json:"type"`
	Nodes []PeerNode `json:"nodes"`
}

type NodeMetrics struct {
	NodeID       string  `json:"node_id"`
	Timestamp    int64   `json:"timestamp"`
	LocalBlock   int64   `json:"local_block"`
	NetworkBlock int64   `json:"network_block"`
	BlockLag     int64   `json:"block_lag"`
	Status       string  `json:"status"`
	UptimeSec    int64   `json:"uptime_sec"`
	RAMUsageMB   float64 `json:"ram_usage_mb"`
	OpenPorts    []int   `json:"open_ports"`
	ShardID      string  `json:"shard_id"`
	ShardCount   int     `json:"shard_count"`
}

type AgentState struct {
	mu           sync.RWMutex
	ServerURL    string
	UserID       string
	NodeID       string
	PrivKey      ed25519.PrivateKey
	PubKey       ed25519.PublicKey
	CertPayload  string
	CertSig      string
	CurrentShard ShardInfo
	PrevHash     [32]byte
	RoundCounter int
	StartTime    time.Time
	Metrics      NodeMetrics
	SSEClients   map[chan string]bool
}

var state *AgentState

func main() {
	os.MkdirAll(DataDir, 0755)
	pub, priv := loadOrGenerateKeypair()

	nodeID := os.Getenv("NODE_ID")
	if nodeID == "" {
		nodeID = hex.EncodeToString(pub[:8])
	}

	state = &AgentState{
		ServerURL:  getEnv("SERVER_URL", "https://your-worker.workers.dev"),
		UserID:     getEnv("USER_ID", "default_user"),
		NodeID:     nodeID,
		PrivKey:    priv,
		PubKey:     pub,
		StartTime:  time.Now(),
		SSEClients: make(map[chan string]bool),
	}

	log.Printf("[INIT] Pi Node Agent khởi động | NodeID: %s", state.NodeID)

	go startHTTPServer()
	bootstrapOrRecover()
	go metricsAndStreamLoop()
	go horizonWatchdogLoop()
	p2pConsensusLoop()
}

func loadOrGenerateKeypair() (ed25519.PublicKey, ed25519.PrivateKey) {
	if data, err := os.ReadFile(KeyFile); err == nil && len(data) == ed25519.PrivateKeySize {
		priv := ed25519.PrivateKey(data)
		return priv.Public().(ed25519.PublicKey), priv
	}
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		log.Fatal(err)
	}
	_ = os.WriteFile(KeyFile, priv, 0600)
	return pub, priv
}

func build128BytePacket(localBlock int64) []byte {
	pkt := make([]byte, PacketSize)
	state.mu.RLock()
	copy(pkt[0:32], state.PrevHash[:])
	state.mu.RUnlock()

	binary.BigEndian.PutUint64(pkt[32:40], uint64(time.Now().Unix()))
	copy(pkt[40:56], []byte(fmt.Sprintf("%-16s", state.NodeID))[:16])
	binary.BigEndian.PutUint64(pkt[56:64], uint64(localBlock))

	sig := ed25519.Sign(state.PrivKey, pkt[0:64])
	copy(pkt[64:128], sig)
	return pkt
}

func verify128BytePacket(pkt []byte, senderPubHex string) bool {
	if len(pkt) != PacketSize {
		return false
	}
	pubBytes, err := hex.DecodeString(senderPubHex)
	if err != nil || len(pubBytes) != ed25519.PublicKeySize {
		return false
	}
	return ed25519.Verify(ed25519.PublicKey(pubBytes), pkt[0:64], pkt[64:128])
}

func p2pConsensusLoop() {
	for {
		state.mu.RLock()
		nodes := state.CurrentShard.Nodes
		shardID := state.CurrentShard.ID
		state.mu.RUnlock()

		n := len(nodes)

		if n > 0 && n <= 2 {
			log.Printf("[WARN] Vòng %s chỉ còn %d node sống -> Kích hoạt REJOIN_RELAY", shardID, n)
			rejoinRelayShard()
			time.Sleep(5 * time.Second)
			continue
		}

		if n < 6 {
			fetchLatestShard(shardID)
			time.Sleep(5 * time.Second)
			continue
		}

		if n >= 56 && nodes[55].NodeID == state.NodeID {
			log.Println("[SPLIT] Đạt mốc 56 node! Node 56 kích hoạt lệnh tách vòng (50 + 6)...")
			triggerShardSplit()
		}

		tStep := time.Duration((30.0 / float64(n)) * float64(time.Second))
		timeout := tStep + 2200*time.Millisecond

		myIdx := -1
		for i, peer := range nodes {
			if peer.NodeID == state.NodeID {
				myIdx = i
				break
			}
		}

		if myIdx != -1 {
			nextPeer := nodes[(myIdx+1)%n]
			pkt := build128BytePacket(state.Metrics.LocalBlock)

			if !sendP2PPing(nextPeer.Endpoint, pkt, timeout) {
				log.Printf("[DEAD NODE] Node %s mất phản hồi -> Gạch tên và thu hẹp vòng", nextPeer.NodeID)
				removeDeadPeer(nextPeer.NodeID)
			} else {
				appendAndPruneChain(pkt)
			}
		}

		time.Sleep(tStep)
	}
}

func appendAndPruneChain(pkt []byte) {
	state.mu.Lock()
	defer state.mu.Unlock()

	state.PrevHash = sha256.Sum256(pkt)
	state.RoundCounter++

	f, err := os.OpenFile(ChainFileA, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err == nil {
		_, _ = f.Write(pkt)
		f.Close()
	}

	if state.RoundCounter >= 100 {
		data, err := os.ReadFile(ChainFileA)
		keepBytes := 10 * PacketSize
		if err == nil && len(data) >= keepBytes {
			recent10 := data[len(data)-keepBytes:]
			_ = os.WriteFile(ChainFileB, recent10, 0644)
			_ = os.Rename(ChainFileB, ChainFileA)
			log.Println("[PRUNE] Đã cắt lô chuỗi điểm danh: Giữ lại 10 vòng gần nhất, giải phóng 90 vòng cũ.")
		}
		state.RoundCounter = 10
	}
}

func bootstrapOrRecover() {
	if cacheBytes, err := os.ReadFile(PeersCacheFile); err == nil {
		var cachedShard ShardInfo
		if json.Unmarshal(cacheBytes, &cachedShard) == nil && len(cachedShard.Nodes) > 0 {
			alive := 0
			for _, p := range cachedShard.Nodes {
				if p.NodeID != state.NodeID && checkPeerAlive(p.Endpoint, 2*time.Second) {
					alive++
					break
				}
			}
			if alive > 0 {
				state.mu.Lock()
				state.CurrentShard = cachedShard
				state.mu.Unlock()
				log.Printf("[RECOVER] Đã kết nối lại với hàng xóm cũ trong vòng %s", cachedShard.ID)
				return
			}
		}
	}

	registerWithServer()
}

func metricsAndStreamLoop() {
	ticker := time.NewTicker(1 * time.Second)
	for range ticker.C {
		localBlk := queryLocalPiNodeBlock()
		netBlk := queryHorizonLatestBlock()
		lag := netBlk - localBlk
		if lag < 0 {
			lag = 0
		}

		status := "GREEN"
		if localBlk == 0 {
			status = "RED"
		} else if lag > 5 {
			status = "YELLOW"
		}

		var m runtime.MemStats
		runtime.ReadMemStats(&m)
		ramMB := float64(m.Alloc) / 1024.0 / 1024.0

		openPorts := scanPiPorts()

		state.mu.Lock()
		state.Metrics = NodeMetrics{
			NodeID:       state.NodeID,
			Timestamp:    time.Now().Unix(),
			LocalBlock:   localBlk,
			NetworkBlock: netBlk,
			BlockLag:     lag,
			Status:       status,
			UptimeSec:    int64(time.Since(state.StartTime).Seconds()),
			RAMUsageMB:   ramMB,
			OpenPorts:    openPorts,
			ShardID:      state.CurrentShard.ID,
			ShardCount:   len(state.CurrentShard.Nodes),
		}
		payload, _ := json.Marshal(state.Metrics)
		for clientChan := range state.SSEClients {
			select {
			case clientChan <- string(payload):
			default:
			}
		}
		state.mu.Unlock()
	}
}

func queryLocalPiNodeBlock() int64 {
	client := http.Client{Timeout: 800 * time.Millisecond}
	resp, err := client.Get("http://localhost:31401/")
	if err != nil {
		return 0
	}
	defer resp.Body.Close()
	var data map[string]interface{}
	if json.NewDecoder(resp.Body).Decode(&data) == nil {
		if ledger, ok := data["history_latest_ledger"].(float64); ok {
			return int64(ledger)
		}
	}
	return 0
}

func queryHorizonLatestBlock() int64 {
	client := http.Client{Timeout: 1500 * time.Millisecond}
	resp, err := client.Get("https://api.mainnet.minepi.com/ledgers?order=desc&limit=1")
	if err != nil {
		return 0
	}
	defer resp.Body.Close()
	var data struct {
		Embedded struct {
			Records []struct {
				Sequence int64 `json:"sequence"`
			} `json:"records"`
		} `json:"_embedded"`
	}
	if json.NewDecoder(resp.Body).Decode(&data) == nil && len(data.Embedded.Records) > 0 {
		return data.Embedded.Records[0].Sequence
	}
	return 0
}

func scanPiPorts() []int {
	var open []int
	for port := 31400; port <= 31409; port++ {
		conn, err := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", port), 100*time.Millisecond)
		if err == nil {
			open = append(open, port)
			conn.Close()
		}
	}
	return open
}

func horizonWatchdogLoop() {
	ticker := time.NewTicker(5 * time.Minute)
	for range ticker.C {
		checkPiMemoBeacon()
	}
}

func checkPiMemoBeacon() {
	resp, err := http.Get(fmt.Sprintf("https://api.mainnet.minepi.com/accounts/%s/transactions?order=desc&limit=3", AdminPiWallet))
	if err != nil {
		return
	}
	defer resp.Body.Close()

	var txRes struct {
		Embedded struct {
			Records []struct {
				MemoType string `json:"memo_type"`
				Memo     string `json:"memo"`
			} `json:"records"`
		} `json:"_embedded"`
	}
	if json.NewDecoder(resp.Body).Decode(&txRes) != nil || len(txRes.Embedded.Records) < 3 {
		return
	}

	var chunks [3][]byte
	for i := 0; i < 3; i++ {
		rec := txRes.Embedded.Records[2-i]
		if rec.MemoType != "hash" {
			return
		}
		b, err := base64.StdEncoding.DecodeString(rec.Memo)
		if err != nil || len(b) != 32 {
			return
		}
		chunks[i] = b
	}

	if string(chunks[0][0:2]) != "PI" {
		return
	}
	newDomain := string(bytes.TrimRight(chunks[0][6:32], "\x00 "))
	sig := append(chunks[1], chunks[2]...)

	masterPub, _ := hex.DecodeString(MasterPublicKeyHex)
	if len(masterPub) == ed25519.PublicKeySize && ed25519.Verify(masterPub, chunks[0], sig) {
		state.mu.Lock()
		if state.ServerURL != "https://"+newDomain {
			state.ServerURL = "https://" + newDomain
			log.Printf("[BEACON] Xác minh Master Key thành công! Tự động chuyển sang máy chủ mới: %s", state.ServerURL)
		}
		state.mu.Unlock()
	}
}

func startHTTPServer() {
	http.HandleFunc("/p2p/ping", func(w http.ResponseWriter, r *http.Request) {
		pkt, err := io.ReadAll(r.Body)
		if err != nil || len(pkt) != PacketSize {
			http.Error(w, "Invalid 128B packet", http.StatusBadRequest)
			return
		}
		senderID := string(bytes.TrimSpace(pkt[40:56]))
		senderPub := getPeerPubKey(senderID)
		if senderPub == "" || !verify128BytePacket(pkt, senderPub) {
			http.Error(w, "Ed25519 Verification Failed", http.StatusForbidden)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ACK"))
	})

	http.HandleFunc("/stream", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("Connection", "keep-alive")

		clientChan := make(chan string, 5)
		state.mu.Lock()
		state.SSEClients[clientChan] = true
		state.mu.Unlock()

		defer func() {
			state.mu.Lock()
			delete(state.SSEClients, clientChan)
			state.mu.Unlock()
		}()

		flusher, _ := w.(http.Flusher)
		for {
			select {
			case msg := <-clientChan:
				fmt.Fprintf(w, "data: %s\n\n", msg)
				if flusher != nil {
					flusher.Flush()
				}
			case <-r.Context().Done():
				return
			}
		}
	})

	log.Println("[HTTP] Lắng nghe P2P & SSE Direct Stream tại cổng :31499")
	log.Fatal(http.ListenAndServe(":31499", nil))
}

func registerWithServer() {
	payload, _ := json.Marshal(map[string]string{
		"node_id":  state.NodeID,
		"user_id":  state.UserID,
		"pub_key":  hex.EncodeToString(state.PubKey),
		"endpoint": getEnv("PUBLIC_ENDPOINT", "http://127.0.0.1:31499"),
	})
	resp, err := http.Post(state.ServerURL+"/api/register", "application/json", bytes.NewBuffer(payload))
	if err != nil {
		log.Printf("[ERR] Không kết nối được Server: %v", err)
		return
	}
	defer resp.Body.Close()
	var res struct {
		Certificate struct {
			Payload   string `json:"payload"`
			Signature string `json:"signature"`
		} `json:"certificate"`
		Shard ShardInfo `json:"shard"`
	}
	if json.NewDecoder(resp.Body).Decode(&res) == nil {
		state.mu.Lock()
		state.CertPayload = res.Certificate.Payload
		state.CertSig = res.Certificate.Signature
		state.CurrentShard = res.Shard
		state.mu.Unlock()
		savePeersCache(res.Shard)
	}
}

func triggerShardSplit() {
	payload, _ := json.Marshal(map[string]string{"node_id": state.NodeID})
	resp, err := http.Post(state.ServerURL+"/api/shard/split", "application/json", bytes.NewBuffer(payload))
	if err == nil {
		defer resp.Body.Close()
		var res struct {
			NewRelay ShardInfo `json:"new_relay"`
		}
		if json.NewDecoder(resp.Body).Decode(&res) == nil && res.NewRelay.ID != "" {
			state.mu.Lock()
			state.CurrentShard = res.NewRelay
			state.mu.Unlock()
			savePeersCache(res.NewRelay)
		}
	}
}

func rejoinRelayShard() {
	state.mu.RLock()
	payload, _ := json.Marshal(map[string]string{
		"node_id":      state.NodeID,
		"pub_key":      hex.EncodeToString(state.PubKey),
		"endpoint":     getEnv("PUBLIC_ENDPOINT", "http://127.0.0.1:31499"),
		"cert_payload": state.CertPayload,
		"cert_sig":     state.CertSig,
	})
	state.mu.RUnlock()

	resp, err := http.Post(state.ServerURL+"/api/shard/rejoin", "application/json", bytes.NewBuffer(payload))
	if err == nil {
		defer resp.Body.Close()
		var res struct {
			Shard ShardInfo `json:"shard"`
		}
		if json.NewDecoder(resp.Body).Decode(&res) == nil && res.Shard.ID != "" {
			state.mu.Lock()
			state.CurrentShard = res.Shard
			state.mu.Unlock()
			savePeersCache(res.Shard)
		}
	}
}

func fetchLatestShard(shardID string) {
	if shardID == "" {
		shardID = "relay_shard"
	}
	resp, err := http.Get(state.ServerURL + "/api/shard/" + shardID)
	if err == nil {
		defer resp.Body.Close()
		var s ShardInfo
		if json.NewDecoder(resp.Body).Decode(&s) == nil && len(s.Nodes) > 0 {
			state.mu.Lock()
			state.CurrentShard = s
			state.mu.Unlock()
			savePeersCache(s)
		}
	}
}

func sendP2PPing(endpoint string, pkt []byte, timeout time.Duration) bool {
	client := http.Client{Timeout: timeout}
	resp, err := client.Post(endpoint+"/p2p/ping", "application/octet-stream", bytes.NewBuffer(pkt))
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	return resp.StatusCode == http.StatusOK
}

func checkPeerAlive(endpoint string, timeout time.Duration) bool {
	client := http.Client{Timeout: timeout}
	resp, err := client.Get(endpoint + "/stream")
	if err != nil {
		return false
	}
	resp.Body.Close()
	return true
}

func removeDeadPeer(deadID string) {
	state.mu.Lock()
	defer state.mu.Unlock()
	var filtered []PeerNode
	for _, p := range state.CurrentShard.Nodes {
		if p.NodeID != deadID {
			filtered = append(filtered, p)
		}
	}
	state.CurrentShard.Nodes = filtered
	savePeersCache(state.CurrentShard)
}

func getPeerPubKey(nodeID string) string {
	state.mu.RLock()
	defer state.mu.RUnlock()
	for _, p := range state.CurrentShard.Nodes {
		if p.NodeID == nodeID {
			return p.PubKey
		}
	}
	return ""
}

func savePeersCache(s ShardInfo) {
	b, _ := json.Marshal(s)
	_ = os.WriteFile(PeersCacheFile, b, 0644)
}

func getEnv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
