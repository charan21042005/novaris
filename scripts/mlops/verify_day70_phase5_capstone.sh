#!/usr/bin/env bash
# ==============================================================================
# NOVARIS: Day 70 Phase 5 Capstone Master Verifier (Linux / WSL2 / CI Bash)
# FILE: scripts/mlops/verify_day70_phase5_capstone.sh
# PURPOSE: Cross-OS CI certification mirroring Windows PowerShell Stage [1..6]:
#   1. Fraud-ML Day 70 pytest suite + `cli_phase5_capstone` 6-gate runner
#   2. Apache Airflow 2.10.4 DagBag & DAG topology suite on Ext4 `/tmp` DB
#   3. Go `go vet ./...` & `cmd/phase5audit` 6/6 bi-directional push certifier
#   4. Go internal packages (`ws`, `triage`, `mlops`) + `TestDay59..69|TestPhase5`
#   5. React 19 strict TypeScript (`tsc`), Vitest suite & Vite build lock
# ==============================================================================
set -euo pipefail

# Resolve repository root reliably even if invoked outside root directory:
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "$SCRIPT_DIR/../.." && pwd)"

echo "[1/5] Running Fraud-ML Day 70 Capstone Python audit & tests..."
cd "$REPO_ROOT/services/fraud-ml"
python3 -m pytest -v tests/test_day70_phase5_capstone.py
# Materializes canonical Day 70 JSON receipt read cleanly by Go Stage 3:
python3 -m app.cli_phase5_capstone

echo "[2/5] Running Airflow DagBag test suite..."
# Use isolated `/tmp` Airflow home to guarantee reproducible CI runs:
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
