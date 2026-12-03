# `verifybaseline` — Day 33 Load Testing & Baseline Capture Verifier

> **Phase 3 — Concurrency Safety, Day 33:** `Load Testing Setup`  
> **Outcome:** *`Baseline latency/throughput captured.`*

## Usage

```powershell
# Run 5-stage human-readable audit
go run ./services/gateway/cmd/verifybaseline

# Save Go full-flow baseline JSON + Markdown artifacts cleanly to loadtests/baselines/
go run ./services/gateway/cmd/verifybaseline -save-dir ./loadtests/baselines

# Emit structured JSON report
go run ./services/gateway/cmd/verifybaseline -json

# Run CI regression test suite
go test -v -count=1 ./services/gateway/cmd/verifybaseline/...
```
