// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 5: OPERATIONS DASHBOARD & MLOPS CONSOLE (Phase 5, Day 58)
// FILE: frontend/tests/ui.test.tsx
// PURPOSE: Automated Verification of Shadcn Primitives, `cn()`, Navigation & Themes
// ==============================================================================
//
// 📚 WHY TEST BOTH RUNTIME CLASSES (`cn()`) AND DOM INTERACTIONS (`Drawer`, `Theme`)?
//    1. `cn()` checks prove Tailwind utility collision resolution mathematically
//       (`px-2` replaces `px-4`, leaving non-conflicting `py-2` & `text-sm` intact).
//    2. `Button asChild` proves Radix Slot composes valid `<a>` anchors cleanly.
//    3. `theme-toggle-btn` asserts BOTH shell attributes AND root `<html>`
//       `data-theme` / `.dark` mutations so future Radix portals stay themed.
//    4. `desktop-sidebar-nav` + `mobile-nav-drawer` verify responsive navigation
//       flows end-to-end without leaving stale mobile overlays on route selection.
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

    // Flip to Daylight Slate theme and confirm root `<html>` & `.dark` stay synchronized:
    fireEvent.click(screen.getByTestId('theme-toggle-btn'));
    expect(frame).toHaveAttribute('data-theme', 'light');
    expect(document.documentElement).toHaveAttribute('data-theme', 'light');
    expect(document.documentElement.classList.contains('dark')).toBe(false);

    // Flip back to Dark Obsidian:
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

    // Navigate via desktop sidebar to live Day 61 Analyst SHAP Triage route:
    fireEvent.click(within(desktopAside).getByRole('button', { name: /Analyst SHAP Triage/i }));
    expect(screen.getByTestId('analyst-triage-pane')).toBeInTheDocument();

    // Navigate via desktop sidebar to live Day 63 Checkout Simulator route:
    fireEvent.click(within(desktopAside).getByRole('button', { name: /Checkout Simulator/i }));
    expect(screen.getByTestId('checkout-simulator-pane')).toBeInTheDocument();

    // Navigate via desktop sidebar to scheduled Week 10 MLOps & Drift route & confirm placeholder:
    fireEvent.click(within(desktopAside).getByRole('button', { name: /MLOps & Drift Loop/i }));
    expect(screen.getByTestId('scheduled-route-mlops')).toBeInTheDocument();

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

    // Selecting any route inside the mobile drawer navigates AND dismisses drawer cleanly:
    fireEvent.click(within(drawer).getByRole('button', { name: /MLOps & Drift Loop/i }));
    expect(screen.queryByTestId('mobile-nav-drawer')).not.toBeInTheDocument();
    expect(screen.getByTestId('scheduled-route-mlops')).toBeInTheDocument();
  });
});
