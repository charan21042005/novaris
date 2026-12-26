// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 5: REAL-TIME FULL-DUPLEX WEBSOCKET PROTOCOL CLIENT (Phase 5, Day 59)
// FILE: frontend/src/types/telemetry.ts
// PURPOSE: Strict Immutable Domain Types for RFC 6455 Live Telemetry & Control
// ==============================================================================
//
// 📚 BEGINNER'S GUIDE TO DUAL WIRE vs VIEW TYPES (`snake_case` -> `camelCase`):
//    1. Why keep BOTH `RawGatewayTelemetryFrame` AND `LiveTelemetryEvent`?
//       Go backend structs serialize JSON using idiomatic FinTech `snake_case`
//       (`amount_cents`, `fraud_risk_score`, `is_probe`), matching Kafka & OpenAPI
//       specs across Phases 1–4. React + TypeScript components idiomatically use
//       `camelCase` (`amountCents`, `fraudRiskScore`, `isProbe`).
//    2. Single Boundary Normalization (`Raw -> LiveTelemetryEvent`):
//       Parsing wire fields into one immutable normalized object inside
//       `useNovarisWebSocket.ts` keeps every JSX table cell guaranteed non-null
//       with safe fallback defaults (`currency = "USD"`), isolating future
//       backend field renames to ONE adapter function!
//    3. Zero Runtime Bundle Cost:
//       Under TypeScript's `erasableSyntaxOnly`, every `type` and `interface`
//       below completely disappears at Vite bundle time (`0` bytes shipped).
// ==============================================================================

/**
 * Finite state machine governing the native browser WebSocket lifecycle.
 * - `connecting`: Initial HTTP/1.1 Upgrade -> `101 Switching Protocols` handshake.
 * - `connected`: Persistent TCP tunnel open (`WebSocket.OPEN`); frames flow live.
 * - `reconnecting`: Drop detected; bounded exponential backoff timer scheduled.
 * - `disconnected`: Intentionally paused by operator (`Pause Stream` button).
 * - `error`: Runtime cannot construct WebSocket or socket dial threw fault.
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
 * Single ranked Lundberg TreeSHAP feature attribution returned by Go Gateway / FastAPI Fraud-ML.
 */
export interface ShapFactorItem {
  readonly feature: string;
  readonly human_label: string;
  readonly feature_value: number;
  readonly shap_log_odds: number;
  readonly probability_delta_pct: number;
  readonly abs_importance_share_pct: number;
  readonly direction: string;
}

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
  readonly gatewayMs?: number;
  readonly shapBaseValue?: number;
  readonly shapBaselineRiskPct?: number;
  readonly shapFactors?: readonly ShapFactorItem[];
  readonly explanationSummary?: string;
  readonly isProbe: boolean;
  readonly message: string;
  readonly timestamp: string;
}

/**
 * Raw wire shape emitted by Go Gateway `services/gateway/internal/ws/hub.go`.
 * Covers BOTH telemetry stream events (`tx.event`) and session control packets
 * (`ws.hello` handshake summary & `server.pong` RTT echo reply).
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
  readonly gateway_ms?: number;
  readonly shap_base_value?: number;
  readonly shap_baseline_risk_pct?: number;
  readonly explanation_factors?: readonly ShapFactorItem[];
  readonly explanation_summary?: string;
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
  readonly emitProbeBurst: (count?: number) => boolean;
  readonly reconnect: () => void;
  readonly disconnect: () => void;
  readonly clearEvents: () => void;
}

/**
 * Aggregated 1-second slice driving Apache ECharts throughput & latency spline series.
 */
export interface OpsBucketPoint {
  readonly label: string;
  readonly secondEpoch: number;
  readonly totalEvents: number;
  readonly clearedEvents: number;
  readonly flaggedEvents: number;
  readonly p50Ms: number;
  readonly p95Ms: number;
  readonly p99Ms: number;
}

/**
 * Histogram latency distribution bucket highlighting `<= 12ms` vs `> 12ms` SLA breaches.
 */
export interface LatencyHistogramBin {
  readonly label: string;
  readonly count: number;
  readonly isBreachBin: boolean;
}

/**
 * Verdict counts & total dollar volume across calibrated fraud decision bands.
 */
export interface OpsDecisionSummary {
  readonly clearedCount: number;
  readonly reviewCount: number;
  readonly declinedCount: number;
  readonly totalExposureCents: number;
}

/**
 * Complete pure snapshot consumed identically by Apache ECharts & Vitest math specs.
 */
export interface OpsDashboardMetrics {
  readonly windowSeconds: number;
  readonly slaBudgetMs: number;
  readonly sampleCount: number;
  readonly currentTps: number;
  readonly peakTps: number;
  readonly p50Ms: number;
  readonly p95Ms: number;
  readonly p99Ms: number;
  readonly meanMs: number;
  readonly ewmaMs: number;
  readonly slaCompliancePct: number;
  readonly timeline: readonly OpsBucketPoint[];
  readonly histogram: readonly LatencyHistogramBin[];
  readonly decisions: OpsDecisionSummary;
}
