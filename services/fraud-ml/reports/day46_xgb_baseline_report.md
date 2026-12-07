<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# 🌲 NOVARIS Day 46 — XGBoost Baseline Training & Evaluation Report
### Non-Linear Gradient-Boosted Decision Trees vs. Day 44 Linear Baseline (`37` Engineered Features)

<p align="center">
  <img src="https://img.shields.io/badge/Phase_1_Capstone-COMPLETED_(100%25_Verified)-00C853?style=flat-square&logo=checkbox&logoColor=white" alt="Phase 1 Capstone" />
  <img src="https://img.shields.io/badge/Phase_2_Capstone-COMPLETED_(100%25_Verified)-00E676?style=flat-square&logo=apachekafka&logoColor=white" alt="Phase 2 Capstone" />
  <img src="https://img.shields.io/badge/Phase_3_Capstone-COMPLETED_(10x_Zero_Race)-00E676?style=flat-square&logo=shield&logoColor=white" alt="Phase 3 Capstone" />
  <img src="https://img.shields.io/badge/Phase_4-Day_46_XGBoost_Baseline-00E5FF?style=flat-square&logo=xgboost&logoColor=white" alt="Day 46 XGBoost" />
  <img src="https://img.shields.io/badge/XGB_Default_PR--AUC-0.8452-00C853?style=flat-square&logo=scikitlearn&logoColor=white" alt="PR-AUC" />
  <img src="https://img.shields.io/badge/XGB_Precision-0.9339-00E676?style=flat-square&logo=target&logoColor=white" alt="Precision" />
  <img src="https://img.shields.io/badge/XGB_Recall-0.7958-FF6D00?style=flat-square&logo=speedtest&logoColor=white" alt="Recall" />
  <img src="https://img.shields.io/badge/Outcome-Precision%2Frecall%2FAUC_baseline_recorded.-00C853?style=flat-square&logo=checkmarx&logoColor=white" alt="Outcome" />
</p>

---

</div>

> **Generated UTC:** `2026-12-07T12:31:03Z` | **Dataset Source:** `kaggle-csv:creditcard.csv`  
> **Schema Digest (`feast-novaris-v1.0`):** `e4daf4861c024f1d18d01f71cce5209ea3d4234a8e32b4677dccb9e3b3c7dd3c` | **Outcome:** **`Precision/recall/AUC baseline recorded.`**

---

## 📌 1. Benchmark Architecture Flow (`37` Deduplicated Engineered Columns)

```mermaid
flowchart LR
    Data["Deduplicated Split (283,726 Rows)
Train=198,608 (331 Frauds)
Holdout=85,118 (142 Frauds)"]
    Data --> Dummy["Dummy (Always 0)
PR-AUC=0.0017 | FP=0"]
    Data --> LR["Balanced Logistic (Day 44)
PR-AUC=0.7054 | Precision=0.0545 | FP=2255"]
    Data --> XGB["XGBoost Baseline (spw=1.0)
PR-AUC=0.8452 | Precision=0.9339 | FP=8"]
    Data --> XGBW["XGBoost Weighted (spw=599.0)
PR-AUC=0.8374 | Precision=0.6596 | FP=64"]
```

---

## 📊 2. Complete 4-Model Baseline Comparison (`Holdout N = 85,118, Frauds = 142`)

| Model Strategy | Accuracy | Precision | Recall | F1 Score | ROC-AUC | PR-AUC | `TP` | `FP` | `FN` | `TN` |
| :--- | :---: | :---: | :---: | :---: | :---: | :---: | :---: | :---: | :---: | :---: |
| **`DummyClassifier (Always Not Fraud)`** | `99.83%` | `0.0000` | `0.0000` | `0.0000` | `0.5000` | `0.0017` | `0` | `0` | `142` | `84,976` |
| **`LogisticRegression (class_weight=balanced)`** | `97.34%` | `0.0545` | `0.9155` | `0.1029` | `0.9768` | `0.7054` | `130` | `2255` | `12` | `82,721` |
| **`XGBoost Baseline (n=100, depth=5, spw=1.0)`** | `99.9565%` | **`0.9339`** | `0.7958` | **`0.8593`** | **`0.9825`** | **`0.8452`** | `113` | **`8`** | `29` | `84,968` |
| **`XGBoost Weighted (scale_pos_weight=599.0)`** | `99.9037%` | `0.6596` | **`0.8732`** | `0.7515` | `0.9808` | `0.8374` | **`124`** | `64` | **`18`** | `84,912` |

* **Training Runtime (`tree_method="hist"`):** `8917.18 ms`
* **Holdout Batch Inference (`85,118` txns):** `300.15 ms` (`0.003526 ms/row`!)
* **Serialized Model Artifact:** [`../models/xgb_fraud_baseline_v1.json`](../models/xgb_fraud_baseline_v1.json) (`259,998` bytes)

---

## 🎯 3. Decision Threshold Sweep (`ADR-0011` Operational Cutoffs on XGBoost Default)

| Threshold ($p \ge \tau$) | NOVARIS Operational Tier | Precision | Recall | F1 Score | Caught (`TP`) | False Pos (`FP`) | Missed (`FN`) | Total Alerts |
| :---: | :--- | :---: | :---: | :---: | :---: | :---: | :---: | :---: |
| **`0.20`** | Aggressive Capture (Low Cutoff) | `0.9023` | `0.8451` | `0.8727` | `120` | `13` | `22` | `133` |
| **`0.50`** | Standard Classifier Cutoff | `0.9339` | `0.7958` | `0.8593` | `113` | `8` | `29` | `121` |
| **`0.70`** | NOVARIS Human Review Gate (`>= 70`) | `0.9407` | `0.7817` | `0.8538` | `111` | `7` | `31` | `118` |
| **`0.90`** | NOVARIS Auto-Decline Gate (`>= 90`) | `0.9712` | `0.7113` | `0.8211` | `101` | `3` | `41` | `104` |

---

## 🌲 4. Top-10 Learned Split Features Ranked by Average XGBoost `Gain`

| Rank | Feature Name | Avg Split Gain (`gain`) | Tree Splits Used (`weight`) |
| :---: | :--- | :---: | :---: |
| **#1** | `V14` | `50.4847` | `116` |
| **#2** | `V7` | `18.9442` | `87` |
| **#3** | `V10` | `14.9102` | `83` |
| **#4** | `V12` | `11.2776` | `80` |
| **#5** | `V17` | `10.6323` | `80` |
| **#6** | `V4` | `6.5183` | `117` |
| **#7** | `amount_to_day44_median_ratio` | `5.8201` | `1` |
| **#8** | `V1` | `5.3783` | `39` |
| **#9** | `V16` | `4.3458` | `70` |
| **#10** | `V8` | `3.9879` | `52` |

---

<div align="center">

<!-- Bottom Banner -->
<p align="center">
  <img src="../../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

<p align="center">
  <strong>NOVARIS XGBoost Baseline Report (Day 46 Verified) • Maintained by <a href="https://github.com/charan21042005">Tokachichu Sri Charan</a></strong>
</p>

</div>
