#!/usr/bin/env bash
# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 4: FRAUD AI ENGINE (Phase 4, Day 46: XGBoost Baseline Model)
# FILE: scripts/fraud_ml/verify_day46_baseline.sh
# PURPOSE: Cross-Platform Linux/macOS/WSL2 Day 46 XGBoost Baseline Verifier
# ==============================================================================
#
# 📚 VERIFICATION ARCHITECTURE FOR BEGINNERS:
#   Executes 4 deterministic certification gates cleanly from repo root:
#     [1/4] FastAPI + XGBoost Baseline pytest suite (`test_day43_app.py` + `test_day46_xgb_baseline.py`)
#     [2/4] Train XGBoost Baseline (`python -m app.cli_train`) on genuine Kaggle `creditcard.csv`
#     [3/4] Verify serialized booster JSON, metrics JSON & styled Markdown report exist on disk
#     [4/4] Official outcome gate stamp (`DAY_46_XGB_BASELINE_VERIFIED`)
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
echo " NOVARIS Phase 4 - Day 46 XGBoost Baseline Training & Verification"
echo "========================================================================"
echo "Using Python: ${PY_CMD}"

cd "${SERVICE_DIR}"

echo ""
echo "[1/4] Running Day 43 + Day 46 FastAPI & XGBoost Baseline tests..."
"${PY_CMD}" -m pytest tests/test_day43_app.py tests/test_day46_xgb_baseline.py

echo ""
echo "[2/4] Training Day 46 XGBoost Baseline (`python -m app.cli_train`)..."
"${PY_CMD}" -m app.cli_train

echo ""
echo "[3/4] Auditing generated model & JSON/Markdown artifacts..."
test -f "${SERVICE_DIR}/models/xgb_fraud_baseline_v1.json"
test -f "${SERVICE_DIR}/reports/day46_xgb_baseline_metrics.json"
test -f "${SERVICE_DIR}/reports/day46_xgb_baseline_report.md"

echo ""
echo "[4/4] Outcome Gate Verification..."
echo "========================================================================"
echo " STATUS: DAY_46_XGB_BASELINE_VERIFIED (Precision/recall/AUC baseline recorded.)"
echo "========================================================================"
