#!/usr/bin/env bash
# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 4: FRAUD AI ENGINE (Phase 4, Day 54: Threshold Calibration Verification)
# FILE: scripts/fraud_ml/verify_day54_thresholds.sh
# PURPOSE: Cross-Platform Linux/macOS/WSL2 CI Verifier for Day 54 Blueprint
#          `0-30 / 30-70 / 70-100` Score Bands Across Python `scikit-learn` & Go
# ==============================================================================
#
# 📚 STAGES: [1/5] Go tests + build verifyday54 | [2/5] 62/62 pytest
#            [3/5] cli_thresholds -> reports/ | [4/5] Live Uvicorn + Go verifyday54
#            [5/5] 11/11 Notebook audit (err=0) + JSON SLA compliance check
# ==============================================================================

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "${SCRIPT_DIR}/../.." && pwd)"
SERVICE_DIR="${REPO_ROOT}/services/fraud-ml"
PORT=18090
BASE_URL="http://127.0.0.1:${PORT}"
TMP_VERIFY_BIN="/tmp/novaris_verifyday54_ci"

if [[ -x "${SERVICE_DIR}/.venv/bin/python" ]]; then
  PY_CMD="${SERVICE_DIR}/.venv/bin/python"
elif [[ -x "${SERVICE_DIR}/.venv/Scripts/python.exe" ]]; then
  PY_CMD="${SERVICE_DIR}/.venv/Scripts/python.exe"
else
  PY_CMD="python3"
fi

UVICORN_PID=""
cleanup() {
  if [[ -n "${UVICORN_PID}" ]] && kill -0 "${UVICORN_PID}" 2>/dev/null; then
    kill "${UVICORN_PID}" 2>/dev/null || true
    wait "${UVICORN_PID}" 2>/dev/null || true
  fi
  rm -f "${TMP_VERIFY_BIN}"
}
trap cleanup EXIT

echo "========================================================================"
echo " NOVARIS Phase 4 - Day 54 Blueprint Threshold Calibration Verification"
echo "========================================================================"
echo "Using Python : ${PY_CMD}"

cd "${REPO_ROOT}"

echo ""
echo "[1/5] Running Go test suites & compiling verifyday54..."
go test ./services/gateway/internal/resilience/... ./services/gateway/internal/streaming/... ./services/gateway/internal/enrichment/... ./services/enrichment/... ./services/settlement/...
go test -run "TestDay54|TestDay53|TestDay32|TestDay41|TestDay11|TestSettle" ./services/gateway
go build -o "${TMP_VERIFY_BIN}" ./services/gateway/cmd/verifyday54

cd "${SERVICE_DIR}"

echo ""
echo "[2/5] Running COMPLETE Phase 4 Python pytest suite (Days 43-54)..."
"${PY_CMD}" -m pytest -v

echo ""
echo "[3/5] Running Day 54 Threshold Calibration CLI (python -m app.cli_thresholds)..."
"${PY_CMD}" -m app.cli_thresholds

echo ""
echo "[4/5] Booting live Uvicorn server on ${BASE_URL} & proving live Go <-> Python 0-30/30-70/70-100 bands..."
"${PY_CMD}" -m uvicorn app.main:app --host 127.0.0.1 --port "${PORT}" --log-level warning &
UVICORN_PID=$!

READY_OK=0
for _ in $(seq 1 50); do
  sleep 0.3
  if "${PY_CMD}" -c "import json, urllib.request; d=json.loads(urllib.request.urlopen('${BASE_URL}/ready', timeout=2).read().decode()); assert d['ready'] and d['onnx_loaded'] and d['shap_loaded'] and d['feast_loaded']" 2>/dev/null; then
    READY_OK=1
    break
  fi
done
if [[ "${READY_OK}" -ne 1 ]]; then
  echo "ERROR: Uvicorn readiness probe failed at ${BASE_URL}/ready" >&2
  exit 1
fi

"${TMP_VERIFY_BIN}" -ml-url "${BASE_URL}"

echo ""
echo "[5/5] Auditing all Phase 4 Jupyter notebooks (0 errors) & JSON metrics..."
"${PY_CMD}" -c "import json, pathlib; nbs=sorted(pathlib.Path('notebooks').glob('*.ipynb')); errs=[(f.name, sum(1 for c in d['cells'] for o in c.get('outputs',[]) if o.get('output_type')=='error')) for f in nbs for d in [json.loads(f.read_text('utf-8'))]]; bad=[x for x in errs if x[1]>0]; assert not bad, f'Notebook errors: {bad}'; print('Notebooks verified clean:', [(x[0], 'err=0') for x in errs])"
"${PY_CMD}" -c "import json; m=json.load(open('reports/day54_threshold_metrics.json', encoding='utf-8')); c=m['calibration']; tp=c['three_band_partition']; assert m['all_passed'] and c['matches_blueprint_0_30_70_100']; print(f'PR-AUC={c[\"onnx_pr_auc\"]:.6f} | Cleared={tp[\"approve_count\"]} | Review={tp[\"review_count\"]} | Declined={tp[\"decline_count\"]} | Flips@30={c[\"xgb_vs_onnx_flips_at_30\"]} @70={c[\"xgb_vs_onnx_flips_at_70\"]}')"

echo "========================================================================"
echo " STATUS: DAY_54_THRESHOLDS_VERIFIED (Score bands tuned to blueprint spec.)"
echo "========================================================================"
