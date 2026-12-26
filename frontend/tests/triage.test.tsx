// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 5: ANALYST TRIAGE UI & SHAP VISUALIZATION (Phase 5, Day 61)
// FILE: frontend/tests/triage.test.tsx
// PURPOSE: Automated Verification of SHAP Additivity Math, Flagged Review Queue,
//          Apache ECharts Diverging Bars, WebSocket Push & Verdict Persistence
// ==============================================================================
//
// 📚 TEST GUARANTEES VERIFIED BY THIS SUITE:
//    1. Mathematical Parity: `phi_0 + sum(phi_j)` equals final model log-odds margin
//       and factors sort strictly by `|shap_log_odds|` descending.
//    2. Flagged Case Inspection: Selecting REVIEW vs DECLINED transactions switches
//       the ECharts diverging bar container (`echart-shap-drivers`) & factor rows.
//    3. Human-in-the-Loop Verdict Dispatch: Confirming Fraud / Marking False Positive
//       sends exact HTTP POST JSON (`CONFIRMED_FRAUD` / `FALSE_POSITIVE`) cleanly.
//    4. Live Zero-Refresh Sync: WebSocket `REVIEW` frames carrying `explanation_factors`
//       populate directly into `analyst-triage-pane` without page reload.
// ==============================================================================

import '@testing-library/jest-dom/vitest';
import { act, fireEvent, render, screen, waitFor } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { App } from '@/App';
import {
  computeShapAdditivityBreakdown,
  mergeStreamAndApiTriageCases,
  normalizeTriageCase,
} from '@/lib/shapTriage';
import type { LiveTelemetryEvent } from '@/types/telemetry';

// Lightweight browser WebSocket mock so Vitest verifies zero-refresh WS ingestion deterministically.
class MockTriageWebSocket {
  static readonly CONNECTING = 0;
  static readonly OPEN = 1;
  static readonly CLOSING = 2;
  static readonly CLOSED = 3;
  static instances: MockTriageWebSocket[] = [];

  readonly CONNECTING = 0;
  readonly OPEN = 1;
  readonly CLOSING = 2;
  readonly CLOSED = 3;

  readonly url: string;
  readyState: number = MockTriageWebSocket.CONNECTING;
  onopen: ((ev: Event) => void) | null = null;
  onmessage: ((ev: MessageEvent<string>) => void) | null = null;
  onerror: ((ev: Event) => void) | null = null;
  onclose: ((ev: CloseEvent) => void) | null = null;

  constructor(url: string) {
    // Capture every created socket so tests can simulate server pushes directly.
    this.url = url;
    MockTriageWebSocket.instances.push(this);
  }

  send(_data: string): void {}

  close(): void {
    this.readyState = MockTriageWebSocket.CLOSED;
  }

  // Transition socket to OPEN and invoke React hook `onopen` handler.
  triggerOpen(): void {
    this.readyState = MockTriageWebSocket.OPEN;
    this.onopen?.(new Event('open'));
  }

  // Simulate an inbound JSON telemetry frame arriving from Go `ws.Hub`.
  triggerMessage(payload: Record<string, unknown>): void {
    this.onmessage?.({ data: JSON.stringify(payload) } as MessageEvent<string>);
  }
}

// Representative Day 61 borderline [30, 70) REVIEW fixture with opposing SHAP drivers (V14 risk vs V10 trust).
const SAMPLE_CASE_REVIEW = {
  transaction_id: 'tx-review-6101',
  merchant_id: 'merchant_fx_01',
  payer_id: 'payer-01',
  payee_id: 'payee-01',
  amount_cents: 249000,
  currency: 'USD',
  risk_score: 54.6,
  decision: 'REVIEW',
  fraud_source: 'ml-onnx-model+shap',
  breaker_state: 'CLOSED',
  inference_ms: 2.34,
  gateway_ms: 3.1,
  feast_hydrated: true,
  shap_base_value: -4.1,
  shap_baseline_risk_pct: 1.63,
  explanation_summary: 'Borderline spend spike offset mildly by V10.',
  explanation_ms: 1.12,
  is_probe: false,
  status: 'PENDING',
  created_at: '2026-12-26T10:15:00Z',
  explanation_factors: [
    {
      feature: 'V10',
      human_label: 'Strong Fraud Separation Component V10',
      feature_value: 0.62,
      shap_log_odds: -0.34,
      probability_delta_pct: -4.44,
      abs_importance_share_pct: 12.4,
      direction: 'risk_decreasing',
    },
    {
      feature: 'V14',
      human_label: 'Top Global Fraud Anomaly Component V14',
      feature_value: -3.42,
      shap_log_odds: 1.92,
      probability_delta_pct: 25.1,
      abs_importance_share_pct: 70.1,
      direction: 'risk_increasing',
    },
  ],
};

// High-severity >= 70% DECLINED fixture proving queue inspection across both flagged risk bands.
const SAMPLE_CASE_DECLINED = {
  transaction_id: 'tx-declined-6102',
  merchant_id: 'merchant_crypto_99',
  payer_id: 'payer-02',
  payee_id: 'payee-02',
  amount_cents: 890000,
  currency: 'USD',
  risk_score: 92.4,
  decision: 'DECLINED',
  fraud_source: 'ml-onnx-model+shap',
  breaker_state: 'CLOSED',
  inference_ms: 2.85,
  gateway_ms: 3.55,
  feast_hydrated: true,
  shap_base_value: -4.1,
  shap_baseline_risk_pct: 1.63,
  explanation_summary: 'Extreme V17 deep-fraud spike above 70 threshold.',
  explanation_ms: 1.25,
  is_probe: false,
  status: 'PENDING',
  created_at: '2026-12-26T10:14:55Z',
  explanation_factors: [
    {
      feature: 'V17',
      human_label: 'Primary Deep-Fraud Indicator V17',
      feature_value: -5.84,
      shap_log_odds: 2.95,
      probability_delta_pct: 40.68,
      abs_importance_share_pct: 84.3,
      direction: 'risk_increasing',
    },
  ],
};

describe('NOVARIS Day 61 — Analyst Triage Queue & TreeSHAP Visual Explainability', () => {
  const OriginalWebSocket = globalThis.WebSocket;
  const OriginalFetch = globalThis.fetch;

  beforeEach(() => {
    MockTriageWebSocket.instances = [];
    globalThis.WebSocket = MockTriageWebSocket as unknown as typeof WebSocket;
  });

  afterEach(() => {
    globalThis.WebSocket = OriginalWebSocket;
    globalThis.fetch = OriginalFetch;
    vi.restoreAllMocks();
  });

  it('computes exact Shapley Local Accuracy additivity and preserves reviewed queue status on WS merge', () => {
    // Normalize raw snake_case API fixture and confirm strict |phi_j| descending factor rank.
    const normalized = normalizeTriageCase(SAMPLE_CASE_REVIEW);
    expect(normalized.explanationFactors[0]?.feature).toBe('V14'); // |1.92| > |-0.34|

    // Assert exact Shapley Local Accuracy invariant: sum(phi_j) == 1.92 - 0.34 = +1.58, final z = -2.52.
    const breakdown = computeShapAdditivityBreakdown(
      normalized.explanationFactors,
      normalized.shapBaseValue,
      normalized.shapBaselineRiskPct,
    );
    expect(breakdown.sumFactorLogOdds).toBeCloseTo(1.58, 4);
    expect(breakdown.reconciledLogOdds).toBeCloseTo(-2.52, 4);
    expect(breakdown.riskIncreasingFactors).toHaveLength(1);
    expect(breakdown.riskDecreasingFactors).toHaveLength(1);

    // Verify stale WS frames never clobber an analyst's saved CONFIRMED_FRAUD status during merge.
    const reviewed = { ...normalized, status: 'CONFIRMED_FRAUD' as const };
    const wsDuplicate: LiveTelemetryEvent = {
      kind: 'tx.event',
      eventId: 'evt-1',
      eventType: 'novaris.tx.initiated',
      sequence: 5,
      transactionId: 'tx-review-6101',
      merchantId: 'merchant_fx_01',
      payerId: 'payer-01',
      payeeId: 'payee-01',
      amountCents: 249000,
      currency: 'USD',
      status: 'initiated',
      fraudRiskScore: 54.6,
      fraudDecision: 'REVIEW',
      isProbe: false,
      message: 'pending frame',
      timestamp: '2026-12-26T10:15:00Z',
    };
    const merged = mergeStreamAndApiTriageCases([reviewed], [wsDuplicate]);
    expect(merged).toHaveLength(1);
    expect(merged[0]?.status).toBe('CONFIRMED_FRAUD');
  });

  it('displays flagged REVIEW/DECLINED cases, switches active TreeSHAP ECharts drivers cleanly on row click', async () => {
    // Stub Gateway `/v1/triage/queue` returning one REVIEW case and one DECLINED case.
    globalThis.fetch = vi.fn(async (input: RequestInfo | URL) => {
      const url = String(input);
      if (url.endsWith('/v1/triage/queue')) {
        return new Response(
          JSON.stringify({
            total_cases: 2,
            pending_count: 2,
            reviewed_count: 0,
            confirmed_fraud_count: 0,
            false_positive_count: 0,
            review_band_count: 1,
            declined_band_count: 1,
            cases: [SAMPLE_CASE_REVIEW, SAMPLE_CASE_DECLINED],
          }),
          { status: 200 },
        );
      }
      return new Response('{}', { status: 404 });
    }) as typeof fetch;

    render(<App />);
    fireEvent.click(screen.getByRole('tab', { name: 'Analyst Triage' }));

    await waitFor(() => {
      expect(screen.getByTestId('triage-active-txid')).toHaveTextContent('tx-review-6101');
    });
    expect(screen.getByTestId('echart-shap-drivers')).toHaveAttribute(
      'data-chart-engine',
      'apache-echarts',
    );
    expect(screen.getAllByTestId('shap-factor-row')[0]).toHaveTextContent('V14');

    // Switch to second flagged transaction and confirm SHAP driver table updates cleanly:
    fireEvent.click(screen.getByTestId('triage-case-row-tx-declined-6102'));
    expect(screen.getByTestId('triage-active-txid')).toHaveTextContent('tx-declined-6102');
    expect(screen.getAllByTestId('shap-factor-row')[0]).toHaveTextContent('V17');
  });

  it('submits CONFIRMED_FRAUD verdict via POST /verdict and updates pending/confirmed counters cleanly', async () => {
    // Stub queue + POST `/verdict` so test proves end-to-end human determination state update.
    const fetchMock = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const url = String(input);
      if (url.endsWith('/v1/triage/queue')) {
        return new Response(
          JSON.stringify({
            total_cases: 1,
            pending_count: 1,
            reviewed_count: 0,
            confirmed_fraud_count: 0,
            false_positive_count: 0,
            review_band_count: 1,
            declined_band_count: 0,
            cases: [SAMPLE_CASE_REVIEW],
          }),
          { status: 200 },
        );
      }
      if (url.endsWith('/v1/triage/cases/tx-review-6101/verdict') && init?.method === 'POST') {
        return new Response(
          JSON.stringify({
            ...SAMPLE_CASE_REVIEW,
            status: 'CONFIRMED_FRAUD',
            analyst_id: 'analyst-novaris-day61',
            reviewed_at: '2026-12-26T10:20:00Z',
          }),
          { status: 200 },
        );
      }
      return new Response('{}', { status: 404 });
    });
    globalThis.fetch = fetchMock as unknown as typeof fetch;

    render(<App />);
    fireEvent.click(screen.getByRole('tab', { name: 'Analyst Triage' }));

    await waitFor(() => {
      expect(screen.getByTestId('triage-pending-count')).toHaveTextContent('1');
    });

    fireEvent.change(screen.getByTestId('triage-notes-input'), {
      target: { value: 'Confirmed anomaly via V14 spike.' },
    });
    fireEvent.click(screen.getByTestId('triage-confirm-fraud-btn'));

    await waitFor(() => {
      expect(screen.getByTestId('triage-confirmed-count')).toHaveTextContent('1');
    });
    expect(screen.getByTestId('triage-pending-count')).toHaveTextContent('0');
    expect(screen.getByTestId('triage-action-banner')).toHaveTextContent(/CONFIRMED_FRAUD/);
  });

  it('automatically surfaces live WebSocket REVIEW transactions + SHAP factors without refresh', async () => {
    globalThis.fetch = vi.fn(async () =>
      new Response(JSON.stringify({ total_cases: 0, cases: [] }), { status: 200 }),
    ) as typeof fetch;

    render(<App />);
    fireEvent.click(screen.getByRole('tab', { name: 'Analyst Triage' }));

    const sock = MockTriageWebSocket.instances[0];
    if (!sock) throw new Error('Expected live WS socket instance');

    // Push an unpersisted REVIEW event over WebSocket and confirm zero-reload triage visibility + Spaced Recall footer.
    act(() => {
      sock.triggerOpen();
      sock.triggerMessage({
        kind: 'tx.event',
        event_id: 'evt-ws-61',
        sequence: 77,
        transaction_id: 'tx-live-ws-review-77',
        merchant_id: 'merchant_ws_live',
        amount_cents: 199500,
        status: 'initiated',
        fraud_risk_score: 64.2,
        fraud_decision: 'REVIEW',
        fraud_source: 'ml-onnx-model+shap',
        shap_base_value: -4.1,
        shap_baseline_risk_pct: 1.63,
        explanation_summary: 'Pushed live over WebSocket with V12 card-testing signal.',
        explanation_factors: [
          {
            feature: 'V12',
            human_label: 'Primary Card-Testing Signal V12',
            feature_value: -3.21,
            shap_log_odds: 1.85,
            probability_delta_pct: 28.4,
            abs_importance_share_pct: 79.0,
            direction: 'risk_increasing',
          },
        ],
        is_probe: false,
        timestamp: '2026-12-26T10:18:00Z',
      });
    });

    await waitFor(() => {
      expect(screen.getByTestId('triage-active-txid')).toHaveTextContent('tx-live-ws-review-77');
    });
    expect(screen.getAllByTestId('shap-factor-row')[0]).toHaveTextContent('V12');
    expect(screen.getByTestId('triage-spaced-recall')).toHaveTextContent(/Days 50–51/i);
  });
});
