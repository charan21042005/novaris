#!/usr/bin/env bash
# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 6: DAY 69 E2E MLOPS INTEGRATION VERIFIER (Linux / macOS)
# FILE: scripts/mlops/verify_day69_mlops_loop.sh
# PURPOSE: End-to-End 5-Stage Cross-Platform Verification Pipeline Certifying:
#   [1] Fraud-ML Hot-Reload, Fail-Closed SHA-256 & Full E2E Integration Tests
#   [2] Live Drift -> Retrain -> MLflow -> Live FastAPI Scoring Atomic Receipt
#   [3] Apache Airflow 2.10.4 DagBag Parse & 5-Stage Integration DAG Run
#   [4] Go Gateway `internal/mlops` Unit Tests & `TestDay65..69` Route Checks
#   [5] React 19 TypeScript (`tsc`), Vitest & Vite Tree-Shaken Build Check
# ==============================================================================
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "${SCRIPT_DIR}/../.." && pwd)"
FRAUD_ML_PY="${REPO_ROOT}/services/fraud-ml/.venv/bin/python"
AIRFLOW_PY="${AIRFLOW_PY:-${HOME}/.venvs/novaris-airflow/bin/python}"

echo "[1/5] Running Fraud-ML Day 69 integration pytest..."
(cd "${REPO_ROOT}/services/fraud-ml" && "${FRAUD_ML_PY}" -m pytest -v "tests/test_day69_mlops_integration.py")

echo "[2/5] Running live Day 69 E2E closed-loop orchestrator..."
(cd "${REPO_ROOT}/services/fraud-ml" && "${FRAUD_ML_PY}" -m app.cli_mlops_loop --run-id "manual__verify_day69" --sample-size 4000 --n-estimators 120)

echo "[3/5] Running Airflow DagBag & Day 69 DAG tests..."
"${AIRFLOW_PY}" -m pytest -v "${REPO_ROOT}/services/mlops/airflow/tests/test_day69_integration_dags.py"
export AIRFLOW_HOME="/tmp/novaris_airflow_d69_home"
export AIRFLOW__CORE__DAGS_FOLDER="${REPO_ROOT}/services/mlops/airflow/dags"
export AIRFLOW__CORE__LOAD_EXAMPLES="False"
export AIRFLOW__DATABASE__SQL_ALCHEMY_CONN="sqlite:////tmp/novaris_airflow_d69_home/airflow.db"
mkdir -p "${AIRFLOW_HOME}"
"$(dirname "${AIRFLOW_PY}")/airflow" db migrate >/dev/null
"$(dirname "${AIRFLOW_PY}")/airflow" dags test novaris_day69_e2e_mlops_loop 2027-01-01 >/dev/null

echo "[4/5] Running Go internal/mlops & TestDay65..69..."
(cd "${REPO_ROOT}/services/gateway" && go test -v -count=1 ./internal/mlops && go test -v -count=1 -run "TestDay6(5|6|7|8|9)" .)

echo "[5/5] Running Frontend TypeScript, Vitest & Vite build..."
(cd "${REPO_ROOT}/frontend" && npm run typecheck && npm run test && npm run build)

echo "DAY_69_MLOPS_INTEGRATION_VERIFIED"
