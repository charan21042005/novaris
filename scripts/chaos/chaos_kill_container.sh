#!/usr/bin/env bash
# ==============================================================================
# NOVARIS: Day 36 Manual Container Kill & Zero-Loss Recovery Script (Bash)
# FILE: scripts/chaos/chaos_kill_container.sh
# ==============================================================================
set -euo pipefail

MODE="${MODE:-auto}"
TARGET_CONTAINER="${TARGET_CONTAINER:-novaris-redis}"
PORT="${PORT:-18082}"

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "${SCRIPT_DIR}/../.." && pwd)"
cd "${REPO_ROOT}"

# Auto-select Docker mode when Docker Desktop / Engine is running; otherwise test compiled Gateway SIGKILL:
if [[ "${MODE}" == "auto" ]]; then
  if command -v docker >/dev/null 2>&1 && docker info >/dev/null 2>&1; then
    MODE="docker"
  else
    MODE="subprocess"
  fi
fi

echo "[DAY 36 CHAOS] Running in '${MODE}' mode..."

# Option A (Live Docker Compose Container Kill + Restart Recovery):
if [[ "${MODE}" == "docker" ]]; then
  echo "[LAB L2] Killing container '${TARGET_CONTAINER}' mid-transaction..."
  docker kill "${TARGET_CONTAINER}" >/dev/null
  sleep 2
  echo "[RECOVERY] Restarting '${TARGET_CONTAINER}'..."
  docker start "${TARGET_CONTAINER}" >/dev/null
  sleep 2
  go test -v -count=1 ./services/gateway/internal/chaos/...
  exit 0
fi

# Option B (Compiled Go Gateway OS Process kill -9 Mid-Flight + Container #2 Reboot):
TMP_BIN="/tmp/novaris-gateway-chaos"
go build -o "${TMP_BIN}" ./services/gateway
GW_PID=""
cleanup() {
  if [[ -n "${GW_PID}" ]]; then kill -9 "${GW_PID}" 2>/dev/null || true; fi
  rm -f "${TMP_BIN}"
}
trap cleanup EXIT

# Boot Container #1, inject immediate SIGKILL (`kill -9`), then reboot Container #2 and verify:
PORT="${PORT}" NOVARIS_RATE_LIMIT_CAPACITY=1000 NOVARIS_RATE_LIMIT_REFILL=500 "${TMP_BIN}" >/dev/null 2>&1 &
GW_PID=$!
sleep 1
kill -9 "${GW_PID}"
wait "${GW_PID}" 2>/dev/null || true

PORT="${PORT}" NOVARIS_RATE_LIMIT_CAPACITY=1000 NOVARIS_RATE_LIMIT_REFILL=500 "${TMP_BIN}" >/dev/null 2>&1 &
GW_PID=$!
sleep 1
curl -sf "http://127.0.0.1:${PORT}/healthz" >/dev/null
go test -v -count=1 -run "TestDay36_ChaosEngineeringMasterSuite" ./services/gateway
echo "[CERTIFIED] Day 36 Chaos Recovery Passed cleanly!"
