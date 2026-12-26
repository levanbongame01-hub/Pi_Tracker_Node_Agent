package securestore

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestWriteReadAcrossRestart(t *testing.T) {
	root := t.TempDir()
	dataDir := filepath.Join(root, "data")
	keyDir := filepath.Join(root, "keys")
	first, err := Open(dataDir, keyDir, "agent-test-1")
	if err != nil {
		t.Fatal(err)
	}
	secret := []byte("sensitive Agent material")
	if err := first.Write("identity", secret); err != nil {
		t.Fatal(err)
	}

	raw, err := os.ReadFile(filepath.Join(dataDir, "identity.enc"))
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(raw, secret) {
		t.Fatal("stored record contains plaintext")
	}

	restarted, err := Open(dataDir, keyDir, "agent-test-1")
	if err != nil {
		t.Fatal(err)
	}
	got, err := restarted.Read("identity")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, secret) {
		t.Fatalf("read data mismatch: got %q", got)
	}
}

func TestAuthenticationBindsAgentAndRecordName(t *testing.T) {
	root := t.TempDir()
	store, err := Open(filepath.Join(root, "data"), filepath.Join(root, "keys"), "agent-one")
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Write("identity", []byte("secret")); err != nil {
		t.Fatal(err)
	}

	otherAgent, err := Open(filepath.Join(root, "data"), filepath.Join(root, "keys"), "agent-two")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := otherAgent.Read("identity"); err == nil {
		t.Fatal("record unexpectedly decrypted under a different Agent ID")
	}
	if _, err := store.Read("../identity"); err == nil {
		t.Fatal("path traversal record name was accepted")
	}
}

func TestTamperingIsRejected(t *testing.T) {
	root := t.TempDir()
	store, err := Open(filepath.Join(root, "data"), filepath.Join(root, "keys"), "agent-test")
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Write("state", []byte("state")); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, "data", "state.enc")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	raw[len(raw)-1] ^= 0x80
	if err := os.WriteFile(path, raw, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Read("state"); err == nil {
		t.Fatal("tampered record was accepted")
	}
}

func TestStorageDirectoriesMustBeSeparate(t *testing.T) {
	root := t.TempDir()
	if _, err := Open(root, filepath.Join(root, "keys"), "agent-test"); err == nil {
		t.Fatal("overlapping storage directories were accepted")
	}
}

func TestMissingWrappingKeyWithEncryptedDataFailsWithoutReplacement(t *testing.T) {
	root := t.TempDir()
	dataDir := filepath.Join(root, "data")
	keyDir := filepath.Join(root, "keys")
	store, err := Open(dataDir, keyDir, "agent-test")
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Write("identity", []byte("private identity material")); err != nil {
		t.Fatal(err)
	}

	keyPath := filepath.Join(keyDir, "wrapping.key")
	if err := os.Remove(keyPath); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(dataDir, keyDir, "agent-test"); err == nil {
		t.Fatal("opening storage without its wrapping key unexpectedly succeeded")
	}
	if _, err := os.Lstat(keyPath); !os.IsNotExist(err) {
		t.Fatalf("replacement wrapping key must not be created; lstat error = %v", err)
	}
}

func TestInterruptedEncryptedWriteAlsoPreventsReplacementKey(t *testing.T) {
	root := t.TempDir()
	dataDir := filepath.Join(root, "data")
	keyDir := filepath.Join(root, "keys")
	if _, err := Open(dataDir, keyDir, "agent-test"); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dataDir, ".record-interrupted.tmp"), []byte("partial"), 0600); err != nil {
		t.Fatal(err)
	}
	keyPath := filepath.Join(keyDir, "wrapping.key")
	if err := os.Remove(keyPath); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(dataDir, keyDir, "agent-test"); err == nil {
		t.Fatal("opening storage with an interrupted encrypted write unexpectedly succeeded")
	}
	if _, err := os.Lstat(keyPath); !os.IsNotExist(err) {
		t.Fatalf("replacement wrapping key must not be created; lstat error = %v", err)
	}
}
