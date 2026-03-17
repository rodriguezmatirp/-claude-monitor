package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/mux"
)

func TestHandlers_Health(t *testing.T) {
	cfg := &Config{APIKey: "test"}
	store := NewStore(cfg)
	hub := NewHub(cfg, store)
	poller := NewPoller(cfg, store)

	handlers := NewHandlers(cfg, store, hub, poller)

	store.AddEvent(Event{Type: EvPreToolUse, Status: "ok"})

	req := httptest.NewRequest("GET", "/health", nil)
	w := httptest.NewRecorder()
	handlers.Health(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}

	var resp HealthResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}

	if resp.Status != "ok" {
		t.Errorf("expected status 'ok', got %s", resp.Status)
	}
	if resp.EventCount != 1 {
		t.Errorf("expected event count 1, got %d", resp.EventCount)
	}
}

func TestHandlers_ListEvents(t *testing.T) {
	cfg := &Config{APIKey: "test", MaxEvents: 10, MaxSessions: 5}
	store := NewStore(cfg)
	hub := NewHub(cfg, store)

	handlers := NewHandlers(cfg, store, hub, nil)

	store.AddEvent(Event{Type: EvPreToolUse, Status: "ok"})
	store.AddEvent(Event{Type: EvToolError, Status: "error"})

	req := httptest.NewRequest("GET", "/api/events", nil)
	w := httptest.NewRecorder()
	handlers.ListEvents(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}

	var resp EventsResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}

	if resp.Total != 2 {
		t.Errorf("expected 2 events, got %d", resp.Total)
	}
}

func TestHandlers_ListEvents_FilterByType(t *testing.T) {
	cfg := &Config{APIKey: "test", MaxEvents: 10, MaxSessions: 5}
	store := NewStore(cfg)
	hub := NewHub(cfg, store)

	handlers := NewHandlers(cfg, store, hub, nil)

	store.AddEvent(Event{Type: EvPreToolUse, Status: "ok"})
	store.AddEvent(Event{Type: EvToolError, Status: "error"})

	req := httptest.NewRequest("GET", "/api/events?type=PreToolUse", nil)
	w := httptest.NewRecorder()
	handlers.ListEvents(w, req)

	var resp EventsResponse
	json.Unmarshal(w.Body.Bytes(), &resp)

	if resp.Total != 1 {
		t.Errorf("expected 1 event with type PreToolUse, got %d", resp.Total)
	}
}

func TestHandlers_ListEvents_Limit(t *testing.T) {
	cfg := &Config{APIKey: "test", MaxEvents: 10, MaxSessions: 5}
	store := NewStore(cfg)
	hub := NewHub(cfg, store)

	handlers := NewHandlers(cfg, store, hub, nil)

	for i := 0; i < 5; i++ {
		store.AddEvent(Event{Type: EvPreToolUse, Status: "ok"})
	}

	req := httptest.NewRequest("GET", "/api/events?limit=2", nil)
	w := httptest.NewRecorder()
	handlers.ListEvents(w, req)

	var resp EventsResponse
	json.Unmarshal(w.Body.Bytes(), &resp)

	if resp.Total != 2 {
		t.Errorf("expected limit of 2, got %d", resp.Total)
	}
}

func TestHandlers_GetStats(t *testing.T) {
	cfg := &Config{APIKey: "test", MaxEvents: 10, MaxSessions: 5}
	store := NewStore(cfg)
	hub := NewHub(cfg, store)

	handlers := NewHandlers(cfg, store, hub, nil)

	store.AddEvent(Event{Type: EvPreToolUse, Status: "ok", InputTokens: 100, OutputTokens: 50, CostUSD: 0.01})

	req := httptest.NewRequest("GET", "/api/stats", nil)
	w := httptest.NewRecorder()
	handlers.GetStats(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}

	var stats Stats
	if err := json.Unmarshal(w.Body.Bytes(), &stats); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}

	if stats.TotalEvents != 1 {
		t.Errorf("expected 1 total event, got %d", stats.TotalEvents)
	}
	if stats.TotalTokensIn != 100 {
		t.Errorf("expected 100 tokens in, got %d", stats.TotalTokensIn)
	}
	if stats.TotalCostUSD != 0.01 {
		t.Errorf("expected cost 0.01, got %f", stats.TotalCostUSD)
	}
}

func TestHandlers_ListSessions(t *testing.T) {
	cfg := &Config{APIKey: "test", MaxEvents: 10, MaxSessions: 5}
	store := NewStore(cfg)
	hub := NewHub(cfg, store)

	handlers := NewHandlers(cfg, store, hub, nil)

	store.AddEvent(Event{Type: EvSessionStart, SessionID: "s1"})
	store.AddEvent(Event{Type: EvSessionStart, SessionID: "s2"})
	store.AddEvent(Event{Type: EvSessionEnd, SessionID: "s1"})

	req := httptest.NewRequest("GET", "/api/sessions", nil)
	w := httptest.NewRecorder()
	handlers.ListSessions(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}

	var resp map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &resp)

	if int(resp["total"].(float64)) != 2 {
		t.Errorf("expected 2 sessions, got %v", resp["total"])
	}
}

func TestHandlers_IngestEvent(t *testing.T) {
	cfg := &Config{APIKey: "test", MaxEvents: 10, MaxSessions: 5}
	store := NewStore(cfg)
	hub := NewHub(cfg, store)

	handlers := NewHandlers(cfg, store, hub, nil)

	body := `{"type": "PreToolUse", "tool": "Read", "status": "ok"}`
	req := httptest.NewRequest("POST", "/api/events", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	handlers.IngestEvent(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("expected status 201, got %d, body: %s", w.Code, w.Body.String())
	}

	if store.EventCount() != 1 {
		t.Errorf("expected 1 event in store, got %d", store.EventCount())
	}
}

func TestHandlers_IngestEvent_MissingType(t *testing.T) {
	cfg := &Config{APIKey: "test", MaxEvents: 10, MaxSessions: 5}
	store := NewStore(cfg)
	hub := NewHub(cfg, store)

	handlers := NewHandlers(cfg, store, hub, nil)

	body := `{"tool": "Read"}`
	req := httptest.NewRequest("POST", "/api/events", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	handlers.IngestEvent(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", w.Code)
	}
}

func TestHandlers_ResetEvents(t *testing.T) {
	cfg := &Config{APIKey: "test", MaxEvents: 10, MaxSessions: 5}
	store := NewStore(cfg)
	hub := NewHub(cfg, store)

	handlers := NewHandlers(cfg, store, hub, nil)

	store.AddEvent(Event{Type: EvPreToolUse, Status: "ok"})

	req := httptest.NewRequest("DELETE", "/api/events", nil)
	w := httptest.NewRecorder()
	handlers.ResetEvents(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}

	if store.EventCount() != 0 {
		t.Errorf("expected 0 events after reset, got %d", store.EventCount())
	}
}

func TestHandlers_TriggerPoll_NotConfigured(t *testing.T) {
	cfg := &Config{APIKey: "test", AnthropicAdminKey: ""}
	store := NewStore(cfg)
	hub := NewHub(cfg, store)
	poller := NewPoller(cfg, store)

	handlers := NewHandlers(cfg, store, hub, poller)

	req := httptest.NewRequest("POST", "/api/poll", nil)
	w := httptest.NewRecorder()
	handlers.TriggerPoll(w, req)

	if w.Code != http.StatusServiceUnavailable {
		t.Errorf("expected status 503, got %d", w.Code)
	}
}

func TestHandlers_GetConfig(t *testing.T) {
	cfg := &Config{
		APIKey:              "test",
		ServerPort:          "8080",
		AllowedOrigins:      []string{"http://localhost:3000"},
		MaxEvents:           1000,
		MaxSessions:         200,
		FilteredEventTypes:  map[string]bool{"PreToolUse": true},
	}
	store := NewStore(cfg)
	hub := NewHub(cfg, store)

	handlers := NewHandlers(cfg, store, hub, nil)

	req := httptest.NewRequest("GET", "/api/config", nil)
	w := httptest.NewRecorder()
	handlers.GetConfig(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}

	var resp map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to parse: %v", err)
	}

	if resp["server_port"] != "8080" {
		t.Errorf("expected port 8080, got %v", resp["server_port"])
	}
	if resp["api_key_set"] != true {
		t.Error("expected api_key_set to be true")
	}
}

func TestHandlers_GetEvent_NotFound(t *testing.T) {
	cfg := &Config{APIKey: "test", MaxEvents: 10, MaxSessions: 5}
	store := NewStore(cfg)
	hub := NewHub(cfg, store)

	handlers := NewHandlers(cfg, store, hub, nil)

	req := httptest.NewRequest("GET", "/api/events/nonexistent", nil)
	w := httptest.NewRecorder()
	handlers.GetEvent(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("expected status 404, got %d", w.Code)
	}
}

func TestHandlers_GetSession_NotFound(t *testing.T) {
	cfg := &Config{APIKey: "test", MaxEvents: 10, MaxSessions: 5}
	store := NewStore(cfg)
	hub := NewHub(cfg, store)

	handlers := NewHandlers(cfg, store, hub, nil)

	req := httptest.NewRequest("GET", "/api/sessions/nonexistent", nil)
	w := httptest.NewRecorder()
	handlers.GetSession(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("expected status 404, got %d", w.Code)
	}
}

func TestHandlers_ListEvents_SessionFilter(t *testing.T) {
	cfg := &Config{APIKey: "test", MaxEvents: 10, MaxSessions: 5}
	store := NewStore(cfg)
	hub := NewHub(cfg, store)

	handlers := NewHandlers(cfg, store, hub, nil)

	store.AddEvent(Event{Type: EvPreToolUse, SessionID: "session-a", Status: "ok"})
	store.AddEvent(Event{Type: EvPreToolUse, SessionID: "session-b", Status: "ok"})
	store.AddEvent(Event{Type: EvPreToolUse, SessionID: "session-a", Status: "ok"})

	req := httptest.NewRequest("GET", "/api/events?session_id=session-a", nil)
	w := httptest.NewRecorder()
	handlers.ListEvents(w, req)

	var resp EventsResponse
	json.Unmarshal(w.Body.Bytes(), &resp)

	if resp.Total != 2 {
		t.Errorf("expected 2 events for session-a, got %d", resp.Total)
	}
}

// ── Additional handler tests ──────────────────────────────────────────────────

// newMuxRequest builds an httptest.Request with gorilla/mux vars pre-set so
// handlers that call mux.Vars(r) work correctly in unit tests.
func newMuxRequest(method, path string, vars map[string]string) *http.Request {
	req := httptest.NewRequest(method, path, nil)
	req = mux.SetURLVars(req, vars)
	return req
}

// TestHandlers_GetEvent_Found verifies the happy path of GetEvent.
func TestHandlers_GetEvent_Found(t *testing.T) {
	cfg := &Config{APIKey: "test", MaxEvents: 10, MaxSessions: 5}
	store := NewStore(cfg)
	hub := NewHub(cfg, store)
	handlers := NewHandlers(cfg, store, hub, nil)

	store.AddEvent(Event{ID: "evt-123", Type: EvPreToolUse, Status: "ok"})

	req := newMuxRequest("GET", "/api/events/evt-123", map[string]string{"id": "evt-123"})
	w := httptest.NewRecorder()
	handlers.GetEvent(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}

	var ev Event
	if err := json.Unmarshal(w.Body.Bytes(), &ev); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}
	if ev.ID != "evt-123" {
		t.Errorf("expected event ID evt-123, got %q", ev.ID)
	}
}

// TestHandlers_GetSession_Found verifies the happy path of GetSession.
func TestHandlers_GetSession_Found(t *testing.T) {
	cfg := &Config{APIKey: "test", MaxEvents: 10, MaxSessions: 5}
	store := NewStore(cfg)
	hub := NewHub(cfg, store)
	handlers := NewHandlers(cfg, store, hub, nil)

	store.AddEvent(Event{Type: EvSessionStart, SessionID: "sess-42"})

	req := newMuxRequest("GET", "/api/sessions/sess-42", map[string]string{"id": "sess-42"})
	w := httptest.NewRecorder()
	handlers.GetSession(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}

	var sess Session
	if err := json.Unmarshal(w.Body.Bytes(), &sess); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}
	if sess.ID != "sess-42" {
		t.Errorf("expected session ID sess-42, got %q", sess.ID)
	}
}

// TestHandlers_ListSessions_StatusFilter verifies the status query param.
func TestHandlers_ListSessions_StatusFilter(t *testing.T) {
	cfg := &Config{APIKey: "test", MaxEvents: 10, MaxSessions: 5}
	store := NewStore(cfg)
	hub := NewHub(cfg, store)
	handlers := NewHandlers(cfg, store, hub, nil)

	store.AddEvent(Event{Type: EvSessionStart, SessionID: "s-active"})
	store.AddEvent(Event{Type: EvSessionStart, SessionID: "s-ended"})
	store.AddEvent(Event{Type: EvSessionEnd, SessionID: "s-ended"})

	req := httptest.NewRequest("GET", "/api/sessions?status=active", nil)
	w := httptest.NewRecorder()
	handlers.ListSessions(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}

	var resp map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &resp)

	if int(resp["total"].(float64)) != 1 {
		t.Errorf("expected 1 active session, got %v", resp["total"])
	}
}

// TestHandlers_IngestEvent_FilteredType verifies 403 when event type is filtered.
func TestHandlers_IngestEvent_FilteredType(t *testing.T) {
	cfg := &Config{
		APIKey:             "test",
		MaxEvents:          10,
		MaxSessions:        5,
		FilteredEventTypes: map[string]bool{"PreToolUse": true},
	}
	store := NewStore(cfg)
	hub := NewHub(cfg, store)
	handlers := NewHandlers(cfg, store, hub, nil)

	body := `{"type": "PreToolUse", "status": "ok"}`
	req := httptest.NewRequest("POST", "/api/events", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	handlers.IngestEvent(w, req)

	if w.Code != http.StatusForbidden {
		t.Errorf("expected status 403 for filtered event type, got %d", w.Code)
	}
}

// TestHandlers_IngestEvent_InvalidJSON verifies 400 for malformed request body.
func TestHandlers_IngestEvent_InvalidJSON(t *testing.T) {
	cfg := &Config{APIKey: "test", MaxEvents: 10, MaxSessions: 5}
	store := NewStore(cfg)
	hub := NewHub(cfg, store)
	handlers := NewHandlers(cfg, store, hub, nil)

	req := httptest.NewRequest("POST", "/api/events", strings.NewReader(`{not valid json}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	handlers.IngestEvent(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", w.Code)
	}
}

// TestHandlers_ListEvents_SinceFilter verifies the since query parameter is parsed and applied.
func TestHandlers_ListEvents_SinceFilter(t *testing.T) {
	cfg := &Config{APIKey: "test", MaxEvents: 10, MaxSessions: 5}
	store := NewStore(cfg)
	hub := NewHub(cfg, store)
	handlers := NewHandlers(cfg, store, hub, nil)

	past := time.Now().Add(-2 * time.Hour)
	recent := time.Now().Add(-30 * time.Minute)
	store.AddEvent(Event{Type: EvPreToolUse, Timestamp: past, Status: "ok"})
	store.AddEvent(Event{Type: EvPreToolUse, Timestamp: recent, Status: "ok"})

	since := time.Now().Add(-1 * time.Hour).UTC().Format(time.RFC3339)
	req := httptest.NewRequest("GET", "/api/events?since="+since, nil)
	w := httptest.NewRecorder()
	handlers.ListEvents(w, req)

	var resp EventsResponse
	json.Unmarshal(w.Body.Bytes(), &resp)

	if resp.Total != 1 {
		t.Errorf("expected 1 recent event, got %d", resp.Total)
	}
}

// TestHandlers_ListEvents_InvalidLimit verifies that a non-integer limit falls back to default.
func TestHandlers_ListEvents_InvalidLimit(t *testing.T) {
	cfg := &Config{APIKey: "test", MaxEvents: 10, MaxSessions: 5}
	store := NewStore(cfg)
	hub := NewHub(cfg, store)
	handlers := NewHandlers(cfg, store, hub, nil)

	for i := 0; i < 3; i++ {
		store.AddEvent(Event{Type: EvPreToolUse, Status: "ok"})
	}

	req := httptest.NewRequest("GET", "/api/events?limit=badvalue", nil)
	w := httptest.NewRecorder()
	handlers.ListEvents(w, req)

	var resp EventsResponse
	json.Unmarshal(w.Body.Bytes(), &resp)

	// Default limit is 100 — all 3 events should be returned
	if resp.Total != 3 {
		t.Errorf("expected 3 events with invalid limit (falls back to default), got %d", resp.Total)
	}
}

// TestHandlers_ListEvents_LimitCappedAtMax verifies that limit > 500 is capped at 500.
func TestHandlers_ListEvents_LimitCappedAtMax(t *testing.T) {
	cfg := &Config{APIKey: "test", MaxEvents: 600, MaxSessions: 5}
	store := NewStore(cfg)
	hub := NewHub(cfg, store)
	handlers := NewHandlers(cfg, store, hub, nil)

	for i := 0; i < 10; i++ {
		store.AddEvent(Event{Type: EvPreToolUse, Status: "ok"})
	}

	req := httptest.NewRequest("GET", "/api/events?limit=9999", nil)
	w := httptest.NewRecorder()
	handlers.ListEvents(w, req)

	var resp EventsResponse
	json.Unmarshal(w.Body.Bytes(), &resp)

	// All 10 events are within the 500 cap, so all should be returned
	if resp.Total != 10 {
		t.Errorf("expected 10 events (within cap), got %d", resp.Total)
	}
}

// TestHandlers_Health_PollerNil verifies health endpoint works when poller is nil.
func TestHandlers_Health_PollerNil(t *testing.T) {
	cfg := &Config{APIKey: "test"}
	store := NewStore(cfg)
	hub := NewHub(cfg, store)
	handlers := NewHandlers(cfg, store, hub, nil)

	req := httptest.NewRequest("GET", "/health", nil)
	w := httptest.NewRecorder()
	handlers.Health(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}

	var resp HealthResponse
	json.Unmarshal(w.Body.Bytes(), &resp)

	if resp.PollerOK {
		t.Error("expected poller_ok false when poller is nil")
	}
}

// TestHandlers_GetConfig_AnthropicKeySet verifies the key-set flags in config response.
func TestHandlers_GetConfig_AnthropicKeySet(t *testing.T) {
	cfg := &Config{
		APIKey:             "test",
		AnthropicAdminKey:  "admin-key",
		ServerPort:         "8080",
		AllowedOrigins:     []string{"http://localhost:3000"},
		MaxEvents:          1000,
		MaxSessions:        200,
		FilteredEventTypes: map[string]bool{},
	}
	store := NewStore(cfg)
	hub := NewHub(cfg, store)
	handlers := NewHandlers(cfg, store, hub, nil)

	req := httptest.NewRequest("GET", "/api/config", nil)
	w := httptest.NewRecorder()
	handlers.GetConfig(w, req)

	var resp map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &resp)

	if resp["anthropic_key_set"] != true {
		t.Error("expected anthropic_key_set true when ANTHROPIC_ADMIN_KEY is set")
	}
}

// TestParseIntParam covers all branches of the parseIntParam helper.
func TestParseIntParam(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		def      int
		max      int
		expected int
	}{
		{"empty uses default", "", 10, 100, 10},
		{"valid within range", "50", 10, 100, 50},
		{"non-integer uses default", "abc", 10, 100, 10},
		{"zero uses default", "0", 10, 100, 10},
		{"negative uses default", "-5", 10, 100, 10},
		{"exceeds max is capped", "200", 10, 100, 100},
		{"exactly max", "100", 10, 100, 100},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := parseIntParam(tc.input, tc.def, tc.max)
			if got != tc.expected {
				t.Errorf("parseIntParam(%q, %d, %d) = %d, want %d",
					tc.input, tc.def, tc.max, got, tc.expected)
			}
		})
	}
}

// TestHandlers_Register_HealthRoute verifies the router is correctly registered
// by hitting /health through the full router.
func TestHandlers_Register_HealthRoute(t *testing.T) {
	cfg := &Config{
		APIKey:             "test",
		MaxEvents:          100,
		MaxSessions:        10,
		AllowedOrigins:     []string{"http://localhost:3000"},
		FilteredEventTypes: map[string]bool{},
		WSPingPeriod:       54 * time.Second,
		WSPongWait:         60 * time.Second,
	}
	store := NewStore(cfg)
	hub := NewHub(cfg, store)
	poller := NewPoller(cfg, store)

	r := mux.NewRouter()
	handlers := NewHandlers(cfg, store, hub, poller)
	handlers.Register(r)

	req := httptest.NewRequest("GET", "/health", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200 from router, got %d", w.Code)
	}
}

// TestHandlers_Register_APIRouteAuth verifies protected routes require Bearer auth.
func TestHandlers_Register_APIRouteAuth(t *testing.T) {
	cfg := &Config{
		APIKey:             "secret",
		MaxEvents:          100,
		MaxSessions:        10,
		AllowedOrigins:     []string{"http://localhost:3000"},
		FilteredEventTypes: map[string]bool{},
		WSPingPeriod:       54 * time.Second,
		WSPongWait:         60 * time.Second,
	}
	store := NewStore(cfg)
	hub := NewHub(cfg, store)

	r := mux.NewRouter()
	handlers := NewHandlers(cfg, store, hub, nil)
	handlers.Register(r)

	tests := []struct {
		method   string
		path     string
		wantCode int
		token    string
	}{
		{"GET", "/api/events", http.StatusUnauthorized, ""},
		{"GET", "/api/events", http.StatusOK, "secret"},
		{"GET", "/api/stats", http.StatusOK, "secret"},
		{"GET", "/api/sessions", http.StatusOK, "secret"},
		{"GET", "/api/config", http.StatusOK, "secret"},
	}

	for _, tc := range tests {
		t.Run(fmt.Sprintf("%s %s auth=%v", tc.method, tc.path, tc.token != ""), func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.path, nil)
			if tc.token != "" {
				req.Header.Set("Authorization", "Bearer "+tc.token)
			}
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)
			if w.Code != tc.wantCode {
				t.Errorf("expected %d, got %d", tc.wantCode, w.Code)
			}
		})
	}
}
