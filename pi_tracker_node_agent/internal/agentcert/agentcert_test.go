package agentcert

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"testing"
	"time"

	"github.com/levanbongame01-hub/Pi_Tracker_Node_Agent/pi_tracker_node_agent/internal/identity"
	"github.com/levanbongame01-hub/Pi_Tracker_Node_Agent/pi_tracker_node_agent/internal/pqsignature"
)

type StaticIssuerResolver map[string]IssuerPublicKeys

func (r StaticIssuerResolver) ResolveIssuer(issuerID, ed25519KeyID, pqKeyID string, _ time.Time) (IssuerPublicKeys, error) {
	keys, ok := r[issuerID+":"+ed25519KeyID+":"+pqKeyID]
	if !ok {
		return IssuerPublicKeys{}, errors.New("issuer key pair is not in the configured trust set")
	}
	return IssuerPublicKeys{
		Ed25519: append(ed25519.PublicKey(nil), keys.Ed25519...),
		MLDSA65: append([]byte(nil), keys.MLDSA65...),
	}, nil
}

type StaticRevocationChecker struct{ Revoked map[string]bool }

func (r StaticRevocationChecker) CheckIdentityCertificate(serial string, _ time.Time) error {
	if r.Revoked[serial] {
		return errors.New("certificate is revoked")
	}
	return nil
}

type testIssuer struct {
	edPrivate ed25519.PrivateKey
	pqPrivate *pqsignature.PrivateKey
	public    IssuerPublicKeys
}

func testProfile(t *testing.T) (Profile, testIssuer, string) {
	t.Helper()
	agent, err := identity.Initialize(t.TempDir()+"/data", t.TempDir()+"/keys")
	if err != nil {
		t.Fatal(err)
	}
	profile, err := NewProfile(agent, 1)
	if err != nil {
		t.Fatal(err)
	}
	issuerPublic, issuerPrivate, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	issuerPQPrivate, err := pqsignature.Generate()
	if err != nil {
		t.Fatal(err)
	}
	issuerPQKeyID, err := pqsignature.KeyID(issuerPQPrivate.PublicKey())
	if err != nil {
		t.Fatal(err)
	}
	issuerIDBytes := make([]byte, 32)
	if _, err := rand.Read(issuerIDBytes); err != nil {
		t.Fatal(err)
	}
	issuerID := hex.EncodeToString(issuerIDBytes)
	now := time.Now().UTC().Truncate(time.Second)
	profile, err = IssueCertificate(profile, issuerID, issuerPrivate, issuerPQPrivate, now.Add(-time.Minute), now.Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	issuer := testIssuer{
		edPrivate: issuerPrivate,
		pqPrivate: issuerPQPrivate,
		public: IssuerPublicKeys{
			Ed25519: append(ed25519.PublicKey(nil), issuerPublic...),
			MLDSA65: issuerPQPrivate.PublicKey(),
		},
	}
	return profile, issuer, issuerID + ":" + KeyID(issuerPublic) + ":" + issuerPQKeyID
}

func testPolicy(issuer testIssuer, resolverKey string, now time.Time) ValidationPolicy {
	return ValidationPolicy{
		Issuers:     StaticIssuerResolver{resolverKey: issuer.public},
		Revocations: StaticRevocationChecker{Revoked: map[string]bool{}},
		Now:         func() time.Time { return now },
	}
}

func TestProfileCertificateAndSubkeyBindingValidate(t *testing.T) {
	profile, issuer, resolverKey := testProfile(t)
	now := time.Now().UTC()
	verified, err := Validate(profile, testPolicy(issuer, resolverKey, now))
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
	profile, issuer, resolverKey := testProfile(t)
	policy := testPolicy(issuer, resolverKey, time.Now())
	policy.Issuers = nil
	if _, err := Validate(profile, policy); err == nil {
		t.Fatal("profile validated without a trusted issuer resolver")
	}
	policy = testPolicy(issuer, resolverKey, time.Now())
	policy.Revocations = nil
	if _, err := Validate(profile, policy); err == nil {
		t.Fatal("profile validated without fresh revocation state")
	}
}

func TestValidateRejectsUnknownIssuer(t *testing.T) {
	profile, issuer, _ := testProfile(t)
	policy := testPolicy(issuer, "unknown", time.Now())
	if _, err := Validate(profile, policy); err == nil {
		t.Fatal("certificate from an unknown issuer was accepted")
	}
}

func TestValidateRejectsExpiredAndNotYetValidCertificates(t *testing.T) {
	profile, issuer, resolverKey := testProfile(t)
	policy := testPolicy(issuer, resolverKey, time.Now().Add(2*time.Hour))
	if _, err := Validate(profile, policy); err == nil {
		t.Fatal("expired certificate was accepted")
	}
	policy = testPolicy(issuer, resolverKey, time.Now().Add(-2*time.Hour))
	if _, err := Validate(profile, policy); err == nil {
		t.Fatal("not-yet-valid certificate was accepted")
	}
}

func TestValidateRejectsRevokedCertificate(t *testing.T) {
	profile, issuer, resolverKey := testProfile(t)
	policy := testPolicy(issuer, resolverKey, time.Now())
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
	profile, issuer, resolverKey := testProfile(t)
	profile.EncryptionPublicKey = make([]byte, 32)
	profile.EncryptionPublicKey[0] = 7
	profile.EncryptionKeyID = KeyID(profile.EncryptionPublicKey)
	if _, err := Validate(profile, testPolicy(issuer, resolverKey, time.Now())); err == nil {
		t.Fatal("substituted encryption key was accepted")
	}
}

func TestValidateRejectsTamperedIssuerSignature(t *testing.T) {
	profile, issuer, resolverKey := testProfile(t)
	profile.IdentityCertificate[len(profile.IdentityCertificate)-1] ^= 1
	if _, err := Validate(profile, testPolicy(issuer, resolverKey, time.Now())); err == nil {
		t.Fatal("tampered identity certificate signature was accepted")
	}
}

func TestRejectsInvalidEncryptionPublicKey(t *testing.T) {
	if validX25519PublicKey(make([]byte, 31)) {
		t.Fatal("short encryption public key was accepted")
	}
	if validX25519PublicKey(make([]byte, 32)) {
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
	issuerPQPrivate, err := pqsignature.Generate()
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	if _, err := IssueCertificate(profile, profile.AgentID, issuerPrivate, issuerPQPrivate, now.Add(-time.Minute), now.Add(time.Hour)); err == nil {
		t.Fatal("issuer signed a profile without valid Agent proof of the encryption subkey")
	}
}

func TestNewProfileRejectsLowOrderX25519PublicKey(t *testing.T) {
	lowOrder := make([]byte, 32)
	lowOrder[0] = 1
	if validX25519PublicKey(lowOrder) {
		t.Fatal("low-order X25519 public key was accepted")
	}
}


func TestValidateRejectsTamperedPostQuantumIssuerSignature(t *testing.T) {
	profile, issuer, resolverKey := testProfile(t)
	profile.PQIdentityCertificate[len(profile.PQIdentityCertificate)-1] ^= 1
	if _, err := Validate(profile, testPolicy(issuer, resolverKey, time.Now())); err == nil {
		t.Fatal("tampered ML-DSA-65 issuer signature was accepted")
	}
}

func TestValidateRejectsTamperedPostQuantumSubkeyBinding(t *testing.T) {
	profile, issuer, resolverKey := testProfile(t)
	profile.PQSubkeyBinding[len(profile.PQSubkeyBinding)-1] ^= 1
	if _, err := Validate(profile, testPolicy(issuer, resolverKey, time.Now())); err == nil {
		t.Fatal("tampered ML-DSA-65 subkey binding was accepted")
	}
}

func TestValidateRejectsMissingPostQuantumSignatures(t *testing.T) {
	profile, issuer, resolverKey := testProfile(t)
	profile.PQSubkeyBinding = nil
	if _, err := Validate(profile, testPolicy(issuer, resolverKey, time.Now())); err == nil {
		t.Fatal("profile without ML-DSA-65 subkey binding was accepted")
	}
	profile, issuer, resolverKey = testProfile(t)
	profile.PQIdentityCertificate = nil
	if _, err := Validate(profile, testPolicy(issuer, resolverKey, time.Now())); err == nil {
		t.Fatal("profile without ML-DSA-65 issuer certificate was accepted")
	}
}

func TestValidateRejectsClassicalOnlyProfileVersion(t *testing.T) {
	profile, issuer, resolverKey := testProfile(t)
	profile.Version = 1
	if _, err := Validate(profile, testPolicy(issuer, resolverKey, time.Now())); err == nil {
		t.Fatal("classical-only profile version was accepted by the hybrid validator")
	}
}

func TestValidateRejectsIssuerWithoutPostQuantumTrustKey(t *testing.T) {
	profile, issuer, resolverKey := testProfile(t)
	issuer.public.MLDSA65 = nil
	if _, err := Validate(profile, testPolicy(issuer, resolverKey, time.Now())); err == nil {
		t.Fatal("certificate validated without a trusted issuer ML-DSA-65 key")
	}
}

func TestValidateRejectsMismatchedClassicalAndPostQuantumCertificatePayloads(t *testing.T) {
	first, _, _ := testProfile(t)
	second, issuer, resolverKey := testProfile(t)
	second.PQIdentityCertificate = first.PQIdentityCertificate
	if _, err := Validate(second, testPolicy(issuer, resolverKey, time.Now())); err == nil {
		t.Fatal("classical and post-quantum certificate signatures over different payloads were accepted")
	}
}
