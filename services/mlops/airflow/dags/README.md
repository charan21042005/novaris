<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# 🕸️ NOVARIS Airflow DAGs (`/services/mlops/airflow/dags`)
### Fan-Out / Fan-In Orchestration Pipelines & Pure Task Helpers (`Day 65+`)

<p align="center">
  <img src="https://img.shields.io/badge/DAG-novaris__day65__pipeline__heartbeat-00E5FF?style=flat-square&logo=apacheairflow&logoColor=white" alt="Day 65 DAG" />
  <img src="https://img.shields.io/badge/Graph-5_Tasks_%7C_Zero_Cycles-00E676?style=flat-square&logo=git&logoColor=white" alt="5 Tasks" />
</p>

---

</div>

## 📂 DAG & Utility Modules

| File | Primary Exports | Behavior | Link |
| :--- | :--- | :--- | :---: |
| **`day65_novaris_heartbeat_dag.py`** | `novaris_day65_dag`, `DAG_ID`, `DAG_SCHEDULE`, `run_*` task entrypoints | Registers `@dag(schedule="* * * * *", catchup=False, max_active_runs=1)` orchestrating `validate_environment -> check_storage_contracts -> [probe_gateway_status, probe_fraud_ml_status] -> emit_schedule_heartbeat_report` | [`day65_novaris_heartbeat_dag.py`](./day65_novaris_heartbeat_dag.py) |
| **`novaris_dag_utils.py`** | `verify_dag_is_acyclic`, `build_novaris_default_args`, `check_storage_and_model_contracts`, `probe_http_endpoint_honest`, `write_schedule_heartbeat_report` | Enforces Kahn's $O(V+E)$ cycle check, honest HTTP probes (offline -> `reachable=False`), and atomic schedule JSON emission | [`novaris_dag_utils.py`](./novaris_dag_utils.py) |

---

<div align="center">

<!-- Bottom Banner -->
<p align="center">
  <img src="../../../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

<p align="center">
  <strong>NOVARIS Airflow DAG Repository • Maintained by <a href="https://github.com/charan21042005">Tokachichu Sri Charan</a></strong>
</p>

</div>
