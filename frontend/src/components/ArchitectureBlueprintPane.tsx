// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 5: OPERATIONS DASHBOARD & MLOPS CONSOLE (Phase 5, Day 57)
// FILE: frontend/src/components/ArchitectureBlueprintPane.tsx
// PURPOSE: Inspectable Vite Proxy & Polyglot Backend Contract Summary
// ==============================================================================
//
// 📚 SAME-ORIGIN POLICY & KUBERNETES INGRESS SYMMETRY:
//    Using relative API bases (`/api/gateway`, `/api/fraud`, `/ws`) lets Vite
//    act as a local dev reverse proxy on :5173 so React components NEVER bake
//    hardcoded ports (`localhost:8080`) into TypeScript code—matching Phase 6
//    Kubernetes Nginx/Envoy Ingress rules identically!
// ==============================================================================

import type { ShellEnvironmentConfig } from '@/types/shell';

interface ArchitectureBlueprintPaneProps {
  readonly env: ShellEnvironmentConfig;
}

/**
 * Displays the exact dev proxy & port topology bridging Day 57's browser origin
 * (`:5173`) to NOVARIS's certified Go Gateway (`:8080`) and Fraud-ML ONNX Engine (`:8090`).
 */
export function ArchitectureBlueprintPane({ env }: ArchitectureBlueprintPaneProps) {
  return (
    <section className="nv-blueprint-box" aria-labelledby="blueprint-heading">
      <div>
        <span className="nv-eyebrow">Origin Boundary • Same-Origin Vite Proxy</span>
        <h2 id="blueprint-heading" className="nv-slot-title" style={{ fontSize: '1.2rem' }}>
          Polyglot Frontend-to-Backend Routing Topology
        </h2>
        <p className="nv-hero-copy" style={{ marginTop: '0.5rem' }}>
          By proxying <code>/api/gateway</code>, <code>/api/fraud</code>, and <code>/ws</code>{' '}
          inside Vite&apos;s dev server, the React console talks identically to relative paths in
          both local development and future Kubernetes Ingress (Phase 6)—avoiding fragile hardcoded{' '}
          <code>localhost:8080</code> URLs inside UI components.
        </p>

        <pre className="nv-code-strip">
{`Browser (:5173)
  ├── ${env.gatewayBaseUrl}/*  ──► Go 5-Layer Gateway (:8080)
  ├── ${env.fraudMlBaseUrl}/*    ──► Fraud-ML ONNX + SHAP (:8090)
  └── ${env.webSocketUrl}            ──► Full-Duplex WS Hub (Day 59)`}
        </pre>
      </div>

      <div>
        <span className="nv-eyebrow">Tooling Guarantee • Day 57 Scaffold</span>
        <h3 className="nv-slot-title" style={{ fontSize: '1.1rem' }}>
          Compile-Time &amp; Runtime Quality Gates
        </h3>
        <p className="nv-hero-copy" style={{ marginTop: '0.5rem' }}>
          Every component enters strict TypeScript verification (<code>strict: true</code>,{' '}
          <code>noUncheckedIndexedAccess</code>, <code>verbatimModuleSyntax</code>), Vite bundle
          splitting (<code>react-vendor</code>), and deterministic Vitest + Testing Library DOM
          assertions before Day 58 installs TailwindCSS and Shadcn UI primitives.
        </p>

        <pre className="nv-code-strip">
{`npm run typecheck   # tsc -b --noEmit (0 type drift)
npm run test        # Vitest JSDOM + Testing Library
npm run build       # TypeScript + Vite Rolldown bundle
npm run dev         # Native ESM HMR on 127.0.0.1:5173`}
        </pre>
      </div>
    </section>
  );
}
