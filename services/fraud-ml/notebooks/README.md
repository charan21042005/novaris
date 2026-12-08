<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# 📓 NOVARIS Fraud AI Notebooks (`/services/fraud-ml/notebooks`)
### Interactive Human-Readable Jupyter Notebooks Accompanying Production Pipeline Modules (Day 44+)

<p align="center">
  <img src="https://img.shields.io/badge/Phase_1_Capstone-COMPLETED_(100%25_Verified)-00C853?style=flat-square&logo=checkbox&logoColor=white" alt="Phase 1 Capstone" />
  <img src="https://img.shields.io/badge/Phase_2_Capstone-COMPLETED_(100%25_Verified)-00E676?style=flat-square&logo=apachekafka&logoColor=white" alt="Phase 2 Capstone" />
  <img src="https://img.shields.io/badge/Phase_3_Capstone-COMPLETED_(10x_Zero_Race)-00E676?style=flat-square&logo=shield&logoColor=white" alt="Phase 3 Capstone" />
  <img src="https://img.shields.io/badge/Phase_4-Day_48_Notebooks_Executed-00E5FF?style=flat-square&logo=jupyter&logoColor=white" alt="Day 48 Notebook" />
  <img src="https://img.shields.io/badge/Dataset-Kaggle_creditcard.csv_(284%2C807_Txns)-FF6D00?style=flat-square&logo=kaggle&logoColor=white" alt="Kaggle Dataset" />
</p>

---

</div>

## 📌 Directory Overview

This folder holds clean, plain-Python **Jupyter Notebooks (`.ipynb`)** with simple **line-by-line beginner `#` comments** and live executed cell outputs mirroring our modular production ML pipeline (`../app/`) for step-by-step interactive walkthroughs, beginner exploration, and visual verification against [`../data/creditcard.csv`](../data/README.md).

### Notebook Index

| Notebook | Curriculum Day | What It Walks Through Step-by-Step | Link |
| :--- | :---: | :--- | :---: |
| **`day44_fraud_eda.ipynb`** | **Day 44** | Clean human-style Python textbook walkthrough (`17` cells / `8` code cells) covering `creditcard.csv` (`284,807` rows), missing/duplicate checks (`1,081` duplicates), `< 1%` class imbalance (`577.9:1`), `Amount`/`Time` skew, parametric vs. rank statistics (`Cohen's d`, `Welch's t`, `Pearson r`, `Spearman rho`, `Single-Feature ROC-AUC`, `Cliff's delta`, `KS`), and the Accuracy Paradox proof (`DummyClassifier` vs. balanced `LogisticRegression`) with executed outputs | [`day44_fraud_eda.ipynb`](./day44_fraud_eda.ipynb) |
| **`day45_feature_engineering.ipynb`** | **Day 45** | Human-readable walkthrough of Kaggle deduplication (`283,726` rows), `amount_log1p` skew compression (`16.98 -> 0.16`), cyclical `23:59 <-> 00:01` cosine continuity (`0.9999`), zero training-serving skew parity (`max_abs_diff = 0.0`), Haversine NYC $\to$ Tokyo geo-hops, and Phase 2 Redis ZSET velocity windows | [`day45_feature_engineering.ipynb`](./day45_feature_engineering.ipynb) |
| **`day46_xgboost_baseline.ipynb`** | **Day 46** | End-to-end XGBoost baseline notebook benchmarking `Dummy`, `Balanced Logistic`, `XGBoost Default` (`P=0.9339`, `R=0.7958`, `PR-AUC=0.8452`), & `XGBoost Weighted`, `ADR-0011` threshold sweeps, and Top-10 Split Gain features | [`day46_xgboost_baseline.ipynb`](./day46_xgboost_baseline.ipynb) |
| **`day47_onnx_export_parity.ipynb`** | **Day 47** | Step-by-step `.onnx` compilation, `onnx.checker` inspection, standalone `onnxruntime` C++ scoring (`max_abs_diff=3.58e-7`), and `1-row` latency speedup (`0.0537ms` vs `32.55ms`!) | [`day47_onnx_export_parity.ipynb`](./day47_onnx_export_parity.ipynb) |
| **`day48_onnx_http_serving.ipynb`** | **Day 48** | Pre-warmed FastAPI `_lifespan` SHA-256 boot gate (`/ready` `503 -> 200`), Go Gateway & real Kaggle HTTP scoring with `xgboost` unloaded (`P99=0.32ms`, `100%` `<12ms` SLA) | [`day48_onnx_http_serving.ipynb`](./day48_onnx_http_serving.ipynb) |

```powershell
# Open directly in VS Code or Jupyter / run headless via python inside services/fraud-ml
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"
code .\notebooks\day44_fraud_eda.ipynb
```

---

<div align="center">

<!-- Bottom Banner -->
<p align="center">
  <img src="../../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

<p align="center">
  <strong>NOVARIS Fraud AI Interactive Notebooks • Maintained by <a href="https://github.com/charan21042005">Tokachichu Sri Charan</a></strong>
</p>

</div>
