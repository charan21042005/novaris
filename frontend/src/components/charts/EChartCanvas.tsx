// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 5: TREE-SHAKEN APACHE ECHARTS REACT 19 CANVAS HOST (Phase 5, Day 60)
// FILE: frontend/src/components/charts/EChartCanvas.tsx
// PURPOSE: Modular echarts/core Registration, ResizeObserver Sync & Clean Dispose
// ==============================================================================
//
// 📚 WHY TREE-SHAKEN `echarts/core` BEATS FULL `import * as echarts from 'echarts'`:
//    1. `~60%` Smaller Production Bundle:
//       Registering ONLY the renderers (`CanvasRenderer`), series (`BarChart`,
//       `LineChart`, `PieChart`), and components (`Grid`, `Tooltip`, `Legend`,
//       `MarkLine`) we actually render keeps GeoMaps, Sankeys, Treemaps, and
//       3D WebGL shaders completely out of NOVARIS's JS bundle!
//    2. Responsive Layout Sync (`ResizeObserver`):
//       When operators collapse `SidebarNav` (`272px -> 76px`) or rotate tablet
//       orientation, `ResizeObserver` triggers `chart.resize()` automatically.
//    3. Clean JSDOM Test Isolation:
//       Headless JSDOM reports `clientWidth === 0` without a 2D `<canvas>` raster
//       engine. Guarding that explicitly keeps Vitest stderr 100% clean while
//       Chrome renders hardware-accelerated Retina Canvas seamlessly.
// ==============================================================================

import { useEffect, useRef, useState } from 'react';
import { BarChart, LineChart, PieChart } from 'echarts/charts';
import {
  GridComponent,
  LegendComponent,
  MarkLineComponent,
  TooltipComponent,
} from 'echarts/components';
import * as echarts from 'echarts/core';
import type { EChartsCoreOption, EChartsType } from 'echarts/core';
import { CanvasRenderer } from 'echarts/renderers';
import { cn } from '@/lib/utils';

// Register exact Day 60 chart modules once at module load (0 duplicate work):
echarts.use([
  BarChart,
  LineChart,
  PieChart,
  GridComponent,
  TooltipComponent,
  LegendComponent,
  MarkLineComponent,
  CanvasRenderer,
]);

export type NovarisChartOption = EChartsCoreOption;

interface EChartCanvasProps {
  readonly option: NovarisChartOption;
  readonly heightPx?: number;
  readonly testId?: string;
  readonly ariaLabel: string;
  readonly className?: string;
}

/**
 * Responsive Apache ECharts HTML5 `<canvas>` container tuned cleanly for React 19.
 */
export function EChartCanvas({
  option,
  heightPx = 270,
  testId,
  ariaLabel,
  className,
}: EChartCanvasProps) {
  const hostRef = useRef<HTMLDivElement | null>(null);
  const chartRef = useRef<EChartsType | null>(null);
  const [engineReady, setEngineReady] = useState<boolean>(false);

  useEffect(() => {
    const container = hostRef.current;
    if (!container) return;

    // Skip headless JSDOM environments lacking CSS layout box & ResizeObserver cleanly:
    if (
      container.clientWidth === 0 &&
      container.clientHeight === 0 &&
      typeof ResizeObserver === 'undefined'
    ) {
      setEngineReady(false);
      return;
    }

    let instance: EChartsType | null = null;
    try {
      instance = echarts.init(container, undefined, { renderer: 'canvas' });
      chartRef.current = instance;
      setEngineReady(true);
    } catch {
      chartRef.current = null;
      setEngineReady(false);
      return;
    }

    let observer: ResizeObserver | null = null;
    if (typeof ResizeObserver !== 'undefined') {
      observer = new ResizeObserver(() => {
        instance?.resize();
      });
      observer.observe(container);
    }

    return () => {
      observer?.disconnect();
      instance?.dispose();
      chartRef.current = null;
    };
  }, []);

  useEffect(() => {
    const instance = chartRef.current;
    if (!instance) return;
    instance.setOption(option, { notMerge: false, lazyUpdate: true });
  }, [option, engineReady]);

  return (
    <div
      ref={hostRef}
      role="img"
      aria-label={ariaLabel}
      data-testid={testId}
      data-chart-engine="apache-echarts"
      data-chart-ready={engineReady ? 'canvas' : 'headless-fallback'}
      style={{ height: `${heightPx}px` }}
      className={cn('w-full min-w-0 select-none', className)}
    />
  );
}
