#!/usr/bin/env bash
# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 4: FRAUD AI ENGINE (Phase 4, Day 43: Python Service Setup)
# FILE: scripts/fraud_ml/verify_day43_fastapi.sh
# PURPOSE: Linux / macOS / WSL2 FastAPI + Uvicorn + Pytest Live Verifier
# ==============================================================================
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "$SCRIPT_DIR/../.." && pwd)"
SERVICE_DIR="$REPO_ROOT/services/fraud-ml"
PORT=18090
BASE_URL="http://127.0.0.1:${PORT}"

if [[ -x "$SERVICE_DIR/.venv/bin/python" ]]; then
  PY_CMD="$SERVICE_DIR/.venv/bin/python"
else
  PY_CMD="${PYTHON_BIN:-python3}"
fi

cd "$SERVICE_DIR"
echo "========================================================================"
echo " NOVARIS Phase 4 - Day 43 FastAPI Service Verification ($PY_CMD)"
echo "========================================================================"

echo "[1/4] Running pytest suite..."
"$PY_CMD" -m pytest

echo "[2/4] Starting live Uvicorn worker on $BASE_URL..."
"$PY_CMD" -m uvicorn app.main:app --host 127.0.0.1 --port "$PORT" --log-level warning &
UVICORN_PID=$!
trap 'kill "$UVICORN_PID" 2>/dev/null || true' EXIT

for _ in $(seq 1 30); do
  if curl -fsS "$BASE_URL/healthz" >/dev/null 2>&1; then
    break
  fi
  sleep 0.25
done

echo "[3/4] Probing /, /healthz, /ready, and /v1/score..."
curl -fsS "$BASE_URL/" && echo ""
curl -fsS "$BASE_URL/healthz" && echo ""
curl -fsS "$BASE_URL/ready" && echo ""
curl -fsS -X POST "$BASE_URL/v1/score" \
  -H "Content-Type: application/json" \
  -d '{"transaction_id":"tx-bash-001","account_id":"c0000000-0000-0000-0000-000000000001","amount_cents":2500,"velocity_5m":1,"velocity_1h":2}' && echo ""

echo "[4/4] STATUS: DAY_43_FASTAPI_SCAFFOLD_VERIFIED"
