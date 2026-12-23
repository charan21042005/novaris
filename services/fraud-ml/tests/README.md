<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# 🧪 NOVARIS Fraud AI Test Suite (`/services/fraud-ml/tests`)
### Automated Pytest & FastAPI `TestClient` Verification Harness Covering ASGI Routes, Lifespan Gates, Pydantic `422` Guards & OpenAPI Contracts

<p align="center">
  <img src="https://img.shields.io/badge/Phase_1_Capstone-COMPLETED_(100%25_Verified)-00C853?style=flat-square&logo=checkbox&logoColor=white" alt="Phase 1 Capstone" />
  <img src="https://img.shields.io/badge/Phase_2_Capstone-COMPLETED_(100%25_Verified)-00E676?style=flat-square&logo=apachekafka&logoColor=white" alt="Phase 2 Capstone" />
  <img src="https://img.shields.io/badge/Phase_3_Capstone-COMPLETED_(10x_Zero_Race)-00E676?style=flat-square&logo=shield&logoColor=white" alt="Phase 3 Capstone" />
  <img src="https://img.shields.io/badge/Phase_4-Pytest_71%2F71_PASSED_(Days_43--56)-00C853?style=flat-square&logo=pytest&logoColor=white" alt="Pytest 71/71" />
  <img src="https://img.shields.io/badge/Package-services%2Ffraud--ml%2Ftests-3776AB?style=flat-square&logo=python&logoColor=white" alt="Tests Package" />
  <img src="https://img.shields.io/badge/Harness-FastAPI_TestClient_%2B_httpx-7C4DFF?style=flat-square&logo=fastapi&logoColor=white" alt="TestClient" />
</p>

---

</div>

## 📌 Package Overview

The [`services/fraud-ml/tests`](../README.md) package enforces deterministic correctness across every endpoint, Pydantic validation guard, middleware header, and ASGI lifecycle transition of NOVARIS's **Phase 4 Fraud AI Engine**. Tests execute hermetic app instances constructed via `create_app(Settings(environment="test"))` in [`app/main.py`](../app/main.py) so sibling tests never inherit mutated state.

```mermaid
flowchart LR
    Pytest["pytest 8.4.2\n(pyproject.toml testpaths=['tests'])"] --> Factory["_build_test_client()\ncreate_app(Settings(environment='test'))"]
    Factory --> ASGI["FastAPI TestClient\n(httpx + Starlette ASGI Transport)"]
    ASGI --> T1["Discovery & Telemetry\nGET / , X-Request-ID, X-Process-Time-Ms"]
    ASGI --> T2["Kubernetes Probes\nGET /healthz + /ready (503 -> 200)"]
    ASGI --> T3["Scoring & Guards\nPOST /v1/score (CLEARED / REVIEW / DECLINED / 422)"]
    ASGI --> T4["Contract Audit\nGET /openapi.json"]
```

---

## 📂 Test Files & Coverage Index

| File | Coverage Scope | Key Test Cases Verified | Link |
| :--- | :--- | :--- | :---: |
| **`__init__.py`** | Pytest test package marker | Clean test discovery root (`pythonpath = ["."]`) | [`__init__.py`](./__init__.py) |
| **`test_day43_app.py`** | Day 43 FastAPI scaffold, routes, `_lifespan` state transitions, Pydantic `422` guards, trace correlation & OpenAPI spec | `test_day43_root_discovery_route_responds`, `test_day43_healthz_liveness_probe`, `test_day43_ready_lifespan_state_transitions`, `test_day43_score_stub_returns_cleared_review_and_declined_tiers`, `test_day43_score_pydantic_validation_blocks_invalid_inputs`, `test_day43_request_id_correlation_and_openapi_schema` (`6/6 PASSED`) | [`test_day43_app.py`](./test_day43_app.py) |
| **`test_day44_eda.py`** | Day 44 Kaggle 31-col schema, CSV ingestion, `< 1%` class imbalance, Accuracy Paradox (`Dummy` vs `Logistic`), feature separation, & report export | `test_day44_kaggle_schema_completeness_and_guard`, `test_day44_csv_ingestion_path_and_missing_explicit_file`, `test_day44_severe_class_imbalance_under_one_percent`, `test_day44_accuracy_paradox_dummy_high_accuracy_zero_recall`, `test_day44_feature_distributions_skew_and_effect_size_ranking`, `test_day44_eda_cli_and_artifact_export` (`6/6 PASSED`) | [`test_day44_eda.py`](./test_day44_eda.py) |
| **`test_day45_features.py`** | Day 45 Feast contract SHA-256 fingerprint, batch-vs-row parity (`<= 1e-12`), cyclical midnight continuity, Go ZSET parser & expiry, Haversine geo-hop physics, & Redis outage fallback | `test_day45_feature_schema_is_finalized_and_reproducible`, `test_day45_offline_online_tabular_feature_parity`, `test_day45_cyclical_time_and_amount_log1p_compression`, `test_day45_go_phase2_zset_member_wire_parity_and_virtual_clock_eviction`, `test_day45_haversine_geo_hop_physics_and_device_composite`, `test_day45_graceful_fallback_on_redis_outage_and_fastapi_routes` (`6/6 PASSED`) | [`test_day45_features.py`](./test_day45_features.py) |
| **`test_day46_xgb_baseline.py`** | Day 46 `XGBClassifier` training, train-only `scale_pos_weight`, save/reload `.json` probability parity (`<= 1e-6`), threshold sweeps & artifact export | `test_day46_xgb_baseline_trains_and_beats_dummy_on_metrics`, `test_day46_threshold_sweep_and_report_artifacts_export`, `test_day46_missing_model_artifact_fails_clearly`, `test_day46_threshold_sweep_unit_behavior` (`4/4 PASSED`) | [`test_day46_xgb_baseline.py`](./test_day46_xgb_baseline.py) |
| **`test_day47_onnx.py`** | Day 47 `.onnx` compilation, `onnx.checker` Protobuf check, non-mutation of `feature_names`, standalone C++ ORT scoring (`<= 1e-5` parity) & missing file error | `test_day47_onnx_export_reloads_and_matches_xgb_within_1e_5`, `test_day47_converter_does_not_mutate_xgb_names_and_supports_1d_vectors`, `test_day47_standalone_ort_predicts_without_xgb_in_memory`, `test_day47_artifacts_export_creates_styled_report_and_json`, `test_day47_missing_onnx_artifact_fails_clearly` (`5/5 PASSED`) | [`test_day47_onnx.py`](./test_day47_onnx.py) |
| **`test_day48_serving.py`** | Day 48 FastAPI `_lifespan` pre-warmed C++ ORT `/ready` gate, Go Gateway + 37D/tabular `/v1/score` (`ml-onnx-model`), `422` length/NaN guard, tampered SHA-256 abort & `< 12ms` latency benchmark | `test_day48_lifespan_prewarms_onnx_and_gates_ready_endpoint`, `test_day48_score_endpoint_runs_real_onnx_and_records_latency`, `test_day48_pydantic_rejects_bad_feature_length_and_non_finite_values`, `test_day48_tampered_sha256_fails_closed_at_boot`, `test_day48_serving_benchmark_cli_measures_and_records_sub_12ms_latency` (`5/5 PASSED`) | [`test_day48_serving.py`](./test_day48_serving.py) |
| **`test_day49_week7_audit.py`** | Day 49 static AST zero-training serving isolation guard, `<1%` imbalance Accuracy Paradox gate, ONNX parity re-run (`0.50/0.70/0.90` zero flips), HTTP=Offline parity & full `6/6` Week 7 audit CLI export | `test_day49_serving_ast_excludes_training_libraries`, `test_day49_imbalance_and_accuracy_paradox_stage_proves_recall_gap`, `test_day49_onnx_vs_xgb_rerun_zero_flips_across_all_adr0011_tiers`, `test_day49_http_serving_matches_offline_onnx_and_stays_under_12ms`, `test_day49_full_audit_cli_executes_all_6_stages_and_exports_reports` (`5/5 PASSED`) | [`test_day49_week7_audit.py`](./test_day49_week7_audit.py) |
| **`test_day50_shap.py`** | Day 50 static AST exclusion (`shap`/`xgboost`), Efficiency Axiom (`<= 1e-10`), exact reference parity vs `shap.TreeExplainer` & `xgb pred_contribs` (`<= 1e-5` incl. `$0.77` edge case), universal `/v1/score` & `/v1/explain` coverage & `<12ms` SLA | `test_day50_ast_excludes_training_and_shap_libs_from_serving`, `test_day50_shap_efficiency_additivity_and_baseline_math`, `test_day50_runtime_shap_matches_official_shap_and_xgb_contribs`, `test_day50_every_score_and_explain_route_ships_explainable_factors`, `test_day50_shap_cli_exports_reports_under_12ms_sla` (`5/5 PASSED`) | [`test_day50_shap.py`](./test_day50_shap.py) |
| **`test_day51_feast.py`** | Day 51 static AST isolation, Feast `apply`/`materialize` + PIT anti-leakage (`t < event_ts`), `0.0e+00` offline/online skew (`37D`, `12D`, `@on_demand_feature_view`), `0` ORT/SHAP flips, `/v1/feast/*` + `/v1/score (use_feast_online=True)` & `<12ms` SLA | `test_day51_ast_isolation_remains_clean_with_feast_wired`, `test_day51_feast_apply_materialize_and_point_in_time_anti_leakage`, `test_day51_offline_historical_equals_online_serving_and_onnx_shap`, `test_day51_live_fastapi_feast_routes_and_score_via_online_store`, `test_day51_cli_feast_certifier_and_report_generation` (`5/5 PASSED`) | [`test_day51_feast.py`](./test_day51_feast.py) |
| **`test_day52_kafka.py`** | Day 52 zero-trainer AST isolation across `kafka_bridge.py`, exact Apache Kafka Murmur2 determinism, `EnrichedTransactionEvent` projection, `POST /v1/kafka/score-enriched` Feast/ONNX routing & `cli_kafka` SLA certification | `test_day52_ast_excludes_training_imports_from_kafka_bridge`, `test_day52_murmur2_determinism_and_decision_topic_mapping`, `test_day52_enriched_event_projection_matches_go_rules`, `test_day52_live_kafka_bridge_endpoint_scores_and_routes_onnx_verdicts`, `test_day52_cli_kafka_certifier_and_report_artifacts` (`5/5 PASSED`) | [`test_day52_kafka.py`](./test_day52_kafka.py) |
| **`test_day53_circuit_breaker.py`** | Day 53 zero-trainer AST isolation across `rule_fallback.py`, live `/v1/fault/mode` (`error_503` + `latency_timeout`), Go<->Python rule parity (`CLEARED`/`REVIEW`/`DECLINED`), & `cli_circuit_breaker` SLA reports | `test_day53_rule_fallback_ast_zero_trainer_clean`, `test_day53_fault_injection_status_and_503_transition`, `test_day53_fault_injection_latency_timeout_stall`, `test_day53_rule_fallback_determinism_matches_go_tiers`, `test_day53_cli_audit_and_reports_generation` (`5/5 PASSED`) | [`test_day53_circuit_breaker.py`](./test_day53_circuit_breaker.py) |
| **`test_day54_thresholds.py`** | Day 54 zero-trainer AST check (`score_bands.py`), `[0-30)/[30-70)/[70-100]` boundary matrix, inverted `Settings` guard, `/v1/thresholds/*` + `X-Score-Bands` header, & `cli_thresholds` certification | `test_day54_score_bands_module_ast_zero_trainer_clean`, `test_day54_blueprint_bands_0_30_70_100_boundaries`, `test_day54_settings_rejects_inverted_thresholds`, `test_day54_live_fastapi_thresholds_routes_and_onnx_header`, `test_day54_cli_threshold_calibration_and_reports_generation` (`5/5 PASSED`) | [`test_day54_thresholds.py`](./test_day54_thresholds.py) |
| **`test_day55_load_bench.py`** | Day 55 queueing math (`Little`/`Kingman`), Pure ASGI header/timing preservation, extended `/v1/metrics/latency` fields, `c=1,8,16` async sweep `< 12ms` P99 & `cli_load_bench` + `k6` digest verification | `test_day55_queueing_math_and_percentile_engine`, `test_day55_pure_asgi_middleware_and_latency_telemetry_fields`, `test_day55_multi_concurrency_asgi_sweep_holds_sub12ms_p99`, `test_day55_k6_digest_loader_and_certification_cli` (`4/4 PASSED`) | [`test_day55_load_bench.py`](./test_day55_load_bench.py) |
| **`test_day56_phase4_capstone.py`** | Day 56 Phase 4 Capstone `0.3.0-day56` lock, unified `6`-gate certification (`P4-CAP-01..06`), `From Memory`/`Explain`/`Do` retro synthesis, styled banner/badge report & CLI JSON/MD export | `test_day56_service_version_and_blueprint_settings`, `test_day56_full_6_gate_capstone_audit_passes`, `test_day56_curriculum_retro_notes_present_in_capstone_report`, `test_day56_markdown_report_contains_banners_badges_and_mermaid`, `test_day56_capstone_cli_writes_verified_json_and_markdown` (`5/5 PASSED`) | [`test_day56_phase4_capstone.py`](./test_day56_phase4_capstone.py) |

---

## 🚀 Running the Test Suite

```powershell
# Run full pytest suite inside services/fraud-ml
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"
.\.venv\Scripts\python.exe -m pytest

# Run a single targeted scenario by keyword
.\.venv\Scripts\python.exe -m pytest -k "lifespan"

# Or execute pytest + live TCP Uvicorn HTTP probes together from repo root
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris"
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\fraud_ml\verify_day43_fastapi.ps1
```

---

<div align="center">

<!-- Bottom Banner -->
<p align="center">
  <img src="../../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

<p align="center">
  <strong>NOVARIS Fraud AI Test Suite • Maintained by <a href="https://github.com/charan21042005">Tokachichu Sri Charan</a></strong>
</p>

</div>
