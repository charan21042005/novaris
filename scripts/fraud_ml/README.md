<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# NOVARIS Fraud AI Automation Scripts (`scripts/fraud_ml/`)

<p align="center">
  <img src="https://img.shields.io/badge/Phase_1_Capstone-COMPLETED_(100%25_Verified)-00C853?style=flat-square&logo=checkbox&logoColor=white" alt="Phase 1 Capstone" />
  <img src="https://img.shields.io/badge/Phase_2_Capstone-COMPLETED_(100%25_Verified)-00E676?style=flat-square&logo=apachekafka&logoColor=white" alt="Phase 2 Capstone" />
  <img src="https://img.shields.io/badge/Phase_3_Capstone-COMPLETED_(10x_Zero_Race)-00E676?style=flat-square&logo=shield&logoColor=white" alt="Phase 3 Capstone" />
  <img src="https://img.shields.io/badge/Phase_4-Days_43--56_CAPSTONE_COMPLETE-00C853?style=flat-square&logo=fastapi&logoColor=white" alt="Days 43-56 Complete" />
</p>

</div>

End-to-end Windows PowerShell and Bash verification runners for **Phase 4 (`Fraud AI Engine — services/fraud-ml`)**.

## Contents

- [`verify_day43_fastapi.ps1`](./verify_day43_fastapi.ps1) — Runs `pytest`, boots live `uvicorn app.main:app` on `127.0.0.1:18090`, verifies `GET /`, `GET /healthz`, `GET /ready`, `GET /openapi.json`, `POST /v1/score` (`CLEARED` & `DECLINED`), and HTTP `422` validation blocking.
- [`verify_day43_fastapi.sh`](./verify_day43_fastapi.sh) — Linux / macOS / WSL2 equivalent verification runner.
- [`verify_day44_eda.ps1`](./verify_day44_eda.ps1) & [`verify_day44_eda.sh`](./verify_day44_eda.sh) — Runs full `pytest` (`12/12`), executes `python -m app.cli_eda`, audits `< 1%` class imbalance & Accuracy Paradox metrics, and writes `services/fraud-ml/reports/day44_eda_*.{json,md}`.
- [`verify_day45_features.ps1`](./verify_day45_features.ps1) & [`verify_day45_features.sh`](./verify_day45_features.sh) — Verifies offline/online zero-skew parity (`max_abs_diff = 0.0`), Redis ZSET velocity windows & Haversine geo-hops.
- [`verify_day46_baseline.ps1`](./verify_day46_baseline.ps1) & [`verify_day46_baseline.sh`](./verify_day46_baseline.sh) — Trains Day 46 `XGBClassifier` (`P=0.9339`, `R=0.7958`, `PR-AUC=0.8452`) & exports `xgb_fraud_baseline_v1.json`.
- [`verify_day47_onnx.ps1`](./verify_day47_onnx.ps1) & [`verify_day47_onnx.sh`](./verify_day47_onnx.sh) — Compiles `.onnx` (`115,993 B`), proves `<= 1e-5` holdout parity across `85,118` transactions & `605.9x` speedup.
- [`verify_day48_serving.ps1`](./verify_day48_serving.ps1) & [`verify_day48_serving.sh`](./verify_day48_serving.sh) — Boots live Uvicorn `:18090`, verifies SHA-256 `/ready` lock, benchmarks `500` TCP requests (`ORT P99=0.34ms`, `< 12ms` SLA) & writes Day 48 reports.
- [`verify_day49_week7.ps1`](./verify_day49_week7.ps1) & [`verify_day49_week7.sh`](./verify_day49_week7.sh) — Master Week 7 Buffer & Review gate: runs `37/37` pytest suite, executes `cli_week7_audit` (`6/6` stages), validates `ADR-0017`, audits all Jupyter notebooks (`0` errors), and verifies Go `internal/resilience` Day 50 readiness.
- [`verify_day50_shap.ps1`](./verify_day50_shap.ps1) & [`verify_day50_shap.sh`](./verify_day50_shap.sh) — Exact TreeSHAP certification gate: runs `42/42` pytest suite, executes `cli_shap` (`2.75e-6` parity vs `shap.TreeExplainer`, `1.78e-14` additivity), boots live Uvicorn probing `POST /v1/score` & `/v1/explain`, audits `7/7` notebooks (`0` errors), & confirms `<12ms` E2E SLA.
- [`verify_day51_feast.ps1`](./verify_day51_feast.ps1) & [`verify_day51_feast.sh`](./verify_day51_feast.sh) — Canonical Feast Feature Store CI gate: runs `47/47` pytest suite, executes `cli_feast` (`0.0e+00` skew across `37D`, `12D`, `@on_demand_feature_view`, `0` ORT/SHAP flips), boots live Uvicorn probing `GET /ready`, `/v1/feast/status`, `POST /v1/feast/online-features` & `/v1/score (use_feast_online=true)`, audits `8/8` notebooks (`0` errors), & confirms `<12ms` E2E SLA.
- [`verify_day52_kafka.ps1`](./verify_day52_kafka.ps1) & [`verify_day52_kafka.sh`](./verify_day52_kafka.sh) — Event-driven Kafka Integration CI gate: runs Go `resilience`/`streaming`/`enrichment`/`settlement` tests, runs `52/52` Python pytest, executes `cli_kafka`, boots live Uvicorn (`:18090`), runs compiled Go `verifykafkafraud` live against HTTP (`Mean=1.475ms, P99=2.736ms` `<12ms`, `0` fallbacks), & audits `9/9` notebooks (`0` errors).
- [`verify_day53_breaker.ps1`](./verify_day53_breaker.ps1) & [`verify_day53_breaker.sh`](./verify_day53_breaker.sh) — Circuit Breaker Wiring & Rule Fallback CI gate: runs Go `gateway`/`enrichment`/`settlement` tests, compiles `verifyday53`, runs `57/57` Python pytest, executes `cli_circuit_breaker`, boots live Uvicorn (`:18090`), drives live Go `CircuitBreaker` through `error_503` + `latency_timeout` fallback + `HALF_OPEN -> CLOSED` self-healing recovery (`<1ms` OPEN SLA), & audits `10/10` notebooks (`0` errors).
- [`verify_day54_thresholds.ps1`](./verify_day54_thresholds.ps1) & [`verify_day54_thresholds.sh`](./verify_day54_thresholds.sh) — Model Tuning & Blueprint Threshold Calibration CI gate: runs Go resilience/streaming/enrichment/settlement & Gateway `TestDay54` suites, compiles `verifyday54`, runs `62/62` Python pytest, executes `cli_thresholds` (`PR-AUC=0.845239`), boots live Uvicorn (`:18090`), runs 5-stage live Go `verifyday54` (`/v1/thresholds/*`, `X-Score-Bands`, `/v1/explain`, `migrations/002` SQL check), & audits `11/11` notebooks (`0` errors).
- [`verify_day55_load.ps1`](./verify_day55_load.ps1) & [`verify_day55_load.sh`](./verify_day55_load.sh) — Load & Latency Inference Benchmarking CI gate: runs Go internal suites + 12-worker `TestDay55` concurrency stress (`FraudAI_P99=1.288ms`), runs live Grafana `k6 v1.8.3` realistic-volume benchmark (`2,551` reqs @ `110.89 req/s`, `HTTP P99=9.2388ms`), runs compiled Go `cmd/verifyday55` (`800` reqs @ `120.1 req/s`, `Go TCP P99=5.825ms`, `Breaker P99=3.060ms`), runs `66/66` Python pytest + `cli_load_bench` (`c=16: 356.41 req/s`, `c=32: 283.76 req/s`), & audits all `12/12` executed notebooks (`0` errors).
- [`verify_day56_phase4_capstone.ps1`](./verify_day56_phase4_capstone.ps1) & [`verify_day56_phase4_capstone.sh`](./verify_day56_phase4_capstone.sh) — Phase 4 Capstone Sign-Off wrapper (`run_day56_phase4_capstone.{ps1,sh}`): certifies Go `TestPhase4_CapstoneMasterCertification`, live `k6` baseline (`HTTP P99=9.5443ms`), live `cmd/phase4audit` (`Go TCP P99=6.881ms`), `71/71` Pytest + `cli_phase4_capstone`, & all `13/13` notebooks (`109` PNGs, `0` errors).

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\fraud_ml\verify_day43_fastapi.ps1
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\fraud_ml\verify_day44_eda.ps1
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\fraud_ml\verify_day47_onnx.ps1
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\fraud_ml\verify_day48_serving.ps1
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\fraud_ml\verify_day49_week7.ps1
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\fraud_ml\verify_day50_shap.ps1
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\fraud_ml\verify_day51_feast.ps1
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\fraud_ml\verify_day52_kafka.ps1
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\fraud_ml\verify_day53_breaker.ps1
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\fraud_ml\verify_day54_thresholds.ps1
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\fraud_ml\verify_day55_load.ps1
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\fraud_ml\verify_day56_phase4_capstone.ps1
```

---

<div align="center">

<!-- Bottom Banner -->
<p align="center">
  <img src="../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

<p align="center">
  <strong>NOVARIS Fraud AI Scripts • Maintained by <a href="https://github.com/charan21042005">Tokachichu Sri Charan</a></strong>
</p>

</div>
