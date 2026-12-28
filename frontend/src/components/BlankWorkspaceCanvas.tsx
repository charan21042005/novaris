// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 5: OPERATIONS DASHBOARD & MLOPS CONSOLE (Phase 5, Days 57–64)
// FILE: frontend/src/components/BlankWorkspaceCanvas.tsx
// PURPOSE: Styled & Responsive Tailwind + Shadcn UI Shell Workspace (Zero Mocks)
// ==============================================================================
//
// 📚 DAY 64 ZERO-MOCK LIVE WIRING & PARTIAL AVAILABILITY DESIGN:
//    1. Real Backend Discovery (`useFullBackendStatusQuery`):
//       Rather than displaying static placeholder health cards when servers are
//       stopped, Overview concurrently probes ALL 7 live endpoints across Go Gateway
//       (`:8080`) & Python Fraud-ML (`:8090`) via same-origin Vite/Nginx proxies.
//    2. Honest Failure Transparency:
//       Every card stays amber `OFFLINE` (`0 / 7 Services Live`) when unreachable —
//       strictly adhering to NOVARIS's Zero-Mock UI policy.
//    3. Shared Normalized Cache (`NOVARIS_QUERY_KEYS.systemHealth`):
//       Overview shares identical cache state with ArchitectureBlueprintPane,
//       eliminating redundant TCP sockets during route transitions!
// ==============================================================================

import { ArrowRight, CheckCircle2, Layers, RefreshCw, Server, WifiOff } from 'lucide-react';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import {
  Card,
  CardContent,
  CardDescription,
  CardFooter,
  CardHeader,
  CardTitle,
} from '@/components/ui/card';
import { PHASE5_CAPABILITY_SLOTS } from '@/config/environment';
import { useFullBackendStatusQuery } from '@/hooks/useNovarisQueries';
import { cn } from '@/lib/utils';
import type { ModuleSlotStatus, ShellEnvironmentConfig, ShellViewMode } from '@/types/shell';

interface BlankWorkspaceCanvasProps {
  readonly env: ShellEnvironmentConfig;
  readonly onNavigate: (route: ShellViewMode) => void;
}

function toneForStatus(status: ModuleSlotStatus): 'emerald' | 'amber' | 'outline' {
  if (status === 'ACTIVE') return 'emerald';
  if (status === 'NEXT_DAY_59' || status === 'NEXT_DAY_60') return 'amber';
  return 'outline';
}

/**
 * Day 58 Styled & Responsive UI Foundation landing view built entirely with Shadcn
 * Card, Badge, & Button primitives + Tailwind responsive grid layouts (`Zero Mock Data`).
 */
export function BlankWorkspaceCanvas({ env, onNavigate }: BlankWorkspaceCanvasProps) {
  // Subscribe to the deduplicated 7-endpoint probe cache (`['novaris', 'system-health']`).
  // Default `probes` to `[]` while initial fetch runs so JSX maps cleanly with zero nulls.
  const statusQuery = useFullBackendStatusQuery(env);
  const probes = statusQuery.data?.probes ?? [];
  // Count truly healthy live routes (`online === true`) rather than optimistic assumptions.
  const onlineCount = probes.filter((p) => p.online).length;

  return (
    <div className="flex flex-col gap-6">
      <Card
        aria-labelledby="day58-shell-heading"
        className="overflow-hidden border-primary/25 bg-gradient-to-br from-card via-card to-secondary/50 shadow-lg"
      >
        <CardContent className="grid grid-cols-1 items-center gap-6 p-6 lg:grid-cols-[1.5fr_1fr] lg:p-7">
          <div className="flex flex-col gap-3">
            <div className="flex flex-wrap items-center gap-2">
              <Badge variant="cyan">Day 64 Full Wiring • TanStack Query + Zero Mocks</Badge>
              <Badge variant="emerald">
                <CheckCircle2 className="h-3 w-3" />
                Zero Mock Data Policy Active
              </Badge>
            </div>

            <h2
              id="day58-shell-heading"
              className="text-2xl font-bold tracking-tight text-foreground sm:text-3xl"
            >
              Blank Operations Shell Verified &amp; Styled Across Responsive Viewports
            </h2>

            <p className="max-w-2xl text-sm leading-relaxed text-muted-foreground">
              The core operations shell pairs React 19 + strict TypeScript + Tailwind v4 + Shadcn
              UI with Day 59&apos;s live RFC 6455 full-duplex WebSocket stream (`ws://.../ws`)—ready
              for Apache ECharts and TreeSHAP analyst triage without mock fixtures.
            </p>

            <div className="mt-1 flex flex-wrap items-center gap-2.5">
              <Button variant="default" size="sm" onClick={() => onNavigate('telemetry')}>
                Open Live WebSocket Stream
                <ArrowRight />
              </Button>
              <Button variant="outline" size="sm" onClick={() => onNavigate('vdom-probe')}>
                Open Virtual DOM &amp; Shadcn Tabs Lab
              </Button>
            </div>
          </div>

          <div
            className="grid grid-cols-1 gap-3 sm:grid-cols-2"
            aria-label="Frontend runtime specification"
          >
            <div className="rounded-xl border border-border bg-background/70 p-3.5">
              <span className="block font-mono text-[11px] uppercase tracking-wider text-muted-foreground">
                UI Engine
              </span>
              <span className="mt-1 block font-mono text-sm font-bold text-foreground">
                React {env.reactVersion}
              </span>
            </div>
            <div className="rounded-xl border border-border bg-background/70 p-3.5">
              <span className="block font-mono text-[11px] uppercase tracking-wider text-muted-foreground">
                Styling Stack
              </span>
              <span className="mt-1 block font-mono text-sm font-bold text-foreground">
                Tailwind v4 + Shadcn
              </span>
            </div>
            <div className="rounded-xl border border-border bg-background/70 p-3.5">
              <span className="block font-mono text-[11px] uppercase tracking-wider text-muted-foreground">
                Gateway Proxy
              </span>
              <span className="mt-1 block font-mono text-sm font-bold text-primary">
                {env.gatewayBaseUrl}
              </span>
            </div>
            <div className="rounded-xl border border-border bg-background/70 p-3.5">
              <span className="block font-mono text-[11px] uppercase tracking-wider text-muted-foreground">
                Fraud-ML Proxy
              </span>
              <span className="mt-1 block font-mono text-sm font-bold text-primary">
                {env.fraudMlBaseUrl}
              </span>
            </div>
          </div>
        </CardContent>
      </Card>

      <section aria-labelledby="week9-slots-heading" className="flex flex-col gap-3.5">
        <div className="flex flex-wrap items-baseline justify-between gap-2">
          <div className="flex items-center gap-2">
            <Layers className="h-4 w-4 text-primary" />
            <h3 id="week9-slots-heading" className="text-base font-semibold text-foreground">
              Week 9 Operations Shell Slots (Days 57–64 Progressive Rollout)
            </h3>
          </div>
          <p className="font-mono text-xs text-muted-foreground">
            Zero mock transactions • Day 59 WebSocket Live
          </p>
        </div>

        <div className="grid grid-cols-1 gap-4 md:grid-cols-2 xl:grid-cols-3">
          {PHASE5_CAPABILITY_SLOTS.map((slot) => (
            <Card
              key={slot.id}
              data-status={slot.status}
              data-testid={`module-slot-${slot.id}`}
              className={cn(
                'flex flex-col justify-between transition-all hover:-translate-y-0.5 hover:border-primary/45',
                slot.status === 'ACTIVE' &&
                  'border-emerald-500/40 bg-gradient-to-br from-emerald-500/8 via-card to-card',
              )}
            >
              <CardHeader>
                <div className="flex items-center justify-between gap-2">
                  <Badge variant={toneForStatus(slot.status)}>{slot.dayLabel}</Badge>
                </div>
                <CardTitle className="mt-1">{slot.title}</CardTitle>
                <span className="font-mono text-xs font-medium text-primary">{slot.stack}</span>
              </CardHeader>
              <CardContent className="pt-0">
                <CardDescription className="leading-relaxed">{slot.summary}</CardDescription>
              </CardContent>
              <CardFooter className="justify-between pt-3">
                <span className="font-mono text-[11px] text-muted-foreground">Route: /{slot.route}</span>
                <Button variant="ghost" size="sm" onClick={() => onNavigate(slot.route)}>
                  Open View
                  <ArrowRight className="h-3.5 w-3.5" />
                </Button>
              </CardFooter>
            </Card>
          ))}
        </div>
      </section>

      {/* Day 64 Live Multi-Service TanStack Query Backend Connectivity Matrix (Zero Mock Data) */}
      <section aria-labelledby="day64-wiring-heading" className="flex flex-col gap-3.5" data-testid="live-backend-wiring-panel">
        <div className="flex flex-wrap items-center justify-between gap-2">
          <div className="flex items-center gap-2">
            <Server className="h-4 w-4 text-primary" />
            <h3 id="day64-wiring-heading" className="text-base font-semibold text-foreground">
              Live Backend Wiring Matrix (`TanStack Query` • Zero Static Mocks)
            </h3>
            <Badge variant={onlineCount > 0 ? 'emerald' : 'amber'} data-testid="backend-probes-summary">
              {statusQuery.isLoading
                ? 'Probing Live APIs...'
                : `${onlineCount} / ${probes.length} Services Live`}
            </Badge>
          </div>
          <Button
            variant="outline"
            size="sm"
            onClick={() => void statusQuery.refetch()}
            disabled={statusQuery.isFetching}
            data-testid="refresh-backend-probes-btn"
          >
            <RefreshCw className={cn('h-3.5 w-3.5', statusQuery.isFetching && 'animate-spin')} />
            Re-Probe All Services
          </Button>
        </div>

        <div className="grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-4">
          {probes.map((probe) => (
            <div
              key={probe.id}
              data-testid={`backend-probe-${probe.id}`}
              className={cn(
                'rounded-xl border p-3.5 transition-colors',
                probe.online
                  ? 'border-emerald-500/35 bg-emerald-500/5'
                  : 'border-amber-500/35 bg-amber-500/5',
              )}
            >
              <div className="flex items-center justify-between gap-2">
                <span className="text-xs font-bold text-foreground">{probe.label}</span>
                <Badge variant={probe.online ? 'emerald' : 'amber'}>
                  {probe.online ? `${probe.latencyMs.toFixed(1)}ms` : (
                    <span className="inline-flex items-center gap-1">
                      <WifiOff className="h-3 w-3" /> OFFLINE
                    </span>
                  )}
                </Badge>
              </div>
              <p className="mt-1.5 font-mono text-[11px] font-semibold text-foreground/90">
                {probe.summary}
              </p>
              <p className="mt-0.5 truncate font-mono text-[10px] text-muted-foreground">
                {probe.route}
              </p>
            </div>
          ))}
        </div>
      </section>
    </div>
  );
}
