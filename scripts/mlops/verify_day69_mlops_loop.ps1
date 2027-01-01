# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 6: DAY 69 E2E MLOPS INTEGRATION VERIFIER (Windows PowerShell + WSL2)
# FILE: scripts/mlops/verify_day69_mlops_loop.ps1
# PURPOSE: End-to-End Certification Proving All 5 MLOps Layers Work Together:
#   [1] Fraud-ML Hot-Reload & Closed-Loop Pytest Suite (`test_day69_mlops_integration.py`)
#   [2] Live Retrain -> Register -> Promote -> Hot-Reload -> /v1/score CLI Receipt
#   [3] WSL2 Apache Airflow 2.10.4 DagBag & `airflow dags test novaris_day69_e2e_mlops_loop`
#   [4] Full Go Gateway (`internal/mlops` + `TestDay65/66/67/68/69`)
#   [5] React 19 TypeScript (`tsc`) + Vitest + Vite Bundle (`echarts-vendor` Lock)
# ==============================================================================

$ErrorActionPreference = "Stop"

# Resolve project root cleanly relative to this script (`scripts/mlops -> root`):
$RepoRoot = (Resolve-Path (Join-Path $PSScriptRoot "..\..")).Path
$FraudMlDir = Join-Path $RepoRoot "services\fraud-ml"
$FraudMlPy = Join-Path $FraudMlDir ".venv\Scripts\python.exe"
$WslRepo = ([regex]::Replace($RepoRoot, "^([A-Za-z]):", { param($m) "/mnt/" + $m.Groups[1].Value.ToLower() })) -replace "\\", "/"

# Stage [1/5]: Pytest Zero-Downtime Hot-Reload, Fail-Closed SHA-256 & E2E Loop
Write-Host "[1/5] Running Fraud-ML Day 69 integration pytest suite..." -ForegroundColor Cyan
Push-Location $FraudMlDir
& $FraudMlPy -m pytest -v "tests/test_day69_mlops_integration.py"
if ($LASTEXITCODE -ne 0) { Pop-Location; throw "Day 69 integration pytest failed ($LASTEXITCODE)" }

# Stage [2/5]: Execute Full Drift -> Retrain -> MLflow -> Live Hot-Reload Loop CLI
Write-Host "[2/5] Running live Day 69 E2E closed-loop orchestrator..." -ForegroundColor Cyan
& $FraudMlPy -m app.cli_mlops_loop --run-id "manual__verify_day69" --sample-size 4000 --n-estimators 120
if ($LASTEXITCODE -ne 0) { Pop-Location; throw "cli_mlops_loop failed ($LASTEXITCODE)" }
Pop-Location

$ReportPath = Join-Path $RepoRoot "services\mlops\reports\day69_mlops_integration_report.json"
if (-not (Test-Path $ReportPath)) {
    throw "Missing Day 69 JSON integration receipt ($ReportPath)"
}
$ReportObj = Get-Content $ReportPath -Raw | ConvertFrom-Json
if ($ReportObj.status -ne "MLOPS_INTEGRATION_VERIFIED" -or -not $ReportObj.new_model_reached_scoring_service -or -not $ReportObj.zero_downtime_verified) {
    throw "Day 69 integration receipt failed invariants: $($ReportObj | ConvertTo-Json -Compress)"
}
Write-Host "  Verified $($ReportObj.live_before_version) -> $($ReportObj.live_after_version) (sha=$($ReportObj.live_after_sha256_prefix), swap=$($ReportObj.live_swap_ms)ms)" -ForegroundColor Green

# Stage [3/5]: WSL2 Apache Airflow 2.10.4 DagBag Check + Live 5-Stage `airflow dags test`
Write-Host "[3/5] Running WSL2 Apache Airflow 2.10.4 DagBag & Day 69 DAG tests..." -ForegroundColor Cyan
wsl -d Ubuntu -- ~/.venvs/novaris-airflow/bin/pytest -v "$WslRepo/services/mlops/airflow/tests/test_day69_integration_dags.py"
if ($LASTEXITCODE -ne 0) { throw "Day 69 Airflow DagBag pytest failed ($LASTEXITCODE)" }

@'
set -euo pipefail
export PATH="$HOME/.venvs/novaris-airflow/bin:$PATH"
export AIRFLOW_HOME="/tmp/novaris_airflow_d69_home"
export AIRFLOW__CORE__DAGS_FOLDER="__WSL_REPO_ROOT__/services/mlops/airflow/dags"
export AIRFLOW__CORE__LOAD_EXAMPLES="False"
export AIRFLOW__DATABASE__SQL_ALCHEMY_CONN="sqlite:////tmp/novaris_airflow_d69_home/airflow.db"
mkdir -p "$AIRFLOW_HOME"
airflow db migrate >/dev/null
airflow dags test novaris_day69_e2e_mlops_loop 2027-01-01 >/dev/null
'@ -replace "__WSL_REPO_ROOT__", $WslRepo | & wsl -d Ubuntu -e bash -c "tr -d '\r' | bash -s"
if ($LASTEXITCODE -ne 0) { throw "Airflow Day 69 DAG execution failed ($LASTEXITCODE)" }

# Stage [4/5]: Go Gateway `internal/mlops` + Days 65–69 Multiplexer Endpoint Integration
Write-Host "[4/5] Running Go internal/mlops & TestDay65..69 route verification..." -ForegroundColor Cyan
Push-Location (Join-Path $RepoRoot "services\gateway")
go test -v -count=1 ./internal/mlops
if ($LASTEXITCODE -ne 0) { Pop-Location; throw "Go internal/mlops failed" }
go test -v -count=1 -run "TestDay6(5|6|7|8|9)" .
if ($LASTEXITCODE -ne 0) { Pop-Location; throw "Go TestDay65..69 failed" }
Pop-Location

# Stage [5/5]: React 19 Strict TypeScript Check, Vitest Suite & Vite Tree-Shaken Build
Write-Host "[5/5] Running Frontend TypeScript check, Vitest & Vite build..." -ForegroundColor Cyan
Push-Location (Join-Path $RepoRoot "frontend")
npm run typecheck
if ($LASTEXITCODE -ne 0) { Pop-Location; throw "Frontend typecheck failed" }
npm run test
if ($LASTEXITCODE -ne 0) { Pop-Location; throw "Frontend Vitest failed" }
npm run build
if ($LASTEXITCODE -ne 0) { Pop-Location; throw "Frontend build failed" }
Pop-Location

Write-Host "DAY_69_MLOPS_INTEGRATION_VERIFIED" -ForegroundColor Green
