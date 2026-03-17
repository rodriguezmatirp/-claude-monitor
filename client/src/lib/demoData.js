// Realistic demo data for disconnected / preview mode

const now = Date.now();
const ago = ms => new Date(now - ms).toISOString();
const t   = ms => new Date(now - ms).toLocaleTimeString([], { hour: "2-digit", minute: "2-digit", second: "2-digit" });

export const DEMO_STATS = {
  total_events:      412,
  active_sessions:   2,
  total_sessions:    7,
  total_tokens_in:   312_800,
  total_tokens_out:  104_600,
  total_cost_usd:    1.04712,
  tools_used:        218,
  error_count:       4,
  success_rate:      98.6,
  events_by_type: {
    PreToolUse:       97,
    PostToolUse:      96,
    SubagentStart:    24,
    SubagentStop:     22,
    SessionStart:     7,
    SessionEnd:       5,
    UserPromptSubmit: 35,
    ToolError:        4,
    UsagePoll:        71,
    CostPoll:         51,
  },
  tool_counts: {
    Bash:        66,
    Read:        52,
    Write:       29,
    Edit:        22,
    Grep:        24,
    Glob:        16,
    Agent:        7,
    WebSearch:    3,
  },
  model_counts: {
    "claude-sonnet-4-6": 231,
    "claude-opus-4-6":   112,
    "claude-haiku-4-5":   69,
  },
};

export const DEMO_TOKEN_HIST = Array.from({ length: 30 }, (_, i) => ({
  t:   t((29 - i) * 12_000),
  in:  Math.round(3000 + Math.random() * 9000 + Math.sin(i * 0.6) * 3000),
  out: Math.round(800  + Math.random() * 3000 + Math.sin(i * 0.8) * 1500),
  v:   0,
})).map(d => ({ ...d, v: d.in + d.out }));

export const DEMO_COST_HIST = DEMO_TOKEN_HIST.map((d, i) => ({
  t: d.t,
  v: +(d.in * 0.000003 + d.out * 0.000015).toFixed(6),
}));

const SESSIONS = [
  { id: "sess_a1b2c3d4", status: "active",  started_at: ago(18 * 60_000), agents: ["Explore", "Execute", "Review"], total_tokens: 124_800, total_cost_usd: 0.3621, event_count: 142, model: "claude-sonnet-4-6" },
  { id: "sess_e5f6g7h8", status: "active",  started_at: ago( 4 * 60_000), agents: ["Plan"],                        total_tokens:  38_200, total_cost_usd: 0.1042, event_count:  47, model: "claude-opus-4-6"    },
  { id: "sess_i9j0k1l2", status: "ended",   started_at: ago(72 * 60_000), ended_at: ago(55 * 60_000), agents: ["Explore", "Synthesize"], total_tokens: 67_400, total_cost_usd: 0.2181, event_count: 89, model: "claude-sonnet-4-6" },
  { id: "sess_m3n4o5p6", status: "ended",   started_at: ago(90 * 60_000), ended_at: ago(80 * 60_000), agents: ["Plan", "Execute"],       total_tokens: 31_600, total_cost_usd: 0.0983, event_count: 69, model: "claude-haiku-4-5"  },
];

const TOOLS    = ["Bash", "Read", "Write", "Edit", "Grep", "Glob", "Agent", "WebSearch"];
const MODELS   = ["claude-sonnet-4-6", "claude-opus-4-6", "claude-haiku-4-5"];
const AGENTS   = ["Explore", "Execute", "Review", "Plan", "Synthesize"];
const PROMPTS  = [
  "Refactor the authentication module to use JWT",
  "Add unit tests for the payment service",
  "Fix the race condition in the WebSocket handler",
  "Write a migration script for the new schema",
  "Review and optimize the database queries",
];

function makeEvent(type, offsetMs, extra = {}) {
  const sessIdx = Math.floor(Math.random() * 2);
  return {
    id:           `ev_${Math.random().toString(36).slice(2, 10)}`,
    type,
    timestamp:    ago(offsetMs),
    session_id:   SESSIONS[sessIdx].id,
    agent_id:     AGENTS[Math.floor(Math.random() * AGENTS.length)],
    model:        MODELS[Math.floor(Math.random() * MODELS.length)],
    ...extra,
  };
}

export const DEMO_EVENTS = [
  // ── Iteration 1: Refactor auth module to use JWT ──────────────────────────
  makeEvent("SessionStart",     285_000, { session_id: "sess_a1b2c3d4" }),
  makeEvent("UserPromptSubmit", 280_000, { prompt: PROMPTS[0], input_tokens: 1240, output_tokens: 0 }),
  makeEvent("SubagentStart",    270_000, { agent_id: "Plan" }),
  makeEvent("PreToolUse",       265_000, { tool: "Read",  input_tokens: 820,  output_tokens: 0 }),
  makeEvent("PostToolUse",      264_000, { tool: "Read",  input_tokens: 0, output_tokens: 4200, cost_usd: 0.0062 }),
  makeEvent("PreToolUse",       260_000, { tool: "Glob",  input_tokens: 340,  output_tokens: 0 }),
  makeEvent("PostToolUse",      259_500, { tool: "Glob",  input_tokens: 0, output_tokens: 880,  cost_usd: 0.0013 }),
  makeEvent("SubagentStop",     257_000, { agent_id: "Plan" }),
  makeEvent("SubagentStart",    255_000, { agent_id: "Explore" }),
  makeEvent("PreToolUse",       250_000, { tool: "Bash",  input_tokens: 1100, output_tokens: 0, command: "npm run test -- --coverage" }),
  makeEvent("PostToolUse",      248_000, { tool: "Bash",  input_tokens: 0, output_tokens: 6400, cost_usd: 0.0096 }),
  makeEvent("PreToolUse",       240_000, { tool: "Grep",  input_tokens: 520,  output_tokens: 0 }),
  makeEvent("PostToolUse",      239_500, { tool: "Grep",  input_tokens: 0, output_tokens: 2100, cost_usd: 0.0031 }),
  makeEvent("SubagentStop",     237_000, { agent_id: "Explore" }),
  makeEvent("SubagentStart",    235_000, { agent_id: "Execute" }),
  makeEvent("PreToolUse",       225_000, { tool: "Edit",  input_tokens: 2800, output_tokens: 0 }),
  makeEvent("PostToolUse",      224_000, { tool: "Edit",  input_tokens: 0, output_tokens: 1200, cost_usd: 0.0018 }),
  makeEvent("PreToolUse",       220_000, { tool: "Write", input_tokens: 3200, output_tokens: 0 }),
  makeEvent("PostToolUse",      218_000, { tool: "Write", input_tokens: 0, output_tokens: 980,  cost_usd: 0.0015 }),
  makeEvent("ToolError",        210_000, { tool: "Bash",  status: "error",  input_tokens: 640, output_tokens: 220, cost_usd: 0.001 }),
  makeEvent("SubagentStop",     208_000, { agent_id: "Execute" }),
  makeEvent("SubagentStart",    206_000, { agent_id: "Review" }),
  makeEvent("PreToolUse",       195_000, { tool: "Read",  input_tokens: 1800, output_tokens: 0 }),
  makeEvent("PostToolUse",      194_000, { tool: "Read",  input_tokens: 0, output_tokens: 5200, cost_usd: 0.0078 }),
  makeEvent("SubagentStop",     191_000, { agent_id: "Review" }),
  makeEvent("UsagePoll",        185_000, { input_tokens: 18400, output_tokens: 6100, cost_usd: 0.0274 }),
  makeEvent("CostPoll",         183_000, { cost_usd: 0.0421 }),

  // ── Iteration 2: Add unit tests for payment service ───────────────────────
  makeEvent("UserPromptSubmit", 175_000, { prompt: PROMPTS[1], input_tokens: 980, output_tokens: 0 }),
  makeEvent("SubagentStart",    168_000, { agent_id: "Plan" }),
  makeEvent("PreToolUse",       163_000, { tool: "Read",  input_tokens: 1100, output_tokens: 0 }),
  makeEvent("PostToolUse",      162_500, { tool: "Read",  input_tokens: 0, output_tokens: 3800, cost_usd: 0.0057 }),
  makeEvent("SubagentStop",     160_000, { agent_id: "Plan" }),
  makeEvent("SubagentStart",    158_000, { agent_id: "Execute" }),
  makeEvent("PreToolUse",       150_000, { tool: "Bash",  input_tokens: 740,  output_tokens: 0, command: "git diff --stat HEAD~1" }),
  makeEvent("PostToolUse",      149_000, { tool: "Bash",  input_tokens: 0, output_tokens: 3100, cost_usd: 0.0046 }),
  makeEvent("PreToolUse",       142_000, { tool: "Write", input_tokens: 2600, output_tokens: 0 }),
  makeEvent("PostToolUse",      141_000, { tool: "Write", input_tokens: 0, output_tokens: 1900, cost_usd: 0.0029 }),
  makeEvent("PreToolUse",       135_000, { tool: "Read",  input_tokens: 1400, output_tokens: 0 }),
  makeEvent("PostToolUse",      134_000, { tool: "Read",  input_tokens: 0, output_tokens: 7800, cost_usd: 0.0117 }),
  makeEvent("SubagentStop",     132_000, { agent_id: "Execute" }),
  makeEvent("SubagentStart",    130_000, { agent_id: "Synthesize" }),
  makeEvent("PreToolUse",       124_000, { tool: "Bash",  input_tokens: 860, output_tokens: 0, command: "npm test -- payment.spec.ts" }),
  makeEvent("PostToolUse",      122_000, { tool: "Bash",  input_tokens: 0, output_tokens: 4200, cost_usd: 0.0063 }),
  makeEvent("SubagentStop",     119_000, { agent_id: "Synthesize" }),
  makeEvent("UsagePoll",        115_000, { input_tokens: 22100, output_tokens: 8400, cost_usd: 0.0331 }),
  makeEvent("CostPoll",         113_000, { cost_usd: 0.0512 }),

  // ── Iteration 3: Fix race condition in WebSocket handler ──────────────────
  makeEvent("UserPromptSubmit",  98_000, { prompt: PROMPTS[2], input_tokens: 1680, output_tokens: 0 }),
  makeEvent("SubagentStart",     92_000, { agent_id: "Plan" }),
  makeEvent("PreToolUse",        88_000, { tool: "Glob",  input_tokens: 420, output_tokens: 0 }),
  makeEvent("PostToolUse",       87_500, { tool: "Glob",  input_tokens: 0, output_tokens: 640, cost_usd: 0.001 }),
  makeEvent("SubagentStop",      85_000, { agent_id: "Plan" }),
  makeEvent("SubagentStart",     83_000, { agent_id: "Explore" }),
  makeEvent("PreToolUse",        78_000, { tool: "Grep",  input_tokens: 880,  output_tokens: 0 }),
  makeEvent("PostToolUse",       77_000, { tool: "Grep",  input_tokens: 0, output_tokens: 2400, cost_usd: 0.0036 }),
  makeEvent("PreToolUse",        72_000, { tool: "Read",  input_tokens: 1620, output_tokens: 0 }),
  makeEvent("PostToolUse",       71_000, { tool: "Read",  input_tokens: 0, output_tokens: 5800, cost_usd: 0.0087 }),
  makeEvent("SubagentStop",      68_000, { agent_id: "Explore" }),
  makeEvent("SubagentStart",     66_000, { agent_id: "Execute" }),
  makeEvent("PreToolUse",        60_000, { tool: "Edit",  input_tokens: 4100, output_tokens: 0 }),
  makeEvent("PostToolUse",       58_500, { tool: "Edit",  input_tokens: 0, output_tokens: 1800, cost_usd: 0.0027 }),
  makeEvent("SubagentStop",      55_000, { agent_id: "Execute" }),
  makeEvent("UsagePoll",         50_000, { input_tokens: 9800,  output_tokens: 3200, cost_usd: 0.0148 }),

  // ── Iteration 4: Write migration script for new schema ────────────────────
  makeEvent("UserPromptSubmit",  42_000, { prompt: PROMPTS[3], input_tokens: 1320, output_tokens: 0 }),
  makeEvent("SubagentStart",     36_000, { agent_id: "Plan" }),
  makeEvent("PreToolUse",        33_000, { tool: "Read",  input_tokens: 940, output_tokens: 0 }),
  makeEvent("PostToolUse",       32_000, { tool: "Read",  input_tokens: 0, output_tokens: 3400, cost_usd: 0.0051 }),
  makeEvent("SubagentStop",      30_000, { agent_id: "Plan" }),
  makeEvent("SubagentStart",     28_500, { agent_id: "Execute" }),
  makeEvent("PreToolUse",        25_000, { tool: "Write", input_tokens: 3800, output_tokens: 0 }),
  makeEvent("PostToolUse",       23_500, { tool: "Write", input_tokens: 0, output_tokens: 2200, cost_usd: 0.0033 }),
  makeEvent("PreToolUse",        20_000, { tool: "Bash",  input_tokens: 760, output_tokens: 0, command: "node scripts/migrate.js --dry-run" }),
  makeEvent("PostToolUse",       19_000, { tool: "Bash",  input_tokens: 0, output_tokens: 1840, cost_usd: 0.0028 }),
  makeEvent("SubagentStop",      17_000, { agent_id: "Execute" }),
  makeEvent("CostPoll",          15_500, { cost_usd: 0.0074 }),

  // ── Iteration 5 (last): Review and optimize database queries ──────────────
  makeEvent("UserPromptSubmit",  12_000, { prompt: PROMPTS[4], input_tokens: 1560, output_tokens: 0 }),
  makeEvent("SubagentStart",      9_500, { agent_id: "Explore" }),
  makeEvent("PreToolUse",         8_000, { tool: "Bash",  input_tokens: 1200, output_tokens: 0, command: "EXPLAIN ANALYZE SELECT * FROM orders WHERE status='pending'" }),
  makeEvent("PostToolUse",        7_000, { tool: "Bash",  input_tokens: 0, output_tokens: 4800, cost_usd: 0.0072 }),
  makeEvent("PreToolUse",         5_500, { tool: "Grep",  input_tokens: 680, output_tokens: 0 }),
  makeEvent("PostToolUse",        5_000, { tool: "Grep",  input_tokens: 0, output_tokens: 2100, cost_usd: 0.0032 }),
  makeEvent("SubagentStop",       3_500, { agent_id: "Explore" }),
  makeEvent("SubagentStart",      2_500, { agent_id: "Review" }),
  makeEvent("PreToolUse",         1_800, { tool: "Read",  input_tokens: 2200, output_tokens: 0 }),
  makeEvent("PostToolUse",          900, { tool: "Read",  input_tokens: 0, output_tokens: 6100, cost_usd: 0.0092 }),
  makeEvent("UsagePoll",            400, { input_tokens: 11600, output_tokens: 4300, cost_usd: 0.0174 }),
  makeEvent("CostPoll",             200, { cost_usd: 0.0089 }),
];

export const DEMO_SESSIONS = SESSIONS.map(s => ({ ...s, agent_count: s.agents.length }));
