#!/usr/bin/env bash
# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 5: WEEK 9 REVIEW & FRONTEND CORE SIGN-OFF (Phase 5, Day 62)
# FILE: scripts/frontend/verify_day62_week9_review.sh
# PURPOSE: Cumulative Week 9 Verification: cmd/week9audit + 25/25 Vitest + Live
#          Zero-Refresh WS -> ECharts OpsMetrics -> TreeSHAP Triage Verdict E2E
# ==============================================================================

# Strict shell failure propagation so any broken Go, TypeScript, Vitest, or WS assertion halts immediately:
set -euo pipefail

# Isolate test servers onto ports :18080 & :15173 so developer workflows on :8080/:5173 stay untouched:

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
GATEWAY_DIR="${REPO_ROOT}/services/gateway"
FRONTEND_DIR="${REPO_ROOT}/frontend"
GATEWAY_PORT=18080
VITE_PORT=15173
GATEWAY_URL="http://127.0.0.1:${GATEWAY_PORT}"
VITE_URL="http://127.0.0.1:${VITE_PORT}"
TEMP_GW_BIN="/tmp/novaris_gateway_day62_verify"
GW_PID=""
VITE_PID=""

# Always tear down background Gateway/Vite PIDs & temp binaries cleanly on script exit:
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

# 1. Go cmd/week9audit CLI + unit/integration suites:
cd "${GATEWAY_DIR}"
go run ./cmd/week9audit
go test -v -count=1 ./cmd/week9audit ./internal/ws ./internal/triage
go test -v -count=1 -run "TestDay59|TestDay60|TestDay61" .

# 2. Frontend TypeScript, Vitest & Vite bundle:
cd "${FRONTEND_DIR}"
npm run typecheck
npm run test
npm run build

# 3. Boot compiled Go Gateway + Vite dev proxy cleanly:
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

# 4. Run full live zero-refresh WebSocket + /v1/ops/metrics + /v1/triage/* E2E probe:
VITE_CHECK_URL="${VITE_URL}" node -e '
const baseUrl = process.env.VITE_CHECK_URL;
const wsUrl = baseUrl.replace(/^http/, "ws") + "/ws";
(async () => {
  const ws = new WebSocket(wsUrl);
  let sawHello = false, sawProbeTx = false, sawTriaged = false;
  await new Promise((resolve, reject) => {
    const timer = setTimeout(() => reject(new Error("WS verification timeout")), 8000);
    ws.onmessage = (m) => {
      const d = JSON.parse(m.data);
      if (d.kind === "ws.hello") sawHello = true;
      if (d.kind === "tx.event") {
        if (d.event_type === "novaris.fraud.triaged") sawTriaged = true;
        else sawProbeTx = true;
        if (sawHello && sawProbeTx && sawTriaged) { clearTimeout(timer); resolve(); }
      }
    };
    ws.onopen = async () => {
      await fetch(`${baseUrl}/api/gateway/v1/ws/probe?scenario=burst&count=6`, { method: "POST" });
      const probe = await (await fetch(`${baseUrl}/api/gateway/v1/triage/probe`, { method: "POST" })).json();
      const id = probe.cases[0].transaction_id;
      const metrics = await (await fetch(`${baseUrl}/api/gateway/v1/ops/metrics`)).json();
      if (metrics.total_events < 6) throw new Error("Missing burst ops metrics");
      const v = await (await fetch(`${baseUrl}/api/gateway/v1/triage/cases/${encodeURIComponent(id)}/verdict`, {
        method: "POST", headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ verdict: "CONFIRMED_FRAUD", analyst_id: "day62_week9_sh" }),
      })).json();
      if (v.status !== "CONFIRMED_FRAUD") throw new Error("Verdict mismatch");
    };
  });
  ws.close(1000);
  console.log("DAY_62_WEEK9_FRONTEND_CORE_FUNCTIONAL");
})();
'