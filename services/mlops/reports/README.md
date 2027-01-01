<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# 📊 NOVARIS MLOps Schedule Receipts (`/services/mlops/reports`)
### Atomic Persisted JSON Receipts Written by Scheduled Apache Airflow Runs

<p align="center">
  <img src="https://img.shields.io/badge/Receipts-Atomic_Temp_Swap_JSON-00E5FF?style=flat-square&logo=json&logoColor=white" alt="Atomic JSON" />
  <img src="https://img.shields.io/badge/Consumer-Go_%2Fv1%2Fmlops%2Fairflow%2Fstatus-00ADD8?style=flat-square&logo=go&logoColor=white" alt="Go Gateway Consumer" />
</p>

---

</div>

## 📌 Persisted Receipts

| Receipt File | Producing DAG | Go / React Consumer | Link |
| :--- | :--- | :--- | :---: |
| **`day65_airflow_schedule_report.json`** | `novaris_day65_pipeline_heartbeat` (`* * * * *`) | `GET /v1/mlops/airflow/status` (`InspectAirflowStatus`) | [`day65_airflow_schedule_report.json`](./day65_airflow_schedule_report.json) |
| **`day66_retraining_report.json`** | `novaris_day66_nightly_retraining` (`0 2 * * *`) | `GET /v1/mlops/retraining/status` (`InspectRetrainingStatus`) | [`day66_retraining_report.json`](./day66_retraining_report.json) |
| **`day67_mlflow_registry_report.json`** | `novaris_day67_mlflow_registry_sync` (`15 2 * * *`) | `GET /v1/mlops/mlflow/registry` (`InspectMLflowRegistryStatus`) | [`day67_mlflow_registry_report.json`](./day67_mlflow_registry_report.json) |
| **`day68_evidently_drift_report.json`** | `novaris_day68_evidently_drift_monitor` (`30 */6 * * *`) | `GET /v1/mlops/drift/status` (`InspectDriftMonitorStatus`) | [`day68_evidently_drift_report.json`](./day68_evidently_drift_report.json) |
| **`day69_mlops_integration_report.json`** | `novaris_day69_e2e_mlops_loop` (`30 3 * * *`) | `GET /v1/mlops/integration/status` (`InspectIntegrationStatus`) | [`day69_mlops_integration_report.json`](./day69_mlops_integration_report.json) |

---

<div align="center">

<!-- Bottom Banner -->
<p align="center">
  <img src="../../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

<p align="center">
  <strong>NOVARIS MLOps Telemetry Receipts • Maintained by <a href="https://github.com/charan21042005">Tokachichu Sri Charan</a></strong>
</p>

</div>
