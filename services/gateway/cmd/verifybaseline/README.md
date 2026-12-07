<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# `verifybaseline` — Day 33 Load Testing & Baseline Capture Verifier

<p align="center">
  <img src="https://img.shields.io/badge/Phase_1_Capstone-COMPLETED_(100%25_Verified)-00C853?style=flat-square&logo=checkbox&logoColor=white" alt="Phase 1 Capstone" />
  <img src="https://img.shields.io/badge/Phase_2_Capstone-COMPLETED_(100%25_Verified)-00E676?style=flat-square&logo=apachekafka&logoColor=white" alt="Phase 2 Capstone" />
  <img src="https://img.shields.io/badge/Phase_3_Capstone-COMPLETED_(10x_Zero_Race)-00E676?style=flat-square&logo=shield&logoColor=white" alt="Phase 3 Capstone" />
</p>

> **Phase 3 — Concurrency Safety, Day 33:** `Load Testing Setup`  
> **Outcome:** *`Baseline latency/throughput captured.`*

</div>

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
