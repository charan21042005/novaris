<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# 🛡️ `verifyredlock_d30` — Day 30 Redlock Expiry & Instance Restart Audit CLI

<p align="center">
  <img src="https://img.shields.io/badge/Phase_1_Capstone-COMPLETED_(100%25_Verified)-00C853?style=flat-square&logo=checkbox&logoColor=white" alt="Phase 1 Capstone" />
  <img src="https://img.shields.io/badge/Phase_2_Capstone-COMPLETED_(100%25_Verified)-00E676?style=flat-square&logo=apachekafka&logoColor=white" alt="Phase 2 Capstone" />
  <img src="https://img.shields.io/badge/Phase_3_Capstone-COMPLETED_(10x_Zero_Race)-00E676?style=flat-square&logo=shield&logoColor=white" alt="Phase 3 Capstone" />
</p>

**Phase 3, Week 5, Day 30 (`Redlock Refinement`)** automated verification harness for **NOVARIS**.

</div>

## What It Audits (`5/5` Stages)
1. **`RDL-D30-01` — Expired Lock Protection & Zombie Release Immunity:** Simulates a frozen worker waking past TTL and calling `Release()`, proving Lua `CompareAndDelete` preserves the new owner's active lease across all `5/5` nodes.
2. **`RDL-D30-02` — Crashed Holder Auto-Recovery Across 5-Node Quorum:** Simulates `SIGKILL` before `Release()`, verifying mutual exclusion pre-TTL (`ErrLockAcquisitionFailed`) and automatic recovery post-TTL with strictly higher fencing (`F2 > F1`).
3. **`RDL-D30-03` — Quorum Fencing Monotonicity Across Worker Restarts:** Instantiates `4` fresh `Redlock` managers (zero shared process memory) proving quorum-persisted fencing tokens advance monotonically (`1, 2, 3, 4...`) even under clock skew.
4. **`RDL-D30-04` — Watchdog Quorum-Loss Context Revocation:** Drops `3/5` Redis masters mid-settlement under `WithLockAutoRenew` and verifies immediate `ErrLockLeaseLost` context cancellation before DB writes occur.
5. **`RDL-D30-05` — Live Settlement Worker Restart Survival (Lab L3 Proof):** Verifies an in-flight lease survives sibling `SettlementWorker` restarts, completes settlement exactly once post-handoff, and rejects zombie writes via `settlement.ErrStaleFencingToken`.

## Run Commands
```powershell
# Human-readable ANSI certification report:
go run ./services/gateway/cmd/verifyredlock_d30

# Machine-readable JSON report (for CI pipelines):
go run ./services/gateway/cmd/verifyredlock_d30 -json

# CLI unit regression test:
go test -v -count=1 ./services/gateway/cmd/verifyredlock_d30
```
---

<div align="center">

<!-- Bottom Banner -->
<p align="center">
  <img src="../../../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

<p align="center">
  <strong>NOVARIS Architecture & Diagnostic Suite • Maintained by <a href="https://github.com/charan21042005">Tokachichu Sri Charan</a></strong>
</p>

</div>
