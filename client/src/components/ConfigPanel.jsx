import { useState, useEffect } from "react";
import { Spinner, Empty, SectionHeader } from "./ui";
import { useApi } from "../hooks/useApi";

function Row({ label, value, accent }) {
  return (
    <div style={{
      display: "flex", justifyContent: "space-between", alignItems: "center",
      padding: "7px 0", borderBottom: "1px solid var(--border)", fontSize: 12,
    }}>
      <span style={{ color: "var(--muted)" }}>{label}</span>
      <span style={{
        fontFamily: "var(--font-mono)", fontSize: 11,
        color: accent || "var(--text)",
        maxWidth: "55%", overflow: "hidden", textOverflow: "ellipsis", textAlign: "right",
      }}>
        {value}
      </span>
    </div>
  );
}

export default function ConfigPanel({ baseUrl, apiKey }) {
  const [config,  setConfig]  = useState(null);
  const [health,  setHealth]  = useState(null);
  const [loading, setLoading] = useState(false);
  const [error,   setError]   = useState(null);

  const { get, post, del } = useApi(baseUrl, apiKey);

  const fetchAll = async () => {
    setLoading(true);
    setError(null);
    try {
      const [cfg, hlth] = await Promise.all([
        get("/api/config"),
        get("/health"),
      ]);
      setConfig(cfg);
      setHealth(hlth);
    } catch (e) {
      setError(e.message);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => { fetchAll(); }, [baseUrl, apiKey]); // eslint-disable-line

  const handleReset = async () => {
    if (!window.confirm("Reset all events and stats? This cannot be undone.")) return;
    try {
      await del("/api/events");
      await fetchAll();
    } catch (e) {
      setError(e.message);
    }
  };

  const handlePoll = async () => {
    try {
      await post("/api/poll");
      setTimeout(fetchAll, 2000);
    } catch (e) {
      setError(e.message);
    }
  };

  if (loading) return (
    <div style={{ display: "flex", alignItems: "center", justifyContent: "center", height: "100%", gap: 10 }}>
      <Spinner /> <span style={{ color: "var(--muted)", fontSize: 12 }}>Loading config…</span>
    </div>
  );

  if (error) return (
    <div style={{ padding: "24px 20px" }}>
      <div style={{
        background: "color-mix(in srgb, var(--red) 8%, var(--raised))",
        border: "1px solid color-mix(in srgb, var(--red) 25%, var(--border))",
        borderRadius: "var(--r-md)",
        padding: "14px 16px",
        marginBottom: 14,
        display: "flex",
        alignItems: "flex-start",
        gap: 10,
      }}>
        <span style={{ color: "var(--red)", fontSize: 14, lineHeight: 1.4, flexShrink: 0 }}>⚠</span>
        <div>
          <div style={{ color: "var(--red)", fontSize: 12, fontWeight: 600, marginBottom: 3 }}>Connection Error</div>
          <div style={{ color: "var(--muted)", fontSize: 11, fontFamily: "var(--font-mono)", wordBreak: "break-all" }}>{error}</div>
        </div>
      </div>
      <button className="btn-sm" onClick={fetchAll}>↺ Retry</button>
    </div>
  );

  if (!config) return <Empty icon="⚙" text="No config loaded" sub="Configure the backend URL in Settings" />;

  return (
    <div style={{ height: "100%", overflowY: "auto", padding: "12px 14px" }}>

      {/* Health */}
      {health && (
        <div style={{ marginBottom: 18 }}>
          <SectionHeader title="Health" right={
            <button className="btn-sm btn-ghost" onClick={fetchAll}>↺ Refresh</button>
          } />
          <Row label="Status"     value={health.status}       accent={health.status === "ok" ? "var(--green)" : "var(--red)"} />
          <Row label="Uptime"     value={health.uptime} />
          <Row label="Events"     value={(health.event_count || 0).toLocaleString()} />
          <Row label="WS Clients" value={health.ws_clients} />
          <Row label="Poller"     value={health.poller_ok ? "Running" : "Disabled"} accent={health.poller_ok ? "var(--green)" : "var(--muted)"} />
          <Row label="Server Time" value={new Date(health.server_time).toLocaleTimeString()} />
        </div>
      )}

      {/* Server */}
      <div style={{ marginBottom: 18 }}>
        <SectionHeader title="Server" />
        <Row label="Port"           value={config.server_port} />
        <Row label="WS Clients"     value={config.ws_clients} accent="var(--cyan)" />
        <Row label="Admin Key Set"  value={config.anthropic_key_set ? "Yes" : "No"} accent={config.anthropic_key_set ? "var(--green)" : "var(--yellow)"} />
        <Row label="API Key Set"    value={config.api_key_set ? "Yes" : "No"} accent={config.api_key_set ? "var(--green)" : "var(--red)"} />
      </div>

      {/* Store */}
      <div style={{ marginBottom: 18 }}>
        <SectionHeader title="Store" />
        <Row label="Max Events"   value={config.max_events?.toLocaleString()} />
        <Row label="Max Sessions" value={config.max_sessions?.toLocaleString()} />
        <Row label="Poll Interval" value={`${config.poll_interval_sec}s`} />
        <Row label="Usage Window" value={`${config.usage_window_minutes}min`} />
      </div>

      {/* CORS */}
      <div style={{ marginBottom: 18 }}>
        <SectionHeader title="Allowed Origins" />
        {(config.allowed_origins || []).map(o => (
          <div key={o} style={{ padding: "5px 0", borderBottom: "1px solid var(--border)", fontSize: 11, fontFamily: "var(--font-mono)", color: "var(--text)" }}>{o}</div>
        ))}
        {!config.allowed_origins?.length && (
          <div style={{ fontSize: 11, color: "var(--muted)" }}>None configured</div>
        )}
      </div>

      {/* Filtered types */}
      <div style={{ marginBottom: 18 }}>
        <SectionHeader title="Filtered Event Types" />
        {config.filtered_event_types?.length > 0
          ? config.filtered_event_types.map(t => (
            <div key={t} style={{ padding: "5px 0", borderBottom: "1px solid var(--border)", fontSize: 11, fontFamily: "var(--font-mono)", color: "var(--red)" }}>{t}</div>
          ))
          : <div style={{ fontSize: 11, color: "var(--muted)" }}>None — all event types allowed</div>
        }
      </div>

      {/* Actions */}
      <div style={{ marginBottom: 18 }}>
        <SectionHeader title="Actions" />
        <div style={{ display: "flex", gap: 8, flexWrap: "wrap" }}>
          <button className="btn-sm" onClick={handlePoll}
            title={config.anthropic_key_set ? "Trigger immediate Admin API poll" : "Requires ANTHROPIC_ADMIN_KEY"}>
            ↯ Trigger Poll
          </button>
          <button className="btn-sm btn-danger" onClick={handleReset}>
            ✕ Reset Events
          </button>
          <button className="btn-sm btn-ghost" onClick={fetchAll}>
            ↺ Refresh Config
          </button>
        </div>
      </div>
    </div>
  );
}
