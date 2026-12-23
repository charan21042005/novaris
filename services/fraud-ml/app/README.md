<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# ⚙️ NOVARIS Fraud AI Application Core (`/services/fraud-ml/app`)
### Typed FastAPI ASGI Runtime, Rust-Backed Pydantic v2 Contracts, Environment Configuration & Lifespan Readiness Probes (Day 43+)

<p align="center">
  <img src="https://img.shields.io/badge/Phase_1_Capstone-COMPLETED_(100%25_Verified)-00C853?style=flat-square&logo=checkbox&logoColor=white" alt="Phase 1 Capstone" />
  <img src="https://img.shields.io/badge/Phase_2_Capstone-COMPLETED_(100%25_Verified)-00E676?style=flat-square&logo=apachekafka&logoColor=white" alt="Phase 2 Capstone" />
  <img src="https://img.shields.io/badge/Phase_3_Capstone-COMPLETED_(10x_Zero_Race)-00E676?style=flat-square&logo=shield&logoColor=white" alt="Phase 3 Capstone" />
  <img src="https://img.shields.io/badge/Phase_4-Day_56_CAPSTONE_COMPLETE_(0.3.0--day56)-00C853?style=flat-square&logo=k6&logoColor=white" alt="Phase 4 Day 56" />
  <img src="https://img.shields.io/badge/Package-services%2Ffraud--ml%2Fapp-3776AB?style=flat-square&logo=python&logoColor=white" alt="Package" />
  <img src="https://img.shields.io/badge/Contracts-Go_CircuitBreaker_Parity-FF6D00?style=flat-square&logo=pydantic&logoColor=white" alt="Go Parity" />
  <img src="https://img.shields.io/badge/Target-Sub--12ms_ONNX_Inference-00C853?style=flat-square&logo=speedtest&logoColor=white" alt="SLA" />
</p>

---

</div>

## 📌 Package Overview

The [`services/fraud-ml/app`](../README.md) package houses the core runtime code of NOVARIS's **Phase 4 Real-Time Adaptive Fraud Intelligence Engine**. Every incoming scoring request traverses this isolated ASGI core, validating JSON payloads cleanly in Rust (`pydantic-core`), tracking per-request correlation IDs & nanosecond execution timing, and issuing deterministic `CLEARED` / `REVIEW` / `DECLINED` risk verdicts aligned cleanly with Go's Phase 3 `ResilientFraudScorer` Circuit Breaker ([`services/gateway/internal/resilience/fraud_scorer.go`](../../gateway/internal/resilience/fraud_scorer.go)).

```mermaid
flowchart LR
    Uvicorn["Uvicorn ASGI (:8090)"] --> MW["attach_telemetry_headers()\nX-Request-ID + X-Process-Time-Ms"]
    MW --> Routes{"FastAPI App (main.py)"}
    Routes -->|"GET /"| R1["RootServiceInfoResponse"]
    Routes -->|"GET /healthz"| R2["HealthResponse (Liveness)"]
    Routes -->|"GET /ready"| R3["ReadyResponse (503 pre-_lifespan -> 200)"]
    Routes -->|"POST /v1/score"| Val["FraudScoreRequest (schemas.py)"]
    Val --> Config["Settings (config.py)"]
    Config --> Score["compute_day43_stub_score()\n-> ONNX InferenceSession (Day 48)"]
```

---

## 📂 Inner Module Architecture & Symbol Reference

| File | Responsibility | Key Public Symbols & Invariants | Link |
| :--- | :--- | :--- | :---: |
| **`__init__.py`** | Package identity & semantic milestone version marker | `__version__ = "0.3.0-day56"` | [`__init__.py`](./__init__.py) |
| **`config.py`** | Immutable 12-Factor environment configuration (`NOVARIS_FRAUD_ML_*` + `.env`) | `Settings(BaseSettings)` (`frozen=True`), `get_settings()` (`@lru_cache(maxsize=1)`), TCP bounds `1..65535`, `inference_sla_ms=12.0` | [`config.py`](./config.py) |
| **`schemas.py`** | Go-parity Pydantic v2 request/response contracts & validation rules | `FraudDecision` (`CLEARED` / `REVIEW` / `DECLINED`), `FraudScoreRequest` (`amount_cents > 0`, non-blank IDs), `FraudScoreResponse`, `HealthResponse`, `ReadyResponse`, `RootServiceInfoResponse` | [`schemas.py`](./schemas.py) |
| **`main.py`** | FastAPI ASGI factory, lifespan readiness hook, telemetry middleware & endpoints | `create_app(custom_settings=None)`, `_lifespan(app)`, `attach_telemetry_headers`, `compute_day43_stub_score`, module `app` | [`main.py`](./main.py) |
| **`eda.py`** | Day 44 Kaggle fraud dataset loader, `< 1%` imbalance proof, Accuracy Paradox evaluation (`Dummy` vs `LogisticRegression`), & feature separation profiler | `load_fraud_dataset`, `generate_synthetic_kaggle_sample`, `validate_kaggle_schema`, `analyze_class_imbalance`, `analyze_amount_and_time`, `rank_discriminating_features`, `prove_accuracy_paradox`, `run_full_eda`, `write_eda_artifacts` | [`eda.py`](./eda.py) |
| **`cli_eda.py`** | Command-line runner executing full Day 44 EDA & emitting JSON/Markdown artifacts | `build_arg_parser()`, `main()` (`python -m app.cli_eda [--csv ...] [--json]`) | [`cli_eda.py`](./cli_eda.py) |
| **`features.py`** | Day 45 finalized Feast-parity feature definitions (`37` Kaggle + `12` Redis signals), SHA-256 `schema_fingerprint()`, Haversine geo-hop math, Go ZSET parser, & offline=online transforms | `FEATURE_STORE_VERSION`, `FINALIZED_FEAST_VIEWS`, `haversine_distance_km`, `compute_geo_hop_signals`, `engineer_tabular_features_batch`, `engineer_tabular_feature_row`, `verify_offline_online_parity`, `compute_online_feature_vector` | [`features.py`](./features.py) |
| **`feature_store.py`** | Phase 2 <-> Phase 4 Redis Online Feature Store wiring (`novaris:velocity:*`, `novaris:entity:*`, `novaris:geo:*`), virtual-clock `InMemoryRedisBackend`, `LiveRedisBackend`, & fallback safety | `NovarisOnlineFeatureStore`, `InMemoryRedisBackend`, `LiveRedisBackend`, `create_redis_backend`, `OnlineEntityKeys`, `VelocityWindowSummary` | [`feature_store.py`](./feature_store.py) |
| **`cli_features.py`** | CLI verifying Training-Serving parity (`max_abs_diff = 0.0`) & exporting Day 45 feature manifest + report | `run_feature_pipeline()`, `main()` (`python -m app.cli_features [--csv ...] [--json]`) | [`cli_features.py`](./cli_features.py) |
| **`train_baseline.py`** | Day 46 non-linear `XGBClassifier` (`spw=1.0` & `spw=599.0`), threshold sweep (`0.20..0.90`), gain ranking & `.json` model serialization | `train_and_evaluate_xgb_baseline`, `evaluate_threshold_sweep`, `save_xgb_baseline_model`, `load_xgb_baseline_model`, `XGBoostBaselineReport` | [`train_baseline.py`](./train_baseline.py) |
| **`cli_train.py`** | CLI runner training Day 46 XGBoost baseline & exporting JSON/Markdown benchmark artifacts | `build_arg_parser()`, `write_baseline_artifacts`, `render_baseline_report_markdown`, `main()` (`python -m app.cli_train`) | [`cli_train.py`](./cli_train.py) |
| **`onnx_export.py`** | Day 47 deterministic `XGBClassifier` $\to$ `.onnx` compiler (`onnxmltools`), `onnx.checker` validator, C++ `onnxruntime` loader & numerical parity auditor | `convert_xgb_to_onnx_model`, `save_onnx_artifact`, `load_onnx_session`, `predict_proba_onnx`, `verify_xgb_vs_onnx_parity`, `export_and_verify_day47_onnx` | [`onnx_export.py`](./onnx_export.py) |
| **`cli_onnx.py`** | CLI runner compiling `.onnx`, proving `<= 1e-5` holdout parity outside Python XGBoost & writing styled Markdown + JSON reports | `build_arg_parser()`, `write_onnx_artifacts`, `render_onnx_parity_markdown`, `main()` (`python -m app.cli_onnx`) | [`cli_onnx.py`](./cli_onnx.py) |
| **`onnx_serving.py`** | Day 48 pre-warmed C++ ONNX serving engine (`0` `xgboost` imports), SHA-256 tamper gate & lock-safe percentile recorder | `LoadedOnnxEngine`, `LatencyMetricsTracker`, `load_verified_onnx_engine`, `build_onnx_feature_tensor`, `score_request_via_onnx` | [`onnx_serving.py`](./onnx_serving.py) |
| **`cli_serve_bench.py`** | Day 48 HTTP + C++ ORT latency profiler benchmarking `N` keep-alive requests & exporting JSON/Markdown reports | `ServingLatencyReport`, `run_serving_benchmark`, `render_serving_latency_markdown`, `write_serving_artifacts`, `main()` | [`cli_serve_bench.py`](./cli_serve_bench.py) |
| **`week7_audit.py`** | Day 49 6-stage Week 7 Stability & Spaced Recall auditor (`W7-AUD-01..06`), static AST zero-training scanner & ONNX parity re-run across `0.50/0.70/0.90` | `AuditStageResult`, `Week7AuditReport`, `audit_serving_ast_excludes_training_imports`, `run_week7_audit`, `render_week7_audit_markdown`, `write_week7_audit_artifacts` | [`week7_audit.py`](./week7_audit.py) |
| **`cli_week7_audit.py`** | Day 49 CLI certifier executing all 6 Week 7 audit gates & persisting styled JSON/Markdown scorecard reports | `build_arg_parser()`, `main()` (`python -m app.cli_week7_audit [--requests 150] [--json]`) | [`cli_week7_audit.py`](./cli_week7_audit.py) |
| **`shap_explainer.py`** | Day 50 pre-warmed zero-training-import Lundberg iterative `TreePathDependent` SHAP (`O(T*L*D^2)`), IEEE-754 `float32` split alignment, label mapper & stub explainer | `FEATURE_HUMAN_LABELS`, `LoadedShapEngine`, `ComputedShapExplanation`, `load_verified_shap_engine`, `compute_shap_explanation`, `explain_day43_stub_request` | [`shap_explainer.py`](./shap_explainer.py) |
| **`cli_shap.py`** | Day 50 offline & HTTP SHAP certifier comparing runtime attributions vs `shap.TreeExplainer` + `xgb pred_contribs` (`<= 2.75e-6`), global rankings & `<12ms` SLA | `ShapStageResult`, `Day50ShapReport`, `run_day50_shap_certification`, `write_day50_shap_artifacts`, `main()` (`python -m app.cli_shap`) | [`cli_shap.py`](./cli_shap.py) |
| **`feast_store.py`** | Day 51 canonical Feast runtime bridge: Parquet snapshots, `apply()` + `materialize()`, startup pre-cached `FeastRuntimeHandle`, sub-1ms SQLite lookup & 5-dim zero-skew verifier | `FeastRuntimeHandle`, `FeastConsistencyAuditResult`, `ensure_feast_runtime_ready`, `sync_and_materialize_feast_repo`, `lookup_kaggle_vector_from_feast_online`, `lookup_payer_vector_from_feast_online`, `compute_ondemand_tabular_via_feast`, `verify_feast_offline_online_consistency` | [`feast_store.py`](./feast_store.py) |
| **`cli_feast.py`** | Day 51 4-stage Feast offline=online & SLA certifier exporting JSON + styled Markdown telemetry reports (`D51-REPO-01..HTTP-04`) | `FeastStageResult`, `Day51FeastReport`, `run_day51_feast_certification`, `write_day51_feast_artifacts`, `main()` (`python -m app.cli_feast`) | [`cli_feast.py`](./cli_feast.py) |
| **`kafka_bridge.py`** | Day 52 zero-trainer-import Kafka bridge translating `EnrichedTransactionEvent` -> ONNX+SHAP+Feast, exact Murmur2 hashing & topic routing | `compute_kafka_murmur2_partition`, `route_decision_to_kafka_topic`, `project_enriched_event_to_score_request`, `build_kafka_scored_event` | [`kafka_bridge.py`](./kafka_bridge.py) |
| **`cli_kafka.py`** | Day 52 4-stage Python Kafka bridge certifier & `< 12ms` SLA telemetry report generator (`D52-PY-01..04`) | `KafkaStageResult`, `Day52KafkaReport`, `run_day52_kafka_certification`, `write_day52_kafka_artifacts`, `main()` (`python -m app.cli_kafka`) | [`cli_kafka.py`](./cli_kafka.py) |
| **`rule_fallback.py`** | Day 53 zero-trainer-import multi-factor deterministic rule fallback engine (`CLEARED`/`REVIEW`/`DECLINED`) & fault-injection controller matching Go `fallback_rules.go` | `RuleFallbackPolicy`, `FaultInjectionState`, `evaluate_fallback_rules`, `build_rule_fallback_score_response` | [`rule_fallback.py`](./rule_fallback.py) |
| **`cli_circuit_breaker.py`** | Day 53 4-stage Circuit Breaker, `/v1/fault/mode` chaos switching, Go rule parity & OPEN fail-fast SLA certifier (`D53-PY-01..04`) | `BreakerStageResult`, `Day53BreakerReport`, `run_day53_circuit_breaker_audit`, `write_day53_reports`, `main()` (`python -m app.cli_circuit_breaker`) | [`cli_circuit_breaker.py`](./cli_circuit_breaker.py) |
| **`score_bands.py`** | Day 54 zero-trainer pure-stdlib `[0,30) CLEARED / [30,70) REVIEW / [70,100] DECLINED` classifier (`0` sklearn/xgb imports) | `BLUEPRINT_SPEC_ID`, `ScoreBandClassification`, `validate_band_bounds`, `is_blueprint_spec`, `classify_score_to_band`, `describe_blueprint_bands` | [`score_bands.py`](./score_bands.py) |
| **`threshold_tuning.py`** | Day 54 offline `scikit-learn` Precision-Recall curve calibration (`PR-AUC=0.8452`), Expected Value & `0`-flip ONNX parity engine | `ThresholdOperatingPoint`, `ThreeBandPartitionStats`, `Day54ThresholdReport`, `evaluate_threshold_point`, `partition_three_blueprint_bands`, `run_day54_threshold_calibration` | [`threshold_tuning.py`](./threshold_tuning.py) |
| **`cli_thresholds.py`** | Day 54 4-gate threshold calibration certifier (`D54-CAL-01..04`) verifying AST cleanliness, holdout PR/EV, & live `/v1/thresholds/*` | `ThresholdGateResult`, `Day54CliBundle`, `run_day54_cli_certification`, `write_day54_reports`, `main()` (`python -m app.cli_thresholds`) | [`cli_thresholds.py`](./cli_thresholds.py) |
| **`benchmark_load.py`** | Day 55 asynchronous multi-concurrency ASGI sweep (`c = 1, 8, 16, 32`), `Little's Law` & `Kingman VUT` queueing kernels, and Grafana `k6` digest parser | `LatencyPercentileSummary`, `ConcurrencyLevelResult`, `K6BaselineDigest`, `compute_littles_law_concurrency`, `compute_kingman_queue_delay_ms`, `run_async_concurrency_sweep`, `load_k6_summary_report` | [`benchmark_load.py`](./benchmark_load.py) |
| **`cli_load_bench.py`** | Day 55 4-gate Load & Latency certifier (`D55-LOAD-01..04`) auditing AST cleanliness, `800`-call `c=1..32` sweep, live `k6` TCP P99 (`9.2388ms`), & `/v1/metrics/latency` | `LoadGateResult`, `Day55BenchmarkBundle`, `run_day55_certification`, `write_day55_artifacts`, `main()` (`python -m app.cli_load_bench`) | [`cli_load_bench.py`](./cli_load_bench.py) |
| **`phase4_capstone.py`** | Day 56 unified 6-gate Phase 4 Capstone Master Auditor (`P4-CAP-01..06`) & styled Markdown renderer certifying `Fraud AI engine complete.` | `Phase4CapstonePillar`, `Phase4CapstoneReport`, `run_phase4_capstone_audit`, `render_phase4_capstone_markdown`, `write_phase4_capstone_artifacts` | [`phase4_capstone.py`](./phase4_capstone.py) |
| **`cli_phase4_capstone.py`** | Day 56 executable Capstone CLI exporting `phase4_capstone_{metrics.json,report.md}` and enforcing exit `0` across all 6 gates | `main()` (`python -m app.cli_phase4_capstone [--out-dir reports] [--json]`) | [`cli_phase4_capstone.py`](./cli_phase4_capstone.py) |

---

## 🚀 Quick Execution & Verification

```powershell
# Boot Uvicorn interactively on port 8090 (Swagger UI at http://127.0.0.1:8090/docs)
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"
.\.venv\Scripts\python.exe -m uvicorn app.main:app --host 127.0.0.1 --port 8090 --reload

# Inspect cached configuration overrides without mutating source
$env:NOVARIS_FRAUD_ML_PORT = "18091"
.\.venv\Scripts\python.exe -c "from app.config import Settings; print(Settings().model_dump())"
```

---

<div align="center">

<!-- Bottom Banner -->
<p align="center">
  <img src="../../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

<p align="center">
  <strong>NOVARIS Fraud AI Application Core • Maintained by <a href="https://github.com/charan21042005">Tokachichu Sri Charan</a></strong>
</p>

</div>
