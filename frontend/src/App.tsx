// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 5: OPERATIONS DASHBOARD & MLOPS CONSOLE (Phase 5, Days 57–58)
// FILE: frontend/src/App.tsx
// PURPOSE: Responsive Multi-Region App Shell With Nav Rail, Mobile Drawer & Theme
// ==============================================================================
//
// 📚 LAYOUT SHELL STATE & DUAL-THEME POLARITY ARCHITECTURE:
//    1. Root `<html>` Theme Synchronization (`useEffect`):
//       Synchronizing BOTH `data-theme="dark|light"` AND `.dark` onto
//       `document.documentElement` (`<html>`) ensures portals injected directly
//       into `document.body` (such as future Day 61 Radix Dialogs/Tooltips)
//       inherit identical theme variables automatically without theme clipping.
//    2. Single Handler Closing Mobile Navigation (`handleSelectView`):
//       Whenever an operator taps a route inside the mobile drawer (`<1024px`),
//       updating `activeView` AND closing `mobileNavOpen` together prevents the
//       drawer from lingering over the newly opened screen.
// ==============================================================================

import { useEffect, useState } from 'react';
import { QueryClientProvider, useQueryClient } from '@tanstack/react-query';
import { AnalystTriagePane } from '@/components/AnalystTriagePane';
import { ArchitectureBlueprintPane } from '@/components/ArchitectureBlueprintPane';
import { BlankWorkspaceCanvas } from '@/components/BlankWorkspaceCanvas';
import { CheckoutSimulatorPane } from '@/components/CheckoutSimulatorPane';
import { LiveOpsFeedPane } from '@/components/LiveOpsFeedPane';
import { ScheduledModulePlaceholder } from '@/components/ScheduledModulePlaceholder';
import { ShellHeader } from '@/components/ShellHeader';
import { SidebarNav } from '@/components/SidebarNav';
import { VirtualDomProbe } from '@/components/VirtualDomProbe';
import { SHELL_NAV_ITEMS, getShellEnvironmentConfig } from '@/config/environment';
import { useNovarisWebSocket } from '@/hooks/useNovarisWebSocket';
import { NOVARIS_QUERY_KEYS, createNovarisQueryClient } from '@/lib/queryClient';
import type { ShellDensity, ShellThemeMode, ShellViewMode } from '@/types/shell';

/**
 * Day 64 WebSocket -> TanStack Query Cache Synchronizer:
 * Every time Go Gateway pushes a new RFC 6455 sequence number, mark `opsMetrics`,
 * `triageQueueAll`, and `systemHealth` stale cleanly so HTTP metrics stay synchronized
 * automatically without `setInterval` polling!
 */
function WebSocketQuerySyncBridge({ lastSequence }: { readonly lastSequence: number }) {
  const queryClient = useQueryClient();
  useEffect(() => {
    if (lastSequence <= 0) return;
    void queryClient.invalidateQueries({ queryKey: NOVARIS_QUERY_KEYS.opsMetrics });
    void queryClient.invalidateQueries({ queryKey: NOVARIS_QUERY_KEYS.triageQueueAll });
    void queryClient.invalidateQueries({ queryKey: NOVARIS_QUERY_KEYS.systemHealth });
  }, [lastSequence, queryClient]);
  return null;
}

export function App() {
  const env = getShellEnvironmentConfig();
  const [queryClient] = useState(() => createNovarisQueryClient());
  const wsStream = useNovarisWebSocket(env.webSocketUrl);
  const [activeView, setActiveView] = useState<ShellViewMode>('canvas');
  const [density, setDensity] = useState<ShellDensity>('comfortable');
  const [theme, setTheme] = useState<ShellThemeMode>('dark');
  const [sidebarCollapsed, setSidebarCollapsed] = useState<boolean>(false);
  const [mobileNavOpen, setMobileNavOpen] = useState<boolean>(false);

  // Sync active theme attribute onto root `<html>` so CSS Custom Properties,
  // Radix portals, and Tailwind `dark:*` variants cascade uniformly across DOM layers:
  useEffect(() => {
    document.documentElement.setAttribute('data-theme', theme);
    document.documentElement.classList.toggle('dark', theme === 'dark');
  }, [theme]);

  function handleSelectView(view: ShellViewMode): void {
    setActiveView(view);
    // Close mobile slide-over drawer cleanly after selecting any destination route:
    setMobileNavOpen(false);
  }

  function handleToggleDensity(): void {
    setDensity((prev) => (prev === 'comfortable' ? 'compact' : 'comfortable'));
  }

  function handleToggleTheme(): void {
    setTheme((prev) => (prev === 'dark' ? 'light' : 'dark'));
  }

  const activeNavItem = SHELL_NAV_ITEMS.find((item) => item.id === activeView);

  return (
    <QueryClientProvider client={queryClient}>
      <WebSocketQuerySyncBridge lastSequence={wsStream.session.lastSequence} />
      <div
        className="nv-canvas-atmosphere relative flex min-h-screen flex-col text-foreground transition-colors"
        data-density={density}
        data-theme={theme}
        data-testid="novaris-app-frame"
      >
      {/* Subtle fixed blueprint dot mesh rendered strictly behind interactive UI */}
      <div className="nv-dot-grid pointer-events-none fixed inset-0 z-0" aria-hidden="true" />

      <ShellHeader
        env={env}
        activeView={activeView}
        density={density}
        theme={theme}
        mobileNavOpen={mobileNavOpen}
        wsConnectionState={wsStream.connectionState}
        wsEventsCount={wsStream.totalEventsReceived}
        onSelectView={handleSelectView}
        onToggleDensity={handleToggleDensity}
        onToggleTheme={handleToggleTheme}
        onOpenMobileNav={() => setMobileNavOpen(true)}
      />

      <div className="relative z-10 mx-auto flex w-full max-w-[1600px] flex-1">
        <SidebarNav
          activeView={activeView}
          collapsed={sidebarCollapsed}
          mobileOpen={mobileNavOpen}
          onSelectView={handleSelectView}
          onToggleCollapse={() => setSidebarCollapsed((prev) => !prev)}
          onCloseMobile={() => setMobileNavOpen(false)}
        />

        <main
          className={
            density === 'compact'
              ? 'flex-1 px-4 py-4 sm:px-6'
              : 'flex-1 px-4 py-6 sm:px-6 lg:px-8'
          }
          data-testid="novaris-main-workspace"
        >
          {activeView === 'canvas' && (
            <BlankWorkspaceCanvas env={env} onNavigate={handleSelectView} />
          )}
          {activeView === 'telemetry' && (
            <LiveOpsFeedPane stream={wsStream} env={env} theme={theme} />
          )}
          {activeView === 'triage' && (
            <AnalystTriagePane stream={wsStream} env={env} theme={theme} />
          )}
          {activeView === 'vdom-probe' && <VirtualDomProbe />}
          {activeView === 'blueprint' && (
            <ArchitectureBlueprintPane env={env} theme={theme} />
          )}
          {activeView === 'checkout' && (
            <CheckoutSimulatorPane env={env} stream={wsStream} onNavigate={handleSelectView} />
          )}
          {activeView === 'mlops' && activeNavItem && (
            <ScheduledModulePlaceholder
              item={activeNavItem}
              onBackToShell={handleSelectView}
            />
          )}
        </main>
      </div>

      <footer
        className="relative z-10 border-t border-border bg-card/85 backdrop-blur-sm"
        data-testid="novaris-shell-footer"
      >
        <div className="mx-auto flex max-w-[1600px] flex-wrap items-center justify-between gap-2 px-4 py-3 font-mono text-xs text-muted-foreground sm:px-6">
          <span>{env.appName} • Phase 5 TanStack Query + Shadcn UI Shell</span>
          <span>
            Mode: {env.isStrictDevMode ? 'Vite Native ESM Dev' : 'Production Bundle'} • Zero Mock
            Data (All Views Live Wired)
          </span>
        </div>
      </footer>
      </div>
    </QueryClientProvider>
  );
}

export default App;
