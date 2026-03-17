import { describe, it, expect } from "vitest";
import { EVENT_META, FILTER_TABS, WS_RECONNECT_DELAYS } from "./constants";

// ── EVENT_META ────────────────────────────────────────────────────────────────

describe("EVENT_META", () => {
  const EXPECTED_TYPES = [
    "PreToolUse",
    "PostToolUse",
    "SubagentStart",
    "SubagentStop",
    "SessionStart",
    "SessionEnd",
    "UserPromptSubmit",
    "ToolError",
    "UsagePoll",
    "CostPoll",
  ];

  it("contains an entry for every known event type", () => {
    EXPECTED_TYPES.forEach(type => {
      expect(EVENT_META).toHaveProperty(type);
    });
  });

  it("each entry has color, label, and tab fields", () => {
    Object.entries(EVENT_META).forEach(([type, meta]) => {
      expect(typeof meta.color,  `${type}.color`).toBe("string");
      expect(typeof meta.label,  `${type}.label`).toBe("string");
      expect(typeof meta.tab,    `${type}.tab`).toBe("string");
    });
  });

  it("SubagentStart and SubagentStop are in the agents tab", () => {
    expect(EVENT_META.SubagentStart.tab).toBe("agents");
    expect(EVENT_META.SubagentStop.tab).toBe("agents");
  });

  it("ToolError is in the tools tab", () => {
    expect(EVENT_META.ToolError.tab).toBe("tools");
  });

  it("UsagePoll and CostPoll are in the usage tab", () => {
    expect(EVENT_META.UsagePoll.tab).toBe("usage");
    expect(EVENT_META.CostPoll.tab).toBe("usage");
  });
});

// ── FILTER_TABS ───────────────────────────────────────────────────────────────

describe("FILTER_TABS", () => {
  it("is a non-empty array", () => {
    expect(Array.isArray(FILTER_TABS)).toBe(true);
    expect(FILTER_TABS.length).toBeGreaterThan(0);
  });

  it("first tab is 'all'", () => {
    expect(FILTER_TABS[0].id).toBe("all");
  });

  it("each tab has id and label", () => {
    FILTER_TABS.forEach(tab => {
      expect(typeof tab.id).toBe("string");
      expect(typeof tab.label).toBe("string");
    });
  });

  it("contains all tab ids referenced in EVENT_META", () => {
    const tabIds = new Set(FILTER_TABS.map(t => t.id));
    Object.values(EVENT_META).forEach(meta => {
      expect(tabIds.has(meta.tab), `tab '${meta.tab}' is in FILTER_TABS`).toBe(true);
    });
  });
});

// ── WS_RECONNECT_DELAYS ───────────────────────────────────────────────────────

describe("WS_RECONNECT_DELAYS", () => {
  it("is a non-empty array of positive numbers", () => {
    expect(Array.isArray(WS_RECONNECT_DELAYS)).toBe(true);
    expect(WS_RECONNECT_DELAYS.length).toBeGreaterThan(0);
    WS_RECONNECT_DELAYS.forEach(d => {
      expect(typeof d).toBe("number");
      expect(d).toBeGreaterThan(0);
    });
  });

  it("delays are in ascending order (exponential backoff)", () => {
    for (let i = 1; i < WS_RECONNECT_DELAYS.length; i++) {
      expect(WS_RECONNECT_DELAYS[i]).toBeGreaterThanOrEqual(WS_RECONNECT_DELAYS[i - 1]);
    }
  });

  it("first delay is at most 2000ms (fast initial retry)", () => {
    expect(WS_RECONNECT_DELAYS[0]).toBeLessThanOrEqual(2000);
  });
});
