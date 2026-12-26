package pinodeadapter

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	horizonRequestTimeout = 5 * time.Second
	maxHorizonBodyBytes   = 1 << 20
	horizonHostGateway    = "host.docker.internal"
)

// HorizonAdapter reads the public Horizon root endpoint through Docker Desktop's
// host gateway. It never contacts Stellar Core's administrative HTTP interface.
type HorizonAdapter struct {
	endpoint *url.URL
	client   *http.Client
}

type horizonRootResponse struct {
	CoreLatestLedger    *uint64 `json:"core_latest_ledger"`
	IngestLatestLedger  *uint64 `json:"ingest_latest_ledger"`
	HistoryLatestLedger *uint64 `json:"history_latest_ledger"`
}

// NewHorizonAdapter creates a disabled-by-default, narrowly scoped Horizon reader.
// The only accepted target is the Docker Desktop host gateway with an explicit port.
func NewHorizonAdapter(endpoint string) (*HorizonAdapter, error) {
	parsed, err := parseHorizonEndpoint(endpoint)
	if err != nil {
		return nil, err
	}
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.Proxy = nil
	client := &http.Client{
		Transport: transport,
		Timeout:   horizonRequestTimeout,
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	return newHorizonAdapter(parsed, client), nil
}

func parseHorizonEndpoint(raw string) (*url.URL, error) {
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return nil, fmt.Errorf("invalid Horizon endpoint")
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return nil, errors.New("Horizon endpoint must use HTTP or HTTPS")
	}
	if parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" {
		return nil, errors.New("Horizon endpoint must not contain credentials, query, or fragment")
	}
	if !strings.EqualFold(parsed.Hostname(), horizonHostGateway) {
		return nil, fmt.Errorf("Horizon endpoint host must be %s", horizonHostGateway)
	}
	if parsed.Path != "" && parsed.Path != "/" {
		return nil, errors.New("Horizon endpoint path must be the root path")
	}
	port := parsed.Port()
	if port == "" {
		return nil, errors.New("Horizon endpoint must specify an explicit port")
	}
	portNumber, err := strconv.Atoi(port)
	if err != nil || portNumber < 1 || portNumber > 65535 {
		return nil, errors.New("Horizon endpoint port is invalid")
	}
	parsed.Path = "/"
	parsed.RawPath = ""
	return parsed, nil
}

func newHorizonAdapter(endpoint *url.URL, client *http.Client) *HorizonAdapter {
	return &HorizonAdapter{endpoint: endpoint, client: client}
}

// Collect performs exactly one GET to the configured Horizon root endpoint.
func (a *HorizonAdapter) Collect(ctx context.Context) (Snapshot, error) {
	if err := ctx.Err(); err != nil {
		return Snapshot{}, err
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, a.endpoint.String(), nil)
	if err != nil {
		return Snapshot{}, fmt.Errorf("create Horizon request: %w", err)
	}
	request.Header.Set("Accept", "application/json")

	response, err := a.client.Do(request)
	if err != nil {
		return Snapshot{}, fmt.Errorf("request Horizon status: %w", err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return Snapshot{}, fmt.Errorf("Horizon status endpoint returned HTTP %d", response.StatusCode)
	}
	mediaType := strings.ToLower(strings.TrimSpace(strings.Split(response.Header.Get("Content-Type"), ";")[0]))
	if mediaType != "application/json" {
		return Snapshot{}, errors.New("Horizon status endpoint did not return application/json")
	}

	body, err := io.ReadAll(io.LimitReader(response.Body, maxHorizonBodyBytes+1))
	if err != nil {
		return Snapshot{}, fmt.Errorf("read Horizon status response: %w", err)
	}
	if len(body) > maxHorizonBodyBytes {
		return Snapshot{}, errors.New("Horizon status response exceeded the size limit")
	}

	var status horizonRootResponse
	if err := json.Unmarshal(body, &status); err != nil {
		return Snapshot{}, fmt.Errorf("decode Horizon status response: %w", err)
	}
	if status.CoreLatestLedger == nil || status.IngestLatestLedger == nil {
		return Snapshot{}, errors.New("Horizon status response is missing required ledger fields")
	}

	now := time.Now().UTC()
	localBlock := *status.CoreLatestLedger
	lag := absoluteDifference(*status.CoreLatestLedger, *status.IngestLatestLedger)
	snapshot := Snapshot{
		CollectedAt:  now,
		Source:       SourceVerifiedReadOnly,
		LocalBlock:   Metric[uint64]{Status: MetricAvailable, Value: &localBlock, ObservedAt: now},
		NetworkBlock: unavailableMetric[uint64](),
		SyncLag:      Metric[uint64]{Status: MetricAvailable, Value: &lag, Unit: "ledgers", ObservedAt: now},
		MemoryBytes:  unavailableMetric[uint64](),
		Uptime:       unavailableMetric[time.Duration](),
		ServicePorts: unavailableMetric[[]PortObservation](),
	}
	snapshot.NetworkBlock.Reason = ReasonMetricNotSupported
	snapshot.MemoryBytes.Reason = ReasonMetricNotSupported
	snapshot.Uptime.Reason = ReasonMetricNotSupported
	snapshot.ServicePorts.Reason = ReasonMetricNotSupported

	if err := ValidateSnapshot(snapshot); err != nil {
		return Snapshot{}, fmt.Errorf("validate Horizon snapshot: %w", err)
	}
	return snapshot, nil
}

func absoluteDifference(left, right uint64) uint64 {
	if left >= right {
		return left - right
	}
	return right - left
}
