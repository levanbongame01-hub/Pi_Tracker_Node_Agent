package config

import (
	"path/filepath"
	"testing"
	"time"
)

func TestLoadFromLookupDefaults(t *testing.T) {
	cfg, err := LoadFromLookup(func(string) (string, bool) { return "", false })
	if err != nil {
		t.Fatalf("LoadFromLookup() error = %v", err)
	}
	if cfg.LogLevel != "info" || cfg.DataDir != defaultDataDir || cfg.KeysDir != defaultKeysDir {
		t.Fatalf("unexpected defaults: %+v", cfg)
	}
	if cfg.HorizonEndpoint != "" || cfg.HorizonPollInterval != time.Minute {
		t.Fatalf("unexpected Horizon defaults: %+v", cfg)
	}
}

func TestLoadFromLookupNormalizesLogLevelAndPaths(t *testing.T) {
	cfg, err := LoadFromLookup(func(key string) (string, bool) {
		switch key {
		case "PI_AGENT_LOG_LEVEL":
			return " DEBUG ", true
		case "PI_AGENT_DATA_DIR":
			return " /custom/data ", true
		case "PI_AGENT_KEYS_DIR":
			return " /custom/keys ", true
		case "PI_AGENT_HORIZON_ENDPOINT":
			return " http://host.docker.internal:31401/ ", true
		case "PI_AGENT_HORIZON_POLL_INTERVAL":
			return " 2m ", true
		default:
			return "", false
		}
	})
	if err != nil {
		t.Fatalf("LoadFromLookup() error = %v", err)
	}
	if cfg.LogLevel != "debug" || cfg.DataDir != "/custom/data" || cfg.KeysDir != "/custom/keys" {
		t.Fatalf("unexpected normalized config: %+v", cfg)
	}
	if cfg.HorizonEndpoint != "http://host.docker.internal:31401/" || cfg.HorizonPollInterval != 2*time.Minute {
		t.Fatalf("unexpected Horizon config: %+v", cfg)
	}
}

func TestLoadFromLookupRejectsInvalidLogLevel(t *testing.T) {
	_, err := LoadFromLookup(func(key string) (string, bool) {
		if key == "PI_AGENT_LOG_LEVEL" {
			return "verbose", true
		}
		return "", false
	})
	if err == nil {
		t.Fatal("LoadFromLookup() expected validation error")
	}
}

func TestLoadFromLookupRejectsInvalidHorizonPollInterval(t *testing.T) {
	_, err := LoadFromLookup(func(key string) (string, bool) {
		if key == "PI_AGENT_HORIZON_POLL_INTERVAL" {
			return "often", true
		}
		return "", false
	})
	if err == nil {
		t.Fatal("LoadFromLookup() expected invalid poll interval error")
	}
}

func TestLoadFromLookupRejectsTooFrequentHorizonPolling(t *testing.T) {
	_, err := LoadFromLookup(func(key string) (string, bool) {
		if key == "PI_AGENT_HORIZON_POLL_INTERVAL" {
			return "5s", true
		}
		return "", false
	})
	if err == nil {
		t.Fatal("LoadFromLookup() accepted a poll interval below the minimum")
	}
}

func TestValidateRejectsOverlappingStoragePaths(t *testing.T) {
	base := t.TempDir()
	cfg := Config{
		LogLevel:            "info",
		DataDir:             filepath.Join(base, "storage"),
		KeysDir:              filepath.Join(base, "storage", "keys"),
		HorizonPollInterval: defaultHorizonPollInterval,
	}
	if err := cfg.Validate(); err == nil {
		t.Fatal("Validate() accepted overlapping storage paths")
	}
}
