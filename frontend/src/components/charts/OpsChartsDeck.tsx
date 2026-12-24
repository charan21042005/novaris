// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 5: LIVE OPS THROUGHPUT & SUB-12MS LATENCY ECHARTS DECK (Phase 5, Day 60)
// FILE: frontend/src/components/charts/OpsChartsDeck.tsx
// PURPOSE: Four Real-Time Apache ECharts Panels Driven Strictly by Live WS Events
// ==============================================================================
//
// 📚 CLEVELAND & MCGILL VISUAL DESIGN APPLIED ACROSS ALL 4 ECHARTS CANVASES:
//    1. Throughput Timeline (`OpsThroughputChart`): Rank-1 aligned vertical bars
//       (`Cleared` vs `Flagged`) + smooth Cyan `Total TPS` spline so volume surges
//       stand out in < 200 ms.
//    2. Percentile Latency (`OpsLatencyPercentileChart`): Rank-1 common-scale curves
//       for `P50`, `P95`, & `P99` anchored against a dashed `12.0 ms` SLA `markLine`.
//    3. Latency Distribution (`OpsLatencyHistogramChart`): Explicit `<= 12ms` vs
//       `> 12ms SLA` histogram bins proving tail latency behavior across bursts.
//    4. Decision Exposure Mix (`OpsVerdictDonutChart`): Proportional ring breakdown
//       (`CLEARED` / `REVIEW` / `DECLINED`) paired with exact integer-cent USD exposure.
// ==============================================================================

import { useMemo } from 'react';
import { BarChart3, Clock, Gauge, PieChart, ShieldCheck, TrendingUp } from 'lucide-react';
import { Badge } from '@/components/ui/badge';
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from '@/components/ui/card';
import { EChartCanvas, type NovarisChartOption } from '@/components/charts/EChartCanvas';
import { SLA_LATENCY_BUDGET_MS, buildOpsDashboardMetrics } from '@/lib/opsMetrics';
import { cn } from '@/lib/utils';
import type { ShellThemeMode } from '@/types/shell';
import type { UseNovarisWebSocketResult } from '@/types/telemetry';

interface OpsChartsDeckProps {
  readonly stream: UseNovarisWebSocketResult;
  readonly theme: ShellThemeMode;
}

function formatUsdCompact(amountCents: number): string {
  return new Intl.NumberFormat('en-US', {
    style: 'currency',
    currency: 'USD',
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  }).format(amountCents / 100);
}

/**
 * Renders 6 tabular-nums Ops KPI tiles and 4 live-updating Apache ECharts canvases
 * fed directly from Day 59's bounded WebSocket ring buffer (`Zero Mock Data`).
 */
export function OpsChartsDeck({ stream, theme }: OpsChartsDeckProps) {
  const { events } = stream;

  // Anchor trailing 30s timeline onto max(wallClock, newestPacketTime) so replayed or burst
  // timestamps appear cleanly inside the rightmost active bar column rather than clipping off:
  const anchorNowMs = useMemo(() => {
    const latest = events[0];
    if (!latest) return Date.now();
    const parsed = Date.parse(latest.timestamp);
    return Number.isNaN(parsed) ? Date.now() : Math.max(Date.now(), parsed);
  }, [events]);

  // Structural Sharing (`useMemo`): percentile & histogram arrays recalculate ONLY when `events`
  // mutates—toggling sidebar collapse or UI density never re-sorts latency rings!
  const metrics = useMemo(
    () => buildOpsDashboardMetrics(events, anchorNowMs, 30),
    [events, anchorNowMs],
  );

  // Dual-Theme Canvas Palette Tokens: synchronized cleanly with Obsidian Dark (#050914) and
  // Daylight Slate (#f4f7fb) Tailwind tokens so text, hairlines & tooltips stay WCAG AA/AAA:
  const palette = useMemo(
    () =>
      theme === 'dark'
        ? {
            axisText: '#94a3b8',
            splitLine: 'rgba(148, 163, 184, 0.14)',
            tooltipBg: 'rgba(11, 19, 36, 0.94)',
            tooltipBorder: 'rgba(56, 189, 248, 0.35)',
            tooltipText: '#f1f5f9',
            cyan: '#00e5ff',
            emerald: '#00e676',
            amber: '#ffb300',
            rose: '#f43f5e',
          }
        : {
            axisText: '#475569',
            splitLine: 'rgba(15, 23, 42, 0.10)',
            tooltipBg: 'rgba(255, 255, 255, 0.96)',
            tooltipBorder: 'rgba(2, 132, 199, 0.35)',
            tooltipText: '#0f172a',
            cyan: '#0284c7',
            emerald: '#059669',
            amber: '#d97706',
            rose: '#e11d48',
          },
    [theme],
  );

  // 1. Live Throughput (`Events / Sec`) Chart Option:
  // Stacked bars keep Total column height equal to `totalEvents` while splitting safe CLEARED
  // volume from manual/blocked REVIEW+DECLINED flows; smooth Cyan area spline spotlights peaks.
  const throughputOption = useMemo<NovarisChartOption>(
    () => ({
      backgroundColor: 'transparent',
      animationDurationUpdate: 220,
      tooltip: {
        trigger: 'axis',
        backgroundColor: palette.tooltipBg,
        borderColor: palette.tooltipBorder,
        textStyle: { color: palette.tooltipText, fontSize: 12 },
      },
      legend: {
        top: 0,
        right: 8,
        textStyle: { color: palette.axisText, fontSize: 11 },
      },
      grid: { top: 34, right: 16, bottom: 28, left: 38 },
      xAxis: {
        type: 'category',
        data: metrics.timeline.map((pt) => pt.label),
        axisLabel: { color: palette.axisText, fontSize: 10, interval: 4 },
        axisLine: { lineStyle: { color: palette.splitLine } },
      },
      yAxis: {
        type: 'value',
        minInterval: 1,
        name: 'req/s',
        nameTextStyle: { color: palette.axisText, fontSize: 10 },
        axisLabel: { color: palette.axisText, fontSize: 10 },
        splitLine: { lineStyle: { color: palette.splitLine, type: 'dashed' } },
      },
      series: [
        {
          name: 'Cleared',
          type: 'bar',
          stack: 'verdict',
          barMaxWidth: 12,
          itemStyle: { color: palette.emerald, borderRadius: [2, 2, 0, 0] },
          data: metrics.timeline.map((pt) => pt.clearedEvents),
        },
        {
          name: 'Flagged (Review/Declined)',
          type: 'bar',
          stack: 'verdict',
          barMaxWidth: 12,
          itemStyle: { color: palette.amber, borderRadius: [3, 3, 0, 0] },
          data: metrics.timeline.map((pt) => pt.flaggedEvents),
        },
        {
          name: 'Total TPS',
          type: 'line',
          smooth: 0.3,
          symbol: 'circle',
          symbolSize: 5,
          lineStyle: { color: palette.cyan, width: 2.2 },
          itemStyle: { color: palette.cyan },
          areaStyle: {
            color: {
              type: 'linear',
              x: 0,
              y: 0,
              x2: 0,
              y2: 1,
              colorStops: [
                { offset: 0, color: 'rgba(0, 229, 255, 0.28)' },
                { offset: 1, color: 'rgba(0, 229, 255, 0.01)' },
              ],
            },
          },
          data: metrics.timeline.map((pt) => pt.totalEvents),
        },
      ],
    }),
    [metrics.timeline, palette],
  );

  // 2. Live Sub-12ms P50 / P95 / P99 Latency Percentiles Chart Option:
  // Plots 3 nearest-rank quantile series against a constant horizontal red `SLA 12ms` markLine.
  // Y-axis clamp `Math.max(14, Math.ceil(val.max + 2))` ensures the 12ms red budget line never
  // disappears off the top edge even when normal checkouts average a crisp ~2 ms!
  const latencyPercentileOption = useMemo<NovarisChartOption>(
    () => ({
      backgroundColor: 'transparent',
      animationDurationUpdate: 220,
      tooltip: {
        trigger: 'axis',
        backgroundColor: palette.tooltipBg,
        borderColor: palette.tooltipBorder,
        textStyle: { color: palette.tooltipText, fontSize: 12 },
      },
      legend: {
        top: 0,
        right: 8,
        textStyle: { color: palette.axisText, fontSize: 11 },
      },
      grid: { top: 34, right: 20, bottom: 28, left: 42 },
      xAxis: {
        type: 'category',
        data: metrics.timeline.map((pt) => pt.label),
        axisLabel: { color: palette.axisText, fontSize: 10, interval: 4 },
        axisLine: { lineStyle: { color: palette.splitLine } },
      },
      yAxis: {
        type: 'value',
        min: 0,
        max: (val: { readonly max: number }) => Math.max(14, Math.ceil(val.max + 2)),
        name: 'ms',
        nameTextStyle: { color: palette.axisText, fontSize: 10 },
        axisLabel: { color: palette.axisText, fontSize: 10 },
        splitLine: { lineStyle: { color: palette.splitLine, type: 'dashed' } },
      },
      series: [
        {
          name: 'P50 Median',
          type: 'line',
          smooth: 0.25,
          symbol: 'none',
          lineStyle: { color: palette.cyan, width: 2 },
          itemStyle: { color: palette.cyan },
          data: metrics.timeline.map((pt) => pt.p50Ms),
        },
        {
          name: 'P95 Tail',
          type: 'line',
          smooth: 0.25,
          symbol: 'none',
          lineStyle: { color: palette.amber, width: 2 },
          itemStyle: { color: palette.amber },
          data: metrics.timeline.map((pt) => pt.p95Ms),
        },
        {
          name: 'P99 Tail',
          type: 'line',
          smooth: 0.25,
          symbol: 'circle',
          symbolSize: 4,
          lineStyle: { color: palette.rose, width: 2.3 },
          itemStyle: { color: palette.rose },
          data: metrics.timeline.map((pt) => pt.p99Ms),
          markLine: {
            silent: true,
            symbol: 'none',
            lineStyle: { color: palette.rose, type: 'dashed', width: 1.5 },
            label: {
              formatter: `SLA ${SLA_LATENCY_BUDGET_MS.toFixed(0)}ms`,
              color: palette.rose,
              fontSize: 10,
              position: 'insideEndTop',
            },
            data: [{ yAxis: SLA_LATENCY_BUDGET_MS }],
          },
        },
      ],
    }),
    [metrics.timeline, palette],
  );

  // 3. Sub-12ms SLA Latency Histogram Distribution Chart Option:
  // Preattentive color split (`Cyan` <= 12ms vs `Rose` > 12ms SLA breach) makes tail bimodality
  // and circuit-breaker rule fallback spikes (`0-2ms`) immediately obvious at a glance.
  const histogramOption = useMemo<NovarisChartOption>(
    () => ({
      backgroundColor: 'transparent',
      animationDurationUpdate: 220,
      tooltip: {
        trigger: 'axis',
        axisPointer: { type: 'shadow' },
        backgroundColor: palette.tooltipBg,
        borderColor: palette.tooltipBorder,
        textStyle: { color: palette.tooltipText, fontSize: 12 },
      },
      grid: { top: 24, right: 14, bottom: 28, left: 38 },
      xAxis: {
        type: 'category',
        data: metrics.histogram.map((bin) => bin.label),
        axisLabel: { color: palette.axisText, fontSize: 10 },
        axisLine: { lineStyle: { color: palette.splitLine } },
      },
      yAxis: {
        type: 'value',
        minInterval: 1,
        axisLabel: { color: palette.axisText, fontSize: 10 },
        splitLine: { lineStyle: { color: palette.splitLine, type: 'dashed' } },
      },
      series: [
        {
          name: 'Events',
          type: 'bar',
          barMaxWidth: 32,
          data: metrics.histogram.map((bin) => ({
            value: bin.count,
            itemStyle: {
              color: bin.isBreachBin ? palette.rose : palette.cyan,
              borderRadius: [5, 5, 0, 0],
            },
          })),
        },
      ],
    }),
    [metrics.histogram, palette],
  );

  // 4. Real-Time Fraud Decision Band Donut Chart Option:
  // Ring radii ['48%', '74%'] preserve negative center space (lower glare on Obsidian consoles)
  // while matching theme card background borders cleanly around rounded arc corners.
  const decisionDonutOption = useMemo<NovarisChartOption>(
    () => ({
      backgroundColor: 'transparent',
      animationDurationUpdate: 220,
      tooltip: {
        trigger: 'item',
        formatter: '{b}: {c} ({d}%)',
        backgroundColor: palette.tooltipBg,
        borderColor: palette.tooltipBorder,
        textStyle: { color: palette.tooltipText, fontSize: 12 },
      },
      legend: {
        bottom: 0,
        textStyle: { color: palette.axisText, fontSize: 11 },
      },
      series: [
        {
          name: 'Verdict Band',
          type: 'pie',
          radius: ['48%', '74%'],
          center: ['50%', '44%'],
          avoidLabelOverlap: true,
          label: { show: false },
          itemStyle: {
            borderRadius: 6,
            borderWidth: 2,
            borderColor: theme === 'dark' ? '#0b1324' : '#ffffff',
          },
          data: [
            {
              value: metrics.decisions.clearedCount,
              name: 'CLEARED (<30)',
              itemStyle: { color: palette.emerald },
            },
            {
              value: metrics.decisions.reviewCount,
              name: 'REVIEW [30,70)',
              itemStyle: { color: palette.amber },
            },
            {
              value: metrics.decisions.declinedCount,
              name: 'DECLINED (>=70)',
              itemStyle: { color: palette.rose },
            },
          ],
        },
      ],
    }),
    [metrics.decisions, palette, theme],
  );

  const p99Healthy = metrics.p99Ms <= SLA_LATENCY_BUDGET_MS;

  return (
    <div className="flex flex-col gap-5" data-testid="ops-echarts-deck">
      {/* 1. Six Sub-12ms & TPS Live KPI Summary Cards */}
      <div className="grid grid-cols-2 gap-3 sm:grid-cols-3 xl:grid-cols-6">
        <Card className="border-primary/25">
          <CardHeader className="pb-1">
            <CardDescription className="flex items-center gap-1.5 font-mono text-[10px] uppercase">
              <TrendingUp className="h-3.5 w-3.5 text-primary" />
              Instant TPS
            </CardDescription>
            <CardTitle
              className="font-mono text-xl font-bold tabular-nums text-primary"
              data-testid="ops-kpi-tps"
            >
              {metrics.currentTps} /s
            </CardTitle>
          </CardHeader>
          <CardContent className="pt-0 font-mono text-[11px] text-muted-foreground">
            Peak {metrics.peakTps}/s (30s)
          </CardContent>
        </Card>

        <Card>
          <CardHeader className="pb-1">
            <CardDescription className="flex items-center gap-1.5 font-mono text-[10px] uppercase">
              <Gauge className="h-3.5 w-3.5 text-cyan-400" />
              Observed P50
            </CardDescription>
            <CardTitle
              className="font-mono text-xl font-bold tabular-nums"
              data-testid="ops-kpi-p50"
            >
              {metrics.p50Ms.toFixed(2)} ms
            </CardTitle>
          </CardHeader>
          <CardContent className="pt-0 font-mono text-[11px] text-muted-foreground">
            Median scoring time
          </CardContent>
        </Card>

        <Card>
          <CardHeader className="pb-1">
            <CardDescription className="flex items-center gap-1.5 font-mono text-[10px] uppercase">
              <Clock className="h-3.5 w-3.5 text-amber-400" />
              Observed P95
            </CardDescription>
            <CardTitle
              className="font-mono text-xl font-bold tabular-nums text-amber-500"
              data-testid="ops-kpi-p95"
            >
              {metrics.p95Ms.toFixed(2)} ms
            </CardTitle>
          </CardHeader>
          <CardContent className="pt-0 font-mono text-[11px] text-muted-foreground">
            Mean {metrics.meanMs.toFixed(2)} ms
          </CardContent>
        </Card>

        <Card className={cn(!p99Healthy && 'border-rose-500/45')}>
          <CardHeader className="pb-1">
            <CardDescription className="flex items-center gap-1.5 font-mono text-[10px] uppercase">
              <BarChart3 className="h-3.5 w-3.5 text-rose-400" />
              Observed P99
            </CardDescription>
            <CardTitle
              className={cn(
                'font-mono text-xl font-bold tabular-nums',
                p99Healthy ? 'text-emerald-500' : 'text-rose-500',
              )}
              data-testid="ops-kpi-p99"
            >
              {metrics.p99Ms.toFixed(2)} ms
            </CardTitle>
          </CardHeader>
          <CardContent className="pt-0 font-mono text-[11px] text-muted-foreground">
            Target &le; 12.0 ms
          </CardContent>
        </Card>

        <Card>
          <CardHeader className="pb-1">
            <CardDescription className="flex items-center gap-1.5 font-mono text-[10px] uppercase">
              <ShieldCheck className="h-3.5 w-3.5 text-emerald-400" />
              12ms SLA Pass
            </CardDescription>
            <CardTitle
              className="font-mono text-xl font-bold tabular-nums text-emerald-500"
              data-testid="ops-kpi-sla"
            >
              {metrics.slaCompliancePct.toFixed(1)}%
            </CardTitle>
          </CardHeader>
          <CardContent className="pt-0 font-mono text-[11px] text-muted-foreground">
            {metrics.sampleCount} timed events
          </CardContent>
        </Card>

        <Card>
          <CardHeader className="pb-1">
            <CardDescription className="flex items-center gap-1.5 font-mono text-[10px] uppercase">
              <PieChart className="h-3.5 w-3.5 text-violet-400" />
              Stream Volume
            </CardDescription>
            <CardTitle
              className="font-mono text-xl font-bold tabular-nums"
              data-testid="ops-kpi-ewma"
            >
              {formatUsdCompact(metrics.decisions.totalExposureCents)}
            </CardTitle>
          </CardHeader>
          <CardContent className="pt-0 font-mono text-[11px] text-muted-foreground">
            EWMA {metrics.ewmaMs.toFixed(2)} ms
          </CardContent>
        </Card>
      </div>

      {/* 2. Primary Paired Time-Series ECharts Grid (Throughput + P50/P95/P99 Latency) */}
      <div className="grid grid-cols-1 gap-5 xl:grid-cols-2">
        <Card className="border-border shadow-md">
          <CardHeader className="pb-2">
            <div className="flex flex-wrap items-center justify-between gap-2">
              <div>
                <CardTitle className="text-base">Live Throughput (`req/s` over 30s)</CardTitle>
                <CardDescription>
                  Stacked Cleared vs Flagged volume overlaid with smooth Total TPS curve
                </CardDescription>
              </div>
              <Badge variant="cyan">Apache ECharts Canvas</Badge>
            </div>
          </CardHeader>
          <CardContent className="relative pt-1">
            <EChartCanvas
              option={throughputOption}
              heightPx={255}
              testId="echart-throughput"
              ariaLabel="Live payment throughput events per second Apache ECharts chart"
            />
          </CardContent>
        </Card>

        <Card className="border-border shadow-md">
          <CardHeader className="pb-2">
            <div className="flex flex-wrap items-center justify-between gap-2">
              <div>
                <CardTitle className="text-base">
                  Tail Latency Quantiles (`P50 / P95 / P99 vs 12ms SLA`)
                </CardTitle>
                <CardDescription>
                  Nearest-rank per-second latency percentiles compared cleanly against 12ms limit
                </CardDescription>
              </div>
              <Badge variant={p99Healthy ? 'emerald' : 'destructive'}>
                {p99Healthy ? 'WITHIN 12ms SLA' : 'SLA BREACH DETECTED'}
              </Badge>
            </div>
          </CardHeader>
          <CardContent className="relative pt-1">
            <EChartCanvas
              option={latencyPercentileOption}
              heightPx={255}
              testId="echart-latency-percentiles"
              ariaLabel="Live P50 P95 P99 latency percentiles against 12ms SLA threshold chart"
            />
          </CardContent>
        </Card>
      </div>

      {/* 3. Secondary Analytical Grid (Latency Distribution Histogram + Verdict Mix Ring) */}
      <div className="grid grid-cols-1 gap-5 lg:grid-cols-[1.35fr_1fr]">
        <Card className="border-border shadow-md">
          <CardHeader className="pb-2">
            <div className="flex flex-wrap items-center justify-between gap-2">
              <div>
                <CardTitle className="text-base">Latency Distribution Histogram</CardTitle>
                <CardDescription>
                  Buckets separating compliant sub-12ms traffic from &gt;12ms tail outliers
                </CardDescription>
              </div>
              <Badge variant="outline">Window: Last 100 Frames</Badge>
            </div>
          </CardHeader>
          <CardContent className="pt-1">
            <EChartCanvas
              option={histogramOption}
              heightPx={225}
              testId="echart-latency-histogram"
              ariaLabel="Latency bucket histogram from 0 to over 12ms"
            />
          </CardContent>
        </Card>

        <Card className="border-border shadow-md">
          <CardHeader className="pb-2">
            <div className="flex flex-wrap items-center justify-between gap-2">
              <div>
                <CardTitle className="text-base">Decision Band Composition</CardTitle>
                <CardDescription>
                  Live ratio across Cleared (`&lt;30`), Review (`30–70`), &amp; Declined (`70+`)
                </CardDescription>
              </div>
              <Badge variant="violet">Day 61 Triage Feed</Badge>
            </div>
          </CardHeader>
          <CardContent className="pt-1">
            <EChartCanvas
              option={decisionDonutOption}
              heightPx={225}
              testId="echart-verdict-donut"
              ariaLabel="Fraud decision distribution ring chart"
            />
          </CardContent>
        </Card>
      </div>
    </div>
  );
}
