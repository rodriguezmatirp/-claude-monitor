import { fmt, fmtTime, fmtDuration, fmtCost } from "../lib/utils";
import { Dot, Empty } from "./ui";

function StatCell({ label, value, accent }) {
  return (
    <div>
      <div style={{ fontSize: 9, color: "var(--muted)", textTransform: "uppercase", letterSpacing: ".09em", fontWeight: 600, marginBottom: 3 }}>
        {label}
      </div>
      <div style={{ fontSize: 12, fontFamily: "var(--font-mono)", color: accent || "var(--text)", fontWeight: 500 }}>
        {value}
      </div>
    </div>
  );
}

function SessionCard({ sess }) {
  const isActive = sess.status === "active";
  const durSec   = sess.ended_at
    ? (new Date(sess.ended_at) - new Date(sess.started_at)) / 1000
    : (Date.now() - new Date(sess.started_at)) / 1000;

  const shortId = sess.id.length > 20
    ? sess.id.slice(0, 10) + "…" + sess.id.slice(-4)
    : sess.id;

  return (
    <div style={{
      background:  "var(--surface)",
      border:      `1px solid ${isActive ? "color-mix(in srgb, var(--orange) 30%, var(--border))" : "var(--border)"}`,
      borderLeft:  `3px solid ${isActive ? "var(--orange)" : "var(--border-hi)"}`,
      borderRadius: "var(--r-md)",
      padding:     "12px 14px",
      marginBottom: 8,
    }}>
      {/* Header */}
      <div style={{ display: "flex", alignItems: "center", gap: 8, marginBottom: 11 }}>
        <Dot color={isActive ? "var(--orange)" : "var(--muted)"} pulse={isActive} size={7} />
        <span style={{
          fontFamily: "var(--font-mono)", fontSize: 11, color: "var(--cyan)",
          flex: 1, overflow: "hidden", textOverflow: "ellipsis", whiteSpace: "nowrap",
        }}>
          {shortId}
        </span>
        <span style={{
          fontSize: 9, fontWeight: 700, letterSpacing: ".08em", textTransform: "uppercase",
          padding: "2px 7px", borderRadius: "var(--r-sm)",
          background: isActive ? "color-mix(in srgb, var(--orange) 12%, var(--raised))" : "var(--raised)",
          color: isActive ? "var(--orange)" : "var(--muted)",
          border: `1px solid ${isActive ? "color-mix(in srgb, var(--orange) 28%, transparent)" : "transparent"}`,
        }}>
          {isActive ? "● Active" : "Ended"}
        </span>
      </div>

      {/* Stats grid — 3 columns */}
      <div style={{ display: "grid", gridTemplateColumns: "1fr 1fr 1fr", gap: "10px 16px", marginBottom: 10 }}>
        <StatCell label="Duration" value={fmtDuration(durSec)} />
        <StatCell label="Tokens"   value={fmt(sess.total_tokens)}     accent="var(--cyan)"   />
        <StatCell label="Cost"     value={fmtCost(sess.total_cost_usd)} accent="var(--yellow)" />
        <StatCell label="Events"   value={sess.event_count} />
        <StatCell label="Agents"   value={sess.agent_count || sess.agents?.length || 0} accent="var(--purple)" />
        <StatCell label="Started"  value={fmtTime(sess.started_at)} />
      </div>

      {/* Token usage bar */}
      {sess.total_tokens > 0 && (
        <div style={{ marginBottom: 10 }}>
          <div style={{ height: 3, background: "var(--border)", borderRadius: 99, overflow: "hidden" }}>
            <div style={{
              height: "100%", borderRadius: 99,
              background: "linear-gradient(90deg, var(--blue), var(--cyan))",
              width: `${Math.min(100, (sess.total_tokens / 200_000) * 100)}%`,
              transition: "width .4s ease",
            }} />
          </div>
        </div>
      )}

      {/* Agent tags */}
      {sess.agents?.length > 0 && (
        <div style={{ display: "flex", flexWrap: "wrap", gap: 4 }}>
          {sess.agents.map(a => (
            <span key={a} style={{
              fontSize: 9.5, padding: "2px 7px", borderRadius: "var(--r-sm)",
              background: "color-mix(in srgb, var(--purple) 10%, var(--raised))",
              color: "var(--purple)",
              border: "1px solid color-mix(in srgb, var(--purple) 20%, transparent)",
              fontFamily: "var(--font-mono)",
            }}>
              {a}
            </span>
          ))}
        </div>
      )}
    </div>
  );
}

export default function SessionTracker({ sessions }) {
  const active = sessions.filter(s => s.status === "active");
  const ended  = sessions.filter(s => s.status === "ended");

  if (sessions.length === 0) {
    return <Empty icon="⌁" text="No sessions yet" sub="Sessions will appear once Claude Code starts running" />;
  }

  return (
    <div style={{ height: "100%", overflowY: "auto", padding: "12px 14px" }}>
      {active.length > 0 && (
        <>
          <div style={{
            display: "flex", alignItems: "center", gap: 7,
            fontSize: 10, fontWeight: 700, textTransform: "uppercase",
            letterSpacing: ".1em", color: "var(--orange)", marginBottom: 10,
          }}>
            <span style={{ width: 6, height: 6, borderRadius: "50%", background: "var(--orange)", display: "inline-block", animation: "pulse 1.4s infinite" }} />
            Active ({active.length})
          </div>
          {active.map(s => <SessionCard key={s.id} sess={s} />)}
        </>
      )}
      {ended.length > 0 && (
        <>
          <div style={{
            fontSize: 10, fontWeight: 700, textTransform: "uppercase",
            letterSpacing: ".1em", color: "var(--muted)",
            margin: `${active.length > 0 ? "16px" : "0"} 0 10px`,
          }}>
            Ended ({ended.length})
          </div>
          {ended.map(s => <SessionCard key={s.id} sess={s} />)}
        </>
      )}
    </div>
  );
}
