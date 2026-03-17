# Claude Monitor — Frontend

React + Vite frontend for the Claude Code Activity Monitor backend.

## Screenshots

| Dark mode | Light mode |
|-----------|------------|
| ![Dashboard — Dark Mode](../docs/screenshots/dashboard-dark.png) | ![Dashboard — Light Mode](../docs/screenshots/dashboard-light.png) |

| Agents Graph | Sessions |
|--------------|----------|
| ![Agents Graph](../docs/screenshots/agents-graph.png) | ![Sessions](../docs/screenshots/sessions.png) |

## Quick Start

```bash
npm install
npm run dev
# Open http://localhost:5173
# Enter your backend URL + API key in Settings (⚙)
```

## Build for production

```bash
npm run build    # outputs to /dist
npm run preview  # preview the production build
```

## Stack

- **React 18** + **Vite 5**
- **Recharts** — token and cost charts
- **Lucide React** — icons
- **IBM Plex Sans / Mono** — typography

## Project Structure

```
src/
├── components/
│   ├── AgentsGraph.jsx      SVG node graph with active edge animation
│   ├── Charts.jsx           Token, cost, tool, model charts
│   ├── ConfigPanel.jsx      Live backend config + health + actions
│   ├── ConnectionBar.jsx    WS status, ping, reconnect
│   ├── EventFeed.jsx        Filterable, searchable, expandable event list
│   ├── KpiStrip.jsx         Top-level KPI cards
│   ├── SessionTracker.jsx   Per-session cards with stats
│   ├── SettingsModal.jsx    Backend URL + API key settings
│   └── ui.jsx               Shared primitives (Badge, Dot, Meter…)
├── hooks/
│   ├── useApi.js            REST API wrapper
│   ├── useMonitor.js        Central event/stats state
│   └── useWebSocket.js      WS connection with auto-reconnect
├── lib/
│   ├── constants.js         Event types, graph nodes/edges
│   └── utils.js             Formatting helpers + localStorage
├── App.jsx                  Root layout
├── app.css                  Component styles + layout
└── index.css                Design tokens + reset + animations
```

## Connecting to the Backend

1. Click **⚙ Settings** in the top-right
2. Set **Backend REST URL**: `http://localhost:8080`
3. Set **WebSocket URL**: `ws://localhost:8080/ws`
4. Set **API Key**: your `API_KEY` from the backend `.env`
5. Click **Save & Reconnect**

The Vite dev server proxies `/api` and `/ws` to `localhost:8080` automatically,
so in dev mode you can also just use `/api` as the REST URL.

## Features

| Panel | Description |
|-------|-------------|
| **Event Feed** | Live stream of all events, filterable by type, searchable, expandable rows |
| **Agents Graph** | SVG topology of agents — active edges animate, click node for details |
| **Sessions** | Cards per session: ID, duration, agents, tokens, cost, status |
| **Config** | Live backend config, health check, trigger poll, reset events |
| **KPI Strip** | Events, sessions, agents, tokens, cost, success rate |
| **Token Chart** | Rolling area chart of input/output tokens |
| **Cost Chart** | Per-event cost bar chart |
| **Tool Breakdown** | Bar chart of most-used tools |
| **Model Usage** | Breakdown by model |
| **Connection Bar** | WS status, ping latency, reconnect / disconnect |
