// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 6: DAYS 65–66 AIRFLOW SETUP & RETRAINING DAG FRONTEND VERIFICATION
// FILE: frontend/tests/mlops.test.tsx
// PURPOSE: Certifies Live Day 65 Airflow Heartbeat Hydration, Live Day 66
//          Nightly Retraining Candidate Telemetry & Honest `GATEWAY OFFLINE`
//          Fallback (`Zero Mock Data`) Inside React 19 UI
// ==============================================================================

import '@testing-library/jest-dom/vitest';
import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { App } from '@/App';

describe('NOVARIS Days 65–66 — Apache Airflow & Closed-Loop Retraining Console', () => {
  const OriginalFetch = globalThis.fetch;

  afterEach(() => {
    globalThis.fetch = OriginalFetch;
    vi.restoreAllMocks();
  });

  it('renders live scheduled Airflow DAG AND Day 66 retrained candidate XGBoost + ONNX metrics cleanly', async () => {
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

      if (url.endsWith('/api/gateway/v1/mlops/retraining/status')) {
        return new Response(
          JSON.stringify({
            dag_id: 'novaris_day66_nightly_retraining',
            schedule: '0 2 * * *',
            dag_file_present: true,
            report_present: true,
            candidate_onnx_exists: true,
            status: 'RETRAINED_CANDIDATE_READY',
            latest_run_id: 'scheduled__2026-12-29T02:00:00+00:00',
            total_recorded_runs: 1,
            scheduled_runs_count: 1,
            candidate_onnx_sha256: 'abc123def4567890fedcba',
            sha256_verified: true,
            delta_pr_auc: 0.0042,
            verified_labels: {
              total_verified_rows: 48,
              confirmed_fraud_count: 16,
              false_positive_count: 32,
            },
            champion_metrics: {
              pr_auc: 0.8452,
              roc_auc: 0.9825,
              precision: 0.9339,
              recall: 0.7958,
              f1: 0.8593,
            },
            candidate_metrics: {
              pr_auc: 0.8494,
              roc_auc: 0.9841,
              precision: 0.9412,
              recall: 0.8028,
              f1: 0.8665,
            },
            calibration: {
              brier_score: 0.00051,
              log_loss_value: 0.00284,
              expected_calibration_error: 0.00038,
            },
            onnx_parity: {
              max_abs_diff_prob: 1.2e-7,
              parity_passed: true,
            },
            tasks: [
              { task_id: 'verify_retraining_topology', stage: '1-kahn-topology' },
              { task_id: 'collect_verified_labels', stage: '2-verified-labels' },
              { task_id: 'validate_label_quality_gate', stage: '3-quality-gate' },
              { task_id: 'run_xgboost_retrain_and_onnx_export', stage: '4-xgb-retrain' },
              { task_id: 'verify_candidate_onnx_parity_and_sha256', stage: '5-onnx-sha256' },
              { task_id: 'emit_retraining_schedule_report', stage: '6-seal-report' },
            ],
            recent_runs: [],
          }),
          { status: 200 },
        );
      }

      if (url.endsWith('/api/gateway/v1/mlops/mlflow/registry')) {
        return new Response(
          JSON.stringify({
            day: 67,
            dag_id: 'novaris_day67_mlflow_registry_sync',
            status: 'MLFLOW_REGISTRY_VERIFIED',
            mlflow_version: '2.22.5',
            experiment_name: 'novaris-fraud-detection',
            registered_model_name: 'novaris-fraud-xgb-onnx',
            db_present: true,
            report_present: true,
            dag_file_present: true,
            production_version: 1,
            staging_version: 2,
            total_runs: 3,
            total_versions: 3,
            outcome_certified: 'Model versions tracked and comparable.',
            comparison: {
              champion_version: 1,
              candidate_version: 2,
              champion_alias: 'production',
              candidate_alias: 'staging',
              delta_pr_auc: -0.0041,
              delta_roc_auc: -0.0012,
              delta_precision: -0.0083,
              delta_recall: -0.0071,
              delta_f1: -0.0076,
              promotion_gate_passed: true,
              gate_reason: 'PROMOTION_GATE_PASSED(delta_pr_auc=-0.0041)',
              recommended_action: 'READY_FOR_PRODUCTION_PROMOTION',
            },
            versions: [
              {
                version: 1,
                run_id: 'run-v1',
                run_name: 'Day_46_Champion_Baseline',
                aliases: ['production'],
                lifecycle_stage: 'production',
                day_tag: 46,
                model_name_label: 'Day 46 Baseline Champion',
                pr_auc: 0.8452,
                roc_auc: 0.9825,
                precision: 0.9339,
                recall: 0.7958,
                f1: 0.8593,
                accuracy: 0.999565,
                onnx_sha256: 'fde725299700db6f60',
                onnx_bytes: 115993,
                parity_passed: true,
              },
              {
                version: 2,
                run_id: 'run-v2',
                run_name: 'Day_66_Nightly_Candidate',
                aliases: ['staging'],
                lifecycle_stage: 'staging',
                day_tag: 66,
                model_name_label: 'Day 66 Retrained Candidate',
                pr_auc: 0.8411,
                roc_auc: 0.9813,
                precision: 0.9256,
                recall: 0.7887,
                f1: 0.8517,
                accuracy: 0.999542,
                expected_calibration_error: 0.000162,
                onnx_sha256: 'fc949a92ad37a8be78',
                onnx_bytes: 146253,
                parity_passed: true,
              },
              {
                version: 3,
                run_id: 'run-v3',
                run_name: 'Day_67_Conservative_Threshold_Shadow',
                aliases: ['challenger'],
                lifecycle_stage: 'challenger',
                day_tag: 67,
                model_name_label: 'Day 67 Shadow Policy Benchmark',
                pr_auc: 0.8411,
                roc_auc: 0.9813,
                precision: 0.9412,
                recall: 0.7887,
                f1: 0.8582,
                accuracy: 0.999542,
                expected_calibration_error: 0.000154,
                onnx_sha256: 'fc949a92ad37a8be78',
                onnx_bytes: 146253,
                parity_passed: true,
              },
            ],
            tasks: [],
          }),
          { status: 200 },
        );
      }

      if (url.endsWith('/api/gateway/v1/mlops/drift/status')) {
        return new Response(
          JSON.stringify({
            day: 68,
            dag_id: 'novaris_day68_evidently_drift_monitor',
            schedule: '30 */6 * * *',
            status: 'DRIFT_MONITOR_VERIFIED',
            evidently_version: '0.7.23',
            html_report_exists: true,
            report_present: true,
            dag_file_present: true,
            monitored_features_count: 13,
            verified_labels_total: 48,
            confirmed_fraud_count: 16,
            false_positive_count: 32,
            baseline_drift_detected: false,
            baseline_drift_share: 0.0,
            baseline_prediction_psi: 0.0082,
            shifted_drift_detected: true,
            shifted_drift_share: 0.6923,
            shifted_prediction_psi: 2.841,
            retraining_recommended: true,
            outcome_certified: 'Drift reports generated automatically.',
            baseline_summary: {
              scenario_name: 'baseline_holdout',
              monitored_columns: 13,
              drifted_columns_count: 0,
              drift_share: 0.0,
              dataset_drift_detected: false,
              prediction_psi: 0.0082,
              features: [
                { feature_name: 'V14', psi: 0.0051, drift_detected: false },
                { feature_name: 'V17', psi: 0.0094, drift_detected: false },
                { feature_name: 'prediction', psi: 0.0082, drift_detected: false },
              ],
            },
            shifted_summary: {
              scenario_name: 'shifted_canary',
              monitored_columns: 13,
              drifted_columns_count: 9,
              drift_share: 0.6923,
              dataset_drift_detected: true,
              prediction_psi: 2.841,
              features: [
                { feature_name: 'V14', psi: 3.405, drift_detected: true },
                { feature_name: 'V17', psi: 2.839, drift_detected: true },
                { feature_name: 'prediction', psi: 2.841, drift_detected: true },
              ],
            },
            tasks: [
              { task_id: 'verify_drift_dag_topology', stage: '1-kahn-topology' },
              { task_id: 'run_evidently_drift_evaluation', stage: '2-evidently-eval' },
              { task_id: 'evaluate_drift_alert_policy', stage: '3-drift-gate' },
              { task_id: 'emit_drift_schedule_report', stage: '4-seal-receipt' },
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
      expect(screen.getByTestId('retrain-status-badge')).toHaveTextContent('RETRAINED_CANDIDATE_READY');
      expect(screen.getByTestId('mlflow-status-badge')).toHaveTextContent('MLFLOW_REGISTRY_VERIFIED');
      expect(screen.getByTestId('drift-status-badge')).toHaveTextContent('DRIFT_MONITOR_VERIFIED');
    });

    expect(screen.getByTestId('airflow-scheduled-count')).toHaveTextContent('1');
    expect(screen.getByTestId('airflow-latest-run')).toHaveTextContent('scheduled__2026-12-28');
    expect(screen.getByTestId('airflow-task-emit_schedule_heartbeat_report')).toBeInTheDocument();

    expect(screen.getByTestId('retrain-verified-total')).toHaveTextContent('48');
    expect(screen.getByTestId('retrain-candidate-prauc')).toHaveTextContent('0.8494');
    expect(screen.getByTestId('retrain-onnx-sha')).toHaveTextContent('abc123def45678');
    expect(screen.getByTestId('retrain-task-emit_retraining_schedule_report')).toBeInTheDocument();

    expect(screen.getByTestId('mlflow-production-version')).toHaveTextContent('v1 (@production)');
    expect(screen.getByTestId('mlflow-staging-version')).toHaveTextContent('v2 (@staging)');
    expect(screen.getByTestId('mlflow-total-versions')).toHaveTextContent('3 / 3');
    expect(screen.getByTestId('mlflow-gate-verdict')).toHaveTextContent('PASS (-0.0041 PR-AUC)');
    expect(screen.getByTestId('mlflow-version-card-v1')).toBeInTheDocument();
    expect(screen.getByTestId('mlflow-version-card-v2')).toBeInTheDocument();
    expect(screen.getByTestId('mlflow-version-card-v3')).toBeInTheDocument();

    expect(screen.getByTestId('drift-monitored-cols')).toHaveTextContent('13 / 9');
    expect(screen.getByTestId('drift-baseline-share')).toHaveTextContent('0.0%');
    expect(screen.getByTestId('drift-shifted-psi')).toHaveTextContent('2.8410');
    expect(screen.getByTestId('drift-verified-labels')).toHaveTextContent('48');
    expect(screen.getByTestId('drift-retrain-badge')).toBeInTheDocument();
    expect(screen.getByTestId('drift-psi-chart')).toBeInTheDocument();
  });

  it('surfaces honest GATEWAY OFFLINE alert cleanly when Gateway is stopped (Zero Mock Data)', async () => {
    globalThis.fetch = vi.fn(async () => {
      throw new Error('ECONNREFUSED');
    }) as unknown as typeof fetch;

    render(<App />);
    fireEvent.click(screen.getByRole('button', { name: /MLOps & Drift Loop/i }));

    await waitFor(() => {
      expect(screen.getByTestId('airflow-status-badge')).toHaveTextContent('GATEWAY OFFLINE');
      expect(screen.getByTestId('retrain-status-badge')).toHaveTextContent('GATEWAY OFFLINE');
      expect(screen.getByTestId('mlflow-status-badge')).toHaveTextContent('GATEWAY OFFLINE');
      expect(screen.getByTestId('drift-status-badge')).toHaveTextContent('GATEWAY OFFLINE');
    });
    expect(screen.getByTestId('airflow-offline-alert')).toHaveTextContent(/Zero Mock Data/i);
  });
});
