// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 5: OPERATIONS DASHBOARD & MLOPS CONSOLE (Phase 5, Day 57)
// FILE: frontend/src/vite-env.d.ts
// PURPOSE: TypeScript Ambient Augmentation for Vite Client & Typed Env Variables
// ==============================================================================

/// <reference types="vite/client" />

/**
 * Strongly types every browser-exposed (`VITE_*`) environment variable injected
 * by Vite at build/dev time so typos (e.g. `import.meta.env.VITE_GATWAY_URL`) fail
 * loudly during `tsc --noEmit` before shipping to production.
 */
interface ImportMetaEnv {
  readonly VITE_APP_TITLE?: string;
  readonly VITE_GATEWAY_URL?: string;
  readonly VITE_FRAUD_ML_URL?: string;
  readonly VITE_WS_URL?: string;
}

// Required global augmentation wrapper so TypeScript treats `ImportMeta` as an
// extensible ambient interface inside ES module compilation (`isolatedModules`).
interface ImportMeta {
  readonly env: ImportMetaEnv;
}
