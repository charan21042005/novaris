<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# 🏆 NOVARIS Capstone Master Runners (`/scripts/capstone`)
### Phase 3 (`Day 42`) & Phase 4 (`Day 56` — `Fraud AI engine complete.`) Cross-Platform Automation

<p align="center">
  <img src="https://img.shields.io/badge/Phase_1_Capstone-COMPLETED_(100%25_Verified)-00C853?style=flat-square&logo=checkbox&logoColor=white" alt="Phase 1 Capstone" />
  <img src="https://img.shields.io/badge/Phase_2_Capstone-COMPLETED_(100%25_Verified)-00E676?style=flat-square&logo=apachekafka&logoColor=white" alt="Phase 2 Capstone" />
  <img src="https://img.shields.io/badge/Phase_3_Capstone-COMPLETED_(10x_Zero_Race)-00E676?style=flat-square&logo=shield&logoColor=white" alt="Phase 3 Capstone" />
  <img src="https://img.shields.io/badge/Phase_4_Capstone-COMPLETED_(Sub--12ms_P99)-00E676?style=flat-square&logo=onnx&logoColor=white" alt="Phase 4 Capstone" />
  <img src="https://img.shields.io/badge/Milestone-Day_56_Sign--Off-00E5FF?style=flat-square&logo=target&logoColor=white" alt="Day 56" />
</p>

---

</div>

## 📌 Scripts Included

1. **[`run_day42_phase3_capstone.ps1`](./run_day42_phase3_capstone.ps1):** Compiles a temporary Gateway binary inside `$env:TEMP` on loopback `:18083`, executes live **`loadtests/k6_phase3_capstone_10x.js` (`450/s` open-loop + `16` colliding hot-wallet/security VUs)**, re-runs **`loadtests/k6_integrated_regression.js`**, tears down cleanly in `finally`, executes all `42+` Go test packages across all 3 `go.work` modules (`-p 1`), and certifies **`cmd/verifyregression`** + **`cmd/phase3audit`**.
2. **[`run_day42_phase3_capstone.sh`](./run_day42_phase3_capstone.sh):** Runs full 64-bit dynamic **`-race` ThreadSanitizer** across `TestPhase3_CapstoneMasterCertification`, `TestDay41_`, `TestDay38_`, `TestDay39_`, `phase3audit`, `verifyregression`, `verifytests`, all `15` `internal/*` packages, `services/settlement`, and `services/enrichment`.
3. **[`run_day56_phase4_capstone.ps1`](./run_day56_phase4_capstone.ps1) & [`run_day56_phase4_capstone.sh`](./run_day56_phase4_capstone.sh):** Executes all `5` Day 56 Phase 4 Capstone certification stages cleanly: Go internal + `TestPhase4_CapstoneMasterCertification` (`320` checkouts, `FraudAI_P99 = 1.212 ms`) -> Live Grafana `k6 v1.8.3` re-run (`HTTP P99 = 9.5443 ms`, `99.65% <= 12ms`) -> Live Go `cmd/phase4audit` (`600` reqs @ `120.2/s`, `Go TCP P99 = 6.881 ms`) -> `71/71` Python Pytest + `cli_phase4_capstone` -> `13/13` Jupyter notebooks (`109` PNGs, `0` errors).

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\capstone\run_day42_phase3_capstone.ps1
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\capstone\run_day56_phase4_capstone.ps1
wsl bash ./scripts/capstone/run_day42_phase3_capstone.sh
wsl bash ./scripts/capstone/run_day56_phase4_capstone.sh
```

---

<div align="center">

<p align="center">
  <img src="../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

</div>
