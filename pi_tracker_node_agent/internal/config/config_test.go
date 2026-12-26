package config

import (
	"path/filepath"
	"testing"
)

func TestLoadFromLookupDefaults(t *testing.T) {
	cfg, err := LoadFromLookup(func(string) (string, bool) { return "", false })
	if err != nil {
		t.Fatalf("LoadFromLookup() error = %v", err)
	}
	if cfg.LogLevel != "info" || cfg.DataDir != defaultDataDir || cfg.KeysDir != defaultKeysDir {
		t.Fatalf("unexpected defaults: %+v", cfg)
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
}

func TestLoadFromLookupRejectsInvalidLogLevel(t *testing.T) {
	_, err := LoadFromLookup(func(string) (string, bool) { return "verbose", true })
	if err == nil {
		t.Fatal("LoadFromLookup() expected validation error")
	}
}

func TestValidateRejectsOverlappingStoragePaths(t *testing.T) {
	base := t.TempDir()
	cfg := Config{
		LogLevel: "info",
		DataDir:  filepath.Join(base, "storage"),
		KeysDir:  filepath.Join(base, "storage", "keys"),
	}
	if err := cfg.Validate(); err == nil {
		t.Fatal("Validate() accepted overlapping storage paths")
	}
}
