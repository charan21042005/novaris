// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 5: OPERATIONS DASHBOARD & MLOPS CONSOLE (Phase 5, Day 57)
// FILE: frontend/src/components/ShellHeader.tsx
// PURPOSE: Persistent Glassmorphic Header With Brand Shield, Mode Tabs & Density
// ==============================================================================
//
// 📚 REACT & ACCESSIBILITY ARCHITECTURE FOR BEGINNERS:
//    1. Module-Hoisted Constant Arrays (`VIEW_TABS`):
//       Defining `VIEW_TABS` OUTSIDE the component function means JavaScript allocates
//       it ONCE at module load instead of creating a brand-new array in memory on
//       every single re-render.
//
//    2. Inline Brand SVG vs External PNG/SVG Network Fetch:
//       Embedding our compact 2-path SVG shield directly in TSX eliminates an extra
//       HTTP round-trip (`zero` render-blocking image flash) and lets stroke colors
//       align cleanly with `--nv-accent-cyan` & `--nv-accent-emerald`.
//
//    3. Semantic ARIA Roles (`role="tablist"`, `role="tab"`, `aria-selected`):
//       Screen readers & Playwright/Testing Library locate interactive tabs purely
//       by accessible semantic role rather than fragile CSS class names.
// ==============================================================================

import type { ShellDensity, ShellEnvironmentConfig, ShellViewMode } from '@/types/shell';

interface ShellHeaderProps {
  readonly env: ShellEnvironmentConfig;
  readonly activeView: ShellViewMode;
  readonly density: ShellDensity;
  readonly onSelectView: (view: ShellViewMode) => void;
  readonly onToggleDensity: () => void;
}

// Hoisted static view descriptor array preventing unnecessary per-render allocations:
const VIEW_TABS: ReadonlyArray<{ readonly id: ShellViewMode; readonly label: string }> = [
  { id: 'canvas', label: 'Blank Shell' },
  { id: 'vdom-probe', label: 'Virtual DOM Probe' },
  { id: 'blueprint', label: 'Proxy & Architecture' },
];

/**
 * Top command bar anchored above the blank workspace. Because its JSX props stay
 * stable when child state inside `<VirtualDomProbe />` mutates, React's Virtual
 * DOM diff leaves `<header>` untouched in the live browser DOM.
 */
export function ShellHeader({
  env,
  activeView,
  density,
  onSelectView,
  onToggleDensity,
}: ShellHeaderProps) {
  return (
    <header className="nv-header" data-testid="novaris-shell-header">
      <div className="nv-header-inner">
        <div className="nv-brand">
          {/* Decorative logo mark hidden from assistive screen readers cleanly */}
          <div className="nv-brand-mark" aria-hidden="true">
            <svg width="22" height="22" viewBox="0 0 24 24" fill="none">
              <path
                d="M12 2.5L20 6v5.8c0 5.1-3.4 9.3-8 10.9-4.6-1.6-8-5.8-8-10.9V6l8-3.5z"
                stroke="#00E5FF"
                strokeWidth="1.9"
                strokeLinejoin="round"
              />
              <path
                d="M7.4 12.6h2.6l1.6-3.7 2.2 6.4 1.6-2.7h2.2"
                stroke="#00E676"
                strokeWidth="1.8"
                strokeLinecap="round"
                strokeLinejoin="round"
              />
            </svg>
          </div>
          <div>
            <div className="nv-brand-title-row">
              <h1 className="nv-brand-name">NOVARIS</h1>
              <span className="nv-phase-pill">{env.buildPhase}</span>
            </div>
            <p className="nv-brand-subtitle">
              Real-Time Settlement &amp; Adaptive Fraud Operations Console
            </p>
          </div>
        </div>

        <div className="nv-header-controls">
          <nav className="nv-tablist" role="tablist" aria-label="Shell workspace views">
            {VIEW_TABS.map((tab) => (
              <button
                key={tab.id}
                // Always specify `type="button"` so buttons never accidentally act as form submits:
                type="button"
                role="tab"
                className="nv-tab-btn"
                aria-selected={activeView === tab.id}
                onClick={() => onSelectView(tab.id)}
              >
                {tab.label}
              </button>
            ))}
          </nav>

          <button
            type="button"
            className="nv-density-btn"
            onClick={onToggleDensity}
            aria-label={`Switch layout density (current: ${density})`}
          >
            Density: {density}
          </button>

          <span className="nv-live-pill" data-testid="shell-live-indicator">
            <span className="nv-live-dot" aria-hidden="true" />
            SHELL LIVE • REACT {env.reactVersion}
          </span>
        </div>
      </div>
    </header>
  );
}
