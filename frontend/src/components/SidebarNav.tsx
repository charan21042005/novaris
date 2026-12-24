// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 5: OPERATIONS DASHBOARD & MLOPS CONSOLE (Phase 5, Day 58)
// FILE: frontend/src/components/SidebarNav.tsx
// PURPOSE: Responsive Persistent Desktop Rail & Mobile Slide-Over Drawer Nav
// ==============================================================================
//
// 📚 RESPONSIVE FINTECH NAVIGATION ARCHITECTURE:
//    - Desktop (`lg:` >= 1024px): Sticky left navigation rail supporting compact
//      icon-only collapse (`w-[76px]`) or expanded mode (`w-[272px]`).
//    - Mobile / Tablet (`< 1024px`): Hidden cleanly off-canvas by default (`0` wasted
//      horizontal space!) and toggled via an accessible overlay drawer with close button.
// ==============================================================================

import {
  Activity,
  ChevronsLeft,
  ChevronsRight,
  Cpu,
  CreditCard,
  LayoutDashboard,
  Palette,
  ShieldAlert,
  Workflow,
  X,
} from 'lucide-react';
import type { LucideIcon } from 'lucide-react';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Separator } from '@/components/ui/separator';
import { SHELL_NAV_ITEMS } from '@/config/environment';
import { cn } from '@/lib/utils';
import type { ShellNavItem, ShellViewMode } from '@/types/shell';

interface SidebarNavProps {
  readonly activeView: ShellViewMode;
  readonly collapsed: boolean;
  readonly mobileOpen: boolean;
  readonly onSelectView: (view: ShellViewMode) => void;
  readonly onToggleCollapse: () => void;
  readonly onCloseMobile: () => void;
}

const NAV_ICONS: Record<ShellViewMode, LucideIcon> = {
  canvas: LayoutDashboard,
  telemetry: Activity,
  triage: ShieldAlert,
  checkout: CreditCard,
  mlops: Workflow,
  'vdom-probe': Cpu,
  blueprint: Palette,
};

const NAV_SECTIONS: ReadonlyArray<ShellNavItem['section']> = [
  'Workspace',
  'Scheduled Modules',
  'Engineering Labs',
];

function badgeToneForItem(item: ShellNavItem): 'emerald' | 'cyan' | 'amber' | 'outline' {
  if (item.shortBadge === 'LIVE' || item.shortBadge === 'WS LIVE') return 'emerald';
  if (item.shortBadge === 'LAB' || item.shortBadge === 'SPEC') return 'cyan';
  if (item.shortBadge === 'D59–60' || item.shortBadge === 'D60') return 'amber';
  return 'outline';
}

function SidebarContent({
  activeView,
  collapsed,
  onSelectView,
  onToggleCollapse,
  showCollapseToggle,
  onCloseMobile,
  showMobileClose,
}: {
  readonly activeView: ShellViewMode;
  readonly collapsed: boolean;
  readonly onSelectView: (view: ShellViewMode) => void;
  readonly onToggleCollapse: () => void;
  readonly showCollapseToggle: boolean;
  readonly onCloseMobile: () => void;
  readonly showMobileClose: boolean;
}) {
  return (
    <div className="flex h-full flex-col justify-between p-3.5">
      <div className="flex flex-col gap-4">
        <div className="flex items-center justify-between gap-2 px-1">
          {!collapsed && (
            <div className="flex items-center gap-2.5">
              <span className="font-mono text-[11px] font-bold uppercase tracking-widest text-primary">
                Phase 5 Nav
              </span>
              <Badge variant="cyan">Days 57–70</Badge>
            </div>
          )}
          {showCollapseToggle && (
            <Button
              variant="ghost"
              size="icon"
              onClick={onToggleCollapse}
              aria-label={collapsed ? 'Expand sidebar navigation' : 'Collapse sidebar navigation'}
              className="ml-auto h-8 w-8"
            >
              {collapsed ? <ChevronsRight /> : <ChevronsLeft />}
            </Button>
          )}
          {showMobileClose && (
            <Button
              variant="ghost"
              size="icon"
              onClick={onCloseMobile}
              aria-label="Close navigation drawer"
              className="ml-auto h-8 w-8"
            >
              <X />
            </Button>
          )}
        </div>

        <Separator />

        <nav className="flex flex-col gap-4" aria-label="Operations console navigation">
          {NAV_SECTIONS.map((sectionName) => {
            const sectionItems = SHELL_NAV_ITEMS.filter((item) => item.section === sectionName);
            return (
              <div key={sectionName} className="flex flex-col gap-1">
                {!collapsed && (
                  <span className="px-2.5 pb-1 font-mono text-[10px] font-semibold uppercase tracking-wider text-muted-foreground">
                    {sectionName}
                  </span>
                )}
                {sectionItems.map((item) => {
                  const Icon = NAV_ICONS[item.id];
                  const isActive = activeView === item.id;
                  return (
                    <button
                      key={item.id}
                      type="button"
                      onClick={() => onSelectView(item.id)}
                      aria-current={isActive ? 'page' : undefined}
                      title={collapsed ? `${item.label} (${item.shortBadge})` : undefined}
                      className={cn(
                        'group flex items-center gap-2.5 rounded-xl px-2.5 py-2 text-left text-sm font-medium transition-all cursor-pointer',
                        'focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring',
                        isActive
                          ? 'bg-primary/14 text-foreground ring-1 ring-primary/35 shadow-sm'
                          : 'text-muted-foreground hover:bg-accent/60 hover:text-foreground',
                        collapsed && 'justify-center px-2',
                      )}
                    >
                      <Icon
                        className={cn(
                          'h-4 w-4 shrink-0 transition-colors',
                          isActive ? 'text-primary' : 'text-muted-foreground group-hover:text-foreground',
                        )}
                      />
                      {!collapsed && (
                        <>
                          <span className="flex-1 truncate">{item.label}</span>
                          <Badge variant={badgeToneForItem(item)} className="px-2 py-0 text-[10px]">
                            {item.shortBadge}
                          </Badge>
                        </>
                      )}
                    </button>
                  );
                })}
              </div>
            );
          })}
        </nav>
      </div>

      {!collapsed && (
        <div className="rounded-xl border border-border/80 bg-muted/50 p-3 text-xs">
          <div className="flex items-center justify-between gap-2">
            <span className="font-mono font-semibold text-foreground">Core Spine</span>
            <Badge variant="emerald">P1–P4 Done</Badge>
          </div>
          <p className="mt-1.5 text-[11px] leading-relaxed text-muted-foreground">
            UI shell themed cleanly via Tailwind v4 + Shadcn UI ahead of Day 59 WebSockets.
          </p>
        </div>
      )}
    </div>
  );
}

/**
 * Responsive dual-surface sidebar: persistent collapsible column on desktop + slide-over drawer on mobile.
 */
export function SidebarNav({
  activeView,
  collapsed,
  mobileOpen,
  onSelectView,
  onToggleCollapse,
  onCloseMobile,
}: SidebarNavProps) {
  return (
    <>
      <aside
        data-testid="desktop-sidebar-nav"
        data-collapsed={collapsed}
        className={cn(
          'hidden lg:block shrink-0 border-r border-border bg-card/75 backdrop-blur-md transition-[width] duration-200',
          collapsed ? 'w-[76px]' : 'w-[276px]',
        )}
      >
        <div className="sticky top-[69px] h-[calc(100vh-69px)] overflow-y-auto">
          <SidebarContent
            activeView={activeView}
            collapsed={collapsed}
            onSelectView={onSelectView}
            onToggleCollapse={onToggleCollapse}
            showCollapseToggle={true}
            onCloseMobile={onCloseMobile}
            showMobileClose={false}
          />
        </div>
      </aside>

      {mobileOpen && (
        <div
          className="fixed inset-0 z-40 flex lg:hidden"
          data-testid="mobile-nav-drawer"
          role="dialog"
          aria-modal="true"
          aria-label="Mobile navigation menu"
        >
          <div
            className="fixed inset-0 bg-black/60 backdrop-blur-xs"
            onClick={onCloseMobile}
            aria-hidden="true"
          />
          <aside className="relative z-50 flex h-full w-[280px] flex-col border-r border-border bg-card shadow-2xl">
            <SidebarContent
              activeView={activeView}
              collapsed={false}
              onSelectView={onSelectView}
              onToggleCollapse={onToggleCollapse}
              showCollapseToggle={false}
              onCloseMobile={onCloseMobile}
              showMobileClose={true}
            />
          </aside>
        </div>
      )}
    </>
  );
}
