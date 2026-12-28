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

## 📌 Purpose

Every time Apache Airflow's scheduler executes `novaris_day65_pipeline_heartbeat` cleanly on schedule (`* * * * *`), task `emit_schedule_heartbeat_report` atomically updates [`day65_airflow_schedule_report.json`](./day65_airflow_schedule_report.json) with exact run IDs (`scheduled__...`), contract validation flags, and service probe statuses read directly by Go Gateway (`internal/mlops`).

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
