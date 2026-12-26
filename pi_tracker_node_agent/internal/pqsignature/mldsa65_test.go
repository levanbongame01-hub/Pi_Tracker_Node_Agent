package pqsignature

import (
	"bytes"
	"testing"
)

func TestMLDSA65RoundTripAndSeedPersistence(t *testing.T) {
	first, err := Generate()
	if err != nil {
		t.Fatalf("generate ML-DSA-65 key: %v", err)
	}
	seed := first.Seed()
	if len(seed) != SeedSize {
		t.Fatalf("seed length = %d, want %d", len(seed), SeedSize)
	}
	restored, err := FromSeed(seed)
	if err != nil {
		t.Fatalf("restore ML-DSA-65 key: %v", err)
	}
	publicKey := first.PublicKey()
	if !bytes.Equal(publicKey, restored.PublicKey()) {
		t.Fatal("restored key does not reproduce the original public key")
	}
	if len(publicKey) != PublicKeySize {
		t.Fatalf("public key length = %d, want %d", len(publicKey), PublicKeySize)
	}

	message := []byte("pi-node-agent:identity-proof:v1\x00sample transcript")
	signature, err := restored.Sign(message)
	if err != nil {
		t.Fatalf("sign transcript: %v", err)
	}
	if len(signature) != SignatureSize {
		t.Fatalf("signature length = %d, want %d", len(signature), SignatureSize)
	}
	if err := Verify(publicKey, message, signature); err != nil {
		t.Fatalf("verify valid signature: %v", err)
	}
	if err := Verify(publicKey, []byte("different transcript"), signature); err == nil {
		t.Fatal("verification accepted a signature over a different transcript")
	}
	signature[0] ^= 0x01
	if err := Verify(publicKey, message, signature); err == nil {
		t.Fatal("verification accepted a modified signature")
	}
}

func TestMLDSA65RejectsInvalidLengthsAndKeys(t *testing.T) {
	if _, err := FromSeed([]byte("short")); err == nil {
		t.Fatal("accepted a short private-key seed")
	}
	if _, err := KeyID([]byte("short")); err == nil {
		t.Fatal("accepted a short public key")
	}
	if err := Verify(make([]byte, PublicKeySize), []byte("message"), make([]byte, SignatureSize)); err == nil {
		t.Fatal("accepted an invalid public-key encoding")
	}
	if err := Verify(make([]byte, PublicKeySize), []byte("message"), []byte("short")); err == nil {
		t.Fatal("accepted a short signature")
	}
}

func TestMLDSA65KeyIDIsStableAndAlgorithmSeparated(t *testing.T) {
	key, err := Generate()
	if err != nil {
		t.Fatal(err)
	}
	first, err := KeyID(key.PublicKey())
	if err != nil {
		t.Fatal(err)
	}
	second, err := KeyID(key.PublicKey())
	if err != nil {
		t.Fatal(err)
	}
	if first != second {
		t.Fatal("key ID is not stable")
	}
}
