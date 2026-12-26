package app

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/levanbongame01-hub/Pi_Tracker_Node_Agent/pi_tracker_node_agent/internal/identity"
)

// App owns the Agent process lifecycle and its in-memory identity handle.
type App struct {
	logger   *slog.Logger
	dataDir  string
	keysDir  string
	identity *identity.Identity
}

func New(logger *slog.Logger, dataDir, keysDir string) *App {
	if logger == nil {
		logger = slog.Default()
	}
	return &App{logger: logger, dataDir: dataDir, keysDir: keysDir}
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
	<-ctx.Done()

	a.logger.Info("agent_stopping")
	a.logger.Info("agent_stopped")
	return nil
}
