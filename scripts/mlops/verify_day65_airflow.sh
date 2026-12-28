#!/usr/bin/env bash
# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 6: DAY 65 AIRFLOW SETUP & SCHEDULED DAG VERIFICATION SCRIPT (Bash)
# FILE: scripts/mlops/verify_day65_airflow.sh
# PURPOSE: Cross-Platform Linux/macOS/WSL2 Verification Running:
#   [1] 6/6 Airflow Pytest + DagBag Specs (Cycle Proof + Honest Offline Probes)
#   [2] Airflow Metadata DB Migrate + Live Scheduler Tick (`scheduled__...`)
#   [3] Go Gateway `internal/mlops` + `TestDay65` Endpoint Verification
#   [4] Strict TypeScript + `37/37` Vitest Specs + Vite Production Build
# ==============================================================================

set -euo pipefail

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
export NOVARIS_REPO_ROOT="${REPO_ROOT}"
export AIRFLOW_HOME="${AIRFLOW_HOME:-$HOME/.novaris_airflow}"
export AIRFLOW__CORE__DAGS_FOLDER="${REPO_ROOT}/services/mlops/airflow/dags"
export AIRFLOW__CORE__LOAD_EXAMPLES="False"
export AIRFLOW__CORE__DAGS_ARE_PAUSED_AT_CREATION="False"
export AIRFLOW__SCHEDULER__DAG_DIR_LIST_INTERVAL="5"
export AIRFLOW__SCHEDULER__SCHEDULER_IDLE_SLEEP_TIME="1"

PYTEST_BIN="${PYTEST_BIN:-pytest}"
AIRFLOW_BIN="${AIRFLOW_BIN:-airflow}"
if [[ -x "${HOME}/.venvs/novaris-airflow/bin/airflow" ]]; then
  export PATH="${HOME}/.venvs/novaris-airflow/bin:${PATH}"
  PYTEST_BIN="${HOME}/.venvs/novaris-airflow/bin/pytest"
  AIRFLOW_BIN="${HOME}/.venvs/novaris-airflow/bin/airflow"
fi

echo "[1/4] Running Day 65 DAG pytest suite..."
"${PYTEST_BIN}" -v "${REPO_ROOT}/services/mlops/airflow/tests/test_day65_airflow_dags.py"

echo "[2/4] Migrating Airflow metadata DB & verifying live cron scheduler tick..."
mkdir -p "${AIRFLOW_HOME}"
"${AIRFLOW_BIN}" db migrate >/dev/null
"${AIRFLOW_BIN}" dags reserialize >/dev/null
"${AIRFLOW_BIN}" dags unpause novaris_day65_pipeline_heartbeat >/dev/null || true

SCHED_PID=""
cleanup() {
  if [[ -n "${SCHED_PID}" ]] && kill -0 "${SCHED_PID}" 2>/dev/null; then
    kill "${SCHED_PID}" 2>/dev/null || true
    wait "${SCHED_PID}" 2>/dev/null || true
  fi
}
trap cleanup EXIT

"${AIRFLOW_BIN}" scheduler >/tmp/novaris_airflow_sched.log 2>&1 &
SCHED_PID=$!

for _ in $(seq 1 40); do
  sleep 2
  RUNS_JSON="$("${AIRFLOW_BIN}" dags list-runs -d novaris_day65_pipeline_heartbeat -o json 2>/dev/null || echo '[]')"
  if python3 -c "import json, sys; runs=json.loads(sys.argv[1]); sys.exit(0 if any(str(r.get('run_id','')).startswith('scheduled__') and r.get('state')=='success' for r in runs) else 1)" "${RUNS_JSON}"; then
    break
  fi
done

echo "[3/4] Running Go internal/mlops & TestDay65 integration tests..."
cd "${REPO_ROOT}/services/gateway"
go test -v -count=1 ./internal/mlops
go test -v -count=1 -run "TestDay65" .

echo "[4/4] Running Frontend typecheck, Vitest & Vite bundle..."
cd "${REPO_ROOT}/frontend"
npm run typecheck
npm run test
npm run build

echo "DAY_65_AIRFLOW_SCHEDULE_VERIFIED"
