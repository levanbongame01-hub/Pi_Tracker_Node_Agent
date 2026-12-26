package identity

import (
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"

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
