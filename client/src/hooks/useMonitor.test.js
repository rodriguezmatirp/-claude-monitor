import { describe, it, expect } from "vitest";
import { renderHook, act } from "@testing-library/react";
import { useMonitor } from "./useMonitor";

// ── helpers ───────────────────────────────────────────────────────────────────

function makeEvent(overrides = {}) {
  return {
    id:         `ev-${Math.random().toString(36).slice(2, 8)}`,
    type:       "PreToolUse",
    timestamp:  new Date().toISOString(),
    status:     "ok",
    ...overrides,
  };
}

// ── initial state ─────────────────────────────────────────────────────────────

describe("useMonitor — initial state", () => {
  it("starts with empty events", () => {
    const { result } = renderHook(() => useMonitor());
    expect(result.current.events).toEqual([]);
  });

  it("starts with null stats", () => {
    const { result } = renderHook(() => useMonitor());
    expect(result.current.stats).toBeNull();
  });

  it("starts with an empty sessions list", () => {
    const { result } = renderHook(() => useMonitor());
    expect(result.current.sessions).toEqual([]);
  });

  it("starts with empty token and cost history", () => {
    const { result } = renderHook(() => useMonitor());
    expect(result.current.tokenHist).toEqual([]);
    expect(result.current.costHist).toEqual([]);
  });

  it("starts with an empty active agents set", () => {
    const { result } = renderHook(() => useMonitor());
    expect(result.current.activeAgents.size).toBe(0);
  });
});

// ── onEvent ───────────────────────────────────────────────────────────────────

describe("useMonitor — onEvent", () => {
  it("adds an event to the front of the list", () => {
    const { result } = renderHook(() => useMonitor());
    const ev = makeEvent();
    act(() => result.current.onEvent(ev));
    expect(result.current.events).toHaveLength(1);
    expect(result.current.events[0].id).toBe(ev.id);
  });

  it("deduplicates events by id", () => {
    const { result } = renderHook(() => useMonitor());
    const ev = makeEvent({ id: "dup-id" });
    act(() => result.current.onEvent(ev));
    act(() => result.current.onEvent(ev)); // duplicate
    expect(result.current.events).toHaveLength(1);
  });

  it("adds agent to activeAgents when event has agent_id", () => {
    const { result } = renderHook(() => useMonitor());
    act(() => result.current.onEvent(makeEvent({ agent_id: "agent-1" })));
    expect(result.current.activeAgents.has("agent-1")).toBe(true);
  });

  it("removes agent from activeAgents on SubagentStop", () => {
    const { result } = renderHook(() => useMonitor());
    act(() => result.current.onEvent(makeEvent({ agent_id: "agent-1", type: "SubagentStart" })));
    act(() => result.current.onEvent(makeEvent({ agent_id: "agent-1", type: "SubagentStop" })));
    expect(result.current.activeAgents.has("agent-1")).toBe(false);
  });

  it("removes agent from activeAgents on SessionEnd", () => {
    const { result } = renderHook(() => useMonitor());
    act(() => result.current.onEvent(makeEvent({ agent_id: "a1", type: "SubagentStart" })));
    act(() => result.current.onEvent(makeEvent({ agent_id: "a1", type: "SessionEnd" })));
    expect(result.current.activeAgents.has("a1")).toBe(false);
  });

  it("auto-creates a session when event has session_id", () => {
    const { result } = renderHook(() => useMonitor());
    act(() => result.current.onEvent(makeEvent({ session_id: "sess-1" })));
    expect(result.current.sessions).toHaveLength(1);
    expect(result.current.sessions[0].id).toBe("sess-1");
  });

  it("accumulates tokens on the session", () => {
    const { result } = renderHook(() => useMonitor());
    act(() => result.current.onEvent(makeEvent({ session_id: "sess-1", input_tokens: 100, output_tokens: 50 })));
    act(() => result.current.onEvent(makeEvent({ session_id: "sess-1", input_tokens: 200, output_tokens: 100 })));
    expect(result.current.sessions[0].total_tokens).toBe(450);
  });

  it("accumulates cost on the session", () => {
    const { result } = renderHook(() => useMonitor());
    act(() => result.current.onEvent(makeEvent({ session_id: "sess-1", cost_usd: 0.01 })));
    act(() => result.current.onEvent(makeEvent({ session_id: "sess-1", cost_usd: 0.02 })));
    expect(result.current.sessions[0].total_cost_usd).toBeCloseTo(0.03);
  });

  it("marks session as ended on SessionEnd event", () => {
    const { result } = renderHook(() => useMonitor());
    act(() => result.current.onEvent(makeEvent({ session_id: "sess-1", type: "SessionStart" })));
    act(() => result.current.onEvent(makeEvent({ session_id: "sess-1", type: "SessionEnd" })));
    expect(result.current.sessions[0].status).toBe("ended");
  });

  it("deduplicates agents within a session", () => {
    const { result } = renderHook(() => useMonitor());
    act(() => result.current.onEvent(makeEvent({ session_id: "s1", agent_id: "a1" })));
    act(() => result.current.onEvent(makeEvent({ session_id: "s1", agent_id: "a1" }))); // same agent
    act(() => result.current.onEvent(makeEvent({ session_id: "s1", agent_id: "a2" })));
    expect(result.current.sessions[0].agent_count).toBe(2);
  });

  it("appends to tokenHist when event has tokens", () => {
    const { result } = renderHook(() => useMonitor());
    act(() => result.current.onEvent(makeEvent({ input_tokens: 100, output_tokens: 50 })));
    expect(result.current.tokenHist).toHaveLength(1);
    expect(result.current.tokenHist[0].v).toBe(150);
    expect(result.current.tokenHist[0].in).toBe(100);
    expect(result.current.tokenHist[0].out).toBe(50);
  });

  it("does not append to tokenHist for zero-token events", () => {
    const { result } = renderHook(() => useMonitor());
    act(() => result.current.onEvent(makeEvent())); // no tokens
    expect(result.current.tokenHist).toHaveLength(0);
  });

  it("appends to costHist when event has cost_usd", () => {
    const { result } = renderHook(() => useMonitor());
    act(() => result.current.onEvent(makeEvent({ cost_usd: 0.005 })));
    expect(result.current.costHist).toHaveLength(1);
    expect(result.current.costHist[0].v).toBe(0.005);
  });

  it("does not append to costHist for zero-cost events", () => {
    const { result } = renderHook(() => useMonitor());
    act(() => result.current.onEvent(makeEvent()));
    expect(result.current.costHist).toHaveLength(0);
  });
});

// ── onStats ───────────────────────────────────────────────────────────────────

describe("useMonitor — onStats", () => {
  it("stores the stats payload", () => {
    const { result } = renderHook(() => useMonitor());
    const stats = { total_events: 42, total_cost_usd: 0.5 };
    act(() => result.current.onStats(stats));
    expect(result.current.stats).toEqual(stats);
  });

  it("replaces previous stats", () => {
    const { result } = renderHook(() => useMonitor());
    act(() => result.current.onStats({ total_events: 1 }));
    act(() => result.current.onStats({ total_events: 99 }));
    expect(result.current.stats.total_events).toBe(99);
  });
});

// ── onSnapshot ───────────────────────────────────────────────────────────────

describe("useMonitor — onSnapshot", () => {
  it("ignores empty snapshots", () => {
    const { result } = renderHook(() => useMonitor());
    act(() => result.current.onSnapshot({ events: [] }));
    expect(result.current.events).toHaveLength(0);
  });

  it("loads events from snapshot", () => {
    const { result } = renderHook(() => useMonitor());
    const evs = [makeEvent(), makeEvent()];
    act(() => result.current.onSnapshot({ events: evs }));
    expect(result.current.events).toHaveLength(2);
  });

  it("builds sessions from snapshot events", () => {
    const { result } = renderHook(() => useMonitor());
    const evs = [
      makeEvent({ session_id: "s1" }),
      makeEvent({ session_id: "s2" }),
    ];
    act(() => result.current.onSnapshot({ events: evs }));
    expect(result.current.sessions).toHaveLength(2);
  });

  it("marks session ended when snapshot contains SessionEnd", () => {
    const { result } = renderHook(() => useMonitor());
    const evs = [
      makeEvent({ session_id: "s1", type: "SessionStart" }),
      makeEvent({ session_id: "s1", type: "SessionEnd" }),
    ];
    act(() => result.current.onSnapshot({ events: evs }));
    expect(result.current.sessions[0].status).toBe("ended");
  });

  it("rebuilds active agents from snapshot", () => {
    const { result } = renderHook(() => useMonitor());
    const evs = [
      makeEvent({ agent_id: "a1", type: "SubagentStart" }),
      makeEvent({ agent_id: "a2", type: "SubagentStart" }),
      makeEvent({ agent_id: "a1", type: "SubagentStop" }),
    ];
    act(() => result.current.onSnapshot({ events: evs }));
    expect(result.current.activeAgents.has("a2")).toBe(true);
    expect(result.current.activeAgents.has("a1")).toBe(false);
  });

  it("builds tokenHist from snapshot events with tokens", () => {
    const { result } = renderHook(() => useMonitor());
    const evs = [
      makeEvent({ input_tokens: 100, output_tokens: 50 }),
      makeEvent(), // no tokens
      makeEvent({ input_tokens: 200, output_tokens: 100 }),
    ];
    act(() => result.current.onSnapshot({ events: evs }));
    expect(result.current.tokenHist).toHaveLength(2);
  });

  it("builds costHist from snapshot events with cost", () => {
    const { result } = renderHook(() => useMonitor());
    const evs = [
      makeEvent({ cost_usd: 0.01 }),
      makeEvent({ cost_usd: 0.02 }),
    ];
    act(() => result.current.onSnapshot({ events: evs }));
    expect(result.current.costHist).toHaveLength(2);
  });
});

// ── reset ─────────────────────────────────────────────────────────────────────

describe("useMonitor — reset", () => {
  it("clears all state", () => {
    const { result } = renderHook(() => useMonitor());
    act(() => {
      result.current.onEvent(makeEvent({ session_id: "s1", agent_id: "a1", input_tokens: 100, output_tokens: 50, cost_usd: 0.01 }));
      result.current.onStats({ total_events: 1 });
    });
    act(() => result.current.reset());
    expect(result.current.events).toHaveLength(0);
    expect(result.current.stats).toBeNull();
    expect(result.current.sessions).toHaveLength(0);
    expect(result.current.tokenHist).toHaveLength(0);
    expect(result.current.costHist).toHaveLength(0);
    expect(result.current.activeAgents.size).toBe(0);
  });
});

// ── seedDemo ──────────────────────────────────────────────────────────────────

describe("useMonitor — seedDemo", () => {
  it("populates all state fields", () => {
    const { result } = renderHook(() => useMonitor());
    const events     = [makeEvent()];
    const stats      = { total_events: 42 };
    const tokenHist  = [{ t: "12:00:00", v: 150, in: 100, out: 50 }];
    const costHist   = [{ t: "12:00:00", v: 0.01 }];
    const sessions   = [{ id: "s1", status: "active", started_at: new Date().toISOString(), agents: [], total_tokens: 0, total_cost_usd: 0, event_count: 0 }];

    act(() => result.current.seedDemo(events, stats, tokenHist, costHist, sessions));

    expect(result.current.events).toEqual(events);
    expect(result.current.stats).toEqual(stats);
    expect(result.current.tokenHist).toEqual(tokenHist);
    expect(result.current.costHist).toEqual(costHist);
    expect(result.current.sessions).toHaveLength(1);
    expect(result.current.sessions[0].id).toBe("s1");
  });

  it("sets activeAgents from SubagentStart events in demo data", () => {
    const { result } = renderHook(() => useMonitor());
    const events = [
      makeEvent({ type: "SubagentStart", agent_id: "a1" }),
      makeEvent({ type: "SubagentStart", agent_id: "a2" }),
    ];

    act(() => result.current.seedDemo(events, null, [], [], []));

    expect(result.current.activeAgents.has("a1")).toBe(true);
    expect(result.current.activeAgents.has("a2")).toBe(true);
  });
});

// ── sessions sort ─────────────────────────────────────────────────────────────

describe("useMonitor — sessions ordering", () => {
  it("returns sessions sorted newest-first by started_at", () => {
    const { result } = renderHook(() => useMonitor());
    const older = new Date(Date.now() - 60_000).toISOString();
    const newer = new Date().toISOString();

    act(() => {
      result.current.onEvent(makeEvent({ session_id: "old-sess", timestamp: older }));
      result.current.onEvent(makeEvent({ session_id: "new-sess", timestamp: newer }));
    });

    const ids = result.current.sessions.map(s => s.id);
    expect(ids[0]).toBe("new-sess");
    expect(ids[1]).toBe("old-sess");
  });
});
