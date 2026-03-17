import { useState, useMemo } from "react";
import { GRAPH_NODES, GRAPH_EDGES } from "../lib/constants";
import { fmt, fmtTime } from "../lib/utils";

const ACCENT = "var(--blue)";
const NODE_C = "#2a2a3a";

function buildAgentData(events) {
  const data = {};
  GRAPH_NODES.forEach(n => {
    data[n.id] = { runs: 0, tokens: 0, errors: 0, tools: 0, lastTool: null, lastSeen: null };
  });
  events.forEach(ev => {
    if (!ev.agent_id || !data[ev.agent_id]) return;
    const d = data[ev.agent_id];
    d.runs++;
    d.tokens += (ev.input_tokens || 0) + (ev.output_tokens || 0);
    if (ev.status === "error") d.errors++;
    if (ev.tool)  { d.tools++; d.lastTool = ev.tool; }
    if (ev.timestamp) d.lastSeen = ev.timestamp;
  });
  return data;
}

export default function AgentsGraph({ events, activeAgents }) {
  const [selected, setSelected] = useState(null);
  const agentData = useMemo(() => buildAgentData(events), [events]);

  const toggle = id => setSelected(s => s === id ? null : id);

  const selNode = selected ? GRAPH_NODES.find(n => n.id === selected) : null;
  const selData = selected ? agentData[selected] : null;

  return (
    <div style={{
      position: "relative", height: "100%", minHeight: 300,
      background: "radial-gradient(ellipse at 50% 30%, var(--raised) 0%, var(--bg) 70%)",
    }}>
      <svg width="100%" height="100%" viewBox="0 0 540 310" style={{ overflow: "visible" }}>
        <defs>
          <marker id="arrow" viewBox="0 0 6 6" refX="5" refY="3"
            markerWidth="4" markerHeight="4" orient="auto-start-reverse">
            <path d="M0,0 L6,3 L0,6 Z" fill="var(--border-hi)" />
          </marker>
        </defs>

        {/* Edges */}
        {GRAPH_EDGES.map(([a, b], i) => {
          const na = GRAPH_NODES.find(n => n.id === a);
          const nb = GRAPH_NODES.find(n => n.id === b);
          const isActive = activeAgents.has(a) || activeAgents.has(b);
          return (
            <line key={i}
              x1={na.x} y1={na.y} x2={nb.x} y2={nb.y}
              stroke={isActive ? "var(--blue)" : "var(--border-hi)"}
              strokeWidth={isActive ? 1.5 : 1}
              strokeOpacity={isActive ? .8 : .4}
              strokeDasharray={isActive ? "4 3" : "none"}
              style={isActive ? {
                strokeDashoffset: 0,
                animation: "dash-flow 1s linear infinite",
              } : {}}
              markerEnd="url(#arrow)"
            />
          );
        })}

        {/* Nodes */}
        {GRAPH_NODES.map(n => {
          const isActive = activeAgents.has(n.id);
          const isSel    = selected === n.id;
          const d        = agentData[n.id];
          const accent   = n.primary ? "var(--blue)" : "var(--purple)";

          return (
            <g key={n.id} onClick={() => toggle(n.id)} style={{ cursor: "pointer" }}>
              {/* Active glow */}
              {isActive && (
                <circle cx={n.x} cy={n.y} r={n.r + 9}
                  fill="none" stroke={accent}
                  strokeWidth={1} strokeOpacity={.25}
                  style={{ animation: "pulse 1.8s infinite" }}
                />
              )}

              {/* Selection ring */}
              {isSel && (
                <circle cx={n.x} cy={n.y} r={n.r + 5}
                  fill="none" stroke={accent}
                  strokeWidth={1.5} strokeOpacity={.6}
                />
              )}

              {/* Node circle */}
              <circle cx={n.x} cy={n.y} r={n.r}
                fill={isSel ? `${accent}22` : NODE_C}
                stroke={isActive || isSel ? accent : "var(--border-hi)"}
                strokeWidth={isSel ? 2 : isActive ? 1.5 : 1}
              />

              {/* Label */}
              <text x={n.x} y={n.y + 1} textAnchor="middle" dominantBaseline="middle"
                fill={isActive || isSel ? accent : "var(--text)"}
                fontSize={n.primary ? 11 : 9}
                fontFamily="var(--font-sans)"
                fontWeight={600}
              >
                {n.id}
              </text>

              {/* Run count badge */}
              {d?.runs > 0 && (
                <g>
                  <circle cx={n.x + n.r - 3} cy={n.y - n.r + 3} r={8}
                    fill="var(--surface)" stroke={accent} strokeWidth={1} />
                  <text x={n.x + n.r - 3} y={n.y - n.r + 3}
                    textAnchor="middle" dominantBaseline="middle"
                    fill={accent} fontSize={7} fontFamily="var(--font-mono)">
                    {d.runs > 99 ? "99+" : d.runs}
                  </text>
                </g>
              )}

              {/* Last tool label */}
              {d?.lastTool && (
                <g>
                  <rect x={n.x - 24} y={n.y + n.r + 3} width={48} height={13} rx={3}
                    fill="var(--raised)" stroke="var(--border)" />
                  <text x={n.x} y={n.y + n.r + 9.5}
                    textAnchor="middle" dominantBaseline="middle"
                    fill="var(--muted)" fontSize={8} fontFamily="var(--font-mono)">
                    {d.lastTool}
                  </text>
                </g>
              )}

              {/* Error badge */}
              {d?.errors > 0 && (
                <circle cx={n.x - n.r + 3} cy={n.y - n.r + 3} r={5}
                  fill="var(--red)" opacity={.9} />
              )}
            </g>
          );
        })}
      </svg>

      {/* Detail panel */}
      {selNode && selData && (
        <div className="anim-slide-in" style={{
          position: "absolute", top: 10, right: 10, width: 210,
          background: "var(--surface)", border: "1px solid var(--border-hi)",
          borderRadius: "var(--r-lg)", padding: 14,
        }}>
          <div style={{ display: "flex", alignItems: "center", justifyContent: "space-between", marginBottom: 12 }}>
            <span style={{
              fontWeight: 700, fontSize: 14,
              color: selNode.primary ? "var(--blue)" : "var(--purple)",
            }}>
              {selNode.id}
            </span>
            <button
              onClick={() => setSelected(null)}
              style={{ background: "none", border: "none", color: "var(--muted)", cursor: "pointer", fontSize: 14, lineHeight: 1 }}
            >
              ✕
            </button>
          </div>

          {[
            ["Status",    activeAgents.has(selNode.id) ? "Active" : "Idle"],
            ["Runs",      selData.runs],
            ["Tokens",    fmt(selData.tokens)],
            ["Tools",     selData.tools],
            ["Errors",    selData.errors],
            ["Last tool", selData.lastTool || "—"],
            ["Last seen", selData.lastSeen ? fmtTime(selData.lastSeen) : "—"],
          ].map(([l, v]) => (
            <div key={l} style={{
              display: "flex", justifyContent: "space-between",
              padding: "5px 0", borderBottom: "1px solid var(--border)",
              fontSize: 11,
            }}>
              <span style={{ color: "var(--muted)" }}>{l}</span>
              <span style={{
                fontFamily: "var(--font-mono)",
                color: l === "Status" && v === "Active" ? "var(--green)"
                     : l === "Errors" && v > 0         ? "var(--red)"
                     : "var(--text)",
              }}>{v}</span>
            </div>
          ))}
        </div>
      )}

      <style>{`
        @keyframes dash-flow { to { stroke-dashoffset: -14; } }
      `}</style>
    </div>
  );
}
