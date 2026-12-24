// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 5: OPERATIONS DASHBOARD & MLOPS CONSOLE (Phase 5, Days 57–58)
// FILE: frontend/src/types/shell.ts
// PURPOSE: Strict Immutable Domain Types for Shell Layout, Nav Routes & Themes
// ==============================================================================

/**
 * Primary navigation routes across the Day 58 layout & upcoming Phase 5 modules.
 * Preserves Day 57's `canvas`, `vdom-probe`, and `blueprint` routes while adding
 * explicit UI placeholders for Days 59–70 features before wiring live data.
 */
export type ShellViewMode =
  | 'canvas'
  | 'telemetry'
  | 'triage'
  | 'checkout'
  | 'mlops'
  | 'vdom-probe'
  | 'blueprint';

/**
 * Layout density preset toggling operator spacing cleanly without layout shift.
 */
export type ShellDensity = 'comfortable' | 'compact';

/**
 * Dual banking UI color themes (`dark` obsidian command center vs `light` daylight).
 */
export type ShellThemeMode = 'dark' | 'light';

/**
 * Explicit roadmap phase-5 activation status for each UI route & module card.
 */
export type ModuleSlotStatus =
  | 'ACTIVE'
  | 'NEXT_DAY_59'
  | 'NEXT_DAY_60'
  | 'NEXT_DAY_61'
  | 'SCHEDULED';

/**
 * Metadata descriptor for each Week 9 / Week 10 Phase 5 capability slot.
 */
export interface Phase5ModuleDescriptor {
  readonly id: string;
  readonly route: ShellViewMode;
  readonly dayLabel: string;
  readonly title: string;
  readonly stack: string;
  readonly summary: string;
  readonly status: ModuleSlotStatus;
}

/**
 * Navigation rail item descriptor driving both desktop sidebar & mobile drawer.
 */
export interface ShellNavItem {
  readonly id: ShellViewMode;
  readonly label: string;
  readonly shortBadge: string;
  readonly section: 'Workspace' | 'Scheduled Modules' | 'Engineering Labs';
  readonly description: string;
}

/**
 * Immutable runtime configuration derived from Vite environment variables.
 */
export interface ShellEnvironmentConfig {
  readonly appName: string;
  readonly buildPhase: string;
  readonly reactVersion: string;
  readonly gatewayBaseUrl: string;
  readonly fraudMlBaseUrl: string;
  readonly webSocketUrl: string;
  readonly isStrictDevMode: boolean;
}

/**
 * Reactive state stored inside the Virtual DOM Reconciliation Probe.
 */
export interface VirtualDomProbeState {
  readonly renderCycle: number;
  readonly lastMutationKind: string;
  readonly mutatedAtIso: string;
  readonly simulatedRiskScore: number;
}
