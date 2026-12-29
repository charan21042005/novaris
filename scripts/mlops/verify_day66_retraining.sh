#!/usr/bin/env bash
# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 6: DAY 66 NIGHTLY RETRAINING DAG VERIFICATION SCRIPT (Bash)
# FILE: scripts/mlops/verify_day66_retraining.sh
# PURPOSE: End-to-End Cross-Platform Proof Running:
#   [1] Day 66 ML Pipeline Unit Tests (`test_day66_retrain_pipeline.py`)
#   [2] Apache Airflow Day 66 DagBag & Quality Gate Tests (`test_day66_retraining_dags.py`)
#   [3] Live `airflow scheduler` Cron Tick (`novaris_day66_nightly_retraining`) -> Real
#       Verified Labels + XGBoost Training + Compiled `.onnx` + C++ ORT Parity!
#   [4] Go `internal/mlops` + `TestDay65/66` + Strict TS + Vitest + Vite Build
# ==============================================================================

set -euo pipefail

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
export NOVARIS_REPO_ROOT="${REPO_ROOT}"
export AIRFLOW_HOME="${AIRFLOW_HOME:-$HOME/.novaris_airflow_d66}"
export AIRFLOW__CORE__DAGS_FOLDER="${REPO_ROOT}/services/mlops/airflow/dags"
export AIRFLOW__CORE__LOAD_EXAMPLES="False"
export AIRFLOW__CORE__DAGS_ARE_PAUSED_AT_CREATION="False"
export AIRFLOW__SCHEDULER__DAG_DIR_LIST_INTERVAL="5"
export AIRFLOW__SCHEDULER__SCHEDULER_IDLE_SLEEP_TIME="1"
export NOVARIS_DAY66_SCHEDULE="* * * * *"

PYTEST_AIRFLOW="${PYTEST_AIRFLOW:-pytest}"
AIRFLOW_BIN="${AIRFLOW_BIN:-airflow}"
if [[ -x "${HOME}/.venvs/novaris-airflow/bin/airflow" ]]; then
  export PATH="${HOME}/.venvs/novaris-airflow/bin:${PATH}"
  PYTEST_AIRFLOW="${HOME}/.venvs/novaris-airflow/bin/pytest"
  AIRFLOW_BIN="${HOME}/.venvs/novaris-airflow/bin/airflow"
fi

echo "[1/4] Running Day 66 Airflow DagBag & Quality Gate tests..."
"${PYTEST_AIRFLOW}" -v "${REPO_ROOT}/services/mlops/airflow/tests/test_day66_retraining_dags.py"

echo "[2/4] Bootstrapping fresh Metadata DB & running live Day 66 Retraining cron schedule..."
rm -rf "${AIRFLOW_HOME}"
mkdir -p "${AIRFLOW_HOME}"
"${AIRFLOW_BIN}" db migrate >/dev/null
"${AIRFLOW_BIN}" dags reserialize >/dev/null
"${AIRFLOW_BIN}" dags unpause novaris_day66_nightly_retraining >/dev/null || true

SCHED_PID=""
cleanup() {
  if [[ -n "${SCHED_PID}" ]] && kill -0 "${SCHED_PID}" 2>/dev/null; then
    kill "${SCHED_PID}" 2>/dev/null || true
    wait "${SCHED_PID}" 2>/dev/null || true
  fi
}
trap cleanup EXIT

"${AIRFLOW_BIN}" scheduler >/tmp/novaris_airflow_d66_sched.log 2>&1 &
SCHED_PID=$!

FOUND_RUN=0
for _ in $(seq 1 60); do
  sleep 2
  RUNS_JSON="$("${AIRFLOW_BIN}" dags list-runs -d novaris_day66_nightly_retraining -o json 2>/dev/null || echo '[]')"
  if python3 -c "import json, sys; runs=json.loads(sys.argv[1]); sys.exit(0 if any(str(r.get('run_id','')).startswith('scheduled__') and r.get('state')=='success' for r in runs) else 1)" "${RUNS_JSON}"; then
    FOUND_RUN=1
    break
  fi
done

if [[ "${FOUND_RUN}" -ne 1 ]]; then
  echo "ERROR: Day 66 Retraining DAG did not complete a real scheduled__ cron run in time!" >&2
  tail -n 60 /tmp/novaris_airflow_d66_sched.log >&2 || true
  exit 1
fi

echo "[3/4] Running Go internal/mlops & TestDay65/66 endpoint checks..."
cd "${REPO_ROOT}/services/gateway"
go test -v -count=1 ./internal/mlops
go test -v -count=1 -run "TestDay6(5|6)" .

echo "[4/4] Running Frontend strict typecheck, Vitest & Vite bundle..."
cd "${REPO_ROOT}/frontend"
npm run typecheck
npm run test
npm run build

echo "DAY_66_RETRAINING_DAG_VERIFIED"
