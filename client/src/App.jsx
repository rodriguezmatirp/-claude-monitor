import { useState, useCallback, useEffect, useRef } from "react";
import { useWebSocket, WS_STATE } from "./hooks/useWebSocket";
import { useMonitor } from "./hooks/useMonitor";
import ConnectionBar from "./components/ConnectionBar";
import KpiStrip      from "./components/KpiStrip";
import EventFeed     from "./components/EventFeed";
import AgentsGraph   from "./components/AgentsGraph";
import SessionTracker from "./components/SessionTracker";
import ConfigPanel   from "./components/ConfigPanel";
import { TokenChart, CumulativeCostChart, ToolBreakdown, ModelBreakdown } from "./components/Charts";
import SettingsModal, { loadSettings } from "./components/SettingsModal";
import { SectionHeader, Spinner, Dot } from "./components/ui";
import { readStorage, writeStorage, fmt } from "./lib/utils";
import { DEMO_STATS, DEMO_TOKEN_HIST, DEMO_COST_HIST, DEMO_EVENTS, DEMO_SESSIONS } from "./lib/demoData";
import "./app.css";

const MAIN_TABS = [
  { id: "feed",     label: "Event Feed"     },
  { id: "graph",    label: "Agents Graph"   },
  { id: "sessions", label: "Sessions"       },
  { id: "config",   label: "Config"         },
];

export default function App() {
  const [settings,     setSettings]     = useState(loadSettings);
  const [showSettings, setShowSettings] = useState(!settings.apiKey);
  const [mainTab,      setMainTab]      = useState("feed");
  const [theme,        setTheme]        = useState(() => readStorage("theme", "dark"));
  const [demoActive,   setDemoActive]   = useState(false);
  const demoSeeded = useRef(false);

  useEffect(() => {
    document.documentElement.dataset.theme = theme;
  }, [theme]);

  const toggleTheme = () => {
    const next = theme === "dark" ? "light" : "dark";
    setTheme(next);
    writeStorage("theme", next);
  };

  const monitor = useMonitor();

  const wsHandlers = {
    onEvent:    monitor.onEvent,
    onStats:    monitor.onStats,
    onSnapshot: monitor.onSnapshot,
  };

  const ws = useWebSocket(
    settings.wsUrl,
    settings.apiKey,
    wsHandlers,
    !!settings.apiKey,
  );

  // Seed demo data when disconnected with no real data
  useEffect(() => {
    if (ws.status === WS_STATE.CONNECTED) {
      if (demoActive) {
        monitor.reset();
        setDemoActive(false);
        demoSeeded.current = false;
      }
      return;
    }
    if (demoSeeded.current) return;
    const timer = setTimeout(() => {
      if (ws.status !== WS_STATE.CONNECTED && !demoSeeded.current) {
        demoSeeded.current = true;
        setDemoActive(true);
        monitor.seedDemo(DEMO_EVENTS, DEMO_STATS, DEMO_TOKEN_HIST, DEMO_COST_HIST, DEMO_SESSIONS);
      }
    }, 600);
    return () => clearTimeout(timer);
  }, [ws.status]); // eslint-disable-line

  const handleSaveSettings = useCallback(s => {
    setSettings(s);
    monitor.reset();
    demoSeeded.current = false;
    setDemoActive(false);
  }, [monitor]);

  return (
    <div className="app-shell">

      {/* ── Top bar ──────────────────────────────────────────────────────── */}
      <header className="top-bar">
        <div className="top-bar-left">
          <span className="logo-mark">◈</span>
          <div style={{ display: "flex", flexDirection: "column", gap: 0 }}>
            <span className="app-title">Claude Monitor</span>
          </div>
        </div>
        <nav className="main-nav">
          {MAIN_TABS.map(t => (
            <button
              key={t.id}
              className={`nav-tab ${mainTab === t.id ? "active" : ""}`}
              onClick={() => setMainTab(t.id)}
            >
              {t.label}
            </button>
          ))}
        </nav>
        <div className="top-bar-right">
          {demoActive && (
            <span style={{
              fontSize: 9.5, fontFamily: "var(--font-mono)", fontWeight: 600,
              padding: "2px 7px", borderRadius: "var(--r-sm)",
              background: "color-mix(in srgb, var(--yellow) 12%, var(--raised))",
              border: "1px solid color-mix(in srgb, var(--yellow) 30%, transparent)",
              color: "var(--yellow)", letterSpacing: ".06em", textTransform: "uppercase",
            }}>
              Demo
            </span>
          )}
          <ConnectionBar
            status={ws.status}
            lastError={ws.lastError}
            retryCount={ws.retryCount}
            lastPingMs={ws.lastPingMs}
            reconnect={ws.reconnect}
            disconnect={ws.disconnect}
            eventCount={monitor.events.length}
            inline
          />
          <div className="top-bar-divider" />
          <button
            className="btn-sm btn-ghost theme-toggle"
            onClick={toggleTheme}
            title={`Switch to ${theme === "dark" ? "light" : "dark"} mode`}
          >
            {theme === "dark" ? "☀" : "☾"}
          </button>
          <button className="btn-sm btn-ghost" onClick={() => setShowSettings(true)}
            style={{ display: "flex", alignItems: "center", gap: 5 }}>
            <span style={{ fontSize: 12 }}>⚙</span> Settings
          </button>
          {ws.status === WS_STATE.CONNECTED && (
            <button className="btn-sm btn-ghost btn-danger-ghost" onClick={monitor.reset}>
              ↺ Reset
            </button>
          )}
        </div>
      </header>

      {/* ── KPI strip ────────────────────────────────────────────────────── */}
      <KpiStrip
        stats={monitor.stats}
        sessions={monitor.sessions}
        activeAgents={monitor.activeAgents}
      />

      {/* ── Main content ─────────────────────────────────────────────────── */}
      <div className="main-content">

        {/* ── Left: main tab panel ── */}
        <div className="left-col">
          <div className="panel" style={{ flex: 1 }}>
            {mainTab === "feed"     && <EventFeed events={monitor.events} wsStatus={ws.status} onOpenSettings={() => setShowSettings(true)} />}
            {mainTab === "graph"    && (
              <AgentsGraph
                events={monitor.events}
                activeAgents={monitor.activeAgents}
              />
            )}
            {mainTab === "sessions" && <SessionTracker sessions={monitor.sessions} />}
            {mainTab === "config"   && (
              <ConfigPanel
                baseUrl={settings.backendUrl}
                apiKey={settings.apiKey}
              />
            )}
          </div>
        </div>

        {/* ── Right: stats sidebar ── */}
        <aside className="right-col">

          <div className="panel sidebar-panel">
            <SectionHeader title="Token Throughput" />
            <TokenChart data={monitor.tokenHist} />
            <div className="sidebar-legend">
              {[["var(--blue)", "Input"], ["var(--cyan)", "Output"]].map(([c, l]) => (
                <div key={l} className="sidebar-legend-item">
                  <div style={{ width: 12, height: 2, background: c, borderRadius: 1 }} />{l}
                </div>
              ))}
              {monitor.tokenHist.length > 0 && (
                <span style={{ marginLeft: "auto", fontSize: 9.5, fontFamily: "var(--font-mono)", color: "var(--muted)" }}>
                  {fmt((monitor.stats?.total_tokens_in ?? 0) + (monitor.stats?.total_tokens_out ?? 0))} total
                </span>
              )}
            </div>
          </div>

          <div className="panel sidebar-panel">
            <SectionHeader title="Cumulative Cost" />
            <CumulativeCostChart data={monitor.costHist} totalCost={monitor.stats?.total_cost_usd ?? 0} />
          </div>

          <div className="panel sidebar-panel">
            <SectionHeader title="Top Tools" />
            <ToolBreakdown stats={monitor.stats} />
          </div>

          <div className="panel sidebar-panel">
            <SectionHeader title="Model Usage" />
            <ModelBreakdown stats={monitor.stats} />
          </div>

        </aside>
      </div>

      {showSettings && (
        <SettingsModal
          settings={settings}
          onSave={handleSaveSettings}
          onClose={() => setShowSettings(false)}
        />
      )}
    </div>
  );
}
