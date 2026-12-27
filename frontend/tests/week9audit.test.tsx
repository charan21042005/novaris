// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 5: WEEK 9 FRONTEND CORE REVIEW VERIFICATION SUITE (Phase 5, Day 62)
// FILE: frontend/tests/week9audit.test.tsx
// PURPOSE: Automated Verification of Day 62 Curriculum Prompts:
//          1. `From memory`: What re-renders in React when a WebSocket arrives
//          2. `Explain`: End-to-end Kafka-enriched -> WS -> Analyst SHAP -> Verdict
//          3. `Do`: Zero-refresh multi-tab live update preserving persistent WS socket
// ==============================================================================

import '@testing-library/jest-dom/vitest';
import { act, fireEvent, render, screen, waitFor } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { App } from '@/App';

// Hermetic WebSocket harness capturing live instances so Day 62 tests can inspect:
// 1. Exact socket connection count (`=== 1`, proving zero disconnects across tab switches)
// 2. Programmatic server -> browser event pushes (`triggerMessage`) inside React `act(...)`
class MockWeek9WebSocket {
  static readonly CONNECTING = 0;
  static readonly OPEN = 1;
  static readonly CLOSING = 2;
  static readonly CLOSED = 3;
  // Records every `new WebSocket(...)` invocation made by mounted React components:
  static instances: MockWeek9WebSocket[] = [];

  readonly CONNECTING = 0;
  readonly OPEN = 1;
  readonly CLOSING = 2;
  readonly CLOSED = 3;

  readonly url: string;
  readyState: number = MockWeek9WebSocket.CONNECTING;
  onopen: ((ev: Event) => void) | null = null;
  onmessage: ((ev: MessageEvent<string>) => void) | null = null;
  onerror: ((ev: Event) => void) | null = null;
  onclose: ((ev: CloseEvent) => void) | null = null;

  constructor(url: string) {
    this.url = url;
    MockWeek9WebSocket.instances.push(this);
  }

  // No-op outbound frame sender for hermetic JSDOM verification:
  send(_data: string): void {}

  // Simulates clean WebSocket teardown when root `<App />` unmounts:
  close(): void {
    this.readyState = MockWeek9WebSocket.CLOSED;
  }

  // Simulates TCP + RFC 6455 HTTP 101 completion so header badge transitions STANDBY -> WS LIVE:
  triggerOpen(): void {
    this.readyState = MockWeek9WebSocket.OPEN;
    this.onopen?.(new Event('open'));
  }

  // Delivers a JSON telemetry or triage push straight into `useNovarisWebSocket`:
  triggerMessage(payload: Record<string, unknown>): void {
    this.onmessage?.({ data: JSON.stringify(payload) } as MessageEvent<string>);
  }
}

describe('NOVARIS Day 62 — Week 9 Review: React Re-Render Scope, Kafka->SHAP Flow & Zero-Refresh Proof', () => {
  const OriginalWebSocket = globalThis.WebSocket;
  const OriginalFetch = globalThis.fetch;

  // Reset instance tracker & install hermetic WebSocket before every spec:
  beforeEach(() => {
    MockWeek9WebSocket.instances = [];
    globalThis.WebSocket = MockWeek9WebSocket as unknown as typeof WebSocket;
  });

  // Always restore global browser APIs cleanly so neighboring Vitest files remain isolated:
  afterEach(() => {
    globalThis.WebSocket = OriginalWebSocket;
    globalThis.fetch = OriginalFetch;
    vi.restoreAllMocks();
  });

  it('From memory: WebSocket arrival updates ONLY subscribed header pill & active pane while static shell DOM stays identical', async () => {
    // Serve empty initial triage queue cleanly (Zero-Mock default state on startup):
    globalThis.fetch = vi.fn(async () =>
      new Response(JSON.stringify({ total_cases: 0, cases: [] }), { status: 200 }),
    ) as typeof fetch;

    render(<App />);

    // Snapshot DOM element identity BEFORE live WebSocket frame arrives.
    // Proving `.toBe(headerBefore)` ensures React Fiber patched ONLY changed text rather
    // than destroying and rebuilding static shell HTML elements:
    const headerBefore = screen.getByTestId('novaris-shell-header');
    const footerBefore = screen.getByTestId('novaris-shell-footer');

    // Because `useNovarisWebSocket` lives cleanly inside root `App.tsx`, instance #0 opens immediately:
    const sock = MockWeek9WebSocket.instances[0];
    if (!sock) throw new Error('Expected persistent root WebSocket instance in App.tsx');

    // Open socket and navigate to Day 59/60 Live WS Stream pane inside one React render flow:
    fireEvent.click(screen.getByRole('tab', { name: 'Live WS Stream' }));
    act(() => {
      sock.triggerOpen();
      sock.triggerMessage({
        kind: 'tx.event',
        event_id: 'w9-evt-1',
        event_type: 'novaris.tx.settled',
        sequence: 101,
        transaction_id: 'tx-w9-live-101',
        merchant_id: 'merchant_week9',
        amount_cents: 45900,
        currency: 'USD',
        status: 'settled',
        fraud_risk_score: 12.4,
        fraud_decision: 'CLEARED',
        inference_ms: 1.85,
        gateway_ms: 2.6,
        is_probe: false,
        message: 'Settled clean via Week 9 live WebSocket pipe',
        timestamp: '2026-12-26T12:10:00Z',
      });
    });

    // Header pill counter increments cleanly without full page refresh (`headerBefore` & `footerBefore` unchanged):
    await waitFor(() => {
      expect(screen.getByTestId('header-ws-status-pill')).toHaveTextContent('WS LIVE • 1');
    });
    expect(screen.getByText('tx-w9-live-101')).toBeInTheDocument();
    expect(screen.getByTestId('novaris-shell-header')).toBe(headerBefore);
    expect(screen.getByTestId('novaris-shell-footer')).toBe(footerBefore);
  });

  it('Explain & Do: Enriched REVIEW frame flows seamlessly into Analyst SHAP Triage & updates FALSE_POSITIVE live without page reload', async () => {
    // Wire fetch mock handling initial empty triage queue AND Day 61 `POST /verdict` submission:
    const fetchMock = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const url = String(input);
      if (url.endsWith('/v1/triage/queue')) {
        return new Response(JSON.stringify({ total_cases: 0, cases: [] }), { status: 200 });
      }
      if (url.endsWith('/v1/triage/cases/tx-w9-flagged-777/verdict') && init?.method === 'POST') {
        return new Response(
          JSON.stringify({
            transaction_id: 'tx-w9-flagged-777',
            merchant_id: 'merchant_fx_week9',
            payer_id: 'payer-w9',
            payee_id: 'payee-w9',
            amount_cents: 325000,
            currency: 'USD',
            risk_score: 58.2,
            decision: 'REVIEW',
            fraud_source: 'ml-onnx-model+shap',
            breaker_state: 'CLOSED',
            inference_ms: 2.25,
            gateway_ms: 3.1,
            feast_hydrated: true,
            shap_base_value: -4.1,
            shap_baseline_risk_pct: 1.63,
            explanation_summary: 'Kafka enriched REVIEW packet rendered live.',
            status: 'FALSE_POSITIVE',
            analyst_id: 'analyst-novaris-day61',
            reviewed_at: '2026-12-26T12:12:00Z',
            explanation_factors: [
              {
                feature: 'amount_to_day44_median_ratio',
                human_label: 'Spend Multiplier vs Cardholder $22 Median',
                feature_value: 147.7,
                shap_log_odds: 1.98,
                probability_delta_pct: 28.4,
                abs_importance_share_pct: 74.0,
                direction: 'risk_increasing',
              },
            ],
          }),
          { status: 200 },
        );
      }
      return new Response('{}', { status: 404 });
    });
    globalThis.fetch = fetchMock as unknown as typeof fetch;

    render(<App />);
    const sock = MockWeek9WebSocket.instances[0];
    if (!sock) throw new Error('Expected active root WebSocket instance');

    act(() => {
      sock.triggerOpen();
    });

    // Switch seamlessly between Telemetry -> Analyst Triage -> Virtual DOM Probe without dropping WebSocket:
    fireEvent.click(screen.getByRole('tab', { name: 'Live WS Stream' }));
    fireEvent.click(screen.getByRole('tab', { name: 'Analyst Triage' }));
    expect(MockWeek9WebSocket.instances).toHaveLength(1);

    // Push enriched REVIEW frame straight from Kafka->Gateway->WS into Analyst Triage screen:
    act(() => {
      sock.triggerMessage({
        kind: 'tx.event',
        event_id: 'w9-evt-rev',
        sequence: 202,
        transaction_id: 'tx-w9-flagged-777',
        merchant_id: 'merchant_fx_week9',
        amount_cents: 325000,
        status: 'initiated',
        fraud_risk_score: 58.2,
        fraud_decision: 'REVIEW',
        fraud_source: 'ml-onnx-model+shap',
        shap_base_value: -4.1,
        shap_baseline_risk_pct: 1.63,
        explanation_summary: 'Kafka enriched REVIEW packet rendered live.',
        explanation_factors: [
          {
            feature: 'amount_to_day44_median_ratio',
            human_label: 'Spend Multiplier vs Cardholder $22 Median',
            feature_value: 147.7,
            shap_log_odds: 1.98,
            probability_delta_pct: 28.4,
            abs_importance_share_pct: 74.0,
            direction: 'risk_increasing',
          },
        ],
        is_probe: false,
        timestamp: '2026-12-26T12:11:00Z',
      });
    });

    // Verify flagged transaction automatically surfaced as the active inspection card:
    await waitFor(() => {
      expect(screen.getByTestId('triage-active-txid')).toHaveTextContent('tx-w9-flagged-777');
    });
    // Assert modular Apache ECharts SHAP horizontal bar canvas rendered without errors:
    expect(screen.getByTestId('echart-shap-drivers')).toHaveAttribute(
      'data-chart-engine',
      'apache-echarts',
    );
    // Top breakdown row must preserve exact highest |ShapLogOdds| driver cleanly:
    expect(screen.getAllByTestId('shap-factor-row')[0]).toHaveTextContent(
      'amount_to_day44_median_ratio',
    );

    // Submit Mark False Positive and verify pending -> false positive transition without refresh:
    fireEvent.click(screen.getByTestId('triage-false-positive-btn'));
    await waitFor(() => {
      expect(screen.getByTestId('triage-fp-count')).toHaveTextContent('1');
    });
    // Confirm Pending count decremented cleanly and root WS connection NEVER disconnected:
    expect(screen.getByTestId('triage-pending-count')).toHaveTextContent('0');
    expect(MockWeek9WebSocket.instances).toHaveLength(1);
  });
});
