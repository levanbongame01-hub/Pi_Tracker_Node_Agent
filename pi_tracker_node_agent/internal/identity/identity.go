// Package identity creates and persists the local cryptographic identity of an Agent.
package identity

import (
	"crypto/ecdh"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/levanbongame01-hub/Pi_Tracker_Node_Agent/pi_tracker_node_agent/internal/pqsignature"
	"github.com/levanbongame01-hub/Pi_Tracker_Node_Agent/pi_tracker_node_agent/internal/securestore"
)

const (
	agentIDFile       = "agent-id"
	identityRecord    = "identity-ed25519"
	encryptionRecord  = "identity-x25519"
	pqSignatureRecord = "identity-pq-mldsa65"
	pqSignatureMarker = "identity-pq-mldsa65-initialized"
	agentIDBytes      = 32
)

// Identity is the local Agent identity. The private key is never exposed by an accessor.
type Identity struct {
	agentID              string
	publicKey            ed25519.PublicKey
	privateKey           ed25519.PrivateKey
	encryptionPrivateKey *ecdh.PrivateKey
	pqSigningKey         *pqsignature.PrivateKey
}

// Initialize loads the existing identity or creates it on first run.
// The public Agent ID is stored as local metadata; the private key is encrypted
// by SecureStore and remains inside the Agent container.
func Initialize(dataDir, keyDir string) (*Identity, error) {
	agentID, created, err := loadOrCreateAgentID(dataDir)
	if err != nil {
		return nil, fmt.Errorf("load Agent ID: %w", err)
	}

	store, err := securestore.Open(dataDir, keyDir, agentID)
	if err != nil {
		return nil, fmt.Errorf("open secure storage: %w", err)
	}

	privateBytes, err := store.Read(identityRecord)
	if err == nil {
		if len(privateBytes) != ed25519.PrivateKeySize {
			return nil, errors.New("stored Agent identity key has an invalid length")
		}
		privateKey := append(ed25519.PrivateKey(nil), privateBytes...)
		derived := ed25519.NewKeyFromSeed(privateKey[:ed25519.SeedSize])
		if !equalBytes(derived, privateKey) {
			return nil, errors.New("stored Agent identity key is inconsistent")
		}
		encryptionPrivateKey, err := loadEncryptionPrivateKey(store)
		if err != nil {
			return nil, fmt.Errorf("load stored Agent encryption subkey: %w", err)
		}
		pqKey, err := loadOrCreatePQSigningKey(store)
		if err != nil {
			return nil, fmt.Errorf("load Agent post-quantum signing key: %w", err)
		}
		return newIdentity(agentID, privateKey, encryptionPrivateKey, pqKey), nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("read stored Agent identity: %w", err)
	}
	if !created {
		return nil, errors.New("Agent identity key is missing for an existing Agent ID; refusing to generate a replacement key")
	}

	privateKey := make(ed25519.PrivateKey, ed25519.PrivateKeySize)
	if _, err := io.ReadFull(rand.Reader, privateKey[:ed25519.SeedSize]); err != nil {
		return nil, fmt.Errorf("generate Agent identity key: %w", err)
	}
	copy(privateKey, ed25519.NewKeyFromSeed(privateKey[:ed25519.SeedSize]))
	encryptionPrivateKey, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		return nil, fmt.Errorf("generate Agent encryption subkey: %w", err)
	}
	if err := store.Write(identityRecord, privateKey); err != nil {
		return nil, fmt.Errorf("persist Agent identity key: %w", err)
	}
	if err := store.Write(encryptionRecord, encryptionPrivateKey.Bytes()); err != nil {
		return nil, fmt.Errorf("persist Agent encryption subkey: %w", err)
	}
	pqKey, err := createAndPersistPQSigningKey(store)
	if err != nil {
		return nil, fmt.Errorf("create Agent post-quantum signing key: %w", err)
	}
	return newIdentity(agentID, privateKey, encryptionPrivateKey, pqKey), nil
}

// AgentID returns the public logical identifier assigned to this Agent.
func (i *Identity) AgentID() string {
	return i.agentID
}

// PublicKey returns a copy of the Ed25519 identity public key.
func (i *Identity) PublicKey() ed25519.PublicKey {
	return append(ed25519.PublicKey(nil), i.publicKey...)
}

// EncryptionPublicKey returns a copy of the separate X25519 encryption subkey.
func (i *Identity) EncryptionPublicKey() []byte {
	return append([]byte(nil), i.encryptionPrivateKey.PublicKey().Bytes()...)
}

// PQSignaturePublicKey returns a copy of the Agent's ML-DSA-65 public key.
func (i *Identity) PQSignaturePublicKey() []byte {
	return i.pqSigningKey.PublicKey()
}

// PQSignatureKeyID returns the algorithm-separated identifier of the ML-DSA-65 public key.
func (i *Identity) PQSignatureKeyID() string {
	keyID, _ := pqsignature.KeyID(i.pqSigningKey.PublicKey())
	return keyID
}

// SignPostQuantum signs protocol data with the Agent's ML-DSA-65 private key.
func (i *Identity) SignPostQuantum(message []byte) ([]byte, error) {
	return i.pqSigningKey.Sign(message)
}

// PublicKeyFingerprint returns the SHA-256 fingerprint of the public identity key.
func (i *Identity) PublicKeyFingerprint() string {
	sum := sha256.Sum256(i.publicKey)
	return hex.EncodeToString(sum[:])
}

// Sign signs protocol data using this Agent's private identity key.
func (i *Identity) Sign(message []byte) []byte {
	return ed25519.Sign(i.privateKey, message)
}

func newIdentity(agentID string, privateKey ed25519.PrivateKey, encryptionPrivateKey *ecdh.PrivateKey, pqSigningKey *pqsignature.PrivateKey) *Identity {
	publicKey := append(ed25519.PublicKey(nil), privateKey[ed25519.SeedSize:]...)
	return &Identity{
		agentID:              agentID,
		publicKey:            publicKey,
		privateKey:           append(ed25519.PrivateKey(nil), privateKey...),
		encryptionPrivateKey: encryptionPrivateKey,
		pqSigningKey:         pqSigningKey,
	}
}

func loadOrCreatePQSigningKey(store *securestore.Store) (*pqsignature.PrivateKey, error) {
	seed, err := store.Read(pqSignatureRecord)
	if err == nil {
		key, keyErr := pqsignature.FromSeed(seed)
		zeroBytes(seed)
		if keyErr != nil {
			return nil, fmt.Errorf("stored ML-DSA-65 seed is invalid: %w", keyErr)
		}
		if err := ensurePQSignatureMarker(store); err != nil {
			return nil, err
		}
		return key, nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}

	// A missing key is migratable only while the encrypted migration marker is
	// absent. Once the marker exists, loss of the key is fail-closed.
	if _, markerErr := store.Read(pqSignatureMarker); markerErr == nil {
		return nil, errors.New("ML-DSA-65 key is missing for an initialized Agent; refusing to generate a replacement")
	} else if !errors.Is(markerErr, os.ErrNotExist) {
		return nil, fmt.Errorf("read ML-DSA-65 migration marker: %w", markerErr)
	}
	return createAndPersistPQSigningKey(store)
}

func createAndPersistPQSigningKey(store *securestore.Store) (*pqsignature.PrivateKey, error) {
	key, err := pqsignature.Generate()
	if err != nil {
		return nil, err
	}
	seed := key.Seed()
	if err := store.Write(pqSignatureRecord, seed); err != nil {
		zeroBytes(seed)
		return nil, fmt.Errorf("persist ML-DSA-65 seed: %w", err)
	}
	zeroBytes(seed)
	if err := ensurePQSignatureMarker(store); err != nil {
		return nil, err
	}
	return key, nil
}

func ensurePQSignatureMarker(store *securestore.Store) error {
	marker, err := store.Read(pqSignatureMarker)
	if err == nil {
		if string(marker) != "ML-DSA-65-v1" {
			return errors.New("ML-DSA-65 migration marker is invalid")
		}
		return nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return store.Write(pqSignatureMarker, []byte("ML-DSA-65-v1"))
}

func zeroBytes(value []byte) {
	for index := range value {
		value[index] = 0
	}
}

func loadEncryptionPrivateKey(store *securestore.Store) (*ecdh.PrivateKey, error) {
	privateBytes, err := store.Read(encryptionRecord)
	if err != nil {
		return nil, err
	}
	if len(privateBytes) != 32 {
		return nil, errors.New("stored Agent encryption subkey has an invalid length")
	}
	privateKey, err := ecdh.X25519().NewPrivateKey(privateBytes)
	if err != nil {
		return nil, fmt.Errorf("stored Agent encryption subkey is invalid: %w", err)
	}
	return privateKey, nil
}

func loadOrCreateAgentID(dataDir string) (string, bool, error) {
	if strings.TrimSpace(dataDir) == "" {
		return "", false, errors.New("data directory is required")
	}
	abs, err := filepath.Abs(dataDir)
	if err != nil {
		return "", false, err
	}
	if err := os.MkdirAll(abs, 0700); err != nil {
		return "", false, err
	}
	info, err := os.Lstat(abs)
	if err != nil {
		return "", false, err
	}
	if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return "", false, errors.New("Agent data path must be a real directory")
	}
	if err := setPrivateDirectoryMode(abs, 0700); err != nil {
		return "", false, err
	}

	idPath := filepath.Join(abs, agentIDFile)
	info, err = os.Lstat(idPath)
	if err == nil {
		if !info.Mode().IsRegular() || info.Mode()&os.ModeSymlink != 0 || !hasPrivateFilePermissions(info) {
			return "", false, errors.New("Agent ID metadata must be a private regular file")
		}
		raw, readErr := os.ReadFile(idPath)
		if readErr != nil {
			return "", false, readErr
		}
		id := strings.TrimSpace(string(raw))
		if err := validateAgentID(id); err != nil {
			return "", false, err
		}
		return id, false, nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return "", false, err
	}

	entries, err := os.ReadDir(abs)
	if err != nil {
		return "", false, err
	}
	if len(entries) != 0 {
		return "", false, errors.New("Agent data exists but Agent ID metadata is missing; refusing to create a replacement identity")
	}

	randomID := make([]byte, agentIDBytes)
	if _, err := io.ReadFull(rand.Reader, randomID); err != nil {
		return "", false, fmt.Errorf("generate Agent ID: %w", err)
	}
	id := hex.EncodeToString(randomID)
	file, err := os.OpenFile(idPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return "", false, err
	}
	if _, err := file.WriteString(id + "\n"); err != nil {
		file.Close()
		return "", false, err
	}
	if err := file.Sync(); err != nil {
		file.Close()
		return "", false, err
	}
	if err := file.Close(); err != nil {
		return "", false, err
	}
	return id, true, nil
}

func validateAgentID(id string) error {
	if len(id) != agentIDBytes*2 {
		return errors.New("Agent ID metadata has an invalid format")
	}
	decoded, err := hex.DecodeString(id)
	if err != nil || len(decoded) != agentIDBytes || strings.ToLower(id) != id {
		return errors.New("Agent ID metadata has an invalid format")
	}
	return nil
}

func equalBytes(a, b []byte) bool {
	if len(a) != len(b) {
		return false
	}
	var diff byte
	for index := range a {
		diff |= a[index] ^ b[index]
	}
	return diff == 0
}
