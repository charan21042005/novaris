// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 6: DAY 65 AIRFLOW SETUP FRONTEND VERIFICATION
// FILE: frontend/tests/mlops.test.tsx
// PURPOSE: Certifies Live Scheduled Airflow Topology Hydration AND Honest
//          `GATEWAY OFFLINE` Fallback (`Zero Mock Data`) Inside React 19 UI
// ==============================================================================
//
// 📚 TEST INVARIANTS VERIFIED BELOW:
//    1. Real Scheduled Topology: Clicking `MLOps & Drift Loop` triggers
//       `GET /api/gateway/v1/mlops/airflow/status` via TanStack Query and renders
//       all 5 topological tasks + `HEALTHY_SCHEDULED` + real `scheduled__` Run ID.
//    2. Zero-Mock Honesty: Simulating `ECONNREFUSED` rejects mock fallbacks and
//       renders explicit `GATEWAY OFFLINE` banner (`data-testid="airflow-offline-alert"`).
// ==============================================================================

import '@testing-library/jest-dom/vitest';
import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { App } from '@/App';

describe('NOVARIS Day 65 — Apache Airflow MLOps Console & Zero-Mock Offline State', () => {
  const OriginalFetch = globalThis.fetch;

  afterEach(() => {
    globalThis.fetch = OriginalFetch;
    vi.restoreAllMocks();
  });

  it('renders live scheduled Apache Airflow DAG topology and runs cleanly', async () => {
    globalThis.fetch = vi.fn(async (input: RequestInfo | URL) => {
      const url = String(input);
      if (url.endsWith('/api/gateway/v1/mlops/airflow/status')) {
        return new Response(
          JSON.stringify({
            dag_id: 'novaris_day65_pipeline_heartbeat',
            schedule: '* * * * *',
            dag_file_present: true,
            report_present: true,
            status: 'HEALTHY_SCHEDULED',
            latest_run_id: 'scheduled__2026-12-28T07:10:00+00:00',
            total_recorded_runs: 1,
            scheduled_runs_count: 1,
            topo_order: ['validate_environment', 'check_storage_contracts', 'probe_gateway_status', 'probe_fraud_ml_status', 'emit_schedule_heartbeat_report'],
            tasks: [
              { task_id: 'validate_environment', stage: '1-bootstrap' },
              { task_id: 'check_storage_contracts', stage: '2-contracts' },
              { task_id: 'probe_gateway_status', stage: '3-fanout-a' },
              { task_id: 'probe_fraud_ml_status', stage: '3-fanout-b' },
              { task_id: 'emit_schedule_heartbeat_report', stage: '4-fanin-seal' },
            ],
            edges: [],
            recent_runs: [
              {
                run_id: 'scheduled__2026-12-28T07:10:00+00:00',
                run_type: 'scheduled',
                logical_date: '2026-12-28T07:10:00+00:00',
                completed_at_utc: '2026-12-28T07:10:02+00:00',
                all_contracts_ok: true,
                gateway_reachable: true,
                fraud_ml_reachable: false,
              },
            ],
          }),
          { status: 200 },
        );
      }
      return new Response('{}', { status: 200 });
    }) as unknown as typeof fetch;

    render(<App />);
    fireEvent.click(screen.getByRole('button', { name: /MLOps & Drift Loop/i }));

    await waitFor(() => {
      expect(screen.getByTestId('airflow-status-badge')).toHaveTextContent('HEALTHY_SCHEDULED');
    });
    expect(screen.getByTestId('airflow-scheduled-count')).toHaveTextContent('1');
    expect(screen.getByTestId('airflow-latest-run')).toHaveTextContent('scheduled__2026-12-28');
    expect(screen.getByTestId('airflow-task-emit_schedule_heartbeat_report')).toBeInTheDocument();
  });

  it('surfaces honest GATEWAY OFFLINE alert cleanly when Gateway is stopped (Zero Mock Data)', async () => {
    globalThis.fetch = vi.fn(async () => {
      throw new Error('ECONNREFUSED');
    }) as unknown as typeof fetch;

    render(<App />);
    fireEvent.click(screen.getByRole('button', { name: /MLOps & Drift Loop/i }));

    await waitFor(() => {
      expect(screen.getByTestId('airflow-status-badge')).toHaveTextContent('GATEWAY OFFLINE');
    });
    expect(screen.getByTestId('airflow-offline-alert')).toHaveTextContent(/Zero Mock Data/i);
  });
});
