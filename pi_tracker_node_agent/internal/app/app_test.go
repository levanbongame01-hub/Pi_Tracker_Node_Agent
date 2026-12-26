package app

import (
	"context"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestNewWithPiNodeMonitoringIsDisabledWithoutEndpoint(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	instance, err := NewWithPiNodeMonitoring(logger, "/tmp/data", "/tmp/keys", "", time.Minute)
	if err != nil {
		t.Fatalf("NewWithPiNodeMonitoring() error = %v", err)
	}
	if instance.piNodeAdapter != nil {
		t.Fatal("Pi Node monitoring must remain disabled without an explicit endpoint")
	}
}

func TestNewWithPiNodeMonitoringAcceptsExplicitHostGateway(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	instance, err := NewWithPiNodeMonitoring(logger, "/tmp/data", "/tmp/keys", "http://host.docker.internal:31401/", time.Minute)
	if err != nil {
		t.Fatalf("NewWithPiNodeMonitoring() error = %v", err)
	}
	if instance.piNodeAdapter == nil {
		t.Fatal("Pi Node adapter was not configured")
	}
}

func TestNewWithPiNodeMonitoringRejectsUnapprovedEndpoint(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	if _, err := NewWithPiNodeMonitoring(logger, "/tmp/data", "/tmp/keys", "http://127.0.0.1:31401/", time.Minute); err == nil {
		t.Fatal("NewWithPiNodeMonitoring() accepted an unapproved endpoint")
	}
}

func TestNewWithPiNodeMonitoringRejectsFrequentPolling(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	if _, err := NewWithPiNodeMonitoring(logger, "/tmp/data", "/tmp/keys", "http://host.docker.internal:31401/", 5*time.Second); err == nil {
		t.Fatal("NewWithPiNodeMonitoring() accepted a poll interval below the minimum")
	}
}

func TestRunStopsWhenContextIsCancelled(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	root := t.TempDir()
	instance := New(logger, filepath.Join(root, "data"), filepath.Join(root, "keys"))

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- instance.Run(ctx) }()
	cancel()

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("Run() error = %v", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("Run() did not stop after context cancellation")
	}
}

func TestRunFailsClosedWhenExistingIdentityIsDamaged(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	root := t.TempDir()
	dataDir := filepath.Join(root, "data")
	keysDir := filepath.Join(root, "keys")
	instance := New(logger, dataDir, keysDir)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := instance.Run(ctx); err != nil {
		t.Fatalf("first Run() error = %v", err)
	}
	if err := os.Remove(filepath.Join(dataDir, "agent-id")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dataDir, "leftover"), []byte("data"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := instance.Run(context.Background()); err == nil {
		t.Fatal("Run() unexpectedly replaced damaged identity metadata")
	}
}
