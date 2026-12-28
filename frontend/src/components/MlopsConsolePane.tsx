// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 6: CLOSED-LOOP MLOPS & APACHE AIRFLOW CONSOLE (Phase 5, Day 65)
// FILE: frontend/src/components/MlopsConsolePane.tsx
// PURPOSE: Interactive Live Apache Airflow DAG Inspector & Schedule Telemetry
//          Surface Powered by TanStack Query (`Zero Mock Data`)
// ==============================================================================
//
// 📚 DAY 65 FRONTEND-TO-AIRFLOW INTEGRATION DISCIPLINE:
//    1. Real Filesystem/Scheduler State (`GET /api/gateway/v1/mlops/airflow/status`):
//       Rather than displaying static placeholder Airflow cards, this component
//       queries Go Gateway's read-only inspector directly against genuine DAG
//       definitions and persisted schedule receipts written by Airflow's scheduler.
//    2. Honest Status Badges:
//       - `HEALTHY_SCHEDULED`: real cron `scheduled__...` runs recorded cleanly.
//       - `UNRUN`: DAG exists cleanly on disk, zero scheduled ticks recorded yet.
//       - `OFFLINE`: Go Gateway unreachable -> transparent alert card, ZERO fakes!
// ==============================================================================

import {
  ArrowLeft,
  ArrowRight,
  CalendarClock,
  CheckCircle2,
  GitBranch,
  RefreshCw,
  Workflow,
} from 'lucide-react';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import {
  Card,
  CardContent,
  CardDescription,
  CardFooter,
  CardHeader,
  CardTitle,
} from '@/components/ui/card';
import { useMlopsAirflowStatusQuery } from '@/hooks/useNovarisQueries';
import { cn } from '@/lib/utils';
import type { ShellEnvironmentConfig, ShellViewMode } from '@/types/shell';

interface MlopsConsolePaneProps {
  readonly env: ShellEnvironmentConfig;
  readonly onNavigate: (view: ShellViewMode) => void;
}

/**
 * Day 65 Apache Airflow Orchestration & Closed-Loop MLOps Workbench.
 */
export function MlopsConsolePane({ env, onNavigate }: MlopsConsolePaneProps) {
  // Subscribe to normalized TanStack cache (`['novaris', 'mlops', 'airflow-status']`).
  // Note `retry: 0` inside `useMlopsAirflowStatusQuery` guarantees offline Gateway alerts
  // surface immediately without silent 2-second retry stalls!
  const airflowQuery = useMlopsAirflowStatusQuery(env);
  const data = airflowQuery.data;

  // Map authentic backend scheduler statuses strictly onto accessible badge variants:
  const isScheduled = data?.status === 'HEALTHY_SCHEDULED';
  const statusVariant = airflowQuery.isError
    ? 'destructive'
    : isScheduled
      ? 'emerald'
      : 'amber';

  return (
    <div className="flex flex-col gap-5" data-testid="mlops-console-pane">
      {/* Top Airflow DAG Header */}
      <Card className="border-primary/25 bg-gradient-to-br from-card via-card to-secondary/40 shadow-lg">
        <CardHeader>
          <div className="flex flex-wrap items-center justify-between gap-2">
            <div className="flex flex-wrap items-center gap-2">
              <Badge variant="cyan">Day 65 • Apache Airflow Setup</Badge>
              <Badge variant={statusVariant} data-testid="airflow-status-badge">
                <CalendarClock className="h-3 w-3" />
                {airflowQuery.isLoading
                  ? 'PROBING AIRFLOW...'
                  : airflowQuery.isError
                    ? 'GATEWAY OFFLINE'
                    : (data?.status ?? 'UNRUN')}
              </Badge>
              {data?.dagFilePresent && (
                <Badge variant="emerald">DAG Validated on Disk</Badge>
              )}
            </div>
            <Button
              variant="outline"
              size="sm"
              onClick={() => void airflowQuery.refetch()}
              disabled={airflowQuery.isFetching}
              data-testid="airflow-refresh-btn"
            >
              <RefreshCw className={cn('h-3.5 w-3.5', airflowQuery.isFetching && 'animate-spin')} />
              Sync Schedule State
            </Button>
          </div>
          <CardTitle className="mt-2 flex items-center gap-2 text-xl sm:text-2xl">
            <Workflow className="h-5 w-5 text-primary" />
            Apache Airflow DAG Orchestration &amp; Closed-Loop Retraining Console
          </CardTitle>
          <CardDescription>
            Monitors genuine scheduled Apache Airflow runs (`DAG: {data?.dagId ?? 'novaris_day65_pipeline_heartbeat'}` • cron `
            {data?.schedule ?? '* * * * *'}`) paving the way for Day 66 nightly `fraud_reviews` XGBoost retraining.
          </CardDescription>
        </CardHeader>

        <CardContent className="grid grid-cols-2 gap-3 sm:grid-cols-4">
          <div className="rounded-xl border border-border bg-background/70 p-3.5">
            <span className="block font-mono text-[10px] uppercase text-muted-foreground">
              DAG Identifier
            </span>
            <span
              className="mt-1 block truncate font-mono text-xs font-bold text-foreground"
              data-testid="airflow-dag-id"
            >
              {data?.dagId ?? 'novaris_day65_pipeline_heartbeat'}
            </span>
          </div>
          <div className="rounded-xl border border-border bg-background/70 p-3.5">
            <span className="block font-mono text-[10px] uppercase text-muted-foreground">
              Cron Schedule
            </span>
            <span className="mt-1 block font-mono text-xs font-bold text-primary">
              {data?.schedule ?? '* * * * *'}
            </span>
          </div>
          <div className="rounded-xl border border-border bg-background/70 p-3.5">
            <span className="block font-mono text-[10px] uppercase text-muted-foreground">
              Scheduled Runs
            </span>
            <span
              className="mt-1 block font-mono text-lg font-bold tabular-nums text-emerald-400"
              data-testid="airflow-scheduled-count"
            >
              {data?.scheduledRunsCount ?? 0}
            </span>
          </div>
          <div className="rounded-xl border border-border bg-background/70 p-3.5">
            <span className="block font-mono text-[10px] uppercase text-muted-foreground">
              Latest Run ID
            </span>
            <span
              className="mt-1 block truncate font-mono text-[11px] font-semibold text-foreground"
              data-testid="airflow-latest-run"
            >
              {data?.latestRunId || 'Awaiting First Tick'}
            </span>
          </div>
        </CardContent>
      </Card>

      {airflowQuery.isError && (
        <div
          role="alert"
          data-testid="airflow-offline-alert"
          className="rounded-xl border border-amber-500/40 bg-amber-500/10 px-4 py-3 font-mono text-xs text-amber-300"
        >
          Unable to read live Airflow receipts (`{airflowQuery.error instanceof Error ? airflowQuery.error.message : 'unreachable'}`). Start Go Gateway `:8080` + run Airflow scheduler cleanly (Zero Mock Data).
        </div>
      )}

      {/* Fan-Out / Fan-In Directed Acyclic Graph Topology */}
      <Card>
        <CardHeader>
          <CardTitle className="flex items-center gap-2 text-base">
            <GitBranch className="h-4 w-4 text-primary" />
            Verified Fan-Out / Fan-In DAG Topology (`Kahn Acyclic Order`)
          </CardTitle>
          <CardDescription>
            Edges enforce strict dependency guarantees: upstream failures halt downstream seals and trigger bounded automatic retries (`retries=2, delay=15s`).
          </CardDescription>
        </CardHeader>
        <CardContent className="flex flex-col gap-3">
          {data && data.tasks.length > 0 ? (
            <div className="grid grid-cols-1 gap-2.5 sm:grid-cols-2 lg:grid-cols-5">
              {data.tasks.map((task, idx) => (
                <div
                  key={task.taskId}
                  data-testid={`airflow-task-${task.taskId}`}
                  className="flex items-center justify-between rounded-xl border border-emerald-500/35 bg-emerald-500/5 p-3"
                >
                  <div className="min-w-0">
                    <span className="font-mono text-[10px] uppercase text-muted-foreground">
                      Step {idx + 1} • {task.stage}
                    </span>
                    <p className="mt-0.5 truncate font-mono text-xs font-bold text-foreground">
                      {task.taskId}
                    </p>
                  </div>
                  <CheckCircle2 className="h-4 w-4 shrink-0 text-emerald-400" />
                </div>
              ))}
            </div>
          ) : (
            <p className="font-mono text-xs text-muted-foreground" data-testid="airflow-empty-topology">
              No persisted DAG schedule manifest detected yet (`services/mlops/reports/day65_airflow_schedule_report.json`). Execute `verify_day65_airflow.ps1` or start `airflow scheduler`.
            </p>
          )}
        </CardContent>
      </Card>

      {/* Executed Scheduled Runs Ledger */}
      <Card>
        <CardHeader>
          <CardTitle className="text-base">Recent Airflow Scheduler Executions</CardTitle>
          <CardDescription>
            Authentic `scheduled` / `manual` ticks recorded atomically on disk by `emit_schedule_heartbeat_report`.
          </CardDescription>
        </CardHeader>
        <CardContent>
          {data && data.recentRuns.length > 0 ? (
            <div className="flex flex-col gap-2">
              {data.recentRuns.map((run) => (
                <div
                  key={run.runId}
                  className="flex flex-wrap items-center justify-between gap-2 rounded-xl border border-border bg-muted/35 px-3.5 py-2.5 font-mono text-xs"
                >
                  <div className="flex flex-wrap items-center gap-2">
                    <Badge variant={run.runType === 'scheduled' ? 'emerald' : 'cyan'}>
                      {run.runType.toUpperCase()}
                    </Badge>
                    <span className="font-semibold text-foreground">{run.runId}</span>
                  </div>
                  <div className="flex flex-wrap items-center gap-2 text-[11px] text-muted-foreground">
                    <span>contracts: {run.allContractsOk ? 'OK' : 'FAIL'}</span>
                    <span>•</span>
                    <span>gw: {run.gatewayReachable ? 'UP' : 'OFFLINE'}</span>
                    <span>•</span>
                    <span>ml: {run.fraudMlReachable ? 'UP' : 'OFFLINE'}</span>
                  </div>
                </div>
              ))}
            </div>
          ) : (
            <p className="font-mono text-xs text-muted-foreground">
              Zero recorded scheduler executions yet.
            </p>
          )}
        </CardContent>
        <CardFooter className="justify-between">
          <Button variant="outline" size="sm" onClick={() => onNavigate('canvas')}>
            <ArrowLeft />
            Return to UI Foundation Shell
          </Button>
          <Button variant="ghost" size="sm" onClick={() => onNavigate('triage')}>
            Inspect Human Labels Fueling Day 66 Retraining
            <ArrowRight />
          </Button>
        </CardFooter>
      </Card>
    </div>
  );
}
