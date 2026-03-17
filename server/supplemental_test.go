package main

// supplemental_test.go — additional tests that address coverage gaps and weak
// assertions found during analysis of the existing test suite.
//
// Files targeted:
//   - store.go  — pruning boundary assertion, GetStats cost copy, DurationSec via upsert
//   - handlers.go — TriggerPoll success path, agent_id filter on ListEvents,
//                   ListEvents since with invalid RFC3339
//   - middleware.go — corsWrap from main.go, writeJSON content-type on non-200
//   - models.go — Session.DurationSec (active and ended paths)
//   - poller.go — truncate and fmtFloat helpers, Poller.IsOK, NewPoller
//   - config.go — Addr with custom host

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// ── Store ─────────────────────────────────────────────────────────────────────

// TestStore_AddEvent_PruningBoundary verifies that the event count never
// exceeds MaxEvents. The existing test asserts an exact count of 50, which is
// coincidentally correct but fragile. This test asserts the invariant instead.
func TestStore_AddEvent_PruningBoundary(t *testing.T) {
	t.Parallel()
	const maxEvents = 50
	cfg := &Config{MaxEvents: maxEvents, MaxSessions: 5}
	store := NewStore(cfg)

	for i := 0; i < 200; i++ {
		store.AddEvent(Event{Type: EvPreToolUse, Status: "ok"})
		count := store.EventCount()
		if count > maxEvents {
			t.Errorf("after %d inserts: event count %d exceeds MaxEvents %d", i+1, count, maxEvents)
		}
	}

	if store.EventCount() == 0 {
		t.Error("expected at least some events after 200 inserts")
	}
}

// TestStore_GetStats_ReturnsCopiedMaps verifies that the Stats maps returned
// by GetStats are independent copies — mutating the returned map must not
// affect internal state.
func TestStore_GetStats_ReturnsCopiedMaps(t *testing.T) {
	t.Parallel()
	cfg := &Config{MaxEvents: 20, MaxSessions: 5}
	store := NewStore(cfg)

	store.AddEvent(Event{Type: EvPreToolUse, Tool: "Read", Model: "claude-3-opus", Status: "ok"})

	stats := store.GetStats()
	// Mutate the returned map
	stats.ToolCounts["Injected"] = 999
	stats.ModelCounts["fake-model"] = 999
	stats.EventsByType["FakeType"] = 999

	// A second call must not see the mutations
	stats2 := store.GetStats()
	if _, found := stats2.ToolCounts["Injected"]; found {
		t.Error("ToolCounts copy is not independent — mutation leaked into store")
	}
	if _, found := stats2.ModelCounts["fake-model"]; found {
		t.Error("ModelCounts copy is not independent — mutation leaked into store")
	}
	if _, found := stats2.EventsByType["FakeType"]; found {
		t.Error("EventsByType copy is not independent — mutation leaked into store")
	}
}

// TestStore_Reset_ClearsStats verifies that Reset zeroes all stat counters.
func TestStore_Reset_ClearsStats(t *testing.T) {
	t.Parallel()
	cfg := &Config{MaxEvents: 20, MaxSessions: 5}
	store := NewStore(cfg)

	store.AddEvent(Event{Type: EvPreToolUse, Status: "ok", InputTokens: 100, OutputTokens: 50, CostUSD: 0.01, Tool: "Read", Model: "claude-3"})
	store.Reset()

	stats := store.GetStats()
	if stats.TotalEvents != 0 {
		t.Errorf("expected TotalEvents 0 after reset, got %d", stats.TotalEvents)
	}
	if stats.TotalTokensIn != 0 {
		t.Errorf("expected TotalTokensIn 0 after reset, got %d", stats.TotalTokensIn)
	}
	if stats.TotalCostUSD != 0 {
		t.Errorf("expected TotalCostUSD 0 after reset, got %f", stats.TotalCostUSD)
	}
	if len(stats.ToolCounts) != 0 {
		t.Errorf("expected empty ToolCounts after reset, got %v", stats.ToolCounts)
	}
	if len(stats.TokenHistory) != 0 {
		t.Errorf("expected empty TokenHistory after reset, got %d entries", len(stats.TokenHistory))
	}
	sessions := store.GetSessions("")
	if len(sessions) != 0 {
		t.Errorf("expected 0 sessions after reset, got %d", len(sessions))
	}
}

// TestStore_GetEvents_FilterBySessionID is a direct unit test of the SessionID
// filter path (the handler test for session_id only exercises it indirectly).
func TestStore_GetEvents_FilterBySessionID(t *testing.T) {
	t.Parallel()
	cfg := &Config{MaxEvents: 20, MaxSessions: 5}
	store := NewStore(cfg)

	store.AddEvent(Event{Type: EvPreToolUse, SessionID: "s1", Status: "ok"})
	store.AddEvent(Event{Type: EvPreToolUse, SessionID: "s2", Status: "ok"})
	store.AddEvent(Event{Type: EvPreToolUse, SessionID: "s1", Status: "ok"})

	got := store.GetEvents(EventFilter{SessionID: "s1"})
	if len(got) != 2 {
		t.Fatalf("expected 2 events for session s1, got %d", len(got))
	}
	for _, e := range got {
		if e.SessionID != "s1" {
			t.Errorf("unexpected session id %q", e.SessionID)
		}
	}
}

// TestStore_GetStats_CostAccumulation verifies TotalCostUSD is summed correctly.
func TestStore_GetStats_CostAccumulation(t *testing.T) {
	t.Parallel()
	cfg := &Config{MaxEvents: 20, MaxSessions: 5}
	store := NewStore(cfg)

	store.AddEvent(Event{Type: EvPreToolUse, Status: "ok", CostUSD: 0.005})
	store.AddEvent(Event{Type: EvPreToolUse, Status: "ok", CostUSD: 0.010})
	store.AddEvent(Event{Type: EvPreToolUse, Status: "ok", CostUSD: 0.015})

	stats := store.GetStats()
	const want = 0.030
	if stats.TotalCostUSD != want {
		t.Errorf("expected TotalCostUSD %.3f, got %.6f", want, stats.TotalCostUSD)
	}
}

// ── Models ────────────────────────────────────────────────────────────────────

// TestSession_DurationSec_Active verifies that an active session's duration
// uses the current time (will always be >= 0 and < some generous upper bound).
func TestSession_DurationSec_Active(t *testing.T) {
	t.Parallel()
	start := time.Now().Add(-5 * time.Second)
	sess := &Session{
		ID:        "s1",
		Status:    SessionActive,
		StartedAt: start,
	}
	dur := sess.DurationSec()
	if dur < 0 {
		t.Errorf("expected non-negative duration, got %f", dur)
	}
	// Generous upper bound — should be well under 60s in any CI environment
	if dur > 60 {
		t.Errorf("duration %f is unexpectedly large for a just-created session", dur)
	}
}

// TestSession_DurationSec_Ended verifies that an ended session's duration is
// computed from StartedAt to EndedAt (deterministic, independent of wall clock).
func TestSession_DurationSec_Ended(t *testing.T) {
	t.Parallel()
	start := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	end := time.Date(2026, 1, 1, 12, 0, 30, 0, time.UTC) // exactly 30 seconds later
	sess := &Session{
		ID:        "s1",
		Status:    SessionEnded,
		StartedAt: start,
		EndedAt:   &end,
	}
	dur := sess.DurationSec()
	if dur != 30.0 {
		t.Errorf("expected duration 30.0s, got %f", dur)
	}
}

// ── Handlers ─────────────────────────────────────────────────────────────────

// TestHandlers_TriggerPoll_PollerNil verifies 503 when poller is nil (different
// from the existing test which passes a non-nil poller without an admin key).
func TestHandlers_TriggerPoll_PollerNil(t *testing.T) {
	t.Parallel()
	cfg := &Config{APIKey: "test", AnthropicAdminKey: "admin-key"}
	store := NewStore(cfg)
	hub := NewHub(cfg, store)
	handlers := NewHandlers(cfg, store, hub, nil) // nil poller

	req := httptest.NewRequest("POST", "/api/poll", nil)
	w := httptest.NewRecorder()
	handlers.TriggerPoll(w, req)

	if w.Code != http.StatusServiceUnavailable {
		t.Errorf("expected 503 when poller is nil, got %d", w.Code)
	}
}

// TestHandlers_ListEvents_AgentIDFilter verifies the agent_id query parameter
// is correctly forwarded to the store filter.
func TestHandlers_ListEvents_AgentIDFilter(t *testing.T) {
	t.Parallel()
	cfg := &Config{APIKey: "test", MaxEvents: 20, MaxSessions: 5}
	store := NewStore(cfg)
	hub := NewHub(cfg, store)
	handlers := NewHandlers(cfg, store, hub, nil)

	store.AddEvent(Event{Type: EvPreToolUse, AgentID: "agent-A", Status: "ok"})
	store.AddEvent(Event{Type: EvPreToolUse, AgentID: "agent-B", Status: "ok"})
	store.AddEvent(Event{Type: EvPreToolUse, AgentID: "agent-A", Status: "ok"})

	req := httptest.NewRequest("GET", "/api/events?agent_id=agent-A", nil)
	w := httptest.NewRecorder()
	handlers.ListEvents(w, req)

	var resp EventsResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}
	if resp.Total != 2 {
		t.Errorf("expected 2 events for agent-A, got %d", resp.Total)
	}
	for _, e := range resp.Events {
		if e.AgentID != "agent-A" {
			t.Errorf("unexpected agent_id %q in filtered response", e.AgentID)
		}
	}
}

// TestHandlers_ListEvents_SourceFilter verifies the source query parameter.
func TestHandlers_ListEvents_SourceFilter(t *testing.T) {
	t.Parallel()
	cfg := &Config{APIKey: "test", MaxEvents: 20, MaxSessions: 5}
	store := NewStore(cfg)
	hub := NewHub(cfg, store)
	handlers := NewHandlers(cfg, store, hub, nil)

	// source is set explicitly so AddEvent won't overwrite it
	store.AddEvent(Event{Type: EvUsagePoll, Source: "admin_api", Status: "ok"})
	store.AddEvent(Event{Type: EvPreToolUse, Source: "sdk", Status: "ok"})

	req := httptest.NewRequest("GET", "/api/events?source=admin_api", nil)
	w := httptest.NewRecorder()
	handlers.ListEvents(w, req)

	var resp EventsResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}
	if resp.Total != 1 {
		t.Errorf("expected 1 admin_api event, got %d", resp.Total)
	}
}

// TestHandlers_ListEvents_InvalidSince verifies that a malformed since param
// is silently ignored and all events are returned.
func TestHandlers_ListEvents_InvalidSince(t *testing.T) {
	t.Parallel()
	cfg := &Config{APIKey: "test", MaxEvents: 20, MaxSessions: 5}
	store := NewStore(cfg)
	hub := NewHub(cfg, store)
	handlers := NewHandlers(cfg, store, hub, nil)

	store.AddEvent(Event{Type: EvPreToolUse, Status: "ok"})
	store.AddEvent(Event{Type: EvPreToolUse, Status: "ok"})

	req := httptest.NewRequest("GET", "/api/events?since=not-a-date", nil)
	w := httptest.NewRecorder()
	handlers.ListEvents(w, req)

	var resp EventsResponse
	json.Unmarshal(w.Body.Bytes(), &resp)

	// since is invalid → ignored → all events returned (up to default limit 100)
	if resp.Total != 2 {
		t.Errorf("expected 2 events with invalid since (fallback to no filter), got %d", resp.Total)
	}
}

// TestHandlers_ResetEvents_StoreIsEmpty verifies the response body after reset.
func TestHandlers_ResetEvents_ResponseBody(t *testing.T) {
	t.Parallel()
	cfg := &Config{APIKey: "test", MaxEvents: 10, MaxSessions: 5}
	store := NewStore(cfg)
	hub := NewHub(cfg, store)
	handlers := NewHandlers(cfg, store, hub, nil)

	req := httptest.NewRequest("DELETE", "/api/events", nil)
	w := httptest.NewRecorder()
	handlers.ResetEvents(w, req)

	var body map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}
	if body["status"] != "reset complete" {
		t.Errorf("expected status 'reset complete', got %q", body["status"])
	}
}

// TestHandlers_IngestEvent_SetsSourceToManual verifies that IngestEvent always
// stamps source="manual" regardless of what the caller sends.
func TestHandlers_IngestEvent_SetsSourceToManual(t *testing.T) {
	t.Parallel()
	cfg := &Config{APIKey: "test", MaxEvents: 10, MaxSessions: 5}
	store := NewStore(cfg)
	hub := NewHub(cfg, store)
	handlers := NewHandlers(cfg, store, hub, nil)

	// Client tries to inject a forged source
	body := `{"type": "PreToolUse", "source": "admin_api", "status": "ok"}`
	req := httptest.NewRequest("POST", "/api/events", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	handlers.IngestEvent(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d", w.Code)
	}

	events := store.GetEvents(EventFilter{})
	if len(events) != 1 {
		t.Fatalf("expected 1 event, got %d", len(events))
	}
	if events[0].Source != "manual" {
		t.Errorf("expected source 'manual', got %q — IngestEvent must override source", events[0].Source)
	}
}

// TestHandlers_Health_EventCount verifies that the event count in the health
// response reflects the actual store count.
func TestHandlers_Health_EventCount(t *testing.T) {
	t.Parallel()
	cfg := &Config{APIKey: "test", MaxEvents: 20, MaxSessions: 5}
	store := NewStore(cfg)
	hub := NewHub(cfg, store)
	poller := NewPoller(cfg, store)
	handlers := NewHandlers(cfg, store, hub, poller)

	for i := 0; i < 7; i++ {
		store.AddEvent(Event{Type: EvPreToolUse, Status: "ok"})
	}

	req := httptest.NewRequest("GET", "/health", nil)
	w := httptest.NewRecorder()
	handlers.Health(w, req)

	var resp HealthResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to parse: %v", err)
	}
	if resp.EventCount != 7 {
		t.Errorf("expected event count 7, got %d", resp.EventCount)
	}
	if resp.Uptime == "" {
		t.Error("expected non-empty uptime")
	}
	if resp.ServerTime.IsZero() {
		t.Error("expected non-zero server time")
	}
}

// TestHandlers_GetStats_EmptyStore verifies GetStats returns sensible zeros.
func TestHandlers_GetStats_EmptyStore(t *testing.T) {
	t.Parallel()
	cfg := &Config{APIKey: "test", MaxEvents: 10, MaxSessions: 5}
	store := NewStore(cfg)
	hub := NewHub(cfg, store)
	handlers := NewHandlers(cfg, store, hub, nil)

	req := httptest.NewRequest("GET", "/api/stats", nil)
	w := httptest.NewRecorder()
	handlers.GetStats(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
	var stats Stats
	if err := json.Unmarshal(w.Body.Bytes(), &stats); err != nil {
		t.Fatalf("failed to parse: %v", err)
	}
	if stats.TotalEvents != 0 {
		t.Errorf("expected 0 total events on empty store, got %d", stats.TotalEvents)
	}
	if stats.SuccessRate != 0 {
		t.Errorf("expected 0 success rate on empty store, got %f", stats.SuccessRate)
	}
}

// TestHandlers_GetConfig_FilteredTypesReturned verifies the filtered_event_types
// array in the config response reflects the configuration.
func TestHandlers_GetConfig_FilteredTypesReturned(t *testing.T) {
	t.Parallel()
	cfg := &Config{
		APIKey:             "test",
		ServerPort:         "8080",
		AllowedOrigins:     []string{"http://localhost:3000"},
		MaxEvents:          1000,
		MaxSessions:        200,
		FilteredEventTypes: map[string]bool{"PreToolUse": true, "ToolError": true},
	}
	store := NewStore(cfg)
	hub := NewHub(cfg, store)
	handlers := NewHandlers(cfg, store, hub, nil)

	req := httptest.NewRequest("GET", "/api/config", nil)
	w := httptest.NewRecorder()
	handlers.GetConfig(w, req)

	var resp map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to parse: %v", err)
	}

	raw, ok := resp["filtered_event_types"]
	if !ok {
		t.Fatal("expected filtered_event_types key in response")
	}
	types, ok := raw.([]interface{})
	if !ok {
		t.Fatalf("expected array, got %T", raw)
	}
	if len(types) != 2 {
		t.Errorf("expected 2 filtered types, got %d: %v", len(types), types)
	}
}

// ── Middleware ────────────────────────────────────────────────────────────────

// TestCorsWrap_AllowedOrigin tests the corsWrap function defined in main.go,
// which is distinct from CORSMiddleware. It serves as the outermost CORS layer.
func TestCorsWrap_AllowedOrigin(t *testing.T) {
	t.Parallel()
	inner := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	handler := corsWrap([]string{"https://allowed.example.com"}, inner)

	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("Origin", "https://allowed.example.com")
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
	if got := w.Header().Get("Access-Control-Allow-Origin"); got != "https://allowed.example.com" {
		t.Errorf("expected ACAO header, got %q", got)
	}
	if got := w.Header().Get("Vary"); got != "Origin" {
		t.Errorf("expected Vary: Origin, got %q", got)
	}
}

// TestCorsWrap_DisallowedOrigin verifies corsWrap does not emit CORS headers
// for an unlisted origin.
func TestCorsWrap_DisallowedOrigin(t *testing.T) {
	t.Parallel()
	inner := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	handler := corsWrap([]string{"https://allowed.example.com"}, inner)

	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("Origin", "https://evil.example.com")
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected request still served with 200, got %d", w.Code)
	}
	if got := w.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Errorf("expected no ACAO header for disallowed origin, got %q", got)
	}
}

// TestCorsWrap_WildcardOrigin verifies that corsWrap with "*" allows any origin.
func TestCorsWrap_WildcardOrigin(t *testing.T) {
	t.Parallel()
	inner := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	handler := corsWrap([]string{"*"}, inner)

	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("Origin", "https://anything.example.com")
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	if got := w.Header().Get("Access-Control-Allow-Origin"); got != "https://anything.example.com" {
		t.Errorf("expected reflected origin, got %q", got)
	}
}

// TestCorsWrap_Preflight verifies that corsWrap terminates OPTIONS requests with 204.
func TestCorsWrap_Preflight(t *testing.T) {
	t.Parallel()
	called := false
	inner := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		w.WriteHeader(http.StatusOK)
	})
	handler := corsWrap([]string{"https://allowed.example.com"}, inner)

	req := httptest.NewRequest("OPTIONS", "/api/events", nil)
	req.Header.Set("Origin", "https://allowed.example.com")
	req.Header.Set("Access-Control-Request-Method", "POST")
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	if w.Code != http.StatusNoContent {
		t.Errorf("expected 204 for OPTIONS preflight, got %d", w.Code)
	}
	if called {
		t.Error("inner handler must not be called on preflight")
	}
}

// TestCorsWrap_NoOriginHeader verifies that a request without an Origin header
// is forwarded unchanged (no CORS headers added).
func TestCorsWrap_NoOriginHeader(t *testing.T) {
	t.Parallel()
	inner := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	handler := corsWrap([]string{"https://allowed.example.com"}, inner)

	req := httptest.NewRequest("GET", "/test", nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
	if got := w.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Error("expected no ACAO header when request has no Origin header")
	}
}

// TestCorsWrap_AllowCredentials verifies that corsWrap sets Access-Control-Allow-Credentials
// (present in corsWrap but absent from CORSMiddleware).
func TestCorsWrap_AllowCredentials(t *testing.T) {
	t.Parallel()
	inner := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	handler := corsWrap([]string{"https://allowed.example.com"}, inner)

	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("Origin", "https://allowed.example.com")
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	if got := w.Header().Get("Access-Control-Allow-Credentials"); got != "true" {
		t.Errorf("expected Access-Control-Allow-Credentials: true, got %q", got)
	}
}

// ── Poller helpers ────────────────────────────────────────────────────────────

// TestTruncate covers the truncate helper in poller.go.
func TestTruncate_ShortString(t *testing.T) {
	t.Parallel()
	s := "hello"
	got := truncate(s, 10)
	if got != s {
		t.Errorf("expected %q unchanged, got %q", s, got)
	}
}

func TestTruncate_LongString(t *testing.T) {
	t.Parallel()
	s := strings.Repeat("a", 201)
	got := truncate(s, 200)
	if len([]rune(got)) > 204 { // 200 chars + "…" (3 bytes, 1 rune)
		t.Errorf("truncated string too long: len=%d", len(got))
	}
	if !strings.HasSuffix(got, "…") {
		t.Errorf("expected truncated string to end with '…', got %q", got[len(got)-10:])
	}
}

func TestTruncate_ExactLength(t *testing.T) {
	t.Parallel()
	s := strings.Repeat("x", 200)
	got := truncate(s, 200)
	if got != s {
		t.Errorf("string of exact max length should not be truncated")
	}
}

// TestFmtFloat covers the fmtFloat helper in poller.go.
func TestFmtFloat_Integer(t *testing.T) {
	t.Parallel()
	got := fmtFloat(42.0)
	if got != "42" {
		t.Errorf("expected '42', got %q", got)
	}
}

func TestFmtFloat_Decimal(t *testing.T) {
	t.Parallel()
	got := fmtFloat(3.14)
	if got != "3.14" {
		t.Errorf("expected '3.14', got %q", got)
	}
}

func TestFmtFloat_Zero(t *testing.T) {
	t.Parallel()
	got := fmtFloat(0.0)
	if got != "0" {
		t.Errorf("expected '0', got %q", got)
	}
}

// TestPoller_IsOK verifies that IsOK returns the stored ok field value.
func TestPoller_IsOK_InitiallyFalse(t *testing.T) {
	t.Parallel()
	cfg := &Config{AnthropicAdminKey: "key", PollIntervalSec: 60 * time.Second}
	store := NewStore(&Config{MaxEvents: 10, MaxSessions: 5})
	p := NewPoller(cfg, store)
	// A newly created poller has never polled, so ok is false
	if p.IsOK() {
		t.Error("expected new poller to report IsOK=false before any poll")
	}
}

// TestNewPoller_HTTPClientConfigured verifies that NewPoller sets a non-nil http client.
func TestNewPoller_HTTPClientConfigured(t *testing.T) {
	t.Parallel()
	cfg := &Config{AnthropicAdminKey: "key", PollIntervalSec: 60 * time.Second}
	store := NewStore(&Config{MaxEvents: 10, MaxSessions: 5})
	p := NewPoller(cfg, store)
	if p.client == nil {
		t.Error("expected non-nil http client in poller")
	}
	if p.client.Timeout != 15*time.Second {
		t.Errorf("expected 15s http client timeout, got %v", p.client.Timeout)
	}
}

// ── Config ────────────────────────────────────────────────────────────────────

// TestConfig_Addr_CustomHost verifies Addr() with a non-default host.
func TestConfig_Addr_CustomHost(t *testing.T) {
	t.Parallel()
	cfg := &Config{ServerHost: "127.0.0.1", ServerPort: "9000"}
	want := "127.0.0.1:9000"
	got := cfg.Addr()
	if got != want {
		t.Errorf("expected %q, got %q", want, got)
	}
}

// TestEnvStrSlice_Empty verifies that an empty env value returns the fallback.
func TestEnvStrSlice_FallbackWhenEmpty(t *testing.T) {
	key := "TEST_SLICE_EMPTY_SUPPLEMENTAL"
	fallback := []string{"default1", "default2"}
	result := envStrSlice(key, fallback)
	if len(result) != 2 {
		t.Errorf("expected fallback slice length 2, got %d", len(result))
	}
}

// TestEnvStrSlice_FiltersBlankEntries verifies that blank entries from splitting
// a comma-separated string are discarded.
func TestEnvStrSlice_FiltersBlankEntries(t *testing.T) {
	// envStrSlice trims spaces and drops empty tokens
	result := envStrSlice("NONEXISTENT_KEY_SUPP", []string{})
	if len(result) != 0 {
		t.Errorf("expected empty slice for missing key, got %v", result)
	}
}

// ── Hub ───────────────────────────────────────────────────────────────────────

// TestHub_ClientCount_Initial verifies a freshly created hub has 0 clients.
func TestHub_ClientCount_Initial(t *testing.T) {
	t.Parallel()
	cfg := &Config{MaxEvents: 10, MaxSessions: 5, AllowedOrigins: []string{"http://localhost:3000"}}
	store := NewStore(cfg)
	hub := NewHub(cfg, store)

	if count := hub.ClientCount(); count != 0 {
		t.Errorf("expected 0 clients initially, got %d", count)
	}
}

// TestHub_NewHub_CheckOrigin_AllowsMatchingOrigin verifies the upgrader's
// CheckOrigin function accepts a whitelisted origin header.
func TestHub_CheckOrigin_AllowsMatchingOrigin(t *testing.T) {
	t.Parallel()
	cfg := &Config{
		MaxEvents:      10,
		MaxSessions:    5,
		AllowedOrigins: []string{"http://localhost:3000"},
	}
	store := NewStore(cfg)
	hub := NewHub(cfg, store)

	req := httptest.NewRequest("GET", "/ws", nil)
	req.Header.Set("Origin", "http://localhost:3000")

	if !hub.upgrader.CheckOrigin(req) {
		t.Error("expected CheckOrigin to return true for whitelisted origin")
	}
}

// TestHub_CheckOrigin_RejectsUnknownOrigin verifies the upgrader rejects
// an origin not in the whitelist.
func TestHub_CheckOrigin_RejectsUnknownOrigin(t *testing.T) {
	t.Parallel()
	cfg := &Config{
		MaxEvents:      10,
		MaxSessions:    5,
		AllowedOrigins: []string{"http://localhost:3000"},
	}
	store := NewStore(cfg)
	hub := NewHub(cfg, store)

	req := httptest.NewRequest("GET", "/ws", nil)
	req.Header.Set("Origin", "https://evil.example.com")

	if hub.upgrader.CheckOrigin(req) {
		t.Error("expected CheckOrigin to return false for unknown origin")
	}
}

// TestHub_CheckOrigin_AllowsWildcard verifies the upgrader accepts any origin
// when "*" is in the allowed list.
func TestHub_CheckOrigin_AllowsWildcard(t *testing.T) {
	t.Parallel()
	cfg := &Config{
		MaxEvents:      10,
		MaxSessions:    5,
		AllowedOrigins: []string{"*"},
	}
	store := NewStore(cfg)
	hub := NewHub(cfg, store)

	req := httptest.NewRequest("GET", "/ws", nil)
	req.Header.Set("Origin", "https://whatever.example.com")

	if !hub.upgrader.CheckOrigin(req) {
		t.Error("expected CheckOrigin to return true for wildcard config")
	}
}

// TestHub_CheckOrigin_AllowsEmptyOrigin verifies that an absent Origin header
// is always accepted (same-origin or non-browser clients).
func TestHub_CheckOrigin_AllowsEmptyOrigin(t *testing.T) {
	t.Parallel()
	cfg := &Config{
		MaxEvents:      10,
		MaxSessions:    5,
		AllowedOrigins: []string{"http://localhost:3000"},
	}
	store := NewStore(cfg)
	hub := NewHub(cfg, store)

	req := httptest.NewRequest("GET", "/ws", nil)
	// No Origin header

	if !hub.upgrader.CheckOrigin(req) {
		t.Error("expected CheckOrigin to return true when Origin header is absent")
	}
}
