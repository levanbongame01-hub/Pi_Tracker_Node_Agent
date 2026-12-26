package app

import (
	"context"
	"log/slog"
	"time"
)

// App owns the Agent process lifecycle. Network and service modules are added
// in later, separately tested work items.
type App struct {
	logger *slog.Logger
}

func New(logger *slog.Logger) *App {
	if logger == nil {
		logger = slog.Default()
	}
	return &App{logger: logger}
}

// Run stays alive until its context is cancelled, then completes shutdown.
func (a *App) Run(ctx context.Context) error {
	a.logger.Info("agent_started")
	<-ctx.Done()

	a.logger.Info("agent_stopping")
	// Give log handlers a brief opportunity to flush before the process exits.
	time.Sleep(10 * time.Millisecond)
	a.logger.Info("agent_stopped")
	return nil
}
