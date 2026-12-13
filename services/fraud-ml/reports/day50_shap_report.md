<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# 🔍 NOVARIS Day 50 — Exact Game-Theoretic SHAP Explainability Report
### Lundberg Polynomial TreeSHAP (`O(T·L·D²)`) Inside Live FastAPI `POST /v1/score` & `/v1/explain` Under `< 12 ms` SLA

<p align="center">
  <img src="https://img.shields.io/badge/Milestone-Day_50_of_84_(SHAP_Explainability)-00E5FF?style=flat-square&logo=target&logoColor=white" alt="Day 50" />
  <img src="https://img.shields.io/badge/Phase-4_of_6:_Fraud_AI_Engine-7C4DFF?style=flat-square&logo=python&logoColor=white" alt="Phase 4" />
  <img src="https://img.shields.io/badge/SHAP_Gates-4%2F4_PASSED-00E676?style=flat-square&logo=checkbox&logoColor=white" alt="SHAP Gates" />
  <img src="https://img.shields.io/badge/Parity_vs_shap_TreeExplainer-2.75e-06-00C853?style=flat-square&logo=checkmarx&logoColor=white" alt="SHAP Parity" />
  <img src="https://img.shields.io/badge/Server_E2E_P99_(ORT+SHAP)-1.106_ms_(%3C12ms)-00E676?style=flat-square&logo=speedtest&logoColor=white" alt="Server P99" />
  <img src="https://img.shields.io/badge/SLA_Compliance-100.00%25-00C853?style=flat-square&logo=fastapi&logoColor=white" alt="SLA" />
  <img src="https://img.shields.io/badge/Outcome-Every_score_has_explainable_factors.-00C853?style=flat-square&logo=shield&logoColor=white" alt="Outcome" />
</p>

---

</div>

> **Generated UTC:** `2026-12-13T12:13:27Z` | **Dataset:** `kaggle-csv:creditcard.csv`  
> **Runtime Engine:** `numba-lundberg-treeshap` (`100` trees, `3,704` nodes) | **Official Ref:** `shap v0.49.1`  
> **Baseline Log-Odds (`phi_0`):** `-7.858410` (`0.0386%` base fraud rate) | **Outcome:** **`Every score has explainable factors.`**

---

## 🧭 1. Zero-Training Runtime Attribution Architecture

```mermaid
flowchart LR
    Req["POST /v1/score or /v1/explain"] --> Val["Pydantic v2 37D Guard"]
    Val --> ORT["C++ onnxruntime Session\n(Exact Probability Risk Score)"]
    Val --> Tree["Numba Lundberg TreeSHAP\n(Zero xgboost/shap Imports)"]
    ORT --> Fuse["Efficiency Check: phi_0 + sum(phi_j) == margin(x)\nTop-K Human Analyst Factors + Summary"]
    Tree --> Fuse
    Fuse --> Resp["HTTP 200 JSON + X-Inference-Time-Ms + X-Explain-Time-Ms"]
```

---

## ✅ 2. Automated Day 50 Certification Scorecard (`4/4` Gates)

| Stage ID | Verification Gate | Status | Verified Result |
| :---: | :--- | :---: | :--- |
| `D50-AST-01` | Zero-Training & Zero-SHAP-Pkg Serving AST Isolation | **PASS** | `Scanned main.py, onnx_serving.py, shap_explainer.py -> leaked_imports=[]` |
| `D50-MATH-02` | Exact TreeSHAP Parity (`shap.TreeExplainer` + `xgb pred_contribs`) & Additivity | **PASS** | `N=500 (142 frauds) | max|diff vs shap|=2.75e-06 | max|diff vs xgb|=2.75e-06 | max_add_err=1.78e-14 | base phi_0=-7.85841` |
| `D50-GLOB-03` | Global Mean |SHAP| Importance vs XGBoost Split Gain Alignment | **PASS** | `#1 Global Driver=V14 (mean|SHAP|=1.7183, 27.5% share | Fraud mean|SHAP|=4.3394)` |
| `D50-HTTP-04` | Live FastAPI `/v1/score` + `/v1/explain` Attribution Coverage & `< 12ms` SLA | **PASS** | `Scored=200 | 100% explainable=True | Server E2E (ORT+SHAP) Mean=0.596ms, P99=1.106ms (<12ms) | SLA=100.00%` |

---

## ⚖️ 3. Game-Theoretic Efficiency Axiom & Reference Parity Proof

| Mathematical Invariant / Benchmark | Measured Value | Target / Gate |
| :--- | :---: | :---: |
| **Evaluated Holdout Cohort (`seed=46`)** | **`500` rows** (`142` real frauds) | Balanced rare-event audit |
| **Global Expected Baseline (`phi_0`)** | **`-7.858410`** (`0.0386%` prior) | Exact TreePathDependent `E[f(X)]` |
| **Max Drift vs Official `shap.TreeExplainer`** | **`2.752e-06`** | `<= 1.0e-05` |
| **Max Drift vs `xgb.Booster.predict(pred_contribs=True)`** | **`2.752e-06`** | `<= 1.0e-05` |
| **Max Additivity / Efficiency Error (`|phi_0 + sum(phi) - margin|`)** | **`1.776e-14`** | `<= 1.0e-05` |
| **Numba Iterative Kernel vs Pure-Python Parity** | **`4.441e-16`** | `<= 1.0e-10` |

---

## 🌍 4. Global Mean `|SHAP|` Drivers vs XGBoost Split Gain (Top 10)

| Rank | Feature | Domain / Analyst Interpretation | Mean `\|SHAP\|` (Cohort) | Mean `\|SHAP\|` Share | Mean `\|SHAP\|` (Frauds) | XGBoost Gain Share |
| :---: | :--- | :--- | :---: | :---: | :---: | :---: |
| 1 | `V14` | Top Global Fraud Anomaly Component V14 | `1.71832` | **`27.46%`** | `4.33937` | `24.11%` |
| 2 | `V4` | High-Risk Fraud Elevation Factor V4 | `0.75994` | **`12.14%`** | `1.00771` | `3.11%` |
| 3 | `V17` | Primary Deep-Fraud Indicator V17 | `0.46280` | **`7.39%`** | `1.37944` | `5.08%` |
| 4 | `V12` | Primary Card-Testing Signal V12 | `0.38364` | **`6.13%`** | `0.74823` | `5.38%` |
| 5 | `V10` | Strong Fraud Separation Component V10 | `0.37753` | **`6.03%`** | `1.08470` | `7.12%` |
| 6 | `V8` | Anonymized Pattern Component V8 | `0.21395` | **`3.42%`** | `0.25143` | `1.90%` |
| 7 | `V7` | Cardholder Baseline Deviation Signal V7 | `0.20860` | **`3.33%`** | `0.45285` | `9.05%` |
| 8 | `hour_sin` | Cyclical Diurnal Clock Phase (Sine) | `0.17109` | **`2.73%`** | `0.24198` | `1.62%` |
| 9 | `V11` | Account Burst Correlation Factor V11 | `0.16571` | **`2.65%`** | `0.24467` | `1.41%` |
| 10 | `V16` | Cross-Channel Risk Correlation V16 | `0.16408` | **`2.62%`** | `0.40306` | `2.07%` |

---

## 🚨 5. Local Waterfall Decompositions: Real Fraud vs Normal Payment

### A. Canonical Real Fraud Transaction (`day50-showcase-fraud-541` -> Score `98.9422%`, Decision `DECLINED`)
> **Summary:** `baseline=0.04% -> score=98.94% | top drivers: V14 (+46.72 pp / +5.856 logit), V17 (+14.16 pp / +1.775 logit), V10 (+11.44 pp / +1.434 logit)`  
> **Additivity Error:** `1.066e-14` | **Compute Time:** `0.3837 ms`

| Rank | Feature | Human Explanation Label | Input Value | SHAP Log-Odds (`phi_j`) | Risk Delta (`pp`) | Share | Direction |
| :---: | :--- | :--- | :---: | :---: | :---: | :---: | :---: |
| 1 | `V14` | Top Global Fraud Anomaly Component V14 | `-4.2893` | `+5.85571` | **`+46.72 pp`** | `43.0%` | `risk_increasing` |
| 2 | `V17` | Primary Deep-Fraud Indicator V17 | `-2.8301` | `+1.77472` | **`+14.16 pp`** | `13.1%` | `risk_increasing` |
| 3 | `V10` | Strong Fraud Separation Component V10 | `-2.7723` | `+1.43363` | **`+11.44 pp`** | `10.5%` | `risk_increasing` |
| 4 | `V4` | High-Risk Fraud Elevation Factor V4 | `3.9979` | `+1.19551` | **`+9.54 pp`** | `8.8%` | `risk_increasing` |
| 5 | `V12` | Primary Card-Testing Signal V12 | `-2.8999` | `+0.58606` | **`+4.68 pp`** | `4.3%` | `risk_increasing` |
| 6 | `V7` | Cardholder Baseline Deviation Signal V7 | `-2.5374` | `+0.43292` | **`+3.45 pp`** | `3.2%` | `risk_increasing` |
| 7 | `V11` | Account Burst Correlation Factor V11 | `3.2020` | `+0.27207` | **`+2.17 pp`** | `2.0%` | `risk_increasing` |
| 8 | `V8` | Anonymized Pattern Component V8 | `1.3917` | `-0.23156` | **`-1.85 pp`** | `1.7%` | `risk_decreasing` |

### B. Canonical Normal Legitimate Transaction (`day50-showcase-legit-0` -> Score `0.0096%`, Decision `CLEARED`)
> **Summary:** `baseline=0.04% -> score=0.01% | top drivers: V14 (-0.02 pp / -0.731 logit), hour_cos (+0.00 pp / +0.236 logit), V8 (+0.00 pp / +0.208 logit)`  
> **Additivity Error:** `1.776e-15` | **Compute Time:** `0.4034 ms`

| Rank | Feature | Human Explanation Label | Input Value | SHAP Log-Odds (`phi_j`) | Risk Delta (`pp`) | Share | Direction |
| :---: | :--- | :--- | :---: | :---: | :---: | :---: | :---: |
| 1 | `V14` | Top Global Fraud Anomaly Component V14 | `-0.3112` | `-0.73074` | **`-0.02 pp`** | `22.7%` | `risk_decreasing` |
| 2 | `hour_cos` | Cyclical Diurnal Midnight Wrap (Cosine) | `1.0000` | `+0.23581` | **`+0.00 pp`** | `7.3%` | `risk_increasing` |
| 3 | `V8` | Anonymized Pattern Component V8 | `0.0987` | `+0.20771` | **`+0.00 pp`** | `6.5%` | `risk_increasing` |
| 4 | `V11` | Account Burst Correlation Factor V11 | `-0.5516` | `-0.18224` | **`-0.00 pp`** | `5.7%` | `risk_decreasing` |
| 5 | `V3` | Merchant Category Shift Signal V3 | `2.5363` | `-0.14984` | **`-0.00 pp`** | `4.7%` | `risk_decreasing` |
| 6 | `V5` | Anonymized Pattern Component V5 | `-0.3383` | `-0.13472` | **`-0.00 pp`** | `4.2%` | `risk_decreasing` |
| 7 | `V4` | High-Risk Fraud Elevation Factor V4 | `1.3782` | `+0.13115` | **`+0.00 pp`** | `4.1%` | `risk_increasing` |
| 8 | `V19` | Anonymized Pattern Component V19 | `0.4040` | `-0.11332` | **`-0.00 pp`** | `3.5%` | `risk_decreasing` |

---

## ⚡ 6. Live FastAPI End-to-End Serving Latency (`ORT + Exact TreeSHAP`, `N = 200`)

| Serving Telemetry Metric | Measured Value | SLA Budget |
| :--- | :---: | :---: |
| **`/ready` Probe Status** | `onnx_loaded=True`, `shap_loaded=True` | Fail-closed pre-warm |
| **100% Explainable Factor Coverage** | **`True`** (`max_http_add_err=1.776e-14`) | Every score annotated |
| **C++ ORT Mean / P95 / P99 Compute** | `0.0784 ms` / `0.1252 ms` / `0.1708 ms` | Sub-millisecond model |
| **FastAPI Server E2E (`ORT + TreeSHAP`) Mean / P99** | **`0.5957 ms`** / **`1.1059 ms`** | **`< 12.0 ms`** (`100.00%`) |
| **TestClient Loopback Mean / P95 / P99** | `2.3384 ms` / `2.9722 ms` / `3.7326 ms` | Full HTTP round-trip |

---

<div align="center">

<!-- Bottom Banner -->
<p align="center">
  <img src="../../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

<p align="center">
  <strong>NOVARIS Day 50 Exact SHAP Explainability Report • Maintained by <a href="https://github.com/charan21042005">Tokachichu Sri Charan</a></strong>
</p>

</div>
