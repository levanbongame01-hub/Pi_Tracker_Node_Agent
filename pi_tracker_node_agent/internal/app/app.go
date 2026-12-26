package app

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/levanbongame01-hub/Pi_Tracker_Node_Agent/pi_tracker_node_agent/internal/identity"
	"github.com/levanbongame01-hub/Pi_Tracker_Node_Agent/pi_tracker_node_agent/internal/pinodeadapter"
)

const minimumPiNodePollInterval = 30 * time.Second

// App owns the Agent process lifecycle and its in-memory identity handle.
type App struct {
	logger              *slog.Logger
	dataDir             string
	keysDir             string
	identity            *identity.Identity
	piNodeAdapter       pinodeadapter.Adapter
	piNodePollInterval  time.Duration
}

func New(logger *slog.Logger, dataDir, keysDir string) *App {
	if logger == nil {
		logger = slog.Default()
	}
	return &App{
		logger:             logger,
		dataDir:            dataDir,
		keysDir:             keysDir,
		piNodePollInterval: time.Minute,
	}
}

// NewWithPiNodeMonitoring enables local Horizon monitoring only when an endpoint
// is explicitly configured. An empty endpoint leaves all network access disabled.
func NewWithPiNodeMonitoring(logger *slog.Logger, dataDir, keysDir, horizonEndpoint string, pollInterval time.Duration) (*App, error) {
	instance := New(logger, dataDir, keysDir)
	if horizonEndpoint == "" {
		return instance, nil
	}
	if pollInterval < minimumPiNodePollInterval {
		return nil, fmt.Errorf("Pi Node polling interval must be at least %s", minimumPiNodePollInterval)
	}
	adapter, err := pinodeadapter.NewHorizonAdapter(horizonEndpoint)
	if err != nil {
		return nil, fmt.Errorf("configure read-only Horizon adapter: %w", err)
	}
	instance.piNodeAdapter = adapter
	instance.piNodePollInterval = pollInterval
	return instance, nil
}

// Run initializes persistent identity before entering the service lifecycle.
func (a *App) Run(ctx context.Context) error {
	agentIdentity, err := identity.Initialize(a.dataDir, a.keysDir)
	if err != nil {
		return fmt.Errorf("initialize Agent identity: %w", err)
	}
	a.identity = agentIdentity
	a.logger.Info("agent_identity_ready",
		"agent_id", agentIdentity.AgentID(),
		"public_key_sha256", agentIdentity.PublicKeyFingerprint(),
	)

	a.logger.Info("agent_started")
	if a.piNodeAdapter == nil {
		a.logger.Info("pinode_monitoring_disabled", "reason", "endpoint_not_configured")
		<-ctx.Done()
	} else {
		a.logger.Info("pinode_monitoring_enabled", "poll_interval", a.piNodePollInterval.String())
		a.runPiNodeMonitor(ctx)
	}

	a.logger.Info("agent_stopping")
	a.logger.Info("agent_stopped")
	return nil
}

func (a *App) runPiNodeMonitor(ctx context.Context) {
	ticker := time.NewTicker(a.piNodePollInterval)
	defer ticker.Stop()

	a.collectPiNodeSnapshot(ctx)
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			a.collectPiNodeSnapshot(ctx)
		}
	}
}

func (a *App) collectPiNodeSnapshot(ctx context.Context) {
	if ctx.Err() != nil {
		return
	}
	snapshot, err := a.piNodeAdapter.Collect(ctx)
	if err != nil {
		if ctx.Err() == nil {
			a.logger.Warn("pinode_status_collection_failed", "error", err)
		}
		return
	}
	a.logger.Info("pinode_status_snapshot", "snapshot", snapshot)
}
