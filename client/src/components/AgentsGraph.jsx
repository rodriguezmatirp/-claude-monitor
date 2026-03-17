import { useState, useMemo } from "react";
import { fmt, fmtTime } from "../lib/utils";

const W = 540, H = 310;
const CX = W / 2, CY = H / 2;
const ORBIT_R = 115;
const MAIN_R  = 26;
const SUB_R   = 20;
const NODE_FILL = "#2a2a3a";

function shortId(id) {
  return id.replace(/-/g, "").slice(0, 6);
}

function buildGraph(events) {
  const order = [];
  const meta  = {}; // id -> { label, session_id, started_at }
  const stats = {}; // id -> { runs, tokens, errors, tools, lastTool, lastSeen }

  // Pass 1: collect unique agents in SubagentStart order
  events.forEach(ev => {
    if (ev.type === "SubagentStart" && ev.agent_id && !meta[ev.agent_id]) {
      order.push(ev.agent_id);
      meta[ev.agent_id]  = { label: shortId(ev.agent_id), session_id: ev.session_id, started_at: ev.timestamp };
      stats[ev.agent_id] = { runs: 0, tokens: 0, errors: 0, tools: 0, lastTool: null, lastSeen: null };
    }
  });

  // Pass 2: accumulate per-agent stats
  events.forEach(ev => {
    if (!ev.agent_id) return;
    const s = stats[ev.agent_id];
    if (!s) return;
    s.runs++;
    s.tokens += (ev.input_tokens || 0) + (ev.output_tokens || 0);
    if (ev.status === "error") s.errors++;
    if (ev.tool) { s.tools++; s.lastTool = ev.tool; }
    if (ev.timestamp) s.lastSeen = ev.timestamp;
  });

  // Main node — aggregate events without an agent_id
  const mainStats = { runs: 0, tokens: 0, errors: 0, tools: 0, lastTool: null, lastSeen: null };
  events.forEach(ev => {
    if (ev.agent_id) return;
    mainStats.runs++;
    mainStats.tokens += (ev.input_tokens || 0) + (ev.output_tokens || 0);
    if (ev.status === "error") mainStats.errors++;
    if (ev.tool) { mainStats.tools++; mainStats.lastTool = ev.tool; }
    if (ev.timestamp) mainStats.lastSeen = ev.timestamp;
  });

  const n = order.length;
  const subNodes = order.map((id, i) => {
    const angle = (2 * Math.PI * i / Math.max(n, 1)) - Math.PI / 2;
    return {
      id, label: meta[id].label,
      x: Math.round(CX + ORBIT_R * Math.cos(angle)),
      y: Math.round(CY + ORBIT_R * Math.sin(angle)),
      r: SUB_R, primary: false,
      ...stats[id],
    };
  });

  const mainNode = { id: "__main__", label: "Main", x: CX, y: CY, r: MAIN_R, primary: true, ...mainStats };
  const nodes = [mainNode, ...subNodes];
  const edges = order.map(id => ["__main__", id]);
  return { nodes, edges };
}

export default function AgentsGraph({ events, activeAgents }) {
  const [selected, setSelected] = useState(null);
  const { nodes, edges } = useMemo(() => buildGraph(events), [events]);
  const nodeMap = useMemo(() => Object.fromEntries(nodes.map(n => [n.id, n])), [nodes]);

  const toggle = id => setSelected(s => s === id ? null : id);
  const selNode = selected ? nodeMap[selected] : null;
  const hasAgents = nodes.length > 1;

  return (
    <div style={{
      position: "relative", height: "100%", minHeight: 300,
      background: "radial-gradient(ellipse at 50% 30%, var(--raised) 0%, var(--bg) 70%)",
    }}>

      <svg width="100%" height="100%" viewBox={`0 0 ${W} ${H}`} style={{ overflow: "visible" }}>
        <defs>
          <marker id="arrow" viewBox="0 0 6 6" refX="5" refY="3"
            markerWidth="4" markerHeight="4" orient="auto-start-reverse">
            <path d="M0,0 L6,3 L0,6 Z" fill="var(--border-hi)" />
          </marker>
        </defs>

        {edges.map(([a, b], i) => {
          const na = nodeMap[a], nb = nodeMap[b];
          if (!na || !nb) return null;
          const isActive = activeAgents.has(a) || activeAgents.has(b);
          return (
            <line key={i}
              x1={na.x} y1={na.y} x2={nb.x} y2={nb.y}
              stroke={isActive ? "var(--blue)" : "var(--border-hi)"}
              strokeWidth={isActive ? 1.5 : 1}
              strokeOpacity={isActive ? .8 : .4}
              strokeDasharray={isActive ? "4 3" : "none"}
              style={isActive ? { animation: "dash-flow 1s linear infinite" } : {}}
              markerEnd="url(#arrow)"
            />
          );
        })}

        {nodes.map(n => {
          const isActive = activeAgents.has(n.id) || (n.primary && activeAgents.size > 0);
          const isSel    = selected === n.id;
          const accent   = n.primary ? "var(--blue)" : "var(--purple)";
          return (
            <g key={n.id} onClick={() => toggle(n.id)} style={{ cursor: "pointer" }}>
              {isActive && (
                <circle cx={n.x} cy={n.y} r={n.r + 9}
                  fill="none" stroke={accent}
                  strokeWidth={1} strokeOpacity={.25}
                  style={{ animation: "pulse 1.8s infinite" }}
                />
              )}
              {isSel && (
                <circle cx={n.x} cy={n.y} r={n.r + 5}
                  fill="none" stroke={accent} strokeWidth={1.5} strokeOpacity={.6}
                />
              )}
              <circle cx={n.x} cy={n.y} r={n.r}
                fill={isSel ? `${accent}22` : NODE_FILL}
                stroke={isActive || isSel ? accent : "var(--border-hi)"}
                strokeWidth={isSel ? 2 : isActive ? 1.5 : 1}
              />
              <text x={n.x} y={n.y + 1} textAnchor="middle" dominantBaseline="middle"
                fill={isActive || isSel ? accent : "var(--text)"}
                fontSize={n.primary ? 11 : 9}
                fontFamily="var(--font-sans)" fontWeight={600}
              >
                {n.label}
              </text>
              {n.runs > 0 && (
                <g>
                  <circle cx={n.x + n.r - 3} cy={n.y - n.r + 3} r={8}
                    fill="var(--surface)" stroke={accent} strokeWidth={1} />
                  <text x={n.x + n.r - 3} y={n.y - n.r + 3}
                    textAnchor="middle" dominantBaseline="middle"
                    fill={accent} fontSize={7} fontFamily="var(--font-mono)">
                    {n.runs > 99 ? "99+" : n.runs}
                  </text>
                </g>
              )}
              {n.lastTool && !n.primary && (
                <g>
                  <rect x={n.x - 24} y={n.y + n.r + 3} width={48} height={13} rx={3}
                    fill="var(--raised)" stroke="var(--border)" />
                  <text x={n.x} y={n.y + n.r + 9.5}
                    textAnchor="middle" dominantBaseline="middle"
                    fill="var(--muted)" fontSize={8} fontFamily="var(--font-mono)">
                    {n.lastTool}
                  </text>
                </g>
              )}
              {n.errors > 0 && (
                <circle cx={n.x - n.r + 3} cy={n.y - n.r + 3} r={5}
                  fill="var(--red)" opacity={.9} />
              )}
            </g>
          );
        })}
      </svg>

      {selNode && (
        <div className="anim-slide-in" style={{
          position: "absolute", top: 10, right: 10, width: 210,
          background: "var(--surface)", border: "1px solid var(--border-hi)",
          borderRadius: "var(--r-lg)", padding: 14,
        }}>
          <div style={{ display: "flex", alignItems: "center", justifyContent: "space-between", marginBottom: 12 }}>
            <span style={{ fontWeight: 700, fontSize: 14, color: selNode.primary ? "var(--blue)" : "var(--purple)" }}>
              {selNode.label}
            </span>
            <button onClick={() => setSelected(null)}
              style={{ background: "none", border: "none", color: "var(--muted)", cursor: "pointer", fontSize: 14, lineHeight: 1 }}>
              ✕
            </button>
          </div>
          {[
            ["Status",    (activeAgents.has(selNode.id) || (selNode.primary && activeAgents.size > 0)) ? "Active" : "Idle"],
            ["Runs",      selNode.runs],
            ["Tokens",    fmt(selNode.tokens)],
            ["Tools",     selNode.tools],
            ["Errors",    selNode.errors],
            ["Last tool", selNode.lastTool || "—"],
            ["Last seen", selNode.lastSeen ? fmtTime(selNode.lastSeen) : "—"],
          ].map(([l, v]) => (
            <div key={l} style={{
              display: "flex", justifyContent: "space-between",
              padding: "5px 0", borderBottom: "1px solid var(--border)", fontSize: 11,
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

      <style>{`@keyframes dash-flow { to { stroke-dashoffset: -14; } }`}</style>
    </div>
  );
}
