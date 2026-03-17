import { useState, useCallback, useMemo, useRef } from "react";

const MAX_EVENTS   = 500;
const MAX_TOK_HIST = 60;

/**
 * useMonitor — central state for all dashboard data.
 * Receives events from the WS hook and maintains derived state.
 */
export function useMonitor() {
  const [events,     setEvents]     = useState([]);
  const [stats,      setStats]      = useState(null);
  const [sessions,   setSessions]   = useState({});   // id → session
  const [tokenHist,  setTokenHist]  = useState([]);   // rolling chart data
  const [costHist,   setCostHist]   = useState([]);
  const [activeAgents, setActiveAgents] = useState(new Set());
  const tickRef = useRef(0);

  // Called when a new event arrives via WS
  const onEvent = useCallback(ev => {
    setEvents(prev => {
      if (ev.id && prev.some(e => e.id === ev.id)) return prev;
      const next = [ev, ...prev];
      return next.length > MAX_EVENTS ? next.slice(0, MAX_EVENTS) : next;
    });

    // Maintain active agent set
    if (ev.agent_id) {
      if (ev.type === "SubagentStop" || ev.type === "SessionEnd") {
        setActiveAgents(s => { const n = new Set(s); n.delete(ev.agent_id); return n; });
      } else {
        setActiveAgents(s => new Set([...s, ev.agent_id]));
      }
    }

    // Session tracking
    if (ev.session_id) {
      setSessions(prev => {
        const existing = prev[ev.session_id] || {
          id:         ev.session_id,
          status:     "active",
          started_at: ev.timestamp,
          agents:     [],
          total_tokens: 0,
          total_cost_usd: 0,
          event_count: 0,
          model: ev.model || "",
        };

        const updated = {
          ...existing,
          event_count:     existing.event_count + 1,
          total_tokens:    existing.total_tokens + (ev.input_tokens || 0) + (ev.output_tokens || 0),
          total_cost_usd:  existing.total_cost_usd + (ev.cost_usd || 0),
        };

        if (ev.agent_id && !existing.agents.includes(ev.agent_id)) {
          updated.agents = [...existing.agents, ev.agent_id];
          updated.agent_count = updated.agents.length;
        }
        if (ev.type === "SessionEnd") {
          updated.status   = "ended";
          updated.ended_at = ev.timestamp;
        }

        return { ...prev, [ev.session_id]: updated };
      });
    }

    // Token / cost history for charts
    const toks = (ev.input_tokens || 0) + (ev.output_tokens || 0);
    if (toks > 0) {
      tickRef.current++;
      const label = new Date(ev.timestamp || Date.now())
        .toLocaleTimeString([], { hour: "2-digit", minute: "2-digit", second: "2-digit" });

      setTokenHist(h => {
        const next = [...h, { t: label, v: toks, in: ev.input_tokens || 0, out: ev.output_tokens || 0 }];
        return next.length > MAX_TOK_HIST ? next.slice(-MAX_TOK_HIST) : next;
      });
    }

    if (ev.cost_usd) {
      const label = new Date(ev.timestamp || Date.now())
        .toLocaleTimeString([], { hour: "2-digit", minute: "2-digit", second: "2-digit" });
      setCostHist(h => {
        const next = [...h, { t: label, v: ev.cost_usd }];
        return next.length > MAX_TOK_HIST ? next.slice(-MAX_TOK_HIST) : next;
      });
    }
  }, []);

  // Called when the WS pushes a stats snapshot (every 5s from backend)
  const onStats = useCallback(s => setStats(s), []);

  // Called on initial connect — backend sends last 100 events
  const onSnapshot = useCallback(({ events: evs }) => {
    if (!evs?.length) return;
    setEvents(evs.slice(0, MAX_EVENTS));

    // Build all derived state in one pass, then set state once each
    const sessMap = {};
    const agentSet = new Set();
    const newTokenHist = [];
    const newCostHist = [];

    evs.forEach(ev => {
      if (ev.agent_id) {
        if (ev.type === "SubagentStop" || ev.type === "SessionEnd") {
          agentSet.delete(ev.agent_id);
        } else {
          agentSet.add(ev.agent_id);
        }
      }
      if (ev.session_id) {
        const existing = sessMap[ev.session_id] || {
          id: ev.session_id, status: "active",
          started_at: ev.timestamp, agents: [],
          total_tokens: 0, total_cost_usd: 0, event_count: 0,
        };
        const updatedAgents = ev.agent_id && !existing.agents.includes(ev.agent_id)
          ? [...existing.agents, ev.agent_id]
          : existing.agents;
        sessMap[ev.session_id] = {
          ...existing,
          event_count:    existing.event_count + 1,
          total_tokens:   existing.total_tokens + (ev.input_tokens || 0) + (ev.output_tokens || 0),
          total_cost_usd: existing.total_cost_usd + (ev.cost_usd || 0),
          status: ev.type === "SessionEnd" ? "ended" : existing.status,
          agents: updatedAgents,
          agent_count: updatedAgents.length,
        };
      }
      const toks = (ev.input_tokens || 0) + (ev.output_tokens || 0);
      if (toks > 0) {
        const label = new Date(ev.timestamp || Date.now())
          .toLocaleTimeString([], { hour: "2-digit", minute: "2-digit", second: "2-digit" });
        newTokenHist.push({ t: label, v: toks, in: ev.input_tokens || 0, out: ev.output_tokens || 0 });
      }
      if (ev.cost_usd) {
        const label = new Date(ev.timestamp || Date.now())
          .toLocaleTimeString([], { hour: "2-digit", minute: "2-digit", second: "2-digit" });
        newCostHist.push({ t: label, v: ev.cost_usd });
      }
    });

    setSessions(sessMap);
    setActiveAgents(agentSet);
    if (newTokenHist.length) setTokenHist(newTokenHist.slice(-MAX_TOK_HIST));
    if (newCostHist.length) setCostHist(newCostHist.slice(-MAX_TOK_HIST));
  }, []);

  const reset = useCallback(() => {
    setEvents([]);
    setStats(null);
    setSessions({});
    setTokenHist([]);
    setCostHist([]);
    setActiveAgents(new Set());
  }, []);

  const seedDemo = useCallback((events, stats, tokenHist, costHist, sessions) => {
    setEvents(events);
    setStats(stats);
    setTokenHist(tokenHist);
    setCostHist(costHist);
    const sessMap = {};
    sessions.forEach(s => { sessMap[s.id] = s; });
    setSessions(sessMap);
    const active = new Set(events.filter(e => e.type === "SubagentStart").map(e => e.agent_id).filter(Boolean));
    setActiveAgents(active);
  }, []);

  const sessionList = useMemo(() => Object.values(sessions)
    .sort((a, b) => new Date(b.started_at) - new Date(a.started_at)),
  [sessions]);

  return {
    events, stats, sessions: sessionList, tokenHist, costHist,
    activeAgents, onEvent, onStats, onSnapshot, reset, seedDemo,
  };
}
