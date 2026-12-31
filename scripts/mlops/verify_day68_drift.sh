#!/usr/bin/env bash
# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 6: DAY 68 EVIDENTLY AI DRIFT MONITORING E2E VERIFIER (Linux / macOS)
# FILE: scripts/mlops/verify_day68_drift.sh
# PURPOSE: End-to-End 5-Stage Cross-Platform Verification Pipeline Certifying:
#   [1] Evidently AI 0.7.23 Python Data/Prediction/Classification Drift Tests
#   [2] Live Standalone HTML Dashboard & Atomic JSON Receipt Generation
#   [3] Apache Airflow 2.10.4 DagBag Parse & Single-Pass 4-Stage DAG Execution
#   [4] Go Gateway `internal/mlops` Unit Tests & `TestDay65..68` Route Checks
#   [5] React 19 TypeScript (`tsc`), Vitest (`37/37`) & Vite Bundle Lock Check
# ==============================================================================
set -euo pipefail

# Resolve repository root reliably regardless of invocation working directory:
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "${SCRIPT_DIR}/../.." && pwd)"
FRAUD_ML_PY="${REPO_ROOT}/services/fraud-ml/.venv/bin/python"
AIRFLOW_PY="${AIRFLOW_PY:-${HOME}/.venvs/novaris-airflow/bin/python}"

# Stage 1: Verify PSI, Evidently sensitivity/specificity & live Kaggle ONNX drift monitor:
echo "[1/5] Running Fraud-ML Day 68 Evidently AI pytest..."
(cd "${REPO_ROOT}/services/fraud-ml" && "${FRAUD_ML_PY}" -m pytest -v "tests/test_day68_drift_monitor.py")

# Stage 2: Execute live CLI audit writing standalone HTML dashboards + atomic JSON seal:
echo "[2/5] Generating Day 68 Evidently HTML & JSON drift receipts..."
(cd "${REPO_ROOT}/services/fraud-ml" && "${FRAUD_ML_PY}" -m app.cli_drift_monitor --run-id "manual__verify_day68" >/dev/null)

# Stage 3: Verify Airflow Kahn acyclicity & run full 4-stage DAG using isolated /tmp DB:
echo "[3/5] Running Airflow DagBag & Day 68 DAG tests..."
"${AIRFLOW_PY}" -m pytest -v "${REPO_ROOT}/services/mlops/airflow/tests/test_day68_drift_dags.py"
export AIRFLOW_HOME="/tmp/novaris_airflow_d68_home"
export AIRFLOW__CORE__DAGS_FOLDER="${REPO_ROOT}/services/mlops/airflow/dags"
export AIRFLOW__CORE__LOAD_EXAMPLES="False"
export AIRFLOW__DATABASE__SQL_ALCHEMY_CONN="sqlite:////tmp/novaris_airflow_d68_home/airflow.db"
mkdir -p "${AIRFLOW_HOME}"
"$(dirname "${AIRFLOW_PY}")/airflow" db migrate >/dev/null
"$(dirname "${AIRFLOW_PY}")/airflow" dags test novaris_day68_evidently_drift_monitor >/dev/null

# Stage 4: Verify Go Gateway read-only `/v1/mlops/drift/status` & HTTP 405 Method guards:
echo "[4/5] Running Go internal/mlops & TestDay65..68..."
(cd "${REPO_ROOT}/services/gateway" && go test -v -count=1 ./internal/mlops && go test -v -count=1 -run "TestDay6(5|6|7|8)" .)

# Stage 5: Verify React 19 strict TypeScript compilation, JSDOM Vitest specs & Vite chunk size:
echo "[5/5] Running Frontend TypeScript, Vitest & Vite build..."
(cd "${REPO_ROOT}/frontend" && npm run typecheck && npm run test && npm run build)

# Print exact machine-readable certification banner upon 100% pass:
echo "DAY_68_EVIDENTLY_DRIFT_VERIFIED"
