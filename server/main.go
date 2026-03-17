package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gorilla/mux"
)

// corsWrap wraps any http.Handler and handles CORS completely outside gorilla/mux.
// gorilla/mux r.Use() only fires on matched routes — OPTIONS preflights for
// unregistered paths get 405 before middleware runs. Wrapping at the net/http
// level means every request, matched or not, gets CORS headers first.
func corsWrap(allowedOrigins []string, next http.Handler) http.Handler {
	originSet := make(map[string]bool, len(allowedOrigins))
	for _, o := range allowedOrigins {
		originSet[o] = true
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")

		// Allow the origin if it's in the whitelist, or if "*" is in the list
		if origin != "" && (originSet["*"] || originSet[origin]) {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
			w.Header().Set("Access-Control-Allow-Credentials", "true")
			w.Header().Set("Access-Control-Max-Age", "86400")
			w.Header().Set("Vary", "Origin")
		}

		// Preflight — respond immediately, don't forward to the router
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func main() {
	log.SetFlags(log.LstdFlags | log.Lshortfile)
	log.Println("╔═══════════════════════════════════════╗")
	log.Println("║   Claude Code Activity Monitor        ║")
	log.Println("║   Backend  ·  Go  ·  WebSocket+REST   ║")
	log.Println("╚═══════════════════════════════════════╝")

	cfg := LoadConfig()
	store := NewStore(cfg)
	hub := NewHub(cfg, store)
	poller := NewPoller(cfg, store)

	r := mux.NewRouter()
	r.Use(RecoveryMiddleware)
	r.Use(LoggingMiddleware)

	handlers := NewHandlers(cfg, store, hub, poller)
	handlers.Register(r)

	hub.Start()
	poller.Start()

	// Wrap the entire router — CORS runs before gorilla/mux touches the request
	srv := &http.Server{
		Addr:        cfg.Addr(),
		Handler:     corsWrap(cfg.AllowedOrigins, r),
		ReadTimeout: cfg.ReadTimeout,
		// No WriteTimeout — it kills long-lived WebSocket connections
		IdleTimeout: 120 * time.Second,
	}

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		log.Printf("[server] Listening on http://%s", cfg.Addr())
		log.Printf("[server] WebSocket: ws://%s/ws", cfg.Addr())
		log.Printf("[server] REST API:  http://%s/api/", cfg.Addr())
		log.Printf("[server] Health:    http://%s/health", cfg.Addr())
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("[server] fatal: %v", err)
		}
	}()

	<-quit
	log.Println("[server] Shutting down…")
	poller.Stop()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("[server] forced shutdown: %v", err)
	}
	log.Println("[server] Stopped.")
}
