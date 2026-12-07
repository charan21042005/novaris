<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# 🏆 NOVARIS Phase 3 Capstone Master Runners (`/scripts/capstone`)
### Day 42 Automation: Live `10x` `k6` Load + Full Regression Re-Run + All-3-Module 64-Bit `-race` + `phase3audit`

<p align="center">
  <img src="https://img.shields.io/badge/Phase_1_Capstone-COMPLETED_(100%25_Verified)-00C853?style=flat-square&logo=checkbox&logoColor=white" alt="Phase 1 Capstone" />
  <img src="https://img.shields.io/badge/Phase_2_Capstone-COMPLETED_(100%25_Verified)-00E676?style=flat-square&logo=apachekafka&logoColor=white" alt="Phase 2 Capstone" />
  <img src="https://img.shields.io/badge/Phase_3_Capstone-COMPLETED_(10x_Zero_Race)-00E676?style=flat-square&logo=shield&logoColor=white" alt="Phase 3 Capstone" />
  <img src="https://img.shields.io/badge/Milestone-Day_42_Sign--Off-00E5FF?style=flat-square&logo=target&logoColor=white" alt="Day 42" />
</p>

---

</div>

## 📌 Scripts Included

1. **[`run_day42_phase3_capstone.ps1`](./run_day42_phase3_capstone.ps1):** Compiles a temporary Gateway binary inside `$env:TEMP` on loopback `:18083`, executes live **`loadtests/k6_phase3_capstone_10x.js` (`450/s` open-loop + `16` colliding hot-wallet/security VUs)**, re-runs **`loadtests/k6_integrated_regression.js`**, tears down cleanly in `finally`, executes all `42+` Go test packages across all 3 `go.work` modules (`-p 1`), and certifies **`cmd/verifyregression`** + **`cmd/phase3audit`**.
2. **[`run_day42_phase3_capstone.sh`](./run_day42_phase3_capstone.sh):** Runs full 64-bit dynamic **`-race` ThreadSanitizer** across `TestPhase3_CapstoneMasterCertification`, `TestDay41_`, `TestDay38_`, `TestDay39_`, `phase3audit`, `verifyregression`, `verifytests`, all `15` `internal/*` packages, `services/settlement`, and `services/enrichment`.

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\capstone\run_day42_phase3_capstone.ps1
wsl bash ./scripts/capstone/run_day42_phase3_capstone.sh
```

---

<div align="center">

<p align="center">
  <img src="../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

</div>
