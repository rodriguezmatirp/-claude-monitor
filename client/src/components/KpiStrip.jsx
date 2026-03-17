import { fmt, fmtCost, fmtPct } from "../lib/utils";

// Simple icon glyphs for each KPI card
const ICONS = {
  cost:    "$",
  tokens:  "◎",
  events:  "≡",
  sessions:"⌀",
  agents:  "⬡",
  success: "✓",
};

function KpiCard({ label, value, sub, accent = "var(--text)", featured = false, icon }) {
  return (
    <div style={{
      background:    "var(--surface)",
      border:        `1px solid var(--border)`,
      borderTop:     featured ? `2px solid ${accent}` : `1px solid var(--border)`,
      borderRadius:  "var(--r-lg)",
      padding:       featured ? "13px 16px 11px" : "11px 14px 10px",
      flex:          featured ? "1.35" : "1",
      minWidth:      0,
      position:      "relative",
      overflow:      "hidden",
      transition:    "border-color 140ms ease, box-shadow 140ms ease",
    }}>
      {featured && (
        <div style={{
          position: "absolute", inset: 0,
          background: `radial-gradient(ellipse at top right, color-mix(in srgb, ${accent} 10%, transparent) 0%, transparent 60%)`,
          pointerEvents: "none",
        }} />
      )}

      {/* Header row */}
      <div style={{
        display: "flex", alignItems: "center", justifyContent: "space-between",
        marginBottom: featured ? 9 : 7,
      }}>
        <div style={{
          fontSize: 9, fontWeight: 700, textTransform: "uppercase",
          letterSpacing: ".12em", color: "var(--muted)", lineHeight: 1,
        }}>
          {label}
        </div>
        {icon && (
          <div style={{
            fontSize: 11, color: accent, opacity: .4,
            fontFamily: "var(--font-mono)", lineHeight: 1,
          }}>
            {icon}
          </div>
        )}
      </div>

      {/* Value */}
      <div style={{
        fontFamily: "var(--font-mono)",
        fontSize:   featured ? 24 : 19,
        fontWeight: 600,
        color:      accent,
        lineHeight: 1,
        letterSpacing: featured ? "-.02em" : "-.015em",
      }}>
        {value}
      </div>

      {/* Sub */}
      {sub && (
        <div style={{
          fontSize: 10, color: "var(--muted)", marginTop: 6,
          fontFamily: "var(--font-mono)", lineHeight: 1, opacity: .8,
        }}>
          {sub}
        </div>
      )}
    </div>
  );
}

export default function KpiStrip({ stats, sessions, activeAgents }) {
  const activeSess  = sessions.filter(s => s.status === "active").length;
  const totalTokens = (stats?.total_tokens_in || 0) + (stats?.total_tokens_out || 0);
  const successRate = stats?.success_rate ?? 100;
  const errColor    = (stats?.error_count || 0) > 0 ? "var(--red)" : "var(--green)";

  return (
    <div className="kpi-strip">
      <KpiCard
        label="API Cost"
        value={fmtCost(stats?.total_cost_usd ?? 0)}
        sub="session total"
        accent="var(--yellow)"
        icon={ICONS.cost}
        featured
      />
      <KpiCard
        label="Tokens"
        value={fmt(totalTokens)}
        sub={`↑ ${fmt(stats?.total_tokens_in ?? 0)}  ↓ ${fmt(stats?.total_tokens_out ?? 0)}`}
        accent="var(--cyan)"
        icon={ICONS.tokens}
        featured
      />
      <KpiCard
        label="Total Events"
        value={fmt(stats?.total_events ?? 0)}
        sub={`${stats?.error_count ?? 0} errors`}
        accent="var(--text)"
        icon={ICONS.events}
      />
      <KpiCard
        label="Active Sessions"
        value={activeSess}
        sub={`${sessions.length} total`}
        accent="var(--orange)"
        icon={ICONS.sessions}
      />
      <KpiCard
        label="Active Agents"
        value={activeAgents.size}
        sub={`${stats?.tools_used ?? 0} tool calls`}
        accent="var(--purple)"
        icon={ICONS.agents}
      />
      <KpiCard
        label="Success Rate"
        value={fmtPct(successRate)}
        sub={`${stats?.error_count ?? 0} errors`}
        accent={errColor}
        icon={ICONS.success}
      />
    </div>
  );
}
