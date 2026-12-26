package config

import (
	"fmt"
	"os"
	"strings"
)

const defaultLogLevel = "info"

// Config contains non-secret runtime settings for the Agent foundation.
type Config struct {
	LogLevel string
}

// Load reads supported settings from the process environment.
func Load() (Config, error) {
	return LoadFromLookup(os.LookupEnv)
}

// LoadFromLookup makes configuration parsing deterministic and testable.
func LoadFromLookup(lookup func(string) (string, bool)) (Config, error) {
	level := defaultLogLevel
	if value, ok := lookup("PI_AGENT_LOG_LEVEL"); ok && strings.TrimSpace(value) != "" {
		level = strings.ToLower(strings.TrimSpace(value))
	}

	cfg := Config{LogLevel: level}
	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

// Validate checks settings before the application starts.
func (c Config) Validate() error {
	switch c.LogLevel {
	case "debug", "info", "warn", "error":
		return nil
	default:
		return fmt.Errorf("invalid PI_AGENT_LOG_LEVEL %q: expected debug, info, warn, or error", c.LogLevel)
	}
}
