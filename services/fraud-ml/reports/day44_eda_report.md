# NOVARIS Day 44 — Fraud Dataset & Class Imbalance EDA Report

- **Generated (UTC):** `2026-12-07T08:45:33Z`
- **Dataset Source:** `synthetic-kaggle-ulb-schema` (`31` columns, schema valid: `True`)
- **Certified Outcome:** `Data understood, class imbalance noted.`

## 1. Class Imbalance Audit (< 1% Positive Fraud Prevalence)

| Metric | Value | Engineering Interpretation |
| :--- | :---: | :--- |
| **Total Transactions** | `28,480` | Complete tabular sample audited |
| **Legitimate (`Class = 0`)** | `28,431` (`99.8279%`) | Overwhelming majority class |
| **Fraudulent (`Class = 1`)** | `49` (`0.1721%`) | Strictly `< 1%` (`True`) |
| **Imbalance Ratio (`Legit : Fraud`)** | `580.2 : 1` | Extreme skew requires PR-AUC & class weighting |
| **Missing Values / Duplicates** | `0` / `0` | Verified dataset hygiene baseline |

## 2. Why Raw Accuracy Fails (Empirical Accuracy Paradox Proof)

Evaluated cleanly on stratified holdout (`8,544` transactions containing `15` frauds):

| Model Strategy | Raw Accuracy | Precision | Recall | F1 | ROC-AUC | PR-AUC | Caught Fraud (`TP`) | Missed Fraud (`FN`) |
| :--- | :---: | :---: | :---: | :---: | :---: | :---: | :---: | :---: |
| **DummyClassifier (Always Not Fraud)** | `99.82%` | `0.0000` | `0.0000` | `0.0000` | `0.5000` | `0.0018` | `0` | `15` |
| **LogisticRegression (class_weight=balanced)** | `99.98%` | `1.0000` | `0.8667` | `0.9286` | `0.9931` | `0.9169` | `13` | `2` |

> **Takeaway:** Dummy scored 99.82% accuracy yet caught 0/15 frauds (Recall=0.0); balanced baseline achieved PR-AUC=0.9169 & Recall=0.8667.

## 3. Transaction `Amount` & Temporal (`Time`) Distributions

| Distribution Slice | Value | FinTech Observation |
| :--- | :---: | :--- |
| **`Amount` Median / Mean (All)** | `22.64` / `56.11` | Strong right skew (mean >> median) $\implies$ scale/log-transform Day 45+ |
| **`Amount` P95 / P99 / Max** | `206.70` / `530.99` / `7872.30` | Extreme tail requires robust scaling (`StandardScaler` / `RobustScaler`) |
| **Legit Mean / Median `Amount`** | `55.80` / `22.60` | Baseline normal cardholder spend distribution |
| **Fraud Mean / Median `Amount`** | `233.62` / `66.56` | Fraud mixes tiny card-testing probes with large drain spikes |
| **Time Span & Night vs. Day Fraud Rate** | `47.8 hrs` (`1.970%` night vs `0.085%` day) | Temporal hour-of-day is a live risk signal! |

## 4. Top Fraud-Discriminating Features (Ranked by $|\text{Cohen's } d|$)

| Rank | Feature | Legit Mean ± Std | Fraud Mean ± Std | $|\text{Cohen's } d|$ | Corr (`Class`) |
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
