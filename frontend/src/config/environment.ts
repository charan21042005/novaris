// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 5: OPERATIONS DASHBOARD & MLOPS CONSOLE (Phase 5, Day 57)
// FILE: frontend/src/config/environment.ts
// PURPOSE: Single Source of Truth for Shell Config & Week 9-10 Module Metadata
// ==============================================================================

import { version as reactRuntimeVersion } from 'react';
import type { Phase5ModuleDescriptor, ShellEnvironmentConfig } from '@/types/shell';

/**
 * Builds the frozen shell environment descriptor from Vite's `import.meta.env`.
 * Uses same-origin dev proxy paths (`/api/gateway`, `/api/fraud`, `/ws`) by
 * default so later WebSocket & TanStack Query wiring stays CORS-free.
 */
export function getShellEnvironmentConfig(): ShellEnvironmentConfig {
  return Object.freeze({
    appName: import.meta.env.VITE_APP_TITLE?.trim() || 'NOVARIS Operations Console',
    buildPhase: 'Phase 5 • Day 57 Shell',
    reactVersion: reactRuntimeVersion,
    gatewayBaseUrl: import.meta.env.VITE_GATEWAY_URL?.trim() || '/api/gateway',
    fraudMlBaseUrl: import.meta.env.VITE_FRAUD_ML_URL?.trim() || '/api/fraud',
    webSocketUrl: import.meta.env.VITE_WS_URL?.trim() || '/ws',
    isStrictDevMode: Boolean(import.meta.env.DEV),
  });
}

/**
 * Curriculum-aligned capability slots previewing where Days 58-64 attach inside
 * this React shell. Deliberately excludes fake/mock transaction rows (reserved
 * for real Day 59+ backend WebSockets and Day 64 zero-mock TanStack wiring).
 */
export const PHASE5_CAPABILITY_SLOTS: readonly Phase5ModuleDescriptor[] = Object.freeze([
  {
    id: 'core-shell',
    dayLabel: 'DAY 57 • LIVE NOW',
    title: 'React 19 + Vite TS Shell',
    stack: 'React 19 • TypeScript 7 • Vite 8',
    summary:
      'Strict-typed Virtual DOM root, modular tokens, HMR fast refresh, and Vitest verification harness online.',
    status: 'ACTIVE',
  },
  {
    id: 'ui-foundation',
    dayLabel: 'DAY 58 • NEXT',
    title: 'Design System & Navigation',
    stack: 'TailwindCSS • Shadcn UI',
    summary:
      'Composable banking design primitives, responsive sidebar rail, and dark/high-contrast operator theming.',
    status: 'NEXT_DAY_58',
  },
  {
    id: 'ws-stream',
    dayLabel: 'DAY 59',
    title: 'Full-Duplex WebSocket Stream',
    stack: 'Native WebSocket • Go WS Hub',
    summary:
      'Zero-polling bi-directional event push streaming live settled & flagged payments directly to the browser.',
    status: 'SCHEDULED',
  },
  {
    id: 'echarts-ops',
    dayLabel: 'DAY 60',
    title: 'Ops Throughput & Latency Deck',
    stack: 'Apache ECharts • Live Ring Buffer',
    summary:
      'Interactive canvas charts visualizing real-time TPS and sub-12ms P50/P95/P99 Fraud-ML inference latency.',
    status: 'SCHEDULED',
  },
  {
    id: 'shap-triage',
    dayLabel: 'DAY 61',
    title: 'Analyst Triage & SHAP Workbench',
    stack: 'TreeSHAP Attribution • 30-70 Queue',
    summary:
      'Human-in-the-loop review workbench displaying ranked SHAP risk drivers to emit confirmed ground-truth labels.',
    status: 'SCHEDULED',
  },
  {
    id: 'checkout-wire',
    dayLabel: 'DAYS 63–64',
    title: 'Merchant Checkout Simulator',
    stack: 'TanStack Query • Zero Mock Data',
    summary:
      'Live checkout demo firing authenticated payments through Go Gateway + ONNX scoring into the ops feed.',
    status: 'SCHEDULED',
  },
]);
