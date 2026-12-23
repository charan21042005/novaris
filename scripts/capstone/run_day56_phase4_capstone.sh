#!/usr/bin/env bash
# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# DAY 56 PHASE 4 CAPSTONE RUNNER (Linux / macOS / WSL2 `-race`)
# FILE: scripts/capstone/run_day56_phase4_capstone.sh
# ==============================================================================
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "${SCRIPT_DIR}/../.." && pwd)"
SERVICE_DIR="${REPO_ROOT}/services/fraud-ml"
PY_CMD="python3"
if [[ -x "${SERVICE_DIR}/.venv/bin/python" ]]; then
  PY_CMD="${SERVICE_DIR}/.venv/bin/python"
elif [[ -x "${SERVICE_DIR}/.venv/Scripts/python.exe" ]]; then
  PY_CMD="${SERVICE_DIR}/.venv/Scripts/python.exe"
fi

PORT=18090
BASE_URL="http://127.0.0.1:${PORT}"

cd "${REPO_ROOT}"
echo "[DAY 56 CAPSTONE 1/5] Running Go internal + TestPhase4 (-race safe) + Day 11-55..."
go test -race ./services/gateway/internal/resilience/... ./services/gateway/internal/streaming/... ./services/gateway/internal/enrichment/... ./services/enrichment/... ./services/settlement/...
go test -race -v -run "TestPhase4" ./services/gateway ./services/gateway/cmd/phase4audit/...
go test -run "TestDay55|TestDay54|TestDay53|TestDay32|TestDay41|TestDay11|TestSettle" ./services/gateway

echo "[DAY 56 CAPSTONE 2/5] Re-running Day 55 Grafana k6 sub-12ms benchmark..."
bash "${REPO_ROOT}/loadtests/run_day55_fraud_bench.sh" baseline

echo "[DAY 56 CAPSTONE 3/5] Running live Go cmd/phase4audit against tuned Fraud-ML..."
pushd "${SERVICE_DIR}" >/dev/null
"${PY_CMD}" -m app.main --host 127.0.0.1 --port "${PORT}" --workers 1 >/dev/null 2>&1 &
SRV_PID=$!
cleanup() { kill "${SRV_PID}" >/dev/null 2>&1 || true; }
trap cleanup EXIT

for _ in $(seq 1 50); do
  if curl -fsS "${BASE_URL}/ready" >/dev/null 2>&1; then break; fi
  sleep 0.25
done
popd >/dev/null

go run ./services/gateway/cmd/phase4audit -ml-url "${BASE_URL}" -workers 4 -requests 600 -target-rps 120 -sla-ms 12.0
cleanup
trap - EXIT

echo "[DAY 56 CAPSTONE 4/5] Running full Phase 4 Pytest & cli_phase4_capstone..."
cd "${SERVICE_DIR}"
"${PY_CMD}" -m pytest -v
"${PY_CMD}" -m app.cli_phase4_capstone

echo "[DAY 56 CAPSTONE 5/5] Auditing all 13 executed Jupyter notebooks..."
"${PY_CMD}" - <<'EOF'
import json, pathlib
nbs = sorted(pathlib.Path("notebooks").glob("day*.ipynb"))
assert len(nbs) >= 13, f"Expected >=13 notebooks, found {len(nbs)}"
for p in nbs:
    nb = json.loads(p.read_text(encoding="utf-8"))
    errs = [o for c in nb["cells"] for o in c.get("outputs", []) if o.get("output_type") == "error"]
    assert len(errs) == 0, f"{p.name} has errors: {errs}"
    print(f"  Notebook {p.name}: cells={len(nb['cells'])} err=0 PASS")
EOF

echo "DAY 56 CAPSTONE COMPLETE: Fraud AI engine complete."
