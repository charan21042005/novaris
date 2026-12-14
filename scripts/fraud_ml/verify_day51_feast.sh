#!/usr/bin/env bash
# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 4: FRAUD AI ENGINE (Phase 4, Day 51: Feast Feature Store Verification)
# FILE: scripts/fraud_ml/verify_day51_feast.sh
# PURPOSE: Cross-Platform Linux/macOS/WSL2 CI Verifier for Day 51 Feast Feature
#          Store Parity, Live Uvicorn `/v1/feast/*` + `/v1/score`, Notebook Health
#          & Strict `< 12 ms` E2E Latency SLA Compliance
# ==============================================================================
#
# 📚 HOW THIS BASH VERIFIER WORKS FOR BEGINNERS:
#   Mirrors `verify_day51_feast.ps1` step-for-step cleanly for Linux, macOS,
#   WSL2, and GitHub Actions runners (`set -euo pipefail` halts on first error):
#     [Gate 1/5] Run COMPLETE Phase 4 pytest suite (Days 43–51)
#     [Gate 2/5] Execute `python -m app.cli_feast` (`D51-REPO-01 .. D51-HTTP-04`)
#     [Gate 3/5] Boot live Uvicorn HTTP server (`:18090`), wait for `_lifespan`
#                warmup (`onnx=true, shap=true, feast=true`), and hit live TCP
#                `/v1/feast/status`, `/v1/feast/online-features`, and `/v1/score`
#     [Gate 4/5] Audit all executed Jupyter notebooks (`Days 44–51`) for `0` errors
#     [Gate 5/5] Confirm `< 12 ms` SLA + `0.0` skew & print verified banner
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
echo " NOVARIS Phase 4 - Day 51 Feast Feature Store Verification"
echo "========================================================================"
echo "Using Python: ${PY_CMD}"

cd "${SERVICE_DIR}"

# [Gate 1/5] Run all Days 43-51 unit, parity, serving, SHAP & Feast tests.
echo ""
echo "[1/5] Running COMPLETE Phase 4 pytest suite (Days 43-51)..."
"${PY_CMD}" -m pytest -v

# [Gate 2/5] Run 4-stage Feast certifier (`D51-REPO-01 .. D51-HTTP-04`) and refresh reports/.
echo ""
echo "[2/5] Running Day 51 Feast Train/Serve Zero-Skew Certifier (cli_feast)..."
"${PY_CMD}" -m app.cli_feast --samples 300 --requests 100

# [Gate 3/5] Boot real live Uvicorn server (`onnx-runtime + TreeSHAP + Feast`) on loopback TCP.
echo ""
echo "[3/5] Booting live Uvicorn server (ONNX + TreeSHAP + Feast) on ${BASE_URL}..."
"${PY_CMD}" -m uvicorn app.main:app --host 127.0.0.1 --port "${PORT}" --log-level warning &
UVICORN_PID=$!
trap 'kill "${UVICORN_PID}" 2>/dev/null || true' EXIT

# Poll `/ready` until `_lifespan` finishes ORT + TreeSHAP + Feast SQLite warmup cleanly.
READY_OK=0
for _ in $(seq 1 50); do
  sleep 0.3
  if "${PY_CMD}" -c "import urllib.request, json; d=json.loads(urllib.request.urlopen('${BASE_URL}/ready', timeout=2).read()); assert d['ready'] and d['onnx_loaded'] and d['shap_loaded'] and d['feast_loaded']" 2>/dev/null; then
    READY_OK=1
    break
  fi
done
if [[ "${READY_OK}" -ne 1 ]]; then
  echo "ERROR: Uvicorn ONNX+SHAP+Feast server failed readiness probe at ${BASE_URL}/ready" >&2
  exit 1
fi

# Fire live TCP JSON probes against `/v1/feast/status`, `/v1/feast/online-features`, & `/v1/score`.
"${PY_CMD}" -c "
import json, urllib.request
st = json.loads(urllib.request.urlopen('${BASE_URL}/v1/feast/status', timeout=3).read())
assert st['feast_project'] == 'novaris_fraud'

req_lookup = urllib.request.Request(
    '${BASE_URL}/v1/feast/online-features',
    data=json.dumps({
        'transaction_id': 'tx-kaggle-fraud541',
        'payer_id': 'acct-impossible-travel',
        'time_seconds': 406.0,
        'amount_dollars': 0.0,
    }).encode('utf-8'),
    headers={'Content-Type': 'application/json'}
)
lk = json.loads(urllib.request.urlopen(req_lookup, timeout=5).read())
assert lk['found_in_kaggle_online_store'] and lk['found_in_payer_online_store']

req_score = urllib.request.Request(
    '${BASE_URL}/v1/score',
    data=json.dumps({
        'transaction_id': 'tx-kaggle-fraud541',
        'account_id': 'acct-impossible-travel',
        'amount_cents': 1,
        'use_feast_online': True,
    }).encode('utf-8'),
    headers={'Content-Type': 'application/json'}
)
sc = json.loads(urllib.request.urlopen(req_score, timeout=5).read())
assert sc['decision'] == 'DECLINED' and sc['risk_score'] > 95.0
print('Live /v1/feast + /v1/score -> decision:', sc['decision'], 'risk:', sc['risk_score'], 'top1:', sc['explanation_factors'][0]['feature'])
"

# [Gate 4/5] Verify every executed Jupyter notebook (`Days 44-51`) contains zero error cells.
echo ""
echo "[4/5] Auditing all Phase 4 Jupyter notebooks (0 cell errors)..."
"${PY_CMD}" -c "import json, pathlib; nbs=sorted(pathlib.Path('notebooks').glob('*.ipynb')); errs=[(f.name, sum(1 for c in d['cells'] for o in c.get('outputs',[]) if o.get('output_type')=='error')) for f in nbs for d in [json.loads(f.read_text('utf-8'))]]; bad=[x for x in errs if x[1]>0]; assert not bad, f'Notebook errors: {bad}'; print('Notebooks verified clean:', [(x[0], 'err=0') for x in errs])"

# [Gate 5/5] Final JSON metrics assertion & SLA outcome banner.
echo ""
echo "[5/5] Final Day 51 Zero-Skew & SLA Audit..."
"${PY_CMD}" -c "import json; m=json.load(open('reports/day51_feast_metrics.json', encoding='utf-8')); assert m['all_passed'], 'day51_feast_metrics.json all_passed=false'; print(f\"  Zero-Skew Gate : 37D={m['consistency_audit']['max_skew_37d_train_vs_serve']} | 12D={m['consistency_audit']['max_skew_12d_payer_vs_serve']} | Flips={m['consistency_audit']['decision_flips_train_vs_serve']}\"); print(f\"  Latency SLA    : Server E2E Mean={m['http_serving_metrics']['server_e2e_mean_ms']}ms | P99={m['http_serving_metrics']['server_e2e_p99_ms']}ms (<12ms)\")"
echo "========================================================================"
echo " STATUS: DAY_51_FEAST_FEATURE_STORE_VERIFIED (Same features used in train & serve.)"
echo "========================================================================"
