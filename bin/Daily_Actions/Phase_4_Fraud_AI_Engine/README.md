<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# 🧠 Phase 4: Real-Time Adaptive Fraud AI Engine
### Master Engineering Action Logs • Days 43 through 56
#### Engineering Sub-12ms ONNX Gradient-Boosted Inference, TreeSHAP Explainability, Feast Feature Parity & Circuit-Breaker Guarded ML Triage

<p align="center">
  <img src="https://img.shields.io/badge/Phase_1_Capstone-COMPLETED_(100%25_Verified)-00C853?style=flat-square&logo=checkbox&logoColor=white" alt="Phase 1 Capstone" />
  <img src="https://img.shields.io/badge/Phase_2_Capstone-COMPLETED_(100%25_Verified)-00E676?style=flat-square&logo=apachekafka&logoColor=white" alt="Phase 2 Capstone" />
  <img src="https://img.shields.io/badge/Phase_3_Capstone-COMPLETED_(10x_Zero_Race)-00E676?style=flat-square&logo=shield&logoColor=white" alt="Phase 3 Capstone" />
  <img src="https://img.shields.io/badge/Phase-4_of_6:_Fraud_AI_Engine-00E5FF?style=flat-square&logo=python&logoColor=white" alt="Phase 4" />
  <img src="https://img.shields.io/badge/Milestones-Days_43_to_56_(Weeks_7--8)-7C4DFF?style=flat-square&logo=target&logoColor=white" alt="Milestones" />
  <img src="https://img.shields.io/badge/Day_43-VERIFIED_(100%25_FastAPI)-00C853?style=flat-square&logo=fastapi&logoColor=white" alt="Day 43 Verified" />
  <img src="https://img.shields.io/badge/Day_44-VERIFIED_(%3C1%25_Imbalance_%2B_PR--AUC)-00C853?style=flat-square&logo=kaggle&logoColor=white" alt="Day 44 Verified" />
  <img src="https://img.shields.io/badge/Day_45-VERIFIED_(Feast_%2B_Redis_Velocity_%2B_Geo--Hop)-00C853?style=flat-square&logo=redis&logoColor=white" alt="Day 45 Verified" />
  <img src="https://img.shields.io/badge/Day_46-VERIFIED_(XGBoost_P%3D0.9339_%7C_PR--AUC_0.8452)-00C853?style=flat-square&logo=xgboost&logoColor=white" alt="Day 46 Verified" />
  <img src="https://img.shields.io/badge/Day_47-VERIFIED_(ONNX_Parity_3.58e--7_%7C_0.054ms)-00C853?style=flat-square&logo=onnx&logoColor=white" alt="Day 47 Verified" />
  <img src="https://img.shields.io/badge/Day_48-VERIFIED_(ORT_HTTP_P99_0.34ms_%7C_100%25_SLA)-00C853?style=flat-square&logo=fastapi&logoColor=white" alt="Day 48 Verified" />
  <img src="https://img.shields.io/badge/Day_49-VERIFIED_(Week_7_6%2F6_Audit_%2B_0_Flips)-00C853?style=flat-square&logo=checkbox&logoColor=white" alt="Day 49 Verified" />
  <img src="https://img.shields.io/badge/Day_50-VERIFIED_(Exact_TreeSHAP_%7C_2.75e--6)-00C853?style=flat-square&logo=shield&logoColor=white" alt="Day 50 Verified" />
  <img src="https://img.shields.io/badge/Day_51-VERIFIED_(Feast_0.0_Skew_%7C_4.35ms_P99)-00C853?style=flat-square&logo=python&logoColor=white" alt="Day 51 Verified" />
  <img src="https://img.shields.io/badge/Day_52-VERIFIED_(Kafka_ML_Mean_1.48ms_%7C_P99_2.74ms)-00C853?style=flat-square&logo=apachekafka&logoColor=white" alt="Day 52 Verified" />
  <img src="https://img.shields.io/badge/Day_53-VERIFIED_(CircuitBreaker_%2B_Rules_0.014ms)-00C853?style=flat-square&logo=go&logoColor=white" alt="Day 53 Verified" />
  <img src="https://img.shields.io/badge/Day_54-VERIFIED_(0--30_%7C_30--70_%7C_70--100_PR--AUC_0.8452)-00C853?style=flat-square&logo=scikitlearn&logoColor=white" alt="Day 54 Verified" />
  <img src="https://img.shields.io/badge/Day_55-VERIFIED_(k6_HTTP_P99_9.24ms_%7C_Go_TCP_5.83ms)-00C853?style=flat-square&logo=k6&logoColor=white" alt="Day 55 Verified" />
  <img src="https://img.shields.io/badge/Day_56-COMPLETED_(Phase_4_Capstone_%7C_k6_9.54ms_%7C_71%2F71_Py_%7C_13%2F13_NBs)-00E676?style=flat-square&logo=target&logoColor=white" alt="Day 56 Completed" />
  <img src="https://img.shields.io/badge/Target-Sub--12ms_Model_Inference_Latency-00C853?style=flat-square&logo=speedtest&logoColor=white" alt="Milestone Target" />
  <img src="https://img.shields.io/badge/Status-PHASE_4_CAPSTONE_COMPLETED_(Fraud_AI_Engine_Complete)-00C853?style=flat-square&logo=gitbook&logoColor=white" alt="Status" />
  <img src="https://img.shields.io/badge/Tech_Stack-FastAPI_%7C_XGBoost_%7C_ONNX_%7C_TreeSHAP_%7C_Kafka_%7C_Redis-3776AB?style=flat-square&logo=python&logoColor=white" alt="Tech Stack" />
</p>

---

</div>

## 📌 Phase 4 Overview: Turning Hardened Payment Infrastructure Into Adaptive Risk Intelligence

Across **Phases 1–3 (Days 01–42)**, NOVARIS built and mathematically proved its financial and distributed foundation: a double-entry PostgreSQL core ledger, cryptographic 5-layer Go API Gateway perimeter, Apache Kafka KRaft streaming spine with Transactional Outbox zero-drop guarantees, Redis sliding-window feature enrichment (`ADR-0008`), 5-node Redlock consensus, PostgreSQL MVCC OCC retries, Circuit Breaker shells (`internal/resilience`), and certified `10x` zero-race safety (`ADR-0016`).

In **Phase 4 (Weeks 7 & 8, Days 43–56)**, we attach the **Real-Time Adaptive Fraud AI Engine (`services/fraud-ml/`)** directly onto that battle-tested Go spine. Rather than settling for an uncalibrated Jupyter notebook model that times out under traffic, Phase 4 engineers an industrial-grade **Python FastAPI + XGBoost + ONNX Runtime + TreeSHAP** microservice wired behind Phase 3's `ResilientFraudScorer` Circuit Breaker—delivering calibrated, human-explainable risk verdicts under a strict **`< 12ms` inference latency SLA**.

```mermaid
flowchart LR
    subgraph WEEK7["Week 7: FastAPI Scaffold, Fraud EDA, Feature Parity, XGBoost & ONNX Runtime (Days 43–49)"]
        D43["Day 43: FastAPI Service\n(services/fraud-ml)"]
        D44["Day 44: Kaggle Fraud EDA\n(<1% Imbalance -> PR-AUC)"]
        D45["Day 45: Feast + Redis\nVelocity & Geo-Hop Parity"]
        D46["Day 46: XGBoost Baseline\n(Precision / Recall / AUC)"]
        D47["Day 47: Deterministic .onnx\nExport & Parity Check"]
        D48["Day 48: ONNX Runtime API\n(<12ms P99 Local SLA)"]
        D49["Day 49: Week 7 Buffer\n& Spaced Recall Gate"]
        D43 --> D44 --> D45 --> D46 --> D47 --> D48 --> D49
    end

    subgraph WEEK8["Week 8: Circuit Breaker Wiring, TreeSHAP, Kafka Triage & Sub-12ms Capstone (Days 50–56)"]
        D50["Day 50: Go Circuit Breaker\n<-> FastAPI /score Bridge"]
        D51["Days 51–55: TreeSHAP Vectors,\nKafka Enriched Consumer & Triage"]
        D56["Day 56: Phase 4 Sign-Off\n(<12ms Synthetic Load Target)"]
        D50 --> D51 --> D56
    end

    WEEK7 ==> WEEK8
```

### Mandatory Phase 4 Architectural Pillars & Integration Contracts (`ADR-0016`)
1. **Production ML Microservice (`services/fraud-ml/`):** FastAPI + Uvicorn + Pydantic scoring runtime with deterministic startup model pre-warming, `/healthz`, `/ready`, and `/score` contracts cleanly isolated from core PostgreSQL settlement writes.
2. **Imbalance-Aware Fraud Modeling (`< 1%` Fraud Rate):** Rigorous Exploratory Data Analysis (EDA) replacing deceptive raw accuracy with **Precision, Recall, Precision-Recall AUC (`PR-AUC`), and ROC-AUC** optimization so legitimate cardholders aren't mass-declined.
3. **Training-Serving Feature Parity (`ADR-0008` Contract):** Reusing Phase 2's Go `FeatureEnricher` (`novaris.tx.enriched` + Redis `ZSET` sliding windows, geo-hop velocities, and amount z-scores) so Python inference pods perform `O(1)` vector scoring without direct database hot-path queries.
4. **XGBoost $\to$ ONNX Runtime (`< 12ms` SLA):** Deterministic model serialization via `onnxmltools` / `skl2onnx` into `.onnx` verified with strict numerical equality (`max_abs_diff < 1e-5`) and served via pre-warmed C++ `onnxruntime.InferenceSession`.
5. **Explainable Triage (`TreeSHAP`) & Circuit-Breaker Resilience (`Day 32 -> Day 50`):** Per-transaction top-factor SHAP attributions stored for compliance audit (`feature_snapshots` / `fraud_reviews`), protected live by Phase 3's Go `resilience.ResilientFraudScorer` so any Python latency spike or crash fails safely in `< 1ms`.

> 🏁 **Official Phase 4 Milestone Target (Day 56):** **`Sub-12ms model inference latency under synthetic load.`**

---

## ⚡ Phase 4 Testing & CLI Verification Runbook

Copy-pasteable Python/FastAPI commands, `pytest` checks, ONNX benchmark runners, TreeSHAP inspection probes, Go-to-Python Circuit Breaker chaos probes, and synthetic load verifications will be maintained progressively as each day completes in:  
📖 **[`./COMMANDS_RUNBOOK.md`](./COMMANDS_RUNBOOK.md)** *(scaffolded and ready to update day-by-day from Day 43 through Day 56)*

---

## 🗺️ Phase 4 Daily Action Logs Index (Days 43–56)

*(Curriculum-aligned scaffold based on [`ADR-0016`](../../../docs/adr/0016-phase3-capstone-signoff-and-phase4-fraud-ai-blueprint.md) and the Day 42 Weeks 7–8 Blueprint in [Day_42_Action_Log.md](../Phase_3_Concurrency_Safety/Day_42_Action_Log.md). Each Day Log will be authored and marked verified upon daily completion.)*

| Day | Milestone Focus | Objective, Core ML / CS & Architectural Concept | Action Log Document | Status |
| :---: | :--- | :--- | :---: | :---: |
| **Day 43** | **Python Service Setup** | Scaffold `services/fraud-ml/` with FastAPI + Uvicorn + Pydantic (`/`, `/healthz`, `/ready`, `/v1/score` stub, `pytest` `6/6`) | [Day 43 Action Log](./Day_43_Action_Log.md) | ✅ *Completed (100% Certified)* |
| **Day 44** | **Dataset & EDA** | Real Kaggle `creditcard.csv` (`284,807` txns, `492` frauds = `0.1727%`, `577.9:1`), Accuracy Paradox proof (`Dummy` `99.83%` / `0.0` Recall vs `LR` `0.7437` PR-AUC / `0.9122` Recall), `1,081` duplicates & styled reports | [Day 44 Action Log](./Day_44_Action_Log.md) | ✅ *Completed (100% Certified)* |
| **Day 45** | **Feature Engineering** | Finalized Feast-parity `feast-novaris-v1.0` contract (`37` Kaggle + `12` Redis signals, SHA-256 sealed), `max_abs_diff = 0.0` offline/online skew, `amount_log1p` (`16.98 -> 0.16`), cyclical night waves, Phase 2 ZSET velocity & Haversine NYC $\to$ Tokyo geo-hop trap | [Day 45 Action Log](./Day_45_Action_Log.md) | ✅ *Completed (100% Certified)* |
| **Day 46** | **Baseline Model (`XGBoost`)** | Train `XGBClassifier` (`n=100, depth=5, hist`) on `283,726` dedup Kaggle rows; record Precision (`0.9339`), Recall (`0.7958`), ROC-AUC (`0.9825`), PR-AUC (`0.8452`, `FP: 2,255 -> 8`), threshold sweep & `xgb_fraud_baseline_v1.json` | [Day 46 Action Log](./Day_46_Action_Log.md) | ✅ *Completed (100% Certified)* |
| **Day 47** | **ONNX Serialization Export** | Compile `xgb_fraud_baseline_v1.json` $\to$ `.onnx` (`115,993 B`, `2.24x` smaller), validate `onnx.checker`, prove `max_abs_diff = 3.58e-7` (`0` flips across `85,118` holdout rows) & `0.0537 ms` C++ ORT 1-row speed | [Day 47 Action Log](./Day_47_Action_Log.md) | ✅ *Completed (100% Certified)* |
| **Day 48** | **ONNX Runtime HTTP Serving** | Pre-warmed C++ `onnxruntime` wired into FastAPI `_lifespan` (`/ready` SHA-256 lock, `/v1/score` `ml-onnx-model`, `/v1/metrics/latency`, `514` live TCP requests: ORT `P99=0.3402ms`, `100%` `< 12ms` SLA, `5/5` tests) | [Day 48 Action Log](./Day_48_Action_Log.md) | ✅ *Completed (100% Certified)* |
| **Day 49** | **Buffer & Review (Week 7)** | `6/6` Week 7 Stability audit (`W7-AUD-01..06`), `ast.parse()` zero-training serving isolation, `85,118`-row `0.50/0.70/0.90` ONNX parity re-run (`3.58e-7` drift, `0` flips), `37/37` pytest & [`ADR-0017`](../../../docs/adr/0017-week7-fraud-ai-review-and-onnx-serving-readiness.md) | [Day 49 Action Log](./Day_49_Action_Log.md) | ✅ *Completed (Week 7 Certified)* |
| **Day 50** | **SHAP Explainability** | Exact Lundberg `O(T·L·D²)` TreeSHAP (`shap_explainer.py`, zero `shap`/`xgboost` runtime imports, `<= 2.75e-6` parity vs `shap.TreeExplainer`, `1.78e-14` additivity, `/v1/score` + `/v1/explain`, `1.43ms` E2E P99 `<12ms` SLA, `42/42` pytest, `7/7` notebooks) | [Day 50 Action Log](./Day_50_Action_Log.md) | ✅ *Completed (100% Certified)* |
| **Day 51** | **Feast Feature Store** | Canonical `feast 0.67.0` + `pyarrow 25.0.1` (`feature_repo/`, `feast_store.py`, `@on_demand_feature_view`), `0.0e+00` skew (`37D`, `12D`, UDF), `True` Point-in-Time anti-leakage, `0` ORT/SHAP flips, `0.857ms` SQLite cached lookup, `4.352ms` E2E P99 (`100% <12ms`), `47/47` pytest, `8/8` notebooks (`28` PNGs) | [Day 51 Action Log](./Day_51_Action_Log.md) | ✅ *Completed (100% Certified)* |
| **Day 52** | **Kafka Integration** | Wire `segmentio/kafka-go` (`novaris.tx.enriched`) <-> Keep-Alive HTTP `ResilientFraudScorer` <-> Python ONNX+TreeSHAP+Feast (`POST /v1/kafka/score-enriched`, `fraudconsumer`, `verifykafkafraud`): verdict routing (`fraud_cleared` / `fraud_reviews` / `declined` + DLQ), Murmur2 parity, `1.475ms` Go<->Python Mean (`2.736ms` P99 `<12ms`), `52/52` pytest, `9/9` notebooks (`43` total PNGs) | [Day 52 Action Log](./Day_52_Action_Log.md) | ✅ *Completed (100% Certified)* |
| **Day 53** | **Circuit Breaker Wiring** | Connect Phase 3 `CircuitBreaker` live inside Go Gateway `POST /v1/payments` & `HTTPFraudScoringClient`, implement 7-rule deterministic fallback (`fallback_rules.go` <-> `rule_fallback.py`: `CLEARED`/`REVIEW`/`DECLINED`), FastAPI chaos endpoints (`/v1/fault/mode`), `verifyday53` `5/5 CERTIFIED_PASSED`, `0.014ms` OPEN rule Mean (`97.34x` speedup), `57/57` pytest & `10/10` notebooks (`57` PNGs) | [Day 53 Action Log](./Day_53_Action_Log.md) | ✅ *Completed (100% Certified)* |
| **Day 54** | **Model Tuning (`0-30/30-70/70-100`)** | Calibrate decision thresholds via `scikit-learn` Precision-Recall (`PR-AUC=0.845239`), isolate pure-stdlib `score_bands.py`, wire `/v1/thresholds/*` + `X-Score-Bands`, align ONNX serving & Go Gateway (`thresholds_day54_test.go`, `verifyday54` `5/5`: `5.148ms` P99) with `migrations/002_fraud_and_features.sql` (`0` boundary flips, `62/62` pytest, `11/11` notebooks `71` PNGs) | [Day 54 Action Log](./Day_54_Action_Log.md) | ✅ *Completed (100% Certified)* |
| **Day 55** | **Load & Latency Testing (`k6` & Go Concurrent Stress)** | Grafana `k6 v1.8.3` (`ramping-arrival-rate` + jittered VUs: `2,551` reqs @ `110.89 req/s`, `HTTP P99=9.2388ms`), Pure ASGI + `gc.freeze()` + Rust `.model_dump_json()` + `WindowsSelectorEventLoopPolicy()`, `cmd/verifyday55` (`Go TCP P99=5.825ms`), `load_day55_test.go` (`12` workers, `1.288ms` FraudAI P99), `benchmark_load.py` + `cli_load_bench.py` (`c=16: 356.4 req/s`, `c=32: 283.8 req/s`, `Max ASGI P99=4.5628ms`, Little's Law & Kingman VUT), `66/66` Pytest & `12/12` Notebooks (`20` Day 55 charts) | [Day 55 Action Log](./Day_55_Action_Log.md) | ✅ *Completed (100% Certified)* |
| **Day 56** | **Phase 4 Review & Capstone Sign-Off (`Fraud AI engine complete.`)** | Unified `6`-gate Python `phase4_capstone.py` (`P4-CAP-01..06`, `PR-AUC=0.8452`, `TreeSHAP 1.51e-14`, `Feast 0.00e+00`, `0` AST leaks), `5`-gate live Go `cmd/phase4audit` (`Go TCP P99=6.881ms`), `320`-checkout `TestPhase4_CapstoneMasterCertification` (`FraudAI P99=1.212ms`), live Grafana `k6` re-run (`HTTP P99=9.5443ms`, `99.65% <= 12ms`), `71/71` Pytest, `13/13` notebooks (`109` PNGs) & [`ADR-0018`](../../../docs/adr/0018-phase4-capstone-signoff-and-phase5-observability-blueprint.md) | [Day 56 Action Log](./Day_56_Action_Log.md) | ✅ *Completed (Phase 4 Signed Off)* |

---

## 🧠 Core Phase 4 Engineering Concepts & Decision Flow

```mermaid
flowchart LR
    Enriched["Kafka / Go Gateway:<br/>Enriched Feature Vector"] --> CB{"Phase 3 Go<br/>Circuit Breaker"}
    CB -->|"CLOSED / HALF_OPEN<br/>(< 15ms Budget)"| ONNX["Python FastAPI +<br/>ONNX Runtime (.onnx)"]
    CB -->|"OPEN / Timeout<br/>(AP Safe Fallback)"| Fallback["Deterministic Rule Fallback<br/>(Amount & Velocity Heuristic)"]
    ONNX --> Score{"Calibrated<br/>Risk Score (0-100)"}
    Score -->|"0 <= Score < 30"| Clear["CLEARED<br/>(novaris.tx.fraud_cleared)"]
    Score -->|"30 <= Score < 70"| Review["HOLD FOR HUMAN REVIEW<br/>(fraud_reviews + TreeSHAP)"]
    Score -->|"Score >= 70"| Decline["DECLINED<br/>(tx.declined + TreeSHAP)"]
    Fallback --> Clear
    Fallback --> Review
```

### Foundational Principles Governing Weeks 7–8:
1. **Feature Compute vs. Feature Use Separation (`ADR-0008`):** Go streaming workers maintain sliding-window Redis ZSET signals; Python ML pods score pre-enriched feature vectors in memory without database I/O bottlenecks.
2. **GIL & Framework Overhead Elimination (`ONNX Runtime`):** Exporting trained XGBoost ensembles to `.onnx` moves hot-path tree traversal into compiled C++ execution, shrinking per-request scoring overhead cleanly below `< 12ms`.
3. **Graceful Degradation (`CP` Ledger vs. `AP` Fraud Triage):** Even if `services/fraud-ml` restarts or spikes past timeout, Day 32's Go `CircuitBreaker` trips in microseconds so safe payments never vanish into cascading HTTP hangs.
4. **Audit-Grade Explainability (`TreeSHAP` + `feature_snapshots`):** Every automated decline or compliance hold records exact feature attributions (e.g., 5-minute velocity spike, geo-hop speed, amount z-score) for verifiable regulatory traceability.

> 🔗 **Related Architecture Contracts:** [`services/fraud-ml/README.md`](../../../services/fraud-ml/README.md) • [`internal/resilience/README.md`](../../../services/gateway/internal/resilience/README.md) • [`ADR-0016`](../../../docs/adr/0016-phase3-capstone-signoff-and-phase4-fraud-ai-blueprint.md) • [`ADR-0008`](../../../docs/adr/0008-feature-store-separation-and-streaming-enrichment.md)

---

<div align="center">

<!-- Bottom Banner -->
<p align="center">
  <img src="../../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

<p align="center">
  <strong>NOVARIS Engineering Action Logs • Phase 4 Vault (Real-Time Fraud AI Engine) • Maintained by <a href="https://github.com/charan21042005">Tokachichu Sri Charan</a></strong>
</p>

</div>
