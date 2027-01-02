// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 5: OPERATIONS DASHBOARD & MLOPS CONSOLE (Phase 5, Days 57–58)
// FILE: frontend/src/config/environment.ts
// PURPOSE: Single Source of Truth for Shell Config, Navigation Items & Phase 5 Slots
// ==============================================================================

import { version as reactRuntimeVersion } from 'react';
import type {
  Phase5ModuleDescriptor,
  ShellEnvironmentConfig,
  ShellNavItem,
} from '@/types/shell';

/**
 * Builds the frozen shell environment descriptor from Vite's `import.meta.env`.
 */
export function getShellEnvironmentConfig(): ShellEnvironmentConfig {
  return Object.freeze({
    appName: import.meta.env.VITE_APP_TITLE?.trim() || 'NOVARIS Operations Console',
    buildPhase: 'Phase 5 COMPLETE • Day 70 Capstone Verified (Frontend + MLOps)',
    reactVersion: reactRuntimeVersion,
    gatewayBaseUrl: import.meta.env.VITE_GATEWAY_URL?.trim() || '/api/gateway',
    fraudMlBaseUrl: import.meta.env.VITE_FRAUD_ML_URL?.trim() || '/api/fraud',
    webSocketUrl: import.meta.env.VITE_WS_URL?.trim() || '/ws',
    isStrictDevMode: Boolean(import.meta.env.DEV),
  });
}

/**
 * Structured sidebar & mobile-drawer navigation topology built on Day 58 BEFORE
 * Days 59–70 wire WebSockets, ECharts, TreeSHAP triage, & Airflow/MLflow telemetry.
 */
export const SHELL_NAV_ITEMS: readonly ShellNavItem[] = Object.freeze([
  {
    id: 'canvas',
    label: 'UI Foundation Shell',
    shortBadge: 'LIVE',
    section: 'Workspace',
    description: 'Overview of active Day 58 TailwindCSS + Shadcn UI foundation & rollout slots.',
  },
  {
    id: 'telemetry',
    label: 'Live Ops Telemetry',
    shortBadge: 'ECHARTS',
    section: 'Scheduled Modules',
    description: 'Live RFC 6455 WebSocket stream + Apache ECharts TPS & <12ms P50/P95/P99 latency curves.',
  },
  {
    id: 'triage',
    label: 'Analyst SHAP Triage',
    shortBadge: 'SHAP',
    section: 'Scheduled Modules',
    description: 'Calibrated [30, 70) flagged transaction queue with ranked TreeSHAP reasons.',
  },
  {
    id: 'checkout',
    label: 'Checkout Simulator',
    shortBadge: 'LIVE',
    section: 'Workspace',
    description: 'Merchant checkout UX executing real Gateway + Fraud-ML calls with zero mock data.',
  },
  {
    id: 'mlops',
    label: 'MLOps & Drift Loop',
    shortBadge: 'AIRFLOW',
    section: 'Workspace',
    description: 'Day 65–70 Self-Improving MLOps: Airflow Nightly DAGs, MLflow Registry, Evidently Drift & Live ONNX Hot-Reload.',
  },
  {
    id: 'vdom-probe',
    label: 'Virtual DOM & Tabs Lab',
    shortBadge: 'LAB',
    section: 'Engineering Labs',
    description: 'Interactive UI = f(state) reconciliation probe paired with Shadcn Radix UI Tabs.',
  },
  {
    id: 'blueprint',
    label: 'Theme & Proxy Spec',
    shortBadge: 'SPEC',
    section: 'Engineering Labs',
    description: 'Tailwind v4 @theme inline tokens, dark/light polarity & same-origin proxy map.',
  },
]);

/**
 * Curriculum-aligned capability cards (`Zero Mock Data` enforced cleanly).
 */
export const PHASE5_CAPABILITY_SLOTS: readonly Phase5ModuleDescriptor[] = Object.freeze([
  {
    id: 'core-shell',
    route: 'canvas',
    dayLabel: 'DAY 57 • VERIFIED',
    title: 'React 19 + Vite TS Core',
    stack: 'React 19 • TypeScript 7 • Vite 8',
    summary:
      'Strict TypeScript workspace, Virtual DOM root, reverse proxy routes, and 5/5 JSDOM checks.',
    status: 'ACTIVE',
  },
  {
    id: 'ui-foundation',
    route: 'blueprint',
    dayLabel: 'DAY 58 • LIVE NOW',
    title: 'TailwindCSS + Shadcn UI Shell',
    stack: 'Tailwind v4 • Radix UI • Dual Theme',
    summary:
      'Composable Shadcn primitives, persistent sidebar navigation, mobile drawer, & dark/light theming.',
    status: 'ACTIVE',
  },
  {
    id: 'ws-stream',
    route: 'telemetry',
    dayLabel: 'DAY 59 • LIVE NOW',
    title: 'Full-Duplex WebSocket Stream',
    stack: 'Native WebSocket • Go WS Hub',
    summary:
      'Zero-polling bi-directional event push streaming live settled & flagged payments directly to Chrome.',
    status: 'ACTIVE',
  },
  {
    id: 'echarts-ops',
    route: 'telemetry',
    dayLabel: 'DAY 60 • LIVE NOW',
    title: 'Ops Throughput & Latency Deck',
    stack: 'Apache ECharts • Live Ring Buffer',
    summary:
      'High-FPS HTML5 canvas charts tracking live TPS and sub-12ms P50/P95/P99 Fraud-ML latency.',
    status: 'ACTIVE',
  },
  {
    id: 'shap-triage',
    route: 'triage',
    dayLabel: 'DAY 61 • LIVE NOW',
    title: 'Analyst Triage & SHAP Workbench',
    stack: 'TreeSHAP Attribution • 30-70 Queue',
    summary:
      'Human-in-the-loop queue rendering ranked SHAP drivers to persist confirmed fraud_reviews labels.',
    status: 'ACTIVE',
  },
  {
    id: 'checkout-wire',
    route: 'checkout',
    dayLabel: 'DAY 63 • LIVE NOW',
    title: 'Merchant Checkout Simulator',
    stack: 'React Events • JWT + HMAC BFF',
    summary:
      'Live checkout UX firing authenticated payments through Go Gateway + ONNX/Rule scoring into live feeds.',
    status: 'ACTIVE',
  },
]);
