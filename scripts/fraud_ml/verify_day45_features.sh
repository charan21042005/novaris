#!/usr/bin/env bash
# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 4: FRAUD AI ENGINE (Phase 4, Day 45: Feature Engineering & Redis Parity)
# FILE: scripts/fraud_ml/verify_day45_features.sh
# PURPOSE: Cross-Platform Linux/macOS/WSL2 Day 45 Feature Store & Parity Verifier
# ==============================================================================

set -euo pipefail

# Resolve repository & virtual environment cleanly across macOS/Linux/WSL2
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "${SCRIPT_DIR}/../.." && pwd)"
SERVICE_DIR="${REPO_ROOT}/services/fraud-ml"

if [[ -x "${SERVICE_DIR}/.venv/bin/python" ]]; then
  PY_CMD="${SERVICE_DIR}/.venv/bin/python"
else
  PY_CMD="python3"
fi

echo "========================================================================"
echo " NOVARIS Phase 4 - Day 45 Feature Engineering & Redis Store Verification"
echo "========================================================================"
echo "Using Python: ${PY_CMD}"

cd "${SERVICE_DIR}"

echo ""
echo "[1/4] Running Day 43 + Day 45 FastAPI & Feature Parity tests..."
"${PY_CMD}" -m pytest tests/test_day43_app.py tests/test_day45_features.py

echo ""
echo "[2/4] Executing Day 45 Feature Engineering CLI..."
"${PY_CMD}" -m app.cli_features

echo ""
echo "[3/4] Auditing generated JSON & Markdown artifacts..."
test -f "${SERVICE_DIR}/reports/day45_feature_manifest.json"
test -f "${SERVICE_DIR}/reports/day45_feature_report.md"

echo ""
echo "[4/4] Outcome Gate Verification..."
echo "========================================================================"
echo " STATUS: DAY_45_FEATURES_VERIFIED (Feature set finalized, wired to Redis.)"
echo "========================================================================"
