package pinodeadapter

import (
	"context"
	"testing"
	"time"
)

func TestUnavailableAdapterReturnsExplicitUnavailableMetrics(t *testing.T) {
	snapshot, err := (UnavailableAdapter{}).Collect(context.Background())
	if err != nil {
		t.Fatalf("Collect() error = %v", err)
	}
	if err := ValidateSnapshot(snapshot); err != nil {
		t.Fatalf("ValidateSnapshot() error = %v", err)
	}
	if snapshot.Source != SourceNone {
		t.Fatalf("source = %q, want %q", snapshot.Source, SourceNone)
	}
	if snapshot.LocalBlock.Status != MetricUnavailable ||
		snapshot.NetworkBlock.Status != MetricUnavailable ||
		snapshot.SyncLag.Status != MetricUnavailable ||
		snapshot.MemoryBytes.Status != MetricUnavailable ||
		snapshot.Uptime.Status != MetricUnavailable ||
		snapshot.ServicePorts.Status != MetricUnavailable {
		t.Fatal("all metrics must be explicitly unavailable before a source is configured")
	}
	if snapshot.LocalBlock.Value != nil || snapshot.MemoryBytes.Value != nil {
		t.Fatal("unavailable metrics must not contain fabricated values")
	}
}

func TestUnavailableAdapterHonorsCancelledContextWithoutIO(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := (UnavailableAdapter{}).Collect(ctx); err == nil {
		t.Fatal("Collect() expected context cancellation error")
	}
}

func TestValidateSnapshotAcceptsVerifiedReadOnlyObservations(t *testing.T) {
	now := time.Now().UTC()
	localBlock := uint64(123)
	networkBlock := uint64(125)
	lag := uint64(2)
	memory := uint64(1024)
	uptime := time.Hour
	ports := []PortObservation{{Protocol: ProtocolTCP, Port: 31400, Reachable: true}}
	snapshot := Snapshot{
		CollectedAt:  now,
		Source:       SourceVerifiedReadOnly,
		LocalBlock:   availableMetric(localBlock, now),
		NetworkBlock: availableMetric(networkBlock, now),
		SyncLag:      Metric[uint64]{Status: MetricAvailable, Value: &lag, Unit: "ledgers", ObservedAt: now},
		MemoryBytes:  availableMetric(memory, now),
		Uptime:       availableMetric(uptime, now),
		ServicePorts: availableMetric(ports, now),
	}
	if err := ValidateSnapshot(snapshot); err != nil {
		t.Fatalf("ValidateSnapshot() error = %v", err)
	}
}

func TestValidateSnapshotRejectsAvailableMetricWithoutVerifiedSource(t *testing.T) {
	value := uint64(42)
	snapshot := Snapshot{
		CollectedAt: time.Now().UTC(),
		Source:      SourceNone,
		LocalBlock: Metric[uint64]{
			Status: MetricAvailable, Value: &value, ObservedAt: time.Now().UTC(),
		},
	}
	if err := ValidateSnapshot(snapshot); err == nil {
		t.Fatal("ValidateSnapshot() accepted a value without a verified source")
	}
}

func TestValidateSnapshotRejectsUnavailableMetricWithValue(t *testing.T) {
	value := uint64(42)
	snapshot := emptyUnavailableSnapshot()
	snapshot.LocalBlock.Value = &value
	if err := ValidateSnapshot(snapshot); err == nil {
		t.Fatal("ValidateSnapshot() accepted a value marked unavailable")
	}
}

func TestValidateSnapshotAcceptsZeroLedgerLag(t *testing.T) {
	lag := uint64(0)
	snapshot := emptyUnavailableSnapshot()
	snapshot.Source = SourceVerifiedReadOnly
	snapshot.SyncLag = Metric[uint64]{
		Status: MetricAvailable, Value: &lag, ObservedAt: time.Now().UTC(),
	}
	if err := ValidateSnapshot(snapshot); err != nil {
		t.Fatalf("ValidateSnapshot() rejected zero ledger lag: %v", err)
	}
}

func TestValidateSnapshotRejectsDuplicatePorts(t *testing.T) {
	ports := []PortObservation{
		{Protocol: ProtocolTCP, Port: 31400, Reachable: true},
		{Protocol: ProtocolTCP, Port: 31400, Reachable: false},
	}
	snapshot := emptyUnavailableSnapshot()
	snapshot.Source = SourceVerifiedReadOnly
	snapshot.ServicePorts = Metric[[]PortObservation]{
		Status: MetricAvailable, Value: &ports, ObservedAt: time.Now().UTC(),
	}
	if err := ValidateSnapshot(snapshot); err == nil {
		t.Fatal("ValidateSnapshot() accepted duplicate port observations")
	}
}

func availableMetric[T any](value T, observedAt time.Time) Metric[T] {
	return Metric[T]{Status: MetricAvailable, Value: &value, ObservedAt: observedAt}
}

func emptyUnavailableSnapshot() Snapshot {
	now := time.Now().UTC()
	return Snapshot{
		CollectedAt:  now,
		Source:       SourceNone,
		LocalBlock:   unavailableMetric[uint64](),
		NetworkBlock: unavailableMetric[uint64](),
		SyncLag:      unavailableMetric[uint64](),
		MemoryBytes:  unavailableMetric[uint64](),
		Uptime:       unavailableMetric[time.Duration](),
		ServicePorts: unavailableMetric[[]PortObservation](),
	}
}
