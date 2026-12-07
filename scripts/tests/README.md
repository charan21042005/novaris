<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# 🧪 NOVARIS `100`-Test Concurrent `-race` Suite Runners (`/scripts/tests`)
### Day 38 Automation: Running `D38-001`..`D38-100` Parallel Unit Tests Under 64-Bit ThreadSanitizer

<p align="center">
  <img src="https://img.shields.io/badge/Phase_1_Capstone-COMPLETED_(100%25_Verified)-00C853?style=flat-square&logo=checkbox&logoColor=white" alt="Phase 1 Capstone" />
  <img src="https://img.shields.io/badge/Phase_2_Capstone-COMPLETED_(100%25_Verified)-00E676?style=flat-square&logo=apachekafka&logoColor=white" alt="Phase 2 Capstone" />
  <img src="https://img.shields.io/badge/Phase_3_Capstone-COMPLETED_(10x_Zero_Race)-00E676?style=flat-square&logo=shield&logoColor=white" alt="Phase 3 Capstone" />
  <img src="https://img.shields.io/badge/Milestone-Day_38_100_Tests_Race-00C853?style=flat-square&logo=checkbox&logoColor=white" alt="Day 38" />
</p>

---

</div>

## 📌 Scripts Included

1. **[`run_day38_race_suite.ps1`](./run_day38_race_suite.ps1)** & **[`run_day38_race_suite.sh`](./run_day38_race_suite.sh):** Execute all `100` Day 38 concurrent unit tests (`D38-001` through `D38-100`) across all 3 `go.work` workspace modules alongside `cmd/verifytests` proving `t.Parallel()` + `0` data races cleanly.

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\tests\run_day38_race_suite.ps1
```

---

<div align="center">

<p align="center">
  <img src="../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

</div>
