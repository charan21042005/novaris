<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# 🏛️ ADR-0019: Week 9 Frontend Core Review, React Virtual DOM Fiber Re-Render Boundaries, Kafka-to-Analyst Data Flow & Zero-Refresh Sign-Off

<p align="center">
  <img src="https://img.shields.io/badge/ADR-0019_(Accepted)-00E676?style=flat-square&logo=markdown&logoColor=white" alt="ADR-0019 Accepted" />
  <img src="https://img.shields.io/badge/Milestone-Day_62_of_84_(Week_9_Buffer_%26_Review)-00E5FF?style=flat-square&logo=target&logoColor=white" alt="Day 62" />
  <img src="https://img.shields.io/badge/Phase-5_of_6:_Frontend_%2B_MLOps-7C4DFF?style=flat-square&logo=react&logoColor=white" alt="Phase 5" />
  <img src="https://img.shields.io/badge/Audit_Stages-6%2F6_VERIFIED_(week9audit)-00E676?style=flat-square&logo=checkbox&logoColor=white" alt="6/6 Audit Stages" />
  <img src="https://img.shields.io/badge/Vitest-26%2F26_Specs_PASSED-6E9F18?style=flat-square&logo=vitest&logoColor=white" alt="Vitest 26/26" />
  <img src="https://img.shields.io/badge/ECharts_Bundle-191.57_kB_Gzip_(Zero_Bloat)-E43961?style=flat-square&logo=apacheecharts&logoColor=white" alt="ECharts" />
  <img src="https://img.shields.io/badge/Outcome-Frontend_core_functional-00C853?style=flat-square&logo=checkmarx&logoColor=white" alt="Outcome" />
</p>

---

</div>

> **Date:** `2026-12-26` | **Status:** `Accepted`  
> **Phase / Milestone:** Phase 5 — Frontend Operations Dashboard & Self-Improving MLOps (`Day 62: Buffer & Review — Week 9 Retrospective`)  
> **Authors:** NOVARIS Core, Streaming & Frontend Engineering  
> **Curriculum Mapping:** `Phase 5, Week 9, Day 62` — *Topics: React basics, WebSockets, live charting, SHAP UI + From memory: Explain what re-renders in React when a WebSocket message arrives + Explain: Describe the flow of one flagged transaction from Kafka to the analyst's screen + Do: Re-check the dashboard still updates live with no page refresh*  
> **Outcome Certified:** **`Frontend core functional`** (`DAY_62_WEEK9_FRONTEND_CORE_FUNCTIONAL`)

---

## 1. Context & Purpose of the Week 9 Frontend Core Review

Across **Days 57 through 61 (`Week 9` of the 84-Day NOVARIS Curriculum)**, NOVARIS stood up its live human operations console inside [`frontend/`](../../frontend/README.md) wired directly into Go Gateway [`services/gateway/`](../../services/gateway/README.md) and Python Fraud-ML [`services/fraud-ml/`](../../services/fraud-ml/README.md):

1. **Day 57 (`React Project Setup`):** React `19.3.1`, TypeScript `7.1.2` Strict Mode, Vite `8.4.5` Native ESM dev server, same-origin proxies (`/api/gateway`, `/api/fraud`, `/ws`), and Virtual DOM Probe (`5/5` Vitest specs).
2. **Day 58 (`UI Foundation`):** TailwindCSS `v4.3.5` `@theme inline` tokens, Shadcn UI / Radix accessible primitives (`Button`, `Badge`, `Card`, `Tabs`, `Separator`), collapsible `SidebarNav` + mobile drawer, and dual Obsidian Dark <-> Daylight Slate polarity (`10/10` Vitest specs).
3. **Day 59 (`WebSocket Basics`):** Zero-dependency RFC 6455 codec & concurrent broadcast `Hub` (`services/gateway/internal/ws`), bidirectional `client.ping -> server.pong` RTT probing, `100`-row bounded browser ring, and `LiveOpsFeedPane` (`15/15` Vitest specs, `DAY_59_WEBSOCKET_LIVE_VERIFIED`).
4. **Day 60 (`Ops Dashboard`):** Tree-shaken `echarts/core` `CanvasRenderer` 4-panel deck (`30s TPS`, `Nearest-Rank P50/P95/P99 vs 12.0ms SLA MarkLine`, `6-Bin Latency Histogram`, `Verdict Donut`), Go `O(1)` `OpsMetricsTracker`, `-49.0%` bundle reduction (`191.57 kB` gzip), & 20-PNG EDA notebook (`19/19` Vitest specs, `DAY_60_ECHARTS_DASHBOARD_VERIFIED`).
5. **Day 61 (`Analyst Triage UI`):** Go bounded `200`-case `internal/triage::QueueStore`, `SetOnFlaggedEvent` hook, lazy `/v1/explain` hydration, React `AnalystTriagePane` + diverging `ShapDriversChart` (`+0.00 kB` vendor growth), `CONFIRMED_FRAUD`/`FALSE_POSITIVE` persistence to PostgreSQL `fraud_reviews`, Spaced Recall (`Days 50–51 Feast + SHAP`), & 25-PNG notebook (`23/23` Vitest specs, `DAY_61_ANALYST_SHAP_TRIAGE_VERIFIED`).

Before connecting **Day 63's interactive Checkout Simulator**, **Day 64's `TanStack Query` full-app wiring**, and **Week 10's autonomous Airflow + MLflow + Evidently AI MLOps loop**, Day 62 audits and proves every interactive link across Week 9 end-to-end.

---

## 2. Curriculum Spaced Recall & First-Principles Architecture Rationale

### 2.1 From Memory — What Re-Renders in React When a WebSocket Message Arrives?

When a binary/text RFC 6455 frame arrives inside [`useNovarisWebSocket.ts`](../../frontend/src/hooks/useNovarisWebSocket.ts):
1. **`ws.onmessage` parses the JSON packet** (`kind === 'tx.event'`) and calls `setEvents((prev) => [evt, ...prev].slice(0, MAX_STREAM_EVENTS))` + `setTotalEventsReceived((n) => n + 1)` inside [`App.tsx`](../../frontend/src/App.tsx) (via React 18/19 automatic event batching — triggering **one single render cycle**, not two!).
2. **Scoped Reconciliation Down the Component Tree (`UI = f(state)`):**
   - [`App.tsx`](../../frontend/src/App.tsx) holds ONLY `wsStream` and passes `wsConnectionState` + `wsEventsCount` into [`ShellHeader.tsx`](../../frontend/src/components/ShellHeader.tsx) and `stream={wsStream}` into the **currently mounted view only** (`<LiveOpsFeedPane />` OR `<AnalystTriagePane />`).
   - React reconciles the Virtual DOM tree top-down:
     * `<SidebarNav />`, the background `.nv-dot-grid`, `<footer>`, and `ShellHeader`'s `<nav>` tab buttons receive identical props and **skip DOM mutation completely (`headerDomNodeBefore === headerDomNodeAfter`)**!
     * Inside `<ShellHeader />`, ONLY the WS event badge counter updates its text node.
     * Inside `<AnalystTriagePane />`, `useMemo(() => mergeStreamAndApiTriageCases(apiCases, stream.events))` recomputes flagged cases, prepending the new case card and updating `<ShapDriversChart />` smoothly via `chartInstance.setOption(...)` **without destroying/recreating the HTML5 `<canvas>` DOM element**!

### 2.2 Explain — Flow of One Flagged Transaction From Kafka to the Analyst's Screen

```mermaid
flowchart LR
    KafkaIn["Kafka Topic\nnovaris.tx.enriched\n(37D Feast Features)"] -->|"Score 61.85% REVIEW\n+ TreeSHAP phi_j"| Gateway["Go Gateway\nPOST /v1/payments + Hub.BroadcastEvent"]
    Gateway -->|"1. SetOnFlaggedEvent"| Triage["internal/triage::QueueStore\n(Bounded 200 Ring + |phi_j| Sort)"]
    Gateway -->|"2. RFC 6455 Text Frame\n(Zero Polling Push)"| WS["Vite /ws Proxy ->\nChrome WebSocket.onmessage"]
    WS -->|"3. Automatic Batch\nuseNovarisWebSocket"| React["React 19 Fiber Tree\nmergeStreamAndApiTriageCases"]
    Triage -.->|"Optional Lazy Hydration\nGET /v1/triage/cases/{id}"| React
    React -->|"4. ECharts setOption\n+ Regulatory Table"| Screen["Analyst Triage Workbench\n(Crimson +Risk / Emerald -Trust Bars)"]
    Screen -->|"5. Confirm Fraud / False Positive"| SQL[("PostgreSQL fraud_reviews\nDay 66 Airflow Label Input")]
```

1. **Streaming & Scoring:** Kafka carries the Feast-enriched payment vector (`37` canonical features, `0.0e+00` skew) to Fraud-ML ONNX + Lundberg TreeSHAP (`phi_0 + sum(phi_j) == z`), producing score **`61.85%` (`REVIEW [30, 70)`)**.
2. **Dual Dispatch in Go Gateway:** `Hub.BroadcastEvent` synchronously notifies `internal/triage::QueueStore` (`SetOnFlaggedEvent` — bypassing `CLEARED < 30` traffic wait-free) AND fans out the JSON `LiveTelemetryEvent` (carrying `explanation_factors`, `shap_base_value`, `shap_baseline_risk_pct`) across every open WebSocket client's bounded `send` channel (`cap = 64`).
3. **Browser Ingest & Sticky Merge:** Vite proxies `ws://127.0.0.1:5173/ws` straight to Go `:8080/ws`. React's lifted `useNovarisWebSocket` appends the packet into its bounded `100`-row array, `mergeStreamAndApiTriageCases` preserves any existing human verdicts cleanly, and `ShapDriversChart` renders horizontal diverging bars immediately with zero page reload.
4. **Human Verdict Closure:** Clicking **`Confirm Fraud`** or **`Mark False Positive`** executes `POST /v1/triage/cases/{id}/verdict` -> inserts cleanly into `fraud_reviews` (`migrations/002_fraud_and_features.sql`) -> broadcasts `novaris.fraud.triaged` back over WebSockets so all teammate tabs stay synchronized.

### 2.3 Do — Live Zero-Refresh Re-Verification

Re-verified cleanly after all edits via:
- Go automated Week 9 certifier CLI: `go run ./cmd/week9audit` (**`6/6` stages VERIFIED** -> `WEEK_9_FRONTEND_CORE_FUNCTIONAL`).
- Vitest JSDOM DOM & Fiber identity verification suite (`frontend/tests/week9audit.test.tsx` + Days 57–61 suites -> **`26/26` specs PASSED**).
- Cross-process Gateway (`:18080`) + Vite proxy (`:15173`) live script: `.\scripts\frontend\verify_day62_week9_review.ps1` (`DAY_62_WEEK9_FRONTEND_CORE_FUNCTIONAL`).

---

## 3. Architectural Commitments Heading Into Days 63–70

1. **Keep `useNovarisWebSocket` Lifted in `App.tsx`:** Never localize WebSocket sockets inside route-conditional children; switching tabs must remain lossless.
2. **Preserve `CLEARED` Zero-Lock Bypass:** `internal/triage` and future Day 63 Checkout Simulator high-frequency probes must never degrade Go hot-path throughput.
3. **Extend Pure Lib Helpers cleanly on Day 64:** `TanStack Query` will wrap REST calls around `opsMetrics.ts` and `shapTriage.ts` cleanly without altering domain math.

---

<div align="center">

<!-- Bottom Banner -->
<p align="center">
  <img src="../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

<p align="center">
  <strong>NOVARIS Architecture Decision Records • Maintained by <a href="https://github.com/charan21042005">Tokachichu Sri Charan</a></strong>
</p>

</div>
