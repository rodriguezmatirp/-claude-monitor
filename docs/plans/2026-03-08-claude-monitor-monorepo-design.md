# Claude Monitor Monorepo Design

**Date:** 2026-03-08

## Overview

Restructure the existing `claude-monitor` (Go backend) and `claude-monitor-fe` (Vite frontend) into a single git monorepo at `claude-monitor/` with `server/` and `client/` subdirectories.

## Structure

```
claude-monitor/          ← git root
├── server/              ← Go backend (moved from claude-monitor root)
│   ├── main.go
|   |--- ....
│   ├── go.mod
│   ├── go.sum
│   ├── Dockerfile
│   ├── docker-compose.yml
│   └── *.go / *_test.go
├── client/              ← Frontend (copied from claude-monitor-fe)
│   ├── src/
│   ├── index.html
│   ├── package.json
│   ├── vite.config.js
│   └── ...
└── .gitignore
```

## Approach

Option A — Restructure in-place:
1. Create `server/` subdirectory inside existing `claude-monitor/`
2. Move all Go/config files into `server/`
3. Copy `claude-monitor-fe/` contents (excluding `node_modules/`, `dist/`) into `client/`
4. Add root `.gitignore`
5. `git init` at repo root + initial commit
