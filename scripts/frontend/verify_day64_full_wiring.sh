#!/usr/bin/env bash
# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 5: DAY 64 FULL WIRING & ZERO MOCK DATA VERIFICATION SCRIPT (Bash)
# FILE: scripts/frontend/verify_day64_full_wiring.sh
# PURPOSE: Cross-Platform Linux/macOS/WSL2 Verification for Zero-Mock Full Wiring
# ==============================================================================

set -euo pipefail

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
GATEWAY_DIR="${REPO_ROOT}/services/gateway"
FRONTEND_DIR="${REPO_ROOT}/frontend"
GATEWAY_PORT=18080
VITE_PORT=15173
GATEWAY_URL="http://127.0.0.1:${GATEWAY_PORT}"
VITE_URL="http://127.0.0.1:${VITE_PORT}"
TEMP_GW_BIN="/tmp/novaris_gateway_day64_verify"
GW_PID=""
VITE_PID=""

cleanup() {
  if [[ -n "${VITE_PID}" ]] && kill -0 "${VITE_PID}" 2>/dev/null; then
    kill "${VITE_PID}" 2>/dev/null || true
    wait "${VITE_PID}" 2>/dev/null || true
  fi
  if [[ -n "${GW_PID}" ]] && kill -0 "${GW_PID}" 2>/dev/null; then
    kill "${GW_PID}" 2>/dev/null || true
    wait "${GW_PID}" 2>/dev/null || true
  fi
  rm -f "${TEMP_GW_BIN}"
}
trap cleanup EXIT

# [1/5] Static zero-mock source scan inside frontend/src:
if grep -rnE "DEFAULT_CHECKOUT_PRESETS|\bMOCK_[A-Z0-9_]+\b|\bFAKE_[A-Z0-9_]+\b|\bDUMMY_[A-Z0-9_]+\b" "${FRONTEND_DIR}/src" >/dev/null; then
  echo "ERROR: Hardcoded mock fixture found in frontend/src" >&2
  exit 1
fi

# [2/5] Run Go TestDay64, internal/checkout & cmd/week9audit:
cd "${GATEWAY_DIR}"
go test -v -count=1 ./internal/checkout
go test -v -count=1 -run "TestDay64" .
go test -v -count=1 ./cmd/week9audit

# [3/5] Run React strict TS, 35/35 Vitest & Vite bundle:
cd "${FRONTEND_DIR}"
npm run typecheck
npm run test
npm run build

# [4/5] Boot compiled Go Gateway + Vite dev reverse proxy:
cd "${GATEWAY_DIR}"
go build -o "${TEMP_GW_BIN}" .
PORT="${GATEWAY_PORT}" "${TEMP_GW_BIN}" >/dev/null 2>&1 &
GW_PID=$!

for _ in $(seq 1 40); do
  sleep 0.2
  if curl -fsS "${GATEWAY_URL}/healthz" >/dev/null 2>&1; then
    break
  fi
done

cd "${FRONTEND_DIR}"
VITE_PROXY_GATEWAY_URL="${GATEWAY_URL}" VITE_PROXY_WS_URL="ws://127.0.0.1:${GATEWAY_PORT}" \
  node ./node_modules/vite/bin/vite.js --host 127.0.0.1 --port "${VITE_PORT}" --strictPort >/dev/null 2>&1 &
VITE_PID=$!

for _ in $(seq 1 40); do
  sleep 0.25
  if curl -fsS "${VITE_URL}/" >/dev/null 2>&1; then
    break
  fi
done

# [5/5] Probe live endpoints through Vite proxy:
VITE_CHECK_URL="${VITE_URL}" node -e '
const baseUrl = process.env.VITE_CHECK_URL;
(async () => {
  for (const p of ["/healthz", "/v1/resilience/status", "/v1/ws/status", "/v1/checkout/presets", "/v1/ops/metrics"]) {
    const r = await fetch(`${baseUrl}/api/gateway${p}`);
    if (r.status !== 200) throw new Error(`Expected 200 on ${p}, got ${r.status}`);
  }
  const sim = await (await fetch(`${baseUrl}/api/gateway/v1/checkout/simulate`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ merchant_id: "m_hw", item_title: "Workstation", amount_cents: 625000, currency: "USD", device_trust: "new_device" }),
  })).json();
  if (!sim.ok || sim.fraud_decision !== "REVIEW") throw new Error("Expected REVIEW");
  console.log("DAY_64_FULL_WIRING_VERIFIED");
})();
'
