<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# 🛡️ NOVARIS Day 49 — Week 7 Buffer, Spaced Recall & Stability Audit Report
### End-to-End Verification of Days 43–48 (`FastAPI -> EDA -> Feast -> XGBoost -> ONNX -> HTTP Serving`)

<p align="center">
  <img src="https://img.shields.io/badge/Milestone-Day_49_of_84_(Week_7_Review)-00E5FF?style=flat-square&logo=target&logoColor=white" alt="Day 49" />
  <img src="https://img.shields.io/badge/Phase-4_of_6:_Fraud_AI_Engine-7C4DFF?style=flat-square&logo=python&logoColor=white" alt="Phase 4" />
  <img src="https://img.shields.io/badge/Audit_Stages-6%2F6_PASSED-00E676?style=flat-square&logo=checkbox&logoColor=white" alt="Stages" />
  <img src="https://img.shields.io/badge/ONNX_Parity_Re--Run-3.58e-07_(%3C_1e--5)-00C853?style=flat-square&logo=onnx&logoColor=white" alt="Parity" />
  <img src="https://img.shields.io/badge/Decision_Flips-0_Across_0.50%2F0.70%2F0.90-00E676?style=flat-square&logo=checkmarx&logoColor=white" alt="Zero Flips" />
  <img src="https://img.shields.io/badge/Outcome-Model_%2B_serving_path_stable-00C853?style=flat-square&logo=fastapi&logoColor=white" alt="Outcome" />
</p>

---

</div>

> **Generated UTC:** `2026-12-13T11:18:50Z` | **Dataset Source:** `kaggle-csv:creditcard.csv`  
> **Schema (`feast-novaris-v1.0`):** `e4daf4861c024f1d18d01f71cce5209ea3d4234a8e32b4677dccb9e3b3c7dd3c`  
> **ONNX Binary SHA-256:** `fde725299700db6f60908c154bbe757765b1c85a18f55c185c68e0a1e80cbb6a` | **Outcome Certified:** **`Model + serving path stable`**

---

## 🧭 1. Week 7 Architecture & 6-Stage Stability Flow (`Days 43 -> 48`)

```mermaid
flowchart LR
    S1["W7-AUD-01 (Day 43)
FastAPI + Zero-XGB AST"] --> S2["W7-AUD-02 (Day 44)
<0.1727% Imbalance Proof"]
    S2 --> S3["W7-AUD-03 (Day 45)
37D Schema + ZSET Parity"]
    S3 --> S4["W7-AUD-04 (Day 46)
XGBoost Baseline Load"]
    S4 --> S5["W7-AUD-05 (Day 47/49)
85,118-Row ONNX Re-Run"]
    S5 --> S6["W7-AUD-06 (Day 48)
HTTP=Offline + <12ms SLA"]
```

---

## ✅ 2. Week 7 Automated Certification Scorecard (`6/6` Stages)

| Stage ID | Source Day | Audit Gate | Status | Verified Result |
| :---: | :---: | :--- | :---: | :--- |
| `W7-AUD-01` | Day 43 | **FastAPI Contracts, Fail-Closed /ready & Zero-Training Isolation** | PASS | `Pre-boot=503, live=/ready 200 onnx_loaded=True, leaked_training_imports=[]` |
| `W7-AUD-02` | Day 44 | **Fraud Imbalance (<1%) & Accuracy Paradox Recall Proof** | PASS | `Fraud=0.1727% (577.88:1) | Dummy Acc=0.9983 / Recall=0.0000 vs LR PR-AUC=0.7437` |
| `W7-AUD-03` | Day 45 | **Feast Contract SHA-256, Zero-Skew Parity & Redis/Geo-Hop Checks** | PASS | `Schema=feast-novaris-v1.0 (37 cols, e4daf4861c02...) | max_abs_diff=0.0e+00 | NYC->Tokyo risk=True | ZSET 5m=1/1h=2` |
| `W7-AUD-04` | Day 46 | **XGBoost Baseline Holdout Integrity & Metadata Seal** | PASS | `Trees=100 | Holdout N=85,118 | Precision=0.9339, Recall=0.7958, ROC-AUC=0.9825, PR-AUC=0.8452 (FP=8)` |
| `W7-AUD-05` | Day 47 | **Re-Run ONNX vs Original XGBoost Comparison (All Holdout Tiers)** | PASS | `N=85,118 | max_diff=3.576e-07 <= 1e-05 | flips@(0.50/0.70/0.90)=(0/0/0) | ORT 1-row=0.0469ms (287.6x faster)` |
| `W7-AUD-06` | Day 48 | **Live FastAPI Serving Stability, HTTP=Offline Parity & <12ms SLA** | PASS | `HTTP risk=0.0085 vs ORT=0.0085 (diff=0.000000) | Scored=153 | ORT P99=0.2851ms | Server P99=0.5603ms (SLA=100.00%)` |

---

## 🧠 3. Curriculum Review Proofs (`From Memory`, `Explain`, `Do`)

### A. From Memory — Fraud Class Imbalance & Why Accuracy Alone Lies
* **Observed Skew:** `492` frauds out of `284,807` swipes (**`0.1727%`**, **`577.88:1`** imbalance).
* **Blind Majority Baseline (`DummyClassifier`):** Scores **`99.83%` accuracy** while achieving **`0.0000` Recall** (`PR-AUC = 0.0017`) — letting `100%` of theft slip past!
* **Balanced Linear Reference (`LogisticRegression`):** Recovers **`91.22%` Recall** (`PR-AUC = 0.7437`), demonstrating why NOVARIS evaluates Precision, Recall, `F1`, and Precision-Recall AUC instead of raw accuracy.

### B. Re-Run Verification (`Do`) — ONNX Runtime vs Original Python XGBoost
| Comparison Dimension | Value Measured | Day 49 Gate |
| :--- | :---: | :---: |
| **Holdout Rows Verified (`seed=46`)** | **`85,118`** | Identical split |
| **Max Probability Drift (`max |p_ort - p_xgb|`)** | **`3.57627869e-07`** | `<= 1.0e-05` |
| **Mean / P99 Probability Drift** | **`3.057e-08` / `7.282e-08`** | Float32 noise only |
| **Label Flips (`0.50` / `0.70 REVIEW` / `0.90 DECLINED`)** | **`0` / `0` / `0`** | `0` boundary flips |
| **1-Row Python XGBoost -> C++ ORT Mean** | **`13.4944 ms` -> `0.0469 ms` (`287.6x` faster)** | Sub-12ms SLA |
| **HTTP `/v1/score` vs Offline ONNX (`row0`)** | **`0.0085` vs `0.0085`** (`diff=0.0`) | Exact serving parity |
| **Live Serving SLA (`N = 153` requests)** | **ORT `P99=0.2851ms` / Server `P99=0.5603ms` (`100.00%`)** | `< 12.0 ms` |

---

<div align="center">

<!-- Bottom Banner -->
<p align="center">
  <img src="../../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

<p align="center">
  <strong>NOVARIS Day 49 Week 7 Stability Audit • Maintained by <a href="https://github.com/charan21042005">Tokachichu Sri Charan</a></strong>
</p>

</div>
