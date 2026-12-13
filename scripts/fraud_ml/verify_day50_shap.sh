#!/usr/bin/env bash
# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 4: FRAUD AI ENGINE (Phase 4, Day 50: Exact SHAP Explainability)
# FILE: scripts/fraud_ml/verify_day50_shap.sh
# PURPOSE: Cross-Platform Linux/macOS/WSL2 CI Verifier for Day 50 SHAP Parity,
#          Live Uvicorn `/v1/score` + `/v1/explain`, Notebook Health & `< 12ms` SLA
# ==============================================================================

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "${SCRIPT_DIR}/../.." && pwd)"
SERVICE_DIR="${REPO_ROOT}/services/fraud-ml"
PORT=18090
BASE_URL="http://127.0.0.1:${PORT}"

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

echo ""
echo "[1/5] Running COMPLETE Phase 4 pytest suite (Days 43-50)..."
"${PY_CMD}" -m pytest -v

echo ""
echo "[2/5] Running Day 50 SHAP Parity & Global Importance Certifier (cli_shap)..."
"${PY_CMD}" -m app.cli_shap --samples 500 --requests 200

echo ""
echo "[3/5] Booting live Uvicorn server (ONNX + TreeSHAP) on ${BASE_URL}..."
"${PY_CMD}" -m uvicorn app.main:app --host 127.0.0.1 --port "${PORT}" --log-level warning &
UVICORN_PID=$!
trap 'kill "${UVICORN_PID}" 2>/dev/null || true' EXIT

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

echo ""
echo "[4/5] Auditing all Phase 4 Jupyter notebooks (0 cell errors)..."
"${PY_CMD}" -c "import json, pathlib; nbs=sorted(pathlib.Path('notebooks').glob('*.ipynb')); errs=[(f.name, sum(1 for c in d['cells'] for o in c.get('outputs',[]) if o.get('output_type')=='error')) for f in nbs for d in [json.loads(f.read_text('utf-8'))]]; bad=[x for x in errs if x[1]>0]; assert not bad, f'Notebook errors: {bad}'; print('Notebooks verified clean:', [(x[0], 'err=0') for x in errs])"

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
