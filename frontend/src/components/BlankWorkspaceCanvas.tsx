// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 5: OPERATIONS DASHBOARD & MLOPS CONSOLE (Phase 5, Days 57–58)
// FILE: frontend/src/components/BlankWorkspaceCanvas.tsx
// PURPOSE: Styled & Responsive Tailwind + Shadcn UI Shell Workspace (Zero Mocks)
// ==============================================================================

import { ArrowRight, CheckCircle2, Layers } from 'lucide-react';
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
import { cn } from '@/lib/utils';
import type { ModuleSlotStatus, ShellEnvironmentConfig, ShellViewMode } from '@/types/shell';

interface BlankWorkspaceCanvasProps {
  readonly env: ShellEnvironmentConfig;
  readonly onNavigate: (route: ShellViewMode) => void;
}

function toneForStatus(status: ModuleSlotStatus): 'emerald' | 'amber' | 'outline' {
  if (status === 'ACTIVE') return 'emerald';
  if (status === 'NEXT_DAY_59') return 'amber';
  return 'outline';
}

/**
 * Day 58 Styled & Responsive UI Foundation landing view built entirely with Shadcn
 * Card, Badge, & Button primitives + Tailwind responsive grid layouts (`Zero Mock Data`).
 */
export function BlankWorkspaceCanvas({ env, onNavigate }: BlankWorkspaceCanvasProps) {
  return (
    <div className="flex flex-col gap-6">
      <Card
        aria-labelledby="day58-shell-heading"
        className="overflow-hidden border-primary/25 bg-gradient-to-br from-card via-card to-secondary/50 shadow-lg"
      >
        <CardContent className="grid grid-cols-1 items-center gap-6 p-6 lg:grid-cols-[1.5fr_1fr] lg:p-7">
          <div className="flex flex-col gap-3">
            <div className="flex flex-wrap items-center gap-2">
              <Badge variant="cyan">Day 58 Milestone • TailwindCSS v4 + Shadcn UI</Badge>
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
              The core operations shell now pairs React 19 + strict TypeScript with composable
              Shadcn UI primitives, Tailwind CSS v4 semantic tokens, a collapsible navigation rail,
              mobile slide-over drawer, and dark/light institutional theming—cleanly prepared
              before Day 59 streams live WebSocket data.
            </p>

            <div className="mt-1 flex flex-wrap items-center gap-2.5">
              <Button variant="default" size="sm" onClick={() => onNavigate('telemetry')}>
                Inspect Scheduled Live Telemetry Slot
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
            Zero mock transactions • Live data starts Day 59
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
    </div>
  );
}
