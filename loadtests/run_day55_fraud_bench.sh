#!/usr/bin/env bash
# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 4: FRAUD AI ENGINE (Phase 4, Day 55: Grafana k6 Load Runner — Bash)
# FILE: loadtests/run_day55_fraud_bench.sh
# ==============================================================================
set -euo pipefail

PROFILE="${1:-baseline}"
PORT="${PORT:-18090}"
WORKERS="${WORKERS:-1}"
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
SERVICE_DIR="$REPO_ROOT/services/fraud-ml"
PY_CMD="${PY_CMD:-python3}"
if [ -x "$SERVICE_DIR/.venv/bin/python" ]; then
  PY_CMD="$SERVICE_DIR/.venv/bin/python"
fi

if ! command -v k6 >/dev/null 2>&1; then
  echo "Grafana k6 binary not found on PATH." >&2
  exit 1
fi

mkdir -p "$SCRIPT_DIR/baselines"
ML_URL="${ML_URL:-http://127.0.0.1:${PORT}}"

UVICORN_PID=""
cleanup() {
  if [ -n "$UVICORN_PID" ] && kill -0 "$UVICORN_PID" 2>/dev/null; then
    kill "$UVICORN_PID" || true
  fi
}
trap cleanup EXIT

cd "$SERVICE_DIR"
"$PY_CMD" -m uvicorn app.main:app --host 127.0.0.1 --port "$PORT" --workers "$WORKERS" --log-level warning --no-access-log &
UVICORN_PID=$!

for _ in $(seq 1 50); do
  if curl -fsS "$ML_URL/ready" | grep -q '"onnx_loaded":true'; then
    break
  fi
  sleep 0.3
done

cd "$REPO_ROOT"
k6 run \
  -e "PROFILE=$PROFILE" \
  -e "ML_URL=$ML_URL" \
  -e "SUMMARY_JSON=loadtests/baselines/k6_day55_fraud_ml_latest.json" \
  -e "SUMMARY_MD=loadtests/baselines/k6_day55_fraud_ml_summary.md" \
  loadtests/k6_fraud_scoring_benchmark.js
