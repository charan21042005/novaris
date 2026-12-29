# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 6: DAY 66 NIGHTLY RETRAINING DAG E2E VERIFIER (Windows + WSL2)
# FILE: scripts/mlops/verify_day66_retraining.ps1
# PURPOSE: Certifies End-to-End Closed-Loop Retraining Automation:
#   [1] Fraud-ML Retraining & Calibration Unit Tests (test_day66_retrain_pipeline.py)
#   [2] WSL2 Apache Airflow DagBag + Quality Gate Tests (test_day66_retraining_dags.py)
#   [3] Live WSL2 `airflow scheduler` Scheduled Tick (`novaris_day66_nightly_retraining`)
#       Producing Fresh Candidate XGBoost + Verified `.onnx` + `day66_retraining_report.json`
#   [4] Full Go Gateway (`internal/mlops` + `TestDay65/66`) + React TS + Vitest + Vite
# ==============================================================================

$ErrorActionPreference = "Stop"
$RepoRoot = (Resolve-Path (Join-Path $PSScriptRoot "..\..")).Path
$FraudMlDir = Join-Path $RepoRoot "services\fraud-ml"
$FraudMlPy = Join-Path $FraudMlDir ".venv\Scripts\python.exe"
$WslRepo = ([regex]::Replace($RepoRoot, "^([A-Za-z]):", { param($m) "/mnt/" + $m.Groups[1].Value.ToLower() })) -replace "\\", "/"

Write-Host "[1/5] Running Fraud-ML Day 66 Retraining & ORT Parity pytest suite..." -ForegroundColor Cyan
Push-Location $FraudMlDir
& $FraudMlPy -m pytest -v "tests/test_day66_retrain_pipeline.py"
if ($LASTEXITCODE -ne 0) { Pop-Location; throw "Day 66 Fraud-ML pytest failed ($LASTEXITCODE)" }
Pop-Location

Write-Host "[2/5] Running WSL2 Apache Airflow 2.10.4 DagBag & Quality Gate tests..." -ForegroundColor Cyan
wsl -d Ubuntu -- ~/.venvs/novaris-airflow/bin/pytest -v "$WslRepo/services/mlops/airflow/tests/test_day66_retraining_dags.py"
if ($LASTEXITCODE -ne 0) { throw "Day 66 Airflow DagBag pytest failed ($LASTEXITCODE)" }

Write-Host "[3/5] Running live WSL2 Airflow Scheduler cron tick (novaris_day66_nightly_retraining)..." -ForegroundColor Cyan
$WslScript = @'
set -euo pipefail
export PATH="$HOME/.venvs/novaris-airflow/bin:$PATH"
export NOVARIS_REPO_ROOT="__WSL_REPO_ROOT__"
export AIRFLOW_HOME="/tmp/novaris_airflow_d66_home"
export AIRFLOW__CORE__DAGS_FOLDER="$NOVARIS_REPO_ROOT/services/mlops/airflow/dags"
export AIRFLOW__CORE__LOAD_EXAMPLES="False"
export AIRFLOW__CORE__DAGS_ARE_PAUSED_AT_CREATION="False"
export AIRFLOW__SCHEDULER__DAG_DIR_LIST_INTERVAL="5"
export AIRFLOW__SCHEDULER__SCHEDULER_IDLE_SLEEP_TIME="1"
export NOVARIS_DAY66_SCHEDULE="* * * * *"

rm -rf "$AIRFLOW_HOME"
mkdir -p "$AIRFLOW_HOME"
airflow db migrate >/dev/null
airflow dags reserialize >/dev/null
airflow dags unpause novaris_day66_nightly_retraining >/dev/null || true

SCHED_PID=""
cleanup_d66() {
  if [ -n "$SCHED_PID" ] && kill -0 "$SCHED_PID" 2>/dev/null; then
    kill "$SCHED_PID" 2>/dev/null || true
    wait "$SCHED_PID" 2>/dev/null || true
  fi
}
trap cleanup_d66 EXIT

airflow scheduler >/tmp/novaris_d66_sched.log 2>&1 &
SCHED_PID=$!

FOUND=0
for i in $(seq 1 65); do
  sleep 2
  RUNS_JSON=$(airflow dags list-runs -d novaris_day66_nightly_retraining -o json 2>/dev/null || echo '[]')
  if $HOME/.venvs/novaris-airflow/bin/python -c "import json,sys; r=json.loads(sys.argv[1]); sys.exit(0 if any(str(x.get('run_id','')).startswith('scheduled__') and x.get('state')=='success' for x in r) else 1)" "$RUNS_JSON"; then
    echo "LIVE_DAY66_SCHEDULED_RUN_SUCCESS: $RUNS_JSON"
    FOUND=1
    break
  fi
done

if [ "$FOUND" -ne 1 ]; then
  echo "ERROR: Timed out waiting for scheduled Day 66 cron execution!" >&2
  tail -n 60 /tmp/novaris_d66_sched.log >&2 || true
  exit 1
fi
'@ -replace "__WSL_REPO_ROOT__", $WslRepo

$WslScript | & wsl -d Ubuntu -e bash -c "tr -d '\r' | bash -s"
if ($LASTEXITCODE -ne 0) { throw "Live Day 66 Airflow scheduled execution failed ($LASTEXITCODE)" }

$ReportPath = Join-Path $RepoRoot "services\mlops\reports\day66_retraining_report.json"
$OnnxPath = Join-Path $RepoRoot "services\fraud-ml\models\xgb_fraud_candidate_day66.onnx"
if (-not (Test-Path $ReportPath) -or -not (Test-Path $OnnxPath)) {
    throw "Expected persisted Day 66 artifacts missing cleanly ($ReportPath / $OnnxPath)"
}
$ReportObj = Get-Content $ReportPath -Raw | ConvertFrom-Json
if ($ReportObj.status -ne "RETRAINED_CANDIDATE_READY" -or $ReportObj.scheduled_runs_count -lt 1 -or (-not $ReportObj.sha256_verified)) {
    throw "Day 66 retraining receipt failed verification invariants: $($ReportObj | ConvertTo-Json -Compress)"
}
Write-Host "  Verified Scheduled Receipt -> status=$($ReportObj.status), runs=$($ReportObj.scheduled_runs_count), PR-AUC=$($ReportObj.candidate_metrics.pr_auc), sha256=$($ReportObj.candidate_onnx_sha256.Substring(0,12))..." -ForegroundColor Green

Write-Host "[4/5] Running Go internal/mlops & TestDay65/66 endpoint checks..." -ForegroundColor Cyan
Push-Location (Join-Path $RepoRoot "services\gateway")
go test -v -count=1 ./internal/mlops
if ($LASTEXITCODE -ne 0) { Pop-Location; throw "Go internal/mlops tests failed" }
go test -v -count=1 -run "TestDay6(5|6)" .
if ($LASTEXITCODE -ne 0) { Pop-Location; throw "Go TestDay65/66 integration failed" }
Pop-Location

Write-Host "[5/5] Running Frontend TypeScript typecheck, Vitest & Vite production bundle..." -ForegroundColor Cyan
Push-Location (Join-Path $RepoRoot "frontend")
npm run typecheck
if ($LASTEXITCODE -ne 0) { Pop-Location; throw "Frontend typecheck failed" }
npm run test
if ($LASTEXITCODE -ne 0) { Pop-Location; throw "Frontend Vitest failed" }
npm run build
if ($LASTEXITCODE -ne 0) { Pop-Location; throw "Frontend build failed" }
Pop-Location

Write-Host "DAY_66_RETRAINING_DAG_VERIFIED" -ForegroundColor Green
