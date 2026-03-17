export const fmt = n =>
  n == null ? "—" :
  n >= 1_000_000 ? `${(n / 1e6).toFixed(2)}M` :
  n >= 1_000     ? `${(n / 1e3).toFixed(1)}K`  : `${n}`;

export const fmtCost  = n  => n == null ? "—" : n < 0.001 ? `$${n.toFixed(6)}` : `$${n.toFixed(4)}`;
export const fmtMs    = ms => ms == null ? "—" : ms < 1000 ? `${ms}ms` : `${(ms/1000).toFixed(1)}s`;
export const fmtPct   = n  => n == null ? "—" : `${Number(n).toFixed(1)}%`;

export const fmtTime = iso => {
  try {
    const d = new Date(iso);
    return d.toLocaleTimeString([], { hour: "2-digit", minute: "2-digit", second: "2-digit" });
  } catch { return iso || "—"; }
};

export const fmtDuration = sec => {
  if (!sec) return "0s";
  if (sec < 60)   return `${Math.round(sec)}s`;
  if (sec < 3600) return `${Math.floor(sec/60)}m ${Math.round(sec%60)}s`;
  return `${Math.floor(sec/3600)}h ${Math.floor((sec%3600)/60)}m`;
};

export const clamp = (v, lo, hi) => Math.min(hi, Math.max(lo, v));

// Build a storage key
export const storageKey = k => `claude-monitor:${k}`;

export function readStorage(key, fallback) {
  try { const v = localStorage.getItem(storageKey(key)); return v ? JSON.parse(v) : fallback; }
  catch { return fallback; }
}

export function writeStorage(key, value) {
  try { localStorage.setItem(storageKey(key), JSON.stringify(value)); } catch {}
}
