<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# 🧬 NOVARIS Fraud AI Serialized Models (`/services/fraud-ml/models`)
### Reproducible Day 46 XGBoost Baseline Weights (`JSON`), Schema Metadata Sidecars & Day 47 `.onnx` Exports

<p align="center">
  <img src="https://img.shields.io/badge/Phase_1_Capstone-COMPLETED_(100%25_Verified)-00C853?style=flat-square&logo=checkbox&logoColor=white" alt="Phase 1 Capstone" />
  <img src="https://img.shields.io/badge/Phase_2_Capstone-COMPLETED_(100%25_Verified)-00E676?style=flat-square&logo=apachekafka&logoColor=white" alt="Phase 2 Capstone" />
  <img src="https://img.shields.io/badge/Phase_3_Capstone-COMPLETED_(10x_Zero_Race)-00E676?style=flat-square&logo=shield&logoColor=white" alt="Phase 3 Capstone" />
  <img src="https://img.shields.io/badge/Phase_4-Day_46_XGBoost_Saved-00E5FF?style=flat-square&logo=xgboost&logoColor=white" alt="Day 46 Model" />
  <img src="https://img.shields.io/badge/Contract-feast--novaris--v1.0-00C853?style=flat-square&logo=feast&logoColor=white" alt="Feast Contract" />
</p>

---

</div>

## 📌 Directory Overview

This folder stores immutable serialized fraud detection model artifacts produced cleanly by [`../app/train_baseline.py`](../app/train_baseline.py) and converted on Days 47–48 to sub-12ms `.onnx` inference graphs:

| Artifact | Milestone | Purpose | Link |
| :--- | :---: | :--- | :---: |
| **`xgb_fraud_baseline_v1.json`** | **Day 46** | Native XGBoost JSON booster (`100` trees, `max_depth=5`, `lr=0.1`, `hist`) trained on deduplicated `283,726` Kaggle rows (`37` engineered features) | [`xgb_fraud_baseline_v1.json`](./xgb_fraud_baseline_v1.json) |
| **`xgb_fraud_baseline_v1.meta.json`** | **Day 46** | Reproducible model sidecar sealing `feature_names`, `schema_sha256`, hyperparameters & holdout metrics (`Precision`, `Recall`, `PR-AUC`, `ROC-AUC`) | [`xgb_fraud_baseline_v1.meta.json`](./xgb_fraud_baseline_v1.meta.json) |

```powershell
# Re-train & regenerate Day 46 model weights + baseline metrics cleanly
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"
.\.venv\Scripts\python.exe -m app.cli_train
```

---

<div align="center">

<!-- Bottom Banner -->
<p align="center">
  <img src="../../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

<p align="center">
  <strong>NOVARIS Serialized Model Registry • Maintained by <a href="https://github.com/charan21042005">Tokachichu Sri Charan</a></strong>
</p>

</div>
