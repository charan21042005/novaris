<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# 🧠 NOVARIS • Adaptive Fraud Intelligence Engine (`/services/fraud-ml`)
### Real-Time Streaming Feature Extraction, Vector Scoring & Human Review Triage

<p align="center">
  <img src="https://img.shields.io/badge/Phase_1_Capstone-COMPLETED_(100%25_Verified)-00C853?style=flat-square&logo=checkbox&logoColor=white" alt="Phase 1 Capstone" />
  <img src="https://img.shields.io/badge/Phase_2_Capstone-COMPLETED_(Ready_for_ML)-00E676?style=flat-square&logo=apachekafka&logoColor=white" alt="Phase 2 Capstone" />
  <img src="https://img.shields.io/badge/Phase_3_Capstone-COMPLETED_(10x_Zero_Race)-00E676?style=flat-square&logo=shield&logoColor=white" alt="Phase 3 Capstone" />
  <img src="https://img.shields.io/badge/Phase_4-Day_56_CAPSTONE_COMPLETE_(Fraud_AI_Complete)-00C853?style=flat-square&logo=k6&logoColor=white" alt="Phase 4 Day 56" />
  <img src="https://img.shields.io/badge/Language-Python_3.10+-3776AB?style=flat-square&logo=python&logoColor=white" alt="Python" />
  <img src="https://img.shields.io/badge/Framework-FastStream_+_AsyncIO-00ADD8?style=flat-square&logo=fastapi&logoColor=white" alt="FastStream" />
  <img src="https://img.shields.io/badge/ML_Engine-XGBoost_•_LightGBM-FF6D00?style=flat-square&logo=scikitlearn&logoColor=white" alt="ML" />
  <img src="https://img.shields.io/badge/Inference_SLA-<15ms-00C853?style=flat-square&logo=speedtest&logoColor=white" alt="SLA" />
  <img src="https://img.shields.io/badge/Roadmap-Phase_3_(Weeks_7--8)-7C4DFF?style=flat-square&logo=target&logoColor=white" alt="Roadmap" />
</p>

---

</div>

## 📌 Service Overview

The **Fraud Intelligence Service** operates as a real-time predictive firewall embedded in the transaction stream. For every transaction ingested by the API Gateway, this service computes dynamic behavioral features, evaluates risk using gradient-boosted decision tree ensembles, and issues verdicts before settlement finality.

### Core Architectural Responsibilities:
1. **Sub-15ms Real-Time Inference Budget:**
   * High-speed vectorized scoring allowing transactions to be triaged without exceeding the platform's sub-40ms P99 latency SLA.
2. **Dynamic Sliding-Window Features:**
   * Aggregates rolling features from Redis and PostgreSQL: 1-hour transaction velocity, geo-velocity hops (impossible travel speed), and device fingerprint drift.
3. **Point-in-Time Feature Snapshots (Day 5 Schema):**
   * Persists extracted feature vectors into `feature_snapshots.feature_data` using PostgreSQL `JSONB` for offline model re-training and drift analysis.
4. **Human-in-the-Loop Review Triage:**
   * Ambiguous transactions (`0–30 CLEARED`, **`30–70 REVIEW`**, `>= 70 DECLINED` matching Day 5 `migrations/002_fraud_and_features.sql`) automatically route to `fraud_reviews` for compliance analyst evaluation, while scores $\ge 70$ trigger instantaneous pre-settlement declines.

---

## 🌊 Streaming Architecture

```mermaid
flowchart LR
    Kafka["Kafka Topic:<br/>tx.initiated"] -->|"FastStream Consumer"| FeatureStore["Sliding Window Aggregator<br/>(Redis 7)"]
    FeatureStore -->|"Feature Vector"| XGBoost["XGBoost Classifier<br/>Model (.onnx / .json)"]
    XGBoost --> Verdict{"Risk Score"}

    Verdict -->|"Score < 30 (Low)"| Allow["Approved<br/>(tx.fraud_cleared)"]
    Verdict -->|"30 <= Score < 70 (Medium)"| Review["Hold for Human Review<br/>(INSERT INTO fraud_reviews)"]
    Verdict -->|"Score >= 70 (High)"| Decline["Immediate Decline<br/>(tx.declined)"]
```

> [!NOTE]
> Database preparation for this service was implemented on **Day 5** via [`migrations/002_fraud_and_features.sql`](../../migrations/002_fraud_and_features.sql). Following **Phase 3 (`Concurrency Safety`)** completion, **Day 43** stands up the live FastAPI ASGI microservice scaffold below; Days 44–56 layer in Kaggle EDA, Redis/Feast feature parity, XGBoost $\to$ `.onnx` `<12ms` inference, TreeSHAP, and Go Circuit Breaker integration.

---

## 🛠️ Day 43 Service Architecture & Local Quickstart (`FastAPI Basics`)

```text
services/fraud-ml/
├── app/                 # Core FastAPI runtime & Day 44 EDA pipeline (see app/README.md)
│   ├── __init__.py      # Package metadata
│   ├── config.py        # Pydantic BaseSettings (`NOVARIS_FRAUD_ML_*` env bindings)
│   ├── schemas.py       # Strict Pydantic v2 contracts (`FraudScoreRequest`/`Response` matching Go)
│   ├── main.py          # FastAPI `create_app()`, `_lifespan` hook, telemetry headers & routes
│   ├── eda.py           # Day 44 Kaggle schema loader, <1% imbalance proof, PR-AUC & feature separation
│   ├── cli_eda.py       # CLI runner (`python -m app.cli_eda`) exporting JSON & Markdown EDA reports
│   ├── features.py      # Day 45 Feast contract, Haversine geo-hop & offline=online transforms
│   ├── feature_store.py # Phase 2 <-> Phase 4 Redis ZSET velocity, entity & geo anchor wiring
│   ├── cli_features.py  # CLI verifying Training-Serving parity & exporting Day 45 feature manifest
│   ├── train_baseline.py# Day 46 XGBoost baseline training, threshold sweep & `.json` serializer
│   ├── cli_train.py     # CLI runner (`python -m app.cli_train`) recording Day 46 PR-AUC/Recall/FP
│   ├── onnx_export.py   # Day 47 XGBoost -> .onnx compiler, C++ ORT session loader & parity auditor
│   ├── cli_onnx.py      # CLI runner (`python -m app.cli_onnx`) proving <= 1e-5 drift & 605x speedup
│   ├── onnx_serving.py  # Day 48 pre-warmed zero-XGBoost C++ ORT serving engine & latency tracker
│   ├── cli_serve_bench.py# Day 48 HTTP + ORT latency profiler & SLA compliance reporter
│   ├── week7_audit.py   # Day 49 6-stage Week 7 Stability & Spaced Recall auditor (`W7-AUD-01..06`)
│   ├── cli_week7_audit.py# Day 49 CLI certifier exporting Week 7 JSON + Markdown scorecards
│   ├── shap_explainer.py# Day 50 zero-training Lundberg O(T*L*D^2) TreeSHAP engine & stub explainer
│   ├── cli_shap.py      # Day 50 offline parity vs `shap.TreeExplainer` + `xgb pred_contribs` certifier
│   ├── feast_store.py   # Day 51 canonical Feast bridge, cached SQLite lookup & zero-skew auditor
│   ├── cli_feast.py     # Day 51 4-stage Feast offline=online & SLA certifier (`D51-REPO-01..HTTP-04`)
│   ├── kafka_bridge.py  # Day 52 zero-trainer-import Kafka Enriched -> ONNX+SHAP+Feast router & Murmur2 matcher
│   ├── cli_kafka.py     # Day 52 4-stage Kafka bridge certifier (`D52-PY-01..04`) exporting metrics & report
│   ├── rule_fallback.py # Day 53 zero-trainer deterministic multi-factor fallback engine mirroring Go `fallback_rules.go`
│   ├── cli_circuit_breaker.py # Day 53 4-stage CircuitBreaker, fault-injection & parity certifier (`D53-PY-01..04`)
│   ├── score_bands.py   # Day 54 pure-stdlib Blueprint `0-30 / 30-70 / 70-100` score band classifier (`0` AST leaks)
│   ├── threshold_tuning.py # Day 54 offline `sklearn` Precision-Recall curve, EV & `0`-flip ONNX calibration engine
│   ├── cli_thresholds.py# Day 54 4-gate threshold calibration certifier (`D54-CAL-01..04`) -> JSON + MD
│   ├── benchmark_load.py# Day 55 Little's Law, Kingman VUT & multi-concurrency (`c=1..32`) ASGI sweep engine
│   ├── cli_load_bench.py# Day 55 4-gate Load & Latency certifier (`D55-LOAD-01..04`) -> JSON + MD
│   ├── phase4_capstone.py# Day 56 6-gate Phase 4 Capstone Master Auditor (`P4-CAP-01..06`) + Styled MD
│   ├── cli_phase4_capstone.py# Day 56 Phase 4 Sign-Off CLI (`python -m app.cli_phase4_capstone`)
│   └── README.md        # Package index & architecture documentation
├── feature_repo/        # Canonical Day 51 Feast Repository (`feature_store.yaml`, `features_definition.py`)
├── models/              # Serialized XGBoost / ONNX model binaries & schema sidecars (see models/README.md)
│   ├── xgb_fraud_baseline_v1.json
│   ├── xgb_fraud_baseline_v1.meta.json
│   ├── xgb_fraud_baseline_v1.onnx
│   ├── xgb_fraud_baseline_v1.onnx.meta.json
│   └── README.md
├── notebooks/           # Clean human-style Jupyter walkthroughs (see notebooks/README.md)
│   ├── day44_fraud_eda.ipynb
│   ├── day45_feature_engineering.ipynb
│   ├── day46_xgboost_baseline.ipynb
│   ├── day47_onnx_export_parity.ipynb
│   ├── day48_onnx_http_serving.ipynb
│   ├── day49_week7_review_stability.ipynb
│   ├── day50_shap_explainability.ipynb
│   ├── day51_feast_feature_store.ipynb
│   ├── day52_kafka_integration.ipynb
│   ├── day53_circuit_breaker_wiring.ipynb
│   ├── day54_threshold_tuning.ipynb
│   ├── day55_load_latency_benchmark.ipynb
│   ├── day56_phase4_capstone.ipynb
│   └── README.md
├── reports/             # Generated reproducible ML & EDA evidence (see reports/README.md)
│   ├── day44_eda_summary.json
│   ├── day44_eda_report.md
│   ├── day45_feature_manifest.json
│   ├── day45_feature_report.md
│   ├── day46_xgb_baseline_metrics.json
│   ├── day46_xgb_baseline_report.md
│   ├── day47_onnx_parity_metrics.json
│   ├── day47_onnx_parity_report.md
│   ├── day48_onnx_serving_metrics.json
│   ├── day48_onnx_serving_report.md
│   ├── day49_week7_audit_metrics.json
│   ├── day49_week7_audit_report.md
│   ├── day50_shap_metrics.json
│   ├── day50_shap_report.md
│   ├── day51_feast_metrics.json
│   ├── day51_feast_report.md
│   ├── day52_kafka_metrics.json
│   ├── day52_kafka_report.md
│   ├── day53_circuit_breaker_metrics.json
│   ├── day53_circuit_breaker_report.md
│   ├── day54_threshold_metrics.json
│   ├── day54_threshold_report.md
│   ├── day55_load_benchmark_metrics.json
│   ├── day55_load_benchmark_report.md
│   ├── phase4_capstone_metrics.json
│   ├── phase4_capstone_report.md
│   └── README.md        # Telemetry & analysis reports directory index
├── tests/               # Automated pytest harness (see tests/README.md)
│   ├── __init__.py
│   ├── test_day43_app.py        # Automated pytest + TestClient route, lifespan & 422 validation checks
│   ├── test_day44_eda.py        # Kaggle schema, <1% imbalance, Accuracy Paradox & artifact checks
│   ├── test_day45_features.py   # Feast SHA-256 parity, Redis ZSET eviction, Haversine & fallback checks
│   ├── test_day46_xgb_baseline.py # XGBClassifier baseline metrics, weight parity & JSON/MD export checks
│   ├── test_day47_onnx.py       # `.onnx` compilation, Protobuf check, <= 1e-5 parity & ORT standalone checks
│   ├── test_day48_serving.py    # FastAPI `_lifespan` ORT warm-up, SHA-256 lock, `/v1/metrics/latency` & `<12ms` SLA
│   ├── test_day49_week7_audit.py# Week 7 6-stage retro gate, AST zero-training guard & ONNX parity re-run
│   ├── test_day50_shap.py       # Exact TreeSHAP additivity, `<= 1e-5` ref parity, `/v1/explain` & `<12ms` SLA
│   ├── test_day51_feast.py      # Feast `apply`/`materialize`, `0.0` skew, PIT anti-leak, ORT/SHAP identity & HTTP `<12ms` SLA
│   ├── test_day52_kafka.py      # AST isolation, Murmur2 affinity, `EnrichedTransactionEvent` projection & Kafka bridge tests
│   ├── test_day53_circuit_breaker.py # AST isolation, `/v1/fault/mode` (`503` + latency stall), Go rule parity & CLI audit tests
│   ├── test_day54_thresholds.py # AST check (`score_bands.py`), `0-30/30-70/70-100` boundaries, `/v1/thresholds/*` & CLI tests
│   ├── test_day55_load_bench.py # Queueing math (`Little`/`Kingman`), Pure ASGI headers, `c=1..16` sweeps & k6 digest tests
│   ├── test_day56_phase4_capstone.py # Phase 4 Capstone (`P4-CAP-01..06`), retro notes & styled MD/JSON CLI checks
│   └── README.md        # Automated pytest suite index & execution guide
├── Dockerfile           # Unprivileged python:3.11-slim container with `/healthz` HEALTHCHECK
├── pyproject.toml       # Pytest discovery & project metadata
└── requirements.txt     # FastAPI, Uvicorn, Pydantic, pytest, pandas, sklearn, redis, xgboost, onnx, onnxruntime, feast, pyarrow
```

> 📂 **Subfolder Documentation:** [`app/README.md`](./app/README.md) (FastAPI Core, Schemas, EDA, Feast & Training) • [`feature_repo/README.md`](./feature_repo/README.md) (Canonical Feast Repository & [`data/README.md`](./feature_repo/data/README.md)) • [`data/README.md`](./data/README.md) (Kaggle Raw CSV Staging) • [`models/README.md`](./models/README.md) (Serialized Models) • [`notebooks/README.md`](./notebooks/README.md) (Interactive Jupyter Walkthroughs) • [`reports/README.md`](./reports/README.md) (Generated JSON/MD Artifacts) • [`tests/README.md`](./tests/README.md) (`pytest` & `TestClient` Suite)

### Exposed Endpoints (`Day 43`)
| Method & Path | Purpose | Expected Response |
| :--- | :--- | :--- |
| `GET /` | Service discovery & active Phase 4 route listing | `200 OK` (`service`, `model_mode`, `routes`) |
| `GET /healthz` | Container / Kubernetes liveness probe + uptime | `200 OK` (`status: "ok"`) |
| `GET /ready` | Lifespan readiness gate (`503` pre-init, `200` ready) | `200 OK` (`ready: true`, `sla_budget_ms: 12.0`) |
| `POST /v1/score` | Validated risk scoring + synchronous top-K TreeSHAP factors (`ml-onnx-model`) | `200 OK` (`CLEARED` / `REVIEW` / `DECLINED`, `explanation_factors`, `inference_ms`) or `422` |
| `POST /v1/kafka/score-enriched` | Day 52 Kafka `EnrichedTransactionEvent` scorer resolving decision topic + Murmur2 partition | `200 OK` (`target_topic`, `kafka_partition`, `risk_score`, `decision`) or `422` |
| `POST /v1/explain` | Deep-dive 37-feature game-theoretic TreeSHAP explanation audit endpoint | `200 OK` (`all_shap_values`, `top_factors`, `shap_additivity_error`) |
| `GET /v1/feast/status` | Day 51 Feast project, store types, SHA-256 contract & registered FeatureServices | `200 OK` (`feast_loaded: true`, `feast_project: "novaris_fraud"`) |
| `POST /v1/feast/online-features` | Live inspection of 37D Kaggle + 12D Payer + 7D `@on_demand_feature_view` online values | `200 OK` (`kaggle_37d_vector`, `payer_12d_features`, `ondemand_7d_features`) |
| `GET /v1/metrics/latency` | Live recorded ONNX HTTP serving latency percentiles & SLA compliance | `200 OK` (`P50/P95/P99`, `sla_compliance_rate`) |
| `GET /v1/fault/status` | Day 53 active simulated-failure mode & chaos counter telemetry | `200 OK` (`mode`, `triggered_503_count`, `triggered_timeout_count`) |
| `POST /v1/fault/mode` | Day 53 controlled chaos switch (`healthy` / `error_503` / `latency_timeout`) for Go breaker tests | `200 OK` (`FaultModeResponse`) |
| `POST /v1/fallback/score` | Day 53 Go <-> Python multi-factor deterministic rule fallback parity audit | `200 OK` (`source: "rule-fallback"`, `triggered_rules`) |
| `GET /v1/thresholds/spec` | Day 54 live Blueprint `0-30 / 30-70 / 70-100` specification & Kafka band routes | `200 OK` (`spec_id: "novaris-blueprint-0-30-70-100"`, `matches_blueprint: true`) |
| `POST /v1/thresholds/evaluate` | Day 54 boundary evaluator mapping continuous `[0..100]` score or `[0..1]` prob to band | `200 OK` (`CLEARED` / `REVIEW` / `DECLINED`) or `422` |
| `GET /docs` | Interactive Swagger UI auto-generated by FastAPI + Pydantic | Interactive OpenAPI 3.1 HTML |

```powershell
# Verify full 5-stage Day 56 Phase 4 Capstone CI pipeline (Go + k6 + cmd/phase4audit + 71 Pytest + 13 Notebooks):
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\capstone\run_day56_phase4_capstone.ps1
```

---

<div align="center">

<!-- Bottom Banner -->
<p align="center">
  <img src="../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

### 🎓 NOVARIS Adaptive Fraud Intelligence
*Real-Time Predictive Risk Scoring & Compliance Automation*

</div>
