package main

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config holds all runtime configuration loaded from environment variables.
// Every value can be overridden via .env / docker-compose environment section.
type Config struct {
	// ── Server ────────────────────────────────────────────────────────────────
	ServerPort string        // PORT — default "8080"
	ServerHost string        // HOST — default "0.0.0.0"
	ReadTimeout  time.Duration // READ_TIMEOUT_SEC — default 15s
	WriteTimeout time.Duration // WRITE_TIMEOUT_SEC — default 15s

	// ── Auth ──────────────────────────────────────────────────────────────────
	APIKey string // API_KEY — required; all requests must carry Bearer <key>

	// ── Anthropic ─────────────────────────────────────────────────────────────
	AnthropicAdminKey  string        // ANTHROPIC_ADMIN_KEY — required for polling
	AnthropicBaseURL   string        // ANTHROPIC_BASE_URL — default https://api.anthropic.com
	PollIntervalSec    time.Duration // POLL_INTERVAL_SEC — default 60s
	UsageWindowMinutes int           // USAGE_WINDOW_MINUTES — look-back window for usage API, default 60

	// ── CORS ──────────────────────────────────────────────────────────────────
	// ALLOWED_ORIGINS — comma-separated list, e.g. "http://localhost:3000,https://mydash.com"
	// Use "*" to allow all (not recommended in production)
	AllowedOrigins []string

	// ── Store ─────────────────────────────────────────────────────────────────
	MaxEvents   int // MAX_EVENTS — max events kept in memory before pruning, default 1000
	MaxSessions int // MAX_SESSIONS — max sessions kept in memory, default 200

	// ── Filtering ─────────────────────────────────────────────────────────────
	// FILTERED_EVENT_TYPES — comma-separated event types to DROP before storing/broadcasting
	// e.g. "PreToolUse,ToolError"  means those types are silently discarded
	FilteredEventTypes map[string]bool

	// ── WebSocket ─────────────────────────────────────────────────────────────
	WSWriteWait   time.Duration // WS_WRITE_WAIT_SEC — default 10s
	WSPongWait    time.Duration // WS_PONG_WAIT_SEC — default 60s
	WSPingPeriod  time.Duration // WS_PING_PERIOD_SEC — default 54s (must be < pong wait)
	WSMaxMsgBytes int64         // WS_MAX_MSG_BYTES — default 1024
}

func LoadConfig() *Config {
	cfg := &Config{
		ServerPort:         envStr("PORT", "8080"),
		ServerHost:         envStr("HOST", "0.0.0.0"),
		ReadTimeout:        envDur("READ_TIMEOUT_SEC", 15),
		WriteTimeout:       envDur("WRITE_TIMEOUT_SEC", 15),
		APIKey:             envStr("API_KEY", ""),
		AnthropicAdminKey:  envStr("ANTHROPIC_ADMIN_KEY", ""),
		AnthropicBaseURL:   envStr("ANTHROPIC_BASE_URL", "https://api.anthropic.com"),
		PollIntervalSec:    envDur("POLL_INTERVAL_SEC", 60),
		UsageWindowMinutes: envInt("USAGE_WINDOW_MINUTES", 60),
		AllowedOrigins:     envStrSlice("ALLOWED_ORIGINS", []string{"http://localhost:3000", "http://localhost:5173"}),
		MaxEvents:          envInt("MAX_EVENTS", 1000),
		MaxSessions:        envInt("MAX_SESSIONS", 200),
		FilteredEventTypes: envStrSet("FILTERED_EVENT_TYPES", []string{}),
		WSWriteWait:        envDur("WS_WRITE_WAIT_SEC", 10),
		WSPongWait:         envDur("WS_PONG_WAIT_SEC", 60),
		WSPingPeriod:       envDur("WS_PING_PERIOD_SEC", 54),
		WSMaxMsgBytes:      int64(envInt("WS_MAX_MSG_BYTES", 1024)),
	}

	cfg.validate()
	return cfg
}

func (c *Config) validate() {
	if c.APIKey == "" {
		log.Fatal("[config] API_KEY is required — set it in your .env file")
	}
	if c.AnthropicAdminKey == "" {
		log.Println("[config] WARNING: ANTHROPIC_ADMIN_KEY not set — polling will be disabled")
	}
	if c.WSPingPeriod >= c.WSPongWait {
		log.Fatal("[config] WS_PING_PERIOD_SEC must be less than WS_PONG_WAIT_SEC")
	}
	log.Printf("[config] Loaded — port=%s maxEvents=%d pollInterval=%s allowedOrigins=%v filteredTypes=%v",
		c.ServerPort, c.MaxEvents, c.PollIntervalSec, c.AllowedOrigins, c.FilteredEventTypes)
}

func (c *Config) Addr() string {
	return fmt.Sprintf("%s:%s", c.ServerHost, c.ServerPort)
}

// ── helpers ───────────────────────────────────────────────────────────────────

func envStr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func envInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if i, err := strconv.Atoi(v); err == nil {
			return i
		}
		log.Printf("[config] WARNING: invalid int for %s=%q, using default %d", key, v, fallback)
	}
	return fallback
}

func envDur(key string, fallbackSec int) time.Duration {
	return time.Duration(envInt(key, fallbackSec)) * time.Second
}

func envStrSlice(key string, fallback []string) []string {
	if v := os.Getenv(key); v != "" {
		parts := strings.Split(v, ",")
		out := make([]string, 0, len(parts))
		for _, p := range parts {
			if t := strings.TrimSpace(p); t != "" {
				out = append(out, t)
			}
		}
		return out
	}
	return fallback
}

func envStrSet(key string, fallback []string) map[string]bool {
	vals := envStrSlice(key, fallback)
	m := make(map[string]bool, len(vals))
	for _, v := range vals {
		m[strings.TrimSpace(v)] = true
	}
	return m
}
