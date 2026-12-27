#!/usr/bin/env bash
# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 5: DAY 63 CHECKOUT SIMULATOR END-TO-END VERIFICATION SCRIPT (Bash)
# FILE: scripts/frontend/verify_day63_checkout.sh
# PURPOSE: Cross-Platform Linux/macOS/WSL2 Verification for Merchant Checkout UX
# ==============================================================================

set -euo pipefail

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
GATEWAY_DIR="${REPO_ROOT}/services/gateway"
FRONTEND_DIR="${REPO_ROOT}/frontend"
GATEWAY_PORT=18080
VITE_PORT=15173
GATEWAY_URL="http://127.0.0.1:${GATEWAY_PORT}"
VITE_URL="http://127.0.0.1:${VITE_PORT}"
TEMP_GW_BIN="/tmp/novaris_gateway_day63_verify"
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

# 1. Run Go internal/checkout, TestDay63 & cmd/week9audit:
cd "${GATEWAY_DIR}"
go test -v -count=1 ./internal/checkout
go test -v -count=1 -run "TestDay63" .
go test -v -count=1 ./cmd/week9audit

# 2. Verify React strict TS, 30/30 Vitest & Vite bundle:
cd "${FRONTEND_DIR}"
npm run typecheck
npm run test
npm run build

# 3. Boot compiled Go Gateway + Vite dev reverse proxy:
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

# 4. Run full zero-refresh Checkout Simulator -> WS -> Triage live verification:
VITE_CHECK_URL="${VITE_URL}" node -e '
const baseUrl = process.env.VITE_CHECK_URL;
const wsUrl = baseUrl.replace(/^http/, "ws") + "/ws";
(async () => {
  const ws = new WebSocket(wsUrl);
  const pushed = new Set();
  let sawHello = false;
  await new Promise((resolve, reject) => {
    const timer = setTimeout(() => reject(new Error("Day 63 WS timeout")), 9000);
    ws.onmessage = (m) => {
      const d = JSON.parse(m.data);
      if (d.kind === "ws.hello") sawHello = true;
      else if (d.kind === "tx.event" && d.transaction_id) pushed.add(d.transaction_id);
      if (sawHello && pushed.size >= 3) { clearTimeout(timer); resolve(); }
    };
    ws.onopen = async () => {
      const key = `chk-sh-${Date.now()}`;
      const clean = { merchant_id: "merchant_cafe", item_title: "Coffee", amount_cents: 4850, currency: "USD", device_trust: "trusted", idempotency_key: key };
      const r1 = await (await fetch(`${baseUrl}/api/gateway/v1/checkout/simulate`, { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify(clean) })).json();
      if (r1.fraud_decision !== "CLEARED") throw new Error("Expected CLEARED");
      const r2 = await (await fetch(`${baseUrl}/api/gateway/v1/checkout/simulate`, { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify(clean) })).json();
      if (!r2.idempotent_replayed) throw new Error("Expected replay");
      const rev = await (await fetch(`${baseUrl}/api/gateway/v1/checkout/simulate`, { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify({ ...clean, idempotency_key: "", amount_cents: 625000, device_trust: "new_device" }) })).json();
      if (rev.fraud_decision !== "REVIEW") throw new Error("Expected REVIEW");
      const dec = await fetch(`${baseUrl}/api/gateway/v1/checkout/simulate`, { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify({ ...clean, idempotency_key: "", amount_cents: 2850000, device_trust: "untrusted" }) });
      if (dec.status !== 403) throw new Error("Expected HTTP 403");
    };
  });
  ws.close(1000);
  console.log("DAY_63_CHECKOUT_SIMULATOR_VERIFIED");
})();
'
