# Claude Monitor

A real-time activity dashboard for [Claude Code](https://claude.ai/code). Ingest events from the Claude Code SDK hooks, visualise token usage, costs, tool calls, sessions, and agent graphs — all updating live over WebSocket.

![Dashboard — Dark Mode](docs/screenshots/event-feed-dark.png)
![Dashboard — Light Mode](docs/screenshots/dashboard-light.png)

---

## Features

| Feature | Description |
|---------|-------------|
| **Live Event Feed** | Real-time stream of every SDK hook event, filterable by type and searchable |
| **Agent Graph** | SVG topology of active agents with animated edges during tool calls |
| **Session Tracker** | Per-session cards: duration, agents, tokens, estimated cost, status |
| **KPI Strip** | Top-level counters — events, sessions, agents, tokens, cost, success rate |
| **Token & Cost Charts** | Rolling area and bar charts for input/output tokens and per-event cost |
| **Tool & Model Breakdown** | Bar charts of most-used tools and model distribution |
| **Config Panel** | Live backend config, health check, manual poll trigger, event reset |
| **WebSocket Keepalive** | Auto-reconnect with ping/pong latency display |
| **Dark / Light Mode** | System-respecting theme with manual toggle |

---

## Architecture

```
┌────────────────────────────────────────────────────────────────────┐
│                          Monorepo                                  │
│                                                                    │
│  ┌──────────────────────────┐    ┌──────────────────────────────┐  │
│  │       server/ (Go)       │    │     client/ (React+Vite)     │  │
│  │                          │    │                              │  │
│  │  POST /api/events        │◀───│  fetch() + WebSocket         │  │
│  │  GET  /api/stats         │───▶│  useMonitor / useWebSocket   │  │
│  │  ws://…/ws               │    │  Recharts + SVG graph        │  │
│  │                          │    │                              │  │
│  │  Store ──▶ Hub ──▶ WS    │    └──────────────────────────────┘  │
│  │  Poller (Admin API)      │                                      │
│  └──────────────────────────┘                                      │
│             ▲                                                      │
│  Claude Code SDK hooks (PostToolUse, SessionStart, …)              │
└────────────────────────────────────────────────────────────────────┘
```

**Server components:**
- **Store** — thread-safe in-memory store (RWMutex), auto-prunes oldest 10% when `MAX_EVENTS` exceeded
- **Hub** — WebSocket fan-out, stats snapshots every 5 s, ping/pong keepalive
- **Poller** — polls Anthropic Admin API for usage/cost and injects events
- **Handlers** — REST API `/api/*`, all Bearer-token protected
- **Middleware** — auth, logging, panic recovery, CORS

---

## Repository Structure

```
claude-monitor/
├── server/                  # Go backend
│   ├── main.go              # Wires everything; graceful shutdown
│   ├── store.go             # In-memory store + Stats
│   ├── hub.go               # WebSocket hub
│   ├── poller.go            # Admin API poller
│   ├── handlers.go          # REST + WS handlers
│   ├── middleware.go        # Auth, logging, CORS
│   ├── models.go            # Shared types (Event, Session, Stats)
│   ├── config.go            # Env-var config
│   ├── Dockerfile           # Multi-stage → scratch image
│   ├── docker-compose.yml
│   └── .env.example
└── client/                  # React + Vite frontend
    ├── src/
    │   ├── components/      # AgentsGraph, Charts, EventFeed, …
    │   ├── hooks/           # useApi, useMonitor, useWebSocket
    │   └── lib/             # constants, utils, demoData
    ├── index.html
    ├── vite.config.js
    └── package.json
```

---

## Quick Start

### Prerequisites

- **Go 1.21+** (or Docker) for the backend
- **Node.js 18+** for the frontend

### 1. Backend

```bash
cd server

# Copy and edit env file
cp .env.example .env
# Required: API_KEY=your-secret-key
# Optional: ANTHROPIC_ADMIN_KEY=sk-ant-admin-...

# Option A — Docker (recommended)
docker-compose up --build

# Option B — Run directly
go run *.go
```

Backend available at `http://localhost:8080`.

### 2. Frontend

```bash
cd client
npm install
npm run dev
# Open http://localhost:5173
```

In the dashboard, click **⚙ Settings** and enter:
- **REST URL:** `http://localhost:8080`
- **WebSocket URL:** `ws://localhost:8080/ws`
- **API Key:** value of `API_KEY` from your `.env`

### 3. Forward Claude Code events

Add a hook to your Claude Code `settings.json` (or `settings.local.json`):

```json
{
  "hooks": {
    "PostToolUse": [
      {
        "matcher": "",
        "hooks": [
          {
            "type": "command",
            "command": "curl -s -X POST http://localhost:8080/api/events -H 'Authorization: Bearer YOUR_API_KEY' -H 'Content-Type: application/json' -d @-"
          }
        ]
      }
    ]
  }
}
```

Claude Code will pipe hook payloads directly to the monitor.

---

## Configuration Reference

All configuration is via environment variables in `server/.env`:

| Variable | Default | Description |
|----------|---------|-------------|
| `API_KEY` | — | **Required.** Bearer token for all API access |
| `PORT` | `8080` | HTTP listen port |
| `HOST` | `0.0.0.0` | HTTP listen host |
| `ANTHROPIC_ADMIN_KEY` | — | Admin API key (`sk-ant-admin-…`). Polling disabled if blank |
| `ANTHROPIC_BASE_URL` | `https://api.anthropic.com` | Override for proxies |
| `POLL_INTERVAL_SEC` | `60` | Admin API poll frequency (seconds) |
| `USAGE_WINDOW_MINUTES` | `60` | Look-back window for usage data |
| `ALLOWED_ORIGINS` | `http://localhost:3000,...` | CORS whitelist (comma-separated) |
| `MAX_EVENTS` | `1000` | Max events stored (oldest 10% pruned when exceeded) |
| `MAX_SESSIONS` | `200` | Max sessions stored |
| `FILTERED_EVENT_TYPES` | _(none)_ | Event types to silently drop (comma-separated) |

---

## API Reference

All `/api/*` endpoints require `Authorization: Bearer <API_KEY>`.

### Events

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/api/events` | List events — filter by `type`, `session_id`, `agent_id`, `source`, `since`, `limit` |
| `POST` | `/api/events` | Inject an event |
| `DELETE` | `/api/events` | Reset all events and stats |
| `GET` | `/api/events/{id}` | Get a single event |

### Sessions & Stats

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/api/sessions` | List sessions (`?status=active\|ended`) |
| `GET` | `/api/sessions/{id}` | Get a single session |
| `GET` | `/api/stats` | Aggregated stats snapshot |
| `POST` | `/api/poll` | Trigger an immediate Admin API poll |
| `GET` | `/api/config` | Active configuration (keys redacted) |

### WebSocket

Connect to `ws://localhost:8080/ws` with `Authorization: Bearer <API_KEY>`.

| Message kind | When | Payload |
|-------------|------|---------|
| `snapshot` | On connect | Last 100 events + total count |
| `event` | Real-time | New event |
| `stats` | Every 5 s | Aggregated stats |

---

## Event Types

| Type | Source | Description |
|------|--------|-------------|
| `PreToolUse` | SDK | Before a tool call |
| `PostToolUse` | SDK | After a tool completes |
| `SubagentStart` | SDK | Subagent session begins |
| `SubagentStop` | SDK | Subagent session ends |
| `SessionStart` | SDK | Top-level session starts |
| `SessionEnd` | SDK | Top-level session ends |
| `UserPromptSubmit` | SDK | User submits a prompt |
| `ToolError` | SDK | Tool call fails |
| `UsagePoll` | Admin API | Token usage from polling |
| `CostPoll` | Admin API | Cost data from polling |

---

## Screenshots

### Event Feed — Dark Mode
![Event feed dark](docs/screenshots/event-feed-dark.png)

### Dashboard — Light Mode
![Dashboard light](docs/screenshots/dashboard-light.png)

### Agents Graph
![Agent graph](docs/screenshots/agents-graph.png)

### Sessions View
![Sessions](docs/screenshots/sessions.png)

### Config Panel
![Config](docs/screenshots/config.png)

---

## Tech Stack

| Layer | Technology |
|-------|------------|
| Backend | Go 1.21, `gorilla/websocket`, `net/http` |
| Frontend | React 18, Vite 5, Recharts, Lucide React |
| Typography | IBM Plex Sans / Mono |
| Container | Docker (multi-stage, scratch base image) |

---

## License

MIT
