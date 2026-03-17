# Claude Code Activity Monitor — Backend

Go backend providing **WebSocket + REST API** for the Claude Code Activity Monitor dashboard.

## Quick Start

```bash
# 1. Configure
cp .env.example .env
# Edit .env — set API_KEY and optionally ANTHROPIC_ADMIN_KEY

# 2. Run
docker-compose up --build

# 3. Done
# WebSocket:   ws://localhost:8080/ws
# REST API:    http://localhost:8080/api/
# Health:      http://localhost:8080/health
```

---

## Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                      Go Backend                             │
│                                                             │
│  ┌──────────┐    ┌──────────┐    ┌──────────────────────┐  │
│  │  Poller  │───▶│  Store   │───▶│  WebSocket Hub       │  │
│  │(Admin API│    │(in-memory│    │  (fan-out to clients) │  │
│  │ polling) │    │+ pruning)│    └──────────────────────┘  │
│  └──────────┘    └────┬─────┘                              │
│                       │                                     │
│                  ┌────▼─────┐                              │
│                  │  REST API │                              │
│                  │ /api/*    │                              │
│                  └──────────┘                              │
└─────────────────────────────────────────────────────────────┘
         ▲                          ▲
         │ polls every N sec        │ WS + HTTP
  api.anthropic.com           Dashboard frontend
```

---

## REST API Reference

All `/api/*` endpoints require:
```
Authorization: Bearer <API_KEY>
```

### Events

| Method | Path | Description |
|--------|------|-------------|
| `GET`  | `/api/events` | List events (filterable) |
| `POST` | `/api/events` | Manually inject an event |
| `DELETE` | `/api/events` | Reset all events & stats |
| `GET`  | `/api/events/{id}` | Get a single event |

**GET /api/events query params:**

| Param | Description |
|-------|-------------|
| `type` | Filter by event type (e.g. `PreToolUse`) |
| `session_id` | Filter by session |
| `agent_id` | Filter by agent |
| `source` | `sdk` \| `admin_api` \| `manual` |
| `since` | RFC3339 timestamp — only return events after this |
| `limit` | Max results (default: 100, max: 500) |

**POST /api/events body:**
```json
{
  "type": "PreToolUse",
  "session_id": "sess-0001",
  "agent_id": "main",
  "tool": "Bash",
  "command": "ls -la",
  "status": "ok",
  "input_tokens": 120,
  "output_tokens": 45,
  "model": "claude-sonnet-4"
}
```

### Sessions

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/api/sessions` | List sessions (`?status=active\|ended`) |
| `GET` | `/api/sessions/{id}` | Get a single session |

### Stats

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/api/stats` | Aggregated stats snapshot |

### Poller

| Method | Path | Description |
|--------|------|-------------|
| `POST` | `/api/poll` | Trigger an immediate Admin API poll |

### Config

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/api/config` | Active configuration (keys redacted) |

---

## WebSocket

Connect to `ws://localhost:8080/ws` with header `Authorization: Bearer <API_KEY>`.

**Messages you'll receive:**

| Kind | Description |
|------|-------------|
| `snapshot` | Sent on connect — last 100 events |
| `event` | Emitted in real-time for every new event |
| `stats` | Stats snapshot pushed every 5 seconds |

**Message format:**
```json
{ "kind": "event", "payload": { ...Event } }
{ "kind": "stats", "payload": { ...Stats } }
{ "kind": "snapshot", "payload": { "events": [...], "total": 100 } }
```

---

## Configuration Reference

All configuration is via environment variables (`.env` file):

| Variable | Default | Description |
|----------|---------|-------------|
| `PORT` | `8080` | HTTP port |
| `API_KEY` | — | **Required.** Bearer token for all API access |
| `ANTHROPIC_ADMIN_KEY` | — | Admin API key (sk-ant-admin…). Polling disabled if blank |
| `ANTHROPIC_BASE_URL` | `https://api.anthropic.com` | Override for proxies |
| `POLL_INTERVAL_SEC` | `60` | How often to poll the Admin API |
| `USAGE_WINDOW_MINUTES` | `60` | Look-back window for usage data |
| `ALLOWED_ORIGINS` | `http://localhost:3000,...` | CORS allowed origins (comma-separated) |
| `MAX_EVENTS` | `1000` | Max events in memory (oldest 10% pruned when exceeded) |
| `MAX_SESSIONS` | `200` | Max sessions in memory |
| `FILTERED_EVENT_TYPES` | _(none)_ | Comma-separated event types to drop |
| `WS_WRITE_WAIT_SEC` | `10` | WS write deadline |
| `WS_PONG_WAIT_SEC` | `60` | WS pong deadline |
| `WS_PING_PERIOD_SEC` | `54` | WS ping interval (must be < pong wait) |

---

## Event Types

| Type | Source | Description |
|------|--------|-------------|
| `PreToolUse` | SDK | Before a tool is called |
| `PostToolUse` | SDK | After a tool completes |
| `SubagentStart` | SDK | A subagent session begins |
| `SubagentStop` | SDK | A subagent session ends |
| `SessionStart` | SDK | Top-level session starts |
| `SessionEnd` | SDK | Top-level session ends |
| `UserPromptSubmit` | SDK | User submits a prompt |
| `ToolError` | SDK | A tool call fails |
| `UsagePoll` | Admin API | Token usage data from polling |
| `CostPoll` | Admin API | Cost data from polling |

---

## Filtering Events

Set `FILTERED_EVENT_TYPES` in `.env` to drop noisy events:

```env
# Drop pre-tool events and admin API polls
FILTERED_EVENT_TYPES=PreToolUse,UsagePoll,CostPoll
```

Filtered events are silently discarded before storing or broadcasting.

---

## Forwarding Events from Claude Code SDK

Instrument your Claude Code integration to POST events to the backend:

```typescript
// In your Claude Code hook
import Anthropic from "@anthropic-ai/sdk";

const client = new Anthropic();
client.beta.messages.stream({ ... })
  .on("message", async (msg) => {
    await fetch("http://localhost:8080/api/events", {
      method: "POST",
      headers: {
        "Authorization": "Bearer YOUR_API_KEY",
        "Content-Type": "application/json",
      },
      body: JSON.stringify({
        type: "PostToolUse",
        session_id: currentSessionId,
        agent_id: "main",
        input_tokens: msg.usage.input_tokens,
        output_tokens: msg.usage.output_tokens,
        model: msg.model,
        source: "sdk",
      }),
    });
  });
```
