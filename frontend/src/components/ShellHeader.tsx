// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 5: OPERATIONS DASHBOARD & MLOPS CONSOLE (Phase 5, Days 57–58)
// FILE: frontend/src/components/ShellHeader.tsx
// PURPOSE: Sticky Tailwind + Shadcn Command Header With Mobile Drawer & Theme Toggle
// ==============================================================================
//
// 📚 RESPONSIVE CHROME & BACKDROP GLAZING EXPLAINED:
//    1. `sticky top-0 z-30 bg-card/80 backdrop-blur-lg`:
//       Combines Tailwind v4 CSS color mixing (`80%` surface opacity) with GPU
//       frosted glass blur so scrolling triage rows glide subtly behind the bar.
//    2. Responsive Progressive Controls:
//       - `lg:hidden`: Hamburger drawer button appears ONLY on phones/tablets
//         (`<1024px`), hiding cleanly once desktop `SidebarNav` renders on screen.
//       - `hidden sm:block`: Subtitle hides cleanly on compact `375px` phones so
//         action controls never clip horizontally.
// ==============================================================================

import { Menu, Moon, Radio, Sun } from 'lucide-react';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import type {
  ShellDensity,
  ShellEnvironmentConfig,
  ShellThemeMode,
  ShellViewMode,
} from '@/types/shell';
import type { WsConnectionState } from '@/types/telemetry';

interface ShellHeaderProps {
  readonly env: ShellEnvironmentConfig;
  readonly activeView: ShellViewMode;
  readonly density: ShellDensity;
  readonly theme: ShellThemeMode;
  readonly mobileNavOpen: boolean;
  readonly wsConnectionState?: WsConnectionState;
  readonly wsEventsCount?: number;
  readonly onSelectView: (view: ShellViewMode) => void;
  readonly onToggleDensity: () => void;
  readonly onToggleTheme: () => void;
  readonly onOpenMobileNav: () => void;
}

// Hoisted static array avoiding per-render heap allocation across state toggles:
const QUICK_TABS: ReadonlyArray<{ readonly id: ShellViewMode; readonly label: string }> = [
  { id: 'canvas', label: 'Blank Shell' },
  { id: 'checkout', label: 'Checkout Simulator' },
  { id: 'telemetry', label: 'Live WS Stream' },
  { id: 'triage', label: 'Analyst Triage' },
  { id: 'vdom-probe', label: 'Virtual DOM Probe' },
  { id: 'blueprint', label: 'Proxy & Architecture' },
];

function wsStatusBadgeTone(state?: WsConnectionState): 'emerald' | 'amber' | 'outline' {
  if (state === 'connected') return 'emerald';
  if (state === 'connecting' || state === 'reconnecting') return 'amber';
  return 'outline';
}

function wsStatusShortText(state?: WsConnectionState, count = 0): string {
  if (state === 'connected') return `WS LIVE • ${count}`;
  if (state === 'connecting') return 'WS DIALING';
  if (state === 'reconnecting') return 'WS RETRY';
  return 'WS STANDBY';
}

/**
 * Sticky top command bar powered cleanly by Tailwind v4 backdrop glass utilities
 * and Shadcn UI Button/Badge primitives.
 */
export function ShellHeader({
  env,
  activeView,
  density,
  theme,
  mobileNavOpen,
  wsConnectionState,
  wsEventsCount = 0,
  onSelectView,
  onToggleDensity,
  onToggleTheme,
  onOpenMobileNav,
}: ShellHeaderProps) {
  return (
    <header
      className="sticky top-0 z-30 border-b border-border bg-card/80 backdrop-blur-lg"
      data-testid="novaris-shell-header"
    >
      <div className="mx-auto flex max-w-[1600px] flex-wrap items-center justify-between gap-3 px-4 py-3 sm:px-6">
        <div className="flex items-center gap-3">
          {/* Mobile-only slide-over drawer trigger (`< 1024px`) */}
          <Button
            variant="outline"
            size="icon"
            className="lg:hidden"
            onClick={onOpenMobileNav}
            aria-label="Open navigation menu"
            aria-expanded={mobileNavOpen}
            data-testid="mobile-nav-trigger"
          >
            <Menu />
          </Button>

          {/* Inline zero-HTTP SVG brand emblem aligned with telemetry palette */}
          <div
            className="grid h-10 w-10 shrink-0 place-items-center rounded-xl border border-primary/35 bg-gradient-to-br from-cyan-400/20 to-emerald-400/15 shadow-sm"
            aria-hidden="true"
          >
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
            <div className="flex items-center gap-2">
              <h1 className="m-0 text-base font-bold tracking-[0.08em] text-foreground">NOVARIS</h1>
              <Badge variant="cyan">{env.buildPhase}</Badge>
            </div>
            <p className="m-0 hidden text-xs text-muted-foreground sm:block">
              Real-Time Settlement &amp; Adaptive Fraud Operations Console
            </p>
          </div>
        </div>

        <div className="flex flex-wrap items-center gap-2 sm:gap-2.5">
          {/* Quick workspace switcher preserving direct keyboard/ARIA access */}
          <nav
            className="hidden sm:inline-flex items-center gap-1 rounded-xl border border-border bg-muted/70 p-1"
            role="tablist"
            aria-label="Shell workspace views"
          >
            {QUICK_TABS.map((tab) => {
              const selected = activeView === tab.id;
              return (
                <button
                  key={tab.id}
                  type="button"
                  role="tab"
                  aria-selected={selected}
                  onClick={() => onSelectView(tab.id)}
                  className={
                    selected
                      ? 'rounded-lg bg-primary/18 px-3 py-1.5 text-xs font-semibold text-foreground ring-1 ring-primary/40 transition-all cursor-pointer'
                      : 'rounded-lg px-3 py-1.5 text-xs font-semibold text-muted-foreground hover:text-foreground transition-all cursor-pointer'
                  }
                >
                  {tab.label}
                </button>
              );
            })}
          </nav>

          <Button
            variant="outline"
            size="sm"
            onClick={onToggleDensity}
            aria-label={`Switch layout density (current: ${density})`}
            className="font-mono text-xs"
          >
            Density: {density}
          </Button>

          {/* Dual-polarity institutional theme switcher (Obsidian Dark <-> Daylight Slate) */}
          <Button
            variant="outline"
            size="sm"
            onClick={onToggleTheme}
            aria-label={`Switch color theme (current: ${theme})`}
            data-testid="theme-toggle-btn"
            className="font-mono text-xs"
          >
            {theme === 'dark' ? (
              <Sun className="h-3.5 w-3.5 text-amber-400" />
            ) : (
              <Moon className="h-3.5 w-3.5 text-sky-600" />
            )}
            <span>{theme === 'dark' ? 'Theme: dark' : 'Theme: light'}</span>
          </Button>

          <button
            type="button"
            onClick={() => onSelectView('telemetry')}
            className="cursor-pointer rounded-full focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
            title="Open Day 59 Live WebSocket Telemetry Stream"
            data-testid="header-ws-status-pill"
          >
            <Badge variant={wsStatusBadgeTone(wsConnectionState)} className="py-1 px-2.5">
              <Radio className="h-3 w-3" />
              {wsStatusShortText(wsConnectionState, wsEventsCount)}
            </Badge>
          </button>

          <Badge variant="emerald" data-testid="shell-live-indicator" className="py-1 px-3">
            <span className="nv-live-dot" aria-hidden="true" />
            SHELL LIVE • REACT {env.reactVersion}
          </Badge>
        </div>
      </div>
    </header>
  );
}
