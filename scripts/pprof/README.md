<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# 🔥 NOVARIS `pprof` CPU & Heap Profiling Scripts (`/scripts/pprof`)
### Day 39 Automation: Sampling Gateway & Settlement Flame Graphs Cleanly Inside `$env:TEMP`

<p align="center">
  <img src="https://img.shields.io/badge/Phase_1_Capstone-COMPLETED_(100%25_Verified)-00C853?style=flat-square&logo=checkbox&logoColor=white" alt="Phase 1 Capstone" />
  <img src="https://img.shields.io/badge/Phase_2_Capstone-COMPLETED_(100%25_Verified)-00E676?style=flat-square&logo=apachekafka&logoColor=white" alt="Phase 2 Capstone" />
  <img src="https://img.shields.io/badge/Phase_3_Capstone-COMPLETED_(10x_Zero_Race)-00E676?style=flat-square&logo=shield&logoColor=white" alt="Phase 3 Capstone" />
  <img src="https://img.shields.io/badge/Milestone-Day_39_pprof_Bottlenecks-FF6D00?style=flat-square&logo=go&logoColor=white" alt="Day 39" />
</p>

---

</div>

## 📌 Scripts Included

1. **[`profile_gateway_settlement.ps1`](./profile_gateway_settlement.ps1)** & **[`profile_gateway_settlement.sh`](./profile_gateway_settlement.sh):** Execute `BenchmarkDay39_GatewayFullPipelineProfile` & `BenchmarkDay39_SettlementWorkerProfile`, store transient `.prof` samples inside `$env:TEMP` (zero repo clutter), print `go tool pprof -top -cum` reports, and verify `/debug/pprof/` isolation via `cmd/verifypprof`.

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\pprof\profile_gateway_settlement.ps1
```

---

<div align="center">

<p align="center">
  <img src="../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

</div>
