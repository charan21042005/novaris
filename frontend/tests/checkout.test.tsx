// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 5: DAY 63 CHECKOUT SIMULATOR REACT COMPONENT & FLOW TESTS
// FILE: frontend/tests/checkout.test.tsx
// PURPOSE: Automated Verification of React Event Handlers (`onClick`, `onChange`,
//          `onSubmit`), Integer Cent Precision, Idempotency Replay, & Zero-Refresh
//          Flow From Merchant Storefront -> Ops Charts -> Analyst SHAP Triage
// ==============================================================================

import '@testing-library/jest-dom/vitest';
import { act, fireEvent, render, screen, waitFor } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { App } from '@/App';
import {
  formatCentsUsd,
  generateCheckoutIdempotencyKey,
  parseUsdInputToCents,
} from '@/lib/checkoutSimulator';

class MockCheckoutWebSocket {
  static readonly CONNECTING = 0;
  static readonly OPEN = 1;
  static readonly CLOSING = 2;
  static readonly CLOSED = 3;
  static instances: MockCheckoutWebSocket[] = [];

  readonly CONNECTING = 0;
  readonly OPEN = 1;
  readonly CLOSING = 2;
  readonly CLOSED = 3;

  readonly url: string;
  readyState: number = MockCheckoutWebSocket.CONNECTING;
  onopen: ((ev: Event) => void) | null = null;
  onmessage: ((ev: MessageEvent<string>) => void) | null = null;
  onerror: ((ev: Event) => void) | null = null;
  onclose: ((ev: CloseEvent) => void) | null = null;

  constructor(url: string) {
    this.url = url;
    MockCheckoutWebSocket.instances.push(this);
  }

  send(_data: string): void {}

  close(): void {
    this.readyState = MockCheckoutWebSocket.CLOSED;
  }

  triggerOpen(): void {
    this.readyState = MockCheckoutWebSocket.OPEN;
    this.onopen?.(new Event('open'));
  }

  triggerMessage(payload: Record<string, unknown>): void {
    this.onmessage?.({ data: JSON.stringify(payload) } as MessageEvent<string>);
  }
}

const SERVER_PRESETS_PAYLOAD = {
  presets: [
    {
      id: 'coffee-cleared',
      label: 'Express Retail ($48.50)',
      merchant_id: 'merchant_novaris_cafe',
      item_title: 'Espresso Machine Calibration Kit',
      amount_cents: 4850,
      currency: 'USD',
      device_trust: 'trusted',
      expected_band: 'CLEARED',
      educational_note: 'Express retail clean flow.',
    },
    {
      id: 'workstation-review',
      label: 'Pro Workstation ($6,250.00)',
      merchant_id: 'merchant_novaris_hardware',
      item_title: 'NOVARIS Studio GPU Workstation',
      amount_cents: 625000,
      currency: 'USD',
      device_trust: 'new_device',
      expected_band: 'REVIEW',
      educational_note: 'Workstation calibrated REVIEW.',
    },
    {
      id: 'whale-declined',
      label: 'High-Risk Wire ($28,500.00)',
      merchant_id: 'merchant_luxury_vault',
      item_title: 'High-Value Bearer Precious Bullion Order',
      amount_cents: 2850000,
      currency: 'USD',
      device_trust: 'untrusted',
      expected_band: 'DECLINED',
      educational_note: 'Pre-settlement block.',
    },
  ],
};

describe('NOVARIS Day 63 — Merchant Checkout Simulator & End-to-End Visual UX', () => {
  const OriginalWebSocket = globalThis.WebSocket;
  const OriginalFetch = globalThis.fetch;

  beforeEach(() => {
    MockCheckoutWebSocket.instances = [];
    globalThis.WebSocket = MockCheckoutWebSocket as unknown as typeof WebSocket;
  });

  afterEach(() => {
    globalThis.WebSocket = OriginalWebSocket;
    globalThis.fetch = OriginalFetch;
    vi.restoreAllMocks();
  });

  // Spec 1: Verify decimal string -> int64 subunit parser rejects bad inputs cleanly & stops float drift
  it('converts USD strings into integer cents cleanly without IEEE-754 float drift', () => {
    expect(parseUsdInputToCents('48.50')).toBe(4850);
    expect(parseUsdInputToCents('$6,250.00')).toBe(625000);
    expect(parseUsdInputToCents('0.30')).toBe(30);
    expect(parseUsdInputToCents('-15.00')).toBeNull();
    expect(parseUsdInputToCents('12.345')).toBeNull();
    expect(formatCentsUsd(625000)).toBe('$6,250.00');
    expect(generateCheckoutIdempotencyKey().startsWith('chk-')).toBe(true);
  });

  // Spec 2: Verify React `onClick` preset population + client pre-flight validation prevents bad fetch()
  it('handles React scenario preset clicks and rejects invalid currency input before network dispatch', async () => {
    const fetchSpy = vi.fn(async (input: RequestInfo | URL) => {
      if (String(input).endsWith('/v1/checkout/presets')) {
        return new Response(JSON.stringify(SERVER_PRESETS_PAYLOAD), { status: 200 });
      }
      return new Response('{}', { status: 404 });
    });
    globalThis.fetch = fetchSpy as unknown as typeof fetch;

    render(<App />);
    fireEvent.click(screen.getByRole('tab', { name: 'Checkout Simulator' }));

    await waitFor(() => {
      expect(screen.getByTestId('checkout-preset-whale-declined')).toBeInTheDocument();
    });

    // Clicking high-risk preset populates amount ($28,500.00) & untrusted hardware cleanly:
    fireEvent.click(screen.getByTestId('checkout-preset-whale-declined'));
    expect(screen.getByTestId('checkout-amount-input')).toHaveValue('28500.00');
    expect(screen.getByTestId('checkout-merchant-input')).toHaveValue('merchant_luxury_vault');

    // Entering invalid dollar input triggers inline validation without hitting POST /v1/checkout/simulate:
    fireEvent.change(screen.getByTestId('checkout-amount-input'), { target: { value: '0.00' } });
    fireEvent.submit(screen.getByTestId('checkout-submit-form'));

    expect(screen.getByTestId('checkout-error-banner')).toHaveTextContent(/valid USD amount/i);
    expect(
      fetchSpy.mock.calls.some(([req]) => String(req).includes('/v1/checkout/simulate')),
    ).toBe(false);
  });

  // Spec 3: Prove zero-refresh Checkout -> Gateway receipt -> async WS push -> Triage navigation (`1` WS socket!)
  it('submits REVIEW workstation checkout, renders 5-layer receipt + WS confirmation, and jumps cleanly to SHAP Triage', async () => {
    const fetchMock = vi.fn(async (input: RequestInfo | URL) => {
      const url = String(input);
      if (url.endsWith('/v1/checkout/presets')) {
        return new Response(JSON.stringify(SERVER_PRESETS_PAYLOAD), { status: 200 });
      }
      if (url.endsWith('/v1/checkout/simulate')) {
        return new Response(
          JSON.stringify({
            ok: true,
            http_status: 200,
            item_title: 'NOVARIS Studio GPU Workstation',
            merchant_id: 'merchant_novaris_hardware',
            amount_cents: 625000,
            currency: 'USD',
            device_trust: 'new_device',
            processing_mode: 'event-driven',
            idempotency_key: 'chk-review-demo-63',
            idempotent_replayed: false,
            hmac_signature_mask: 'a1b2c3d4e5f6...9900',
            jwt_issuer: 'novaris-gateway',
            fraud_decision: 'REVIEW',
            breaker_state: 'CLOSED',
            gateway_ms: 2.15,
            pipeline_stages: [
              { layer: '1. JWT Bearer Auth (HS256)', status: 'PASSED', summary: 'Verified merchant_admin.' },
              { layer: '2. Token-Bucket Rate Limiter', status: 'PASSED', summary: 'Quota OK.' },
              { layer: '3. HMAC-SHA256 + Anti-Replay', status: 'PASSED', summary: 'Signed.' },
              { layer: '4. SHA-256 Idempotency Guard', status: 'PASSED', summary: 'Fresh key.' },
              { layer: '5. Fraud AI + Settlement Core', status: 'FLAGGED', summary: 'Decision=REVIEW' },
            ],
            payment: {
              transaction_id: 'tx-d63-review-001',
              fraud_risk_score: 58.4,
              fraud_decision: 'REVIEW',
              fraud_source: 'ml-onnx-model+shap',
              breaker_state: 'CLOSED',
              message: 'Accepted into Kafka & queued for Analyst SHAP Triage.',
            },
          }),
          { status: 200 },
        );
      }
      if (url.includes('/v1/triage/queue') || url.includes('/v1/ops/metrics')) {
        return new Response(JSON.stringify({ total_cases: 0, cases: [], total_events: 1 }), { status: 200 });
      }
      return new Response('{}', { status: 404 });
    });
    globalThis.fetch = fetchMock as unknown as typeof fetch;

    render(<App />);
    const sock = MockCheckoutWebSocket.instances[0];
    act(() => sock?.triggerOpen());

    fireEvent.click(screen.getByRole('tab', { name: 'Checkout Simulator' }));
    await waitFor(() => {
      expect(screen.getByTestId('checkout-preset-workstation-review')).toBeInTheDocument();
    });
    fireEvent.click(screen.getByTestId('checkout-preset-workstation-review'));
    fireEvent.click(screen.getByTestId('checkout-mode-event-driven'));
    fireEvent.click(screen.getByTestId('checkout-pay-btn'));

    await waitFor(() => {
      expect(screen.getByTestId('checkout-active-receipt')).toBeInTheDocument();
    });
    expect(screen.getByTestId('receipt-decision-badge')).toHaveTextContent('REVIEW');
    expect(screen.getByTestId('receipt-tx-id')).toHaveTextContent('tx-d63-review-001');

    // Simulate matching WebSocket broadcast arriving asynchronously with zero refresh:
    act(() => {
      sock?.triggerMessage({
        kind: 'tx.event',
        event_id: 'evt-d63-1',
        sequence: 1,
        transaction_id: 'tx-d63-review-001',
        merchant_id: 'merchant_novaris_hardware',
        amount_cents: 625000,
        status: 'initiated',
        fraud_risk_score: 58.4,
        fraud_decision: 'REVIEW',
        explanation_factors: [
          {
            feature: 'amount_to_day44_median_ratio',
            human_label: 'Spend Multiplier vs Median',
            feature_value: 284.0,
            shap_log_odds: 1.95,
            probability_delta_pct: 29.0,
            abs_importance_share_pct: 75.0,
            direction: 'risk_increasing',
          },
        ],
        is_probe: false,
        timestamp: '2026-12-27T11:00:00Z',
      });
    });

    expect(screen.getByTestId('receipt-ws-confirmed-badge')).toBeInTheDocument();

    // Click Inspect SHAP Triage directly from Checkout Receipt -> switches smoothly with zero refresh:
    fireEvent.click(screen.getByTestId('checkout-jump-triage-btn'));
    await waitFor(() => {
      expect(screen.getByTestId('analyst-triage-pane')).toBeInTheDocument();
    });
    expect(MockCheckoutWebSocket.instances).toHaveLength(1);
  });

  // Spec 4: Prove same-key double-click retry reveals `Idempotent-Replayed: true` badge visually
  it('displays Idempotent-Replayed badge clearly when operator retries an identical payment key', async () => {
    let callCount = 0;
    globalThis.fetch = vi.fn(async (input: RequestInfo | URL) => {
      const url = String(input);
      if (url.endsWith('/v1/checkout/presets')) {
        return new Response(JSON.stringify(SERVER_PRESETS_PAYLOAD), { status: 200 });
      }
      if (!url.endsWith('/v1/checkout/simulate')) {
        return new Response(JSON.stringify({ total_events: 0, cases: [] }), { status: 200 });
      }
      callCount++;
      return new Response(
        JSON.stringify({
          ok: true,
          http_status: 200,
          item_title: 'Espresso Kit',
          merchant_id: 'merchant_novaris_cafe',
          amount_cents: 4850,
          currency: 'USD',
          device_trust: 'trusted',
          processing_mode: 'direct-call',
          idempotency_key: 'chk-same-key-99',
          idempotent_replayed: callCount > 1,
          hmac_signature_mask: 'abcd...1234',
          fraud_decision: 'CLEARED',
          breaker_state: 'CLOSED',
          gateway_ms: 1.2,
          pipeline_stages: [
            { layer: '4. SHA-256 Idempotency Guard', status: callCount > 1 ? 'REPLAYED' : 'PASSED', summary: 'Checked' },
          ],
          payment: { transaction_id: 'tx-stable-idemp-99', fraud_decision: 'CLEARED', fraud_risk_score: 12.0 },
        }),
        { status: 200 },
      );
    }) as unknown as typeof fetch;

    render(<App />);
    fireEvent.click(screen.getByRole('tab', { name: 'Checkout Simulator' }));
    fireEvent.change(screen.getByTestId('checkout-idemp-input'), { target: { value: 'chk-same-key-99' } });

    // Dispatch #1 (Fresh) -> Dispatch #2 (Replayed without clicking Rotate Key):
    fireEvent.click(screen.getByTestId('checkout-pay-btn'));
    await waitFor(() => expect(screen.getByTestId('checkout-active-receipt')).toBeInTheDocument());
    expect(screen.queryByTestId('receipt-replayed-badge')).not.toBeInTheDocument();

    fireEvent.click(screen.getByTestId('checkout-pay-btn'));
    await waitFor(() => expect(screen.getByTestId('receipt-replayed-badge')).toBeInTheDocument());
    expect(screen.getByTestId('checkout-session-history')).toBeInTheDocument();
  });

  // Spec 5: Prove CLEARED checks hide noisy Triage CTA cleanly while jumping directly into Ops ECharts
  it('allows jumping directly from settled CLEARED receipt straight to Live Ops ECharts telemetry', async () => {
    globalThis.fetch = vi.fn(async (input: RequestInfo | URL) => {
      if (String(input).endsWith('/v1/checkout/presets')) {
        return new Response(JSON.stringify(SERVER_PRESETS_PAYLOAD), { status: 200 });
      }
      if (String(input).endsWith('/v1/checkout/simulate')) {
        return new Response(
          JSON.stringify({
            ok: true,
            http_status: 200,
            amount_cents: 4850,
            fraud_decision: 'CLEARED',
            gateway_ms: 1.1,
            pipeline_stages: [],
            payment: { transaction_id: 'tx-jump-ops-1', fraud_decision: 'CLEARED', fraud_risk_score: 9.2 },
          }),
          { status: 200 },
        );
      }
      return new Response(JSON.stringify({ total_events: 1 }), { status: 200 });
    }) as unknown as typeof fetch;

    render(<App />);
    fireEvent.click(screen.getByRole('tab', { name: 'Checkout Simulator' }));
    fireEvent.click(screen.getByTestId('checkout-pay-btn'));

    await waitFor(() => expect(screen.getByTestId('checkout-jump-telemetry-btn')).toBeInTheDocument());
    // CLEARED payments hide SHAP Triage shortcut (no triage clutter!), exposing Ops Telemetry jump:
    expect(screen.queryByTestId('checkout-jump-triage-btn')).not.toBeInTheDocument();
    fireEvent.click(screen.getByTestId('checkout-jump-telemetry-btn'));
    expect(screen.getByTestId('live-ops-feed-pane')).toBeInTheDocument();
  });
});
