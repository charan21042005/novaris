// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 5: REAL-TIME FULL-DUPLEX WEBSOCKET PROTOCOL CLIENT (Phase 5, Day 59)
// FILE: frontend/src/types/telemetry.ts
// PURPOSE: Strict Immutable Domain Types for RFC 6455 Live Telemetry & Control
// ==============================================================================

/**
 * Finite state machine governing the native browser WebSocket lifecycle.
 */
export type WsConnectionState =
  | 'connecting'
  | 'connected'
  | 'reconnecting'
  | 'disconnected'
  | 'error';

/**
 * Supported diagnostic probe flavors sent upstream over full-duplex WebSocket frames.
 */
export type WsProbeScenario = 'cleared' | 'review' | 'declined';

/**
 * Canonical normalized live transaction event rendered inside `LiveOpsFeedPane`
 * without refreshing the page (mirrors Go Gateway `ws.LiveTelemetryEvent`).
 */
export interface LiveTelemetryEvent {
  readonly kind: 'tx.event';
  readonly eventId: string;
  readonly eventType: string;
  readonly sequence: number;
  readonly transactionId: string;
  readonly merchantId: string;
  readonly payerId: string;
  readonly payeeId: string;
  readonly amountCents: number;
  readonly currency: string;
  readonly status: string;
  readonly fraudRiskScore?: number;
  readonly fraudDecision?: string;
  readonly fraudSource?: string;
  readonly breakerState?: string;
  readonly inferenceMs?: number;
  readonly isProbe: boolean;
  readonly message: string;
  readonly timestamp: string;
}

/**
 * Raw wire shape emitted by Go Gateway `services/gateway/internal/ws/hub.go`.
 */
export interface RawGatewayTelemetryFrame {
  readonly kind?: string;
  readonly event_id?: string;
  readonly event_type?: string;
  readonly sequence?: number;
  readonly transaction_id?: string;
  readonly merchant_id?: string;
  readonly payer_id?: string;
  readonly payee_id?: string;
  readonly amount_cents?: number;
  readonly currency?: string;
  readonly status?: string;
  readonly fraud_risk_score?: number;
  readonly fraud_decision?: string;
  readonly fraud_source?: string;
  readonly breaker_state?: string;
  readonly inference_ms?: number;
  readonly is_probe?: boolean;
  readonly message?: string;
  readonly timestamp?: string;
  readonly session_id?: string;
  readonly connected_clients?: number;
  readonly echo_client_sent_at?: number;
  readonly protocol?: string;
  readonly heartbeat_ms?: number;
  readonly server_timestamp?: string;
}

/**
 * Session metadata received immediately upon WebSocket `ws.hello` handshake or `server.pong`.
 */
export interface WsSessionMetadata {
  readonly sessionId: string | null;
  readonly protocol: string;
  readonly connectedClients: number;
  readonly heartbeatMs: number;
  readonly lastSequence: number;
  readonly lastPongRttMs: number | null;
  readonly lastServerTimestamp: string | null;
}

/**
 * Public imperative + reactive API returned by `useNovarisWebSocket`.
 */
export interface UseNovarisWebSocketResult {
  readonly resolvedWsUrl: string;
  readonly connectionState: WsConnectionState;
  readonly reconnectAttempt: number;
  readonly lastError: string | null;
  readonly session: WsSessionMetadata;
  readonly events: readonly LiveTelemetryEvent[];
  readonly totalEventsReceived: number;
  readonly sendPing: () => boolean;
  readonly emitBackendProbe: (scenario: WsProbeScenario) => boolean;
  readonly reconnect: () => void;
  readonly disconnect: () => void;
  readonly clearEvents: () => void;
}
