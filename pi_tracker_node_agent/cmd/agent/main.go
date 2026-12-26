package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/levanbongame01-hub/Pi_Tracker_Node_Agent/pi_tracker_node_agent/internal/app"
	"github.com/levanbongame01-hub/Pi_Tracker_Node_Agent/pi_tracker_node_agent/internal/config"
	"github.com/levanbongame01-hub/Pi_Tracker_Node_Agent/pi_tracker_node_agent/internal/logger"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("configuration_invalid", "error", err)
		os.Exit(2)
	}

	log, err := logger.New(cfg.LogLevel)
	if err != nil {
		slog.Error("logger_initialization_failed", "error", err)
		os.Exit(2)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	instance, err := app.NewWithPiNodeMonitoring(log, cfg.DataDir, cfg.KeysDir, cfg.HorizonEndpoint, cfg.HorizonPollInterval)
	if err != nil {
		log.Error("agent_configuration_invalid", "error", err)
		os.Exit(2)
	}
	if err := instance.Run(ctx); err != nil {
		log.Error("agent_stopped_with_error", "error", err)
		os.Exit(1)
	}
}
