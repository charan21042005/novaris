#!/usr/bin/env bash
# ==============================================================================
# NOVARIS: Repeatable Day 34 Live Adversarial Double-Spend Attack Runner (Bash)
# FILE: loadtests/run_adversarial.sh
# ==============================================================================
set -euo pipefail

GATEWAY_URL="${GATEWAY_URL:-http://127.0.0.1:18081}"
PORT="${PORT:-18081}"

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
  PORT="${PORT}" \
  NOVARIS_RATE_LIMIT_CAPACITY="10000" \
  NOVARIS_RATE_LIMIT_REFILL="5000" \
  go run ./services/gateway >/tmp/novaris-day34-gw.log 2>&1 &
  GW_PID=$!

  for _ in $(seq 1 40); do
    if curl -sf "${GATEWAY_URL}/healthz" >/dev/null 2>&1; then break; fi
    sleep 0.25
  done
fi

k6 run \
  -e "GATEWAY_URL=${GATEWAY_URL}" \
  -e "SUMMARY_JSON=loadtests/baselines/k6_adversarial_latest.json" \
  -e "SUMMARY_MD=loadtests/baselines/k6_adversarial_summary.md" \
  loadtests/k6_adversarial_doublespend.js
