#!/usr/bin/env bash
# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 4: FRAUD AI ENGINE (Phase 4, Day 52: Kafka Integration Verification)
# FILE: scripts/fraud_ml/verify_day52_kafka.sh
# PURPOSE: Cross-Platform Linux/macOS/WSL2 CI Verifier for Day 52 Go Kafka
#          Integration <-> Live Python ONNX + TreeSHAP + Feast Microservice
# ==============================================================================

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "${SCRIPT_DIR}/../.." && pwd)"
SERVICE_DIR="${REPO_ROOT}/services/fraud-ml"
PORT=18090
BASE_URL="http://127.0.0.1:${PORT}"
TMP_VERIFY_BIN="/tmp/novaris_verifykafkafraud_ci"
TMP_WORKER_BIN="/tmp/novaris_fraudconsumer_ci"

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
  rm -f "${TMP_VERIFY_BIN}" "${TMP_WORKER_BIN}"
}
trap cleanup EXIT

echo "========================================================================"
echo " NOVARIS Phase 4 - Day 52 Kafka Integration Verification"
echo "========================================================================"
echo "Using Python : ${PY_CMD}"

cd "${REPO_ROOT}"

echo ""
echo "[1/5] Running Go Kafka/Resilience test suites & compiling verifykafkafraud..."
go test ./services/gateway/internal/resilience/... ./services/gateway/internal/streaming/... ./services/enrichment/... ./services/settlement/...
go build -o "${TMP_VERIFY_BIN}" ./services/gateway/cmd/verifykafkafraud
go build -o "${TMP_WORKER_BIN}" ./services/gateway/cmd/fraudconsumer

cd "${SERVICE_DIR}"

echo ""
echo "[2/5] Running COMPLETE Phase 4 Python pytest suite (Days 43-52)..."
"${PY_CMD}" -m pytest -v

echo ""
echo "[3/5] Running Day 52 Kafka Integration Certifier (python -m app.cli_kafka)..."
"${PY_CMD}" -m app.cli_kafka --requests 50

echo ""
echo "[4/5] Booting live Uvicorn server on ${BASE_URL} & hitting Go <-> Python bridge..."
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

"${TMP_VERIFY_BIN}" -ml-url "${BASE_URL}" -batch 30

echo ""
echo "[5/5] Auditing all Phase 4 Jupyter notebooks (0 errors) & JSON metrics..."
"${PY_CMD}" -c "import json, pathlib; nbs=sorted(pathlib.Path('notebooks').glob('*.ipynb')); errs=[(f.name, sum(1 for c in d['cells'] for o in c.get('outputs',[]) if o.get('output_type')=='error')) for f in nbs for d in [json.loads(f.read_text('utf-8'))]]; bad=[x for x in errs if x[1]>0]; assert not bad, f'Notebook errors: {bad}'; print('Notebooks verified clean:', [(x[0], 'err=0') for x in errs])"
"${PY_CMD}" -c "import json; m=json.load(open('reports/day52_kafka_metrics.json', encoding='utf-8')); assert m['all_passed']; lm=m['latency_metrics']; print(f'Python Kafka Bridge SLA: Mean={lm[\"server_e2e_mean_ms\"]}ms P99={lm[\"server_e2e_p99_ms\"]}ms Compliance={lm[\"within_sla_rate\"]*100:.1f}%')"

echo "========================================================================"
echo " STATUS: DAY_52_KAFKA_INTEGRATION_VERIFIED (Live transactions get real scores.)"
echo "========================================================================"
