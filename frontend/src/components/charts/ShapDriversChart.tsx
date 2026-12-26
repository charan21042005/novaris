// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 5: ANALYST TRIAGE UI & SHAP VISUALIZATION (Phase 5, Day 61)
// FILE: frontend/src/components/charts/ShapDriversChart.tsx
// PURPOSE: Diverging Bidirectional Apache ECharts TreeSHAP Bar Visualization
// ==============================================================================
//
// 📚 WHY DIVERGING HORIZONTAL BARS ARE THE GOLD STANDARD FOR SHAP ATTRIBUTION:
//    Every fraud prediction starts at global baseline `phi_0` (vertical `x = 0`
//    center axis inside this chart) and sums individual feature forces:
//      - Positive `phi_j > 0` (Rose `#f43f5e`, extending RIGHT): Risk-Increasing
//        evidence pushing payment risk UP (`V14 = -3.42 -> +1.48 log-odds`).
//      - Negative `phi_j < 0` (Emerald `#00e676`, extending LEFT): Protective
//        evidence pulling payment risk DOWN (`hour_cos -> -0.115 log-odds`).
//    Built directly on Day 60's tree-shaken `<EChartCanvas />` (`0` extra bundle bytes!).
// ==============================================================================

import { useMemo } from 'react';
import { EChartCanvas, type NovarisChartOption } from '@/components/charts/EChartCanvas';
import type { ShellThemeMode } from '@/types/shell';
import type { ShapFactorItem } from '@/types/telemetry';

interface ShapDriversChartProps {
  readonly factors: readonly ShapFactorItem[];
  readonly theme: ShellThemeMode;
  readonly metricMode?: 'log_odds' | 'probability';
}

function truncateLabel(label: string, maxLen = 28): string {
  return label.length > maxLen ? `${label.slice(0, maxLen - 1)}…` : label;
}

/**
 * Renders horizontal positive/negative TreeSHAP driver bars via Apache ECharts Canvas.
 */
export function ShapDriversChart({
  factors,
  theme,
  metricMode = 'log_odds',
}: ShapDriversChartProps) {
  const palette = useMemo(
    () =>
      theme === 'dark'
        ? {
            axisText: '#94a3b8',
            labelText: '#e2e8f0',
            splitLine: 'rgba(148, 163, 184, 0.14)',
            zeroLine: 'rgba(226, 232, 240, 0.45)',
            tooltipBg: 'rgba(11, 19, 36, 0.96)',
            tooltipBorder: 'rgba(56, 189, 248, 0.35)',
            tooltipText: '#f8fafc',
            riskUp: '#f43f5e',
            riskDown: '#00e676',
          }
        : {
            axisText: '#475569',
            labelText: '#0f172a',
            splitLine: 'rgba(15, 23, 42, 0.10)',
            zeroLine: 'rgba(15, 23, 42, 0.45)',
            tooltipBg: 'rgba(255, 255, 255, 0.97)',
            tooltipBorder: 'rgba(2, 132, 199, 0.35)',
            tooltipText: '#0f172a',
            riskUp: '#e11d48',
            riskDown: '#059669',
          },
    [theme],
  );

  // Reverse descending impact slice so #1 highest-impact SHAP factor anchors at the TOP row:
  const orderedTopToBottom = useMemo(() => [...factors].slice(0, 8).reverse(), [factors]);

  const option = useMemo<NovarisChartOption>(() => {
    const categories = orderedTopToBottom.map((f) =>
      `${f.feature} (${truncateLabel(f.human_label, 22)})`,
    );

    const seriesData = orderedTopToBottom.map((f) => {
      const val =
        metricMode === 'probability' ? f.probability_delta_pct : f.shap_log_odds;
      const isRiskUp = val >= 0;
      return {
        value: val,
        itemStyle: {
          color: isRiskUp ? palette.riskUp : palette.riskDown,
          borderRadius: isRiskUp ? [0, 5, 5, 0] : [5, 0, 0, 5],
        },
      };
    });

    const unitLabel = metricMode === 'probability' ? 'pp delta' : 'log-odds (φⱼ)';

    return {
      backgroundColor: 'transparent',
      animationDurationUpdate: 220,
      tooltip: {
        trigger: 'axis',
        axisPointer: { type: 'shadow' },
        confine: true,
        backgroundColor: palette.tooltipBg,
        borderColor: palette.tooltipBorder,
        textStyle: { color: palette.tooltipText, fontSize: 12 },
      },
      grid: { top: 18, right: 34, bottom: 32, left: 190 },
      xAxis: {
        type: 'value',
        name: unitLabel,
        nameLocation: 'middle',
        nameGap: 20,
        nameTextStyle: { color: palette.axisText, fontSize: 10 },
        axisLabel: { color: palette.axisText, fontSize: 10 },
        axisLine: { show: true, lineStyle: { color: palette.zeroLine } },
        splitLine: { lineStyle: { color: palette.splitLine, type: 'dashed' } },
      },
      yAxis: {
        type: 'category',
        data: categories,
        axisLabel: {
          color: palette.labelText,
          fontSize: 11,
          fontFamily: 'ui-monospace, SFMono-Regular, Menlo, monospace',
        },
        axisLine: { lineStyle: { color: palette.zeroLine } },
      },
      series: [
        {
          name: metricMode === 'probability' ? 'Risk Impact (pp)' : 'TreeSHAP (φⱼ)',
          type: 'bar',
          barMaxWidth: 22,
          data: seriesData,
        },
      ],
    };
  }, [orderedTopToBottom, metricMode, palette]);

  return (
    <EChartCanvas
      option={option}
      heightClassName="h-[260px]"
      testId="echart-shap-drivers"
      ariaLabel="TreeSHAP diverging feature attribution chart"
    />
  );
}
