#!/usr/bin/env bash
# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 5: OPERATIONS DASHBOARD (Phase 5, Day 58)
# FILE: scripts/frontend/verify_day58_ui.sh
# PURPOSE: End-to-End Automated Verification of Tailwind v4, Shadcn UI, Responsive Nav & Themes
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
  npm install
fi

test -f "${FRONTEND_DIR}/components.json"
npm run typecheck
npm run test
npm run build
grep -q "grid-cols-1" "${FRONTEND_DIR}"/dist/assets/*.css

node "${FRONTEND_DIR}/node_modules/vite/bin/vite.js" --host 127.0.0.1 --port "${VITE_PORT}" --strictPort >/tmp/novaris_day58_vite.log 2>&1 &
VITE_PID=$!

for _ in $(seq 1 40); do
  if curl -fsS "${BASE_URL}/" >/dev/null 2>&1; then
    break
  fi
  sleep 0.25
done

curl -fsS "${BASE_URL}/src/styles/tokens.css" | grep -q "data-theme='light'"
curl -fsS "${BASE_URL}/src/components/ui/button.tsx" | grep -q "buttonVariants"
curl -fsS "${BASE_URL}/src/components/SidebarNav.tsx" | grep -q "SidebarNav"

echo "DAY_58_TAILWIND_SHADCN_SHELL_VERIFIED"
