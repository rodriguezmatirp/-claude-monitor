# Claude Monitor Monorepo Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Restructure `claude-monitor` (Go backend) and `claude-monitor-fe` (Vite frontend) into a single git monorepo with `server/` and `client/` subdirectories.

**Architecture:** The existing `claude-monitor/` directory becomes the repo root. All Go source files move into `server/`. The `claude-monitor-fe/` frontend is copied (without `node_modules/` and `dist/`) into `client/`. A root `.gitignore` covers both stacks. One `git init` + initial commit finalizes the setup.

**Tech Stack:** Go (backend), Vite + React (frontend), Git

---

### Task 1: Create `server/` and move Go backend files

**Files:**
- Create: `server/` directory inside `claude-monitor/`
- Move: all Go source and config files from root into `server/`

**Step 1: Create the `server/` subdirectory**

```bash
mkdir -p /Users/tarunpritamr/Personal/claude-monitor/server
```

**Step 2: Move all Go and config files into `server/`**

```bash
cd /Users/tarunpritamr/Personal/claude-monitor && \
mv claude-monitor config.go config_test.go docker-compose.yml Dockerfile \
   go.mod go.sum handlers.go handlers_test.go hub.go main.go \
   middleware.go middleware_test.go models.go poller.go \
   store.go store_test.go supplemental_test.go CLAUDE.md README.md server/
```

**Step 3: Verify server/ contents**

```bash
ls /Users/tarunpritamr/Personal/claude-monitor/server/
```

Expected: all Go files, Dockerfile, docker-compose.yml, CLAUDE.md, README.md are listed.

---

### Task 2: Copy frontend into `client/`

**Files:**
- Create: `client/` directory inside `claude-monitor/`
- Copy: `claude-monitor-fe/` contents (excluding `node_modules/`, `dist/`)

**Step 1: Create the `client/` subdirectory**

```bash
mkdir -p /Users/tarunpritamr/Personal/claude-monitor/client
```

**Step 2: Copy frontend files (excluding node_modules and dist)**

```bash
rsync -av --exclude='node_modules' --exclude='dist' \
  /Users/tarunpritamr/Personal/claude-monitor-fe/ \
  /Users/tarunpritamr/Personal/claude-monitor/client/
```

**Step 3: Verify client/ contents**

```bash
ls /Users/tarunpritamr/Personal/claude-monitor/client/
```

Expected: `src/`, `index.html`, `package.json`, `vite.config.js`, `README.md` visible. No `node_modules/` or `dist/`.

---

### Task 3: Add root `.gitignore`

**Files:**
- Create: `/Users/tarunpritamr/Personal/claude-monitor/.gitignore`

**Step 1: Write the root .gitignore**

```
# Go
server/claude-monitor
server/*.test
*.out

# Node / Frontend
client/node_modules/
client/dist/

# OS
.DS_Store
```

Save this to `/Users/tarunpritamr/Personal/claude-monitor/.gitignore`.

---

### Task 4: Initialize git and make initial commit

**Step 1: Initialize git repo at root**

```bash
cd /Users/tarunpritamr/Personal/claude-monitor && git init
```

Expected: `Initialized empty Git repository in .../claude-monitor/.git/`

**Step 2: Stage all files**

```bash
cd /Users/tarunpritamr/Personal/claude-monitor && git add .
```

**Step 3: Verify staged files look correct**

```bash
cd /Users/tarunpritamr/Personal/claude-monitor && git status
```

Expected: `server/` and `client/` files staged, no `node_modules` or binaries.

**Step 4: Make initial commit**

```bash
cd /Users/tarunpritamr/Personal/claude-monitor && git commit -m "chore: init monorepo with server/ and client/"
```

**Step 5: Verify commit**

```bash
cd /Users/tarunpritamr/Personal/claude-monitor && git log --oneline
```

Expected: one commit shown.
