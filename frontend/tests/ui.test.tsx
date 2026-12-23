// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 5: OPERATIONS DASHBOARD & MLOPS CONSOLE (Phase 5, Day 58)
// FILE: frontend/tests/ui.test.tsx
// PURPOSE: Automated Verification of Shadcn Primitives, `cn()`, Navigation & Themes
// ==============================================================================

import { fireEvent, render, screen, within } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { App } from '@/App';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { cn } from '@/lib/utils';

describe('NOVARIS Day 58 — TailwindCSS v4 + Shadcn UI Layout, Navigation & Dual Theming', () => {
  it('cn() resolves conflicting Tailwind utilities cleanly (override wins deterministically)', () => {
    expect(cn('px-4 py-2 text-sm', 'px-2', false && 'hidden', 'bg-card')).toBe(
      'py-2 text-sm px-2 bg-card',
    );
  });

  it('renders Shadcn Button asChild Link and Badge status tones cleanly', () => {
    render(
      <div>
        <Button asChild variant="outline">
          <a href="#test-route">Custom Anchor Button</a>
        </Button>
        <Badge variant="emerald">VERIFIED</Badge>
      </div>,
    );

    const anchor = screen.getByRole('link', { name: 'Custom Anchor Button' });
    expect(anchor).toHaveAttribute('href', '#test-route');
    expect(screen.getByText('VERIFIED')).toHaveAttribute('data-slot', 'badge');
  });

  it('toggles global theme polarity cleanly between dark obsidian and light institutional slate', () => {
    render(<App />);

    const frame = screen.getByTestId('novaris-app-frame');
    expect(frame).toHaveAttribute('data-theme', 'dark');
    expect(document.documentElement).toHaveAttribute('data-theme', 'dark');
    expect(document.documentElement.classList.contains('dark')).toBe(true);

    fireEvent.click(screen.getByTestId('theme-toggle-btn'));
    expect(frame).toHaveAttribute('data-theme', 'light');
    expect(document.documentElement).toHaveAttribute('data-theme', 'light');
    expect(document.documentElement.classList.contains('dark')).toBe(false);

    fireEvent.click(screen.getByTestId('theme-toggle-btn'));
    expect(frame).toHaveAttribute('data-theme', 'dark');
  });

  it('supports desktop sidebar collapse and full scheduled route navigation across Days 59–70', () => {
    render(<App />);

    const desktopAside = screen.getByTestId('desktop-sidebar-nav');
    expect(desktopAside).toHaveAttribute('data-collapsed', 'false');

    fireEvent.click(screen.getByRole('button', { name: /Collapse sidebar navigation/i }));
    expect(desktopAside).toHaveAttribute('data-collapsed', 'true');

    fireEvent.click(screen.getByRole('button', { name: /Expand sidebar navigation/i }));
    expect(desktopAside).toHaveAttribute('data-collapsed', 'false');

    // Navigate via desktop sidebar to scheduled Day 61 Triage UI route:
    fireEvent.click(within(desktopAside).getByRole('button', { name: /Analyst SHAP Triage/i }));
    expect(screen.getByTestId('scheduled-route-triage')).toBeInTheDocument();

    // Navigate back cleanly via placeholder footer button:
    fireEvent.click(screen.getByRole('button', { name: /Return to UI Foundation Shell/i }));
    expect(
      screen.getByRole('heading', {
        name: /Blank Operations Shell Verified & Styled Across Responsive Viewports/i,
      }),
    ).toBeInTheDocument();
  });

  it('opens mobile navigation drawer, switches route, and auto-closes cleanly', () => {
    render(<App />);

    expect(screen.queryByTestId('mobile-nav-drawer')).not.toBeInTheDocument();

    fireEvent.click(screen.getByTestId('mobile-nav-trigger'));
    const drawer = screen.getByTestId('mobile-nav-drawer');
    expect(drawer).toBeInTheDocument();

    fireEvent.click(within(drawer).getByRole('button', { name: /Checkout Simulator/i }));
    expect(screen.queryByTestId('mobile-nav-drawer')).not.toBeInTheDocument();
    expect(screen.getByTestId('scheduled-route-checkout')).toBeInTheDocument();
  });
});
