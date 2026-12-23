// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 5: OPERATIONS DASHBOARD & MLOPS CONSOLE (Phase 5, Day 57)
// FILE: frontend/src/App.tsx
// PURPOSE: Root Shell Composition Managing View Tabs & Layout Density State
// ==============================================================================
//
// 📚 CONCEPT: DECLARATIVE STATE -> VIRTUAL DOM RECONCILIATION
//    Notice how `<App />` holds ONLY lightweight UI shell state (`activeView`,
//    `density`). We NEVER imperatively manipulate `document.body.classList` or
//    clear child nodes with `innerHTML`. Changing `activeView` simply causes
//    React 19 to reconcile `<main>` cleanly while `<ShellHeader />` and
//    `<footer>` keep their existing DOM nodes mounted without flickering.
// ==============================================================================

import { useState } from 'react';
import { ArchitectureBlueprintPane } from '@/components/ArchitectureBlueprintPane';
import { BlankWorkspaceCanvas } from '@/components/BlankWorkspaceCanvas';
import { ShellHeader } from '@/components/ShellHeader';
import { VirtualDomProbe } from '@/components/VirtualDomProbe';
import { getShellEnvironmentConfig } from '@/config/environment';
import type { ShellDensity, ShellViewMode } from '@/types/shell';

export function App() {
  const env = getShellEnvironmentConfig();
  const [activeView, setActiveView] = useState<ShellViewMode>('canvas');
  const [density, setDensity] = useState<ShellDensity>('comfortable');

  function handleToggleDensity(): void {
    setDensity((prev) => (prev === 'comfortable' ? 'compact' : 'comfortable'));
  }

  return (
    <div className="nv-app-frame" data-density={density} data-testid="novaris-app-frame">
      <ShellHeader
        env={env}
        activeView={activeView}
        density={density}
        onSelectView={setActiveView}
        onToggleDensity={handleToggleDensity}
      />

      <main className="nv-main" data-testid="novaris-main-workspace">
        {activeView === 'canvas' && <BlankWorkspaceCanvas env={env} />}
        {activeView === 'vdom-probe' && <VirtualDomProbe />}
        {activeView === 'blueprint' && <ArchitectureBlueprintPane env={env} />}
      </main>

      <footer className="nv-footer" data-testid="novaris-shell-footer">
        <div className="nv-footer-inner">
          <span>{env.appName} • Phase 5 Blank Shell</span>
          <span>
            Mode: {env.isStrictDevMode ? 'Vite Native ESM Dev' : 'Production Bundle'} • Zero Mock
            Data
          </span>
        </div>
      </footer>
    </div>
  );
}

export default App;
