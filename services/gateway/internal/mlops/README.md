<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# 🔄 NOVARIS Gateway MLOps Adapter (`/services/gateway/internal/mlops`)
### Read-Only HTTP Inspection Endpoint Bridging Apache Airflow Receipts into Go & React (`Day 65+`)

<p align="center">
  <img src="https://img.shields.io/badge/Phase_5-Day_68_VERIFIED_(Evidently_Drift)-00E5FF?style=flat-square&logo=evidently&logoColor=white" alt="Day 68" />
  <img src="https://img.shields.io/badge/Go_Package-internal%2Fmlops-00ADD8?style=flat-square&logo=go&logoColor=white" alt="Go mlops" />
  <img src="https://img.shields.io/badge/Zero_Mocks-UNRUN_Unless_Scheduled_On_Disk-E43961?style=flat-square&logo=securityscorecard&logoColor=white" alt="Zero Mocks" />
</p>

---

</div>

## 📌 Package Overview

[`services/gateway/internal/mlops`](../README.md) safely inspects local [`services/mlops`](../../../mlops/README.md) Apache Airflow DAG files and atomic run manifests (`day65_airflow_schedule_report.json`), exposing `GET /v1/mlops/airflow/status` cleanly to React's TanStack Query [`MlopsConsolePane.tsx`](../../../../frontend/src/components/MlopsConsolePane.tsx).

| File | Exported Symbols | Behavior | Link |
| :--- | :--- | :--- | :---: |
| **`status.go`** | `InspectAirflowStatus`, `InspectRetrainingStatus`, `InspectMLflowRegistryStatus`, `InspectDriftMonitorStatus`, `ResolveRepoRootFromWD`, `New*Handler` | Reads real Day 65–68 DAGs + persisted SQLite/Evidently JSON receipts; returns explicit `Status: "UNRUN"` cleanly if zero runs occurred yet | [`status.go`](./status.go) |
| **`status_test.go`** | `TestInspectAirflowStatus_*`, `TestInspectRetrainingStatus_*`, `TestInspectMLflowRegistryStatus_*`, `TestInspectDriftMonitorStatus_*` | Certifies zero-mock empty-dir `UNRUN` states, real `HEALTHY_SCHEDULED`, `RETRAINED_CANDIDATE_READY`, `MLFLOW_REGISTRY_VERIFIED` & `DRIFT_MONITOR_VERIFIED` decoding | [`status_test.go`](./status_test.go) |

---

<div align="center">

<!-- Bottom Banner -->
<p align="center">
  <img src="../../../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

<p align="center">
  <strong>NOVARIS Gateway MLOps Inspector • Maintained by <a href="https://github.com/charan21042005">Tokachichu Sri Charan</a></strong>
</p>

</div>
