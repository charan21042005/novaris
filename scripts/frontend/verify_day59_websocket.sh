#!/usr/bin/env bash
# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 5: OPERATIONS DASHBOARD & REAL-TIME WEBSOCKET HUB (Phase 5, Day 59)
# FILE: scripts/frontend/verify_day59_websocket.sh
# PURPOSE: Full-Stack E2E Proof: Go RFC 6455 WS Hub <-> Vite /ws Proxy <-> Client
# ==============================================================================

set -euo pipefail

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
GATEWAY_DIR="${REPO_ROOT}/services/gateway"
FRONTEND_DIR="${REPO_ROOT}/frontend"
GATEWAY_PORT=18080
VITE_PORT=15173
GATEWAY_URL="http://127.0.0.1:${GATEWAY_PORT}"
VITE_URL="http://127.0.0.1:${VITE_PORT}"
TEMP_GW_BIN="/tmp/novaris_gateway_day59_verify"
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

cd "${GATEWAY_DIR}"
go test ./internal/ws
go test -run TestDay59_GatewayWebSocketBroadcastsLivePaymentsAndProbes .

cd "${FRONTEND_DIR}"
npm run typecheck
npm run test
npm run build

cd "${GATEWAY_DIR}"
go build -o "${TEMP_GW_BIN}" .
PORT="${GATEWAY_PORT}" "${TEMP_GW_BIN}" >/tmp/novaris_day59_gw.log 2>&1 &
GW_PID=$!

for _ in $(seq 1 40); do
  if curl -fsS "${GATEWAY_URL}/healthz" >/dev/null 2>&1; then
    break
  fi
  sleep 0.2
done

cd "${FRONTEND_DIR}"
VITE_PROXY_GATEWAY_URL="${GATEWAY_URL}" VITE_PROXY_WS_URL="ws://127.0.0.1:${GATEWAY_PORT}" \
  node "${FRONTEND_DIR}/node_modules/vite/bin/vite.js" --host 127.0.0.1 --port "${VITE_PORT}" --strictPort >/tmp/novaris_day59_vite.log 2>&1 &
VITE_PID=$!

for _ in $(seq 1 40); do
  if curl -fsS "${VITE_URL}/" >/dev/null 2>&1; then
    break
  fi
  sleep 0.25
done

WS_TARGET_URL="ws://127.0.0.1:${VITE_PORT}/ws" PROBE_HTTP_URL="${GATEWAY_URL}/v1/ws/probe?scenario=review" node - <<'EOF'
const ws = new WebSocket(process.env.WS_TARGET_URL);
let sawHello = false, sawPong = false, sawBroadcast = false;
setTimeout(() => process.exit(1), 8000);
ws.addEventListener("open", () => ws.send(JSON.stringify({ action: "client.ping", client_sent_at: Date.now() })));
ws.addEventListener("message", async (ev) => {
  const msg = JSON.parse(String(ev.data));
  if (msg.kind === "ws.hello") sawHello = true;
  else if (msg.kind === "server.pong") {
    sawPong = true;
    await fetch(process.env.PROBE_HTTP_URL, { method: "POST" });
  } else if (msg.kind === "tx.event" && msg.fraud_decision === "REVIEW") {
    sawBroadcast = true;
    if (sawHello && sawPong && sawBroadcast) { ws.close(1000); process.exit(0); }
  }
});
EOF

echo "DAY_59_WEBSOCKET_LIVE_VERIFIED"
