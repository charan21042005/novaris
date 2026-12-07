# `verifychaos` — Day 36 Chaos Engineering & Crash Recovery Verifier

<p align="center">
  <img src="https://img.shields.io/badge/Phase_1_Capstone-COMPLETED_(100%25_Verified)-00C853?style=flat-square&logo=checkbox&logoColor=white" alt="Phase 1 Capstone" />
  <img src="https://img.shields.io/badge/Phase_2_Capstone-COMPLETED_(100%25_Verified)-00E676?style=flat-square&logo=apachekafka&logoColor=white" alt="Phase 2 Capstone" />
  <img src="https://img.shields.io/badge/Phase_3_Capstone-COMPLETED_(10x_Zero_Race)-00E676?style=flat-square&logo=shield&logoColor=white" alt="Phase 3 Capstone" />
</p>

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
