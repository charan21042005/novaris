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
  <img src="https://img.shields.io/badge/Day_43-VERIFIED_(FastAPI_%2B_Uvicorn_%2B_Pytest_6%2F6)-00C853?style=flat-square&logo=fastapi&logoColor=white" alt="Day 43 Verified" />
  <img src="https://img.shields.io/badge/Day_44-VERIFIED_(EDA_%2B_Imbalance_%2B_PR--AUC)-00C853?style=flat-square&logo=kaggle&logoColor=white" alt="Day 44 Verified" />
  <img src="https://img.shields.io/badge/Day_45-VERIFIED_(Feast_%2B_Redis_Velocity_%2B_Geo--Hop)-00C853?style=flat-square&logo=redis&logoColor=white" alt="Day 45 Verified" />
  <img src="https://img.shields.io/badge/Day_46-VERIFIED_(XGBoost_PR--AUC_0.8452_%7C_P_0.9339)-00C853?style=flat-square&logo=xgboost&logoColor=white" alt="Day 46 Verified" />
  <img src="https://img.shields.io/badge/Day_47-VERIFIED_(ONNX_Parity_3.58e--7_%7C_2.24x)-00C853?style=flat-square&logo=onnx&logoColor=white" alt="Day 47 Verified" />
  <img src="https://img.shields.io/badge/Day_48-VERIFIED_(ORT_HTTP_P99_0.34ms_%7C_100%25_SLA)-00C853?style=flat-square&logo=fastapi&logoColor=white" alt="Day 48 Verified" />
  <img src="https://img.shields.io/badge/Day_49-VERIFIED_(Week_7_6%2F6_Audit)-00C853?style=flat-square&logo=checkbox&logoColor=white" alt="Day 49 Verified" />
  <img src="https://img.shields.io/badge/Day_50-VERIFIED_(TreeSHAP_2.75e--6_%7C_1.43ms)-00C853?style=flat-square&logo=shield&logoColor=white" alt="Day 50 Verified" />
  <img src="https://img.shields.io/badge/Day_51-VERIFIED_(Feast_0.0_Skew_%7C_4.35ms_P99)-00C853?style=flat-square&logo=python&logoColor=white" alt="Day 51 Verified" />
  <img src="https://img.shields.io/badge/Day_52-VERIFIED_(Kafka_ML_Mean_1.48ms_%7C_P99_2.74ms)-00C853?style=flat-square&logo=apachekafka&logoColor=white" alt="Day 52 Verified" />
  <img src="https://img.shields.io/badge/Day_53-VERIFIED_(CircuitBreaker_%2B_Rules_0.014ms)-00C853?style=flat-square&logo=go&logoColor=white" alt="Day 53 Verified" />
  <img src="https://img.shields.io/badge/Day_54-VERIFIED_(Blueprint_0--30%2F30--70%2F70--100_%7C_PR--AUC_0.8452)-00C853?style=flat-square&logo=scikitlearn&logoColor=white" alt="Day 54 Verified" />
  <img src="https://img.shields.io/badge/Day_55-VERIFIED_(k6_HTTP_P99_9.54ms_%7C_Go_TCP_5.83ms)-00C853?style=flat-square&logo=k6&logoColor=white" alt="Day 55 Verified" />
  <img src="https://img.shields.io/badge/Day_56-COMPLETED_(Phase_4_Capstone_%7C_71%2F71_Pytest_%7C_13%2F13_NBs)-00E676?style=flat-square&logo=target&logoColor=white" alt="Day 56 Completed" />
  <img src="https://img.shields.io/badge/Server_ASGI_P99-0.4120ms_(96.6%25_SLA_Margin)-00E5FF?style=flat-square&logo=checkmarx&logoColor=white" alt="Server ASGI P99" />
  <img src="https://img.shields.io/badge/Target-Sub--12ms_ONNX_Inference-00C853?style=flat-square&logo=speedtest&logoColor=white" alt="Target" />
  <img src="https://img.shields.io/badge/Shell-PowerShell_%26_Bash-7C4DFF?style=flat-square&logo=powershell&logoColor=white" alt="Shell" />
</p>

---

</div>

## 📌 Purpose of This Runbook

This document is the **living central command cheat sheet** for **Phase 4: Real-Time Adaptive Fraud AI Engine (`Days 43–56`)** of NOVARIS. Every command required to bootstrap `services/fraud-ml`, run `pytest` test suites, boot Uvicorn ASGI servers, probe REST & OpenAPI endpoints manually (`Invoke-RestMethod` & `curl`), verify environment overrides (`NOVARIS_FRAUD_ML_*`), build hardened Docker containers, inspect EDA/PR-AUC reports, convert XGBoost $\to$ ONNX (`< 12ms`), extract TreeSHAP attributions, and connect Day 32's Go `CircuitBreaker` lives here in copy-pasteable form for **Windows PowerShell** and **Linux/macOS/WSL2 Bash**.

> [!NOTE]
> **Progressive Maintenance Workflow:** As each day (`Day 43` $\to$ `Day 56`) is completed, its verified CLI commands, HTTP probes, and expected payloads replace that day's `[Pending]` section cleanly while preserving earlier phases' working commands.

---

## 🌐 NOVARIS Service Port & Environment Reference Matrix

| Service | Language / Stack | Default Dev Port | Verification Port | Purpose in Phase 4 Flow |
| :--- | :--- | :---: | :---: | :--- |
| **`services/gateway`** | Go 1.22+ (`net/http`) | `:8080` | `:18082` | Perimeter defense + Day 32 `ResilientFraudScorer` Circuit Breaker caller |
| **`services/fraud-ml`** | Python 3.10+ (`FastAPI` + `Uvicorn`) | `:8090` | `:18090` | Adaptive Fraud AI HTTP microservice (`/`, `/healthz`, `/ready`, `/v1/score`, `/docs`) |
| **`services/enrichment`** | Go 1.22+ (`Redis ZSET` + `Kafka`) | — | — | Hydrates `velocity_5m`, `velocity_1h` & online features (`ADR-0008`) |
| **`postgres`** | PostgreSQL 16 Alpine | `:5432` | `:5432` | Stores double-entry ledger, `fraud_reviews` & `feature_snapshots` (`Day 5` schema) |
| **`redis`** | Redis 7.2 Alpine | `:6379` | `:6379` | Sliding-window velocity ZSETs + Redlock 5-node consensus quorum |
| **`kafka`** | Apache Kafka 7.5 KRaft | `:9092` | `:9092` | Event backbone (`novaris.tx.initiated` $\to$ `novaris.tx.enriched` $\to$ verdicts) |

---

## 📑 Table of Contents

0. [Pre-Phase 4 Readiness Check (Certified Phase 1–3 Baseline)](#0-pre-phase-4-readiness-check-certified-phase-13-baseline)
1. [Day 43 — Python Service Setup (`services/fraud-ml` FastAPI + Uvicorn + Pytest) ✅](#1-day-43--python-service-setup-servicesfraud-ml-fastapi--uvicorn--pytest-)
   - 1.1 Virtual Environment & Dependency Bootstrap (`requirements.txt`)
   - 1.2 Automated `pytest` TestClient Verification (All Tests + Filtered Checks)
   - 1.3 Automated Full End-to-End Day 43 Harness (`verify_day43_fastapi.ps1` / `.sh`)
   - 1.4 Interactive Uvicorn Server Boot + Swagger UI (`/docs`) Inspection
   - 1.5 Manual Live HTTP Probe Suite (`/`, `/healthz`, `/ready`, `/v1/score` CLEARED/REVIEW/DECLINED & `422` Guard, `X-Request-ID`)
   - 1.6 Dynamic Environment Override Probes (`NOVARIS_FRAUD_ML_*` `BaseSettings`)
   - 1.7 Docker Image Build, Non-Root Verification & Container Health Probe
   - 1.8 Day 43 Troubleshooting & Quick Recovery Probes
2. [Day 44 — Dataset & EDA (`< 1%` Fraud Imbalance, Accuracy Paradox & Feature Separation) ✅](#2-day-44--dataset--eda--1-fraud-imbalance-accuracy-paradox--feature-separation-)
3. [Day 45 — Feature Engineering (`Redis / Feast Velocity & Geo-Hop Parity`) ✅](#3-day-45--feature-engineering-redis--feast-velocity--geo-hop-parity-)
   - 3.1 Install `redis-py` & Inspect `NOVARIS_FRAUD_ML_REDIS_*` Config Overrides
   - 3.2 Execute Automated Pytest Suite (`18/18 PASSED` Across Days 43–45 & Keyword Filters)
   - 3.3 Execute Day 45 Feature CLI (`app.cli_features`), Audit Reports & Open Notebook
   - 3.4 Live Docker Redis 7 Integration & `redis-cli` ZSET Inspection (`novaris:*`)
   - 3.5 Interactive Python REPL Verification (`Haversine`, `log1p Skew`, `Midnight Cos`, `Virtual Clock`, `Offline=Online`)
   - 3.6 Live FastAPI Feature Endpoints (`/v1/features/*`) & Cross-Language Go Phase 2 Parity Checks
   - 3.7 Full End-to-End Automated Day 45 Certification Runner (`verify_day45_features.ps1` / `.sh`) & Troubleshooting
4. [Day 46 — Baseline Model Training (`XGBoost Classifier & Thresholds`) ✅](#4-day-46--baseline-model-training-xgboost-classifier--thresholds-)
   - 4.1 Install `xgboost` & Inspect `NOVARIS_FRAUD_ML_XGB_*` Settings
   - 4.2 Execute Combined Pytest Suite (`22/22 PASSED`) & Day 46 Targeted Tests
   - 4.3 Train XGBoost Baseline (`app.cli_train`), Inspect Model & Reports + Open Notebook
   - 4.4 Single-Transaction Inference Timing, Threshold Sweeps & Gain Probes
   - 4.5 Full End-to-End Automated Day 46 Certification Runner (`verify_day46_baseline.ps1` / `.sh`)
5. [Day 47 — Deterministic `.onnx` Serialization & Parity Proof ✅](#5-day-47--deterministic-onnx-serialization--parity-proof-)
   - 5.1 Verify `onnx`, `onnxruntime` & `onnxmltools` + Inspect `NOVARIS_FRAUD_ML_ONNX_*` Settings
   - 5.2 Execute Combined Pytest Suite (`27/27 PASSED`) & Day 47 ONNX Targeted Tests
   - 5.3 Compile `.onnx` Artifact (`app.cli_onnx`), Verify Parity Reports & Inspect Notebook
   - 5.4 Interactive Protobuf Binary Inspection & Multi-Cutoff Parity Probes (`0.20 .. 0.90`)
6. [Day 48 — ONNX Runtime HTTP Serving (`< 12ms` Local Latency SLA) ✅](#6-day-48--onnx-runtime-http-serving--12ms-local-latency-sla-)
   - 6.1 Inspect `NOVARIS_FRAUD_ML_ONNX_*` Group G Runtime Settings & Verify Zero-XGBoost Import
   - 6.2 Execute Full Phase 4 Pytest Suite (`32/32 PASSED`) & Day 48 HTTP Serving Tests
   - 6.3 Boot Live Uvicorn Server (`:8090` / `:18090`) & Probe `/ready` + `POST /v1/score` (`CLEARED` / `DECLINED` / Real Kaggle)
   - 6.4 Measure & Record `500`-Request TCP Benchmark (`app.cli_serve_bench`) & Inspect `/v1/metrics/latency`
   - 6.5 Run Automated End-to-End Day 48 Verifier (`verify_day48_serving.ps1` / `.sh`) & Execute Notebook
   - 6.6 Pydantic `422` Guardrail Probes, Fail-Closed `503` Verification & Header Inspection
   - 6.7 Production Docker Image Build (`COPY models ./models`) & Container `HEALTHCHECK` Probe
   - 6.8 Isolated `tmp/` Benchmark Sandboxes & Day 48 Troubleshooting Playbook
7. [Day 49 — Week 7 Buffer, Review & Readiness Audit `[Pending]`](#7-day-49--week-7-buffer-review--readiness-audit-pending)
8. [Day 50 — Fallback Scoring + Go Circuit Breaker Integration `[Pending]`](#8-day-50--fallback-scoring--go-circuit-breaker-integration-pending)
9. [Days 51–55 — TreeSHAP Explainability, Kafka `novaris.tx.enriched` Triage & Integration `[Pending]`](#9-days-5155--treeshap-explainability-kafka-novaristxenriched-triage--integration-pending)
10. [Day 56 — Phase 4 Capstone Sign-Off (`Fraud AI engine complete.` | `71/71` Pytest | `5/5` Go `phase4audit`) ✅](#14-day-56--phase-4-capstone-review--e2e-sign-off-fraud-ai-engine-complete-)
11. [Day 55 — Load & Latency Testing (`Grafana k6`, Pure ASGI + `gc.freeze()`, `cmd/verifyday55`, & `c=32` Sweep) ✅](#13-day-55--load--latency-testing-grafana-k6-pure-asgi--gcfreeze-cmdverifyday55--c32-sweep-)

---

## 0. Pre-Phase 4 Readiness Check (Certified Phase 1–3 Baseline)

Before starting ML service work, verify both Python tooling and Go's certified Phase 3 Circuit Breaker / Capstone baseline remain 100% healthy.

#### Windows PowerShell:
```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris"

# 1. Confirm Python 3.10+ & pip availability
python --version
pip --version

# 2. Confirm Go Circuit Breaker shell (`Day 32`) & Phase 3 Capstone (`Day 42`) stay green
go run ./services/gateway/cmd/verifybreaker
go run ./services/gateway/cmd/phase3audit
```

#### Linux / macOS / WSL2 Bash:
```bash
python3 --version
pip3 --version
go run ./services/gateway/cmd/verifybreaker
go run ./services/gateway/cmd/phase3audit
```

---

## 1. Day 43 — Python Service Setup (`services/fraud-ml` FastAPI + Uvicorn + Pytest) ✅

### 1.1 Virtual Environment & Dependency Bootstrap (`requirements.txt`)

#### Windows PowerShell:
```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"

# 1. Create an isolated project virtual environment (.venv is gitignored automatically)
python -m venv .venv

# 2. Upgrade pip inside .venv and install pinned FastAPI/Uvicorn/Pydantic/Pytest stack
.\.venv\Scripts\python.exe -m pip install --upgrade pip
.\.venv\Scripts\pip.exe install -r requirements.txt

# 3. Inspect exact installed package versions
.\.venv\Scripts\pip.exe list
```

#### Linux / macOS / WSL2 Bash:
```bash
cd services/fraud-ml
python3 -m venv .venv
./.venv/bin/python -m pip install --upgrade pip
./.venv/bin/pip install -r requirements.txt
./.venv/bin/pip list
```

---

### 1.2 Automated `pytest` TestClient Verification (All Tests + Filtered Checks)

#### Windows PowerShell:
```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"

# 1. Run full Day 43 FastAPI + Pydantic + Lifespan test suite (`pyproject.toml` sets -v & pythonpath=.)
.\.venv\Scripts\python.exe -m pytest

# 2. Run a single targeted test by keyword (example: readiness lifespan transition check)
.\.venv\Scripts\python.exe -m pytest -k "lifespan"

# 3. Run showing stdout print diagnostics (`-s`) cleanly
.\.venv\Scripts\python.exe -m pytest -s tests/test_day43_app.py
```

#### Linux / macOS / WSL2 Bash:
```bash
cd services/fraud-ml
./.venv/bin/python -m pytest
./.venv/bin/python -m pytest -k "lifespan"
./.venv/bin/python -m pytest -s tests/test_day43_app.py
```

---

### 1.3 Automated Full End-to-End Day 43 Harness (`verify_day43_fastapi.ps1` / `.sh`)

This single command runs all 6 `pytest` checks, boots a live **Uvicorn TCP server** on `http://127.0.0.1:18090`, hits `GET /`, `GET /healthz`, `GET /ready`, `GET /openapi.json`, tests `POST /v1/score` (`CLEARED` & `DECLINED`), verifies `HTTP 422` validation blocking on negative `amount_cents`, cleanly stops Uvicorn in `finally:`, and prints `DAY_43_FASTAPI_SCAFFOLD_VERIFIED`.

#### Windows PowerShell:
```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris"
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\fraud_ml\verify_day43_fastapi.ps1
```

#### Linux / macOS / WSL2 Bash:
```bash
bash ./scripts/fraud_ml/verify_day43_fastapi.sh
```

---

### 1.4 Interactive Uvicorn Server Boot + Swagger UI (`/docs`) Inspection

Use this terminal session when exploring interactive Swagger documentation or manually hitting routes in another shell window!

#### Windows PowerShell (Terminal 1 — Server):
```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"

# Boot Uvicorn with live code hot-reload on port 8090
.\.venv\Scripts\python.exe -m uvicorn app.main:app --host 127.0.0.1 --port 8090 --reload

# Once running, open in browser:
#   Swagger UI: http://127.0.0.1:8090/docs
#   ReDoc:      http://127.0.0.1:8090/redoc
#   OpenAPI:    http://127.0.0.1:8090/openapi.json
```

#### Linux / macOS / WSL2 Bash (Terminal 1 — Server):
```bash
cd services/fraud-ml
./.venv/bin/python -m uvicorn app.main:app --host 127.0.0.1 --port 8090 --reload
```

---

### 1.5 Manual Live HTTP Probe Suite (`/`, `/healthz`, `/ready`, `/v1/score` CLEARED/REVIEW/DECLINED & `422` Guard)

Run these commands in **Terminal 2** while Terminal 1's Uvicorn server is listening on `http://127.0.0.1:8090`:

#### Windows PowerShell (Terminal 2 — Probes):
```powershell
$Base = "http://127.0.0.1:8090"

# 1. Discovery route (`GET /`) + inspect X-Request-ID & X-Process-Time-Ms telemetry headers
Invoke-WebRequest -Uri "$Base/" -Headers @{ "X-Request-ID" = "ps-probe-001" } | Select-Object StatusCode, @{n='Headers';e={$_.Headers}}, Content

# 2. Container liveness (`GET /healthz`) and readiness (`GET /ready`)
Invoke-RestMethod -Uri "$Base/healthz" -Method Get
Invoke-RestMethod -Uri "$Base/ready" -Method Get

# 3. Normal low-risk checkout -> expects CLEARED (risk_score < 70)
Invoke-RestMethod -Uri "$Base/v1/score" -Method Post -ContentType "application/json" -Body '{
  "transaction_id": "tx-manual-clear-01",
  "account_id": "c0000000-0000-0000-0000-000000000001",
  "amount_cents": 2500,
  "velocity_5m": 1,
  "velocity_1h": 3,
  "device_trust": "trusted"
}'

# 4. Elevated burst + $6,000 transaction -> expects REVIEW (70 <= risk_score < 90)
Invoke-RestMethod -Uri "$Base/v1/score" -Method Post -ContentType "application/json" -Body '{
  "transaction_id": "tx-manual-review-02",
  "account_id": "c0000000-0000-0000-0000-000000000001",
  "amount_cents": 600000,
  "velocity_5m": 10,
  "velocity_1h": 14,
  "device_trust": "trusted"
}'

# 5. Massive $15,000 spike + untrusted emulator -> expects DECLINED (risk_score >= 90)
Invoke-RestMethod -Uri "$Base/v1/score" -Method Post -ContentType "application/json" -Body '{
  "transaction_id": "tx-manual-decline-03",
  "account_id": "c0000000-0000-0000-0000-000000000001",
  "amount_cents": 1500000,
  "velocity_5m": 20,
  "velocity_1h": 45,
  "device_trust": "emulator"
}'

# 6. Negative transfer amount -> confirms Pydantic blocks with HTTP 422 Unprocessable Entity
try {
  Invoke-RestMethod -Uri "$Base/v1/score" -Method Post -ContentType "application/json" -Body '{"transaction_id":"tx-bad","account_id":"a1","amount_cents":-100}'
} catch {
  Write-Host ("Caught expected validation status: HTTP " + $_.Exception.Response.StatusCode.value__)
}
```

#### Linux / macOS / WSL2 Bash (`curl` Terminal 2 — Probes):
```bash
BASE="http://127.0.0.1:8090"

# 1. Discovery + headers
curl -i -H "X-Request-ID: bash-probe-001" "$BASE/"

# 2. Liveness & Readiness
curl -sS "$BASE/healthz" && echo ""
curl -sS "$BASE/ready" && echo ""

# 3. CLEARED verdict
curl -sS -X POST "$BASE/v1/score" -H "Content-Type: application/json" \
  -d '{"transaction_id":"tx-clear-01","account_id":"c0000000-0000-0000-0000-000000000001","amount_cents":2500,"velocity_5m":1,"velocity_1h":3}' && echo ""

# 4. REVIEW verdict
curl -sS -X POST "$BASE/v1/score" -H "Content-Type: application/json" \
  -d '{"transaction_id":"tx-review-02","account_id":"c0000000-0000-0000-0000-000000000001","amount_cents":600000,"velocity_5m":10,"velocity_1h":14}' && echo ""

# 5. DECLINED verdict
curl -sS -X POST "$BASE/v1/score" -H "Content-Type: application/json" \
  -d '{"transaction_id":"tx-decline-03","account_id":"c0000000-0000-0000-0000-000000000001","amount_cents":1500000,"velocity_5m":20,"velocity_1h":45,"device_trust":"emulator"}' && echo ""

# 6. Confirm HTTP 422 Unprocessable Entity on invalid amount_cents <= 0
curl -sS -o /dev/null -w "HTTP Status: %{http_code}\n" -X POST "$BASE/v1/score" \
  -H "Content-Type: application/json" \
  -d '{"transaction_id":"tx-bad","account_id":"a1","amount_cents":-100}'
```

---

### 1.6 Dynamic Environment Override Probes (`NOVARIS_FRAUD_ML_*` `BaseSettings`)

Verify 12-Factor config overrides work cleanly without touching source code:

#### Windows PowerShell:
```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"
$env:NOVARIS_FRAUD_ML_ENVIRONMENT = "staging"
$env:NOVARIS_FRAUD_ML_PORT = "18091"
$env:NOVARIS_FRAUD_ML_INFERENCE_SLA_MS = "10.5"
.\.venv\Scripts\python.exe -c "from app.config import Settings; s = Settings(); print(s.model_dump())"
Remove-Item Env:NOVARIS_FRAUD_ML_ENVIRONMENT, Env:NOVARIS_FRAUD_ML_PORT, Env:NOVARIS_FRAUD_ML_INFERENCE_SLA_MS -ErrorAction SilentlyContinue
```

---

### 1.7 Docker Image Build, Non-Root Verification & Container Health Probe

When Docker Desktop / Docker Engine is running, verify [`services/fraud-ml/Dockerfile`](../../../services/fraud-ml/Dockerfile):

```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"

# 1. Build slim unprivileged runtime image
docker build -t novaris-fraud-ml:day43 .

# 2. Boot detached container exposing port 8090
docker run -d --name novaris-fraud-ml-day43 -p 8090:8090 novaris-fraud-ml:day43

# 3. Verify non-root runtime user (`novaris`) and live container /ready response
docker exec novaris-fraud-ml-day43 id
Invoke-RestMethod -Uri "http://127.0.0.1:8090/ready"

# 4. Inspect container logs & clean teardown
docker logs novaris-fraud-ml-day43
docker rm -f novaris-fraud-ml-day43
```

---

### 1.8 Day 43 Troubleshooting & Quick Recovery Probes

```powershell
# Check if anything already occupies port 8090 or 18090 on Windows
Get-NetTCPConnection -LocalPort 8090, 18090 -ErrorAction SilentlyContinue | Select-Object LocalAddress, LocalPort, State, OwningProcess

# Clean untracked pytest cache locally if needed
Remove-Item -Recurse -Force "services\fraud-ml\.pytest_cache" -ErrorAction SilentlyContinue
```

---

## 2. Day 44 — Dataset & EDA (`< 1%` Fraud Imbalance, Accuracy Paradox & Feature Separation) ✅

### 2.1 Install Dependencies & Execute Automated Pytest Checks (`12/12 PASSED`)

#### Windows PowerShell:
```powershell
# 1. Install Day 44 tabular dependencies (`numpy`, `pandas`, `scikit-learn`) into `.venv`
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"
.\.venv\Scripts\pip.exe install -r requirements.txt

# 2. Run ALL Days 43 + 44 pytest tests (`12/12 PASSED`) or filter Day 44 EDA only (`6/6 PASSED`)
.\.venv\Scripts\python.exe -m pytest
.\.venv\Scripts\python.exe -m pytest -k "day44"
.\.venv\Scripts\python.exe -m pytest -k "accuracy_paradox or severe_class_imbalance" -s
```

#### Linux / macOS / WSL2 Bash:
```bash
cd services/fraud-ml
./.venv/bin/pip install -r requirements.txt
./.venv/bin/python -m pytest
./.venv/bin/python -m pytest -k "day44"
```

---

### 2.2 Execute Modular Production EDA CLI (`app.cli_eda`) & Inspect Reports

#### Windows PowerShell:
```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"

# 1. Run Day 44 EDA (auto-detects genuine `services\fraud-ml\data\creditcard.csv`: 284,807 rows)
.\.venv\Scripts\python.exe -m app.cli_eda

# 2. Emit pure machine-readable JSON telemetry directly to stdout (for CI scripting)
.\.venv\Scripts\python.exe -m app.cli_eda --json

# 3. Inspect generated Markdown report & parsed JSON summary keys in PowerShell
Get-Content .\reports\day44_eda_report.md
(Get-Content .\reports\day44_eda_summary.json -Raw | ConvertFrom-Json).imbalance
(Get-Content .\reports\day44_eda_summary.json -Raw | ConvertFrom-Json).accuracy_paradox

# 4. Open companion interactive Jupyter walkthrough notebook (`services\fraud-ml\notebooks\day44_fraud_eda.ipynb`)
code .\notebooks\day44_fraud_eda.ipynb
```

#### Linux / macOS / WSL2 Bash:
```bash
cd services/fraud-ml
./.venv/bin/python -m app.cli_eda --rows 28480
./.venv/bin/python -m app.cli_eda --json | head -n 40
cat ./reports/day44_eda_report.md
```

---

### 2.3 Real Kaggle `creditcard.csv` Drop-In Execution (`mlg-ulb/creditcardfraud`)

Whenever you download the real ~150 MB `creditcard.csv` from Kaggle, run Day 44 EDA against all 284,807 genuine transactions without editing a single line of code:

#### Windows PowerShell:
```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"

# Option A: Pass explicit --csv path directly
.\.venv\Scripts\python.exe -m app.cli_eda --csv "C:\path\to\creditcard.csv"

# Option B: Export NOVARIS_FRAUD_DATASET_PATH environment override (picked up automatically!)
$env:NOVARIS_FRAUD_DATASET_PATH = "C:\path\to\creditcard.csv"
.\.venv\Scripts\python.exe -m app.cli_eda
Remove-Item Env:NOVARIS_FRAUD_DATASET_PATH -ErrorAction SilentlyContinue
```

#### Linux / macOS / WSL2 Bash:
```bash
cd services/fraud-ml
./.venv/bin/python -m app.cli_eda --csv ./data/creditcard.csv
```

---

### 2.4 Diagnostic & Schema Guard Interactive Probes (One-Liners)

#### Windows PowerShell:
```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"

# 1. Verify validate_kaggle_schema fails loudly if any column (e.g., `Amount`) is missing
.\.venv\Scripts\python.exe -c "from app.eda import generate_synthetic_kaggle_sample, validate_kaggle_schema; df = generate_synthetic_kaggle_sample(1500); validate_kaggle_schema(df.drop(columns=['Amount']))"

# 2. Print top 5 fraud-discriminating signals & |Cohen's d| live without touching files on disk
.\.venv\Scripts\python.exe -c "from app.eda import run_full_eda; r = run_full_eda(synthetic_rows=10000); print([(f.feature, f.cohens_d) for f in r.top_discriminating_features[:5]])"
```

---

### 2.5 Full End-to-End Automated Day 44 Verification Runner (`verify_day44_eda`)

#### Windows PowerShell:
```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris"
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\fraud_ml\verify_day44_eda.ps1
```

#### Linux / macOS / WSL2 Bash:
```bash
bash ./scripts/fraud_ml/verify_day44_eda.sh
```

---

## 3. Day 45 — Feature Engineering (`Redis / Feast Velocity & Geo-Hop Parity`) ✅

### 3.1 Install `redis-py` & Inspect `NOVARIS_FRAUD_ML_REDIS_*` Config Overrides

#### Windows PowerShell:
```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"

# 1. Install Day 45 Redis Online Feature Store dependency (`redis>=5.0.0,<6.0.0`)
.\.venv\Scripts\pip.exe install -r requirements.txt

# 2. Verify active Redis / Feast / Velocity / Geo-Hop settings & dynamic ENV override
.\.venv\Scripts\python.exe -c "from app.config import Settings; print(Settings().model_dump())"
$env:NOVARIS_FRAUD_ML_VELOCITY_SPIKE_THRESHOLD = "15"
.\.venv\Scripts\python.exe -c "from app.config import Settings; print('Spike Threshold:', Settings().velocity_spike_threshold)"
Remove-Item Env:NOVARIS_FRAUD_ML_VELOCITY_SPIKE_THRESHOLD -ErrorAction SilentlyContinue
```

#### Linux / macOS / WSL2 Bash:
```bash
cd services/fraud-ml
./.venv/bin/pip install -r requirements.txt
NOVARIS_FRAUD_ML_VELOCITY_SPIKE_THRESHOLD=15 ./.venv/bin/python -c "from app.config import Settings; print(Settings().model_dump())"
```

---

### 3.2 Execute Automated Pytest Suite (`18/18 PASSED` Across Days 43–45 & Keyword Filters)

#### Windows PowerShell:
```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"

# 1. Run ALL Phase 4 tests cleanly (6 Day 43 + 6 Day 44 + 6 Day 45 = 18/18 PASSED)
.\.venv\Scripts\python.exe -m pytest -v

# 2. Run Day 45 feature engineering & Redis ZSET tests only (6/6 PASSED in < 4s)
.\.venv\Scripts\python.exe -m pytest -k "day45" -v

# 3. Inspect single scenario verbosely (`-s` shows stdout print traces)
.\.venv\Scripts\python.exe -m pytest -k "haversine or fallback" -s -v
```

#### Linux / macOS / WSL2 Bash:
```bash
cd services/fraud-ml
./.venv/bin/python -m pytest -v
./.venv/bin/python -m pytest -k "day45" -v
```

---

### 3.3 Execute Day 45 Feature CLI (`app.cli_features`), Audit Reports & Open Notebook

#### Windows PowerShell:
```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"

# 1. Execute Day 45 pipeline on real Kaggle CSV (`284,807 -> 283,726` dedup) + Redis simulations
.\.venv\Scripts\python.exe -m app.cli_features

# 2. Emit full machine-readable JSON manifest (`schema_sha256`, Feast views, skew & Redis metrics)
.\.venv\Scripts\python.exe -m app.cli_features --json

# 3. Inspect exported Markdown & JSON artifacts in PowerShell
Get-Content .\reports\day45_feature_report.md
(Get-Content .\reports\day45_feature_manifest.json -Raw | ConvertFrom-Json).kaggle_feature_engineering
(Get-Content .\reports\day45_feature_manifest.json -Raw | ConvertFrom-Json).offline_online_parity

# 4. Open interactive Jupyter companion notebook (`services\fraud-ml\notebooks\day45_feature_engineering.ipynb`)
code .\notebooks\day45_feature_engineering.ipynb
```

#### Linux / macOS / WSL2 Bash:
```bash
cd services/fraud-ml
./.venv/bin/python -m app.cli_features
./.venv/bin/python -m app.cli_features --json | head -n 50
cat ./reports/day45_feature_report.md
```

---

### 3.4 Live Docker Redis 7 Integration & `redis-cli` ZSET Inspection (`novaris:*`)

When Docker Desktop / Docker Engine is running (`deployments/docker-compose.yml`), test Python & Go reading the **exact same live Redis ZSET key**:

```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris"

# 1. Start Redis 7 container cleanly on localhost:6379
docker compose -f .\deployments\docker-compose.yml up -d redis
docker exec novaris-redis redis-cli PING

# 2. Seed a Go-format ZSET transaction directly from Python into live Redis
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"
.\.venv\Scripts\python.exe -c "from app.feature_store import create_redis_backend, NovarisOnlineFeatureStore, OnlineEntityKeys; b = create_redis_backend(prefer_live=True); s = NovarisOnlineFeatureStore(b); print('Backend:', b.backend_name); s.record_transaction_event('acct-live-cli', 'tx-cli-01', 4900, lat=40.7128, lon=-74.0060); print('5m count:', s.get_online_features(OnlineEntityKeys('acct-live-cli'), 5000).tx_count_5m)"

# 3. Inspect exact Go/Python shared Sorted Set & TTL natively inside Redis container
docker exec novaris-redis redis-cli ZRANGE "novaris:velocity:acct-live-cli" 0 -1 WITHSCORES
docker exec novaris-redis redis-cli TTL "novaris:velocity:acct-live-cli"
docker exec novaris-redis redis-cli DEL "novaris:velocity:acct-live-cli" "novaris:geo:payer:acct-live-cli"
```

---

### 3.5 Interactive Python REPL Verification (`Haversine`, `log1p Skew`, `Midnight Cos`, `Virtual Clock`, `Offline=Online`)

```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"

# 1. Print canonical SHA-256 feature contract digest & 4 Feast Feature Views
.\.venv\Scripts\python.exe -c "from app.features import schema_fingerprint, FINALIZED_FEAST_VIEWS; print('SHA256:', schema_fingerprint()); [print(v.name, '->', v.redis_key_pattern) for v in FINALIZED_FEAST_VIEWS]"

# 2. Prove bit-exact Offline Batch == Online Single-Row equality (`max_abs_diff = 0.0`) on real Kaggle rows
.\.venv\Scripts\python.exe -c "import pandas as pd; from app.features import verify_offline_online_parity; df = pd.read_csv('data/creditcard.csv').head(2000); print(verify_offline_online_parity(df))"

# 3. Verify NYC -> London Haversine distance (~5,570.23 km) & impossible travel trigger
.\.venv\Scripts\python.exe -c "from app.features import haversine_distance_km, compute_geo_hop_signals; print('km:', round(haversine_distance_km(40.7128, -74.0060, 51.5074, -0.1278), 2)); print(compute_geo_hop_signals(40.7128, -74.0060, 0, 51.5074, -0.1278, 600_000))"

# 4. Simulate 10 burst swipes -> +301s virtual clock expiry (`5m -> 0`, `1h -> 10`) in < 1ms
.\.venv\Scripts\python.exe -c "from app.feature_store import InMemoryRedisBackend, NovarisOnlineFeatureStore, OnlineEntityKeys; r = InMemoryRedisBackend(1_700_000_000_000); s = NovarisOnlineFeatureStore(r); [s.record_transaction_event('a', f'p{i}', 1000) for i in range(10)]; print('Burst 5m:', s.get_online_features(OnlineEntityKeys('a'), 1000).tx_count_5m); r.advance_ms(301_000); v = s.get_online_features(OnlineEntityKeys('a'), 1000); print('After +301s 5m/1h:', v.tx_count_5m, v.tx_count_1h)"
```

---

### 3.6 Live FastAPI Feature Endpoints (`/v1/features/*`) & Cross-Language Go Phase 2 Parity Checks

#### Windows PowerShell:
```powershell
# Terminal 1: Start live FastAPI Uvicorn server on port 8090
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"
.\.venv\Scripts\python.exe -m uvicorn app.main:app --host 127.0.0.1 --port 8090

# Terminal 2: Probe Day 45 Feature HTTP Contracts + Write-Through ZSET Observation
Invoke-RestMethod -Uri "http://127.0.0.1:8090/v1/features/schema" | ConvertTo-Json -Depth 4
$featReq = '{"transaction_id":"tx-d45-1","account_id":"acct-alice","amount_cents":25000,"ip_latitude":40.7128,"ip_longitude":-74.0060}'
Invoke-RestMethod -Uri "http://127.0.0.1:8090/v1/features/extract" -Method Post -ContentType "application/json" -Body $featReq | ConvertTo-Json
Invoke-RestMethod -Uri "http://127.0.0.1:8090/v1/features/acct-alice" | ConvertTo-Json

# Cross-check Go Phase 2 Feature Enrichment & Velocity Contracts remain 100% green
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris"
go run ./services/gateway/cmd/verifyenrichment
go run ./services/gateway/cmd/verifyvelocity
```

#### Linux / macOS / WSL2 Bash:
```bash
curl -s http://127.0.0.1:8090/v1/features/schema | jq .
curl -s -X POST http://127.0.0.1:8090/v1/features/extract -H "Content-Type: application/json" -d '{"transaction_id":"tx-d45-1","account_id":"acct-alice","amount_cents":25000}' | jq .
go run ./services/gateway/cmd/verifyenrichment
```

---

### 3.7 Full End-to-End Automated Day 45 Certification Runner (`verify_day45_features.ps1` / `.sh`) & Troubleshooting

#### Windows PowerShell:
```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris"
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\fraud_ml\verify_day45_features.ps1
```

#### Linux / macOS / WSL2 Bash:
```bash
bash ./scripts/fraud_ml/verify_day45_features.sh
```

> [!TIP]
> **Quick Troubleshooting:** If `LiveRedisBackend` returns `in-memory` when running CLI probes locally, ensure Redis 7 is running (`docker compose -f deployments/docker-compose.yml up -d redis`) or pass explicit `NOVARIS_FRAUD_ML_REDIS_URL="redis://localhost:6379/0"`. The `ADR-0008` fallback keeps all FastAPI & test endpoints operational even when Redis is offline!

---

## 4. Day 46 — Baseline Model Training (`XGBoost Classifier & Thresholds`) ✅

### 4.1 Install `xgboost` & Inspect `NOVARIS_FRAUD_ML_XGB_*` Hyperparameter Settings

#### Windows PowerShell:
```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"
.\.venv\Scripts\pip.exe install -r requirements.txt
.\.venv\Scripts\python.exe -c "import xgboost; from app.config import Settings; s=Settings(); print(f'XGB={xgboost.__version__} | model={s.xgb_model_path} | n={s.xgb_n_estimators} | depth={s.xgb_max_depth} | lr={s.xgb_learning_rate}')"
```

#### Linux / macOS / WSL2 Bash:
```bash
cd services/fraud-ml
./.venv/bin/pip install -r requirements.txt
./.venv/bin/python -c "import xgboost; from app.config import Settings; s=Settings(); print(f'XGB={xgboost.__version__} | model={s.xgb_model_path} | n={s.xgb_n_estimators} | depth={s.xgb_max_depth} | lr={s.xgb_learning_rate}')"
```

*Expected output:* `XGB=2.1.4 | model=models/xgb_fraud_baseline_v1.json | n=100 | depth=5 | lr=0.1`

---

### 4.2 Execute Combined Pytest Suite (`22/22 PASSED`) & Day 46 Targeted Tests

#### Windows PowerShell:
```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"

# Full Phase 4 regression suite (`Days 43-46`: 22/22 PASSED)
.\.venv\Scripts\python.exe -m pytest -v

# Day 46 XGBoost baseline suite only (`4/4 PASSED`)
.\.venv\Scripts\python.exe -m pytest -k "day46" -v
```

#### Linux / macOS / WSL2 Bash:
```bash
cd services/fraud-ml
./.venv/bin/python -m pytest -v
./.venv/bin/python -m pytest -k "day46" -v
```

---

### 4.3 Train XGBoost Baseline (`app.cli_train`), Inspect JSON/MD Reports & Open Companion Notebook

#### Windows PowerShell:
```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"

# Train on real `data\creditcard.csv` (283,726 dedup rows) & persist weights + metrics
.\.venv\Scripts\python.exe -m app.cli_train
.\.venv\Scripts\python.exe -m app.cli_train --json

# Inspect saved JSON metrics, Top-10 Gain rankings & SHA-256 sidecar metadata
(Get-Content .\reports\day46_xgb_baseline_metrics.json -Raw | ConvertFrom-Json).xgb_default_baseline
(Get-Content .\reports\day46_xgb_baseline_metrics.json -Raw | ConvertFrom-Json).top_gain_features | Format-Table
Get-Content .\models\xgb_fraud_baseline_v1.meta.json

# Open companion interactive notebook walkthrough (`day46_xgboost_baseline.ipynb`)
code .\notebooks\day46_xgboost_baseline.ipynb
```

#### Linux / macOS / WSL2 Bash:
```bash
cd services/fraud-ml
./.venv/bin/python -m app.cli_train
./.venv/bin/python -m app.cli_train --json | jq .xgb_default_baseline
cat models/xgb_fraud_baseline_v1.meta.json
```

*Expected CLI summary:* `XGB Default : P=0.9339 R=0.7958 F1=0.8593 ROC=0.9825 PR-AUC=0.8452 FP=8 TP=113` | `Outcome Gate : Precision/recall/AUC baseline recorded.`

---

### 4.4 Single-Transaction Inference Timing, Generalization Gap & Raw Booster JSON Probes

```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"

# 1. Single-row XGBoost warm inference timing
@'
import time, numpy as np, pandas as pd
from pathlib import Path
from app.features import KAGGLE_MODEL_FEATURE_ORDER, engineer_tabular_features_batch
from app.train_baseline import load_xgb_baseline_model
m = load_xgb_baseline_model(Path('models/xgb_fraud_baseline_v1.json'))
row = engineer_tabular_features_batch(pd.read_csv('data/creditcard.csv', nrows=5)).iloc[[0]][list(KAGGLE_MODEL_FEATURE_ORDER)].astype(np.float64)
t0 = time.perf_counter_ns()
p = float(m.predict_proba(row)[0, 1])
print(f"Single-row XGB prob={p:.6f} | elapsed={(time.perf_counter_ns()-t0)/1e6:.3f} ms")
'@ | .\.venv\Scripts\python.exe -

# 2. Verify Tree #0 root split & feature SHA-256 contract lock cleanly
.\.venv\Scripts\python.exe -c "import json; from pathlib import Path; from app.features import schema_fingerprint; meta=json.loads(Path('models/xgb_fraud_baseline_v1.meta.json').read_text()); raw=json.loads(Path('models/xgb_fraud_baseline_v1.json').read_text()); assert meta['schema_sha256']==schema_fingerprint(); print('Trees:', len(raw['learner']['gradient_booster']['model']['trees']), '| SHA:', meta['schema_sha256'][:16])"
```

---

### 4.5 Full End-to-End Automated Day 46 Certification Runner (`verify_day46_baseline.ps1` / `.sh`) & Troubleshooting

#### Windows PowerShell:
```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris"
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\fraud_ml\verify_day46_baseline.ps1
```

#### Linux / macOS / WSL2 Bash:
```bash
bash ./scripts/fraud_ml/verify_day46_baseline.sh
```

> [!TIP]
> **Quick Troubleshooting:** If running `python -m app.cli_train` inside a clean clone without Kaggle's `data/creditcard.csv`, it falls back automatically to deterministic synthetic transactions (`28,480` rows) unless `--csv path/to/creditcard.csv` is passed explicitly. Always inspect the `Dataset Source` line in CLI output (`kaggle-csv:creditcard.csv` vs `synthetic-fallback`) before logging production benchmark baselines!

---

## 5. Day 47 — Deterministic `.onnx` Serialization & Parity Proof ✅

### 5.1 Verify `onnx`, `onnxruntime` & `onnxmltools` + Inspect `NOVARIS_FRAUD_ML_ONNX_*` Settings

#### Windows PowerShell:
```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"
.\.venv\Scripts\pip.exe install -r requirements.txt
.\.venv\Scripts\python.exe -c "import onnx, onnxruntime as ort, onnxmltools; from app.config import Settings; s=Settings(); print(f'onnx={onnx.__version__} ort={ort.__version__} path={s.onnx_model_path} opset={s.onnx_target_opset} atol={s.onnx_parity_atol}')"
```

#### Linux / macOS / WSL2 Bash:
```bash
cd services/fraud-ml
./.venv/bin/pip install -r requirements.txt
./.venv/bin/python -c "import onnx, onnxruntime as ort, onnxmltools; from app.config import Settings; s=Settings(); print(f'onnx={onnx.__version__} ort={ort.__version__} path={s.onnx_model_path} opset={s.onnx_target_opset} atol={s.onnx_parity_atol}')"
```

*Expected output:* `onnx=1.23.2 ort=1.23.2 path=models/xgb_fraud_baseline_v1.onnx opset=15 atol=1e-05`

---

### 5.2 Execute Combined Pytest Suite (`27/27 PASSED`) & Day 47 ONNX Targeted Tests

#### Windows PowerShell:
```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"

# Full Phase 4 regression suite (`Days 43-47`: 27/27 PASSED)
.\.venv\Scripts\python.exe -m pytest -v

# Day 47 ONNX export, parity & standalone ORT suite only (`5/5 PASSED`)
.\.venv\Scripts\python.exe -m pytest -k "day47" -v
```

#### Linux / macOS / WSL2 Bash:
```bash
cd services/fraud-ml
./.venv/bin/python -m pytest -v
./.venv/bin/python -m pytest -k "day47" -v
```

---

### 5.3 Compile `.onnx` Artifact (`app.cli_onnx`), Verify Parity Reports & Inspect Notebook

#### Windows PowerShell:
```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"

# Export XGBoost -> .onnx, prove <= 1e-5 parity across 85,118 holdout txns & generate reports
.\.venv\Scripts\python.exe -m app.cli_onnx
.\.venv\Scripts\python.exe -m app.cli_onnx --json

# Inspect compiled ONNX parity metrics, sidecar metadata & interactive notebook
(Get-Content .\reports\day47_onnx_parity_metrics.json -Raw | ConvertFrom-Json).parity
(Get-Content .\reports\day47_onnx_parity_metrics.json -Raw | ConvertFrom-Json).latency
Get-Content .\models\xgb_fraud_baseline_v1.onnx.meta.json
code .\notebooks\day47_onnx_export_parity.ipynb
```

#### Linux / macOS / WSL2 Bash:
```bash
cd services/fraud-ml
./.venv/bin/python -m app.cli_onnx
./.venv/bin/python -m app.cli_onnx --json | jq '.parity, .latency'
cat models/xgb_fraud_baseline_v1.onnx.meta.json
```

*Expected CLI summary:* `Max Abs Prob Diff: 3.57627869e-07 (Tolerance <= 1.0e-05) -> PASS` | `Label Agreement: 100.0000% (Mismatches=0)` | `Outcome Gate: ONNX model loads and predicts correctly.`

---

### 5.4 Standalone Zero-XGBoost C++ `onnxruntime` Probe & Protobuf Metadata Audit

```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"

# Prove compiled .onnx runs completely outside Python XGBoost & inspect stamped Protobuf props
@'
import time, onnx, numpy as np
from pathlib import Path
from app.onnx_export import load_onnx_session, predict_proba_onnx

m = onnx.load("models/xgb_fraud_baseline_v1.onnx")
onnx.checker.check_model(m)
print("Props :", {p.key: p.value for p in m.metadata_props})
print("Nodes :", [n.op_type for n in m.graph.node])

sess = load_onnx_session(Path("models/xgb_fraud_baseline_v1.onnx"), intra_op_threads=1)
x32 = np.zeros((1, 37), dtype=np.float32)
t0 = time.perf_counter_ns()
lbl, prob = predict_proba_onnx(sess, x32)
print(f"Zero-row ORT label={int(lbl[0])}, prob={float(prob[0]):.6f}, latency={(time.perf_counter_ns()-t0)/1e6:.4f} ms")
'@ | .\.venv\Scripts\python.exe -
```

---

### 5.5 Full End-to-End Automated Day 47 Certification Runner (`verify_day47_onnx.ps1` / `.sh`) & Troubleshooting

#### Windows PowerShell:
```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris"
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\fraud_ml\verify_day47_onnx.ps1
```

#### Linux / macOS / WSL2 Bash:
```bash
bash ./scripts/fraud_ml/verify_day47_onnx.sh
```

> [!TIP]
> **Quick Troubleshooting (`XGBoost feature_names` & `target_opset`):** `onnxmltools` requires positional feature names (`f0..f36`) and an integer `target_opset=15` (`dict` opset triggers a `TypeError` in `onnxmltools 1.16.0`). Use `app.onnx_export.convert_xgb_to_onnx_model()` which clones raw booster JSON safely without touching your original Day 46 model weights!

---

### 5.6 Custom Isolated Parity Flags & Multi-Cutoff Consistency Probe

```powershell
# Isolated export probe into tmp folder without touching models/ or reports/
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"
.\.venv\Scripts\python.exe -m app.cli_onnx --rows 5000 --seed 99 --onnx-out .\tmp\exp.onnx --out-dir .\tmp\reports --json

# Compare predictions at ALL FOUR ADR-0011 thresholds (0.20, 0.50, 0.70, 0.90) on holdout sample
@'
import numpy as np, pandas as pd
from pathlib import Path
from app.features import KAGGLE_MODEL_FEATURE_ORDER, engineer_tabular_features_batch
from app.train_baseline import load_xgb_baseline_model
from app.onnx_export import load_onnx_session, predict_proba_onnx

df = engineer_tabular_features_batch(pd.read_csv('data/creditcard.csv', nrows=2000), deduplicate=True)
X = df[list(KAGGLE_MODEL_FEATURE_ORDER)].astype(np.float64)
p_x = load_xgb_baseline_model(Path('models/xgb_fraud_baseline_v1.json')).predict_proba(X)[:, 1]
_, p_o = predict_proba_onnx(load_onnx_session(Path('models/xgb_fraud_baseline_v1.onnx')), X)
for thr in [0.20, 0.50, 0.70, 0.90]:
    flips = int(np.sum((p_x >= thr) != (p_o >= thr)))
    print(f"thr={thr:.2f} -> flips={flips}, max_diff={np.max(np.abs(p_x - p_o)):.3e}")
'@ | .\.venv\Scripts\python.exe -
```

```bash
# Linux / macOS / WSL2 clean tmp parity check without mutating models/
cd services/fraud-ml
./.venv/bin/python -m app.cli_onnx --rows 5000 --seed 99 --onnx-out /tmp/exp.onnx --out-dir /tmp/reports --json | jq '.parity'
```

---

## 6. Day 48 — ONNX Runtime HTTP Serving (`< 12ms` Local Latency SLA) ✅

### 6.1 Inspect `NOVARIS_FRAUD_ML_ONNX_*` Group G Runtime Settings & Verify Zero-XGBoost Import

#### Windows PowerShell:
```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"
.\.venv\Scripts\python.exe -c "import sys; from app.config import Settings; from app.onnx_serving import load_verified_onnx_engine; s=Settings(); eng=load_verified_onnx_engine(s); print(f'mode={s.model_mode} threads={s.onnx_intra_op_threads} warmups={eng.warmup_iterations} cold_ms={eng.cold_load_ms} xgb_loaded={\"xgboost\" in sys.modules}')"
```

#### Linux / macOS / WSL2 Bash:
```bash
cd services/fraud-ml
./.venv/bin/python -c "import sys; from app.config import Settings; from app.onnx_serving import load_verified_onnx_engine; s=Settings(); eng=load_verified_onnx_engine(s); print(f'mode={s.model_mode} threads={s.onnx_intra_op_threads} warmups={eng.warmup_iterations} cold_ms={eng.cold_load_ms} xgb_loaded={\"xgboost\" in sys.modules}')"
```

---

### 6.2 Execute Full Phase 4 Pytest Suite (`32/32 PASSED`) & Day 48 HTTP Serving Tests

#### Windows PowerShell:
```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"

# Run full Phase 4 regression suite (`Days 43-48`: 32/32 PASSED)
.\.venv\Scripts\python.exe -m pytest -v

# Run Day 48 HTTP Serving & SHA-256 tamper guard tests only (`5/5 PASSED`)
.\.venv\Scripts\python.exe -m pytest -k "day48" -v
```

#### Linux / macOS / WSL2 Bash:
```bash
cd services/fraud-ml
./.venv/bin/python -m pytest -v
./.venv/bin/python -m pytest -k "day48" -v
```

---

### 6.3 Boot Live Uvicorn Server (`:8090` / `:18090`) & Probe `/ready` + `POST /v1/score` (`CLEARED` / `DECLINED` / Real Kaggle)

#### Windows PowerShell:
```powershell
# Terminal 1: Boot live FastAPI worker with pre-warmed C++ ONNX session
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"
.\.venv\Scripts\python.exe -m uvicorn app.main:app --host 127.0.0.1 --port 8090

# Terminal 2: Probe SHA-256 locked /ready & score real Go Gateway transactions
Invoke-RestMethod -Uri "http://127.0.0.1:8090/ready" -Method Get

$clearedBody = @{ transaction_id="tx-probe-low"; account_id="acct-1"; amount_cents=4500; velocity_5m=1; velocity_1h=2; device_trust="trusted" } | ConvertTo-Json
Invoke-RestMethod -Uri "http://127.0.0.1:8090/v1/score" -Method Post -ContentType "application/json" -Body $clearedBody

$declinedBody = @{ transaction_id="tx-probe-high"; account_id="acct-1"; amount_cents=1500000; velocity_5m=20; velocity_1h=45; device_trust="emulator" } | ConvertTo-Json
Invoke-RestMethod -Uri "http://127.0.0.1:8090/v1/score" -Method Post -ContentType "application/json" -Body $declinedBody

# Inspect live bounded percentile metrics (`inference_p50_ms`, `inference_p99_ms`, `sla_compliance_rate`)
Invoke-RestMethod -Uri "http://127.0.0.1:8090/v1/metrics/latency" -Method Get
```

#### Linux / macOS / WSL2 Bash:
```bash
curl -s http://127.0.0.1:8090/ready | jq .
curl -s -X POST http://127.0.0.1:8090/v1/score \
  -H "Content-Type: application/json" \
  -d '{"transaction_id":"tx-probe-low","account_id":"acct-1","amount_cents":4500,"velocity_5m":1,"velocity_1h":2,"device_trust":"trusted"}' | jq .
curl -s http://127.0.0.1:8090/v1/metrics/latency | jq .
```

---

### 6.4 Measure & Record `500`-Request TCP Benchmark (`app.cli_serve_bench`) & Inspect Reports

#### Windows PowerShell:
```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"

# Against running Uvicorn server (TCP keep-alive) or standalone in-process ASGI (`omit --url`)
.\.venv\Scripts\python.exe -m app.cli_serve_bench --requests 500 --url http://127.0.0.1:8090
.\.venv\Scripts\python.exe -m app.cli_serve_bench --requests 500 --json

# Inspect generated JSON metrics & inspect interactive companion notebook
Get-Content .\reports\day48_onnx_serving_metrics.json
code .\notebooks\day48_onnx_http_serving.ipynb
```

---

### 6.5 Run Automated End-to-End Day 48 Verifier (`verify_day48_serving.ps1` / `.sh`)

#### Windows PowerShell:
```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris"
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\fraud_ml\verify_day48_serving.ps1
```

#### Linux / macOS / WSL2 Bash:
```bash
bash ./scripts/fraud_ml/verify_day48_serving.sh
```

*Expected verification stamp:* `STATUS: DAY_48_ONNX_HTTP_SERVING_VERIFIED (Inference latency measured.)`

---

### 6.6 Pydantic `422` Guardrail Probes, Fail-Closed `503` Verification & Header Inspection

#### Windows PowerShell:
```powershell
# 1. Inspect custom pure-compute vs middleware latency headers (`X-Inference-Time-Ms` vs `X-Process-Time-Ms`)
$okBody = @{ transaction_id="tx-hdr-01"; account_id="acct-1"; amount_cents=4500; velocity_5m=1; device_trust="trusted" } | ConvertTo-Json
$hdrResp = Invoke-WebRequest -Uri "http://127.0.0.1:8090/v1/score" -Method Post -ContentType "application/json" -Body $okBody
$hdrResp.Headers["X-Inference-Time-Ms"], $hdrResp.Headers["X-Process-Time-Ms"], $hdrResp.Headers["X-Model-Mode"], $hdrResp.Headers["X-Request-ID"]

# 2. Verify Pydantic blocks invalid 10-element feature vectors cleanly with HTTP 422 before ORT
$badVec = @{ transaction_id="tx-bad-len"; account_id="acct-1"; amount_cents=500; features=@(0.0)*10 } | ConvertTo-Json
try {
    Invoke-RestMethod -Uri "http://127.0.0.1:8090/v1/score" -Method Post -ContentType "application/json" -Body $badVec
} catch {
    "StatusCode=" + $_.Exception.Response.StatusCode.value__
}

# 3. Revert temporarily to Day 43 stub via ENV without code changes (Instant Rollback Drill!)
$env:NOVARIS_FRAUD_ML_MODEL_MODE = "day43-stub"
.\.venv\Scripts\python.exe -c "from fastapi.testclient import TestClient; from app.main import create_app; c=TestClient(create_app()); c.__enter__(); print(c.post('/v1/score', json={'transaction_id':'rb-1','account_id':'a1','amount_cents':2500}).json()); c.__exit__(None,None,None)"
Remove-Item Env:\NOVARIS_FRAUD_ML_MODEL_MODE
```

---

### 6.7 Production Docker Image Build (`COPY models ./models`) & Container `HEALTHCHECK` Probe

#### Windows PowerShell / Linux Bash:
```bash
# Build non-root runtime image bundling BOTH app/ AND SHA-256 locked models/ (.onnx + .meta.json)
cd services/fraud-ml
docker build -t novaris-fraud-ml:day48 .

# Boot detached container cleanly on port 8090 & verify /ready ONNX SHA-256 seal inside container
docker run -d --name novaris-fraud-ml-day48 -p 8090:8090 novaris-fraud-ml:day48
sleep 3
curl -s http://127.0.0.1:8090/ready
curl -s http://127.0.0.1:8090/v1/metrics/latency

# Verify non-root execution & clean up container
docker exec novaris-fraud-ml-day48 id
docker rm -f novaris-fraud-ml-day48
```

---

### 6.8 Isolated `tmp/` Benchmark Sandboxes & Day 48 Troubleshooting Playbook

#### Windows PowerShell:
```powershell
# Run custom request-count sweep into tmp/ without overwriting committed reports/
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"
.\.venv\Scripts\python.exe -m app.cli_serve_bench --requests 200 --out-dir .\tmp\day48_bench --json

# Check live Kaggle real transaction scoring over HTTP cleanly
.\.venv\Scripts\python.exe -c "import pandas as pd; from fastapi.testclient import TestClient; from app.main import create_app; df=pd.read_csv('data/creditcard.csv', nrows=1000); r=df[df['Class']==0].iloc[0]; cols=['Time']+[f'V{i}' for i in range(1,29)]+['Amount']; c=TestClient(create_app()); c.__enter__(); print(c.post('/v1/score', json={'transaction_id':'k0','account_id':'ak','amount_cents':14962,'raw_tabular':{x:float(r[x]) for x in cols}}).json()); c.__exit__(None,None,None)"
```

#### Troubleshooting Checklist:
* **Symptom:** `RuntimeError: ONNX binary SHA-256 mismatch` at boot -> **Fix:** Re-run `.\.venv\Scripts\python.exe -m app.cli_onnx` cleanly so `xgb_fraud_baseline_v1.onnx.meta.json` seals the latest compiled binary digest.
* **Symptom:** `FileNotFoundError: ONNX model artifact missing` -> **Fix:** Run `verify_day47_onnx.ps1` first OR verify `NOVARIS_FRAUD_ML_ONNX_MODEL_PATH` points accurately to `models/xgb_fraud_baseline_v1.onnx`.
* **Symptom:** High TCP loopback tail in custom scripts -> **Fix:** Replace per-request `urllib.request.urlopen()` with a persistent `httpx.Client` / Go `http.Transport` keep-alive pool!

---

## 7. Day 49 — Week 7 Buffer, Review & Stability Audit (`Model + serving path stable`)

### 7.1 Run Complete Phase 4 Week 7 Automated Pytest Suite (`37/37 PASSED` — Days 43–49)

#### Windows PowerShell:
```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"

# Run ALL 37 automated verification tests covering Days 43–49 (FastAPI, EDA, Feast, XGBoost, ONNX, Serving & Week 7 Audit)
.\.venv\Scripts\python.exe -m pytest -v

# Run strictly Day 49 Week 7 Stability & Zero-Training AST Isolation suite (`5/5 PASSED`)
.\.venv\Scripts\python.exe -m pytest tests/test_day49_week7_audit.py -v

# Run AST training-dependency exclusion check standalone (`[]` expected)
.\.venv\Scripts\python.exe -c "from app.week7_audit import audit_serving_ast_excludes_training_imports; print('Leaks:', audit_serving_ast_excludes_training_imports())"
```

#### Linux / macOS / WSL2 Bash:
```bash
cd services/fraud-ml
./.venv/bin/python -m pytest -v
./.venv/bin/python -m pytest tests/test_day49_week7_audit.py -v
```

---

### 7.2 Execute 6-Stage Week 7 Audit CLI (`W7-AUD-01 .. W7-AUD-06`) & Re-Run ONNX Parity (`Do`)

#### Windows PowerShell:
```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"

# Execute all 6 audit stages (`FastAPI AST`, `577.9:1 Imbalance`, `37D Feast/ZSET`, `XGB Holdout`, `ONNX 0.50/0.70/0.90 Re-Run`, `HTTP=Offline SLA`)
.\.venv\Scripts\python.exe -m app.cli_week7_audit --requests 150

# Machine-readable JSON stdout mode or custom staging folder without overwriting canonical reports/
.\.venv\Scripts\python.exe -m app.cli_week7_audit --requests 150 --json
.\.venv\Scripts\python.exe -m app.cli_week7_audit --requests 50 --out-dir .\tmp\day49_audit

# Inspect persisted Day 49 scorecard artifacts
Get-Content .\reports\day49_week7_audit_metrics.json
Get-Content ..\..\docs\adr\0017-week7-fraud-ai-review-and-onnx-serving-readiness.md -TotalCount 40
```

#### Linux / macOS / WSL2 Bash:
```bash
cd services/fraud-ml
./.venv/bin/python -m app.cli_week7_audit --requests 150
cat ./reports/day49_week7_audit_metrics.json | jq .
```

---

### 7.3 Master Automated Day 49 End-to-End Gate (`verify_day49_week7.{ps1,sh}`) & Notebook Audit

#### Windows PowerShell:
```powershell
# Runs: [1/5] 37/37 pytest -> [2/5] cli_week7_audit 6/6 -> [3/5] ADR-0017 & Days 44-49 Notebook 0-error check -> [4/5] Go internal/resilience -> [5/5] Outcome Gate
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris"
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\fraud_ml\verify_day49_week7.ps1

# Open Day 49 Week 7 Review interactive notebook (with 2 multi-panel Seaborn/Matplotlib charts)
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"
code .\notebooks\day49_week7_review_stability.ipynb
```

#### Linux / macOS / WSL2 Bash:
```bash
bash ./scripts/fraud_ml/verify_day49_week7.sh
```

---

### 7.4 Re-Run Individual Week 7 Verifiers (`Days 43–48` Clean Regression Sweep) & Day 50 Go Circuit-Breaker Check

```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris"

# Sequential regression across all Week 7 daily milestone scripts
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\fraud_ml\verify_day43_fastapi.ps1
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\fraud_ml\verify_day44_eda.ps1
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\fraud_ml\verify_day45_features.ps1
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\fraud_ml\verify_day46_baseline.ps1
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\fraud_ml\verify_day47_onnx.ps1
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\fraud_ml\verify_day48_serving.ps1
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\fraud_ml\verify_day49_week7.ps1

# Verify Go Phase 3 Circuit Breaker caller package ready for Day 50 live HTTP link
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\gateway"
go test -v -race ./internal/resilience/...
```

*Expected Day 49 Certification Stamp:* `STATUS: DAY_49_WEEK7_AUDIT_VERIFIED (Model + serving path stable)`

---

### 7.5 Static AST Isolation Check, Kernel Audit & Notebook Diagnostic Probes

#### Windows PowerShell:
```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"

# 1. Run static `ast.parse()` serving isolation guard (`[]` empty leaks expected)
.\.venv\Scripts\python.exe -c "from app.week7_audit import audit_serving_ast_excludes_training_imports; print('AST Violations:', audit_serving_ast_excludes_training_imports())"

# 2. Verify all 6 Jupyter notebooks (`Days 44-49`) carry 0 errors, 13 PNG charts & `novaris-fraud-ml` kernel
.\.venv\Scripts\python.exe -c "import json, pathlib; [print(f.name, 'cells='+str(len(d['cells'])), 'png='+str(sum(1 for c in d['cells'] for o in c.get('outputs',[]) if 'image/png' in o.get('data',{}))), 'err='+str(sum(1 for c in d['cells'] for o in c.get('outputs',[]) if o.get('output_type')=='error')), 'kernel='+d['metadata']['kernelspec']['name']) for f in sorted(pathlib.Path('notebooks').glob('*.ipynb')) for d in [json.loads(f.read_text('utf-8'))]]"

# 3. Verify registered `novaris-fraud-ml` Jupyter kernelspec is active in VS Code / Jupyter
.\.venv\Scripts\python.exe -m jupyter kernelspec list
```

#### Linux / macOS / WSL2 Bash:
```bash
cd services/fraud-ml
./.venv/bin/python -c "from app.week7_audit import audit_serving_ast_excludes_training_imports; assert audit_serving_ast_excludes_training_imports() == []"
```

---

### 7.6 Interactive Multi-Threshold ONNX Parity & Live FastAPI `row0` Cross-Check

```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"

# Re-verify float64 XGBoost vs float32 ONNX flips across ALL 3 ADR-0011 gates (`0.50`, `0.70 REVIEW`, `0.90 DECLINED`)
.\.venv\Scripts\python.exe -c "import numpy as np; from pathlib import Path; from sklearn.model_selection import train_test_split; from app.eda import load_fraud_dataset; from app.features import KAGGLE_MODEL_FEATURE_ORDER, engineer_tabular_features_batch; from app.train_baseline import load_xgb_baseline_model; from app.onnx_export import load_onnx_session, predict_proba_onnx; df,_=load_fraud_dataset(); f=engineer_tabular_features_batch(df, deduplicate=True); X=f[list(KAGGLE_MODEL_FEATURE_ORDER)].astype(np.float64); y=f['Class'].to_numpy(dtype=np.int64); _,Xt,_,_=train_test_split(X,y,test_size=0.30,random_state=46,stratify=y); xm=load_xgb_baseline_model(Path('models/xgb_fraud_baseline_v1.json')); sess=load_onnx_session(Path('models/xgb_fraud_baseline_v1.onnx')); px=xm.predict_proba(Xt)[:,1]; _,po=predict_proba_onnx(sess,Xt); [print(f'Threshold {t:.2f} flips:', int(np.sum((px>=t)!=(po>=t)))) for t in (0.50, 0.70, 0.90)]; print('Max abs diff:', float(np.max(np.abs(po-px))))"

# Verify HTTP `POST /v1/score` (`row0`) matches offline `.onnx` (`0.0085 == 0.0085`) & version equals `0.2.1-day49`
.\.venv\Scripts\python.exe -c "import numpy as np; from pathlib import Path; from fastapi.testclient import TestClient; from app.eda import load_fraud_dataset; from app.features import KAGGLE_MODEL_FEATURE_ORDER, engineer_tabular_features_batch; from app.onnx_export import load_onnx_session, predict_proba_onnx; from app.main import create_app; from app.config import Settings; df,_=load_fraud_dataset(); f=engineer_tabular_features_batch(df, deduplicate=True); row=f[list(KAGGLE_MODEL_FEATURE_ORDER)].iloc[0].to_numpy(dtype=np.float32); sess=load_onnx_session(Path('models/xgb_fraud_baseline_v1.onnx')); _,p=predict_proba_onnx(sess,row); c=TestClient(create_app(Settings(environment='test', model_mode='onnx-runtime'))); c.__enter__(); r=c.post('/v1/score', json={'transaction_id':'probe-d49','account_id':'acct-1','amount_cents':100,'features':row.tolist()}).json(); c.__exit__(None,None,None); print('Offline:', round(float(p[0])*100,4), '| HTTP:', r)"
```

---

### 7.7 Day 49 Week 7 Troubleshooting Checklist

| Symptom Observed | Root Cause | Clean Fix |
| :--- | :--- | :--- |
| **`ModuleNotFoundError: xgboost` in VS Code Jupyter** | VS Code defaulted to global Python instead of `services/fraud-ml/.venv` | Pick kernel **`Python 3.10 (.venv NOVARIS fraud-ml)`** or re-pull latest `Cell 1` auto-fallback (`a0dd4bf`) |
| **`W7-AUD-01` reports leaked training module** | `pandas` / `sklearn` / `xgboost` imported in `app/main.py` or `app/onnx_serving.py` | Keep training/EDA deps strictly inside `eda.py`, `train_baseline.py`, `onnx_export.py`, or `week7_audit.py` |
| **`verify_day49_week7.ps1` fails on `W7-AUD-05` SHA check** | `xgb_fraud_baseline_v1.onnx` re-exported without updating `.onnx.meta.json` | Run `.\.venv\Scripts\python.exe -m app.cli_onnx` cleanly to re-seal both binary & sidecar |

---

## 8. Day 50 — Exact Game-Theoretic TreeSHAP Explainability (`Every score has explainable factors.`)

### 8.1 Complete Phase 4 Pytest Regression Suite (`42/42 PASSED`) & Static AST Isolation

#### Windows PowerShell:
```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"

# Run ALL 42 automated verification tests covering Days 43–50 (`FastAPI -> EDA -> Feast -> XGB -> ONNX -> Serving -> Week7 -> SHAP`)
.\.venv\Scripts\python.exe -m pytest -v

# Run strictly Day 50 Exact TreeSHAP, Efficiency Axiom, Official `shap.TreeExplainer` Parity & Endpoint Suite (`5/5 PASSED`)
.\.venv\Scripts\python.exe -m pytest tests/test_day50_shap.py -v

# Run static `ast.parse()` isolation guard across ALL three live serving files (`[]` expected — zero `shap`/`xgboost`/`pandas`)
.\.venv\Scripts\python.exe -c "from app.week7_audit import audit_serving_ast_excludes_training_imports; leaks = audit_serving_ast_excludes_training_imports(target_files=('main.py', 'onnx_serving.py', 'shap_explainer.py')); assert leaks == []; print('Zero-Training AST Leaks:', leaks)"
```

#### Linux / macOS / WSL2 Bash:
```bash
cd services/fraud-ml
./.venv/bin/python -m pytest -v
./.venv/bin/python -m pytest tests/test_day50_shap.py -v
./.venv/bin/python -c "from app.week7_audit import audit_serving_ast_excludes_training_imports; leaks = audit_serving_ast_excludes_training_imports(target_files=('main.py', 'onnx_serving.py', 'shap_explainer.py')); assert leaks == []; print('Zero-Training AST Leaks:', leaks)"
```

---

### 8.2 Offline Reference Parity (`shap.TreeExplainer` + `xgb pred_contribs`), Global Drivers & HTTP SLA CLI (`app.cli_shap`)

#### Windows PowerShell:
```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"

# Run all 4 Day 50 SHAP certification stages (`D50-AST-01 .. D50-HTTP-04`) across 500 holdout rows (all 142 frauds + 358 legit) & 200 HTTP requests
.\.venv\Scripts\python.exe -m app.cli_shap --samples 500 --requests 200

# Machine-readable JSON telemetry mode (or write to custom staging directory safely)
.\.venv\Scripts\python.exe -m app.cli_shap --samples 500 --requests 200 --json
.\.venv\Scripts\python.exe -m app.cli_shap --samples 150 --requests 60 --out-dir .\tmp\day50_audit

# Inspect persisted JSON KPIs & styled Markdown scorecard
Get-Content .\reports\day50_shap_metrics.json
Get-Content .\reports\day50_shap_report.md -TotalCount 50
```

#### Linux / macOS / WSL2 Bash:
```bash
cd services/fraud-ml
./.venv/bin/python -m app.cli_shap --samples 500 --requests 200
cat ./reports/day50_shap_metrics.json | jq '{all_passed, max_diff_vs_shap_tree_explainer, max_diff_vs_xgb_pred_contribs, max_additivity_error, http: .http_serving_metrics}'
```

*Expected Output:* `[PASS] D50-AST-01..D50-HTTP-04` -> `max|diff vs shap|=2.75e-06 | max|diff vs xgb|=2.75e-06 | max_add_err=1.78e-14 | Server E2E P99=0.949ms (<12ms) | SLA=100.00%`.

---

### 8.3 Master Cross-Platform Day 50 End-to-End CI Gate (`verify_day50_shap.{ps1,sh}`)

#### Windows PowerShell:
```powershell
# Runs: [1/5] 42/42 pytest -> [2/5] cli_shap (500 rows / 200 reqs) -> [3/5] live Uvicorn (:18090) /ready + /v1/score + /v1/explain -> [4/5] 7/7 notebooks -> [5/5] SLA/Parity audit
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris"
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\fraud_ml\verify_day50_shap.ps1
```

#### Linux / macOS / WSL2 Bash:
```bash
bash ./scripts/fraud_ml/verify_day50_shap.sh
```

*Expected Day 50 Certification Stamp:* `STATUS: DAY_50_SHAP_EXPLAINABILITY_VERIFIED (Every score has explainable factors.)`

---

### 8.4 Live Uvicorn HTTP Probes: `POST /v1/score` (`top_k=5`) & `POST /v1/explain` (`37/37` Waterfall)

```powershell
# Terminal 1 — Start pre-warmed FastAPI + C++ ORT + Numba TreeSHAP server
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"
.\.venv\Scripts\python.exe -m uvicorn app.main:app --host 127.0.0.1 --port 8090 --log-level info

# Terminal 2 — Probe readiness, score high-risk payment & inspect full 37-feature waterfall explanation
Invoke-RestMethod -Uri "http://127.0.0.1:8090/ready" -Method Get

$scoreReq = @{
  transaction_id = "manual-day50-score-01"
  account_id = "acct-analyst-demo"
  amount_cents = 150000
  velocity_5m = 8
  velocity_1h = 15
  device_trust = "untrusted"
  ip_latitude = 35.6762
  ip_longitude = 139.6503
} | ConvertTo-Json
$scoreResp = Invoke-WebRequest -Uri "http://127.0.0.1:8090/v1/score" -Method Post -ContentType "application/json" -Body $scoreReq
$scoreResp.Headers["X-Inference-Time-Ms"], $scoreResp.Headers["X-Explain-Time-Ms"]
($scoreResp.Content | ConvertFrom-Json) | Select-Object risk_score, decision, shap_base_value, shap_additivity_error, explanation_summary

$explainReq = @{ payload = ($scoreReq | ConvertFrom-Json); top_k = 10 } | ConvertTo-Json -Depth 4
(Invoke-RestMethod -Uri "http://127.0.0.1:8090/v1/explain" -Method Post -ContentType "application/json" -Body $explainReq).top_factors | Format-Table
```

**Equivalent Linux/macOS `curl` Probe:**
```bash
curl -s http://127.0.0.1:8090/ready | jq '{ready, onnx_loaded, shap_loaded, model_mode}'
curl -s -X POST http://127.0.0.1:8090/v1/explain \
  -H "Content-Type: application/json" \
  -d '{"payload":{"transaction_id":"curl-d50","account_id":"acct-1","amount_cents":150000,"velocity_5m":8,"device_trust":"untrusted"},"top_k":5}' | jq '{risk_score, decision, shap_additivity_error, explanation_summary, top_factors}'
```

---

### 8.5 Mathematical Spot Probes: Efficiency Axiom, `$0.77` Float32 Boundary & Numba vs Pure-Python Identity

```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"

# 1. Verify exact Efficiency Axiom + IEEE-754 `$0.77` boundary alignment against official `shap.TreeExplainer`
.\.venv\Scripts\python.exe -c "import numpy as np, shap; from pathlib import Path; from app.config import Settings; from app.features import KAGGLE_MODEL_FEATURE_ORDER; from app.shap_explainer import load_verified_shap_engine, compute_shap_explanation; from app.train_baseline import load_xgb_baseline_model; v=np.zeros(37, dtype=np.float32); v[1]=0.77; v[2]=np.log1p(0.77); eng=load_verified_shap_engine(Settings(shap_model_path='models/xgb_fraud_baseline_v1.json')); bst=load_xgb_baseline_model(Path('models/xgb_fraud_baseline_v1.json')).get_booster(); ref=shap.TreeExplainer(bst).shap_values(v.reshape(1,-1))[0]; rt=compute_shap_explanation(eng, v); phi=np.array([rt.shap_values[c] for c in KAGGLE_MODEL_FEATURE_ORDER]); print('Max diff on $0.77:', float(np.max(np.abs(phi - ref))), '| add_err:', rt.additivity_error)"

# 2. Verify iterative Numba kernel matches pure-Python fallback kernel (`<= 1e-12`) AND Day 43 stub mode ships factors
.\.venv\Scripts\python.exe -c "import numpy as np; from fastapi.testclient import TestClient; from app.config import Settings; from app.main import create_app; from app.shap_explainer import load_verified_shap_engine, _explain_numba_batch, _explain_pure_python; eng=load_verified_shap_engine(Settings(shap_model_path='models/xgb_fraud_baseline_v1.json')); x=np.zeros(37, dtype=np.float32); d=float(np.max(np.abs(_explain_numba_batch(eng.left_children,eng.right_children,eng.split_indices,eng.split_conditions,eng.base_weights,eng.sum_hessian,x,37)-_explain_pure_python(eng.left_children,eng.right_children,eng.split_indices,eng.split_conditions,eng.base_weights,eng.sum_hessian,x,37)))); c=TestClient(create_app(Settings(environment='test', model_mode='day43-stub'))); c.__enter__(); r=c.post('/v1/score', json={'transaction_id':'s1','account_id':'a1','amount_cents':1500000,'velocity_5m':12,'device_trust':'untrusted'}).json(); c.__exit__(None,None,None); print('Numba vs Py diff:', d, '| Stub summary:', r['explanation_summary'])"
```

---

### 8.6 Interactive Jupyter Notebook Execution & All `7/7` Notebook Chart Audit

```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml\notebooks"

# Re-execute Day 50 notebook cleanly in-place with all 4 Matplotlib/Seaborn multi-panel figures
jupyter nbconvert --to notebook --execute --inplace --ExecutePreprocessor.timeout=180 day50_shap_explainability.ipynb

# Verify ALL 7 notebooks (Days 44–50) have zero errors and 20 embedded PNG visualizations
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"
.\.venv\Scripts\python.exe -c "import json, pathlib; [print(f.name, 'cells='+str(len(d['cells'])), 'png='+str(sum(1 for c in d['cells'] for o in c.get('outputs',[]) if 'image/png' in o.get('data',{}))), 'err='+str(sum(1 for c in d['cells'] for o in c.get('outputs',[]) if o.get('output_type')=='error'))) for f in sorted(pathlib.Path('notebooks').glob('*.ipynb')) for d in [json.loads(f.read_text('utf-8'))]]"
```

---

### 8.7 Day 50 Troubleshooting Matrix

| Symptom Observed | Root Cause | Clean Fix |
| :--- | :--- | :--- |
| **`POST /v1/explain` returns `503 TreeSHAP explainability engine not initialized`** | Service running in `model_mode=day43-stub` or `NOVARIS_FRAUD_ML_SHAP_ENABLED=false` | Ensure `model_mode=onnx-runtime` & `shap_enabled=True` cleanly (`default`) |
| **`HTTP 422` when sending `$0.00` card probe on `/v1/score` or `/v1/explain`** | Gateway `FraudScoreRequest` requires `amount_cents > 0` (`gt=0` anti-zero-probe edge rule) | Keep `amount_cents >= 1` while passing raw 37D Kaggle `features` vector (`Amount=0.0`, `is_zero_amount=1.0`) |
| **Manual script shows `0.36` margin difference on `$0.77` transaction** | Reading `split_conditions` as `float64` (`0.77000000000000002`) vs IEEE `float32` (`0.769999981`) | Load via `load_verified_shap_engine()` which locks `C` to `dtype=np.float32` cleanly |
| **Numba thread SEH fault if writing custom recursive JIT kernels** | Recursive `@njit(cache=True)` inside small-stack AnyIO worker threads | Use our bounded non-recursive iterative DFS (`cache=False`) guarded by `_NUMBA_COMPILE_LOCK` |

---

## 9. Day 51 — Canonical Feast Feature Store & Train/Serve Consistency (`feature_repo/`, `feast 0.67.0`)

> **Curriculum Objective (`L2 + L3`):** `Online/offline consistency — eliminate train/serve skew for good.` (`Same features used in train & serve.`)  
> **Key Proofs Verified:** [`Day_51_Action_Log.md`](./Day_51_Action_Log.md) • `feast apply` + SQLite `materialize` • `0.0e+00` skew across `37D` Kaggle + `12D` Go Phase 2 Payer + `@on_demand_feature_view` (`40` txns / `3` accounts) • `True` Point-in-Time pre-event anti-leakage • `0` C++ ORT / TreeSHAP flips • Startup registry caching (`14.34 ms -> 0.857 ms`, `16.7x` speedup) • **`1.855 ms` Server E2E Mean / `4.681 ms` P99 (< `12 ms` SLA)** • **`47/47`** Pytest • **`8/8`** Executed Notebooks (`28` PNG charts).

---

### 9.1 Complete Phase 4 Pytest Suite (`47/47 PASSED`) & Static AST Isolation Guard

#### Windows PowerShell:
```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"

# Run ALL 47 automated verification tests covering Days 43–51 (`FastAPI -> EDA -> Feast -> XGB -> ONNX -> Serving -> Week7 -> SHAP -> Feast Store`)
.\.venv\Scripts\python.exe -m pytest -v

# Run ONLY Day 51 Feast apply/materialize, Point-in-Time anti-leakage, zero-skew & live FastAPI route tests (`5/5 PASSED`)
.\.venv\Scripts\python.exe -m pytest tests/test_day51_feast.py -v

# Run static `ast.parse()` isolation guard across ALL three live serving files (`[]` expected — zero `pandas`/`xgboost`/`shap`)
.\.venv\Scripts\python.exe -c "from app.week7_audit import audit_serving_ast_excludes_training_imports; leaks = audit_serving_ast_excludes_training_imports(target_files=('main.py', 'onnx_serving.py', 'shap_explainer.py')); assert leaks == []; print('Zero-Training AST Leaks:', leaks)"
```

#### Linux / macOS / WSL2 Bash:
```bash
cd services/fraud-ml
./.venv/bin/python -m pytest -v
./.venv/bin/python -m pytest tests/test_day51_feast.py -v
./.venv/bin/python -c "from app.week7_audit import audit_serving_ast_excludes_training_imports; leaks = audit_serving_ast_excludes_training_imports(target_files=('main.py', 'onnx_serving.py', 'shap_explainer.py')); assert leaks == []; print('Zero-Training AST Leaks:', leaks)"
```

---

### 9.2 Four-Stage Feast Offline <-> Online Zero-Skew & HTTP SLA Certifier (`app.cli_feast`)

#### Windows PowerShell:
```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"

# Run all 4 Day 51 Feast stages (`D51-REPO-01 .. D51-HTTP-04`) across 300 stratified Kaggle rows (`100` frauds) & 100 HTTP requests
.\.venv\Scripts\python.exe -m app.cli_feast --samples 300 --requests 100

# Machine-readable JSON telemetry mode (or write to custom staging directory safely)
.\.venv\Scripts\python.exe -m app.cli_feast --samples 300 --requests 100 --json
.\.venv\Scripts\python.exe -m app.cli_feast --samples 180 --requests 40 --out-dir .\tmp\day51_audit

# Inspect generated telemetry JSON & styled bannered Markdown scorecard
Get-Content .\reports\day51_feast_metrics.json -TotalCount 60
Get-Content .\reports\day51_feast_report.md -TotalCount 55
```

#### Linux / macOS / WSL2 Bash:
```bash
cd services/fraud-ml
./.venv/bin/python -m app.cli_feast --samples 300 --requests 100
cat ./reports/day51_feast_metrics.json | jq '{all_passed, feast_version, feast_project, audit: .consistency_audit | {max_skew_37d_train_vs_serve, max_skew_12d_payer_vs_serve, max_skew_ondemand_udf, point_in_time_anti_leakage_passed, decision_flips_train_vs_serve}, http: .http_serving_metrics | {server_e2e_mean_ms, server_e2e_p99_ms, sla_compliance_rate}}'
```

*Expected Output:* `[PASS] D51-REPO-01 .. D51-HTTP-04` -> `37D skew=0.0e+00 | 12D skew=0.0e+00 | OnDemand UDF skew=0.0e+00 | PIT anti-leak=True | Decision Flips=0 | Server E2E Mean=1.855ms, P99=4.681ms (<12ms)`.

---

### 9.3 Master Cross-Platform Day 51 End-to-End CI Gate (`verify_day51_feast.{ps1,sh}`)

#### Windows PowerShell:
```powershell
# Runs: [1/5] 47/47 pytest -> [2/5] cli_feast (300 rows / 100 reqs) -> [3/5] live Uvicorn (:18090) /ready + /v1/feast/* + /v1/score -> [4/5] 8/8 notebooks -> [5/5] Zero-Skew & SLA audit
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris"
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\fraud_ml\verify_day51_feast.ps1
```

#### Linux / macOS / WSL2 Bash:
```bash
bash ./scripts/fraud_ml/verify_day51_feast.sh
```

*Expected Day 51 Certification Stamp:* `STATUS: DAY_51_FEAST_FEATURE_STORE_VERIFIED (Same features used in train & serve.)`

---

### 9.4 Live Uvicorn HTTP Probes: `/ready`, `/v1/feast/status`, `/v1/feast/online-features` & `use_feast_online=True`

#### Windows PowerShell:
```powershell
# Terminal 1 — Start pre-warmed FastAPI + C++ ORT + Numba TreeSHAP + Pre-Cached Feast server
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"
.\.venv\Scripts\python.exe -m uvicorn app.main:app --host 127.0.0.1 --port 8090 --log-level info

# Terminal 2 — Probe readiness (`feast_loaded=True`), inspect Feast registry status & query SQLite online vectors
Invoke-RestMethod -Uri "http://127.0.0.1:8090/ready" -Method Get
Invoke-RestMethod -Uri "http://127.0.0.1:8090/v1/feast/status" -Method Get

$feastLookup = @{
    transaction_id = "tx-kaggle-fraud541"
    payer_id = "acct-impossible-travel"
    time_seconds = 406.0
    amount_dollars = 0.0
} | ConvertTo-Json
$lookupResp = Invoke-RestMethod -Uri "http://127.0.0.1:8090/v1/feast/online-features" -Method Post -ContentType "application/json" -Body $feastLookup
$lookupResp | Select-Object found_in_kaggle_online_store, found_in_payer_online_store, feast_lookup_ms, ondemand_7d_features

# Score canonical fraud541 hydrating 37D features strictly from SQLite Online Store via `use_feast_online=true` (`amount_cents=1` satisfies gateway gt=0 guard)
$scoreBody = @{
    transaction_id = "tx-kaggle-fraud541"
    account_id = "acct-impossible-travel"
    amount_cents = 1
    use_feast_online = $true
} | ConvertTo-Json
$scoreResp = Invoke-RestMethod -Uri "http://127.0.0.1:8090/v1/score" -Method Post -ContentType "application/json" -Body $scoreBody
$scoreResp | Select-Object transaction_id, risk_score, decision, inference_ms, explanation_ms, explanation_summary
```

#### Equivalent Linux / macOS `curl` Probes:
```bash
curl -s http://127.0.0.1:8090/v1/feast/status | jq '{feast_loaded, feast_project, offline_store_type, online_store_type, feature_services}'

curl -s -X POST http://127.0.0.1:8090/v1/feast/online-features \
  -H "Content-Type: application/json" \
  -d '{"transaction_id":"tx-kaggle-fraud541","payer_id":"acct-impossible-travel","time_seconds":406.0,"amount_dollars":0.0}' \
  | jq '{found_in_kaggle_online_store, found_in_payer_online_store, geo_hop_speed_kmh: .payer_12d_features.geo_hop_speed_kmh, ondemand_7d_features, feast_lookup_ms}'

curl -s -X POST http://127.0.0.1:8090/v1/score \
  -H "Content-Type: application/json" \
  -d '{"transaction_id":"tx-kaggle-fraud541","account_id":"acct-impossible-travel","amount_cents":1,"use_feast_online":true}' \
  | jq '{risk_score, decision, top_factor: .explanation_factors[0].feature, inference_ms, explanation_ms}'
```

---

### 9.5 Mathematical & Registry Spot Probes: Entities, Point-in-Time Anti-Leakage & Registry Caching

```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"

# 1. Inspect registered Feast Entities, FeatureViews, @on_demand_feature_view & FeatureServices directly
.\.venv\Scripts\python.exe -c "from feast import FeatureStore; s = FeatureStore('feature_repo'); print('Entities:', [e.name for e in s.list_entities()]); print('Views:', [v.name for v in s.list_feature_views()]); print('OnDemand:', [o.name for o in s.list_on_demand_feature_views()]); print('Services:', [fs.name for fs in s.list_feature_services()])"

# 2. Prove Point-in-Time AS-OF Join rejects timestamps strictly before event emission (`t < event_timestamp`)
.\.venv\Scripts\python.exe -c "import pandas as pd; from feast import FeatureStore; s=FeatureStore('feature_repo'); pq=pd.read_parquet('feature_repo/data/feast_kaggle_features.parquet'); r=pq[pq['transaction_id']=='tx-kaggle-fraud541'].iloc[0]; ts=pd.Timestamp(r['event_timestamp'], tz='UTC') if pd.Timestamp(r['event_timestamp']).tzinfo is None else pd.Timestamp(r['event_timestamp']).tz_convert('UTC'); print('Past (-60s):', s.get_historical_features(pd.DataFrame([{'transaction_id':'tx-kaggle-fraud541','event_timestamp':ts-pd.Timedelta(seconds=60)}]), ['kaggle_transaction_features:V14']).to_df()); print('Present (+0s):', s.get_historical_features(pd.DataFrame([{'transaction_id':'tx-kaggle-fraud541','event_timestamp':ts}]), ['kaggle_transaction_features:V14']).to_df())"

# 3. Verify startup-cached SQLite online read latency stays strictly ~0.85–1.2 ms mean
.\.venv\Scripts\python.exe -c "from app.config import get_settings; from app.feast_store import ensure_feast_runtime_ready, lookup_kaggle_vector_from_feast_online; rt=ensure_feast_runtime_ready(get_settings()); ms=[lookup_kaggle_vector_from_feast_online(rt,'tx-kaggle-fraud541')[1] for _ in range(40)]; print('Cached SQLite mean_ms:', round(sum(ms)/40, 3), 'p99_ms:', round(sorted(ms)[-1], 3))"
```

---

### 9.6 Execute Day 51 Interactive Notebook & Verify All `8/8` Notebooks (`28` PNG Charts)

```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml\notebooks"

# Re-execute Day 51 notebook cleanly in-place with all 5 Matplotlib/Seaborn multi-panel figures
jupyter nbconvert --to notebook --execute --inplace --ExecutePreprocessor.timeout=180 day51_feast_feature_store.ipynb

# Verify ALL 8 notebooks (Days 44–51) have zero errors and 28 embedded PNG visualizations
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"
.\.venv\Scripts\python.exe -c "import json, pathlib; [print(f.name, 'cells='+str(len(d['cells'])), 'png='+str(sum(1 for c in d['cells'] for o in c.get('outputs',[]) if 'image/png' in o.get('data',{}))), 'err='+str(sum(1 for c in d['cells'] for o in c.get('outputs',[]) if o.get('output_type')=='error'))) for f in sorted(pathlib.Path('notebooks').glob('*.ipynb')) for d in [json.loads(f.read_text('utf-8'))]]"
```

---

### 9.7 Day 51 Troubleshooting Matrix

| Symptom Observed | Root Cause | Clean Fix |
| :--- | :--- | :--- |
| **Live E2E P99 latency spikes to `~15–30 ms` (> 12 ms SLA!)** | Calling `store.get_feature_service(name)` per HTTP call parses `feast_registry.db` protobuf/`dill` every request | Cache `fraud_service`, `payer_service`, and `ondemand_service` once on `FeastRuntimeHandle` inside `ensure_feast_runtime_ready()` |
| **`PicklingError` / missing global inside `@on_demand_feature_view`** | `feast apply` serializes UDF bytecode with `dill` into SQLite without guaranteeing module-level helpers | Scope `import math, numpy as np, pandas as pd` & numeric constants strictly inside `novaris_tabular_on_demand` body |
| **`HTTP 422` when passing `amount_cents: 0` with `use_feast_online=True`** | Gateway schema validates `amount_cents > 0` (`gt=0` anti-zero-probe edge rule) | Pass `amount_cents >= 1` (`1`) — Feast SQLite still hydrates real `$0.00` (`Amount=0.0, is_zero_amount=1.0`) for `tx-kaggle-fraud541` |
| **Parquet column collision querying `@on_demand_feature_view` with `FeatureView`** | Passing full `kaggle_transaction_features` (`Time`, `Amount`) + `transaction_request_source` (`Time`, `Amount`) together | Select non-overlapping `kaggle_transaction_features[list(PCA_FEATURES)]` alongside `novaris_tabular_on_demand` inside `novaris_fraud_ondemand_v1` |
| **`test_day51_ast_isolation_remains_clean` fails after editing serving modules** | Importing `pandas` or `feast` directly inside `main.py`, `onnx_serving.py`, or `shap_explainer.py` | Keep all Feast/DataFrame logic cleanly isolated inside `app/feast_store.py`; pass only lightweight `np.float32` tensors cleanly |

---

## 10. Day 52 — Event-Driven Kafka Pipeline Integration (`segmentio/kafka-go` <-> Live ONNX+SHAP+Feast) ✅

### 10.1 Verify Go Kafka + Resilience Packages & Build Both Day 52 CLI Binaries

#### Windows PowerShell:
```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris"

# 1. Run Go HTTP Keep-Alive Client, CircuitBreaker, Enriched Pipeline Routing & Settlement tests
go test -v ./services/gateway/internal/resilience/... ./services/gateway/internal/streaming/... ./services/enrichment/... ./services/settlement/...

# 2. Verify clean compilation of the long-running Kafka worker & 5-stage certifier (to temp binaries)
go build -o "$env:TEMP\fraudconsumer.exe" ./services/gateway/cmd/fraudconsumer
go build -o "$env:TEMP\verifykafkafraud.exe" ./services/gateway/cmd/verifykafkafraud
```

#### Linux / macOS / WSL2 Bash:
```bash
go test -v ./services/gateway/internal/resilience/... ./services/gateway/internal/streaming/... ./services/enrichment/... ./services/settlement/...
go build -o /tmp/fraudconsumer ./services/gateway/cmd/fraudconsumer
go build -o /tmp/verifykafkafraud ./services/gateway/cmd/verifykafkafraud
```

---

### 10.2 Execute Combined Pytest Suite (`52/52 PASSED`) & Python Kafka Certifier (`cli_kafka`)

#### Windows PowerShell:
```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"

# 1. Complete Phase 4 pytest regression suite (Days 43–52: 52/52 PASSED)
.\.venv\Scripts\python.exe -m pytest -v

# 2. Day 52 Kafka Integration tests only (5/5 PASSED)
.\.venv\Scripts\python.exe -m pytest tests/test_day52_kafka.py -v

# 3. Execute 4-Stage Python Kafka Bridge Certifier & regenerate JSON/MD reports
.\.venv\Scripts\python.exe -m app.cli_kafka --requests 50
.\.venv\Scripts\python.exe -m app.cli_kafka --json
```

#### Linux / macOS / WSL2 Bash:
```bash
cd services/fraud-ml
./.venv/bin/python -m pytest -v
./.venv/bin/python -m pytest tests/test_day52_kafka.py -v
./.venv/bin/python -m app.cli_kafka --requests 50
```

*Expected CLI summary:* `4/4 PASSED` | `D52-PY-03 benign->CLEARED (0.0096%) | fraud->DECLINED (98.9422%) on same acct-alice-001 partition=2` | `D52-PY-04 Server Mean=0.4512ms P99=1.2177ms (<12ms=True)`.

---

### 10.3 One-Command End-to-End CI Verification (`verify_day52_kafka.ps1` / `.sh`)

> Runs Go package tests, builds Go binaries, runs all `52/52` Python tests, generates `day52_kafka_metrics.json`, boots a live Uvicorn `app.main:app` HTTP server on `:18090`, executes the compiled Go `verifykafkafraud` binary live against Python ONNX+TreeSHAP+Feast, and audits all `9/9` Jupyter notebooks!

#### Windows PowerShell:
```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris"
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\fraud_ml\verify_day52_kafka.ps1
```

#### Linux / macOS / WSL2 Bash:
```bash
bash ./scripts/fraud_ml/verify_day52_kafka.sh
```

---

### 10.4 Interactive Live Multi-Terminal Probes (Go Consumer Worker <-> Live FastAPI Server)

#### Terminal 1 — Boot Live FastAPI ONNX + TreeSHAP + Feast Server (`:8090`):
```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"
.\.venv\Scripts\python.exe -m uvicorn app.main:app --host 127.0.0.1 --port 8090 --log-level warning
```

#### Terminal 2 — Run Go `verifykafkafraud` Live Against FastAPI + Probe `POST /v1/kafka/score-enriched`:
```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris"

# Run Go 5-stage Kafka verifier live against Python FastAPI on :8090 (Mean ~1.48ms, P99 ~2.74ms)
go run ./services/gateway/cmd/verifykafkafraud -ml-url http://127.0.0.1:8090 -batch 30

# Or with live Docker Kafka KRaft broker running on localhost:9092:
# docker compose -f deployments/docker-compose.yml up -d kafka
# go run ./services/gateway/cmd/verifykafkafraud -ml-url http://127.0.0.1:8090 -live -brokers localhost:9092
# go run ./services/gateway/cmd/fraudconsumer -brokers localhost:9092 -ml-url http://127.0.0.1:8090

# Direct PowerShell TCP probe of Python POST /v1/kafka/score-enriched
$evt = @{
    transaction_id = "tx-kaggle-fraud541"
    payer_id = "acct-alice-001"
    payee_id = "acct-mule-999"
    amount_cents = 52900
    use_feast_online = $true
    features = @{ payer_tx_count_5m = 11; device_trust_score = 0.15; geo_hop_risk = $true }
} | ConvertTo-Json -Depth 4
Invoke-RestMethod -Uri "http://127.0.0.1:8090/v1/kafka/score-enriched" -Method Post -ContentType "application/json" -Body $evt |
    Select-Object transaction_id, payer_id, kafka_partition, risk_score, decision, target_topic, inference_ms, explanation_summary
```

#### Equivalent Linux / macOS `curl` Probe & Murmur2 Parity Check:
```bash
curl -s -X POST http://127.0.0.1:8090/v1/kafka/score-enriched \
  -H "Content-Type: application/json" \
  -d '{"transaction_id":"tx-kaggle-fraud541","payer_id":"acct-alice-001","payee_id":"acct-mule-999","amount_cents":52900,"use_feast_online":true,"features":{"payer_tx_count_5m":11,"device_trust_score":0.15,"geo_hop_risk":true}}' \
  | jq '{transaction_id, kafka_partition, risk_score, decision, target_topic, inference_ms, explanation_factors: [.explanation_factors[].feature]}'
```

---

### 10.5 Execute Day 52 Interactive Notebook & Verify All `9/9` Notebooks (`35` PNG Charts)

```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml\notebooks"
jupyter nbconvert --to notebook --execute --inplace --ExecutePreprocessor.timeout=180 day52_kafka_integration.ipynb

Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"
.\.venv\Scripts\python.exe -c "import json, pathlib; [print(f.name, 'cells='+str(len(d['cells'])), 'png='+str(sum(1 for c in d['cells'] for o in c.get('outputs',[]) if 'image/png' in o.get('data',{}))), 'err='+str(sum(1 for c in d['cells'] for o in c.get('outputs',[]) if o.get('output_type')=='error'))) for f in sorted(pathlib.Path('notebooks').glob('*.ipynb')) for d in [json.loads(f.read_text('utf-8'))]]"
```

---

### 10.5b Cross-Language Murmur2 Parity, Invalid-Envelope `422` Guard & Live Kafka KRaft Broker Commands

```powershell
# 1. Prove Python compute_kafka_murmur2_partition matches Apache Kafka Java / segmentio/kafka-go Murmur2Balancer (Partition 2)
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"
.\.venv\Scripts\python.exe -c "from app.kafka_bridge import compute_kafka_murmur2_partition; keys=['acct-alice-001','acct-bob-002','acct-carol-003','acct-impossible-travel']; print({k: compute_kafka_murmur2_partition(k, 3) for k in keys})"

# 2. Prove Pydantic v2 rejects malformed zero-cent / blank Kafka events cleanly (`HTTP 422`) before reaching C++ ORT
try {
    Invoke-RestMethod -Uri "http://127.0.0.1:8090/v1/kafka/score-enriched" -Method Post -ContentType "application/json" -Body '{"transaction_id":"tx-bad","payer_id":"acct-alice-001","amount_cents":0}'
} catch {
    Write-Host ("HTTP Guard Status: " + [int]$_.Exception.Response.StatusCode) -ForegroundColor Green
}

# 3. Inspect live Docker KRaft topics & `novaris-fraud-scoring-workers` consumer lag (when Docker is running)
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris"
docker compose -f deployments/docker-compose.yml up -d kafka
docker exec novaris-kafka kafka-topics --bootstrap-server localhost:9092 --list
docker exec novaris-kafka kafka-consumer-groups --bootstrap-server localhost:9092 --describe --group novaris-fraud-scoring-workers
```

#### Equivalent Linux / macOS Bash Verification:
```bash
bash ./scripts/fraud_ml/verify_day52_kafka.sh
cd services/fraud-ml
./.venv/bin/python -c "from app.kafka_bridge import compute_kafka_murmur2_partition; print('acct-alice-001 -> partition', compute_kafka_murmur2_partition('acct-alice-001', 3))"
```

---

### 10.6 Day 52 Troubleshooting Matrix

| Symptom Observed | Root Cause | Clean Fix |
| :--- | :--- | :--- |
| **`CircuitBreaker` trips OPEN on first Kafka message despite Python pod healthy** | Cold OS TCP SYN-ACK handshake + Python Uvicorn lazy buffer allocation takes `> 15 ms` on the very first socket | Call `httpClient.CheckReady(ctx)` + `httpClient.Warmup(ctx, 3)` during worker boot BEFORE starting `RunKafkaFraudConsumerLoop` |
| **Go `MockProducer` reports partition `1` for `acct-alice-001` while `Murmur2Balancer` / Python reports `2`** | Phase 2 `Partitioner.RouteAccountKey` uses `uint64(h) & math.MaxInt64`, whereas official `segmentio/kafka-go` & Apache Kafka Java clear bit 31 (`0x7fffffff`) | Keep `kafka_bridge.py` byte-identical to `segmentio/kafka-go.Murmur2Balancer` (`0x7fffffff` bitmask) and verify both against `&kafka.Murmur2Balancer{}` |
| **Consumer group stalls forever on malformed JSON in `novaris.tx.enriched`** | Returning non-nil `error` prevents `ConsumerGroup` from calling `CommitMessages` on poison offsets (**Head-of-Line blocking**) | Catch `json.Unmarshal` & `Validate()` errors once inside `KafkaFraudPipeline.quarantinePoisonPill`, emit to `novaris.tx.dlq`, and return `nil` |
| **`TestStandardTopicsCatalog` fails after adding fraud decision topics** | Existing Phase 2 Day 15–17 tests assert `len(GetStandardTopics(...)) == 8` | Keep `GetStandardTopics` at `8` Phase 2 topics cleanly and expose Day 52 topics via `GetFraudDecisionTopics` + `GetAllPlatformTopics` (`11` total) |
| **`go test -race` fails on Windows (`cc1.exe: sorry, unimplemented: 64-bit mode`)** | MinGW 32-bit GCC installed on host `PATH` lacks 64-bit `-race` CGO support | Run `go test ./services/gateway/...` cleanly without `-race` locally, or execute `go test -race` inside WSL2 / Linux CI runners |

---

## 11. Day 53 — Circuit Breaker Wiring & Multi-Factor Rule Fallback (`verifyday53` + `/v1/fault/mode`) ✅

### 11.1 Verify Go Gateway, CircuitBreaker, Fallback Rules & Build `verifyday53` CLI

#### Windows PowerShell:
```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris"

# 1. Run all Go resilience unit tests (fallback_rules_test.go + breaker) & full-stack Day 53 gateway test
go test -v ./services/gateway/internal/resilience/...
go test -v -run "TestDay53|TestDay32" ./services/gateway

# 2. Verify clean compilation of the 5-stage live cross-process Day 53 verifier CLI
go build -o "$env:TEMP\verifyday53.exe" ./services/gateway/cmd/verifyday53
```

#### Linux / macOS / WSL2 Bash:
```bash
go test -v ./services/gateway/internal/resilience/...
go test -v -run "TestDay53|TestDay32" ./services/gateway
go build -o /tmp/verifyday53 ./services/gateway/cmd/verifyday53
```

---

### 11.2 Execute Combined Pytest Suite (`57/57 PASSED`) & Python Circuit Breaker Certifier (`cli_circuit_breaker`)

#### Windows PowerShell:
```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"

# 1. Complete Phase 4 pytest regression suite (Days 43–53: 57/57 PASSED)
.\.venv\Scripts\python.exe -m pytest -v

# 2. Day 53 Circuit Breaker & Fault Injection tests only (5/5 PASSED)
.\.venv\Scripts\python.exe -m pytest tests/test_day53_circuit_breaker.py -v

# 3. Execute 4-Stage Python Circuit Breaker Audit CLI & regenerate JSON/MD reports
.\.venv\Scripts\python.exe -m app.cli_circuit_breaker --requests 60
.\.venv\Scripts\python.exe -m app.cli_circuit_breaker --json
```

#### Linux / macOS / WSL2 Bash:
```bash
cd services/fraud-ml
./.venv/bin/python -m pytest -v
./.venv/bin/python -m pytest tests/test_day53_circuit_breaker.py -v
./.venv/bin/python -m app.cli_circuit_breaker --requests 60
```

*Expected CLI summary:* `4/4 PASSED` | `D53-PY-01: 0 AST leaks across 5 files` | `D53-PY-02: healthy=200, error_503=503, latency_timeout=92.0ms, recovered=200` | `D53-PY-03: 6/6 rule parity` | `D53-PY-04: ML P99=1.9927ms (<12ms), Fallback OPEN Mean=0.014ms (97.34x speedup, self_healed=True)`.

---

### 11.3 One-Command Cross-Process End-to-End CI Verification (`verify_day53_breaker.ps1` / `.sh`)

> Runs all Go Gateway/Enrichment/Settlement tests, builds `verifyday53`, runs `57/57` Python tests, regenerates `day53_circuit_breaker_metrics.json`, boots a live FastAPI Uvicorn server on `:18090`, drives Go's `verifyday53` through simulated HTTP `503` & `45 ms` latency tarpits -> deterministic rule fallback -> `HALF_OPEN -> CLOSED` auto-recovery, and audits all `10/10` Jupyter notebooks!

#### Windows PowerShell:
```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris"
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\fraud_ml\verify_day53_breaker.ps1
```

#### Linux / macOS / WSL2 Bash:
```bash
bash ./scripts/fraud_ml/verify_day53_breaker.sh
```

---

### 11.4 Interactive Two-Terminal Live Fault-Injection Probes (`/v1/fault/mode` & `verifyday53`)

#### Terminal 1 — Boot Live FastAPI + C++ ONNX + TreeSHAP + Feast + Fault Hooks (`:8090`):
```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"
.\.venv\Scripts\python.exe -m uvicorn app.main:app --host 127.0.0.1 --port 8090 --log-level warning
```

#### Terminal 2 — Run Compiled Go `verifyday53` Live + Inspect `/v1/fault/status` & `/v1/fallback/score`:
```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris"

# 1. Execute 5-stage live Go <-> Python Circuit Breaker verification (`5/5 CERTIFIED_PASSED`)
go run ./services/gateway/cmd/verifyday53 -ml-url http://127.0.0.1:8090

# 2. Inspect Python fault-injection counters over live HTTP
Invoke-RestMethod -Uri "http://127.0.0.1:8090/v1/fault/status" -Method Get

# 3. Simulate HTTP 503 outage manually, verify /v1/score fails with 503, then restore healthy
Invoke-RestMethod -Uri "http://127.0.0.1:8090/v1/fault/mode" -Method Post -ContentType "application/json" -Body '{"mode":"error_503","delay_ms":0,"reason":"manual-test"}'
try {
    Invoke-RestMethod -Uri "http://127.0.0.1:8090/v1/score" -Method Post -ContentType "application/json" -Body '{"transaction_id":"tx-m1","account_id":"a1","amount_cents":4500}'
} catch {
    Write-Host ("Simulated Outage HTTP Status: " + [int]$_.Exception.Response.StatusCode) -ForegroundColor Yellow
}
Invoke-RestMethod -Uri "http://127.0.0.1:8090/v1/fault/mode" -Method Post -ContentType "application/json" -Body '{"mode":"healthy","delay_ms":0,"reason":"manual-restore"}'

# 4. Audit Python rule fallback endpoint directly against Go parity
$fbReq = @{
    payload = @{ transaction_id = "tx-fb-test"; account_id = "acct-1"; amount_cents = 750000; velocity_5m = 2; device_trust = "trusted" }
    fallback_reason = "manual_audit"
} | ConvertTo-Json -Depth 4
Invoke-RestMethod -Uri "http://127.0.0.1:8090/v1/fallback/score" -Method Post -ContentType "application/json" -Body $fbReq
```

#### Equivalent Linux / macOS `curl` Probes:
```bash
curl -s http://127.0.0.1:8090/v1/fault/status | jq .
curl -s -X POST http://127.0.0.1:8090/v1/fallback/score \
  -H "Content-Type: application/json" \
  -d '{"payload":{"transaction_id":"tx-fb-1","account_id":"acct-1","amount_cents":3000000,"velocity_5m":1,"device_trust":"trusted"},"fallback_reason":"curl_audit"}' | jq .
```

---

### 11.5 Execute Day 53 Notebook & Audit All `10/10` Notebooks (`57` PNG Charts)

```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"

# Audit all 10 notebooks (Days 44–53) confirming zero cell errors and 57 PNG figures
.\.venv\Scripts\python.exe -c "import json, pathlib; nbs=sorted(pathlib.Path('notebooks').glob('*.ipynb')); [print(f.name, 'cells='+str(len(d['cells'])), 'png='+str(sum(1 for c in d['cells'] for o in c.get('outputs',[]) if 'image/png' in o.get('data',{}))), 'err='+str(sum(1 for c in d['cells'] for o in c.get('outputs',[]) if o.get('output_type')=='error'))) for f in nbs for d in [json.loads(f.read_text('utf-8'))]]"
```

---

### 11.6 Go <-> Python Rule Parity, Gateway Resilience Telemetry & Quantitative Spot Probes

```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"

# 1. Verify W7-AUD-01 AST isolation cleanly across all 5 runtime modules (including rule_fallback.py)
.\.venv\Scripts\python.exe -c "from app.week7_audit import audit_serving_ast_excludes_training_imports; leaks = audit_serving_ast_excludes_training_imports(target_files=('main.py','onnx_serving.py','shap_explainer.py','kafka_bridge.py','rule_fallback.py')); assert leaks == []; print('AST Trainer Leaks:', leaks)"

# 2. Prove deterministic rule fallback decisions across CLEARED ($22) / REVIEW ($7.5k, 15/5m, untrusted+geo) / DECLINED ($30k, 30/5m)
.\.venv\Scripts\python.exe -c "from app.rule_fallback import evaluate_fallback_rules; from app.schemas import FraudScoreRequest; cases=[(2200,1,'trusted',None,None),(750000,2,'trusted',None,None),(120000,1,'untrusted',35.67,139.65),(3000000,30,'untrusted',None,None)]; [print(f'\${a/100:8,.2f} vel={v:2d} trust={t:9s} -> {r.decision.value:8s} ({r.risk_score:.1f}) {r.triggered_rules}') for a,v,t,la,lo in cases for r in [evaluate_fallback_rules(FraudScoreRequest(transaction_id='t',account_id='a',amount_cents=a,velocity_5m=v,device_trust=t,ip_latitude=la,ip_longitude=lo))]]"

# 3. Inspect Go Gateway live resilience telemetry (`GET /v1/resilience/status`) when Go Gateway is running on :8080
Invoke-RestMethod -Uri "http://127.0.0.1:8080/v1/resilience/status" -Method Get | ConvertTo-Json -Depth 5
```

#### Equivalent Linux / macOS Bash Verification:
```bash
bash ./scripts/fraud_ml/verify_day53_breaker.sh
cd services/fraud-ml
./.venv/bin/python -c "from app.rule_fallback import evaluate_fallback_rules; from app.schemas import FraudScoreRequest; print(evaluate_fallback_rules(FraudScoreRequest(transaction_id='t',account_id='a',amount_cents=750000,velocity_5m=2)).model_dump_json(indent=2))"
```

---

### 11.7 Day 53 Troubleshooting Matrix

| Symptom Observed | Root Cause | Clean Fix |
| :--- | :--- | :--- |
| **`HTTP 422` when Go `verifyday53` posts to `POST /v1/fault/mode`** | Strict `extra="forbid"` or `delay_ms >= 10` rejecting `delay_ms: 0` recovery calls containing `"injected_by"` | `FaultModeRequest` configures `extra="ignore"`, `ge=0`, and explicit optional `injected_by` |
| **`X-Fault-Mode: error_503` missing on HTTP `503` chaos replies** | Modifying `response.headers` before raising `HTTPException` leaves headers stripped by Starlette handler | Pass `headers={"X-Fault-Mode": "error_503"}` directly inside `raise HTTPException(...)` |
| **`/v1/fault/mode` freezes while latency chaos load runs** | Synchronous `time.sleep()` blocks AnyIO worker threads | Use async coroutine `await asyncio.sleep(delay_ms / 1000.0)` inside `async def _execute_score_request` |
| **Day 1–42 Go integration tests fail if Fraud ML is unreachable** | Wiring global `fraudScorer` inside unit test fixtures without restoring | Keep `GetFraudScorer() == nil` as clean pass-through and restore `defer SetFraudScorer(prevScorer)` |
| **`TestEvaluateFallbackRules` / `D53-PY-03` thresholds diverge** | Editing `fallback_rules.go` without updating `app/rule_fallback.py` | Keep both identical and re-run `verify_day53_breaker.{ps1,sh}` after any policy change |

---

## 12. Day 54 — Model Tuning & Blueprint Threshold Calibration (`0-30 / 30-70 / 70-100`)

> **Goal:** Prove `scikit-learn` Precision-Recall curve calibration (`PR-AUC = 0.845239`), enforce NOVARIS Blueprint `[0, 30) CLEARED / [30, 70) REVIEW / [70, 100] DECLINED` matching `migrations/002_fraud_and_features.sql`, verify `0` ONNX vs XGBoost boundary flips at `@30` & `@70`, run `62/62` Python + Gateway Go tests, run `cmd/verifyday54` (`5/5`), and audit `11/11` notebooks (`71` PNG charts).

### 12.1 Verify Go Gateway Integration Test (`thresholds_day54_test.go`) & Build `verifyday54`

#### Windows PowerShell:
```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris"

# 1. Run Day 54 5-Layer Gateway Blueprint 0-30/30-70/70-100 test + core Go packages
go test -v -run TestDay54 ./services/gateway
go test ./services/gateway/internal/resilience/... ./services/gateway/internal/streaming/... ./services/gateway/internal/enrichment/... ./services/enrichment/... ./services/settlement/...

# 2. Verify clean compilation of the 5-stage live cross-process Day 54 verifier CLI
go build -o "$env:TEMP\verifyday54.exe" ./services/gateway/cmd/verifyday54
```

#### Linux / macOS / WSL2 Bash:
```bash
go test -v -run TestDay54 ./services/gateway
go build -o /tmp/verifyday54 ./services/gateway/cmd/verifyday54
```

---

### 12.2 Execute Combined Pytest Suite (`62/62 PASSED`) & `cli_thresholds`

#### Windows PowerShell:
```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"

# 1. Complete Phase 4 pytest regression suite (Days 43–54: 62/62 PASSED)
.\.venv\Scripts\python.exe -m pytest -v

# 2. Day 54 Threshold Calibration tests only (5/5 PASSED)
.\.venv\Scripts\python.exe -m pytest tests/test_day54_thresholds.py -v

# 3. Execute 4-Stage Precision-Recall Calibration CLI & refresh JSON/MD reports
.\.venv\Scripts\python.exe -m app.cli_thresholds
.\.venv\Scripts\python.exe -m app.cli_thresholds --json
```

*Expected CLI summary:* `4/4 PASSED` | `D54-CAL-01: 0 AST leaks across 6 modules (incl. score_bands.py)` | `D54-CAL-02: PR-AUC=0.8452, ROC-AUC=0.9825, MaxF1=0.8727 (@24.9), Flips@30=0, Flips@70=0` | `D54-CAL-03: Approve=84,988 (99.85%), Review=12 (0.014%), Decline=118 (Prec=0.9407, Combined Recall=0.8310)` | `D54-CAL-04: 7/7 boundaries matched, X-Score-Bands header=True`.

---

### 12.3 One-Command End-to-End CI Verification (`verify_day54_thresholds.ps1` / `.sh`)

```powershell
# Windows PowerShell:
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris"
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\fraud_ml\verify_day54_thresholds.ps1
```

```bash
# Linux / macOS / WSL2 Bash:
bash ./scripts/fraud_ml/verify_day54_thresholds.sh
```

---

### 12.4 Interactive Live `/v1/thresholds/*` & Go `verifyday54` Probes

#### Terminal 1 — Boot Live FastAPI + C++ ONNX + TreeSHAP + Feast (`:8090`):
```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"
.\.venv\Scripts\python.exe -m uvicorn app.main:app --host 127.0.0.1 --port 8090 --log-level warning
```

#### Terminal 2 — Probe `/v1/thresholds/*`, `X-Score-Bands`, & Go `verifyday54`:
```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris"

# 1. Inspect Blueprint threshold spec
Invoke-RestMethod -Uri "http://127.0.0.1:8090/v1/thresholds/spec" -Method Get | ConvertTo-Json -Depth 4

# 2. Evaluate exact boundaries (0-30 CLEARED / 30-70 REVIEW / 70-100 DECLINED)
@(0.0, 29.99, 30.0, 69.99, 70.0, 100.0) | ForEach-Object {
    Invoke-RestMethod -Uri "http://127.0.0.1:8090/v1/thresholds/evaluate" -Method Post -ContentType "application/json" -Body "{`"risk_score`": $_}"
}

# 3. Verify X-Score-Bands HTTP header on live /v1/score
$scoreReply = Invoke-WebRequest -Uri "http://127.0.0.1:8090/v1/score" -Method Post -ContentType "application/json" -Body '{"transaction_id":"tx-probe-54","account_id":"acct-1","amount_cents":2500}'
Write-Host ("X-Score-Bands Header: " + $scoreReply.Headers["X-Score-Bands"])

# 4. Run 5-stage live cross-process Go verifier (CERTIFIED_PASSED 5/5)
go run ./services/gateway/cmd/verifyday54 -ml-url http://127.0.0.1:8090
```

---

### 12.5 Audit All `11/11` Executed Jupyter Notebooks (`71` PNG Figures, `err=0`)

```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"
.\.venv\Scripts\python.exe -c "import json, pathlib; nbs=sorted(pathlib.Path('notebooks').glob('*.ipynb')); [print(f.name, 'cells='+str(len(d['cells'])), 'png='+str(sum(1 for c in d['cells'] for o in c.get('outputs',[]) if 'image/png' in o.get('data',{}))), 'err='+str(sum(1 for c in d['cells'] for o in c.get('outputs',[]) if o.get('output_type')=='error'))) for f in nbs for d in [json.loads(f.read_text('utf-8'))]]"
```

---

### 12.6 Advanced Calibration Diagnostics, AST Proof & Day 46–47 Spaced Recall One-Liners

```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"

# 1. Verify W7-AUD-01 static AST isolation across ALL 6 runtime modules (incl. score_bands.py)
.\.venv\Scripts\python.exe -c "from app.week7_audit import audit_serving_ast_excludes_training_imports; leaks = audit_serving_ast_excludes_training_imports(target_files=('main.py','onnx_serving.py','shap_explainer.py','kafka_bridge.py','rule_fallback.py','score_bands.py')); assert leaks == []; print('AST Trainer Leaks:', leaks)"

# 2. Prove pure-stdlib score_bands.py half-open intervals [0,30) / [30,70) / [70,100] with zero external imports
.\.venv\Scripts\python.exe -c "from app.score_bands import classify_score_to_band; [print(f'{s:7.2f} -> {r.decision.value:8s} ({r.band_range:6s}) blueprint={r.matches_blueprint_spec}') for s in (0.0, 29.99, 30.0, 50.0, 69.99, 70.0, 100.0) for r in [classify_score_to_band(s)]]"

# 3. Verify Settings fails fast if ops accidentally misconfigures approve_upper >= decline_lower
.\.venv\Scripts\python.exe -c "from app.config import Settings; import pytest; pytest.raises(ValueError, Settings, approve_upper_threshold=70.0, decline_lower_threshold=30.0); print('Inverted threshold validator guard: PASSED')"

# 4. Run offline scikit-learn PR calibration sweep & check 0 boundary flips at 0.30 & 0.70
.\.venv\Scripts\python.exe -c "from app.threshold_tuning import run_day54_threshold_calibration; r=run_day54_threshold_calibration(); print(f'Holdout={r.holdout_rows} | PR-AUC={r.onnx_pr_auc:.6f} | ROC-AUC={r.onnx_roc_auc:.6f} | Flips@30={r.xgb_vs_onnx_flips_at_30} | Flips@70={r.xgb_vs_onnx_flips_at_70} | Brier={r.brier_score_onnx:.8f}')"
```

#### Equivalent Linux / macOS `curl` & Python Diagnostics:
```bash
curl -s http://127.0.0.1:8090/v1/thresholds/spec | jq .
curl -s -X POST http://127.0.0.1:8090/v1/thresholds/evaluate \
  -H "Content-Type: application/json" \
  -d '{"fraud_probability": 0.6999}' | jq .
curl -i -s -X POST http://127.0.0.1:8090/v1/score \
  -H "Content-Type: application/json" \
  -d '{"transaction_id":"tx-curl-54","account_id":"acct-1","amount_cents":2500}' | grep -i "X-Score-Bands"
```

---

### 12.7 Day 54 Troubleshooting Matrix

| Symptom Observed | Root Cause | Clean Fix |
| :--- | :--- | :--- |
| **`POST /v1/score` throws error on partial `raw_tabular` missing `Time` / `V13..V28`** | `engineer_tabular_feature_row()` rejects incomplete feature dictionaries to prevent silent skew | Populate all 30 Kaggle keys (`Time, Amount, V1..V28`, e.g., `buildFraud541RawTabular()`) |
| **`POST /v1/explain` decodes empty fields in Go clients** | `/v1/explain` expects `ShapExplainRequest({"payload": ..., "top_k": 5})` and returns `"top_factors"` | Wrap transaction JSON under `"payload"` and unmarshal `top_factors` cleanly |
| **`predict_proba_onnx` raises `TypeError` during cutoff math** | `predict_proba_onnx` returns `(labels_int64, probs_float64)` 2-tuple | Unpack `_, probs_onnx = predict_proba_onnx(sess, X_test_f32)` before threshold checks |
| **`W7-AUD-01` AST check flags `score_bands.py`** | Importing `sklearn` / `numpy` alongside `classify_score_to_band` violates slim pod isolation | Keep offline PR analytics strictly inside `app/threshold_tuning.py` & stdlib inside `score_bands.py` |
| **Boot succeeds with `approve_upper >= decline_lower`** | Missing cross-field invariant check allows empty `REVIEW` band | Enforce `@model_validator` `validate_blueprint_threshold_ordering` inside `app/config.py` |

---

## 13. Day 55 — Load & Latency Testing (`Grafana k6`, Pure ASGI + `gc.freeze()`, `cmd/verifyday55`, & `c=32` Sweep) ✅

> **Certified Milestone Summary:** Proves **`Sub-12ms P99 achieved.`** under concurrent realistic volume across Grafana `k6 v1.8.3` (`HTTP P99 = 9.2388 ms`), compiled Go `cmd/verifyday55` (`Go TCP P99 = 5.825 ms`), 12-worker Go Gateway `TestDay55` (`FraudAI_P99 = 1.288 ms`), Python `c = 1..32` sweeps (peak `356.41 req/s` at `c=16`, `Max ASGI P99 = 4.5628 ms`), `66/66` Pytest, & `12/12` Notebooks (`20` visuals in Day 55)! See [`Day_55_Action_Log.md`](./Day_55_Action_Log.md) for the complete `5,075+`-line (`66`-section) textbook report.

### 13.1 Automated 5-Stage End-to-End CI Certification (`verify_day55_load.ps1` / `.sh`)

```powershell
# Windows PowerShell (Go Suites -> Live k6 -> Live cmd/verifyday55 -> 66 Pytest + cli_load_bench -> 12 Notebooks):
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris"
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\fraud_ml\verify_day55_load.ps1
```

```bash
# Linux / macOS / WSL2 Bash:
bash ./scripts/fraud_ml/verify_day55_load.sh
```

---

### 13.2 Live Grafana `k6 v1.8.3` Benchmark (`smoke` / `baseline` / `stress`)

```powershell
# Automated launcher (boots python -m app.main on :18090, polls /ready, runs k6, persists loadtests/baselines/k6_day55_*):
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris"
powershell -NoProfile -ExecutionPolicy Bypass -File .\loadtests\run_day55_fraud_bench.ps1 -Profile baseline

# Optional stress burst (multi-worker Linux/CI or high-capacity hosts):
powershell -NoProfile -ExecutionPolicy Bypass -File .\loadtests\run_day55_fraud_bench.ps1 -Profile stress

# Direct manual Grafana k6 invocation against an already running server:
k6 run -e PROFILE=baseline -e ML_URL=http://127.0.0.1:18090 loadtests/k6_fraud_scoring_benchmark.js
```

```bash
# Linux / macOS / WSL2 Bash:
bash ./loadtests/run_day55_fraud_bench.sh baseline
```

---

### 13.3 Cross-Process Go Verifier (`cmd/verifyday55`) & 12-Worker Gateway Test (`TestDay55`)

```powershell
# Terminal 1: Boot Windows Selector-Loop Uvicorn Fraud-ML server
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"
.\.venv\Scripts\python.exe -m app.main --host 127.0.0.1 --port 18090 --workers 1

# Terminal 2: Fire Go Keep-Alive Burst (800 reqs @ 120 req/s paced) + CircuitBreaker Endurance + Latency Audit
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris"
go run ./services/gateway/cmd/verifyday55 -ml-url http://127.0.0.1:18090 -workers 4 -requests 800 -target-rps 120 -sla-ms 12.0

# Run 12-worker full 5-layer Go Gateway stress test (240 authenticated checkouts in 0.49s):
go test -v -run TestDay55 ./services/gateway
```

---

### 13.4 Python Multi-Concurrency CLI (`cli_load_bench`), Pytest (`66/66`) & Notebook (`12/12`) Verification

```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"

# 1. Full Phase 4 Pytest suite (`Days 43-55`: 66/66 PASSED) & targeted Day 55 suite:
.\.venv\Scripts\python.exe -m pytest -v
.\.venv\Scripts\python.exe -m pytest -k "day55" -v

# 2. 4-Gate Load & Queueing Audit exporting reports/day55_load_benchmark_{metrics.json,report.md}:
.\.venv\Scripts\python.exe -m app.cli_load_bench --requests-per-level 200

# 3. Verify Little's Law & Kingman VUT queueing predictions interactively:
.\.venv\Scripts\python.exe -c "from app.benchmark_load import compute_littles_law_concurrency, compute_kingman_queue_delay_ms; print('L=', round(compute_littles_law_concurrency(110.89, 2.6743), 4), 'Wq_ms=', round(compute_kingman_queue_delay_ms(0.2965, 2.6743), 4))"

# 4. Re-execute Day 55 companion notebook (43 cells, 20 PNG charts, 0 errors):
.\.venv\Scripts\python.exe -m jupyter nbconvert --to notebook --execute --inplace --ExecutePreprocessor.kernel_name=novaris-fraud-ml notebooks/day55_load_latency_benchmark.ipynb
```

---

### 13.5 Advanced Queueing, Telemetry Header & AST One-Liners

```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"

# 1. Verify D55-LOAD-01 AST trainer isolation across all 6 serving runtime modules (0 leaks):
.\.venv\Scripts\python.exe -c "from app.week7_audit import audit_serving_ast_excludes_training_imports; leaks = audit_serving_ast_excludes_training_imports(target_files=('main.py','onnx_serving.py','shap_explainer.py','kafka_bridge.py','rule_fallback.py','score_bands.py')); assert leaks == []; print('D55 AST Leaks:', leaks)"

# 2. Parse committed k6 baseline JSON directly via Day 55 K6BaselineDigest loader:
.\.venv\Scripts\python.exe -c "from app.benchmark_load import load_k6_summary_report; d = load_k6_summary_report(); print(f'Profile={d.profile} | Reqs={d.total_http_requests} ({d.http_requests_per_sec} req/s) | HTTP_P99={d.http_score_p99_ms}ms | Thresholds={d.thresholds_passed}')"

# 3. Verify extended LatencyTelemetryResponse percentiles against live /v1/metrics/latency:
Invoke-RestMethod -Uri "http://127.0.0.1:18090/v1/metrics/latency" -Method Get | ConvertTo-Json -Depth 3
```

---

### 13.6 Day 55 Troubleshooting Matrix (`Quick Fix Reference`)

| Symptom Observed | Root Cause | Clean Fix |
| :--- | :--- | :--- |
| **Hidden PowerShell CI server shows `~2x` slower `k6 HTTP P99`** | Windows 11 schedules `-WindowStyle Hidden` jobs into `EcoQoS` E-cores | Assign `$StartedServer.PriorityClass = [System.Diagnostics.ProcessPriorityClass]::AboveNormal` (wired in CI scripts) |
| **Grafana `k6` exits with code `99`** | Latency threshold (`p(99)<12`) or `5xx` gate intentionally failed CI | Inspect `loadtests/baselines/k6_day55_fraud_ml_latest.json` & close competing heavy background workloads |
| **Go `verifyday55` reports high TCP P50 vs low ASGI P50** | Unpaced closed-loop bursts saturate TCP listen backlog (`Little's Law`) | Run open-loop pacing `-workers 4 -requests 800 -target-rps 120` & reuse `MaxIdleConnsPerHost` pools |
| **`day55_load_benchmark_report.md` renders literal newline/CR inside LaTeX** | Non-raw Python f-string parsed `\rho` as `\r` carriage return | Fixed cleanly using Python raw f-strings `rf"... ($\rho$) ..."` in `app/cli_load_bench.py` |

---

## 14. Day 56 — Phase 4 Capstone Review & E2E Sign-Off (`Fraud AI engine complete.`) ✅

### 14.1 One-Command Full 5-Stage Phase 4 Capstone CI Pipeline (`Go + k6 + phase4audit + 71 Pytest + 13 NBs`)

```powershell
# Windows PowerShell (`-NoNewWindow` + `AboveNormal` parity + 25x PEP 659 warmup):
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris"
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\capstone\run_day56_phase4_capstone.ps1

# Wrapper equivalent inside scripts/fraud_ml/:
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\fraud_ml\verify_day56_phase4_capstone.ps1
```

```bash
# Linux / macOS / WSL2 Bash (includes Go `-race` ThreadSanitizer!):
bash ./scripts/capstone/run_day56_phase4_capstone.sh
```

---

### 14.2 Go Phase 4 Master Integration Suite (`TestPhase4`) & Compiled Cross-Process `cmd/phase4audit`

```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris"

# 1. Master 5-Layer Go Gateway Capstone Suite (`Pillars 1-4` Fault Drill + `320` concurrent checkouts, FraudAI P99=1.212ms):
go test -v -count=1 -run TestPhase4_CapstoneMasterCertification ./services/gateway

# 2. Standalone Go CLI mock tests (`P4-GO-01..05` in-process verification):
go test -v -count=1 ./services/gateway/cmd/phase4audit/...

# 3. Live cross-process `cmd/phase4audit` against tuned FastAPI on `:18090` (`600` reqs @ `120.2 req/s`, Go TCP P99=6.881ms):
# (Terminal 1: Set-Location services/fraud-ml && .\.venv\Scripts\python.exe -m app.main --host 127.0.0.1 --port 18090 --workers 1)
go run ./services/gateway/cmd/phase4audit -ml-url http://127.0.0.1:18090 -workers 4 -requests 600 -target-rps 120 -sla-ms 12.0
go run ./services/gateway/cmd/phase4audit -ml-url http://127.0.0.1:18090 -json
```

---

### 14.3 Python 6-Gate Capstone Auditor (`app.cli_phase4_capstone`), Cumulative Pytest (`71/71`) & Notebook (`13/13`)

```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"

# 1. Run Day 56 Pytest suite (`5/5 PASSED`) and full cumulative Phase 4 suite (`71/71 PASSED`):
.\.venv\Scripts\python.exe -m pytest tests/test_day56_phase4_capstone.py -v
.\.venv\Scripts\python.exe -m pytest -v

# 2. Execute 6-Gate Master Capstone Audit (`P4-CAP-01..06` -> reports/phase4_capstone_*.{json,md}):
.\.venv\Scripts\python.exe -m app.cli_phase4_capstone
.\.venv\Scripts\python.exe -m app.cli_phase4_capstone --json

# 3. Re-execute Day 56 interactive notebook (`42` cells, `20` PNG figures -> `117` total Phase 4 charts, `0` errors):
.\.venv\Scripts\python.exe -m jupyter nbconvert --to notebook --execute --inplace --ExecutePreprocessor.kernel_name=novaris-fraud-ml notebooks/day56_phase4_capstone.ipynb
```

---

### 14.4 Interactive Python Verification Probes (`From Memory: SHAP`, `Explain: Cutoff Shift`, `Murmur2`, `AST`)

```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"

# 1. Verify From Memory (Live SHAP Efficiency Residual across CLEARED / REVIEW / DECLINED <= 1e-13):
.\.venv\Scripts\python.exe -c "from fastapi.testclient import TestClient; from app.main import create_app; from app.config import Settings;
with TestClient(create_app(Settings(environment='test'))) as c:
    for tier, amt, v5, tr in [('CLEARED',2500,1,'trusted'),('REVIEW',600000,5,'new'),('DECLINED',1250000,26,'untrusted')]:
        r = c.post('/v1/score', json={'transaction_id':f'tx-{tier}','account_id':'a1','amount_cents':amt,'velocity_5m':v5,'velocity_1h':v5*2,'device_trust':tr}).json()
        print(f'{tier:8s} | score={r[\"risk_score\"]:6.2f} | dec={r[\"decision\"]:8s} | err={r[\"shap_additivity_error\"]:.2e} | top1={r[\"explanation_factors\"][0][\"feature\"]}')"

# 2. Verify Explain (Lowering Approval Threshold Trade-Off across holdout 85,118 txns):
.\.venv\Scripts\python.exe -c "import json; sw=json.load(open('reports/day54_threshold_metrics.json'))['calibration']['threshold_sweep'];
[print(f'cutoff={pt[\"score_cutoff\"]:4.1f} | Prec={pt[\"precision\"]*100:5.2f}% | Rec={pt[\"recall\"]*100:5.2f}% | FP={pt[\"fp\"]:2d} | Alert={pt[\"alert_rate_pct\"]:.4f}% | Net=\${pt[\"net_savings_usd\"]:,.0f}') for pt in sw if pt['score_cutoff'] in (5.0, 15.0, 30.0, 70.0)]"

# 3. Verify P4-CAP-05 AST Zero-Trainer Enforcement across all 6 production runtime modules:
.\.venv\Scripts\python.exe -c "from app.week7_audit import audit_serving_ast_excludes_training_imports; leaks = audit_serving_ast_excludes_training_imports(target_files=('main.py','onnx_serving.py','shap_explainer.py','kafka_bridge.py','rule_fallback.py','score_bands.py')); assert leaks == []; print('AST Leaks:', leaks)"

# 4. Verify Little's Law & In-Process Async Multi-Concurrency Sub-12ms Sweep (c = 1, 8, 16):
.\.venv\Scripts\python.exe -c "from app.config import Settings; from app.benchmark_load import run_async_concurrency_sweep;
res, _ = run_async_concurrency_sweep(Settings(model_mode='onnx-runtime', environment='development'), concurrency_levels=(1,8,16), requests_per_level=120);
[print(f'c={r.concurrency:2d} | rps={r.throughput_rps:6.1f} | ORT_P99={r.ort_compute_p99_ms:.4f}ms | ASGI_P99={r.asgi_process_p99_ms:.4f}ms | SLA={r.within_12ms_sla_rate*100:.1f}%') for r in res]"
```

---

### 14.5 Live HTTP Probes (`Invoke-RestMethod` & `curl`), Environment Overrides & Audit Report Inspection

```powershell
# Boot live Windows Selector-Loop Uvicorn server (Terminal 1):
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"
.\.venv\Scripts\python.exe -m app.main --host 127.0.0.1 --port 18090 --workers 1

# Terminal 2: Inspect /ready, /v1/thresholds/spec, /v1/feast/status, & live /v1/score SHAP JSON
Invoke-RestMethod -Uri "http://127.0.0.1:18090/ready" -Method Get | ConvertTo-Json -Depth 3
Invoke-RestMethod -Uri "http://127.0.0.1:18090/v1/thresholds/spec" -Method Get | ConvertTo-Json -Depth 3
Invoke-RestMethod -Uri "http://127.0.0.1:18090/v1/feast/status" -Method Get | ConvertTo-Json -Depth 3
Invoke-RestMethod -Uri "http://127.0.0.1:18090/v1/score" -Method Post -ContentType "application/json" -Body '{"transaction_id":"tx-cli-probe","account_id":"acct-1","amount_cents":1250000,"velocity_5m":26,"velocity_1h":42,"device_trust":"untrusted"}' | ConvertTo-Json -Depth 4

# Verify sealed Day 56 JSON & Grafana k6 baselines from PowerShell:
Get-Content ".\reports\phase4_capstone_metrics.json" | ConvertFrom-Json | Select-Object service_version, passed_gates, total_gates, outcome_certified
```

```bash
# Linux / macOS / WSL2 curl equivalent:
curl -sS http://127.0.0.1:18090/ready | jq .
curl -sS -X POST http://127.0.0.1:18090/v1/score \
  -H "Content-Type: application/json" \
  -d '{"transaction_id":"tx-cli-probe","account_id":"acct-1","amount_cents":2500,"velocity_5m":1,"velocity_1h":2,"device_trust":"trusted"}' | jq .
```

---

### 14.6 Headless Audit of All `13/13` Jupyter Notebooks (`117` PNG Charts) & Production Docker Image Build

```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"

# 1. Confirm 13/13 notebooks & count all 117 embedded 140 DPI PNG visualizations (`0` errors):
@'
import json, pathlib
nbs = sorted(pathlib.Path("notebooks").glob("day*.ipynb"))
tot = 0
for p in nbs:
    nb = json.loads(p.read_text("utf-8"))
    pngs = sum(1 for c in nb["cells"] for o in c.get("outputs", []) if "image/png" in o.get("data", {}))
    errs = sum(1 for c in nb["cells"] for o in c.get("outputs", []) if o.get("output_type") == "error")
    assert errs == 0, f"{p.name} errored"
    tot += pngs
    print(f"{p.name}: cells={len(nb['cells'])} png={pngs} err={errs}")
print(f"VERIFIED: {len(nbs)} notebooks | {tot} total PNGs | 0 errors")
'@ | .\.venv\Scripts\python.exe -

# 2. Optional: Build hardened unprivileged python:3.11-slim Docker image for Phase 5 cluster deployment:
docker build -t novaris-fraud-ml:v0.3.0-day56 .
```

---

### 14.7 Day 56 Capstone Troubleshooting Matrix (`Quick Fix Reference`)

| Symptom Observed | Root Cause | Clean Fix |
| :--- | :--- | :--- |
| **`k6 HTTP P99` transiently exceeds `12 ms` while `ASGI P99` stays `3.5–5 ms`** | Win11 `-WindowStyle Hidden` triggers `EcoQoS` E-core throttling or AV scans compiled temp `.exe` | Launch Uvicorn & `k6` with `-NoNewWindow` + `AboveNormal` P-core priority & `25x` pre-warm (`run_day55_fraud_bench.ps1`) |
| **Test suite shows `pkg_version != "0.3.0-day56"`** | Stale editable install or un-refreshed Python bytecode cache | Re-run from `services/fraud-ml` using `.\.venv\Scripts\python.exe -m pytest` |
| **`cmd/phase4audit` fails `P4-GO-04` (`k6` digest check)** | `loadtests/baselines/k6_day55_fraud_ml_latest.json` missing or stale failure run | Run `.\loadtests\run_day55_fraud_bench.ps1 -Profile baseline` cleanly first (`or run_day56_phase4_capstone.ps1`) |
| **Notebook execution raises `KeyError: 'shap_value'`** | Wire schema key is `shap_log_odds` (`app/schemas.py`) | Already standardized cleanly across [`day56_phase4_capstone.ipynb`](../../../services/fraud-ml/notebooks/day56_phase4_capstone.ipynb) |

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
