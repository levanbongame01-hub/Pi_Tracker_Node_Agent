package identity

import (
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"

	"github.com/levanbongame01-hub/Pi_Tracker_Node_Agent/pi_tracker_node_agent/internal/pqsignature"
	"github.com/levanbongame01-hub/Pi_Tracker_Node_Agent/pi_tracker_node_agent/internal/securestore"
)

func TestInitializeCreatesAndPersistsIdentity(t *testing.T) {
	dataDir := filepath.Join(t.TempDir(), "data")
	keyDir := filepath.Join(t.TempDir(), "keys")

	first, err := Initialize(dataDir, keyDir)
	if err != nil {
		t.Fatal(err)
	}
	message := []byte("identity proof")
	signature := first.Sign(message)
	if !ed25519.Verify(first.PublicKey(), message, signature) {
		t.Fatal("new identity signature did not verify")
	}

	second, err := Initialize(dataDir, keyDir)
	if err != nil {
		t.Fatal(err)
	}
	if first.AgentID() != second.AgentID() {
		t.Fatal("Agent ID changed after restart")
	}
	if !bytes.Equal(first.PublicKey(), second.PublicKey()) {
		t.Fatal("Agent public key changed after restart")
	}
	if !bytes.Equal(first.EncryptionPublicKey(), second.EncryptionPublicKey()) {
		t.Fatal("Agent encryption subkey changed after restart")
	}
	if len(first.EncryptionPublicKey()) != 32 {
		t.Fatal("Agent encryption public key has an invalid length")
	}
	if !ed25519.Verify(second.PublicKey(), message, signature) {
		t.Fatal("persisted identity did not verify prior signature")
	}
}

func TestInitializeDoesNotReplaceIdentityWhenMetadataIsMissing(t *testing.T) {
	dataDir := filepath.Join(t.TempDir(), "data")
	keyDir := filepath.Join(t.TempDir(), "keys")
	if _, err := securestore.Open(dataDir, keyDir, "temporary-agent"); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dataDir, "orphan.enc"), []byte("existing"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := Initialize(dataDir, keyDir); err == nil {
		t.Fatal("Initialize unexpectedly created a new identity over existing data")
	}
}

func TestInitializeRejectsCorruptAgentID(t *testing.T) {
	dataDir := filepath.Join(t.TempDir(), "data")
	keyDir := filepath.Join(t.TempDir(), "keys")
	if err := os.MkdirAll(dataDir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dataDir, agentIDFile), []byte("not-an-agent-id\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := Initialize(dataDir, keyDir); err == nil {
		t.Fatal("Initialize unexpectedly accepted corrupt Agent ID metadata")
	}
}

func TestInitializeDoesNotRegenerateMissingIdentityKey(t *testing.T) {
	dataDir := filepath.Join(t.TempDir(), "data")
	keyDir := filepath.Join(t.TempDir(), "keys")
	if _, err := Initialize(dataDir, keyDir); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(dataDir, identityRecord+".enc")); err != nil {
		t.Fatal(err)
	}
	if _, err := Initialize(dataDir, keyDir); err == nil {
		t.Fatal("Initialize unexpectedly generated a replacement key for an existing Agent ID")
	}
}

func TestPublicKeyFingerprintIsStableAndBoundToPublicKey(t *testing.T) {
	identity, err := Initialize(filepath.Join(t.TempDir(), "data"), filepath.Join(t.TempDir(), "keys"))
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(identity.PublicKey())
	expected := hex.EncodeToString(sum[:])
	if identity.PublicKeyFingerprint() != expected {
		t.Fatal("public-key fingerprint does not match the identity public key")
	}
	if len(identity.PublicKeyFingerprint()) != 64 {
		t.Fatal("public-key fingerprint has an unexpected length")
	}
}

func TestInitializeDoesNotRegenerateMissingEncryptionSubkey(t *testing.T) {
	dataDir := filepath.Join(t.TempDir(), "data")
	keyDir := filepath.Join(t.TempDir(), "keys")
	if _, err := Initialize(dataDir, keyDir); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(dataDir, encryptionRecord+".enc")); err != nil {
		t.Fatal(err)
	}
	if _, err := Initialize(dataDir, keyDir); err == nil {
		t.Fatal("Initialize unexpectedly generated a replacement encryption subkey for an existing Agent ID")
	}
}

func TestEncryptionPublicKeyReturnsACopy(t *testing.T) {
	agent, err := Initialize(filepath.Join(t.TempDir(), "data"), filepath.Join(t.TempDir(), "keys"))
	if err != nil {
		t.Fatal(err)
	}
	first := agent.EncryptionPublicKey()
	first[0] ^= 0xff
	second := agent.EncryptionPublicKey()
	if bytes.Equal(first, second) {
		t.Fatal("mutating the returned encryption public key changed the stored identity state")
	}
}


func TestPostQuantumIdentityPersistsAcrossRestart(t *testing.T) {
	dataDir := filepath.Join(t.TempDir(), "data")
	keyDir := filepath.Join(t.TempDir(), "keys")
	first, err := Initialize(dataDir, keyDir)
	if err != nil {
		t.Fatal(err)
	}
	message := []byte("pi-node-agent:identity-proof:v1\x00post-quantum")
	signature, err := first.SignPostQuantum(message)
	if err != nil {
		t.Fatal(err)
	}
	publicKey := first.PQSignaturePublicKey()
	if len(publicKey) != 1952 {
		t.Fatalf("ML-DSA-65 public key length = %d, want 1952", len(publicKey))
	}
	if err := pqsignature.Verify(publicKey, message, signature); err != nil {
		t.Fatalf("verify ML-DSA-65 signature: %v", err)
	}
	if first.PQSignatureKeyID() == "" {
		t.Fatal("ML-DSA-65 key ID is empty")
	}

	second, err := Initialize(dataDir, keyDir)
	if err != nil {
		t.Fatal(err)
	}
	if first.AgentID() != second.AgentID() {
		t.Fatal("Agent ID changed during post-quantum key persistence")
	}
	if !bytes.Equal(first.PublicKey(), second.PublicKey()) {
		t.Fatal("Ed25519 identity changed during post-quantum migration")
	}
	if !bytes.Equal(publicKey, second.PQSignaturePublicKey()) {
		t.Fatal("ML-DSA-65 public key changed after restart")
	}
	if first.PQSignatureKeyID() != second.PQSignatureKeyID() {
		t.Fatal("ML-DSA-65 key ID changed after restart")
	}
	if err := pqsignature.Verify(second.PQSignaturePublicKey(), message, signature); err != nil {
		t.Fatalf("persisted ML-DSA-65 key did not verify prior signature: %v", err)
	}
}

func TestPQSignaturePublicKeyReturnsACopy(t *testing.T) {
	agent, err := Initialize(filepath.Join(t.TempDir(), "data"), filepath.Join(t.TempDir(), "keys"))
	if err != nil {
		t.Fatal(err)
	}
	first := agent.PQSignaturePublicKey()
	first[0] ^= 0xff
	second := agent.PQSignaturePublicKey()
	if bytes.Equal(first, second) {
		t.Fatal("mutating returned ML-DSA-65 public key changed identity state")
	}
}

func TestExistingAgentMigratesToPostQuantumKeyWithoutChangingIdentity(t *testing.T) {
	dataDir := filepath.Join(t.TempDir(), "data")
	keyDir := filepath.Join(t.TempDir(), "keys")
	before, err := Initialize(dataDir, keyDir)
	if err != nil {
		t.Fatal(err)
	}
	agentID := before.AgentID()
	edPublicKey := before.PublicKey()
	if err := os.Remove(filepath.Join(dataDir, pqSignatureRecord+".enc")); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(dataDir, pqSignatureMarker+".enc")); err != nil {
		t.Fatal(err)
	}

	after, err := Initialize(dataDir, keyDir)
	if err != nil {
		t.Fatalf("migrate existing Agent to ML-DSA-65: %v", err)
	}
	if after.AgentID() != agentID {
		t.Fatal("Agent ID changed during post-quantum migration")
	}
	if !bytes.Equal(after.PublicKey(), edPublicKey) {
		t.Fatal("existing Ed25519 identity changed during post-quantum migration")
	}
	if len(after.PQSignaturePublicKey()) != 1952 {
		t.Fatal("migration did not create an ML-DSA-65 public key")
	}
}

func TestMissingPostQuantumKeyAfterInitializationFailsClosed(t *testing.T) {
	dataDir := filepath.Join(t.TempDir(), "data")
	keyDir := filepath.Join(t.TempDir(), "keys")
	if _, err := Initialize(dataDir, keyDir); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(dataDir, pqSignatureRecord+".enc")); err != nil {
		t.Fatal(err)
	}
	if _, err := Initialize(dataDir, keyDir); err == nil {
		t.Fatal("Initialize regenerated a missing ML-DSA-65 key after migration was committed")
	}
}

func TestCorruptPostQuantumKeyFailsClosed(t *testing.T) {
	dataDir := filepath.Join(t.TempDir(), "data")
	keyDir := filepath.Join(t.TempDir(), "keys")
	agent, err := Initialize(dataDir, keyDir)
	if err != nil {
		t.Fatal(err)
	}
	store, err := securestore.Open(dataDir, keyDir, agent.AgentID())
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Write(pqSignatureRecord, []byte("invalid-seed")); err != nil {
		t.Fatal(err)
	}
	if _, err := Initialize(dataDir, keyDir); err == nil {
		t.Fatal("Initialize accepted an invalid ML-DSA-65 seed")
	}
}
