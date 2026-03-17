// Event type metadata
export const EVENT_META = {
  PreToolUse:       { color: "#4f8ef7", label: "Pre Tool",    tab: "tools"    },
  PostToolUse:      { color: "#34d399", label: "Post Tool",   tab: "tools"    },
  SubagentStart:    { color: "#a78bfa", label: "Agent Start", tab: "agents"   },
  SubagentStop:     { color: "#7c5cbf", label: "Agent Stop",  tab: "agents"   },
  SessionStart:     { color: "#f97316", label: "Sess Start",  tab: "sessions" },
  SessionEnd:       { color: "#f87171", label: "Sess End",    tab: "sessions" },
  UserPromptSubmit: { color: "#f472b6", label: "Prompt",      tab: "prompts"  },
  ToolError:        { color: "#f87171", label: "Tool Error",  tab: "tools"    },
  UsagePoll:        { color: "#22d3ee", label: "Usage Poll",  tab: "usage"    },
  CostPoll:         { color: "#fbbf24", label: "Cost Poll",   tab: "usage"    },
};

export const FILTER_TABS = [
  { id: "all",      label: "All"      },
  { id: "tools",    label: "Tools"    },
  { id: "agents",   label: "Agents"   },
  { id: "prompts",  label: "Prompts"  },
  { id: "sessions", label: "Sessions" },
  { id: "usage",    label: "Usage"    },
];

// Graph node definitions (matches backend agents)
export const GRAPH_NODES = [
  { id: "main",       x: 270, y: 155, r: 26, primary: true  },
  { id: "Plan",       x: 270, y:  52, r: 20, primary: false },
  { id: "Explore",    x: 420, y: 108, r: 20, primary: false },
  { id: "Execute",    x: 420, y: 218, r: 20, primary: false },
  { id: "Review",     x: 120, y: 218, r: 20, primary: false },
  { id: "Synthesize", x: 120, y: 108, r: 20, primary: false },
];

export const GRAPH_EDGES = [
  ["main", "Plan"],
  ["main", "Explore"],
  ["main", "Execute"],
  ["main", "Review"],
  ["main", "Synthesize"],
  ["Plan", "Explore"],
  ["Execute", "Review"],
];

export const WS_RECONNECT_DELAYS = [1000, 2000, 4000, 8000, 15000];
