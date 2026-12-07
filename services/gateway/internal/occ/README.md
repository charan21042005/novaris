<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# 🔄 NOVARIS MVCC Optimistic Concurrency & Retry Engine (`/internal/occ`)
### Storage-Layer `version` Compare-And-Swap & Cryptographic Full-Jitter Exponential Backoff (`Phase 3, Day 31`)

<p align="center">
  <img src="https://img.shields.io/badge/Phase_1_Capstone-COMPLETED_(100%25_Verified)-00C853?style=flat-square&logo=checkbox&logoColor=white" alt="Phase 1 Capstone" />
  <img src="https://img.shields.io/badge/Phase_2_Capstone-COMPLETED_(100%25_Verified)-00E676?style=flat-square&logo=apachekafka&logoColor=white" alt="Phase 2 Capstone" />
  <img src="https://img.shields.io/badge/Phase_3_Capstone-COMPLETED_(10x_Zero_Race)-00E676?style=flat-square&logo=shield&logoColor=white" alt="Phase 3 Capstone" />
  <img src="https://img.shields.io/badge/Milestone-Day_31_OCC_Refinement-00C853?style=flat-square&logo=postgresql&logoColor=white" alt="Day 31" />
  <img src="https://img.shields.io/badge/Language-Go_1.22+-00ADD8?style=flat-square&logo=go&logoColor=white" alt="Go" />
</p>

---

</div>

## 📌 Package Overview

While distributed **Redlock** serializes contending workers in RAM, `internal/occ` implements NOVARIS's unbypassable **storage-layer double-entry MVCC guarantee (`WHERE version = $expected`)** (`Phase 3 Pillar 1`), resolving arbitrary simultaneous conflicts cleanly via cryptographic Full-Jitter backoff.

## ⚙️ Core Exports ([`retry.go`](./retry.go) & [`retry_test.go`](./retry_test.go))

| Symbol | Capability |
| :--- | :--- |
| **`ExecuteWithRetry[T](ctx, policy, classify, op)`** | Generic typed retry harness retrying transient `ErrOptimisticLockConflict` / SQLSTATE `40001` / `40P01` while failing fast on domain errors (`ErrInsufficientFunds`, `ErrInvalidAmount`) |
| **`VersionedLedgerStore`** | Thread-safe in-memory MVCC ledger (`TransferOnceOCC`, `TransferWithAutoRetry`, `AuditDoubleEntryConservation`) |
| **`DefaultRetryPolicy()` / Full Jitter** | Samples uniform jitter inside $[0, \min(\text{MaxBackoff}, \text{BaseBackoff}\cdot 2^{k})]$ eliminating Thundering Herd lockstep collisions |

```bash
go test -v ./services/gateway/internal/occ/...
```

---

<div align="center">

<p align="center">
  <img src="../../../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

</div>
