<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# ⚡ NOVARIS Phase 5 Verification & Operations Runbook
### Progressive Copy-Paste Command Cheat Sheet Across Phase 5 Frontend + MLOps Milestones (Days 57–70)

<p align="center">
  <img src="https://img.shields.io/badge/Phase_1_Capstone-COMPLETED_(100%25_Verified)-00C853?style=flat-square&logo=checkbox&logoColor=white" alt="Phase 1 Capstone" />
  <img src="https://img.shields.io/badge/Phase_2_Capstone-COMPLETED_(100%25_Verified)-00E676?style=flat-square&logo=apachekafka&logoColor=white" alt="Phase 2 Capstone" />
  <img src="https://img.shields.io/badge/Phase_3_Capstone-COMPLETED_(10x_Zero_Race)-00E676?style=flat-square&logo=shield&logoColor=white" alt="Phase 3 Capstone" />
  <img src="https://img.shields.io/badge/Phase_4_Capstone-COMPLETED_(Fraud_AI_Engine)-00E676?style=flat-square&logo=onnx&logoColor=white" alt="Phase 4 Capstone" />
  <img src="https://img.shields.io/badge/Runbook-Phase_5_Frontend_%2B_MLOps-00E5FF?style=flat-square&logo=gitbook&logoColor=white" alt="Runbook" />
  <img src="https://img.shields.io/badge/Days-57_to_70_(Progressive_Living_Doc)-7C4DFF?style=flat-square&logo=target&logoColor=white" alt="Days" />
  <img src="https://img.shields.io/badge/Stack-React_19_%7C_Vite_%7C_WS_%7C_ECharts_%7C_Airflow_%7C_MLflow_%7C_Evidently-61DAFB?style=flat-square&logo=react&logoColor=black" alt="Stack" />
  <img src="https://img.shields.io/badge/Status-ACTIVE_(Day_69_E2E_MLOps_Verified_%7C_Day_70_Next)-00E676?style=flat-square&logo=apacheecharts&logoColor=white" alt="Active" />
  <img src="https://img.shields.io/badge/Shell-PowerShell_%26_Bash-7C4DFF?style=flat-square&logo=powershell&logoColor=white" alt="Shell" />
</p>

---

</div>

## 📌 Purpose of This Runbook

This document is the **living central command cheat sheet** for **Phase 5: Frontend Operations Dashboard & Self-Improving MLOps (`Days 57–70`, Weeks 9–10)** of NOVARIS. As each day completes (`Day 57 -> Day 70`), verified React/Vite commands, WebSocket streaming probes, ECharts/TanStack Query UI checks, Airflow CLI triggers, MLflow model-registry server commands, and Evidently AI drift audits replace each `[Pending]` section cleanly while keeping prior Phase 1–4 regression commands intact.

> [!NOTE]
> **Progressive Maintenance Workflow:** Start every Phase 5 morning by running Section `0` (`Pre-Phase 5 Readiness Check`) so Node.js, Go Gateway, Python `services/fraud-ml`, and infrastructure containers start green cleanly.

---

## 🌐 Planned Phase 5 Port & Toolchain Matrix

| Component | Stack / Runtime | Target Dev Port | Role in Weeks 9–10 Flow |
| :--- | :--- | :---: | :--- |
| **Operations Dashboard & Simulator** | React 19 + TypeScript + Vite (`TanStack Query`, `ECharts`) | `:5173` | Live ops telemetry, SHAP triage queue, & merchant checkout UX |
| **Go API Gateway & WS Hub** | Go 1.22+ (`services/gateway`) | `:8080` | HTTP checkouts + full-duplex `ws://localhost:8080/ws` broadcast push |
| **Adaptive Fraud AI Engine** | Python 3.10+ (`services/fraud-ml`, ONNX + TreeSHAP + Feast) | `:8090` | Sub-`12 ms` scoring, SHAP drivers & MLflow-reloaded model hot-swap |
| **Apache Airflow** | Airflow Scheduler + Webserver (`DAGs`) | `:8081` | Scheduled nightly retraining pipeline pulling `fraud_reviews` labels |
| **MLflow Model Registry** | MLflow Tracking + Artifact Store | `:5000` | Experiment runs, `PR-AUC` comparison, & `staging -> production` versioning |
| **Evidently AI Drift Engine** | Evidently Reports + Alerts | CLI / `:8095` | Automated covariate (`PSI`/`KS`) and prediction drift monitoring |

---

## 📑 Table of Contents

0. [Pre-Phase 5 Readiness Check (Certified Phase 1–4 Baseline & Node/Python Toolchain)](#0-pre-phase-5-readiness-check-certified-phase-14-baseline--nodepython-toolchain)
1. [Day 57 — React Project Setup (`React 19.3.1 + TypeScript 7.1.2 + Vite 8.4.5`) ✅](#1-day-57--react-project-setup-react-1931--typescript-712--vite-845-)
   - 1.1 Node.js & Toolchain Readiness Inspection
   - 1.2 Clean NPM Dependency Installation & Vulnerability Audit (`0 Vulnerabilities`)
   - 1.3 Strict TypeScript 7 Compiler Verification (`tsc -b --noEmit`)
   - 1.4 Automated `Vitest` + JSDOM + Testing Library Suite (`5/5 PASSED` + Coverage)
   - 1.5 Vite 8 Production Bundle (`dist/` Chunks) & Static Preview Server (`:4173`)
   - 1.6 Full 4-Stage Automated Day 57 Certification Harness (`verify_day57_react.ps1` / `.sh`)
   - 1.7 Interactive Live Vite HMR Dev Server (`:5173`) & Manual HTTP/ESM Probes
   - 1.8 Day 57 Troubleshooting, Clean Rebuild & Port Recovery Commands
2. [Day 58 — UI Foundation (`TailwindCSS v4.3.5 + Shadcn UI + Radix`, Nav & Dual Themes) ✅](#2-day-58--ui-foundation-tailwindcss-v435--shadcn-ui--radix-nav--dual-themes-)
   - 2.1 TailwindCSS v4 + Shadcn Dependencies & `components.json` Validation
   - 2.2 Strict TypeScript + Combined Vitest Specs (`10/10 PASSED`: `App.test.tsx` + `ui.test.tsx`)
   - 2.3 Tailwind v4 Production CSS Audit, `ui-vendor` Split & Static Preview Server (`:4173`)
   - 2.4 Full 5-Stage Automated Day 58 Certification Harness (`verify_day58_ui.ps1` / `.sh`)
   - 2.5 Cumulative Day 57 + Day 58 Regression Gate (`PowerShell & Bash`)
   - 2.6 Live Dual-Theme (`dark <-> light`) & Responsive Dev Server (`:5173`) Probes
   - 2.7 Targeted TailwindCSS Token & `cn()` Interactive Node REPL Checks
   - 2.8 Clean Rebuild, Vite Cache Flush & Cascade Layer Troubleshooting
3. [Day 59 — WebSocket Basics (`Pure-Go RFC 6455 Hub + React Live Ops Feed`) ✅](#3-day-59--websocket-basics-pure-go-rfc-6455-hub--react-live-ops-feed-)
   - 3.1 Go RFC 6455 Codec, Fan-Out Hub & `/v1/payments -> /ws` Integration Tests
   - 3.2 Frontend Strict TypeScript, `15/15` Vitest (`websocket.test.tsx`) & Production Build
   - 3.3 Full 5-Stage End-to-End Live Proxied Certification (`verify_day59_websocket.ps1` / `.sh`)
   - 3.4 Cumulative Day 57 + Day 58 + Day 59 Regression Gate (`PowerShell & Bash`)
   - 3.5 Running Go Gateway (`:8080`) + React Console (`:5173`) & Triggering Live Browser Push
   - 3.6 WebSocket Hub Stats (`/v1/ws/status`), Node RFC 6455 Probe & Troubleshooting Commands
   - 3.7 Direct Node.js & Vite-Proxied Interactive RFC 6455 Wire Probes
   - 3.8 Socket Timeout Recovery, Firewall/Proxy Alignment & Zero-Leak Cleanup
4. [Day 60 — Ops Dashboard (`Apache ECharts Live Throughput & Latency`) ✅](#4-day-60--ops-dashboard-apache-echarts-live-throughput--latency-)
   - 4.1 Go `OpsMetricsTracker`, `/v1/ops/metrics` & Burst Integration Tests
   - 4.2 Frontend Tree-Shaken `echarts/core` Build, Quantile Math & `19/19` Vitest Specs
   - 4.3 Full 5-Stage Day 60 Live Burst -> ECharts Certification (`verify_day60_echarts.ps1` / `.sh`)
   - 4.4 Cumulative Week 9 Regression Gate (`Days 57 + 58 + 59 + 60`)
   - 4.5 Interactive Live ECharts Dashboard & Multi-Burst Streaming (`:8080` + `:5173`)
   - 4.6 Executing & Viewing Day 60 Ops Telemetry EDA Notebook (`6` PNG Charts)
5. [Day 61 — Analyst Triage UI (Flagged `REVIEW` Queue + SHAP Display) `[Pending]`](#5-day-61--analyst-triage-ui-flagged-review-queue--shap-display-pending)
6. [Day 62 — Week 9 Buffer, Review & Spaced Recall `[Pending]`](#6-day-62--week-9-buffer-review--spaced-recall-pending)
7. [Day 63 — Merchant Checkout Simulator UX `[Pending]`](#7-day-63--merchant-checkout-simulator-ux-pending)
8. [Day 64 — Full Wiring (`TanStack Query`, Zero Mock Data) `[Pending]`](#8-day-64--full-wiring-tanstack-query-zero-mock-data-pending)
9. [Day 65 — Airflow Setup & Initial Scheduled DAG `[Pending]`](#9-day-65--airflow-setup--initial-scheduled-dag-pending)
10. [Day 66 — Nightly Retraining DAG (`Verified Labels -> Candidate Model`) `[Pending]`](#10-day-66--nightly-retraining-dag-verified-labels---candidate-model-pending)
11. [Day 67 — MLflow Model Registry & Run Comparison `[Pending]`](#11-day-67--mlflow-model-registry--run-comparison-pending)
12. [Day 68 — Evidently AI Drift Monitoring (`Data + Model Drift`) `[VERIFIED]`](#12-day-68--evidently-ai-drift-monitoring-data--model-drift)
13. [Day 69 — Full MLOps Integration (`Retrain -> Register -> Deploy Loop`) `[VERIFIED]`](#13-day-69--full-mlops-integration-retrain---register---deploy-loop-verified)
14. [Day 70 — Phase 5 Capstone Sign-Off (`Real-time bi-directional push verified E2E`) `[Pending]`](#14-day-70--phase-5-capstone-sign-off-real-time-bi-directional-push-verified-e2e-pending)

---

## 0. Pre-Phase 5 Readiness Check (Certified Phase 1–4 Baseline & Node/Python Toolchain)

Run these quick checks before scaffolding Day 57 (`React 19 + TypeScript + Vite`) to verify both the frontend toolchain (`Node.js`/`npm`) and the certified Phases 1–4 Go + Fraud-ML spine remain 100% green:

#### Windows PowerShell:
```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris"

# 1. Confirm Node.js / npm (React 19 + Vite), Go 1.22+, and Python 3.10+ versions:
node --version
npm --version
go version
.\services\fraud-ml\.venv\Scripts\python.exe --version

# 2. Verify certified Phase 4 Capstone gate (`Go + live k6 + phase4audit + 71 Pytest + 13 NBs`):
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\capstone\run_day56_phase4_capstone.ps1
```

#### Linux / macOS / WSL2 Bash:
```bash
node --version && npm --version && go version
bash ./scripts/capstone/run_day56_phase4_capstone.sh
```

---

## 1. Day 57 — React Project Setup (`React 19.3.1 + TypeScript 7.1.2 + Vite 8.4.5`) ✅

### 1.1 Node.js & Toolchain Readiness Inspection

#### Windows PowerShell:
```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\frontend"

# Verify Node.js >= 22 (observed v24.14.0) & npm >= 10 (observed 11.9.0):
node --version
npm --version

# Inspect top-level installed dependency versions (`react`, `vite`, `typescript`, `vitest`):
npm ls --depth=0
```

#### Linux / macOS / WSL2 Bash:
```bash
cd frontend
node --version && npm --version && npm ls --depth=0
```

---

### 1.2 Clean NPM Dependency Installation & Vulnerability Audit (`0 Vulnerabilities`)

```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\frontend"

# Clean install reading package.json & package-lock.json (`99 packages`, `0 vulnerabilities`):
npm install

# Reproducible CI lockfile install (deletes & rebuilds node_modules deterministically from package-lock.json):
npm ci

# Inspect package security vulnerabilities:
npm audit
```

---

### 1.3 Strict TypeScript 7 Compiler Verification (`tsc -b --noEmit`)

```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\frontend"

# Check composite project references (`tsconfig.app.json` + `tsconfig.node.json`) with zero JS output:
npm run typecheck

# Equivalent verbose compiler trace showing checked configs & timing:
npx tsc -b --noEmit --verbose
```

*Note:* TypeScript `7.1.2` removed legacy `"baseUrl"`. Always resolve `@/*` directly via `"paths": { "@/*": ["./src/*"] }` in [`tsconfig.app.json`](../../../frontend/tsconfig.app.json).

---

### 1.4 Automated `Vitest` + JSDOM + Testing Library Suite (`5/5 PASSED` + Coverage)

```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\frontend"

# Run full JSDOM UI & Virtual DOM reconciliation test suite (`5/5` passed in 154ms):
npm run test

# Run verbose reporter displaying individual spec timings:
npx vitest run --reporter=verbose

# Filter a single test by substring (`Virtual DOM reconciliation`):
npx vitest run -t "Virtual DOM reconciliation"

# Launch interactive watch mode while developing new components:
npm run test:watch
```

---

### 1.5 Vite 8 Production Bundle (`dist/` Chunks) & Static Preview Server (`:4173`)

```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\frontend"

# Enforce TypeScript check first, then emit minified & hashed `dist/` chunks (`156ms`):
npm run build

# Inspect generated production files & sizes (`dist/index.html` + `dist/assets/*.js`):
Get-ChildItem -Recurse dist | Select-Object Name, Length

# Serve the compiled production `dist/` static site locally at http://127.0.0.1:4173:
npm run preview
```

---

### 1.6 Full 4-Stage Automated Day 57 Certification Harness (`verify_day57_react.ps1` / `.sh`)

This single command executes **all 4 verification stages** (`tsc -b --noEmit` -> `vitest run` -> `vite build` -> live Vite server boot on `:15173` verifying `HTTP 200` on `/`, `/@vite/client`, `/src/main.tsx`, and `/src/App.tsx`, stopping the background Vite process cleanly inside `finally`):

#### Windows PowerShell:
```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris"
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\frontend\verify_day57_react.ps1
```

#### Linux / macOS / WSL2 Bash:
```bash
bash ./scripts/frontend/verify_day57_react.sh
```

*Expected terminal seal:* **`DAY_57_REACT_VITE_SHELL_VERIFIED`**

---

### 1.7 Interactive Live Vite HMR Dev Server (`:5173`) & Manual HTTP/ESM Probes

Run the live development server in **Terminal 1** and probe compiled ESM output manually in **Terminal 2**:

```powershell
# Terminal 1 — Boot live HMR Vite dev server (`ready in ~313ms`):
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\frontend"
npm run dev
```

```powershell
# Terminal 2 — Probe live HTTP status & compiled React 19 ESM modules over TCP:
Invoke-WebRequest -Uri "http://127.0.0.1:5173/" -UseBasicParsing | Select-Object StatusCode
Invoke-WebRequest -Uri "http://127.0.0.1:5173/@vite/client" -UseBasicParsing | Select-Object StatusCode
(Invoke-WebRequest -Uri "http://127.0.0.1:5173/src/main.tsx" -UseBasicParsing).Content
(Invoke-WebRequest -Uri "http://127.0.0.1:5173/src/config/environment.ts" -UseBasicParsing).Content
```

---

### 1.8 Day 57 Troubleshooting, Clean Rebuild & Port Recovery Commands

```powershell
# 1. Check whether port 5173 or 15173 is held by an orphaned Node/Vite process:
Get-NetTCPConnection -LocalPort 5173,15173 -ErrorAction SilentlyContinue | Format-Table LocalPort, State, OwningProcess

# 2. Wipe TypeScript incremental buildinfo & Vite pre-bundle dependency cache cleanly:
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\frontend"
Remove-Item -Recurse -Force -ErrorAction SilentlyContinue .\node_modules\.vite, .\node_modules\.tmp, .\dist
npm run typecheck
npm run test
npm run build
```

---

## 2. Day 58 — UI Foundation (`TailwindCSS v4.3.5 + Shadcn UI + Radix`, Nav & Dual Themes) ✅

### 2.1 TailwindCSS v4 + Shadcn Dependencies & `components.json` Validation

#### Windows PowerShell:
```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\frontend"

# Confirm Tailwind v4, CVA, tailwind-merge, lucide-react & Radix primitives (`0 vulnerabilities`):
npm ls --depth=0
npm audit
Get-Content components.json
```

#### Linux / macOS / WSL2 Bash:
```bash
cd frontend
npm ls --depth=0 && npm audit && cat components.json
```

---

### 2.2 Strict TypeScript + Combined Vitest Specs (`10/10 PASSED`: `App.test.tsx` + `ui.test.tsx`)

#### Windows PowerShell:
```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\frontend"

# 1. Check all TypeScript definitions cleanly (`0` errors across Shadcn primitives & App):
npm run typecheck

# 2. Run full JSDOM UI suite (`App.test.tsx` 5/5 + `ui.test.tsx` 5/5 = 10/10 PASSED):
npx vitest run --reporter=verbose

# 3. Run targeted Day 58 UI specs or filter a single theme/drawer test by keyword:
npx vitest run tests/ui.test.tsx
npx vitest run -t "toggles global theme polarity"
npx vitest run -t "mobile navigation drawer"
```

#### Linux / macOS / WSL2 Bash:
```bash
cd frontend
npm run typecheck && npx vitest run --reporter=verbose
```

---

### 2.3 Tailwind v4 Production CSS Audit, `ui-vendor` Split & Static Preview Server (`:4173`)

#### Windows PowerShell:
```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\frontend"

# Compile TypeScript + Vite 8 + Tailwind v4 Rust Oxide bundle (`754ms` -> `7.72 kB` gzip CSS):
npm run build

# Verify utility classes (`grid-cols-1`, `backdrop-blur`) emitted & `ui-vendor` chunk created:
Get-ChildItem dist\assets | Select-Object Name, Length
Select-String -Path dist\assets\*.css -Pattern "grid-cols-1|backdrop-blur|data-theme"

# Launch compiled production static bundle preview at http://127.0.0.1:4173:
npm run preview
```

#### Linux / macOS / WSL2 Bash:
```bash
cd frontend
npm run build && ls -lh dist/assets/ && grep -E "grid-cols-1|backdrop-blur|data-theme" dist/assets/*.css
```

---

### 2.4 Full 5-Stage Automated Day 58 Certification Harness (`verify_day58_ui.ps1` / `.sh`)

#### Windows PowerShell:
```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris"
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\frontend\verify_day58_ui.ps1
```

#### Linux / macOS / WSL2 Bash:
```bash
bash ./scripts/frontend/verify_day58_ui.sh
```

*Expected verification stamp:* **`DAY_58_TAILWIND_SHADCN_SHELL_VERIFIED`**

---

### 2.5 Cumulative Day 57 + Day 58 Regression Gate (`PowerShell & Bash`)

```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris"
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\frontend\verify_day57_react.ps1
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\frontend\verify_day58_ui.ps1
```

```bash
bash ./scripts/frontend/verify_day57_react.sh && bash ./scripts/frontend/verify_day58_ui.sh
```

---

### 2.6 Live Dual-Theme (`dark <-> light`) & Responsive Dev Server (`:5173`) Probes

Run the live Vite HMR server in **Terminal 1** (`Ctrl+Shift+M` in Chrome DevTools tests `375px` mobile drawer vs `1024px+` collapsible rail, and clicking `Theme: dark` switches Obsidian $\leftrightarrow$ Daylight cleanly):

```powershell
# Terminal 1 — Launch responsive Tailwind + Shadcn UI dev server (`http://127.0.0.1:5173`):
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\frontend"
npm run dev
```

```powershell
# Terminal 2 — Probe live ESM compilation of theme CSS, Shadcn Button, Card & SidebarNav:
(Invoke-WebRequest -Uri "http://127.0.0.1:5173/src/styles/tokens.css" -UseBasicParsing).Content | Select-String -Pattern "data-theme"
(Invoke-WebRequest -Uri "http://127.0.0.1:5173/src/components/ui/button.tsx" -UseBasicParsing).StatusCode
(Invoke-WebRequest -Uri "http://127.0.0.1:5173/src/components/ui/tabs.tsx" -UseBasicParsing).StatusCode
(Invoke-WebRequest -Uri "http://127.0.0.1:5173/src/components/SidebarNav.tsx" -UseBasicParsing).StatusCode
```

---

### 2.7 Targeted TailwindCSS Token & `cn()` Interactive Node REPL Checks

```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\frontend"

# Verify tailwind-merge + clsx conflict resolution cleanly in Node v24 without Vite:
node --input-type=module -e "import { clsx } from 'clsx'; import { twMerge } from 'tailwind-merge'; console.log(twMerge(clsx('px-4 py-2 text-sm', false && 'hidden', 'px-2 text-primary')));"
```

---

### 2.8 Clean Rebuild, Vite Cache Flush & Cascade Layer Troubleshooting

```powershell
# 1. Inspect open listeners on Vite dev/test ports:
Get-NetTCPConnection -LocalPort 5173,4173,15173 -ErrorAction SilentlyContinue | Format-Table LocalPort, State, OwningProcess

# 2. If Vite caches pre-Day-58 deps cleanly flush optimizer cache & re-verify:
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\frontend"
Remove-Item -Recurse -Force -ErrorAction SilentlyContinue .\node_modules\.vite, .\node_modules\.tmp, .\dist
npm run typecheck
npm run test
npm run build
```

---

## 3. Day 59 — WebSocket Basics (`Pure-Go RFC 6455 Hub + React Live Ops Feed`) ✅

### 3.1 Go RFC 6455 Codec, Fan-Out Hub & `/v1/payments -> /ws` Integration Tests

#### Windows PowerShell:
```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\gateway"

# 1. Verify RFC 6455 key derivation, masking codec & multi-client Hub broadcast (`5/5 PASSED`):
go test -v ./internal/ws

# 2. Verify full Gateway Mux (/ws + POST /v1/payments live push + POST /v1/ws/probe + /v1/ws/status):
go test -v -run TestDay59_GatewayWebSocketBroadcastsLivePaymentsAndProbes .
```

#### Linux / macOS / WSL2 Bash:
```bash
cd services/gateway && go test -v ./internal/ws && go test -v -run TestDay59_GatewayWebSocketBroadcastsLivePaymentsAndProbes .
```

---

### 3.2 Frontend Strict TypeScript, `15/15` Vitest (`websocket.test.tsx`) & Production Build

```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\frontend"

npm run typecheck
npm run test
npm run build
```

---

### 3.3 Full 5-Stage End-to-End Live Proxied Certification (`verify_day59_websocket.ps1` / `.sh`)

Boots real Go Gateway (`:18080`) + Vite dev proxy (`:15173`), opens a genuine RFC 6455 WebSocket through `/ws`, exchanges `ws.hello` + `client.ping -> server.pong`, triggers `POST /v1/ws/probe?scenario=review`, and asserts live pushed arrival without refresh:

#### Windows PowerShell:
```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris"
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\frontend\verify_day59_websocket.ps1
```

#### Linux / macOS / WSL2 Bash:
```bash
bash ./scripts/frontend/verify_day59_websocket.sh
```

*Expected verification stamp:* **`DAY_59_WEBSOCKET_LIVE_VERIFIED`**

---

### 3.4 Cumulative Day 57 + Day 58 + Day 59 Regression Gate (`PowerShell & Bash`)

```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris"
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\frontend\verify_day57_react.ps1
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\frontend\verify_day58_ui.ps1
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\frontend\verify_day59_websocket.ps1
```

```bash
bash ./scripts/frontend/verify_day57_react.sh && bash ./scripts/frontend/verify_day58_ui.sh && bash ./scripts/frontend/verify_day59_websocket.sh
```

---

### 3.5 Running Go Gateway (`:8080`) + React Console (`:5173`) & Triggering Live Browser Push

Run **Go Gateway** in Terminal 1, **Vite Dev Server** in Terminal 2, open **`http://127.0.0.1:5173/`** in Chrome (`Live WS Stream` tab), and watch rows appear instantly with zero refresh when Terminal 3 triggers backend events:

```powershell
# Terminal 1 — Start Go API Gateway + RFC 6455 WebSocket Hub on :8080:
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\gateway"
go run .
```

```powershell
# Terminal 2 — Start React 19 Vite HMR Console (`proxies /ws -> ws://127.0.0.1:8080/ws`):
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\frontend"
npm run dev
```

```powershell
# Terminal 3 — Trigger real server-to-browser WebSocket pushes cleanly (zero browser refresh!):
Invoke-RestMethod -Method Post -Uri "http://127.0.0.1:8080/v1/ws/probe?scenario=cleared"
Invoke-RestMethod -Method Post -Uri "http://127.0.0.1:8080/v1/ws/probe?scenario=review"
Invoke-RestMethod -Method Post -Uri "http://127.0.0.1:8080/v1/ws/probe?scenario=declined"
```

---

### 3.6 WebSocket Hub Stats (`/v1/ws/status`), Node RFC 6455 Probe & Troubleshooting Commands

```powershell
# Check active WebSocket subscriber count, monotonic sequence & protocol status:
Invoke-RestMethod -Method Get -Uri "http://127.0.0.1:8080/v1/ws/status"

# Check ports 8080 (Go Gateway WS Hub) & 5173 (Vite dev proxy) if socket dial fails:
Get-NetTCPConnection -LocalPort 8080,5173,18080,15173 -ErrorAction SilentlyContinue | Format-Table LocalPort, State, OwningProcess
```

---

### 3.7 Direct Node.js & Vite-Proxied Interactive RFC 6455 Wire Probes

```powershell
# Connect directly to Vite proxy (/ws) using Node 24's built-in WebSocket API (`no external tool required`):
node -e "const ws=new WebSocket('ws://127.0.0.1:5173/ws'); ws.onopen=()=>ws.send(JSON.stringify({action:'client.ping',client_sent_at:Date.now()})); ws.onmessage=(e)=>{console.log(e.data); if(e.data.includes('server.pong')) ws.close(1000);};"
```

---

### 3.8 Socket Timeout Recovery, Firewall/Proxy Alignment & Zero-Leak Cleanup

```powershell
# Rebuild Go Gateway cleanly if editing internal/ws/ or main.go before starting :8080:
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\gateway"
go test -v ./...
go build -o gateway.exe .

# Inspect Windows Firewall / TCP CLOSE_WAIT state on WebSocket ports:
Get-NetTCPConnection -LocalPort 8080,5173 -ErrorAction SilentlyContinue | Select-Object LocalAddress, LocalPort, State, OwningProcess
```

---

## 4. Day 60 — Ops Dashboard (`Apache ECharts Live Throughput & Latency`) ✅

### 4.1 Go `OpsMetricsTracker`, `/v1/ops/metrics` & Burst Integration Tests

```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\gateway"

# 1. Verify P50/P95/P99 nearest-rank quantile math & RFC 6455 Hub (`6/6 PASSED`):
go test -v ./internal/ws

# 2. Verify live burst WebSocket push + GET /v1/ops/metrics JSON snapshot:
go test -v -run "TestDay59|TestDay60" .
```

```bash
cd services/gateway && go test -v ./internal/ws && go test -v -run "TestDay59|TestDay60" .
```

---

### 4.2 Frontend Tree-Shaken `echarts/core` Build, Quantile Math & `19/19` Vitest Specs

```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\frontend"

npm run typecheck
npm run test
npm run build

# Inspect tree-shaken ECharts & ZRender bundle chunks inside dist/assets:
Get-ChildItem dist\assets -Filter "*.js" | Select-Object Name, Length | Format-Table -AutoSize
```

---

### 4.3 Full 5-Stage Day 60 Live Burst -> ECharts Certification (`verify_day60_echarts.ps1` / `.sh`)

Boots Go Gateway (`:18080`) + Vite proxy (`:15173`), opens native RFC 6455 WebSocket, dispatches `{"action":"client.emit_burst","count":12}`, verifies `12` pushed events + `GET /api/gateway/v1/ops/metrics` (`P50 / P95 / P99` & `SLA <= 12.0ms`):

```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris"
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\frontend\verify_day60_echarts.ps1
```

```bash
bash ./scripts/frontend/verify_day60_echarts.sh
```

*Expected verification stamp:* **`DAY_60_ECHARTS_DASHBOARD_VERIFIED`**

---

### 4.4 Cumulative Week 9 Regression Gate (`Days 57 + 58 + 59 + 60`)

```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris"
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\frontend\verify_day57_react.ps1
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\frontend\verify_day58_ui.ps1
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\frontend\verify_day59_websocket.ps1
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\frontend\verify_day60_echarts.ps1
```

---

### 4.5 Interactive Live ECharts Dashboard & Multi-Burst Streaming (`:8080` + `:5173`)

```powershell
# Terminal 1 — Go API Gateway + WebSocket Hub + /v1/ops/metrics:
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\gateway"
go run .

# Terminal 2 — React 19 Vite Operations Console (`http://127.0.0.1:5173/` -> Live WS Stream tab):
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\frontend"
npm run dev

# Terminal 3 — Trigger 12-event telemetry burst into Apache ECharts & query Go snapshot:
Invoke-RestMethod -Method Post -Uri "http://127.0.0.1:8080/v1/ws/probe?scenario=burst&count=12"
Invoke-RestMethod -Method Get  -Uri "http://127.0.0.1:8080/v1/ops/metrics" | ConvertTo-Json -Depth 4
```

---

### 4.6 Executing & Viewing Day 60 Ops Telemetry EDA Notebook (`6` PNG Charts)

```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris"

# Re-execute all 16 cells cleanly in place generating all 6 dark-themed PNG figures:
python -m jupyter nbconvert --to notebook --execute --inplace services\fraud-ml\notebooks\day60_ops_telemetry_visualization.ipynb

# Verify notebook metadata & PNG figure outputs programmatically:
python -c "import json; nb=json.load(open(r'services\fraud-ml\notebooks\day60_ops_telemetry_visualization.ipynb',encoding='utf-8')); pngs=sum(1 for c in nb['cells'] for o in c.get('outputs',[]) if 'image/png' in o.get('data',{})); print('Cells:', len(nb['cells']), 'PNGs:', pngs)"
```

---

### 4.7 Full Go Monorepo Sequential Regression & Throughput SLA Check (`-p 1`)

Running all `40+` `services/gateway` packages sequentially with `-p 1` avoids parallel package CPU starvation on throughput SLA tests (`>5,000 msgs/sec` in `TestDay27` & `cmd/phase2audit`):

```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\gateway"

# Full monorepo zero-cache sequential suite (certifies O(1) OpsMetricsTracker + all 4 Phases):
go test -p 1 -count=1 ./...

# Quick isolated concurrency + latency throughput check (`internal/ws` + Day 27 + Day 59/60):
go test -v -race -run "TestDay55|TestDay59|TestDay60" .
```

```bash
cd services/gateway && go test -p 1 -count=1 ./...
```

---

### 4.8 Direct Browser/Node Burst Probe, Dual-Theme Toggle Check & ECharts Troubleshooting Commands

```powershell
# 1. Inspect live tree-shaken ECharts bundle footprint vs unshaken limit (must stay < 600 kB raw / 200 kB gzip):
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\frontend"
Get-ChildItem dist\assets\echarts-vendor-*.js | ForEach-Object { "{0}: {1:N2} kB" -f $_.Name, ($_.Length / 1KB) }

# 2. Dispatch Node.js live 12x WebSocket burst via Vite proxy & inspect Go /v1/ops/metrics immediately:
node -e "const ws=new WebSocket('ws://127.0.0.1:5173/ws'); let rx=0; ws.onopen=()=>ws.send(JSON.stringify({action:'client.emit_burst',count:12})); ws.onmessage=async(e)=>{const m=JSON.parse(e.data); if(m.kind==='tx.event'){rx++; if(rx===12){const r=await fetch('http://127.0.0.1:8080/v1/ops/metrics'); console.log(await r.json()); ws.close(1000);}}};"

# 3. Inspect port conflicts on 8080/5173/18080/15173 before launching E2E harness:
Get-NetTCPConnection -LocalPort 8080,5173,18080,15173 -ErrorAction SilentlyContinue | Format-Table LocalPort, State, OwningProcess
```

---

## 5. Day 61 — Analyst Triage UI (Flagged `REVIEW` Queue + SHAP Display) `[VERIFIED]`

All commands below verify the **Day 61** Explainable Analyst Triage Workbench (`internal/triage`, live WebSocket TreeSHAP factor ingestion, Apache ECharts diverging driver bars, `Shapley Local Accuracy` math, `CONFIRMED_FRAUD` / `FALSE_POSITIVE` persistence, and `20`-PNG EDA notebook).

---

### 5.1 Go `internal/triage` Unit Tests & Gateway Flagged-Case Integration (`TestDay61`)

```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\gateway"

# 1. Verify QueueStore bounded ring, CLEARED exclusion, |phi_j| sort & /v1/explain hydration:
go test -v -count=1 ./internal/ws ./internal/triage

# 2. Verify live POST /v1/payments REVIEW -> WS TreeSHAP frame -> /v1/triage/queue -> CONFIRMED_FRAUD broadcast:
go test -v -count=1 -run "TestDay59|TestDay60|TestDay61" .
```

```bash
cd services/gateway && go test -v -count=1 ./internal/ws ./internal/triage && go test -v -count=1 -run "TestDay59|TestDay60|TestDay61" .
```

---

### 5.2 Frontend Strict TypeScript, TreeSHAP Triage Math, ECharts Diverging Bars & `23/23` Vitest

```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\frontend"

npm run typecheck
npm run test
npm run build
```

---

### 5.3 Full 5-Stage Day 61 Live Triage & SHAP Certification (`verify_day61_triage_shap.ps1` / `.sh`)

Boots live Go API Gateway (`:18080`) + Vite reverse proxy (`:15173`), seeds TreeSHAP `REVIEW` + `DECLINED` diagnostic probes via `POST /api/gateway/v1/triage/probe`, queries `/queue` + `/cases/{id}` (`V14` / `amount_to_day44_median_ratio` / `V17`), submits `CONFIRMED_FRAUD` verdict cleanly, and asserts `status === CONFIRMED_FRAUD`:

```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris"
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\frontend\verify_day61_triage_shap.ps1
```

```bash
bash ./scripts/frontend/verify_day61_triage_shap.sh
```

*Expected verification stamp:* **`DAY_61_ANALYST_SHAP_TRIAGE_VERIFIED`**

---

### 5.4 Cumulative Week 9 Regression Gate (`Days 57 + 58 + 59 + 60 + 61`)

```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris"
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\frontend\verify_day57_react.ps1
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\frontend\verify_day58_ui.ps1
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\frontend\verify_day59_websocket.ps1
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\frontend\verify_day60_echarts.ps1
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\frontend\verify_day61_triage_shap.ps1
```

---

### 5.5 Interactive Browser Analyst SHAP Triage Workbench (`:8080` + `:5173`)

```powershell
# Terminal 1 — Go API Gateway + WebSocket Hub + /v1/triage/* Queue API:
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\gateway"
go run .

# Terminal 2 — React 19 Vite Operations Console (`http://127.0.0.1:5173/` -> Analyst Triage tab):
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\frontend"
npm run dev

# Terminal 3 — Seed REVIEW + DECLINED SHAP probe cases & submit a live verdict from CLI:
$seeded = Invoke-RestMethod -Method Post -Uri "http://127.0.0.1:8080/v1/triage/probe"
$txId = $seeded.cases[0].transaction_id
Invoke-RestMethod -Method Get -Uri "http://127.0.0.1:8080/v1/triage/cases/$txId" | ConvertTo-Json -Depth 5
Invoke-RestMethod -Method Post -Uri "http://127.0.0.1:8080/v1/triage/cases/$txId/verdict" `
  -ContentType "application/json" `
  -Body '{"verdict":"CONFIRMED_FRAUD","analyst_id":"analyst-cli-01","notes":"Verified V14 anomaly"}'
```

---

### 5.6 Executing & Validating Day 61 TreeSHAP + Feast Spaced Recall Notebook (`25` PNG Charts)

```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris"

# Re-execute all 52 cells on the novaris-fraud-ml kernel (Py 3.12 + onnxruntime + xgboost + shap):
.\services\fraud-ml\.venv\Scripts\python.exe -m jupyter nbconvert --to notebook --execute --inplace `
  --ExecutePreprocessor.kernel_name=novaris-fraud-ml `
  services\fraud-ml\notebooks\day61_analyst_triage_shap_ui.ipynb

# Verify notebook metadata & embedded PNG figure counts cleanly:
.\services\fraud-ml\.venv\Scripts\python.exe -c "import json; nb=json.load(open(r'services\fraud-ml\notebooks\day61_analyst_triage_shap_ui.ipynb',encoding='utf-8')); pngs=sum(1 for c in nb['cells'] for o in c.get('outputs',[]) if 'image/png' in o.get('data',{})); print('Cells:', len(nb['cells']), 'PNGs:', pngs)"
```

---

### 5.7 Full Go Monorepo Sequential Regression Suite (`-p 1`)

```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\gateway"
go test -p 1 -count=1 ./...
```

---

### 5.8 Troubleshooting Quick Fixes (Day 61 Triage Queue & SHAP Units)

```powershell
# 1. Inspect queue status totals and confirm REVIEW [30, 70) vs DECLINED >= 70 filtering:
Invoke-RestMethod -Method Get -Uri "http://127.0.0.1:8080/v1/triage/queue?status=PENDING" | Select-Object pending_count, review_band_count, declined_band_count

# 2. Verify PostgreSQL fraud_reviews table CHECK constraint matches UI buttons (CONFIRMED_FRAUD | FALSE_POSITIVE):
Select-String -Path "migrations\002_fraud_and_features.sql" -Pattern "CONFIRMED_FRAUD|FALSE_POSITIVE"

# 3. Run Day 61 Vitest specs in isolation with verbose reporter:
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\frontend"
npx vitest run tests/triage.test.tsx --reporter=verbose
```

---

### 5.9 Go Concurrency Safety & Race-Free Test Verification (`Linux/WSL2 amd64 CGO` & Windows Native)

```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\gateway"

# Native Windows verification across RecordFlagged / List / Get / SubmitVerdict / WS broadcasts:
go test -v -count=1 ./internal/triage ./internal/ws
go test -v -count=1 -run "TestDay61" .
```

```bash
# On 64-bit CGO toolchains (Linux / WSL2 / GitHub Actions with x86_64 gcc):
cd services/gateway && go test -v -race -count=1 ./internal/triage ./internal/ws && go test -v -race -count=1 -run "TestDay61" .
```

---

### 5.10 Direct Python Fraud-ML `/v1/explain` Cross-Check & Bundle Footprint Parity

```powershell
# 1. Confirm Adding Day 61 ShapDriversChart added 0.00 kB extra to echarts-vendor chunk:
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\frontend"
Get-ChildItem dist\assets\echarts-vendor-*.js | ForEach-Object { "{0}: {1:N2} kB" -f $_.Name, ($_.Length / 1KB) }

# 2. Direct live Fraud-ML TreeSHAP /v1/explain verification (when Fraud-ML runs on :8090):
Invoke-RestMethod -Method Post -Uri "http://127.0.0.1:8090/v1/explain" -ContentType "application/json" -Body '{"payload":{"transaction_id":"cli-shap-check","account_id":"c0000000-0000-0000-0000-000000000001","amount_cents":249000,"velocity_5m":4,"velocity_1h":11,"device_trust":"new_device"},"top_k":6}' | ConvertTo-Json -Depth 5
```

---

### 5.11 Inspect Persisted Day 61 Ground-Truth Labels in PostgreSQL `fraud_reviews`

```powershell
# Query human-verified triage labels written for Day 66 Nightly Airflow Retraining (requires Docker Postgres running):
docker exec -it novaris-postgres psql -U novaris_admin -d novaris -c "SELECT transaction_id, verdict, left(notes, 48) AS rationale, reviewed_at FROM fraud_reviews ORDER BY reviewed_at DESC LIMIT 10;"
```

---

### 5.12 Inspect Comment Density & GFM Integrity Across All Day 61 Deliverables

```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris"

# Inspect inline comment ratio across Go, TypeScript, React & Shell files:
python -c "import pathlib; [print(f'{f}: {sum(1 for l in pathlib.Path(f).read_text().splitlines() if l.strip().startswith((\"//\",\"#\",\"/*\",\"*\",\"{/*\")))}/{len(pathlib.Path(f).read_text().splitlines())} comments') for f in ['services/gateway/internal/triage/queue.go','frontend/src/lib/shapTriage.ts','frontend/src/components/charts/ShapDriversChart.tsx','frontend/src/components/AnalystTriagePane.tsx','frontend/tests/triage.test.tsx']]"
```

---

## 6. Day 62 — Week 9 Buffer, Review & Spaced Recall `[VERIFIED]`

All commands below certify **Day 62 (`Buffer & Review — Week 9 Frontend Core Functional`)** across Go `cmd/week9audit`, `ADR-0019`, React Fiber re-render scoping (`25/25` Vitest), full-stack Gateway <-> Vite zero-refresh WebSocket streaming, and the 20-PNG stability notebook.

---

### 6.1 Go `cmd/week9audit` 6-Stage Week 9 Review CLI & Unit Test

```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\gateway"

# 1. Execute interactive terminal 6-stage certification (`W9-01..W9-06` -> WEEK_9_FRONTEND_CORE_FUNCTIONAL):
go run ./cmd/week9audit

# 2. Export machine-readable JSON certification certificate:
go run ./cmd/week9audit -json

# 3. Verify automated CLI test package:
go test -v -count=1 ./cmd/week9audit
```

```bash
cd services/gateway && go run ./cmd/week9audit && go test -v -count=1 ./cmd/week9audit
```

---

### 6.2 Vitest `week9audit.test.tsx` (`From Memory` + `Explain` + `Do` DOM Proofs) & Full `25/25` Suite

```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\frontend"

npm run typecheck
npx vitest run tests/week9audit.test.tsx --reporter=verbose
npm run test
npm run build
```

---

### 6.3 Full-Stack Day 62 Zero-Refresh Live E2E Gate (`verify_day62_week9_review.ps1` / `.sh`)

Boots Go Gateway (`:18080`) + Vite proxy (`:15173`), validates `cmd/week9audit`, runs `25/25` Vitest + `2,874`-module Vite build, opens native `/ws`, dispatches Day 60 `6x` bursts + Day 61 SHAP probes, verifies `/v1/ops/metrics` + `CONFIRMED_FRAUD` verdict -> `novaris.fraud.triaged` WS broadcast:

```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris"
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\frontend\verify_day62_week9_review.ps1
```

```bash
bash ./scripts/frontend/verify_day62_week9_review.sh
```

*Expected verification stamp:* **`DAY_62_WEEK9_FRONTEND_CORE_FUNCTIONAL`**

---

### 6.4 Cumulative All-Week-9 Regression Sweep (`Days 57 + 58 + 59 + 60 + 61 + 62`)

```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris"
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\frontend\verify_day57_react.ps1
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\frontend\verify_day58_ui.ps1
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\frontend\verify_day59_websocket.ps1
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\frontend\verify_day60_echarts.ps1
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\frontend\verify_day61_triage_shap.ps1
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\frontend\verify_day62_week9_review.ps1
```

---

### 6.5 Executing & Validating Day 62 Week 9 Stability Notebook (`25` PNG Visuals)

```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris"

.\services\fraud-ml\.venv\Scripts\python.exe -m jupyter nbconvert --to notebook --execute --inplace `
  --ExecutePreprocessor.kernel_name=novaris-fraud-ml `
  services\fraud-ml\notebooks\day62_week9_review_stability.ipynb

.\services\fraud-ml\.venv\Scripts\python.exe -c "import json; nb=json.load(open(r'services\fraud-ml\notebooks\day62_week9_review_stability.ipynb',encoding='utf-8')); pngs=sum(1 for c in nb['cells'] for o in c.get('outputs',[]) if 'image/png' in o.get('data',{})); print('Cells:', len(nb['cells']), 'PNGs:', pngs)"
```

---

### 6.6 Full Go Monorepo Sequential Verification (`-p 1`) & `ADR-0019` Inspection

```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\gateway"
go test -p 1 -count=1 ./...

# Inspect permanent ADR-0019 architectural decisions heading into Days 63-70:
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris"
Get-Content docs\adr\0019-week9-frontend-core-architecture-and-review-signoff.md | Select-Object -First 45
```

---

### 6.7 Interactive Live Zero-Refresh Browser Audit (`:8080` + `:5173` Manual Walkthrough)

```powershell
# Terminal 1 — Start Go Gateway (:8080) with live RFC 6455 WebSocket Hub + /v1/ops/metrics + /v1/triage/*:
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\gateway"
go run .

# Terminal 2 — Start React 19 Vite Dev Proxy (:5173 -> :8080) and open http://127.0.0.1:5173/:
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\frontend"
npm run dev

# Terminal 3 — Watch both Live WS Stream (ECharts) & Analyst SHAP Triage update cleanly without page refresh:
Invoke-RestMethod -Method Post -Uri "http://127.0.0.1:8080/v1/ws/probe?scenario=burst&count=12"
$seeded = Invoke-RestMethod -Method Post -Uri "http://127.0.0.1:8080/v1/triage/probe"
$txId = $seeded.cases[0].transaction_id
Invoke-RestMethod -Method Post -Uri "http://127.0.0.1:8080/v1/triage/cases/$txId/verdict" `
  -ContentType "application/json" `
  -Body '{"verdict":"FALSE_POSITIVE","analyst_id":"day62-review-operator","notes":"Confirmed legitimate corporate FX wire"}'
```

---

### 6.8 Go Concurrency & Multi-Tab Fan-Out Race Verification (`Linux/WSL2 amd64` & Windows Native)

```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\gateway"
go test -v -count=1 ./cmd/week9audit ./internal/ws ./internal/triage
go test -v -count=1 -run "TestDay59|TestDay60|TestDay61" .
```

```bash
# On 64-bit Linux / WSL2 / GitHub Actions CGO toolchains (runs ThreadSanitizer `-race` cleanly):
cd services/gateway && go test -v -race -count=1 ./cmd/week9audit ./internal/ws ./internal/triage && go test -v -race -count=1 -run "TestDay59|TestDay60|TestDay61" .
```

---

### 6.9 Direct Node.js Uninterrupted WebSocket + Proxy Loopback Health Probe

```powershell
# Quick standalone Node 20+ probe verifying /ws + /api/gateway/v1/ops/metrics + /v1/triage/* (while :8080 & :5173 run):
node -e "const ws=new WebSocket('ws://127.0.0.1:5173/ws'); ws.onmessage=e=>console.log('WS:',JSON.parse(e.data).kind); ws.onopen=async()=>{ await fetch('http://127.0.0.1:5173/api/gateway/v1/ws/probe?scenario=burst&count=4',{method:'POST'}); setTimeout(()=>ws.close(1000),400); };"
```

---

### 6.10 Tree-Shaken Apache ECharts Bundle Parity & Chunk Size Verification

```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\frontend"
npm run build
Get-ChildItem dist\assets\*.js,dist\assets\*.css | Select-Object Name, @{N='KB';E={[math]::Round($_.Length/1KB,2)}} | Format-Table -AutoSize
```

---

### 6.11 PostgreSQL `fraud_reviews` Ground-Truth & `idx_fraud_reviews_verdict_time` Verification

```powershell
# Inspect persisted Week 9 analyst verdicts ready for Day 66 Nightly Airflow Retraining:
docker exec -it novaris-postgres psql -U novaris_admin -d novaris -c "SELECT transaction_id, verdict, analyst_id, reviewed_at FROM fraud_reviews ORDER BY reviewed_at DESC LIMIT 10;"
```

---

### 6.12 Day 62 Code Comment Density, GFM Integrity & Clean Git Push Verification

```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris"

# 1. Inspect Day 62 code file comment density across Go, TypeScript & E2E verification scripts:
python -c "import pathlib; [print(f'{f}: {sum(1 for l in pathlib.Path(f).read_text(encoding=\"utf-8\").splitlines() if l.strip().startswith((\"//\",\"#\",\"/*\",\"*\")))}/{len(pathlib.Path(f).read_text(encoding=\"utf-8\").splitlines())} comments') for f in ['services/gateway/cmd/week9audit/main.go','services/gateway/cmd/week9audit/main_test.go','frontend/tests/week9audit.test.tsx','scripts/frontend/verify_day62_week9_review.ps1','scripts/frontend/verify_day62_week9_review.sh']]"

# 2. Confirm clean git working tree & Day 62 commit spine:
git status --short
git log -n 8 --oneline
```

---

## 7. Day 63 — Merchant Checkout Simulator UX `[VERIFIED]`

All commands below certify **Day 63 (`Checkout Simulator — Merchant-facing UX -> End-to-end demo flow works visually`)** across Go `internal/checkout`, `POST /v1/checkout/simulate`, React `CheckoutSimulatorPane` (`30/30` Vitest), live WebSocket + Analyst Triage integration, and the executed 35-PNG notebook.

---

### 7.1 Go `internal/checkout` Unit & Gateway Integration Suite (`TestDay63`)

```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\gateway"

# 1. Verify dollar/cent bounds, USD currency enforcement, preset coverage & 5-layer receipt stages:
go test -v -count=1 ./internal/checkout

# 2. Verify live POST /v1/checkout/simulate -> 5-layer JWT+RateLimit+HMAC+Idempotency+Fraud -> Triage/WS:
go test -v -count=1 -run "TestDay63" .

# 3. Run full sequential Go monorepo regression check:
go test -p 1 -count=1 ./...
```

```bash
# On 64-bit Linux / WSL2 / CI CGO toolchains:
cd services/gateway && go test -v -race -count=1 ./internal/checkout && go test -v -race -count=1 -run "TestDay63" .
```

---

### 7.2 React Strict TypeScript, `30/30` Vitest & Vite Production Bundle (`CheckoutSimulatorPane`)

```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\frontend"

npm run typecheck
npx vitest run tests/checkout.test.tsx --reporter=verbose
npm run test
npm run build
```

---

### 7.3 Full-Stack Live Checkout -> Gateway -> WS -> Triage E2E Gate (`verify_day63_checkout.ps1` / `.sh`)

Boots compiled Go Gateway (`:18080`) + real Vite proxy (`:15173`), runs `internal/checkout` + `TestDay63` + `30/30` Vitest + Vite build, opens native `/ws`, fetches `/v1/checkout/presets`, fires `$48.50 CLEARED`, replays identical key (`idempotent_replayed: true`), probes `422` payload tamper check, submits `$6,250 REVIEW` (`event-driven`) & `$28,500 DECLINED` (`HTTP 403`), and confirms live WS pushes + `/v1/triage/queue` capture:

```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris"
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\frontend\verify_day63_checkout.ps1
```

```bash
bash ./scripts/frontend/verify_day63_checkout.sh
```

*Expected verification stamp:* **`DAY_63_CHECKOUT_SIMULATOR_VERIFIED`**

---

### 7.4 Interactive Merchant Storefront Browser Walkthrough (`:8080` + `:5173`)

```powershell
# Terminal 1 — Start Go Gateway (:8080):
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\gateway"
go run .

# Terminal 2 — Start Vite React Operations Console (`http://127.0.0.1:5173/` -> Checkout Simulator tab):
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\frontend"
npm run dev

# Terminal 3 — Optional CLI smoke dispatch hitting POST /v1/checkout/simulate directly:
Invoke-RestMethod -Method Get -Uri "http://127.0.0.1:8080/v1/checkout/presets" | ConvertTo-Json -Depth 4
Invoke-RestMethod -Method Post -Uri "http://127.0.0.1:8080/v1/checkout/simulate" -ContentType "application/json" -Body '{"merchant_id":"merchant_novaris_hardware","item_title":"Workstation CLI","amount_cents":625000,"currency":"USD","device_trust":"new_device","processing_mode":"event-driven"}' | ConvertTo-Json -Depth 5
```

---

### 7.5 Direct CLI Idempotency Replay & Payload Tamper Verification (`200 Replayed` vs `422`)

```powershell
$k = "cli-chk-" + [guid]::NewGuid().ToString("N").Substring(0,8)
$body = @{ merchant_id="merchant_cafe"; item_title="Espresso"; amount_cents=4850; currency="USD"; device_trust="trusted"; idempotency_key=$k } | ConvertTo-Json
# 1st call -> fresh write (idempotent_replayed = False):
(Invoke-RestMethod -Method Post -Uri "http://127.0.0.1:8080/v1/checkout/simulate" -ContentType "application/json" -Body $body).idempotent_replayed
# 2nd identical retry -> cached replay (idempotent_replayed = True):
(Invoke-RestMethod -Method Post -Uri "http://127.0.0.1:8080/v1/checkout/simulate" -ContentType "application/json" -Body $body).idempotent_replayed
# 3rd tampered amount -> HTTP 422 Unprocessable Entity!
$bad = @{ merchant_id="merchant_cafe"; item_title="Espresso"; amount_cents=99999; currency="USD"; device_trust="trusted"; idempotency_key=$k } | ConvertTo-Json
try { Invoke-RestMethod -Method Post -Uri "http://127.0.0.1:8080/v1/checkout/simulate" -ContentType "application/json" -Body $bad } catch { $_.Exception.Response.StatusCode }
```

---

### 7.6 Executing & Validating Day 63 Checkout Visualization Notebook (`35` PNG Visuals)

```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris"

.\services\fraud-ml\.venv\Scripts\python.exe -m jupyter nbconvert --to notebook --execute --inplace `
  --ExecutePreprocessor.kernel_name=novaris-fraud-ml `
  services\fraud-ml\notebooks\day63_checkout_simulator_e2e.ipynb

.\services\fraud-ml\.venv\Scripts\python.exe -c "import json; nb=json.load(open(r'services\fraud-ml\notebooks\day63_checkout_simulator_e2e.ipynb',encoding='utf-8')); pngs=sum(1 for c in nb['cells'] for o in c.get('outputs',[]) if 'image/png' in o.get('data',{})); print('Cells:', len(nb['cells']), 'PNGs:', pngs)"
```

---

### 7.7 Cumulative All-Days (`57–63`) Regression Verification

```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris"
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\frontend\verify_day57_react.ps1
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\frontend\verify_day58_ui.ps1
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\frontend\verify_day59_websocket.ps1
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\frontend\verify_day60_echarts.ps1
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\frontend\verify_day61_triage_shap.ps1
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\frontend\verify_day62_week9_review.ps1
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\frontend\verify_day63_checkout.ps1
```

---

### 7.8 Full 3-Service Live Stack Launch (`Fraud-ML :8090` + `Go Gateway :8080` + `Vite :5173`) & Burst `429` Check

```powershell
# Terminal 1 — Start Python Fraud-ML ONNX + SHAP + Feast Server (:8090):
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"
.\.venv\Scripts\python.exe -m uvicorn app.main:app --host 127.0.0.1 --port 8090

# Terminal 2 — Start Go Gateway pointing directly to Fraud-ML (:8080 -> :8090):
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\gateway"
$env:PORT="8080" ; $env:NOVARIS_FRAUD_ML_URL="http://127.0.0.1:8090" ; go run .

# Terminal 3 — Start Vite React 19 UI (:5173 -> Open http://127.0.0.1:5173/ -> Checkout Simulator):
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\frontend"
npm run dev

# Optional Burst Rate-Limit Check (`Capacity=10, Refill=2/s` -> 11th+ rapid burst yields HTTP 429):
1..13 | ForEach-Object {
  $b = @{ merchant_id="merchant_burst_63"; item_title="Burst #$_"; amount_cents=4850; currency="USD"; device_trust="trusted"; idempotency_key="burst-$_" } | ConvertTo-Json
  try { $r = Invoke-RestMethod -Method Post -Uri "http://127.0.0.1:8080/v1/checkout/simulate" -ContentType "application/json" -Body $b; "Req $_ -> $($r.http_status) $($r.fraud_decision)" }
  catch { "Req $_ -> HTTP $($_.Exception.Response.StatusCode.value__)" }
}
```

---

### 7.9 Day 63 Code Comment Density, Vite Chunk Budget & Git Commit Audit

```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris"

# 1. Inspect enriched Day 63 comment density across Go, TypeScript, React, Vitest, & E2E Scripts:
$d63Files = @(
  'services/gateway/internal/checkout/simulator.go',
  'services/gateway/internal/checkout/simulator_test.go',
  'services/gateway/checkout_day63_test.go',
  'frontend/src/types/checkout.ts',
  'frontend/src/lib/checkoutSimulator.ts',
  'frontend/src/components/CheckoutSimulatorPane.tsx',
  'frontend/tests/checkout.test.tsx',
  'scripts/frontend/verify_day63_checkout.ps1',
  'scripts/frontend/verify_day63_checkout.sh'
)
foreach ($f in $d63Files) {
  $ls = Get-Content $f
  $c = ($ls | Where-Object { $_.Trim() -match '^(//|#|/\*\*|\*|/\*)' }).Count
  "{0,-55} {1,3}/{2,3} comment lines" -f $f, $c, $ls.Count
}

# 2. Confirm Vite echarts-vendor tree-shaken budget remained untouched (`191.57 kB` gzip) & clean git history:
Get-ChildItem .\frontend\dist\assets\echarts-vendor-*.js | Select-Object Name, Length
git status --short
git log -n 10 --oneline
```

---

## 8. Day 64 — Full Wiring (`TanStack Query`, Zero Mock Data) `[VERIFIED]`

All commands below certify **Day 64 (`Full Wiring — Frontend-backend integration -> No mock data remaining`)** across `@tanstack/react-query`, `novarisApi.ts`, `useNovarisQueries.ts`, `TestDay64`, `day64_full_wiring.test.tsx` (`35/35` Vitest), static zero-mock scanning, and the `40`-PNG executed notebook.

---

### 8.1 Static Zero-Mock Scan & TanStack Query Cache Verification

```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris"

# 1. Confirm zero DEFAULT_CHECKOUT_PRESETS or MOCK_/FAKE_/DUMMY_ symbols remain inside frontend/src/:
Get-ChildItem .\frontend\src -Recurse -Include *.ts,*.tsx | Select-String -Pattern "DEFAULT_CHECKOUT_PRESETS|\bMOCK_[A-Z0-9_]+\b|\bFAKE_[A-Z0-9_]+\b"

# 2. Verify Go Gateway 9-endpoint Day 64 full-wiring integration + Week 9 certifier:
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\gateway"
go test -v -count=1 -run "TestDay64" .
go test -p 1 -count=1 ./...
go run ./cmd/week9audit
```

---

### 8.2 Strict TypeScript, `35/35` Vitest (`8` Files), Vite Bundle & Day 64 E2E Scripts

```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\frontend"
npm run typecheck
npx vitest run tests/day64_full_wiring.test.tsx --reporter=verbose
npm run test
npm run build

# Execute live full-wiring cross-process E2E gate (:18080 <-> :15173):
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris"
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\frontend\verify_day64_full_wiring.ps1
```

```bash
# Linux / macOS / WSL2:
bash ./scripts/frontend/verify_day64_full_wiring.sh
```

*Expected verification stamp:* **`DAY_64_FULL_WIRING_VERIFIED`**

---

### 8.3 Executing & Validating Day 64 TanStack Query Notebook (`40` PNG Visuals)

```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris"

.\services\fraud-ml\.venv\Scripts\python.exe -m jupyter nbconvert --to notebook --execute --inplace `
  --ExecutePreprocessor.kernel_name=novaris-fraud-ml `
  services\fraud-ml\notebooks\day64_tanstack_query_full_wiring.ipynb

.\services\fraud-ml\.venv\Scripts\python.exe -c "import json; nb=json.load(open(r'services\fraud-ml\notebooks\day64_tanstack_query_full_wiring.ipynb',encoding='utf-8')); pngs=sum(1 for c in nb['cells'] for o in c.get('outputs',[]) if 'image/png' in o.get('data',{})); print('Cells:', len(nb['cells']), 'PNGs:', pngs)"
```

---

### 8.4 Full 3-Service Live Full-Wiring Stack Launch (`Fraud-ML :8090` + `Gateway :8080` + `Vite :5173`)

```powershell
# Terminal 1 — Start Python Fraud-ML ONNX + Feast + TreeSHAP Engine (:8090):
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"
.\.venv\Scripts\python.exe -m uvicorn app.main:app --host 127.0.0.1 --port 8090

# Terminal 2 — Start Go Gateway (:8080) connected to Fraud-ML (:8090):
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\gateway"
$env:PORT="8080" ; $env:NOVARIS_FRAUD_ML_URL="http://127.0.0.1:8090" ; go run .

# Terminal 3 — Start React 19 + TanStack Query UI (:5173 -> http://127.0.0.1:5173/):
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\frontend"
npm run dev
```

---

### 8.5 Direct Live Probe Sweep Across All 7 Wired Endpoints (`PowerShell`)

```powershell
# Probe all 4 Go Gateway routes + all 3 Fraud-ML routes directly (while Terminals 1 & 2 are running):
$routes = @(
  "http://127.0.0.1:8080/healthz",
  "http://127.0.0.1:8080/v1/resilience/status",
  "http://127.0.0.1:8080/v1/ws/status",
  "http://127.0.0.1:8080/v1/ops/metrics",
  "http://127.0.0.1:8090/ready",
  "http://127.0.0.1:8090/v1/thresholds/spec",
  "http://127.0.0.1:8090/v1/feast/status"
)
foreach ($u in $routes) {
  $res = Invoke-RestMethod -Uri $u -TimeoutSec 2
  Write-Host ("OK -> {0} :: {1}" -f $u, ($res | ConvertTo-Json -Compress)) -ForegroundColor Green
}
```

---

### 8.6 Cumulative Day 57–64 Continuous Green Verification Sweep

```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris"
.\scripts\frontend\verify_day57_react.ps1
.\scripts\frontend\verify_day58_ui.ps1
.\scripts\frontend\verify_day59_websocket.ps1
.\scripts\frontend\verify_day60_echarts.ps1
.\scripts\frontend\verify_day61_triage_shap.ps1
.\scripts\frontend\verify_day62_week9_review.ps1
.\scripts\frontend\verify_day63_checkout.ps1
.\scripts\frontend\verify_day64_full_wiring.ps1
```

---

### 8.7 Day 64 Code Comment Density, Zero-Mock Boundary & Chunk Budget Audit

```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris"

$d64Files = @(
  'frontend/src/lib/queryClient.ts',
  'frontend/src/lib/novarisApi.ts',
  'frontend/src/hooks/useNovarisQueries.ts',
  'frontend/src/lib/checkoutSimulator.ts',
  'frontend/src/App.tsx',
  'frontend/src/components/BlankWorkspaceCanvas.tsx',
  'frontend/src/components/ArchitectureBlueprintPane.tsx',
  'frontend/src/components/LiveOpsFeedPane.tsx',
  'frontend/src/components/AnalystTriagePane.tsx',
  'frontend/src/components/CheckoutSimulatorPane.tsx',
  'frontend/tests/day64_full_wiring.test.tsx',
  'services/gateway/full_wiring_day64_test.go',
  'scripts/frontend/verify_day64_full_wiring.ps1',
  'scripts/frontend/verify_day64_full_wiring.sh'
)
foreach ($f in $d64Files) {
  $ls = Get-Content $f
  $c = ($ls | Where-Object { $_.Trim() -match '^(//|#|/\*\*|\*|/\*)' }).Count
  "{0,-58} {1,3}/{2,3} comment lines" -f $f, $c, $ls.Count
}

Get-ChildItem .\frontend\dist\assets\echarts-vendor-*.js | Select-Object Name, Length
git log -n 10 --oneline
```

---

## 9. Day 65 — Airflow Setup & Initial Scheduled DAG (`Apache Airflow 2.10.4`) `[VERIFIED]`

All commands below install, initialize, inspect, unit-test, and schedule-verify NOVARIS's first Apache Airflow DAG (`novaris_day65_pipeline_heartbeat` on `* * * * *`) cleanly across **WSL2 Ubuntu**, **Docker Compose (`:8088`)**, **Go Gateway (`/v1/mlops/airflow/status`)**, and **React 19 (`MlopsConsolePane.tsx`)**.

---

### 9.1 Inspect Day 65 DAG & Run `6/6` Airflow Pytest Suite (`WSL2 Ubuntu`)

```powershell
# Execute all 6 DAG topology, contract & live DagBag specs inside WSL2 Airflow venv:
wsl -d Ubuntu -e bash -lc "export PATH=\$HOME/.venvs/novaris-airflow/bin:\$PATH; export NOVARIS_REPO_ROOT='/mnt/c/Users/Tokachichu SriCharan/OneDrive/Documents/GitHub/novaris'; pytest -v \"\$NOVARIS_REPO_ROOT/services/mlops/airflow/tests/test_day65_airflow_dags.py\""
```

---

### 9.2 Full End-to-End Automated Verification (`Pytest` + Live `airflow scheduler` Tick + Go + `37/37` Vitest + Vite)

```powershell
# Windows PowerShell + WSL2 Ubuntu:
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris"
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\mlops\verify_day65_airflow.ps1
```

```bash
# Linux / macOS / WSL2 native Bash:
bash ./scripts/mlops/verify_day65_airflow.sh
```

*Expected verification stamp:* **`DAY_65_AIRFLOW_SCHEDULE_VERIFIED`**

---

### 9.3 Interactive Local Airflow CLI & Standalone Webserver UI (`:8088`)

```bash
# Inside WSL2 Ubuntu (or Linux/macOS):
export PATH="$HOME/.venvs/novaris-airflow/bin:$PATH"
export AIRFLOW_HOME="$HOME/.novaris_airflow"
export AIRFLOW__CORE__DAGS_FOLDER="/mnt/c/Users/Tokachichu SriCharan/OneDrive/Documents/GitHub/novaris/services/mlops/airflow/dags"
export AIRFLOW__CORE__LOAD_EXAMPLES="False"
export AIRFLOW__WEBSERVER__WEB_SERVER_PORT="8088"

airflow db migrate
airflow dags list-import-errors
airflow dags list
airflow dags list-runs -d novaris_day65_pipeline_heartbeat -o table
airflow dags test novaris_day65_pipeline_heartbeat
# Launch full standalone Airflow Web UI + Scheduler (http://127.0.0.1:8088):
airflow standalone
```

---

### 9.4 Alternative Containerized Airflow Launch (`Docker Compose`) & Go/React Endpoint Checks

```powershell
# Containerized standalone Airflow (binds http://127.0.0.1:8088 cleanly without touching Go :8080):
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\mlops"
docker compose -f docker-compose.airflow.yml up -d
docker compose -f docker-compose.airflow.yml logs -f novaris-airflow
```

---

### 9.5 Go Gateway `internal/mlops`, `TestDay65`, & Full `49`-Package Monorepo Check

```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\gateway"
go test -v -count=1 ./internal/mlops
go test -v -count=1 -run "TestDay65" .
go test -p 1 -count=1 ./...
go run ./cmd/week9audit
```

---

### 9.6 Frontend Strict Typecheck, `mlops.test.tsx`, Full `37/37` Vitest & Live Gateway <-> UI Check

```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\frontend"
npm run typecheck
npx vitest run tests/mlops.test.tsx --reporter=verbose
npm run test
npm run build

# Live 2-Service Inspection (`Go :8080` + `Vite :5173` -> Open "MLOps & Drift Loop" tab):
# Terminal 1: cd services/gateway && go run .
# Terminal 2: cd frontend && npm run dev
# Quick REST probe confirming genuine schedule receipt JSON over Go Gateway:
Invoke-RestMethod -Uri "http://127.0.0.1:8080/v1/mlops/airflow/status" | ConvertTo-Json -Depth 5
```

---

### 9.7 Cumulative Phase 5 Verification Sweep (`Days 57–65` Continuous Green Chain)

```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris"
.\scripts\frontend\verify_day57_react.ps1
.\scripts\frontend\verify_day58_ui.ps1
.\scripts\frontend\verify_day59_websocket.ps1
.\scripts\frontend\verify_day60_echarts.ps1
.\scripts\frontend\verify_day61_triage_shap.ps1
.\scripts\frontend\verify_day62_week9_review.ps1
.\scripts\frontend\verify_day63_checkout.ps1
.\scripts\frontend\verify_day64_full_wiring.ps1
.\scripts\mlops\verify_day65_airflow.ps1
```

---

### 9.8 Python DAG Topology & Schedule Receipt CLI Inspection Helpers

```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris"

# 1. Pretty-print persisted real cron schedule manifest emitted by Airflow Scheduler:
python -c "import json, pathlib; d=json.loads(pathlib.Path(r'services\mlops\reports\day65_airflow_schedule_report.json').read_text()); print('DAG:', d['dag_id'], '| Status:', d['status'], '| Scheduled Runs:', d['scheduled_runs_count'], '| Latest:', d['latest_run_id'])"

# 2. Prove Kahn topological verification directly from CLI:
python -c "import sys; sys.path.insert(0, r'services\mlops\airflow\dags'); from novaris_dag_utils import verify_dag_is_acyclic; from day65_novaris_heartbeat_dag import DAG_EDGES, DAG_NODES; print('Topological Order:', verify_dag_is_acyclic(DAG_EDGES, DAG_NODES))"
```

---

### 9.9 Day 65 Code Comment Density, Vite Vendor Chunk Lock & Git Commit Audit

```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris"

$d65Files = @(
  'services/mlops/requirements.txt',
  'services/mlops/docker-compose.airflow.yml',
  'services/mlops/airflow/dags/novaris_dag_utils.py',
  'services/mlops/airflow/dags/day65_novaris_heartbeat_dag.py',
  'services/mlops/airflow/tests/test_day65_airflow_dags.py',
  'services/gateway/internal/mlops/status.go',
  'services/gateway/internal/mlops/status_test.go',
  'services/gateway/mlops_day65_test.go',
  'frontend/src/components/MlopsConsolePane.tsx',
  'frontend/tests/mlops.test.tsx',
  'scripts/mlops/verify_day65_airflow.ps1',
  'scripts/mlops/verify_day65_airflow.sh'
)
foreach ($f in $d65Files) {
  $ls = Get-Content $f
  $c = ($ls | Where-Object { $_.Trim() -match '^(//|#|/\*\*|\*|/\*)' }).Count
  "{0,-58} {1,3}/{2,3} comment lines" -f $f, $c, $ls.Count
}

Get-ChildItem .\frontend\dist\assets\echarts-vendor-*.js | Select-Object Name, Length
git log -n 10 --oneline
```

---

## 10. Day 66 — Nightly Retraining DAG (`Verified Labels -> Candidate Model`) `[VERIFIED]`

### 10.1 End-to-End Automated Day 66 Retraining DAG Proof (`WSL2 Airflow Cron + ML + Go + React`)

```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris"
.\scripts\mlops\verify_day66_retraining.ps1
# Expected final line: `DAY_66_RETRAINING_DAG_VERIFIED`
```

```bash
# Linux / macOS / WSL2 Ubuntu equivalent:
bash ./scripts/mlops/verify_day66_retraining.sh
```

---

### 10.2 Fraud-ML Retraining Engine Unit & CLI Execution (`app.retrain_pipeline` & `app.cli_retrain`)

```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"

# 1. Run all 4 Day 66 closed-loop retraining, calibration & ONNX parity unit tests:
.\.venv\Scripts\python.exe -m pytest -v tests/test_day66_retrain_pipeline.py

# 2. Execute standalone closed-loop CLI retraining on real creditcard.csv + 48 verified labels:
.\.venv\Scripts\python.exe -m app.cli_retrain --run-id manual__runbook_probe --n-estimators 120
```

---

### 10.3 WSL2 Apache Airflow `2.10.4` Day 66 `DagBag` & Live Scheduler Inspection

```powershell
# Run 6/6 Day 66 Airflow DAG topology, verified-label counter, gate & DagBag checks inside WSL2:
wsl -d Ubuntu -- ~/.venvs/novaris-airflow/bin/pytest -v "/mnt/c/Users/Tokachichu SriCharan/OneDrive/Documents/GitHub/novaris/services/mlops/airflow/tests/test_day66_retraining_dags.py"

# Pretty-print persisted real Day 66 scheduled execution receipt + SHA-256 + parity metrics:
python -c "import json, pathlib; d=json.loads(pathlib.Path(r'services\mlops\reports\day66_retraining_report.json').read_text()); print('DAG:', d['dag_id'], '| Status:', d['status'], '| Verified:', d['verified_labels']['total_verified_rows'], '| PR-AUC:', d['candidate_metrics']['pr_auc'], '| MaxDiff:', d['onnx_parity']['max_abs_diff_prob'], '| SHA:', d['candidate_onnx_sha256'][:12])"
```

---

### 10.4 Execute Day 66 Visualization Notebook (`8` Dark Multi-Panel PNGs / `12` Visuals)

```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"
.\.venv\Scripts\python.exe -m jupyter nbconvert --to notebook --execute --inplace --ExecutePreprocessor.kernel_name=novaris-fraud-ml --ExecutePreprocessor.timeout=180 "notebooks/day66_nightly_retraining_dag.ipynb"
```

---

### 10.5 Go Gateway & React 19 + TanStack Retraining Verification (`+0 kB` ECharts Bloat)

```powershell
# Go internal/mlops + TestDay65/66 endpoint checks:
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\gateway"
go test -v -count=1 ./internal/mlops
go test -v -count=1 -run "TestDay6(5|6)" .
go test -p 1 -count=1 ./...

# React 19 strict typecheck, Vitest (`37/37` across 9 files) & Vite bundle check:
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\frontend"
npm run typecheck; npm run test; npm run build
Get-ChildItem .\dist\assets\echarts-vendor-*.js | Select-Object Name, Length
```

---

### 10.6 Inspecting Candidate `.onnx` Cryptographic SHA-256 & Verified Feedback Cohort (`Zero Leakage`)

```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris"

# 1. Verify binary SHA-256 digest of compiled Candidate `.onnx` against its sidecar lock:
$actual = (Get-FileHash .\services\fraud-ml\models\xgb_fraud_candidate_day66.onnx -Algorithm SHA256).Hash.ToLower()
$meta = (Get-Content .\services\fraud-ml\models\xgb_fraud_candidate_day66.onnx.meta.json -Raw | ConvertFrom-Json).onnx_model_sha256
Write-Host "Actual SHA-256  : $actual"
Write-Host "Expected Sidecar: $meta"
if ($actual -eq $meta) { Write-Host "CRYPTOGRAPHIC_ONNX_MATCH=TRUE" -ForegroundColor Green }

# 2. Inspect exact CONFIRMED_FRAUD vs FALSE_POSITIVE class split inside verified JSONL store:
python -c "import json, pathlib; from collections import Counter; rows=[json.loads(l) for l in pathlib.Path(r'services\mlops\data\verified_fraud_reviews.jsonl').read_text().splitlines() if l.strip()]; print('Verified Labels Split:', dict(Counter(r['verdict'] for r in rows)))"
```

---

### 10.7 Apache Airflow `2.10.4` Metadata DB SQL Inspection (`DagRun`, `TaskInstance` & `XCom` Audit)

```bash
# Inside WSL2 Ubuntu (or PostgreSQL Compose container) inspect real Day 66 cron runs:
sqlite3 /tmp/novaris_airflow_d66_home/airflow.db \
  "SELECT dag_id, run_id, run_type, state, start_date, end_date FROM dag_run WHERE dag_id='novaris_day66_nightly_retraining' ORDER BY start_date DESC LIMIT 5;"

# Audit per-task durations across all 6 stages of novaris_day66_nightly_retraining:
sqlite3 /tmp/novaris_airflow_d66_home/airflow.db \
  "SELECT task_id, state, try_number, ROUND(duration, 2) AS sec FROM task_instance WHERE dag_id='novaris_day66_nightly_retraining' ORDER BY start_date DESC LIMIT 12;"
```

---

### 10.8 Live PostgreSQL `fraud_reviews` Readiness Query (`migrations/002_fraud_and_features.sql`)

```sql
-- Verify labeled rows eligible for Day 66 nightly retraining inside live PostgreSQL:
SELECT verdict, COUNT(*) AS rows_ready, MAX(reviewed_at) AS latest_verdict_utc
FROM fraud_reviews
WHERE verdict IN ('CONFIRMED_FRAUD', 'FALSE_POSITIVE')
GROUP BY verdict
ORDER BY verdict;
```

---

### 10.9 Day 66 Comment Density Audit, ECharts Zero-Bloat Verification & Git History Audit

```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris"

$d66Files = @(
  'services/fraud-ml/app/retrain_pipeline.py',
  'services/fraud-ml/app/cli_retrain.py',
  'services/fraud-ml/tests/test_day66_retrain_pipeline.py',
  'services/mlops/airflow/dags/novaris_dag_utils.py',
  'services/mlops/airflow/dags/day66_novaris_retraining_dag.py',
  'services/mlops/airflow/tests/test_day66_retraining_dags.py',
  'services/gateway/internal/mlops/status.go',
  'services/gateway/internal/mlops/status_test.go',
  'services/gateway/mlops_day66_test.go',
  'frontend/src/components/MlopsConsolePane.tsx',
  'frontend/tests/mlops.test.tsx',
  'scripts/mlops/verify_day66_retraining.ps1',
  'scripts/mlops/verify_day66_retraining.sh'
)
foreach ($f in $d66Files) {
  $ls = Get-Content $f
  $c = ($ls | Where-Object { $_.Trim() -match '^(//|#|/\*\*|\*|/\*|""")' }).Count
  "{0,-60} {1,3}/{2,3} comment lines" -f $f, $c, $ls.Count
}

git log -n 16 --oneline
```

---

## 11. Day 67 — MLflow Model Registry & Run Comparison `[VERIFIED]`

### 11.1 One-Command End-to-End Day 67 Certification (`Windows PowerShell + WSL2 + Linux`)

```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris"
.\scripts\mlops\verify_day67_mlflow.ps1
# Expected final signature: `DAY_67_MLFLOW_REGISTRY_VERIFIED`
```

```bash
# Linux / macOS / WSL2 Ubuntu equivalent:
bash ./scripts/mlops/verify_day67_mlflow.sh
```

---

### 11.2 MLflow `2.22.5` SQLite Registry Unit Tests & Standalone CLI Synchronization

```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"

# 1. Run Day 67 isolated SQLite Model Registry, novaris_run_key idempotency, promote & regression block tests:
.\.venv\Scripts\python.exe -m pytest -v tests/test_day67_mlflow_registry.py

# 2. Seed / Sync Day 46 (@production v1), Day 66 (@staging v2) & Day 67 (@challenger v3) into mlflow.db:
.\.venv\Scripts\python.exe -m app.cli_mlflow_registry --run-id "manual__runbook_d67"

# 3. Optional dry-run promotion test inside isolated Python command (no host mutation):
.\.venv\Scripts\python.exe -c "from app.mlflow_registry import resolve_mlflow_paths, compare_registered_versions; uri, _, _ = resolve_mlflow_paths(); print(compare_registered_versions(tracking_uri=uri, registered_model_name='novaris-fraud-xgb-onnx', champion_version=1, candidate_version=2))"
```

---

### 11.3 Launch Live MLflow Tracking & Model Registry Web UI (`:5000`) + Container Stack

```powershell
# Option A: Native local MLflow Tracking UI bound directly to services/mlops/mlflow/mlflow.db:
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"
.\.venv\Scripts\mlflow.exe ui `
  --backend-store-uri "sqlite:///C:/Users/Tokachichu SriCharan/OneDrive/Documents/GitHub/novaris/services/mlops/mlflow/mlflow.db" `
  --default-artifact-root "file:///C:/Users/Tokachichu SriCharan/OneDrive/Documents/GitHub/novaris/services/mlops/mlflow/artifacts" `
  --port 5000

# Option B: Reproducible Standalone Containerized MLflow Server on http://127.0.0.1:5000:
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\mlops"
docker compose -f docker-compose.mlflow.yml up -d
```

---

### 11.4 Direct SQLite ACID Schema Inspection (`mlflow.db` Foreign Keys & Aliases)

```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris"

# 1. Inspect Registered Model Aliases (@production, @staging, @challenger) & Latest Metrics in SQLite:
& ".\services\fraud-ml\.venv\Scripts\python.exe" -c "import sqlite3; c=sqlite3.connect(r'services\mlops\mlflow\mlflow.db'); print('Aliases:', c.execute('SELECT name, alias, version FROM registered_model_aliases ORDER BY version').fetchall()); print('Versions:', c.execute('SELECT version, current_stage, run_id FROM model_versions ORDER BY version').fetchall()); print('PR-AUC:', c.execute(\"SELECT run_uuid, value FROM latest_metrics WHERE key='pr_auc'\").fetchall())"

# 2. Pretty-print persisted Day 67 Go/React JSON receipt (Zero-Mock API source):
& ".\services\fraud-ml\.venv\Scripts\python.exe" -c "import json, pathlib; d=json.loads(pathlib.Path(r'services\mlops\reports\day67_mlflow_registry_report.json').read_text()); print('Status:', d['status'], '| Prod: v' + str(d['production_version']), '| Staging: v' + str(d['staging_version']), '| Gate:', d['comparison']['gate_reason'], '| Outcome:', d['outcome_certified'])"
```

---

### 11.5 Cryptographic `SHA-256` Disk-to-Registry Anti-Tamper Audit

```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris"

# Compare compiled ONNX bytes on disk against immutable `onnx_sha256` stored inside MLflow SQLite tags:
$h1 = (Get-FileHash .\services\fraud-ml\models\xgb_fraud_baseline_v1.onnx -Algorithm SHA256).Hash.ToLower()
$h2 = (Get-FileHash .\services\fraud-ml\models\xgb_fraud_candidate_day66.onnx -Algorithm SHA256).Hash.ToLower()
& ".\services\fraud-ml\.venv\Scripts\python.exe" -c "from mlflow.tracking import MlflowClient; from app.mlflow_registry import resolve_mlflow_paths; uri, _, _ = resolve_mlflow_paths(); c = MlflowClient(uri); v1 = c.get_model_version_by_alias('novaris-fraud-xgb-onnx', 'production'); v2 = c.get_model_version_by_alias('novaris-fraud-xgb-onnx', 'staging'); print('v1 MATCH:', v1.tags['onnx_sha256'] == '$h1'); print('v2 MATCH:', v2.tags['onnx_sha256'] == '$h2')"
```

---

### 11.6 WSL2 Apache Airflow `2.10.4` `novaris_day67_mlflow_registry_sync` (`DagBag` + `dags test`)

```powershell
$RepoWsl = "/mnt/c/Users/Tokachichu SriCharan/OneDrive/Documents/GitHub/novaris"

# 1. Run 5/5 Kahn acyclicity & DagBag import suite + full 17/17 Airflow MLOps test regression:
wsl -d Ubuntu -- ~/.venvs/novaris-airflow/bin/pytest -v "$RepoWsl/services/mlops/airflow/tests"

# 2. Execute live 4-stage Day 67 Airflow DAG end-to-end inside WSL2 Ubuntu:
@'
set -euo pipefail
export PATH="$HOME/.venvs/novaris-airflow/bin:$PATH"
export AIRFLOW_HOME="/tmp/novaris_airflow_d67_home"
export AIRFLOW__CORE__DAGS_FOLDER="/mnt/c/Users/Tokachichu SriCharan/OneDrive/Documents/GitHub/novaris/services/mlops/airflow/dags"
export AIRFLOW__CORE__LOAD_EXAMPLES="False"
export AIRFLOW__DATABASE__SQL_ALCHEMY_CONN="sqlite:////tmp/novaris_airflow_d67_home/airflow.db"
mkdir -p "$AIRFLOW_HOME"
airflow db migrate >/dev/null
airflow dags test novaris_day67_mlflow_registry_sync
'@ | wsl -d Ubuntu -e bash -c "tr -d '\r' | bash -s"
```

---

### 11.7 Execute Day 67 Visualization Notebook (`80` Cells, `39` Dark Multi-Panel PNGs, `0` Errors)

```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"
.\.venv\Scripts\python.exe -c "import json; nb=json.load(open('notebooks/day67_mlflow_model_registry.ipynb', encoding='utf-8')); pngs=sum(1 for c in nb['cells'] for o in c.get('outputs',[]) if 'image/png' in o.get('data',{})); errs=sum(1 for c in nb['cells'] for o in c.get('outputs',[]) if o.get('output_type')=='error'); print(f'D67_CELLS={len(nb[\"cells\"])} D67_PNGS={pngs} D67_ERRS={errs}')"
```

---

### 11.8 Go Gateway `/v1/mlops/mlflow/registry`, Mypy Type Check & React 19 UI + ECharts Lock

```powershell
# 1. Zero mypy / Pylance errors across all 7 Airflow MLOps Python files:
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris"
.\services\fraud-ml\.venv\Scripts\mypy.exe services\mlops\airflow

# 2. Go Gateway MLOps package (`6/6`) + full Days 65-67 route integration + go vet:
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\gateway"
go vet ./...
go test -v -count=1 ./internal/mlops
go test -v -count=1 -run "TestDay6(5|6|7)" .

# 3. React 19 strict TS check, Vitest (`37/37` across 9 files) & Vite bundle lock (`191.57 kB`):
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\frontend"
npm run typecheck; npm run test; npm run build
Get-ChildItem .\dist\assets\echarts-vendor-*.js | Select-Object Name, Length
```

---

### 11.9 Live HTTP Endpoint Smoke Probe (When Go Gateway `:8080` Is Running)

```powershell
# Verify GET returns live MLflow Registry JSON & POST strictly returns HTTP 405 Method Not Allowed:
Invoke-RestMethod -Uri "http://127.0.0.1:8080/v1/mlops/mlflow/registry" -Method Get | ConvertTo-Json -Depth 4
try { Invoke-WebRequest -Uri "http://127.0.0.1:8080/v1/mlops/mlflow/registry" -Method Post } catch { Write-Host "POST Guard Status:" $_.Exception.Response.StatusCode.Value__ }
```

---

### 11.10 Day 67 Code Comment Density & Git Activity Audit

```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris"
$d67Files = @(
  'services/fraud-ml/app/mlflow_registry.py',
  'services/fraud-ml/app/cli_mlflow_registry.py',
  'services/fraud-ml/tests/test_day67_mlflow_registry.py',
  'services/mlops/airflow/dags/novaris_dag_utils.py',
  'services/mlops/airflow/dags/day67_novaris_mlflow_registry_dag.py',
  'services/mlops/airflow/tests/test_day67_mlflow_dags.py',
  'services/gateway/internal/mlops/status.go',
  'services/gateway/internal/mlops/status_test.go',
  'services/gateway/mlops_day67_test.go',
  'frontend/src/components/MlopsConsolePane.tsx',
  'frontend/tests/mlops.test.tsx',
  'scripts/mlops/verify_day67_mlflow.ps1',
  'scripts/mlops/verify_day67_mlflow.sh'
)
foreach ($f in $d67Files) {
  $ls = Get-Content $f
  $c = ($ls | Where-Object { $_.Trim() -match '^(//|#|/\*\*|\*|/\*|""")' }).Count
  "{0,-60} {1,3}/{2,3} comment lines" -f $f, $c, $ls.Count
}
git log -n 12 --oneline
```

---

## 12. Day 68 — Evidently AI Drift Monitoring (`Data + Model Drift`)

```powershell
# 12.1 Install & verify Evidently AI 0.7.23 inside fraud-ml virtual environment:
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"
.\.venv\Scripts\pip.exe install "evidently>=0.7.0,<1.0.0"
.\.venv\Scripts\python.exe -c "import evidently; print(evidently.__version__)"

# 12.2 Run Day 68 Evidently AI pytest suite (PSI + Synthetic Dual Window + Kaggle ONNX E2E):
.\.venv\Scripts\python.exe -m pytest -v tests/test_day68_drift_monitor.py

# 12.3 Generate interactive HTML dashboards + atomic JSON telemetry receipt via CLI:
.\.venv\Scripts\python.exe -m app.cli_drift_monitor --run-id "manual__day68_runbook" --sample-size 8000
Get-Item "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\mlops\reports\day68_*" | Select-Object Name, Length

# 12.4 Open generated Evidently AI interactive Plotly HTML dashboards in Chrome/Edge:
Start-Process "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\mlops\reports\day68_evidently_drift_report.html"

# 12.5 Run WSL2 Apache Airflow 2.10.4 DagBag & full 4-stage DAG test for novaris_day68_evidently_drift_monitor:
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris"
wsl -d Ubuntu -- ~/.venvs/novaris-airflow/bin/pytest -v "/mnt/c/Users/Tokachichu SriCharan/OneDrive/Documents/GitHub/novaris/services/mlops/airflow/tests/test_day68_drift_dags.py"

# 12.6 Trigger single-pass Airflow DAG execution cleanly via temporary Ext4 /tmp SQLite DB:
@'
set -euo pipefail
export PATH="$HOME/.venvs/novaris-airflow/bin:$PATH"
export AIRFLOW_HOME="/tmp/novaris_airflow_d68_home"
export AIRFLOW__CORE__DAGS_FOLDER="/mnt/c/Users/Tokachichu SriCharan/OneDrive/Documents/GitHub/novaris/services/mlops/airflow/dags"
export AIRFLOW__CORE__LOAD_EXAMPLES="False"
export AIRFLOW__DATABASE__SQL_ALCHEMY_CONN="sqlite:////tmp/novaris_airflow_d68_home/airflow.db"
mkdir -p "$AIRFLOW_HOME"
airflow db migrate >/dev/null
airflow dags test novaris_day68_evidently_drift_monitor
'@ | & wsl -d Ubuntu -e bash -c "tr -d '\r' | bash -s"

# 12.7 Execute Go Gateway internal/mlops (8/8) + TestDay65..68 + go vet:
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\gateway"
go vet ./...
go test -v -count=1 ./internal/mlops
go test -v -count=1 -run "TestDay6(5|6|7|8)" .

# 12.8 Run React 19 strict TS check, Vitest (37/37), & Vite zero-bloat bundle check (191.57 kB):
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\frontend"
npm run typecheck; npm run test; npm run build
Get-ChildItem .\dist\assets\echarts-vendor-*.js | Select-Object Name, Length

# 12.9 Probe live Go Gateway Day 68 read-only endpoint + POST 405 enforcement:
Invoke-RestMethod -Uri "http://127.0.0.1:8080/v1/mlops/drift/status" -Method Get | ConvertTo-Json -Depth 4
try { Invoke-WebRequest -Uri "http://127.0.0.1:8080/v1/mlops/drift/status" -Method Post } catch { Write-Host "POST Guard:" $_.Exception.Response.StatusCode.Value__ }

# 12.10 Run Complete 5-Stage Cross-Stack Day 68 Certification Pipeline:
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris"
.\scripts\mlops\verify_day68_drift.ps1
# Expected signature: `DAY_68_EVIDENTLY_DRIFT_VERIFIED`

# 12.11 Verify Day 68 Executed Visualization Notebook (`68` Cells, `33` Multi-Panel PNGs, `0` Errors):
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"
.\.venv\Scripts\python.exe -c "import json; nb=json.load(open('notebooks/day68_evidently_drift_monitoring.ipynb', encoding='utf-8')); pngs=sum(1 for c in nb['cells'] for o in c.get('outputs',[]) if 'image/png' in o.get('data',{})); errs=sum(1 for c in nb['cells'] for o in c.get('outputs',[]) if o.get('output_type')=='error'); print(f'D68_CELLS={len(nb[\"cells\"])} D68_PNGS={pngs} D68_ERRS={errs}')"

# 12.12 Inspect Persisted Day 68 Atomic Telemetry JSON Fields & Per-Feature Drift Shares Directly:
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris"
& ".\services\fraud-ml\.venv\Scripts\python.exe" -c "import json, pathlib; d=json.loads(pathlib.Path(r'services\mlops\reports\day68_evidently_drift_report.json').read_text()); print('Status:', d['status'], '| Baseline:', d['baseline_drift_share'], '| Canary:', d['shifted_drift_share'], '| Pred PSI:', d['shifted_prediction_psi'], '| Retrain:', d['retraining_recommended']); [print(f['feature_name'], 'PSI=', f['psi'], 'W1=', f['wasserstein_dist']) for f in d['shifted_summary']['features']]"

# 12.13 Verify Full Cross-Repo Day 68 Comment-Density Audit & Progressive Commit History:
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris"
$d68Files = @(
  'services/fraud-ml/app/drift_monitor.py',
  'services/fraud-ml/app/cli_drift_monitor.py',
  'services/fraud-ml/tests/test_day68_drift_monitor.py',
  'services/mlops/airflow/dags/day68_novaris_evidently_drift_dag.py',
  'services/mlops/airflow/tests/test_day68_drift_dags.py',
  'services/gateway/internal/mlops/status.go',
  'services/gateway/internal/mlops/status_test.go',
  'services/gateway/mlops_day68_test.go',
  'frontend/src/components/MlopsConsolePane.tsx',
  'frontend/tests/mlops.test.tsx',
  'scripts/mlops/verify_day68_drift.ps1',
  'scripts/mlops/verify_day68_drift.sh'
)
foreach ($f in $d68Files) {
  $ls = Get-Content $f
  $c = ($ls | Where-Object { $_.Trim() -match '^(//|#|/\*\*|\*|/\*|""")' }).Count
  "{0,-60} {1,3}/{2,3} comment lines" -f $f, $c, $ls.Count
}
git log -n 10 --oneline
```

---

## 13. Day 69 — Full MLOps Integration (`Retrain -> Register -> Deploy Loop`) `[VERIFIED]`

```powershell
# 13.1 Verify full Day 48, 66, 67, 68, & 69 Fraud-ML regression + hot-reload guardrails (18/18 PASS):
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"
.\.venv\Scripts\python.exe -m pytest -v `
  tests/test_day48_serving.py `
  tests/test_day66_retrain_pipeline.py `
  tests/test_day67_mlflow_registry.py `
  tests/test_day68_drift_monitor.py `
  tests/test_day69_mlops_integration.py

# 13.2 Execute full 5-stage E2E integration CLI (Drift -> Retrain -> MLflow -> Live Hot-Reload -> Rollback):
.\.venv\Scripts\python.exe -m app.cli_mlops_loop --dag-id "novaris_day69_e2e_mlops_loop" --run-id "manual__day69_runbook" --sample-size 4000 --n-estimators 120

# 13.3 Inspect atomic Day 69 JSON receipt verifying live version transition, swap ms & SHA-256 switch:
Get-Content "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\mlops\reports\day69_mlops_integration_report.json" | ConvertFrom-Json | Select-Object status, new_model_reached_scoring_service, zero_downtime_verified, rollback_restore_verified, live_before_version, live_after_version, live_after_sha256_prefix, live_swap_ms

# 13.4 Live FastAPI Zero-Downtime Hot-Reload HTTP probes (`:8090` active ONNX model):
Invoke-RestMethod -Uri "http://127.0.0.1:8090/v1/models/active" -Method Get | ConvertTo-Json -Depth 3
Invoke-RestMethod -Uri "http://127.0.0.1:8090/v1/models/reload" -Method Post -ContentType "application/json" -Body (@{
  onnx_path           = "models/xgb_fraud_candidate_day66.onnx"
  model_version_label = "v2"
  alias               = "production"
  verify_sha256       = $true
} | ConvertTo-Json)

# 13.5 Verify fail-closed HTTP 409 SHA-256 preflight rejection preserves healthy active engine:
try {
  Invoke-RestMethod -Uri "http://127.0.0.1:8090/v1/models/reload" -Method Post -ContentType "application/json" -Body (@{
    onnx_path       = "models/xgb_fraud_baseline_v1.onnx"
    expected_sha256 = ("0" * 64)
    verify_sha256   = $true
  } | ConvertTo-Json)
} catch { Write-Host "Fail-Closed Guard Status:" $_.Exception.Response.StatusCode.Value__ }

# 13.6 Run WSL2 Apache Airflow 2.10.4 DagBag & Day 65–69 full pytest suite (27/27 PASS):
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris"
wsl -d Ubuntu -- ~/.venvs/novaris-airflow/bin/pytest -v `
  "/mnt/c/Users/Tokachichu SriCharan/OneDrive/Documents/GitHub/novaris/services/mlops/airflow/tests/test_day69_integration_dags.py"

# 13.7 Execute genuine 5-stage Apache Airflow `dags test` via isolated Ext4 /tmp SQLite DB:
@'
set -euo pipefail
export PATH="$HOME/.venvs/novaris-airflow/bin:$PATH"
export AIRFLOW_HOME="/tmp/novaris_airflow_d69_home"
export AIRFLOW__CORE__DAGS_FOLDER="/mnt/c/Users/Tokachichu SriCharan/OneDrive/Documents/GitHub/novaris/services/mlops/airflow/dags"
export AIRFLOW__CORE__LOAD_EXAMPLES="False"
export AIRFLOW__DATABASE__SQL_ALCHEMY_CONN="sqlite:////tmp/novaris_airflow_d69_home/airflow.db"
mkdir -p "$AIRFLOW_HOME"
airflow db migrate >/dev/null
airflow dags test novaris_day69_e2e_mlops_loop 2027-01-01
'@ | & wsl -d Ubuntu -e bash -c "tr -d '\r' | bash -s"

# 13.8 Execute Go Gateway go vet, internal/mlops (10/10), & TestDay65..69 route checks (5/5):
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\gateway"
go vet ./...
go test -v -count=1 ./internal/mlops
go test -v -count=1 -run "TestDay6(5|6|7|8|9)" .

# 13.9 Run React 19 strict TS check, Vitest (37/37), & Vite zero-bloat bundle check (191.57 kB gzip):
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\frontend"
npm run typecheck; npm run test; npm run build
Get-ChildItem .\dist\assets\echarts-vendor-*.js | Select-Object Name, Length

# 13.10 Probe live Go Gateway Day 69 read-only integration route + POST 405 guard:
Invoke-RestMethod -Uri "http://127.0.0.1:8080/v1/mlops/integration/status" -Method Get | ConvertTo-Json -Depth 4
try { Invoke-WebRequest -Uri "http://127.0.0.1:8080/v1/mlops/integration/status" -Method Post } catch { Write-Host "POST Guard:" $_.Exception.Response.StatusCode.Value__ }

# 13.11 Execute full 5-stage cross-OS certification verifier (`DAY_69_MLOPS_INTEGRATION_VERIFIED`):
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris"
powershell -ExecutionPolicy Bypass -File .\scripts\mlops\verify_day69_mlops_loop.ps1

# 13.12 Execute & inspect Day 69 Jupyter Visualization Notebook (45 cells, 30 multi-panel PNGs / 90 charts, 0 errors):
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"
& "C:\Users\Tokachichu SriCharan\AppData\Local\Programs\Python\Python310\Scripts\jupyter.exe" nbconvert --to notebook --execute --inplace --ExecutePreprocessor.kernel_name=novaris-fraud-ml --ExecutePreprocessor.timeout=300 .\notebooks\day69_mlops_integration_e2e.ipynb
.\.venv\Scripts\python.exe -c "import json; nb=json.load(open('notebooks/day69_mlops_integration_e2e.ipynb', encoding='utf-8')); pngs=sum(1 for c in nb['cells'] for o in c.get('outputs',[]) if 'image/png' in o.get('data',{})); errs=sum(1 for c in nb['cells'] for o in c.get('outputs',[]) if o.get('output_type')=='error'); print(f'D69_CELLS={len(nb[\"cells\"])} D69_PNGS={pngs} D69_ERRS={errs}')"

# 13.13 Run full Day 69 comment-density audit & view clean progressive commit history:
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris"
$d69Files = @(
  'services/fraud-ml/app/mlops_loop.py',
  'services/fraud-ml/app/cli_mlops_loop.py',
  'services/fraud-ml/app/onnx_serving.py',
  'services/fraud-ml/app/main.py',
  'services/fraud-ml/app/schemas.py',
  'services/fraud-ml/tests/test_day69_mlops_integration.py',
  'services/mlops/airflow/dags/day69_novaris_mlops_integration_dag.py',
  'services/mlops/airflow/tests/test_day69_integration_dags.py',
  'services/gateway/internal/mlops/status.go',
  'services/gateway/internal/mlops/status_test.go',
  'services/gateway/mlops_day69_test.go',
  'frontend/src/components/MlopsConsolePane.tsx',
  'frontend/tests/mlops.test.tsx',
  'scripts/mlops/verify_day69_mlops_loop.ps1',
  'scripts/mlops/verify_day69_mlops_loop.sh'
)
foreach ($f in $d69Files) {
  $ls = Get-Content $f
  $c = ($ls | Where-Object { $_.Trim() -match '^(//|#|/\*\*|\*|/\*|""")' }).Count
  "{0,-68} {1,3}/{2,3} comment lines" -f $f, $c, $ls.Count
}
git log -n 10 --oneline
```

---

## 14. Day 70 — Phase 5 Capstone Sign-Off (`Real-time bi-directional push verified end-to-end.`)

```powershell
# 14.1 Fraud-ML Days 66–70 Regression & Capstone Pytest Suite (`Retrain + MLflow + Drift + E2E + Capstone` = 16/16 PASS):
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"
.\.venv\Scripts\python.exe -m pytest -v `
  tests/test_day66_retrain_pipeline.py `
  tests/test_day67_mlflow_registry.py `
  tests/test_day68_drift_monitor.py `
  tests/test_day69_mlops_integration.py `
  tests/test_day70_phase5_capstone.py

# 14.2 Execute Live Day 70 6-Gate Phase 5 Capstone CLI (`P5-ML-01..06` + Full Closed-Loop E2E Re-Run):
.\.venv\Scripts\python.exe -m app.cli_phase5_capstone

# 14.3 Inspect Atomic Day 70 Canonical JSON Receipt (`PHASE_5_CAPSTONE_VERIFIED` & 6/6 Gate Telemetry):
Get-Content "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\mlops\reports\day70_phase5_capstone_report.json" | ConvertFrom-Json | Select-Object day, status, outcome_certified, milestone_target, passed_gates, total_gates, schema_sha256

# 14.4 Inspect Styled Day 70 Python Capstone Markdown Scorecard & Standalone Metrics JSON:
Get-Content "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml\reports\day70\phase5_capstone_report.md" | Select-Object -First 30
Get-Content "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml\reports\day70\phase5_capstone_metrics.json" | ConvertFrom-Json | Select-Object -ExpandProperty gates | Select-Object gate_id, passed, summary

# 14.5 Execute & Verify Day 70 Jupyter Capstone Notebook (22 cells, 30 multi-panel PNGs / 90 visuals, 0 errors):
& "C:\Users\Tokachichu SriCharan\AppData\Local\Programs\Python\Python310\Scripts\jupyter.exe" nbconvert --to notebook --execute --inplace --ExecutePreprocessor.kernel_name=novaris-fraud-ml --ExecutePreprocessor.timeout=360 .\notebooks\day70_phase5_capstone_signoff.ipynb
.\.venv\Scripts\python.exe -c "import json; nb=json.load(open('notebooks/day70_phase5_capstone_signoff.ipynb', encoding='utf-8')); pngs=sum(1 for c in nb['cells'] for o in c.get('outputs',[]) if 'image/png' in o.get('data',{})); errs=sum(1 for c in nb['cells'] for o in c.get('outputs',[]) if o.get('output_type')=='error'); print(f'D70_CELLS={len(nb[\"cells\"])} D70_PNGS={pngs} D70_ERRS={errs}')"
(Get-ChildItem .\notebooks\assets\day70 -Filter "*.png").Count

# 14.6 Run Complete WSL2 Apache Airflow 2.10.4 DagBag & All Days 65–69 DAG Suites (`27/27 PASS`):
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris"
wsl -d Ubuntu -- ~/.venvs/novaris-airflow/bin/pytest -v "/mnt/c/Users/Tokachichu SriCharan/OneDrive/Documents/GitHub/novaris/services/mlops/airflow/tests/"

# 14.7 Execute Live Day 70 Closed-Loop & Nightly Retrain `airflow dags test` Runs on Isolated Ext4 DB:
@'
set -euo pipefail
export PATH="$HOME/.venvs/novaris-airflow/bin:$PATH"
export AIRFLOW_HOME="/tmp/novaris_airflow_d70_home"
export AIRFLOW__CORE__DAGS_FOLDER="/mnt/c/Users/Tokachichu SriCharan/OneDrive/Documents/GitHub/novaris/services/mlops/airflow/dags"
export AIRFLOW__CORE__LOAD_EXAMPLES="False"
export AIRFLOW__DATABASE__SQL_ALCHEMY_CONN="sqlite:////tmp/novaris_airflow_d70_home/airflow.db"
mkdir -p "$AIRFLOW_HOME"
airflow db migrate >/dev/null
airflow dags list
airflow dags test novaris_day66_nightly_retraining 2027-01-02 >/dev/null
airflow dags test novaris_day69_e2e_mlops_loop 2027-01-02 >/dev/null
echo "WSL2_AIRFLOW_DAGS_TEST_OK"
'@ | & wsl -d Ubuntu -e bash -c "tr -d '\r' | bash -s"

# 14.8 Run Go Gateway Static Safety (`go vet`), Week 9 Audit (`6/6`), & Phase 5 Capstone CLI (`6/6` Bi-Directional Push):
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\gateway"
go vet ./...
go run ./cmd/week9audit
go run ./cmd/phase5audit
go run ./cmd/phase5audit -json

# 14.9 Execute Complete Go Gateway Phase 5 Package & Root Integration Tests (`internal/ws`, `triage`, `mlops`, `TestDay59..69|TestPhase5`):
go test -v -count=1 ./internal/ws ./internal/triage ./internal/mlops
go test -v -count=1 -run "TestDay(59|60|61|62|63|64|65|66|67|68|69)|TestPhase5" .

# 14.10 Probe Live Gateway Operations, Triage & All 5 MLOps Console Endpoints (when `go run .` is running on `:8080`):
Invoke-RestMethod -Uri "http://127.0.0.1:8080/healthz" -Method Get | ConvertTo-Json -Depth 3
Invoke-RestMethod -Uri "http://127.0.0.1:8080/v1/ops/metrics" -Method Get | ConvertTo-Json -Depth 3
Invoke-RestMethod -Uri "http://127.0.0.1:8080/v1/triage/queue" -Method Get | ConvertTo-Json -Depth 3
Invoke-RestMethod -Uri "http://127.0.0.1:8080/v1/checkout/presets" -Method Get | ConvertTo-Json -Depth 3
Invoke-RestMethod -Uri "http://127.0.0.1:8080/v1/mlops/airflow/status" -Method Get | ConvertTo-Json -Depth 3
Invoke-RestMethod -Uri "http://127.0.0.1:8080/v1/mlops/retraining/status" -Method Get | ConvertTo-Json -Depth 3
Invoke-RestMethod -Uri "http://127.0.0.1:8080/v1/mlops/mlflow/registry" -Method Get | ConvertTo-Json -Depth 3
Invoke-RestMethod -Uri "http://127.0.0.1:8080/v1/mlops/drift/status" -Method Get | ConvertTo-Json -Depth 3
Invoke-RestMethod -Uri "http://127.0.0.1:8080/v1/mlops/integration/status" -Method Get | ConvertTo-Json -Depth 3

# 14.11 Run React 19 Strict TypeScript Check, Complete Vitest Suite (`38/38`), & Vite Bundle Budget Check (`191.57 kB`):
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\frontend"
npm run typecheck
npm run test
npm run build
Get-ChildItem .\dist\assets\echarts-vendor-*.js | Select-Object Name, Length

# 14.12 Execute Complete Cross-OS Master Capstone Verifier (`PHASE_5_CAPSTONE_VERIFIED :: Frontend + MLOps complete.`):
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris"
powershell -ExecutionPolicy Bypass -File .\scripts\mlops\verify_day70_phase5_capstone.ps1

# 14.13 Verify Phase 6 Weeks 11–12 Prerequisite & Planned Roadmap Files (`ADR-0020` + `Phase_6_Cloud_and_SRE`):
Get-Content .\docs\adr\0020-phase5-capstone-signoff-and-phase6-cloud-sre-blueprint.md | Select-Object -First 25
Get-ChildItem .\bin\Daily_Actions\Phase_6_Cloud_and_SRE\ | Select-Object Name, Length

# 14.14 Audit Day 70 Comment Density Across All Code Artifacts & Verify Clean Git History:
$d70Files = @(
  'services/fraud-ml/app/phase5_capstone.py',
  'services/fraud-ml/app/cli_phase5_capstone.py',
  'services/fraud-ml/tests/test_day70_phase5_capstone.py',
  'services/gateway/cmd/phase5audit/main.go',
  'services/gateway/phase5_capstone_test.go',
  'frontend/src/config/environment.ts',
  'frontend/tests/day70_capstone.test.tsx',
  'scripts/mlops/verify_day70_phase5_capstone.ps1',
  'scripts/mlops/verify_day70_phase5_capstone.sh'
)
foreach ($f in $d70Files) {
  $ls = Get-Content $f
  $c = ($ls | Where-Object { $_.Trim() -match '^(//|#|/\*\*|\*|/\*|""")' }).Count
  "{0,-64} {1,3}/{2,3} comment lines" -f $f, $c, $ls.Count
}
git log -n 10 --oneline
git status -s
```

---

<div align="center">

<!-- Bottom Banner -->
<p align="center">
  <img src="../../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

<p align="center">
  <strong>NOVARIS Phase 5 Frontend + MLOps Runbook • Maintained by <a href="https://github.com/charan21042005">Tokachichu Sri Charan</a></strong>
</p>

</div>
