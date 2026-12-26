package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	defaultLogLevel = "info"
	defaultDataDir  = "/var/lib/pi-node-agent/data"
	defaultKeysDir  = "/var/lib/pi-node-agent/keys"
)

// Config contains non-secret runtime settings for the Agent.
type Config struct {
	LogLevel string
	DataDir  string
	KeysDir  string
}

// Load reads supported settings from the process environment.
func Load() (Config, error) {
	return LoadFromLookup(os.LookupEnv)
}

// LoadFromLookup makes configuration parsing deterministic and testable.
func LoadFromLookup(lookup func(string) (string, bool)) (Config, error) {
	level := readSetting(lookup, "PI_AGENT_LOG_LEVEL", defaultLogLevel)
	dataDir := readSetting(lookup, "PI_AGENT_DATA_DIR", defaultDataDir)
	keysDir := readSetting(lookup, "PI_AGENT_KEYS_DIR", defaultKeysDir)

	cfg := Config{
		LogLevel: strings.ToLower(level),
		DataDir:  dataDir,
		KeysDir:  keysDir,
	}
	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func readSetting(lookup func(string) (string, bool), key, fallback string) string {
	if value, ok := lookup(key); ok && strings.TrimSpace(value) != "" {
		return strings.TrimSpace(value)
	}
	return fallback
}

// Validate checks settings before the application starts.
func (c Config) Validate() error {
	switch c.LogLevel {
	case "debug", "info", "warn", "error":
	default:
		return fmt.Errorf("invalid PI_AGENT_LOG_LEVEL %q: expected debug, info, warn, or error", c.LogLevel)
	}
	if c.DataDir == "" || c.KeysDir == "" {
		return fmt.Errorf("Agent data and keys directories are required")
	}
	dataDir, err := filepath.Abs(c.DataDir)
	if err != nil {
		return fmt.Errorf("invalid PI_AGENT_DATA_DIR: %w", err)
	}
	keysDir, err := filepath.Abs(c.KeysDir)
	if err != nil {
		return fmt.Errorf("invalid PI_AGENT_KEYS_DIR: %w", err)
	}
	if dataDir == keysDir || isWithin(dataDir, keysDir) || isWithin(keysDir, dataDir) {
		return fmt.Errorf("Agent data and keys directories must be separate and non-overlapping")
	}
	return nil
}

func isWithin(parent, child string) bool {
	rel, err := filepath.Rel(parent, child)
	return err == nil && (rel == "." || (rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))))
}
