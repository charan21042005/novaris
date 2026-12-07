<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# ⚡ NOVARIS Phase 4 Verification & Testing Runbook
### Unified Copy-Paste Command Cheat Sheet Across Phase 4 Fraud AI Engine Milestones (Days 43–56)

<p align="center">
  <img src="https://img.shields.io/badge/Phase_1_Capstone-COMPLETED_(100%25_Verified)-00C853?style=flat-square&logo=checkbox&logoColor=white" alt="Phase 1 Capstone" />
  <img src="https://img.shields.io/badge/Phase_2_Capstone-COMPLETED_(100%25_Verified)-00E676?style=flat-square&logo=apachekafka&logoColor=white" alt="Phase 2 Capstone" />
  <img src="https://img.shields.io/badge/Phase_3_Capstone-COMPLETED_(10x_Zero_Race)-00E676?style=flat-square&logo=shield&logoColor=white" alt="Phase 3 Capstone" />
  <img src="https://img.shields.io/badge/Runbook-Phase_4_Fraud_AI_Engine-00E5FF?style=flat-square&logo=gitbook&logoColor=white" alt="Runbook" />
  <img src="https://img.shields.io/badge/Days-43_to_56_(Progressive_Living_Doc)-7C4DFF?style=flat-square&logo=target&logoColor=white" alt="Days" />
  <img src="https://img.shields.io/badge/Day_43-VERIFIED_(FastAPI_%2B_Pytest_6%2F6)-00C853?style=flat-square&logo=fastapi&logoColor=white" alt="Day 43 Verified" />
  <img src="https://img.shields.io/badge/Target-Sub--12ms_ONNX_Inference-00C853?style=flat-square&logo=speedtest&logoColor=white" alt="Target" />
  <img src="https://img.shields.io/badge/Shell-PowerShell_%26_Bash-7C4DFF?style=flat-square&logo=powershell&logoColor=white" alt="Shell" />
</p>

---

</div>

## 📌 Purpose of This Runbook

This document is the **living central command cheat sheet** for **Phase 4: Real-Time Adaptive Fraud AI Engine (`Days 43–56`)** of NOVARIS. Every command required to bootstrap `services/fraud-ml`, verify FastAPI health probes, run EDA & feature-parity validations, train and serialize XGBoost $\to$ ONNX models, benchmark `< 12ms` ONNX Runtime latency, audit TreeSHAP explanations, and test Go Circuit Breaker fallback recovery will be populated here progressively day-by-day for both **Windows PowerShell** and **Linux/macOS Bash**.

> [!NOTE]
> **Progressive Maintenance Workflow:** Each day (`Day 43` $\to$ `Day 56`), as code, verification CLIs, Python `pytest` suites, and load scripts are implemented, their exact verified commands and flags replace that day's `[Pending]` section below cleanly.

---

## 📑 Table of Contents

0. [Pre-Phase 4 Readiness Check (Certified Phase 1–3 Baseline)](#0-pre-phase-4-readiness-check-certified-phase-13-baseline)
1. [Day 43 — Python Service Setup (`services/fraud-ml` FastAPI + Uvicorn + Pytest) ✅](#1-day-43--python-service-setup-servicesfraud-ml-fastapi--uvicorn--pytest-)
2. [Day 44 — Dataset & EDA (`< 1%` Fraud Imbalance & PR-AUC Baselines) `[Pending]`](#2-day-44--dataset--eda--1-fraud-imbalance--pr-auc-baselines-pending)
3. [Day 45 — Feature Engineering (`Redis / Feast Velocity & Geo-Hop Parity`) `[Pending]`](#3-day-45--feature-engineering-redis--feast-velocity--geo-hop-parity-pending)
4. [Day 46 — Baseline Model Training (`XGBoost Classifier & Thresholds`) `[Pending]`](#4-day-46--baseline-model-training-xgboost-classifier--thresholds-pending)
5. [Day 47 — Deterministic `.onnx` Serialization & Parity Proof `[Pending]`](#5-day-47--deterministic-onnx-serialization--parity-proof-pending)
6. [Day 48 — ONNX Runtime HTTP Scoring (`< 12ms` Local Latency SLA) `[Pending]`](#6-day-48--onnx-runtime-http-scoring--12ms-local-latency-sla-pending)
7. [Day 49 — Week 7 Buffer, Review & Readiness Audit `[Pending]`](#7-day-49--week-7-buffer-review--readiness-audit-pending)
8. [Day 50 — Fallback Scoring + Go Circuit Breaker Integration `[Pending]`](#8-day-50--fallback-scoring--go-circuit-breaker-integration-pending)
9. [Days 51–55 — TreeSHAP Explainability, Kafka `novaris.tx.enriched` Triage & Integration `[Pending]`](#9-days-5155--treeshap-explainability-kafka-novaristxenriched-triage--integration-pending)
10. [Day 56 — Phase 4 Capstone Sign-Off (`Sub-12ms` Synthetic Load Gate) `[Pending]`](#10-day-56--phase-4-capstone-sign-off-sub-12ms-synthetic-load-gate-pending)

---

## 0. Pre-Phase 4 Readiness Check (Certified Phase 1–3 Baseline)

Before running Day 43 ML code, verify that the Python toolchain and Phase 3 Circuit Breaker / Capstone baseline remain healthy.

#### Windows PowerShell:
```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris"

# 1. Verify Python toolchain availability
python --version
pip --version

# 2. Confirm Phase 3 Capstone & Go Circuit Breaker shell remain green
go run ./services/gateway/cmd/verifybreaker
go run ./services/gateway/cmd/phase3audit
```

#### Linux / macOS Bash:
```bash
python3 --version
pip --version
go run ./services/gateway/cmd/verifybreaker
go run ./services/gateway/cmd/phase3audit
```

---

## 1. Day 43 — Python Service Setup (`services/fraud-ml` FastAPI + Uvicorn + Pytest) ✅

### Windows PowerShell (`services/fraud-ml` Setup, `pytest`, & Live Uvicorn Probe)

```powershell
# 1. One-time virtual environment & dependency setup (Python 3.10+)
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"
python -m venv .venv
.\.venv\Scripts\python.exe -m pip install --upgrade pip
.\.venv\Scripts\pip.exe install -r requirements.txt

# 2. Run automated FastAPI + Pydantic v2 + Lifespan pytest suite (6/6 checks)
.\.venv\Scripts\python.exe -m pytest

# 3. Run full automated end-to-end verifier (pytest + live Uvicorn :18090 + /healthz + /ready + /v1/score + 422 guard)
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris"
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\fraud_ml\verify_day43_fastapi.ps1

# 4. Run interactive Uvicorn development server (Swagger UI at http://127.0.0.1:8090/docs)
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"
.\.venv\Scripts\python.exe -m uvicorn app.main:app --host 127.0.0.1 --port 8090 --reload
```

### Linux / macOS / WSL2 Bash

```bash
cd services/fraud-ml
python3 -m venv .venv
./.venv/bin/pip install -r requirements.txt
./.venv/bin/python -m pytest

cd ../..
bash ./scripts/fraud_ml/verify_day43_fastapi.sh
```

---

## 2. Day 44 — Dataset & EDA (`< 1%` Fraud Imbalance & PR-AUC Baselines) `[Pending]`

*Commands for executing exploratory data analysis, inspecting class ratios, and verifying PR-AUC vs Accuracy baseline reports will be added here on Day 44.*

---

## 3. Day 45 — Feature Engineering (`Redis / Feast Velocity & Geo-Hop Parity`) `[Pending]`

*Commands for verifying Redis/Feast offline-to-online feature parity (`Velocity1H`, `Velocity5M`, geo-hop velocity, amount z-score) will be added here on Day 45.*

---

## 4. Day 46 — Baseline Model Training (`XGBoost Classifier & Thresholds`) `[Pending]`

*Commands for training `XGBClassifier`, recording Precision/Recall/PR-AUC metrics, and persisting model artifacts will be added here on Day 46.*

---

## 5. Day 47 — Deterministic `.onnx` Serialization & Parity Proof `[Pending]`

*Commands for exporting the XGBoost ensemble to `.onnx` and running numerical parity assertions (`max_abs_diff < 1e-5`) will be added here on Day 47.*

---

## 6. Day 48 — ONNX Runtime HTTP Scoring (`< 12ms` Local Latency SLA) `[Pending]`

*Commands for booting FastAPI with pre-warmed `onnxruntime.InferenceSession` and verifying `< 12ms` scoring latency will be added here on Day 48.*

---

## 7. Day 49 — Week 7 Buffer, Review & Readiness Audit `[Pending]`

*Week 7 spaced recall verification commands and audit CLI invocations will be added here on Day 49.*

---

## 8. Day 50 — Fallback Scoring + Go Circuit Breaker Integration `[Pending]`

*Commands for wiring `services/gateway/internal/resilience.ResilientFraudScorer` to live `services/fraud-ml` and chaos-testing pod kills will be added here on Day 50.*

---

## 9. Days 51–55 — TreeSHAP Explainability, Kafka `novaris.tx.enriched` Triage & Integration `[Pending]`

*Progressive daily sections (`Day 51` through `Day 55`) for TreeSHAP attribution checks, Kafka `novaris.tx.enriched` $\to$ `fraud_cleared` / `fraud_reviews` / `tx.declined` pipelines, and PostgreSQL `feature_snapshots` verification will be populated here day-by-day.*

---

## 10. Day 56 — Phase 4 Capstone Sign-Off (`Sub-12ms` Synthetic Load Gate) `[Pending]`

*Master end-to-end synthetic ML load scripts, `cmd/phase4audit`, cross-phase Go + Python regression runs, and Milestone sign-off commands will be finalized here on Day 56.*

---

<div align="center">

<!-- Bottom Banner -->
<p align="center">
  <img src="../../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

<p align="center">
  <strong>NOVARIS Phase 4 Fraud AI Engine Runbook • Maintained by <a href="https://github.com/charan21042005">Tokachichu Sri Charan</a></strong>
</p>

</div>
