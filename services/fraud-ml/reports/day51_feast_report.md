<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# 🍽️ NOVARIS Day 51 — Canonical Feast Feature Store & Train/Serve Consistency Report
### One Shared Feature Definition Across Parquet `get_historical_features` (Training) & Online SQLite `get_online_features` + FastAPI `< 12 ms` Serving

<p align="center">
  <img src="https://img.shields.io/badge/Milestone-Day_51_of_84_(Feast_Feature_Store)-00E5FF?style=flat-square&logo=target&logoColor=white" alt="Day 51" />
  <img src="https://img.shields.io/badge/Phase-4_of_6:_Fraud_AI_Engine-7C4DFF?style=flat-square&logo=python&logoColor=white" alt="Phase 4" />
  <img src="https://img.shields.io/badge/Feast_Version-v0.67.0-00ADD8?style=flat-square&logo=feast&logoColor=white" alt="Feast Version" />
  <img src="https://img.shields.io/badge/Feast_Gates-4%2F4_PASSED-00E676?style=flat-square&logo=checkbox&logoColor=white" alt="Feast Gates" />
  <img src="https://img.shields.io/badge/Train%2FServe_Skew-0.0e+00_(ZERO_SKEW)-00C853?style=flat-square&logo=checkmarx&logoColor=white" alt="Zero Skew" />
  <img src="https://img.shields.io/badge/Server_E2E_P99-(Feast%2BORT%2BSHAP)_4.681_ms-00E676?style=flat-square&logo=speedtest&logoColor=white" alt="Server P99" />
  <img src="https://img.shields.io/badge/Outcome-Same_features_used_in_train_%26_serve.-00C853?style=flat-square&logo=shield&logoColor=white" alt="Outcome" />
</p>

---

</div>

> **Generated UTC:** `2026-12-14T04:36:30Z` | **Dataset:** `kaggle-csv:creditcard.csv`  
> **Feast Project:** `novaris_fraud` (`feast v0.67.0`) | **Schema Contract (`feast-novaris-v1.0`):** `e4daf4861c024f1d...`  
> **Outcome Certified:** **`Same features used in train & serve.`**

---

## 🧭 1. Unified Feast Offline <-> Online Feature Store Architecture

```mermaid
flowchart LR
    Def["Single Source of Truth\nfeature_repo/features_definition.py\nFeatureViews + @on_demand_feature_view"] -->|"feast apply"| Reg["feast_registry.db"]
    Parquet["Time-Stamped Parquet Files\nfeast_kaggle_features.parquet\nfeast_payer_features.parquet"] -->|"get_historical_features()\nPoint-in-Time Join"| Train["Offline Training / Eval\nXGBoost + ORT Audit"]
    Parquet -->|"feast materialize()"| SQLite["Online SQLite Store\nfeast_online_store.db"]
    SQLite -->|"get_online_features()\n~0.9 ms lookup"| API["Live FastAPI POST /v1/score\n(C++ ORT + TreeSHAP < 12ms)"]
    Train -.->|"0.0 Feature Skew & 0 Flips"| API
```

---

## ✅ 2. Automated Day 51 Certification Scorecard (`4/4` Gates)

| Stage ID | Verification Gate | Status | Verified Result |
| :---: | :--- | :---: | :--- |
| `D51-REPO-01` | Parquet Offline Store Export, `feast apply` & `materialize` | **PASS** | `Project=novaris_fraud | KaggleRows=300 (100 frauds) | PayerRows=3 | apply=1109.3ms, materialize=705.5ms` |
| `D51-SKEW-02` | Train/Serve Zero-Skew Proof (37D, 12D Payer, On-Demand UDF & PIT Anti-Leak) | **PASS** | `Audited N=40 txs / 3 payers | 37D skew=0.0e+00 | 12D skew=0.0e+00 | OnDemand UDF skew=0.0e+00 | PIT anti-leak=True` |
| `D51-ML-03` | Downstream ONNX + TreeSHAP Identity Across Training vs Serving Paths | **PASS** | `Max ORT Prob Drift=0.0e+00 | Decision Flips (0.50/0.70/0.90)=0 | Max SHAP Drift=0.0e+00` |
| `D51-HTTP-04` | Live FastAPI `/v1/feast/*` & `POST /v1/score (use_feast_online=True)` < 12ms SLA | **PASS** | `Scored=100 | HTTP==Offline=True | row0=0.0096% / fraud541=98.9422% | Server E2E Mean=1.855ms, P99=4.681ms (<12ms)` |

---

## ⚖️ 3. Five-Dimension Train / Serve Consistency & Model Identity Matrix

| Consistency Invariant | Measured Value | Day 51 Contract |
| :--- | :---: | :---: |
| **Audited Transactions / Payers** | **`40` txs** / **`3` accounts** | Real Parquet + Online SQLite |
| **37D Kaggle Feature Skew (`Offline vs Online`)** | **`0.000e+00`** | `<= 1.0e-12` (Exact Zero Skew) |
| **12D Payer Behavioral Skew (`novaris_payer_v1`)** | **`0.000e+00`** | `<= 1.0e-12` (Go Phase 2 Parity) |
| **Shared `@on_demand_feature_view` UDF Skew** | **`0.000e+00`** | One UDF code path train & serve |
| **Point-in-Time Anti-Leakage Check (`t < event_ts`)** | **`True`** | Zero future data leakage |
| **Downstream C++ ONNX Prob Drift (`Train vs Serve`)** | **`0.000e+00`** (`0` flips) | `0` flips across `0.50/0.70/0.90` |
| **Downstream Exact TreeSHAP Drift (`Train vs Serve`)** | **`0.000e+00`** | `<= 1.0e-07` |

---

## 🔍 4. Sample Row-by-Row Parity Verification (`get_historical_features` vs `get_online_features`)

| Transaction ID | Offline `amount_log1p` | Online `amount_log1p` | Offline `V14` | Online `V14` | Offline Risk % | Online Risk % | Decision | Top SHAP | Max Skew |
| :--- | :---: | :---: | :---: | :---: | :---: | :---: | :---: | :---: | :---: |
| `tx-kaggle-row0` | `5.014760` | `5.014760` | `-0.3112` | `-0.3112` | `0.0096%` | `0.0096%` | `CLEARED` | `V14` | **`0.0e+00`** |
| `tx-kaggle-fraud541` | `0.000000` | `0.000000` | `-4.2893` | `-4.2893` | `98.9422%` | `98.9422%` | `DECLINED` | `V14` | **`0.0e+00`** |
| `tx-kaggle-fraud-1` | `6.272877` | `6.272877` | `-1.6920` | `-1.6920` | `62.3337%` | `62.3337%` | `CLEARED` | `V14` | **`0.0e+00`** |
| `tx-kaggle-fraud-2` | `5.484506` | `5.484506` | `-1.4701` | `-1.4701` | `49.1413%` | `49.1413%` | `CLEARED` | `V17` | **`0.0e+00`** |
| `tx-kaggle-fraud-3` | `4.094345` | `4.094345` | `-6.7711` | `-6.7711` | `96.5848%` | `96.5848%` | `DECLINED` | `V14` | **`0.0e+00`** |
| `tx-kaggle-fraud-4` | `0.693147` | `0.693147` | `-6.0793` | `-6.0793` | `34.8067%` | `34.8067%` | `CLEARED` | `V14` | **`0.0e+00`** |
| `tx-kaggle-fraud-5` | `0.693147` | `0.693147` | `-10.6912` | `-10.6912` | `98.1310%` | `98.1310%` | `DECLINED` | `V14` | **`0.0e+00`** |
| `tx-kaggle-fraud-6` | `0.693147` | `0.693147` | `-10.7339` | `-10.7339` | `98.6384%` | `98.6384%` | `DECLINED` | `V14` | **`0.0e+00`** |

---

## ⚡ 5. Live FastAPI Serving Latency Using Materialized Feast Features (`N = 100`)

| Serving Telemetry Metric | Measured Value | Target / Budget |
| :--- | :---: | :---: |
| **`GET /ready` Feast Status** | `feast_loaded=True` (`project=novaris_fraud`) | Fail-closed pre-init |
| **Canonical `row0` / `fraud541` HTTP Risk via Feast** | `row0=0.0096%` / `fraud541=98.9422%` | Matches offline training 1:1 |
| **Feast Online SQLite Lookup Mean** | **`0.8861 ms`** (`apply=1109.3ms, materialize=705.5ms`) | Sub-2ms steady lookup |
| **FastAPI E2E (`Feast + ORT + SHAP`) Mean / P99** | **`1.8553 ms`** / **`4.6814 ms`** | **`< 12.0 ms`** (`100.00%`) |

---

<div align="center">

<!-- Bottom Banner -->
<p align="center">
  <img src="../../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

<p align="center">
  <strong>NOVARIS Day 51 Feast Feature Store Report • Maintained by <a href="https://github.com/charan21042005">Tokachichu Sri Charan</a></strong>
</p>

</div>
