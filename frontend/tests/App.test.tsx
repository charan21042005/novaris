// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 5: OPERATIONS DASHBOARD & MLOPS CONSOLE (Phase 5, Days 57–58)
// FILE: frontend/tests/App.test.tsx
// PURPOSE: Automated Verification of React 19 Shell, Virtual DOM Diff & Config
// ==============================================================================

import { fireEvent, render, screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { App } from '@/App';
import { PHASE5_CAPABILITY_SLOTS, getShellEnvironmentConfig } from '@/config/environment';

describe('NOVARIS Days 57–58 — React 19 + TypeScript + Vite + Tailwind + Shadcn Shell', () => {
  it('renders the styled blank shell header, live React 19 badge, and zero-mock workspace', () => {
    render(<App />);

    expect(screen.getByRole('heading', { name: 'NOVARIS' })).toBeInTheDocument();
    expect(screen.getByTestId('shell-live-indicator')).toHaveTextContent(/SHELL LIVE • REACT 19/i);
    expect(
      screen.getByRole('heading', {
        name: /Blank Operations Shell Verified & Styled Across Responsive Viewports/i,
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
      'ACTIVE',
    );
    expect(screen.getByTestId('module-slot-ws-stream')).toHaveAttribute(
      'data-status',
      'ACTIVE',
    );
    expect(screen.getByTestId('module-slot-echarts-ops')).toHaveAttribute(
      'data-status',
      'ACTIVE',
    );
    expect(screen.getByTestId('module-slot-shap-triage')).toHaveAttribute(
      'data-status',
      'NEXT_DAY_61',
    );
  });

  it('demonstrates Virtual DOM reconciliation: state updates re-render only changed nodes while header stays mounted', () => {
    render(<App />);

    const headerBefore = screen.getByTestId('novaris-shell-header');

    fireEvent.click(screen.getByRole('tab', { name: 'Virtual DOM Probe' }));
    expect(screen.getByTestId('probe-cycle-value')).toHaveTextContent('#1');
    expect(screen.getByTestId('probe-band-value')).toHaveTextContent('CLEARED');

    fireEvent.click(screen.getByRole('button', { name: /Trigger Triage State \(54\)/i }));
    expect(screen.getByTestId('probe-cycle-value')).toHaveTextContent('#2');
    expect(screen.getByTestId('probe-score-value')).toHaveTextContent('54 / 100');
    expect(screen.getByTestId('probe-band-value')).toHaveTextContent('REVIEW');

    fireEvent.click(screen.getByRole('button', { name: /Trigger High-Risk State \(89\)/i }));
    expect(screen.getByTestId('probe-cycle-value')).toHaveTextContent('#3');
    expect(screen.getByTestId('probe-band-value')).toHaveTextContent('DECLINED');

    expect(screen.getByTestId('novaris-shell-header')).toBe(headerBefore);
  });

  it('toggles layout density attribute and switches to Proxy & Theme Spec tab cleanly', () => {
    render(<App />);

    const frame = screen.getByTestId('novaris-app-frame');
    expect(frame).toHaveAttribute('data-density', 'comfortable');

    fireEvent.click(screen.getByRole('button', { name: /Switch layout density/i }));
    expect(frame).toHaveAttribute('data-density', 'compact');

    fireEvent.click(screen.getByRole('tab', { name: 'Proxy & Architecture' }));
    expect(
      screen.getByRole('heading', {
        name: /Polyglot Frontend-to-Backend Routing & Theme Polarity Specification/i,
      }),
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
