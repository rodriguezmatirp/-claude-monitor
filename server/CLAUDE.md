# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Overview

Go backend providing WebSocket + REST API for a Claude Code Activity Monitor dashboard. It ingests events from the Claude Code SDK and polls the Anthropic Admin API, storing everything in-memory and broadcasting to WebSocket clients in real-time.

## Commands

```bash
# Run locally (requires API_KEY env var)
go run *.go

# Build binary
go build -ldflags="-w -s" -o claude-monitor .

# Run with Docker (recommended)
cp .env.example .env   # then set API_KEY (and optionally ANTHROPIC_ADMIN_KEY)
docker-compose up --build
```

Run the test suite with:

```bash
go test ./...
# With race detector:
go test -race ./...
```

## Architecture

The server is composed of five collaborating components:

- **Store** (`store.go`) — thread-safe in-memory store for events and sessions (RWMutex). Auto-prunes oldest 10% of events when `MAX_EVENTS` is exceeded. Computes aggregated `Stats` on demand. Publishes new events to a channel consumed by the Hub.
- **Hub** (`hub.go`) — manages WebSocket connections, fans out events to all clients, sends periodic stats snapshots every 5 seconds, and implements ping/pong keepalive. Slow clients are skipped (non-blocking send via `select default`).
- **Poller** (`poller.go`) — background goroutine that polls the Anthropic Admin API for usage/cost data and injects `UsagePoll`/`CostPoll` events into the Store.
- **Handlers** (`handlers.go`) — REST API over `/api/*` (all require Bearer token). `/ws` upgrades to WebSocket. Key endpoints: `GET/POST /api/events`, `GET /api/sessions`, `GET /api/stats`, `POST /api/poll`.
- **Middleware** (`middleware.go`) — `RequireAPIKey` (Bearer token validation), logging, panic recovery, CORS.

`main.go` wires everything together: creates Store → Hub → Poller → registers routes → starts server with graceful shutdown on SIGINT/SIGTERM.

## Configuration

All config is via environment variables (see `.env.example`). Required: `API_KEY`. Optional but enables polling: `ANTHROPIC_ADMIN_KEY`.

Key vars:
- `PORT` / `HOST` — server bind (default `8080` / `0.0.0.0`)
- `ALLOWED_ORIGINS` — CORS whitelist (default `localhost:3000,localhost:5173`)
- `MAX_EVENTS` / `MAX_SESSIONS` — in-memory limits (default `1000` / `200`)
- `POLL_INTERVAL_SEC` — Admin API poll frequency (default `60`)
- `FILTERED_EVENT_TYPES` — comma-separated event types to drop before storing

## Data Flow

SDK/manual → `POST /api/events` → Store → Hub channel → WebSocket broadcast
Admin API → Poller → Store → Hub channel → WebSocket broadcast
Dashboard → `GET /api/stats` or `/ws` → real-time stats + events

## Key Implementation Notes

- HTTP server intentionally has **no WriteTimeout** to avoid killing long-lived WebSocket connections.
- Docker image uses a **scratch** base (CGO_ENABLED=0, static binary) — no shell available in production container.
- WebSocket upgrader validates `Origin` against `ALLOWED_ORIGINS` for CORS security.
- Sessions are auto-created/closed based on `SessionStart`/`SessionEnd` event types.
