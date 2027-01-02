<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# 📜 NOVARIS MLOps Verification Scripts (`/scripts/mlops`)
### Automated Cross-Platform Certification Runners (`Day 65+`)

<p align="center">
  <img src="https://img.shields.io/badge/Phase_5-Day_70_VERIFIED_(Frontend_%2B_MLOps_Complete)-00C853?style=flat-square&logo=apacheairflow&logoColor=white" alt="Day 70 Verified" />
  <img src="https://img.shields.io/badge/Targets-Windows_WSL2_%7C_Linux_%7C_macOS-00E5FF?style=flat-square&logo=windowsterminal&logoColor=white" alt="Cross-Platform" />
</p>

---

</div>

## 📂 Scripts Directory

| Script | Platform | Scope Certified | Link |
| :--- | :--- | :--- | :---: |
| **`verify_day65_airflow.ps1`** | Windows PowerShell + WSL2 Ubuntu | `6/6` Airflow Pytest + DagBag check, `airflow db migrate`, live `airflow scheduler` cron run (`scheduled__... -> success`), Go `internal/mlops` + `TestDay65`, TS strict check, `37/37` Vitest & Vite bundle (`DAY_65_AIRFLOW_SCHEDULE_VERIFIED`) | [`verify_day65_airflow.ps1`](./verify_day65_airflow.ps1) |
| **`verify_day65_airflow.sh`** | Linux / macOS / WSL2 Bash | Cross-platform equivalent running Pytest, `airflow scheduler` cron execution, Go `TestDay65`, & Vite/Vitest end-to-end | [`verify_day65_airflow.sh`](./verify_day65_airflow.sh) |
| **`verify_day66_retraining.ps1`** | Windows PowerShell + WSL2 Ubuntu | Day 66 ML retraining & ORT parity pytest (`4/4`), WSL2 `DagBag` pytest (`6/6`), live `novaris_day66_nightly_retraining` cron tick (`scheduled__... -> success`), Go `TestDay65/66`, TS, Vitest & Vite build (`DAY_66_RETRAINING_DAG_VERIFIED`) | [`verify_day66_retraining.ps1`](./verify_day66_retraining.ps1) |
| **`verify_day66_retraining.sh`** | Linux / macOS / WSL2 Bash | Cross-platform Day 66 Retraining DAG end-to-end scheduler + Go + React verifier | [`verify_day66_retraining.sh`](./verify_day66_retraining.sh) |
| **`verify_day67_mlflow.ps1`** | Windows PowerShell + WSL2 Ubuntu | Day 67 MLflow Registry pytest (`2/2`), CLI `mlflow.db` sync (`v1 @production`, `v2 @staging`, `v3`), WSL2 `DagBag` (`5/5`) + `airflow dags test`, Go `TestDay65/66/67`, TS, Vitest & Vite (`DAY_67_MLFLOW_REGISTRY_VERIFIED`) | [`verify_day67_mlflow.ps1`](./verify_day67_mlflow.ps1) |
| **`verify_day67_mlflow.sh`** | Linux / macOS / WSL2 Bash | Cross-platform Day 67 MLflow Registry + Airflow + Go + React verifier | [`verify_day67_mlflow.sh`](./verify_day67_mlflow.sh) |
| **`verify_day68_drift.ps1`** | Windows PowerShell + WSL2 Ubuntu | Day 68 Evidently AI pytest (`3/3`), live HTML+JSON CLI, WSL2 `DagBag` (`5/5`) + `airflow dags test`, Go `TestDay65..68`, TS, `37/37` Vitest & Vite (`DAY_68_EVIDENTLY_DRIFT_VERIFIED`) | [`verify_day68_drift.ps1`](./verify_day68_drift.ps1) |
| **`verify_day68_drift.sh`** | Linux / macOS / WSL2 Bash | Cross-platform Day 68 Evidently AI Drift Surveillance E2E verifier | [`verify_day68_drift.sh`](./verify_day68_drift.sh) |
| **`verify_day69_mlops_loop.ps1`** | Windows PowerShell + WSL2 Ubuntu | Day 69 E2E MLOps pytest (`4/4`), live 5-stage `cli_mlops_loop` (`Drift->Retrain->MLflow->/v1/models/reload->Rollback`), WSL2 `DagBag` (`5/5`) + `airflow dags test novaris_day69_e2e_mlops_loop`, Go `TestDay65..69`, TS, `37/37` Vitest & Vite (`DAY_69_MLOPS_INTEGRATION_VERIFIED`) | [`verify_day69_mlops_loop.ps1`](./verify_day69_mlops_loop.ps1) |
| **`verify_day69_mlops_loop.sh`** | Linux / macOS / WSL2 Bash | Cross-platform Day 69 End-to-End Closed-Loop MLOps Integration verifier | [`verify_day69_mlops_loop.sh`](./verify_day69_mlops_loop.sh) |
| **`verify_day70_phase5_capstone.ps1`** | Windows PowerShell + WSL2 Ubuntu | Full Phase 5 Capstone verifier (`test_day66..70`, `cli_phase5_capstone`, WSL2 Airflow `27/27`, Go `cmd/phase5audit`, `TestPhase5`, `38/38` Vitest, & Vite `191.57 kB`) | [`verify_day70_phase5_capstone.ps1`](./verify_day70_phase5_capstone.ps1) |
| **`verify_day70_phase5_capstone.sh`** | Linux / macOS / WSL2 Bash | Cross-platform Day 70 Phase 5 Capstone master sign-off runner | [`verify_day70_phase5_capstone.sh`](./verify_day70_phase5_capstone.sh) |

---

<div align="center">

<!-- Bottom Banner -->
<p align="center">
  <img src="../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

<p align="center">
  <strong>NOVARIS MLOps CI Runners • Maintained by <a href="https://github.com/charan21042005">Tokachichu Sri Charan</a></strong>
</p>

</div>
