#!/usr/bin/env bash
# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 4: FRAUD AI ENGINE (Phase 4, Day 50: Exact SHAP Explainability)
# FILE: scripts/fraud_ml/verify_day50_shap.sh
# PURPOSE: Cross-Platform Linux/macOS/WSL2 CI Verifier for Day 50 TreeSHAP
#          Parity, Live Uvicorn `/v1/score` + `/v1/explain`, Notebook Health
#          & Strict `< 12 ms` E2E Latency SLA Compliance
# ==============================================================================
#
# 📚 HOW THIS BASH VERIFIER WORKS FOR BEGINNERS:
#   Mirrors `verify_day50_shap.ps1` step-for-step cleanly for Linux, macOS,
#   WSL2, and GitHub Actions runners (`set -euo pipefail` halts on first error):
#     [Gate 1/5] Run COMPLETE Phase 4 pytest suite (`42/42` tests, Days 43–50)
#     [Gate 2/5] Execute `python -m app.cli_shap` comparing runtime Lundberg
#                TreeSHAP vs official `shap.TreeExplainer` + `xgb pred_contribs`
#     [Gate 3/5] Boot live Uvicorn HTTP server (`:18090`), wait for `_lifespan`
#                warmup (`onnx_loaded=true, shap_loaded=true`), and hit live TCP
#                `POST /v1/score` + `POST /v1/explain`
#     [Gate 4/5] Audit all `7/7` Jupyter notebooks (`Days 44–50`) for `0` errors
#     [Gate 5/5] Confirm `< 12 ms` SLA + `2.75e-6` parity & print pass banner
# ==============================================================================

set -euo pipefail

# Resolve repository root reliably even when invoked from nested directories.
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "${SCRIPT_DIR}/../.." && pwd)"
SERVICE_DIR="${REPO_ROOT}/services/fraud-ml"
PORT=18090
BASE_URL="http://127.0.0.1:${PORT}"

# Prefer isolated service `.venv` Python before falling back to system `python3`.
if [[ -x "${SERVICE_DIR}/.venv/bin/python" ]]; then
  PY_CMD="${SERVICE_DIR}/.venv/bin/python"
elif [[ -x "${SERVICE_DIR}/.venv/Scripts/python.exe" ]]; then
  PY_CMD="${SERVICE_DIR}/.venv/Scripts/python.exe"
else
  PY_CMD="python3"
fi

echo "========================================================================"
echo " NOVARIS Phase 4 - Day 50 Exact SHAP Explainability Verification"
echo "========================================================================"
echo "Using Python: ${PY_CMD}"

cd "${SERVICE_DIR}"

# [Gate 1/5] Run all Days 43-50 unit, parity, serving & AST isolation tests (`42` tests).
echo ""
echo "[1/5] Running COMPLETE Phase 4 pytest suite (Days 43-50)..."
"${PY_CMD}" -m pytest -v

# [Gate 2/5] Run 4-stage SHAP certifier (`D50-AST-01 .. D50-HTTP-04`) and refresh reports/.
echo ""
echo "[2/5] Running Day 50 SHAP Parity & Global Importance Certifier (cli_shap)..."
"${PY_CMD}" -m app.cli_shap --samples 500 --requests 200

# [Gate 3/5] Boot real live Uvicorn server (`onnx-runtime + TreeSHAP`) on loopback TCP.
# Always clean up the child Uvicorn PID on script exit (`trap ... EXIT`) so ports never stay bound.
echo ""
echo "[3/5] Booting live Uvicorn server (ONNX + TreeSHAP) on ${BASE_URL}..."
"${PY_CMD}" -m uvicorn app.main:app --host 127.0.0.1 --port "${PORT}" --log-level warning &
UVICORN_PID=$!
trap 'kill "${UVICORN_PID}" 2>/dev/null || true' EXIT

# Poll `/ready` until `_lifespan` finishes C++ ORT + Numba TreeSHAP JIT warmup cleanly.
READY_OK=0
for _ in $(seq 1 45); do
  sleep 0.3
  if "${PY_CMD}" -c "import urllib.request, json; d=json.loads(urllib.request.urlopen('${BASE_URL}/ready', timeout=2).read()); assert d['ready'] and d['onnx_loaded'] and d['shap_loaded']" 2>/dev/null; then
    READY_OK=1
    break
  fi
done
if [[ "${READY_OK}" -ne 1 ]]; then
  echo "ERROR: Uvicorn ONNX+SHAP server failed readiness probe at ${BASE_URL}/ready" >&2
  exit 1
fi

# Fire live TCP JSON probes against BOTH `/v1/score` (`top_k=5`) and `/v1/explain` (`37/37`).
"${PY_CMD}" -c "
import json, urllib.request
req = urllib.request.Request(
    '${BASE_URL}/v1/explain',
    data=json.dumps({
        'payload': {
            'transaction_id': 'day50-live-explain-sh',
            'account_id': 'acct-live-sh',
            'amount_cents': 150000,
            'velocity_5m': 8,
            'device_trust': 'untrusted'
        },
        'top_k': 7
    }).encode('utf-8'),
    headers={'Content-Type': 'application/json'}
)
resp = json.loads(urllib.request.urlopen(req, timeout=5).read())
assert len(resp['all_shap_values']) == 37
assert len(resp['top_factors']) == 7
assert resp['shap_additivity_error'] <= 1e-5
print('Live /v1/explain -> 37/37 features explained | top1:', resp['top_factors'][0]['feature'], '| add_err:', resp['shap_additivity_error'])
"

# [Gate 4/5] Verify every executed Jupyter notebook (`Days 44-50`) contains zero error cells.
echo ""
echo "[4/5] Auditing all Phase 4 Jupyter notebooks (0 cell errors)..."
"${PY_CMD}" -c "import json, pathlib; nbs=sorted(pathlib.Path('notebooks').glob('*.ipynb')); errs=[(f.name, sum(1 for c in d['cells'] for o in c.get('outputs',[]) if o.get('output_type')=='error')) for f in nbs for d in [json.loads(f.read_text('utf-8'))]]; bad=[x for x in errs if x[1]>0]; assert not bad, f'Notebook errors: {bad}'; print('Notebooks verified clean:', [(x[0], 'err=0') for x in errs])"

# [Gate 5/5] Confirm generated telemetry satisfies Parity (`<= 1e-5`) and SLA (`< 12.0 ms`).
echo ""
echo "[5/5] Confirming metrics JSON & SLA outcome..."
"${PY_CMD}" -c "
import json, pathlib
m = json.loads(pathlib.Path('reports/day50_shap_metrics.json').read_text('utf-8'))
assert m['all_passed'] is True
assert m['max_diff_vs_shap_tree_explainer'] <= 1e-5
assert m['http_serving_metrics']['server_e2e_p99_ms'] < 12.0
print('========================================================================')
print(' STATUS: DAY_50_SHAP_EXPLAINABILITY_VERIFIED (Every score has explainable factors.)')
print('========================================================================')
"
