<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# 🖥️ NOVARIS • Operations Dashboard & Fraud Analyst Console (`/frontend`)
### Phase 5 Frontend Command Deck: React 19 + TypeScript 7 + Vite 8 + WebSockets + Apache ECharts + TreeSHAP Triage

<p align="center">
  <img src="https://img.shields.io/badge/Phase_1_to_4-COMPLETED_(Backend_%2B_Fraud_AI)-00C853?style=flat-square&logo=checkbox&logoColor=white" alt="Phases 1-4" />
  <img src="https://img.shields.io/badge/Phase_5_Progress-Day_57_React_19_Shell_VERIFIED-00E5FF?style=flat-square&logo=react&logoColor=white" alt="Day 57" />
  <img src="https://img.shields.io/badge/React-19.3.1_(StrictMode_Virtual_DOM)-61DAFB?style=flat-square&logo=react&logoColor=black" alt="React 19" />
  <img src="https://img.shields.io/badge/TypeScript-7.1.2_(Strict_Mode)-3178C6?style=flat-square&logo=typescript&logoColor=white" alt="TypeScript" />
  <img src="https://img.shields.io/badge/Bundler-Vite_8.4.5_(Native_ESM_HMR)-646CFF?style=flat-square&logo=vite&logoColor=white" alt="Vite" />
  <img src="https://img.shields.io/badge/Testing-Vitest_5.1.2_%2B_Testing_Library-6E9F18?style=flat-square&logo=vitest&logoColor=white" alt="Vitest" />
  <img src="https://img.shields.io/badge/Upcoming-TailwindCSS_%E2%80%A2_Shadcn_UI_%E2%80%A2_ECharts_%E2%80%A2_WS-7C4DFF?style=flat-square&logo=tailwindcss&logoColor=white" alt="Upcoming Days" />
</p>

---

</div>

## 📌 Portal Overview

The **`/frontend`** workspace is NOVARIS's real-time human visibility and intervention surface for **Phase 5 (`Days 57–70`, Weeks 9–10)**. It connects directly to Go's 5-layer API Gateway (`:8080`) and Python's sub-12ms Fraud-ML ONNX + TreeSHAP Engine (`:8090`) via clean Vite dev proxies (`/api/gateway`, `/api/fraud`, `/ws`).

### Progressive Phase 5 Rollout (`Days 57–64`):
1. **Day 57 — React 19 + TypeScript + Vite Blank Shell (`LIVE NOW`):** Strict TypeScript workspace, semantic design tokens (`src/styles/`), glassmorphic operations header, Week 9 capability slot cards (zero mock transactions), and an interactive **Virtual DOM Reconciliation Probe**.
2. **Day 58 — UI Foundation (`Next`):** `TailwindCSS` + `Shadcn UI` navigation rail, theming & responsive shell primitives.
3. **Day 59 — Full-Duplex WebSocket Stream:** Persistent `ws://` feed pushing live payment decisions with zero polling.
4. **Day 60 — Live Telemetry (`Apache ECharts`):** Real-time TPS throughput & `<12ms` P50/P95/P99 latency curves.
5. **Day 61 — Analyst Triage Workbench:** Interactive `[30, 70)` `REVIEW` queue visualizing per-case **TreeSHAP** risk drivers.
6. **Days 63–64 — Merchant Checkout Simulator & `TanStack Query` Wiring:** End-to-end zero-mock payment submission -> scoring -> triage workflow.

---

## 📁 Workspace Layout (`Day 57`)

```text
frontend/
├── index.html                           # Single #root mount anchor + inline SVG favicon
├── package.json                         # React 19, Vite 8, TypeScript 7 & Vitest scripts
├── tsconfig.json / tsconfig.*.json      # Composite strict TypeScript project references
├── vite.config.ts                       # Vite ESM dev server (:5173), /api proxies & Vitest
├── src/
│   ├── main.tsx                         # React 19 createRoot() + <StrictMode> bootstrap
│   ├── App.tsx                          # Root declarative state & blank shell composition
│   ├── vite-env.d.ts                    # Typed VITE_* environment variable definitions
│   ├── types/shell.ts                   # Immutable domain unions & shell interfaces
│   ├── config/environment.ts            # Frozen runtime config & Week 9 slot descriptors
│   ├── styles/
│   │   ├── tokens.css                   # FinTech obsidian/cyan/emerald CSS custom tokens
│   │   └── shell.css                    # Sticky glass header, grid slots & probe layout
│   └── components/
│       ├── ShellHeader.tsx              # Brand shield mark, view tabs, density & live pill
│       ├── BlankWorkspaceCanvas.tsx     # Zero-mock blank ops shell & Day 58-64 slot cards
│       ├── VirtualDomProbe.tsx          # Interactive UI = f(state) DOM-diff demonstrator
│       └── ArchitectureBlueprintPane.tsx# Proxy topology & quality gate reference pane
└── tests/
    ├── setup.ts                         # Testing Library jest-dom matchers & cleanup
    └── App.test.tsx                     # 5 automated DOM, Virtual DOM & config specs
```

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

Or execute the full cross-platform **Day 57 Live Verification Gate** (typecheck + Vitest + Vite build + live dev server HTTP/ESM check) from repo root:

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\frontend\verify_day57_react.ps1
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
