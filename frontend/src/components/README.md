<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# 🧩 NOVARIS UI Shell Components (`/frontend/src/components`)
### Declarative React 19 Functional Components With Zero-Mock Honesty & Interactive Virtual DOM Reconciliation (`Day 57+`)

<p align="center">
  <img src="https://img.shields.io/badge/Phase_5-Day_63_VERIFIED_(Checkout_%2B_SHAP_%2B_ECharts_%2B_WS)-00E5FF?style=flat-square&logo=apacheecharts&logoColor=white" alt="Day 63" />
  <img src="https://img.shields.io/badge/React-19.3.1_Automatic_JSX-61DAFB?style=flat-square&logo=react&logoColor=black" alt="React 19" />
  <img src="https://img.shields.io/badge/Accessibility-ARIA_Tablist_%2B_Radix_UI-00E676?style=flat-square&logo=accessibility&logoColor=white" alt="Accessibility" />
  <img src="https://img.shields.io/badge/Vitest-30%2F30_DOM_Specs_PASSED-6E9F18?style=flat-square&logo=vitest&logoColor=white" alt="Vitest" />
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
| **`CheckoutSimulatorPane.tsx`** | `CheckoutSimulatorPane` | Day 63 interactive merchant checkout workbench: `4` presets (`CLEARED`/`REVIEW`/`DECLINED`), controlled dollar->cents form, idempotency replay controls, 5-layer defense receipt, WS confirmation & cross-pane ECharts/Triage jumps | [`CheckoutSimulatorPane.tsx`](./CheckoutSimulatorPane.tsx) |
| **`AnalystTriagePane.tsx`** | `AnalystTriagePane` | Dual-pane Day 61 fraud triage console (`REVIEW`/`DECLINED` queue, Shapley local-accuracy bar, diverging ECharts drivers, `Confirm Fraud`/`False Positive` audit actions, Spaced Recall card) | [`AnalystTriagePane.tsx`](./AnalystTriagePane.tsx) |
| **`LiveOpsFeedPane.tsx`** | `LiveOpsFeedPane` | Unified Day 59/60 live command console combining `OpsChartsDeck` + zero-refresh WS event stream table, RTT ping & burst probes | [`LiveOpsFeedPane.tsx`](./LiveOpsFeedPane.tsx) |
| **`SidebarNav.tsx`** | `SidebarNav` | Collapsible desktop sticky rail (`276px <-> 76px`) + accessible `<1024px` mobile drawer with active route highlighting | [`SidebarNav.tsx`](./SidebarNav.tsx) |
| **`ScheduledModulePlaceholder.tsx`** | `ScheduledModulePlaceholder` | Clean Shadcn placeholder frame for scheduled Day `59–70` views (`telemetry`, `triage`, `checkout`, `mlops`) with zero mock data | [`ScheduledModulePlaceholder.tsx`](./ScheduledModulePlaceholder.tsx) |
| **`ShellHeader.tsx`** | `ShellHeader` | Sticky backdrop-blur top command bar with mobile menu button, brand mark, ARIA quick tabs, Density toggle, Moon/Sun Theme switch & live indicator | [`ShellHeader.tsx`](./ShellHeader.tsx) |
| **`BlankWorkspaceCanvas.tsx`** | `BlankWorkspaceCanvas` | Primary Day 57 landing view displaying the zero-mock operations shell status card, runtime specs (`React 19.3.1`, `TypeScript Strict`, `/api/gateway`, `/api/fraud`), and all `6` Week 9 rollout cards | [`BlankWorkspaceCanvas.tsx`](./BlankWorkspaceCanvas.tsx) |
| **`VirtualDomProbe.tsx`** | `VirtualDomProbe` | Interactive `UI = f(state)` Fiber diffing demonstrator with `12 (CLEARED)`, `54 (REVIEW)`, and `89 (DECLINED)` sample triggers proving selective DOM commits while parent headers stay untouched | [`VirtualDomProbe.tsx`](./VirtualDomProbe.tsx) |
| **`ArchitectureBlueprintPane.tsx`** | `ArchitectureBlueprintPane` | Read-only proxy routing map (`/api/gateway`, `/api/fraud`, `/ws`) and local CLI verification strip inside the shell | [`ArchitectureBlueprintPane.tsx`](./ArchitectureBlueprintPane.tsx) |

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
