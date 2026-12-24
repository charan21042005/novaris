#!/usr/bin/env bash
# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 5: OPERATIONS DASHBOARD & APACHE ECHARTS TELEMETRY (Phase 5, Day 60)
# FILE: scripts/frontend/verify_day60_echarts.sh
# PURPOSE: End-to-End Verification: Go /v1/ops/metrics + Burst WS -> ECharts UI
# ==============================================================================
#
# 📚 5-STAGE ZERO-MOCK CERTIFICATION PIPELINE (LINUX / MACOS / WSL2 BASH):
#    [1/5] Verify Go OpsMetrics quantiles (`./internal/ws`) + Gateway /v1/ops/metrics.
#    [2/5] Verify strict TS, 19/19 Vitest specs & tree-shaken Vite echarts-vendor.
#    [3/5] Launch isolated Go Gateway (:18080) & Vite Dev Proxy (:15173) under trap.
#    [4/5] Serve OpsChartsDeck.tsx, send `client.emit_burst` (12x) & assert live metrics.
#    [5/5] Print official certificate `DAY_60_ECHARTS_DASHBOARD_VERIFIED`.
# ==============================================================================

set -euo pipefail

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
GATEWAY_DIR="${REPO_ROOT}/services/gateway"
FRONTEND_DIR="${REPO_ROOT}/frontend"
GATEWAY_PORT=18080
VITE_PORT=15173
GATEWAY_URL="http://127.0.0.1:${GATEWAY_PORT}"
VITE_URL="http://127.0.0.1:${VITE_PORT}"
TEMP_GW_BIN="/tmp/novaris_gateway_day60_verify"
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
go test -v ./internal/ws
go test -v -run "TestDay59|TestDay60" .

cd "${FRONTEND_DIR}"
npm run typecheck
npm run test
npm run build
ls "${FRONTEND_DIR}"/dist/assets/echarts-vendor-*.js >/dev/null

cd "${GATEWAY_DIR}"
go build -o "${TEMP_GW_BIN}" .
PORT="${GATEWAY_PORT}" "${TEMP_GW_BIN}" >/tmp/novaris_day60_gw.log 2>&1 &
GW_PID=$!

for _ in $(seq 1 40); do
  if curl -fsS "${GATEWAY_URL}/healthz" >/dev/null 2>&1; then break; fi
  sleep 0.2
done

cd "${FRONTEND_DIR}"
VITE_PROXY_GATEWAY_URL="${GATEWAY_URL}" VITE_PROXY_WS_URL="ws://127.0.0.1:${GATEWAY_PORT}" \
  node "${FRONTEND_DIR}/node_modules/vite/bin/vite.js" --host 127.0.0.1 --port "${VITE_PORT}" --strictPort >/tmp/novaris_day60_vite.log 2>&1 &
VITE_PID=$!

for _ in $(seq 1 40); do
  if curl -fsS "${VITE_URL}/" >/dev/null 2>&1; then break; fi
  sleep 0.25
done

curl -fsS "${VITE_URL}/src/components/charts/OpsChartsDeck.tsx" | grep -q "OpsChartsDeck"

WS_TARGET_URL="ws://127.0.0.1:${VITE_PORT}/ws" METRICS_URL="${VITE_URL}/api/gateway/v1/ops/metrics" node - <<'EOF'
const ws = new WebSocket(process.env.WS_TARGET_URL);
let received = 0;
setTimeout(() => process.exit(1), 8000);
ws.addEventListener("open", () => ws.send(JSON.stringify({ action: "client.emit_burst", count: 12 })));
ws.addEventListener("message", async (ev) => {
  const msg = JSON.parse(String(ev.data));
  if (msg.kind === "tx.event") {
    received += 1;
    if (received >= 12) {
      const mResp = await fetch(process.env.METRICS_URL);
      const snap = await mResp.json();
      if (snap.total_events < 12 || snap.p99_ms <= 0 || snap.slo_budget_ms !== 12) process.exit(1);
      ws.close(1000);
      process.exit(0);
    }
  }
});
EOF

echo "DAY_60_ECHARTS_DASHBOARD_VERIFIED"
