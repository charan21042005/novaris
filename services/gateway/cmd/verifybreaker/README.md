<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# 🛡️ `verifybreaker` — Day 32 Circuit Breaker & Fraud Scoring Guard CLI

<p align="center">
  <img src="https://img.shields.io/badge/Phase_1_Capstone-COMPLETED_(100%25_Verified)-00C853?style=flat-square&logo=checkbox&logoColor=white" alt="Phase 1 Capstone" />
  <img src="https://img.shields.io/badge/Phase_2_Capstone-COMPLETED_(100%25_Verified)-00E676?style=flat-square&logo=apachekafka&logoColor=white" alt="Phase 2 Capstone" />
  <img src="https://img.shields.io/badge/Phase_3_Capstone-COMPLETED_(10x_Zero_Race)-00E676?style=flat-square&logo=shield&logoColor=white" alt="Phase 3 Capstone" />
</p>

**Phase 3, Week 5, Day 32 (`Circuit Breaker Pattern`)** automated verification harness for **NOVARIS**.

</div>

## What It Audits (`5/5` Stages)
1. **`CBR-D32-01` — Closed $\to$ Open Threshold Tripping:** Verifies consecutive downstream failures cross `FailureThreshold` and trip into `StateOpen` cleanly.
2. **`CBR-D32-02` — Open Fail-Fast Short-Circuiting:** Verifies `20/24` incoming requests fail fast (`ErrCircuitOpen`) without invoking the crashed Fraud ML dependency (`Invocations() == 4`).
3. **`CBR-D32-03` — Half-Open Probe Re-Trip & Healing:** Verifies expired cooldown promotes `OPEN -> HALF_OPEN`, failed canary probe immediately re-trips `HALF_OPEN -> OPEN`, and healthy probes heal cleanly to `CLOSED`.
4. **`CBR-D32-04` — SLA Timeout Automatic Tripping:** Verifies `22ms` downstream stalls trip `8ms` client timeouts into `StateOpen` deterministically.
5. **`CBR-D32-05` — Future Fraud-Scoring AP Fallback (Lab L2):** Verifies `ResilientFraudScorer.EvaluateWithFallback` keeps low-risk payments `CLEARED` while quarantining high-amount/high-velocity anomalies in `REVIEW`.

## Run Commands
```powershell
go run ./services/gateway/cmd/verifybreaker
go run ./services/gateway/cmd/verifybreaker -json
go test -v -count=1 ./services/gateway/cmd/verifybreaker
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
