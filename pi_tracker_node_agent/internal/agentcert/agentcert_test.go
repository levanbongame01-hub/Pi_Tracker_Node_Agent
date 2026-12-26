package agentcert

import (
	"crypto/ecdh"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"testing"
	"time"

	"github.com/levanbongame01-hub/Pi_Tracker_Node_Agent/pi_tracker_node_agent/internal/identity"
)

type StaticIssuerResolver map[string]ed25519.PublicKey

func (r StaticIssuerResolver) ResolveIssuer(issuerID, keyID string, _ time.Time) (ed25519.PublicKey, error) {
	key, ok := r[issuerID+":"+keyID]
	if !ok {
		return nil, errors.New("issuer key is not in the configured trust set")
	}
	return append(ed25519.PublicKey(nil), key...), nil
}

type StaticRevocationChecker struct{ Revoked map[string]bool }

func (r StaticRevocationChecker) CheckIdentityCertificate(serial string, _ time.Time) error {
	if r.Revoked[serial] {
		return errors.New("certificate is revoked")
	}
	return nil
}

func testProfile(t *testing.T) (Profile, ed25519.PrivateKey, string) {
	t.Helper()
	agent, err := identity.Initialize(t.TempDir()+"/data", t.TempDir()+"/keys")
	if err != nil {
		t.Fatal(err)
	}
	encryptionKey, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	profile, err := NewProfile(agent, encryptionKey.PublicKey().Bytes(), 1)
	if err != nil {
		t.Fatal(err)
	}
	issuerPublic, issuerPrivate, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	issuerIDBytes := make([]byte, 32)
	if _, err := rand.Read(issuerIDBytes); err != nil {
		t.Fatal(err)
	}
	issuerID := hex.EncodeToString(issuerIDBytes)
	now := time.Now().UTC().Truncate(time.Second)
	profile, err = IssueCertificate(profile, issuerID, issuerPrivate, now.Add(-time.Minute), now.Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	return profile, issuerPrivate, issuerID + ":" + KeyID(issuerPublic)
}

func testPolicy(key ed25519.PrivateKey, resolverKey string, now time.Time) ValidationPolicy {
	publicKey := key.Public().(ed25519.PublicKey)
	return ValidationPolicy{
		Issuers:     StaticIssuerResolver{resolverKey: publicKey},
		Revocations: StaticRevocationChecker{Revoked: map[string]bool{}},
		Now:         func() time.Time { return now },
	}
}

func TestProfileCertificateAndSubkeyBindingValidate(t *testing.T) {
	profile, issuerPrivate, resolverKey := testProfile(t)
	now := time.Now().UTC()
	verified, err := Validate(profile, testPolicy(issuerPrivate, resolverKey, now))
	if err != nil {
		t.Fatal(err)
	}
	if verified.AgentID != profile.AgentID || verified.IdentityKeyID != profile.IdentityKeyID ||
		verified.EncryptionKeyID != profile.EncryptionKeyID || verified.ProfileRevision != profile.Revision {
		t.Fatal("verified identity does not match the public profile")
	}
	if verified.CertificateSerial == "" || verified.IssuerID == "" {
		t.Fatal("verified certificate metadata is incomplete")
	}
}

func TestValidateRejectsMissingTrustAndRevocationSources(t *testing.T) {
	profile, issuerPrivate, resolverKey := testProfile(t)
	policy := testPolicy(issuerPrivate, resolverKey, time.Now())
	policy.Issuers = nil
	if _, err := Validate(profile, policy); err == nil {
		t.Fatal("profile validated without a trusted issuer resolver")
	}
	policy = testPolicy(issuerPrivate, resolverKey, time.Now())
	policy.Revocations = nil
	if _, err := Validate(profile, policy); err == nil {
		t.Fatal("profile validated without fresh revocation state")
	}
}

func TestValidateRejectsUnknownIssuer(t *testing.T) {
	profile, issuerPrivate, _ := testProfile(t)
	policy := testPolicy(issuerPrivate, "unknown", time.Now())
	if _, err := Validate(profile, policy); err == nil {
		t.Fatal("certificate from an unknown issuer was accepted")
	}
}

func TestValidateRejectsExpiredAndNotYetValidCertificates(t *testing.T) {
	profile, issuerPrivate, resolverKey := testProfile(t)
	policy := testPolicy(issuerPrivate, resolverKey, time.Now().Add(2*time.Hour))
	if _, err := Validate(profile, policy); err == nil {
		t.Fatal("expired certificate was accepted")
	}
	policy = testPolicy(issuerPrivate, resolverKey, time.Now().Add(-2*time.Hour))
	if _, err := Validate(profile, policy); err == nil {
		t.Fatal("not-yet-valid certificate was accepted")
	}
}

func TestValidateRejectsRevokedCertificate(t *testing.T) {
	profile, issuerPrivate, resolverKey := testProfile(t)
	policy := testPolicy(issuerPrivate, resolverKey, time.Now())
	verified, err := Validate(profile, policy)
	if err != nil {
		t.Fatal(err)
	}
	policy.Revocations = StaticRevocationChecker{Revoked: map[string]bool{verified.CertificateSerial: true}}
	if _, err := Validate(profile, policy); err == nil {
		t.Fatal("revoked identity certificate was accepted")
	}
}

func TestValidateRejectsEncryptionSubkeySubstitution(t *testing.T) {
	profile, issuerPrivate, resolverKey := testProfile(t)
	profile.EncryptionPublicKey = make([]byte, 32)
	profile.EncryptionPublicKey[0] = 7
	profile.EncryptionKeyID = KeyID(profile.EncryptionPublicKey)
	if _, err := Validate(profile, testPolicy(issuerPrivate, resolverKey, time.Now())); err == nil {
		t.Fatal("substituted encryption key was accepted")
	}
}

func TestValidateRejectsTamperedIssuerSignature(t *testing.T) {
	profile, issuerPrivate, resolverKey := testProfile(t)
	profile.IdentityCertificate[len(profile.IdentityCertificate)-1] ^= 1
	if _, err := Validate(profile, testPolicy(issuerPrivate, resolverKey, time.Now())); err == nil {
		t.Fatal("tampered identity certificate signature was accepted")
	}
}

func TestNewProfileRejectsInvalidEncryptionPublicKey(t *testing.T) {
	agent, err := identity.Initialize(t.TempDir()+"/data", t.TempDir()+"/keys")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := NewProfile(agent, make([]byte, 31), 1); err == nil {
		t.Fatal("short encryption public key was accepted")
	}
	if _, err := NewProfile(agent, make([]byte, 32), 1); err == nil {
		t.Fatal("all-zero encryption public key was accepted")
	}
}

func TestKeyIDIsSHA256Fingerprint(t *testing.T) {
	key := make([]byte, ed25519.PublicKeySize)
	if _, err := rand.Read(key); err != nil {
		t.Fatal(err)
	}
	if len(KeyID(key)) != 64 {
		t.Fatal("unexpected key ID length")
	}
}

func TestProfileUsesDeterministicCBORRoundTrip(t *testing.T) {
	profile, _, _ := testProfile(t)
	first, err := MarshalProfile(profile)
	if err != nil {
		t.Fatal(err)
	}
	second, err := MarshalProfile(profile)
	if err != nil {
		t.Fatal(err)
	}
	if string(first) != string(second) {
		t.Fatal("profile CBOR encoding is not deterministic")
	}
	decoded, err := UnmarshalProfile(first)
	if err != nil {
		t.Fatal(err)
	}
	if decoded.AgentID != profile.AgentID || decoded.IdentityKeyID != profile.IdentityKeyID ||
		string(decoded.IdentityCertificate) != string(profile.IdentityCertificate) {
		t.Fatal("profile CBOR round trip changed identity fields")
	}
}

func TestUnmarshalProfileRejectsMalformedAndOversizedData(t *testing.T) {
	if _, err := UnmarshalProfile([]byte{0xff}); err == nil {
		t.Fatal("malformed CBOR was accepted")
	}
	if _, err := UnmarshalProfile(make([]byte, maxProfileBytes+1)); err == nil {
		t.Fatal("oversized profile was accepted")
	}
}

func TestIssueCertificateRejectsMissingAgentSubkeyProof(t *testing.T) {
	profile, _, _ := testProfile(t)
	profile.SubkeyBinding[len(profile.SubkeyBinding)-1] ^= 1
	_, issuerPrivate, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	if _, err := IssueCertificate(profile, profile.AgentID, issuerPrivate, now.Add(-time.Minute), now.Add(time.Hour)); err == nil {
		t.Fatal("issuer signed a profile without valid Agent proof of the encryption subkey")
	}
}

func TestNewProfileRejectsLowOrderX25519PublicKey(t *testing.T) {
	agent, err := identity.Initialize(t.TempDir()+"/data", t.TempDir()+"/keys")
	if err != nil {
		t.Fatal(err)
	}
	lowOrder := make([]byte, 32)
	lowOrder[0] = 1
	if _, err := NewProfile(agent, lowOrder, 1); err == nil {
		t.Fatal("low-order X25519 public key was accepted")
	}
}
