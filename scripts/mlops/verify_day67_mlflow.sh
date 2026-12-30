#!/usr/bin/env bash
# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 6: DAY 67 MLFLOW MODEL REGISTRY E2E VERIFIER (Linux / WSL2 / macOS)
# FILE: scripts/mlops/verify_day67_mlflow.sh
# PURPOSE: Portable POSIX Certification Across MLflow Pytest, CLI SQLite Sync,
#          Apache Airflow DagBag Tests, Go MLOps Routes, TypeScript, Vitest & Vite
# ==============================================================================
set -euo pipefail

# Locate repo root and isolated `fraud-ml` Python runtime cleanly:
REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
FRAUD_ML_PY="${NOVARIS_FRAUD_ML_PYTHON:-$REPO_ROOT/services/fraud-ml/.venv/bin/python}"
if [ ! -x "$FRAUD_ML_PY" ] && [ -x "$REPO_ROOT/services/fraud-ml/.venv/Scripts/python.exe" ]; then
  FRAUD_ML_PY="$REPO_ROOT/services/fraud-ml/.venv/Scripts/python.exe"
fi

# [1/4] Isolated MLflow Tracking, Aliases, Idempotency & Promotion Gate Unit Tests:
echo "[1/4] Running Day 67 MLflow Registry pytest..."
(cd "$REPO_ROOT/services/fraud-ml" && "$FRAUD_ML_PY" -m pytest -v tests/test_day67_mlflow_registry.py)

# [2/4] Sync Real Champion + Candidate + Shadow Challenger Versions into `mlflow.db`:
echo "[2/4] Syncing SQLite MLflow Model Registry..."
(cd "$REPO_ROOT/services/fraud-ml" && "$FRAUD_ML_PY" -m app.cli_mlflow_registry --run-id "manual__verify_day67_sh" >/dev/null)

# [3/4] Verify Day 67 Airflow Kahn Acyclicity & DagBag Import Checks:
echo "[3/4] Running Airflow Day 67 DAG tests..."
pytest -v "$REPO_ROOT/services/mlops/airflow/tests/test_day67_mlflow_dags.py"

# [4/4] Certify Go Gateway MLOps Endpoints, TypeScript, Vitest & Vite Bundle:
echo "[4/4] Running Go MLOps & Frontend Vitest..."
(cd "$REPO_ROOT/services/gateway" && go test -v -count=1 ./internal/mlops && go test -v -count=1 -run "TestDay6(5|6|7)" .)
(cd "$REPO_ROOT/frontend" && npm run typecheck && npm run test && npm run build)

echo "DAY_67_MLFLOW_REGISTRY_VERIFIED"
