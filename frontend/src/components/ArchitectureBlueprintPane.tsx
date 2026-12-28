// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 5: OPERATIONS DASHBOARD & MLOPS CONSOLE (Phase 5, Days 57–64)
// FILE: frontend/src/components/ArchitectureBlueprintPane.tsx
// PURPOSE: Inspectable Tailwind v4 Theme Polarity & Live Proxy Health Spec
// ==============================================================================
//
// 📚 DAY 64 REQUEST DEDUPLICATION IN ACTION:
//    Both `BlankWorkspaceCanvas` (Overview) and `ArchitectureBlueprintPane`
//    subscribe to `useFullBackendStatusQuery(env)` (`['novaris', 'system-health']`).
//    Switching between Overview and Blueprint paints cached service status in
//    `0 ms` via Stale-While-Revalidate (`staleTime: 10_000`) with ZERO extra HTTP
//    requests unless the operator explicitly clicks `Verify Live Proxies`!
// ==============================================================================

import { RefreshCw, Server } from 'lucide-react';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { useFullBackendStatusQuery } from '@/hooks/useNovarisQueries';
import type { ShellEnvironmentConfig, ShellThemeMode } from '@/types/shell';

interface ArchitectureBlueprintPaneProps {
  readonly env: ShellEnvironmentConfig;
  readonly theme: ShellThemeMode;
}

/**
 * Summarizes NOVARIS's Tailwind v4 + Shadcn design-system architecture alongside
 * live TanStack Query status probes for Go Gateway `:8080` & Fraud-ML `:8090`.
 */
export function ArchitectureBlueprintPane({ env, theme }: ArchitectureBlueprintPaneProps) {
  // Reads normalized `systemHealth` probe cache without issuing duplicate concurrent fetches:
  const statusQuery = useFullBackendStatusQuery(env);
  const statusData = statusQuery.data;

  return (
    <Card className="border-border shadow-md" data-testid="architecture-blueprint-pane">
      <CardHeader>
        <div className="flex flex-wrap items-center justify-between gap-2">
          <div className="flex flex-wrap items-center gap-2">
            <Badge variant="cyan">Day 58 Design System • Day 64 Live Wired</Badge>
            <Badge variant="emerald">Active Theme: {theme.toUpperCase()}</Badge>
            <Badge variant={statusData?.gatewayOnline ? 'emerald' : 'amber'} data-testid="blueprint-gw-badge">
              Gateway: {statusData?.gatewayOnline ? 'ONLINE' : 'STANDBY'}
            </Badge>
            <Badge variant={statusData?.fraudMlOnline ? 'emerald' : 'amber'} data-testid="blueprint-ml-badge">
              Fraud-ML: {statusData?.fraudMlOnline ? 'READY' : 'STANDBY'}
            </Badge>
          </div>
          <Button
            variant="outline"
            size="sm"
            onClick={() => void statusQuery.refetch()}
            disabled={statusQuery.isFetching}
          >
            <RefreshCw className={statusQuery.isFetching ? 'h-3.5 w-3.5 animate-spin' : 'h-3.5 w-3.5'} />
            Verify Live Proxies
          </Button>
        </div>
        <CardTitle className="mt-1 text-xl">
          Polyglot Frontend-to-Backend Routing &amp; Theme Polarity Specification
        </CardTitle>
        <CardDescription>
          Semantic CSS variables switch instantaneously between Dark Obsidian and Daylight modes
          while TanStack Query verifies live relative `/api/*` proxy health cleanly.
        </CardDescription>
      </CardHeader>

      <CardContent>
        <Tabs defaultValue="proxy" className="w-full">
          <TabsList>
            <TabsTrigger value="proxy">Vite Reverse Proxy Routes</TabsTrigger>
            <TabsTrigger value="theme">Tailwind v4 + Shadcn Tokens</TabsTrigger>
          </TabsList>

          <TabsContent value="proxy" className="pt-2">
            <div className="grid grid-cols-1 gap-4 lg:grid-cols-2">
              <pre className="m-0 overflow-x-auto rounded-xl border border-border bg-muted/60 p-4 font-mono text-xs text-foreground">
{`Browser (:5173)
  ├── ${env.gatewayBaseUrl}/*  ──► Go 5-Layer Gateway (:8080) [${statusData?.gatewayOnline ? 'ONLINE' : 'OFFLINE'}]
  ├── ${env.fraudMlBaseUrl}/*    ──► Fraud-ML ONNX + SHAP (:8090) [${statusData?.fraudMlOnline ? 'READY' : 'OFFLINE'}]
  └── ${env.webSocketUrl}            ──► Full-Duplex WS Hub (${statusData?.breakerState ?? 'PROBE'})`}
              </pre>
              <div className="flex flex-col gap-2 rounded-xl border border-border bg-muted/35 p-4">
                <div className="flex items-center gap-2 font-mono text-xs font-bold text-foreground">
                  <Server className="h-3.5 w-3.5 text-primary" />
                  Live Wired Backend Probes (`useFullBackendStatusQuery`)
                </div>
                {(statusData?.probes ?? []).map((p) => (
                  <div key={p.id} className="flex items-center justify-between gap-2 font-mono text-[11px]">
                    <span className="text-muted-foreground">{p.label}</span>
                    <span className={p.online ? 'text-emerald-400' : 'text-amber-400'}>
                      {p.online ? `${p.summary} (${p.latencyMs}ms)` : 'UNREACHABLE'}
                    </span>
                  </div>
                ))}
              </div>
            </div>
          </TabsContent>

          <TabsContent value="theme" className="pt-2">
            <div className="grid grid-cols-1 gap-3 sm:grid-cols-3">
              <div className="rounded-xl border border-border bg-background/80 p-3.5">
                <span className="font-mono text-[11px] text-muted-foreground">--background</span>
                <p className="mt-1 font-mono text-xs font-bold text-foreground">
                  {theme === 'dark' ? '#050914 (Obsidian)' : '#f4f7fb (Daylight Slate)'}
                </p>
              </div>
              <div className="rounded-xl border border-border bg-card p-3.5">
                <span className="font-mono text-[11px] text-muted-foreground">--card / --border</span>
                <p className="mt-1 font-mono text-xs font-bold text-foreground">
                  {theme === 'dark' ? '#0b1324 • Slate Glass' : '#ffffff • Crisp Hairline'}
                </p>
              </div>
              <div className="rounded-xl border border-border bg-secondary/70 p-3.5">
                <span className="font-mono text-[11px] text-muted-foreground">--primary Accent</span>
                <p className="mt-1 font-mono text-xs font-bold text-primary">
                  {theme === 'dark' ? '#00e5ff (Electric Cyan)' : '#0284c7 (Institutional Sky)'}
                </p>
              </div>
            </div>
          </TabsContent>
        </Tabs>
      </CardContent>
    </Card>
  );
}
