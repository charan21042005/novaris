// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 5: LIVE OPS THROUGHPUT & SUB-12MS LATENCY ECHARTS (Phase 5, Day 60)
// FILE: frontend/tests/echarts.test.tsx
// PURPOSE: Mathematical Quantile Proofs, EWMA & Live Chart DOM Reactivity Specs
// ==============================================================================
//
// 📚 WHY TEST BOTH PURE QUANTILE MATH (`opsMetrics.ts`) AND LIVE UI UPDATES?
//    1. Mathematical Precision: Verifies nearest-rank `P50`, `P95`, `P99`, SLA
//       compliance `% <= 12.0 ms`, and chronological EWMA match Go backend `metrics.go`!
//    2. Zero-Refresh Chart Reactivity: Confirms pushing WebSocket frames updates
//       all 4 Apache ECharts containers (`echart-throughput`,
//       `echart-latency-percentiles`, `echart-latency-histogram`,
//       `echart-verdict-donut`) and live KPI tiles (`ops-kpi-tps`, `ops-kpi-p99`,
//       `ops-kpi-sla`, `ops-kpi-ewma`) immediately with zero reload!
// ==============================================================================

import '@testing-library/jest-dom/vitest';
import { act, fireEvent, render, screen } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import { App } from '@/App';
import {
  SLA_LATENCY_BUDGET_MS,
  buildOpsDashboardMetrics,
  computeChronologicalEwma,
  computeNearestRankPercentile,
} from '@/lib/opsMetrics';
import type { LiveTelemetryEvent } from '@/types/telemetry';

class MockEChartsWebSocket {
  static readonly CONNECTING = 0;
  static readonly OPEN = 1;
  static readonly CLOSING = 2;
  static readonly CLOSED = 3;
  static instances: MockEChartsWebSocket[] = [];

  readonly CONNECTING = 0;
  readonly OPEN = 1;
  readonly CLOSING = 2;
  readonly CLOSED = 3;

  readonly url: string;
  readonly sentPayloads: string[] = [];
  readyState: number = MockEChartsWebSocket.CONNECTING;
  onopen: ((ev: Event) => void) | null = null;
  onmessage: ((ev: MessageEvent<string>) => void) | null = null;
  onerror: ((ev: Event) => void) | null = null;
  onclose: ((ev: CloseEvent) => void) | null = null;

  constructor(url: string) {
    this.url = url;
    MockEChartsWebSocket.instances.push(this);
  }

  send(data: string): void {
    this.sentPayloads.push(data);
  }

  close(): void {
    this.readyState = MockEChartsWebSocket.CLOSED;
  }

  triggerOpen(): void {
    this.readyState = MockEChartsWebSocket.OPEN;
    this.onopen?.(new Event('open'));
  }

  triggerMessage(payload: Record<string, unknown>): void {
    this.onmessage?.({ data: JSON.stringify(payload) } as MessageEvent<string>);
  }
}

function makeSampleEvent(
  seq: number,
  latencyMs: number,
  decision: 'CLEARED' | 'REVIEW' | 'DECLINED',
  amountCents: number,
  isoTimestamp: string,
): LiveTelemetryEvent {
  return {
    kind: 'tx.event',
    eventId: `evt-${seq}`,
    eventType: 'novaris.tx.settled',
    sequence: seq,
    transactionId: `tx-${seq}`,
    merchantId: 'merchant_ops',
    payerId: 'payer-1',
    payeeId: 'payee-2',
    amountCents,
    currency: 'USD',
    status: decision === 'DECLINED' ? 'declined' : 'settled',
    fraudRiskScore: decision === 'DECLINED' ? 92.1 : decision === 'REVIEW' ? 54.0 : 8.5,
    fraudDecision: decision,
    fraudSource: 'ml-onnx-model',
    breakerState: 'CLOSED',
    inferenceMs: latencyMs,
    isProbe: false,
    message: 'test event',
    timestamp: isoTimestamp,
  };
}

const originalWs = globalThis.WebSocket;

describe('NOVARIS Day 60 — Apache ECharts Quantile Math & Live WebSocket Dashboard', () => {
  beforeEach(() => {
    MockEChartsWebSocket.instances = [];
    Object.defineProperty(globalThis, 'WebSocket', {
      writable: true,
      configurable: true,
      value: MockEChartsWebSocket,
    });
  });

  afterEach(() => {
    Object.defineProperty(globalThis, 'WebSocket', {
      writable: true,
      configurable: true,
      value: originalWs,
    });
  });

  it('computes exact nearest-rank P50/P95/P99 percentiles and EWMA matching Go backend', () => {
    const sorted = Array.from({ length: 100 }, (_, i) => (i + 1) * 0.1); // 0.1 .. 10.0 ms
    expect(computeNearestRankPercentile(sorted, 0.5)).toBe(5.0);
    expect(computeNearestRankPercentile(sorted, 0.95)).toBe(9.5);
    expect(computeNearestRankPercentile(sorted, 0.99)).toBe(9.9);
    expect(computeNearestRankPercentile([], 0.99)).toBe(0);

    // Chronological EWMA (`alpha=0.25`): [4.0, 8.0] -> 0.25*8 + 0.75*4 = 5.0
    expect(computeChronologicalEwma([4.0, 8.0])).toBe(5.0);
  });

  it('aggregates bounded LIFO stream frames into 30s TPS timeline, SLA %, & 6 histogram bins', () => {
    const baseMs = Date.parse('2026-12-24T14:00:30Z');
    const lifoEvents: LiveTelemetryEvent[] = [
      // Newest first (seq 4, 3, 2, 1)
      makeSampleEvent(4, 14.5, 'DECLINED', 50000, '2026-12-24T14:00:30Z'),
      makeSampleEvent(3, 6.2, 'REVIEW', 25000, '2026-12-24T14:00:30Z'),
      makeSampleEvent(2, 3.1, 'CLEARED', 10000, '2026-12-24T14:00:29Z'),
      makeSampleEvent(1, 1.4, 'CLEARED', 5000, '2026-12-24T14:00:28Z'),
    ];

    const metrics = buildOpsDashboardMetrics(lifoEvents, baseMs, 30);
    expect(metrics.slaBudgetMs).toBe(SLA_LATENCY_BUDGET_MS);
    expect(metrics.sampleCount).toBe(4);
    expect(metrics.currentTps).toBe(2); // seq 3 & 4 landed in :30Z
    expect(metrics.peakTps).toBe(2);
    expect(metrics.slaCompliancePct).toBe(75); // 3 of 4 <= 12.0 ms
    expect(metrics.timeline).toHaveLength(30);
    expect(metrics.decisions).toEqual({
      clearedCount: 2,
      reviewCount: 1,
      declinedCount: 1,
      totalExposureCents: 90000,
    });

    const breachBin = metrics.histogram.find((b) => b.isBreachBin);
    expect(breachBin?.count).toBe(1);
  });

  it('renders all 4 Apache ECharts containers & updates live KPIs on WebSocket burst without refresh', () => {
    // Switch from landing shell tab to Day 59/60 Live WS Stream where OpsChartsDeck mounts:
    render(<App />);
    fireEvent.click(screen.getByRole('tab', { name: 'Live WS Stream' }));

    // Assert every ECharts Canvas host renders cleanly with data-chart-engine="apache-echarts":
    expect(screen.getByTestId('ops-echarts-deck')).toBeInTheDocument();
    expect(screen.getByTestId('echart-throughput')).toHaveAttribute(
      'data-chart-engine',
      'apache-echarts',
    );
    expect(screen.getByTestId('echart-latency-percentiles')).toBeInTheDocument();
    expect(screen.getByTestId('echart-latency-histogram')).toBeInTheDocument();
    expect(screen.getByTestId('echart-verdict-donut')).toBeInTheDocument();

    const sock = MockEChartsWebSocket.instances[0];
    if (!sock) throw new Error('Expected live socket');

    // Push two real-schema WebSocket messages synchronously into the open hook and confirm
    // KPI tiles recalculate P99 (8.75ms), SLA % (100.0%), and USD volume ($4,500.00) live:
    const nowIso = new Date().toISOString();
    act(() => {
      sock.triggerOpen();
      sock.triggerMessage({
        kind: 'tx.event',
        event_id: 'live-60-1',
        sequence: 10,
        transaction_id: 'tx-echarts-10',
        merchant_id: 'merchant_alpha',
        amount_cents: 125000,
        status: 'settled',
        fraud_risk_score: 9.4,
        fraud_decision: 'CLEARED',
        inference_ms: 2.5,
        is_probe: false,
        timestamp: nowIso,
      });
      sock.triggerMessage({
        kind: 'tx.event',
        event_id: 'live-60-2',
        sequence: 11,
        transaction_id: 'tx-echarts-11',
        merchant_id: 'merchant_beta',
        amount_cents: 325000,
        status: 'declined',
        fraud_risk_score: 91.2,
        fraud_decision: 'DECLINED',
        inference_ms: 8.75,
        is_probe: false,
        timestamp: nowIso,
      });
    });

    expect(screen.getByTestId('ops-kpi-p99')).toHaveTextContent('8.75 ms');
    expect(screen.getByTestId('ops-kpi-sla')).toHaveTextContent('100.0%');
    expect(screen.getByTestId('ops-kpi-ewma')).toHaveTextContent('$4,500.00');
  });

  it('dispatches client.emit_burst WebSocket command when operator clicks Burst Probe (12x)', () => {
    // Verify full-duplex browser->Go command trigger wired to Burst Probe (12x) button:
    render(<App />);
    fireEvent.click(screen.getByRole('tab', { name: 'Live WS Stream' }));
    const sock = MockEChartsWebSocket.instances[0];
    if (!sock) throw new Error('Expected live socket');

    act(() => {
      sock.triggerOpen();
    });

    fireEvent.click(screen.getByTestId('ws-burst-btn'));
    const raw = sock.sentPayloads[0];
    if (!raw) throw new Error('Expected outbound client.emit_burst JSON');
    expect(JSON.parse(raw)).toEqual({ action: 'client.emit_burst', count: 12 });
  });
});
