# Multi-Agent Pipeline Design

**Date:** 2026-03-17

## Overview

An on-demand, parallel multi-agent pipeline for the claude-monitor monorepo. Triggered via `/pipeline "<task>"`, it detects changed files (git diff), runs domain-specific agent pipelines for `server/` (Go) and `client/` (React) in parallel, and produces reviewed, implemented, documented, and tested code.

## Trigger

Custom slash command: `.claude/commands/pipeline.md`

```bash
/pipeline "add rate limiting to POST /api/events"   # BE + FE if files changed in both
/pipeline "fix the AgentsGraph flicker bug"          # FE only
/pipeline                                            # no task — review + docs + tests only
```

## Agent Inventory

All agents live in `.claude/agents/`.

### Backend (Go) — `server/`

| Agent file | Role |
|---|---|
| `go-reviewer.md` | Reads git diff, checks idiomatic Go standards, outputs structured findings |
| `go-implementer.md` | Receives findings + task description, fixes issues and implements |
| `go-doc-writer.md` | Updates inline godoc, `server/CLAUDE.md`, `server/README.md`, API reference |
| `go-test-writer.md` | Writes + runs tests for changed `.go` files (already exists) |
| `be-pipeline.md` | Orchestrates: review → implement → [docs + tests in parallel] |

### Frontend (React) — `client/`

| Agent file | Role |
|---|---|
| `fe-reviewer.md` | Reads git diff, checks React/Vite/JS best practices |
| `fe-implementer.md` | Fixes review findings + implements requested changes |
| `fe-doc-writer.md` | Updates JSDoc, `client/README.md`, component prop tables |
| `fe-test-writer.md` | Writes Vitest + React Testing Library tests |
| `fe-pipeline.md` | Orchestrates: review → implement → [docs + tests in parallel] |

### Orchestration

| File | Role |
|---|---|
| `.claude/commands/pipeline.md` | Top-level slash command — detects changed files, spawns BE + FE pipelines in parallel |

## Pipeline Flow

```
/pipeline "<task description>"
         │
         ├── git diff → detect changed files
         │     ├── server/*.go changed? → queue be-pipeline
         │     └── client/src/* changed? → queue fe-pipeline
         │
         ├── [parallel]
         │     ├── be-pipeline
         │     │     ├─ 1. go-reviewer      → structured findings (severity / file / line / suggestion)
         │     │     ├─ 2. go-implementer   ← findings + task desc + changed files
         │     │     └─ 3. [parallel]
         │     │           ├─ go-doc-writer
         │     │           └─ go-test-writer
         │     │
         │     └── fe-pipeline
         │           ├─ 1. fe-reviewer      → structured findings
         │           ├─ 2. fe-implementer   ← findings + task desc + changed files
         │           └─ 3. [parallel]
         │                 ├─ fe-doc-writer
         │                 └─ fe-test-writer
         │
         └── orchestrator collects summaries → final report to user
```

## Data Passed Between Agents

- **Reviewer → Implementer:** Structured markdown findings list (severity, file, line, suggestion)
- **Command → all agents:** `git diff` output + user's task description
- **Each agent → pipeline:** Summary block collected for final report

## Agent Personas

| Agent | Persona |
|---|---|
| `go-reviewer` | Senior Go engineer — flags non-idiomatic patterns, missing error handling, race conditions, naming violations (golint/staticcheck reasoning) |
| `go-implementer` | Principal Go engineer — minimal changes, respects Store/Hub/Poller/Handlers architecture, no over-engineering |
| `go-doc-writer` | Technical writer with Go expertise — updates CLAUDE.md architecture section, README, adds godoc only where missing |
| `fe-reviewer` | Senior React engineer — flags missing keys, prop-type issues, hook rule violations, unnecessary re-renders |
| `fe-implementer` | Principal React/Vite engineer — maintains existing component/hook patterns |
| `fe-doc-writer` | Updates client/README.md, JSDoc on hooks/utils, component prop tables |
| `fe-test-writer` | Mirrors go-test-writer but uses Vitest + React Testing Library |
| `be-pipeline` / `fe-pipeline` | Pure orchestrators — no code opinions, dispatch and collect only |

## File Layout After Implementation

```
.claude/
  agents/
    go-reviewer.md        (new)
    go-implementer.md     (new)
    go-doc-writer.md      (new)
    go-test-writer.md     (exists)
    fe-reviewer.md        (new)
    fe-implementer.md     (new)
    fe-doc-writer.md      (new)
    fe-test-writer.md     (new)
    be-pipeline.md        (new)
    fe-pipeline.md        (new)
  commands/
    pipeline.md           (new)
```
