// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 5: OPERATIONS DASHBOARD & MLOPS CONSOLE (Phase 5, Day 57)
// FILE: frontend/src/components/BlankWorkspaceCanvas.tsx
// PURPOSE: Day 57 Certified Blank Operations Shell & Week 9 Capability Slots
// ==============================================================================
//
// 📚 WHY REACT FRAGMENTS (`<>...</>`) + STABLE LIST KEYS (`key={slot.id}`)?
//    1. React Fragments (`<>...</>`):
//       Every component must return one root JSX node. Wrapping two sibling
//       `<section>` tags inside `<>...</>` satisfies React's single-root rule
//       WITHOUT inserting a useless wrapper `<div>` into the live HTML tree!
//
//    2. Stable `key={slot.id}` in `.map(...)`:
//       React's $O(n)$ Fiber reconciler uses `key` to match items between renders.
//       Never use array index (`idx`) for dynamic financial queues—when live WebSocket
//       rows prepend at index `0`, immutable IDs prevent DOM row mis-attribution!
// ==============================================================================

import { PHASE5_CAPABILITY_SLOTS } from '@/config/environment';
import type { ShellEnvironmentConfig } from '@/types/shell';

interface BlankWorkspaceCanvasProps {
  readonly env: ShellEnvironmentConfig;
}

/**
 * Primary Day 57 blank shell canvas.
 * Intentionally renders ZERO mocked transaction numbers or fabricated balances
 * so Day 59 WebSockets and Day 64 TanStack Query plug cleanly into real sockets.
 */
export function BlankWorkspaceCanvas({ env }: BlankWorkspaceCanvasProps) {
  return (
    <>
      <section className="nv-hero-panel" aria-labelledby="day57-shell-heading">
        <div>
          <span className="nv-eyebrow">Day 57 Milestone • Vite Native ESM Dev Shell</span>
          <h2 id="day57-shell-heading" className="nv-hero-title">
            Blank Operations Shell Verified &amp; Ready for Phase 5 Modules
          </h2>
          <p className="nv-hero-copy">
            React 19&apos;s Virtual DOM root is mounted in strict TypeScript mode atop Vite&apos;s
            native ES module server. Zero mock financial figures are loaded here—each module card
            below marks the exact engineering day where Tailwind/Shadcn theming, live WebSocket
            streams, ECharts telemetry, TreeSHAP analyst triage, and checkout simulation attach.
          </p>
        </div>

        {/* Live runtime specification summary read straight from Vite + React runtime */}
        <div className="nv-telemetry-grid" aria-label="Frontend runtime specification">
          <div className="nv-stat-tile">
            <span className="nv-stat-label">UI Engine</span>
            <span className="nv-stat-value">React {env.reactVersion}</span>
          </div>
          <div className="nv-stat-tile">
            <span className="nv-stat-label">Type System</span>
            <span className="nv-stat-value">TypeScript Strict</span>
          </div>
          <div className="nv-stat-tile">
            <span className="nv-stat-label">Gateway Proxy</span>
            <span className="nv-stat-value">{env.gatewayBaseUrl}</span>
          </div>
          <div className="nv-stat-tile">
            <span className="nv-stat-label">Fraud-ML Proxy</span>
            <span className="nv-stat-value">{env.fraudMlBaseUrl}</span>
          </div>
        </div>
      </section>

      <section aria-labelledby="week9-slots-heading">
        <div className="nv-section-head">
          <h3 id="week9-slots-heading" className="nv-section-title">
            Week 9 Operations Shell Slots (Days 57–64 Progressive Rollout)
          </h3>
          <p className="nv-section-note">Zero mock transactions • Live data starts Day 59</p>
        </div>

        <div className="nv-slot-grid" style={{ marginTop: '0.85rem' }}>
          {PHASE5_CAPABILITY_SLOTS.map((slot) => (
            <article
              key={slot.id}
              className="nv-slot-card"
              data-status={slot.status}
              data-testid={`module-slot-${slot.id}`}
            >
              <div className="nv-slot-top">
                <span className="nv-badge" data-tone={slot.status}>
                  {slot.dayLabel}
                </span>
              </div>
              <h4 className="nv-slot-title">{slot.title}</h4>
              <span className="nv-slot-stack">{slot.stack}</span>
              <p className="nv-slot-summary">{slot.summary}</p>
            </article>
          ))}
        </div>
      </section>
    </>
  );
}
