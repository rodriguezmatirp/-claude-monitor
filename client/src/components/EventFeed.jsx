import { useState, useMemo } from "react";
import { EVENT_META, FILTER_TABS } from "../lib/constants";
import { fmtTime, fmt } from "../lib/utils";
import { Empty, Badge, Dot, Spinner } from "./ui";
import { WS_STATE } from "../hooks/useWebSocket";

function FilterTab({ id, label, active, onClick, count }) {
  return (
    <button
      className={`filter-tab ${active ? "active" : ""}`}
      onClick={() => onClick(id)}
    >
      {label}
      {count != null && count > 0 && (
        <span style={{
          marginLeft: 5,
          fontSize: 9,
          fontFamily: "var(--font-mono)",
          fontWeight: 600,
          padding: "1px 4px",
          borderRadius: 99,
          background: active ? "color-mix(in srgb, var(--blue) 20%, transparent)" : "var(--raised)",
          color: active ? "var(--blue)" : "var(--muted)",
          lineHeight: 1.4,
          display: "inline-block",
        }}>
          {count}
        </span>
      )}
    </button>
  );
}

function EventRow({ ev, expanded, onToggle }) {
  const meta = EVENT_META[ev.type] || { color: "var(--muted)", label: ev.type };
  const hasDetail = ev.command || ev.prompt || ev.tool || ev.model;
  const totalTok  = (ev.input_tokens || 0) + (ev.output_tokens || 0);

  return (
    <div
      className={`ev-row ${expanded ? "expanded" : ""}`}
      onClick={() => hasDetail && onToggle(ev.id)}
      style={{ cursor: hasDetail ? "pointer" : "default" }}
    >
      <div className="ev-row-main">
        {/* left accent bar */}
        <span style={{
          width: 2, flexShrink: 0, alignSelf: "stretch",
          background: meta.color, borderRadius: 2, marginRight: 10,
          opacity: 0.7,
        }} />

        {/* type pill */}
        <span className="ev-type-pill" style={{
          color: meta.color,
          borderColor: `${meta.color}30`,
          background: `${meta.color}0c`,
        }}>
          {meta.label}
        </span>

        {/* main text */}
        <span style={{ flex: 1, overflow: "hidden", textOverflow: "ellipsis", whiteSpace: "nowrap", fontSize: 12 }}>
          {ev.type === "UserPromptSubmit" && ev.prompt
            ? <span style={{ color: "var(--text)", fontStyle: "italic" }}>"{ev.prompt}"</span>
            : ev.command
            ? <span style={{ fontFamily: "var(--font-mono)", fontSize: 11, color: "var(--cyan)" }}>$ {ev.command}</span>
            : ev.tool
            ? <span style={{ color: "var(--text)" }}>{ev.tool}{ev.agent_id ? <span style={{ color: "var(--muted)" }}> · {ev.agent_id}</span> : null}</span>
            : <span style={{ color: "var(--muted)" }}>{ev.agent_id || ev.session_id || ev.type}</span>
          }
        </span>

        {/* token count */}
        {totalTok > 0 && (
          <span style={{
            color: "var(--muted)", fontSize: 10.5, fontFamily: "var(--font-mono)",
            whiteSpace: "nowrap", padding: "1px 5px", borderRadius: "var(--r-sm)",
            background: "var(--raised)",
          }}>
            {fmt(totalTok)}
          </span>
        )}

        {/* error badge */}
        {ev.status === "error" && (
          <span style={{
            fontSize: 9, fontWeight: 700, letterSpacing: ".06em",
            padding: "1px 5px", borderRadius: "var(--r-sm)",
            background: "color-mix(in srgb, var(--red) 12%, var(--raised))",
            border: "1px solid color-mix(in srgb, var(--red) 30%, transparent)",
            color: "var(--red)",
          }}>ERR</span>
        )}

        {/* timestamp */}
        <span style={{ color: "var(--muted)", fontSize: 10, fontFamily: "var(--font-mono)", whiteSpace: "nowrap", opacity: .7 }}>
          {fmtTime(ev.timestamp)}
        </span>
      </div>

      {/* Expanded detail */}
      {expanded && (
        <div className="ev-detail anim-fade-in">
          <div className="ev-detail-grid">
            {ev.session_id  && <div><span className="ev-det-lbl">Session</span><span className="ev-det-val mono" style={{ color: "var(--cyan)", fontSize: 10 }}>{ev.session_id.slice(0, 18)}…</span></div>}
            {ev.model       && <div><span className="ev-det-lbl">Model</span><span className="ev-det-val" style={{ fontSize: 11 }}>{ev.model}</span></div>}
            {ev.agent_id    && <div><span className="ev-det-lbl">Agent</span><span className="ev-det-val mono" style={{ color: "var(--purple)" }}>{ev.agent_id}</span></div>}
            {ev.input_tokens  != null && <div><span className="ev-det-lbl">In tokens</span><span className="ev-det-val mono">{ev.input_tokens.toLocaleString()}</span></div>}
            {ev.output_tokens != null && <div><span className="ev-det-lbl">Out tokens</span><span className="ev-det-val mono">{ev.output_tokens.toLocaleString()}</span></div>}
            {ev.cost_usd      != null && <div><span className="ev-det-lbl">Cost</span><span className="ev-det-val mono" style={{ color: "var(--yellow)" }}>${ev.cost_usd.toFixed(6)}</span></div>}
          </div>
          {ev.prompt && (
            <div style={{ marginTop: 8 }}>
              <span className="ev-det-lbl">Prompt</span>
              <div className="ev-cmd" style={{ borderLeftColor: "var(--pink)", color: "var(--text)", fontFamily: "var(--font-sans)", fontSize: 12, lineHeight: 1.5 }}>{ev.prompt}</div>
            </div>
          )}
          {ev.command && (
            <div style={{ marginTop: 8 }}>
              <span className="ev-det-lbl">Command</span>
              <div className="ev-cmd">$ {ev.command}</div>
            </div>
          )}
        </div>
      )}
    </div>
  );
}

function ConnectionBanner({ wsStatus, hasEvents, onOpenSettings }) {
  const isConnecting   = wsStatus === WS_STATE.CONNECTING || wsStatus === WS_STATE.RECONNECTING;
  const isDisconnected = wsStatus === WS_STATE.DISCONNECTED || wsStatus === WS_STATE.ERROR;

  if (wsStatus === WS_STATE.CONNECTED) return null;

  // If demo data is loaded, show slim demo notice instead of full banner
  if (hasEvents && isDisconnected) {
    return (
      <div style={{
        display: "flex", alignItems: "center", gap: 8,
        padding: "6px 14px",
        background: "color-mix(in srgb, var(--yellow) 5%, var(--surface))",
        borderBottom: "1px solid color-mix(in srgb, var(--yellow) 15%, var(--border))",
        flexShrink: 0,
      }}>
        <span style={{ fontSize: 10, color: "var(--yellow)", opacity: .8 }}>◈</span>
        <span style={{ fontSize: 11, color: "var(--muted)" }}>
          Showing demo data — connect your backend to see live events
        </span>
        <button className="btn-sm btn-ghost" style={{ marginLeft: "auto", fontSize: 10, padding: "2px 8px" }} onClick={onOpenSettings}>
          Configure
        </button>
      </div>
    );
  }

  return (
    <div className="conn-banner">
      <div style={{ flexShrink: 0 }}>
        {isConnecting
          ? <Spinner size={16} />
          : <div style={{
              width: 32, height: 32, borderRadius: "var(--r-md)",
              background: "color-mix(in srgb, var(--blue) 15%, var(--raised))",
              border: "1px solid color-mix(in srgb, var(--blue) 30%, var(--border))",
              display: "flex", alignItems: "center", justifyContent: "center",
              fontSize: 14,
            }}>◈</div>
        }
      </div>
      <div className="conn-banner-text">
        <div className="conn-banner-title">
          {isConnecting ? "Connecting to backend…" : "Not connected"}
        </div>
        <div className="conn-banner-sub">
          {isConnecting
            ? "Establishing WebSocket connection"
            : "Configure your backend URL and API key in Settings to see live data"}
        </div>
      </div>
      {isDisconnected && (
        <button className="btn-sm btn-primary" style={{ flexShrink: 0 }} onClick={onOpenSettings}>
          Configure
        </button>
      )}
    </div>
  );
}

export default function EventFeed({ events, wsStatus, onOpenSettings }) {
  const [filter,   setFilter]   = useState("all");
  const [search,   setSearch]   = useState("");
  const [expanded, setExpanded] = useState(new Set());

  const toggleExpand = id => setExpanded(s => {
    const n = new Set(s); n.has(id) ? n.delete(id) : n.add(id); return n;
  });

  const tabCounts = useMemo(() => {
    const c = {};
    events.forEach(ev => {
      const tab = EVENT_META[ev.type]?.tab;
      if (tab) c[tab] = (c[tab] || 0) + 1;
    });
    return c;
  }, [events]);

  const visible = useMemo(() => {
    let list = events;
    if (filter !== "all") list = list.filter(ev => EVENT_META[ev.type]?.tab === filter);
    if (search.trim()) {
      const q = search.toLowerCase();
      list = list.filter(ev =>
        [ev.type, ev.agent_id, ev.tool, ev.command, ev.prompt, ev.session_id, ev.model]
          .filter(Boolean).some(v => v.toLowerCase().includes(q))
      );
    }
    return list;
  }, [events, filter, search]);

  return (
    <div style={{ display: "flex", flexDirection: "column", height: "100%" }}>
      <ConnectionBanner wsStatus={wsStatus} hasEvents={events.length > 0} onOpenSettings={onOpenSettings} />

      <div className="feed-toolbar">
        {FILTER_TABS.map(t => (
          <FilterTab
            key={t.id} id={t.id} label={t.label}
            active={filter === t.id}
            onClick={setFilter}
            count={t.id !== "all" ? tabCounts[t.id] : null}
          />
        ))}
        <input
          value={search}
          onChange={e => setSearch(e.target.value)}
          placeholder="Search events…"
          className="feed-search"
        />
        <span style={{ color: "var(--muted)", fontSize: 11, fontFamily: "var(--font-mono)", flexShrink: 0 }}>
          {visible.length.toLocaleString()}
        </span>
      </div>

      <div className="ev-list">
        {visible.length === 0
          ? <Empty icon="⌁" text="No events yet" sub="Connect to your Claude Code backend to see live events" />
          : visible.map(ev => (
            <EventRow
              key={ev.id}
              ev={ev}
              expanded={expanded.has(ev.id)}
              onToggle={toggleExpand}
            />
          ))
        }
      </div>
    </div>
  );
}
