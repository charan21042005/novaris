<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# 🧩 NOVARIS UI Shell Components (`/frontend/src/components`)
### Declarative React 19 Functional Components With Zero-Mock Honesty & Interactive Virtual DOM Reconciliation (`Day 57+`)

<p align="center">
  <img src="https://img.shields.io/badge/Phase_5-Day_69_VERIFIED_(E2E_Integration_%2B_ECharts)-00E5FF?style=flat-square&logo=apacheairflow&logoColor=white" alt="Day 69" />
  <img src="https://img.shields.io/badge/React-19.3.1_Automatic_JSX-61DAFB?style=flat-square&logo=react&logoColor=black" alt="React 19" />
  <img src="https://img.shields.io/badge/Accessibility-ARIA_Tablist_%2B_Radix_UI-00E676?style=flat-square&logo=accessibility&logoColor=white" alt="Accessibility" />
  <img src="https://img.shields.io/badge/Vitest-37%2F37_DOM_Specs_PASSED-6E9F18?style=flat-square&logo=vitest&logoColor=white" alt="Vitest" />
</p>

---

</div>

## 📌 Package Overview

[`frontend/src/components`](../README.md) houses every declarative React 19 presentation and stateful probe unit for **Day 57**. Components keep strict `readonly` prop contracts from [`@/types/shell`](../types/shell.ts), never mutate global DOM nodes directly, and render cleanly across desktop and mobile breakpoints.

---

## 📂 Component Modules Index

| File | Component Export | Role in Operations Shell | Link |
| :--- | :--- | :--- | :---: |
| **`ui/`** | Owned Shadcn UI accessible component primitives | `button.tsx`, `badge.tsx`, `card.tsx`, `tabs.tsx`, `separator.tsx` | [`ui/README.md`](./ui/README.md) |
| **`charts/`** | Apache ECharts tree-shaken live telemetry & SHAP deck | `EChartCanvas.tsx`, `OpsChartsDeck.tsx`, `ShapDriversChart.tsx` (Throughput, P99 SLA, Histogram, Donut, Diverging SHAP) | [`charts/README.md`](./charts/README.md) |
| **`CheckoutSimulatorPane.tsx`** | `CheckoutSimulatorPane` | Day 63–64 live merchant checkout workbench wired cleanly via TanStack `useCheckoutPresetsQuery` & `useCheckoutSimulationMutation` (`0` static presets), 5-layer defense receipt, WS confirmation & ECharts/Triage jumps | [`CheckoutSimulatorPane.tsx`](./CheckoutSimulatorPane.tsx) |
| **`MlopsConsolePane.tsx`** | `MlopsConsolePane` | Days 65–69 unified MLOps console rendering Airflow scheduler ticks, Nightly XGBoost Retraining, MLflow v1–v3 comparison chart, Evidently AI PSI drift surveillance, & Day 69 E2E Loop Hot-Reload stage latencies (`+0 kB` ECharts lock) | [`MlopsConsolePane.tsx`](./MlopsConsolePane.tsx) |
| **`AnalystTriagePane.tsx`** | `AnalystTriagePane` | Dual-pane Day 61/64 fraud triage console wired cleanly via TanStack Query/Mutations (`REVIEW`/`DECLINED` queue, Shapley ECharts, `CONFIRMED_FRAUD`/`FALSE_POSITIVE` verdicts) | [`AnalystTriagePane.tsx`](./AnalystTriagePane.tsx) |
| **`LiveOpsFeedPane.tsx`** | `LiveOpsFeedPane` | Unified Day 59/60/64 live command console pairing `OpsChartsDeck` + server `/v1/ops/metrics` TanStack hydration strip + zero-refresh WS event stream | [`LiveOpsFeedPane.tsx`](./LiveOpsFeedPane.tsx) |
| **`SidebarNav.tsx`** | `SidebarNav` | Collapsible desktop sticky rail (`276px <-> 76px`) + accessible `<1024px` mobile drawer with active route highlighting | [`SidebarNav.tsx`](./SidebarNav.tsx) |
| **`ScheduledModulePlaceholder.tsx`** | `ScheduledModulePlaceholder` | Clean Shadcn placeholder frame for scheduled Day `59–70` views (`telemetry`, `triage`, `checkout`, `mlops`) with zero mock data | [`ScheduledModulePlaceholder.tsx`](./ScheduledModulePlaceholder.tsx) |
| **`ShellHeader.tsx`** | `ShellHeader` | Sticky backdrop-blur top command bar with mobile menu button, brand mark, ARIA quick tabs, Density toggle, Moon/Sun Theme switch & live indicator | [`ShellHeader.tsx`](./ShellHeader.tsx) |
| **`BlankWorkspaceCanvas.tsx`** | `BlankWorkspaceCanvas` | Primary operations shell displaying zero-mock capability slots paired with Day 64's live `7`-endpoint TanStack Query Backend Connectivity Matrix (`Gateway :8080` + `Fraud-ML :8090`) | [`BlankWorkspaceCanvas.tsx`](./BlankWorkspaceCanvas.tsx) |
| **`VirtualDomProbe.tsx`** | `VirtualDomProbe` | Interactive `UI = f(state)` Fiber diffing demonstrator with `12 (CLEARED)`, `54 (REVIEW)`, and `89 (DECLINED)` sample triggers proving selective DOM commits while parent headers stay untouched | [`VirtualDomProbe.tsx`](./VirtualDomProbe.tsx) |
| **`ArchitectureBlueprintPane.tsx`** | `ArchitectureBlueprintPane` | Live proxy routing panel (`/api/gateway`, `/api/fraud`, `/ws`) showing real backend health & polarity tokens | [`ArchitectureBlueprintPane.tsx`](./ArchitectureBlueprintPane.tsx) |

---

<div align="center">

<!-- Bottom Banner -->
<p align="center">
  <img src="../../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

<p align="center">
  <strong>NOVARIS Frontend Components • Maintained by <a href="https://github.com/charan21042005">Tokachichu Sri Charan</a></strong>
</p>

</div>
