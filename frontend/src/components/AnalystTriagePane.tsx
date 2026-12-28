// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 5: ANALYST TRIAGE UI & SHAP VISUALIZATION (Phase 5, Day 61)
// FILE: frontend/src/components/AnalystTriagePane.tsx
// PURPOSE: Institutional Flagged REVIEW Queue + Ranked TreeSHAP Explainability
//          Display + Human Verdict Persistence (`CONFIRMED_FRAUD` / `FALSE_POSITIVE`)
// ==============================================================================
//
// 📚 WHY CONNECT DAY 50 TREESHAP + DAY 51 FEAST + DAY 5 SQL `fraud_reviews` HERE?
//    1. Model Transparency (`"Give a human reviewer the exact same explainability
//       the model computes"`):
//       Whenever Fraud-ML flags a `[30, 70)` REVIEW or `[70, 100]` DECLINED payment,
//       this workbench displays BOTH the Apache ECharts diverging SHAP bar chart AND
//       exact human-readable factor attribution rows (`phi_0 + sum(phi_j) == z`),
//       proving mathematically why the score moved from `1.63%` baseline up to `54.6%`.
//    2. Zero-Refresh WebSocket + Gateway API Sync:
//       New flagged arrivals stream automatically over Day 59 WebSockets AND sync cleanly
//       with `GET /api/gateway/v1/triage/queue` and `GET /api/gateway/v1/triage/cases/{id}`.
//    3. Human-in-the-Loop Label Generation (Day 66 Retraining Fuel):
//       Clicking `Confirm Fraud` or `Mark False Positive` persists verified verdicts via
//       `POST /api/gateway/v1/triage/cases/{id}/verdict` cleanly into `fraud_reviews`.
// ==============================================================================

import { useMemo, useState } from 'react';
import {
  AlertTriangle,
  CheckCircle2,
  Database,
  Eye,
  Filter,
  RefreshCw,
  ShieldAlert,
  ShieldCheck,
  Sparkles,
} from 'lucide-react';
import { ShapDriversChart } from '@/components/charts/ShapDriversChart';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from '@/components/ui/card';
import {
  useSeedTriageProbesMutation,
  useSubmitTriageVerdictMutation,
  useTriageCaseDetailQuery,
  useTriageQueueQuery,
} from '@/hooks/useNovarisQueries';
import {
  computeShapAdditivityBreakdown,
  formatTriageUsd,
  mergeStreamAndApiTriageCases,
  type FlaggedTriageCase,
  type TriageDecisionFilter,
  type TriageStatusFilter,
  type TriageVerdictChoice,
} from '@/lib/shapTriage';
import { cn } from '@/lib/utils';
import type { ShellEnvironmentConfig, ShellThemeMode } from '@/types/shell';
import type { UseNovarisWebSocketResult } from '@/types/telemetry';

interface AnalystTriagePaneProps {
  readonly stream: UseNovarisWebSocketResult;
  readonly env: ShellEnvironmentConfig;
  readonly theme: ShellThemeMode;
}

// Maps internal triage verdict & model decision bands to consistent Shadcn semantic badge colors.
function verdictBadgeVariant(
  status: FlaggedTriageCase['status'],
  decision: FlaggedTriageCase['decision'],
): 'amber' | 'destructive' | 'emerald' {
  // Resolved fraud stays rose/destructive; cleared false positives turn emerald/green for analyst clarity.
  if (status === 'CONFIRMED_FRAUD') return 'destructive';
  if (status === 'FALSE_POSITIVE') return 'emerald';
  // Pending cases use amber for uncertain [30, 70) REVIEW band and destructive red for >= 70 DECLINED.
  return decision === 'DECLINED' ? 'destructive' : 'amber';
}

export function AnalystTriagePane({ stream, env, theme }: AnalystTriagePaneProps) {
  // Day 64 TanStack Query server-state hooks (replaces manual fetch + useEffect loops cleanly):
  const queueQuery = useTriageQueueQuery(env);
  const seedProbesMutation = useSeedTriageProbesMutation(env);
  const submitVerdictMutation = useSubmitTriageVerdictMutation(env);
  const apiCases = useMemo(() => queueQuery.data ?? [], [queueQuery.data]);

  // Active transaction ID highlighted in the right-hand TreeSHAP inspector pane.
  const [selectedTxId, setSelectedTxId] = useState<string | null>(null);
  // Filter states for status tabs (`ALL`/`PENDING`/`RESOLVED`) and risk band (`REVIEW`/`DECLINED`).
  const [statusFilter, setStatusFilter] = useState<TriageStatusFilter>('ALL');
  const [decisionFilter, setDecisionFilter] = useState<TriageDecisionFilter>('ALL');
  // Toggle SHAP X-axis bars between additive log-odds (`phi_j`) and probability points (`pp`).
  const [shapMetricMode, setShapMetricMode] = useState<'log_odds' | 'probability'>('log_odds');
  // Compliance rationale input sent alongside `CONFIRMED_FRAUD` or `FALSE_POSITIVE` verdict.
  const [analystNotes, setAnalystNotes] = useState<string>('');
  const [actionBanner, setActionBanner] = useState<string | null>(null);
  const [mutationError, setMutationError] = useState<string | null>(null);

  const isLoadingQueue = queueQuery.isFetching || seedProbesMutation.isPending;
  const isSubmittingVerdict = submitVerdictMutation.isPending;
  const actionError =
    mutationError ?? (queueQuery.error instanceof Error ? queueQuery.error.message : null);

  // Merge live WebSocket REVIEW/DECLINED telemetry packets with persisted Gateway queue rows:
  const mergedCases = useMemo(
    () => mergeStreamAndApiTriageCases(apiCases, stream.events),
    [apiCases, stream.events],
  );

  // Apply analyst queue filter tabs (`ALL` / `PENDING` / `RESOLVED` + `REVIEW` / `DECLINED`):
  const filteredCases = useMemo(
    () =>
      mergedCases.filter((c) => {
        if (statusFilter === 'PENDING' && c.status !== 'PENDING') return false;
        if (statusFilter === 'RESOLVED' && c.status === 'PENDING') return false;
        if (
          (statusFilter === 'CONFIRMED_FRAUD' || statusFilter === 'FALSE_POSITIVE') &&
          c.status !== statusFilter
        ) {
          return false;
        }
        if (decisionFilter !== 'ALL' && c.decision !== decisionFilter) return false;
        return true;
      }),
    [mergedCases, statusFilter, decisionFilter],
  );

  const baseActiveCase = useMemo(
    () =>
      (selectedTxId && filteredCases.find((c) => c.transactionId === selectedTxId)) ||
      filteredCases[0] ||
      null,
    [filteredCases, selectedTxId],
  );

  // On-demand TanStack detail hydration when a streaming case omits SHAP factors:
  const detailQuery = useTriageCaseDetailQuery(
    env,
    baseActiveCase?.transactionId ?? null,
    Boolean(baseActiveCase && baseActiveCase.explanationFactors.length === 0),
  );
  const hydratedDetail = detailQuery.data ?? null;

  // Auto-select newest visible case and overlay richer `/v1/triage/cases/{id}` drivers if present:
  const activeCase = useMemo(() => {
    if (!baseActiveCase) return null;
    if (
      hydratedDetail &&
      hydratedDetail.transactionId === baseActiveCase.transactionId &&
      hydratedDetail.explanationFactors.length >= baseActiveCase.explanationFactors.length
    ) {
      return {
        ...baseActiveCase,
        explanationFactors: hydratedDetail.explanationFactors,
        shapBaseValue: hydratedDetail.shapBaseValue,
        shapBaselineRiskPct: hydratedDetail.shapBaselineRiskPct,
        explanationSummary: hydratedDetail.explanationSummary,
      };
    }
    return baseActiveCase;
  }, [baseActiveCase, hydratedDetail]);

  // Compute live operational triage counters (Pending, REVIEW [30, 70), Confirmed, False Positive).
  const queueCounts = useMemo(() => {
    let pending = 0;
    let confirmed = 0;
    let falsePositive = 0;
    let reviewBand = 0;
    for (const c of mergedCases) {
      if (c.status === 'CONFIRMED_FRAUD') confirmed++;
      else if (c.status === 'FALSE_POSITIVE') falsePositive++;
      else pending++;
      if (c.decision === 'REVIEW') reviewBand++;
    }
    return {
      total: mergedCases.length,
      pending,
      confirmed,
      falsePositive,
      reviewBand,
    };
  }, [mergedCases]);

  // Synchronizes flagged queue state from Go Gateway HTTP API cleanly via TanStack Query.
  async function fetchQueue(): Promise<void> {
    setMutationError(null);
    await queueQuery.refetch();
  }

  // Seeds realistic REVIEW + DECLINED TreeSHAP cases via Gateway `POST /v1/triage/probe` (zero client mocks).
  async function handleSeedDiagnosticProbes(): Promise<void> {
    setMutationError(null);
    setActionBanner(null);
    try {
      const seeded = await seedProbesMutation.mutateAsync();
      if (seeded.length > 0) {
        setSelectedTxId(seeded[0]?.transactionId ?? null);
        setActionBanner(
          `Seeded ${seeded.length} TreeSHAP diagnostic triage cases (REVIEW + DECLINED).`,
        );
      }
    } catch (err) {
      setMutationError(err instanceof Error ? err.message : 'Failed seeding triage probes');
    }
  }

  // Dispatches verified human label (`CONFIRMED_FRAUD` or `FALSE_POSITIVE`) to Gateway + `fraud_reviews` SQL.
  async function handleSubmitVerdict(verdict: TriageVerdictChoice): Promise<void> {
    if (!activeCase) return;
    setMutationError(null);
    setActionBanner(null);

    try {
      const updated = await submitVerdictMutation.mutateAsync({
        transactionId: activeCase.transactionId,
        verdict,
        analystId: 'analyst-novaris-day64',
        notes: analystNotes.trim() || 'Triaged interactively via Day 64 SHAP Workbench',
      });
      setAnalystNotes('');
      setActionBanner(
        `Saved ${updated.status} verdict for ${updated.transactionId} -> fraud_reviews audit ready.`,
      );
    } catch (err) {
      setMutationError(err instanceof Error ? err.message : 'Failed saving analyst verdict');
    }
  }

  // Derive Shapley Local Accuracy breakdown (`phi_0 + sum(phi_j) == final_margin_z`) for active case.
  const shapBreakdown = useMemo(() => {
    if (!activeCase) return null;
    return computeShapAdditivityBreakdown(
      activeCase.explanationFactors,
      activeCase.shapBaseValue,
      activeCase.shapBaselineRiskPct,
    );
  }, [activeCase]);

  return (
    <section className="flex flex-col gap-5" data-testid="analyst-triage-pane">
      {/* 1. Workbench Top Hero + Action Strip */}
      <Card className="border-amber-500/30 bg-gradient-to-br from-card via-card to-amber-500/5">
        <CardHeader className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
          <div>
            <div className="flex flex-wrap items-center gap-2">
              <Badge variant="amber">Day 61 • Analyst SHAP Triage</Badge>
              <Badge variant="cyan" data-testid="triage-tanstack-badge">
                Day 64 • TanStack Cache Synced
              </Badge>
              <Badge variant="outline" className="font-mono">
                Lundberg Exact TreeSHAP + Feast Parity
              </Badge>
            </div>
            <CardTitle className="mt-2 text-xl font-bold tracking-tight">
              Explainable Fraud Triage Queue &amp; Risk Factor Workbench
            </CardTitle>
            <CardDescription className="mt-1">
              Inspect borderline <code className="font-mono text-amber-400">REVIEW</code> and blocked{' '}
              <code className="font-mono text-rose-400">DECLINED</code> transactions with exact
              additive Shapley feature drivers computed by NOVARIS&apos;s Fraud AI engine.
            </CardDescription>
          </div>

            {/* Live Queue Action Controls: HTTP Sync + Zero-Mock TreeSHAP Probe Seeder */}
            <div className="flex flex-wrap items-center gap-2">
            <Button
              variant="outline"
              size="sm"
              onClick={() => void fetchQueue()}
              disabled={isLoadingQueue}
              data-testid="triage-refresh-btn"
            >
              <RefreshCw className={cn('h-3.5 w-3.5', isLoadingQueue && 'animate-spin')} />
              Refresh Queue
            </Button>
            <Button
              variant="default"
              size="sm"
              onClick={() => void handleSeedDiagnosticProbes()}
              disabled={isLoadingQueue}
              data-testid="triage-probe-btn"
            >
              <Sparkles className="h-3.5 w-3.5" />
              Seed SHAP Review Probes
            </Button>
          </div>
        </CardHeader>

        {/* 4 Live Queue Counters (`tabular-nums` prevents horizontal layout jitter during updates) */}
        <CardContent className="grid grid-cols-2 gap-3 pt-0 sm:grid-cols-4">
          <div className="rounded-xl border border-border bg-muted/40 p-3">
            <p className="font-mono text-[10px] uppercase text-muted-foreground">Pending Triage</p>
            <p
              className="mt-1 font-mono text-xl font-bold tabular-nums text-amber-400"
              data-testid="triage-pending-count"
            >
              {queueCounts.pending}
            </p>
          </div>
          <div className="rounded-xl border border-border bg-muted/40 p-3">
            <p className="font-mono text-[10px] uppercase text-muted-foreground">REVIEW [30, 70)</p>
            <p className="mt-1 font-mono text-xl font-bold tabular-nums text-cyan-400">
              {queueCounts.reviewBand}
            </p>
          </div>
          <div className="rounded-xl border border-border bg-muted/40 p-3">
            <p className="font-mono text-[10px] uppercase text-muted-foreground">Confirmed Fraud</p>
            <p
              className="mt-1 font-mono text-xl font-bold tabular-nums text-rose-400"
              data-testid="triage-confirmed-count"
            >
              {queueCounts.confirmed}
            </p>
          </div>
          <div className="rounded-xl border border-border bg-muted/40 p-3">
            <p className="font-mono text-[10px] uppercase text-muted-foreground">
              False Positives Cleared
            </p>
            <p
              className="mt-1 font-mono text-xl font-bold tabular-nums text-emerald-400"
              data-testid="triage-fp-count"
            >
              {queueCounts.falsePositive}
            </p>
          </div>
        </CardContent>
      </Card>

      {/* Conditional feedback banners: emerald on verdict/probe success, amber on offline fallback */}
      {actionBanner && (
        <div
          role="status"
          className="flex items-center gap-2 rounded-xl border border-emerald-500/40 bg-emerald-500/10 px-4 py-2.5 text-xs font-medium text-emerald-400"
          data-testid="triage-action-banner"
        >
          <CheckCircle2 className="h-4 w-4 shrink-0" />
          <span>{actionBanner}</span>
        </div>
      )}

      {actionError && (
        <div
          role="alert"
          className="flex items-center gap-2 rounded-xl border border-amber-500/40 bg-amber-500/10 px-4 py-2.5 text-xs font-medium text-amber-400"
          data-testid="triage-offline-notice"
        >
          <AlertTriangle className="h-4 w-4 shrink-0" />
          <span>Backend notice: {actionError} (live WebSocket flagged events still stream cleanly).</span>
        </div>
      )}

      {/* 2. Dual-Pane Triage Workbench: Left Flagged Queue | Right TreeSHAP Deep Inspection */}
      <div className="grid grid-cols-1 gap-5 lg:grid-cols-12">
        {/* LEFT PANE: Flagged Transaction Review Queue (`5 cols`) */}
        <Card className="lg:col-span-5">
          <CardHeader className="pb-3">
            <div className="flex items-center justify-between">
              <CardTitle className="flex items-center gap-2 text-base">
                <Filter className="h-4 w-4 text-primary" />
                Flagged Case Queue ({filteredCases.length})
              </CardTitle>
              <Badge variant="outline" className="font-mono text-[10px]">
                WS + HTTP Sync
              </Badge>
            </div>

            {/* Filter Pill Controls */}
            <div className="mt-2 flex flex-wrap gap-1.5" role="group" aria-label="Status filters">
              {(['ALL', 'PENDING', 'RESOLVED'] as const).map((st) => (
                <button
                  key={st}
                  type="button"
                  onClick={() => setStatusFilter(st)}
                  data-testid={`triage-filter-${st.toLowerCase()}`}
                  className={cn(
                    'cursor-pointer rounded-lg border px-2.5 py-1 font-mono text-[11px] font-semibold transition-colors',
                    statusFilter === st
                      ? 'border-primary bg-primary/15 text-primary'
                      : 'border-border bg-muted/40 text-muted-foreground hover:text-foreground',
                  )}
                >
                  {st}
                </button>
              ))}
              {(['ALL', 'REVIEW', 'DECLINED'] as const).map((dec) => (
                <button
                  key={`dec-${dec}`}
                  type="button"
                  onClick={() => setDecisionFilter(dec)}
                  data-testid={`triage-band-${dec.toLowerCase()}`}
                  className={cn(
                    'cursor-pointer rounded-lg border px-2.5 py-1 font-mono text-[11px] font-semibold transition-colors',
                    decisionFilter === dec
                      ? 'border-amber-400 bg-amber-400/15 text-amber-400'
                      : 'border-border bg-muted/40 text-muted-foreground hover:text-foreground',
                  )}
                >
                  {dec === 'ALL' ? 'All Bands' : dec}
                </button>
              ))}
            </div>
          </CardHeader>

            {/* Scrollable Case Card Feed (`max-h-[580px]`): shows honest zero-mock empty message when empty */}
            <CardContent className="flex max-h-[580px] flex-col gap-2.5 overflow-y-auto pt-0">
            {filteredCases.length === 0 ? (
              <div
                className="rounded-xl border border-dashed border-border p-6 text-center text-xs text-muted-foreground"
                data-testid="triage-empty-queue"
              >
                <p className="font-semibold text-foreground">No flagged cases match active filters.</p>
                <p className="mt-1">
                  Zero mock data active. Click <strong>Seed SHAP Review Probes</strong> or stream a{' '}
                  <code>REVIEW</code> checkout over WebSockets to inspect live TreeSHAP factors.
                </p>
              </div>
            ) : (
              filteredCases.map((item) => {
                const isSelected = activeCase?.transactionId === item.transactionId;
                return (
                  <button
                    key={item.transactionId}
                    type="button"
                    onClick={() => setSelectedTxId(item.transactionId)}
                    data-testid={`triage-case-row-${item.transactionId}`}
                    className={cn(
                      'w-full cursor-pointer rounded-xl border p-3 text-left transition-all',
                      isSelected
                        ? 'border-primary bg-primary/10 ring-1 ring-primary/40'
                        : 'border-border bg-card/60 hover:border-primary/40 hover:bg-muted/30',
                    )}
                  >
                    <div className="flex items-start justify-between gap-2">
                      <div>
                        <p className="font-mono text-xs font-bold text-foreground">
                          {item.transactionId}
                        </p>
                        <p className="mt-0.5 text-[11px] text-muted-foreground">
                          {item.merchantId} • {formatTriageUsd(item.amountCents)}
                        </p>
                      </div>
                      <Badge variant={verdictBadgeVariant(item.status, item.decision)}>
                        {item.status === 'PENDING' ? item.decision : item.status}
                      </Badge>
                    </div>

                    {/* Risk Score Probability Bar (Rose >= 70% DECLINED vs Amber [30%, 70%) REVIEW) */}
                    <div className="mt-2.5 flex items-center justify-between gap-2">
                      <div className="flex-1">
                        <div className="h-1.5 w-full overflow-hidden rounded-full bg-muted">
                          <div
                            className={cn(
                              'h-full rounded-full transition-all',
                              item.riskScore >= 70 ? 'bg-rose-500' : 'bg-amber-400',
                            )}
                            style={{ width: `${Math.min(100, Math.max(4, item.riskScore))}%` }}
                          />
                        </div>
                      </div>
                      <span className="font-mono text-[11px] font-bold tabular-nums text-foreground">
                        {item.riskScore.toFixed(1)}%
                      </span>
                      <span className="font-mono text-[10px] text-muted-foreground">
                        {item.explanationFactors.length} SHAP
                      </span>
                    </div>
                  </button>
                );
              })
            )}
          </CardContent>
        </Card>

        {/* RIGHT PANE: Selected Case TreeSHAP Attribution Inspector & Verdict Dispatch (`7 cols`) */}
        <Card className="lg:col-span-7">
          {!activeCase || !shapBreakdown ? (
            <CardContent className="flex min-h-[420px] flex-col items-center justify-center p-8 text-center">
              <Eye className="h-8 w-8 text-muted-foreground/60" />
              <p className="mt-3 text-sm font-semibold text-foreground">
                Select any flagged case to inspect its TreeSHAP explanation
              </p>
              <p className="mt-1 max-w-md text-xs text-muted-foreground">
                Every risk score decomposes additively into feature-level log-odds pushes (
                <code>phi_0 + sum(phi_j) == model_margin</code>) so analysts see exact risk drivers.
              </p>
            </CardContent>
          ) : (
            <>
              <CardHeader className="pb-3">
                <div className="flex flex-wrap items-start justify-between gap-3">
                  <div>
                    <div className="flex flex-wrap items-center gap-2">
                      <Badge variant={verdictBadgeVariant(activeCase.status, activeCase.decision)}>
                        {activeCase.decision} • Score {activeCase.riskScore.toFixed(2)}%
                      </Badge>
                      <Badge variant="outline" className="font-mono text-[10px]">
                        Source: {activeCase.fraudSource}
                      </Badge>
                      {activeCase.feastHydrated && (
                        <Badge variant="cyan" className="font-mono text-[10px]">
                          <Database className="h-3 w-3" /> Feast 37D Parity
                        </Badge>
                      )}
                    </div>
                    <CardTitle className="mt-2 font-mono text-base" data-testid="triage-active-txid">
                      {activeCase.transactionId}
                    </CardTitle>
                    <CardDescription className="mt-1" data-testid="triage-active-summary">
                      {activeCase.explanationSummary}
                    </CardDescription>
                  </div>

                  {/* Toggle SHAP X-axis units cleanly (`Log-Odds phi_j` vs `Prob Delta pp`) without re-fetching */}
                  <div className="inline-flex rounded-lg border border-border bg-muted/50 p-0.5">
                    <button
                      type="button"
                      onClick={() => setShapMetricMode('log_odds')}
                      data-testid="shap-unit-logodds"
                      className={cn(
                        'cursor-pointer rounded-md px-2.5 py-1 font-mono text-[11px] font-semibold',
                        shapMetricMode === 'log_odds'
                          ? 'bg-primary text-primary-foreground'
                          : 'text-muted-foreground hover:text-foreground',
                      )}
                    >
                      Log-Odds (φⱼ)
                    </button>
                    <button
                      type="button"
                      onClick={() => setShapMetricMode('probability')}
                      data-testid="shap-unit-pp"
                      className={cn(
                        'cursor-pointer rounded-md px-2.5 py-1 font-mono text-[11px] font-semibold',
                        shapMetricMode === 'probability'
                          ? 'bg-primary text-primary-foreground'
                          : 'text-muted-foreground hover:text-foreground',
                      )}
                    >
                      Prob Delta (pp)
                    </button>
                  </div>
                </div>
              </CardHeader>

              <CardContent className="flex flex-col gap-4 pt-0">
                {/* Shapley Local Accuracy Additivity Reconciliation Strip (`phi_0 + sum(phi_j) == Final Margin z`) */}
                <div className="grid grid-cols-2 gap-2.5 rounded-xl border border-border bg-muted/35 p-3 font-mono text-xs sm:grid-cols-4">
                  <div>
                    <p className="text-[10px] uppercase text-muted-foreground">Baseline φ₀</p>
                    <p className="mt-0.5 font-bold tabular-nums text-foreground">
                      {shapBreakdown.baseLogOdds.toFixed(2)} ({shapBreakdown.baselineRiskPct.toFixed(2)}%)
                    </p>
                  </div>
                  <div>
                    <p className="text-[10px] uppercase text-muted-foreground">Σ SHAP Forces</p>
                    <p
                      className={cn(
                        'mt-0.5 font-bold tabular-nums',
                        shapBreakdown.sumFactorLogOdds >= 0 ? 'text-rose-400' : 'text-emerald-400',
                      )}
                      data-testid="shap-sum-logodds"
                    >
                      {shapBreakdown.sumFactorLogOdds >= 0 ? '+' : ''}
                      {shapBreakdown.sumFactorLogOdds.toFixed(3)}
                    </p>
                  </div>
                  <div>
                    <p className="text-[10px] uppercase text-muted-foreground">Final Margin z</p>
                    <p className="mt-0.5 font-bold tabular-nums text-cyan-400">
                      {shapBreakdown.reconciledLogOdds.toFixed(3)}
                    </p>
                  </div>
                  <div>
                    <p className="text-[10px] uppercase text-muted-foreground">Net Risk Shift</p>
                    <p className="mt-0.5 font-bold tabular-nums text-amber-400">
                      {shapBreakdown.netProbabilityDeltaPct >= 0 ? '+' : ''}
                      {shapBreakdown.netProbabilityDeltaPct.toFixed(2)} pp
                    </p>
                  </div>
                </div>

                {/* Diverging Apache ECharts SHAP Canvas (reuses Day 60 tree-shaken EChartCanvas cleanly) */}
                {shapBreakdown.rankedFactors.length > 0 ? (
                  <div className="rounded-xl border border-border bg-card/50 p-3">
                    <div className="mb-1 flex items-center justify-between text-xs">
                      <span className="font-semibold text-foreground">
                        Top TreeSHAP Feature Drivers (Red = Risk-Increasing, Green = Risk-Reducing)
                      </span>
                      <span className="font-mono text-[11px] text-muted-foreground">
                        {shapBreakdown.rankedFactors.length} ranked factors
                      </span>
                    </div>
                    <ShapDriversChart
                      factors={shapBreakdown.rankedFactors}
                      theme={theme}
                      metricMode={shapMetricMode}
                    />
                  </div>
                ) : (
                  <div className="rounded-xl border border-dashed border-border p-4 text-xs text-muted-foreground">
                    SHAP driver breakdown pending hydration or rule-fallback override (
                    {activeCase.fallbackRules.join(', ') || 'deterministic threshold'}).
                  </div>
                )}

                {/* Ranked Tabular Regulatory Factor Breakdown (supports compliance exports & keyboard audit) */}
                {shapBreakdown.rankedFactors.length > 0 && (
                  <div className="overflow-x-auto rounded-xl border border-border">
                    <table className="w-full text-left text-xs">
                      <thead className="bg-muted/60 font-mono text-[10px] uppercase text-muted-foreground">
                        <tr>
                          <th className="px-3 py-2">Feature</th>
                          <th className="px-3 py-2">Regulatory Driver</th>
                          <th className="px-3 py-2 text-right">Value</th>
                          <th className="px-3 py-2 text-right">φⱼ (Log-Odds)</th>
                          <th className="px-3 py-2 text-right">Prob Δ (pp)</th>
                          <th className="px-3 py-2 text-right">Share</th>
                        </tr>
                      </thead>
                      <tbody className="divide-y divide-border font-mono text-[11px]">
                        {/* Render sorted SHAP attributions with sign-colored log-odds and probability shifts */}
                        {shapBreakdown.rankedFactors.map((f) => {
                          const isUp = f.shap_log_odds >= 0;
                          return (
                            <tr
                              key={f.feature}
                              data-testid="shap-factor-row"
                              className="hover:bg-muted/30"
                            >
                              <td className="px-3 py-2 font-bold text-foreground">{f.feature}</td>
                              <td className="px-3 py-2 font-sans text-muted-foreground">
                                {f.human_label}
                              </td>
                              <td className="px-3 py-2 text-right tabular-nums text-foreground">
                                {f.feature_value.toFixed(2)}
                              </td>
                              <td
                                className={cn(
                                  'px-3 py-2 text-right font-semibold tabular-nums',
                                  isUp ? 'text-rose-400' : 'text-emerald-400',
                                )}
                              >
                                {isUp ? '+' : ''}
                                {f.shap_log_odds.toFixed(3)}
                              </td>
                              <td
                                className={cn(
                                  'px-3 py-2 text-right font-semibold tabular-nums',
                                  f.probability_delta_pct >= 0
                                    ? 'text-rose-400'
                                    : 'text-emerald-400',
                                )}
                              >
                                {f.probability_delta_pct >= 0 ? '+' : ''}
                                {f.probability_delta_pct.toFixed(2)} pp
                              </td>
                              <td className="px-3 py-2 text-right tabular-nums text-muted-foreground">
                                {f.abs_importance_share_pct.toFixed(1)}%
                              </td>
                            </tr>
                          );
                        })}
                      </tbody>
                    </table>
                  </div>
                )}

                {/* Analyst Verdict Persistence Form (`fraud_reviews` SQL -> Day 66 Nightly Airflow Retraining Labels) */}
                <div className="rounded-xl border border-border bg-muted/30 p-3.5">
                  <div className="flex flex-wrap items-center justify-between gap-2">
                    <span className="text-xs font-semibold text-foreground">
                      Analyst Final Determination (`fraud_reviews` Label Persistence)
                    </span>
                    <span className="font-mono text-[10px] text-muted-foreground">
                      Status: {activeCase.status}
                    </span>
                  </div>

                  <div className="mt-2.5 flex flex-col gap-2.5 sm:flex-row">
                    <input
                      type="text"
                      value={analystNotes}
                      onChange={(e) => setAnalystNotes(e.target.value)}
                      placeholder="Optional compliance rationale (saved to fraud_reviews audit log)..."
                      aria-label="Analyst determination notes"
                      data-testid="triage-notes-input"
                      className="flex-1 rounded-lg border border-border bg-background px-3 py-1.5 text-xs text-foreground placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
                    />
                    <div className="flex items-center gap-2">
                      <Button
                        variant="destructive"
                        size="sm"
                        disabled={isSubmittingVerdict}
                        onClick={() => void handleSubmitVerdict('CONFIRMED_FRAUD')}
                        data-testid="triage-confirm-fraud-btn"
                      >
                        <ShieldAlert className="h-3.5 w-3.5" />
                        Confirm Fraud
                      </Button>
                      <Button
                        variant="outline"
                        size="sm"
                        disabled={isSubmittingVerdict}
                        onClick={() => void handleSubmitVerdict('FALSE_POSITIVE')}
                        data-testid="triage-false-positive-btn"
                        className="border-emerald-500/40 text-emerald-400 hover:bg-emerald-500/10"
                      >
                        <ShieldCheck className="h-3.5 w-3.5" />
                        Mark False Positive
                      </Button>
                    </div>
                  </div>
                </div>
              </CardContent>
            </>
          )}
        </Card>
      </div>

      {/* 3. Spaced Recall Footer Card (`Curriculum Spec: Revisit Days 50-51 SHAP & Feast`) */}
      <Card className="border-violet-500/30 bg-violet-500/5" data-testid="triage-spaced-recall">
        <CardHeader className="pb-2">
          <div className="flex items-center gap-2">
            <Badge variant="outline" className="border-violet-400/50 text-violet-300">
              Spaced Recall • Days 50–51
            </Badge>
            <CardTitle className="text-sm font-semibold">
              Why Feast Feature Parity + Exact TreeSHAP Make Triage Trustworthy
            </CardTitle>
          </div>
        </CardHeader>
        {/* Two-column synthesis reinforcing Feast skew-elimination & local Shapley attribution math */}
        <CardContent className="grid grid-cols-1 gap-3 pt-0 text-xs text-muted-foreground md:grid-cols-2">
          <div className="rounded-lg border border-border bg-card/50 p-3">
            <p className="font-semibold text-foreground">
              1. What Feast solves that a plain Python function cannot:
            </p>
            <p className="mt-1">
              Canonical Feast (`FeatureView` + Point-in-Time `AS-OF` join + online Redis cache)
              eliminates training-serving skew cleanly (`max_abs_diff = 0.0`) by ensuring the exact
              feature definitions scored at millisecond runtime match historical batch training rows.
            </p>
          </div>
          <div className="rounded-lg border border-border bg-card/50 p-3">
            <p className="font-semibold text-foreground">
              2. What a SHAP value actually represents for one prediction:
            </p>
            <p className="mt-1">
              Each Shapley attribution φⱼ(x) measures feature j&apos;s exact game-theoretic marginal
              contribution across all tree coalitions moving this specific payment&apos;s log-odds
              away from global baseline φ₀ so φ₀ + ∑ φⱼ = z.
            </p>
          </div>
        </CardContent>
      </Card>
    </section>
  );
}
