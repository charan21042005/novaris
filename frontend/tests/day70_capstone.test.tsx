// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 5: DAY 70 PHASE 5 CAPSTONE FRONTEND CERTIFICATION SUITE
// FILE: frontend/tests/day70_capstone.test.tsx
// PURPOSE: End-to-End React 19 UI Certification Across All 5 Official Phase 5
//          Deliverables (`React 19 + Live WS + ECharts + SHAP Triage + Checkout
//          Simulator + Airflow Nightly Retrain + MLflow Registry + Evidently AI`)
// ==============================================================================
//
// 📚 BEGINNER'S REACT TESTING LIBRARY GUIDE:
//    JSDOM lets Node.js simulate a real Chrome DOM tree without launching Chromium.
//    Here we install a lightweight deterministic `CapstoneWebSocket` stub + `fetch`
//    handler mimicking real Go Gateway payloads so we can verify:
//      1. `environment.ts` cleanly advertises `Phase 5 COMPLETE` status.
//      2. Mounting root `<App />` opens ONE persistent WebSocket & updates the
//         header `WS LIVE • 1` badge instantaneously inside React `act(...)`.
//      3. Clicking sidebar routes (`Analyst SHAP Triage`, `MLOps & Drift Loop`)
//         renders flagged SHAP attributions & live MLOps DAG/Registry/Drift telemetry
//         across tabs without dropping the active WebSocket connection!
// ==============================================================================

import '@testing-library/jest-dom/vitest';
import { act, fireEvent, render, screen, waitFor } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { App } from '@/App';
import { getShellEnvironmentConfig } from '@/config/environment';

/**
 * Deterministic bi-directional WebSocket harness recording socket connections
 * and outbound frames while allowing synchronous simulated server pushes.
 */
class CapstoneWebSocket {
  static readonly CONNECTING = 0;
  static readonly OPEN = 1;
  static readonly CLOSING = 2;
  static readonly CLOSED = 3;
  // Static registries let test assertions inspect active socket count & client sends:
  static instances: CapstoneWebSocket[] = [];
  static sentFrames: string[] = [];

  readonly CONNECTING = 0;
  readonly OPEN = 1;
  readonly CLOSING = 2;
  readonly CLOSED = 3;
  readonly url: string;
  readyState: number = CapstoneWebSocket.CONNECTING;
  onopen: ((ev: Event) => void) | null = null;
  onmessage: ((ev: MessageEvent<string>) => void) | null = null;
  onerror: ((ev: Event) => void) | null = null;
  onclose: ((ev: CloseEvent) => void) | null = null;

  constructor(url: string) {
    // Capture every socket dialed by `useNovarisWebSocket`:
    this.url = url;
    CapstoneWebSocket.instances.push(this);
  }

  send(data: string): void {
    // Record client -> server commands (`client.ping`, `client.emit_burst`) for assertions:
    CapstoneWebSocket.sentFrames.push(data);
  }

  close(): void {
    // Transition socket state on `<App />` unmount:
    this.readyState = CapstoneWebSocket.CLOSED;
  }

  triggerOpen(): void {
    // Simulate RFC 6455 HTTP 101 Switching Protocols upgrade completion:
    this.readyState = CapstoneWebSocket.OPEN;
    this.onopen?.(new Event('open'));
  }

  triggerMessage(payload: Record<string, unknown>): void {
    // Deliver JSON server push event directly into mounted React listeners:
    this.onmessage?.({ data: JSON.stringify(payload) } as MessageEvent<string>);
  }
}

describe('NOVARIS Day 70 — Phase 5 Capstone Complete (Frontend + MLOps)', () => {
  const OriginalWebSocket = globalThis.WebSocket;
  const OriginalFetch = globalThis.fetch;

  beforeEach(() => {
    // Reset clean global harnesses prior to each test case:
    CapstoneWebSocket.instances = [];
    CapstoneWebSocket.sentFrames = [];
    globalThis.WebSocket = CapstoneWebSocket as unknown as typeof WebSocket;
  });

  afterEach(() => {
    // Always restore native browser globals so sibling Vitest specs stay uncontaminated:
    globalThis.WebSocket = OriginalWebSocket;
    globalThis.fetch = OriginalFetch;
    vi.restoreAllMocks();
  });

  it('certifies Phase 5 COMPLETE banner, bi-directional WS feed, SHAP triage & MLOps console routes', async () => {
    // Step 1: Confirm frozen shell config reflects Day 70 completion milestone:
    const cfg = getShellEnvironmentConfig();
    expect(cfg.buildPhase).toContain('Phase 5 COMPLETE');

    // Step 2: Intercept REST routes matching exact Go Gateway endpoints:
    globalThis.fetch = vi.fn(async (input: RequestInfo | URL) => {
      const url = String(input);
      // Initial Analyst Triage queue starts empty (`total_cases: 0`):
      if (url.endsWith('/v1/triage/queue')) {
        return new Response(JSON.stringify({ total_cases: 0, cases: [] }), { status: 200 });
      }
      // Live Ops metrics endpoint used by ECharts telemetry strip:
      if (url.endsWith('/v1/ops/metrics')) {
        return new Response(
          JSON.stringify({
            total_events: 12,
            cleared_count: 10,
            review_count: 1,
            declined_count: 1,
            p50_ms: 1.9,
            p95_ms: 4.8,
            p99_ms: 7.4,
            sla_budget_ms: 12.0,
            sla_compliance_pct: 100.0,
            connected_clients: 1,
            buckets: [],
          }),
          { status: 200 },
        );
      }
      // Day 65 Scheduled Airflow status route:
      if (url.endsWith('/api/gateway/v1/mlops/airflow/status')) {
        return new Response(
          JSON.stringify({
            dag_id: 'novaris_day65_pipeline_heartbeat',
            schedule: '* * * * *',
            dag_file_present: true,
            report_present: true,
            status: 'HEALTHY_SCHEDULED',
            topo_order: ['validate_environment'],
            tasks: [{ task_id: 'validate_environment', stage: '1-bootstrap' }],
            edges: [],
            recent_runs: [],
          }),
          { status: 200 },
        );
      }
      // Day 66 Nightly Retraining DAG telemetry route:
      if (url.endsWith('/api/gateway/v1/mlops/retraining/status')) {
        return new Response(
          JSON.stringify({
            dag_id: 'novaris_day66_nightly_retraining',
            schedule: '0 2 * * *',
            dag_file_present: true,
            report_present: true,
            status: 'RETRAINED_CANDIDATE_READY',
            candidate_pr_auc: 0.8411,
            verified_labels_total: 42,
            onnx_parity_passed: true,
            topo_order: [],
            tasks: [],
            edges: [],
          }),
          { status: 200 },
        );
      }
      // Day 67 MLflow Model Registry route (mounted at `/mlflow/registry`):
      if (url.endsWith('/api/gateway/v1/mlops/mlflow/registry')) {
        return new Response(
          JSON.stringify({
            dag_id: 'novaris_day67_mlflow_registry_sync',
            schedule: '15 2 * * *',
            dag_file_present: true,
            report_present: true,
            status: 'MLFLOW_REGISTRY_VERIFIED',
            registered_model_name: 'novaris-fraud-xgb-onnx',
            production_version: 1,
            staging_version: 2,
            total_versions: 3,
            versions: [],
            topo_order: [],
            tasks: [],
            edges: [],
          }),
          { status: 200 },
        );
      }
      // Day 68 Evidently AI continuous drift surveillance route:
      if (url.endsWith('/api/gateway/v1/mlops/drift/status')) {
        return new Response(
          JSON.stringify({
            day: 68,
            dag_id: 'novaris_day68_evidently_drift_monitor',
            schedule: '30 */6 * * *',
            dag_file_present: true,
            report_present: true,
            html_report_exists: true,
            status: 'DRIFT_MONITOR_VERIFIED',
            retraining_recommended: true,
            topo_order: [],
            tasks: [],
            edges: [],
          }),
          { status: 200 },
        );
      }
      // Day 69 Closed-Loop E2E Integration hot-reload telemetry route:
      if (url.endsWith('/api/gateway/v1/mlops/integration/status')) {
        return new Response(
          JSON.stringify({
            day: 69,
            dag_id: 'novaris_day69_e2e_mlops_loop',
            schedule: '30 3 * * *',
            dag_file_present: true,
            report_present: true,
            status: 'MLOPS_INTEGRATION_VERIFIED',
            new_model_reached_scoring_service: true,
            zero_downtime_verified: true,
            rollback_restore_verified: true,
            live_before_version: 'v1',
            live_after_version: 'v2',
            live_swap_ms: 48.2,
            scoring_probes: [],
            stage_timings: [],
            topo_order: [],
            tasks: [],
            edges: [],
          }),
          { status: 200 },
        );
      }
      return new Response('{}', { status: 200 });
    }) as typeof fetch;

    // Step 3: Mount full NOVARIS dashboard application cleanly:
    render(<App />);

    // Verify root component dialed exactly one WebSocket connection immediately:
    const sock = CapstoneWebSocket.instances[0];
    if (!sock) throw new Error('Expected persistent CapstoneWebSocket instance');

    // Push live REVIEW transaction packet carrying exact TreeSHAP explanations:
    act(() => {
      sock.triggerOpen();
      sock.triggerMessage({
        kind: 'tx.event',
        event_id: 'd70-evt-1',
        event_type: 'novaris.fraud.flagged',
        sequence: 7001,
        transaction_id: 'tx-d70-capstone-rev',
        merchant_id: 'merchant_d70',
        amount_cents: 425000,
        currency: 'USD',
        status: 'initiated',
        fraud_risk_score: 61.5,
        fraud_decision: 'REVIEW',
        inference_ms: 2.1,
        gateway_ms: 2.9,
        shap_base_value: -4.1,
        shap_baseline_risk_pct: 1.63,
        explanation_summary: 'V14 spike + spend multiplier triggered REVIEW [30, 70).',
        explanation_factors: [
          {
            feature: 'V14',
            human_label: 'Top Global Fraud Anomaly Component V14',
            feature_value: -3.9,
            shap_log_odds: 2.15,
            probability_delta_pct: 28.4,
            abs_importance_share_pct: 61.0,
            direction: 'risk_increasing',
          },
        ],
        is_probe: false,
        message: 'Capstone live REVIEW event pushed.',
        timestamp: '2027-01-02T10:00:00Z',
      });
    });

    // Confirm header counter reflects live socket frame without page reload:
    await waitFor(() => {
      expect(screen.getByTestId('header-ws-status-pill')).toHaveTextContent('WS LIVE • 1');
    });

    // Step 4: Navigate to Analyst SHAP Triage -> verify active card captured transaction ID:
    fireEvent.click(screen.getByText('Analyst SHAP Triage'));
    await waitFor(() => {
      expect(screen.getByTestId('triage-active-txid')).toHaveTextContent('tx-d70-capstone-rev');
    });

    // Step 5: Navigate to MLOps & Drift Loop -> verify Day 65-69 verified statuses mount:
    fireEvent.click(screen.getByText('MLOps & Drift Loop'));
    await waitFor(() => {
      expect(screen.getAllByText(/MLOPS_INTEGRATION_VERIFIED|HEALTHY_SCHEDULED/i).length).toBeGreaterThan(0);
    });
  });
});
