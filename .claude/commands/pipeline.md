You are orchestrating a multi-agent development pipeline for the claude-monitor monorepo.

Task description: $ARGUMENTS

## Step 1 — Detect scope

Run this command to find changed files:
```bash
git diff --name-only HEAD
```

If no files are changed (empty output), run on ALL tracked files instead:
```bash
git ls-files server/ client/src/
```

Determine which domains have changes:
- **Backend:** any file matching `server/*.go`
- **Frontend:** any file matching `client/src/**`

## Step 2 — Run domain pipelines in parallel

Based on what you found:
- If backend files changed: use the `be-pipeline` agent
- If frontend files changed: use the `fe-pipeline` agent
- If both changed: run BOTH in parallel using parallel Agent tool calls

Pass to each pipeline agent:
1. The list of changed files for that domain
2. The task description: "$ARGUMENTS"

## Step 3 — Report

After both pipelines complete, print a summary:
- What the reviewer found
- What the implementer changed
- What docs were updated
- What tests were written and whether they pass
