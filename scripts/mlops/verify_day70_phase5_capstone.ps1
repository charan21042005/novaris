# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 5: DAY 70 PHASE 5 CAPSTONE MASTER VERIFIER (Windows PowerShell + WSL2)
# FILE: scripts/mlops/verify_day70_phase5_capstone.ps1
# PURPOSE: Certify ALL 5 Phase 5 Deliverables & Milestone Target End-to-End:
#   [1/6] Fraud-ML Days 66-70 Pytest Suite (`Retrain`, `MLflow`, `Drift`, `E2E`, `Capstone`)
#   [2/6] Day 70 CLI Full Loop Re-Run + Canonical Capstone JSON/MD Emission
#   [3/6] WSL2 Apache Airflow 2.10.4 Full DagBag + Live `airflow dags test`
#   [4/6] Go Gateway `cmd/phase5audit` (`6/6` Bi-Directional WS Push + SHAP + MLOps)
#   [5/6] Full Go Phase 5 Test Suite (`internal/ws`, `triage`, `mlops`, `Day 59-70`)
#   [6/6] React 19 `tsc`, Complete Vitest Suite & Vite Build (`echarts-vendor` Lock)
# ==============================================================================

# Halt immediately on any non-terminating PowerShell exception so failures never hide:
$ErrorActionPreference = "Stop"

# Resolve monorepo root cleanly relative to `scripts/mlops/` & construct WSL2 path:
$RepoRoot = (Resolve-Path (Join-Path $PSScriptRoot "..\..")).Path
$FraudMlDir = Join-Path $RepoRoot "services\fraud-ml"
$FraudMlPy = Join-Path $FraudMlDir ".venv\Scripts\python.exe"
$GatewayDir = Join-Path $RepoRoot "services\gateway"
$FrontendDir = Join-Path $RepoRoot "frontend"
$WslRepo = ([regex]::Replace($RepoRoot, "^([A-Za-z]):", { param($m) "/mnt/" + $m.Groups[1].Value.ToLower() })) -replace "\\", "/"

# ------------------------------------------------------------------------------
# STAGE 1: Days 66-70 Python MLOps + Retrain + MLflow + Drift + E2E + Capstone Pytest
# ------------------------------------------------------------------------------
Write-Host "[1/6] Running Days 66-70 Fraud-ML pytest suite..." -ForegroundColor Cyan
Push-Location $FraudMlDir
& $FraudMlPy -m pytest -v "tests/test_day66_retrain_pipeline.py" "tests/test_day67_mlflow_registry.py" "tests/test_day68_drift_monitor.py" "tests/test_day69_mlops_integration.py" "tests/test_day70_phase5_capstone.py"
if ($LASTEXITCODE -ne 0) { Pop-Location; throw "Days 66-70 Fraud-ML pytest failed ($LASTEXITCODE)" }

# ------------------------------------------------------------------------------
# STAGE 2: Live Day 70 CLI Execution & Canonical JSON Receipt Sealing
# ------------------------------------------------------------------------------
# Generates `day70_phase5_capstone_report.json` read cleanly by Go Stage 4 (`cmd/phase5audit`):
Write-Host "[2/6] Running Day 70 Phase 5 Capstone CLI & Full Loop Re-Run..." -ForegroundColor Cyan
& $FraudMlPy -m app.cli_phase5_capstone
if ($LASTEXITCODE -ne 0) { Pop-Location; throw "cli_phase5_capstone failed ($LASTEXITCODE)" }
Pop-Location

# ------------------------------------------------------------------------------
# STAGE 3: WSL2 Apache Airflow 2.10.4 Full DagBag & Live Closed-Loop Execution
# ------------------------------------------------------------------------------
# Uses isolated `/tmp` Ext4 SQLite DB inside Ubuntu to eliminate Windows 9P lock errors:
Write-Host "[3/6] Running WSL2 Apache Airflow 2.10.4 DagBag & E2E DAG test..." -ForegroundColor Cyan
wsl -d Ubuntu -- ~/.venvs/novaris-airflow/bin/pytest -v "$WslRepo/services/mlops/airflow/tests/"
if ($LASTEXITCODE -ne 0) { throw "Airflow WSL2 test suite failed ($LASTEXITCODE)" }

@'
set -euo pipefail
export PATH="$HOME/.venvs/novaris-airflow/bin:$PATH"
export AIRFLOW_HOME="/tmp/novaris_airflow_d70_home"
export AIRFLOW__CORE__DAGS_FOLDER="__WSL_REPO_ROOT__/services/mlops/airflow/dags"
export AIRFLOW__CORE__LOAD_EXAMPLES="False"
export AIRFLOW__DATABASE__SQL_ALCHEMY_CONN="sqlite:////tmp/novaris_airflow_d70_home/airflow.db"
mkdir -p "$AIRFLOW_HOME"
airflow db migrate >/dev/null
airflow dags test novaris_day69_e2e_mlops_loop 2027-01-02 >/dev/null
'@ -replace "__WSL_REPO_ROOT__", $WslRepo | & wsl -d Ubuntu -e bash -c "tr -d '\r' | bash -s"
if ($LASTEXITCODE -ne 0) { throw "Airflow Day 70 E2E DAG execution failed ($LASTEXITCODE)" }

# ------------------------------------------------------------------------------
# STAGE 4 & 5: Go Gateway `go vet`, `cmd/phase5audit` & Days 59-70 Route Tests
# ------------------------------------------------------------------------------
Write-Host "[4/6] Running Go cmd/phase5audit Capstone CLI..." -ForegroundColor Cyan
Push-Location $GatewayDir
# Static type & format safety verification across all Go services packages:
go vet ./...
if ($LASTEXITCODE -ne 0) { Pop-Location; throw "go vet failed" }
# Exercises real RFC 6455 sockets, 60/60 fan-out, SHAP invariants, & MLOps receipts:
go run ./cmd/phase5audit
if ($LASTEXITCODE -ne 0) { Pop-Location; throw "cmd/phase5audit failed" }

Write-Host "[5/6] Running Go Gateway Phase 5 Test Suite (Days 59-70)..." -ForegroundColor Cyan
go test -v -count=1 ./internal/ws ./internal/triage ./internal/mlops
if ($LASTEXITCODE -ne 0) { Pop-Location; throw "Go internal packages failed" }
go test -v -count=1 -run "TestDay(59|60|61|62|63|64|65|66|67|68|69)|TestPhase5" .
if ($LASTEXITCODE -ne 0) { Pop-Location; throw "Go Phase 5 root integration tests failed" }
Pop-Location

# ------------------------------------------------------------------------------
# STAGE 6: Frontend TypeScript Strict Check, 38/38 Vitest & Vite Bundle Lock
# ------------------------------------------------------------------------------
Write-Host "[6/6] Running Frontend Strict TypeScript, Full Vitest & Vite Build..." -ForegroundColor Cyan
Push-Location $FrontendDir
npm run typecheck
if ($LASTEXITCODE -ne 0) { Pop-Location; throw "Frontend typecheck failed" }
npm run test
if ($LASTEXITCODE -ne 0) { Pop-Location; throw "Frontend Vitest failed" }
# Verifies tree-shaken `echarts-vendor` remains locked cleanly under 200 kB gzip:
npm run build
if ($LASTEXITCODE -ne 0) { Pop-Location; throw "Frontend build failed" }
Pop-Location

Write-Host "PHASE_5_CAPSTONE_VERIFIED :: Frontend + MLOps complete." -ForegroundColor Green
