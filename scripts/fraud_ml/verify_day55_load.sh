#!/usr/bin/env bash
# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 4: FRAUD AI ENGINE (Phase 4, Day 55: Load & Latency CI Gate — Bash)
# FILE: scripts/fraud_ml/verify_day55_load.sh
# ==============================================================================
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "$SCRIPT_DIR/../.." && pwd)"
SERVICE_DIR="$REPO_ROOT/services/fraud-ml"
PY_CMD="${PY_CMD:-python3}"
if [ -x "$SERVICE_DIR/.venv/bin/python" ]; then
  PY_CMD="$SERVICE_DIR/.venv/bin/python"
fi
PORT="${PORT:-18090}"
BASE_URL="http://127.0.0.1:${PORT}"

cd "$REPO_ROOT"
go test ./services/gateway/internal/resilience/... ./services/gateway/internal/streaming/... ./services/gateway/internal/enrichment/... ./services/enrichment/... ./services/settlement/...
go test -v -run "TestDay55" ./services/gateway
go test -run "TestDay54|TestDay53|TestDay32|TestDay41|TestDay11|TestSettle" ./services/gateway

bash "$REPO_ROOT/loadtests/run_day55_fraud_bench.sh" baseline

cd "$SERVICE_DIR"
"$PY_CMD" -m app.main --host 127.0.0.1 --port "$PORT" --workers 1 &
SRV_PID=$!
trap 'kill "$SRV_PID" 2>/dev/null || true' EXIT

for _ in $(seq 1 50); do
  if curl -fsS "$BASE_URL/ready" | grep -q '"onnx_loaded":true'; then
    break
  fi
  sleep 0.25
done

cd "$REPO_ROOT"
go run ./services/gateway/cmd/verifyday55 -ml-url "$BASE_URL" -workers 4 -requests 600 -target-rps 150 -sla-ms 12.0

cd "$SERVICE_DIR"
"$PY_CMD" -m pytest -v
"$PY_CMD" -m app.cli_load_bench
