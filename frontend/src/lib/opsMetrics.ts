// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 5: REAL-TIME TELEMETRY AGGREGATION MATH FOR ECHARTS (Phase 5, Day 60)
// FILE: frontend/src/lib/opsMetrics.ts
// PURPOSE: Nearest-Rank P50/P95/P99 Latency Quantiles, EWMA & 1-Second TPS Bins
// ==============================================================================
//
// 📚 WHY ISOLATE CHART TELEMETRY MATH IN A PURE MODULE (`opsMetrics.ts`)?
//    1. Mathematical Auditability & Unit Testing:
//       Vitest can assert exact quantile math (`P50`, `P95`, `P99`), `12.0 ms` SLA
//       compliance percentages, and histogram binning cleanly down to 0.001 ms
//       without fighting HTML5 `<canvas>` mocks!
//    2. Zero UI Jank (Cleveland & McGill Encoding Discipline):
//       Quantiles align along fixed 1-second epochs (`[endSec - window + 1 .. endSec]`),
//       filling quiet seconds explicitly with `0` TPS so ECharts timelines flow smoothly
//       without distorting horizontal time perception when payment traffic pauses.
// ==============================================================================

import type {
  LatencyHistogramBin,
  LiveTelemetryEvent,
  OpsBucketPoint,
  OpsDashboardMetrics,
} from '@/types/telemetry';

export const SLA_LATENCY_BUDGET_MS = 12.0;
export const DEFAULT_OPS_WINDOW_SECONDS = 30;
const EWMA_ALPHA = 0.25;

/**
 * Extracts effective processing latency (`ms`) recorded on a pushed telemetry frame.
 */
export function effectiveEventLatencyMs(evt: LiveTelemetryEvent): number | null {
  if (typeof evt.inferenceMs === 'number' && Number.isFinite(evt.inferenceMs) && evt.inferenceMs > 0) {
    return evt.inferenceMs;
  }
  if (typeof evt.gatewayMs === 'number' && Number.isFinite(evt.gatewayMs) && evt.gatewayMs > 0) {
    return evt.gatewayMs;
  }
  return null;
}

/**
 * Computes exact nearest-rank p-quantile (`0 < p <= 1`) on sorted numerical samples.
 * Matches Go `internal/ws/metrics.go::nearestRankPercentile` bit-for-bit!
 */
export function computeNearestRankPercentile(sortedAsc: readonly number[], p: number): number {
  const n = sortedAsc.length;
  if (n === 0) return 0;
  const idx = Math.min(n - 1, Math.max(0, Math.ceil(p * n) - 1));
  const value = sortedAsc[idx] ?? 0;
  return Math.round(value * 1000) / 1000;
}

/**
 * Computes chronological Exponentially Weighted Moving Average (`alpha = 0.25`) latency.
 */
export function computeChronologicalEwma(latenciesChronological: readonly number[]): number {
  if (latenciesChronological.length === 0) return 0;
  let ewma = latenciesChronological[0] ?? 0;
  for (let i = 1; i < latenciesChronological.length; i += 1) {
    const x = latenciesChronological[i] ?? ewma;
    ewma = EWMA_ALPHA * x + (1 - EWMA_ALPHA) * ewma;
  }
  return Math.round(ewma * 1000) / 1000;
}

function classifyDecisionBand(evt: LiveTelemetryEvent): 'CLEARED' | 'REVIEW' | 'DECLINED' {
  const raw = (evt.fraudDecision || evt.status).toUpperCase();
  if (raw === 'DECLINED') return 'DECLINED';
  if (raw === 'REVIEW') return 'REVIEW';
  return 'CLEARED';
}

function formatAxisSecond(epochSec: number): string {
  const d = new Date(epochSec * 1000);
  return d.toISOString().slice(11, 19); // HH:MM:SS UTC
}

/**
 * Transforms bounded LIFO WebSocket telemetry frames into immutable Apache ECharts series.
 */
export function buildOpsDashboardMetrics(
  events: readonly LiveTelemetryEvent[],
  nowMs: number = Date.now(),
  windowSeconds: number = DEFAULT_OPS_WINDOW_SECONDS,
): OpsDashboardMetrics {
  const safeWindow = Math.max(10, Math.min(120, Math.floor(windowSeconds)));
  const endSec = Math.floor(nowMs / 1000);
  const startSec = endSec - safeWindow + 1;

  interface BucketDraft {
    total: number;
    cleared: number;
    flagged: number;
    latencies: number[];
  }

  const bucketMap = new Map<number, BucketDraft>();
  const allLatenciesChrono: number[] = [];
  let clearedCount = 0;
  let reviewCount = 0;
  let declinedCount = 0;
  let totalExposureCents = 0;

  // Iterate oldest -> newest so EWMA tracks true chronological order across LIFO events:
  for (let i = events.length - 1; i >= 0; i -= 1) {
    const evt = events[i];
    if (!evt) continue;

    totalExposureCents += Math.max(0, evt.amountCents);
    const band = classifyDecisionBand(evt);
    if (band === 'CLEARED') clearedCount += 1;
    else if (band === 'REVIEW') reviewCount += 1;
    else declinedCount += 1;

    const latency = effectiveEventLatencyMs(evt);
    if (latency !== null) {
      allLatenciesChrono.push(latency);
    }

    const parsedMs = Date.parse(evt.timestamp);
    const evtSec = Number.isNaN(parsedMs) ? endSec : Math.floor(parsedMs / 1000);
    if (evtSec >= startSec && evtSec <= endSec) {
      let draft = bucketMap.get(evtSec);
      if (!draft) {
        draft = { total: 0, cleared: 0, flagged: 0, latencies: [] };
        bucketMap.set(evtSec, draft);
      }
      draft.total += 1;
      if (band === 'CLEARED') draft.cleared += 1;
      else draft.flagged += 1;
      if (latency !== null) {
        draft.latencies.push(latency);
      }
    }
  }

  const timeline: OpsBucketPoint[] = [];
  let peakTps = 0;
  let currentTps = 0;

  for (let sec = startSec; sec <= endSec; sec += 1) {
    const draft = bucketMap.get(sec);
    if (!draft) {
      timeline.push({
        label: formatAxisSecond(sec),
        secondEpoch: sec,
        totalEvents: 0,
        clearedEvents: 0,
        flaggedEvents: 0,
        p50Ms: 0,
        p95Ms: 0,
        p99Ms: 0,
      });
      continue;
    }

    if (draft.total > peakTps) peakTps = draft.total;
    if (sec === endSec) currentTps = draft.total;

    const sortedLat = [...draft.latencies].sort((a, b) => a - b);
    timeline.push({
      label: formatAxisSecond(sec),
      secondEpoch: sec,
      totalEvents: draft.total,
      clearedEvents: draft.cleared,
      flaggedEvents: draft.flagged,
      p50Ms: computeNearestRankPercentile(sortedLat, 0.5),
      p95Ms: computeNearestRankPercentile(sortedLat, 0.95),
      p99Ms: computeNearestRankPercentile(sortedLat, 0.99),
    });
  }

  const sortedAll = [...allLatenciesChrono].sort((a, b) => a - b);
  let sumLat = 0;
  let compliantCount = 0;

  // Build 6 clear SLA-aligned histogram bins (`<= 12ms` green/cyan vs `> 12ms` rose breach):
  const binCounts = [0, 0, 0, 0, 0, 0];
  for (const lat of sortedAll) {
    sumLat += lat;
    if (lat <= SLA_LATENCY_BUDGET_MS) compliantCount += 1;

    if (lat < 2) binCounts[0] = (binCounts[0] ?? 0) + 1;
    else if (lat < 4) binCounts[1] = (binCounts[1] ?? 0) + 1;
    else if (lat < 6) binCounts[2] = (binCounts[2] ?? 0) + 1;
    else if (lat < 8) binCounts[3] = (binCounts[3] ?? 0) + 1;
    else if (lat <= 12) binCounts[4] = (binCounts[4] ?? 0) + 1;
    else binCounts[5] = (binCounts[5] ?? 0) + 1;
  }

  const histogram: readonly LatencyHistogramBin[] = [
    { label: '0-2ms', count: binCounts[0] ?? 0, isBreachBin: false },
    { label: '2-4ms', count: binCounts[1] ?? 0, isBreachBin: false },
    { label: '4-6ms', count: binCounts[2] ?? 0, isBreachBin: false },
    { label: '6-8ms', count: binCounts[3] ?? 0, isBreachBin: false },
    { label: '8-12ms', count: binCounts[4] ?? 0, isBreachBin: false },
    { label: '>12ms SLA', count: binCounts[5] ?? 0, isBreachBin: true },
  ];

  const sampleCount = sortedAll.length;
  const meanMs = sampleCount > 0 ? Math.round((sumLat / sampleCount) * 1000) / 1000 : 0;
  const slaCompliancePct =
    sampleCount > 0 ? Math.round((compliantCount / sampleCount) * 10000) / 100 : 100;

  return {
    windowSeconds: safeWindow,
    slaBudgetMs: SLA_LATENCY_BUDGET_MS,
    sampleCount,
    currentTps,
    peakTps,
    p50Ms: computeNearestRankPercentile(sortedAll, 0.5),
    p95Ms: computeNearestRankPercentile(sortedAll, 0.95),
    p99Ms: computeNearestRankPercentile(sortedAll, 0.99),
    meanMs,
    ewmaMs: computeChronologicalEwma(allLatenciesChrono),
    slaCompliancePct,
    timeline,
    histogram,
    decisions: {
      clearedCount,
      reviewCount,
      declinedCount,
      totalExposureCents,
    },
  };
}
