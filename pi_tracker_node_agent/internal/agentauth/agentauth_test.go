package agentauth

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/levanbongame01-hub/Pi_Tracker_Node_Agent/pi_tracker_node_agent/internal/identity"
)

func newTestIdentity(t *testing.T) *identity.Identity {
	t.Helper()
	id, err := identity.Initialize(t.TempDir()+"/data", t.TempDir()+"/keys")
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func newManager(t *testing.T, id *identity.Identity, ttl time.Duration, max int) *Manager {
	t.Helper()
	manager, err := NewManager(id.AgentID(), id.PublicKeyFingerprint(), id.PQSignatureKeyID(), ttl, max)
	if err != nil {
		t.Fatal(err)
	}
	return manager
}

type testAuthorizer struct {
	agentID string
	keyID   string
	pqKeyID string
}

func (a testAuthorizer) AuthorizeChallenge(challenge Challenge) error {
	if challenge.ChallengerAgentID != a.agentID || challenge.ChallengerKeyID != a.keyID || challenge.ChallengerPQKeyID != a.pqKeyID {
		return errors.New("challenger identity is not trusted by this test")
	}
	return nil
}

func authorizerFor(id *identity.Identity) ChallengeAuthorizer {
	return testAuthorizer{agentID: id.AgentID(), keyID: id.PublicKeyFingerprint(), pqKeyID: id.PQSignatureKeyID()}
}

func TestChallengeResponseAndReplayProtection(t *testing.T) {
	alice := newTestIdentity(t)
	bob := newTestIdentity(t)
	aliceManager := newManager(t, alice, time.Minute, 8)

	challenge, err := aliceManager.Issue(bob.AgentID(), bob.PublicKeyFingerprint(), bob.PQSignatureKeyID(), "peer-authentication", "", 0)
	if err != nil {
		t.Fatal(err)
	}
	response, err := Respond(challenge, bob, authorizerFor(alice))
	if err != nil {
		t.Fatal(err)
	}
	if err := aliceManager.VerifyResponse(challenge, response, bob.PublicKey(), bob.PQSignaturePublicKey()); err != nil {
		t.Fatalf("valid proof was rejected: %v", err)
	}
	if err := aliceManager.VerifyResponse(challenge, response, bob.PublicKey(), bob.PQSignaturePublicKey()); err == nil {
		t.Fatal("replayed challenge response was accepted")
	}
}

func TestMutualAuthenticationUsesIndependentChallenges(t *testing.T) {
	alice := newTestIdentity(t)
	bob := newTestIdentity(t)
	aliceManager := newManager(t, alice, time.Minute, 8)
	bobManager := newManager(t, bob, time.Minute, 8)

	aliceChallenge, err := aliceManager.Issue(bob.AgentID(), bob.PublicKeyFingerprint(), bob.PQSignatureKeyID(), "peer-authentication", "ring-test", 7)
	if err != nil {
		t.Fatal(err)
	}
	bobChallenge, err := bobManager.Issue(alice.AgentID(), alice.PublicKeyFingerprint(), alice.PQSignatureKeyID(), "peer-authentication", "ring-test", 7)
	if err != nil {
		t.Fatal(err)
	}
	aliceResponse, err := Respond(aliceChallenge, bob, authorizerFor(alice))
	if err != nil {
		t.Fatal(err)
	}
	bobResponse, err := Respond(bobChallenge, alice, authorizerFor(bob))
	if err != nil {
		t.Fatal(err)
	}
	if err := aliceManager.VerifyResponse(aliceChallenge, aliceResponse, bob.PublicKey(), bob.PQSignaturePublicKey()); err != nil {
		t.Fatal(err)
	}
	if err := bobManager.VerifyResponse(bobChallenge, bobResponse, alice.PublicKey(), alice.PQSignaturePublicKey()); err != nil {
		t.Fatal(err)
	}
}

func TestInvalidSignatureDoesNotConsumeChallenge(t *testing.T) {
	alice := newTestIdentity(t)
	bob := newTestIdentity(t)
	manager := newManager(t, alice, time.Minute, 8)
	challenge, err := manager.Issue(bob.AgentID(), bob.PublicKeyFingerprint(), bob.PQSignatureKeyID(), "peer-authentication", "", 0)
	if err != nil {
		t.Fatal(err)
	}
	badResponse := Response{Signature: make([]byte, ed25519.SignatureSize)}
	if err := manager.VerifyResponse(challenge, badResponse, bob.PublicKey(), bob.PQSignaturePublicKey()); err == nil {
		t.Fatal("invalid Ed25519 signature was accepted")
	}

	response, err := Respond(challenge, bob, authorizerFor(alice))
	if err != nil {
		t.Fatal(err)
	}
	if err := manager.VerifyResponse(challenge, response, bob.PublicKey(), bob.PQSignaturePublicKey()); err != nil {
		t.Fatalf("valid response after rejected signature was not accepted: %v", err)
	}
}

func TestWrongPublicKeyAndTamperedContextAreRejected(t *testing.T) {
	alice := newTestIdentity(t)
	bob := newTestIdentity(t)
	attacker := newTestIdentity(t)
	manager := newManager(t, alice, time.Minute, 8)
	challenge, err := manager.Issue(bob.AgentID(), bob.PublicKeyFingerprint(), bob.PQSignatureKeyID(), "peer-authentication", "", 0)
	if err != nil {
		t.Fatal(err)
	}
	response, err := Respond(challenge, bob, authorizerFor(alice))
	if err != nil {
		t.Fatal(err)
	}
	if err := manager.VerifyResponse(challenge, response, attacker.PublicKey(), attacker.PQSignaturePublicKey()); err == nil {
		t.Fatal("wrong responder public key was accepted")
	}
	tampered := challenge
	tampered.Purpose = "ring-admission"
	if err := manager.VerifyResponse(tampered, response, bob.PublicKey(), bob.PQSignaturePublicKey()); err == nil {
		t.Fatal("tampered challenge context was accepted")
	}
	if err := manager.VerifyResponse(challenge, response, bob.PublicKey(), bob.PQSignaturePublicKey()); err != nil {
		t.Fatalf("original challenge should remain usable: %v", err)
	}
}

func TestExpiredChallengeIsRejected(t *testing.T) {
	alice := newTestIdentity(t)
	bob := newTestIdentity(t)
	manager := newManager(t, alice, time.Millisecond, 8)
	challenge, err := manager.Issue(bob.AgentID(), bob.PublicKeyFingerprint(), bob.PQSignatureKeyID(), "peer-authentication", "", 0)
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(5 * time.Millisecond)
	response, err := Respond(challenge, bob, authorizerFor(alice))
	if err != nil {
		t.Fatal(err)
	}
	if err := manager.VerifyResponse(challenge, response, bob.PublicKey(), bob.PQSignaturePublicKey()); err == nil {
		t.Fatal("expired challenge was accepted")
	}
}

func TestRingContextMustBeComplete(t *testing.T) {
	alice := newTestIdentity(t)
	bob := newTestIdentity(t)
	manager := newManager(t, alice, time.Minute, 8)
	if _, err := manager.Issue(bob.AgentID(), bob.PublicKeyFingerprint(), bob.PQSignatureKeyID(), "peer-authentication", "", 1); err == nil {
		t.Fatal("Ring epoch without Ring ID was accepted")
	}
	if _, err := manager.Issue(bob.AgentID(), bob.PublicKeyFingerprint(), bob.PQSignatureKeyID(), "peer-authentication", "ring-test", 0); err == nil {
		t.Fatal("Ring ID without Ring epoch was accepted")
	}
}

func TestChallengeQueueIsBounded(t *testing.T) {
	alice := newTestIdentity(t)
	bob := newTestIdentity(t)
	manager := newManager(t, alice, time.Minute, 1)
	if _, err := manager.Issue(bob.AgentID(), bob.PublicKeyFingerprint(), bob.PQSignatureKeyID(), "peer-authentication", "", 0); err != nil {
		t.Fatal(err)
	}
	if _, err := manager.Issue(bob.AgentID(), bob.PublicKeyFingerprint(), bob.PQSignatureKeyID(), "peer-authentication", "", 0); err == nil {
		t.Fatal("challenge queue exceeded configured capacity")
	}
}

func TestTranscriptChangesWithNonceAndSession(t *testing.T) {
	alice := newTestIdentity(t)
	bob := newTestIdentity(t)
	manager := newManager(t, alice, time.Minute, 8)
	challenge, err := manager.Issue(bob.AgentID(), bob.PublicKeyFingerprint(), bob.PQSignatureKeyID(), "peer-authentication", "", 0)
	if err != nil {
		t.Fatal(err)
	}
	changed := challenge
	changed.SessionID[0] ^= 1
	if string(transcript(challenge)) == string(transcript(changed)) {
		t.Fatal("session ID was not bound into the signature transcript")
	}
	changed = challenge
	changed.Nonce[0] ^= 1
	if string(transcript(challenge)) == string(transcript(changed)) {
		t.Fatal("nonce was not bound into the signature transcript")
	}
	changed = challenge
	changed.ChallengerPQKeyID = bob.PQSignatureKeyID()
	if string(transcript(challenge)) == string(transcript(changed)) {
		t.Fatal("challenger ML-DSA-65 key ID was not bound into the signature transcript")
	}
	changed = challenge
	changed.ResponderPQKeyID = alice.PQSignatureKeyID()
	if string(transcript(challenge)) == string(transcript(changed)) {
		t.Fatal("responder ML-DSA-65 key ID was not bound into the signature transcript")
	}
}

func TestKeyFingerprintMatchesSHA256(t *testing.T) {
	publicKey := make(ed25519.PublicKey, ed25519.PublicKeySize)
	if _, err := rand.Read(publicKey); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(publicKey)
	if got, want := keyFingerprint(publicKey), hex.EncodeToString(sum[:]); got != want {
		t.Fatalf("fingerprint mismatch: got %s want %s", got, want)
	}
}

func TestRespondRequiresAuthorizedChallenger(t *testing.T) {
	alice := newTestIdentity(t)
	bob := newTestIdentity(t)
	attacker := newTestIdentity(t)
	manager := newManager(t, alice, time.Minute, 8)
	challenge, err := manager.Issue(bob.AgentID(), bob.PublicKeyFingerprint(), bob.PQSignatureKeyID(), "peer-authentication", "", 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Respond(challenge, bob, nil); err == nil {
		t.Fatal("response was signed without authenticating the challenger")
	}
	if _, err := Respond(challenge, bob, authorizerFor(attacker)); err == nil {
		t.Fatal("response was signed for an untrusted challenger identity")
	}
	if _, err := Respond(challenge, bob, authorizerFor(alice)); err != nil {
		t.Fatalf("authorized challenger was rejected: %v", err)
	}
}

func TestTranscriptUsesNULTerminatedDomainSeparator(t *testing.T) {
	alice := newTestIdentity(t)
	bob := newTestIdentity(t)
	manager := newManager(t, alice, time.Minute, 8)
	challenge, err := manager.Issue(bob.AgentID(), bob.PublicKeyFingerprint(), bob.PQSignatureKeyID(), "peer-authentication", "", 0)
	if err != nil {
		t.Fatal(err)
	}
	prefix := []byte("pi-node-agent:agent-auth:challenge-response:v2\x00")
	if !bytes.HasPrefix(transcript(challenge), prefix) {
		t.Fatal("signature transcript is missing the NUL-terminated domain separator")
	}
}

func TestInvalidPostQuantumSignatureDoesNotConsumeChallenge(t *testing.T) {
	alice := newTestIdentity(t)
	bob := newTestIdentity(t)
	manager := newManager(t, alice, time.Minute, 8)
	challenge, err := manager.Issue(bob.AgentID(), bob.PublicKeyFingerprint(), bob.PQSignatureKeyID(), "peer-authentication", "", 0)
	if err != nil {
		t.Fatal(err)
	}
	response, err := Respond(challenge, bob, authorizerFor(alice))
	if err != nil {
		t.Fatal(err)
	}
	badResponse := response
	badResponse.PQSignature = append([]byte(nil), response.PQSignature...)
	badResponse.PQSignature[0] ^= 1
	if err := manager.VerifyResponse(challenge, badResponse, bob.PublicKey(), bob.PQSignaturePublicKey()); err == nil {
		t.Fatal("invalid ML-DSA-65 proof-of-possession signature was accepted")
	}
	if err := manager.VerifyResponse(challenge, response, bob.PublicKey(), bob.PQSignaturePublicKey()); err != nil {
		t.Fatalf("valid hybrid response after rejected PQ signature was not accepted: %v", err)
	}
}

func TestVerifyResponseRejectsWrongPostQuantumPublicKey(t *testing.T) {
	alice := newTestIdentity(t)
	bob := newTestIdentity(t)
	attacker := newTestIdentity(t)
	manager := newManager(t, alice, time.Minute, 8)
	challenge, err := manager.Issue(bob.AgentID(), bob.PublicKeyFingerprint(), bob.PQSignatureKeyID(), "peer-authentication", "", 0)
	if err != nil {
		t.Fatal(err)
	}
	response, err := Respond(challenge, bob, authorizerFor(alice))
	if err != nil {
		t.Fatal(err)
	}
	if err := manager.VerifyResponse(challenge, response, bob.PublicKey(), attacker.PQSignaturePublicKey()); err == nil {
		t.Fatal("wrong ML-DSA-65 responder key was accepted")
	}
	if err := manager.VerifyResponse(challenge, response, bob.PublicKey(), bob.PQSignaturePublicKey()); err != nil {
		t.Fatalf("original hybrid responder key should remain usable: %v", err)
	}
}

func TestRespondRejectsWrongPostQuantumKeyID(t *testing.T) {
	alice := newTestIdentity(t)
	bob := newTestIdentity(t)
	manager := newManager(t, alice, time.Minute, 8)
	challenge, err := manager.Issue(bob.AgentID(), bob.PublicKeyFingerprint(), bob.PQSignatureKeyID(), "peer-authentication", "", 0)
	if err != nil {
		t.Fatal(err)
	}
	challenge.ResponderPQKeyID = alice.PQSignatureKeyID()
	if _, err := Respond(challenge, bob, authorizerFor(alice)); err == nil {
		t.Fatal("responder signed a challenge naming a different ML-DSA-65 key ID")
	}
}

func TestRespondRejectsTamperedChallengerPostQuantumKeyID(t *testing.T) {
	alice := newTestIdentity(t)
	bob := newTestIdentity(t)
	manager := newManager(t, alice, time.Minute, 8)
	challenge, err := manager.Issue(bob.AgentID(), bob.PublicKeyFingerprint(), bob.PQSignatureKeyID(), "peer-authentication", "", 0)
	if err != nil {
		t.Fatal(err)
	}
	challenge.ChallengerPQKeyID = bob.PQSignatureKeyID()
	if _, err := Respond(challenge, bob, authorizerFor(alice)); err == nil {
		t.Fatal("responder accepted a challenge with a substituted challenger ML-DSA-65 key ID")
	}
}

func TestRespondRejectsLegacyProtocolVersion(t *testing.T) {
	alice := newTestIdentity(t)
	bob := newTestIdentity(t)
	manager := newManager(t, alice, time.Minute, 8)
	challenge, err := manager.Issue(bob.AgentID(), bob.PublicKeyFingerprint(), bob.PQSignatureKeyID(), "peer-authentication", "", 0)
	if err != nil {
		t.Fatal(err)
	}
	challenge.ProtocolVersion = 1
	if _, err := Respond(challenge, bob, authorizerFor(alice)); err == nil {
		t.Fatal("legacy classical-only authentication protocol version was accepted")
	}
}


func TestConcurrentReplayConsumesHybridChallengeExactlyOnce(t *testing.T) {
	alice := newTestIdentity(t)
	bob := newTestIdentity(t)
	manager := newManager(t, alice, time.Minute, 8)
	challenge, err := manager.Issue(bob.AgentID(), bob.PublicKeyFingerprint(), bob.PQSignatureKeyID(), "peer-authentication", "", 0)
	if err != nil {
		t.Fatal(err)
	}
	response, err := Respond(challenge, bob, authorizerFor(alice))
	if err != nil {
		t.Fatal(err)
	}

	var wait sync.WaitGroup
	results := make(chan error, 2)
	for i := 0; i < 2; i++ {
		wait.Add(1)
		go func() {
			defer wait.Done()
			results <- manager.VerifyResponse(challenge, response, bob.PublicKey(), bob.PQSignaturePublicKey())
		}()
	}
	wait.Wait()
	close(results)

	successes := 0
	failures := 0
	for err := range results {
		if err == nil {
			successes++
		} else {
			failures++
		}
	}
	if successes != 1 || failures != 1 {
		t.Fatalf("concurrent replay results: %d successes, %d failures; want exactly one of each", successes, failures)
	}
}
