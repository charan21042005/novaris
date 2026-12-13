#!/usr/bin/env bash
# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 4: FRAUD AI ENGINE (Phase 4, Day 49: Week 7 Buffer, Review & Audit)
# FILE: scripts/fraud_ml/verify_day49_week7.sh
# PURPOSE: Linux/macOS/WSL2 Master Week 7 Stability & Spaced Recall Gate
# ==============================================================================

set -euo pipefail

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
SERVICE_DIR="${REPO_ROOT}/services/fraud-ml"
GATEWAY_DIR="${REPO_ROOT}/services/gateway"
VENV_PY="${SERVICE_DIR}/.venv/bin/python"
if [[ -x "${VENV_PY}" ]]; then
  PY_CMD="${VENV_PY}"
else
  PY_CMD="python3"
fi

echo "========================================================================"
echo " NOVARIS Phase 4 - Day 49 Week 7 Buffer, Spaced Recall & Stability Gate"
echo "========================================================================"
echo "Using Python: ${PY_CMD}"

cd "${SERVICE_DIR}"

echo ""
echo "[1/5] Running COMPLETE Phase 4 Week 7 pytest suite (Days 43-49 = 37 tests)..."
"${PY_CMD}" -m pytest -v

echo ""
echo "[2/5] Running 6-Stage Week 7 Stability & ONNX Re-Run Audit (python -m app.cli_week7_audit)..."
"${PY_CMD}" -m app.cli_week7_audit --requests 150

echo ""
echo "[3/5] Verifying ADR-0017 & Jupyter Notebooks (0 errors)..."
test -f "${REPO_ROOT}/docs/adr/0017-week7-fraud-ai-review-and-onnx-serving-readiness.md"
"${PY_CMD}" -c "import json, pathlib; nbs=sorted(pathlib.Path('notebooks').glob('*.ipynb')); errs=[(f.name, sum(1 for c in d['cells'] for o in c.get('outputs',[]) if o.get('output_type')=='error')) for f in nbs for d in [json.loads(f.read_text('utf-8'))]]; bad=[x for x in errs if x[1]>0]; assert not bad, f'Notebook errors: {bad}'; print('Notebooks clean:', len(errs))"

echo ""
echo "[4/5] Checking Go Phase 3 ResilientFraudScorer readiness ahead of Day 50 wiring..."
if command -v go >/dev/null 2>&1; then
  (cd "${GATEWAY_DIR}" && go test ./internal/resilience/...)
else
  echo "  (Skipping Go test check: go binary not found in PATH)"
fi

echo ""
echo "[5/5] STATUS: DAY_49_WEEK7_AUDIT_VERIFIED (Model + serving path stable)"
echo "========================================================================"
