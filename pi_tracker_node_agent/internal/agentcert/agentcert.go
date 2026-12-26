// Package agentcert defines Agent Identity Profiles and issuer-signed Identity Certificates.
package agentcert

import (
	"bytes"
	"crypto"
	"crypto/ecdh"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/fxamacker/cbor/v2"
	"github.com/levanbongame01-hub/Pi_Tracker_Node_Agent/pi_tracker_node_agent/internal/pqsignature"
	"github.com/veraison/go-cose"
)

const (
	ProfileVersion       = 2
	CertificateVersion   = 2
	BindingVersion       = 2
	identityPurpose      = "pi-node-agent:identity-subkey-binding:v2"
	maxProfileBytes      = 32 * 1024
	maxCertificateBytes  = 16 * 1024
	// coseAlgorithmMLDSA65 is registered by RFC 9964 for ML-DSA-65.
	coseAlgorithmMLDSA65 cose.Algorithm = -49
)

var (
	encoder cbor.EncMode
	decoder cbor.DecMode
)

func init() {
	var err error
	encoder, err = (cbor.EncOptions{
		Sort: cbor.SortCoreDeterministic, IndefLength: cbor.IndefLengthForbidden,
	}).EncMode()
	if err != nil {
		panic(err)
	}
	decoder, err = (cbor.DecOptions{
		DupMapKey:        cbor.DupMapKeyEnforcedAPF,
		IndefLength:      cbor.IndefLengthForbidden,
		TagsMd:           cbor.TagsForbidden,
		MaxNestedLevels:  8,
		MaxArrayElements: 32,
		MaxMapPairs:      32,
	}).DecMode()
	if err != nil {
		panic(err)
	}
}

// Profile is public data. It never contains either private key.
type Profile struct {
	Version               uint64 `cbor:"1,keyasint"`
	AgentID               string `cbor:"2,keyasint"`
	IdentityPublicKey     []byte `cbor:"3,keyasint"`
	IdentityKeyID         string `cbor:"4,keyasint"`
	EncryptionPublicKey   []byte `cbor:"5,keyasint"`
	EncryptionKeyID       string `cbor:"6,keyasint"`
	Revision              uint64 `cbor:"7,keyasint"`
	SubkeyBinding         []byte `cbor:"8,keyasint"`
	IdentityCertificate   []byte `cbor:"9,keyasint"`
	PQSignaturePublicKey  []byte `cbor:"10,keyasint"`
	PQSignatureKeyID      string `cbor:"11,keyasint"`
	PQSubkeyBinding       []byte `cbor:"12,keyasint"`
	PQIdentityCertificate []byte `cbor:"13,keyasint"`
}

type certificatePayload struct {
	Version              uint64 `cbor:"1,keyasint"`
	AgentID              string `cbor:"2,keyasint"`
	IdentityPublicKey    []byte `cbor:"3,keyasint"`
	IdentityKeyID        string `cbor:"4,keyasint"`
	EncryptionPublicKey  []byte `cbor:"5,keyasint"`
	EncryptionKeyID      string `cbor:"6,keyasint"`
	ProfileRevision      uint64 `cbor:"7,keyasint"`
	Serial               string `cbor:"8,keyasint"`
	IssuerID             string `cbor:"9,keyasint"`
	IssuerKeyID          string `cbor:"10,keyasint"`
	NotBefore            int64  `cbor:"11,keyasint"`
	NotAfter             int64  `cbor:"12,keyasint"`
	PQSignaturePublicKey []byte `cbor:"13,keyasint"`
	PQSignatureKeyID     string `cbor:"14,keyasint"`
	IssuerPQKeyID        string `cbor:"15,keyasint"`
}

type subkeyBindingPayload struct {
	Version             uint64 `cbor:"1,keyasint"`
	Purpose             string `cbor:"2,keyasint"`
	AgentID             string `cbor:"3,keyasint"`
	IdentityKeyID       string `cbor:"4,keyasint"`
	EncryptionPublicKey []byte `cbor:"5,keyasint"`
	EncryptionKeyID     string `cbor:"6,keyasint"`
	ProfileRevision     uint64 `cbor:"7,keyasint"`
	PQSignatureKeyID    string `cbor:"8,keyasint"`
}

// IdentitySigner is the minimum public interface required from the local identity.
type IdentitySigner interface {
	AgentID() string
	PublicKey() ed25519.PublicKey
	Sign(message []byte) []byte
	EncryptionPublicKey() []byte
	PQSignaturePublicKey() []byte
	PQSignatureKeyID() string
	SignPostQuantum(message []byte) ([]byte, error)
}

type IssuerPublicKeys struct {
	Ed25519 ed25519.PublicKey
	MLDSA65 []byte
}

// IssuerResolver MUST return both keys only after validating the issuer's
// Master authorization, delegation scope, validity, and key bindings.
type IssuerResolver interface {
	ResolveIssuer(issuerID, ed25519KeyID, pqKeyID string, at time.Time) (IssuerPublicKeys, error)
}

// RevocationChecker MUST validate the authenticity and freshness of its
// revocation checkpoint/delta before returning nil. Unknown/stale state fails closed.
type RevocationChecker interface {
	CheckIdentityCertificate(serial string, at time.Time) error
}

type ValidationPolicy struct {
	Issuers     IssuerResolver
	Revocations RevocationChecker
	Now         func() time.Time
}

type VerifiedIdentity struct {
	AgentID              string
	IdentityPublicKey    ed25519.PublicKey
	EncryptionPublicKey  []byte
	IdentityKeyID        string
	EncryptionKeyID      string
	PQSignaturePublicKey []byte
	PQSignatureKeyID     string
	ProfileRevision      uint64
	CertificateSerial    string
	IssuerID             string
	NotAfter             time.Time
}

// NewProfile creates a public profile with matching Ed25519 and ML-DSA-65
// self-signatures binding the Agent's encryption and post-quantum signing keys.
func NewProfile(id IdentitySigner, revision uint64) (Profile, error) {
	if id == nil {
		return Profile{}, errors.New("Agent identity signer is required")
	}
	if revision == 0 {
		return Profile{}, errors.New("profile revision must be non-zero")
	}
	pub := id.PublicKey()
	encryptionPublicKey := id.EncryptionPublicKey()
	pqPublicKey := id.PQSignaturePublicKey()
	pqKeyID := id.PQSignatureKeyID()
	if len(pub) != ed25519.PublicKeySize {
		return Profile{}, errors.New("Agent identity public key has invalid length")
	}
	if !validID(id.AgentID()) {
		return Profile{}, errors.New("Agent ID has invalid format")
	}
	if !validX25519PublicKey(encryptionPublicKey) {
		return Profile{}, errors.New("X25519 encryption public key must be 32 non-zero bytes")
	}
	if len(pqPublicKey) != pqsignature.PublicKeySize {
		return Profile{}, errors.New("Agent ML-DSA-65 public key has invalid length")
	}
	calculatedPQKeyID, err := pqsignature.KeyID(pqPublicKey)
	if err != nil || calculatedPQKeyID != pqKeyID {
		return Profile{}, errors.New("Agent ML-DSA-65 public key or key ID is invalid")
	}
	profile := Profile{
		Version:              ProfileVersion, AgentID: id.AgentID(),
		IdentityPublicKey:    append([]byte(nil), pub...),
		IdentityKeyID:        KeyID(pub),
		EncryptionPublicKey:  append([]byte(nil), encryptionPublicKey...),
		EncryptionKeyID:      KeyID(encryptionPublicKey),
		PQSignaturePublicKey: append([]byte(nil), pqPublicKey...),
		PQSignatureKeyID:     pqKeyID,
		Revision:             revision,
	}
	payload := subkeyBindingPayload{
		Version: BindingVersion, Purpose: identityPurpose, AgentID: profile.AgentID,
		IdentityKeyID:       profile.IdentityKeyID,
		EncryptionPublicKey: profile.EncryptionPublicKey,
		EncryptionKeyID:     profile.EncryptionKeyID,
		ProfileRevision:     profile.Revision,
		PQSignatureKeyID:    profile.PQSignatureKeyID,
	}
	raw, err := encoder.Marshal(payload)
	if err != nil {
		return Profile{}, fmt.Errorf("encode subkey binding: %w", err)
	}
	signer := localIdentitySigner{id: id}
	profile.SubkeyBinding, err = signCOSE(raw, signer, profile.IdentityKeyID)
	if err != nil {
		return Profile{}, fmt.Errorf("sign classical encryption subkey binding: %w", err)
	}
	pqSigner := localPQIdentitySigner{id: id}
	profile.PQSubkeyBinding, err = signMLDSACOSE(raw, pqSigner, profile.PQSignatureKeyID)
	if err != nil {
		return Profile{}, fmt.Errorf("sign post-quantum encryption subkey binding: %w", err)
	}
	return profile, nil
}

// IssueCertificate creates an issuer-signed certificate. The issuer private key
// is supplied by the caller (normally an offline Master or isolated Issuer service)
// and is never persisted or transmitted by this package.
func IssueCertificate(profile Profile, issuerID string, issuerPrivateKey ed25519.PrivateKey, issuerPQPrivateKey *pqsignature.PrivateKey, notBefore, notAfter time.Time) (Profile, error) {
	if err := validateProfileBase(profile); err != nil {
		return Profile{}, err
	}
	if err := verifySubkeyBinding(profile); err != nil {
		return Profile{}, fmt.Errorf("Agent has not proven control of its encryption subkey: %w", err)
	}
	if !validID(issuerID) {
		return Profile{}, errors.New("issuer ID must be 32-byte lowercase hexadecimal")
	}
	if len(issuerPrivateKey) != ed25519.PrivateKeySize {
		return Profile{}, errors.New("issuer Ed25519 private key has invalid length")
	}
	if issuerPQPrivateKey == nil || len(issuerPQPrivateKey.PublicKey()) != pqsignature.PublicKeySize {
		return Profile{}, errors.New("issuer ML-DSA-65 private key is required")
	}
	notBeforeUnix := notBefore.UTC().Unix()
	notAfterUnix := notAfter.UTC().Unix()
	if notBeforeUnix <= 0 || notAfterUnix <= notBeforeUnix {
		return Profile{}, errors.New("certificate validity must span at least one positive Unix second")
	}
	issuerPublicKey := issuerPrivateKey.Public().(ed25519.PublicKey)
	issuerKeyID := KeyID(issuerPublicKey)
	issuerPQKeyID, err := pqsignature.KeyID(issuerPQPrivateKey.PublicKey())
	if err != nil {
		return Profile{}, fmt.Errorf("derive issuer ML-DSA-65 key ID: %w", err)
	}
	serialBytes := make([]byte, 16)
	if _, err := io.ReadFull(rand.Reader, serialBytes); err != nil {
		return Profile{}, fmt.Errorf("generate certificate serial: %w", err)
	}
	payload := certificatePayload{
		Version:              CertificateVersion, AgentID: profile.AgentID,
		IdentityPublicKey:    append([]byte(nil), profile.IdentityPublicKey...),
		IdentityKeyID:        profile.IdentityKeyID,
		EncryptionPublicKey:  append([]byte(nil), profile.EncryptionPublicKey...),
		EncryptionKeyID:      profile.EncryptionKeyID,
		ProfileRevision:      profile.Revision,
		Serial:               hex.EncodeToString(serialBytes), IssuerID: issuerID, IssuerKeyID: issuerKeyID,
		NotBefore:            notBeforeUnix, NotAfter: notAfterUnix,
		PQSignaturePublicKey: append([]byte(nil), profile.PQSignaturePublicKey...),
		PQSignatureKeyID:     profile.PQSignatureKeyID, IssuerPQKeyID: issuerPQKeyID,
	}
	raw, err := encoder.Marshal(payload)
	if err != nil {
		return Profile{}, fmt.Errorf("encode identity certificate: %w", err)
	}
	signer, err := cose.NewSigner(cose.AlgorithmEdDSA, issuerPrivateKey)
	if err != nil {
		return Profile{}, fmt.Errorf("create issuer COSE signer: %w", err)
	}
	profile.IdentityCertificate, err = cose.Sign1(rand.Reader, signer, cose.Headers{
		Protected: cose.ProtectedHeader{
			cose.HeaderLabelAlgorithm: cose.AlgorithmEdDSA,
			cose.HeaderLabelKeyID:     []byte(issuerKeyID),
		},
	}, raw, nil)
	if err != nil {
		return Profile{}, fmt.Errorf("sign classical identity certificate: %w", err)
	}
	profile.PQIdentityCertificate, err = signMLDSACOSE(raw, issuerPQSigner{key: issuerPQPrivateKey}, issuerPQKeyID)
	if err != nil {
		return Profile{}, fmt.Errorf("sign post-quantum identity certificate: %w", err)
	}
	return profile, nil
}

// Validate verifies profile consistency, the Agent's subkey-binding signature,
// the issuer's COSE certificate signature, validity, and revocation freshness.
// Both issuer and revocation resolvers are mandatory; there is no raw-key trust fallback.
func Validate(profile Profile, policy ValidationPolicy) (VerifiedIdentity, error) {
	if err := validateProfileShape(profile); err != nil {
		return VerifiedIdentity{}, err
	}
	if policy.Issuers == nil {
		return VerifiedIdentity{}, errors.New("trusted issuer resolver is required")
	}
	if policy.Revocations == nil {
		return VerifiedIdentity{}, errors.New("fresh revocation checker is required")
	}
	now := time.Now()
	if policy.Now != nil {
		now = policy.Now()
	}
	now = now.UTC()

	if err := verifySubkeyBinding(profile); err != nil {
		return VerifiedIdentity{}, fmt.Errorf("invalid Agent encryption-subkey binding: %w", err)
	}

	certPayloadBytes, err := decodeCanonical(profile.IdentityCertificate, maxCertificateBytes)
	if err != nil {
		return VerifiedIdentity{}, fmt.Errorf("decode classical identity certificate: %w", err)
	}
	pqCertPayloadBytes, err := decodeCanonical(profile.PQIdentityCertificate, maxCertificateBytes)
	if err != nil {
		return VerifiedIdentity{}, fmt.Errorf("decode post-quantum identity certificate: %w", err)
	}
	if !bytes.Equal(certPayloadBytes, pqCertPayloadBytes) {
		return VerifiedIdentity{}, errors.New("classical and post-quantum certificates do not sign the same payload")
	}
	var cert certificatePayload
	if err := decoder.Unmarshal(certPayloadBytes, &cert); err != nil {
		return VerifiedIdentity{}, fmt.Errorf("decode identity certificate payload: %w", err)
	}
	canonicalCertificate, err := encoder.Marshal(cert)
	if err != nil || !bytes.Equal(canonicalCertificate, certPayloadBytes) {
		return VerifiedIdentity{}, errors.New("identity certificate payload is not in deterministic CBOR form")
	}
	if cert.Version != CertificateVersion || cert.AgentID != profile.AgentID ||
		!bytes.Equal(cert.IdentityPublicKey, profile.IdentityPublicKey) ||
		cert.IdentityKeyID != profile.IdentityKeyID ||
		!bytes.Equal(cert.EncryptionPublicKey, profile.EncryptionPublicKey) ||
		cert.EncryptionKeyID != profile.EncryptionKeyID ||
		!bytes.Equal(cert.PQSignaturePublicKey, profile.PQSignaturePublicKey) ||
		cert.PQSignatureKeyID != profile.PQSignatureKeyID ||
		cert.ProfileRevision != profile.Revision ||
		!validID(cert.IssuerID) || !validID(cert.IssuerKeyID) || !validID(cert.IssuerPQKeyID) || !validSerial(cert.Serial) ||
		cert.NotBefore <= 0 || cert.NotAfter <= cert.NotBefore {
		return VerifiedIdentity{}, errors.New("identity certificate claims do not match the profile or are malformed")
	}
	if now.Unix() < cert.NotBefore {
		return VerifiedIdentity{}, errors.New("identity certificate is not yet valid")
	}
	if now.Unix() >= cert.NotAfter {
		return VerifiedIdentity{}, errors.New("identity certificate has expired")
	}
	issuerKeys, err := policy.Issuers.ResolveIssuer(cert.IssuerID, cert.IssuerKeyID, cert.IssuerPQKeyID, now)
	if err != nil {
		return VerifiedIdentity{}, fmt.Errorf("identity certificate issuer is not trusted: %w", err)
	}
	if len(issuerKeys.Ed25519) != ed25519.PublicKeySize || KeyID(issuerKeys.Ed25519) != cert.IssuerKeyID {
		return VerifiedIdentity{}, errors.New("trusted issuer Ed25519 key does not match certificate key ID")
	}
	resolvedPQKeyID, pqKeyErr := pqsignature.KeyID(issuerKeys.MLDSA65)
	if pqKeyErr != nil || resolvedPQKeyID != cert.IssuerPQKeyID {
		return VerifiedIdentity{}, errors.New("trusted issuer ML-DSA-65 key does not match certificate key ID")
	}
	if err := verifyCOSE(profile.IdentityCertificate, issuerKeys.Ed25519, cert.IssuerKeyID); err != nil {
		return VerifiedIdentity{}, fmt.Errorf("invalid Ed25519 issuer signature on identity certificate: %w", err)
	}
	if err := verifyMLDSACOSE(profile.PQIdentityCertificate, issuerKeys.MLDSA65, cert.IssuerPQKeyID); err != nil {
		return VerifiedIdentity{}, fmt.Errorf("invalid ML-DSA-65 issuer signature on identity certificate: %w", err)
	}
	if err := policy.Revocations.CheckIdentityCertificate(cert.Serial, now); err != nil {
		return VerifiedIdentity{}, fmt.Errorf("identity certificate revocation status is not acceptable: %w", err)
	}
	return VerifiedIdentity{
		AgentID:             cert.AgentID,
		IdentityPublicKey:   append(ed25519.PublicKey(nil), cert.IdentityPublicKey...),
		EncryptionPublicKey: append([]byte(nil), cert.EncryptionPublicKey...),
		PQSignaturePublicKey: append([]byte(nil), cert.PQSignaturePublicKey...),
		IdentityKeyID: cert.IdentityKeyID, EncryptionKeyID: cert.EncryptionKeyID,
		PQSignatureKeyID: cert.PQSignatureKeyID,
		ProfileRevision: cert.ProfileRevision, CertificateSerial: cert.Serial,
		IssuerID: cert.IssuerID, NotAfter: time.Unix(cert.NotAfter, 0).UTC(),
	}, nil
}

// MarshalProfile encodes a complete public Agent profile using deterministic CBOR.
func MarshalProfile(profile Profile) ([]byte, error) {
	if err := validateProfileShape(profile); err != nil {
		return nil, err
	}
	encoded, err := encoder.Marshal(profile)
	if err != nil {
		return nil, fmt.Errorf("encode Agent profile: %w", err)
	}
	if len(encoded) > maxProfileBytes {
		return nil, errors.New("Agent profile exceeds the maximum encoded size")
	}
	return encoded, nil
}

// UnmarshalProfile rejects oversized, malformed, non-deterministic, or unknown-field
// profile encodings before returning a profile for cryptographic verification.
func UnmarshalProfile(encoded []byte) (Profile, error) {
	if len(encoded) == 0 || len(encoded) > maxProfileBytes {
		return Profile{}, errors.New("encoded Agent profile size is invalid")
	}
	var profile Profile
	if err := decoder.Unmarshal(encoded, &profile); err != nil {
		return Profile{}, fmt.Errorf("decode Agent profile: %w", err)
	}
	canonical, err := encoder.Marshal(profile)
	if err != nil || !bytes.Equal(canonical, encoded) {
		return Profile{}, errors.New("Agent profile is not in the required deterministic CBOR form")
	}
	if err := validateProfileShape(profile); err != nil {
		return Profile{}, err
	}
	return profile, nil
}

// KeyID is the lowercase hexadecimal SHA-256 fingerprint of a public key.
func KeyID(publicKey []byte) string {
	sum := sha256.Sum256(publicKey)
	return hex.EncodeToString(sum[:])
}

type localIdentitySigner struct{ id IdentitySigner }

func (s localIdentitySigner) Algorithm() cose.Algorithm { return cose.AlgorithmEdDSA }
func (s localIdentitySigner) Sign(_ io.Reader, content []byte) ([]byte, error) {
	signature := s.id.Sign(content)
	if len(signature) != ed25519.SignatureSize {
		return nil, errors.New("identity signer returned invalid Ed25519 signature")
	}
	return signature, nil
}

type localPQIdentitySigner struct{ id IdentitySigner }

func (s localPQIdentitySigner) Algorithm() cose.Algorithm { return coseAlgorithmMLDSA65 }
func (s localPQIdentitySigner) Sign(_ io.Reader, content []byte) ([]byte, error) {
	return s.id.SignPostQuantum(content)
}

type issuerPQSigner struct{ key *pqsignature.PrivateKey }

func (s issuerPQSigner) Algorithm() cose.Algorithm { return coseAlgorithmMLDSA65 }
func (s issuerPQSigner) Sign(_ io.Reader, content []byte) ([]byte, error) {
	return s.key.Sign(content)
}

type localMLDSA65Verifier struct{ publicKey []byte }

func (v localMLDSA65Verifier) Algorithm() cose.Algorithm { return coseAlgorithmMLDSA65 }
func (v localMLDSA65Verifier) Verify(content, signature []byte) error {
	return pqsignature.Verify(v.publicKey, content, signature)
}

func signCOSE(payload []byte, signer cose.Signer, keyID string) ([]byte, error) {
	return cose.Sign1(rand.Reader, signer, cose.Headers{
		Protected: cose.ProtectedHeader{
			cose.HeaderLabelAlgorithm: cose.AlgorithmEdDSA,
			cose.HeaderLabelKeyID:     []byte(keyID),
		},
	}, payload, nil)
}

func signMLDSACOSE(payload []byte, signer cose.Signer, keyID string) ([]byte, error) {
	return cose.Sign1(rand.Reader, signer, cose.Headers{
		Protected: cose.ProtectedHeader{
			cose.HeaderLabelAlgorithm: coseAlgorithmMLDSA65,
			cose.HeaderLabelKeyID:     []byte(keyID),
		},
	}, payload, nil)
}

func verifySubkeyBinding(profile Profile) error {
	if err := verifyCOSE(profile.SubkeyBinding, ed25519.PublicKey(profile.IdentityPublicKey), profile.IdentityKeyID); err != nil {
		return err
	}
	if err := verifyMLDSACOSE(profile.PQSubkeyBinding, profile.PQSignaturePublicKey, profile.PQSignatureKeyID); err != nil {
		return err
	}
	payloadBytes, err := decodeCanonical(profile.SubkeyBinding, maxCertificateBytes)
	if err != nil {
		return err
	}
	pqPayloadBytes, err := decodeCanonical(profile.PQSubkeyBinding, maxCertificateBytes)
	if err != nil || !bytes.Equal(payloadBytes, pqPayloadBytes) {
		return errors.New("classical and post-quantum subkey bindings do not sign the same payload")
	}
	var binding subkeyBindingPayload
	if err := decoder.Unmarshal(payloadBytes, &binding); err != nil {
		return err
	}
	canonical, err := encoder.Marshal(binding)
	if err != nil || !bytes.Equal(canonical, payloadBytes) {
		return errors.New("subkey binding is not deterministic CBOR")
	}
	expected := subkeyBindingPayload{
		Version: BindingVersion, Purpose: identityPurpose, AgentID: profile.AgentID,
		IdentityKeyID:       profile.IdentityKeyID,
		EncryptionPublicKey: profile.EncryptionPublicKey,
		EncryptionKeyID:     profile.EncryptionKeyID, ProfileRevision: profile.Revision,
		PQSignatureKeyID: profile.PQSignatureKeyID,
	}
	if !equalPayload(binding, expected) {
		return errors.New("subkey binding claims do not match the Agent profile")
	}
	return nil
}

func decodeCOSE(encoded []byte, expectedAlgorithm cose.Algorithm, expectedKeyID string) (*cose.Sign1Message, error) {
	if len(encoded) == 0 || len(encoded) > maxCertificateBytes {
		return nil, errors.New("COSE object size is invalid")
	}
	var message cose.Sign1Message
	if err := message.UnmarshalCBOR(encoded); err != nil {
		return nil, fmt.Errorf("decode COSE_Sign1: %w", err)
	}
	canonical, err := message.MarshalCBOR()
	if err != nil || !bytes.Equal(canonical, encoded) {
		return nil, errors.New("COSE_Sign1 object is not in deterministic CBOR form")
	}
	algorithm, err := message.Headers.Protected.Algorithm()
	if err != nil || algorithm != expectedAlgorithm {
		return nil, errors.New("COSE protected algorithm does not match the required signature algorithm")
	}
	keyID, ok := message.Headers.Protected[cose.HeaderLabelKeyID].([]byte)
	if !ok || !bytes.Equal(keyID, []byte(expectedKeyID)) {
		return nil, errors.New("COSE protected key ID does not match the expected signer")
	}
	if len(message.Headers.Protected) != 2 {
		return nil, errors.New("unexpected COSE protected header parameter")
	}
	if len(message.Headers.Unprotected) != 0 {
		return nil, errors.New("COSE unprotected headers are not allowed in identity objects")
	}
	if len(message.Payload) == 0 || len(message.Payload) > maxCertificateBytes {
		return nil, errors.New("COSE payload size is invalid")
	}
	return &message, nil
}

func verifyCOSE(encoded []byte, publicKey ed25519.PublicKey, expectedKeyID string) error {
	message, err := decodeCOSE(encoded, cose.AlgorithmEdDSA, expectedKeyID)
	if err != nil {
		return err
	}
	verifier, err := cose.NewVerifier(cose.AlgorithmEdDSA, publicKey)
	if err != nil {
		return err
	}
	return message.Verify(nil, verifier)
}

func verifyMLDSACOSE(encoded, publicKey []byte, expectedKeyID string) error {
	calculatedKeyID, err := pqsignature.KeyID(publicKey)
	if err != nil {
		return err
	}
	if calculatedKeyID != expectedKeyID {
		return errors.New("ML-DSA-65 public key does not match the expected key ID")
	}
	message, err := decodeCOSE(encoded, coseAlgorithmMLDSA65, expectedKeyID)
	if err != nil {
		return err
	}
	return message.Verify(nil, localMLDSA65Verifier{publicKey: append([]byte(nil), publicKey...)})
}

func decodeCanonical(encoded []byte, limit int) ([]byte, error) {
	if len(encoded) == 0 || len(encoded) > limit {
		return nil, errors.New("encoded object size is invalid")
	}
	var message cose.Sign1Message
	if err := message.UnmarshalCBOR(encoded); err != nil {
		return nil, err
	}
	if len(message.Payload) == 0 || len(message.Payload) > limit {
		return nil, errors.New("COSE payload size is invalid")
	}
	return append([]byte(nil), message.Payload...), nil
}

func validateProfileBase(p Profile) error {
	if p.Version != ProfileVersion || !validID(p.AgentID) || p.Revision == 0 {
		return errors.New("Agent profile version, ID, or revision is invalid")
	}
	if len(p.IdentityPublicKey) != ed25519.PublicKeySize || p.IdentityKeyID != KeyID(p.IdentityPublicKey) {
		return errors.New("Agent identity public key or key ID is invalid")
	}
	if !validX25519PublicKey(p.EncryptionPublicKey) || p.EncryptionKeyID != KeyID(p.EncryptionPublicKey) {
		return errors.New("Agent X25519 public key or key ID is invalid")
	}
	if len(p.PQSignaturePublicKey) != pqsignature.PublicKeySize {
		return errors.New("Agent ML-DSA-65 public key has invalid length")
	}
	pqKeyID, err := pqsignature.KeyID(p.PQSignaturePublicKey)
	if err != nil || pqKeyID != p.PQSignatureKeyID {
		return errors.New("Agent ML-DSA-65 public key or key ID is invalid")
	}
	if len(p.SubkeyBinding) == 0 || len(p.SubkeyBinding) > maxCertificateBytes {
		return errors.New("Agent subkey binding is missing or oversized")
	}
	return nil
}

func validateProfileShape(p Profile) error {
	if err := validateProfileBase(p); err != nil {
		return err
	}
	if len(p.PQSubkeyBinding) == 0 || len(p.PQSubkeyBinding) > maxCertificateBytes {
		return errors.New("Agent ML-DSA-65 subkey binding is missing or oversized")
	}
	if len(p.IdentityCertificate) == 0 || len(p.IdentityCertificate) > maxCertificateBytes {
		return errors.New("Agent Ed25519 identity certificate is missing or oversized")
	}
	if len(p.PQIdentityCertificate) == 0 || len(p.PQIdentityCertificate) > maxCertificateBytes {
		return errors.New("Agent ML-DSA-65 identity certificate is missing or oversized")
	}
	return nil
}

func validID(value string) bool {
	if len(value) != 64 || strings.ToLower(value) != value {
		return false
	}
	decoded, err := hex.DecodeString(value)
	return err == nil && len(decoded) == 32
}
func validSerial(value string) bool {
	if len(value) != 32 || strings.ToLower(value) != value {
		return false
	}
	decoded, err := hex.DecodeString(value)
	return err == nil && len(decoded) == 16
}
func validX25519PublicKey(value []byte) bool {
	if len(value) != 32 || allZero(value) {
		return false
	}
	publicKey, err := ecdh.X25519().NewPublicKey(value)
	if err != nil {
		return false
	}
	privateKey, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		return false
	}
	_, err = privateKey.ECDH(publicKey)
	return err == nil
}

func allZero(value []byte) bool {
	var aggregate byte
	for _, b := range value {
		aggregate |= b
	}
	return aggregate == 0
}
func equalPayload(a, b subkeyBindingPayload) bool {
	aa, errA := encoder.Marshal(a)
	bb, errB := encoder.Marshal(b)
	return errA == nil && errB == nil && bytes.Equal(aa, bb)
}

// Compile-time assertion: Ed25519 private keys implement crypto.Signer for COSE.
var _ crypto.Signer = ed25519.PrivateKey(nil)
