import { clsx } from "clsx";

/* ── Card ─────────────────────────────────────────────────────────────────── */
export function Card({ children, className, style }) {
  return (
    <div className={clsx("card", className)} style={style}>
      {children}
    </div>
  );
}

/* ── Badge ────────────────────────────────────────────────────────────────── */
export function Badge({ children, color, style }) {
  return (
    <span
      className="badge"
      style={{
        color,
        background: color ? `${color}18` : undefined,
        borderColor: color ? `${color}33` : undefined,
        ...style,
      }}
    >
      {children}
    </span>
  );
}

/* ── Dot ──────────────────────────────────────────────────────────────────── */
export function Dot({ color = "#34d399", pulse = false, size = 7 }) {
  return (
    <span
      style={{
        display: "inline-block",
        width: size,
        height: size,
        borderRadius: "50%",
        background: color,
        flexShrink: 0,
        animation: pulse ? "pulse 1.4s infinite" : undefined,
      }}
    />
  );
}

/* ── Meter ────────────────────────────────────────────────────────────────── */
export function Meter({ value, color = "var(--blue)", height = 3, max = 100 }) {
  const pct = Math.min(100, Math.max(0, (value / max) * 100));
  return (
    <div style={{ height, background: "var(--border)", borderRadius: 99, overflow: "hidden" }}>
      <div style={{ width: `${pct}%`, height: "100%", background: color, borderRadius: 99, transition: "width .4s ease" }} />
    </div>
  );
}

/* ── Spinner ──────────────────────────────────────────────────────────────── */
export function Spinner({ size = 14 }) {
  return (
    <span
      style={{
        display: "inline-block",
        width:  size,
        height: size,
        border: `2px solid var(--border-hi)`,
        borderTopColor: "var(--blue)",
        borderRadius: "50%",
        animation: "spin .7s linear infinite",
      }}
    />
  );
}

/* ── Empty state ──────────────────────────────────────────────────────────── */
export function Empty({ icon = "○", text = "No data yet", sub, size }) {
  return (
    <div className={`empty-state${size === "sm" ? " empty-sm" : ""}`}>
      <div className="empty-icon-wrap">{icon}</div>
      <div className="empty-title">{text}</div>
      {sub && <div className="empty-sub">{sub}</div>}
    </div>
  );
}

/* ── Section header ───────────────────────────────────────────────────────── */
export function SectionHeader({ title, right, style }) {
  return (
    <div className="section-header" style={style}>
      <span className="section-header-title">{title}</span>
      {right && <div style={{ display: "flex", alignItems: "center", gap: 8 }}>{right}</div>}
    </div>
  );
}

/* ── Tooltip ──────────────────────────────────────────────────────────────── */
export function ChartTooltip({ active, payload, label }) {
  if (!active || !payload?.length) return null;
  return (
    <div style={{
      background: "var(--raised)", border: "1px solid var(--border-hi)",
      borderRadius: "var(--r-md)", padding: "7px 11px",
      fontFamily: "var(--font-mono)", fontSize: 11,
    }}>
      <div style={{ color: "var(--muted)", marginBottom: 3 }}>{label}</div>
      {payload.map((p, i) => (
        <div key={i} style={{ color: p.color || "var(--text)" }}>
          {p.name}: <span style={{ color: "var(--text)" }}>{p.value?.toLocaleString?.() ?? p.value}</span>
        </div>
      ))}
    </div>
  );
}
