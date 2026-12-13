<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# 🏛️ ADR-0017: Week 7 Fraud AI Review, Class-Imbalance Critique, Python-vs-ONNX Serving Rationale & Week 8 Circuit-Breaker Readiness

<p align="center">
  <img src="https://img.shields.io/badge/ADR-0017_(Accepted)-00E676?style=flat-square&logo=markdown&logoColor=white" alt="ADR-0017 Accepted" />
  <img src="https://img.shields.io/badge/Milestone-Day_49_of_84_(Week_7_Buffer_%26_Review)-00E5FF?style=flat-square&logo=target&logoColor=white" alt="Day 49" />
  <img src="https://img.shields.io/badge/Phase-4_of_6:_Fraud_AI_Engine-7C4DFF?style=flat-square&logo=python&logoColor=white" alt="Phase 4" />
  <img src="https://img.shields.io/badge/Audit_Stages-6%2F6_VERIFIED-00E676?style=flat-square&logo=checkbox&logoColor=white" alt="6/6 Audit Stages" />
  <img src="https://img.shields.io/badge/ONNX_Parity-3.58e--07_(0_Flips_%40_0.50%2F0.70%2F0.90)-00C853?style=flat-square&logo=onnx&logoColor=white" alt="Zero Flips" />
  <img src="https://img.shields.io/badge/Pytest_Suite-37%2F37_PASSED-00E676?style=flat-square&logo=pytest&logoColor=white" alt="Pytest 37/37" />
  <img src="https://img.shields.io/badge/Outcome-Model_%2B_serving_path_stable-00C853?style=flat-square&logo=checkmarx&logoColor=white" alt="Outcome" />
</p>

---

</div>

> **Date:** `2026-12-08` (Verified & Re-Sealed `2026-12-13`) | **Status:** `Accepted`  
> **Phase / Milestone:** Phase 4 — Real-Time Adaptive Fraud AI Engine (`Day 49: Buffer & Review — Week 7 Retrospective`)  
> **Authors:** NOVARIS Core & Fraud ML Engineering  
> **Curriculum Mapping:** `Phase 4, Week 7, Day 49` — *Topics: FastAPI, EDA, feature engineering, XGBoost baseline, ONNX export + From memory: Class-imbalance & accuracy fallacy + Explain: Why ONNX vs Python serving + Do: Re-run ONNX vs original comparison*  
> **Outcome Certified:** **`Model + serving path stable`** (`DAY_49_WEEK7_AUDIT_VERIFIED`)

---

## 1. Context & Purpose of the Week 7 Fraud AI Review

Across **Days 43 through 48 (`Week 7` of the 84-Day NOVARIS Curriculum)**, NOVARIS constructed an end-to-end fraud intelligence pipeline inside [`services/fraud-ml`](../../services/fraud-ml/README.md):

1. **Day 43 (`FastAPI Service Setup`):** ASGI service scaffold, Rust-backed Pydantic v2 HTTP contracts, `_lifespan` readiness gate, and correlation telemetry headers (`X-Request-ID`, `X-Process-Time-Ms`).
2. **Day 44 (`Fraud Dataset & Production EDA`):** Empirical audit of Kaggle `creditcard.csv` (`284,807` swipes, `492` frauds = `0.1727%`, `577.9 : 1` skew), Accuracy Paradox proof, and standardized feature separation ranking (`Cohen's d`).
3. **Day 45 (`Feature Engineering & Feast/Redis Parity`):** Deterministic `feast-novaris-v1.0` contract (`37` canonical features + `12` Redis online signals), `schema_sha256` (`e4daf486...`), `amount_log1p`, cyclical timestamps, Haversine geo-hops, and Phase 2 `ZSET` compatibility with `0.0` offline/online skew.
4. **Day 46 (`XGBoost Baseline`):** Deduplicated `70/30` stratified baseline (`283,726 -> 198,608 / 85,118`), collapsing Linear Regression false positives from `2,255 -> 8` (`Precision = 0.9339`, `Recall = 0.7958`, `PR-AUC = 0.8452`) and establishing `ADR-0011` thresholds (`CLEARED < 70`, `REVIEW 70–89`, `DECLINED >= 90`).
5. **Day 47 (`ONNX Export & Numerical Parity`):** Compiled `xgb_fraud_baseline_v1.json` (`259,998 B`) into `xgb_fraud_baseline_v1.onnx` (`115,993 B`, `2.24x` smaller), verified `max |p_ort - p_xgb| = 3.576e-7 <= 1e-5` across all `85,118` holdout rows with `0` boundary flips.
6. **Day 48 (`Live ONNX Runtime HTTP Serving`):** Wired pre-warmed C++ `onnxruntime` into FastAPI `_lifespan` with fail-closed SHA-256 + `schema_sha256` boot gates, `xgboost` completely excluded from HTTP RAM (`'xgboost' in sys.modules == False`), and `100.00%` `< 12.0 ms` SLA compliance across `514` live Uvicorn TCP calls (`ORT P99 = 0.3402 ms`, `Server P99 = 0.4120 ms`).

Before attaching **Week 8's Go Circuit Breaker live bridge (`Day 50`), TreeSHAP explainability (`Day 51`), and Kafka `novaris.tx.enriched` streaming triage (`Days 52–56`)**, Day 49 freezes and certifies that every mathematical invariant, model serialization bridge, and serving SLA holds reproducibly without hidden drift.

---

## 2. Curriculum Spaced Recall & First-Principles Architectural Rationale

### 2.1 From Memory — The Class-Imbalance Problem & Why Accuracy Alone Lies

Financial payment streams exhibit extreme class asymmetry: on `creditcard.csv`, **`284,315` (`99.8273%`)** swipes are legitimate and only **`492` (`0.1727%`)** are fraudulent (`577.88 : 1` skew).

* **Why Raw Accuracy Fails (`The Accuracy Paradox`):**
  $$\text{Accuracy} = \frac{TP + TN}{TP + TN + FP + FN}$$
  Because `TN` dominates the numerator (`99.83%`), a trivial constant classifier `f(x) = 0` (`DummyClassifier`) records **`99.83%` Accuracy** on the `85,118`-row holdout set while achieving **`0.0000` Recall** and **`0.0017` PR-AUC** — catching **zero** real fraudsters (`0 / 142` frauds missed)!
* **Asymmetric Financial Cost:**
  * A False Negative (`FN`) incurs the direct transaction principal loss plus chargeback dispute penalties (`$15–$50+`) and network fraud-rate fines.
  * A False Positive (`FP`) declines an honest customer (`insult rate`), risking permanent customer churn (`Linear LogisticRegression` triggered `2,255` false declines vs `XGBoost`'s `8`!).
* **NOVARIS Production Metric Mandate:** All Phase 4 gating evaluates **Precision-Recall AUC (`PR-AUC`)**, **Precision (`TP / (TP + FP)`)**, **Recall (`TP / (TP + FN)`)**, calibrated `F1`, and exact threshold operating costs (`CLEARED / REVIEW / DECLINED`).

### 2.2 Explain — Why Models Are Exported to ONNX Instead of Served Directly From Python

| Serving Dimension | Serving `XGBClassifier` Directly in Python | Serving `.onnx` via C++ `onnxruntime` (NOVARIS Choice) |
| :--- | :--- | :--- |
| **Runtime Binary Weight** | Bundles `xgboost` + `scipy` + `scikit-learn` + `pandas` wheels (`~300+ MB`), bloating container pulls & cold starts | Only `onnxruntime` C++ engine + FastAPI (`'xgboost' in sys.modules == False` AST-verified!) |
| **Single-Row Inference Overhead** | Constructs `pandas.DataFrame` metadata & Python column validators per request (`4.78–32.55 ms` 1-row mean) | Feeds flat contiguous `float32[1, 37]` buffer straight into fused C++ `TreeEnsembleClassifier` (`0.0168–0.0537 ms`, **`283.7x` faster** on Day 49 audit) |
| **Disk Footprint & Artifact Integrity** | `xgb_fraud_baseline_v1.json` = `259,998 B` text JSON tree dumps | `xgb_fraud_baseline_v1.onnx` = `115,993 B` (**`2.24x` smaller** binary Protobuf) locked by SHA-256 + `schema_sha256` at `_lifespan` boot |
| **Cross-Language Portability** | Tightly bound to matching Python minor version & `xgboost` package release | Standard IR v8 / `ai.onnx.ml` v3 format runnable cleanly in Go/Rust/C++/Python sidecars |
| **TreeSHAP Separation (`Day 51` Strategy)** | Mixing training/SHAP graphs inside hot-path Pods risks >12ms blocking | Keep fast `.onnx` on synchronous `< 12ms` pre-auth path; invoke Python `XGBClassifier` + `TreeSHAP` strictly for `REVIEW`/`DECLINED` compliance explanations or async audit! |

### 2.3 Do — Re-Running Original XGBoost vs ONNX & Live HTTP Comparison

Day 49 automates the side-by-side comparison via [`app/week7_audit.py`](../../services/fraud-ml/app/week7_audit.py) (`W7-AUD-05` & `W7-AUD-06`) across ALL **`85,118`** unseen holdout swipes:
* **Max Absolute Probability Drift:** `3.576278687e-07` (**`28x` safer** than the `1.0e-5` CI acceptance bound; `mean = 3.057e-08`, `P99 = 7.282e-08`).
* **Policy Tier Stability Across ALL `ADR-0011` Thresholds:** **`0` flips** at `0.50`, **`0` flips** at `0.70` (`REVIEW`), and **`0` flips** at `0.90` (`DECLINED`).
* **Offline-to-HTTP Equivalence:** Live `POST /v1/score` on real holdout `row0` (`0.0085`) matches offline `predict_proba_onnx * 100` (`0.0085`) with **`0.0` drift** (`P99 ORT = 0.1872 ms`, `Server P99 = 0.2459 ms`, **`100.00%` SLA compliance**).

---

## 3. Decision & Architectural Commitments Heading Into Week 8 (`Days 50–56`)

1. **Freeze Week 7 Schema & Model Baselines (`v1`):** `feast-novaris-v1.0` (`37` columns, `schema_sha256 = e4daf486...`), `xgb_fraud_baseline_v1.json`, and `xgb_fraud_baseline_v1.onnx` (`onnx_model_sha256 = fde72529...`) remain locked baselines throughout Day 50 circuit-breaker wiring.
2. **Maintain Zero-`xgboost` Serving Path Isolation:** Automated AST tests (`test_day49_serving_ast_excludes_training_libraries`) enforce that `app/main.py` and `app/onnx_serving.py` never import `xgboost`, `lightgbm`, `catboost`, or `sklearn`.
3. **Preserve `XGBClassifier` Feature Names for Day 51 TreeSHAP:** Day 47's non-mutating clone compiler guarantees `xgb_fraud_baseline_v1.json` retains full human-readable names (`V1..V28`, `amount_log1p`, `hour_sin`, etc.) so Day 51's `shap.TreeExplainer` emits clear analyst reasons without touching `.onnx`.
4. **Go `ResilientFraudScorer` Integration Contract (`Day 50` Ready):** Go `services/gateway/internal/resilience` (`6/6` tests green) calls `POST /v1/score` cleanly with `{transaction_id, account_id, amount_cents, velocity_5m, velocity_1h, device_trust}` inside a `<= 15 ms` timeout, tripping open smoothly into deterministic local rules if `services/fraud-ml` restarts or stalls.

---

## 4. Consequences & Verification Invariants

* **Positive Consequences:** Eliminates hidden model/serving drift before distributed Week 8 wiring; certifies reproducible `< 0.5 ms` P99 HTTP inference with automated `6/6`-stage regression tooling (`verify_day49_week7.{ps1,sh}`).
* **Trade-Offs Accepted:** Gateway-only requests lacking `V1..V28` rely on Day 48's empirical `Cohen's d` behavioral projection until Day 52 connects full Kafka/Redis feature snapshots end-to-end.
* **Non-Negotiable CI Gate:** Any future change to `services/fraud-ml` MUST keep all **`37/37`** `pytest` cases, `6/6` `cli_week7_audit` stages, `0`-error notebook outputs, and Go `internal/resilience` tests green.

---

<div align="center">

<!-- Bottom Banner -->
<p align="center">
  <img src="../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

<p align="center">
  <strong>NOVARIS Architecture Decision Record • ADR-0017 (Week 7 Fraud AI Review & Stability Sign-Off) • Maintained by <a href="https://github.com/charan21042005">Tokachichu Sri Charan</a></strong>
</p>

</div>
