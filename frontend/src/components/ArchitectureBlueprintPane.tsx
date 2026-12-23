// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 5: OPERATIONS DASHBOARD & MLOPS CONSOLE (Phase 5, Days 57–58)
// FILE: frontend/src/components/ArchitectureBlueprintPane.tsx
// PURPOSE: Inspectable Tailwind v4 Theme Polarity & Vite Same-Origin Proxy Spec
// ==============================================================================

import { Badge } from '@/components/ui/badge';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import type { ShellEnvironmentConfig, ShellThemeMode } from '@/types/shell';

interface ArchitectureBlueprintPaneProps {
  readonly env: ShellEnvironmentConfig;
  readonly theme: ShellThemeMode;
}

/**
 * Summarizes NOVARIS's Tailwind v4 + Shadcn design-system architecture alongside
 * Vite's same-origin proxy map bridging UI `:5173` -> Go `:8080` & Fraud-ML `:8090`.
 */
export function ArchitectureBlueprintPane({ env, theme }: ArchitectureBlueprintPaneProps) {
  return (
    <Card className="border-border shadow-md">
      <CardHeader>
        <div className="flex flex-wrap items-center gap-2">
          <Badge variant="cyan">Day 58 Design System • TailwindCSS v4 + Shadcn UI</Badge>
          <Badge variant="emerald">Active Theme: {theme.toUpperCase()}</Badge>
        </div>
        <CardTitle className="mt-1 text-xl">
          Polyglot Frontend-to-Backend Routing &amp; Theme Polarity Specification
        </CardTitle>
        <CardDescription>
          Semantic CSS variables switch instantaneously between Dark Obsidian and Daylight modes
          while preserving identical relative `/api/*` proxy contracts cleanly.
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
  ├── ${env.gatewayBaseUrl}/*  ──► Go 5-Layer Gateway (:8080)
  ├── ${env.fraudMlBaseUrl}/*    ──► Fraud-ML ONNX + SHAP (:8090)
  └── ${env.webSocketUrl}            ──► Full-Duplex WS Hub (Day 59)`}
              </pre>
              <pre className="m-0 overflow-x-auto rounded-xl border border-border bg-muted/60 p-4 font-mono text-xs text-foreground">
{`npm run typecheck   # tsc -b --noEmit (0 errors)
npm run test        # Vitest JSDOM + Testing Library
npm run build       # TypeScript + Vite 8 + Tailwind v4
npm run dev         # Native ESM HMR on 127.0.0.1:5173`}
              </pre>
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
