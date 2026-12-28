<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# 🖥️ NOVARIS • Operations Dashboard & Fraud Analyst Console (`/frontend`)
### Phase 5 Frontend Command Deck: React 19 + TypeScript 7 + Vite 8 + WebSockets + Apache ECharts + TreeSHAP Triage

<p align="center">
  <img src="https://img.shields.io/badge/Phase_1_to_4-COMPLETED_(Backend_%2B_Fraud_AI)-00C853?style=flat-square&logo=checkbox&logoColor=white" alt="Phases 1-4" />
  <img src="https://img.shields.io/badge/Phase_5_Progress-Day_65_Airflow_MLOps_UI_VERIFIED-00E5FF?style=flat-square&logo=apacheairflow&logoColor=white" alt="Day 65" />
  <img src="https://img.shields.io/badge/React-19.3.1_(StrictMode_Virtual_DOM)-61DAFB?style=flat-square&logo=react&logoColor=black" alt="React 19" />
  <img src="https://img.shields.io/badge/TypeScript-7.1.2_(Strict_Mode)-3178C6?style=flat-square&logo=typescript&logoColor=white" alt="TypeScript" />
  <img src="https://img.shields.io/badge/Bundler-Vite_8.4.5_(Native_ESM_HMR)-646CFF?style=flat-square&logo=vite&logoColor=white" alt="Vite" />
  <img src="https://img.shields.io/badge/TailwindCSS_%2B_Shadcn-v4.3.5_%2B_Radix_UI_(Dual_Theme)-06B6D4?style=flat-square&logo=tailwindcss&logoColor=white" alt="Tailwind v4" />
  <img src="https://img.shields.io/badge/Testing-Vitest_5.1.2_(37%2F37_Specs_PASSED)-6E9F18?style=flat-square&logo=vitest&logoColor=white" alt="Vitest 37/37" />
</p>

---

</div>

## 📌 Portal Overview

The **`/frontend`** workspace is NOVARIS's real-time human visibility and intervention surface for **Phase 5 (`Days 57–70`, Weeks 9–10)**. It connects directly to Go's 5-layer API Gateway (`:8080`) and Python's sub-12ms Fraud-ML ONNX + TreeSHAP Engine (`:8090`) via clean Vite dev proxies (`/api/gateway`, `/api/fraud`, `/ws`).

### Progressive Phase 5 Rollout (`Days 57–64`):
1. **Day 57 — React 19 + TypeScript + Vite Blank Shell (`VERIFIED`):** Strict TypeScript workspace, semantic design tokens (`src/styles/`), glassmorphic operations header, Week 9 capability slot cards (zero mock transactions), and an interactive **Virtual DOM Reconciliation Probe**.
2. **Day 58 — UI Foundation (`TailwindCSS v4 + Shadcn UI` — `LIVE NOW`):** `@tailwindcss/vite` `@theme inline` styling, `components.json` + owned `src/components/ui/*` primitives (`Button`, `Badge`, `Card`, `Tabs`, `Separator`), `cn()` utility (`lib/utils.ts`), collapsible desktop `SidebarNav` + mobile drawer, scheduled `Days 59–70` placeholders, and instant Dark Obsidian <-> Daylight Slate polarity (`10/10` Vitest specs).
3. **Day 59 — Full-Duplex WebSocket Stream (`VERIFIED`):** Persistent `ws://` (`useNovarisWebSocket` + `LiveOpsFeedPane`) pushing live `/v1/payments` & probe decisions with zero polling (`DAY_59_WEBSOCKET_LIVE_VERIFIED`).
4. **Day 60 — Live Telemetry (`Apache ECharts` — `LIVE NOW`):** Tree-shaken `echarts/core` 4-panel command deck (`30s TPS Stacked Bar+Spline`, `P50/P95/P99 vs 12.0ms SLA MarkLine`, `6-Bin Latency Histogram`, `Verdict Exposure Donut` — `19/19` Vitest specs + `DAY_60_ECHARTS_DASHBOARD_VERIFIED`).
5. **Day 61 — Analyst Triage Workbench (`SHAP Visualization` — `LIVE NOW`):** Interactive `[30, 70)` `REVIEW` & `>= 70` `DECLINED` inspection queue (`AnalystTriagePane` + `ShapDriversChart` diverging ECharts + `shapTriage.ts`) visualizing exact Lundberg TreeSHAP risk drivers ($\phi_0 + \sum \phi_j = z$), zero-refresh WebSocket flagged sync, and `CONFIRMED_FRAUD`/`FALSE_POSITIVE` persistence (`23/23` Vitest specs + `DAY_61_ANALYST_SHAP_TRIAGE_VERIFIED`).
6. **Day 62 — Week 9 Buffer & Review (`VERIFIED`):** Go `cmd/week9audit` (`6/6` -> `WEEK_9_FRONTEND_CORE_FUNCTIONAL`), permanent [`ADR-0019`](../docs/adr/0019-week9-frontend-core-architecture-and-review-signoff.md), `week9audit.test.tsx` React Fiber re-render & zero-refresh socket continuity (`25/25` Vitest), & cumulative E2E (`DAY_62_WEEK9_FRONTEND_CORE_FUNCTIONAL`).
7. **Day 63 — Merchant Checkout Simulator (`LIVE NOW`):** Interactive storefront UX (`CheckoutSimulatorPane.tsx` + `Go POST /v1/checkout/simulate` server-side JWT+HMAC signer -> real `/v1/payments` 5-layer pipeline -> live WS confirmation -> Ops ECharts + SHAP Triage jump -> `30/30` Vitest + `DAY_63_CHECKOUT_SIMULATOR_VERIFIED`).
8. **Day 64 — Full Wiring (`TanStack Query` — `LIVE NOW`):** Installed `@tanstack/react-query`, removed `DEFAULT_CHECKOUT_PRESETS` and imperative `useEffect(fetch)` loops cleanly, wired ALL views (`BlankWorkspaceCanvas` 7-route matrix, `LiveOpsFeedPane` `/v1/ops/metrics` strip, `AnalystTriagePane` queues & mutations, `CheckoutSimulatorPane` live `/presets` + `/simulate`, `ArchitectureBlueprintPane` live proxy probes), synced WebSocket `lastSequence` invalidation, & certified `35/35` Vitest (`8` files) + `DAY_64_FULL_WIRING_VERIFIED` (*No mock data remaining*).
9. **Day 65 — Airflow Setup (`MLOps Console` — `LIVE NOW`):** Created [`MlopsConsolePane.tsx`](./src/components/MlopsConsolePane.tsx) + `useMlopsAirflowStatusQuery` wired directly to Go's `/v1/mlops/airflow/status` inspecting live Apache Airflow `2.10.4` scheduled DAG runs cleanly (`37/37` Vitest across `9` files).

---

## 📁 Complete Workspace & Subfolder Index (`Day 57`)

```text
frontend/
├── index.html                           # Single #root mount anchor + inline SVG favicon
├── package.json                         # React 19, Vite 8, TypeScript 7 & Vitest scripts
├── package-lock.json                    # Deterministic SHA-512 npm dependency lockfile
├── tsconfig.json / tsconfig.*.json      # Composite strict TypeScript project references
├── vite.config.ts                       # Vite ESM dev server (:5173), /api proxies & Vitest
├── README.md                            # This portal index
├── src/                                 # React 19 + TS application source (src/README.md)
│   ├── README.md                        # Source root index
│   ├── main.tsx                         # React 19 createRoot() + <StrictMode> bootstrap
│   ├── App.tsx                          # Root declarative state & blank shell composition
│   ├── vite-env.d.ts                    # Typed VITE_* environment variable definitions
│   ├── types/                           # Immutable TypeScript domain contracts (`shell.ts`, `telemetry.ts`)
│   ├── hooks/                           # Native browser WebSocket state machine (`useNovarisWebSocket.ts`)
│   ├── config/                          # Frozen runtime config & Week 9 slot descriptors
│   ├── styles/                          # FinTech CSS tokens & responsive shell styles
│   └── components/                      # Declarative shell, LiveOpsFeedPane & Shadcn primitives
├── tests/                               # Vitest + JSDOM automated specs (tests/README.md)
│   ├── README.md                        # Test suite index
│   ├── setup.ts                         # Testing Library jest-dom matchers, WS stub & cleanup
│   ├── App.test.tsx                     # 5 automated DOM, Virtual DOM & config specs
│   ├── ui.test.tsx                      # 5 Tailwind + Shadcn UI & theme specs
│   ├── websocket.test.tsx               # 5 Day 59 WebSocket push, ring-buffer & backoff specs
│   ├── echarts.test.tsx                 # 4 Day 60 Apache ECharts quantile, EWMA & burst specs
│   ├── triage.test.tsx                  # 4 Day 61 SHAP additivity math, ECharts bar & verdict specs
│   └── week9audit.test.tsx              # 2 Day 62 React Fiber re-render, Kafka->SHAP flow & zero-refresh specs
├── dist/                                # [Gitignored] Compiled production bundle (`npm run build`)
└── node_modules/                        # [Gitignored] Installed npm packages (`npm install`)
```

### Tracked Root Files & Subfolders

| Entry | Role | Link |
| :--- | :--- | :---: |
| **`components.json`** | Shadcn UI CLI & path-alias schema manifest (`new-york`, `rsc: false`, `lucide`) | [`components.json`](./components.json) |
| **`src/`** | Application source (`App.tsx`, `main.tsx`, `hooks/`, `lib/`, `components/charts/`, `components/ui/`, `config/`, `styles/`, `types/`) | [`src/README.md`](./src/README.md) |
| **`tests/`** | Vitest + JSDOM + Testing Library automated specs (`37/37` passed across 9 files) | [`tests/README.md`](./tests/README.md) |
| **`index.html`** | Single-root HTML5 entry template + inline SVG favicon | [`index.html`](./index.html) |
| **`package.json`** | Scripts (`dev`, `build`, `preview`, `typecheck`, `test`) & pinned React 19 / Vite 8 / TS 7 deps | [`package.json`](./package.json) |
| **`package-lock.json`** | Exact resolved npm package lockfile (`0` audit vulnerabilities) | [`package-lock.json`](./package-lock.json) |
| **`tsconfig.json`** | Composite TypeScript project reference root (`tsconfig.app.json` + `tsconfig.node.json`) | [`tsconfig.json`](./tsconfig.json) |
| **`tsconfig.app.json`** | Browser DOM + strict TS 7 compiler config (`paths: @/*`) | [`tsconfig.app.json`](./tsconfig.app.json) |
| **`tsconfig.node.json`** | Node 24 TypeScript config scoping `vite.config.ts` | [`tsconfig.node.json`](./tsconfig.node.json) |
| **`vite.config.ts`** | Vite 8 React plugin, `@/` alias, `/api/*` & `/ws` dev proxies, `manualChunks` & Vitest config | [`vite.config.ts`](./vite.config.ts) |

> [!NOTE]
> **Why `dist/` and `node_modules/` are NOT tracked in Git:** Both `frontend/dist/` (generated by `npm run build`) and `frontend/node_modules/` (`99` downloaded npm packages from `npm install`) are explicitly listed in root [`.gitignore`](../.gitignore) — identically to `services/fraud-ml/.venv/` and `__pycache__/`. Keeping compiled artifacts and downloaded packages out of Git keeps commits clean and prevents stale caches across developer machines.

---

## ⚡ Quick Start & Verification Commands

```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\frontend"

# Install dependencies (clean 0-vulnerability tree):
npm install

# Run strict TypeScript compiler check, Vitest DOM tests & production build:
npm run typecheck
npm run test
npm run build

# Start live Vite HMR dev server at http://127.0.0.1:5173:
npm run dev
```

Or execute the full cross-platform **Days 57–62 Live Verification Gates** (typecheck + `25/25` Vitest + Vite build + live Go-to-Vite WebSocket, ECharts, Analyst SHAP Triage & Week 9 Review E2E) from repo root:

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\frontend\verify_day57_react.ps1
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\frontend\verify_day58_ui.ps1
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\frontend\verify_day59_websocket.ps1
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\frontend\verify_day60_echarts.ps1
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\frontend\verify_day61_triage_shap.ps1
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\frontend\verify_day62_week9_review.ps1
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\frontend\verify_day63_checkout.ps1
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\frontend\verify_day64_full_wiring.ps1
```

---

<div align="center">

<!-- Bottom Banner -->
<p align="center">
  <img src="../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

### 🎓 NOVARIS Frontend Operations Console
*React 19 + TypeScript + Vite Real-Time Settlement & Fraud Management Console*

</div>
