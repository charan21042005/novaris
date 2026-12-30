<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# 🧪 NOVARIS MLflow Model Registry Store (`/services/mlops/mlflow`)
### ACID SQLite Tracking Backend (`mlflow.db`), Registered Model Versions (`v1–v3`) & Deployment Aliases (`@production`, `@staging`, `@challenger`)

<p align="center">
  <img src="https://img.shields.io/badge/Phase_5-Day_67_MLflow_Model_Registry-00E5FF?style=flat-square&logo=mlflow&logoColor=white" alt="MLflow Registry" />
  <img src="https://img.shields.io/badge/MLflow_Version-2.22.5-0194E2?style=flat-square&logo=mlflow&logoColor=white" alt="MLflow 2.22.5" />
  <img src="https://img.shields.io/badge/Backend-SQLite_ACID_%2B_Artifacts-00E676?style=flat-square&logo=sqlite&logoColor=white" alt="SQLite Backend" />
  <img src="https://img.shields.io/badge/Registered_Model-novaris--fraud--xgb--onnx-7C4DFF?style=flat-square&logo=onnx&logoColor=white" alt="Registered Model" />
  <img src="https://img.shields.io/badge/Outcome-Model_versions_tracked_and_comparable.-00C853?style=flat-square&logo=checkmarx&logoColor=white" alt="Outcome Certified" />
</p>

---

</div>

## 📌 Directory Overview

[`services/mlops/mlflow`](../README.md) hosts NOVARIS's **MLflow `2.22.5` Experiment Tracking & Model Registry** persistence layer created on **Day 67** by [`services/fraud-ml/app/mlflow_registry.py`](../../fraud-ml/app/mlflow_registry.py) and synchronized nightly via [`day67_novaris_mlflow_registry_dag.py`](../airflow/dags/day67_novaris_mlflow_registry_dag.py).

```mermaid
flowchart LR
    Runs["Training Runs\n(novaris-fraud-detection)"] -->|"mlflow.onnx.log_model"| Art["artifacts/\n(ONNX + Metadata)"]
    Runs -->|"Alembic SQLite ACID"| DB[("mlflow.db\nExperiments + Versions")]
    DB -->|"Alias @production"| V1["v1: Day 46 Champion\nPR-AUC 0.8452"]
    DB -->|"Alias @staging"| V2["v2: Day 66 Candidate\nPR-AUC 0.8411 | ECE 0.00016"]
    DB -->|"Alias @challenger"| V3["v3: Day 67 Shadow\nPrecision 0.9412"]
```

---

## 📂 Tracked & Ignored Contents

| Entry | Git Status | Responsibility & Schema Details |
| :--- | :---: | :--- |
| **`README.md`** | Tracked | Styled architecture index, Mermaid lineage topology & UI launch commands |
| **`mlflow.db`** | Gitignored *(Rebuilt via CLI/DAG)* | ACID SQLite database holding `experiments`, `runs`, `params`, `metrics`, `tags`, `model_versions`, and `registered_model_aliases` |
| **`artifacts/`** | Gitignored *(Rebuilt via CLI/DAG)* | Run-scoped `onnx_model/model.onnx` binaries (`(batch, 37) float32` signature) & `metadata/*.meta.json` SHA-256 sidecars |

> [!NOTE]
> Keeping `mlflow.db` and `artifacts/` out of Git avoids SQLite binary bloat while [`cli_mlflow_registry`](../../fraud-ml/app/cli_mlflow_registry.py) and [`day67_mlflow_registry_report.json`](../reports/day67_mlflow_registry_report.json) recreate the complete SQLite Registry deterministically in seconds!

---

## ⚡ Rebuild & Launch Live MLflow UI (`:5000`)

```powershell
# 1. Seed / Sync ACID SQLite Model Registry cleanly from Day 46 + Day 66 ONNX models
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"
.\.venv\Scripts\python.exe -m app.cli_mlflow_registry --run-id "manual__readme_sync"

# 2. Launch MLflow Tracking & Model Registry Web UI on http://127.0.0.1:5000
.\.venv\Scripts\mlflow.exe ui `
  --backend-store-uri "sqlite:///../mlops/mlflow/mlflow.db" `
  --default-artifact-root "file:///../mlops/mlflow/artifacts" `
  --port 5000
```

---

<div align="center">

<!-- Bottom Banner -->
<p align="center">
  <img src="../../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

<p align="center">
  <strong>NOVARIS MLflow Model Registry Store • Phase 5 (Day 67) • Maintained by <a href="https://github.com/charan21042005">Tokachichu Sri Charan</a></strong>
</p>

</div>
