import { WS_STATE } from "../hooks/useWebSocket";
import { Dot, Spinner } from "./ui";
import { fmtMs } from "../lib/utils";

const STATE_CONFIG = {
  [WS_STATE.CONNECTED]:    { color: "var(--green)",  label: "Connected"    },
  [WS_STATE.CONNECTING]:   { color: "var(--yellow)", label: "Connecting"   },
  [WS_STATE.RECONNECTING]: { color: "var(--yellow)", label: "Reconnecting" },
  [WS_STATE.DISCONNECTED]: { color: "var(--muted)",  label: "Disconnected" },
  [WS_STATE.ERROR]:        { color: "var(--red)",    label: "Error"        },
};

export default function ConnectionBar({ status, lastError, retryCount, lastPingMs, reconnect, disconnect, eventCount, inline = false }) {
  const cfg = STATE_CONFIG[status] ?? STATE_CONFIG[WS_STATE.DISCONNECTED];
  const isConnected = status === WS_STATE.CONNECTED;
  const isWorking   = status === WS_STATE.CONNECTING || status === WS_STATE.RECONNECTING;

  if (inline) {
    return (
      <div style={{ display: "flex", alignItems: "center", gap: 8, fontFamily: "var(--font-mono)", fontSize: 11 }}>
        <div style={{
          display: "flex", alignItems: "center", gap: 6,
          padding: "3px 9px", borderRadius: "var(--r-sm)",
          background: "var(--raised)", border: "1px solid var(--border-hi)",
        }}>
          {isWorking
            ? <Spinner size={8} />
            : <Dot color={cfg.color} pulse={isConnected} size={6} />
          }
          <span style={{ color: cfg.color, fontWeight: 600, fontSize: 10.5 }}>{cfg.label}</span>
          {isConnected && lastPingMs != null && (
            <span style={{ color: "var(--muted)", fontSize: 10 }}>{fmtMs(lastPingMs)}</span>
          )}
          {retryCount > 0 && status === WS_STATE.RECONNECTING && (
            <span style={{ color: "var(--muted)", fontSize: 10 }}>#{retryCount}</span>
          )}
          <span style={{ color: "var(--muted)", fontSize: 10, borderLeft: "1px solid var(--border-hi)", paddingLeft: 7 }}>
            {eventCount.toLocaleString()} ev
          </span>
        </div>
        {!isConnected && !isWorking && (
          <button className="btn-sm btn-primary" style={{ padding: "3px 9px", fontSize: 10.5 }} onClick={reconnect}>Reconnect</button>
        )}
        {isConnected && (
          <button className="btn-sm btn-ghost" style={{ padding: "3px 8px", fontSize: 10.5 }} onClick={disconnect}>Disconnect</button>
        )}
        {lastError && !isConnected && (
          <span style={{ color: "var(--red)", opacity: .8, maxWidth: 160, overflow: "hidden", textOverflow: "ellipsis", whiteSpace: "nowrap", fontSize: 10 }}
            title={lastError}>
            {lastError}
          </span>
        )}
      </div>
    );
  }

  return (
    <div style={{
      display: "flex", alignItems: "center", gap: 16,
      padding: "7px 16px",
      background: "var(--surface)",
      borderBottom: "1px solid var(--border)",
      fontSize: 11,
      fontFamily: "var(--font-mono)",
    }}>
      <div style={{ display: "flex", alignItems: "center", gap: 7 }}>
        {isWorking
          ? <Spinner size={10} />
          : <Dot color={cfg.color} pulse={isConnected} size={7} />
        }
        <span style={{ color: cfg.color, fontWeight: 500 }}>{cfg.label}</span>
        {retryCount > 0 && status === WS_STATE.RECONNECTING && (
          <span style={{ color: "var(--muted)" }}>(attempt {retryCount})</span>
        )}
      </div>
      {isConnected && lastPingMs != null && (
        <span style={{ color: "var(--muted)" }}>ping: {fmtMs(lastPingMs)}</span>
      )}
      <span style={{ color: "var(--muted)" }}>{eventCount.toLocaleString()} events</span>
      {lastError && !isConnected && (
        <span style={{ color: "var(--red)", opacity: .8, overflow: "hidden", textOverflow: "ellipsis", whiteSpace: "nowrap", maxWidth: 300 }}>
          {lastError}
        </span>
      )}
      <div style={{ marginLeft: "auto", display: "flex", gap: 8 }}>
        {!isConnected && (
          <button className="btn-sm" onClick={reconnect}>Reconnect</button>
        )}
        {isConnected && (
          <button className="btn-sm btn-ghost" onClick={disconnect}>Disconnect</button>
        )}
      </div>
    </div>
  );
}
