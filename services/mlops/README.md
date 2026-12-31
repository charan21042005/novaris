<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# 🔄 NOVARIS MLOps & Orchestration (`/services/mlops`)
### Apache Airflow DAGs, Closed-Loop Fraud Retraining, MLflow Registry & Evidently AI Drift Surveillance (`Days 65–69`)

<p align="center">
  <img src="https://img.shields.io/badge/Phase_5-Day_68_Evidently_Drift_VERIFIED-00E5FF?style=flat-square&logo=evidently&logoColor=white" alt="Day 68 Evidently Drift" />
  <img src="https://img.shields.io/badge/Airflow-2.10.4_(TaskFlow_API)-017CEE?style=flat-square&logo=apacheairflow&logoColor=white" alt="Airflow 2.10.4" />
  <img src="https://img.shields.io/badge/Schedule-0_2_*_*_*_(Nightly_Retrain)-00E676?style=flat-square&logo=clockify&logoColor=white" alt="Cron Schedule" />
  <img src="https://img.shields.io/badge/Policy-Zero_Mock_Telemetry-E43961?style=flat-square&logo=securityscorecard&logoColor=white" alt="Zero Mock" />
</p>

---

</div>

## 📌 Package Overview

[`services/mlops`](../README.md) houses NOVARIS's **Phase 5 Week 10 Self-Improving MLOps Orchestration Engine** (`Days 65–69`), bridging verified `fraud_reviews` SQL labels from [`frontend`](../../frontend/README.md) + [`services/gateway`](../gateway/README.md) back into automated candidate XGBoost/ONNX training and drift governance inside [`services/fraud-ml`](../fraud-ml/README.md).

```mermaid
flowchart LR
    Air["airflow/\n(TaskFlow DAGs + Pytest)"] -->|Persists real ticks| Rep["reports/\n(day65_airflow_schedule_report.json)"]
    Rep -->|GET /v1/mlops/airflow/status| GW["services/gateway\n(internal/mlops)"]
    GW --> UI["frontend/\n(MlopsConsolePane.tsx)"]
```

---

## 📂 Subfolders & Configuration Files

| Item | Responsibility | Key Contents | Link |
| :--- | :--- | :--- | :---: |
| **`airflow/`** | Apache Airflow `2.10.4` DAG definitions (`Day 65`, `Day 66` Retraining, `Day 67` MLflow Sync, `Day 68` Evidently Drift) & `pytest`/`DagBag` suites | `novaris_dag_utils.py`, `day65_*`..`day68_*`, `tests/` | [`airflow/README.md`](./airflow/README.md) |
| **`data/`** | Zero-leakage verified analyst `fraud_reviews` feedback store (`CONFIRMED_FRAUD` & `FALSE_POSITIVE`) | `verified_fraud_reviews.jsonl` (`48` labeled rows) | [`data/README.md`](./data/README.md) |
| **`mlflow/`** | ACID SQLite MLflow `2.22.5` Model Registry (`@production`, `@staging`, `@challenger`) & artifact storage | `mlflow.db` (runtime), `artifacts/` | [`mlflow/README.md`](./mlflow/README.md) |
| **`reports/`** | Persisted atomic JSON schedule, retraining, MLflow registry & Evidently drift receipts consumed by Go Gateway & React MLOps UI | `day65_*.json`, `day66_*.json`, `day67_*.json`, `day68_evidently_drift_report.json` | [`reports/README.md`](./reports/README.md) |
| **`requirements.txt`** | Pinned Airflow `2.10.4`, `httpx`, & `pytest` versions + official constraints install guide | Constraint-pinned Python deps | [`requirements.txt`](./requirements.txt) |
| **`docker-compose.airflow.yml`** | Containerized Airflow `standalone` service bound cleanly on `:8088` | Shared volumes -> DAGs, `reports/`, `fraud-ml/` | [`docker-compose.airflow.yml`](./docker-compose.airflow.yml) |
| **`docker-compose.mlflow.yml`** | Containerized MLflow `2.22.5` Tracking & Registry UI bound cleanly on `:5000` | SQLite `mlflow.db` + artifact root | [`docker-compose.mlflow.yml`](./docker-compose.mlflow.yml) |
| **`pyrightconfig.json`** | Workspace Pylance/Pyright resolver mapping sibling `airflow/dags/` imports cleanly in IDE | `extraPaths: ["./airflow/dags"]` | [`pyrightconfig.json`](./pyrightconfig.json) |

---

<div align="center">

<!-- Bottom Banner -->
<p align="center">
  <img src="../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

<p align="center">
  <strong>NOVARIS Closed-Loop MLOps Engine • Maintained by <a href="https://github.com/charan21042005">Tokachichu Sri Charan</a></strong>
</p>

</div>
