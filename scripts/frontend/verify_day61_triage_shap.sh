#!/usr/bin/env bash
# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 5: ANALYST TRIAGE UI & SHAP VISUALIZATION (Phase 5, Day 61)
# FILE: scripts/frontend/verify_day61_triage_shap.sh
# PURPOSE: End-to-End Verification: Go /v1/triage/* + Live SHAP WS -> Analyst UI
# ==============================================================================

set -euo pipefail

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
GATEWAY_DIR="${REPO_ROOT}/services/gateway"
FRONTEND_DIR="${REPO_ROOT}/frontend"
GATEWAY_PORT=18080
VITE_PORT=15173
GATEWAY_URL="http://127.0.0.1:${GATEWAY_PORT}"
VITE_URL="http://127.0.0.1:${VITE_PORT}"
TEMP_GW_BIN="/tmp/novaris_gateway_day61_verify"
GW_PID=""
VITE_PID=""

# Ensure Vite dev server and Go Gateway child processes always terminate cleanly on exit or error.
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

# 1. Run Go unit + integration proofs for WebSocket hub, Triage QueueStore, and Day 59-61 Gateway suite.
cd "${GATEWAY_DIR}"
go test -v -count=1 ./internal/ws ./internal/triage
go test -v -count=1 -run "TestDay59|TestDay60|TestDay61" .

# 2. Verify React/TypeScript type safety, Vitest unit/UI tests, and production Vite bundle.
cd "${FRONTEND_DIR}"
npm run typecheck
npm run test
npm run build

# 3. Compile and boot standalone Go Gateway on ephemeral port 18080 for full-stack HTTP probing.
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

# 4. Launch Vite proxy server forwarding `/api/gateway/*` to Go Gateway on port 18080.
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

# 5. Exercise live `/v1/triage/probe` -> `/queue` -> `/cases/{id}` -> `/verdict` (`CONFIRMED_FRAUD`) flow via Vite proxy.
VITE_CHECK_URL="${VITE_URL}" node -e '
const baseUrl = process.env.VITE_CHECK_URL;
(async () => {
  await fetch(baseUrl + "/api/gateway/v1/triage/probe", { method: "POST" });
  const q = await (await fetch(baseUrl + "/api/gateway/v1/triage/queue")).json();
  if (!q.cases || q.cases.length < 2) throw new Error("Missing seeded triage cases");
  const c = q.cases[0];
  const d = await (await fetch(baseUrl + "/api/gateway/v1/triage/cases/" + encodeURIComponent(c.transaction_id))).json();
  if (!d.explanation_factors || d.explanation_factors.length < 3) throw new Error("Missing SHAP factors");
  const v = await (await fetch(baseUrl + "/api/gateway/v1/triage/cases/" + encodeURIComponent(c.transaction_id) + "/verdict", {
    method: "POST", headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ verdict: "CONFIRMED_FRAUD", analyst_id: "verify_day61_sh" })
  })).json();
  if (v.status !== "CONFIRMED_FRAUD") throw new Error("Expected CONFIRMED_FRAUD status");
  console.log("DAY_61_ANALYST_SHAP_TRIAGE_VERIFIED");
})();
'
