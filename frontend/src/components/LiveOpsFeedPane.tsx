// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 5: REAL-TIME LIVE OPS WEBSOCKET FEED VIEW (Phase 5, Day 59)
// FILE: frontend/src/components/LiveOpsFeedPane.tsx
// PURPOSE: Full-Duplex Zero-Refresh Payment & Fraud Decision Event Stream UI
// ==============================================================================
//
// 📚 FINTECH REAL-TIME DASHBOARD ENGINEERING PRINCIPLES APPLIED HERE:
//    1. `tabular-nums` (Fixed Digit Advance Widths):
//       As real-time USD amounts (`$185.00 -> $8,900.00`), timestamps, and seq #
//       stream rapidly, `tabular-nums` locks numeric characters 0–9 to equal
//       pixel widths so table columns never quiver or trigger layout reflow!
//    2. Explicit Separation of Real Payments vs Diagnostic Probes (`isProbe`):
//       Keeping `Zero Mock Data` discipline intact: empty streams render ZERO
//       synthetic rows, while optional backend probes (`POST /v1/ws/probe` or
//       `client.emit_probe`) carry explicit `WS_PROBE` pills so analysts never
//       confuse a live test pulse with authentic settled cardholder revenue.
//    3. Dynamic WAI-ARIA `aria-live` Severity Routing:
//       - Settled/Review payments announce politely (`aria-live="polite"`) after
//         active screen-reader speech finishes.
//       - Blocked `DECLINED` fraud events escalate to `aria-live="assertive"` so
//         operators using assistive technology hear critical blocks immediately.
// ==============================================================================

import {
  Activity,
  AlertTriangle,
  CheckCircle2,
  Flame,
  PauseCircle,
  Radio,
  RefreshCw,
  ShieldAlert,
  Trash2,
  Zap,
} from 'lucide-react';
import { OpsChartsDeck } from '@/components/charts/OpsChartsDeck';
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
import { Separator } from '@/components/ui/separator';
import { getShellEnvironmentConfig } from '@/config/environment';
import { useOpsMetricsQuery } from '@/hooks/useNovarisQueries';
import { effectiveEventLatencyMs } from '@/lib/opsMetrics';
import { cn } from '@/lib/utils';
import type { ShellEnvironmentConfig, ShellThemeMode } from '@/types/shell';
import type {
  LiveTelemetryEvent,
  UseNovarisWebSocketResult,
  WsConnectionState,
} from '@/types/telemetry';

interface LiveOpsFeedPaneProps {
  readonly stream: UseNovarisWebSocketResult;
  readonly env?: ShellEnvironmentConfig;
  readonly theme?: ShellThemeMode;
}

function connectionBadgeVariant(
  state: WsConnectionState,
): 'emerald' | 'amber' | 'cyan' | 'destructive' | 'outline' {
  switch (state) {
    case 'connected':
      return 'emerald';
    case 'connecting':
    case 'reconnecting':
      return 'amber';
    case 'error':
      return 'destructive';
    default:
      return 'outline';
  }
}

function connectionLabel(state: WsConnectionState, attempt: number): string {
  switch (state) {
    case 'connected':
      return 'CONNECTED • FULL-DUPLEX PUSH ACTIVE';
    case 'connecting':
      return 'HANDSHAKE IN PROGRESS (HTTP 101)...';
    case 'reconnecting':
      return `RECONNECTING (BACKOFF ATTEMPT #${attempt})`;
    case 'error':
      return 'WS TRANSPORT ERROR';
    default:
      return 'PAUSED BY OPERATOR';
  }
}

function decisionVariant(
  decision: string | undefined,
  status: string,
): 'emerald' | 'amber' | 'destructive' | 'outline' {
  const upper = (decision || status).toUpperCase();
  if (upper === 'DECLINED') return 'destructive';
  if (upper === 'REVIEW') return 'amber';
  if (upper === 'CLEARED' || upper === 'SETTLED' || upper === 'INITIATED') return 'emerald';
  return 'outline';
}

function formatUsd(amountCents: number): string {
  return new Intl.NumberFormat('en-US', {
    style: 'currency',
    currency: 'USD',
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  }).format(amountCents / 100);
}

function formatUtcTime(iso: string): string {
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return iso;
  return d.toISOString().slice(11, 23) + 'Z';
}

function buildAccessibleStatusSummary(events: readonly LiveTelemetryEvent[]): string {
  const latest = events[0];
  if (!latest) return 'WebSocket live feed active, waiting for backend events.';
  const label = latest.fraudDecision || latest.status;
  return `Sequence ${latest.sequence}: ${latest.merchantId} ${formatUsd(latest.amountCents)} verdict ${label}.`;
}

/**
 * Day 59 Real-Time Operations Console panel displaying live Go Gateway payments
 * and fraud verdicts pushed instantaneously via RFC 6455 WebSockets (`Zero Mock Data`).
 */
export function LiveOpsFeedPane({ stream, env, theme = 'dark' }: LiveOpsFeedPaneProps) {
  const resolvedEnv = env ?? getShellEnvironmentConfig();
  const serverOpsQuery = useOpsMetricsQuery(resolvedEnv);
  const serverMetrics = serverOpsQuery.data;

  const {
    resolvedWsUrl,
    connectionState,
    reconnectAttempt,
    lastError,
    session,
    events,
    totalEventsReceived,
    sendPing,
    emitBackendProbe,
    emitProbeBurst,
    reconnect,
    disconnect,
    clearEvents,
  } = stream;

  const isConnected = connectionState === 'connected';
  const clearedCount = events.filter(
    (e) => (e.fraudDecision || e.status).toUpperCase() === 'CLEARED' || e.status === 'settled' || e.status === 'initiated',
  ).length;
  const flaggedCount = events.filter((e) => {
    const d = (e.fraudDecision || e.status).toUpperCase();
    return d === 'REVIEW' || d === 'DECLINED';
  }).length;
  const probeCount = events.filter((e) => e.isProbe).length;

  const latestEvent = events[0];
  const livePoliteness =
    latestEvent && (latestEvent.fraudDecision || '').toUpperCase() === 'DECLINED'
      ? 'assertive'
      : 'polite';

  return (
    <div className="flex flex-col gap-5" data-testid="live-ops-feed-pane">
      {/* Screen-reader live region announcing arrivals cleanly without clutter */}
      <div role="status" aria-live={livePoliteness} aria-atomic="true" className="sr-only">
        {buildAccessibleStatusSummary(events)}
      </div>

      {/* 1. Connection Telemetry & Full-Duplex Controls */}
      <Card className="border-primary/25 bg-gradient-to-br from-card via-card to-secondary/40 shadow-md">
        <CardHeader>
          <div className="flex flex-wrap items-center justify-between gap-2">
            <div className="flex flex-wrap items-center gap-2">
              <Badge
                variant={connectionBadgeVariant(connectionState)}
                data-testid="ws-connection-badge"
              >
                <Radio className={cn('h-3 w-3', isConnected && 'animate-pulse')} />
                {connectionLabel(connectionState, reconnectAttempt)}
              </Badge>
              <Badge variant="cyan">Day 59 • RFC 6455 Zero-Polling</Badge>
            </div>
            <span className="font-mono text-xs text-muted-foreground" data-testid="ws-endpoint-url">
              {resolvedWsUrl}
            </span>
          </div>

          <CardTitle className="mt-2 flex items-center gap-2 text-xl">
            <Activity className="h-5 w-5 text-primary" />
            Live Operations &amp; Fraud Event Stream
          </CardTitle>
          <CardDescription>
            Every payment accepted or flagged by Go Gateway (`/v1/payments`) pushes over this
            persistent WebSocket socket in real time with zero browser refresh (`max 100 buffered`).
          </CardDescription>
        </CardHeader>

        <CardContent className="flex flex-col gap-4">
          {/* Session Specs Strip */}
          <div className="grid grid-cols-2 gap-3 sm:grid-cols-4">
            <div className="rounded-xl border border-border bg-background/70 p-3">
              <span className="block font-mono text-[10px] uppercase tracking-wider text-muted-foreground">
                Session ID
              </span>
              <span
                className="mt-1 block truncate font-mono text-xs font-bold text-foreground"
                data-testid="ws-session-id"
              >
                {session.sessionId ?? 'awaiting-hello'}
              </span>
            </div>
            <div className="rounded-xl border border-border bg-background/70 p-3">
              <span className="block font-mono text-[10px] uppercase tracking-wider text-muted-foreground">
                Server Sequence
              </span>
              <span
                className="mt-1 block font-mono text-xs font-bold tabular-nums text-primary"
                data-testid="ws-sequence-counter"
              >
                #{session.lastSequence}
              </span>
            </div>
            <div className="rounded-xl border border-border bg-background/70 p-3">
              <span className="block font-mono text-[10px] uppercase tracking-wider text-muted-foreground">
                Full-Duplex Ping RTT
              </span>
              <span
                className="mt-1 block font-mono text-xs font-bold tabular-nums text-emerald-500"
                data-testid="ws-rtt-readout"
              >
                {session.lastPongRttMs !== null ? `${session.lastPongRttMs} ms` : 'Click Ping RTT'}
              </span>
            </div>
            <div className="rounded-xl border border-border bg-background/70 p-3">
              <span className="block font-mono text-[10px] uppercase tracking-wider text-muted-foreground">
                Subscribed Tabs
              </span>
              <span className="mt-1 block font-mono text-xs font-bold tabular-nums text-foreground">
                {session.connectedClients} active
              </span>
            </div>
          </div>

          {lastError && (
            <div
              className="flex flex-wrap items-center justify-between gap-2 rounded-xl border border-amber-500/40 bg-amber-500/10 px-3.5 py-2.5 text-xs text-amber-300"
              role="alert"
            >
              <span className="flex items-center gap-2 font-mono">
                <AlertTriangle className="h-4 w-4 shrink-0" />
                {lastError} — start Go Gateway (`go run .` on `:8080`) and live events flow automatically.
              </span>
              <Button variant="outline" size="sm" onClick={reconnect}>
                Retry Now
              </Button>
            </div>
          )}

          <Separator />

          {/* Operator Full-Duplex Action Controls */}
          <div className="flex flex-wrap items-center justify-between gap-2.5">
            <div className="flex flex-wrap items-center gap-2">
              {isConnected ? (
                <Button variant="outline" size="sm" onClick={disconnect} data-testid="ws-disconnect-btn">
                  <PauseCircle />
                  Pause Stream
                </Button>
              ) : (
                <Button variant="default" size="sm" onClick={reconnect} data-testid="ws-reconnect-btn">
                  <RefreshCw />
                  Connect WebSocket
                </Button>
              )}

              <Button
                variant="cyan"
                size="sm"
                onClick={() => sendPing()}
                disabled={!isConnected}
                data-testid="ws-ping-btn"
              >
                <Zap />
                Full-Duplex Ping RTT
              </Button>

              <Button
                variant="secondary"
                size="sm"
                onClick={() => emitBackendProbe('cleared')}
                disabled={!isConnected}
                data-testid="ws-probe-cleared-btn"
              >
                Probe: Cleared
              </Button>
              <Button
                variant="secondary"
                size="sm"
                onClick={() => emitBackendProbe('review')}
                disabled={!isConnected}
                data-testid="ws-probe-review-btn"
              >
                Probe: Review
              </Button>
              <Button
                variant="destructive"
                size="sm"
                onClick={() => emitBackendProbe('declined')}
                disabled={!isConnected}
                data-testid="ws-probe-declined-btn"
              >
                <ShieldAlert />
                Probe: Declined
              </Button>
              <Button
                variant="outline"
                size="sm"
                onClick={() => emitProbeBurst(12)}
                disabled={!isConnected}
                data-testid="ws-burst-btn"
              >
                <Flame className="text-amber-400" />
                Burst Probe (12x)
              </Button>
            </div>

            <Button
              variant="ghost"
              size="sm"
              onClick={clearEvents}
              disabled={events.length === 0}
              data-testid="ws-clear-btn"
            >
              <Trash2 />
              Clear Buffer
            </Button>
          </div>
        </CardContent>
      </Card>

      {/* 2. Day 64 Live Go Gateway /v1/ops/metrics TanStack Query Hydration Strip */}
      <div
        className="flex flex-wrap items-center justify-between gap-3 rounded-xl border border-primary/25 bg-card/90 px-4 py-2.5 text-xs"
        data-testid="server-ops-metrics-strip"
      >
        <div className="flex flex-wrap items-center gap-2">
          <Badge variant={serverMetrics ? 'emerald' : 'amber'}>
            {serverMetrics ? 'REST /v1/ops/metrics SYNCED' : 'REST /v1/ops/metrics STANDBY'}
          </Badge>
          {serverMetrics && (
            <span className="font-mono text-muted-foreground tabular-nums">
              Server Window: {serverMetrics.totalEvents} events • P50 {serverMetrics.p50Ms.toFixed(2)}ms • P99{' '}
              {serverMetrics.p99Ms.toFixed(2)}ms • SLA {serverMetrics.slaCompliancePct.toFixed(1)}% (&lt;=12ms)
            </span>
          )}
        </div>
        <Button
          variant="ghost"
          size="sm"
          onClick={() => void serverOpsQuery.refetch()}
          disabled={serverOpsQuery.isFetching}
          data-testid="ops-rest-sync-btn"
        >
          <RefreshCw className={cn('h-3 w-3', serverOpsQuery.isFetching && 'animate-spin')} />
          Sync Server Quantiles
        </Button>
      </div>

      {/* 3. Day 60 Apache ECharts Live Throughput, Sub-12ms Percentiles & Histogram Deck */}
      <OpsChartsDeck stream={stream} theme={theme} />

      {/* 3. Bounded Stream KPI Counters (`tabular-nums` prevents reflow flicker) */}
      <div className="grid grid-cols-2 gap-3.5 xl:grid-cols-4">
        <Card>
          <CardHeader className="pb-1">
            <CardDescription className="font-mono text-[11px] uppercase">Events Pushed</CardDescription>
            <CardTitle
              className="font-mono text-2xl font-bold tabular-nums"
              data-testid="ws-total-events-count"
            >
              {totalEventsReceived}
            </CardTitle>
          </CardHeader>
          <CardContent className="pt-0 text-xs text-muted-foreground">
            {events.length} visible in 100-row ring buffer
          </CardContent>
        </Card>

        <Card>
          <CardHeader className="pb-1">
            <CardDescription className="font-mono text-[11px] uppercase">Cleared / Settled</CardDescription>
            <CardTitle className="font-mono text-2xl font-bold tabular-nums text-emerald-500">
              {clearedCount}
            </CardTitle>
          </CardHeader>
          <CardContent className="pt-0 text-xs text-muted-foreground">
            Low-risk auto-settled stream events
          </CardContent>
        </Card>

        <Card>
          <CardHeader className="pb-1">
            <CardDescription className="font-mono text-[11px] uppercase">Review / Declined</CardDescription>
            <CardTitle className="font-mono text-2xl font-bold tabular-nums text-rose-500">
              {flaggedCount}
            </CardTitle>
          </CardHeader>
          <CardContent className="pt-0 text-xs text-muted-foreground">
            Flagged `[30, 70)` &amp; blocked `[70, 100]`
          </CardContent>
        </Card>

        <Card>
          <CardHeader className="pb-1">
            <CardDescription className="font-mono text-[11px] uppercase">Tagged WS Probes</CardDescription>
            <CardTitle className="font-mono text-2xl font-bold tabular-nums text-primary">
              {probeCount}
            </CardTitle>
          </CardHeader>
          <CardContent className="pt-0 text-xs text-muted-foreground">
            Explicit operator probes (`is_probe=true`)
          </CardContent>
        </Card>
      </div>

      {/* 3. Zero-Refresh Real-Time Transaction Feed Table */}
      <Card>
        <CardHeader>
          <div className="flex flex-wrap items-center justify-between gap-2">
            <div>
              <CardTitle>Real-Time Settlement &amp; Risk Feed</CardTitle>
              <CardDescription>
                Zero mock transactions — rows appear instantaneously when pushed by Go Gateway `/ws`.
              </CardDescription>
            </div>
            <Badge variant="outline">Order: Newest First (LIFO Display)</Badge>
          </div>
        </CardHeader>

        <CardContent>
          {events.length === 0 ? (
            <div
              className="flex flex-col items-center justify-center gap-2 rounded-xl border border-dashed border-border bg-muted/35 px-4 py-10 text-center"
              data-testid="ws-empty-stream-state"
            >
              <CheckCircle2 className="h-7 w-7 text-primary/80" />
              <p className="m-0 text-sm font-semibold text-foreground">
                Listening for real-time backend WebSocket events (Zero Mock Data)
              </p>
              <p className="m-0 max-w-xl text-xs text-muted-foreground">
                Send a real payment to <code className="font-mono">POST /v1/payments</code> on Go
                Gateway (<code className="font-mono">:8080</code>) or click any explicit backend
                Probe button above to verify instant server push without refreshing Chrome.
              </p>
            </div>
          ) : (
            <div className="overflow-x-auto rounded-xl border border-border">
              <table
                className="w-full border-collapse text-left text-xs"
                data-testid="ws-live-events-table"
              >
                <thead className="bg-muted/60 font-mono text-[11px] uppercase tracking-wider text-muted-foreground">
                  <tr>
                    <th className="px-3.5 py-2.5">Seq</th>
                    <th className="px-3.5 py-2.5">Transaction</th>
                    <th className="px-3.5 py-2.5">Merchant</th>
                    <th className="px-3.5 py-2.5 text-right">Amount</th>
                    <th className="px-3.5 py-2.5 text-right">Latency</th>
                    <th className="px-3.5 py-2.5">Fraud Score</th>
                    <th className="px-3.5 py-2.5">Verdict</th>
                    <th className="px-3.5 py-2.5">Origin</th>
                    <th className="px-3.5 py-2.5 text-right">UTC Time</th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-border bg-card">
                  {events.map((evt) => (
                    <tr
                      key={`${evt.eventId}-${evt.sequence}`}
                      className="transition-colors hover:bg-accent/35"
                      data-testid="ws-event-row"
                    >
                      <td className="px-3.5 py-2.5 font-mono font-semibold tabular-nums text-primary">
                        #{evt.sequence}
                      </td>
                      <td className="px-3.5 py-2.5 font-mono text-foreground">
                        {evt.transactionId}
                      </td>
                      <td className="px-3.5 py-2.5 font-mono text-muted-foreground">
                        {evt.merchantId}
                      </td>
                      <td className="px-3.5 py-2.5 text-right font-mono font-semibold tabular-nums text-foreground">
                        {formatUsd(evt.amountCents)}
                      </td>
                      <td className="px-3.5 py-2.5 text-right font-mono tabular-nums text-primary">
                        {(() => {
                          const ms = effectiveEventLatencyMs(evt);
                          return ms !== null ? `${ms.toFixed(2)} ms` : '—';
                        })()}
                      </td>
                      <td className="px-3.5 py-2.5 font-mono tabular-nums text-muted-foreground">
                        {typeof evt.fraudRiskScore === 'number'
                          ? `${evt.fraudRiskScore.toFixed(1)}%`
                          : 'N/A'}
                      </td>
                      <td className="px-3.5 py-2.5">
                        <Badge variant={decisionVariant(evt.fraudDecision, evt.status)}>
                          {(evt.fraudDecision || evt.status).toUpperCase()}
                        </Badge>
                      </td>
                      <td className="px-3.5 py-2.5">
                        <Badge variant={evt.isProbe ? 'cyan' : 'outline'}>
                          {evt.isProbe ? 'WS_PROBE' : evt.fraudSource || 'LIVE_GATEWAY'}
                        </Badge>
                      </td>
                      <td className="px-3.5 py-2.5 text-right font-mono tabular-nums text-muted-foreground">
                        {formatUtcTime(evt.timestamp)}
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </CardContent>

        <CardFooter className="justify-between font-mono text-[11px] text-muted-foreground">
          <span>Transport: Native Browser WebSocket API (ws:// / wss://)</span>
          <span>Heartbeat: {Math.round(session.heartbeatMs / 1000)}s Ping/Pong Keep-Alive</span>
        </CardFooter>
      </Card>
    </div>
  );
}
