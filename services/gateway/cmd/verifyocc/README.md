<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# 🛡️ `verifyocc` — Day 31 OCC Conflict-Retry & MVCC Conservation Verifier

<p align="center">
  <img src="https://img.shields.io/badge/Phase_1_Capstone-COMPLETED_(100%25_Verified)-00C853?style=flat-square&logo=checkbox&logoColor=white" alt="Phase 1 Capstone" />
  <img src="https://img.shields.io/badge/Phase_2_Capstone-COMPLETED_(100%25_Verified)-00E676?style=flat-square&logo=apachekafka&logoColor=white" alt="Phase 2 Capstone" />
  <img src="https://img.shields.io/badge/Phase_3_Capstone-COMPLETED_(10x_Zero_Race)-00E676?style=flat-square&logo=shield&logoColor=white" alt="Phase 3 Capstone" />
</p>

**Phase 3, Week 5, Day 31 (`OCC Refinement`)** automated verification harness for **NOVARIS**.

</div>

## What It Audits (`5/5` Stages)
1. **`OCC-D31-01` — MVCC (`SQLSTATE 40001`) & CAS Conflict Automatic Retry:** Proves `internal/occ.ExecuteWithRetry` resolves injected version/MVCC collisions seamlessly with Full-Jitter exponential backoff.
2. **`OCC-D31-02` — Fail-Fast Terminal Domain Errors:** Proves `ErrInsufficientFunds` aborts immediately on Attempt `#1` with zero wasted retry cycles.
3. **`OCC-D31-03` — 32-Worker Hot-Account Double-Entry Contention (Lab L3):** Executes 32 competing goroutines transferring funds between the exact same two accounts (`Version 1 -> 33`), proving `32/32` resolve with exact `Sum(Debits) == Sum(Credits)`.
4. **`OCC-D31-04` — Overdraft Boundary Under Contention:** Executes 20 concurrent `$25` withdrawals against a `$100` wallet cleanly (`4` settled, `16` rejected cleanly, `$0` negative drift).
5. **`OCC-D31-05` — Live `SettlementWorker` MVCC Recovery:** Verifies live `SettlementWorker` absorbs `3` consecutive injected `SQLSTATE 40001` conflicts and settles cleanly (`TotalOCCRetries == 3`, `TotalSettled == 1`, `TotalFailed == 0`).

## Run Commands
```powershell
go run ./services/gateway/cmd/verifyocc
go run ./services/gateway/cmd/verifyocc -json
go test -v -count=1 ./services/gateway/cmd/verifyocc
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
