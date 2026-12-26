package agentcert

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/levanbongame01-hub/Pi_Tracker_Node_Agent/pi_tracker_node_agent/internal/pqsignature"
)

type delegationSourceFixture struct {
	items []IssuerDelegation
	err   error
}

func (s delegationSourceFixture) FindIssuerDelegations(string) ([]IssuerDelegation, error) {
	return s.items, s.err
}

type delegationRevocationFixture struct{ err error }

func (r delegationRevocationFixture) CheckIssuerDelegation(string, time.Time) error {
	return r.err
}

type masterIssuerFixture struct {
	anchor     MasterTrustAnchor
	delegation IssuerDelegation
	issuerID   string
	issuerEd   ed25519.PublicKey
	issuerPQ   []byte
	now        time.Time
}

func newMasterIssuerFixture(t *testing.T) masterIssuerFixture {
	t.Helper()
	masterEdPublic, masterEdPrivate, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	masterPQ, err := pqsignature.Generate()
	if err != nil {
		t.Fatal(err)
	}
	issuerEdPublic, issuerEdPrivate, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	issuerPQ, err := pqsignature.Generate()
	if err != nil {
		t.Fatal(err)
	}
	issuerIDBytes := make([]byte, 32)
	if _, err := rand.Read(issuerIDBytes); err != nil {
		t.Fatal(err)
	}
	issuerID := hex.EncodeToString(issuerIDBytes)
	now := time.Now().UTC().Truncate(time.Second)
	delegation, err := IssueIssuerDelegation(IssuerDelegationClaims{
		IssuerID:               issuerID,
		IssuerEd25519PublicKey: issuerEdPublic,
		IssuerMLDSA65PublicKey: issuerPQ.PublicKey(),
		Scopes:                 []string{ScopeIdentityCertificate},
		NotBefore:              now.Add(-time.Minute),
		NotAfter: now.Add(time.Hour),
	}, masterEdPrivate, masterPQ)
	if err != nil {
		t.Fatal(err)
	}
	_ = issuerEdPrivate
	return masterIssuerFixture{
		anchor:     MasterTrustAnchor{Ed25519: masterEdPublic, MLDSA65: masterPQ.PublicKey()},
		delegation: delegation, issuerID: issuerID,
		issuerEd: issuerEdPublic, issuerPQ: issuerPQ.PublicKey(), now: now,
	}
}

func newFixtureResolver(t *testing.T, fixture masterIssuerFixture, delegation IssuerDelegation, anchor MasterTrustAnchor, revoke error) *MasterIssuerResolver {
	t.Helper()
	resolver, err := NewMasterIssuerResolver(
		[]MasterTrustAnchor{anchor},
		delegationSourceFixture{items: []IssuerDelegation{delegation}},
		delegationRevocationFixture{err: revoke},
	)
	if err != nil {
		t.Fatal(err)
	}
	return resolver
}

func TestMasterIssuerResolverVerifiesDualSignedDelegation(t *testing.T) {
	fixture := newMasterIssuerFixture(t)
	resolver := newFixtureResolver(t, fixture, fixture.delegation, fixture.anchor, nil)
	edID := KeyID(fixture.issuerEd)
	pqID, err := pqsignature.KeyID(fixture.issuerPQ)
	if err != nil {
		t.Fatal(err)
	}
	keys, err := resolver.ResolveIssuer(fixture.issuerID, edID, pqID, fixture.now)
	if err != nil {
		t.Fatal(err)
	}
	if string(keys.Ed25519) != string(fixture.issuerEd) || string(keys.MLDSA65) != string(fixture.issuerPQ) {
		t.Fatal("resolver returned keys different from the Master-authorized Issuer keys")
	}
}

func TestMasterIssuerResolverRejectsTamperedPostQuantumSignature(t *testing.T) {
	fixture := newMasterIssuerFixture(t)
	delegation := fixture.delegation
	delegation.MLDSA65Signature = append([]byte(nil), delegation.MLDSA65Signature...)
	delegation.MLDSA65Signature[len(delegation.MLDSA65Signature)-1] ^= 1
	resolver := newFixtureResolver(t, fixture, delegation, fixture.anchor, nil)
	pqID, _ := pqsignature.KeyID(fixture.issuerPQ)
	if _, err := resolver.ResolveIssuer(fixture.issuerID, KeyID(fixture.issuerEd), pqID, fixture.now); err == nil {
		t.Fatal("delegation with invalid Master ML-DSA-65 signature was accepted")
	}
}

func TestMasterIssuerResolverRejectsUnknownMasterRoot(t *testing.T) {
	fixture := newMasterIssuerFixture(t)
	otherEd, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	otherPQ, err := pqsignature.Generate()
	if err != nil {
		t.Fatal(err)
	}
	anchor := MasterTrustAnchor{Ed25519: otherEd, MLDSA65: otherPQ.PublicKey()}
	resolver := newFixtureResolver(t, fixture, fixture.delegation, anchor, nil)
	pqID, _ := pqsignature.KeyID(fixture.issuerPQ)
	if _, err := resolver.ResolveIssuer(fixture.issuerID, KeyID(fixture.issuerEd), pqID, fixture.now); err == nil {
		t.Fatal("delegation signed by an untrusted Master was accepted")
	}
}

func TestMasterIssuerResolverRejectsExpiredDelegation(t *testing.T) {
	fixture := newMasterIssuerFixture(t)
	resolver := newFixtureResolver(t, fixture, fixture.delegation, fixture.anchor, nil)
	pqID, _ := pqsignature.KeyID(fixture.issuerPQ)
	if _, err := resolver.ResolveIssuer(fixture.issuerID, KeyID(fixture.issuerEd), pqID, fixture.now.Add(2*time.Hour)); err == nil {
		t.Fatal("expired Issuer delegation was accepted")
	}
}

func TestMasterIssuerResolverFailsClosedOnRevocationError(t *testing.T) {
	fixture := newMasterIssuerFixture(t)
	resolver := newFixtureResolver(t, fixture, fixture.delegation, fixture.anchor, errors.New("revocation checkpoint unavailable"))
	pqID, _ := pqsignature.KeyID(fixture.issuerPQ)
	if _, err := resolver.ResolveIssuer(fixture.issuerID, KeyID(fixture.issuerEd), pqID, fixture.now); err == nil {
		t.Fatal("Issuer delegation accepted without acceptable revocation state")
	}
}

func TestMasterIssuerResolverRejectsMissingPQSignature(t *testing.T) {
	fixture := newMasterIssuerFixture(t)
	delegation := fixture.delegation
	delegation.MLDSA65Signature = nil
	resolver := newFixtureResolver(t, fixture, delegation, fixture.anchor, nil)
	pqID, _ := pqsignature.KeyID(fixture.issuerPQ)
	if _, err := resolver.ResolveIssuer(fixture.issuerID, KeyID(fixture.issuerEd), pqID, fixture.now); err == nil {
		t.Fatal("delegation without Master PQ signature was accepted")
	}
}

func TestIssueIssuerDelegationRejectsUnsupportedScope(t *testing.T) {
	_, masterEdPrivate, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	masterPQ, err := pqsignature.Generate()
	if err != nil {
		t.Fatal(err)
	}
	issuerEd, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	issuerPQ, err := pqsignature.Generate()
	if err != nil {
		t.Fatal(err)
	}
	idBytes := make([]byte, 32)
	if _, err := rand.Read(idBytes); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	_, err = IssueIssuerDelegation(IssuerDelegationClaims{
		IssuerID: hex.EncodeToString(idBytes), IssuerEd25519PublicKey: issuerEd,
		IssuerMLDSA65PublicKey: issuerPQ.PublicKey(), Scopes: []string{"all"},
		NotBefore: now, NotAfter: now.Add(time.Hour),
	}, masterEdPrivate, masterPQ)
	if err == nil {
		t.Fatal("unsupported broad Issuer scope was accepted")
	}
}

func TestNewMasterIssuerResolverRequiresEveryTrustDependency(t *testing.T) {
	if _, err := NewMasterIssuerResolver(nil, delegationSourceFixture{}, delegationRevocationFixture{}); err == nil {
		t.Fatal("resolver accepted missing Master roots")
	}
}

func TestIssuerDelegationDeterministicCBORRoundTrip(t *testing.T) {
	fixture := newMasterIssuerFixture(t)
	encoded, err := MarshalIssuerDelegation(fixture.delegation)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := UnmarshalIssuerDelegation(encoded)
	if err != nil {
		t.Fatal(err)
	}
	again, err := MarshalIssuerDelegation(decoded)
	if err != nil {
		t.Fatal(err)
	}
	if string(encoded) != string(again) {
		t.Fatal("Issuer delegation CBOR round trip is not deterministic")
	}
}

func TestValidateFollowsMasterAuthorizationChain(t *testing.T) {
	profile, issuer, resolverKey := testProfile(t)
	parts := strings.Split(resolverKey, ":")
	if len(parts) != 3 {
		t.Fatal("test issuer key reference is malformed")
	}
	masterEdPublic, masterEdPrivate, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	masterPQ, err := pqsignature.Generate()
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC().Truncate(time.Second)
	delegation, err := IssueIssuerDelegation(IssuerDelegationClaims{
		IssuerID:               parts[0],
		IssuerEd25519PublicKey: issuer.edPrivate.Public().(ed25519.PublicKey),
		IssuerMLDSA65PublicKey: issuer.pqPrivate.PublicKey(),
		Scopes:                 []string{ScopeIdentityCertificate},
		NotBefore:              now.Add(-time.Minute), NotAfter: now.Add(time.Hour),
	}, masterEdPrivate, masterPQ)
	if err != nil {
		t.Fatal(err)
	}
	resolver, err := NewMasterIssuerResolver(
		[]MasterTrustAnchor{{Ed25519: masterEdPublic, MLDSA65: masterPQ.PublicKey()}},
		delegationSourceFixture{items: []IssuerDelegation{delegation}},
		delegationRevocationFixture{},
	)
	if err != nil {
		t.Fatal(err)
	}
	_, err = Validate(profile, ValidationPolicy{
		Issuers:     resolver,
		Revocations: StaticRevocationChecker{Revoked: map[string]bool{}},
		Now:         func() time.Time { return now },
	})
	if err != nil {
		t.Fatalf("identity certificate did not validate through Master authorization chain: %v", err)
	}
}
