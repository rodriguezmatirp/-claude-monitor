import { useState } from "react";
import { readStorage, writeStorage } from "../lib/utils";

export function loadSettings() {
  return {
    backendUrl: readStorage("backendUrl", "http://localhost:8080"),
    wsUrl:      readStorage("wsUrl",      "ws://localhost:8080/ws"),
    apiKey:     readStorage("apiKey",     ""),
  };
}

export default function SettingsModal({ settings, onSave, onClose }) {
  const [form, setForm] = useState({ ...settings });

  const update = (k, v) => setForm(s => ({ ...s, [k]: v }));

  const handleSave = () => {
    writeStorage("backendUrl", form.backendUrl);
    writeStorage("wsUrl",      form.wsUrl);
    writeStorage("apiKey",     form.apiKey);
    onSave(form);
    onClose();
  };

  return (
    <div style={{
      position: "fixed", inset: 0, zIndex: 999,
      background: "rgba(0,0,0,.6)", backdropFilter: "blur(4px)",
      display: "flex", alignItems: "center", justifyContent: "center",
    }} onClick={onClose}>
      <div
        className="anim-fade-up"
        style={{
          background: "var(--surface)", border: "1px solid var(--border-hi)",
          borderRadius: "var(--r-lg)", padding: 24, width: 420,
          boxShadow: "0 24px 64px rgba(0,0,0,.4)",
        }}
        onClick={e => e.stopPropagation()}
      >
        <div style={{ display: "flex", alignItems: "center", justifyContent: "space-between", marginBottom: 20 }}>
          <span style={{ fontWeight: 700, fontSize: 15 }}>Connection Settings</span>
          <button onClick={onClose} style={{ background: "none", border: "none", color: "var(--muted)", cursor: "pointer", fontSize: 18 }}>✕</button>
        </div>

        {[
          { key: "backendUrl", label: "Backend REST URL", placeholder: "http://localhost:8080" },
          { key: "wsUrl",      label: "WebSocket URL",    placeholder: "ws://localhost:8080/ws" },
          { key: "apiKey",     label: "API Key",          placeholder: "your-bearer-token", type: "password" },
        ].map(f => (
          <div key={f.key} style={{ marginBottom: 14 }}>
            <label style={{ display: "block", fontSize: 11, color: "var(--muted)", marginBottom: 5, textTransform: "uppercase", letterSpacing: ".08em" }}>
              {f.label}
            </label>
            <input
              type={f.type || "text"}
              value={form[f.key]}
              onChange={e => update(f.key, e.target.value)}
              placeholder={f.placeholder}
              className="settings-input"
            />
          </div>
        ))}

        <div style={{ display: "flex", gap: 8, justifyContent: "flex-end", marginTop: 20 }}>
          <button className="btn-sm btn-ghost" onClick={onClose}>Cancel</button>
          <button className="btn-sm btn-primary" onClick={handleSave}>Save & Reconnect</button>
        </div>
      </div>
    </div>
  );
}
