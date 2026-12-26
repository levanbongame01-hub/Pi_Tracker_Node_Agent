package pinodeadapter

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestNewHorizonAdapterRestrictsEndpoint(t *testing.T) {
	valid := []string{
		"http://host.docker.internal:31401/",
		"https://host.docker.internal:31401",
	}
	for _, endpoint := range valid {
		if _, err := NewHorizonAdapter(endpoint); err != nil {
			t.Errorf("NewHorizonAdapter(%q) error = %v", endpoint, err)
		}
	}

	invalid := []string{
		"http://example.com:31401/",
		"http://127.0.0.1:31401/",
		"http://host.docker.internal/",
		"http://user:secret@host.docker.internal:31401/",
		"http://host.docker.internal:31401/admin",
		"http://host.docker.internal:31401/?token=x",
		"ftp://host.docker.internal:31401/",
	}
	for _, endpoint := range invalid {
		if _, err := NewHorizonAdapter(endpoint); err == nil {
			t.Errorf("NewHorizonAdapter(%q) unexpectedly succeeded", endpoint)
		}
	}
}

func TestNewHorizonAdapterBypassesEnvironmentProxies(t *testing.T) {
	adapter, err := NewHorizonAdapter("http://host.docker.internal:31401/")
	if err != nil {
		t.Fatalf("NewHorizonAdapter() error = %v", err)
	}
	transport, ok := adapter.client.Transport.(*http.Transport)
	if !ok {
		t.Fatalf("transport type = %T, want *http.Transport", adapter.client.Transport)
	}
	if transport.Proxy != nil {
		t.Fatal("local Horizon requests must not use environment proxies")
	}
}

func TestHorizonAdapterCollectsReadOnlyStatus(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %q, want GET", r.Method)
		}
		if r.URL.Path != "/" {
			t.Errorf("path = %q, want /", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_, _ = w.Write([]byte(`{"core_latest_ledger":120,"ingest_latest_ledger":117,"history_latest_ledger":119}`))
	}))
	defer server.Close()

	adapter := testHorizonAdapter(t, server.URL, server.Client())
	snapshot, err := adapter.Collect(context.Background())
	if err != nil {
		t.Fatalf("Collect() error = %v", err)
	}
	if snapshot.Source != SourceVerifiedReadOnly {
		t.Fatalf("source = %q, want verified read-only", snapshot.Source)
	}
	if snapshot.LocalBlock.Status != MetricAvailable || *snapshot.LocalBlock.Value != 120 {
		t.Fatalf("local block = %+v, want 120", snapshot.LocalBlock)
	}
	if snapshot.SyncLag.Status != MetricAvailable || *snapshot.SyncLag.Value != 3 {
		t.Fatalf("sync lag = %+v, want 3", snapshot.SyncLag)
	}
	if snapshot.NetworkBlock.Status != MetricUnavailable || snapshot.NetworkBlock.Reason != ReasonMetricNotSupported {
		t.Fatalf("network block should remain unavailable: %+v", snapshot.NetworkBlock)
	}
	if snapshot.MemoryBytes.Status != MetricUnavailable || snapshot.Uptime.Status != MetricUnavailable {
		t.Fatal("Horizon must not fabricate container RAM or uptime metrics")
	}
}

func TestHorizonAdapterUsesAbsoluteSyncLag(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"core_latest_ledger":10,"ingest_latest_ledger":14}`))
	}))
	defer server.Close()

	snapshot, err := testHorizonAdapter(t, server.URL, server.Client()).Collect(context.Background())
	if err != nil {
		t.Fatalf("Collect() error = %v", err)
	}
	if got := *snapshot.SyncLag.Value; got != 4 {
		t.Fatalf("sync lag = %v, want 4", got)
	}
}

func TestHorizonAdapterRejectsNonSuccessAndNonJSONResponses(t *testing.T) {
	tests := []struct {
		name        string
		status      int
		contentType string
		body        string
	}{
		{"http error", http.StatusForbidden, "application/json", "{}"},
		{"html response", http.StatusOK, "text/html", "<html/>"},
		{"missing fields", http.StatusOK, "application/json", "{}"},
		{"invalid json", http.StatusOK, "application/json", "{"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", test.contentType)
				w.WriteHeader(test.status)
				_, _ = w.Write([]byte(test.body))
			}))
			defer server.Close()
			if _, err := testHorizonAdapter(t, server.URL, server.Client()).Collect(context.Background()); err == nil {
				t.Fatal("Collect() unexpectedly succeeded")
			}
		})
	}
}

func TestHorizonAdapterDoesNotFollowRedirects(t *testing.T) {
	targetCalled := false
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		targetCalled = true
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"core_latest_ledger":1,"ingest_latest_ledger":1}`))
	}))
	defer target.Close()

	redirect := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Location", target.URL)
		w.WriteHeader(http.StatusFound)
	}))
	defer redirect.Close()

	client := redirect.Client()
	client.CheckRedirect = func(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse }
	if _, err := testHorizonAdapter(t, redirect.URL, client).Collect(context.Background()); err == nil {
		t.Fatal("Collect() unexpectedly accepted a redirect")
	}
	if targetCalled {
		t.Fatal("Horizon adapter followed a redirect to another host")
	}
}

func TestHorizonAdapterRejectsOversizedResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprint(w, `{"core_latest_ledger":1,"ingest_latest_ledger":1,"padding":"`+strings.Repeat("x", maxHorizonBodyBytes)+`"}`)
	}))
	defer server.Close()
	if _, err := testHorizonAdapter(t, server.URL, server.Client()).Collect(context.Background()); err == nil {
		t.Fatal("Collect() accepted oversized response")
	}
}

func TestHorizonAdapterHonorsCancelledContext(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		time.Sleep(100 * time.Millisecond)
	}))
	defer server.Close()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := testHorizonAdapter(t, server.URL, server.Client()).Collect(ctx); err == nil {
		t.Fatal("Collect() expected context cancellation")
	}
}

func testHorizonAdapter(t *testing.T, endpoint string, client *http.Client) *HorizonAdapter {
	t.Helper()
	parsed, err := url.Parse(endpoint)
	if err != nil {
		t.Fatal(err)
	}
	parsed.Path = "/"
	return newHorizonAdapter(parsed, client)
}
