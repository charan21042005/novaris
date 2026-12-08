#!/usr/bin/env bash
# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 4: FRAUD AI ENGINE (Phase 4, Day 47: ONNX Export & Numerical Parity)
# FILE: scripts/fraud_ml/verify_day47_onnx.sh
# PURPOSE: Cross-Platform Linux/macOS/WSL2 Day 47 ONNX Verification Runner
# ==============================================================================
#
# 📚 VERIFICATION ARCHITECTURE FOR BEGINNERS:
#   Executes 4 deterministic certification gates cleanly from repo root:
#     [1/4] FastAPI + ONNX Export & Parity pytest suite (`test_day43_app.py` + `test_day47_onnx.py`)
#     [2/4] Compile Day 46 XGBoost -> `.onnx` & verify parity over 85,118 real holdout rows
#     [3/4] Verify `.onnx` graph, `.onnx.meta.json`, parity metrics JSON & Markdown exist on disk
#     [4/4] Official outcome gate stamp (`DAY_47_ONNX_EXPORT_VERIFIED`)
# ==============================================================================

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "${SCRIPT_DIR}/../.." && pwd)"
SERVICE_DIR="${REPO_ROOT}/services/fraud-ml"

if [[ -x "${SERVICE_DIR}/.venv/bin/python" ]]; then
  PY_CMD="${SERVICE_DIR}/.venv/bin/python"
else
  PY_CMD="python3"
fi

echo "========================================================================"
echo " NOVARIS Phase 4 - Day 47 ONNX Export & Numerical Parity Verification"
echo "========================================================================"
echo "Using Python: ${PY_CMD}"

cd "${SERVICE_DIR}"

echo ""
echo "[1/4] Running Day 43 + Day 47 FastAPI & ONNX Parity tests..."
"${PY_CMD}" -m pytest tests/test_day43_app.py tests/test_day47_onnx.py

echo ""
echo "[2/4] Exporting XGBoost -> .onnx & verifying holdout parity (python -m app.cli_onnx)..."
"${PY_CMD}" -m app.cli_onnx

echo ""
echo "[3/4] Auditing compiled .onnx graph & JSON/Markdown parity artifacts..."
test -f "${SERVICE_DIR}/models/xgb_fraud_baseline_v1.onnx"
test -f "${SERVICE_DIR}/models/xgb_fraud_baseline_v1.onnx.meta.json"
test -f "${SERVICE_DIR}/reports/day47_onnx_parity_metrics.json"
test -f "${SERVICE_DIR}/reports/day47_onnx_parity_report.md"

echo ""
echo "[4/4] Outcome Gate Verification..."
echo "========================================================================"
echo " STATUS: DAY_47_ONNX_EXPORT_VERIFIED (ONNX model loads and predicts correctly.)"
echo "========================================================================"
