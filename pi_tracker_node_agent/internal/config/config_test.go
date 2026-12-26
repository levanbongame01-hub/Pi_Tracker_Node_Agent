package config

import "testing"

func TestLoadFromLookupDefaults(t *testing.T) {
	cfg, err := LoadFromLookup(func(string) (string, bool) { return "", false })
	if err != nil {
		t.Fatalf("LoadFromLookup() error = %v", err)
	}
	if cfg.LogLevel != "info" {
		t.Fatalf("LogLevel = %q, want info", cfg.LogLevel)
	}
}

func TestLoadFromLookupNormalizesLogLevel(t *testing.T) {
	cfg, err := LoadFromLookup(func(key string) (string, bool) {
		if key == "PI_AGENT_LOG_LEVEL" {
			return " DEBUG ", true
		}
		return "", false
	})
	if err != nil {
		t.Fatalf("LoadFromLookup() error = %v", err)
	}
	if cfg.LogLevel != "debug" {
		t.Fatalf("LogLevel = %q, want debug", cfg.LogLevel)
	}
}

func TestLoadFromLookupRejectsInvalidLogLevel(t *testing.T) {
	_, err := LoadFromLookup(func(string) (string, bool) { return "verbose", true })
	if err == nil {
		t.Fatal("LoadFromLookup() expected validation error")
	}
}
