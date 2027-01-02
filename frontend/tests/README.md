<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# 🧪 NOVARIS Frontend Automated Test Suite (`/frontend/tests`)
### Vitest 5.1.2 + JSDOM + React Testing Library Component, ECharts, SHAP, Checkout & TanStack Query Verification (`38/38 PASSED`)

<p align="center">
  <img src="https://img.shields.io/badge/Phase_1_to_4-COMPLETED_(Backend_%2B_Fraud_AI)-00C853?style=flat-square&logo=checkbox&logoColor=white" alt="Phases 1-4" />
  <img src="https://img.shields.io/badge/Phase_5-Day_70_38%2F38_Specs_PASSED-00E676?style=flat-square&logo=vitest&logoColor=white" alt="Vitest 38/38" />
  <img src="https://img.shields.io/badge/Environment-JSDOM_31.3.0_%2B_Testing_Library-7C4DFF?style=flat-square&logo=testinglibrary&logoColor=white" alt="Testing Library" />
  <img src="https://img.shields.io/badge/Zero_Refresh-Fiber_DOM_Identity_%2B_Live_WS-00E5FF?style=flat-square&logo=react&logoColor=black" alt="Zero Refresh" />
</p>

---

</div>

## 📌 Package Overview

[`frontend/tests`](../README.md) validates React 19 UI rendering, accessibility ARIA roles, Virtual DOM node-preservation guarantees, and immutable shell configuration in Node.js via **Vitest 5.1.2** + **JSDOM** (`npm run test`).

```mermaid
flowchart LR
    Vitest["Vitest 5.1.2\n(vite.config.ts JSDOM)"] --> Setup["tests/setup.ts\njest-dom matchers + afterEach cleanup()"]
    Setup --> Specs["tests/App.test.tsx (5 Specs)"]
    Specs --> S1["1. Blank Shell & React 19 Badge"]
    Specs --> S2["2. All 6 Week 9 Capability Slots"]
    Specs --> S3["3. Virtual DOM Diff & Header Identity"]
    Specs --> S4["4. Density Toggle & Blueprint Tab"]
    Specs --> S5["5. Frozen Proxy Env Defaults"]
```

---

## 📂 Test Files Index

| File | Coverage Scope | Key Assertions Verified | Link |
| :--- | :--- | :--- | :---: |
| **`setup.ts`** | Global Vitest setup & teardown | Registers `@testing-library/jest-dom/vitest` DOM matchers and executes `afterEach(() => cleanup())` for clean test isolation | [`setup.ts`](./setup.ts) |
| **`App.test.tsx`** | Day 57–58 shell integration specs (`5/5 PASSED`) | Verifies styled operations shell, `6` module slots, Virtual DOM cycle `#1->#2->#3` (`headerBefore` DOM identity intact), density switch, & frozen `/api/*` proxies | [`App.test.tsx`](./App.test.tsx) |
| **`ui.test.tsx`** | Day 58 Tailwind v4 + Shadcn UI & navigation specs (`5/5 PASSED`) | Verifies `cn()` conflict resolution, `Button asChild`, Dark/Light `<html>` polarity sync, desktop sidebar collapse + scheduled route nav, & mobile drawer auto-close | [`ui.test.tsx`](./ui.test.tsx) |
| **`websocket.test.tsx`** | Day 59 full-duplex WebSocket stream specs (`5/5 PASSED`) | Verifies RFC 6455 endpoint resolution, zero-refresh pushed rows, bidirectional `client.ping -> server.pong` RTT measurement, `100`-row ring buffer cap, and exponential backoff reconnect | [`websocket.test.tsx`](./websocket.test.tsx) |
| **`echarts.test.tsx`** | Day 60 Apache ECharts quantile math & UI specs (`4/4 PASSED`) | Verifies nearest-rank `P50/P95/P99` percentiles, EWMA (`alpha=0.25`), `30s` TPS buckets, `12.0ms` SLA % compliance, 4 ECharts container mounts, & `client.emit_burst` dispatch | [`echarts.test.tsx`](./echarts.test.tsx) |
| **`triage.test.tsx`** | Day 61 Analyst Triage & TreeSHAP visual specs (`4/4 PASSED`) | Verifies Shapley Local Accuracy additivity (`phi_0 + sum(phi_j)`), strict `\|phi_j\|` descending sort, `ShapDriversChart` diverging ECharts mount, live WS `REVIEW` ingestion, & `CONFIRMED_FRAUD` `POST /verdict` persistence | [`triage.test.tsx`](./triage.test.tsx) |
| **`week9audit.test.tsx`** | Day 62 Week 9 Review specs (`2/2 PASSED`) | Verifies React Fiber selective DOM identity under WS pushes (`headerBefore`/`footerBefore` untouched), multi-tab single-socket continuity, & end-to-end `REVIEW -> FALSE_POSITIVE` live transition | [`week9audit.test.tsx`](./week9audit.test.tsx) |
| **`checkout.test.tsx`** | Day 63 Merchant Checkout Simulator specs (`5/5 PASSED`) | Verifies USD->cents conversion, React `onClick`/`onChange`/`onSubmit` form validation, live 5-layer receipt + WS match, `Idempotent-Replayed: true` UI badge, & direct jumps into Ops ECharts / SHAP Triage | [`checkout.test.tsx`](./checkout.test.tsx) |
| **`day64_full_wiring.test.tsx`** | Day 64 Full TanStack Query Wiring & Zero-Mock specs (`5/5 PASSED`) | Verifies isolated `QueryClient` keys, live 7-probe multi-service health hydration, honest OFFLINE state transparency, cross-pane `opsMetrics` + `triageQueue` invalidation on Checkout pay, & zero mock preset arrays | [`day64_full_wiring.test.tsx`](./day64_full_wiring.test.tsx) |
| **`mlops.test.tsx`** | Days 65–69 Airflow, Retraining, MLflow Registry, Evidently Drift & E2E Loop specs (`2/2 PASSED`) | Verifies live `HEALTHY_SCHEDULED` Day 65 topology, `RETRAINED_CANDIDATE_READY` Day 66 metrics, `MLFLOW_REGISTRY_VERIFIED` v1–v3 cards, `DRIFT_MONITOR_VERIFIED` PSI ECharts, `MLOPS_INTEGRATION_VERIFIED` Day 69 live hot-reload & honest `GATEWAY OFFLINE` fallback alert | [`mlops.test.tsx`](./mlops.test.tsx) |
| **`day70_capstone.test.tsx`** | Day 70 Phase 5 Capstone E2E certification (`1/1 PASSED`) | Verifies `Phase 5 COMPLETE` banner, bi-directional `/ws` push into Analyst SHAP Triage, & MLOps Console live status routing (`38/38` total Vitest green) | [`day70_capstone.test.tsx`](./day70_capstone.test.tsx) |

---

<div align="center">

<!-- Bottom Banner -->
<p align="center">
  <img src="../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

<p align="center">
  <strong>NOVARIS Frontend Test Suite • Maintained by <a href="https://github.com/charan21042005">Tokachichu Sri Charan</a></strong>
</p>

</div>
