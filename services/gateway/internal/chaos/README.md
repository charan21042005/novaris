<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# ⚡ NOVARIS Chaos Engineering Injection Engine (`/internal/chaos`)
### Mid-Transaction Container Crash Injection & Zero-Loss Recovery Experiments (`Phase 3, Day 36`)

<p align="center">
  <img src="https://img.shields.io/badge/Phase_1_Capstone-COMPLETED_(100%25_Verified)-00C853?style=flat-square&logo=checkbox&logoColor=white" alt="Phase 1 Capstone" />
  <img src="https://img.shields.io/badge/Phase_2_Capstone-COMPLETED_(100%25_Verified)-00E676?style=flat-square&logo=apachekafka&logoColor=white" alt="Phase 2 Capstone" />
  <img src="https://img.shields.io/badge/Phase_3_Capstone-COMPLETED_(10x_Zero_Race)-00E676?style=flat-square&logo=shield&logoColor=white" alt="Phase 3 Capstone" />
  <img src="https://img.shields.io/badge/Milestone-Day_36_Chaos_Recovery-FF6D00?style=flat-square&logo=lightning&logoColor=white" alt="Day 36" />
  <img src="https://img.shields.io/badge/Language-Go_1.22+-00ADD8?style=flat-square&logo=go&logoColor=white" alt="Go" />
</p>

---

</div>

## 📌 Package Overview

Following Netflix `principlesofchaos.org`, `internal/chaos` defines steady-state conservation invariants, injects brutal **mid-transaction crashes**, and proves automatic recovery without losing or double-spending a single cent (`Phase 3 Pillar 4`).

## 🔥 Chaos Experiments ([`injector.go`](./injector.go) & [`injector_test.go`](./injector_test.go))

| Experiment Function | Injected Failure Scenario | Steady-State Recovery Proof |
| :--- | :--- | :--- |
| **`ExperimentOutboxRelayMidBatchKill`** | Hard `SIGKILL` immediately *after* Kafka publish #`k` and *before* SQL `MarkPublished` | Replacement Pod #2 drains all `PENDING` rows cleanly (`Pending == 0`, `0` double-spends) |
| **`ExperimentSettlementPodKillMidTransaction`** | Kills active `SettlementWorker` mid-batch during concurrent debits | Surviving worker completes remaining events (`ZeroDataLoss = true`) |
| **`ExperimentRedisQuorumNodeKillsAndRecovery`** | Crashes minority Redis masters & verifies Redlock recovery | `3/5` surviving quorum holds safety; restarted nodes rejoin cleanly |
| **`ExperimentKafkaAndFeatureContainerBlackout`** | Temporary Kafka + Redis blackout outage & recovery | Outbox preserves pending queue + FeatureEnricher falls back AP cleanly |

```bash
go test -v ./services/gateway/internal/chaos/...
```

---

<div align="center">

<p align="center">
  <img src="../../../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

</div>
