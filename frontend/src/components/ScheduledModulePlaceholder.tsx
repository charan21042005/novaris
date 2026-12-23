// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 5: OPERATIONS DASHBOARD & MLOPS CONSOLE (Phase 5, Day 58)
// FILE: frontend/src/components/ScheduledModulePlaceholder.tsx
// PURPOSE: Clean Responsive Shadcn Route Frame for Upcoming Days 59–70 Views
// ==============================================================================

import { ArrowLeft, CalendarClock } from 'lucide-react';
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
import type { ShellNavItem, ShellViewMode } from '@/types/shell';

interface ScheduledModulePlaceholderProps {
  readonly item: ShellNavItem;
  readonly onBackToShell: (view: ShellViewMode) => void;
}

const ROUTE_CONTRACT_HINTS: Readonly<Record<string, readonly string[]>> = {
  telemetry: [
    'Day 59 connects native WebSocket stream (`ws://` via `/ws` Vite proxy) with zero polling.',
    'Day 60 binds bounded ring buffers into Apache ECharts `<canvas>` TPS & P50/P95/P99 latency curves.',
  ],
  triage: [
    'Day 61 inspects calibrated `[30, 70)` REVIEW transactions alongside ranked Lundberg TreeSHAP drivers.',
    'Analyst actions emit ground-truth `CONFIRMED_FRAUD` / `FALSE_POSITIVE` verdicts into Postgres `fraud_reviews`.',
  ],
  checkout: [
    'Day 63 provides interactive merchant checkout payloads firing authenticated HTTP requests cleanly.',
    'Day 64 removes any residual mock state with live TanStack Query caching & automatic mutation invalidation.',
  ],
  mlops: [
    'Days 65–66 run Apache Airflow nightly retraining DAGs from newly verified `fraud_reviews` labels.',
    'Days 67–69 track models in MLflow Registry, monitor PSI/KS drift via Evidently AI, & hot-swap ONNX weights.',
  ],
};

/**
 * Displays a styled placeholder shell for navigation items scheduled for Days 59–70,
 * confirming layout responsiveness while strictly avoiding mock financial figures.
 */
export function ScheduledModulePlaceholder({
  item,
  onBackToShell,
}: ScheduledModulePlaceholderProps) {
  const hints = ROUTE_CONTRACT_HINTS[item.id] ?? [];

  return (
    <Card className="border-border shadow-md" data-testid={`scheduled-route-${item.id}`}>
      <CardHeader>
        <div className="flex flex-wrap items-center gap-2">
          <Badge variant="amber">
            <CalendarClock className="h-3 w-3" />
            Scheduled • {item.shortBadge}
          </Badge>
          <Badge variant="outline">Day 58 Visual Shell • Zero Mock Data</Badge>
        </div>
        <CardTitle className="mt-2 text-xl">{item.label}</CardTitle>
        <CardDescription>{item.description}</CardDescription>
      </CardHeader>

      <CardContent className="flex flex-col gap-3">
        <div className="rounded-xl border border-dashed border-border bg-muted/40 p-4">
          <p className="m-0 font-mono text-xs font-semibold uppercase tracking-wider text-primary">
            Planned Data &amp; Backend Contract
          </p>
          <ul className="mt-2.5 flex list-disc flex-col gap-1.5 pl-5 text-sm text-muted-foreground">
            {hints.map((line) => (
              <li key={line}>{line}</li>
            ))}
          </ul>
        </div>
      </CardContent>

      <CardFooter className="justify-between">
        <span className="font-mono text-xs text-muted-foreground">
          Layout verified responsive on mobile, tablet &amp; desktop
        </span>
        <Button variant="outline" size="sm" onClick={() => onBackToShell('canvas')}>
          <ArrowLeft />
          Return to UI Foundation Shell
        </Button>
      </CardFooter>
    </Card>
  );
}
