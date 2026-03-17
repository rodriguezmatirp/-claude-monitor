import { describe, it, expect, vi, beforeEach } from "vitest";
import {
  fmt,
  fmtCost,
  fmtMs,
  fmtPct,
  fmtTime,
  fmtDuration,
  clamp,
  storageKey,
  readStorage,
  writeStorage,
} from "./utils";

// ── fmt ──────────────────────────────────────────────────────────────────────

describe("fmt", () => {
  it("returns em dash for null", () => {
    expect(fmt(null)).toBe("—");
  });

  it("returns em dash for undefined", () => {
    expect(fmt(undefined)).toBe("—");
  });

  it("formats numbers below 1000 as-is", () => {
    expect(fmt(0)).toBe("0");
    expect(fmt(999)).toBe("999");
    expect(fmt(42)).toBe("42");
  });

  it("formats thousands with K suffix", () => {
    expect(fmt(1000)).toBe("1.0K");
    expect(fmt(1500)).toBe("1.5K");
    expect(fmt(999_999)).toBe("1000.0K");
  });

  it("formats millions with M suffix", () => {
    expect(fmt(1_000_000)).toBe("1.00M");
    expect(fmt(2_500_000)).toBe("2.50M");
  });
});

// ── fmtCost ───────────────────────────────────────────────────────────────────

describe("fmtCost", () => {
  it("returns em dash for null", () => {
    expect(fmtCost(null)).toBe("—");
  });

  it("uses 6 decimal places for values below 0.001", () => {
    expect(fmtCost(0.0001)).toBe("$0.000100");
    expect(fmtCost(0.0000001)).toBe("$0.000000");
  });

  it("uses 4 decimal places for values >= 0.001", () => {
    expect(fmtCost(0.001)).toBe("$0.0010");
    expect(fmtCost(1.23)).toBe("$1.2300");
  });
});

// ── fmtMs ─────────────────────────────────────────────────────────────────────

describe("fmtMs", () => {
  it("returns em dash for null", () => {
    expect(fmtMs(null)).toBe("—");
  });

  it("shows milliseconds for values below 1000", () => {
    expect(fmtMs(42)).toBe("42ms");
    expect(fmtMs(999)).toBe("999ms");
  });

  it("converts to seconds for values >= 1000", () => {
    expect(fmtMs(1000)).toBe("1.0s");
    expect(fmtMs(2500)).toBe("2.5s");
  });
});

// ── fmtPct ────────────────────────────────────────────────────────────────────

describe("fmtPct", () => {
  it("returns em dash for null", () => {
    expect(fmtPct(null)).toBe("—");
  });

  it("formats percentage with one decimal place", () => {
    expect(fmtPct(100)).toBe("100.0%");
    expect(fmtPct(98.6)).toBe("98.6%");
    expect(fmtPct(0)).toBe("0.0%");
  });

  it("works with string numbers", () => {
    expect(fmtPct("50")).toBe("50.0%");
  });
});

// ── fmtTime ───────────────────────────────────────────────────────────────────

describe("fmtTime", () => {
  it("returns a non-empty string for a valid ISO timestamp", () => {
    const result = fmtTime("2026-03-17T12:00:00Z");
    expect(typeof result).toBe("string");
    expect(result.length).toBeGreaterThan(0);
  });

  it("returns a string for invalid/falsy inputs (does not throw)", () => {
    // fmtTime gracefully handles null, undefined, empty string, and invalid dates
    // without throwing — exact return value depends on JS engine Date behavior
    expect(() => fmtTime(null)).not.toThrow();
    expect(() => fmtTime("")).not.toThrow();
    expect(() => fmtTime(undefined)).not.toThrow();
    expect(() => fmtTime("not-a-date")).not.toThrow();
  });
});

// ── fmtDuration ───────────────────────────────────────────────────────────────

describe("fmtDuration", () => {
  it("returns 0s for falsy input", () => {
    expect(fmtDuration(0)).toBe("0s");
    expect(fmtDuration(null)).toBe("0s");
  });

  it("formats seconds", () => {
    expect(fmtDuration(45)).toBe("45s");
    expect(fmtDuration(1)).toBe("1s");
  });

  it("formats minutes and seconds", () => {
    expect(fmtDuration(90)).toBe("1m 30s");
    expect(fmtDuration(60)).toBe("1m 0s");
    expect(fmtDuration(3599)).toBe("59m 59s");
  });

  it("formats hours and minutes", () => {
    expect(fmtDuration(3600)).toBe("1h 0m");
    expect(fmtDuration(5400)).toBe("1h 30m");
    expect(fmtDuration(7260)).toBe("2h 1m");
  });
});

// ── clamp ─────────────────────────────────────────────────────────────────────

describe("clamp", () => {
  it("returns value when within range", () => {
    expect(clamp(5, 0, 10)).toBe(5);
  });

  it("returns lo when value is below range", () => {
    expect(clamp(-5, 0, 10)).toBe(0);
  });

  it("returns hi when value exceeds range", () => {
    expect(clamp(15, 0, 10)).toBe(10);
  });

  it("handles boundary values", () => {
    expect(clamp(0, 0, 10)).toBe(0);
    expect(clamp(10, 0, 10)).toBe(10);
  });
});

// ── storageKey ────────────────────────────────────────────────────────────────

describe("storageKey", () => {
  it("namespaces the key", () => {
    expect(storageKey("theme")).toBe("claude-monitor:theme");
    expect(storageKey("apiKey")).toBe("claude-monitor:apiKey");
  });
});

// ── readStorage / writeStorage ────────────────────────────────────────────────
// Use a simple in-memory localStorage mock so tests are environment-independent.

function makeLocalStorageMock() {
  let store = {};
  return {
    getItem: (key) => (key in store ? store[key] : null),
    setItem: (key, value) => { store[key] = String(value); },
    removeItem: (key) => { delete store[key]; },
    clear: () => { store = {}; },
  };
}

describe("readStorage", () => {
  let lsMock;
  beforeEach(() => {
    lsMock = makeLocalStorageMock();
    vi.stubGlobal("localStorage", lsMock);
  });

  it("returns fallback when key is absent", () => {
    expect(readStorage("missing", "default")).toBe("default");
  });

  it("returns stored value when key exists", () => {
    lsMock.setItem("claude-monitor:test", JSON.stringify("hello"));
    expect(readStorage("test", "fallback")).toBe("hello");
  });

  it("handles stored objects", () => {
    lsMock.setItem("claude-monitor:obj", JSON.stringify({ a: 1 }));
    expect(readStorage("obj", null)).toEqual({ a: 1 });
  });

  it("returns fallback on JSON parse error", () => {
    lsMock.setItem("claude-monitor:bad", "not-json{{");
    expect(readStorage("bad", "fallback")).toBe("fallback");
  });
});

describe("writeStorage", () => {
  let lsMock;
  beforeEach(() => {
    lsMock = makeLocalStorageMock();
    vi.stubGlobal("localStorage", lsMock);
  });

  it("persists a value that can be read back", () => {
    writeStorage("color", "dark");
    expect(readStorage("color", "light")).toBe("dark");
  });

  it("persists objects", () => {
    writeStorage("obj", { x: 42 });
    expect(readStorage("obj", null)).toEqual({ x: 42 });
  });

  it("does not throw when localStorage throws on setItem", () => {
    lsMock.setItem = () => { throw new Error("quota exceeded"); };
    expect(() => writeStorage("key", "val")).not.toThrow();
  });
});
