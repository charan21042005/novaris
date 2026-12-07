<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# 📊 NOVARIS Day 44 — Fraud Dataset & Class Imbalance EDA Report
### Empirical Class Imbalance (< 1%), Accuracy Paradox Proof & Statistical Distribution Audit (`mlg-ulb/creditcardfraud` Schema)

<p align="center">
  <img src="https://img.shields.io/badge/Phase_1_Capstone-COMPLETED_(100%25_Verified)-00C853?style=flat-square&logo=checkbox&logoColor=white" alt="Phase 1 Capstone" />
  <img src="https://img.shields.io/badge/Phase_2_Capstone-COMPLETED_(100%25_Verified)-00E676?style=flat-square&logo=apachekafka&logoColor=white" alt="Phase 2 Capstone" />
  <img src="https://img.shields.io/badge/Phase_3_Capstone-COMPLETED_(10x_Zero_Race)-00E676?style=flat-square&logo=shield&logoColor=white" alt="Phase 3 Capstone" />
  <img src="https://img.shields.io/badge/Phase_4-Day_44_EDA_Verified-00E5FF?style=flat-square&logo=kaggle&logoColor=white" alt="Day 44 Verified" />
  <img src="https://img.shields.io/badge/Fraud_Prevalence-0.1721%25_(580.2%3A1_Skew)-FF6D00?style=flat-square&logo=pandas&logoColor=white" alt="Fraud Rate" />
  <img src="https://img.shields.io/badge/PR--AUC_Lift-Dummy_0.0018_to_Balanced_0.9169-00C853?style=flat-square&logo=scikitlearn&logoColor=white" alt="PR-AUC Lift" />
  <img src="https://img.shields.io/badge/Outcome-Data_understood%2C_class_imbalance_noted.-00C853?style=flat-square&logo=checkmarx&logoColor=white" alt="Outcome" />
</p>

---

</div>

## 📌 Executive Metadata & Data Provenance

- **Generated Timestamp (UTC):** `2026-12-07T08:51:57Z`
- **Dataset Source:** `synthetic-kaggle-ulb-schema` (`31` columns validated cleanly: `True`)
- **Official Day 44 Outcome:** **`Data understood, class imbalance noted.`**

```mermaid
flowchart LR
    DS["Dataset (28,480 Txns\nFraud = 49 / 0.1721%)"] --> Split["Stratified 70/30 Split\n(Holdout: 8,544, Frauds: 15)"]
    Split --> Dummy["DummyClassifier (Always 0)\nAccuracy: 99.82% | Recall: 0.0000\nPR-AUC: 0.0018 (Useless!)"]
    Split --> LR["Balanced LogisticRegression\nPrecision: 1.0000 | Recall: 0.8667\nPR-AUC: 0.9169 (Strong!)"]
```

---

## 1. Class Imbalance Audit (`< 1%` Positive Fraud Prevalence)

| Metric | Observed Value | Plain-English FinTech & ML Interpretation |
| :--- | :---: | :--- |
| **Total Transactions** | `28,480` | Complete tabular sample audited end-to-end |
| **Legitimate (`Class = 0`)** | `28,431` (`99.8279%`) | Overwhelming majority class dominating naive loss functions |
| **Fraudulent (`Class = 1`)** | `49` (`0.1721%`) | Strictly `< 1%` (`True`) |
| **Imbalance Ratio (`Legit : Fraud`)** | `580.2 : 1` | Extreme class skew requiring `PR-AUC`, `Recall`, & class weighting |
| **Missing Values / Duplicate Rows** | `0` / `0` | Verified data hygiene (`0` corrupt NaNs or duplicate leakage) |

---

## 2. Why Raw Accuracy Fails (Empirical Accuracy Paradox Proof)

Evaluated cleanly on stratified 30% holdout (`8,544` transactions containing `15` frauds):

| Model Strategy | Raw Accuracy | Precision | Recall | F1 | ROC-AUC | PR-AUC | Caught Fraud (`TP`) | Missed Fraud (`FN`) |
| :--- | :---: | :---: | :---: | :---: | :---: | :---: | :---: | :---: |
| **DummyClassifier (Always Not Fraud)** | `99.82%` | `0.0000` | `0.0000` | `0.0000` | `0.5000` | `0.0018` | `0` | `15` |
| **LogisticRegression (class_weight=balanced)** | `99.98%` | `1.0000` | `0.8667` | `0.9286` | `0.9931` | `0.9169` | `13` | `2` |

> **Empirical Takeaway:** Dummy scored 99.82% accuracy yet caught 0/15 frauds (Recall=0.0); balanced baseline achieved PR-AUC=0.9169 & Recall=0.8667.

---

## 3. Transaction `Amount` & Temporal (`Time`) Distributions

| Distribution Slice | Value | Day 45–46 Pipeline Engineering Lesson |
| :--- | :---: | :--- |
| **`Amount` Median / Mean (All)** | `22.64` / `56.11` | Strong right skew (`mean >> median`) $\implies$ apply `log1p(Amount)` & z-scores on Day 45+ |
| **`Amount` P95 / P99 / Max** | `206.70` / `530.99` / `7872.30` | Extreme heavy tail mandates leakage-free scaling (`StandardScaler` inside `Pipeline`) |
| **Legit Mean / Median `Amount`** | `55.80` / `22.60` | Normal consumer cardholder checkout baseline |
| **Fraud Mean / Median `Amount`** | `233.62` / `66.56` | Combines stealth small card probes with high-value account drains |
| **Time Span & Night vs. Day Fraud Rate** | `47.8 hrs` (`1.970%` night vs `0.085%` day) | Diurnal cycle is strongly predictive $\implies$ encode cyclic `hour_of_day`! |

---

## 4. Top Fraud-Discriminating Features (Ranked by $|\text{Cohen's } d|$)

| Rank | Feature | Legit Mean ± Std | Fraud Mean ± Std | $|\text{Cohen's } d|$ | Pearson Corr (`Class`) |
| :---: | :---: | :---: | :---: | :---: | :---: |
| **#1** | **`V14`** | `+0.005` ± `1.140` | `-4.537` ± `1.720` | `3.981` | `-0.1628` |
| **#2** | **`V17`** | `+0.006` ± `1.155` | `-3.535` ± `2.079` | `3.060` | `-0.1258` |
| **#3** | **`V12`** | `-0.008` ± `1.149` | `-2.868` ± `2.100` | `2.484` | `-0.1024` |
| **#4** | **`V10`** | `+0.010` ± `1.146` | `-2.824` ± `1.755` | `2.470` | `-0.1018` |
| **#5** | **`V11`** | `-0.005` ± `1.153` | `+2.804` ± `2.008` | `2.433` | `+0.1003` |
| **#6** | **`V4`** | `-0.002` ± `1.147` | `+2.769` ± `2.025` | `2.412` | `+0.0995` |
| **#7** | **`V16`** | `+0.006` ± `1.150` | `-2.319` ± `1.992` | `2.019` | `-0.0834` |
| **#8** | **`V3`** | `-0.001` ± `1.151` | `-2.067` ± `1.818` | `1.792` | `-0.0741` |
| **#9** | **`Amount`** | `+55.804` ± `125.650` | `+233.624` ± `547.867` | `1.394` | `+0.0577` |
| **#10** | **`V22`** | `+0.001` ± `1.141` | `+0.314` ± `1.074` | `0.274` | `+0.0114` |

---

<div align="center">

<!-- Bottom Banner -->
<p align="center">
  <img src="../../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

<p align="center">
  <strong>NOVARIS Fraud AI Dataset &amp; EDA Report (Day 44 Verified) • Maintained by <a href="https://github.com/charan21042005">Tokachichu Sri Charan</a></strong>
</p>

</div>
