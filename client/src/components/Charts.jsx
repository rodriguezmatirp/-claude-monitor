import {
  AreaChart, Area,
  XAxis, YAxis, Tooltip, ResponsiveContainer,
} from "recharts";
import { ChartTooltip } from "./ui";
import { fmt, fmtCost } from "../lib/utils";
import { Empty } from "./ui";

export function TokenChart({ data }) {
  if (!data.length) return <Empty icon="∿" text="Waiting for token events…" sub="Token data will appear here once connected" size="sm" />;
  return (
    <ResponsiveContainer width="100%" height={120}>
      <AreaChart data={data} margin={{ top: 4, right: 0, bottom: 0, left: -20 }}>
        <defs>
          <linearGradient id="gIn" x1="0" y1="0" x2="0" y2="1">
            <stop offset="0%" stopColor="var(--blue)" stopOpacity={.35} />
            <stop offset="100%" stopColor="var(--blue)" stopOpacity={0} />
          </linearGradient>
          <linearGradient id="gOut" x1="0" y1="0" x2="0" y2="1">
            <stop offset="0%" stopColor="var(--cyan)" stopOpacity={.28} />
            <stop offset="100%" stopColor="var(--cyan)" stopOpacity={0} />
          </linearGradient>
        </defs>
        <XAxis dataKey="t" tick={false} axisLine={false} tickLine={false} />
        <YAxis
          tick={{ fontSize: 9, fill: "var(--muted)", fontFamily: "var(--font-mono)" }}
          axisLine={false} tickLine={false} tickFormatter={fmt} width={36}
        />
        <Tooltip content={<ChartTooltip />} />
        <Area type="monotone" dataKey="in"  name="Input"  stroke="var(--blue)" strokeWidth={1.5} fill="url(#gIn)"  dot={false} isAnimationActive={false} />
        <Area type="monotone" dataKey="out" name="Output" stroke="var(--cyan)" strokeWidth={1.5} fill="url(#gOut)" dot={false} isAnimationActive={false} />
      </AreaChart>
    </ResponsiveContainer>
  );
}

export function CumulativeCostChart({ data, totalCost }) {
  if (!data.length) return <Empty icon="$" text="Waiting for cost events…" sub="Cost data will appear here once connected" size="sm" />;

  let running = 0;
  const cumulative = data.map(d => {
    running += d.v || 0;
    return { t: d.t, v: running };
  });

  return (
    <>
      <div style={{ display: "flex", alignItems: "baseline", gap: 6, marginBottom: 8 }}>
        <span style={{ fontFamily: "var(--font-mono)", fontSize: 22, fontWeight: 600, color: "var(--yellow)", lineHeight: 1, letterSpacing: "-.02em" }}>
          {fmtCost(totalCost)}
        </span>
        <span style={{ fontSize: 10, color: "var(--muted)" }}>session total</span>
      </div>
      <ResponsiveContainer width="100%" height={90}>
        <AreaChart data={cumulative} margin={{ top: 4, right: 0, bottom: 0, left: -20 }}>
          <defs>
            <linearGradient id="gCost" x1="0" y1="0" x2="0" y2="1">
              <stop offset="0%" stopColor="var(--yellow)" stopOpacity={.4} />
              <stop offset="100%" stopColor="var(--yellow)" stopOpacity={0} />
            </linearGradient>
          </defs>
          <XAxis dataKey="t" tick={false} axisLine={false} tickLine={false} />
          <YAxis
            tick={{ fontSize: 9, fill: "var(--muted)", fontFamily: "var(--font-mono)" }}
            axisLine={false} tickLine={false}
            tickFormatter={v => `$${v.toFixed(2)}`} width={36}
          />
          <Tooltip
            content={({ active, payload }) => {
              if (!active || !payload?.length) return null;
              return (
                <div style={{
                  background: "var(--raised)", border: "1px solid var(--border-hi)",
                  borderRadius: "var(--r-md)", padding: "6px 10px",
                  fontFamily: "var(--font-mono)", fontSize: 11,
                }}>
                  <span style={{ color: "var(--yellow)" }}>${payload[0]?.value?.toFixed(5) ?? "—"}</span>
                  <span style={{ color: "var(--muted)", marginLeft: 4 }}>cumulative</span>
                </div>
              );
            }}
          />
          <Area type="monotone" dataKey="v" stroke="var(--yellow)" strokeWidth={1.5} fill="url(#gCost)" dot={false} isAnimationActive={false} />
        </AreaChart>
      </ResponsiveContainer>
    </>
  );
}

export function ToolBreakdown({ stats }) {
  const entries = Object.entries(stats?.tool_counts || {})
    .sort((a, b) => b[1] - a[1]).slice(0, 8);
  const total = entries.reduce((s, [, c]) => s + c, 0) || 1;
  const max   = entries[0]?.[1] || 1;

  if (!entries.length) return <Empty icon="⚙" text="No tool usage yet" sub="Tool calls will appear here once active" size="sm" />;

  return (
    <div style={{ display: "flex", flexDirection: "column", gap: 7 }}>
      {entries.map(([tool, count], i) => (
        <div key={tool}>
          <div style={{ display: "flex", alignItems: "center", justifyContent: "space-between", marginBottom: 4 }}>
            <span style={{ fontSize: 11, color: "var(--text)", overflow: "hidden", textOverflow: "ellipsis", whiteSpace: "nowrap", maxWidth: "60%" }}>
              {tool}
            </span>
            <div style={{ display: "flex", gap: 8, alignItems: "center" }}>
              <span style={{ fontSize: 10, fontFamily: "var(--font-mono)", color: "var(--muted)" }}>
                {Math.round(count / total * 100)}%
              </span>
              <span style={{ fontSize: 10, fontFamily: "var(--font-mono)", color: "var(--purple)", minWidth: 22, textAlign: "right" }}>
                {count}
              </span>
            </div>
          </div>
          <div style={{ height: 3, background: "var(--border)", borderRadius: 99 }}>
            <div style={{
              width: `${(count / max) * 100}%`, height: "100%",
              background: `color-mix(in srgb, var(--purple) ${60 + (i * -6)}%, var(--blue))`,
              borderRadius: 99, transition: "width .4s ease",
            }} />
          </div>
        </div>
      ))}
    </div>
  );
}

export function ModelBreakdown({ stats }) {
  const entries = Object.entries(stats?.model_counts || {})
    .sort((a, b) => b[1] - a[1]);
  const total = entries.reduce((s, [, c]) => s + c, 0) || 1;

  const COLORS = ["var(--blue)", "var(--cyan)", "var(--green)", "var(--purple)"];

  if (!entries.length) return <Empty icon="◈" text="No model data yet" sub="Model usage will show here once active" size="sm" />;

  return (
    <div style={{ display: "flex", flexDirection: "column", gap: 8 }}>
      {entries.map(([model, count], i) => {
        const pct = Math.round(count / total * 100);
        const shortModel = model.replace("claude-", "").replace("-20", " '").replace(/(\d{2})$/, "$1");
        return (
          <div key={model}>
            <div style={{ display: "flex", justifyContent: "space-between", alignItems: "baseline", marginBottom: 4 }}>
              <span style={{
                fontSize: 11, color: "var(--text)", overflow: "hidden",
                textOverflow: "ellipsis", whiteSpace: "nowrap", maxWidth: "70%",
              }} title={model}>
                {shortModel}
              </span>
              <span style={{ fontFamily: "var(--font-mono)", fontSize: 11, color: COLORS[i % COLORS.length], fontWeight: 600 }}>
                {pct}%
              </span>
            </div>
            <div style={{ height: 4, background: "var(--border)", borderRadius: 99 }}>
              <div style={{
                width: `${pct}%`, height: "100%",
                background: COLORS[i % COLORS.length], borderRadius: 99,
                transition: "width .4s ease",
              }} />
            </div>
          </div>
        );
      })}
    </div>
  );
}
