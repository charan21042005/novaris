<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# 🕸️ NOVARIS Airflow DAGs (`/services/mlops/airflow/dags`)
### Fan-Out / Fan-In Heartbeat & Closed-Loop Nightly Retraining DAGs (`Days 65–66`)

<p align="center">
  <img src="https://img.shields.io/badge/Day_65-novaris__day65__pipeline__heartbeat-00E5FF?style=flat-square&logo=apacheairflow&logoColor=white" alt="Day 65 DAG" />
  <img src="https://img.shields.io/badge/Day_66-novaris__day66__nightly__retraining-7C4DFF?style=flat-square&logo=apacheairflow&logoColor=white" alt="Day 66 DAG" />
  <img src="https://img.shields.io/badge/Day_67-novaris__day67__mlflow__registry__sync-00E676?style=flat-square&logo=mlflow&logoColor=white" alt="Day 67 DAG" />
  <img src="https://img.shields.io/badge/Day_68-novaris__day68__evidently__drift__monitor-E43961?style=flat-square&logo=evidently&logoColor=white" alt="Day 68 DAG" />
  <img src="https://img.shields.io/badge/Day_69-novaris__day69__e2e__mlops__loop-00E5FF?style=flat-square&logo=mlflow&logoColor=white" alt="Day 69 DAG" />
  <img src="https://img.shields.io/badge/Graph-Kahn_Verified_%7C_Zero_Cycles-00E676?style=flat-square&logo=git&logoColor=white" alt="Zero Cycles" />
</p>

---

</div>

## 📂 DAG & Utility Modules

| File | Primary Exports | Behavior | Link |
| :--- | :--- | :--- | :---: |
| **`day65_novaris_heartbeat_dag.py`** | `novaris_day65_dag`, `DAG_ID`, `DAG_SCHEDULE`, `run_*` task entrypoints | Registers `@dag(schedule="* * * * *", catchup=False, max_active_runs=1)` orchestrating `validate_environment -> check_storage_contracts -> [probe_gateway_status, probe_fraud_ml_status] -> emit_schedule_heartbeat_report` | [`day65_novaris_heartbeat_dag.py`](./day65_novaris_heartbeat_dag.py) |
| **`day66_novaris_retraining_dag.py`** | `novaris_day66_dag`, `DAG_ID`, `DAG_SCHEDULE`, `run_*` retraining stages | Registers 6-stage nightly `@dag(schedule="0 2 * * *", catchup=False, max_active_runs=1)` pulling verified `fraud_reviews` -> quality gate -> `app.cli_retrain` -> `.onnx` SHA-256 & ORT parity -> atomic JSON seal | [`day66_novaris_retraining_dag.py`](./day66_novaris_retraining_dag.py) |
| **`day67_novaris_mlflow_registry_dag.py`** | `novaris_day67_dag`, `DAG_ID`, `DAG_SCHEDULE`, `run_*` MLflow sync stages | Registers 4-stage `@dag(schedule="15 2 * * *", catchup=False, max_active_runs=1)` syncing `@production` & `@staging` `.onnx` versions to MLflow SQLite, verifying `>= 2` comparable versions & sealing atomic receipt | [`day67_novaris_mlflow_registry_dag.py`](./day67_novaris_mlflow_registry_dag.py) |
| **`day68_novaris_evidently_drift_dag.py`** | `novaris_day68_dag`, `DAG_ID`, `DAG_SCHEDULE`, `run_*` Evidently stages | Registers 4-stage `@dag(schedule="30 */6 * * *", catchup=False, max_active_runs=1)` executing `app.cli_drift_monitor` (`baseline_holdout` vs `shifted_canary`), enforcing HTML/feature gate & sealing atomic receipt | [`day68_novaris_evidently_drift_dag.py`](./day68_novaris_evidently_drift_dag.py) |
| **`day69_novaris_mlops_integration_dag.py`** | `novaris_day69_dag`, `DAG_ID`, `DAG_SCHEDULE`, `run_*` integration stages | Registers 5-stage `@dag(schedule="30 3 * * *", catchup=False, max_active_runs=1)` driving `app.cli_mlops_loop` (Drift -> Retrain -> MLflow -> `/v1/models/reload` -> Live `/v1/score` -> Rollback Guard) & sealing atomic receipt | [`day69_novaris_mlops_integration_dag.py`](./day69_novaris_mlops_integration_dag.py) |
| **`novaris_dag_utils.py`** | `verify_dag_is_acyclic`, `build_novaris_default_args`, `check_storage_and_model_contracts`, `probe_http_endpoint_honest`, `write_schedule_heartbeat_report`, `resolve_fraud_ml_python`, `inspect_verified_reviews_count`, `verify_onnx_sha256_sidecar` | Enforces Kahn's $O(V+E)$ cycle check, honest HTTP probes, cross-platform ML venv lookup, `.onnx` digest locking & atomic receipt emission | [`novaris_dag_utils.py`](./novaris_dag_utils.py) |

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
