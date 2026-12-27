<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# ⚡ NOVARIS Frontend Application Source (`/frontend/src`)
### React 19 Virtual DOM Entrypoint, Strict TypeScript Shell Components, Design Tokens & Environment Contracts (`Day 57+`)

<p align="center">
  <img src="https://img.shields.io/badge/Phase_1_to_4-COMPLETED_(Backend_%2B_Fraud_AI)-00C853?style=flat-square&logo=checkbox&logoColor=white" alt="Phases 1-4" />
  <img src="https://img.shields.io/badge/Phase_5-Day_63_VERIFIED_(Merchant_Checkout_%2B_Week_9)-00E5FF?style=flat-square&logo=apacheecharts&logoColor=white" alt="Phase 5 Day 63" />
  <img src="https://img.shields.io/badge/React-19.3.1_(StrictMode_createRoot)-61DAFB?style=flat-square&logo=react&logoColor=black" alt="React 19" />
  <img src="https://img.shields.io/badge/TypeScript-7.1.2_(tsc_--noEmit_0_Errors)-3178C6?style=flat-square&logo=typescript&logoColor=white" alt="TypeScript" />
  <img src="https://img.shields.io/badge/Bundler-Vite_8.4.5_(Native_ESM)-646CFF?style=flat-square&logo=vite&logoColor=white" alt="Vite" />
</p>

---

</div>

## 📌 Package Overview

[`frontend/src`](../README.md) contains all browser-executed TypeScript (`TS` / `TSX`) and CSS modules compiled on demand by **Vite 8.4.5** into React 19's Virtual DOM tree. All imports resolve cleanly via the `@/` alias configured identically in [`tsconfig.app.json`](../tsconfig.app.json) and [`vite.config.ts`](../vite.config.ts).

```mermaid
flowchart TB
    Main["main.tsx\n(createRoot + StrictMode + CSS tokens)"] --> App["App.tsx\n(Root Shell View & Density State)"]
    App --> Header["components/ShellHeader.tsx"]
    App --> Canvas["components/BlankWorkspaceCanvas.tsx"]
    App --> Probe["components/VirtualDomProbe.tsx"]
    App --> BP["components/ArchitectureBlueprintPane.tsx"]
    Canvas --> Cfg["config/environment.ts\n(Frozen Proxy URLs & Slots)"]
    Header --> Types["types/shell.ts\n(Strict Domain Unions)"]
```

---

## 📂 Subfolders & Source Files Index

### Subfolders (Each Documented With Its Own `README.md`):

| Subfolder | Responsibility | Files Inside | Link |
| :--- | :--- | :--- | :---: |
| **`components/`** | Declarative React 19 layout, interactive Checkout (`CheckoutSimulatorPane`), live WS feed, Apache ECharts (`charts/`), nav rail, mobile drawer & Shadcn primitives (`ui/`) | `CheckoutSimulatorPane.tsx`, `AnalystTriagePane.tsx`, `LiveOpsFeedPane.tsx`, `charts/OpsChartsDeck.tsx`, `SidebarNav.tsx`, `ShellHeader.tsx`, `ui/` | [`components/README.md`](./components/README.md) |
| **`hooks/`** | Native browser API custom React 19 hooks | `useNovarisWebSocket.ts` | [`hooks/README.md`](./hooks/README.md) |
| **`lib/`** | Core frontend helper functions, checkout math & telemetry quantiles | `utils.ts`, `opsMetrics.ts`, `shapTriage.ts`, `checkoutSimulator.ts` | [`lib/README.md`](./lib/README.md) |
| **`config/`** | Frozen Vite runtime config & Phase 5 module descriptors | `environment.ts` | [`config/README.md`](./config/README.md) |
| **`styles/`** | Zero-runtime CSS custom tokens & layout stylesheet | `tokens.css`, `shell.css` | [`styles/README.md`](./styles/README.md) |
| **`types/`** | Immutable TypeScript union & interface definitions | `shell.ts`, `telemetry.ts`, `checkout.ts` | [`types/README.md`](./types/README.md) |

### Root Source Files (`frontend/src/`):

| File | Responsibility | Key Symbols & Behavior | Link |
| :--- | :--- | :--- | :---: |
| **`main.tsx`** | React 19 browser bootstrap entrypoint | Defensive `#root` check, loads `tokens.css` & `shell.css`, mounts `<StrictMode><App /></StrictMode>` via `createRoot` | [`main.tsx`](./main.tsx) |
| **`App.tsx`** | Root shell state coordinator (`UI = f(state)`) | Manages `activeView` (`canvas \| vdom-probe \| blueprint`) & `density` (`comfortable \| compact`) cleanly | [`App.tsx`](./App.tsx) |
| **`vite-env.d.ts`** | Ambient Vite client & `VITE_*` typing | Typed `ImportMetaEnv` (`VITE_APP_TITLE`, `VITE_GATEWAY_URL`, `VITE_FRAUD_ML_URL`, `VITE_WS_URL`) | [`vite-env.d.ts`](./vite-env.d.ts) |

---

<div align="center">

<!-- Bottom Banner -->
<p align="center">
  <img src="../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

<p align="center">
  <strong>NOVARIS Frontend Source Tree • Maintained by <a href="https://github.com/charan21042005">Tokachichu Sri Charan</a></strong>
</p>

</div>
