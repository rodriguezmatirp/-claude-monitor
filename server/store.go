package main

import (
	"crypto/rand"
	"fmt"
	"sync"
	"time"
)

// Store is a thread-safe in-memory store for events, sessions, and stats.
// When the event list reaches MaxEvents, the oldest entries are pruned automatically.
type Store struct {
	mu        sync.RWMutex
	cfg       *Config
	events    []Event
	sessions  map[string]*Session
	stats     Stats
	subs      map[chan Event]struct{} // broadcast subscribers (one per WS client)
	startedAt time.Time
}

func NewStore(cfg *Config) *Store {
	return &Store{
		cfg:      cfg,
		events:   make([]Event, 0, cfg.MaxEvents),
		sessions: make(map[string]*Session),
		stats: Stats{
			EventsByType: make(map[string]int),
			ToolCounts:   make(map[string]int),
			ModelCounts:  make(map[string]int),
			TokenHistory: make([]TokenHistoryPoint, 0, 120),
		},
		subs:      make(map[chan Event]struct{}),
		startedAt: time.Now(),
	}
}

// ── Public write API ──────────────────────────────────────────────────────────

// AddEvent stores an event and broadcasts it to all WS subscribers.
// Returns false (and drops silently) if the event type is in the filter list.
func (s *Store) AddEvent(e Event) bool {
	// Apply filter rules
	if s.cfg.FilteredEventTypes[string(e.Type)] {
		return false
	}

	// Assign ID if missing
	if e.ID == "" {
		e.ID = newID()
	}
	if e.Timestamp.IsZero() {
		e.Timestamp = time.Now()
	}
	if e.Source == "" {
		e.Source = "manual"
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	// Append + auto-prune
	s.events = append(s.events, e)
	if len(s.events) > s.cfg.MaxEvents {
		// Drop oldest 10% to avoid pruning on every single insert
		trim := s.cfg.MaxEvents / 10
		s.events = s.events[trim:]
	}

	// Update session
	s.upsertSession(e)

	// Update aggregated stats
	s.updateStats(e)

	// Broadcast to all WS subscribers (non-blocking)
	for ch := range s.subs {
		select {
		case ch <- e:
		default:
			// slow subscriber — skip to avoid blocking the store
		}
	}

	return true
}

// UpsertSession creates or updates a session from external data (e.g. SDK hook).
func (s *Store) UpsertSession(sess Session) {
	s.mu.Lock()
	defer s.mu.Unlock()
	existing, ok := s.sessions[sess.ID]
	if !ok {
		s.sessions[sess.ID] = &sess
	} else {
		existing.Status = sess.Status
		existing.AgentCount = sess.AgentCount
		if sess.EndedAt != nil {
			existing.EndedAt = sess.EndedAt
		}
	}
}

// Reset clears all data.
func (s *Store) Reset() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.events = s.events[:0]
	s.sessions = make(map[string]*Session)
	s.stats = Stats{
		EventsByType: make(map[string]int),
		ToolCounts:   make(map[string]int),
		ModelCounts:  make(map[string]int),
		TokenHistory: make([]TokenHistoryPoint, 0, 120),
	}
}

// ── Public read API ───────────────────────────────────────────────────────────

type EventFilter struct {
	Type      string
	SessionID string
	AgentID   string
	Source    string
	Since     time.Time
	Limit     int // 0 = no limit
}

func (s *Store) GetEvents(f EventFilter) []Event {
	s.mu.RLock()
	defer s.mu.RUnlock()

	out := make([]Event, 0, 64)
	for i := len(s.events) - 1; i >= 0; i-- {
		e := s.events[i]
		if f.Type != "" && string(e.Type) != f.Type {
			continue
		}
		if f.SessionID != "" && e.SessionID != f.SessionID {
			continue
		}
		if f.AgentID != "" && e.AgentID != f.AgentID {
			continue
		}
		if f.Source != "" && e.Source != f.Source {
			continue
		}
		if !f.Since.IsZero() && e.Timestamp.Before(f.Since) {
			continue
		}
		out = append(out, e)
		if f.Limit > 0 && len(out) >= f.Limit {
			break
		}
	}
	return out
}

func (s *Store) GetSessions(statusFilter string) []Session {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]Session, 0, len(s.sessions))
	for _, sess := range s.sessions {
		if statusFilter != "" && string(sess.Status) != statusFilter {
			continue
		}
		out = append(out, *sess)
	}
	return out
}

func (s *Store) GetStats() Stats {
	s.mu.RLock()
	defer s.mu.RUnlock()
	// shallow copy
	cp := s.stats
	cp.EventsByType = copyIntMap(s.stats.EventsByType)
	cp.ToolCounts = copyIntMap(s.stats.ToolCounts)
	cp.ModelCounts = copyIntMap(s.stats.ModelCounts)
	// Count active sessions
	active := 0
	for _, sess := range s.sessions {
		if sess.Status == SessionActive {
			active++
		}
	}
	cp.ActiveSessions = active
	cp.TotalSessions = len(s.sessions)
	return cp
}

func (s *Store) EventCount() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.events)
}

func (s *Store) Uptime() string {
	return time.Since(s.startedAt).Round(time.Second).String()
}

// ── Subscription (WS broadcast) ───────────────────────────────────────────────

func (s *Store) Subscribe() chan Event {
	ch := make(chan Event, 64)
	s.mu.Lock()
	s.subs[ch] = struct{}{}
	s.mu.Unlock()
	return ch
}

func (s *Store) Unsubscribe(ch chan Event) {
	s.mu.Lock()
	delete(s.subs, ch)
	s.mu.Unlock()
	close(ch)
}

func (s *Store) SubscriberCount() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.subs)
}

// ── Private helpers ───────────────────────────────────────────────────────────

// upsertSession must be called with mu held.
func (s *Store) upsertSession(e Event) {
	if e.SessionID == "" {
		return
	}

	sess, ok := s.sessions[e.SessionID]
	if !ok {
		sess = &Session{
			ID:        e.SessionID,
			Status:    SessionActive,
			StartedAt: e.Timestamp,
			Agents:    []string{},
			Model:     e.Model,
		}
		s.sessions[e.SessionID] = sess
		// Prune oldest sessions if over limit
		if len(s.sessions) > s.cfg.MaxSessions {
			s.pruneOldestSession()
		}
	}

	sess.EventCount++
	sess.TotalTokens += e.InputTokens + e.OutputTokens
	sess.TotalCostUSD += e.CostUSD

	if e.AgentID != "" && !containsStr(sess.Agents, e.AgentID) {
		sess.Agents = append(sess.Agents, e.AgentID)
		sess.AgentCount = len(sess.Agents)
	}

	if e.Type == EvSessionEnd {
		sess.Status = SessionEnded
		t := e.Timestamp
		sess.EndedAt = &t
	}
}

// updateStats must be called with mu held.
func (s *Store) updateStats(e Event) {
	s.stats.TotalEvents++
	s.stats.EventsByType[string(e.Type)]++
	s.stats.TotalTokensIn += e.InputTokens
	s.stats.TotalTokensOut += e.OutputTokens
	s.stats.TotalCostUSD += e.CostUSD

	if e.Tool != "" {
		s.stats.ToolCounts[e.Tool]++
		s.stats.ToolsUsed++
	}
	if e.Model != "" {
		s.stats.ModelCounts[e.Model]++
	}
	if e.Status == "error" {
		s.stats.ErrorCount++
	}

	total := s.stats.TotalEvents
	if total > 0 {
		s.stats.SuccessRate = float64(total-s.stats.ErrorCount) / float64(total) * 100
	}

	// Token history — keep last 120 points
	toks := e.InputTokens + e.OutputTokens
	if toks > 0 {
		s.stats.TokenHistory = append(s.stats.TokenHistory, TokenHistoryPoint{
			Timestamp: e.Timestamp, Tokens: toks,
		})
		if len(s.stats.TokenHistory) > 120 {
			s.stats.TokenHistory = s.stats.TokenHistory[1:]
		}
	}
}

func (s *Store) pruneOldestSession() {
	var oldestID string
	var oldestTime time.Time
	for id, sess := range s.sessions {
		if oldestID == "" || sess.StartedAt.Before(oldestTime) {
			oldestID = id
			oldestTime = sess.StartedAt
		}
	}
	if oldestID != "" {
		delete(s.sessions, oldestID)
	}
}

func newID() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:])
}

func containsStr(ss []string, s string) bool {
	for _, v := range ss {
		if v == s {
			return true
		}
	}
	return false
}

func copyIntMap(m map[string]int) map[string]int {
	cp := make(map[string]int, len(m))
	for k, v := range m {
		cp[k] = v
	}
	return cp
}
