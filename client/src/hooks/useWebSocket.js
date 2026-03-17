import { useState, useEffect, useRef, useCallback } from "react";
import { WS_RECONNECT_DELAYS } from "../lib/constants";

export const WS_STATE = {
  CONNECTING:    "connecting",
  CONNECTED:     "connected",
  DISCONNECTED:  "disconnected",
  RECONNECTING:  "reconnecting",
  ERROR:         "error",
};

/**
 * useWebSocket
 *
 * Connects to the backend WebSocket, auto-reconnects with
 * exponential backoff, and dispatches inbound messages to handlers.
 *
 * @param {string}   url      - WebSocket URL
 * @param {string}   apiKey   - Bearer token
 * @param {object}   handlers - { onEvent, onStats, onSnapshot }
 * @param {boolean}  enabled  - pause/resume connection
 */
export function useWebSocket(url, apiKey, handlers, enabled = true) {
  const [status,       setStatus]       = useState(WS_STATE.DISCONNECTED);
  const [lastError,    setLastError]    = useState(null);
  const [retryCount,   setRetryCount]   = useState(0);
  const [lastPingMs,   setLastPingMs]   = useState(null);

  const wsRef       = useRef(null);
  const retryRef    = useRef(0);
  const timerRef    = useRef(null);
  const handlersRef = useRef(handlers);
  const pingRef     = useRef(null);
  const pingTime    = useRef(null);
  const unmounted   = useRef(false);

  // Keep handlers ref fresh without re-connecting
  useEffect(() => { handlersRef.current = handlers; }, [handlers]);

  const connect = useCallback(() => {
    if (unmounted.current || !enabled || !url || !apiKey) return;

    setStatus(retryRef.current > 0 ? WS_STATE.RECONNECTING : WS_STATE.CONNECTING);
    setLastError(null);

    // Attach the key as a URL param (WS headers not supported in browsers)
    const wsUrl = `${url}?api_key=${encodeURIComponent(apiKey)}`;
    const ws = new WebSocket(wsUrl);
    wsRef.current = ws;

    ws.onopen = () => {
      if (unmounted.current) return;
      retryRef.current = 0;
      setRetryCount(0);
      setStatus(WS_STATE.CONNECTED);
      setLastError(null);

      // Start ping/pong latency measurement
      pingRef.current = setInterval(() => {
        if (ws.readyState === WebSocket.OPEN) {
          pingTime.current = Date.now();
          ws.send(JSON.stringify({ kind: "ping" }));
        }
      }, 15_000);
    };

    ws.onmessage = e => {
      try {
        const msg = JSON.parse(e.data);
        const h = handlersRef.current;
        if (msg.kind === "pong" && pingTime.current) {
          setLastPingMs(Date.now() - pingTime.current);
          pingTime.current = null;
        } else if (msg.kind === "event"    && h?.onEvent)    h.onEvent(msg.payload);
        else if (msg.kind === "stats"      && h?.onStats)    h.onStats(msg.payload);
        else if (msg.kind === "snapshot"   && h?.onSnapshot) h.onSnapshot(msg.payload);
      } catch { /* ignore malformed messages */ }
    };

    ws.onerror = () => {
      if (unmounted.current) return;
      setStatus(WS_STATE.ERROR);
      setLastError("WebSocket error");
    };

    ws.onclose = e => {
      if (unmounted.current) return;
      clearInterval(pingRef.current);

      if (e.code === 1000) {
        // Clean close — don't reconnect
        setStatus(WS_STATE.DISCONNECTED);
        return;
      }

      const delay = WS_RECONNECT_DELAYS[Math.min(retryRef.current, WS_RECONNECT_DELAYS.length - 1)];
      retryRef.current++;
      setRetryCount(retryRef.current);
      setStatus(WS_STATE.RECONNECTING);
      setLastError(`Disconnected (code ${e.code}) — retrying in ${delay/1000}s`);
      timerRef.current = setTimeout(connect, delay);
    };
  }, [url, apiKey, enabled]);

  // Manual reconnect
  const reconnect = useCallback(() => {
    retryRef.current = 0;
    clearTimeout(timerRef.current);
    wsRef.current?.close(1000);
    connect();
  }, [connect]);

  // Disconnect cleanly
  const disconnect = useCallback(() => {
    clearTimeout(timerRef.current);
    clearInterval(pingRef.current);
    wsRef.current?.close(1000);
    setStatus(WS_STATE.DISCONNECTED);
  }, []);

  useEffect(() => {
    unmounted.current = false;
    if (enabled && url && apiKey) connect();
    return () => { unmounted.current = true; disconnect(); };
  }, [connect, enabled, url, apiKey]); // eslint-disable-line

  return { status, lastError, retryCount, lastPingMs, reconnect, disconnect };
}
