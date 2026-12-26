// Package securetransport provides strict post-quantum TLS configuration.
package securetransport

import (
	"crypto/tls"
	"errors"
)

var (
	ErrPostQuantumKeyExchangeRequired = errors.New("TLS connection did not negotiate X25519MLKEM768")
	ErrClassicalKeyExchangeRequired   = errors.New("TLS connection did not negotiate classical X25519")
	ErrDynamicTLSConfigUnsupported    = errors.New("dynamic GetConfigForClient must be wrapped with the selected transport policy")
	)

type Profile uint8

const (
	ProfileHybrid Profile = iota + 1
	ProfileClassical
)

type MessageClass uint8

const (
	MessageIdentityCertificate MessageClass = iota + 1
	MessageServiceCertificate
	MessageRingConsensus
	MessageAuthorization
	MessageHeartbeat
	MessageStatusSignal
	MessageTelemetry
)

// RequiredProfile returns the default transport profile. The trust level of a
// signed object is independent of the channel carrying it: Master-rooted
// evidence must be verified with ML-DSA even when transported over classical
// TLS. Ordinary Agent-to-Agent and Agent-to-user communication uses TLS 1.3
// with classical X25519. Hybrid TLS remains available as an explicit option
// for a separately approved confidentiality requirement.
func RequiredProfile(_ MessageClass) Profile {
	return ProfileClassical
}

// ValidateMessageProfile validates only the selected transport profile.
// It deliberately does not decide whether a signed object is trustworthy.
// Callers must independently verify every Master-rooted certificate/evidence
// with the required post-quantum signature chain before using it. The message
// class must come from the decoded protocol type, not a peer-selected label.
func ValidateMessageProfile(_ MessageClass, profile Profile) error {
	if profile != ProfileHybrid && profile != ProfileClassical {
		return errors.New("unknown transport security profile")
	}
	return nil
}

// NewTLS13ConfigForMessageClass chooses the minimum approved transport profile.
// A connection is dedicated to its profile; callers must validate every
// decoded message with ValidateMessageProfile before processing it.
func NewTLS13ConfigForMessageClass(base *tls.Config, class MessageClass) (*tls.Config, Profile, error) {
	profile := RequiredProfile(class)
	config, err := NewTLS13Config(base, profile)
	return config, profile, err
}

// NewTLS13Config returns a TLS 1.3 config for an explicit security profile.
func NewTLS13Config(base *tls.Config, profile Profile) (*tls.Config, error) {
	switch profile {
	case ProfileHybrid:
		return NewStrictTLS13Config(base)
	case ProfileClassical:
		return NewClassicalTLS13Config(base)
	default:
		return nil, errors.New("unknown transport security profile")
	}
}

// NewClassicalTLS13Config is the normal transport profile for Agent-to-Agent
// and Agent-to-user communication. It requires TLS 1.3, authenticated peers
// and X25519, but does not provide post-quantum confidentiality. The contents
// of Master-rooted certificates/evidence still require independent PQ signature
// verification; transport choice never weakens that object-level requirement.
func NewClassicalTLS13Config(base *tls.Config) (*tls.Config, error) {
	if base == nil {
		base = &tls.Config{}
	}
	if base.GetConfigForClient != nil {
		return nil, ErrDynamicTLSConfigUnsupported
	}
	config := base.Clone()
	config.MinVersion = tls.VersionTLS13
	config.MaxVersion = tls.VersionTLS13
	config.CurvePreferences = []tls.CurveID{tls.X25519}
	previousVerifyConnection := config.VerifyConnection
	config.VerifyConnection = func(state tls.ConnectionState) error {
		if state.Version != tls.VersionTLS13 || state.CurveID != tls.X25519 {
			return ErrClassicalKeyExchangeRequired
		}
		if previousVerifyConnection != nil {
			return previousVerifyConnection(state)
		}
		return nil
	}
	return config, nil
}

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
