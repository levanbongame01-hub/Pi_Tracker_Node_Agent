// Package pinodeadapter defines the trusted internal contract for Pi Node observations.
//
// This package deliberately contains no network client or Docker integration.
// A concrete source may be added only after its read-only behavior is verified.
package pinodeadapter

import (
	"context"
	"errors"
	"fmt"
	"time"
)

type MetricStatus string

const (
	MetricAvailable   MetricStatus = "available"
	MetricUnavailable MetricStatus = "unavailable"
)

type UnavailableReason string

const (
	ReasonSourceNotConfigured UnavailableReason = "source_not_configured"
	ReasonMetricNotSupported  UnavailableReason = "metric_not_supported"
	ReasonPermissionDenied    UnavailableReason = "permission_denied"
	ReasonSourceUnreachable   UnavailableReason = "source_unreachable"
	ReasonNotReported         UnavailableReason = "not_reported"
)

type SourceKind string

const (
	SourceNone             SourceKind = "none"
	SourceVerifiedReadOnly SourceKind = "verified_read_only_api"
)

type Metric[T any] struct {
	Status     MetricStatus      `json:"status"`
	Value      *T                `json:"value,omitempty"`
	Unit       string            `json:"unit,omitempty"`
	ObservedAt time.Time         `json:"observed_at,omitempty"`
	Reason     UnavailableReason `json:"reason,omitempty"`
}

type PortProtocol string

const (
	ProtocolTCP PortProtocol = "tcp"
	ProtocolUDP PortProtocol = "udp"
)

type PortObservation struct {
	Protocol  PortProtocol `json:"protocol"`
	Port      uint16       `json:"port"`
	Reachable bool         `json:"reachable"`
}

type Snapshot struct {
	CollectedAt  time.Time                 `json:"collected_at"`
	Source       SourceKind                `json:"source"`
	LocalBlock   Metric[uint64]            `json:"local_block"`
	NetworkBlock Metric[uint64]            `json:"network_block"`
	SyncLag      Metric[time.Duration]     `json:"sync_lag"`
	MemoryBytes  Metric[uint64]            `json:"memory_bytes"`
	Uptime       Metric[time.Duration]     `json:"uptime"`
	ServicePorts Metric[[]PortObservation] `json:"service_ports"`
}

// Adapter retrieves a point-in-time snapshot from an explicitly approved source.
// Implementations must not perform control or mutation operations against Pi Node.
type Adapter interface {
	Collect(ctx context.Context) (Snapshot, error)
}

// UnavailableAdapter is used until a verified, explicitly configured read-only
// source exists. It never probes the host or Pi Node and performs no I/O.
type UnavailableAdapter struct{}

func (UnavailableAdapter) Collect(ctx context.Context) (Snapshot, error) {
	if err := ctx.Err(); err != nil {
		return Snapshot{}, err
	}
	now := time.Now().UTC()
	snapshot := Snapshot{
		CollectedAt:  now,
		Source:       SourceNone,
		LocalBlock:   unavailableMetric[uint64](),
		NetworkBlock: unavailableMetric[uint64](),
		SyncLag:      unavailableMetric[time.Duration](),
		MemoryBytes:  unavailableMetric[uint64](),
		Uptime:       unavailableMetric[time.Duration](),
		ServicePorts: unavailableMetric[[]PortObservation](),
	}
	return snapshot, ValidateSnapshot(snapshot)
}

func unavailableMetric[T any]() Metric[T] {
	return Metric[T]{Status: MetricUnavailable, Reason: ReasonSourceNotConfigured}
}

// ValidateSnapshot rejects ambiguous or internally inconsistent observations.
// Unavailable metrics must never carry a value that could be mistaken for real data.
func ValidateSnapshot(snapshot Snapshot) error {
	if snapshot.CollectedAt.IsZero() {
		return errors.New("snapshot collection time is required")
	}
	if snapshot.Source != SourceNone && snapshot.Source != SourceVerifiedReadOnly {
		return fmt.Errorf("unsupported observation source %q", snapshot.Source)
	}

	metrics := []struct {
		name string
		err  error
	}{
		{"local_block", validateMetric(snapshot.LocalBlock, snapshot.Source)},
		{"network_block", validateMetric(snapshot.NetworkBlock, snapshot.Source)},
		{"sync_lag", validateMetric(snapshot.SyncLag, snapshot.Source)},
		{"memory_bytes", validateMetric(snapshot.MemoryBytes, snapshot.Source)},
		{"uptime", validateMetric(snapshot.Uptime, snapshot.Source)},
		{"service_ports", validateMetric(snapshot.ServicePorts, snapshot.Source)},
	}
	for _, metric := range metrics {
		if metric.err != nil {
			return fmt.Errorf("%s: %w", metric.name, metric.err)
		}
	}

	if snapshot.SyncLag.Status == MetricAvailable && *snapshot.SyncLag.Value < 0 {
		return errors.New("sync lag cannot be negative")
	}
	if snapshot.Uptime.Status == MetricAvailable && *snapshot.Uptime.Value < 0 {
		return errors.New("uptime cannot be negative")
	}
	if snapshot.ServicePorts.Status == MetricAvailable {
		seen := make(map[string]struct{}, len(*snapshot.ServicePorts.Value))
		for _, port := range *snapshot.ServicePorts.Value {
			if port.Port == 0 {
				return errors.New("service port must be between 1 and 65535")
			}
			if port.Protocol != ProtocolTCP && port.Protocol != ProtocolUDP {
				return fmt.Errorf("unsupported service port protocol %q", port.Protocol)
			}
			key := fmt.Sprintf("%s/%d", port.Protocol, port.Port)
			if _, exists := seen[key]; exists {
				return fmt.Errorf("duplicate service port observation %s", key)
			}
			seen[key] = struct{}{}
		}
	}
	return nil
}

func validateMetric[T any](metric Metric[T], source SourceKind) error {
	switch metric.Status {
	case MetricAvailable:
		if metric.Value == nil {
			return errors.New("available metric must contain a value")
		}
		if metric.ObservedAt.IsZero() {
			return errors.New("available metric must include observation time")
		}
		if metric.Reason != "" {
			return errors.New("available metric must not include an unavailable reason")
		}
		if source != SourceVerifiedReadOnly {
			return errors.New("available metric requires a verified read-only source")
		}
	case MetricUnavailable:
		if metric.Value != nil {
			return errors.New("unavailable metric must not contain a value")
		}
		if metric.ObservedAt.IsZero() == false {
			return errors.New("unavailable metric must not claim an observation time")
		}
		switch metric.Reason {
		case ReasonSourceNotConfigured, ReasonMetricNotSupported, ReasonPermissionDenied, ReasonSourceUnreachable, ReasonNotReported:
		default:
			return fmt.Errorf("invalid unavailable reason %q", metric.Reason)
		}
	default:
		return fmt.Errorf("invalid metric status %q", metric.Status)
	}
	return nil
}
