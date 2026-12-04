# `verifychaos` — Day 36 Chaos Engineering & Crash Recovery Verifier

> **Phase 3 — Concurrency Safety, Day 36:** `Chaos Engineering Intro` (`principlesofchaos.org`)  
> **Outcome:** *`System recovers without data loss.`* (`DAY_36_CHAOS_CERTIFIED`)

Executes 5 automated mid-transaction failure-injection experiments (`OutboxRelay SIGKILL mid-batch`, `SettlementWorker pod crash + Kafka redelivery`, `5-node Redis Redlock container kill cascade`, `Kafka + Redis feature blackout drain`, and `scripts/chaos/` integrity audit).

## Usage

```powershell
# Run interactive 5-stage Day 36 chaos engineering certificate
go run ./services/gateway/cmd/verifychaos

# Emit machine-readable JSON chaos certificate
go run ./services/gateway/cmd/verifychaos -json

# Execute CI regression check
go test -v -count=1 ./services/gateway/cmd/verifychaos/...
```
