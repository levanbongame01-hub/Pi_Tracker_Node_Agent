// Package pqsignature provides the Agent's standardized post-quantum signature primitive.
package pqsignature

import (
	"crypto/mldsa"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
)

const (
	Algorithm      = "ML-DSA-65"
	SeedSize       = mldsa.PrivateKeySize
	PublicKeySize  = mldsa.MLDSA65PublicKeySize
	SignatureSize  = mldsa.MLDSA65SignatureSize
)

var keyIDDomain = []byte("pi-node-agent:key-id:ml-dsa-65:v1\x00")

// PrivateKey holds an ML-DSA-65 private key in memory. Callers must persist
// only Seed(), and must keep that seed inside the Agent's encrypted SecureStore.
type PrivateKey struct {
	key *mldsa.PrivateKey
}

// Generate creates a new ML-DSA-65 key pair using the system cryptographic RNG.
func Generate() (*PrivateKey, error) {
	key, err := mldsa.GenerateKey(mldsa.MLDSA65())
	if err != nil {
		return nil, err
	}
	return &PrivateKey{key: key}, nil
}

// FromSeed reconstructs a key from the 32-byte seed representation defined by RFC 9964.
func FromSeed(seed []byte) (*PrivateKey, error) {
	if len(seed) != SeedSize {
		return nil, errors.New("ML-DSA-65 seed has an invalid length")
	}
	key, err := mldsa.NewPrivateKey(mldsa.MLDSA65(), append([]byte(nil), seed...))
	if err != nil {
		return nil, err
	}
	return &PrivateKey{key: key}, nil
}

// Seed returns a copy of the compact 32-byte private-key seed.
func (k *PrivateKey) Seed() []byte {
	if k == nil || k.key == nil {
		return nil
	}
	return append([]byte(nil), k.key.Bytes()...)
}

// PublicKey returns a copy of the encoded ML-DSA-65 public key.
func (k *PrivateKey) PublicKey() []byte {
	if k == nil || k.key == nil {
		return nil
	}
	return append([]byte(nil), k.key.PublicKey().Bytes()...)
}

// KeyID returns an algorithm-domain-separated SHA-256 identifier for a public key.
func KeyID(publicKey []byte) (string, error) {
	if len(publicKey) != PublicKeySize {
		return "", errors.New("ML-DSA-65 public key has an invalid length")
	}
	if _, err := mldsa.NewPublicKey(mldsa.MLDSA65(), publicKey); err != nil {
		return "", errors.New("ML-DSA-65 public key encoding is invalid")
	}
	hash := sha256.New()
	_, _ = hash.Write(keyIDDomain)
	_, _ = hash.Write(publicKey)
	return hex.EncodeToString(hash.Sum(nil)), nil
}

// Sign signs the exact message using FIPS 204 ML-DSA-65 with the empty context.
// The caller must provide a fully domain-separated protocol transcript.
func (k *PrivateKey) Sign(message []byte) ([]byte, error) {
	if k == nil || k.key == nil {
		return nil, errors.New("ML-DSA-65 private key is required")
	}
	signature, err := k.key.Sign(rand.Reader, message, nil)
	if err != nil {
		return nil, err
	}
	if len(signature) != SignatureSize {
		return nil, errors.New("ML-DSA-65 produced an unexpected signature length")
	}
	return signature, nil
}

// Verify checks an ML-DSA-65 signature over the exact message with empty context.
func Verify(publicKey, message, signature []byte) error {
	if len(publicKey) != PublicKeySize {
		return errors.New("ML-DSA-65 public key has an invalid length")
	}
	if len(signature) != SignatureSize {
		return errors.New("ML-DSA-65 signature has an invalid length")
	}
	key, err := mldsa.NewPublicKey(mldsa.MLDSA65(), publicKey)
	if err != nil {
		return errors.New("ML-DSA-65 public key encoding is invalid")
	}
	return mldsa.Verify(key, message, signature, nil)
}
