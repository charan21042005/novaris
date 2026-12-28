<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# 🤖 NOVARIS Cross-Platform Automation & Verification Scripts (`/scripts`)
### Windows PowerShell 5.1 & Linux/macOS/WSL2 `-race` Runners for Chaos, Debugging, Profiling, Regression & Capstone Gates

<p align="center">
  <img src="https://img.shields.io/badge/Phase_1_Capstone-COMPLETED_(100%25_Verified)-00C853?style=flat-square&logo=checkbox&logoColor=white" alt="Phase 1 Capstone" />
  <img src="https://img.shields.io/badge/Phase_2_Capstone-COMPLETED_(100%25_Verified)-00E676?style=flat-square&logo=apachekafka&logoColor=white" alt="Phase 2 Capstone" />
  <img src="https://img.shields.io/badge/Phase_3_Capstone-COMPLETED_(10x_Zero_Race)-00E676?style=flat-square&logo=shield&logoColor=white" alt="Phase 3 Capstone" />
  <img src="https://img.shields.io/badge/Platforms-Windows_PS5.1_%2B_WSL2_Linux-00ADD8?style=flat-square&logo=powershell&logoColor=white" alt="Cross Platform" />
</p>

---

</div>

## 📌 Directory Map & Cross-Platform Runner Index

Every operational workflow across **Phase 3 (`Days 29–42`)** ships both a disposable-binary **Windows PowerShell (`*.ps1`)** runner and a **64-bit `-race` Linux/macOS/WSL2 (`*.sh`)** runner, ensuring zero stale `.exe`/`.pprof` artifacts remain in Git:

| Subfolder | Curriculum Day | Scripts Included | Purpose |
| :--- | :---: | :--- | :--- |
| **[`frontend/`](./frontend/README.md)** | **Days 57–64** | `verify_day57_react.{ps1,sh}`..`verify_day64_full_wiring.{ps1,sh}` | Verifies strict TypeScript, Vitest DOM specs, Vite builds & live TanStack Query zero-mock wiring (`Phase 5`) |
| **[`mlops/`](./mlops/README.md)** | **Days 65–69** | `verify_day65_airflow.{ps1,sh}` | Certifies Apache Airflow 2.10.4 DagBag, real cron scheduler ticks, Go `internal/mlops` & `37/37` Vitest (`Phase 5`) |
| **[`fraud_ml/`](./fraud_ml/README.md)** | **Days 43–56** | `verify_day43_fastapi.{ps1,sh}`, `verify_day56_phase4_capstone.{ps1,sh}` | End-to-end FastAPI, XGBoost/ONNX, TreeSHAP, Feast, Kafka, Breaker & k6 runners (`Phase 4`) |
| **[`capstone/`](./capstone/README.md)** | **Day 42** | `run_day42_phase3_capstone.{ps1,sh}` | Complete live `10x` `k6`, full regression re-run, 3-module Go `-race`, & `cmd/phase3audit` |
| **[`regression/`](./regression/README.md)** | **Day 41** | `run_day41_full_regression.{ps1,sh}` | Live multi-scenario `k6` + all-3-module `-p 1`/`-race` + `cmd/verifyregression` |
| **[`docs/`](./docs/README.md)** | **Day 40** | `verify_day40_adr.{ps1,sh}` | Machine-validates `docs/ADR-002` + `ADR-0015` links & FSM parity (`cmd/verifyadr`) |
| **[`pprof/`](./pprof/README.md)** | **Day 39** | `profile_gateway_settlement.{ps1,sh}` | Captures CPU & heap `pprof` flame-graph profiles into `$env:TEMP` (`cmd/verifypprof`) |
| **[`tests/`](./tests/README.md)** | **Day 38** | `run_day38_race_suite.{ps1,sh}` | Executes all `100` (`D38-001..100`) parallel `-race` unit tests (`cmd/verifytests`) |
| **[`debug/`](./debug/README.md)** | **Day 37** | `delve_debug_race.{ps1,sh}` | Interactive Delve source debugger & race-reproduction harnesses (`cmd/verifyfixes`) |
| **[`chaos/`](./chaos/README.md)** | **Day 36** | `chaos_kill_container.{ps1,sh}` | Mid-transaction container crash injection & zero-loss verification (`cmd/verifychaos`) |

```powershell
# Run the complete Phase 3 Capstone suite in 1 command
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\capstone\run_day42_phase3_capstone.ps1
```

---

<div align="center">

<p align="center">
  <img src="../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

</div>
