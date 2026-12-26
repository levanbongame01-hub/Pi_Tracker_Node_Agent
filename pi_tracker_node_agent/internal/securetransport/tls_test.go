package securetransport

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"errors"
	"math/big"
	"net"
	"testing"
	"time"
)

func TestStrictTLS13NegotiatesX25519MLKEM768(t *testing.T) {
	serverCertificate, roots := testCertificate(t)
	serverBase := &tls.Config{Certificates: []tls.Certificate{serverCertificate}}
	clientBase := &tls.Config{RootCAs: roots, ServerName: "agent.test"}

	serverConfig, err := NewStrictTLS13Config(serverBase)
	if err != nil {
		t.Fatal(err)
	}
	clientConfig, err := NewStrictTLS13Config(clientBase)
	if err != nil {
		t.Fatal(err)
	}

	clientConn, serverConn := tlsPipe(t, clientConfig, serverConfig)
	defer clientConn.Close()
	defer serverConn.Close()

	if state := clientConn.ConnectionState(); state.Version != tls.VersionTLS13 || state.CurveID != tls.X25519MLKEM768 {
		t.Fatalf("client negotiated TLS version/group %v/%v, want TLS 1.3/X25519MLKEM768", state.Version, state.CurveID)
	}
	if state := serverConn.ConnectionState(); state.Version != tls.VersionTLS13 || state.CurveID != tls.X25519MLKEM768 {
		t.Fatalf("server negotiated TLS version/group %v/%v, want TLS 1.3/X25519MLKEM768", state.Version, state.CurveID)
	}
}

func TestStrictTLS13RejectsClassicalOnlyPeer(t *testing.T) {
	serverCertificate, roots := testCertificate(t)
	serverConfig := &tls.Config{
		Certificates:     []tls.Certificate{serverCertificate},
		MinVersion:       tls.VersionTLS13,
		MaxVersion:       tls.VersionTLS13,
		CurvePreferences: []tls.CurveID{tls.X25519},
	}
	clientConfig, err := NewStrictTLS13Config(&tls.Config{RootCAs: roots, ServerName: "agent.test"})
	if err != nil {
		t.Fatal(err)
	}

	clientSide, serverSide := net.Pipe()
	clientConn := tls.Client(clientSide, clientConfig)
	serverConn := tls.Server(serverSide, serverConfig)
	defer clientConn.Close()
	defer serverConn.Close()

	errCh := make(chan error, 2)
	go func() { errCh <- clientConn.Handshake() }()
	go func() { errCh <- serverConn.Handshake() }()
	first := <-errCh
	second := <-errCh
	if first == nil && second == nil {
		t.Fatal("hybrid-only client connected to a classical-only TLS peer")
	}
}

func TestStrictConfigClonesAndOverridesClassicalPreferences(t *testing.T) {
	base := &tls.Config{
		MinVersion:       tls.VersionTLS12,
		MaxVersion:       tls.VersionTLS13,
		CurvePreferences: []tls.CurveID{tls.X25519},
	}
	config, err := NewStrictTLS13Config(base)
	if err != nil {
		t.Fatal(err)
	}
	if base.MinVersion != tls.VersionTLS12 || len(base.CurvePreferences) != 1 || base.CurvePreferences[0] != tls.X25519 {
		t.Fatal("NewStrictTLS13Config mutated the caller's base config")
	}
	if config.MinVersion != tls.VersionTLS13 || config.MaxVersion != tls.VersionTLS13 {
		t.Fatal("strict config does not require TLS 1.3")
	}
	if len(config.CurvePreferences) != 1 || config.CurvePreferences[0] != tls.X25519MLKEM768 {
		t.Fatal("strict config permits a classical key-exchange fallback")
	}
}

func TestStrictConfigPreservesVerifyConnection(t *testing.T) {
	called := false
	base := &tls.Config{
		VerifyConnection: func(state tls.ConnectionState) error {
			called = true
			return nil
		},
	}
	config, err := NewStrictTLS13Config(base)
	if err != nil {
		t.Fatal(err)
	}
	if err := config.VerifyConnection(tls.ConnectionState{
		Version: tls.VersionTLS13,
		CurveID: tls.X25519MLKEM768,
	}); err != nil {
		t.Fatal(err)
	}
	if !called {
		t.Fatal("caller VerifyConnection callback was not preserved")
	}
}

func TestStrictConfigRejectsNonHybridConnectionState(t *testing.T) {
	config, err := NewStrictTLS13Config(nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, state := range []tls.ConnectionState{
		{Version: tls.VersionTLS12, CurveID: tls.X25519MLKEM768},
		{Version: tls.VersionTLS13, CurveID: tls.X25519},
		{Version: tls.VersionTLS13, CurveID: 0},
	} {
		if err := config.VerifyConnection(state); !errors.Is(err, ErrPostQuantumKeyExchangeRequired) {
			t.Fatalf("state %v was not rejected with the hybrid requirement error: %v", state, err)
		}
	}
}

func TestStrictConfigRejectsUnwrappedDynamicServerConfig(t *testing.T) {
	_, err := NewStrictTLS13Config(&tls.Config{
		GetConfigForClient: func(*tls.ClientHelloInfo) (*tls.Config, error) {
			return &tls.Config{}, nil
		},
	})
	if !errors.Is(err, ErrDynamicTLSConfigUnsupported) {
		t.Fatalf("dynamic config error = %v, want %v", err, ErrDynamicTLSConfigUnsupported)
	}
}

func testCertificate(t *testing.T) (tls.Certificate, *x509.CertPool) {
	t.Helper()
	publicKey, privateKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	template := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: "agent.test"},
		NotBefore:             now.Add(-time.Minute),
		NotAfter:              now.Add(time.Hour),
		KeyUsage:              x509.KeyUsageDigitalSignature,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		DNSNames:              []string{"agent.test"},
		BasicConstraintsValid: true,
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, publicKey, privateKey)
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	roots := x509.NewCertPool()
	roots.AddCert(parsed)
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: privateKey}, roots
}

func tlsPipe(t *testing.T, clientConfig, serverConfig *tls.Config) (*tls.Conn, *tls.Conn) {
	t.Helper()
	clientSide, serverSide := net.Pipe()
	clientConn := tls.Client(clientSide, clientConfig)
	serverConn := tls.Server(serverSide, serverConfig)
	errCh := make(chan error, 2)
	go func() { errCh <- clientConn.Handshake() }()
	go func() { errCh <- serverConn.Handshake() }()
	for i := 0; i < 2; i++ {
		if err := <-errCh; err != nil {
			clientConn.Close()
			serverConn.Close()
			t.Fatalf("TLS handshake failed: %v", err)
		}
	}
	return clientConn, serverConn
}

func TestClassicalTLS13NegotiatesOnlyForLowImpactSignals(t *testing.T) {
	serverCertificate, roots := testCertificate(t)
	serverConfig, err := NewClassicalTLS13Config(&tls.Config{Certificates: []tls.Certificate{serverCertificate}})
	if err != nil {
		t.Fatal(err)
	}
	clientConfig, err := NewClassicalTLS13Config(&tls.Config{RootCAs: roots, ServerName: "agent.test"})
	if err != nil {
		t.Fatal(err)
	}
	clientConn, serverConn := tlsPipe(t, clientConfig, serverConfig)
	defer clientConn.Close()
	defer serverConn.Close()
	for _, conn := range []*tls.Conn{clientConn, serverConn} {
		state := conn.ConnectionState()
		if state.Version != tls.VersionTLS13 || state.CurveID != tls.X25519 {
			t.Fatalf("classical profile negotiated %v/%v, want TLS 1.3/X25519", state.Version, state.CurveID)
		}
	}
}

func TestClassicalTLS13RejectsHybridOnlyPeer(t *testing.T) {
	serverCertificate, roots := testCertificate(t)
	serverConfig, err := NewStrictTLS13Config(&tls.Config{Certificates: []tls.Certificate{serverCertificate}})
	if err != nil {
		t.Fatal(err)
	}
	clientConfig, err := NewClassicalTLS13Config(&tls.Config{RootCAs: roots, ServerName: "agent.test"})
	if err != nil {
		t.Fatal(err)
	}
	clientSide, serverSide := net.Pipe()
	clientConn := tls.Client(clientSide, clientConfig)
	serverConn := tls.Server(serverSide, serverConfig)
	defer clientConn.Close()
	defer serverConn.Close()
	errCh := make(chan error, 2)
	go func() { errCh <- clientConn.Handshake() }()
	go func() { errCh <- serverConn.Handshake() }()
	first, second := <-errCh, <-errCh
	if first == nil && second == nil {
		t.Fatal("classical client connected to hybrid-only server")
	}
}

func TestMessageClassRequiresExpectedSecurityProfile(t *testing.T) {
	lowImpact := []MessageClass{MessageHeartbeat, MessageStatusSignal, MessageTelemetry}
	for _, class := range lowImpact {
		if err := ValidateMessageProfile(class, ProfileClassical); err != nil {
			t.Fatalf("low-impact class %d rejected on classical profile: %v", class, err)
		}
		if err := ValidateMessageProfile(class, ProfileHybrid); err != nil {
			t.Fatalf("low-impact class %d rejected on hybrid profile: %v", class, err)
		}
	}
	critical := []MessageClass{MessageIdentityCertificate, MessageServiceCertificate, MessageRingConsensus, MessageAuthorization, 255}
	for _, class := range critical {
		if err := ValidateMessageProfile(class, ProfileClassical); !errors.Is(err, ErrMessageRequiresHybrid) {
			t.Fatalf("critical/unknown class %d was not rejected on classical profile: %v", class, err)
		}
		if err := ValidateMessageProfile(class, ProfileHybrid); err != nil {
			t.Fatalf("critical class %d rejected on hybrid profile: %v", class, err)
		}
	}
}

func TestMessageClassTLSConfigDefaultsUnknownToHybrid(t *testing.T) {
	config, profile, err := NewTLS13ConfigForMessageClass(nil, 255)
	if err != nil {
		t.Fatal(err)
	}
	if profile != ProfileHybrid || len(config.CurvePreferences) != 1 || config.CurvePreferences[0] != tls.X25519MLKEM768 {
		t.Fatal("unknown message class did not default to strict hybrid TLS")
	}
}

func TestNewTLS13ConfigRejectsUnknownProfile(t *testing.T) {
	if _, err := NewTLS13Config(nil, 255); err == nil {
		t.Fatal("unknown transport profile was accepted")
	}
}
