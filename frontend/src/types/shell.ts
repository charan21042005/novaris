// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 5: OPERATIONS DASHBOARD & MLOPS CONSOLE (Phase 5, Day 57)
// FILE: frontend/src/types/shell.ts
// PURPOSE: Strict Immutable Domain Types for Day 57 Blank Shell & Phase 5 Slots
// ==============================================================================
//
// 📚 WHY STRICT TYPESCRIPT UNION TYPES MATTER FOR FINANCIAL UIs:
//    In JavaScript, passing `"day57"` vs `"Day_57"` or confusing millisecond vs
//    second values silently slips into production as `NaN` or `undefined`.
//    TypeScript's discriminated unions and `readonly` fields enforce valid UI
//    states AT COMPILE TIME (`0` runtime CPU overhead — types erase cleanly).
// ==============================================================================

/**
 * Active focus mode inside the Day 57 Operations Blank Shell.
 * Controls which workspace surface is mounted cleanly inside the React tree.
 */
export type ShellViewMode = 'canvas' | 'vdom-probe' | 'blueprint';

/**
 * Layout density preset toggling operator information spacing without layout shift.
 */
export type ShellDensity = 'comfortable' | 'compact';

/**
 * Explicit roadmap phase-5 activation status for each planned UI slot.
 * Zero mock financial data is rendered on Day 57; future modules display
 * their exact scheduled rollout day cleanly.
 */
export type ModuleSlotStatus = 'ACTIVE' | 'NEXT_DAY_58' | 'SCHEDULED';

/**
 * Metadata descriptor for each Week 9 / Week 10 Phase 5 capability slot.
 */
export interface Phase5ModuleDescriptor {
  readonly id: string;
  readonly dayLabel: string;
  readonly title: string;
  readonly stack: string;
  readonly summary: string;
  readonly status: ModuleSlotStatus;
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
 * Reactive state stored inside the Day 57 Virtual DOM Reconciliation Probe,
 * demonstrating `State Change -> Virtual Render -> Minimal DOM Commit`.
 */
export interface VirtualDomProbeState {
  readonly renderCycle: number;
  readonly lastMutationKind: string;
  readonly mutatedAtIso: string;
  readonly simulatedRiskScore: number;
}
