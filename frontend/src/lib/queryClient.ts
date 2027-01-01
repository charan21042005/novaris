// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 5: TANSTACK QUERY CLIENT & HIERARCHICAL CACHE KEYS (Phase 5, Day 64)
// FILE: frontend/src/lib/queryClient.ts
// PURPOSE: Canonical QueryClient Factory & Typed Cache Invalidation Hierarchy
//          Connecting Every Frontend View to Live Go Gateway + Fraud-ML APIs
// ==============================================================================
//
// 📚 DAY 64 CS FUNDAMENTALS — WHY TANSTACK QUERY OVER MANUAL `useEffect(fetch)`?
//    Manual `useEffect + fetch + useState` loops suffer from 5 classic production
//    bugs:
//      1. Race Conditions: Out-of-order responses overwrite newer filter selections.
//      2. Missing Deduplication: 3 mounted views calling `/v1/ops/metrics` fire 3
//         redundant HTTP sockets instead of sharing 1 normalized cache entry.
//      3. Stale-While-Revalidate Blindness: Operators stare at old numbers after
//         submitting a Checkout order unless mutations explicitly coordinate refreshes.
//      4. Zero Retry Backoff: Transient startup blips permanently wedge an empty UI.
//      5. Global Test Leakage: Sharing a single static singleton `QueryClient`
//         across Vitest specs leaks cached state between unrelated test cases!
//
//    `createNovarisQueryClient()` solves all 5: isolated per-mount cache instances,
//    automatic structural sharing, request deduplication, bounded backoff retries,
//    and declarative prefix invalidation (`NOVARIS_QUERY_KEYS`) triggered both on
//    `useMutation` settlement AND live Day 59 WebSocket `lastSequence` advances!
// ==============================================================================

import { QueryClient } from '@tanstack/react-query';

/** Centralized hierarchical cache keys shared across all NOVARIS views & mutations. */
export const NOVARIS_QUERY_KEYS = Object.freeze({
  root: ['novaris'] as const,
  systemHealth: ['novaris', 'system-health'] as const,
  resilienceStatus: ['novaris', 'resilience-status'] as const,
  wsStatus: ['novaris', 'ws-status'] as const,
  opsMetrics: ['novaris', 'ops-metrics'] as const,
  checkoutPresets: ['novaris', 'checkout-presets'] as const,
  triageQueueAll: ['novaris', 'triage-queue'] as const,
  triageQueue: (status: string, decision: string) =>
    ['novaris', 'triage-queue', status, decision] as const,
  triageCase: (transactionId: string) => ['novaris', 'triage-case', transactionId] as const,
  fraudReady: ['novaris', 'fraud-ml', 'ready'] as const,
  thresholdsSpec: ['novaris', 'fraud-ml', 'thresholds-spec'] as const,
  feastStatus: ['novaris', 'fraud-ml', 'feast-status'] as const,
  mlopsAirflowStatus: ['novaris', 'mlops', 'airflow-status'] as const,
  mlopsRetrainingStatus: ['novaris', 'mlops', 'retraining-status'] as const,
  mlopsMlflowRegistry: ['novaris', 'mlops', 'mlflow-registry'] as const,
  mlopsDriftStatus: ['novaris', 'mlops', 'drift-status'] as const,
  mlopsIntegrationStatus: ['novaris', 'mlops', 'integration-status'] as const,
});

/**
 * Instantiates a fresh TanStack `QueryClient` tuned for sub-second fintech ops telemetry.
 * Creating a fresh instance inside `<App />` state isolates React tests completely while
 * deduplicating parallel `useQuery` subscribers within any active dashboard session!
 */
export function createNovarisQueryClient(): QueryClient {
  return new QueryClient({
    defaultOptions: {
      queries: {
        // Keep REST state fresh for 8 seconds while relying on WebSocket invalidation for instant ticks:
        staleTime: 8_000,
        // Retain inactive view caches cleanly in RAM for 5 minutes across route tabs:
        gcTime: 5 * 60 * 1000,
        // Single bounded automatic retry guards against momentary local restart blips cleanly:
        retry: 1,
        retryDelay: (attempt) => Math.min(1_000 * 2 ** attempt, 4_000),
        refetchOnWindowFocus: false,
      },
      mutations: {
        retry: 0,
      },
    },
  });
}
