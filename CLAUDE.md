# Claude Monitor — Monorepo

This is a monorepo containing the Claude Code Activity Monitor.

| Directory | Stack | Description |
|-----------|-------|-------------|
| `server/` | Go | WebSocket + REST API backend |
| `client/` | React + Vite | Dashboard frontend |

## Quick Start

```bash
# Backend
cd server
cp .env.example .env   # set API_KEY (and optionally ANTHROPIC_ADMIN_KEY)
docker-compose up --build

# Frontend
cd client
npm install
npm run dev
```

## Detailed Docs

- **Backend:** [`server/CLAUDE.md`](server/CLAUDE.md) — architecture, API reference, configuration
- **Frontend:** [`client/README.md`](client/README.md) — components, hooks, connecting to backend
