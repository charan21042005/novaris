#!/usr/bin/env bash
# ==============================================================================
# NOVARIS: Day 70 Phase 5 Capstone Master Verifier (Linux / WSL2 / CI Bash)
# FILE: scripts/mlops/verify_day70_phase5_capstone.sh
# ==============================================================================
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "$SCRIPT_DIR/../.." && pwd)"

echo "[1/5] Running Fraud-ML Day 70 Capstone Python audit & tests..."
cd "$REPO_ROOT/services/fraud-ml"
python3 -m pytest -v tests/test_day70_phase5_capstone.py
python3 -m app.cli_phase5_capstone

echo "[2/5] Running Airflow DagBag test suite..."
export AIRFLOW_HOME="/tmp/novaris_airflow_d70_ci"
export AIRFLOW__CORE__DAGS_FOLDER="$REPO_ROOT/services/mlops/airflow/dags"
export AIRFLOW__CORE__LOAD_EXAMPLES="False"
export AIRFLOW__DATABASE__SQL_ALCHEMY_CONN="sqlite:///$AIRFLOW_HOME/airflow.db"
mkdir -p "$AIRFLOW_HOME"
pytest -v "$REPO_ROOT/services/mlops/airflow/tests/"

echo "[3/5] Running Go cmd/phase5audit..."
cd "$REPO_ROOT/services/gateway"
go vet ./...
go run ./cmd/phase5audit

echo "[4/5] Running Go Phase 5 tests..."
go test -count=1 ./internal/ws ./internal/triage ./internal/mlops
go test -count=1 -run "TestDay(59|60|61|62|63|64|65|66|67|68|69)|TestPhase5" .

echo "[5/5] Running Frontend TypeScript + Vitest + Vite production bundle..."
cd "$REPO_ROOT/frontend"
npm run typecheck
npm run test
npm run build

echo "PHASE_5_CAPSTONE_VERIFIED :: Frontend + MLOps complete."
