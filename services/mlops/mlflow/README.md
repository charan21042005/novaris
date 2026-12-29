<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# 🧪 NOVARIS MLflow Model Registry Store (`/services/mlops/mlflow`)
### ACID SQLite Tracking Backend (`mlflow.db`) & Immutable Artifact Ledger (Day 67+)

<p align="center">
  <img src="https://img.shields.io/badge/Phase_5-Day_67_MLflow_Model_Registry-00E5FF?style=flat-square&logo=mlflow&logoColor=white" alt="MLflow Registry" />
  <img src="https://img.shields.io/badge/Backend-SQLite_ACID_%2B_Artifacts-00E676?style=flat-square&logo=sqlite&logoColor=white" alt="SQLite Backend" />
  <img src="https://img.shields.io/badge/Model-novaris--fraud--xgb--onnx-7C4DFF?style=flat-square&logo=onnx&logoColor=white" alt="Registered Model" />
</p>

---

</div>

## 📌 Directory Overview

Holds runtime **MLflow `2.22.5` Tracking Server & Model Registry** state generated cleanly by [`services/fraud-ml/app/mlflow_registry.py`](../../fraud-ml/app/mlflow_registry.py) and [`day67_novaris_mlflow_registry_dag.py`](../airflow/dags/day67_novaris_mlflow_registry_dag.py):

- `mlflow.db` *(gitignored runtime DB)* — ACID SQLite backend storing experiment runs, hyperparameters, metrics (`pr_auc`, `roc_auc`, `brier_score`, `expected_calibration_error`), registered model versions (`v1`, `v2`, `v3`), and deployment aliases (`@production`, `@staging`, `@challenger`).
- `artifacts/` *(gitignored artifact root)* — Versioned ONNX protobuf bundles (`onnx_model/`) alongside `.meta.json` SHA-256 sidecars.

```powershell
# Rebuild & query locally + inspect in browser UI on http://127.0.0.1:5000
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"
.\.venv\Scripts\python.exe -m app.cli_mlflow_registry
.\.venv\Scripts\mlflow.exe ui --backend-store-uri "sqlite:///../mlops/mlflow/mlflow.db" --port 5000
```

---

<div align="center">

<!-- Bottom Banner -->
<p align="center">
  <img src="../../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

<p align="center">
  <strong>NOVARIS MLflow Registry Store • Maintained by <a href="https://github.com/charan21042005">Tokachichu Sri Charan</a></strong>
</p>

</div>
