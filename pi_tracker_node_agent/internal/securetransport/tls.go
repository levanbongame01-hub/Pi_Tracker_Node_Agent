// Package securetransport provides strict post-quantum TLS configuration.
package securetransport

import (
	"crypto/tls"
	"errors"
)

var (
	ErrPostQuantumKeyExchangeRequired = errors.New("TLS connection did not negotiate X25519MLKEM768")
	ErrDynamicTLSConfigUnsupported    = errors.New("dynamic GetConfigForClient must be wrapped with the strict post-quantum policy")
)

// NewStrictTLS13Config clones base and requires the standardized
// X25519MLKEM768 hybrid key exchange for every TLS 1.3 connection.
// Use the returned config on both TLS clients and servers, including QUIC
// transports. Classical-only peers fail the handshake; there is no fallback.
func NewStrictTLS13Config(base *tls.Config) (*tls.Config, error) {
	if base == nil {
		base = &tls.Config{}
	}
	if base.GetConfigForClient != nil {
		return nil, ErrDynamicTLSConfigUnsupported
	}

	config := base.Clone()
	config.MinVersion = tls.VersionTLS13
	config.MaxVersion = tls.VersionTLS13
	config.CurvePreferences = []tls.CurveID{tls.X25519MLKEM768}

	previousVerifyConnection := config.VerifyConnection
	config.VerifyConnection = func(state tls.ConnectionState) error {
		if state.Version != tls.VersionTLS13 || state.CurveID != tls.X25519MLKEM768 {
			return ErrPostQuantumKeyExchangeRequired
		}
		if previousVerifyConnection != nil {
			return previousVerifyConnection(state)
		}
		return nil
	}
	return config, nil
}
