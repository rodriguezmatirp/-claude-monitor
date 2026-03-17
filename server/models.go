package main

import "time"

// ── Event ─────────────────────────────────────────────────────────────────────

type EventType string

const (
	EvPreToolUse       EventType = "PreToolUse"
	EvPostToolUse      EventType = "PostToolUse"
	EvSubagentStart    EventType = "SubagentStart"
	EvSubagentStop     EventType = "SubagentStop"
	EvSessionStart     EventType = "SessionStart"
	EvSessionEnd       EventType = "SessionEnd"
	EvUserPromptSubmit EventType = "UserPromptSubmit"
	EvToolError        EventType = "ToolError"
	EvUsagePoll        EventType = "UsagePoll"   // emitted by the Admin API poller
	EvCostPoll         EventType = "CostPoll"     // emitted by the Admin API poller
)

type Event struct {
	ID        string            `json:"id"`
	Type      EventType         `json:"type"`
	Timestamp time.Time         `json:"timestamp"`
	SessionID string            `json:"session_id,omitempty"`
	AgentID   string            `json:"agent_id,omitempty"`

	// Tool fields
	Tool    string `json:"tool,omitempty"`
	Command string `json:"command,omitempty"`
	Status  string `json:"status,omitempty"` // "ok" | "error"

	// Token / cost fields (from Admin API polls)
	InputTokens  int     `json:"input_tokens,omitempty"`
	OutputTokens int     `json:"output_tokens,omitempty"`
	CachedTokens int     `json:"cached_tokens,omitempty"`
	CostUSD      float64 `json:"cost_usd,omitempty"`

	// Prompt
	Prompt string `json:"prompt,omitempty"`

	// Model
	Model string `json:"model,omitempty"`

	// Workspace (from Admin API)
	Workspace string `json:"workspace,omitempty"`

	// Free-form metadata
	Meta map[string]interface{} `json:"meta,omitempty"`

	// Source identifies where this event came from
	Source string `json:"source"` // "sdk" | "admin_api" | "manual"
}

// ── Session ───────────────────────────────────────────────────────────────────

type SessionStatus string

const (
	SessionActive SessionStatus = "active"
	SessionEnded  SessionStatus = "ended"
)

type Session struct {
	ID          string        `json:"id"`
	Status      SessionStatus `json:"status"`
	StartedAt   time.Time     `json:"started_at"`
	EndedAt     *time.Time    `json:"ended_at,omitempty"`
	Model       string        `json:"model,omitempty"`
	AgentCount  int           `json:"agent_count"`
	Agents      []string      `json:"agents"`
	TotalTokens int           `json:"total_tokens"`
	TotalCostUSD float64      `json:"total_cost_usd"`
	EventCount  int           `json:"event_count"`
}

func (s *Session) DurationSec() float64 {
	end := time.Now()
	if s.EndedAt != nil {
		end = *s.EndedAt
	}
	return end.Sub(s.StartedAt).Seconds()
}

// ── Stats ─────────────────────────────────────────────────────────────────────

type Stats struct {
	TotalEvents    int                `json:"total_events"`
	ActiveSessions int                `json:"active_sessions"`
	TotalSessions  int                `json:"total_sessions"`
	TotalTokensIn  int                `json:"total_tokens_in"`
	TotalTokensOut int                `json:"total_tokens_out"`
	TotalCostUSD   float64            `json:"total_cost_usd"`
	ToolsUsed      int                `json:"tools_used"`
	ErrorCount     int                `json:"error_count"`
	SuccessRate    float64            `json:"success_rate"`
	EventsByType   map[string]int     `json:"events_by_type"`
	ToolCounts     map[string]int     `json:"tool_counts"`
	ModelCounts    map[string]int     `json:"model_counts"`
	TokenHistory   []TokenHistoryPoint `json:"token_history"`
}

type TokenHistoryPoint struct {
	Timestamp time.Time `json:"timestamp"`
	Tokens    int       `json:"tokens"`
}

// ── WebSocket message wrapper ─────────────────────────────────────────────────

type WSMessage struct {
	Kind    string      `json:"kind"`    // "event" | "stats" | "session_update" | "ping"
	Payload interface{} `json:"payload"`
}

// ── REST API responses ────────────────────────────────────────────────────────

type EventsResponse struct {
	Events []Event `json:"events"`
	Total  int     `json:"total"`
}

type HealthResponse struct {
	Status     string    `json:"status"`
	Uptime     string    `json:"uptime"`
	EventCount int       `json:"event_count"`
	Clients    int       `json:"ws_clients"`
	PollerOK   bool      `json:"poller_ok"`
	ServerTime time.Time `json:"server_time"`
}

type ErrorResponse struct {
	Error   string `json:"error"`
	Code    int    `json:"code"`
	Message string `json:"message,omitempty"`
}
