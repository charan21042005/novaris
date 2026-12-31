#!/usr/bin/env bash
# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 6: DAY 68 EVIDENTLY AI DRIFT MONITORING E2E VERIFIER (Linux / macOS)
# FILE: scripts/mlops/verify_day68_drift.sh
# ==============================================================================
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "${SCRIPT_DIR}/../.." && pwd)"
FRAUD_ML_PY="${REPO_ROOT}/services/fraud-ml/.venv/bin/python"
AIRFLOW_PY="${AIRFLOW_PY:-${HOME}/.venvs/novaris-airflow/bin/python}"

echo "[1/5] Running Fraud-ML Day 68 Evidently AI pytest..."
(cd "${REPO_ROOT}/services/fraud-ml" && "${FRAUD_ML_PY}" -m pytest -v "tests/test_day68_drift_monitor.py")

echo "[2/5] Generating Day 68 Evidently HTML & JSON drift receipts..."
(cd "${REPO_ROOT}/services/fraud-ml" && "${FRAUD_ML_PY}" -m app.cli_drift_monitor --run-id "manual__verify_day68" >/dev/null)

echo "[3/5] Running Airflow DagBag & Day 68 DAG tests..."
"${AIRFLOW_PY}" -m pytest -v "${REPO_ROOT}/services/mlops/airflow/tests/test_day68_drift_dags.py"
export AIRFLOW_HOME="/tmp/novaris_airflow_d68_home"
export AIRFLOW__CORE__DAGS_FOLDER="${REPO_ROOT}/services/mlops/airflow/dags"
export AIRFLOW__CORE__LOAD_EXAMPLES="False"
export AIRFLOW__DATABASE__SQL_ALCHEMY_CONN="sqlite:////tmp/novaris_airflow_d68_home/airflow.db"
mkdir -p "${AIRFLOW_HOME}"
"$(dirname "${AIRFLOW_PY}")/airflow" db migrate >/dev/null
"$(dirname "${AIRFLOW_PY}")/airflow" dags test novaris_day68_evidently_drift_monitor >/dev/null

echo "[4/5] Running Go internal/mlops & TestDay65..68..."
(cd "${REPO_ROOT}/services/gateway" && go test -v -count=1 ./internal/mlops && go test -v -count=1 -run "TestDay6(5|6|7|8)" .)

echo "[5/5] Running Frontend TypeScript, Vitest & Vite build..."
(cd "${REPO_ROOT}/frontend" && npm run typecheck && npm run test && npm run build)

echo "DAY_68_EVIDENTLY_DRIFT_VERIFIED"
