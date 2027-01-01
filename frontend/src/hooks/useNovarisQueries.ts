// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 5: TANSTACK QUERY & MUTATION HOOKS (Phase 5, Day 64)
// FILE: frontend/src/hooks/useNovarisQueries.ts
// PURPOSE: Declarative Server-State Hooks Replacing Imperative `useEffect(fetch)`
//          Across Overview, Live Ops Charts, SHAP Triage, Checkout, & Proxy Views
// ==============================================================================
//
// 📚 CACHE INVALIDATION ARCHITECTURE:
//    1. `invalidateQueries` vs `setQueryData` Selection Rule:
//       - Checkout submission alters server rolling latency histograms (`P50/P99`)
//         and queues new SHAP rows across all clients -> invalidate downstream keys
//         so Go Gateway recomputes authoritative server quantiles.
//       - Analyst Verdict (`POST /verdict`) returns the exact updated `FlaggedTriageCase`
//         row directly -> write `setQueryData` synchronously at `0 ms` with zero extra
//         `GET /v1/triage/queue` round-trip!
//    2. `retry: 0` on Interactive Probes:
//       Financial ops terminals must expose offline states (`OFFLINE` / `Zero Mock Fallback`)
//       immediately instead of hiding outages behind silent 2-second retry loops.
// ==============================================================================

import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import {
  fetchAirflowStatus,
  fetchCheckoutPresets,
  fetchDriftMonitorStatus,
  fetchFullBackendStatus,
  fetchIntegrationStatus,
  fetchMlflowRegistryStatus,
  fetchRetrainingStatus,
  fetchServerOpsMetrics,
  fetchTriageCaseDetail,
  fetchTriageQueueCases,
  persistTriageVerdict,
  seedGatewayTriageProbes,
  submitCheckoutSimulation,
  type CheckoutSimulateSubmission,
  type TriageVerdictSubmission,
} from '@/lib/novarisApi';
import { NOVARIS_QUERY_KEYS } from '@/lib/queryClient';
import type { FlaggedTriageCase } from '@/lib/shapTriage';
import type { ShellEnvironmentConfig } from '@/types/shell';

/** Probes all 7 live Go Gateway (:8080) & Python Fraud-ML (:8090) backend routes cleanly. */
export function useFullBackendStatusQuery(env: ShellEnvironmentConfig) {
  return useQuery({
    queryKey: NOVARIS_QUERY_KEYS.systemHealth,
    queryFn: () => fetchFullBackendStatus(env),
    staleTime: 10_000,
    retry: 0, // Instant offline transparency with zero stale delay
  });
}

/** Hydrates Go Gateway server-side Ops metrics (`GET /v1/ops/metrics`) cleanly. */
export function useOpsMetricsQuery(env: ShellEnvironmentConfig) {
  return useQuery({
    queryKey: NOVARIS_QUERY_KEYS.opsMetrics,
    queryFn: () => fetchServerOpsMetrics(env),
    staleTime: 4_000,
    retry: 0,
  });
}

/** Loads authoritative checkout scenario presets directly from Go Gateway (`GET /v1/checkout/presets`). */
export function useCheckoutPresetsQuery(env: ShellEnvironmentConfig) {
  return useQuery({
    queryKey: NOVARIS_QUERY_KEYS.checkoutPresets,
    queryFn: () => fetchCheckoutPresets(env),
    staleTime: 60_000,
    retry: 0,
  });
}

/** Dispatches Checkout simulations (`POST /v1/checkout/simulate`) and invalidates live telemetry + triage! */
export function useCheckoutSimulationMutation(env: ShellEnvironmentConfig) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (payload: CheckoutSimulateSubmission) => submitCheckoutSimulation(env, payload),
    // Fan out concurrent prefix invalidations once settlement/flagging finishes:
    onSuccess: async () => {
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: NOVARIS_QUERY_KEYS.opsMetrics }),
        queryClient.invalidateQueries({ queryKey: NOVARIS_QUERY_KEYS.triageQueueAll }),
        queryClient.invalidateQueries({ queryKey: NOVARIS_QUERY_KEYS.systemHealth }),
      ]);
    },
  });
}

/** Queries the live Analyst Triage queue cleanly (`GET /v1/triage/queue`). */
export function useTriageQueueQuery(env: ShellEnvironmentConfig) {
  return useQuery({
    queryKey: NOVARIS_QUERY_KEYS.triageQueue('ALL', 'ALL'),
    queryFn: () => fetchTriageQueueCases(env),
    staleTime: 4_000,
    retry: 0,
  });
}

/** Lazily hydrates full SHAP attribution drivers when an active case omits them (`GET /v1/triage/cases/{id}`). */
export function useTriageCaseDetailQuery(
  env: ShellEnvironmentConfig,
  transactionId: string | null,
  needsDetail: boolean,
) {
  return useQuery({
    queryKey: NOVARIS_QUERY_KEYS.triageCase(transactionId ?? 'none'),
    queryFn: () => fetchTriageCaseDetail(env, transactionId!),
    // Only hit `/v1/triage/cases/{id}` when full 37D SHAP attributions are absent cleanly:
    enabled: Boolean(transactionId && needsDetail),
    staleTime: 30_000,
    retry: 0,
  });
}

/** Seeds diagnostic REVIEW + DECLINED TreeSHAP cases cleanly (`POST /v1/triage/probe`). */
export function useSeedTriageProbesMutation(env: ShellEnvironmentConfig) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: () => seedGatewayTriageProbes(env),
    onSuccess: async (seeded) => {
      queryClient.setQueryData<ReadonlyArray<FlaggedTriageCase>>(
        NOVARIS_QUERY_KEYS.triageQueue('ALL', 'ALL'),
        (prev = []) => {
          const seen = new Set(seeded.map((s) => s.transactionId));
          return [...seeded, ...prev.filter((p) => !seen.has(p.transactionId))];
        },
      );
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: NOVARIS_QUERY_KEYS.opsMetrics }),
        queryClient.invalidateQueries({ queryKey: NOVARIS_QUERY_KEYS.systemHealth }),
      ]);
    },
  });
}

/** Persists `CONFIRMED_FRAUD` or `FALSE_POSITIVE` analyst verdicts cleanly into cache & backend state. */
export function useSubmitTriageVerdictMutation(env: ShellEnvironmentConfig) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (submission: TriageVerdictSubmission) => persistTriageVerdict(env, submission),
    onSuccess: async (updatedCase, vars) => {
      queryClient.setQueryData<ReadonlyArray<FlaggedTriageCase>>(
        NOVARIS_QUERY_KEYS.triageQueue('ALL', 'ALL'),
        (prev = []) => {
          const exists = prev.some((c) => c.transactionId === updatedCase.transactionId);
          return exists
            ? prev.map((c) => (c.transactionId === updatedCase.transactionId ? updatedCase : c))
            : [updatedCase, ...prev];
        },
      );
      queryClient.setQueryData<FlaggedTriageCase>(
        NOVARIS_QUERY_KEYS.triageCase(vars.transactionId),
        updatedCase,
      );
      await queryClient.invalidateQueries({ queryKey: NOVARIS_QUERY_KEYS.systemHealth });
    },
  });
}

/** Queries live Day 65 Apache Airflow DAG topology & executed scheduled runs (`GET /v1/mlops/airflow/status`). */
export function useMlopsAirflowStatusQuery(env: ShellEnvironmentConfig) {
  return useQuery({
    queryKey: NOVARIS_QUERY_KEYS.mlopsAirflowStatus,
    queryFn: () => fetchAirflowStatus(env),
    staleTime: 10_000,
    retry: 0,
  });
}

/** Queries live Day 66 Nightly Retraining DAG candidate XGBoost, calibration & ONNX parity (`GET /v1/mlops/retraining/status`). */
export function useMlopsRetrainingStatusQuery(env: ShellEnvironmentConfig) {
  return useQuery({
    queryKey: NOVARIS_QUERY_KEYS.mlopsRetrainingStatus,
    queryFn: () => fetchRetrainingStatus(env),
    staleTime: 10_000,
    retry: 0,
  });
}

/** Queries live Day 67 MLflow Tracking Server & Registered Model Versions (`GET /v1/mlops/mlflow/registry`). */
export function useMlopsRegistryStatusQuery(env: ShellEnvironmentConfig) {
  return useQuery({
    queryKey: NOVARIS_QUERY_KEYS.mlopsMlflowRegistry,
    queryFn: () => fetchMlflowRegistryStatus(env),
    staleTime: 10_000,
    retry: 0,
  });
}

/** Queries live Day 68 Evidently AI Data & Model Drift Surveillance telemetry (`GET /v1/mlops/drift/status`). */
export function useMlopsDriftStatusQuery(env: ShellEnvironmentConfig) {
  return useQuery({
    queryKey: NOVARIS_QUERY_KEYS.mlopsDriftStatus,
    queryFn: () => fetchDriftMonitorStatus(env),
    staleTime: 10_000,
    retry: 0,
  });
}

/** Queries live Day 69 End-to-End Closed-Loop MLOps Integration telemetry (`GET /v1/mlops/integration/status`). */
export function useMlopsIntegrationStatusQuery(env: ShellEnvironmentConfig) {
  return useQuery({
    queryKey: NOVARIS_QUERY_KEYS.mlopsIntegrationStatus,
    queryFn: () => fetchIntegrationStatus(env),
    staleTime: 10_000,
    retry: 0,
  });
}
