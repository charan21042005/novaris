// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 5: OPERATIONS DASHBOARD & MLOPS CONSOLE (Phase 5, Day 57)
// FILE: frontend/tests/App.test.tsx
// PURPOSE: Automated Verification of React 19 Shell, Virtual DOM Diff & Config
// ==============================================================================
//
// 📚 TESTING LIBRARY PHILOSOPHY (`Arrange -> Act -> Assert`):
//    Instead of peeking into private React hooks, these specs interact via true
//    browser ARIA roles (`role="tab"`, `role="button"`, `role="heading"`). Spec #3
//    explicitly captures the `<header>` DOM object reference BEFORE clicking
//    Virtual DOM Probe actions and asserts strict JS reference equality (`toBe`)
//    afterward—mathematically proving selective Fiber diffing left `<header>` intact!
// ==============================================================================

import { fireEvent, render, screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { App } from '@/App';
import { PHASE5_CAPABILITY_SLOTS, getShellEnvironmentConfig } from '@/config/environment';

describe('NOVARIS Day 57 — React 19 + TypeScript + Vite Operations Blank Shell', () => {
  it('renders the blank shell header, live React 19 badge, and zero-mock workspace', () => {
    render(<App />);

    expect(screen.getByRole('heading', { name: 'NOVARIS' })).toBeInTheDocument();
    expect(screen.getByTestId('shell-live-indicator')).toHaveTextContent(/SHELL LIVE • REACT 19/i);
    expect(
      screen.getByRole('heading', {
        name: /Blank Operations Shell Verified & Ready for Phase 5 Modules/i,
      }),
    ).toBeInTheDocument();
    expect(screen.getByTestId('novaris-shell-footer')).toHaveTextContent(/Zero Mock Data/i);
  });

  it('registers all six Week 9 progressive capability slots cleanly without fake transactions', () => {
    render(<App />);

    expect(PHASE5_CAPABILITY_SLOTS).toHaveLength(6);
    for (const slot of PHASE5_CAPABILITY_SLOTS) {
      expect(screen.getByTestId(`module-slot-${slot.id}`)).toHaveTextContent(slot.title);
    }
    expect(screen.getByTestId('module-slot-core-shell')).toHaveAttribute('data-status', 'ACTIVE');
    expect(screen.getByTestId('module-slot-ui-foundation')).toHaveAttribute(
      'data-status',
      'NEXT_DAY_58',
    );
  });

  it('demonstrates Virtual DOM reconciliation: state updates re-render only changed nodes while header stays mounted', () => {
    render(<App />);

    // Capture exact live DOM reference to `<header>` before triggering child state changes:
    const headerBefore = screen.getByTestId('novaris-shell-header');

    // Switch tab to the interactive Virtual DOM probe:
    fireEvent.click(screen.getByRole('tab', { name: 'Virtual DOM Probe' }));
    expect(screen.getByTestId('probe-cycle-value')).toHaveTextContent('#1');
    expect(screen.getByTestId('probe-band-value')).toHaveTextContent('CLEARED');

    // Trigger triage score mutation (`54` -> REVIEW band):
    fireEvent.click(screen.getByRole('button', { name: /Trigger Triage State \(54\)/i }));
    expect(screen.getByTestId('probe-cycle-value')).toHaveTextContent('#2');
    expect(screen.getByTestId('probe-score-value')).toHaveTextContent('54 / 100');
    expect(screen.getByTestId('probe-band-value')).toHaveTextContent('REVIEW');

    // Trigger decline score mutation (`89` -> DECLINED band):
    fireEvent.click(screen.getByRole('button', { name: /Trigger High-Risk State \(89\)/i }));
    expect(screen.getByTestId('probe-cycle-value')).toHaveTextContent('#3');
    expect(screen.getByTestId('probe-band-value')).toHaveTextContent('DECLINED');

    // Verify exact DOM node identity of `<header>` did NOT unmount/remount across state diffs:
    expect(screen.getByTestId('novaris-shell-header')).toBe(headerBefore);
  });

  it('toggles layout density attribute and switches to Proxy & Architecture tab cleanly', () => {
    render(<App />);

    const frame = screen.getByTestId('novaris-app-frame');
    expect(frame).toHaveAttribute('data-density', 'comfortable');

    fireEvent.click(screen.getByRole('button', { name: /Switch layout density/i }));
    expect(frame).toHaveAttribute('data-density', 'compact');

    fireEvent.click(screen.getByRole('tab', { name: 'Proxy & Architecture' }));
    expect(
      screen.getByRole('heading', { name: /Polyglot Frontend-to-Backend Routing Topology/i }),
    ).toBeInTheDocument();
  });

  it('exposes frozen same-origin dev proxy defaults in shell environment config', () => {
    const config = getShellEnvironmentConfig();

    expect(Object.isFrozen(config)).toBe(true);
    expect(config.reactVersion.startsWith('19.')).toBe(true);
    expect(config.gatewayBaseUrl).toBe('/api/gateway');
    expect(config.fraudMlBaseUrl).toBe('/api/fraud');
    expect(config.webSocketUrl).toBe('/ws');
  });
});
