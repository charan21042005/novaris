// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 5: REAL-TIME FULL-DUPLEX WEBSOCKET PROTOCOL CLIENT (Phase 5, Day 59)
// FILE: frontend/src/hooks/useNovarisWebSocket.ts
// PURPOSE: Native Browser WebSocket Hook With Bounded Ring Buffer & Backoff Retry
// ==============================================================================
//
// 📚 WHY A DEDICATED FULL-DUPLEX WEBSOCKET HOOK BEATS HTTP `setInterval` POLLING:
//    1. Single TCP Handshake (`101 Switching Protocols`): Browser opens ONE persistent
//       socket to `/ws` (proxied cleanly by Vite `:5173/ws -> Go :8080/ws`).
//    2. Zero Idle Traffic: No repetitive HTTP GET headers every 500ms burning CPU.
//    3. Bounded FIFO Memory (`MAX_STREAM_EVENTS = 100`): Prepends incoming pushed
//       events cleanly onto an immutable slice, capping browser heap & Virtual DOM
//       diff cost at O(100) no matter how long operators keep the tab open!
//    4. Exponential Backoff Reconnect: When Go Gateway restarts, reconnect waits
//       `min(10s, 600ms * 2^attempt)` automatically and cancels cleanly on unmount.
// ==============================================================================

import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import type {
  LiveTelemetryEvent,
  RawGatewayTelemetryFrame,
  UseNovarisWebSocketResult,
  WsConnectionState,
  WsProbeScenario,
  WsSessionMetadata,
} from '@/types/telemetry';

export const MAX_STREAM_EVENTS = 100;
const BASE_RECONNECT_MS = 600;
const MAX_RECONNECT_MS = 10_000;

/**
 * Converts a relative Vite proxy path (`/ws`) or explicit `ws://`/`wss://` URL
 * into an absolute browser-dialable RFC 6455 WebSocket endpoint cleanly.
 */
export function resolveWebSocketEndpoint(configuredUrl: string): string {
  const trimmed = configuredUrl.trim();
  if (trimmed.startsWith('ws://') || trimmed.startsWith('wss://')) {
    return trimmed;
  }
  if (typeof window === 'undefined' || !window.location) {
    return 'ws://127.0.0.1:8080/ws';
  }
  const wsProto = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
  const normalizedPath = trimmed.startsWith('/') ? trimmed : `/${trimmed}`;
  return `${wsProto}//${window.location.host}${normalizedPath}`;
}

function normalizeLiveTelemetryEvent(raw: RawGatewayTelemetryFrame): LiveTelemetryEvent {
  return {
    kind: 'tx.event',
    eventId: raw.event_id ?? `evt-${Date.now()}`,
    eventType: raw.event_type ?? 'novaris.tx.unknown',
    sequence: raw.sequence ?? 0,
    transactionId: raw.transaction_id ?? 'unknown',
    merchantId: raw.merchant_id ?? 'unknown',
    payerId: raw.payer_id ?? '',
    payeeId: raw.payee_id ?? '',
    amountCents: raw.amount_cents ?? 0,
    currency: raw.currency ?? 'USD',
    status: raw.status ?? 'unknown',
    fraudRiskScore: raw.fraud_risk_score,
    fraudDecision: raw.fraud_decision,
    fraudSource: raw.fraud_source,
    breakerState: raw.breaker_state,
    inferenceMs: raw.inference_ms,
    gatewayMs: raw.gateway_ms,
    shapBaseValue: raw.shap_base_value,
    shapBaselineRiskPct: raw.shap_baseline_risk_pct,
    shapFactors: raw.explanation_factors,
    explanationSummary: raw.explanation_summary,
    isProbe: Boolean(raw.is_probe),
    message: raw.message ?? '',
    timestamp: raw.timestamp ?? new Date().toISOString(),
  };
}

const INITIAL_SESSION: WsSessionMetadata = {
  sessionId: null,
  protocol: 'RFC 6455 Full-Duplex',
  connectedClients: 0,
  heartbeatMs: 25_000,
  lastSequence: 0,
  lastPongRttMs: null,
  lastServerTimestamp: null,
};

/**
 * Manages one live persistent full-duplex WebSocket stream per mounted App shell.
 */
export function useNovarisWebSocket(
  configuredWsUrl: string,
  options?: { readonly enabled?: boolean },
): UseNovarisWebSocketResult {
  const enabled = options?.enabled ?? true;
  const resolvedWsUrl = useMemo(
    () => resolveWebSocketEndpoint(configuredWsUrl),
    [configuredWsUrl],
  );

  const [connectionState, setConnectionState] = useState<WsConnectionState>(
    enabled ? 'connecting' : 'disconnected',
  );
  const [reconnectAttempt, setReconnectAttempt] = useState<number>(0);
  const [lastError, setLastError] = useState<string | null>(null);
  const [session, setSession] = useState<WsSessionMetadata>(INITIAL_SESSION);
  const [events, setEvents] = useState<readonly LiveTelemetryEvent[]>([]);
  const [totalEventsReceived, setTotalEventsReceived] = useState<number>(0);

  // Generation counter + refs prevent stale socket callbacks from mutating state after unmount/manual close:
  const socketRef = useRef<WebSocket | null>(null);
  const retryTimerRef = useRef<ReturnType<typeof setTimeout> | null>(null);
  const manualClosedRef = useRef<boolean>(false);
  const attemptRef = useRef<number>(0);
  const connectNonceRef = useRef<number>(0);

  const clearPendingRetry = useCallback(() => {
    if (retryTimerRef.current !== null) {
      clearTimeout(retryTimerRef.current);
      retryTimerRef.current = null;
    }
  }, []);

  const connectSocket = useCallback(() => {
    clearPendingRetry();

    if (typeof WebSocket === 'undefined') {
      setConnectionState('error');
      setLastError('Browser WebSocket API unavailable in current runtime.');
      return;
    }

    // Close any prior active socket cleanly before dialing a fresh session:
    if (socketRef.current && socketRef.current.readyState !== WebSocket.CLOSED) {
      socketRef.current.close(1000, 'Reconnecting cleanly');
    }

    manualClosedRef.current = false;
    const myNonce = ++connectNonceRef.current;
    setConnectionState(attemptRef.current > 0 ? 'reconnecting' : 'connecting');

    let ws: WebSocket;
    try {
      ws = new WebSocket(resolvedWsUrl);
    } catch (err) {
      setConnectionState('error');
      setLastError(err instanceof Error ? err.message : 'Failed initializing WebSocket');
      return;
    }

    socketRef.current = ws;

    ws.onopen = () => {
      if (myNonce !== connectNonceRef.current) return;
      attemptRef.current = 0;
      setReconnectAttempt(0);
      setLastError(null);
      setConnectionState('connected');
    };

    ws.onmessage = (event: MessageEvent<string>) => {
      if (myNonce !== connectNonceRef.current) return;
      let parsed: RawGatewayTelemetryFrame;
      try {
        parsed = JSON.parse(String(event.data)) as RawGatewayTelemetryFrame;
      } catch {
        return;
      }

      if (parsed.kind === 'ws.hello') {
        setSession((prev) => ({
          ...prev,
          sessionId: parsed.session_id ?? prev.sessionId,
          protocol: parsed.protocol ?? prev.protocol,
          connectedClients: parsed.connected_clients ?? prev.connectedClients,
          heartbeatMs: parsed.heartbeat_ms ?? prev.heartbeatMs,
          lastSequence: parsed.sequence ?? prev.lastSequence,
          lastServerTimestamp: parsed.server_timestamp ?? prev.lastServerTimestamp,
        }));
        return;
      }

      if (parsed.kind === 'server.pong') {
        const nowMs = Date.now();
        const sentAt = parsed.echo_client_sent_at;
        const measuredRtt =
          typeof sentAt === 'number' && sentAt > 0 ? Math.max(0, nowMs - sentAt) : null;
        setSession((prev) => ({
          ...prev,
          connectedClients: parsed.connected_clients ?? prev.connectedClients,
          lastSequence: parsed.sequence ?? prev.lastSequence,
          lastPongRttMs: measuredRtt ?? prev.lastPongRttMs,
          lastServerTimestamp: parsed.server_timestamp ?? prev.lastServerTimestamp,
        }));
        return;
      }

      if (parsed.kind === 'tx.event') {
        const normalized = normalizeLiveTelemetryEvent(parsed);
        setTotalEventsReceived((prev) => prev + 1);
        setSession((prev) => ({
          ...prev,
          lastSequence: Math.max(prev.lastSequence, normalized.sequence),
        }));
        setEvents((prev) => [normalized, ...prev].slice(0, MAX_STREAM_EVENTS));
      }
    };

    ws.onerror = () => {
      if (myNonce !== connectNonceRef.current) return;
      setLastError(`WebSocket transport unreachable on ${resolvedWsUrl}`);
    };

    ws.onclose = () => {
      if (myNonce !== connectNonceRef.current) return;
      if (manualClosedRef.current) {
        setConnectionState('disconnected');
        return;
      }

      const nextAttempt = attemptRef.current + 1;
      attemptRef.current = nextAttempt;
      setReconnectAttempt(nextAttempt);
      setConnectionState('reconnecting');

      const delayMs = Math.min(MAX_RECONNECT_MS, BASE_RECONNECT_MS * 2 ** Math.min(nextAttempt - 1, 5));
      retryTimerRef.current = setTimeout(() => {
        if (!manualClosedRef.current) {
          connectSocket();
        }
      }, delayMs);
    };
  }, [clearPendingRetry, resolvedWsUrl]);

  useEffect(() => {
    if (!enabled) {
      setConnectionState('disconnected');
      return;
    }

    connectSocket();

    return () => {
      manualClosedRef.current = true;
      connectNonceRef.current += 1;
      clearPendingRetry();
      if (socketRef.current && socketRef.current.readyState !== WebSocket.CLOSED) {
        socketRef.current.close(1000, 'Component unmounted');
      }
      socketRef.current = null;
    };
  }, [clearPendingRetry, connectSocket, enabled]);

  const sendPing = useCallback((): boolean => {
    const ws = socketRef.current;
    if (!ws || ws.readyState !== WebSocket.OPEN) {
      return false;
    }
    ws.send(
      JSON.stringify({
        action: 'client.ping',
        client_sent_at: Date.now(),
      }),
    );
    return true;
  }, []);

  const emitBackendProbe = useCallback((scenario: WsProbeScenario): boolean => {
    const ws = socketRef.current;
    if (!ws || ws.readyState !== WebSocket.OPEN) {
      return false;
    }
    ws.send(
      JSON.stringify({
        action: 'client.emit_probe',
        scenario,
      }),
    );
    return true;
  }, []);

  const emitProbeBurst = useCallback((count = 10): boolean => {
    const ws = socketRef.current;
    if (!ws || ws.readyState !== WebSocket.OPEN) {
      return false;
    }
    ws.send(
      JSON.stringify({
        action: 'client.emit_burst',
        count,
      }),
    );
    return true;
  }, []);

  const disconnect = useCallback(() => {
    manualClosedRef.current = true;
    connectNonceRef.current += 1;
    clearPendingRetry();
    if (socketRef.current && socketRef.current.readyState !== WebSocket.CLOSED) {
      socketRef.current.close(1000, 'Paused by operator');
    }
    setConnectionState('disconnected');
  }, [clearPendingRetry]);

  const reconnect = useCallback(() => {
    attemptRef.current = 0;
    setReconnectAttempt(0);
    setLastError(null);
    connectSocket();
  }, [connectSocket]);

  const clearEvents = useCallback(() => {
    setEvents([]);
  }, []);

  return {
    resolvedWsUrl,
    connectionState,
    reconnectAttempt,
    lastError,
    session,
    events,
    totalEventsReceived,
    sendPing,
    emitBackendProbe,
    emitProbeBurst,
    reconnect,
    disconnect,
    clearEvents,
  };
}
