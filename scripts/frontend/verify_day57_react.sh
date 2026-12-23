#!/usr/bin/env bash
# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 5: OPERATIONS DASHBOARD (Phase 5, Day 57)
# FILE: scripts/frontend/verify_day57_react.sh
# PURPOSE: End-to-End Automated Verification of TypeScript, Vitest, Build & Live Vite Server
# ==============================================================================

set -euo pipefail

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
FRONTEND_DIR="${REPO_ROOT}/frontend"
VITE_PORT=15173
BASE_URL="http://127.0.0.1:${VITE_PORT}"
VITE_PID=""

cleanup() {
  if [[ -n "${VITE_PID}" ]] && kill -0 "${VITE_PID}" 2>/dev/null; then
    kill "${VITE_PID}" 2>/dev/null || true
    wait "${VITE_PID}" 2>/dev/null || true
  fi
}
trap cleanup EXIT

cd "${FRONTEND_DIR}"

if [[ ! -d "node_modules" ]]; then
  echo "[0/4] Installing npm dependencies cleanly..."
  npm install
fi

echo "[1/4] Running strict TypeScript check (npm run typecheck)..."
npm run typecheck

echo "[2/4] Running Vitest + Testing Library DOM specs (npm run test)..."
npm run test

echo "[3/4] Building production Vite bundle (npm run build)..."
npm run build
test -f "${FRONTEND_DIR}/dist/index.html"

echo "[4/4] Booting live Vite dev server on ${BASE_URL} and probing ESM delivery..."
node "${FRONTEND_DIR}/node_modules/vite/bin/vite.js" --host 127.0.0.1 --port "${VITE_PORT}" --strictPort >/tmp/novaris_day57_vite.log 2>&1 &
VITE_PID=$!

for _ in $(seq 1 40); do
  if curl -fsS "${BASE_URL}/" >/dev/null 2>&1; then
    break
  fi
  sleep 0.25
done

curl -fsS "${BASE_URL}/" | grep -q '<div id="root"></div>'
curl -fsS "${BASE_URL}/@vite/client" >/dev/null
curl -fsS "${BASE_URL}/src/main.tsx" | grep -q 'createRoot'
curl -fsS "${BASE_URL}/src/App.tsx" | grep -q 'BlankWorkspaceCanvas'

echo "DAY_57_REACT_VITE_SHELL_VERIFIED"
