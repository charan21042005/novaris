# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 6: DAY 68 EVIDENTLY AI DRIFT MONITORING E2E VERIFIER (Windows + WSL2)
# FILE: scripts/mlops/verify_day68_drift.ps1
# PURPOSE: End-to-End Certification Proving:
#   [1] Evidently AI 0.7.23 Data & Model Drift Surveillance (`test_day68_drift_monitor.py`)
#   [2] Live CLI Drift Evaluation -> Interactive HTML + Atomic JSON Receipts
#   [3] WSL2 Apache Airflow 2.10.4 DagBag & `airflow dags test novaris_day68_evidently_drift_monitor`
#   [4] Full Go Gateway (`internal/mlops` + `TestDay65/66/67/68`)
#   [5] React 19 TypeScript (`tsc`) + Vitest (`37/37`) + Vite Bundle (`echarts-vendor` Lock)
# ==============================================================================

$ErrorActionPreference = "Stop"

# Resolve project root cleanly relative to this script (`scripts/mlops -> root`):
$RepoRoot = (Resolve-Path (Join-Path $PSScriptRoot "..\..")).Path
$FraudMlDir = Join-Path $RepoRoot "services\fraud-ml"
$FraudMlPy = Join-Path $FraudMlDir ".venv\Scripts\python.exe"
$WslRepo = ([regex]::Replace($RepoRoot, "^([A-Za-z]):", { param($m) "/mnt/" + $m.Groups[1].Value.ToLower() })) -replace "\\", "/"

# Stage [1/5]: Pytest Evidently Data + Prediction Drift & Zero-Mock Sanity
Write-Host "[1/5] Running Fraud-ML Day 68 Evidently AI Drift pytest suite..." -ForegroundColor Cyan
Push-Location $FraudMlDir
& $FraudMlPy -m pytest -v "tests/test_day68_drift_monitor.py"
if ($LASTEXITCODE -ne 0) { Pop-Location; throw "Day 68 Evidently pytest failed ($LASTEXITCODE)" }

# Stage [2/5]: Generate Live Interactive HTML + Atomic JSON Drift Receipts
Write-Host "[2/5] Running live Evidently AI surveillance report generator..." -ForegroundColor Cyan
& $FraudMlPy -m app.cli_drift_monitor --run-id "manual__verify_day68" | Out-Null
if ($LASTEXITCODE -ne 0) { Pop-Location; throw "cli_drift_monitor failed ($LASTEXITCODE)" }
Pop-Location

$HtmlPath = Join-Path $RepoRoot "services\mlops\reports\day68_evidently_drift_report.html"
$ReportPath = Join-Path $RepoRoot "services\mlops\reports\day68_evidently_drift_report.json"
if (-not (Test-Path $HtmlPath) -or -not (Test-Path $ReportPath)) {
    throw "Missing Day 68 HTML or JSON drift receipt ($HtmlPath / $ReportPath)"
}
$ReportObj = Get-Content $ReportPath -Raw | ConvertFrom-Json
if ($ReportObj.status -ne "DRIFT_MONITOR_VERIFIED" -or -not $ReportObj.html_report_exists) {
    throw "Day 68 drift receipt failed invariants: $($ReportObj | ConvertTo-Json -Compress)"
}
Write-Host "  Verified Evidently v$($ReportObj.evidently_version) -> cols=$($ReportObj.monitored_features_count), baseline_drift=$($ReportObj.baseline_drift_detected), canary_drift=$($ReportObj.shifted_drift_detected) (pred_psi=$($ReportObj.shifted_prediction_psi))" -ForegroundColor Green

# Stage [3/5]: WSL2 Apache Airflow 2.10.4 DagBag Check + Live 4-Stage `airflow dags test`
Write-Host "[3/5] Running WSL2 Apache Airflow 2.10.4 DagBag & Day 68 DAG tests..." -ForegroundColor Cyan
wsl -d Ubuntu -- ~/.venvs/novaris-airflow/bin/pytest -v "$WslRepo/services/mlops/airflow/tests/test_day68_drift_dags.py"
if ($LASTEXITCODE -ne 0) { throw "Day 68 Airflow DagBag pytest failed ($LASTEXITCODE)" }

@'
set -euo pipefail
export PATH="$HOME/.venvs/novaris-airflow/bin:$PATH"
export AIRFLOW_HOME="/tmp/novaris_airflow_d68_home"
export AIRFLOW__CORE__DAGS_FOLDER="__WSL_REPO_ROOT__/services/mlops/airflow/dags"
export AIRFLOW__CORE__LOAD_EXAMPLES="False"
export AIRFLOW__DATABASE__SQL_ALCHEMY_CONN="sqlite:////tmp/novaris_airflow_d68_home/airflow.db"
mkdir -p "$AIRFLOW_HOME"
airflow db migrate >/dev/null
airflow dags test novaris_day68_evidently_drift_monitor >/dev/null
'@ -replace "__WSL_REPO_ROOT__", $WslRepo | & wsl -d Ubuntu -e bash -c "tr -d '\r' | bash -s"
if ($LASTEXITCODE -ne 0) { throw "Airflow Day 68 DAG execution failed ($LASTEXITCODE)" }

# Stage [4/5]: Go Gateway `internal/mlops` + Days 65–68 Multiplexer Endpoint Integration
Write-Host "[4/5] Running Go internal/mlops & TestDay65..68 route verification..." -ForegroundColor Cyan
Push-Location (Join-Path $RepoRoot "services\gateway")
go test -v -count=1 ./internal/mlops
if ($LASTEXITCODE -ne 0) { Pop-Location; throw "Go internal/mlops failed" }
go test -v -count=1 -run "TestDay6(5|6|7|8)" .
if ($LASTEXITCODE -ne 0) { Pop-Location; throw "Go TestDay65..68 failed" }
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

Write-Host "DAY_68_EVIDENTLY_DRIFT_VERIFIED" -ForegroundColor Green
