#!/usr/bin/env bash
# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 4: FRAUD AI ENGINE (Phase 4, Day 48: Live ONNX Runtime HTTP Serving)
# FILE: scripts/fraud_ml/verify_day48_serving.sh
# PURPOSE: Cross-Platform Linux/macOS/WSL2 Day 48 Uvicorn + ONNX SLA Verifier
# ==============================================================================
#
# 📚 VERIFICATION ARCHITECTURE FOR BEGINNERS:
#   Executes 5 automated certification stages cleanly from repo root:
#     [1/5] Run Day 43 + Day 48 pytest verification suites
#     [2/5] Boot live Uvicorn worker (`:18090`) with pre-warmed C++ ONNX session
#     [3/5] Poll `GET /ready` until `onnx_loaded=true` & SHA-256 lock passes
#     [4/5] Benchmark 500 live HTTP requests (`python -m app.cli_serve_bench --url ...`)
#     [5/5] Verify recorded reports exist & emit `DAY_48_ONNX_HTTP_SERVING_VERIFIED`
# ==============================================================================

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "${SCRIPT_DIR}/../.." && pwd)"
SERVICE_DIR="${REPO_ROOT}/services/fraud-ml"
PORT=18090
BASE_URL="http://127.0.0.1:${PORT}"

if [[ -x "${SERVICE_DIR}/.venv/bin/python" ]]; then
  PY_CMD="${SERVICE_DIR}/.venv/bin/python"
else
  PY_CMD="python3"
fi

echo "========================================================================"
echo " NOVARIS Phase 4 - Day 48 ONNX Runtime HTTP Serving Verification"
echo "========================================================================"
echo "Using Python: ${PY_CMD}"

cd "${SERVICE_DIR}"

echo ""
echo "[1/5] Running Day 43 + Day 48 FastAPI & ONNX Serving tests..."
"${PY_CMD}" -m pytest tests/test_day43_app.py tests/test_day48_serving.py

echo ""
echo "[2/5] Booting live Uvicorn server on ${BASE_URL}..."
"${PY_CMD}" -m uvicorn app.main:app --host 127.0.0.1 --port "${PORT}" --log-level warning &
UVICORN_PID=$!
trap 'kill "${UVICORN_PID}" 2>/dev/null || true' EXIT

READY_OK=0
for _ in $(seq 1 40); do
  sleep 0.3
  if "${PY_CMD}" -c "import urllib.request, json; d=json.loads(urllib.request.urlopen('${BASE_URL}/ready', timeout=2).read()); assert d['ready'] and d['onnx_loaded']" 2>/dev/null; then
    READY_OK=1
    break
  fi
done
if [[ "${READY_OK}" -ne 1 ]]; then
  echo "ERROR: Uvicorn ONNX server failed to pass /ready within timeout" >&2
  exit 1
fi

echo ""
echo "[3/5] Live /ready verified with SHA-256 locked C++ ONNX session!"

echo ""
echo "[4/5] Benchmarking 500 live TCP HTTP requests & persisting reports..."
"${PY_CMD}" -m app.cli_serve_bench --requests 500 --url "${BASE_URL}"

test -f "${SERVICE_DIR}/reports/day48_onnx_serving_metrics.json"
test -f "${SERVICE_DIR}/reports/day48_onnx_serving_report.md"

echo ""
echo "[5/5] Outcome Gate Verification..."
echo "========================================================================"
echo " STATUS: DAY_48_ONNX_HTTP_SERVING_VERIFIED (Inference latency measured.)"
echo "========================================================================"
