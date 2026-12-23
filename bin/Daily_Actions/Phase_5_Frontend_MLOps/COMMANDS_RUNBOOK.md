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
  <img src="https://img.shields.io/badge/Status-ACTIVE_(Day_57_Verified_%7C_Day_58_Next)-00E676?style=flat-square&logo=vite&logoColor=white" alt="Active" />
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
1. [Day 57 — React Project Setup (`React 19.3.1 + TypeScript 7.1.2 + Vite 8.4.5`) `[Verified]`](#1-day-57--react-project-setup-react-1931--typescript-712--vite-845-verified)
2. [Day 58 — UI Foundation (`TailwindCSS + Shadcn UI`) `[Pending]`](#2-day-58--ui-foundation-tailwindcss--shadcn-ui-pending)
3. [Day 59 — WebSocket Basics (Live Real-Time Push With Zero Refresh) `[Pending]`](#3-day-59--websocket-basics-live-real-time-push-with-zero-refresh-pending)
4. [Day 60 — Ops Dashboard (`Apache ECharts` Live Throughput & Latency) `[Pending]`](#4-day-60--ops-dashboard-apache-echarts-live-throughput--latency-pending)
5. [Day 61 — Analyst Triage UI (Flagged `REVIEW` Queue + SHAP Display) `[Pending]`](#5-day-61--analyst-triage-ui-flagged-review-queue--shap-display-pending)
6. [Day 62 — Week 9 Buffer, Review & Spaced Recall `[Pending]`](#6-day-62--week-9-buffer-review--spaced-recall-pending)
7. [Day 63 — Merchant Checkout Simulator UX `[Pending]`](#7-day-63--merchant-checkout-simulator-ux-pending)
8. [Day 64 — Full Wiring (`TanStack Query`, Zero Mock Data) `[Pending]`](#8-day-64--full-wiring-tanstack-query-zero-mock-data-pending)
9. [Day 65 — Airflow Setup & Initial Scheduled DAG `[Pending]`](#9-day-65--airflow-setup--initial-scheduled-dag-pending)
10. [Day 66 — Nightly Retraining DAG (`Verified Labels -> Candidate Model`) `[Pending]`](#10-day-66--nightly-retraining-dag-verified-labels---candidate-model-pending)
11. [Day 67 — MLflow Model Registry & Run Comparison `[Pending]`](#11-day-67--mlflow-model-registry--run-comparison-pending)
12. [Day 68 — Evidently AI Drift Monitoring (`Data + Model Drift`) `[Pending]`](#12-day-68--evidently-ai-drift-monitoring-data--model-drift-pending)
13. [Day 69 — Full MLOps Integration (`Retrain -> Register -> Deploy Loop`) `[Pending]`](#13-day-69--full-mlops-integration-retrain---register---deploy-loop-pending)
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

## 1. Day 57 — React Project Setup (`React 19.3.1 + TypeScript 7.1.2 + Vite 8.4.5`) `[Verified]`

### Full 4-Stage Automated Verification Gate (`tsc + Vitest 5/5 + Vite Build + Live Dev Server`)

#### Windows PowerShell:
```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris"
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\frontend\verify_day57_react.ps1
```

#### Linux / macOS / WSL2 Bash:
```bash
bash ./scripts/frontend/verify_day57_react.sh
```

### Interactive Frontend Commands (`frontend/`)

```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\frontend"

# Install npm packages cleanly (`0` audit vulnerabilities):
npm install

# Run strict TypeScript 7 compiler check (`tsc -b --noEmit`):
npm run typecheck

# Execute Vitest + JSDOM + Testing Library specs (`5/5` passed in 154ms):
npm run test

# Compile production Vite bundle (`dist/index.html` + `react-vendor` chunk in 156ms):
npm run build

# Start live Vite HMR dev server at http://127.0.0.1:5173 (ready in 313ms):
npm run dev
```

*Expected verification stamp:* **`DAY_57_REACT_VITE_SHELL_VERIFIED`** (`GET /`, `/@vite/client`, `/src/main.tsx`, `/src/App.tsx` -> `HTTP 200 OK`)

---

## 2. Day 58 — UI Foundation (`TailwindCSS + Shadcn UI`) `[Pending]`

*Tailwind CSS theme configuration, responsive shell, navigation layout, and Shadcn UI component generation commands will be added here on Day 58.*

---

## 3. Day 59 — WebSocket Basics (Live Real-Time Push With Zero Refresh) `[Pending]`

*Go WebSocket hub tests, `wscat` / browser WebSocket connection probes, and real-time push latency verification commands will be added here on Day 59.*

---

## 4. Day 60 — Ops Dashboard (`Apache ECharts` Live Throughput & Latency) `[Pending]`

*Apache ECharts streaming chart tests and live metric telemetry binding commands will be added here on Day 60.*

---

## 5. Day 61 — Analyst Triage UI (Flagged `REVIEW` Queue + SHAP Display) `[Pending]`

*Flagged-case inspection, TreeSHAP factor visualization, and analyst action dispatch verification commands will be added here on Day 61.*

---

## 6. Day 62 — Week 9 Buffer, Review & Spaced Recall `[Pending]`

*Week 9 cumulative frontend + live WebSocket verification gate commands will be added here on Day 62.*

---

## 7. Day 63 — Merchant Checkout Simulator UX `[Pending]`

*End-to-end visual checkout simulator probes and gateway payment dispatch checks will be added here on Day 63.*

---

## 8. Day 64 — Full Wiring (`TanStack Query`, Zero Mock Data) `[Pending]`

*TanStack Query cache/invalidation audits and full live backend UI integration checks will be added here on Day 64.*

---

## 9. Day 65 — Airflow Setup & Initial Scheduled DAG `[Pending]`

*Local Apache Airflow bootstrap (`airflow db migrate`, scheduler/webserver, initial `dag test`) commands will be added here on Day 65.*

---

## 10. Day 66 — Nightly Retraining DAG (`Verified Labels -> Candidate Model`) `[Pending]`

*Scheduled retraining DAG trigger, Postgres verified-label extraction, and candidate ONNX export checks will be added here on Day 66.*

---

## 11. Day 67 — MLflow Model Registry & Run Comparison `[Pending]`

*MLflow tracking server startup (`:5000`), experiment logging, and version promotion commands will be added here on Day 67.*

---

## 12. Day 68 — Evidently AI Drift Monitoring (`Data + Model Drift`) `[Pending]`

*Evidently AI covariate/model drift test suite execution and HTML/JSON report export commands will be added here on Day 68.*

---

## 13. Day 69 — Full MLOps Integration (`Retrain -> Register -> Deploy Loop`) `[Pending]`

*Automated closed-loop `Retrain -> Register -> Hot-Reload Score Service` integration verification commands will be added here on Day 69.*

---

## 14. Day 70 — Phase 5 Capstone Sign-Off (`Real-time bi-directional push verified E2E`) `[Pending]`

*Full Weeks 9–10 regression + live bi-directional WebSocket & MLOps loop certification commands will be finalized here on Day 70.*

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
