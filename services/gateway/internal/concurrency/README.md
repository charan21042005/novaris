<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# 🧠 NOVARIS Distributed Systems & Concurrency Theory (`/internal/concurrency`)
### CAP Theorem Registry, PACELC Trade-Off Simulators & TOCTOU vs. OCC Conservation Proofs (Phase 3, Day 29)

<p align="center">
  <img src="https://img.shields.io/badge/Phase_1_Capstone-COMPLETED_(100%25_Verified)-00C853?style=flat-square&logo=checkbox&logoColor=white" alt="Phase 1 Capstone" />
  <img src="https://img.shields.io/badge/Phase_2_Capstone-COMPLETED_(100%25_Verified)-00E676?style=flat-square&logo=apachekafka&logoColor=white" alt="Phase 2 Capstone" />
  <img src="https://img.shields.io/badge/Phase_3_Capstone-COMPLETED_(10x_Zero_Race)-00E676?style=flat-square&logo=shield&logoColor=white" alt="Phase 3 Capstone" />
  <img src="https://img.shields.io/badge/Milestone-Phase_3_Day_29_CAP_Theory-00E5FF?style=flat-square&logo=target&logoColor=white" alt="Day 29" />
  <img src="https://img.shields.io/badge/Language-Go_1.22+-00ADD8?style=flat-square&logo=go&logoColor=white" alt="Go" />
  <img src="https://img.shields.io/badge/TradeOffs-CP_Ledger_%7C_AP_Features-7C4DFF?style=flat-square&logo=scales&logoColor=white" alt="TradeOffs" />
</p>

---

</div>

## 📌 Package Overview

`internal/concurrency` codifies the **Phase 3 (Day 29: Distributed Systems Theory)** mental model directly in executable Go primitives:
1. **`SubsystemTradeoffRegistry()`:** Maps concrete NOVARIS subsystems (`pg-core-ledger`, `redis-redlock-quorum`, `kafka-kraft-event-spine`, `redis-online-feature-store`, `gateway-token-bucket-limiter`) to explicit **CAP** (`CP` vs `AP`) and **PACELC** (`PC/EC` vs `PA/EL`) contracts with repository file paths.
2. **`SimulateNetworkPartition(...)`:** Demonstrates why minority-partitioned `CP` subsystems cleanly refuse mutations (`ErrPartitionRefusedForConsistency`) while `AP` caches degrade safely (`FallbackServed = true`).
3. **`SimulateRaceVsSerialized(...)`:** Launches goroutines behind a synchronized start gate (`chan struct{}`) comparing unsynchronized TOCTOU check-then-act anomalies against serialized Mutex (`Redlock`) and `OCC_VERSION_CAS` conservation guarantees.

```bash
cd services/gateway
go test -v ./internal/concurrency/...
```

---

<div align="center">

<p align="center">
  <img src="../../../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

</div>
