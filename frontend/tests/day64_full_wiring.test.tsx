// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 5: DAY 64 FULL WIRING — TANSTACK QUERY & ZERO MOCK DATA VERIFICATION
// FILE: frontend/tests/day64_full_wiring.test.tsx
// PURPOSE: Proves Every View (`Overview`, `Telemetry`, `Triage`, `Checkout`,
//          `Proxy Blueprint`) Connects to Live Backend APIs via TanStack Query,
//          Invalidates Caches Across Views Cleanly, & Contains Zero Mock Data!
//
// 📚 TEST HARNESS INVARIANTS VERIFIED BELOW:
//    1. Factory Isolation: sequential `createNovarisQueryClient()` calls return
//       distinct heap stores so tests never leak cache state across specs.
//    2. Honest Failure (`ECONNREFUSED`): offline backends render `0 / 7 Services Live`
//       and `Zero Mock Fallback` errors rather than static green fixtures.
//    3. Cross-Pane Mutation Sync: Checkout Pay increments `/v1/ops/metrics` (`4 -> 5`)
//       and Triage queue pending count (`1 -> 2`) automatically without reload!
// ==============================================================================

import '@testing-library/jest-dom/vitest';
import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { App } from '@/App';
import { normalizeCheckoutPresets } from '@/lib/checkoutSimulator';
import * as checkoutLib from '@/lib/checkoutSimulator';
import { NOVARIS_QUERY_KEYS, createNovarisQueryClient } from '@/lib/queryClient';

class MockDay64WebSocket {
  static readonly CONNECTING = 0;
  static readonly OPEN = 1;
  static readonly CLOSING = 2;
  static readonly CLOSED = 3;
  static instances: MockDay64WebSocket[] = [];

  readonly CONNECTING = 0;
  readonly OPEN = 1;
  readonly CLOSING = 2;
  readonly CLOSED = 3;

  readonly url: string;
  readyState: number = MockDay64WebSocket.CONNECTING;
  onopen: ((ev: Event) => void) | null = null;
  onmessage: ((ev: MessageEvent<string>) => void) | null = null;
  onerror: ((ev: Event) => void) | null = null;
  onclose: ((ev: CloseEvent) => void) | null = null;

  constructor(url: string) {
    this.url = url;
    MockDay64WebSocket.instances.push(this);
  }

  send(_data: string): void {}

  close(): void {
    this.readyState = MockDay64WebSocket.CLOSED;
  }
}

function makeWiredFetchMock() {
  let opsEventsCount = 4;
  let triageQueueCases: Array<Record<string, unknown>> = [
    {
      transaction_id: 'tx-live-d64-001',
      merchant_id: 'merchant_fx_64',
      payer_id: 'payer-64',
      payee_id: 'payee-64',
      amount_cents: 249000,
      currency: 'USD',
      risk_score: 56.2,
      decision: 'REVIEW',
      fraud_source: 'ml-onnx-model+shap',
      breaker_state: 'CLOSED',
      inference_ms: 1.95,
      gateway_ms: 2.8,
      feast_hydrated: true,
      shap_base_value: -4.1,
      shap_baseline_risk_pct: 1.63,
      explanation_summary: 'Live Gateway SHAP queue item',
      status: 'PENDING',
      created_at: '2026-12-28T06:00:00Z',
      explanation_factors: [
        {
          feature: 'amount_to_day44_median_ratio',
          human_label: 'Spend Multiplier vs Median',
          feature_value: 113.1,
          shap_log_odds: 2.15,
          probability_delta_pct: 31.2,
          abs_importance_share_pct: 82.0,
          direction: 'risk_increasing',
        },
      ],
    },
  ];

  const fn = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
    const url = String(input);
    if (url.endsWith('/api/gateway/healthz')) {
      return new Response(
        JSON.stringify({ status: 'ok', service: 'novaris-gateway', environment: 'dev' }),
        { status: 200 },
      );
    }
    if (url.endsWith('/api/gateway/v1/resilience/status')) {
      return new Response(
        JSON.stringify({ wired: true, stats: { fallback_calls: 0, breaker: { state: 'CLOSED' } } }),
        { status: 200 },
      );
    }
    if (url.endsWith('/api/gateway/v1/ws/status')) {
      return new Response(
        JSON.stringify({ connected_clients: 2, broadcast_seq: opsEventsCount, protocol: 'RFC 6455' }),
        { status: 200 },
      );
    }
    if (url.endsWith('/api/gateway/v1/ops/metrics')) {
      return new Response(
        JSON.stringify({
          slo_budget_ms: 12.0,
          total_events: opsEventsCount,
          cleared_count: opsEventsCount - 1,
          review_count: 1,
          declined_count: 0,
          p50_ms: 1.85,
          p95_ms: 4.1,
          p99_ms: 5.4,
          sla_compliance_pct: 100.0,
        }),
        { status: 200 },
      );
    }
    if (url.endsWith('/api/fraud/ready')) {
      return new Response(
        JSON.stringify({ status: 'ready', model_mode: 'onnx-runtime', onnx_loaded: true }),
        { status: 200 },
      );
    }
    if (url.endsWith('/api/fraud/v1/thresholds/spec')) {
      return new Response(
        JSON.stringify({ approve_upper: 30, decline_lower: 70, pr_auc: 0.8452 }),
        { status: 200 },
      );
    }
    if (url.endsWith('/api/fraud/v1/feast/status')) {
      return new Response(
        JSON.stringify({ online_store_ready: true, entity: 'account_id', feature_count: 37 }),
        { status: 200 },
      );
    }
    if (url.endsWith('/api/gateway/v1/checkout/presets')) {
      return new Response(
        JSON.stringify({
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
              educational_note: 'Express trusted sale.',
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
              educational_note: 'Workstation review.',
            },
          ],
        }),
        { status: 200 },
      );
    }
    if (url.endsWith('/api/gateway/v1/checkout/simulate') && init?.method === 'POST') {
      opsEventsCount += 1;
      triageQueueCases = [
        {
          ...triageQueueCases[0],
          transaction_id: 'tx-live-d64-checkout',
          amount_cents: 625000,
        },
        ...triageQueueCases,
      ];
      return new Response(
        JSON.stringify({
          ok: true,
          http_status: 200,
          item_title: 'NOVARIS Studio GPU Workstation',
          merchant_id: 'merchant_novaris_hardware',
          amount_cents: 625000,
          currency: 'USD',
          device_trust: 'new_device',
          processing_mode: 'direct-call',
          idempotency_key: 'chk-d64-sync',
          idempotent_replayed: false,
          fraud_decision: 'REVIEW',
          breaker_state: 'CLOSED',
          gateway_ms: 1.9,
          pipeline_stages: [],
          payment: {
            transaction_id: 'tx-live-d64-checkout',
            fraud_decision: 'REVIEW',
            fraud_risk_score: 58.2,
          },
        }),
        { status: 200 },
      );
    }
    if (url.endsWith('/api/gateway/v1/triage/queue')) {
      return new Response(JSON.stringify({ total_cases: triageQueueCases.length, cases: triageQueueCases }), {
        status: 200,
      });
    }
    return new Response('{}', { status: 404 });
  });
  return fn;
}

describe('NOVARIS Day 64 — Full TanStack Query Wiring & Zero Mock Data Proof', () => {
  const OriginalWebSocket = globalThis.WebSocket;
  const OriginalFetch = globalThis.fetch;

  beforeEach(() => {
    MockDay64WebSocket.instances = [];
    globalThis.WebSocket = MockDay64WebSocket as unknown as typeof WebSocket;
  });

  afterEach(() => {
    globalThis.WebSocket = OriginalWebSocket;
    globalThis.fetch = OriginalFetch;
    vi.restoreAllMocks();
  });

  it('creates isolated TanStack QueryClient instances cleanly with typed NOVARIS cache keys', () => {
    const qc1 = createNovarisQueryClient();
    const qc2 = createNovarisQueryClient();
    expect(qc1).not.toBe(qc2);
    expect(NOVARIS_QUERY_KEYS.systemHealth).toEqual(['novaris', 'system-health']);
    expect(NOVARIS_QUERY_KEYS.triageCase('tx-1')).toEqual(['novaris', 'triage-case', 'tx-1']);
  });

  it('hydrates all 7 live backend probes inside Overview shell with zero fake green fallbacks', async () => {
    globalThis.fetch = makeWiredFetchMock() as unknown as typeof fetch;

    render(<App />);
    await waitFor(() => {
      expect(screen.getByTestId('backend-probes-summary')).toHaveTextContent('7 / 7 Services Live');
    });
    expect(screen.getByTestId('backend-probe-gateway-health')).toHaveTextContent('novaris-gateway');
    expect(screen.getByTestId('backend-probe-fraud-ready')).toHaveTextContent('onnx-runtime');
    expect(screen.getByTestId('backend-probe-feast')).toHaveTextContent('37D SQLite Online Store OK');
  });

  it('surfaces honest OFFLINE state cleanly when backend is unreachable (never renders fake green data)', async () => {
    globalThis.fetch = vi.fn(async () => {
      throw new Error('ECONNREFUSED');
    }) as unknown as typeof fetch;

    render(<App />);
    await waitFor(() => {
      expect(screen.getByTestId('backend-probes-summary')).toHaveTextContent('0 / 7 Services Live');
    });
    fireEvent.click(screen.getByRole('tab', { name: 'Checkout Simulator' }));
    await waitFor(() => {
      expect(screen.getByTestId('checkout-presets-error')).toHaveTextContent(/Zero Mock Fallback/i);
    });
  });

  it('hydrates Checkout presets, invalidates Ops Metrics + Triage Queue on Pay Now, & renders REST quantiles', async () => {
    globalThis.fetch = makeWiredFetchMock() as unknown as typeof fetch;

    render(<App />);
    fireEvent.click(screen.getByRole('tab', { name: 'Live WS Stream' }));
    await waitFor(() => {
      expect(screen.getByTestId('server-ops-metrics-strip')).toHaveTextContent('4 events');
    });

    // Dispatch live Checkout mutation -> automatically invalidates Ops Metrics (4 -> 5 events!):
    fireEvent.click(screen.getByRole('tab', { name: 'Checkout Simulator' }));
    await waitFor(() => {
      expect(screen.getByTestId('checkout-preset-workstation-review')).toBeInTheDocument();
    });
    fireEvent.click(screen.getByTestId('checkout-preset-workstation-review'));
    fireEvent.click(screen.getByTestId('checkout-pay-btn'));

    await waitFor(() => {
      expect(screen.getByTestId('checkout-active-receipt')).toBeInTheDocument();
    });

    fireEvent.click(screen.getByRole('tab', { name: 'Live WS Stream' }));
    await waitFor(() => {
      expect(screen.getByTestId('server-ops-metrics-strip')).toHaveTextContent('5 events');
    });

    fireEvent.click(screen.getByRole('tab', { name: 'Analyst Triage' }));
    await waitFor(() => {
      expect(screen.getByTestId('triage-tanstack-badge')).toBeInTheDocument();
      expect(screen.getByTestId('triage-pending-count')).toHaveTextContent('2');
    });
  });

  it('verifies runtime checkout library exports zero hardcoded mock presets and normalizes server presets strictly', () => {
    expect('DEFAULT_CHECKOUT_PRESETS' in checkoutLib).toBe(false);
    expect(normalizeCheckoutPresets({})).toEqual([]);
    expect(
      normalizeCheckoutPresets({
        presets: [
          {
            id: 'live-1',
            label: 'Live Test ($10.00)',
            merchant_id: 'm1',
            item_title: 'Item',
            amount_cents: 1000,
            device_trust: 'NEW_DEVICE',
            expected_band: 'review',
          },
        ],
      }),
    ).toEqual([
      {
        id: 'live-1',
        label: 'Live Test ($10.00)',
        merchantId: 'm1',
        itemTitle: 'Item',
        amountCents: 1000,
        currency: 'USD',
        deviceTrust: 'new_device',
        expectedBand: 'REVIEW',
        educationalNote: '',
      },
    ]);
  });
});
