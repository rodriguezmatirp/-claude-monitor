package main

import (
	"sync"
	"testing"
	"time"
)

func TestStore_AddEvent(t *testing.T) {
	cfg := &Config{MaxEvents: 10, MaxSessions: 5}
	store := NewStore(cfg)

	event := Event{
		Type:      EvToolError,
		Timestamp: time.Now(),
		Status:    "error",
	}

	if !store.AddEvent(event) {
		t.Fatal("expected event to be added")
	}

	events := store.GetEvents(EventFilter{})
	if len(events) != 1 {
		t.Fatalf("expected 1 event, got %d", len(events))
	}

	if events[0].Type != EvToolError {
		t.Errorf("expected event type EvToolError, got %v", events[0].Type)
	}
}

func TestStore_AddEvent_AutoPruning(t *testing.T) {
	cfg := &Config{MaxEvents: 50, MaxSessions: 5}
	store := NewStore(cfg)

	// Add more events than MaxEvents
	for i := 0; i < 100; i++ {
		store.AddEvent(Event{Type: EvPreToolUse, Status: "ok"})
	}

	// Should auto-prune to ~50 events (oldest dropped)
	count := store.EventCount()
	if count != 50 {
		t.Errorf("expected 50 events after pruning, got %d", count)
	}
}

func TestStore_AddEvent_FilteredTypes(t *testing.T) {
	cfg := &Config{
		MaxEvents:           10,
		MaxSessions:         5,
		FilteredEventTypes:  map[string]bool{"PreToolUse": true},
	}
	s := NewStore(cfg)

	// Add filtered event
	s.AddEvent(Event{Type: EvPreToolUse, Status: "ok"})
	// Add allowed event
	s.AddEvent(Event{Type: EvToolError, Status: "ok"})

	events := s.GetEvents(EventFilter{})
	if len(events) != 1 {
		t.Fatalf("expected 1 event (filtered type dropped), got %d", len(events))
	}

	if events[0].Type != EvToolError {
		t.Errorf("expected EvToolError, got %v", events[0].Type)
	}
}

func TestStore_GetEvents_FilterByType(t *testing.T) {
	cfg := &Config{MaxEvents: 10, MaxSessions: 5}
	store := NewStore(cfg)

	store.AddEvent(Event{Type: EvPreToolUse, Status: "ok"})
	store.AddEvent(Event{Type: EvToolError, Status: "ok"})
	store.AddEvent(Event{Type: EvPreToolUse, Status: "ok"})

	events := store.GetEvents(EventFilter{Type: string(EvPreToolUse)})
	if len(events) != 2 {
		t.Errorf("expected 2 PreToolUse events, got %d", len(events))
	}
}

func TestStore_GetEvents_FilterByLimit(t *testing.T) {
	cfg := &Config{MaxEvents: 10, MaxSessions: 5}
	store := NewStore(cfg)

	for i := 0; i < 5; i++ {
		store.AddEvent(Event{Type: EvPreToolUse, Status: "ok"})
	}

	events := store.GetEvents(EventFilter{Limit: 2})
	if len(events) != 2 {
		t.Errorf("expected limit of 2, got %d", len(events))
	}
}

func TestStore_GetSessions(t *testing.T) {
	cfg := &Config{MaxEvents: 10, MaxSessions: 5}
	store := NewStore(cfg)

	store.AddEvent(Event{Type: EvSessionStart, SessionID: "s1", Model: "claude-3"})
	store.AddEvent(Event{Type: EvSessionStart, SessionID: "s2", Model: "claude-3"})
	store.AddEvent(Event{Type: EvSessionEnd, SessionID: "s1"})

	sessions := store.GetSessions("")
	if len(sessions) != 2 {
		t.Fatalf("expected 2 sessions, got %d", len(sessions))
	}

	active := store.GetSessions("active")
	if len(active) != 1 {
		t.Errorf("expected 1 active session, got %d", len(active))
	}
}

func TestStore_GetStats(t *testing.T) {
	cfg := &Config{MaxEvents: 10, MaxSessions: 5}
	store := NewStore(cfg)

	store.AddEvent(Event{Type: EvToolError, Status: "error", InputTokens: 100, OutputTokens: 50})
	store.AddEvent(Event{Type: EvPreToolUse, Status: "ok", InputTokens: 200, OutputTokens: 100})

	stats := store.GetStats()

	if stats.TotalEvents != 2 {
		t.Errorf("expected 2 total events, got %d", stats.TotalEvents)
	}
	if stats.ErrorCount != 1 {
		t.Errorf("expected 1 error, got %d", stats.ErrorCount)
	}
	if stats.TotalTokensIn != 300 {
		t.Errorf("expected 300 tokens in, got %d", stats.TotalTokensIn)
	}
	if stats.TotalTokensOut != 150 {
		t.Errorf("expected 150 tokens out, got %d", stats.TotalTokensOut)
	}
}

func TestStore_UpsertSession(t *testing.T) {
	cfg := &Config{MaxEvents: 10, MaxSessions: 5}
	store := NewStore(cfg)

	store.UpsertSession(Session{ID: "s1", Status: SessionActive})

	sessions := store.GetSessions("")
	if len(sessions) != 1 {
		t.Fatalf("expected 1 session, got %d", len(sessions))
	}

	// Update existing
	endTime := time.Now()
	store.UpsertSession(Session{ID: "s1", Status: SessionEnded, EndedAt: &endTime})

	sessions = store.GetSessions("ended")
	if len(sessions) != 1 {
		t.Errorf("expected 1 ended session, got %d", len(sessions))
	}
}

func TestStore_Reset(t *testing.T) {
	cfg := &Config{MaxEvents: 10, MaxSessions: 5}
	store := NewStore(cfg)

	store.AddEvent(Event{Type: EvPreToolUse, Status: "ok"})
	store.Reset()

	if store.EventCount() != 0 {
		t.Errorf("expected 0 events after reset, got %d", store.EventCount())
	}
}

func TestStore_SubscribeUnsubscribe(t *testing.T) {
	cfg := &Config{MaxEvents: 10, MaxSessions: 5}
	store := NewStore(cfg)

	ch := store.Subscribe()
	if store.SubscriberCount() != 1 {
		t.Errorf("expected 1 subscriber, got %d", store.SubscriberCount())
	}

	store.Unsubscribe(ch)
	if store.SubscriberCount() != 0 {
		t.Errorf("expected 0 subscribers after unsubscribe, got %d", store.SubscriberCount())
	}
}

func TestStore_SessionAutoCreate(t *testing.T) {
	cfg := &Config{MaxEvents: 10, MaxSessions: 5}
	store := NewStore(cfg)

	// Add event with SessionID - should auto-create session
	store.AddEvent(Event{
		Type:      EvUserPromptSubmit,
		SessionID: "auto-sess",
		AgentID:   "agent-1",
		Model:     "claude-3-opus",
	})

	sessions := store.GetSessions("")
	if len(sessions) != 1 {
		t.Fatalf("expected auto-created session, got %d", len(sessions))
	}

	if sessions[0].AgentCount != 1 {
		t.Errorf("expected agent count 1, got %d", sessions[0].AgentCount)
	}
	if sessions[0].Model != "claude-3-opus" {
		t.Errorf("expected model claude-3-opus, got %s", sessions[0].Model)
	}
}

func TestStore_SessionMaxPruning(t *testing.T) {
	cfg := &Config{MaxEvents: 10, MaxSessions: 3}
	store := NewStore(cfg)

	// Create more sessions than MaxSessions
	for i := 0; i < 5; i++ {
		store.AddEvent(Event{
			Type:      EvSessionStart,
			SessionID: "sess-" + string(rune('0'+i)),
		})
	}

	sessions := store.GetSessions("")
	if len(sessions) != 3 {
		t.Errorf("expected 3 sessions after pruning, got %d", len(sessions))
	}
}

// ── Additional store tests ────────────────────────────────────────────────────

// TestStore_GetEvents_FilterByAgentID covers the AgentID filter branch in GetEvents.
func TestStore_GetEvents_FilterByAgentID(t *testing.T) {
	cfg := &Config{MaxEvents: 20, MaxSessions: 5}
	store := NewStore(cfg)

	store.AddEvent(Event{Type: EvPreToolUse, AgentID: "agent-1", Status: "ok"})
	store.AddEvent(Event{Type: EvPreToolUse, AgentID: "agent-2", Status: "ok"})
	store.AddEvent(Event{Type: EvPreToolUse, AgentID: "agent-1", Status: "ok"})

	got := store.GetEvents(EventFilter{AgentID: "agent-1"})
	if len(got) != 2 {
		t.Errorf("expected 2 events for agent-1, got %d", len(got))
	}
	for _, e := range got {
		if e.AgentID != "agent-1" {
			t.Errorf("unexpected agent id %q", e.AgentID)
		}
	}
}

// TestStore_GetEvents_FilterBySource covers the Source filter branch in GetEvents.
func TestStore_GetEvents_FilterBySource(t *testing.T) {
	cfg := &Config{MaxEvents: 20, MaxSessions: 5}
	store := NewStore(cfg)

	store.AddEvent(Event{Type: EvPreToolUse, Source: "sdk", Status: "ok"})
	store.AddEvent(Event{Type: EvPreToolUse, Source: "manual", Status: "ok"})

	got := store.GetEvents(EventFilter{Source: "sdk"})
	if len(got) != 1 {
		t.Errorf("expected 1 sdk event, got %d", len(got))
	}
	if got[0].Source != "sdk" {
		t.Errorf("expected source sdk, got %q", got[0].Source)
	}
}

// TestStore_GetEvents_FilterBySince covers the Since time filter in GetEvents.
func TestStore_GetEvents_FilterBySince(t *testing.T) {
	cfg := &Config{MaxEvents: 20, MaxSessions: 5}
	store := NewStore(cfg)

	past := time.Now().Add(-2 * time.Hour)
	recent := time.Now().Add(-30 * time.Minute)

	store.AddEvent(Event{Type: EvPreToolUse, Timestamp: past, Status: "ok"})
	store.AddEvent(Event{Type: EvPreToolUse, Timestamp: recent, Status: "ok"})

	cutoff := time.Now().Add(-1 * time.Hour)
	got := store.GetEvents(EventFilter{Since: cutoff})
	if len(got) != 1 {
		t.Errorf("expected 1 event since 1h ago, got %d", len(got))
	}
	if got[0].Timestamp != recent {
		t.Errorf("expected recent event, got timestamp %v", got[0].Timestamp)
	}
}

// TestStore_GetStats_SuccessRate verifies SuccessRate calculation.
func TestStore_GetStats_SuccessRate(t *testing.T) {
	cfg := &Config{MaxEvents: 20, MaxSessions: 5}
	store := NewStore(cfg)

	store.AddEvent(Event{Type: EvPreToolUse, Status: "ok"})
	store.AddEvent(Event{Type: EvPreToolUse, Status: "ok"})
	store.AddEvent(Event{Type: EvToolError, Status: "error"})

	stats := store.GetStats()
	expected := float64(2) / float64(3) * 100
	if stats.SuccessRate != expected {
		t.Errorf("expected success rate %.4f, got %.4f", expected, stats.SuccessRate)
	}
	if stats.ErrorCount != 1 {
		t.Errorf("expected error count 1, got %d", stats.ErrorCount)
	}
}

// TestStore_GetStats_ToolAndModelCounts verifies tool and model counting.
func TestStore_GetStats_ToolAndModelCounts(t *testing.T) {
	cfg := &Config{MaxEvents: 20, MaxSessions: 5}
	store := NewStore(cfg)

	store.AddEvent(Event{Type: EvPreToolUse, Tool: "Read", Model: "claude-3-opus", Status: "ok"})
	store.AddEvent(Event{Type: EvPreToolUse, Tool: "Read", Model: "claude-3-opus", Status: "ok"})
	store.AddEvent(Event{Type: EvPreToolUse, Tool: "Write", Model: "claude-3-haiku", Status: "ok"})

	stats := store.GetStats()
	if stats.ToolCounts["Read"] != 2 {
		t.Errorf("expected Read count 2, got %d", stats.ToolCounts["Read"])
	}
	if stats.ToolCounts["Write"] != 1 {
		t.Errorf("expected Write count 1, got %d", stats.ToolCounts["Write"])
	}
	if stats.ModelCounts["claude-3-opus"] != 2 {
		t.Errorf("expected claude-3-opus count 2, got %d", stats.ModelCounts["claude-3-opus"])
	}
	if stats.ToolsUsed != 3 {
		t.Errorf("expected 3 total tool uses, got %d", stats.ToolsUsed)
	}
}

// TestStore_GetStats_TokenHistory verifies token history accumulation and cap.
func TestStore_GetStats_TokenHistory(t *testing.T) {
	cfg := &Config{MaxEvents: 200, MaxSessions: 5}
	store := NewStore(cfg)

	// Add 125 events with tokens — history cap is 120
	for i := 0; i < 125; i++ {
		store.AddEvent(Event{
			Type:         EvPreToolUse,
			InputTokens:  10,
			OutputTokens: 5,
			Status:       "ok",
		})
	}

	stats := store.GetStats()
	if len(stats.TokenHistory) != 120 {
		t.Errorf("expected token history capped at 120, got %d", len(stats.TokenHistory))
	}
	// Each point should have 15 tokens (10 in + 5 out)
	for i, pt := range stats.TokenHistory {
		if pt.Tokens != 15 {
			t.Errorf("token history point %d: expected 15 tokens, got %d", i, pt.Tokens)
		}
	}
}

// TestStore_GetStats_ZeroTokensNotAddedToHistory ensures events with zero tokens
// are not appended to TokenHistory.
func TestStore_GetStats_ZeroTokensNotAddedToHistory(t *testing.T) {
	cfg := &Config{MaxEvents: 20, MaxSessions: 5}
	store := NewStore(cfg)

	store.AddEvent(Event{Type: EvPreToolUse, Status: "ok"}) // no tokens

	stats := store.GetStats()
	if len(stats.TokenHistory) != 0 {
		t.Errorf("expected empty token history for zero-token events, got %d points", len(stats.TokenHistory))
	}
}

// TestStore_GetStats_ActiveSessionCount verifies active vs ended session counting.
func TestStore_GetStats_ActiveSessionCount(t *testing.T) {
	cfg := &Config{MaxEvents: 20, MaxSessions: 10}
	store := NewStore(cfg)

	store.AddEvent(Event{Type: EvSessionStart, SessionID: "s1"})
	store.AddEvent(Event{Type: EvSessionStart, SessionID: "s2"})
	store.AddEvent(Event{Type: EvSessionEnd, SessionID: "s1"})

	stats := store.GetStats()
	if stats.TotalSessions != 2 {
		t.Errorf("expected total sessions 2, got %d", stats.TotalSessions)
	}
	if stats.ActiveSessions != 1 {
		t.Errorf("expected active sessions 1, got %d", stats.ActiveSessions)
	}
}

// TestStore_AddEvent_AutoAssignsID verifies that a missing ID is auto-filled.
func TestStore_AddEvent_AutoAssignsID(t *testing.T) {
	cfg := &Config{MaxEvents: 10, MaxSessions: 5}
	store := NewStore(cfg)

	store.AddEvent(Event{Type: EvPreToolUse, Status: "ok"}) // no ID

	events := store.GetEvents(EventFilter{})
	if len(events) != 1 {
		t.Fatalf("expected 1 event, got %d", len(events))
	}
	if events[0].ID == "" {
		t.Error("expected auto-assigned ID, got empty string")
	}
}

// TestStore_AddEvent_AutoAssignsTimestamp verifies that a zero Timestamp is auto-filled.
func TestStore_AddEvent_AutoAssignsTimestamp(t *testing.T) {
	cfg := &Config{MaxEvents: 10, MaxSessions: 5}
	store := NewStore(cfg)

	before := time.Now()
	store.AddEvent(Event{Type: EvPreToolUse, Status: "ok"}) // zero timestamp
	after := time.Now()

	events := store.GetEvents(EventFilter{})
	if len(events) != 1 {
		t.Fatalf("expected 1 event, got %d", len(events))
	}
	ts := events[0].Timestamp
	if ts.Before(before) || ts.After(after) {
		t.Errorf("auto-assigned timestamp %v is outside expected range [%v, %v]", ts, before, after)
	}
}

// TestStore_AddEvent_AutoAssignsSource verifies that an empty Source defaults to "manual".
func TestStore_AddEvent_AutoAssignsSource(t *testing.T) {
	cfg := &Config{MaxEvents: 10, MaxSessions: 5}
	store := NewStore(cfg)

	store.AddEvent(Event{Type: EvPreToolUse, Status: "ok"})

	events := store.GetEvents(EventFilter{})
	if len(events) != 1 {
		t.Fatalf("expected 1 event, got %d", len(events))
	}
	if events[0].Source != "manual" {
		t.Errorf("expected source 'manual', got %q", events[0].Source)
	}
}

// TestStore_AddEvent_FilteredReturnsfalse verifies return value when event type is filtered.
func TestStore_AddEvent_FilteredReturnsFalse(t *testing.T) {
	cfg := &Config{
		MaxEvents:          10,
		MaxSessions:        5,
		FilteredEventTypes: map[string]bool{"PreToolUse": true},
	}
	store := NewStore(cfg)

	ok := store.AddEvent(Event{Type: EvPreToolUse})
	if ok {
		t.Error("expected AddEvent to return false for filtered type")
	}
	if store.EventCount() != 0 {
		t.Errorf("expected 0 events after filtered add, got %d", store.EventCount())
	}
}

// TestStore_SessionEndSetsEndedAt verifies that a SessionEnd event closes the session.
func TestStore_SessionEndSetsEndedAt(t *testing.T) {
	cfg := &Config{MaxEvents: 10, MaxSessions: 5}
	store := NewStore(cfg)

	store.AddEvent(Event{Type: EvSessionStart, SessionID: "s1"})

	endTime := time.Now()
	store.AddEvent(Event{Type: EvSessionEnd, SessionID: "s1", Timestamp: endTime})

	sessions := store.GetSessions("ended")
	if len(sessions) != 1 {
		t.Fatalf("expected 1 ended session, got %d", len(sessions))
	}
	if sessions[0].EndedAt == nil {
		t.Fatal("expected EndedAt to be set")
	}
	if !sessions[0].EndedAt.Equal(endTime) {
		t.Errorf("expected EndedAt %v, got %v", endTime, *sessions[0].EndedAt)
	}
	if sessions[0].Status != SessionEnded {
		t.Errorf("expected status 'ended', got %q", sessions[0].Status)
	}
}

// TestStore_SessionAccumulatesTokensAndCost verifies per-session aggregation.
func TestStore_SessionAccumulatesTokensAndCost(t *testing.T) {
	cfg := &Config{MaxEvents: 20, MaxSessions: 5}
	store := NewStore(cfg)

	store.AddEvent(Event{
		Type: EvPreToolUse, SessionID: "s1",
		InputTokens: 100, OutputTokens: 50, CostUSD: 0.01,
	})
	store.AddEvent(Event{
		Type: EvPreToolUse, SessionID: "s1",
		InputTokens: 200, OutputTokens: 100, CostUSD: 0.02,
	})

	sessions := store.GetSessions("")
	if len(sessions) != 1 {
		t.Fatalf("expected 1 session, got %d", len(sessions))
	}
	s := sessions[0]
	if s.TotalTokens != 450 {
		t.Errorf("expected total tokens 450, got %d", s.TotalTokens)
	}
	if s.TotalCostUSD != 0.03 {
		t.Errorf("expected total cost 0.03, got %f", s.TotalCostUSD)
	}
	if s.EventCount != 2 {
		t.Errorf("expected event count 2, got %d", s.EventCount)
	}
}

// TestStore_SessionAgentDeduplication verifies agents aren't double-counted.
func TestStore_SessionAgentDeduplication(t *testing.T) {
	cfg := &Config{MaxEvents: 20, MaxSessions: 5}
	store := NewStore(cfg)

	store.AddEvent(Event{Type: EvPreToolUse, SessionID: "s1", AgentID: "a1"})
	store.AddEvent(Event{Type: EvPreToolUse, SessionID: "s1", AgentID: "a1"}) // same agent again
	store.AddEvent(Event{Type: EvPreToolUse, SessionID: "s1", AgentID: "a2"})

	sessions := store.GetSessions("")
	if len(sessions) != 1 {
		t.Fatalf("expected 1 session, got %d", len(sessions))
	}
	if sessions[0].AgentCount != 2 {
		t.Errorf("expected agent count 2, got %d", sessions[0].AgentCount)
	}
}

// TestStore_UpsertSession_AgentCountField verifies external AgentCount is preserved on update.
func TestStore_UpsertSession_AgentCountField(t *testing.T) {
	cfg := &Config{MaxEvents: 10, MaxSessions: 5}
	store := NewStore(cfg)

	store.UpsertSession(Session{ID: "s1", Status: SessionActive, AgentCount: 3})
	sessions := store.GetSessions("")
	if sessions[0].AgentCount != 3 {
		t.Errorf("expected agent count 3, got %d", sessions[0].AgentCount)
	}

	// Updating status should preserve AgentCount from re-upsert
	store.UpsertSession(Session{ID: "s1", Status: SessionEnded, AgentCount: 5})
	ended := store.GetSessions("ended")
	if len(ended) != 1 {
		t.Fatalf("expected 1 ended session, got %d", len(ended))
	}
	if ended[0].AgentCount != 5 {
		t.Errorf("expected updated agent count 5, got %d", ended[0].AgentCount)
	}
}

// TestStore_BroadcastToSubscribers verifies that AddEvent delivers to all subscribers.
func TestStore_BroadcastToSubscribers(t *testing.T) {
	cfg := &Config{MaxEvents: 10, MaxSessions: 5}
	store := NewStore(cfg)

	ch1 := store.Subscribe()
	ch2 := store.Subscribe()
	defer store.Unsubscribe(ch1)
	defer store.Unsubscribe(ch2)

	ev := Event{Type: EvPreToolUse, Status: "ok"}
	store.AddEvent(ev)

	for _, ch := range []chan Event{ch1, ch2} {
		select {
		case got := <-ch:
			if got.Type != EvPreToolUse {
				t.Errorf("expected EvPreToolUse, got %v", got.Type)
			}
		case <-time.After(100 * time.Millisecond):
			t.Error("timed out waiting for broadcast event")
		}
	}
}

// TestStore_SlowSubscriberDropped verifies that a full subscriber channel is skipped
// and does not block AddEvent (covers the default branch in the broadcast select).
func TestStore_SlowSubscriberDropped(t *testing.T) {
	cfg := &Config{MaxEvents: 200, MaxSessions: 5}
	store := NewStore(cfg)

	ch := store.Subscribe()
	defer store.Unsubscribe(ch)

	// Flood the channel (capacity is 64) without reading, so it fills up
	for i := 0; i < 100; i++ {
		store.AddEvent(Event{Type: EvPreToolUse, Status: "ok"})
	}

	// AddEvent must have returned for all 100 calls — if it blocked we would
	// never reach here. Just assert the store has events.
	if store.EventCount() == 0 {
		t.Error("expected events in store after flooding slow subscriber")
	}
}

// TestStore_ConcurrentAddEvent exercises concurrent writes to catch data races.
// Run with: go test -race
func TestStore_ConcurrentAddEvent(t *testing.T) {
	t.Parallel()
	cfg := &Config{MaxEvents: 200, MaxSessions: 50}
	store := NewStore(cfg)

	const goroutines = 10
	const eventsEach = 20

	var wg sync.WaitGroup
	for g := 0; g < goroutines; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < eventsEach; i++ {
				store.AddEvent(Event{Type: EvPreToolUse, Status: "ok"})
			}
		}()
	}
	wg.Wait()

	total := store.EventCount()
	expected := goroutines * eventsEach
	if total > expected {
		t.Errorf("event count %d exceeds expected max %d", total, expected)
	}
	if total == 0 {
		t.Error("expected some events in store after concurrent adds")
	}
}

// TestStore_ConcurrentSubscribeUnsubscribe checks concurrent sub/unsub is race-free.
func TestStore_ConcurrentSubscribeUnsubscribe(t *testing.T) {
	t.Parallel()
	cfg := &Config{MaxEvents: 100, MaxSessions: 5}
	store := NewStore(cfg)

	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ch := store.Subscribe()
			store.AddEvent(Event{Type: EvPreToolUse, Status: "ok"})
			store.Unsubscribe(ch)
		}()
	}
	wg.Wait()

	if store.SubscriberCount() != 0 {
		t.Errorf("expected 0 subscribers after all unsubscribed, got %d", store.SubscriberCount())
	}
}

// TestStore_Uptime verifies the uptime string is non-empty.
func TestStore_Uptime(t *testing.T) {
	cfg := &Config{MaxEvents: 10, MaxSessions: 5}
	store := NewStore(cfg)

	uptime := store.Uptime()
	if uptime == "" {
		t.Error("expected non-empty uptime string")
	}
}

// TestStore_GetEvents_NoFilter verifies that EventFilter{} returns all events.
func TestStore_GetEvents_NoFilter(t *testing.T) {
	cfg := &Config{MaxEvents: 20, MaxSessions: 5}
	store := NewStore(cfg)

	for i := 0; i < 5; i++ {
		store.AddEvent(Event{Type: EvPreToolUse, Status: "ok"})
	}

	events := store.GetEvents(EventFilter{})
	if len(events) != 5 {
		t.Errorf("expected 5 events with no filter, got %d", len(events))
	}
}

// TestContainsStr_Found covers the true branch of containsStr.
func TestContainsStr_Found(t *testing.T) {
	if !containsStr([]string{"a", "b", "c"}, "b") {
		t.Error("expected containsStr to return true for existing element")
	}
}

// TestContainsStr_NotFound covers the false branch of containsStr.
func TestContainsStr_NotFound(t *testing.T) {
	if containsStr([]string{"a", "b", "c"}, "z") {
		t.Error("expected containsStr to return false for missing element")
	}
}

// TestContainsStr_Empty covers the empty-slice case.
func TestContainsStr_Empty(t *testing.T) {
	if containsStr([]string{}, "a") {
		t.Error("expected containsStr to return false for empty slice")
	}
}

// TestStore_GetEvents_Returns_NewestFirst verifies reverse-chronological order.
func TestStore_GetEvents_ReturnsNewestFirst(t *testing.T) {
	cfg := &Config{MaxEvents: 20, MaxSessions: 5}
	store := NewStore(cfg)

	t1 := time.Now().Add(-2 * time.Minute)
	t2 := time.Now().Add(-1 * time.Minute)
	t3 := time.Now()

	store.AddEvent(Event{Type: EvPreToolUse, Timestamp: t1, Status: "ok"})
	store.AddEvent(Event{Type: EvPreToolUse, Timestamp: t2, Status: "ok"})
	store.AddEvent(Event{Type: EvPreToolUse, Timestamp: t3, Status: "ok"})

	events := store.GetEvents(EventFilter{})
	if len(events) != 3 {
		t.Fatalf("expected 3 events, got %d", len(events))
	}
	// GetEvents iterates in reverse — most recent first
	if !events[0].Timestamp.Equal(t3) {
		t.Errorf("expected first result to be newest (t3), got %v", events[0].Timestamp)
	}
	if !events[2].Timestamp.Equal(t1) {
		t.Errorf("expected last result to be oldest (t1), got %v", events[2].Timestamp)
	}
}
