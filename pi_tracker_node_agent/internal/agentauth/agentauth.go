// Package agentauth implements application-level Agent proof-of-possession.
// It does not validate certificates, grant Ring membership, or open network
// connections. Callers must authenticate peer identities and authorization.
package agentauth

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/levanbongame01-hub/Pi_Tracker_Node_Agent/pi_tracker_node_agent/internal/pqsignature"
)

const ProtocolVersion uint16 = 2

const (
	nonceSize        = 32
	sessionIDSize    = 32
	maxPurposeLength = 64
	maxRingIDLength  = 128
	maxPendingLimit  = 65536
	transcriptDomain = "pi-node-agent:agent-auth:challenge-response:v2\x00"
)

// Signer is implemented by the local Agent identity.
type Signer interface {
	AgentID() string
	PublicKeyFingerprint() string
	PQSignatureKeyID() string
	Sign(message []byte) []byte
	SignPostQuantum(message []byte) ([]byte, error)
}

// ChallengeAuthorizer verifies the challenger's authenticated identity and
// whether the requested purpose/Ring context may be answered. Implementations
// must validate the challenger's certificate/key binding and applicable policy.
type ChallengeAuthorizer interface {
	AuthorizeChallenge(challenge Challenge) error
}

// Challenge binds proof of possession to both Agent identities, both classical
// and post-quantum key pairs, protocol purpose/version, Ring context, and session.
type Challenge struct {
	ProtocolVersion   uint16
	Purpose           string
	ChallengerAgentID string
	ResponderAgentID  string
	ChallengerKeyID   string
	ResponderKeyID    string
	ChallengerPQKeyID string
	ResponderPQKeyID  string
	RingID            string
	RingEpoch         uint64
	Nonce             [nonceSize]byte
	SessionID         [sessionIDSize]byte
}

// Response carries mandatory Ed25519 and ML-DSA-65 signatures over the same challenge transcript.
type Response struct {
	Signature   []byte
	PQSignature []byte
}

type pendingChallenge struct {
	challenge Challenge
	expiresAt time.Time
}

// Manager issues challenges and verifies each response at most once.
type Manager struct {
	localAgentID string
	localKeyID   string
	localPQKeyID string
	ttl          time.Duration
	maxPending   int

	mu      sync.Mutex
	pending map[[nonceSize]byte]pendingChallenge
}

// NewManager creates a bounded replay-protection manager. TTL and capacity are
// explicit policy inputs; callers must not rely on an implicit network policy.
func NewManager(localAgentID, localKeyID, localPQKeyID string, ttl time.Duration, maxPending int) (*Manager, error) {
	if !validHexID(localAgentID) {
		return nil, errors.New("local Agent ID must be 32-byte lowercase hexadecimal")
	}
	if !validHexID(localKeyID) {
		return nil, errors.New("local Ed25519 key ID must be a SHA-256 lowercase hexadecimal fingerprint")
	}
	if !validHexID(localPQKeyID) {
		return nil, errors.New("local ML-DSA-65 key ID must be a SHA-256 lowercase hexadecimal fingerprint")
	}
	if ttl <= 0 {
		return nil, errors.New("challenge TTL must be positive")
	}
	if maxPending < 1 || maxPending > maxPendingLimit {
		return nil, fmt.Errorf("maximum pending challenges must be between 1 and %d", maxPendingLimit)
	}
	return &Manager{
		localAgentID: localAgentID,
		localKeyID:   localKeyID,
		localPQKeyID: localPQKeyID,
		ttl:          ttl,
		maxPending:   maxPending,
		pending:      make(map[[nonceSize]byte]pendingChallenge),
	}, nil
}

// Issue creates a challenge for peerAgentID. The caller must first validate
// the peer's identity certificate and key binding. A new challenge must be
// issued in the opposite direction as well to complete mutual authentication.
func (m *Manager) Issue(peerAgentID, peerKeyID, peerPQKeyID, purpose, ringID string, ringEpoch uint64) (Challenge, error) {
	challenge := Challenge{
		ProtocolVersion:   ProtocolVersion,
		Purpose:           purpose,
		ChallengerAgentID: m.localAgentID,
		ResponderAgentID:  peerAgentID,
		ChallengerKeyID:   m.localKeyID,
		ResponderKeyID:    peerKeyID,
		ChallengerPQKeyID: m.localPQKeyID,
		ResponderPQKeyID:  peerPQKeyID,
		RingID:            ringID,
		RingEpoch:         ringEpoch,
	}
	if err := validateContext(challenge); err != nil {
		return Challenge{}, err
	}
	if challenge.ChallengerAgentID == challenge.ResponderAgentID {
		return Challenge{}, errors.New("an Agent cannot issue a peer-authentication challenge to itself")
	}
	if _, err := rand.Read(challenge.Nonce[:]); err != nil {
		return Challenge{}, fmt.Errorf("generate challenge nonce: %w", err)
	}
	if _, err := rand.Read(challenge.SessionID[:]); err != nil {
		return Challenge{}, fmt.Errorf("generate challenge session ID: %w", err)
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	m.removeExpiredLocked(time.Now())
	if len(m.pending) >= m.maxPending {
		return Challenge{}, errors.New("maximum number of pending challenges reached")
	}
	if _, exists := m.pending[challenge.Nonce]; exists {
		return Challenge{}, errors.New("random challenge nonce collision")
	}
	m.pending[challenge.Nonce] = pendingChallenge{
		challenge: challenge,
		expiresAt: time.Now().Add(m.ttl),
	}
	return challenge, nil
}

// Respond signs a challenge only when the supplied local identity matches the
// responder Agent ID and public-key fingerprint named by that challenge.
func Respond(challenge Challenge, signer Signer, authorizer ChallengeAuthorizer) (Response, error) {
	if signer == nil {
		return Response{}, errors.New("Agent signer is required")
	}
	if err := validateChallenge(challenge); err != nil {
		return Response{}, err
	}
	if authorizer == nil {
		return Response{}, errors.New("challenger identity and authorization verifier is required")
	}
	if err := authorizer.AuthorizeChallenge(challenge); err != nil {
		return Response{}, fmt.Errorf("challenger is not authorized: %w", err)
	}
	if signer.AgentID() != challenge.ResponderAgentID {
		return Response{}, errors.New("challenge names a different responder Agent ID")
	}
	if signer.PublicKeyFingerprint() != challenge.ResponderKeyID {
		return Response{}, errors.New("challenge names a different responder Ed25519 key ID")
	}
	if signer.PQSignatureKeyID() != challenge.ResponderPQKeyID {
		return Response{}, errors.New("challenge names a different responder ML-DSA-65 key ID")
	}
	preimage := transcript(challenge)
	signature := signer.Sign(preimage)
	if len(signature) != ed25519.SignatureSize {
		return Response{}, errors.New("Agent signer returned an invalid Ed25519 signature length")
	}
	pqSignature, err := signer.SignPostQuantum(preimage)
	if err != nil {
		return Response{}, fmt.Errorf("create ML-DSA-65 proof-of-possession signature: %w", err)
	}
	if len(pqSignature) != pqsignature.SignatureSize {
		return Response{}, errors.New("Agent signer returned an invalid ML-DSA-65 signature length")
	}
	return Response{
		Signature:   append([]byte(nil), signature...),
		PQSignature: append([]byte(nil), pqSignature...),
	}, nil
}

// VerifyResponse checks the peer's key fingerprint and signature, then
// atomically consumes the pending nonce. Invalid signatures do not consume it.
func (m *Manager) VerifyResponse(challenge Challenge, response Response, responderPublicKey ed25519.PublicKey, responderPQPublicKey []byte) error {
	if err := validateChallenge(challenge); err != nil {
		return err
	}
	if challenge.ChallengerAgentID != m.localAgentID ||
		challenge.ChallengerKeyID != m.localKeyID ||
		challenge.ChallengerPQKeyID != m.localPQKeyID {
		return errors.New("challenge was not issued by this local hybrid Agent identity")
	}
	if len(responderPublicKey) != ed25519.PublicKeySize {
		return errors.New("responder public key has an invalid Ed25519 length")
	}
	if keyFingerprint(responderPublicKey) != challenge.ResponderKeyID {
		return errors.New("responder Ed25519 public key fingerprint does not match the challenge")
	}
	responderPQKeyID, err := pqsignature.KeyID(responderPQPublicKey)
	if err != nil || responderPQKeyID != challenge.ResponderPQKeyID {
		return errors.New("responder ML-DSA-65 public key ID does not match the challenge")
	}
	if len(response.Signature) != ed25519.SignatureSize {
		return errors.New("response has an invalid Ed25519 signature length")
	}
	if len(response.PQSignature) != pqsignature.SignatureSize {
		return errors.New("response has an invalid ML-DSA-65 signature length")
	}

	// Check that this nonce is actually pending before doing expensive PQ
	// verification. Release the lock during crypto, then recheck before consume.
	m.mu.Lock()
	now := time.Now()
	m.removeExpiredLocked(now)
	pending, exists := m.pending[challenge.Nonce]
	if !exists {
		m.mu.Unlock()
		return errors.New("challenge is unknown, expired, or already used")
	}
	if pending.challenge != challenge {
		m.mu.Unlock()
		return errors.New("challenge context does not match the issued challenge")
	}
	m.mu.Unlock()

	preimage := transcript(challenge)
	if !ed25519.Verify(responderPublicKey, preimage, response.Signature) {
		return errors.New("Agent Ed25519 proof-of-possession signature is invalid")
	}
	if err := pqsignature.Verify(responderPQPublicKey, preimage, response.PQSignature); err != nil {
		return errors.New("Agent ML-DSA-65 proof-of-possession signature is invalid")
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	now = time.Now()
	m.removeExpiredLocked(now)
	pending, exists = m.pending[challenge.Nonce]
	if !exists {
		return errors.New("challenge is unknown, expired, or already used")
	}
	if pending.challenge != challenge {
		return errors.New("challenge context does not match the issued challenge")
	}
	delete(m.pending, challenge.Nonce)
	return nil
}

func (m *Manager) removeExpiredLocked(now time.Time) {
	for nonce, pending := range m.pending {
		if !now.Before(pending.expiresAt) {
			delete(m.pending, nonce)
		}
	}
}

func validateChallenge(challenge Challenge) error {
	if err := validateContext(challenge); err != nil {
		return err
	}
	if challenge.Nonce == ([nonceSize]byte{}) || challenge.SessionID == ([sessionIDSize]byte{}) {
		return errors.New("challenge nonce and session ID must be non-zero")
	}
	return nil
}

func validateContext(challenge Challenge) error {
	if challenge.ProtocolVersion != ProtocolVersion {
		return fmt.Errorf("unsupported Agent authentication protocol version %d", challenge.ProtocolVersion)
	}
	if !validText(challenge.Purpose, maxPurposeLength) {
		return errors.New("challenge purpose is missing or invalid")
	}
	if !validHexID(challenge.ChallengerAgentID) || !validHexID(challenge.ResponderAgentID) {
		return errors.New("challenge Agent IDs must be 32-byte lowercase hexadecimal")
	}
	if !validHexID(challenge.ChallengerKeyID) || !validHexID(challenge.ResponderKeyID) ||
		!validHexID(challenge.ChallengerPQKeyID) || !validHexID(challenge.ResponderPQKeyID) {
		return errors.New("challenge classical and post-quantum key IDs must be SHA-256 lowercase hexadecimal fingerprints")
	}
	if challenge.RingID == "" {
		if challenge.RingEpoch != 0 {
			return errors.New("Ring epoch cannot be set without a Ring ID")
		}
	} else if !validText(challenge.RingID, maxRingIDLength) || challenge.RingEpoch == 0 {
		return errors.New("Ring context requires a valid Ring ID and non-zero Ring epoch")
	}
	return nil
}

func validHexID(value string) bool {
	if len(value) != 64 || strings.ToLower(value) != value {
		return false
	}
	decoded, err := hex.DecodeString(value)
	return err == nil && len(decoded) == 32
}

func validText(value string, max int) bool {
	if len(value) == 0 || len(value) > max || strings.TrimSpace(value) != value {
		return false
	}
	for _, r := range value {
		if r < 0x21 || r > 0x7e {
			return false
		}
	}
	return true
}

// transcript is a deterministic, domain-separated signature preimage. It is
// not a network wire format; message serialization is a separate future task.
func transcript(challenge Challenge) []byte {
	var buffer bytes.Buffer
	buffer.WriteString(transcriptDomain)
	_ = binary.Write(&buffer, binary.BigEndian, challenge.ProtocolVersion)
	writeString(&buffer, challenge.Purpose)
	writeString(&buffer, challenge.ChallengerAgentID)
	writeString(&buffer, challenge.ResponderAgentID)
	writeString(&buffer, challenge.ChallengerKeyID)
	writeString(&buffer, challenge.ResponderKeyID)
	writeString(&buffer, challenge.ChallengerPQKeyID)
	writeString(&buffer, challenge.ResponderPQKeyID)
	writeString(&buffer, challenge.RingID)
	_ = binary.Write(&buffer, binary.BigEndian, challenge.RingEpoch)
	buffer.Write(challenge.SessionID[:])
	buffer.Write(challenge.Nonce[:])
	return buffer.Bytes()
}

func writeString(buffer *bytes.Buffer, value string) {
	_ = binary.Write(buffer, binary.BigEndian, uint32(len(value)))
	buffer.WriteString(value)
}

func keyFingerprint(publicKey ed25519.PublicKey) string {
	sum := sha256.Sum256(publicKey)
	return hex.EncodeToString(sum[:])
}
