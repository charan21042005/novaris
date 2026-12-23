// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 5: OPERATIONS DASHBOARD & MLOPS CONSOLE (Phase 5, Day 57)
// FILE: frontend/src/components/VirtualDomProbe.tsx
// PURPOSE: Interactive Demonstrator of React 19 Virtual DOM Reconciliation
// ==============================================================================
//
// 📚 CONCEPT BOX FROM DAY 57 CURRICULUM:
//    "React lets you describe your UI as a function of state ('when this data
//     changes, the screen should look like this') instead of manually mutating
//     the page. It compares a virtual representation of the UI before and after
//     a state change and only updates the real page where something actually
//     changed."
//    Key idea: State changes -> React re-renders -> only the diff touches the real page.
//
// 🛠️ ENGINEERING RULES DEMONSTRATED IN THIS FILE:
//    1. Derived State Instead of Redundant State:
//       We do NOT store `activeBand` in a second `useState('CLEARED')` variable,
//       because keeping two states in sync manually invites `score=89, band='CLEARED'`
//       bugs! Instead we compute `bandForScore(probe.simulatedRiskScore)` cleanly
//       during render (`UI = f(state)`).
//    2. Functional State Updater `setProbe(prev => ...)`:
//       Guarantees `prev.renderCycle + 1` never loses clicks under React 19's
//       automatic batching even when updates fire back-to-back in < 1ms.
// ==============================================================================

import { useState } from 'react';
import type { VirtualDomProbeState } from '@/types/shell';

const INITIAL_PROBE_STATE: VirtualDomProbeState = {
  renderCycle: 1,
  lastMutationKind: 'INITIAL_MOUNT',
  mutatedAtIso: 'Booted cleanly (no state mutation yet)',
  simulatedRiskScore: 18,
};

/**
 * Computes the calibrated Phase 4 risk band label purely as a deterministic
 * function of integer score `0..100` (`0-30 CLEARED | 30-70 REVIEW | 70-100 DECLINED`).
 */
function bandForScore(score: number): 'CLEARED' | 'REVIEW' | 'DECLINED' {
  if (score >= 70) {
    return 'DECLINED';
  }
  if (score >= 30) {
    return 'REVIEW';
  }
  return 'CLEARED';
}

/**
 * Interactive component illustrating declarative React 19 state updates (`UI = f(state)`).
 * Clicking any probe button triggers a lightweight Virtual DOM tree comparison so only
 * the changed `<span>` text nodes commit to the DOM while sibling layout nodes stay untouched.
 */
export function VirtualDomProbe() {
  const [probe, setProbe] = useState<VirtualDomProbeState>(INITIAL_PROBE_STATE);

  function triggerMutation(kind: string, nextScore: number): void {
    // Pass updater callback `prev => ...` so rapid sequential clicks read exact latest state:
    setProbe((prev) => ({
      renderCycle: prev.renderCycle + 1,
      lastMutationKind: kind,
      mutatedAtIso: new Date().toISOString(),
      simulatedRiskScore: nextScore,
    }));
  }

  // Derived deterministically during render—impossible to desync from `simulatedRiskScore`:
  const activeBand = bandForScore(probe.simulatedRiskScore);

  return (
    <section className="nv-probe-card" aria-labelledby="vdom-probe-heading">
      <div>
        <span className="nv-eyebrow">Day 57 Concept Lab • UI = f(state)</span>
        <h2 id="vdom-probe-heading" className="nv-slot-title" style={{ fontSize: '1.25rem' }}>
          React 19 Virtual DOM Reconciliation Probe
        </h2>
        <p className="nv-hero-copy" style={{ marginTop: '0.55rem' }}>
          In imperative DOM scripting, developers manually call <code>document.getElementById</code>{' '}
          and imperatively rewrite elements, risking stale UI states. In React 19, calling{' '}
          <code>setProbe(...)</code> computes the next lightweight Virtual DOM snapshot, diffs it
          against the previous Fiber tree, and commits <strong>only</strong> the changed text nodes
          on the right while leaving the header, footer, and grid cards mounted untouched.
        </p>

        <div className="nv-probe-actions">
          <button
            type="button"
            className="nv-action-btn"
            onClick={() => triggerMutation('CLEAR_STATE_SAMPLE', 12)}
          >
            Trigger Low-Risk State (12)
          </button>
          <button
            type="button"
            className="nv-action-btn"
            onClick={() => triggerMutation('REVIEW_STATE_SAMPLE', 54)}
          >
            Trigger Triage State (54)
          </button>
          <button
            type="button"
            className="nv-action-btn"
            onClick={() => triggerMutation('DECLINE_STATE_SAMPLE', 89)}
          >
            Trigger High-Risk State (89)
          </button>
          <button
            type="button"
            className="nv-action-btn nv-action-btn--secondary"
            onClick={() => setProbe(INITIAL_PROBE_STATE)}
          >
            Reset Probe
          </button>
        </div>
      </div>

      {/* Live commit readout: React diffs strictly these five text children per click */}
      <div className="nv-probe-log" data-testid="vdom-probe-telemetry">
        <div className="nv-probe-kv">
          <span className="nv-probe-key">reconciliation_cycle</span>
          <span className="nv-probe-val" data-testid="probe-cycle-value">
            #{probe.renderCycle}
          </span>
        </div>
        <div className="nv-probe-kv">
          <span className="nv-probe-key">last_state_action</span>
          <span className="nv-probe-val" data-testid="probe-action-value">
            {probe.lastMutationKind}
          </span>
        </div>
        <div className="nv-probe-kv">
          <span className="nv-probe-key">probe_sample_score</span>
          <span className="nv-probe-val" data-testid="probe-score-value">
            {probe.simulatedRiskScore} / 100
          </span>
        </div>
        <div className="nv-probe-kv">
          <span className="nv-probe-key">derived_policy_band</span>
          <span className="nv-probe-val" data-testid="probe-band-value">
            {activeBand}
          </span>
        </div>
        <div className="nv-probe-kv">
          <span className="nv-probe-key">last_commit_utc</span>
          <span className="nv-probe-val">{probe.mutatedAtIso}</span>
        </div>
      </div>
    </section>
  );
}
