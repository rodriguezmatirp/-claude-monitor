package main

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

// Hub manages all active WebSocket connections and fans out events
// from the Store to every connected client.
type Hub struct {
	cfg      *Config
	store    *Store
	upgrader websocket.Upgrader
	mu       sync.RWMutex
	clients  map[*wsClient]struct{}
}

type wsClient struct {
	conn   *websocket.Conn
	send   chan []byte
	hub    *Hub
	remote string
}

func NewHub(cfg *Config, store *Store) *Hub {
	h := &Hub{
		cfg:     cfg,
		store:   store,
		clients: make(map[*wsClient]struct{}),
		upgrader: websocket.Upgrader{
			ReadBufferSize:  1024,
			WriteBufferSize: 4096,
			CheckOrigin: func(r *http.Request) bool {
				origin := r.Header.Get("Origin")
				if origin == "" || origin == "null" {
					return true
				}
				for _, o := range cfg.AllowedOrigins {
					if o == "*" || o == origin {
						return true
					}
				}
				log.Printf("[ws] rejected origin: %s", origin)
				return false
			},
		},
	}
	return h
}

// Start listens to the Store's broadcast channel and fans events out to clients.
func (h *Hub) Start() {
	ch := h.store.Subscribe()
	go func() {
		for ev := range ch {
			msg := WSMessage{Kind: "event", Payload: ev}
			b, err := json.Marshal(msg)
			if err != nil {
				continue
			}
			h.broadcast(b)
		}
	}()

	// Periodically push stats snapshot to all clients
	go func() {
		t := time.NewTicker(5 * time.Second)
		defer t.Stop()
		for range t.C {
			stats := h.store.GetStats()
			msg := WSMessage{Kind: "stats", Payload: stats}
			b, err := json.Marshal(msg)
			if err != nil {
				continue
			}
			h.broadcast(b)
		}
	}()
}

// ServeWS upgrades an HTTP connection to WebSocket and registers the client.
func (h *Hub) ServeWS(w http.ResponseWriter, r *http.Request) {
	conn, err := h.upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("[ws] upgrade failed: %v", err)
		return
	}

	client := &wsClient{
		conn:   conn,
		send:   make(chan []byte, 256),
		hub:    h,
		remote: r.RemoteAddr,
	}

	h.mu.Lock()
	h.clients[client] = struct{}{}
	h.mu.Unlock()

	log.Printf("[ws] client connected: %s (total=%d)", client.remote, h.ClientCount())

	// Start writer pump and send initial snapshot synchronously so we don't
	// race with channel closure on disconnect.
	go client.writePump(h.cfg)
	client.sendSnapshot()
	client.readPump(h.cfg) // blocks until client disconnects

	h.mu.Lock()
	delete(h.clients, client)
	h.mu.Unlock()
	// Do not close client.send here; writePump will exit when conn closes.
	log.Printf("[ws] client disconnected: %s (total=%d)", client.remote, h.ClientCount())
}

func (h *Hub) broadcast(msg []byte) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	for c := range h.clients {
		select {
		case c.send <- msg:
		default:
			log.Printf("[ws] slow client %s — dropping message", c.remote)
		}
	}
}

func (h *Hub) ClientCount() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.clients)
}

// ── wsClient pumps ────────────────────────────────────────────────────────────

func (c *wsClient) sendSnapshot() {
	// Send the last N events so the client has something to show immediately
	events := c.hub.store.GetEvents(EventFilter{Limit: 100})
	msg := WSMessage{Kind: "snapshot", Payload: EventsResponse{Events: events, Total: len(events)}}
	b, err := json.Marshal(msg)
	if err != nil {
		return
	}
	select {
	case c.send <- b:
	default:
	}
}

// writePump pumps messages from the send channel to the WebSocket connection.
func (c *wsClient) writePump(cfg *Config) {
	ticker := time.NewTicker(cfg.WSPingPeriod)
	defer func() {
		ticker.Stop()
		c.conn.Close()
	}()

	for {
		select {
		case msg, ok := <-c.send:
			c.conn.SetWriteDeadline(time.Now().Add(cfg.WSWriteWait))
			if !ok {
				c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			if err := c.conn.WriteMessage(websocket.TextMessage, msg); err != nil {
				return
			}

		case <-ticker.C:
			c.conn.SetWriteDeadline(time.Now().Add(cfg.WSWriteWait))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

// readPump reads (and discards) incoming messages, handles pong, and detects disconnects.
func (c *wsClient) readPump(cfg *Config) {
	defer c.conn.Close()
	c.conn.SetReadLimit(cfg.WSMaxMsgBytes)
	c.conn.SetReadDeadline(time.Now().Add(cfg.WSPongWait))
	c.conn.SetPongHandler(func(string) error {
		c.conn.SetReadDeadline(time.Now().Add(cfg.WSPongWait))
		return nil
	})

	for {
		// We don't process inbound messages — just drain to detect close
		if _, _, err := c.conn.ReadMessage(); err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseNormalClosure) {
				log.Printf("[ws] unexpected close from %s: %v", c.remote, err)
			}
			return
		}
	}
}
