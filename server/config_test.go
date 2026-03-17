package main

import (
	"os"
	"testing"
	"time"
)

func TestLoadConfig_Defaults(t *testing.T) {
	// Clear env vars
	os.Unsetenv("PORT")
	os.Unsetenv("HOST")
	os.Unsetenv("API_KEY")
	os.Unsetenv("ANTHROPIC_ADMIN_KEY")

	// Need to set API_KEY for validation to pass
	os.Setenv("API_KEY", "testkey")
	defer os.Unsetenv("API_KEY")

	cfg := LoadConfig()

	if cfg.ServerPort != "8080" {
		t.Errorf("expected port 8080, got %s", cfg.ServerPort)
	}
	if cfg.ServerHost != "0.0.0.0" {
		t.Errorf("expected host 0.0.0.0, got %s", cfg.ServerHost)
	}
	if cfg.MaxEvents != 1000 {
		t.Errorf("expected max events 1000, got %d", cfg.MaxEvents)
	}
	if cfg.MaxSessions != 200 {
		t.Errorf("expected max sessions 200, got %d", cfg.MaxSessions)
	}
}

func TestLoadConfig_EnvOverrides(t *testing.T) {
	os.Setenv("PORT", "9090")
	os.Setenv("HOST", "127.0.0.1")
	os.Setenv("API_KEY", "testkey")
	os.Setenv("MAX_EVENTS", "5000")
	os.Setenv("MAX_SESSIONS", "100")
	os.Setenv("POLL_INTERVAL_SEC", "30")
	os.Setenv("ALLOWED_ORIGINS", "http://localhost:3000,http://localhost:8080")
	os.Setenv("FILTERED_EVENT_TYPES", "PreToolUse,ToolError")
	defer func() {
		os.Unsetenv("PORT")
		os.Unsetenv("HOST")
		os.Unsetenv("API_KEY")
		os.Unsetenv("MAX_EVENTS")
		os.Unsetenv("MAX_SESSIONS")
		os.Unsetenv("POLL_INTERVAL_SEC")
		os.Unsetenv("ALLOWED_ORIGINS")
		os.Unsetenv("FILTERED_EVENT_TYPES")
	}()

	cfg := LoadConfig()

	if cfg.ServerPort != "9090" {
		t.Errorf("expected port 9090, got %s", cfg.ServerPort)
	}
	if cfg.ServerHost != "127.0.0.1" {
		t.Errorf("expected host 127.0.0.1, got %s", cfg.ServerHost)
	}
	if cfg.MaxEvents != 5000 {
		t.Errorf("expected max events 5000, got %d", cfg.MaxEvents)
	}
	if cfg.MaxSessions != 100 {
		t.Errorf("expected max sessions 100, got %d", cfg.MaxSessions)
	}
	if cfg.PollIntervalSec != 30*time.Second {
		t.Errorf("expected poll interval 30s, got %v", cfg.PollIntervalSec)
	}
	if len(cfg.AllowedOrigins) != 2 {
		t.Errorf("expected 2 allowed origins, got %d", len(cfg.AllowedOrigins))
	}
	if !cfg.FilteredEventTypes["PreToolUse"] {
		t.Error("expected PreToolUse to be filtered")
	}
	if !cfg.FilteredEventTypes["ToolError"] {
		t.Error("expected ToolError to be filtered")
	}
}

func TestConfig_Addr(t *testing.T) {
	cfg := &Config{
		ServerPort: "8080",
		ServerHost: "0.0.0.0",
	}

	if cfg.Addr() != "0.0.0.0:8080" {
		t.Errorf("expected addr 0.0.0.0:8080, got %s", cfg.Addr())
	}
}

func TestEnvHelpers(t *testing.T) {
	// Test envStr
	os.Setenv("TEST_STR", "hello")
	if envStr("TEST_STR", "default") != "hello" {
		t.Error("envStr failed")
	}
	os.Unsetenv("TEST_STR")
	if envStr("TEST_STR", "default") != "default" {
		t.Error("envStr fallback failed")
	}

	// Test envInt
	os.Setenv("TEST_INT", "42")
	if envInt("TEST_INT", 0) != 42 {
		t.Error("envInt failed")
	}
	os.Unsetenv("TEST_INT")
	if envInt("TEST_INT", 99) != 99 {
		t.Error("envInt fallback failed")
	}

	// Test envInt with invalid value
	os.Setenv("TEST_INT", "notanumber")
	if envInt("TEST_INT", 50) != 50 {
		t.Error("envInt invalid value should use default")
	}
	os.Unsetenv("TEST_INT")

	// Test envDur
	os.Setenv("TEST_DUR", "5")
	if envDur("TEST_DUR", 10) != 5*time.Second {
		t.Error("envDur failed")
	}
	os.Unsetenv("TEST_DUR")

	// Test envStrSlice
	os.Setenv("TEST_SLICE", "a,b, c ")
	result := envStrSlice("TEST_SLICE", nil)
	if len(result) != 3 {
		t.Errorf("expected 3 elements, got %d", len(result))
	}
	if result[0] != "a" || result[1] != "b" || result[2] != "c" {
		t.Errorf("unexpected slice values: %v", result)
	}
	os.Unsetenv("TEST_SLICE")

	// Test envStrSet
	os.Setenv("TEST_SET", "x,y,x")
	resultSet := envStrSet("TEST_SET", nil)
	if len(resultSet) != 2 {
		t.Errorf("expected 2 unique elements, got %d", len(resultSet))
	}
	if !resultSet["x"] || !resultSet["y"] {
		t.Error("envStrSet missing expected keys")
	}
	os.Unsetenv("TEST_SET")
}
