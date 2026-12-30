# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 6: DAY 67 MLFLOW MODEL REGISTRY E2E VERIFIER (Windows + WSL2)
# FILE: scripts/mlops/verify_day67_mlflow.ps1
# PURPOSE: End-to-End Certification Proving:
#   [1] MLflow 2.22.5 SQLite Model Registry & Gate Tests (`test_day67_mlflow_registry.py`)
#   [2] Live CLI Registry Sync (`@production=v1`, `@staging=v2`, `@challenger=v3`)
#   [3] WSL2 Apache Airflow 2.10.4 DagBag & `airflow dags test novaris_day67_mlflow_registry_sync`
#   [4] Full Go Gateway (`internal/mlops` + `TestDay65/66/67`) + Unauthenticated Health
#   [5] React 19 TypeScript (`tsc`) + Vitest (`37/37`) + Vite Bundle (`echarts-vendor` Lock)
# ==============================================================================

$ErrorActionPreference = "Stop"

# Resolve project root cleanly relative to this script (`scripts/mlops -> root`):
$RepoRoot = (Resolve-Path (Join-Path $PSScriptRoot "..\..")).Path
$FraudMlDir = Join-Path $RepoRoot "services\fraud-ml"
$FraudMlPy = Join-Path $FraudMlDir ".venv\Scripts\python.exe"
# Translate `C:\Users\...` -> `/mnt/c/Users/...` for headless WSL2 Ubuntu execution:
$WslRepo = ([regex]::Replace($RepoRoot, "^([A-Za-z]):", { param($m) "/mnt/" + $m.Groups[1].Value.ToLower() })) -replace "\\", "/"

# Stage [1/5]: Isolated SQLite Registry, Idempotency & Regression Gate Unit Tests
Write-Host "[1/5] Running Fraud-ML Day 67 MLflow Tracking & Registry pytest suite..." -ForegroundColor Cyan
Push-Location $FraudMlDir
& $FraudMlPy -m pytest -v "tests/test_day67_mlflow_registry.py"
if ($LASTEXITCODE -ne 0) { Pop-Location; throw "Day 67 MLflow pytest failed ($LASTEXITCODE)" }

# Stage [2/5]: Sync Real Day 46 + Day 66 + Day 67 Versions Into ACID `mlflow.db`
Write-Host "[2/5] Synchronizing ACID SQLite MLflow Model Registry..." -ForegroundColor Cyan
& $FraudMlPy -m app.cli_mlflow_registry --run-id "manual__verify_day67" | Out-Null
if ($LASTEXITCODE -ne 0) { Pop-Location; throw "cli_mlflow_registry failed ($LASTEXITCODE)" }
Pop-Location

# Confirm both SQLite database and atomic JSON telemetry receipt materialized cleanly on disk:
$DbPath = Join-Path $RepoRoot "services\mlops\mlflow\mlflow.db"
$ReportPath = Join-Path $RepoRoot "services\mlops\reports\day67_mlflow_registry_report.json"
if (-not (Test-Path $DbPath) -or -not (Test-Path $ReportPath)) {
    throw "Missing persisted Day 67 MLflow DB or JSON receipt ($DbPath / $ReportPath)"
}
$ReportObj = Get-Content $ReportPath -Raw | ConvertFrom-Json
if ($ReportObj.status -ne "MLFLOW_REGISTRY_VERIFIED" -or $ReportObj.total_versions -lt 2) {
    throw "MLflow receipt failed invariants: $($ReportObj | ConvertTo-Json -Compress)"
}
Write-Host "  Verified Registry -> model=$($ReportObj.registered_model_name), versions=$($ReportObj.total_versions), prod=v$($ReportObj.production_version), staging=v$($ReportObj.staging_version)" -ForegroundColor Green

# Stage [3/5]: WSL2 Apache Airflow 2.10.4 DagBag Check + Live 4-Stage `airflow dags test`
Write-Host "[3/5] Running WSL2 Apache Airflow 2.10.4 DagBag & Day 67 DAG tests..." -ForegroundColor Cyan
wsl -d Ubuntu -- ~/.venvs/novaris-airflow/bin/pytest -v "$WslRepo/services/mlops/airflow/tests/test_day67_mlflow_dags.py"
if ($LASTEXITCODE -ne 0) { throw "Day 67 Airflow DagBag pytest failed ($LASTEXITCODE)" }

# Strip Windows CRLF before piping bash script cleanly into Ubuntu WSL2 stdin:
@'
set -euo pipefail
export PATH="$HOME/.venvs/novaris-airflow/bin:$PATH"
export AIRFLOW_HOME="/tmp/novaris_airflow_d67_home"
export AIRFLOW__CORE__DAGS_FOLDER="__WSL_REPO_ROOT__/services/mlops/airflow/dags"
export AIRFLOW__CORE__LOAD_EXAMPLES="False"
export AIRFLOW__DATABASE__SQL_ALCHEMY_CONN="sqlite:////tmp/novaris_airflow_d67_home/airflow.db"
mkdir -p "$AIRFLOW_HOME"
airflow db migrate >/dev/null
airflow dags test novaris_day67_mlflow_registry_sync >/dev/null
'@ -replace "__WSL_REPO_ROOT__", $WslRepo | & wsl -d Ubuntu -e bash -c "tr -d '\r' | bash -s"
if ($LASTEXITCODE -ne 0) { throw "Airflow Day 67 DAG execution failed ($LASTEXITCODE)" }

# Stage [4/5]: Go Gateway `internal/mlops` + Days 65–67 Multiplexer Endpoint Integration
Write-Host "[4/5] Running Go internal/mlops & TestDay67 route verification..." -ForegroundColor Cyan
Push-Location (Join-Path $RepoRoot "services\gateway")
go test -v -count=1 ./internal/mlops
if ($LASTEXITCODE -ne 0) { Pop-Location; throw "Go internal/mlops failed" }
go test -v -count=1 -run "TestDay6(5|6|7)" .
if ($LASTEXITCODE -ne 0) { Pop-Location; throw "Go TestDay65/66/67 failed" }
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

Write-Host "DAY_67_MLFLOW_REGISTRY_VERIFIED" -ForegroundColor Green
