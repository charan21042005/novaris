<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# 🔄 NOVARIS Full Integrated Regression Scripts (`/scripts/regression`)
### Day 41 Automation: Live Dual-Scenario `k6` + All-3-Module Go Suite + `cmd/verifyregression`

<p align="center">
  <img src="https://img.shields.io/badge/Phase_1_Capstone-COMPLETED_(100%25_Verified)-00C853?style=flat-square&logo=checkbox&logoColor=white" alt="Phase 1 Capstone" />
  <img src="https://img.shields.io/badge/Phase_2_Capstone-COMPLETED_(100%25_Verified)-00E676?style=flat-square&logo=apachekafka&logoColor=white" alt="Phase 2 Capstone" />
  <img src="https://img.shields.io/badge/Phase_3_Capstone-COMPLETED_(10x_Zero_Race)-00E676?style=flat-square&logo=shield&logoColor=white" alt="Phase 3 Capstone" />
  <img src="https://img.shields.io/badge/Milestone-Day_41_Zero_Regressions-00E5FF?style=flat-square&logo=k6&logoColor=white" alt="Day 41" />
</p>

---

</div>

## 📌 Scripts Included

1. **[`run_day41_full_regression.ps1`](./run_day41_full_regression.ps1):** Builds isolated Gateway inside `$env:TEMP`, boots `:18082`, executes `loadtests/k6_integrated_regression.js`, cleans up cleanly, runs `go test -p 1` across `services/gateway/...`, `services/settlement/...`, `services/enrichment/...`, and executes `cmd/verifyregression` (`6/6`).
2. **[`run_day41_full_regression.sh`](./run_day41_full_regression.sh):** Runs full 3-module 64-bit dynamic `-race` regression verification across Linux/WSL2.

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\regression\run_day41_full_regression.ps1
```

---

<div align="center">

<p align="center">
  <img src="../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

</div>
