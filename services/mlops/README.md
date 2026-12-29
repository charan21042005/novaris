<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# 🔄 NOVARIS MLOps & Orchestration (`/services/mlops`)
### Apache Airflow DAGs, Closed-Loop Fraud Retraining, MLflow Registry & Evidently AI Drift Surveillance (`Days 65–69`)

<p align="center">
  <img src="https://img.shields.io/badge/Phase_5-Day_66_Retraining_DAG_VERIFIED-00E5FF?style=flat-square&logo=apacheairflow&logoColor=white" alt="Day 66 Airflow" />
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
| **`airflow/`** | Apache Airflow `2.10.4` DAG definitions (`Day 65` + `Day 66` Retraining) & `pytest`/`DagBag` suites | `novaris_dag_utils.py`, `day65_novaris_heartbeat_dag.py`, `day66_novaris_retraining_dag.py`, `tests/` | [`airflow/README.md`](./airflow/README.md) |
| **`data/`** | Zero-leakage verified analyst `fraud_reviews` feedback store (`CONFIRMED_FRAUD` & `FALSE_POSITIVE`) | `verified_fraud_reviews.jsonl` (`48` labeled rows) | [`data/README.md`](./data/README.md) |
| **`reports/`** | Persisted atomic JSON schedule & retraining receipts consumed by Go Gateway & React MLOps UI | `day65_airflow_schedule_report.json`, `day66_retraining_report.json` | [`reports/README.md`](./reports/README.md) |
| **`requirements.txt`** | Pinned Airflow `2.10.4`, `httpx`, & `pytest` versions + official constraints install guide | Constraint-pinned Python deps | [`requirements.txt`](./requirements.txt) |
| **`docker-compose.airflow.yml`** | Containerized Airflow `standalone` service bound cleanly on `:8088` | Shared volumes -> DAGs, `reports/`, `fraud-ml/` | [`docker-compose.airflow.yml`](./docker-compose.airflow.yml) |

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
