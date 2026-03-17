package main

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/gorilla/mux"
)

// Handlers holds shared dependencies for all HTTP handlers.
type Handlers struct {
	cfg    *Config
	store  *Store
	hub    *Hub
	poller *Poller
}

func NewHandlers(cfg *Config, store *Store, hub *Hub, poller *Poller) *Handlers {
	return &Handlers{cfg: cfg, store: store, hub: hub, poller: poller}
}

// ── Router ────────────────────────────────────────────────────────────────────

func (h *Handlers) Register(r *mux.Router) {
	// Public
	r.HandleFunc("/health", h.Health).Methods(http.MethodGet)

	// WebSocket (auth handled inside ServeWS via upgrader origin check)
	r.HandleFunc("/ws", h.hub.ServeWS)

	// Protected API — all under /api
	api := r.PathPrefix("/api").Subrouter()
	api.Use(RequireAPIKey(h.cfg))

	api.HandleFunc("/events", h.ListEvents).Methods(http.MethodGet)
	api.HandleFunc("/events", h.IngestEvent).Methods(http.MethodPost)
	api.HandleFunc("/events", h.ResetEvents).Methods(http.MethodDelete)
	api.HandleFunc("/events/{id}", h.GetEvent).Methods(http.MethodGet)

	api.HandleFunc("/sessions", h.ListSessions).Methods(http.MethodGet)
	api.HandleFunc("/sessions/{id}", h.GetSession).Methods(http.MethodGet)

	api.HandleFunc("/stats", h.GetStats).Methods(http.MethodGet)

	api.HandleFunc("/poll", h.TriggerPoll).Methods(http.MethodPost)

	api.HandleFunc("/config", h.GetConfig).Methods(http.MethodGet)
}

// ── Health ────────────────────────────────────────────────────────────────────

// GET /health
func (h *Handlers) Health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, HealthResponse{
		Status:     "ok",
		Uptime:     h.store.Uptime(),
		EventCount: h.store.EventCount(),
		Clients:    h.hub.ClientCount(),
		PollerOK:   h.poller != nil && h.poller.IsOK(),
		ServerTime: time.Now().UTC(),
	})
}

// ── Events ────────────────────────────────────────────────────────────────────

// GET /api/events
// Query params:
//
//	type       — filter by EventType
//	session_id — filter by session
//	agent_id   — filter by agent
//	source     — filter by source (sdk | admin_api | manual)
//	since      — RFC3339 timestamp
//	limit      — max results (default 100, max 500)
func (h *Handlers) ListEvents(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	f := EventFilter{
		Type:      q.Get("type"),
		SessionID: q.Get("session_id"),
		AgentID:   q.Get("agent_id"),
		Source:    q.Get("source"),
		Limit:     parseIntParam(q.Get("limit"), 100, 500),
	}
	if s := q.Get("since"); s != "" {
		if t, err := time.Parse(time.RFC3339, s); err == nil {
			f.Since = t
		}
	}

	events := h.store.GetEvents(f)
	writeJSON(w, http.StatusOK, EventsResponse{Events: events, Total: len(events)})
}

// GET /api/events/{id}
func (h *Handlers) GetEvent(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	events := h.store.GetEvents(EventFilter{Limit: 0}) // get all
	for _, e := range events {
		if e.ID == id {
			writeJSON(w, http.StatusOK, e)
			return
		}
	}
	writeError(w, http.StatusNotFound, "event not found")
}

// POST /api/events — manually inject an event
// Body: Event JSON (id and timestamp auto-assigned if missing)
// This is the "manual event injection" endpoint — useful for testing
// or forwarding events from external agents.
func (h *Handlers) IngestEvent(w http.ResponseWriter, r *http.Request) {
	var ev Event
	if err := json.NewDecoder(r.Body).Decode(&ev); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
		return
	}
	if ev.Type == "" {
		writeError(w, http.StatusBadRequest, "event type is required")
		return
	}
	if ev.ID == "" {
		ev.ID = newID()
	}
	ev.Source = "manual"

	if ok := h.store.AddEvent(ev); !ok {
		writeError(w, http.StatusForbidden, "event type is filtered — update FILTERED_EVENT_TYPES to allow it")
		return
	}

	writeJSON(w, http.StatusCreated, ev)
}

// DELETE /api/events — reset all events and stats
func (h *Handlers) ResetEvents(w http.ResponseWriter, r *http.Request) {
	h.store.Reset()
	writeJSON(w, http.StatusOK, map[string]string{"status": "reset complete"})
}

// ── Sessions ──────────────────────────────────────────────────────────────────

// GET /api/sessions
// Query params:
//
//	status — "active" | "ended"
func (h *Handlers) ListSessions(w http.ResponseWriter, r *http.Request) {
	status := r.URL.Query().Get("status")
	sessions := h.store.GetSessions(status)
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"sessions": sessions,
		"total":    len(sessions),
	})
}

// GET /api/sessions/{id}
func (h *Handlers) GetSession(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	sessions := h.store.GetSessions("")
	for _, s := range sessions {
		if s.ID == id {
			writeJSON(w, http.StatusOK, s)
			return
		}
	}
	writeError(w, http.StatusNotFound, "session not found")
}

// ── Stats ─────────────────────────────────────────────────────────────────────

// GET /api/stats
func (h *Handlers) GetStats(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, h.store.GetStats())
}

// ── Poller ────────────────────────────────────────────────────────────────────

// POST /api/poll — trigger an immediate Admin API poll (useful for testing)
func (h *Handlers) TriggerPoll(w http.ResponseWriter, r *http.Request) {
	if h.poller == nil || h.cfg.AnthropicAdminKey == "" {
		writeError(w, http.StatusServiceUnavailable, "poller not configured — set ANTHROPIC_ADMIN_KEY")
		return
	}
	go h.poller.poll()
	writeJSON(w, http.StatusAccepted, map[string]string{"status": "poll triggered"})
}

// ── Config introspection ──────────────────────────────────────────────────────

// GET /api/config — returns the active (sanitised) configuration
// API key values are redacted.
func (h *Handlers) GetConfig(w http.ResponseWriter, r *http.Request) {
	filtered := make([]string, 0, len(h.cfg.FilteredEventTypes))
	for k := range h.cfg.FilteredEventTypes {
		filtered = append(filtered, k)
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"server_port":          h.cfg.ServerPort,
		"allowed_origins":      h.cfg.AllowedOrigins,
		"poll_interval_sec":    h.cfg.PollIntervalSec.Seconds(),
		"usage_window_minutes": h.cfg.UsageWindowMinutes,
		"max_events":           h.cfg.MaxEvents,
		"max_sessions":         h.cfg.MaxSessions,
		"filtered_event_types": filtered,
		"anthropic_key_set":    h.cfg.AnthropicAdminKey != "",
		"api_key_set":          h.cfg.APIKey != "",
		"ws_clients":           h.hub.ClientCount(),
	})
}

// ── Helpers ───────────────────────────────────────────────────────────────────

func parseIntParam(s string, def, max int) int {
	if s == "" {
		return def
	}
	v, err := strconv.Atoi(s)
	if err != nil || v <= 0 {
		return def
	}
	if v > max {
		return max
	}
	return v
}
