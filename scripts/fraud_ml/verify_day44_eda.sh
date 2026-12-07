#!/usr/bin/env bash
# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 4: FRAUD AI ENGINE (Phase 4, Day 44: Dataset & Production EDA)
# FILE: scripts/fraud_ml/verify_day44_eda.sh
# PURPOSE: Linux / macOS / WSL2 End-to-End Day 44 EDA & Pytest Verifier
# ==============================================================================
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "$SCRIPT_DIR/../.." && pwd)"
SERVICE_DIR="$REPO_ROOT/services/fraud-ml"

if [[ -x "$SERVICE_DIR/.venv/bin/python" ]]; then
  PY_CMD="$SERVICE_DIR/.venv/bin/python"
else
  PY_CMD="${PYTHON_BIN:-python3}"
fi

cd "$SERVICE_DIR"
echo "========================================================================"
echo " NOVARIS Phase 4 - Day 44 Dataset & Class Imbalance EDA ($PY_CMD)"
echo "========================================================================"

echo "[1/3] Running Days 43+44 pytest verification suite..."
"$PY_CMD" -m pytest

echo "[2/3] Generating Day 44 EDA artifacts (day44_eda_summary.json & report.md)..."
"$PY_CMD" -m app.cli_eda --rows 28480

echo "[3/3] STATUS: DAY_44_EDA_AND_IMBALANCE_VERIFIED"
