#!/usr/bin/env bash
# ==============================================================================
# NOVARIS: Repeatable Day 33 k6 Baseline Runner (Linux / macOS Bash)
# FILE: loadtests/run_baseline.sh
# ==============================================================================
set -euo pipefail

PROFILE="${1:-baseline}"
GATEWAY_URL="${GATEWAY_URL:-http://127.0.0.1:18080}"
PROCESSING_MODE="${PROCESSING_MODE:-event-driven}"
PORT="${PORT:-18080}"

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "${SCRIPT_DIR}/.." && pwd)"
cd "${REPO_ROOT}"

mkdir -p loadtests/baselines

GW_PID=""
cleanup() {
  if [[ -n "${GW_PID}" ]]; then
    kill "${GW_PID}" 2>/dev/null || true
    wait "${GW_PID}" 2>/dev/null || true
  fi
}
trap cleanup EXIT

if ! curl -sf "${GATEWAY_URL}/healthz" >/dev/null 2>&1; then
  echo "[DAY 33] Building & launching ephemeral NOVARIS Gateway on :${PORT}..."
  PORT="${PORT}" \
  NOVARIS_RATE_LIMIT_CAPACITY="10000" \
  NOVARIS_RATE_LIMIT_REFILL="5000" \
  go run ./services/gateway >/tmp/novaris-day33-gw.log 2>&1 &
  GW_PID=$!

  for _ in $(seq 1 40); do
    if curl -sf "${GATEWAY_URL}/healthz" >/dev/null 2>&1; then
      break
    fi
    sleep 0.25
  done
fi

k6 run \
  -e "PROFILE=${PROFILE}" \
  -e "GATEWAY_URL=${GATEWAY_URL}" \
  -e "PROCESSING_MODE=${PROCESSING_MODE}" \
  -e "SUMMARY_JSON=loadtests/baselines/k6_${PROFILE}_latest.json" \
  -e "SUMMARY_MD=loadtests/baselines/k6_${PROFILE}_summary.md" \
  loadtests/k6_full_transaction_flow.js
