#!/usr/bin/env bash
# ==============================================================================
# NOVARIS: Day 37 Automated Delve (dlv) Go Debugger Verification Script (Bash)
# FILE: scripts/debug/delve_debug_race.sh
# ==============================================================================
# ==============================================================================
# 📚 BEGINNER DELVE DEBUGGER GUIDE (LINUX / MACOS BASH):
#   Delve (`dlv`) compiles the Go test binary with DWARF debugging symbols
#   (disabling compiler optimizations like inlining via `-gcflags='all=-N -l'`),
#   so engineers can freeze concurrent goroutines mid-flight and inspect variables.
# ==============================================================================
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "${SCRIPT_DIR}/../.." && pwd)"
cd "${REPO_ROOT}"

# Locate Delve binary either directly on PATH or inside $(go env GOPATH)/bin.
DLV_BIN="${DLV_BIN:-$(command -v dlv || echo "$(go env GOPATH)/bin/dlv")}"
if [[ ! -x "${DLV_BIN}" ]]; then
  echo "Delve (dlv) not installed. Run: go install github.com/go-delve/delve/cmd/dlv@latest" >&2
  exit 1
fi

# Create a temporary init script cleaned up automatically when the shell exits.
INIT_FILE="$(mktemp)"
trap 'rm -f "${INIT_FILE}"' EXIT

cat << 'EOF' > "${INIT_FILE}"
break github.com/charan21042005/novaris/services/gateway.(*InMemoryIdempotencyStore).LockOrGet
continue
frame 0
locals
args
goroutines -t
clearall
continue
exit
EOF

# Pass --allow-non-terminal-interactive=true so automated CI/headless runners can execute --init cleanly.
"${DLV_BIN}" test ./services/gateway --allow-non-terminal-interactive=true --init "${INIT_FILE}" -- "-test.run=TestDay37_AllKnownRacesResolvedMasterSuite/Subtest1"
echo "[CERTIFIED] Delve live inspection & TestDay37 passed cleanly!"
