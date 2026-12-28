# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 6: DAY 65 AIRFLOW SETUP & SCHEDULED DAG VERIFICATION SCRIPT (PowerShell)
# FILE: scripts/mlops/verify_day65_airflow.ps1
# PURPOSE: Certifies Pure-Python DAG Pytest Suite (6/6), Real Apache Airflow
#          2.10.4 DagBag Import (0 Errors), Genuine Cron-Scheduled DAG Execution
#          (`scheduled__...` -> `success`), Go `/v1/mlops/airflow/status`,
#          TypeScript Strict Check, 37/37 Vitest & Vite Bundle!
# ==============================================================================

$ErrorActionPreference = "Stop"

$RepoRoot = (Resolve-Path (Join-Path $PSScriptRoot "..\..")).Path
$WslRepoRoot = "/mnt/" + $RepoRoot.Substring(0, 1).ToLower() + ($RepoRoot.Substring(2) -replace "\\", "/")
$GatewayDir = Join-Path $RepoRoot "services\gateway"
$FrontendDir = Join-Path $RepoRoot "frontend"
$ReportPath = Join-Path $RepoRoot "services\mlops\reports\day65_airflow_schedule_report.json"

Write-Host "==================================================================" -ForegroundColor Cyan
Write-Host " NOVARIS DAY 65 VERIFICATION: Apache Airflow Setup & Cron DAG Run  " -ForegroundColor Cyan
Write-Host "==================================================================" -ForegroundColor Cyan

# [1/4] Execute real Apache Airflow pytest + DagBag test suite inside WSL2 Ubuntu:
Write-Host "[1/4] Running Day 65 DAG & DagBag pytest suite inside WSL2 Ubuntu..." -ForegroundColor Yellow
$wslPytestCmd = @"
set -e
export PATH="$HOME/.venvs/novaris-airflow/bin:$PATH"
export NOVARIS_REPO_ROOT='$WslRepoRoot'
export AIRFLOW_HOME=~/.novaris_airflow
export AIRFLOW__CORE__DAGS_FOLDER='$WslRepoRoot/services/mlops/airflow/dags'
export AIRFLOW__CORE__LOAD_EXAMPLES=False
~/.venvs/novaris-airflow/bin/pytest -v '$WslRepoRoot/services/mlops/airflow/tests/test_day65_airflow_dags.py'
"@
$wslPytestCmd = $wslPytestCmd -replace "`r`n", "`n"
$wslPytestCmd | & wsl -d Ubuntu -e bash -c "tr -d '\r' | bash -s"
if ($LASTEXITCODE -ne 0) { throw "Airflow DAG pytest suite failed!" }

# [2/4] Boot real Airflow Metadata DB + Scheduler and verify genuine cron-scheduled run:
Write-Host "[2/4] Migrating Airflow DB, auditing zero import errors & waiting for scheduled cron run..." -ForegroundColor Yellow
$wslSchedCmd = @'
set -euo pipefail
export PATH="$HOME/.venvs/novaris-airflow/bin:$PATH"
export NOVARIS_REPO_ROOT='__WSL_REPO_ROOT__'
export AIRFLOW_HOME=~/.novaris_airflow
export AIRFLOW__CORE__DAGS_FOLDER="$NOVARIS_REPO_ROOT/services/mlops/airflow/dags"
export AIRFLOW__CORE__LOAD_EXAMPLES=False
export AIRFLOW__CORE__DAGS_ARE_PAUSED_AT_CREATION=False
export AIRFLOW__CORE__PARALLELISM=4
export AIRFLOW__SCHEDULER__DAG_DIR_LIST_INTERVAL=5
export AIRFLOW__SCHEDULER__SCHEDULER_IDLE_SLEEP_TIME=1
export AIRFLOW__WEBSERVER__WEB_SERVER_PORT=8088
mkdir -p "$AIRFLOW_HOME"

~/.venvs/novaris-airflow/bin/airflow db migrate >/dev/null
IMPORT_ERRS=$(~/.venvs/novaris-airflow/bin/airflow dags list-import-errors -o plain 2>&1 || true)
echo "  -> DagBag import check: $IMPORT_ERRS"
if echo "$IMPORT_ERRS" | grep -qE "Traceback|Error"; then
  echo "$IMPORT_ERRS" >&2
  exit 1
fi

~/.venvs/novaris-airflow/bin/airflow dags reserialize >/dev/null
~/.venvs/novaris-airflow/bin/airflow dags unpause novaris_day65_pipeline_heartbeat >/dev/null || true

SCHED_PID=""
cleanup_sched() {
  if [ -n "$SCHED_PID" ] && kill -0 "$SCHED_PID" 2>/dev/null; then
    kill "$SCHED_PID" 2>/dev/null || true
    wait "$SCHED_PID" 2>/dev/null || true
  fi
}
trap cleanup_sched EXIT

~/.venvs/novaris-airflow/bin/airflow scheduler >/tmp/novaris_airflow_sched.log 2>&1 &
SCHED_PID=$!

FOUND_SCHED=0
for i in $(seq 1 45); do
  sleep 2
  RUNS_JSON=$(~/.venvs/novaris-airflow/bin/airflow dags list-runs -d novaris_day65_pipeline_heartbeat -o json 2>/dev/null || echo '[]')
  if python3 -c "import json, sys; runs=json.loads(sys.argv[1]); ok=[r for r in runs if str(r.get('run_id','')).startswith('scheduled__') and r.get('state')=='success']; print('SCHEDULED_OK=' + str(len(ok))); sys.exit(0 if ok else 1)" "$RUNS_JSON" 2>/dev/null; then
    FOUND_SCHED=1
    break
  fi
done

if [ "$FOUND_SCHED" -ne 1 ]; then
  echo "Timed out waiting for scheduled__ DAG run! Scheduler tail:" >&2
  tail -n 40 /tmp/novaris_airflow_sched.log >&2 || true
  exit 1
fi

echo "  -> Verified Airflow DAG runs cleanly on cron schedule:"
~/.venvs/novaris-airflow/bin/airflow dags list-runs -d novaris_day65_pipeline_heartbeat -o table | head -n 10
'@
$wslSchedCmd = ($wslSchedCmd -replace "__WSL_REPO_ROOT__", $WslRepoRoot) -replace "`r`n", "`n"
$wslSchedCmd | & wsl -d Ubuntu -e bash -c "tr -d '\r' | bash -s"
if ($LASTEXITCODE -ne 0) { throw "Airflow real scheduled execution verification failed!" }

if (-not (Test-Path $ReportPath)) {
    throw "Expected persisted schedule receipt at $ReportPath"
}
$rep = Get-Content $ReportPath -Raw | ConvertFrom-Json
if ($rep.status -ne "HEALTHY_SCHEDULED" -or [int]$rep.scheduled_runs_count -lt 1) {
    throw "Expected HEALTHY_SCHEDULED report with scheduled_runs_count >= 1, got $($rep.status) / $($rep.scheduled_runs_count)"
}
Write-Host "  -> Persisted schedule receipt verified: run_id=$($rep.latest_run_id) scheduled_runs=$($rep.scheduled_runs_count)" -ForegroundColor Green

# [3/4] Verify Go Gateway internal/mlops + TestDay65 integration handler:
Write-Host "[3/4] Running Go internal/mlops & TestDay65 integration suite..." -ForegroundColor Yellow
Push-Location $GatewayDir
try {
    & go test -v -count=1 ./internal/mlops
    if ($LASTEXITCODE -ne 0) { throw "Go internal/mlops unit suite failed" }
    & go test -v -count=1 -run "TestDay65" .
    if ($LASTEXITCODE -ne 0) { throw "Go TestDay65 integration suite failed" }
} finally {
    Pop-Location
}

# [4/4] Verify Frontend strict TS, 37/37 Vitest & Vite production bundle:
Write-Host "[4/4] Running TypeScript strict check, 37/37 Vitest & Vite build..." -ForegroundColor Yellow
Push-Location $FrontendDir
try {
    & npm run typecheck
    if ($LASTEXITCODE -ne 0) { throw "Frontend tsc -b --noEmit failed" }
    & npm run test
    if ($LASTEXITCODE -ne 0) { throw "Frontend Vitest suite failed" }
    & npm run build
    if ($LASTEXITCODE -ne 0) { throw "Frontend Vite build failed" }
} finally {
    Pop-Location
}

Write-Host "DAY_65_AIRFLOW_SCHEDULE_VERIFIED" -ForegroundColor Green
