// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 5: OPERATIONS DASHBOARD & MLOPS CONSOLE (Phase 5, Days 57–58)
// FILE: frontend/src/components/VirtualDomProbe.tsx
// PURPOSE: Interactive Virtual DOM Diff Probe Styled With Shadcn UI + Radix Tabs
// ==============================================================================

import { useState } from 'react';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import type { VirtualDomProbeState } from '@/types/shell';

const INITIAL_PROBE_STATE: VirtualDomProbeState = {
  renderCycle: 1,
  lastMutationKind: 'INITIAL_MOUNT',
  mutatedAtIso: 'Booted cleanly (no state mutation yet)',
  simulatedRiskScore: 18,
};

function bandForScore(score: number): 'CLEARED' | 'REVIEW' | 'DECLINED' {
  if (score >= 70) return 'DECLINED';
  if (score >= 30) return 'REVIEW';
  return 'CLEARED';
}

function bandBadgeTone(band: 'CLEARED' | 'REVIEW' | 'DECLINED'): 'emerald' | 'amber' | 'destructive' {
  if (band === 'DECLINED') return 'destructive';
  if (band === 'REVIEW') return 'amber';
  return 'emerald';
}

/**
 * Combines Day 57's live `UI = f(state)` Virtual DOM demonstrator with Day 58's
 * Shadcn Card, Button, Badge, and accessible Radix UI Tabs primitives.
 */
export function VirtualDomProbe() {
  const [probe, setProbe] = useState<VirtualDomProbeState>(INITIAL_PROBE_STATE);

  function triggerMutation(kind: string, nextScore: number): void {
    setProbe((prev) => ({
      renderCycle: prev.renderCycle + 1,
      lastMutationKind: kind,
      mutatedAtIso: new Date().toISOString(),
      simulatedRiskScore: nextScore,
    }));
  }

  const activeBand = bandForScore(probe.simulatedRiskScore);

  return (
    <Card className="border-border shadow-md" aria-labelledby="vdom-probe-heading">
      <CardHeader>
        <div className="flex flex-wrap items-center gap-2">
          <Badge variant="cyan">Day 57 Concept Lab • UI = f(state)</Badge>
          <Badge variant="violet">Day 58 Shadcn UI + Radix Tabs</Badge>
        </div>
        <CardTitle id="vdom-probe-heading" className="mt-1 text-xl">
          React 19 Virtual DOM Reconciliation &amp; Shadcn Primitives Lab
        </CardTitle>
        <CardDescription>
          Triggering state updates recomputes only changed telemetry nodes inside the panel on the
          right while <code>&lt;header&gt;</code>, <code>&lt;aside&gt;</code>, and{' '}
          <code>&lt;footer&gt;</code> stay identically mounted in browser RAM.
        </CardDescription>
      </CardHeader>

      <CardContent className="grid grid-cols-1 gap-6 lg:grid-cols-[1.25fr_1fr]">
        <Tabs defaultValue="triggers" className="w-full">
          <TabsList>
            <TabsTrigger value="triggers">Interactive State Triggers</TabsTrigger>
            <TabsTrigger value="policy">Calibrated Policy Bands</TabsTrigger>
          </TabsList>

          <TabsContent value="triggers" className="pt-2">
            <div className="flex flex-wrap gap-2.5">
              <Button
                variant="cyan"
                size="sm"
                onClick={() => triggerMutation('CLEAR_STATE_SAMPLE', 12)}
              >
                Trigger Low-Risk State (12)
              </Button>
              <Button
                variant="cyan"
                size="sm"
                onClick={() => triggerMutation('REVIEW_STATE_SAMPLE', 54)}
              >
                Trigger Triage State (54)
              </Button>
              <Button
                variant="cyan"
                size="sm"
                onClick={() => triggerMutation('DECLINE_STATE_SAMPLE', 89)}
              >
                Trigger High-Risk State (89)
              </Button>
              <Button
                variant="secondary"
                size="sm"
                onClick={() => setProbe(INITIAL_PROBE_STATE)}
              >
                Reset Probe
              </Button>
            </div>
          </TabsContent>

          <TabsContent value="policy" className="pt-2">
            <div className="rounded-xl border border-border bg-muted/45 p-4 text-xs leading-relaxed text-muted-foreground">
              <p className="m-0 font-mono font-semibold text-foreground">
                Calibrated Day 54 Threshold Contract (`0–100`)
              </p>
              <ul className="mt-2 flex list-disc flex-col gap-1 pl-4">
                <li>
                  <span className="font-mono text-emerald-400">0–29 (CLEARED)</span>: Auto-settled
                  cleanly via Go Gateway OCC core.
                </li>
                <li>
                  <span className="font-mono text-amber-400">30–69 (REVIEW)</span>: Routed to Day 61
                  Shadcn Analyst Triage Workbench with ranked TreeSHAP factors.
                </li>
                <li>
                  <span className="font-mono text-rose-400">70–100 (DECLINED)</span>: Blocked
                  pre-settlement and published to Kafka `novaris.tx.declined`.
                </li>
              </ul>
            </div>
          </TabsContent>
        </Tabs>

        <div
          className="flex flex-col gap-2 rounded-xl border border-border bg-background/85 p-4 font-mono text-xs"
          data-testid="vdom-probe-telemetry"
        >
          <div className="flex items-center justify-between border-b border-border/60 pb-2">
            <span className="text-muted-foreground">reconciliation_cycle</span>
            <span className="font-bold text-primary" data-testid="probe-cycle-value">
              #{probe.renderCycle}
            </span>
          </div>
          <div className="flex items-center justify-between border-b border-border/60 pb-2">
            <span className="text-muted-foreground">last_state_action</span>
            <span className="font-bold text-foreground" data-testid="probe-action-value">
              {probe.lastMutationKind}
            </span>
          </div>
          <div className="flex items-center justify-between border-b border-border/60 pb-2">
            <span className="text-muted-foreground">probe_sample_score</span>
            <span className="font-bold text-primary" data-testid="probe-score-value">
              {probe.simulatedRiskScore} / 100
            </span>
          </div>
          <div className="flex items-center justify-between border-b border-border/60 pb-2">
            <span className="text-muted-foreground">derived_policy_band</span>
            <Badge variant={bandBadgeTone(activeBand)} data-testid="probe-band-value">
              {activeBand}
            </Badge>
          </div>
          <div className="flex items-center justify-between gap-2 pt-0.5">
            <span className="text-muted-foreground">last_commit_utc</span>
            <span className="truncate font-semibold text-muted-foreground">
              {probe.mutatedAtIso}
            </span>
          </div>
        </div>
      </CardContent>
    </Card>
  );
}
