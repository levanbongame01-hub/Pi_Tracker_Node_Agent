// Package agentcert includes Master-rooted post-quantum issuer authorization.
package agentcert

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/levanbongame01-hub/Pi_Tracker_Node_Agent/pi_tracker_node_agent/internal/pqsignature"
	"github.com/veraison/go-cose"
)

const (
	issuerDelegationVersion  = 1
	ScopeIdentityCertificate = "identity-certificate"
	maxIssuerDelegationBytes = 16 * 1024
)

// MasterTrustAnchor is a locally configured Master public-key trust anchor.
// Both public keys are required; no classical-only root is accepted.
type MasterTrustAnchor struct {
	Ed25519 []byte
	MLDSA65 []byte
}

// IssuerDelegation is public, Master-signed authorization data. The signed
// payload is duplicated in two COSE_Sign1 objects and must be byte-identical.
type IssuerDelegation struct {
	Ed25519Signature []byte
	MLDSA65Signature []byte
}

// IssuerDelegationClaims are the fields authorized by the Master. Currently
// only identity-certificate issuance is supported by this resolver.
type IssuerDelegationClaims struct {
	IssuerID               string
	IssuerEd25519PublicKey []byte
	IssuerMLDSA65PublicKey []byte
	Scopes                 []string
	NotBefore              time.Time
	NotAfter               time.Time
}

type issuerDelegationPayload struct {
	Version                uint64   `cbor:"1,keyasint"`
	IssuerID               string   `cbor:"2,keyasint"`
	IssuerEd25519PublicKey []byte   `cbor:"3,keyasint"`
	IssuerMLDSA65PublicKey []byte   `cbor:"4,keyasint"`
	Scopes                 []string `cbor:"5,keyasint"`
	NotBefore              int64    `cbor:"6,keyasint"`
	NotAfter               int64    `cbor:"7,keyasint"`
	Serial                 string   `cbor:"8,keyasint"`
	MasterEd25519KeyID     string   `cbor:"9,keyasint"`
	MasterMLDSA65KeyID     string   `cbor:"10,keyasint"`
}

// IssuerDelegationSource supplies candidate signed delegations for an Issuer.
// Implementations may use a local cache or fetch signed public data from Cloud.
type IssuerDelegationSource interface {
	FindIssuerDelegations(issuerID string) ([]IssuerDelegation, error)
}

// IssuerDelegationRevocationChecker must validate an authentic, sufficiently
// fresh revocation state. Unknown or stale state must return an error.
type IssuerDelegationRevocationChecker interface {
	CheckIssuerDelegation(serial string, at time.Time) error
}

type masterAnchorKeys struct {
	ed ed25519.PublicKey
	pq []byte
}

// MasterIssuerResolver verifies both Master signatures, key IDs, scope,
// validity and revocation before returning Issuer keys to certificate validation.
// It is deliberately an application-level trust check, independent of TLS.
type MasterIssuerResolver struct {
	anchors     map[string]masterAnchorKeys
	source      IssuerDelegationSource
	revocations IssuerDelegationRevocationChecker
}

func NewMasterIssuerResolver(anchors []MasterTrustAnchor, source IssuerDelegationSource, revocations IssuerDelegationRevocationChecker) (*MasterIssuerResolver, error) {
	if len(anchors) == 0 || source == nil || revocations == nil {
		return nil, errors.New("Master trust anchors, delegation source and delegation revocation checker are required")
	}
	resolver := &MasterIssuerResolver{
		anchors: make(map[string]masterAnchorKeys, len(anchors)),
		source:  source, revocations: revocations,
	}
	for _, anchor := range anchors {
		if len(anchor.Ed25519) != ed25519.PublicKeySize || len(anchor.MLDSA65) != pqsignature.PublicKeySize {
			return nil, errors.New("Master trust anchor requires valid Ed25519 and ML-DSA-65 public keys")
		}
		edID := KeyID(anchor.Ed25519)
		pqID, err := pqsignature.KeyID(anchor.MLDSA65)
		if err != nil {
			return nil, fmt.Errorf("derive Master ML-DSA-65 key ID: %w", err)
		}
		key := edID + ":" + pqID
		if _, exists := resolver.anchors[key]; exists {
			return nil, errors.New("duplicate Master trust anchor")
		}
		resolver.anchors[key] = masterAnchorKeys{
			ed: append(ed25519.PublicKey(nil), anchor.Ed25519...),
			pq: append([]byte(nil), anchor.MLDSA65...),
		}
	}
	return resolver, nil
}

// IssueIssuerDelegation creates a dual-signed delegation. Master private keys
// are supplied by the offline authority and are not retained by this package.
func IssueIssuerDelegation(claims IssuerDelegationClaims, masterEdPrivate ed25519.PrivateKey, masterPQPrivate *pqsignature.PrivateKey) (IssuerDelegation, error) {
	if len(masterEdPrivate) != ed25519.PrivateKeySize || masterPQPrivate == nil {
		return IssuerDelegation{}, errors.New("both Master Ed25519 and ML-DSA-65 private keys are required")
	}
	if !validID(claims.IssuerID) || len(claims.IssuerEd25519PublicKey) != ed25519.PublicKeySize ||
		len(claims.IssuerMLDSA65PublicKey) != pqsignature.PublicKeySize {
		return IssuerDelegation{}, errors.New("Issuer ID or public keys are invalid")
	}
	if claims.NotBefore.IsZero() || !claims.NotAfter.After(claims.NotBefore) {
		return IssuerDelegation{}, errors.New("Issuer delegation validity interval is invalid")
	}
	scopes := append([]string(nil), claims.Scopes...)
	sort.Strings(scopes)
	if len(scopes) != 1 || scopes[0] != ScopeIdentityCertificate {
		return IssuerDelegation{}, errors.New("Issuer delegation must grant exactly the supported identity-certificate scope")
	}
	serialBytes := make([]byte, 16)
	if _, err := rand.Read(serialBytes); err != nil {
		return IssuerDelegation{}, fmt.Errorf("generate Issuer delegation serial: %w", err)
	}
	masterPQID, err := pqsignature.KeyID(masterPQPrivate.PublicKey())
	if err != nil {
		return IssuerDelegation{}, err
	}
	payload := issuerDelegationPayload{
		Version: issuerDelegationVersion, IssuerID: claims.IssuerID,
		IssuerEd25519PublicKey: append([]byte(nil), claims.IssuerEd25519PublicKey...),
		IssuerMLDSA65PublicKey: append([]byte(nil), claims.IssuerMLDSA65PublicKey...),
		Scopes:                 scopes, NotBefore: claims.NotBefore.UTC().Unix(),
		NotAfter: claims.NotAfter.UTC().Unix(), Serial: fmt.Sprintf("%x", serialBytes),
		MasterEd25519KeyID: KeyID(masterEdPrivate.Public().(ed25519.PublicKey)),
		MasterMLDSA65KeyID: masterPQID,
	}
	raw, err := encoder.Marshal(payload)
	if err != nil {
		return IssuerDelegation{}, fmt.Errorf("encode Issuer delegation: %w", err)
	}
	edSigner, err := cose.NewSigner(cose.AlgorithmEdDSA, masterEdPrivate)
	if err != nil {
		return IssuerDelegation{}, err
	}
	edSignature, err := signCOSE(raw, edSigner, payload.MasterEd25519KeyID)
	if err != nil {
		return IssuerDelegation{}, fmt.Errorf("sign Issuer delegation with Master Ed25519: %w", err)
	}
	pqSignature, err := signMLDSACOSE(raw, issuerPQSigner{key: masterPQPrivate}, payload.MasterMLDSA65KeyID)
	if err != nil {
		return IssuerDelegation{}, fmt.Errorf("sign Issuer delegation with Master ML-DSA-65: %w", err)
	}
	return IssuerDelegation{Ed25519Signature: edSignature, MLDSA65Signature: pqSignature}, nil
}

func (r *MasterIssuerResolver) ResolveIssuer(issuerID, ed25519KeyID, pqKeyID string, at time.Time) (IssuerPublicKeys, error) {
	if r == nil || r.source == nil || r.revocations == nil {
		return IssuerPublicKeys{}, errors.New("Master issuer resolver is not fully configured")
	}
	if !validID(issuerID) || !validID(ed25519KeyID) || !validID(pqKeyID) {
		return IssuerPublicKeys{}, errors.New("Issuer identity or key IDs are malformed")
	}
	at = at.UTC()
	delegations, err := r.source.FindIssuerDelegations(issuerID)
	if err != nil {
		return IssuerPublicKeys{}, fmt.Errorf("load Master-signed Issuer delegations: %w", err)
	}
	for _, delegation := range delegations {
		payloadBytes, err := decodeCanonical(delegation.Ed25519Signature, maxIssuerDelegationBytes)
		if err != nil {
			continue
		}
		pqPayloadBytes, err := decodeCanonical(delegation.MLDSA65Signature, maxIssuerDelegationBytes)
		if err != nil || !bytes.Equal(payloadBytes, pqPayloadBytes) {
			continue
		}
		var payload issuerDelegationPayload
		if err := decoder.Unmarshal(payloadBytes, &payload); err != nil {
			continue
		}
		canonical, err := encoder.Marshal(payload)
		if err != nil || !bytes.Equal(canonical, payloadBytes) || payload.Version != issuerDelegationVersion ||
			payload.IssuerID != issuerID || !validID(payload.MasterEd25519KeyID) ||
			!validID(payload.MasterMLDSA65KeyID) || !validSerial(payload.Serial) ||
			payload.NotBefore <= 0 || payload.NotAfter <= payload.NotBefore ||
			at.Unix() < payload.NotBefore || at.Unix() >= payload.NotAfter ||
			!containsScope(payload.Scopes, ScopeIdentityCertificate) ||
			len(payload.IssuerEd25519PublicKey) != ed25519.PublicKeySize ||
			len(payload.IssuerMLDSA65PublicKey) != pqsignature.PublicKeySize ||
			KeyID(payload.IssuerEd25519PublicKey) != ed25519KeyID {
			continue
		}
		issuerPQID, err := pqsignature.KeyID(payload.IssuerMLDSA65PublicKey)
		if err != nil || issuerPQID != pqKeyID {
			continue
		}
		anchor, ok := r.anchors[payload.MasterEd25519KeyID+":"+payload.MasterMLDSA65KeyID]
		if !ok {
			continue
		}
		if err := verifyCOSE(delegation.Ed25519Signature, anchor.ed, payload.MasterEd25519KeyID); err != nil {
			continue
		}
		if err := verifyMLDSACOSE(delegation.MLDSA65Signature, anchor.pq, payload.MasterMLDSA65KeyID); err != nil {
			continue
		}
		if err := r.revocations.CheckIssuerDelegation(payload.Serial, at); err != nil {
			return IssuerPublicKeys{}, fmt.Errorf("Master Issuer delegation is revoked or revocation state is unacceptable: %w", err)
		}
		return IssuerPublicKeys{
			Ed25519: append(ed25519.PublicKey(nil), payload.IssuerEd25519PublicKey...),
			MLDSA65: append([]byte(nil), payload.IssuerMLDSA65PublicKey...),
		}, nil
	}
	return IssuerPublicKeys{}, errors.New("no valid, Master-authorized post-quantum Issuer delegation found")
}

func containsScope(scopes []string, required string) bool {
	for _, scope := range scopes {
		if scope == required {
			return true
		}
	}
	return false
}

type issuerDelegationEnvelope struct {
	Ed25519Signature []byte `cbor:"1,keyasint"`
	MLDSA65Signature []byte `cbor:"2,keyasint"`
}

// MarshalIssuerDelegation encodes a signed delegation as deterministic CBOR.
func MarshalIssuerDelegation(delegation IssuerDelegation) ([]byte, error) {
	if err := validateIssuerDelegationEnvelope(delegation); err != nil {
		return nil, err
	}
	encoded, err := encoder.Marshal(issuerDelegationEnvelope{
		Ed25519Signature: delegation.Ed25519Signature,
		MLDSA65Signature: delegation.MLDSA65Signature,
	})
	if err != nil {
		return nil, fmt.Errorf("encode Issuer delegation envelope: %w", err)
	}
	if len(encoded) > maxIssuerDelegationBytes {
		return nil, errors.New("Issuer delegation envelope exceeds size limit")
	}
	return encoded, nil
}

// UnmarshalIssuerDelegation rejects malformed, non-canonical and incomplete
// envelopes. Cryptographic trust is established later by MasterIssuerResolver.
func UnmarshalIssuerDelegation(encoded []byte) (IssuerDelegation, error) {
	if len(encoded) == 0 || len(encoded) > maxIssuerDelegationBytes {
		return IssuerDelegation{}, errors.New("Issuer delegation envelope size is invalid")
	}
	var envelope issuerDelegationEnvelope
	if err := decoder.Unmarshal(encoded, &envelope); err != nil {
		return IssuerDelegation{}, fmt.Errorf("decode Issuer delegation envelope: %w", err)
	}
	canonical, err := encoder.Marshal(envelope)
	if err != nil || !bytes.Equal(canonical, encoded) {
		return IssuerDelegation{}, errors.New("Issuer delegation envelope is not deterministic CBOR")
	}
	delegation := IssuerDelegation{
		Ed25519Signature: append([]byte(nil), envelope.Ed25519Signature...),
		MLDSA65Signature: append([]byte(nil), envelope.MLDSA65Signature...),
	}
	if err := validateIssuerDelegationEnvelope(delegation); err != nil {
		return IssuerDelegation{}, err
	}
	return delegation, nil
}

func validateIssuerDelegationEnvelope(delegation IssuerDelegation) error {
	if len(delegation.Ed25519Signature) == 0 || len(delegation.Ed25519Signature) > maxIssuerDelegationBytes ||
		len(delegation.MLDSA65Signature) == 0 || len(delegation.MLDSA65Signature) > maxIssuerDelegationBytes {
		return errors.New("Issuer delegation must contain both bounded Master signatures")
	}
	return nil
}
