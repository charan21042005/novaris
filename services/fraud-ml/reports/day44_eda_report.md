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
  <img src="https://img.shields.io/badge/Fraud_Prevalence-0.1727%25_(577.9%3A1_Skew)-FF6D00?style=flat-square&logo=pandas&logoColor=white" alt="Fraud Rate" />
  <img src="https://img.shields.io/badge/PR--AUC_Lift-Dummy_0.0017_to_Balanced_0.7437-00C853?style=flat-square&logo=scikitlearn&logoColor=white" alt="PR-AUC Lift" />
  <img src="https://img.shields.io/badge/Outcome-Data_understood%2C_class_imbalance_noted.-00C853?style=flat-square&logo=checkmarx&logoColor=white" alt="Outcome" />
</p>

---

</div>

## 📌 Executive Metadata & Data Provenance

- **Generated Timestamp (UTC):** `2026-12-07T09:03:35Z`
- **Dataset Source:** `kaggle-csv:creditcard.csv` (`31` columns validated cleanly: `True`)
- **Official Day 44 Outcome:** **`Data understood, class imbalance noted.`**

```mermaid
flowchart LR
    DS["Dataset (284,807 Txns\nFraud = 492 / 0.1727%)"] --> Split["Stratified 70/30 Split\n(Holdout: 85,443, Frauds: 148)"]
    Split --> Dummy["DummyClassifier (Always 0)\nAccuracy: 99.83% | Recall: 0.0000\nPR-AUC: 0.0017 (Useless!)"]
    Split --> LR["Balanced LogisticRegression\nPrecision: 0.0650 | Recall: 0.9122\nPR-AUC: 0.7437 (Strong!)"]
```

---

## 1. Class Imbalance Audit (`< 1%` Positive Fraud Prevalence)

| Metric | Observed Value | Plain-English FinTech & ML Interpretation |
| :--- | :---: | :--- |
| **Total Transactions** | `284,807` | Complete tabular sample audited end-to-end |
| **Legitimate (`Class = 0`)** | `284,315` (`99.8273%`) | Overwhelming majority class dominating naive loss functions |
| **Fraudulent (`Class = 1`)** | `492` (`0.1727%`) | Strictly `< 1%` (`True`) |
| **Imbalance Ratio (`Legit : Fraud`)** | `577.9 : 1` | Extreme class skew requiring `PR-AUC`, `Recall`, & class weighting |
| **Missing Values / Duplicate Rows** | `0` / `1,081` | `0` NaNs; `1,081` exact duplicate rows flagged to deduplicate before Day 45–46 splits |

---

## 2. Why Raw Accuracy Fails (Empirical Accuracy Paradox Proof)

Evaluated cleanly on stratified 30% holdout (`85,443` transactions containing `148` frauds):

| Model Strategy | Raw Accuracy | Precision | Recall | F1 | ROC-AUC | PR-AUC | Caught Fraud (`TP`) | Missed Fraud (`FN`) |
| :--- | :---: | :---: | :---: | :---: | :---: | :---: | :---: | :---: |
| **DummyClassifier (Always Not Fraud)** | `99.83%` | `0.0000` | `0.0000` | `0.0000` | `0.5000` | `0.0017` | `0` | `148` |
| **LogisticRegression (class_weight=balanced)** | `97.71%` | `0.0650` | `0.9122` | `0.1213` | `0.9786` | `0.7437` | `135` | `13` |

> **Empirical Takeaway:** Dummy scored 99.83% accuracy yet caught 0/148 frauds (Recall=0.0); balanced baseline achieved PR-AUC=0.7437 & Recall=0.9122.

---

## 3. Transaction `Amount` & Temporal (`Time`) Distributions

| Distribution Slice | Value | Day 45–46 Pipeline Engineering Lesson |
| :--- | :---: | :--- |
| **`Amount` Median / Mean (All)** | `22.00` / `88.35` | Strong right skew (`mean >> median`) $\implies$ apply `log1p(Amount)` & z-scores on Day 45+ |
| **`Amount` P95 / P99 / Max** | `365.00` / `1017.97` / `25691.16` | Extreme heavy tail mandates leakage-free scaling (`StandardScaler` inside `Pipeline`) |
| **Legit Mean / Median `Amount`** | `88.29` / `22.00` | Normal consumer cardholder checkout baseline |
| **Fraud Mean / Median `Amount`** | `122.21` / `9.25` | Combines stealth small card probes with high-value account drains |
| **Time Span & Night vs. Day Fraud Rate** | `48.0 hrs` (`0.416%` night vs `0.139%` day) | Diurnal cycle is strongly predictive $\implies$ encode cyclic `hour_of_day`! |

---

## 4. Top Fraud-Discriminating Features (Ranked by $|\text{Cohen's } d|$)

| Rank | Feature | Legit Mean ± Std | Fraud Mean ± Std | $|\text{Cohen's } d|$ | Pearson Corr (`Class`) |
| :---: | :---: | :---: | :---: | :---: | :---: |
| **#1** | **`V17`** | `+0.011` ± `0.750` | `-6.666` ± `6.971` | `8.318` | `-0.3265` |
| **#2** | **`V14`** | `+0.012` ± `0.897` | `-6.972` ± `4.279` | `7.644` | `-0.3025` |
| **#3** | **`V12`** | `+0.011` ± `0.946` | `-6.259` ± `4.654` | `6.500` | `-0.2606` |
| **#4** | **`V10`** | `+0.010` ± `1.044` | `-5.677` ± `4.897` | `5.350` | `-0.2169` |
| **#5** | **`V16`** | `+0.007` ± `0.845` | `-4.140` ± `3.865` | `4.827` | `-0.1965` |
| **#6** | **`V3`** | `+0.012` ± `1.459` | `-7.033` ± `7.111` | `4.736` | `-0.1930` |
| **#7** | **`V7`** | `+0.010` ± `1.179` | `-5.569` ± `7.207` | `4.590` | `-0.1873` |
| **#8** | **`V11`** | `-0.007` ± `1.003` | `+3.800` ± `2.679` | `3.775` | `+0.1549` |
| **#9** | **`V4`** | `-0.008` ± `1.399` | `+4.542` ± `2.873` | `3.243` | `+0.1334` |
| **#10** | **`V18`** | `+0.004` ± `0.825` | `-2.246` ± `2.899` | `2.701` | `-0.1115` |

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
