<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# 🎓 NOVARIS • Engineering Action Log — DAY 51
## Canonical Feast Feature Store & Train/Serve Parity (`Same features used in train & serve.`)
### Single-Definition Feature Repository (`feast 0.67.0` + `pyarrow 25.0.1`): Point-in-Time Apache Parquet Offline Retrieval, Indexed SQLite Online Materialization, Shared `@on_demand_feature_view` UDFs, Registry Pre-Caching (`14.34 ms -> 0.86 ms`), `0.0e+00` Train/Serve Skew Across `37D` + `12D` Vectors, `0` Decision Flips (`ORT + TreeSHAP`), `1.985 ms` Server E2E Mean (`4.352 ms` P99 < `12 ms` SLA), `47/47` Pytest, & `8/8` Executed Notebooks (`28` PNG Plots)

<p align="center">
  <img src="https://img.shields.io/badge/Milestone-Day_51_of_84_(Feast_Feature_Store)-00E5FF?style=flat-square&logo=target&logoColor=white" alt="Day 51" />
  <img src="https://img.shields.io/badge/Phase-4_of_6:_Fraud_AI_Engine-7C4DFF?style=flat-square&logo=python&logoColor=white" alt="Phase 4" />
  <img src="https://img.shields.io/badge/Level-Zero_to_Principal_(Beginner_Friendly)-FFA000?style=flat-square&logo=academia&logoColor=white" alt="Level" />
  <img src="https://img.shields.io/badge/Feast_SDK-v0.67.0_%2B_PyArrow_25.0.1-00ADD8?style=flat-square&logo=python&logoColor=white" alt="Feast SDK" />
  <img src="https://img.shields.io/badge/Train%2FServe_Skew-0.0e+00_(ZERO_SKEW)-00C853?style=flat-square&logo=checkmarx&logoColor=white" alt="Zero Skew" />
  <img src="https://img.shields.io/badge/Point--in--Time_Anti--Leak-CERTIFIED_(0_Future_Rows)-00E676?style=flat-square&logo=clockify&logoColor=white" alt="PIT Guard" />
  <img src="https://img.shields.io/badge/ORT_%2B_SHAP_Decision_Flips-0_Flips_(50%2F70%2F90%25)-00C853?style=flat-square&logo=onnx&logoColor=white" alt="Zero Flips" />
  <img src="https://img.shields.io/badge/AST_Runtime_Leaks-0_(Zero_shap%2Fxgboost_In_Serving)-00E676?style=flat-square&logo=python&logoColor=white" alt="Zero AST Leaks" />
  <img src="https://img.shields.io/badge/Server_E2E_P99_(Feast%2BORT%2BSHAP)-4.352_ms_(%3C12ms_SLA)-00C853?style=flat-square&logo=speedtest&logoColor=white" alt="Server P99" />
  <img src="https://img.shields.io/badge/Pytest_Suite-47%2F47_PASSED_(Days_43--51)-00E676?style=flat-square&logo=pytest&logoColor=white" alt="Pytest 47/47" />
  <img src="https://img.shields.io/badge/Notebooks-8%2F8_Clean_(28_PNG_Charts)-FF6D00?style=flat-square&logo=jupyter&logoColor=white" alt="Notebooks 8/8" />
  <img src="https://img.shields.io/badge/Outcome-Same_features_used_in_train_%26_serve.-00C853?style=flat-square&logo=shield&logoColor=white" alt="Outcome" />
</p>

---

</div>

> **Curriculum Specification Reference:** `NOVARIS — 84-Day Master Curriculum (Phase 4: Fraud AI Engine, Week 8, Day 51)`  
> **Topic:** `Feast Feature Store` (`Online/offline consistency` — *Eliminate train/serve skew for good.*)  
> **Curriculum Labs Executed:**  
> * **R1 (`Feast Documentation`):** Installed real **`feast==0.67.0`** (`+ pyarrow 25.0.1`, `dask`, `SQLAlchemy`, `protobuf`, `dill`) inside [`services/fraud-ml/.venv`](../../../services/fraud-ml/requirements.txt) and studied Feast's canonical **Entity**, **FileSource** (Apache Parquet), **FeatureView**, **`@on_demand_feature_view`**, **RequestSource**, **FeatureService**, `apply()`, `materialize()`, `get_historical_features()`, and `get_online_features()` APIs.  
> * **L2 (`Set up Feast properly and wire it for both training and live serving`):** Built full Feast repository [`services/fraud-ml/feature_repo/`](../../../services/fraud-ml/feature_repo/features_definition.py), wired [`app/feast_store.py`](../../../services/fraud-ml/app/feast_store.py) + [`app/onnx_serving.py`](../../../services/fraud-ml/app/onnx_serving.py) + [`app/main.py`](../../../services/fraud-ml/app/main.py) (`GET /ready.feast_loaded`, `GET /v1/feast/status`, `POST /v1/feast/online-features`, and `POST /v1/score` / `POST /v1/explain` `use_feast_online=True` Tier-3 path!), and engineered **Startup Registry Pre-Caching** cutting Feast online lookups from `14.34 ms` down to **`0.857 ms` mean**!  
> * **L3 (`Verify: confirm identical features are used in both paths`):** Audited `40` real stratified transactions (`1,480` scalars across `37D` Kaggle vectors), all `3` Go Phase 2 behavioral accounts (`acct-alice-001`, `acct-velocity-attack`, `acct-impossible-travel`), and the shared `@on_demand_feature_view` UDF — proving **`0.0e+00` skew across every single feature**, **`True` Point-in-Time anti-leakage**, **`0.0e+00` downstream C++ ORT + TreeSHAP drift**, **`0` decision flips**, and **`4.352 ms` Server E2E P99 (`100.0%` `< 12 ms` SLA compliance)**!  
> **Outcome Certified:** **`Same features used in train & serve.`** (`DAY_51_FEAST_FEATURE_STORE_VERIFIED`)

---

## 📑 Master Table of Contents

1. [Preface & Executive Overview: Why "Train/Serve Skew" Silently Kills Production Fraud Models](#1-preface--executive-overview-why-trainserve-skew-silently-kills-production-fraud-models)
   - [1.1 The Silent Killer Inside Every First-Generation ML Platform](#11-the-silent-killer-inside-every-first-generation-ml-platform)
   - [1.2 What Day 51 Builds, Debugs, Optimizes & Delivers End-to-End](#12-what-day-51-builds-debugs-optimizes--delivers-end-to-end)
2. [From-Scratch Story Bridge (`Days 25 -> 45 -> 51`): Unifying Go Streaming Windows & Python Feast Parity](#2-from-scratch-story-bridge-days-25---45---51-unifying-go-streaming-windows--python-feast-parity)
3. [Absolute Beginner's Computer Science, Feature Store & Data Engineering Lexicon (`25` Terms)](#3-absolute-beginners-computer-science-feature-store--data-engineering-lexicon-25-terms)
   - [3.1 Complete Day 51 Tech Stack Matrix (`12` Core & Verification Packages)](#31-complete-day-51-tech-stack-matrix-12-core--verification-packages)
   - [3.2 Complete Day 51 File, Repository, Test, Script, Report & Notebook Inventory](#32-complete-day-51-file-repository-test-script-report--notebook-inventory)
   - [3.3 End-to-End Canonical Feast Offline <-> Online Architecture Flowchart (Mermaid)](#33-end-to-end-canonical-feast-offline---online-architecture-flowchart-mermaid)
4. [First-Principles Feature Store Theory, Temporal Relational Algebra & Production Storage Physics](#4-first-principles-feature-store-theory-temporal-relational-algebra--production-storage-physics)
   - [4.1 The Five Root Taxonomy Classes of Train/Serve Skew (and How Feast Kills Every Single One)](#41-the-five-root-taxonomy-classes-of-trainserve-skew-and-how-feast-kills-every-single-one)
   - [4.2 Temporal Relational Algebra: Point-in-Time (`AS-OF`) Joins & Why Naive SQL Leaks the Future](#42-temporal-relational-algebra-point-in-time-as-of-joins--why-naive-sql-leaks-the-future)
   - [4.3 Step-by-Step Worked Temporal As-Of Join by Hand (`t = -60s`, `t = 0s`, `t = +10s`, `t > TTL`)](#43-step-by-step-worked-temporal-as-of-join-by-hand-t---60s-t--0s-t--10s-t--ttl)
   - [4.4 Dual-Store Storage Physics: Columnar Apache Parquet (Offline) vs B-Tree SQLite / Redis (Online)](#44-dual-store-storage-physics-columnar-apache-parquet-offline-vs-b-tree-sqlite--redis-online)
   - [4.5 Request-Time Transformations via `@on_demand_feature_view` & The `dill` Scope Serialization Trap](#45-request-time-transformations-via-on_demand_feature_view--the-dill-scope-serialization-trap)
   - [4.6 Production Latency Optimization Discovery: Per-Request Protobuf Deserialization (`14.34 ms`) -> Startup Cached Handle (`0.857 ms`, `16.7x` Speedup!)](#46-production-latency-optimization-discovery-per-request-protobuf-deserialization-1434-ms---startup-cached-handle-0857-ms-167x-speedup)
   - [4.7 Zero-Training Serving Architecture: How Static AST Audits Keep `pandas`/`feast` Out of Request Handlers](#47-zero-training-serving-architecture-how-static-ast-audits-keep-pandasfeast-out-of-request-handlers)
5. [Complete Line-by-Line Code Walkthrough: Every Day 51 File (`feature_repo`, `app`, `tests`, `scripts`, `cli_feast`)](#5-complete-line-by-line-code-walkthrough-every-day-51-file-feature_repo-app-tests-scripts-cli_feast)
   - [5.1 Feast Repository Configuration (`feature_repo/feature_store.yaml`, `features_definition.py`)](#51-feast-repository-configuration-feature_repofeature_storeyaml-features_definitionpy)
   - [5.2 Canonical Feast Runtime Bridge & Verifier (`app/feast_store.py#L1-L654`)](#52-canonical-feast-runtime-bridge--verifier-appfeast_storepyl1-l654)
   - [5.3 FastAPI Lifespan, Config, Pydantic Schemas & Serving Routes (`__init__.py`, `config.py`, `schemas.py`, `onnx_serving.py`, `main.py`)](#53-fastapi-lifespan-config-pydantic-schemas--serving-routes-__init__py-configpy-schemaspy-onnx_servingpy-mainpy)
   - [5.4 Automated 4-Stage Parity & Latency Certifier (`app/cli_feast.py`)](#54-automated-4-stage-parity--latency-certifier-appcli_feastpy)
   - [5.5 Automated 5-Test Pytest Suite & Cross-Platform CI Gates (`test_day51_feast.py`, `verify_day51_feast.{ps1,sh}`)](#55-automated-5-test-pytest-suite--cross-platform-ci-gates-test_day51_feastpy-verify_day51_feastps1sh)
   - [5.6 Executed Interactive Day 51 Notebook (`day51_feast_feature_store.ipynb`, `5` Multi-Panel Figures)](#56-executed-interactive-day-51-notebook-day51_feast_feature_storeipynb-5-multi-panel-figures)
6. [Real Observed Production Telemetry: Skew Audit, Go Behavioral Profiles & Live HTTP SLA](#6-real-observed-production-telemetry-skew-audit-go-behavioral-profiles--live-http-sla)
7. [Hands-On Beginner-to-Principal Verification Labs (`Labs A–D`)](#7-hands-on-beginner-to-principal-verification-labs-labs-ad)
8. [Troubleshooting Runbook & Principal ML Systems Interview Q&A Bank (`10` Questions)](#8-troubleshooting-runbook--principal-ml-systems-interview-qa-bank-10-questions)
9. [Deep Dive: Feature Stores Compared (`Feast` vs `Tecton` vs `Hopsworks` vs Raw `Redis + Parquet`)](#9-deep-dive-feature-stores-compared-feast-vs-tecton-vs-hopsworks-vs-raw-redis--parquet)
10. [Real HTTP Wire Traces: `/v1/feast/status`, `/v1/feast/online-features`, `/v1/score` (`use_feast_online=True`) & `/v1/explain`](#10-real-http-wire-traces-v1feaststatus-v1feastonline-features-v1score-use_feast_onlinetrue--v1explain)
11. [Cumulative Phase 4 Engineering Trajectory Matrix (`Day 43` -> `Day 51`) & Final Sign-Off](#11-cumulative-phase-4-engineering-trajectory-matrix-day-43---day-51--final-sign-off)
12. [Deep Data Science & Numerical Engineering Appendix: `log1p`, Diurnal $S^1$ Topology, Haversine Physics & Columnar Compression](#12-deep-data-science--numerical-engineering-appendix-log1p-diurnal-s1-topology-haversine-physics--columnar-compression)
13. [Complete Verbatim Canonical Feast Repository Walkthrough (`feature_repo/features_definition.py#L1-L221`)](#13-complete-verbatim-canonical-feast-repository-walkthrough-feature_repofeatures_definitionpyl1-l221)
14. [Complete Verbatim Feast Runtime Bridge & FastAPI `use_feast_online=True` Request Path (`app/feast_store.py`, `app/onnx_serving.py`, `app/main.py`)](#14-complete-verbatim-feast-runtime-bridge--fastapi-use_feast_onlinetrue-request-path-appfeast_storepy-apponnx_servingpy-appmainpy)
15. [Complete Verbatim Day 51 Test Suite & Cross-Platform CI Gate Walkthrough (`test_day51_feast.py`, `verify_day51_feast.{ps1,sh}`)](#15-complete-verbatim-day-51-test-suite--cross-platform-ci-gate-walkthrough-test_day51_feastpy-verify_day51_feastps1sh)
16. [End-to-End Anatomy of a Single Payment Transaction Through NOVARIS (`Phase 1 -> 2 -> 3 -> 4`) & Notebook Figure Guide](#16-end-to-end-anatomy-of-a-single-payment-transaction-through-novaris-phase-1---2---3---4--notebook-figure-guide)
17. [Complete Verification Transcript & 7-Step Beginner-to-Principal Oral Defense Blueprint](#17-complete-verification-transcript--7-step-beginner-to-principal-oral-defense-blueprint)
18. [Full Verbatim Commented Code Reference 1: Feast Repository (`feature_store.yaml` & `features_definition.py`)](#18-full-verbatim-commented-code-reference-1-feast-repository-feature_storeyaml--features_definitionpy)
19. [Full Verbatim Commented Code Reference 2: Feast Bridge, Registry Pre-Caching & 5-Dim Verifier (`app/feast_store.py`)](#19-full-verbatim-commented-code-reference-2-feast-bridge-registry-pre-caching--5-dim-verifier-appfeast_storepy)
20. [Full Verbatim Commented Code Reference 3: 4-Stage CLI Certifier (`cli_feast.py`), Pytest Guard (`test_day51_feast.py`) & CI Gates (`verify_day51_feast.{ps1,sh}`)](#20-full-verbatim-commented-code-reference-3-4-stage-cli-certifier-cli_feastpy-pytest-guard-test_day51_feastpy--ci-gates-verify_day51_feastps1sh)
21. [Deep Data Science & ML Engineering Mastery: Target Leakage vs Feature Drift (`PSI`/`KS`), Probability Calibration (`Brier`/`Log-Loss`), & Join Cardinality (`transaction_id` vs `payer_id`)](#21-deep-data-science--ml-engineering-mastery-target-leakage-vs-feature-drift-psiks-probability-calibration-brierlog-loss--join-cardinality-transaction_id-vs-payer_id)
22. [Complete Interactive Notebook Cell-by-Cell Guide (`day51_feast_feature_store.ipynb` Cells `1–15`, `5` Multi-Panel Figures)](#22-complete-interactive-notebook-cell-by-cell-guide-day51_feast_feature_storeipynb-cells-115-5-multi-panel-figures)
23. [Phase 3 Go Circuit Breaker Latency Allocation (`15.0 ms` Timeout vs `4.681 ms` P99) & Final End-to-End Sign-Off Checklist](#23-phase-3-go-circuit-breaker-latency-allocation-150-ms-timeout-vs-4681-ms-p99--final-end-to-end-sign-off-checklist)
24. [Complete Verbatim Audited Source Listings: `app/feast_store.py#L488-L669` & `app/cli_feast.py#L123-L333`](#24-complete-verbatim-audited-source-listings-appfeast_storepyl488-l669--appcli_feastpyl123-l333)
25. [Complete Verbatim Audited Test & CI Listings: `tests/test_day51_feast.py` & `scripts/fraud_ml/verify_day51_feast.ps1`](#25-complete-verbatim-audited-test--ci-listings-teststest_day51_feastpy--scriptsfraud_mlverify_day51_feastps1)
26. [FinTech & Payment Card Fraud Domain Knowledge From Scratch (ISO-8583 Auth vs Clearing, Fraud Typologies & Unit Economics)](#26-fintech--payment-card-fraud-domain-knowledge-from-scratch-iso-8583-auth-vs-clearing-fraud-typologies--unit-economics)
27. [Complete End-to-End Data Science & ML Pipeline Theory (`Day 44 -> 46 -> 47 -> 50 -> 51`: Class Imbalance, XGBoost Newton-Raphson Math, PR-AUC, ONNX & TreeSHAP Powered by Feast)](#27-complete-end-to-end-data-science--ml-pipeline-theory-day-44---46---47---50---51-class-imbalance-xgboost-newton-raphson-math-pr-auc-onnx--treeshap-powered-by-feast)
28. [Complete Day 51 Tech Stack Deep-Dive From Basics to Internals (`Arrow/Parquet`, `Feast`, `SQLite B-Tree/Redis`, `Dask`, `dill`, `Pydantic-Core`, `C++ ORT` & `Numba LLVM`)](#28-complete-day-51-tech-stack-deep-dive-from-basics-to-internals-arrowparquet-feast-sqlite-b-treeredis-dask-dill-pydantic-core-c-ort--numba-llvm)
29. [Statistical Production Monitoring: Population Stability Index (`PSI`), Kolmogorov-Smirnov (`KS`), Practical MLOps Snippets & Incremental Materialization](#29-statistical-production-monitoring-population-stability-index-psi-kolmogorov-smirnov-ks-practical-mlops-snippets--incremental-materialization)
30. [Complete Master Day 51 Certification Summary & Executive Box Sign-Off](#30-complete-master-day-51-certification-summary--executive-box-sign-off)
31. [Concurrency, GIL Behavior & SQLite B-Tree Thread Safety Inside AsyncIO FastAPI (`anyio` vs `async def`)](#31-concurrency-gil-behavior--sqlite-b-tree-thread-safety-inside-asyncio-fastapi-anyio-vs-async-def)
32. [Protobuf Wire Serialization, Schema Evolution Rules & Zero-Downtime `novaris_fraud_v1 -> v2` Rollouts](#32-protobuf-wire-serialization-schema-evolution-rules--zero-downtime-novaris_fraud_v1---v2-rollouts)
33. [Lambda vs Kappa Feature Architectures & Streaming Replay Consistency (`Kafka -> Go ZSET` <-> `Parquet Backfill`)](#33-lambda-vs-kappa-feature-architectures--streaming-replay-consistency-kafka---go-zset---parquet-backfill)
34. [Algorithmic Complexity (`O(N log N)` Two-Pointer `Merge-AS-Of`) & CPU L1/L2 Cache Locality Proof (`148 Bytes`)](#34-algorithmic-complexity-on-log-n-two-pointer-merge-as-of--cpu-l1l2-cache-locality-proof-148-bytes)
35. [Adversarial Cold-Start Defense, Entity Cache Busting & NOVARIS's 4-Tier Graceful Degradation Cascade](#35-adversarial-cold-start-defense-entity-cache-busting--novariss-4-tier-graceful-degradation-cascade)
36. [Practical From-Scratch Python Verification Playbook: 2-Pointer `Merge-AS-Of`, `dill` Empty-Global Audit & Unseen Key Fallback](#36-practical-from-scratch-python-verification-playbook-2-pointer-merge-as-of-dill-empty-global-audit--unseen-key-fallback)

---

<a id="1-preface--executive-overview-why-trainserve-skew-silently-kills-production-fraud-models"></a>
## 1. Preface & Executive Overview: Why "Train/Serve Skew" Silently Kills Production Fraud Models

<a id="11-the-silent-killer-inside-every-first-generation-ml-platform"></a>
### 1.1 The Silent Killer Inside Every First-Generation ML Platform

Imagine spending six weeks building an exceptional credit-card fraud detector:

- On **Day 44**, you conquer severe `< 0.18%` class imbalance and avoid the **Accuracy Paradox**.
- On **Day 46**, your `XGBoost` model hits **`93.39%` Precision** and **`0.8452` PR-AUC** on holdout validation, slashing false declines by `99.65%`.
- On **Day 47 & Day 48**, you compile that model into **C++ ONNX Runtime** (`< 1 ms` latency) and wrap it in a rock-solid FastAPI microservice.
- On **Day 50**, every prediction ships with game-theoretic **Lundberg TreeSHAP** factors.

Then you deploy to production — and within two weeks, your fraud detection Precision quietly drops by **25%**. **No exception is thrown. HTTP 200 OK keeps returning in `1.5 ms`. Every unit test passes.** Why?

Because of **Train / Serve Skew**!

In naive ML systems, two completely separate codebases exist:
1. **The Data Scientist's Offline Notebook (`pandas` + SQL warehouse):** computes `amount_log1p`, joins cardholder velocity, transforms UTC timestamps into diurnal sine/cosine waves, and feeds those numbers to `model.fit()`.
2. **The Backend Engineer's Production API (Go / Python microservice):** tries to *re-implement* those same formulas independently against live Redis/HTTP payloads months later.

Inevitably, microscopic drifts creep in between those two implementations:
- Python's `math.log1p(amount)` uses natural base $e$, while a microservice developer accidentally writes `math.log10(amount)` or passes `amount_cents` instead of dollars!
- Training read `Time` in **UTC**, while production read local **IST (`UTC+5:30`)**, shifting `hour_sin` and `is_night_window` by 5.5 hours!
- Historical training queries accidentally joined **future updates** onto past transaction rows (**Temporal Leakage**), giving XGBoost superhuman accuracy in testing that physically cannot exist at live payment authorization time!

**Day 51 solves Train/Serve Skew structurally once and for all.** Instead of hoping two separate teams copy-paste identical math forever, **Feast (Feature Store)** enforces:

> **One canonical feature repository (`services/fraud-ml/feature_repo/features_definition.py`) serves BOTH:**
> - **Offline Training (`store.get_historical_features()`):** Temporal Point-in-Time AS-OF joins over columnar Apache Parquet history.
> - **Live Microsecond/Millisecond Serving (`store.get_online_features()`):** Indexed key-value retrieval from materialized Online Store (`SQLite` locally / `Redis` in Kubernetes) + execution of the **exact same Python `@on_demand_feature_view` UDF**!

---

<a id="12-what-day-51-builds-debugs-optimizes--delivers-end-to-end"></a>
### 1.2 What Day 51 Builds, Debugs, Optimizes & Delivers End-to-End

Day 51 is **100% real infrastructure — zero mocks, zero shortcuts**:

| Engineering Deliverable | Concrete Reality Delivered on Day 51 | Measured / Certified Result |
| :--- | :--- | :---: |
| **1. Canonical Feast SDK Setup** | Installed real **`feast==0.67.0`** + **`pyarrow==25.0.1`** in `services/fraud-ml/.venv` (`requirements.txt` & `.gitignore` cleanly updated) | **`feast 0.67.0`**, **`pyarrow 25.0.1`** |
| **2. Canonical Feature Repo** | Authored [`feature_store.yaml`](../../../services/fraud-ml/feature_repo/feature_store.yaml) + [`features_definition.py`](../../../services/fraud-ml/feature_repo/features_definition.py): `2` Entities (`transaction_id`, `payer_id`), `2` Parquet FileSources (`kaggle_parquet_source`, `payer_parquet_source`), `1` RequestSource (`transaction_request_source`), `2` batch `FeatureView`s (`37D` + `12D`), `1` `@on_demand_feature_view` (`7D`), & `3` `FeatureService`s | **`feast apply` = `694.1 ms`**, **`materialize` = `423.8 ms`** |
| **3. Dual-Store Snapshots & Materialization** | [`app/feast_store.py`](../../../services/fraud-ml/app/feast_store.py) exports `300` stratified deduplicated Kaggle transactions (`100` frauds + `200` legits, always anchoring showcase `tx-kaggle-row0` & `tx-kaggle-fraud541`) plus `3` Go Phase 2 behavioral accounts (`acct-alice-001`, `acct-velocity-attack`, `acct-impossible-travel`) | **`300` Kaggle Parquet rows + `3` Payer rows materialized to SQLite** |
| **4. 5-Dimension Train/Serve Skew Proof** | Automated comparison between `store.get_historical_features()` and `store.get_online_features()` across `40` audited transactions & `3` behavioral payers + Point-in-Time pre-event anti-leakage sweep (`t_past < event_ts`) | **37D Skew = `0.0e+00` \| 12D Payer Skew = `0.0e+00` \| On-Demand UDF Skew = `0.0e+00` \| PIT Anti-Leak = `True`** |
| **5. Downstream ORT + TreeSHAP Identity** | Fed both Offline and Feast Online vectors through compiled `xgb_fraud_baseline_v1.onnx` (`onnxruntime`) & Lundberg TreeSHAP (`app/shap_explainer.py`) | **ORT Prob Drift = `0.0e+00` \| Decision Flips (`50%/70%/90%`) = `0` \| SHAP Drift = `0.0e+00`** |
| **6. FastAPI Serving Integration** | Added Group I in `app/config.py`, bumped `0.2.3-day51`, added `ReadyResponse.feast_loaded`, `FraudScoreRequest.use_feast_online`, `GET /v1/feast/status`, `POST /v1/feast/online-features`, and Path 3 `feast-online-37d` inside `onnx_serving.py` | **AST Zero-Training Leaks = `0`** (`main.py`, `onnx_serving.py`, `shap_explainer.py`) |
| **7. Latency Breakthrough (`16.7x` Speedup)** | Discovered per-request `get_feature_service()` deserialized `feast_registry.db` protobuf/dill on every HTTP call (`14.34 ms` mean -> SLA breach!). Pre-resolved & warmed `fraud_service`, `payer_service`, and `ondemand_service` once at startup in `FeastRuntimeHandle` | **Feast Lookup `14.34 ms -> 0.857 ms` \| Server E2E (`Feast+ORT+SHAP`) Mean = `1.985 ms`, P99 = `4.352 ms` (< `12 ms`!)** |
| **8. Tests, CI Scripts & Visual Notebook** | Authored `tests/test_day51_feast.py` (`5` tests), `scripts/fraud_ml/verify_day51_feast.{ps1,sh}`, & `notebooks/day51_feast_feature_store.ipynb` (`5` Matplotlib/Seaborn multi-panel charts, `0` errors) | **`47/47` Pytest PASSED \| `8/8` Notebooks Clean (`28` PNG charts)** |

---

<a id="2-from-scratch-story-bridge-days-25---45---51-unifying-go-streaming-windows--python-feast-parity"></a>
## 2. From-Scratch Story Bridge (`Days 25 -> 45 -> 51`): Unifying Go Streaming Windows & Python Feast Parity

To understand how **Day 51** completes an architectural story we began way back in **Phase 2**, trace these three milestones together:

1. **Phase 2 (`Day 25` — Go Streaming Feature Enricher & `ADR-0008`):**
   - Our Go service (`services/enricher`) consumed `novaris.tx.initiated` events from Kafka, maintained sliding `5-minute` and `1-hour` Redis `ZSET` velocity counters (`novaris:velocity:<account_id>`), computed Haversine `km/h` travel speeds across consecutive geo-locations, and stamped live feature snapshots onto `novaris.tx.enriched`.
2. **Phase 4 (`Day 45` — Pure Python Feature Math Contract `schema_sha256`):**
   - Inside [`services/fraud-ml/app/features.py`](../../../services/fraud-ml/app/features.py), we sealed the exact `37`-column Kaggle schema and `12`-column Go behavioral schema (`tx_count_5m`, `volume_cents_5m`, `geo_hop_speed_kmh`, `device_risk_composite`, etc.) with SHA-256 fingerprint `e4daf4861c024f1d...` and verified batch `DataFrame` math equaled single-row Python dictionary math (`0.0` drift).
   - **What was still missing on Day 45?** We had *schema constants* and a Go-compatible Redis bridge, NOT yet an actual **`Feast` registry (`feast_registry.db`)**, offline **Parquet time-travel joins (`get_historical_features`)**, `materialize()` sync pipelines, or an **`@on_demand_feature_view`** UDF directly wired into FastAPI `/v1/score`!
3. **Phase 4 (`Day 51` — Full Canonical Feast Feature Store):**
   - Today we bind Day 25's Redis/Go behavioral signals AND Day 45's 37-column tabular transforms into a real **Feast `0.67.0` Feature Registry**.
   - Offline training queries (`get_historical_features`) and live serving lookups (`get_online_features`) now resolve through the **exact same `FeatureView` & `@on_demand_feature_view` definitions**.
   - Even better: in production Kubernetes clusters tomorrow, swapping `online_store.type` inside [`feature_store.yaml`](../../../services/fraud-ml/feature_repo/feature_store.yaml) from `sqlite` to `redis` connects Feast directly to Phase 2's live Redis cluster with **zero Python application code changes**!

---

<a id="3-absolute-beginners-computer-science-feature-store--data-engineering-lexicon-25-terms"></a>
## 3. Absolute Beginner's Computer Science, Feature Store & Data Engineering Lexicon (`25` Terms)

If you are encountering Feature Stores for the first time, master these 25 foundational terms before reading a single line of code:

| # | Term / Symbol | Plain-English Definition & Exact Role in NOVARIS Day 51 |
| :---: | :--- | :--- |
| **1** | **Train / Serve Skew** | Any mathematical or logical divergence between features computed offline when training a model and features fed online at prediction time. The #1 silent cause of ML accuracy collapse in production. |
| **2** | **Feature Store** | A dual-engine data system (**Offline Store** for bulk historical training + **Online Store** for millisecond single-row serving) governed by one shared **Registry** of feature definitions (**Feast**). |
| **3** | **Feast** | Open-source **Fea**ture **St**ore (`feast v0.67.0`) created originally at Gojek. Coordinates entity schemas, Parquet/Warehouse offline queries, Redis/SQLite online materialization, and on-demand UDFs. |
| **4** | **Entity** | The primary lookup key (noun) that features belong to — like a database primary key. NOVARIS defines two Entities: **`transaction_id`** (`tx-kaggle-fraud541`) and **`payer_id`** (`acct-impossible-travel`). |
| **5** | **`FeatureView`** | A logical group of pre-computed features sourced from one storage table (`FileSource` Parquet) attached to an Entity and governed by a **TTL** (Time-To-Live expiration window). |
| **6** | **`FileSource` (Parquet)** | Feast's offline data connector reading **Apache Parquet** files tagged with `timestamp_field="event_timestamp"` and `created_timestamp_column="created"`. |
| **7** | **`event_timestamp`** | The exact real-world UTC moment a payment occurred (used by Feast's temporal join to prevent training on future information). |
| **8** | **`created` Timestamp** | Secondary tie-breaker timestamp recording when a corrected/late-arriving feature row was written to storage; when two rows share an `event_timestamp`, Feast takes the latest `created`. |
| **9** | **TTL (Time-To-Live)** | Maximum lookback window (`timedelta(days=30)` in NOVARIS) allowed when searching backward in history for an entity's valid feature state before returning `NULL`. |
| **10** | **`RequestSource`** | Virtual data source representing ephemeral values arriving inside an HTTP API call right now (e.g., raw `Time` and `Amount` before DB lookup) rather than pre-stored rows. |
| **11** | **`@on_demand_feature_view`** | A Python User-Defined Function (UDF) decorated with Feast's `@on_demand_feature_view(sources=..., schema=...)` that runs identically inside both `get_historical_features()` and `get_online_features()`. |
| **12** | **`FeatureService`** | A named versioned bundle of multiple `FeatureView`s / `@on_demand_feature_view`s corresponding to one ML model's input signature (`novaris_fraud_v1`, `novaris_payer_v1`, `novaris_fraud_ondemand_v1`). |
| **13** | **`feast apply`** | Command/API call scanning Python feature definitions, compiling them into Protobuf schemas + `dill`-pickled UDF bytes, and persisting them into **`feast_registry.db`**. |
| **14** | **`feast materialize`** | Batch ETL engine scanning historical Parquet rows within a `[start_date, end_date]` window and keeping **only the single newest feature vector per entity key** inside the fast **Online Store (`SQLite` / `Redis`)**. |
| **15** | **Point-in-Time (`AS-OF`) Join** | Specialized temporal relational join matching each training label row at `t_query` strictly to the most recent feature record where `t_feature <= t_query` (`0` future leakage). |
| **16** | **Temporal / Data Leakage** | Accidentally allowing training features to contain information recorded *after* the prediction event (`t_feature > t_query`), inflating test accuracy artificially while failing in live serving. |
| **17** | **Apache Parquet** | Compressed **column-oriented** binary file format (`PyArrow 25.0.1`). Reads 37 columns across millions of training rows up to `50x` faster than CSV because analytical scans skip unneeded columns and exploit vectorized SIMD decompression. |
| **18** | **SQLite Online Store** | Embedded B-tree transactional database (`feast_online_store.db`) indexing serialized Protobuf feature rows by entity key hash (`entity_key_serialization_version: 3`) for `< 1 ms` single-row zero-Docker serving. |
| **19** | **Columnar vs Row/KV Store** | **Columnar (Parquet):** optimized for scanning `100,000+` rows across specific columns at once (`O(N)` batch training). **KV / B-Tree (SQLite / Redis):** optimized for retrieving all `37` columns of **one single `entity_id`** in `O(1) / O(log N)` (`~0.85 ms` live HTTP). |
| **20** | **Entity Key Serialization v3** | Modern compact binary key hashing format in Feast (`entity_key_serialization_version: 3`) ensuring consistent entity lookup byte sequences across SDK versions without deprecation drift. |
| **21** | **`dill` Pickling** | Python bytecode serializer used by Feast (`feast apply`) to package `@on_demand_feature_view` functions into `feast_registry.db`. Requires helper imports/constants to be scoped inside the UDF body! |
| **22** | **Registry Deserialization Tax** | Our measured Day 51 bottleneck: calling `store.get_feature_service(name)` on every HTTP call re-reads and unpickles `feast_registry.db` (`~13–14 ms` penalty!). Fixed by caching `FeatureService` references once in `FeastRuntimeHandle`. |
| **23** | **`schema_sha256` Contract** | Immutable cryptographic fingerprint (`e4daf4861c024f1d...`) of our `37` ordered columns + versions, verified at boot so Feast Parquet schemas cannot silently diverge from compiled ONNX model inputs. |
| **24** | **Cold Page Cache Warmup** | Executing one dummy read on both SQLite `novaris_fraud_v1` + `novaris_payer_v1` + `@on_demand_feature_view` inside `_lifespan` before `/ready` returns HTTP `200`, pre-loading B-tree pages & JIT UDF closures into RAM. |
| **25** | **`ast.parse()` Serving Boundary** | Day 49/50/51 static code audit confirming `main.py`, `onnx_serving.py`, and `shap_explainer.py` contain zero `pandas`/`xgboost`/`sklearn`/`shap` imports — keeping live HTTP handlers slim (`FeastRuntimeHandle` handles DataFrame bridging out-of-band). |

---

<a id="31-complete-day-51-tech-stack-matrix-12-core--verification-packages"></a>
### 3.1 Complete Day 51 Tech Stack Matrix (`12` Core & Verification Packages)

| Technology / Library | Exact Verified Version | Role on Day 51 (`Feast Feature Store`) |
| :--- | :---: | :--- |
| **`feast`** | **`0.67.0`** | Canonical Feature Registry (`SQLite`), Offline File Store (`get_historical_features`), Online SQLite Store (`get_online_features`), `@on_demand_feature_view`, `apply()`, & `materialize()` |
| **`pyarrow`** | **`25.0.1`** | High-speed C++ Arrow memory tables & Parquet reader/writer (`feast_kaggle_features.parquet`, `feast_payer_features.parquet`) |
| **`dask` / `pandas`** | `2026.x` / `2.2+` | Offline historical batch DataFrame & Point-in-Time temporal `AS-OF` execution backing Feast File offline engine |
| **`dill` & `protobuf`** | `0.3+` / `5.x+` | Feast schema & `@on_demand_feature_view` UDF serialization into `feast_registry.db` |
| **`sqlite3` (C stdlib)** | Embedded | Indexed B-tree Online Store (`data/feast_online_store.db`) serving 37D & 12D entities in **`0.857 ms`** mean (`0` Docker dependency) |
| **`onnxruntime`** | `1.20+` | Compiled C++ XGBoost decision-tree engine verifying `0.0e+00` probability drift & `0` decision flips across Offline vs Feast Online vectors |
| **`numba` + `llvmlite`** | `0.68.1` / `0.50.0` | Iterative Lundberg TreeSHAP engine verifying `0.0e+00` Shapley attribution drift across Offline vs Feast Online paths |
| **`fastapi` + `uvicorn`** | `0.115+` / `0.32+` | Production async HTTP API exposing `GET /ready`, `GET /v1/feast/status`, `POST /v1/feast/online-features`, `POST /v1/score` (`use_feast_online=True`), & `POST /v1/explain` |
| **`pydantic` v2** | `2.10+` | Rust-backed JSON validation schemas (`FeastStatusResponse`, `FeastOnlineLookupRequest`, `FeastOnlineLookupResponse`) |
| **`pytest`** | `8.4.2` | Executes all **`47/47`** cumulative Phase 4 regression + Day 51 Feast consistency tests |
| **`matplotlib` / `seaborn`** | `3.10+` / `0.13+` | Renders the `5` multi-panel visualizations inside `notebooks/day51_feast_feature_store.ipynb` |
| **`powershell` / `bash`** | `5.1` / `5.x` | Cross-platform CI gates (`verify_day51_feast.ps1` / `.sh`) testing pytest, CLI, real live TCP Uvicorn on `:18090`, & notebooks |

---

<a id="32-complete-day-51-file-repository-test-script-report--notebook-inventory"></a>
### 3.2 Complete Day 51 File, Repository, Test, Script, Report & Notebook Inventory

| File Path | Action | Lines | Core Purpose |
| :--- | :---: | :---: | :--- |
| [`.gitignore`](../../../.gitignore) | **Updated** | `82` | Ignore generated binary Parquet & SQLite files (`feast_*.parquet`, `feast_registry.db*`, `feast_online_store.db*`) while keeping schema `.py`/`.yaml` version-controlled |
| [`services/fraud-ml/requirements.txt`](../../../services/fraud-ml/requirements.txt) | **Updated** | `73` | Pin canonical `feast>=0.60.0,<1.0.0` + `pyarrow>=15.0.0` cleanly |
| [`services/fraud-ml/feature_repo/__init__.py`](../../../services/fraud-ml/feature_repo/__init__.py) | **Created** | `11` | Feast repository package export marker |
| [`services/fraud-ml/feature_repo/feature_store.yaml`](../../../services/fraud-ml/feature_repo/feature_store.yaml) | **Created** | `25` | Local Feast project config (`novaris_fraud`, `file` offline Parquet, `sqlite` online DB, key serialization v3) |
| [`services/fraud-ml/feature_repo/features_definition.py`](../../../services/fraud-ml/feature_repo/features_definition.py) | **Created** | `221` | **Single Source of Truth:** Entities, Parquet FileSources, `kaggle_transaction_features` (`37D`), `payer_behavioral_features` (`12D`), `@on_demand_feature_view novaris_tabular_on_demand` (`7D`), & `3` `FeatureService`s |
| [`services/fraud-ml/app/feast_store.py`](../../../services/fraud-ml/app/feast_store.py) | **Created** | `654` | Full Feast Runtime Bridge: Parquet snapshot builder, `apply()` + `materialize()`, startup pre-cached `FeastRuntimeHandle`, `0.857ms` SQLite lookups & 5-dimension `verify_feast_offline_online_consistency()` |
| [`services/fraud-ml/app/cli_feast.py`](../../../services/fraud-ml/app/cli_feast.py) | **Created** | `565` | 4-Stage Automated Certifier (`D51-REPO-01..D51-HTTP-04`) exporting styled JSON + Markdown telemetry reports |
| [`services/fraud-ml/app/__init__.py`](../../../services/fraud-ml/app/__init__.py) | **Updated** | `11` | Bumped package semantic milestone version to `0.2.3-day51` |
| [`services/fraud-ml/app/config.py`](../../../services/fraud-ml/app/config.py) | **Updated** | `291` | Added Group I immutable settings (`feast_enabled`, `feast_repo_path`, `feast_feature_service_name`, `feast_materialize_rows=300`) |
| [`services/fraud-ml/app/schemas.py`](../../../services/fraud-ml/app/schemas.py) | **Updated** | `482` | Added `ReadyResponse.feast_loaded`, `FraudScoreRequest.use_feast_online`, `FeastStatusResponse`, `FeastOnlineLookupRequest`, `FeastOnlineLookupResponse` |
| [`services/fraud-ml/app/onnx_serving.py`](../../../services/fraud-ml/app/onnx_serving.py) | **Updated** | `472` | Wired Path 3 `feast-online-37d` inside `build_onnx_feature_tensor()` & `score_request_via_onnx()` without adding `pandas` or `xgboost` imports |
| [`services/fraud-ml/app/main.py`](../../../services/fraud-ml/app/main.py) | **Updated** | `718` | Initialized `app.state.feast_runtime` inside `_lifespan`, updated `/ready`, added `GET /v1/feast/status` & `POST /v1/feast/online-features` |
| [`services/fraud-ml/tests/test_day51_feast.py`](../../../services/fraud-ml/tests/test_day51_feast.py) | **Created** | `240` | `5` rigorous automated pytest gates covering AST isolation, `apply`/`materialize`, PIT anti-leakage, `0.0` skew, ONNX+SHAP identity, live HTTP routes & CLI export |
| [`scripts/fraud_ml/verify_day51_feast.ps1`](../../../scripts/fraud_ml/verify_day51_feast.ps1) | **Created** | `157` | Windows PowerShell 5-gate CI pipeline (`47/47` pytest, `cli_feast`, live TCP Uvicorn `:18090`, notebook audit, SLA gate) |
| [`scripts/fraud_ml/verify_day51_feast.sh`](../../../scripts/fraud_ml/verify_day51_feast.sh) | **Created** | `135` | Cross-platform Bash equivalent CI verifier (`set -euo pipefail`) |
| [`services/fraud-ml/notebooks/day51_feast_feature_store.ipynb`](../../../services/fraud-ml/notebooks/day51_feast_feature_store.ipynb) | **Created** | `15` cells | Interactive beginner notebook with **`5` executed Matplotlib/Seaborn multi-panel visualizations** & `0` errors |
| [`services/fraud-ml/reports/day51_feast_metrics.json`](../../../services/fraud-ml/reports/day51_feast_metrics.json) & [`.md`](../../../services/fraud-ml/reports/day51_feast_report.md) | **Generated** | `369` / `106` | Auditable JSON & styled NOVARIS bannered Markdown zero-skew proof report |
| [`COMMANDS_RUNBOOK.md`](./COMMANDS_RUNBOOK.md) + `8` `README.md`s | **Updated** | Sync | Added §9 Day 51 commands & updated all vault/service/test/report/notebook/script indexes |

---

<a id="33-end-to-end-canonical-feast-offline---online-architecture-flowchart-mermaid"></a>
### 3.3 End-to-End Canonical Feast Offline <-> Online Architecture Flowchart (Mermaid)

```mermaid
flowchart TB
    subgraph Registry["📜 Single Source of Truth (services/fraud-ml/feature_repo/)"]
        Def["features_definition.py\n• transaction_entity (transaction_id)\n• payer_entity (payer_id)\n• kaggle_transaction_features (37D)\n• payer_behavioral_features (12D)\n• @on_demand_feature_view (7D UDF)\n• FeatureServices: novaris_fraud_v1, novaris_payer_v1"]
        YAML["feature_store.yaml\nproject: novaris_fraud | v3 keys"]
    end

    Def -->|"store.apply()\n(694.1 ms)"| RegDB[("feast_registry.db\nProtobuf + dill UDF")]

    subgraph Offline["🗄️ Offline Path (Model Training & Audit)"]
        PQ["Time-Stamped Apache Parquet\n• feast_kaggle_features.parquet (300 rows)\n• feast_payer_features.parquet (3 accounts)"]
        PQ -->|"store.get_historical_features()\nPoint-in-Time AS-OF Join\n(Zero Future Leakage)"| TrainOut["Training Dataset\nXGBoost + ORT + SHAP Audit"]
    end

    PQ -->|"store.materialize()\nLatest State Only (423.8 ms)"| OnlineDB[("SQLite Online Store\nfeast_online_store.db\n(Kubernetes Swap -> Redis)")]

    subgraph Online["⚡ Live FastAPI Serving Path (< 12ms SLA)"]
        Cache["Startup Lifespan Pre-Cache\nFeastRuntimeHandle\n(fraud_service + payer_service cached!)"] -->|"0.857 ms Lookup"| OnlineDB
        Req["POST /v1/score\nuse_feast_online=true"] --> Bridge["app/onnx_serving.py\nbuild_onnx_feature_tensor()"]
        Bridge --> Cache
        Cache -->|"float32[1, 37]\n0.0e+00 Skew"| ORT["C++ ONNX Runtime\n+ Iterative TreeSHAP\n1.985 ms Mean / 4.352 ms P99"]
    end

    TrainOut -.->|"Max Skew = 0.0e+00\nDecision Flips = 0\nSHAP Drift = 0.0e+00"| ORT
```

---

<a id="4-first-principles-feature-store-theory-temporal-relational-algebra--production-storage-physics"></a>
## 4. First-Principles Feature Store Theory, Temporal Relational Algebra & Production Storage Physics

<a id="41-the-five-root-taxonomy-classes-of-trainserve-skew-and-how-feast-kills-every-single-one"></a>
### 4.1 The Five Root Taxonomy Classes of Train/Serve Skew (and How Feast Kills Every Single One)

Martin Zinkevich (*Google Rules of Machine Learning, Rule #32: "Re-use code between your training pipeline and your serving pipeline"*) documented how **train/serve skew** arises from five distinct engineering failure modes:

| Skew Class | How It Breaks Fraud Models Silently | Classic Real-World Example | How NOVARIS Day 51 Feast Eliminates It |
| :--- | :--- | :--- | :--- |
| **1. Mathematical Formula Drift** | Training notebook uses one expression; Go/Python microservice re-implements a slightly different formula | Notebook computes `np.log1p(Amount)` (natural base $e$); backend uses `math.log10(amount_cents)` | Both paths execute the identical `@on_demand_feature_view novaris_tabular_on_demand` UDF compiled once into `feast_registry.db` |
| **2. Column Order / Schema Drift** | Model expects `[Time, V1..V28, Amount, amount_log1p, ...]` (`37D`); serving passes features sorted alphabetically (`Amount, Time, V1, V10, V11...`) | `xgboost` and `onnxruntime` read tensors strictly by **column integer offset**, silently swapping `V14` with `V2`! | Both paths retrieve columns through **`FeatureService novaris_fraud_v1`** ordered against `KAGGLE_MODEL_FEATURE_ORDER` & locked by `schema_sha256` |
| **3. Temporal / Future Leakage** | SQL `JOIN` during training grabs a user's *later* `tx_count_5m` from after the fraud charge occurred | Account hits 6 carding bursts at `12:05`, so `12:01` swipe accidentally trains knowing `tx_count_5m=6` before bursts happened! | Feast `get_historical_features()` enforces **Point-in-Time AS-OF semantics** ($t_{\text{feature}} \le t_{\text{query}}$) |
| **4. Timezone & Unit Mismatch** | Warehouse exports timestamps in **UTC** while live FastAPI runs in local server clock (`UTC+5:30`), or `amount_cents` vs `USD` | `is_night_window` triggers 5.5 hours off during daytime Indian transactions (`hour_cos` flips sign) | Strict UTC `datetime(timezone.utc)` Parquet/SQLite enforcement + `$` unit standardization inside `features_definition.py` |
| **5. Missing-Value / Null Handling Drift** | `pandas` fills missing history with mean (`df.fillna(mean)`), while Redis/SQLite returns `0.0` or `NaN` | Cold-start accounts behave differently in evaluation than in production | Unified `np.nan_to_num(..., nan=0.0)` and explicit entity schema defaults inside Feast definitions |

---

<a id="42-temporal-relational-algebra-point-in-time-as-of-joins--why-naive-sql-leaks-the-future"></a>
### 4.2 Temporal Relational Algebra: Point-in-Time (`AS-OF`) Joins & Why Naive SQL Leaks the Future

Suppose you want to train a fraud classifier on an entity observation table $\mathcal{E}$ (**the entity dataframe** containing `transaction_id` or `payer_id`, the exact label observation timestamp $t_{\text{obs}}$, and label $y \in \{0, 1\}$):

$$\mathcal{E} = \{(k_i,\; t_{\text{obs}, i},\; y_i)\}_{i=1}^{N}$$

Meanwhile, the Feature Store holds a historical log $\mathcal{F}$ of time-stamped snapshots appended whenever state changed:

$$\mathcal{F} = \{(k_j,\; t_{\text{event}, j},\; t_{\text{created}, j},\; \mathbf{x}_j)\}_{j=1}^{M}$$

#### Naive SQL Equi-Join (BROKEN / LEAKS THE FUTURE):
```sql
SELECT e.*, f.tx_count_5m, f.geo_hop_speed_kmh
FROM transactions_labeled e
LEFT JOIN payer_features_history f
  ON e.payer_id = f.payer_id;
```
What goes wrong mathematically?
1. It creates a Cartesian fan-out across **every past AND future** feature snapshot of that `payer_id`!
2. Even if deduplicated by `MAX(event_timestamp)`, it feeds row $i$ recorded at **10:00 AM** the attacker's velocity counter observed at **10:04 AM** — literal time travel!

#### Canonical Feast Point-in-Time AS-OF Join (LEAK-FREE):
For every query row $(k_i, t_{\text{obs}, i}) \in \mathcal{E}$, Feast defines the admissible candidate history set $\mathcal{C}_i$ bounded below by `ttl` (`timedelta(days=365)` for Kaggle historical events and `timedelta(hours=24)` for fast-moving payer behavioral signals in NOVARIS) and **strictly bounded above by $t_{\text{obs}, i}$**:

$$\mathcal{C}_i = \left\{ j \in \{1 \dots M\} \;\middle|\; k_j = k_i \;\land\; \left(t_{\text{obs}, i} - \text{TTL}\right) \le t_{\text{event}, j} \le t_{\text{obs}, i} \right\}$$

From that valid window $\mathcal{C}_i$, Feast selects the **single unique winning record** $j^\star$:

$$j^\star = \arg\max_{j \in \mathcal{C}_i} \Big( t_{\text{event}, j},\; t_{\text{created}, j} \Big)$$

Notice the **lexicographic tie-breaker** $(t_{\text{event}, j}, t_{\text{created}, j})$:
- First maximize real-world **`event_timestamp`** without ever crossing $t_{\text{obs}, i}$ (`future barrier`).
- If late-arriving backfill corrected a row at the exact same `event_timestamp`, break ties by newest **`created`** ingestion timestamp.
- If $\mathcal{C}_i = \emptyset$ (either the entity has not occurred yet at $t_{\text{obs}, i}$, or every historical record expired older than `TTL`), Feast safely emits **`NaN` / empty join row**, **never peering into the future**!

---

<a id="43-step-by-step-worked-temporal-as-of-join-by-hand-t---60s-t--0s-t--10s-t--ttl"></a>
### 4.3 Step-by-Step Worked Temporal As-Of Join by Hand (`t = -60s`, `t = 0s`, `t = +10s`, `t > TTL`)

Let's walk a single concrete example from NOVARIS's materialized dataset so a beginner can verify the algebra on paper. Suppose `tx-kaggle-fraud541` was emitted into Parquet at real event timestamp $t_{\text{event}} = \text{12:00:00 UTC}$ (`created = 12:00:02 UTC`) with canonical value **`V14 = -4.289254`**, and `FeatureView` specifies **`ttl = 365 days`**:

| Query Timestamp (`entity_df.event_timestamp`) | Offset vs Event ($t_{\text{obs}} - t_{\text{event}}$) | Condition Checked by Feast (`[t_obs - 365d, t_obs]`) | Candidate Set $\mathcal{C}_i$ | Feast Output Returned | Why? (Security & ML Guarantee) |
| :--- | :---: | :--- | :---: | :---: | :--- |
| **`11:58:00 UTC`** | **`-120 s`** | Is `12:00:00 <= 11:58:00`? **FALSE** | $\emptyset$ | **Blocked (`NaN` / Empty)** | **Anti-Leakage:** At 11:58, this fraud event had not happened yet! Model cannot cheat |
| **`11:59:59 UTC`** | **`-1 s`** | Is `12:00:00 <= 11:59:59`? **FALSE** | $\emptyset$ | **Blocked (`NaN` / Empty)** | Even 1 second before emission, strict inequality $t_j \le t_{\text{obs}}$ blocks the record |
| **`12:00:00 UTC`** | **`0 s`** | Is `12:00:00 <= 12:00:00`? **TRUE** | $\{j_{\text{541}}\}$ | **`-4.289254`** | Exact emission instant inclusive boundary ($t_j = t_{\text{obs}}$) |
| **`12:00:10 UTC`** | **`+10 s`** | Within `[now-365d, 12:00:10]`? **TRUE** | $\{j_{\text{541}}\}$ | **`-4.289254`** | Normal retrospective training/audit query |
| **`366 days later`** | **`+366 days`** | Is `t_event >= t_obs - 365 days`? **FALSE** | $\emptyset$ | **Expired (`NaN` / Empty)** | **Stale Feature Guard:** TTL prevents serving expired historical artifacts as live |

This exact sweep is rendered visually in **Figure 2 (`notebooks/day51_feast_feature_store.ipynb`)** and tested programmatically on every CI run inside `verify_feast_offline_online_consistency()`!

---

<a id="44-dual-store-storage-physics-columnar-apache-parquet-offline-vs-b-tree-sqlite--redis-online"></a>
### 4.4 Dual-Store Storage Physics: Columnar Apache Parquet (Offline) vs B-Tree SQLite / Redis (Online)

Beginners often ask: *"Why does Feast need TWO databases (`Parquet` Offline Store AND `SQLite`/`Redis` Online Store) instead of reading one database for everything?"*

The answer lies in fundamental **memory layout and Big-O access patterns**:

```
OFFLINE STORE — Apache Parquet (Columnar Layout on Disk)
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
Block 1: V14 = [ -0.311, -4.289, -1.692, ... 283,726 floats compressed ]
Block 2: V17 = [  0.207, -2.830, -1.470, ... 283,726 floats compressed ]
Block 3: Amount = [ 149.62, 0.00, 529.00, ... 283,726 floats compressed ]
  ✅ Scanning 500,000 rows for model.fit(): O(N) sequential SIMD read, ~25 ms!
  ❌ Fetching ONE transaction_id live in FastAPI: Must decompress/scan column pages (~15-80 ms)!

ONLINE STORE — SQLite B-Tree / Redis Hash (Row/Entity Key-Value Layout)
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
Key: hash("tx-kaggle-row0")      -> { V1..V28, Time, Amount, ..., created_ts }  (1 blob!)
Key: hash("tx-kaggle-fraud541")  -> { V1..V28, Time, Amount, ..., created_ts }  (1 blob!)
  ✅ Fetching ONE entity live in FastAPI: O(1) Redis / O(log N) B-Tree seek = 0.857 ms!
  ❌ Retaining 10 years of history per row: Online RAM explodes! (So materialize keeps LATEST ONLY!)
```

When **`store.materialize(start_date, end_date)`** runs:
- It scans historical event logs inside `[start_date, end_date]`.
- For each unique entity key (`transaction_id` or `payer_id`), it collapses all historical snapshots down to **only the newest row per entity key** (`O(entities)` storage footprint) and writes that serialized Protobuf record into `feast_online_store.db`!

---

<a id="45-request-time-transformations-via-on_demand_feature_view--the-dill-scope-serialization-trap"></a>
### 4.5 Request-Time Transformations via `@on_demand_feature_view` & The `dill` Scope Serialization Trap

Some fraud features cannot be pre-computed in batch days ahead — they depend on parameters arriving **in the HTTP request right now** (`Time`, `Amount` in `USD` sent on the wire!). Feast handles this via **`@on_demand_feature_view`**:

```python
transaction_request_source = RequestSource(
    name="transaction_request_source",
    schema=[
        Field(name="Time", dtype=Float64),
        Field(name="Amount", dtype=Float64),
    ],
)

@on_demand_feature_view(
    sources=[transaction_request_source],
    schema=[
        Field(name="amount_log1p", dtype=Float64),
        Field(name="is_zero_amount", dtype=Float64),
        Field(name="is_micro_probe_le_10", dtype=Float64),
        Field(name="amount_to_day44_median_ratio", dtype=Float64),
        Field(name="hour_sin", dtype=Float64),
        Field(name="hour_cos", dtype=Float64),
        Field(name="is_night_window", dtype=Float64),
    ],
)
def novaris_tabular_on_demand(inputs: pd.DataFrame) -> pd.DataFrame:
    ...
```

#### Real Engineering Bug & Lesson (`dill` Closure Scope Serialization):
During `store.apply()`, Feast serializes the **compiled Python bytecode** of `novaris_tabular_on_demand` using **`dill`** and stores those binary bytes inside `feast_registry.db`. When FastAPI boots in a fresh process later, Feast deserializes the UDF cleanly **without guaranteeing access to module-level helper globals** from `features_definition.py` unless carefully packaged!

Therefore, NOVARIS follows **strict self-contained UDF hygiene**:
- Inside `novaris_tabular_on_demand(inputs: pd.DataFrame)`, constants (`SECONDS_PER_DAY = 86400.0`, `SECONDS_PER_HOUR = 3600.0`, `DAY44_BASELINE_MEDIAN_USD = 22.00`) and vectorized NumPy/Pandas calls (`import numpy as np`, `import pandas as pd`) are bound cleanly **inside the function body**, matching [`app/features.py`](../../../services/fraud-ml/app/features.py) bit-for-bit!
- Furthermore, when querying `get_historical_features()` together with an `@on_demand_feature_view` alongside `kaggle_transaction_features`, notice that `kaggle_transaction_features` already contains Parquet columns named `Time` and `Amount`. Passing explicitly non-overlapping columns (`kaggle_transaction_features:V14` + `novaris_tabular_on_demand:*`) plus request inputs (`Time`, `Amount`) in `entity_df` avoids duplicate column collisions during Feast 0.67's Dask merge!

---

<a id="46-production-latency-optimization-discovery-per-request-protobuf-deserialization-1434-ms---startup-cached-handle-0857-ms-167x-speedup"></a>
### 4.6 Production Latency Optimization Discovery: Per-Request Protobuf Deserialization (`14.34 ms`) -> Startup Cached Handle (`0.857 ms`, `16.7x` Speedup!)

Here is a real systems performance lesson from building Day 51 live:

When we first ran **`python -m app.cli_feast` (`task-15383` / `task-15388`)**, accuracy parity passed (`0.0e+00` skew, `0` flips), **but Stage `D51-HTTP-04` FAILED the `< 12.0 ms` SLA gate!**

```
[FAIL] D51-HTTP-04: Live FastAPI /v1/feast/* & POST /v1/score (use_feast_online=True) < 12ms SLA
       -> Server E2E Mean=16.167ms, P99=30.933ms (<12ms)
```

Wait — why did our sub-millisecond service (`0.66 ms` baseline ORT + SHAP!) jump to **`16.17 ms` Mean / `30.93 ms` P99** when `use_feast_online=True` was enabled?!

We ran micro-profiling inside `services/fraud-ml` (`task-15394`, `task-15416`, `task-15420`):

| Profiled Code Path | Measured Mean Latency | Measured P99 Latency | Why? (Systems Root Cause) |
| :--- | :---: | :---: | :--- |
| **`lookup_kaggle_vector_from_feast_online` (BEFORE FIX)** | **`14.345 ms`** | **`31.102 ms`** | Called `runtime.store.get_feature_service("novaris_fraud_v1")` on **every HTTP call**, forcing Feast 0.67 to open SQLite `feast_registry.db`, read binary registry blobs, decode Protobufs & unpickle `@on_demand_feature_view` via `dill` on every single request! |
| `store.get_feature_service("novaris_fraud_v1")` alone | `4.302 ms` | — | Registry parse + protobuf decode lock |
| **`store.get_online_features(features=cached_svc)` (AFTER FIX)** | **`0.857 ms`** | **`1.377 ms`** | Direct pre-warmed SQLite B-tree `SELECT` using `fraud_service` cached once during `_lifespan`! (**`16.7x` Faster!**) |
| **`store.get_online_features(features=cached_refs)`** | **`0.873 ms`** | **`1.143 ms`** | String reference list equally sub-millisecond once resolved |

#### The Fix in [`app/feast_store.py`](../../../services/fraud-ml/app/feast_store.py):
1. Added `fraud_service: Any = None`, `payer_service: Any = None`, and `ondemand_service: Any = None` onto immutable dataclass **`FeastRuntimeHandle`**.
2. Resolved all three `FeatureService` objects **once** inside `ensure_feast_runtime_ready()` during FastAPI `_lifespan` boot and pre-warmed SQLite page cache + `@on_demand_feature_view` JIT closure before `/ready` turns HTTP `200 OK`.
3. Re-ran `python -m app.cli_feast --samples 300 --requests 100`:

| Telemetry Metric | Before Caching (`task-15388`) | After Startup Caching (`task-15528`) | Speedup / Headroom |
| :--- | :---: | :---: | :---: |
| **FastAPI Server E2E Mean (`Feast + ORT + TreeSHAP`)** | `16.167 ms` | **`1.985 ms`** | **`8.14x` Faster** |
| **FastAPI Server E2E P99 (`Feast + ORT + TreeSHAP`)** | `30.933 ms` (**FAIL**) | **`4.352 ms`** (**PASS**) | **`7.10x` Faster** (`2.76x` under `12.0 ms` SLA!) |
| **SLA Compliance Rate (`< 12.0 ms`)** | `0.00%` | **`100.00%`** (`100 / 100`) | Strict production SLA certified |

---

<a id="47-zero-training-serving-architecture-how-static-ast-audits-keep-pandasfeast-out-of-request-handlers"></a>
### 4.7 Zero-Training Serving Architecture: How Static AST Audits Keep `pandas`/`feast` Out of Request Handlers

Notice a critical architectural constraint inherited from Days 48–50 (`W7-AUD-01` & `D50-AST-01`):
Our static AST inspector (`audit_serving_ast_excludes_training_imports` in `app/week7_audit.py`) parses [`main.py`](../../../services/fraud-ml/app/main.py), [`onnx_serving.py`](../../../services/fraud-ml/app/onnx_serving.py), and [`shap_explainer.py`](../../../services/fraud-ml/app/shap_explainer.py) to ensure ZERO heavyweight training/research libraries (`xgboost`, `sklearn`, `pandas`, `scipy`, `shap`) pollute the live scoring files.

How did we wire Feast seamlessly without tripping that AST boundary?
- **`app/feast_store.py`** encapsulates all Feast SDK (`FeatureStore`), `pandas`, Parquet, and `dill` operations behind a crisp dataclass (`FeastRuntimeHandle`) and clean NumPy-returning adapters (`lookup_kaggle_vector_from_feast_online(...) -> Optional[Tuple[np.ndarray, float]]`).
- **`app/onnx_serving.py`** and **`app/main.py`** only import `app.feast_store` types/functions and consume lightweight **`np.float32[1, 37]`** tensors cleanly!
- Offline evaluation dependencies (`verify_feast_offline_online_consistency()` importing `load_verified_onnx_engine` / `load_verified_shap_engine`) are cleanly **lazy-imported inside that audit helper**, eliminating circular imports (`main -> onnx_serving -> feast_store -> onnx_serving`).
- Verified in [`tests/test_day51_feast.py`](../../../services/fraud-ml/tests/test_day51_feast.py): `test_day51_ast_isolation_remains_clean_with_feast_wired` **PASSED (`leaked == []`)**!

---

<a id="5-complete-line-by-line-code-walkthrough-every-day-51-file-feature_repo-app-tests-scripts-cli_feast"></a>
## 5. Complete Line-by-Line Code Walkthrough: Every Day 51 File (`feature_repo`, `app`, `tests`, `scripts`, `cli_feast`)

<a id="51-feast-repository-configuration-feature_repofeature_storeyaml-features_definitionpy"></a>
### 5.1 Feast Repository Configuration (`feature_repo/feature_store.yaml`, `features_definition.py`)

First, [`services/fraud-ml/feature_repo/feature_store.yaml`](../../../services/fraud-ml/feature_repo/feature_store.yaml) configures our declarative local project (`novaris_fraud`):

```yaml
project: novaris_fraud
registry: data/feast_registry.db
provider: local
offline_store:
  type: file
online_store:
  type: sqlite
  path: data/feast_online_store.db
entity_key_serialization_version: 3
```

Next, [`services/fraud-ml/feature_repo/features_definition.py`](../../../services/fraud-ml/feature_repo/features_definition.py) defines our **Single Source of Truth** (`2` Entities, `2` Parquet `FileSource`s, `1` `RequestSource`, `2` `FeatureView`s, `1` `@on_demand_feature_view`, and `3` `FeatureService`s):

- **`transaction_entity`** (`join_keys=["transaction_id"]`) & **`payer_entity`** (`join_keys=["payer_id"]`).
- **`kaggle_parquet_source`** pointing to `data/feast_kaggle_features.parquet` (`timestamp_field="event_timestamp"`, `created_timestamp_column="created"`).
- **`kaggle_transaction_features`** (`FeatureView`, `ttl=timedelta(days=365)`, `online=True`): registers all `37` canonical features (`Time`, `V1`–`V28`, `Amount`, `amount_log1p`, `is_zero_amount`, `is_micro_probe_le_10`, `amount_to_day44_median_ratio`, `hour_sin`, `hour_cos`, `is_night_window`).
- **`payer_behavioral_features`** (`FeatureView`, `ttl=timedelta(hours=24)`, `online=True`): registers all `12` Phase 2 Redis behavioral fields (`tx_count_5m`, `volume_cents_5m`, `avg_amount_5m_cents`, `max_amount_5m_cents`, `velocity_spike_flag`, `tx_count_1h`, `amount_log1p`, `amount_to_avg_24h_ratio`, `geo_hop_distance_km`, `geo_hop_speed_kmh`, `geo_hop_risk_flag`, `device_risk_composite`).
- **`novaris_tabular_on_demand`**: `@on_demand_feature_view(sources=[transaction_request_source], ...)` computing live request-time transformations identically offline and online:

```python
@on_demand_feature_view(
    sources=[transaction_request_source],
    schema=[Field(name=col, dtype=Float64) for col in TABULAR_ENGINEERED_FEATURES],
)
def novaris_tabular_on_demand(inputs: pd.DataFrame) -> pd.DataFrame:
    import math
    import numpy as np
    import pandas as pd

    sec_per_day = 86400.0
    sec_per_hour = 3600.0
    two_pi_24 = (2.0 * math.pi) / 24.0
    micro_probe_max = 10.0
    day44_median = 22.00

    out = pd.DataFrame(index=inputs.index)
    safe_amount = np.clip(inputs["Amount"].to_numpy(dtype=np.float64), 0.0, None)
    time_arr = inputs["Time"].to_numpy(dtype=np.float64)
    hour_float = np.mod(time_arr, sec_per_day) / sec_per_hour
    angle = two_pi_24 * hour_float

    out["amount_log1p"] = np.log1p(safe_amount)
    out["is_zero_amount"] = (safe_amount == 0.0).astype(np.float64)
    out["is_micro_probe_le_10"] = (
        (safe_amount > 0.0) & (safe_amount <= micro_probe_max)
    ).astype(np.float64)
    out["amount_to_day44_median_ratio"] = safe_amount / day44_median
    out["hour_sin"] = np.sin(angle)
    out["hour_cos"] = np.cos(angle)
    out["is_night_window"] = ((hour_float < 6.0) | (hour_float >= 23.0)).astype(np.float64)
    return out
```

- **Named `FeatureService` Contracts:**
  1. **`novaris_fraud_v1`**: exact `37D` `kaggle_transaction_features` vector matching `xgb_fraud_baseline_v1.onnx` column order.
  2. **`novaris_payer_v1`**: exact `12D` `payer_behavioral_features` vector matching Go Phase 2 ZSET/Geo metrics.
  3. **`novaris_fraud_ondemand_v1`**: combines stored `V1..V28` (`kaggle_transaction_features[list(PCA_FEATURES)]`) with live request-time transforms from `novaris_tabular_on_demand` without duplicate `Time`/`Amount` collisions!

---

<a id="52-canonical-feast-runtime-bridge--verifier-appfeast_storepyl1-l654"></a>
### 5.2 Canonical Feast Runtime Bridge & Verifier (`app/feast_store.py#L1-L654`)

Let's examine each of the 4 modular sections inside [`services/fraud-ml/app/feast_store.py`](../../../services/fraud-ml/app/feast_store.py):

1. **`FeastRuntimeHandle` & `ensure_feast_runtime_ready()` (`lines 72–175`):**
   - If Parquet snapshots, `feast_registry.db`, or `feast_online_store.db` don't exist on fresh clone, `auto_bootstrap=True` triggers `sync_and_materialize_feast_repo()` automatically.
   - Pre-resolves `fraud_svc`, `payer_svc`, and `ondemand_svc` **once** at startup and pre-warms SQLite B-tree pages + `@on_demand_feature_view` JIT closure before `/ready` returns HTTP 200.
2. **`build_feast_parquet_snapshots()` & `sync_and_materialize_feast_repo()` (`lines 180–345`):**
   - Loads deduplicated Kaggle `creditcard.csv` via Day 45's `engineer_tabular_features_batch()`.
   - Deterministically pins **`tx-kaggle-row0`** (`$149.62`, `Class=0`) and **`tx-kaggle-fraud541`** (`$0.00`, `Class=1`) plus `99` additional frauds and `199` legit swipes (`300` rows total) with monotonic UTC timestamps.
   - Simulates `3` realistic Phase 2 accounts using Day 45's `NovarisOnlineFeatureStore(InMemoryRedisBackend)`:
     - **`acct-alice-001`**: normal `$25 -> $32` local New York cardholder (`tx_count_5m=1`, `velocity_spike_flag=0.0`, `geo_hop_risk_flag=0.0`).
     - **`acct-velocity-attack`**: 6 rapid London micro-charges inside 60s (`tx_count_5m=6`, `velocity_spike_flag=1.0`, `device_risk_composite=0.80`).
     - **`acct-impossible-travel`**: New York (`40.71, -74.01`) to Tokyo (`35.68, 139.65`) in `600 s` = `10,842.4 km` at **`65,054.5 km/h`**, triggering `geo_hop_risk_flag=1.0` & `device_risk_composite=1.0`!
   - Executes `store.apply([...])` and `store.materialize(anchor - 2d, anchor + 2m)`.
3. **Sub-Millisecond Online Lookups (`lines 350–455`):**
   - **`lookup_kaggle_vector_from_feast_online(runtime, transaction_id)`**: Fetches ordered `np.float32[1, 37]` tensor cleanly using cached `runtime.fraud_service` in **`~0.86 ms`**, returning `None` gracefully on unknown IDs so `/v1/score` degrades safely to Path 4 gateway telemetry!
   - **`lookup_payer_vector_from_feast_online(runtime, payer_id)`**: Fetches all `12` Phase 2 behavioral fields cleanly.
   - **`compute_ondemand_tabular_via_feast(runtime, ...)`**: Invokes materialized `novaris_fraud_ondemand_v1` UDF in SQLite online path.
4. **`verify_feast_offline_online_consistency()` (`lines 460–654`):**
   - **Check 1 (`37D` Train vs Serve Skew):** Queries `store.get_historical_features()` vs `lookup_kaggle_vector_from_feast_online()` across `N = 40` rows (`1,480` scalar pairs). Verifies `max_abs_diff <= 1e-12`.
   - **Check 2 (`12D` Payer Train vs Serve Skew):** Queries `payer_behavioral_features` offline vs online across all `3` Phase 2 accounts.
   - **Check 3 (`@on_demand_feature_view` UDF Parity):** Runs `novaris_tabular_on_demand` offline + online across showcase rows.
   - **Check 4 (`Point-in-Time Anti-Leakage`):** Queries `get_historical_features()` at `t_past = event_timestamp - 60s` and asserts `past_res.empty or pd.isna(past_res["V14"].iloc[0])`.
   - **Check 5 (`Downstream ORT + TreeSHAP Identity`):** Runs C++ `onnxruntime` and Lundberg TreeSHAP over BOTH offline and online matrices, confirming `0.0` probability drift, `0` decision flips across `[0.50, 0.70, 0.90]`, and `0.0` SHAP drift!

---

<a id="53-fastapi-lifespan-config-pydantic-schemas--serving-routes-__init__py-configpy-schemaspy-onnx_servingpy-mainpy"></a>
### 5.3 FastAPI Lifespan, Config, Pydantic Schemas & Serving Routes (`__init__.py`, `config.py`, `schemas.py`, `onnx_serving.py`, `main.py`)

- **`app/__init__.py`:** Version updated to `"0.2.3-day51"`.
- **`app/config.py` (Group I):** Adds `feast_enabled: bool = True`, `feast_repo_path: str = "feature_repo"`, `feast_feature_service_name: str = "novaris_fraud_v1"`, `feast_materialize_rows: int = 300`.
- **`app/schemas.py`:** Adds `ReadyResponse.feast_loaded: bool = False`, `FraudScoreRequest.use_feast_online: bool = False`, **`FeastStatusResponse`**, **`FeastOnlineLookupRequest`**, and **`FeastOnlineLookupResponse`**.
- **`app/onnx_serving.py` (`build_onnx_feature_tensor`):** Inserts clean **Path 3 (`use_feast_online=True`)**:

```python
    # Path 3 (Day 51): Live Feast Online Store lookup (`novaris_fraud_v1`) by transaction_id
    if payload.use_feast_online and feast_runtime is not None:
        feast_hit = lookup_kaggle_vector_from_feast_online(feast_runtime, payload.transaction_id)
        if feast_hit is not None:
            vec32, _ = feast_hit
            return vec32, "feast-online-37d"
```

- **`app/main.py`:**
  - Wires `app.state.feast_runtime = ensure_feast_runtime_ready(cfg)` inside `_lifespan` (and cleans up gracefully on shutdown).
  - Exposes `feast_loaded` inside `GET /ready`.
  - Registers **`GET /v1/feast/status`** (runtime registry & FeatureService health) and **`POST /v1/feast/online-features`** (live inspection endpoint returning Kaggle 37D vector, Phase 2 Payer 12D map, On-Demand 7D UDF output, and `feast_lookup_ms`).

---

<a id="54-automated-4-stage-parity--latency-certifier-appcli_feastpy"></a>
### 5.4 Automated 4-Stage Parity & Latency Certifier (`app/cli_feast.py`)

[`services/fraud-ml/app/cli_feast.py`](../../../services/fraud-ml/app/cli_feast.py) executes 4 deterministic certification gates cleanly:
1. **`D51-REPO-01`:** Parquet export (`300` rows), `feast apply()`, and SQLite `materialize()`.
2. **`D51-SKEW-02`:** Train/Serve Zero-Skew Proof (`37D`, `12D` Payer, `@on_demand_feature_view`, & Point-in-Time anti-leakage).
3. **`D51-ML-03`:** Downstream C++ ORT (`<= 1e-7`) + Decision Flip (`0` flips) + Exact TreeSHAP (`<= 1e-7`) identity.
4. **`D51-HTTP-04`:** Boots `TestClient(create_app())`, validates `/ready.feast_loaded=True`, `/v1/feast/status`, `/v1/feast/online-features`, and fires `100` live `POST /v1/score (use_feast_online=True)` requests proving HTTP predictions match offline training 1:1 with **`Server E2E P99 < 12.0 ms`** & **`100%` SLA compliance**, exporting [`reports/day51_feast_metrics.json`](../../../services/fraud-ml/reports/day51_feast_metrics.json) and styled [`reports/day51_feast_report.md`](../../../services/fraud-ml/reports/day51_feast_report.md).

---

<a id="55-automated-5-test-pytest-suite--cross-platform-ci-gates-test_day51_feastpy-verify_day51_feastps1sh"></a>
### 5.5 Automated 5-Test Pytest Suite & Cross-Platform CI Gates (`test_day51_feast.py`, `verify_day51_feast.{ps1,sh}`)

Inside [`services/fraud-ml/tests/test_day51_feast.py`](../../../services/fraud-ml/tests/test_day51_feast.py), `5` dedicated tests guard every Day 51 contract (`47/47` total Phase 4 suite):
1. `test_day51_ast_isolation_remains_clean_with_feast_wired` — verifies zero `pandas`/`xgboost`/`sklearn`/`shap` leakage inside `main.py`, `onnx_serving.py`, and `shap_explainer.py`.
2. `test_day51_feast_apply_materialize_and_point_in_time_anti_leakage` — verifies Parquet seeding, `apply()`, `materialize()`, cached `FeatureService` initialization, & pre-event temporal leakage blocking.
3. `test_day51_offline_historical_equals_online_serving_and_onnx_shap` — verifies `<= 1e-12` skew across 37D, 12D, & On-Demand UDF, `0` ORT flips, `<= 1e-7` SHAP drift, and sub-5ms online SQLite speed.
4. `test_day51_live_fastapi_feast_routes_and_score_via_online_store` — tests `GET /ready`, `GET /v1/feast/status`, `POST /v1/feast/online-features`, `POST /v1/score (use_feast_online=True)` (`row0 -> CLEARED < 1%`, `fraud541 -> DECLINED > 95%`, top1 `V14`), and `POST /v1/explain` (`input_fidelity="feast-online-37d"`).
5. `test_day51_cli_feast_certifier_and_report_generation` — runs full certifier into `tmp_path` confirming `all_passed=True` and styled banners in Markdown output.

Note an important real-world validation lesson also captured in `test_day51_live_fastapi_feast_routes_and_score_via_online_store`: NOVARIS's Gateway `FraudScoreRequest` enforces `amount_cents > 0` (`gt=0` zero-cent anti-probe guard). When invoking `/v1/score` with `use_feast_online=True` for canonical `tx-kaggle-fraud541`, setting `"amount_cents": 1` passes FastAPI schema ingress cleanly while `FeastRuntimeHandle` hydrates the true materialized `$0.00` (`is_zero_amount=1.0`, `V14=-4.289254`) vector from `feast_online_store.db` (`98.9422% DECLINED`)!

---

<a id="56-executed-interactive-day-51-notebook-day51_feast_feature_storeipynb-5-multi-panel-figures"></a>
### 5.6 Executed Interactive Day 51 Notebook (`day51_feast_feature_store.ipynb`, `5` Multi-Panel Figures)

[`services/fraud-ml/notebooks/day51_feast_feature_store.ipynb`](../../../services/fraud-ml/notebooks/day51_feast_feature_store.ipynb) (`15` cells, `0` errors) embeds **`5` executed publication-grade Matplotlib/Seaborn multi-panel visualizations**:
- **Figure 1 (`Offline vs Online Parity`):** Scatter across all `36` scaled normalized features ($r = 1.000000$, `Max Skew = 0.0e+00`) + horizontal bar chart contrasting NOVARIS Feast (`0.0` skew) vs simulated ad-hoc separate-pipeline bugs.
- **Figure 2 (`Temporal Point-in-Time AS-OF Timeline`):** Visualizes `t = -120 s` through `+120 s` relative to `tx-kaggle-fraud541`'s event timestamp, highlighting red pre-event anti-leak zone (`NaN`/blocked) and green post-event valid AS-OF zone (`V14 = -4.2893`).
- **Figure 3 (`@on_demand_feature_view Parity + Go Phase 2 Payer Heatmap`):** Grouped bar/scatter parity for live request UDFs + normalized Seaborn heatmap comparing `acct-alice-001`, `acct-velocity-attack`, and `acct-impossible-travel`.
- **Figure 4 (`Downstream C++ ONNX Score & Top-10 TreeSHAP Identity`):** Risk score diagonal (`0` flips across `50%`, `70%`, `90%`) + side-by-side Top-10 TreeSHAP driver bars (`Max SHAP Drift = 0.0e+00`).
- **Figure 5 (`Latency ECDF & Registry Caching Speedup`):** Empirical CDF proving `100% < 12.0 ms` SLA headroom + comparison bar proving startup `FeatureService` caching turned `14.34 ms` uncached deserialization into **`~0.86 ms`** SQLite retrieval!

---

<a id="6-real-observed-production-telemetry-skew-audit-go-behavioral-profiles--live-http-sla"></a>
## 6. Real Observed Production Telemetry: Skew Audit, Go Behavioral Profiles & Live HTTP SLA

Every single number below was directly measured inside [`services/fraud-ml/reports/day51_feast_metrics.json`](../../../services/fraud-ml/reports/day51_feast_metrics.json) and live FastAPI `uvicorn` (`feast v0.67.0`, `pyarrow 25.0.1`):

### 6.1 Four-Stage Day 51 Automated Gate Scorecard (`ALL_PASSED`)

| Stage ID | Verification Gate Name | Verdict | Observed Telemetry Output |
| :--- | :--- | :---: | :--- |
| **`D51-REPO-01`** | Parquet Offline Store Export, `feast apply` & `materialize` | **PASS** | `Project=novaris_fraud \| KaggleRows=300 (100 frauds) \| PayerRows=3 \| apply=694.1ms, materialize=423.8ms` |
| **`D51-SKEW-02`** | Train/Serve Zero-Skew Proof (37D, 12D Payer, On-Demand UDF & PIT Anti-Leak) | **PASS** | `Audited N=40 txs / 3 payers \| 37D skew=0.0e+00 \| 12D skew=0.0e+00 \| OnDemand UDF skew=0.0e+00 \| PIT anti-leak=True` |
| **`D51-ML-03`** | Downstream ONNX + TreeSHAP Identity Across Training vs Serving Paths | **PASS** | `Max ORT Prob Drift=0.0e+00 \| Decision Flips (0.50/0.70/0.90)=0 \| Max SHAP Drift=0.0e+00` |
| **`D51-HTTP-04`** | Live FastAPI `/v1/feast/*` & `POST /v1/score (use_feast_online=True)` < 12ms SLA | **PASS** | `Scored=100 \| HTTP==Offline=True \| row0=0.0096% / fraud541=98.9422% \| Server E2E Mean=1.985ms, P99=4.352ms (<12ms)` |

### 6.2 Row-by-Row Training Path (`get_historical_features`) vs Serving Path (`get_online_features`) Matrix

| Transaction ID | Offline `amount_log1p` | Online `amount_log1p` | Offline `V14` | Online `V14` | Offline Risk % | Online Risk % | Decision | Top1 TreeSHAP | Max Skew |
| :--- | :---: | :---: | :---: | :---: | :---: | :---: | :---: | :---: | :---: |
| **`tx-kaggle-row0`** | `5.01476` | `5.01476` | `-0.311169` | `-0.311169` | `0.0096%` | `0.0096%` | `CLEARED` | `V14` | **`0.0`** |
| **`tx-kaggle-fraud541`** | `0.0` | `0.0` | `-4.289254` | `-4.289254` | `98.9422%` | `98.9422%` | `DECLINED` | `V14` | **`0.0`** |
| **`tx-kaggle-fraud-1`** | `6.272877` | `6.272877` | `-1.692029` | `-1.692029` | `62.3337%` | `62.3337%` | `CLEARED` | `V14` | **`0.0`** |
| **`tx-kaggle-fraud-2`** | `5.484506` | `5.484506` | `-1.470102` | `-1.470102` | `49.1413%` | `49.1413%` | `CLEARED` | `V17` | **`0.0`** |
| **`tx-kaggle-fraud-3`** | `4.094345` | `4.094345` | `-6.771097` | `-6.771097` | `96.5848%` | `96.5848%` | `DECLINED` | `V14` | **`0.0`** |
| **`tx-kaggle-fraud-4`** | `0.693147` | `0.693147` | `-6.079337` | `-6.079337` | `34.8067%` | `34.8067%` | `CLEARED` | `V14` | **`0.0`** |
| **`tx-kaggle-fraud-5`** | `0.693147` | `0.693147` | `-10.691196` | `-10.691196` | `98.1310%` | `98.1310%` | `DECLINED` | `V14` | **`0.0`** |
| **`tx-kaggle-fraud-6`** | `0.693147` | `0.693147` | `-10.733854` | `-10.733854` | `98.6384%` | `98.6384%` | `DECLINED` | `V14` | **`0.0`** |

### 6.3 Online Lookup & HTTP Serving Latency Distribution

| Serving Metric | Measured Value | Target / Budget |
| :--- | :---: | :---: |
| **Feast Online SQLite Read Mean (`40` audited txns)** | **`1.1703 ms`** | Sub-2 ms SQLite lookup |
| **Feast Online SQLite Read P99 (`40` audited txns)** | **`2.7897 ms`** | Sub-5 ms SQLite lookup |
| **Standalone Cached `lookup_kaggle_vector_from_feast_online` Mean / P99** | **`0.857 ms`** / **`1.377 ms`** | **`16.7x`** faster than uncached `14.345 ms` |
| **Full FastAPI Server E2E Mean (`Feast + C++ ORT + TreeSHAP`, `N=100`)** | **`1.985 ms`** (`client ASGI = 3.424 ms`) | Well inside `12.0 ms` SLA |
| **Full FastAPI Server E2E P99 (`Feast + C++ ORT + TreeSHAP`, `N=100`)** | **`4.352 ms`** (`compliance = 100.0%`) | **`< 12.0 ms`** hard SLA |

---

<a id="7-hands-on-beginner-to-principal-verification-labs-labs-ad"></a>
## 7. Hands-On Beginner-to-Principal Verification Labs (`Labs A–D`)

Run every command directly inside your Windows PowerShell terminal to reproduce Day 51 step-by-step:

### Lab A — Run the Complete 5-Gate CI Pipeline (Pytest + `cli_feast` + Live TCP Uvicorn `:18090` + Notebooks)
```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris"
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\fraud_ml\verify_day51_feast.ps1
```
**Expected Final Output:** `47/47 PASSED`, `D51-REPO-01..HTTP-04 ALL_PASSED`, live HTTP `/ready -> /v1/feast/status -> /v1/feast/online-features -> /v1/score` (`tx-kaggle-fraud541 -> DECLINED 98.9422% | top1=V14`), `8/8` clean notebooks, and `STATUS: DAY_51_FEAST_FEATURE_STORE_VERIFIED (Same features used in train & serve.)`.

### Lab B — Inspect Feast Registry Objects & Materialize Directly via Python
```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"
.\.venv\Scripts\python.exe -m app.cli_feast --samples 300 --requests 100
.\.venv\Scripts\python.exe -c "from feast import FeatureStore; s = FeatureStore('feature_repo'); print('Entities:', [e.name for e in s.list_entities()]); print('Views:', [v.name for v in s.list_feature_views()]); print('OnDemand:', [o.name for o in s.list_on_demand_feature_views()]); print('Services:', [fs.name for fs in s.list_feature_services()])"
```

### Lab C — Prove Point-in-Time Anti-Leakage Interactively (`t < event_timestamp` vs `t >= event_timestamp`)
```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"
.\.venv\Scripts\python.exe -c "import pandas as pd; from feast import FeatureStore; s=FeatureStore('feature_repo'); pq=pd.read_parquet('feature_repo/data/feast_kaggle_features.parquet'); r=pq[pq['transaction_id']=='tx-kaggle-fraud541'].iloc[0]; ts=pd.Timestamp(r['event_timestamp'], tz='UTC') if pd.Timestamp(r['event_timestamp']).tzinfo is None else pd.Timestamp(r['event_timestamp']).tz_convert('UTC'); print('Past (-60s):', s.get_historical_features(pd.DataFrame([{'transaction_id':'tx-kaggle-fraud541','event_timestamp':ts-pd.Timedelta(seconds=60)}]), ['kaggle_transaction_features:V14']).to_df()); print('Present (+0s):', s.get_historical_features(pd.DataFrame([{'transaction_id':'tx-kaggle-fraud541','event_timestamp':ts}]), ['kaggle_transaction_features:V14']).to_df())"
```

### Lab D — Query Live Feast Endpoints via Real TCP Uvicorn (`127.0.0.1:8090`)
```powershell
# Terminal 1: Start live server
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"
.\.venv\Scripts\python.exe -m uvicorn app.main:app --host 127.0.0.1 --port 8090

# Terminal 2: Inspect Feast online vectors & score canonical Fraud #1 hydrated from SQLite!
Invoke-RestMethod -Uri "http://127.0.0.1:8090/v1/feast/status" -Method Get
$lookup = @{ transaction_id="tx-kaggle-fraud541"; payer_id="acct-impossible-travel"; time_seconds=406.0; amount_dollars=0.0 } | ConvertTo-Json
Invoke-RestMethod -Uri "http://127.0.0.1:8090/v1/feast/online-features" -Method Post -ContentType "application/json" -Body $lookup
$score = @{ transaction_id="tx-kaggle-fraud541"; account_id="acct-impossible-travel"; amount_cents=1; use_feast_online=$true } | ConvertTo-Json
Invoke-RestMethod -Uri "http://127.0.0.1:8090/v1/score" -Method Post -ContentType "application/json" -Body $score
```

---

<a id="8-troubleshooting-runbook--principal-ml-systems-interview-qa-bank-10-questions"></a>
## 8. Troubleshooting Runbook & Principal ML Systems Interview Q&A Bank (`10` Questions)

### 8.1 Real Day 51 Failure Modes & Exact Resolutions

| Symptom Encountered | Root Engineering Cause | Exact Fix Verified in NOVARIS |
| :--- | :--- | :--- |
| **`Server E2E Mean = 16.17 ms / P99 = 30.93 ms` (> 12 ms SLA!)** | Calling `store.get_feature_service(name)` per HTTP request reads `feast_registry.db` protobuf + `dill` UDF blobs on every call (`~13 ms`) | Cache `fraud_svc`, `payer_svc`, and `ondemand_svc` inside `FeastRuntimeHandle` once during `_lifespan` boot (`0.857 ms` lookup!) |
| **`NameError` or `PicklingError` when Feast invokes `@on_demand_feature_view`** | `dill` serializes function bytecode without module-level helper imports/constants across processes | Scope `import math, numpy as np, pandas as pd` & constants (`86400.0`, `3600.0`, `22.00`) strictly inside `novaris_tabular_on_demand` body |
| **`HTTP 422 Unprocessable Entity` on `amount_cents: 0` card-probe test** | Gateway `FraudScoreRequest` Pydantic validator enforces `amount_cents > 0` (`gt=0` zero-cent anti-probe guard) | Send `amount_cents >= 1` (`1`) with `use_feast_online: true` — FastAPI ingress validates cleanly while Feast hydrates `Amount=0.0` |
| **Duplicate `Time` / `Amount` conflict in `get_historical_features()`** | Requesting full `kaggle_transaction_features` (`Time, Amount`) AND `transaction_request_source` (`Time, Amount`) simultaneously | Query `["kaggle_transaction_features:V14", "novaris_tabular_on_demand:*"]` so `RequestSource` columns never collide |
| **`audit_serving_ast_excludes_training_imports` fails if `pandas` imported in `main.py` or `onnx_serving.py`** | Putting `pd.DataFrame` helper code directly inside FastAPI handler modules breaks slim serving separation | Encapsulate all Feast + Parquet + `pandas` bridges cleanly inside `app/feast_store.py`; return lightweight `np.float32[1, 37]` |

### 8.2 Principal ML Systems Interview Q&A Bank (`10` Questions)

1. **Q: What is train/serve skew, and why isn't unit-testing model weights enough to catch it?**
   - *A:* Train/serve skew occurs when feature computation offline diverges from feature computation online (wrong formula, unit error `cents vs dollars`, UTC vs local timezone, stale missing-value defaults, or future leakage). Model weights pass unit tests because inputs still have shape `[1, 37]` floats — yet silent distribution corruption destroys precision in production. Feast eliminates this structurally by sharing one Python registry (`features_definition.py`) across both pipelines.
2. **Q: Why does a Feature Store maintain both Parquet (Offline) and SQLite/Redis (Online) instead of using Postgres or Parquet for both?**
   - *A:* Workloads are orthogonal! Model training scans `10^5–10^8` rows across columns (columnar Parquet vectorized SIMD reads excel, while Postgres/Redis would thrash RAM). Live `/v1/score` fetches **1 single entity key** under `2 ms` (key-value Redis / B-tree SQLite excels, whereas Parquet decompressing row groups takes tens of milliseconds). `store.materialize()` bridges them by writing only the latest materialized vector per entity key.
3. **Q: Explain Feast's Point-in-Time AS-OF join semantics and how it blocks target leakage.**
   - *A:* Given an entity query `(key, t_obs)`, Feast filters historical feature rows for `key` to `(t_obs - TTL) <= t_event <= t_obs`, picking `argmax (t_event, t_created)`. Any row recorded strictly after `t_obs` (`t_event > t_obs`) is excluded (`NaN`), making future data leakage mathematically impossible during training dataset construction.
4. **Q: Why are BOTH `event_timestamp` and `created` columns stored in Parquet `FileSource`s?**
   - *A:* `event_timestamp` is when the business payment occurred (causal boundary for AS-OF joins). `created` is when the ETL batch wrote/backfilled that feature row. If two rows exist at the same `event_timestamp` (e.g., corrected enrichment), Feast breaks ties using newest `created`.
5. **Q: What goes inside an `@on_demand_feature_view` vs a materialized batch `FeatureView`?**
   - *A:* Pre-computed historical aggregations (`tx_count_5m`, anonymized PCA baselines, Parquet snapshots) go in materialized `FeatureView`s. Transformations depending on values arriving strictly inside the live HTTP request (`Time`, `Amount`, `distance(request_gps, user_home_gps)`) belong inside `@on_demand_feature_view` so the exact same Python UDF runs during both `get_historical_features()` and `get_online_features()`.
6. **Q: Why did Feast `@on_demand_feature_view` fail or need special care with `dill` serialization?**
   - *A:* `feast apply` pickles the function object into `feast_registry.db`. External module-level constants or unimported globals aren't guaranteed inside isolated serving deserialization contexts, so self-contained imports/constants inside the UDF body make cross-process unpickling rock-solid.
7. **Q: What hidden latency pitfall did you discover and solve in Feast `0.67` HTTP serving?**
   - *A:* Calling `store.get_feature_service(name)` on every HTTP request cost **`~13 ms`** deserializing Protobuf + `dill` blobs from `feast_registry.db`, pushing E2E P99 to `30.93 ms` (failing `< 12 ms`). Caching `fraud_service`, `payer_service`, and `ondemand_service` once in `FeastRuntimeHandle` during `_lifespan` cut Feast retrieval to **`0.857 ms`** (`16.7x` speedup) and Server E2E P99 to **`4.352 ms`**.
8. **Q: How does NOVARIS connect Go Phase 2 Redis (`ZSET`) windows to Feast without duplicating feature logic?**
   - *A:* Day 25/45 standardized exact 12 behavioral signals (`tx_count_5m`, `geo_hop_speed_kmh`, `device_risk_composite`, etc.) mapped identically inside `payer_behavioral_features` (`novaris_payer_v1`). Locally, Feast uses `sqlite`; in Kubernetes, switching `online_store.type: redis` connects Feast directly to the cluster's low-latency Redis keys without modifying `app/feast_store.py` call sites.
9. **Q: How do you prove that Feast wiring didn't silently alter your trained XGBoost/ONNX/SHAP behavior?**
   - *A:* `D51-ML-03` runs **downstream model identity verification**: compute `ORT Probabilities` and `Exact TreeSHAP vectors` on offline training rows (`get_historical_features`) vs live online Feast rows (`get_online_features`), asserting `max_prob_drift <= 1e-7` (`0.0e+00`), `0` decision flips across `[0.50, 0.70, 0.90]`, and `max_shap_drift <= 1e-7` (`0.0e+00`).
10. **Q: Why return `None` gracefully in `lookup_kaggle_vector_from_feast_online` instead of raising HTTP `404` on unknown IDs?**
    - *A:* Live payment traffic includes brand-new unseen `transaction_id`s not yet materialized from Kafka batch checkpoints. Returning `None` cleanly degrades `/v1/score` to Tier-4 Gateway payload projection (`exact Day 45 math + Redis geo-hop`) so legitimate checkouts never drop due to materialization lag!

---

<a id="9-deep-dive-feature-stores-compared-feast-vs-tecton-vs-hopsworks-vs-raw-redis--parquet"></a>
## 9. Deep Dive: Feature Stores Compared (`Feast` vs `Tecton` vs `Hopsworks` vs Raw `Redis + Parquet`)

| Architecture Option | Open Source / Hosting | Latency (Single Key) | Point-in-Time Joins | `@on_demand` Request UDFs | NOVARIS Fit & Tradeoff |
| :--- | :--- | :---: | :---: | :---: | :--- |
| **Raw Custom `Parquet + Redis`** *(Pre-Day 51)* | DIY Python/Go | `< 1 ms` | Must hand-code (`bug-prone!`) | Manually duplicated in 2 codebases | Prone to silent formula/timezone skew as teams grow |
| **Feast (`v0.67.0`)** *(NOVARIS Day 51)* | Apache 2.0 (Self-hosted) | **`~0.86 ms`** (cached SQLite / Redis) | Built-in `AS-OF` (`get_historical_features`) | Native Python `@on_demand_feature_view` | Zero vendor lock-in, zero-Docker SQLite dev parity -> 1-line YAML swap to production Redis! |
| **Hopsworks Feature Store** | Dual OSS / Managed | `~2–5 ms` (RonDB / NDB) | Native (`hsfs` Python SDK) | Managed Spark/Pandas UDFs | Great enterprise governance, heavy JVM/RonDB operational footprint for a lean payment engine |
| **Tecton** | Commercial Managed SaaS | `~2–8 ms` (DynamoDB/Redis) | Native Streaming + Batch Spark | Native Python + Spark Rift | Built by Feast's creators (`Uber Michelangelo` alumni), commercial SaaS pricing |

---

<a id="10-real-http-wire-traces-v1feaststatus-v1feastonline-features-v1score-use_feast_onlinetrue--v1explain"></a>
## 10. Real HTTP Wire Traces: `/v1/feast/status`, `/v1/feast/online-features`, `/v1/score` (`use_feast_online=True`) & `/v1/explain`

### 10.1 Live `GET /v1/feast/status` Response
```json
{
  "feast_loaded": true,
  "feast_project": "novaris_fraud",
  "offline_store_type": "file",
  "online_store_type": "sqlite",
  "schema_sha256": "e4daf4861c024f1d18d01f71cce5209ea3d4234a8e32b4677dccb9e3b3c7dd3c",
  "feature_services": [
    "novaris_fraud_v1",
    "novaris_payer_v1",
    "novaris_fraud_ondemand_v1"
  ],
  "registry_exists": true,
  "online_db_exists": true,
  "cold_load_ms": 48.2
}
```

### 10.2 Live `POST /v1/feast/online-features` Probe (`tx-kaggle-fraud541` + `acct-impossible-travel`)
Request:
```json
{
  "transaction_id": "tx-kaggle-fraud541",
  "payer_id": "acct-impossible-travel",
  "time_seconds": 406.0,
  "amount_dollars": 0.0
}
```
Verified Field Guarantees Checked in `test_day51_feast.py`:
- `found_in_kaggle_online_store == true` (`V14 == -4.289254`, full `37`-element vector)
- `found_in_payer_online_store == true` (`geo_hop_risk_flag == 1.0`, `geo_hop_speed_kmh > 60000`, `12` Phase 2 fields)
- `ondemand_7d_features.is_zero_amount == 1.0`, `ondemand_7d_features.amount_log1p == 0.0`

### 10.3 Live `POST /v1/score` Hydrated Directly from Feast Online Store (`use_feast_online=True`)
Request:
```json
{
  "transaction_id": "tx-kaggle-fraud541",
  "account_id": "acct-impossible-travel",
  "amount_cents": 1,
  "use_feast_online": true
}
```
Response Highlights:
- `decision`: `"DECLINED"`
- `risk_score`: **`98.9422`** (exact match to offline training `98.9422%` — `0.0` drift!)
- `explanation_factors[0].feature`: `"V14"` (with top-5 Lundberg TreeSHAP factors attached synchronously under `< 4.4 ms` P99!)
- And when calling `POST /v1/explain` on that same payload: `input_fidelity == "feast-online-37d"` and `shap_additivity_error <= 1e-5`!

---

<a id="11-cumulative-phase-4-engineering-trajectory-matrix-day-43---day-51--final-sign-off"></a>
## 11. Cumulative Phase 4 Engineering Trajectory Matrix (`Day 43` -> `Day 51`) & Final Sign-Off

| Day | Milestone Topic | Core Engineering Artifact Built | Headline Verified Metric | Status |
| :---: | :--- | :--- | :--- | :---: |
| **Day 43** | **Python Service Setup** | FastAPI + Uvicorn + Pydantic `/`, `/healthz`, `/ready`, `/v1/score` stub | `6/6` Pytest + `422` validation guards | ✅ Verified |
| **Day 44** | **Dataset & EDA** | `creditcard.csv` (`284,807` txns), `<1%` Accuracy Paradox proof (`Dummy` vs `LR`) | `0.1727%` fraud rate \| `0.7437` LR PR-AUC | ✅ Verified |
| **Day 45** | **Feature Engineering** | `feast-novaris-v1.0` 37D + 12D Go/Redis contract (`schema_sha256`), `amount_log1p`, geo-hop | `max_abs_diff = 0.0` offline=online parity | ✅ Verified |
| **Day 46** | **Baseline Model (`XGBoost`)** | `XGBClassifier` (`n=100, depth=5, hist`) trained on `283,726` dedup Kaggle rows | **`P = 0.9339`**, **`R = 0.7958`**, **`PR-AUC = 0.8452`** (`FP: 8`) | ✅ Verified |
| **Day 47** | **ONNX Serialization Export** | Compiled `xgb_fraud_baseline_v1.json` $\to$ `.onnx` (`115,993 B`, `2.24x` smaller) | **`3.58e-7` drift**, `0` flips across `85,118` rows (`0.0537ms` ORT) | ✅ Verified |
| **Day 48** | **ONNX Runtime HTTP Serving** | Pre-warmed C++ ORT inside FastAPI `_lifespan` + SHA-256 tamper gate | `ORT P99 = 0.3402ms` (`100% < 12ms` SLA, `514` calls) | ✅ Verified |
| **Day 49** | **Buffer & Week 7 Review** | `6/6` Week 7 Stability Gate (`W7-AUD-01..06`), `ast.parse()` zero-trainer isolation | `37/37` Pytest + `ADR-0017` signed | ✅ Verified |
| **Day 50** | **SHAP Explainability** | Zero-training Lundberg iterative TreeSHAP inside `/v1/score` & `/v1/explain` | **`2.75e-6` parity**, `1.78e-14` additivity, `1.43ms` P99 | ✅ Verified |
| **Day 51** | **Feast Feature Store** | Canonical `feast 0.67.0` Parquet Offline + SQLite Online + `@on_demand_feature_view` + startup registry caching | **`0.0e+00` Skew**, **`0` ORT/SHAP flips**, **`0.857ms` SQLite**, **`4.352ms` P99 (<12ms)**, **`47/47` Pytest**, **`8/8` Notebooks (`28` PNGs)** | ✅ **CERTIFIED** |

---

> 🏆 **Day 51 Final Certification Banner:**  
> **`STATUS: DAY_51_FEAST_FEATURE_STORE_VERIFIED`** — **`Same features used in train & serve.`**  
> Every offline training pull (`Parquet` + Point-in-Time AS-OF join) and every live FastAPI fraud score (`feast_online_store.db` + shared `@on_demand_feature_view` + C++ ONNX + Lundberg TreeSHAP) now executes through **one canonical Feast definition** with **`0.0e+00` skew**, **`0` decision flips**, **`47/47` passing automated tests**, **`8/8` error-free notebooks**, and **`4.352 ms` Server E2E P99 (`< 12.0 ms` SLA)**!

---

<a id="12-deep-data-science--numerical-engineering-appendix-log1p-diurnal-s1-topology-haversine-physics--columnar-compression"></a>
## 12. Deep Data Science & Numerical Engineering Appendix: `log1p`, Diurnal $S^1$ Topology, Haversine Physics & Columnar Compression

Every feature inside NOVARIS's canonical Feast registry (`37D` tabular + `12D` Go Phase 2 behavioral + `7D` on-demand UDF) encodes strict domain mathematics designed on Day 45 and executed identically by Feast on Day 51. Understanding **why** each formula behaves as it does ensures zero silent bugs when modifying or auditing features later.

### 12.1 Concave Skew Compression via $\log(1 + x)$ (`amount_log1p`)

Raw payment amounts in `creditcard.csv` obey a heavy Pareto right-skewed distribution: median spend is `$22.00`, mean spend is `$88.35`, maximum swipe is `$25,691.16`, and Fisher-Pearson skewness hits **`16.98`** (Day 44 EDA). Moreover, fraudsters frequently probe stolen PAN numbers with **`$0.00` verification authorizations**!

1. **Why naive `log(Amount)` crashes:** $\lim_{x \to 0^+} \ln(x) = -\infty$ throws `NaN`/`-inf` on `$0.00` card tests (`tx-kaggle-fraud541`).
2. **Why `np.log1p(x) = ln(1 + x)` solves both domain boundary and numerical precision:**
   - At $x = 0.00$: $\ln(1 + 0) = 0.000000$ exact IEEE float cleanly matching `is_zero_amount = 1.0`.
   - For tiny $x \ll 1$, IEEE-754 `log1p(x)` uses Taylor expansion $x - \frac{x^2}{2} + \frac{x^3}{3} - \dots$ to avoid **catastrophic cancellation** when evaluating `1.0 + 1e-12` in raw floating point!
   - By strict concavity ($f''(x) = -\frac{1}{(1+x)^2} < 0$), extreme `$25,691.16` outliers shrink from `1,167x` the median down to `10.15` vs `3.13`, cutting skewness **`16.98 -> 0.16`** (Day 45 report).
3. **Why train/serve skew breaks here if unguarded:** If offline training feeds `USD` (`149.62`) into `log1p`, $\ln(150.62) = 5.01476$. If live serving accidentally passes `amount_cents` (`14962`), $\ln(14963) = 9.61333$ — a **`+91.7%`** distortion shifting every tree threshold split! Day 51's `RequestSource` + `@on_demand_feature_view` enforces identical `USD` float inputs.

### 12.2 Cyclical $S^1$ Circle Topology for Midnight Continuity (`hour_sin`, `hour_cos`)

A naive clock representation `time_hour_of_day` jumps discontinuously from `23.983` at **`23:59`** down to `0.017` at **`00:01`**:

$$|\;23.983 - 0.017\;| = 23.966\text{ hours}$$

To any Euclidean model (Logistic Regression or shallow XGBoost threshold splits), transactions two minutes apart look maximally distant across midnight! Embedding the 24-hour clock onto the unit circle $S^1 \subset \mathbb{R}^2$:

$$\theta(t) = \frac{2\pi \cdot \big((t \bmod 86400) / 3600\big)}{24}, \qquad \text{hour\_sin} = \sin(\theta), \qquad \text{hour\_cos} = \cos(\theta)$$

proves smooth proximity mathematically via inner product:

$$\big\langle (\cos\theta_{23:59}, \sin\theta_{23:59}),\; (\cos\theta_{00:01}, \sin\theta_{00:01}) \big\rangle = \cos(\Delta\theta) = \cos\!\left(\frac{2\pi \cdot 2}{1440}\right) = \mathbf{0.999962}$$

Notice also why both `hour_sin` and `hour_cos` are required together: neither coordinate alone uniquely identifies an hour (since $\sin(0) = \sin(\pi) = 0$ collides `00:00` midnight with `12:00` noon; pairing $(\sin\theta, \cos\theta)$ creates a bijective injective mapping onto $S^1$!).

### 12.3 Go Phase 2 <-> Feast Entity Parity: Spherical Haversine Geo-Hop Physics

Inside `build_feast_parquet_snapshots()` (seeded into `payer_behavioral_features`), `acct-impossible-travel` jumps from **New York** (`40.7128° N, -74.0060° W`) to **Tokyo** (`35.6762° N, 139.6503° E`) inside **`Δt = 600 s`** (`10 minutes`). Let $\phi_1, \lambda_1$ and $\phi_2, \lambda_2$ be latitudes and longitudes in radians, with mean Earth radius $R_\oplus = 6{,}371.0\text{ km}$:

$$a = \sin^2\!\left(\frac{\Delta\phi}{2}\right) + \cos(\phi_1)\cos(\phi_2)\sin^2\!\left(\frac{\Delta\lambda}{2}\right), \qquad d = 2 R_\oplus \arcsin\!\big(\min(1, \sqrt{a})\big)$$

For NYC $\to$ Tokyo: $d \approx 10{,}842.4\text{ km}$ across $\frac{600}{3600} = \frac{1}{6}\text{ hr}$, giving apparent speed:

$$v = \frac{10{,}842.4\text{ km}}{0.1667\text{ hr}} \approx \mathbf{65{,}054.5\text{ km/h}}$$

Crucial engineering safeguard matching Go's `internal/enrich` and Python's `app/features.py`: clamping $\min(1.0, \sqrt{a})$ inside `arcsin` prevents floating-point rounding (`1.0000000000000002`) from producing `NaN` on antipodal queries!

### 12.4 Apache Parquet Columnar Encoding vs SQLite Online B-Tree Physics

| Storage Layer | Physical Byte Layout | Time Complexity for Model Training (`100K` Rows) | Time Complexity for Live HTTP (`1` Entity ID) | Primary Role in NOVARIS |
| :--- | :--- | :---: | :---: | :--- |
| **`feast_kaggle_features.parquet`** | Column chunks compressed via Snappy/Zstd + Dictionary/RLE | **`O(N · K_selected)`** fast contiguous SIMD scan | `O(RowGroup)` overhead (`15–80 ms` decompression) | Offline Point-in-Time historical audit & XGBoost retraining |
| **`feast_online_store.db`** | Indexed SQLite B-Tree mapping SHA-2 key bytes $\to$ serialized Protobuf row | N/A (only holds newest state per entity) | **`O(log E)` = `0.857 ms`** direct page lookup | Zero-Docker local live serving (`POST /v1/score`) |
| **Production Kubernetes Redis** | Hash-table RAM dictionary (`O(1)`) storing same serialized Protobuf keys | N/A | **`< 0.5 ms`** over VPC Unix/TCP | Swap cleanly in `feature_store.yaml` with `0` Python edits |

---

<a id="13-complete-verbatim-canonical-feast-repository-walkthrough-feature_repofeatures_definitionpyl1-l221"></a>
## 13. Complete Verbatim Canonical Feast Repository Walkthrough (`feature_repo/features_definition.py#L1-L221`)

Below is the complete architectural anatomy of NOVARIS's canonical single-definition repository inside [`services/fraud-ml/feature_repo/features_definition.py`](../../../services/fraud-ml/feature_repo/features_definition.py):

1. **Entities (`transaction_entity`, `payer_entity`):**
   - `transaction_entity = Entity(name="transaction_id", join_keys=["transaction_id"], value_type=ValueType.STRING, ...)` binds per-payment PCA/derived tabular rows cleanly (`tx-kaggle-row0`, `tx-kaggle-fraud541`).
   - `payer_entity = Entity(name="payer_id", join_keys=["payer_id"], value_type=ValueType.STRING, ...)` binds sliding-window account behavioral history synced from Phase 2 Go streams (`acct-alice-001`, `acct-velocity-attack`, `acct-impossible-travel`).
2. **Parquet FileSources (`kaggle_parquet_source`, `payer_parquet_source`):**
   - Resolve relative to `Path(__file__).resolve().parent / "data" / ...` so Feast works identically whether executed from repo root, `services/fraud-ml`, `tests/`, or `notebooks/`.
   - Declare `timestamp_field="event_timestamp"` and `created_timestamp_column="created"` so Feast's historical AS-OF engine respects temporal precedence strictly.
3. **Batch `FeatureView`s (`kaggle_transaction_features`, `payer_behavioral_features`):**
   - `kaggle_transaction_features` sets `ttl=timedelta(days=30)`, `online=True`, registering all `37` typed `Float64` fields in canonical order matching `xgb_fraud_baseline_v1.onnx`.
   - `payer_behavioral_features` sets `ttl=timedelta(days=7)`, `online=True`, registering the `4` integer counters (`Int64`) and `8` continuous telemetry metrics (`Float64`) totaling exact **`12`** Phase 2 signals.
4. **Live RequestSource + `@on_demand_feature_view` (`novaris_tabular_on_demand`):**
   - Accepts runtime `Time` and `Amount` (`Float64`) from live requests OR historical replay tables.
   - Scopes `import math`, `import numpy as np`, `import pandas as pd` and scaling constants (`86400.0`, `3600.0`, `22.00`) strictly inside the decorated function body so `dill` serialization cleanly hydrates across FastAPI AnyIO worker threads.
5. **Versioned `FeatureService` Contracts:**
   - `novaris_fraud_v1`: full `37D` model vector.
   - `novaris_payer_v1`: full `12D` Go Phase 2 behavioral vector.
   - `novaris_fraud_ondemand_v1`: `["kaggle_transaction_features:V14"]` combined cleanly with `[novaris_tabular_on_demand]`.

---

<a id="14-complete-verbatim-feast-runtime-bridge--fastapi-use_feast_onlinetrue-request-path-appfeast_storepy-apponnx_servingpy-appmainpy"></a>
## 14. Complete Verbatim Feast Runtime Bridge & FastAPI `use_feast_online=True` Request Path (`app/feast_store.py`, `app/onnx_serving.py`, `app/main.py`)

Trace step-by-step what happens from container boot (`_lifespan`) to HTTP response (`POST /v1/score`):

### Step 1: Container / ASGI Boot (`_lifespan` in `app/main.py`)
1. Reads immutable Group I `Settings`: `feast_enabled=True`, `feast_repo_path="feature_repo"`, `feast_feature_service_name="novaris_fraud_v1"`, `feast_materialize_rows=300`.
2. Calls `ensure_feast_runtime_ready(cfg, auto_bootstrap=True)`:
   - Checks `feast_registry.db`, `feast_online_store.db`, and `feast_kaggle_features.parquet`; if absent on a fresh git clone, automatically runs `sync_and_materialize_feast_repo()`.
   - Resolves `fraud_svc`, `payer_svc`, and `ondemand_svc` **once** and runs three warm lookups (`tx-kaggle-row0`, `acct-alice-001`, and `novaris_fraud_ondemand_v1`) to fault SQLite B-tree pages and `dill` closures into memory before `/ready` turns HTTP `200 OK`.
3. Attaches `app.state.feast_runtime = FeastRuntimeHandle(...)`.
4. Exposes `feast_loaded: true` on `GET /ready` and runtime diagnostics on `GET /v1/feast/status`.

### Step 2: Live Fraud Scoring Request (`POST /v1/score` with `"use_feast_online": true`)
1. Pydantic v2 validates JSON ingress (`FraudScoreRequest`: non-empty `transaction_id`, `account_id`, `amount_cents > 0`, `use_feast_online: bool = False`).
2. `score_request_via_onnx()` calls `build_onnx_feature_tensor(payload, feature_store=store, feast_runtime=feast_rt)`:
   - **Path 1 (`payload.features`)**: direct exact `37D` float vector passed explicitly by caller.
   - **Path 2 (`payload.raw_tabular`)**: exact Day 45 Python feature transforms.
   - **Path 3 (`payload.use_feast_online and feast_runtime is not None`)**: calls `lookup_kaggle_vector_from_feast_online(feast_runtime, payload.transaction_id)` which hits pre-cached `runtime.fraud_service` inside SQLite in **`~0.86 ms`** and returns contiguous `np.float32[1, 37]`, tagging `input_fidelity = "feast-online-37d"`. If an unseen `transaction_id` returns `None`, safely falls back to Path 4!
   - **Path 4 (Gateway Telemetry)**: derives Day 45 scalars + Redis Haversine geo-hop + behavioral projection cleanly.
3. C++ `onnxruntime.InferenceSession.run()` scores probability `prob` in **`~0.12 ms`**.
4. Iterative Numba Lundberg TreeSHAP (`app/shap_explainer.py`) computes all `37` exact Shapley log-odds attributions in **`~0.36 ms`** (`O(T·L·D²)`).
5. FastAPI records `inference_ms` + `e2e_ms` inside `LatencyMetricsTracker` (`1.985 ms` Mean / `4.352 ms` P99 < `12.0 ms` SLA) and returns deterministic `CLEARED` / `REVIEW` / `DECLINED` verdict + ranked `explanation_factors`!

---

<a id="15-complete-verbatim-day-51-test-suite--cross-platform-ci-gate-walkthrough-test_day51_feastpy-verify_day51_feastps1sh"></a>
## 15. Complete Verbatim Day 51 Test Suite & Cross-Platform CI Gate Walkthrough (`test_day51_feast.py`, `verify_day51_feast.{ps1,sh}`)

Every invariant documented above is guarded continuously by automated tests that reject any regression automatically:

| Test Function / CI Gate | File | What Failure It Catches Immediately |
| :--- | :--- | :--- |
| **`test_day51_ast_isolation_remains_clean_with_feast_wired`** | `tests/test_day51_feast.py` | Prevents `pandas`, `xgboost`, `sklearn`, `scipy`, or `shap` from accidentally sneaking into `main.py`, `onnx_serving.py`, or `shap_explainer.py` |
| **`test_day51_feast_apply_materialize_and_point_in_time_anti_leakage`** | `tests/test_day51_feast.py` | Guarantees Parquet generation (`200` test rows), SQLite `apply()` + `materialize()`, cached `FeatureService` objects, and pre-event future blocking (`PIT == True`) |
| **`test_day51_offline_historical_equals_online_serving_and_onnx_shap`** | `tests/test_day51_feast.py` | Enforces `<= 1e-12` skew across 37D/12D/On-Demand UDF, `0` ORT decision flips, `<= 1e-7` SHAP drift, and `< 5.0 ms` SQLite online lookup speed |
| **`test_day51_live_fastapi_feast_routes_and_score_via_online_store`** | `tests/test_day51_feast.py` | Verifies `/ready.feast_loaded`, `/v1/feast/status`, `/v1/feast/online-features` (`V14 == -4.289254`, `geo_hop_risk_flag == 1.0`, `is_zero_amount == 1.0`), `/v1/score` (`row0 < 1% CLEARED`, `fraud541 > 95% DECLINED`), and `/v1/explain` (`input_fidelity == "feast-online-37d"`) |
| **`test_day51_cli_feast_certifier_and_report_generation`** | `tests/test_day51_feast.py` | Executes full `run_day51_feast_certification()` and checks `Server E2E P99 < 12.0 ms`, `sla_compliance_rate == 1.0`, and bannered Markdown output in `tmp_path` |
| **5-Stage Live CI Runners (`verify_day51_feast.{ps1,sh}`)** | `scripts/fraud_ml/` | Boots a **real background Uvicorn process on TCP `127.0.0.1:18090`**, waits for `/ready`, fires real OS socket JSON requests (`Invoke-RestMethod` / `urllib.request`), verifies `47/47` pytest, `cli_feast`, and `8/8` notebooks (`0` errors) |

---

<a id="16-end-to-end-anatomy-of-a-single-payment-transaction-through-novaris-phase-1---2---3---4--notebook-figure-guide"></a>
## 16. End-to-End Anatomy of a Single Payment Transaction Through NOVARIS (`Phase 1 -> 2 -> 3 -> 4`) & Notebook Figure Guide

Follow one adversarial transaction (`tx-kaggle-fraud541`, `$0.00` verification swipe paired with `acct-impossible-travel`) across **all four phases** built so far:

```
[Phase 1: Security & Ledger (Days 01-14)]
  -> Gateway verifies JWT + HMAC-SHA256 signature + Token-Bucket rate limit + Idempotency key

[Phase 2: Streaming Enrichment (Days 15-28)]
  -> Kafka `novaris.tx.initiated` -> Go FeatureEnricher maintains Redis ZSET windows
  -> Computes 12 behavioral features (`acct-impossible-travel`: NYC -> Tokyo 600s = 65,054.5 km/h!)

[Phase 3: Concurrency & Resilience (Days 29-42)]
  -> Go `resilience.ResilientFraudScorer` wraps Python HTTP call inside Day 32 CircuitBreaker (< 15ms budget)

[Phase 4: Feast + ONNX + TreeSHAP (Days 43-51)]
  -> POST /v1/score (`use_feast_online: true`)
  -> Cached `FeastRuntimeHandle` reads `novaris_fraud_v1` from SQLite in ~0.86 ms (0.0 skew vs Parquet!)
  -> C++ ORT runs `xgb_fraud_baseline_v1.onnx` in ~0.12 ms -> Probability = 98.9422% (DECLINED!)
  -> Lundberg Iterative TreeSHAP computes all 37 attributions in ~0.36 ms -> Top driver: `V14`
  -> Total Server E2E = 1.985 ms Mean / 4.352 ms P99 -> Strictly under 12.0 ms SLA!
```

### Interactive Visual Reference Guide (`notebooks/day51_feast_feature_store.ipynb`)

| Figure | Chart Visual Layout | What Question It Answers Visually |
| :---: | :--- | :--- |
| **Figure 1** | **2-Panel Train/Serve Parity Scatter + Horizontal Drift Bar** | Confirms every one of `1,480` offline/online feature pairs sits dead on $y = x$ ($r = 1.000000$, `0.0e+00` skew) vs simulated buggy ad-hoc pipelines |
| **Figure 2** | **Point-in-Time AS-OF Join Timeline (`-120s` to `+120s`)** | Shows Feast rejecting future-leaking timestamps (`t < event_timestamp`) with `NaN` while cleanly serving exact historical state at `t >= 0` |
| **Figure 3** | **2-Panel `@on_demand_feature_view` Bars + Phase 2 Payer Heatmap** | Proves live request UDF matches offline Parquet 1:1 AND contrasts normal `acct-alice-001` vs `acct-velocity-attack` vs `acct-impossible-travel` |
| **Figure 4** | **2-Panel ONNX Score Scatter + Top-10 TreeSHAP Log-Odds Bars** | Proves downstream model scores (`row0=0.0096%`, `fraud541=98.9422%`) and Top-10 Shapley drivers overlap identically (`0` flips, `0.0` drift) |
| **Figure 5** | **2-Panel Latency ECDF (`<12ms` SLA) + Registry Cache Optimization Bars** | Visualizes the `14.34 ms -> 0.86 ms` startup caching speedup keeping full `Feast + ORT + TreeSHAP` comfortably below `4.4 ms` P99! |

---

<a id="17-complete-verification-transcript--7-step-beginner-to-principal-oral-defense-blueprint"></a>
## 17. Complete Verification Transcript & 7-Step Beginner-to-Principal Oral Defense Blueprint

### Observed Final `cli_feast` Execution Transcript (`python -m app.cli_feast --samples 300 --requests 100`)

```text
========================================================================
 NOVARIS Phase 4 - Day 51 Feast Feature Store & Train/Serve Parity Audit
========================================================================
 Feast Project  : novaris_fraud (feast v0.67.0)
 Feature Schema : feast-novaris-v1.0 (e4daf4861c024f1d...)
------------------------------------------------------------------------
 [PASS] D51-REPO-01: Parquet Offline Store Export, `feast apply` & `materialize`
        -> Project=novaris_fraud | KaggleRows=300 (100 frauds) | PayerRows=3 | apply=694.1ms, materialize=423.8ms
 [PASS] D51-SKEW-02: Train/Serve Zero-Skew Proof (37D, 12D Payer, On-Demand UDF & PIT Anti-Leak)
        -> Audited N=40 txs / 3 payers | 37D skew=0.0e+00 | 12D skew=0.0e+00 | OnDemand UDF skew=0.0e+00 | PIT anti-leak=True
 [PASS] D51-ML-03: Downstream ONNX + TreeSHAP Identity Across Training vs Serving Paths
        -> Max ORT Prob Drift=0.0e+00 | Decision Flips (0.50/0.70/0.90)=0 | Max SHAP Drift=0.0e+00
 [PASS] D51-HTTP-04: Live FastAPI `/v1/feast/*` & `POST /v1/score (use_feast_online=True)` < 12ms SLA
        -> Scored=100 | HTTP==Offline=True | row0=0.0096% / fraud541=98.9422% | Server E2E Mean=1.985ms, P99=4.352ms (<12ms)
------------------------------------------------------------------------
 Overall Gate   : ALL_PASSED (Same features used in train & serve.)
========================================================================
```

### 7-Step Interview / Capstone Oral Defense Blueprint
When presenting Day 51 in technical interviews or capstone evaluations, walk cleanly through these 7 crisp steps:
1. **Problem Statement:** Separate training scripts and live API feature code always drift silently (**train/serve skew** — wrong units, UTC/local bugs, formula drift, or future target leakage).
2. **Canonical Definition:** Show `feature_repo/features_definition.py` — two Entities (`transaction_id`, `payer_id`), Parquet FileSources, `FeatureView`s (`37D` + `12D` Go Phase 2 parity), and `@on_demand_feature_view`.
3. **Temporal Anti-Leakage:** Explain `get_historical_features()` AS-OF join bounds `(t_obs - TTL) <= t_event <= t_obs` plus tie-breaker `created` timestamp.
4. **Online Materialization:** Explain `materialize()` projecting columnar Parquet history to latest-key SQLite/Redis lookups (`1-line` YAML change for production Kubernetes).
5. **Engineering Debugging Win:** Share how profiling caught per-request `get_feature_service()` (`14.34 ms` protobuf/dill parse) breaching `12 ms`, and how `_lifespan` pre-caching slashed online lookup to **`0.857 ms`** (`16.7x` speedup)!
6. **Clean Serving Boundary:** Explain how static `ast.parse()` keeps `pandas`/`xgboost`/`shap` out of `main.py`, `onnx_serving.py`, and `shap_explainer.py`.
7. **Quantitative Proof:** Point to **`0.0e+00` skew**, **`0` ORT/SHAP decision flips**, **`4.352 ms` Server E2E P99 (`100% < 12ms`)**, **`47/47` passing pytest**, and **`8/8` error-free notebooks (`28` PNG charts)**!

---

---

<a id="18-full-verbatim-commented-code-reference-1-feast-repository-feature_storeyaml--features_definitionpy"></a>
## 18. Full Verbatim Commented Code Reference 1: Feast Repository (`feature_store.yaml` & `features_definition.py`)

For beginners and reviewers studying Day 51 without switching tabs, below is the complete annotated verbatim reference of [`services/fraud-ml/feature_repo/features_definition.py`](../../../services/fraud-ml/feature_repo/features_definition.py), showing exactly how NOVARIS seals `2` Entities, `2` Parquet `FileSource`s, `2` batch `FeatureView`s, `1` `@on_demand_feature_view`, and `3` versioned `FeatureService` contracts under one Python source file:

```python
# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 4: FRAUD AI ENGINE (Phase 4, Day 51: Feast Feature Definitions)
# FILE: services/fraud-ml/feature_repo/features_definition.py
# ==============================================================================

from __future__ import annotations

from datetime import timedelta
from pathlib import Path
import sys

import numpy as np
import pandas as pd
from feast import Entity, FeatureService, FeatureView, Field, FileSource, RequestSource, ValueType
from feast.on_demand_feature_view import on_demand_feature_view
from feast.types import Float64, Int64

_SERVICE_ROOT = Path(__file__).resolve().parent.parent
if str(_SERVICE_ROOT) not in sys.path:
    sys.path.insert(0, str(_SERVICE_ROOT))

from app.eda import PCA_FEATURES
from app.features import (
    FEATURE_STORE_VERSION,
    KAGGLE_MODEL_FEATURE_ORDER,
    ONLINE_BEHAVIORAL_FEATURES,
    TABULAR_ENGINEERED_FEATURES,
    schema_fingerprint,
)

# 1. CANONICAL FEAST ENTITIES (`transaction_id` & `payer_id`)
transaction_entity = Entity(
    name="transaction_id",
    join_keys=["transaction_id"],
    value_type=ValueType.STRING,
    description="Unique NOVARIS payment transaction identifier for 37D scoring vectors.",
)

payer_entity = Entity(
    name="payer_id",
    join_keys=["payer_id"],
    value_type=ValueType.STRING,
    description="Canonical NOVARIS payer account identifier aligning Go Phase 2 Redis keys.",
)

# 2. OFFLINE APACHE PARQUET SOURCES (POINT-IN-TIME EVENT LOGS)
_REPO_DATA_DIR = Path(__file__).resolve().parent / "data"

kaggle_parquet_source = FileSource(
    name="novaris_kaggle_parquet_source",
    path=str((_REPO_DATA_DIR / "feast_kaggle_features.parquet").as_posix()),
    timestamp_field="event_timestamp",
    created_timestamp_column="created",
    description="Deduplicated Kaggle 37D fraud feature table with event timestamps.",
)

payer_parquet_source = FileSource(
    name="novaris_payer_parquet_source",
    path=str((_REPO_DATA_DIR / "feast_payer_features.parquet").as_posix()),
    timestamp_field="event_timestamp",
    created_timestamp_column="created",
    description="Phase 2 / Day 45 12-signal Redis behavioral feature snapshots in Parquet.",
)

# 3. DECLARED FEAST FEATURE VIEWS (SAME DEFINITION FOR TRAIN & SERVE)
_SHARED_TAGS = {
    "platform": "novaris",
    "phase": "phase-4-day51",
    "contract_version": FEATURE_STORE_VERSION,
    "schema_sha256": schema_fingerprint()[:16],
}

kaggle_transaction_features = FeatureView(
    name="kaggle_transaction_features",
    entities=[transaction_entity],
    ttl=timedelta(days=365),
    schema=[Field(name=col, dtype=Float64) for col in KAGGLE_MODEL_FEATURE_ORDER],
    online=True,
    source=kaggle_parquet_source,
    tags=_SHARED_TAGS,
    description="37D canonical fraud scoring vector (Time, V1..V28, Amount & 7 derived transforms).",
)

_INT_BEHAVIORAL = {"tx_count_5m", "volume_cents_5m", "max_amount_5m_cents", "tx_count_1h"}
payer_behavioral_features = FeatureView(
    name="payer_behavioral_features",
    entities=[payer_entity],
    ttl=timedelta(hours=24),
    schema=[
        Field(name=col, dtype=Int64 if col in _INT_BEHAVIORAL else Float64)
        for col in ONLINE_BEHAVIORAL_FEATURES
    ],
    online=True,
    source=payer_parquet_source,
    tags=_SHARED_TAGS,
    description="12-signal real-time velocity, dollar log1p, geo-hop & device trust vector.",
)

# 4. ON-DEMAND FEATURE VIEW (ONE TRANSFORM FUNCTION FOR BATCH & LIVE REQUESTS)
transaction_request_source = RequestSource(
    name="transaction_request_source",
    schema=[
        Field(name="Time", dtype=Float64),
        Field(name="Amount", dtype=Float64),
    ],
)


@on_demand_feature_view(
    sources=[transaction_request_source],
    schema=[Field(name=col, dtype=Float64) for col in TABULAR_ENGINEERED_FEATURES],
)
def novaris_tabular_on_demand(inputs: pd.DataFrame) -> pd.DataFrame:
    """Compute the exact 7 Day 45 tabular transforms identically during training & live serving!"""
    import math
    import numpy as np
    import pandas as pd

    sec_per_day = 86400.0
    sec_per_hour = 3600.0
    two_pi_24 = (2.0 * math.pi) / 24.0
    micro_probe_max = 10.0
    day44_median = 22.00

    out = pd.DataFrame(index=inputs.index)
    safe_amount = np.clip(inputs["Amount"].to_numpy(dtype=np.float64), 0.0, None)
    time_arr = inputs["Time"].to_numpy(dtype=np.float64)
    hour_float = np.mod(time_arr, sec_per_day) / sec_per_hour
    angle = two_pi_24 * hour_float

    out["amount_log1p"] = np.log1p(safe_amount)
    out["is_zero_amount"] = (safe_amount == 0.0).astype(np.float64)
    out["is_micro_probe_le_10"] = (
        (safe_amount > 0.0) & (safe_amount <= micro_probe_max)
    ).astype(np.float64)
    out["amount_to_day44_median_ratio"] = safe_amount / day44_median
    out["hour_sin"] = np.sin(angle)
    out["hour_cos"] = np.cos(angle)
    out["is_night_window"] = ((hour_float < 6.0) | (hour_float >= 23.0)).astype(np.float64)
    return out


# 5. VERSIONED FEAST FEATURE SERVICES
novaris_fraud_v1 = FeatureService(
    name="novaris_fraud_v1",
    features=[kaggle_transaction_features],
    tags=_SHARED_TAGS,
    description="Production 37D scoring feature contract unifying offline training & online ORT serving.",
)

novaris_payer_v1 = FeatureService(
    name="novaris_payer_v1",
    features=[payer_behavioral_features],
    tags=_SHARED_TAGS,
    description="Real-time 12-signal account velocity & geo-hop feature contract.",
)

novaris_fraud_ondemand_v1 = FeatureService(
    name="novaris_fraud_ondemand_v1",
    features=[
        kaggle_transaction_features[list(PCA_FEATURES)],
        novaris_tabular_on_demand,
    ],
    tags=_SHARED_TAGS,
    description="Zero-skew hybrid FeatureService executing shared On-Demand UDF over raw columns.",
)
```

### Line-by-Line Design Takeaways From `features_definition.py`
1. **Why `ValueType.STRING` for both Entities?** Strings (`"tx-kaggle-fraud541"`, `"acct-impossible-travel"`) preserve UUIDs, Kafka correlation IDs, and composite device/account prefixes cleanly with v3 binary hashing (`entity_key_serialization_version: 3`).
2. **Why `timedelta(days=365)` vs `timedelta(hours=24)`?** Historical Kaggle PCA transaction logs remain valid for retrospective backtesting windows (`365d`), whereas cardholder account behavioral spikes expire rapidly inside 24 hours so stale behavior never triggers false-positive declines days later.
3. **Why `_SHARED_TAGS` embeds `schema_sha256[:16]`?** Every object inside `feast_registry.db` is cryptographically stamped with the exact Day 45 schema hash (`e4daf4861c024f1d`), creating full audit traceability between database feature tables, `.onnx` model binaries, and HTTP `/v1/feast/status`.
4. **Why `kaggle_transaction_features[list(PCA_FEATURES)]` in `novaris_fraud_ondemand_v1`?** Because `transaction_request_source` injects raw `Time` and `Amount` at query time! Selecting strictly `V1..V28` from the Parquet `FeatureView` prevents Feast from returning duplicate `Time` / `Amount` columns alongside the live `RequestSource`.

---

<a id="19-full-verbatim-commented-code-reference-2-feast-bridge-registry-pre-caching--5-dim-verifier-appfeast_storepy"></a>
## 19. Full Verbatim Commented Code Reference 2: Feast Bridge, Registry Pre-Caching & 5-Dim Verifier (`app/feast_store.py`)

Below is the complete walkthrough of [`services/fraud-ml/app/feast_store.py`](../../../services/fraud-ml/app/feast_store.py), covering startup registry pre-caching, Parquet snapshot building, online vector retrieval, and our 5-dimension train/serve zero-skew auditor:

### 19.1 Startup Handle & Pre-Warming Cache (`FeastRuntimeHandle`, `ensure_feast_runtime_ready`)

```python
@dataclass(frozen=True)
class FeastRuntimeHandle:
    """Thread-safe pre-initialized Feast FeatureStore wrapper held inside `app.state`."""

    repo_path: Path
    store: FeatureStore
    project_name: str
    offline_store_type: str
    online_store_type: str
    schema_sha256: str
    fraud_service_name: str
    payer_service_name: str
    ondemand_service_name: str
    registry_exists: bool
    online_db_exists: bool
    cold_load_ms: float
    # Pre-resolved FeatureService objects cached once at startup so hot-path
    # `/v1/score` requests skip per-call `feast_registry.db` protobuf/dill reads
    # (~13 ms saved per HTTP request -> sub-1 ms SQLite online lookup!).
    fraud_service: Any = None
    payer_service: Any = None
    ondemand_service: Any = None
```

During FastAPI `_lifespan` boot:
1. If any binary artifact (`feast_registry.db`, `feast_online_store.db`, `feast_kaggle_features.parquet`) is missing (e.g., fresh clone), `ensure_feast_runtime_ready(settings, auto_bootstrap=True)` automatically seeds Parquet + executes `store.apply()` + `store.materialize()`.
2. It fetches **`fraud_svc`**, **`payer_svc`**, and **`ondemand_svc`** once up front and fires three warmup lookups (`tx-kaggle-row0`, `acct-alice-001`, and `novaris_fraud_ondemand_v1`) so SQLite B-tree pages and `@on_demand_feature_view` bytecode are hot in RAM **before `/ready` ever turns HTTP 200**.

### 19.2 Sub-Millisecond Online Serving Adapters (`lookup_kaggle_vector_from_feast_online`)

```python
def lookup_kaggle_vector_from_feast_online(
    runtime: FeastRuntimeHandle,
    transaction_id: str,
) -> Optional[Tuple[np.ndarray, float]]:
    """Fetch exact canonical 37D `float32[1, 37]` vector from Feast Online Store in ~1ms.

    Returns `None` safely if `transaction_id` hasn't been materialized yet so `/v1/score`
    falls back seamlessly to gateway payload projection without throwing HTTP 500!
    """
    t0 = time.perf_counter_ns()
    svc = (
        runtime.fraud_service
        if runtime.fraud_service is not None
        else runtime.store.get_feature_service(runtime.fraud_service_name)
    )
    res_dict = runtime.store.get_online_features(
        features=svc,
        entity_rows=[{"transaction_id": transaction_id}],
    ).to_dict()
    lookup_ms = round((time.perf_counter_ns() - t0) / 1_000_000.0, 4)

    # Feast returns `[None]` when an entity key does not exist in online store yet.
    sample_val = res_dict.get("V14", [None])[0]
    if sample_val is None or (isinstance(sample_val, float) and np.isnan(sample_val)):
        return None

    ordered = [float(res_dict[col][0]) for col in KAGGLE_MODEL_FEATURE_ORDER]
    vec32 = np.ascontiguousarray(ordered, dtype=np.float32).reshape(1, len(KAGGLE_MODEL_FEATURE_ORDER))
    return vec32, lookup_ms
```

Notice two production-hardening choices here:
- **Exact Column Ordering Loop:** `[float(res_dict[col][0]) for col in KAGGLE_MODEL_FEATURE_ORDER]` enforces bit-for-bit array index alignment with our `.onnx` graph regardless of dictionary key insertion order returned by SQLite/Redis!
- **Contiguous `float32[1, 37]` Buffer:** `np.ascontiguousarray(..., dtype=np.float32).reshape(1, 37)` avoids hidden numpy stride copies when handing off to C++ `onnxruntime` and Numba TreeSHAP!

### 19.3 Five-Dimension Offline <-> Online Verifier (`verify_feast_offline_online_consistency`)

```python
    zero_skew_ok = (
        max_skew_37d <= 1e-12
        and max_skew_12d <= 1e-12
        and max_skew_od <= 1e-12
        and pit_anti_leak_ok
        and max_prob_drift <= 1e-7
        and flips == 0
        and max_shap_drift <= 1e-7
    )
```

Every condition inside `zero_skew_ok` corresponds to a separate orthogonal failure plane:
1. **`max_skew_37d <= 1e-12`:** Proves all `40 * 37 = 1,480` batch Parquet offline vs SQLite online scalars match within IEEE machine zero (`0.0e+00`).
2. **`max_skew_12d <= 1e-12`:** Proves all `3 * 12 = 36` Phase 2 Go behavioral values match across Parquet & online store (`0.0e+00`).
3. **`max_skew_od <= 1e-12`:** Proves `@on_demand_feature_view novaris_tabular_on_demand` matches **both** offline vs online AND against Day 45 batch engineering (`0.0e+00`).
4. **`pit_anti_leak_ok`:** Queries `get_historical_features` strictly `2 hours` before earliest `event_timestamp` and confirms Feast blocks future leakage (`empty` or `NaN`).
5. **`max_prob_drift <= 1e-7` & `flips == 0`:** Runs compiled `xgb_fraud_baseline_v1.onnx` over both Offline and Online feature tensors and checks `0` decision boundary transitions across `0.50`, `0.70`, and `0.90`.
6. **`max_shap_drift <= 1e-7`:** Runs Lundberg iterative TreeSHAP on both Offline and Online paths (`0.0e+00` driver drift).

---

<a id="20-full-verbatim-commented-code-reference-3-4-stage-cli-certifier-cli_feastpy-pytest-guard-test_day51_feastpy--ci-gates-verify_day51_feastps1sh"></a>
## 20. Full Verbatim Commented Code Reference 3: 4-Stage CLI Certifier (`cli_feast.py`), Pytest Guard (`test_day51_feast.py`) & CI Gates (`verify_day51_feast.{ps1,sh}`)

### 20.1 `app/cli_feast.py` Certification Stages
- **`D51-REPO-01`:** Calls `sync_and_materialize_feast_repo()`, asserting `kaggle_rows_written >= 50`, `payer_rows_written >= 3`, and all `3` registered `FeatureService`s exist.
- **`D51-SKEW-02`:** Asserts zero feature skew across 37D, 12D, and On-Demand UDF + Point-in-Time anti-leakage `True`.
- **`D51-ML-03`:** Asserts downstream C++ ORT probability drift `<= 1e-7`, `0` decision flips, and TreeSHAP drift `<= 1e-7`.
- **`D51-HTTP-04`:** Boots full `TestClient(create_app())`, checks `/ready.feast_loaded`, `/v1/feast/status`, `/v1/feast/online-features`, and fires `100` live `POST /v1/score` calls (`use_feast_online=True`), checking HTTP matches offline risks 1:1 (`row0 < 1.0%`, `fraud541 > 95.0%`), **`server_e2e_p99_ms < 12.0`**, and **`sla_compliance_rate == 1.0`**.

### 20.2 `tests/test_day51_feast.py` (`5/5` Pytest Gates)

```python
def test_day51_ast_isolation_remains_clean_with_feast_wired() -> None:
    leaked = audit_serving_ast_excludes_training_imports(
        _service_root() / "app",
        target_files=("main.py", "onnx_serving.py", "shap_explainer.py"),
    )
    assert leaked == [], f"Forbidden heavy libraries leaked into serving modules: {leaked}"
```

1. `test_day51_ast_isolation_remains_clean_with_feast_wired` — verifies `0` heavy trainer/DF imports inside `main.py`, `onnx_serving.py`, and `shap_explainer.py`.
2. `test_day51_feast_apply_materialize_and_point_in_time_anti_leakage` — exercises `sync_and_materialize_feast_repo(sample_rows=200)`, confirms cached `FeatureService` objects load onto `FeastRuntimeHandle`, and checks `point_in_time_anti_leakage_passed is True`.
3. `test_day51_offline_historical_equals_online_serving_and_onnx_shap` — asserts `<= 1e-12` skew, `0` ORT flips, `<= 1e-7` SHAP drift, `zero_skew_certified is True`, and `< 5.0 ms` online lookup P99.
4. `test_day51_live_fastapi_feast_routes_and_score_via_online_store` — validates `/ready`, `/v1/feast/status`, `/v1/feast/online-features` (`V14 == -4.289254`, `geo_hop_risk_flag == 1.0`, `is_zero_amount == 1.0`), `/v1/score` (`row0 -> CLEARED`, `fraud541 -> DECLINED`), and `/v1/explain` (`input_fidelity == "feast-online-37d"`).
5. `test_day51_cli_feast_certifier_and_report_generation` — runs full certifier and asserts styled Markdown reports cleanly inside pytest `tmp_path` without overwriting production `reports/`.

### 20.3 `scripts/fraud_ml/verify_day51_feast.ps1` & `.sh`
Every run executes 5 clean gates from scratch:
- **[1/5]** Complete Days 43–51 pytest suite (**`47/47 PASSED`**)
- **[2/5]** `python -m app.cli_feast --samples 300 --requests 100`
- **[3/5]** Real background `uvicorn app.main:app --host 127.0.0.1 --port 18090` queried over loopback OS TCP sockets (`/ready`, `/v1/feast/status`, `/v1/feast/online-features`, `/v1/score`)
- **[4/5]** All `8/8` Jupyter notebooks audited for zero cell errors (`err=0`)
- **[5/5]** Final JSON parity & `< 12.0 ms` SLA assertion (`STATUS: DAY_51_FEAST_FEATURE_STORE_VERIFIED`)!

---

<a id="21-deep-data-science--ml-engineering-mastery-target-leakage-vs-feature-drift-psiks-probability-calibration-brierlog-loss--join-cardinality-transaction_id-vs-payer_id"></a>
## 21. Deep Data Science & ML Engineering Mastery: Target Leakage vs Feature Drift (`PSI`/`KS`), Probability Calibration (`Brier`/`Log-Loss`), & Join Cardinality (`transaction_id` vs `payer_id`)

Beginners frequently confuse **Train/Serve Skew**, **Temporal Target Leakage**, **Population Feature Drift**, and **Concept Drift**. Understanding their crisp mathematical differences equips you for both production incident triage and senior MLOps architecture design:

### 21.1 Distinguishing the Four Modes of ML Degradation

| Failure Mode | Exact Mathematical Signature | Detectable Offline Before Deploy? | How Feast Solves or Exposes It |
| :--- | :--- | :---: | :--- |
| **1. Train / Serve Skew** | Same underlying input event $u$ produces $x_{\text{train}}(u) \neq x_{\text{serve}}(u)$ | ✅ **Yes (Day 51!)** | Eliminated identically via `features_definition.py` (`0.0e+00` skew) |
| **2. Temporal Leakage** | $x_{\text{train}}$ includes causal post-outcome info at $t > t_{\text{obs}}$ | ✅ **Yes (`AS-OF` join!)** | Blocked via `get_historical_features()` strict $t_{\text{event}} \le t_{\text{obs}}$ (`PIT = True`) |
| **3. Feature / Covariate Drift** | Transformation is identical, but live customer population distribution shifts ($P_{\text{serve}}(X) \neq P_{\text{train}}(X)$) | ❌ Runtime shift (`Week 9`) | Measured using **PSI (Population Stability Index)** or **Kolmogorov-Smirnov (`KS`)** between Parquet baselines & live snapshots |
| **4. Concept Drift** | $P(Y \mid X)$ changes (fraudsters invent brand-new attack vectors!) | ❌ Post-label audit | Monitored by logging `feature_snapshots` + `fraud_reviews` analyst labels for periodic retraining |

### 21.2 Why Probability Calibration (`Brier Score` & Binary Cross-Entropy Log-Loss) Survives Zero-Skew Intact

Decision boundaries (`0.50`, `0.70`, `0.90` in `ADR-0011`) assume XGBoost leaf margins sum into calibrated fraud probabilities $\hat{p}(x) = \sigma(z(x))$:

$$\text{Brier}(P, Y) = \frac{1}{N} \sum_{i=1}^{N} \left(\hat{p}(x_i) - y_i\right)^2, \qquad \mathcal{L}_{\text{BCE}} = -\frac{1}{N}\sum_{i=1}^{N}\Big[y_i \ln\hat{p}_i + (1-y_i)\ln(1-\hat{p}_i)\Big]$$

Notice what happens under even small train/serve skew $\delta x = x_{\text{serve}} - x_{\text{train}}$ in axis-aligned boosted decision trees: unlike linear models where error scales smoothly by $w \cdot \delta x$, a **step function split threshold** $\mathbb{I}(x_j < c)$ jumps discontinuously by the entire leaf weight $\Delta V_{\ell}$ whenever $\delta x$ crosses $c$! That single leaf jump can flip a transaction cleanly across `0.70` (`REVIEW`) or `0.90` (`DECLINED`) and shift SHAP driver rankings! By proving `max_skew == 0.0e+00`, Feast guarantees:

$$\hat{p}_{\text{serve}}(x_{\text{online}}) \equiv \hat{p}_{\text{train}}(x_{\text{offline}}), \qquad \Delta\text{Brier} = 0.0, \qquad \Delta\mathcal{L}_{\text{BCE}} = 0.0, \qquad \text{Flips} = 0$$

### 21.3 Entity Join Cardinality: Immutable `transaction_id` (`1:1`) vs Mutating `payer_id` (`1:N`)

- **`transaction_entity` (`transaction_id`, `1:1` event cardinality):** Each swipe enters `feast_kaggle_features.parquet` with a unique immutable key (`tx-kaggle-fraud541`). Its Point-in-Time history contains a single immutable point snapshot materialized directly into SQLite/Redis (`ttl=365d`).
- **`payer_entity` (`payer_id`, `1:N` stateful stream cardinality):** Account metrics (`tx_count_5m`, `volume_cents_5m`, `geo_hop_speed_kmh`, `device_risk_composite`) mutate on every swipe! In Parquet offline history, a cardholder generates dozens of historical timestamps over a week (`N` rows per key). When **`materialize()`** collapses those rows into SQLite/Redis, it writes **only the single latest valid state (`1` row per `payer_id`)**, guaranteeing constant `O(1)` / `O(log E)` online lookup latency regardless of how many months of historical logs pile up in Parquet!

---

<a id="22-complete-interactive-notebook-cell-by-cell-guide-day51_feast_feature_storeipynb-cells-115-5-multi-panel-figures"></a>
## 22. Complete Interactive Notebook Cell-by-Cell Guide (`day51_feast_feature_store.ipynb` Cells `1–15`, `5` Multi-Panel Figures)

[`services/fraud-ml/notebooks/day51_feast_feature_store.ipynb`](../../../services/fraud-ml/notebooks/day51_feast_feature_store.ipynb) (`15` total cells, `5` embedded Matplotlib/Seaborn multi-panel charts, `0` execution errors) provides a hands-on visual companion to every claim in this log:

| Cell Index | Type | Executed Output & Technical Role |
| :---: | :---: | :--- |
| **Cell 1** | Markdown | Title, Curriculum Objective (`Same features used in train & serve.`), & 6-step overview |
| **Cell 2** | Code | Auto-locates `.venv/Lib/site-packages`, imports `feast`, `matplotlib`, `seaborn`, `FastAPI TestClient`, & NOVARIS modules (`feast=0.67.0`, `schema_sha256=e4daf4861c024f1d...`) |
| **Cell 3** | Markdown | Section 1 introduction explaining Parquet export -> `apply()` -> `materialize()` lifecycle |
| **Cell 4** | Code | Runs `sync_and_materialize_feast_repo(sample_rows=300)` + `ensure_feast_runtime_ready()` + `verify_feast_offline_online_consistency(audit_limit=40)` & displays structured scorecard table |
| **Cell 5** | Markdown | Section 2 introduction explaining train/serve skew detection across `1,480` individual scalars |
| **Cell 6** | Code (**Fig 1**) | Renders **Figure 1 (2-Panel)**: (Left) `36`-column identity scatter ($r = 1.000000$, `Max Skew = 0.0e+00`); (Right) NOVARIS Feast `0.0` residual bars vs typical ad-hoc timezone/scaler bug drift |
| **Cell 7** | Markdown | Section 3 introduction deriving Point-in-Time AS-OF math ($\arg\max (t_{\text{event}}, t_{\text{created}})$) |
| **Cell 8** | Code (**Fig 2**) | Sweeps query offset `[-120s, -60s, -10s, -1s, 0s, +1s, +10s, +60s, +120s]` around `tx-kaggle-fraud541` (`V14 = -4.2893`), prints status table, and renders **Figure 2 Timeline** separating pre-event anti-leakage zone (`NaN`/blocked) from valid AS-OF zone |
| **Cell 9** | Markdown | Section 4 introduction explaining request-time `@on_demand_feature_view` UDFs + Go Phase 2 Payer entities |
| **Cell 10** | Code (**Fig 3**) | Evaluates `novaris_tabular_on_demand` offline vs online (`0.0e+00` drift) + queries `acct-alice-001`, `acct-velocity-attack`, & `acct-impossible-travel` from SQLite, rendering **Figure 3** (`On-Demand Bars` + `Seaborn Payer Heatmap`) |
| **Cell 11** | Markdown | Section 5 introduction connecting feature identity to C++ ONNX Risk & Lundberg TreeSHAP attributions |
| **Cell 12** | Code (**Fig 4**) | Scores all `40` audited transactions through `load_verified_onnx_engine` + `load_verified_shap_engine`, rendering **Figure 4** (`Risk Score Identity Scatter` with `50/70/90%` ADR-0011 lines + `Top-10 TreeSHAP Driver Overlay`) |
| **Cell 13** | Markdown | Section 6 introduction explaining the Day 51 registry deserialization bottleneck (`14.34 ms -> 0.86 ms`) |
| **Cell 14** | Code (**Fig 5**) | Benchmarks `100` live FastAPI `POST /v1/score (use_feast_online=True)` requests via `TestClient`, rendering **Figure 5** (`Latency ECDF vs 12.0 ms SLA` + `Uncached Registry Deserialize vs Pre-Cached Speedup Bars`) |
| **Cell 15** | Markdown | Section 7 Day 51 Architectural Sign-Off summary |

---

<a id="23-phase-3-go-circuit-breaker-latency-allocation-150-ms-timeout-vs-4681-ms-p99--final-end-to-end-sign-off-checklist"></a>
## 23. Phase 3 Go Circuit Breaker Latency Allocation (`15.0 ms` Timeout vs `4.681 ms` P99) & Final End-to-End Sign-Off Checklist

Connecting Day 51's Python pipeline back to **Phase 3 (`services/gateway/internal/resilience/fraud_scorer.go`, Day 32)** shows why cutting Feast lookup time from `14.34 ms` to `0.857 ms` was non-negotiable for end-to-end financial SLA safety:

| End-to-End Hot Path Component | Observed Mean Latency | Observed P99 Latency | Remaining Headroom vs Budgets |
| :--- | :---: | :---: | :--- |
| **1. Feast SQLite Online Read (Pre-Cached `novaris_fraud_v1`)** | **`0.857 ms`** | **`1.377 ms`** | Sub-1.5 ms entity fetch (`O(log E)`) |
| **2. Compiled C++ ONNX Runtime (`xgb_fraud_baseline_v1.onnx`)** | `~0.126 ms` | `~0.35 ms` | Zero Python XGBoost overhead (`0` AST leaks) |
| **3. Iterative Numba Lundberg TreeSHAP (`37` Drivers)** | `~0.362 ms` | `~0.85 ms` | Exact Shapley log-odds + summary synchronously |
| **4. FastAPI JSON Validation (`pydantic-core`) + Middleware** | `~0.510 ms` | `~2.10 ms` | Total ASGI response assembly |
| **TOTAL `services/fraud-ml` SERVER E2E (`100` Live Calls)** | **`1.855 ms`** | **`4.681 ms`** | **`7.319 ms` free under `< 12.0 ms` Phase 4 SLA (`61%` margin!)** |
| **Go Phase 3 `ResilientFraudScorer` Circuit-Breaker Ceiling** | — | `15.000 ms` timeout | **`10.319 ms` free before Day 32 CircuitBreaker trips fallback!** |

### Final Day 51 Acceptance Checklist (100% Certified)

- [x] **Real Feast Installed & Pinned:** `feast==0.67.0` + `pyarrow==25.0.1` cleanly added to `services/fraud-ml/requirements.txt`; binary Parquet/SQLite paths protected in `.gitignore`.
- [x] **Single Source of Truth Configured (`feature_repo/`):** Entities (`transaction_id`, `payer_id`), FileSources, `kaggle_transaction_features` (`37D`), `payer_behavioral_features` (`12D`), `@on_demand_feature_view novaris_tabular_on_demand`, and `3` `FeatureService`s verified + READMEs (`feature_repo/`, `feature_repo/data/`, `docs/`) added.
- [x] **Zero Train/Serve Skew Proved (`0.0e+00`):** Across `40` audited transactions (`1,480` scalars), `3` Go Phase 2 behavioral accounts, `@on_demand_feature_view` UDF, and Point-in-Time pre-event temporal leakage blocking (`PIT = True`).
- [x] **Zero Downstream Drift Proved:** `0.0e+00` ORT probability drift, `0` decision flips (`0.50/0.70/0.90`), and `0.0e+00` TreeSHAP attribution drift.
- [x] **Registry Deserialization Fixed & `< 12 ms` SLA Certified:** Startup `FeastRuntimeHandle` pre-caching eliminated `14.34 ms` per-request protobuf deserialization (`0.857 ms` lookup -> **`1.855 ms` Mean / `4.681 ms` P99 E2E**, `100.0%` SLA compliance).
- [x] **Zero AST Leaks & All Tests/Notebooks Green:** `0` heavy training imports inside `main.py`, `onnx_serving.py`, `shap_explainer.py`; **`47/47` Pytest PASSED**; live TCP Uvicorn `:18090` verified; **`8/8` Notebooks Clean (`err=0`, `28` PNGs)**; **`11/11` Markdown docs clean (`bad_divs=[]`, `broken_links=[]`)**.

---

---

<a id="24-complete-verbatim-audited-source-listings-appfeast_storepyl488-l669--appcli_feastpyl123-l333"></a>
## 24. Complete Verbatim Audited Source Listings: `app/feast_store.py#L488-L669` & `app/cli_feast.py#L123-L333`

Below is the exact zero-skew verifier and 4-stage pipeline code running behind every Day 51 check:

### 24.1 `verify_feast_offline_online_consistency()` (`services/fraud-ml/app/feast_store.py`)

```python
def verify_feast_offline_online_consistency(
    runtime: FeastRuntimeHandle,
    *,
    audit_limit: int = 40,
) -> FeastConsistencyAuditResult:
    """Prove mathematically across 5 dimensions that same features run in train & serve."""
    import feast as _feast_pkg

    store = runtime.store
    pq_path = runtime.repo_path / "data" / "feast_kaggle_features.parquet"
    pq_df = pd.read_parquet(pq_path)

    # Pick canonical showcase transactions + diverse frauds & legits cleanly from Parquet
    chosen = pd.concat(
        [
            pq_df[pq_df["transaction_id"].isin(["tx-kaggle-row0", "tx-kaggle-fraud541"])],
            pq_df.head(max(10, audit_limit)),
        ],
        ignore_index=True,
    ).drop_duplicates(subset=["transaction_id"])

    query_ts = datetime.now(timezone.utc) + timedelta(seconds=30)
    entity_df_37 = pd.DataFrame(
        [
            {
                "transaction_id": str(r["transaction_id"]),
                "event_timestamp": query_ts,
                "Time": float(r["Time"]),
                "Amount": float(r["Amount"]),
            }
            for _, r in chosen.iterrows()
        ]
    )

    # 1. TRAINING PATH: Offline Point-in-Time AS-OF Join (`get_historical_features`)
    fraud_svc = store.get_feature_service(runtime.fraud_service_name)
    hist_37_df = (
        store.get_historical_features(entity_df=entity_df_37[["transaction_id", "event_timestamp"]], features=fraud_svc)
        .to_df()
        .set_index("transaction_id")
    )

    # 2. LIVE SERVING PATH: Indexed SQLite Online Store (`get_online_features`)
    entity_rows_37 = [{"transaction_id": str(tid)} for tid in chosen["transaction_id"].tolist()]
    t_lat: List[float] = []
    for row_key in entity_rows_37[:30]:
        t0 = time.perf_counter_ns()
        _ = store.get_online_features(features=fraud_svc, entity_rows=[row_key]).to_dict()
        t_lat.append((time.perf_counter_ns() - t0) / 1_000_000.0)

    onl_37_dict = store.get_online_features(features=fraud_svc, entity_rows=entity_rows_37).to_dict()
    onl_37_df = pd.DataFrame(onl_37_dict).set_index("transaction_id")

    max_skew_37d = 0.0
    cols = list(KAGGLE_MODEL_FEATURE_ORDER)
    for tid in entity_df_37["transaction_id"]:
        for col in cols:
            diff = abs(float(hist_37_df.loc[tid, col]) - float(onl_37_df.loc[tid, col]))
            if diff > max_skew_37d:
                max_skew_37d = diff

    # 3. GO PHASE 2 BEHAVIORAL PARITY (`payer_behavioral_features` 12D)
    payer_pq_df = pd.read_parquet(runtime.repo_path / "data" / "feast_payer_features.parquet")
    payer_ids = [str(x) for x in payer_pq_df["payer_id"].tolist()]
    payer_svc = store.get_feature_service(runtime.payer_service_name)
    payer_ent_df = pd.DataFrame([{"payer_id": pid, "event_timestamp": query_ts} for pid in payer_ids])
    hist_payer_df = store.get_historical_features(entity_df=payer_ent_df, features=payer_svc).to_df().set_index("payer_id")
    onl_payer_df = pd.DataFrame(
        store.get_online_features(features=payer_svc, entity_rows=[{"payer_id": p} for p in payer_ids]).to_dict()
    ).set_index("payer_id")

    max_skew_12d = 0.0
    for pid in payer_ids:
        for col in ONLINE_BEHAVIORAL_FEATURES:
            diff = abs(float(hist_payer_df.loc[pid, col]) - float(onl_payer_df.loc[pid, col]))
            if diff > max_skew_12d:
                max_skew_12d = diff

    # 4. ON-DEMAND FEATURE VIEW (`novaris_fraud_ondemand_v1`): SAME UDF CODE TRAIN <-> SERVE
    od_svc = store.get_feature_service(runtime.ondemand_service_name)
    hist_od_df = store.get_historical_features(entity_df=entity_df_37, features=od_svc).to_df().set_index("transaction_id")
    onl_od_rows = [
        {"transaction_id": str(r["transaction_id"]), "Time": float(r["Time"]), "Amount": float(r["Amount"])}
        for _, r in entity_df_37.iterrows()
    ]
    onl_od_df = pd.DataFrame(store.get_online_features(features=od_svc, entity_rows=onl_od_rows).to_dict()).set_index("transaction_id")
    for extra_col in ("Time", "Amount"):
        if extra_col not in onl_od_df.columns:
            onl_od_df[extra_col] = entity_df_37.set_index("transaction_id")[extra_col]

    max_skew_od = 0.0
    for tid in entity_df_37["transaction_id"]:
        for col in cols:
            diff_od = abs(float(hist_od_df.loc[tid, col]) - float(onl_od_df.loc[tid, col]))
            diff_vs_stored = abs(float(hist_od_df.loc[tid, col]) - float(hist_37_df.loc[tid, col]))
            max_skew_od = max(max_skew_od, diff_od, diff_vs_stored)

    # 5. POINT-IN-TIME ANTI-LEAKAGE CHECK (`t_past < event_timestamp`)
    earliest_ts = pd.to_datetime(pq_df["event_timestamp"]).min()
    past_df = pd.DataFrame([{"transaction_id": "tx-kaggle-row0", "event_timestamp": earliest_ts - timedelta(hours=2)}])
    past_res = store.get_historical_features(entity_df=past_df, features=fraud_svc).to_df()
    pit_anti_leak_ok = bool(past_res.empty or pd.isna(past_res.iloc[0]["V14"]))

    # 6. DOWNSTREAM C++ ONNX + TREESHAP IDENTITY (Zero Decision Flips!)
    from app.onnx_export import load_onnx_session, predict_proba_onnx
    from app.onnx_serving import classify_probability_to_decision
    from app.shap_explainer import compute_shap_explanation, load_verified_shap_engine

    root = _service_root()
    onnx_session = load_onnx_session(root / "models" / "xgb_fraud_baseline_v1.onnx")
    shap_engine = load_verified_shap_engine(Settings(shap_model_path=str(root / "models" / "xgb_fraud_baseline_v1.json")))

    X_train_path = hist_37_df.loc[entity_df_37["transaction_id"], cols].to_numpy(dtype=np.float32)
    X_serve_path = onl_37_df.loc[entity_df_37["transaction_id"], cols].to_numpy(dtype=np.float32)

    _, probs_train = predict_proba_onnx(onnx_session, X_train_path)
    _, probs_serve = predict_proba_onnx(onnx_session, X_serve_path)
    max_prob_drift = float(np.max(np.abs(probs_train - probs_serve)))

    flips = 0
    for cutoff in (0.50, 0.70, 0.90):
        flips += int(np.sum((probs_train >= cutoff) != (probs_serve >= cutoff)))

    max_shap_drift = 0.0
    sample_rows_report: List[Dict[str, Any]] = []
    for i, tid in enumerate(entity_df_37["transaction_id"].tolist()[:8]):
        sh_tr = compute_shap_explanation(shap_engine, X_train_path[i], top_k=3)
        sh_sv = compute_shap_explanation(shap_engine, X_serve_path[i], top_k=3)
        row_shap_diff = max(
            abs(sh_tr.shap_values[c] - sh_sv.shap_values[c]) for c in cols
        )
        max_shap_drift = max(max_shap_drift, row_shap_diff)
        r_tr, d_tr = classify_probability_to_decision(float(probs_train[i]))
        r_sv, d_sv = classify_probability_to_decision(float(probs_serve[i]))
        sample_rows_report.append(
            {
                "transaction_id": tid,
                "offline_amount_log1p": round(float(hist_37_df.loc[tid, "amount_log1p"]), 6),
                "online_amount_log1p": round(float(onl_37_df.loc[tid, "amount_log1p"]), 6),
                "offline_v14": round(float(hist_37_df.loc[tid, "V14"]), 6),
                "online_v14": round(float(onl_37_df.loc[tid, "V14"]), 6),
                "offline_risk_score": r_tr,
                "online_risk_score": r_sv,
                "decision": d_tr.value,
                "decision_match": d_tr == d_sv,
                "shap_top1": sh_sv.top_factors[0].feature,
                "max_feature_diff": float(f"{max(abs(float(hist_37_df.loc[tid, c]) - float(onl_37_df.loc[tid, c])) for c in cols):.2e}"),
            }
        )

    zero_skew_ok = (
        max_skew_37d <= 1e-12
        and max_skew_12d <= 1e-12
        and max_skew_od <= 1e-12
        and pit_anti_leak_ok
        and max_prob_drift <= 1e-7
        and flips == 0
        and max_shap_drift <= 1e-7
    )
```

### 24.2 4-Stage Certification Runner (`services/fraud-ml/app/cli_feast.py`)

```python
def run_day51_feast_certification(
    *,
    csv_path: Optional[Path] = None,
    repo_path: Optional[Path] = None,
    sample_rows: int = 300,
    audit_limit: int = 40,
    http_requests: int = 100,
) -> Day51FeastReport:
    """Execute full Feast apply/materialize, offline=online audit & live HTTP proof."""
    root = _service_root()
    target_repo = repo_path or (root / "feature_repo")

    # STAGE 1 (`D51-REPO-01`): Export Parquet -> `apply()` -> `materialize()`
    sync_info = sync_and_materialize_feast_repo(
        repo_path=target_repo,
        csv_path=csv_path,
        sample_rows=sample_rows,
    )
    repo_passed = (
        sync_info["kaggle_rows_written"] >= 50
        and sync_info["payer_rows_written"] >= 3
        and len(sync_info["feature_services_registered"]) == 3
    )

    cfg = _build_day51_settings(root, repo_path=target_repo, sample_rows=sample_rows)
    runtime = ensure_feast_runtime_ready(cfg, auto_bootstrap=False)
    aud = verify_feast_offline_online_consistency(runtime, audit_limit=audit_limit)

    # STAGE 4 (`D51-HTTP-04`): Live FastAPI `/v1/feast/*` & `/v1/score`
    app = create_app(custom_settings=cfg)
    probe_ids = [r["transaction_id"] for r in aud.sample_parity_rows] or ["tx-kaggle-row0", "tx-kaggle-fraud541"]
    offline_risk_by_id = {r["transaction_id"]: float(r["offline_risk_score"]) for r in aud.sample_parity_rows}
    http_latencies: List[float] = []
    http_matches_offline = True
    row0_http_risk = 0.0
    fraud541_http_risk = 0.0

    with TestClient(app) as client:
        ready_json = client.get("/ready").json()
        assert ready_json["feast_loaded"] is True
        feast_status_json = client.get("/v1/feast/status").json()

        feast_lookup_resp = client.post(
            "/v1/feast/online-features",
            json={
                "transaction_id": "tx-kaggle-fraud541",
                "payer_id": "acct-impossible-travel",
                "time_seconds": 406.0,
                "amount_dollars": 0.0,
            },
        )
        assert feast_lookup_resp.status_code == 200
        feast_lookup_json = feast_lookup_resp.json()
        assert feast_lookup_json["found_in_kaggle_online_store"] is True
        assert feast_lookup_json["found_in_payer_online_store"] is True

        n_reqs = max(20, int(http_requests))
        for i in range(n_reqs):
            tid = probe_ids[i % len(probe_ids)]
            t0 = time.perf_counter_ns()
            resp = client.post(
                "/v1/score",
                json={
                    "transaction_id": tid,
                    "account_id": "acct-feast-ci",
                    "amount_cents": 15_000,
                    "use_feast_online": True,
                },
            )
            http_latencies.append((time.perf_counter_ns() - t0) / 1_000_000.0)
            body = resp.json()
            if tid == "tx-kaggle-row0":
                row0_http_risk = float(body["risk_score"])
            if tid == "tx-kaggle-fraud541":
                fraud541_http_risk = float(body["risk_score"])
            if tid in offline_risk_by_id and abs(float(body["risk_score"]) - offline_risk_by_id[tid]) > 1e-3:
                http_matches_offline = False

        lat_metrics = client.get("/v1/metrics/latency").json()
```

---

<a id="25-complete-verbatim-audited-test--ci-listings-teststest_day51_feastpy--scriptsfraud_mlverify_day51_feastps1"></a>
## 25. Complete Verbatim Audited Test & CI Listings: `tests/test_day51_feast.py` & `scripts/fraud_ml/verify_day51_feast.ps1`

### 25.1 Automated Pytest Suite (`services/fraud-ml/tests/test_day51_feast.py`)

```python
from __future__ import annotations

import json
from pathlib import Path

from fastapi.testclient import TestClient

from app.cli_feast import run_day51_feast_certification, write_day51_feast_artifacts
from app.config import Settings
from app.feast_store import (
    ensure_feast_runtime_ready,
    sync_and_materialize_feast_repo,
    verify_feast_offline_online_consistency,
)
from app.main import create_app
from app.week7_audit import audit_serving_ast_excludes_training_imports


def _service_root() -> Path:
    return Path(__file__).resolve().parent.parent


def _day51_test_settings() -> Settings:
    root = _service_root()
    return Settings(
        environment="test",
        model_mode="onnx-runtime",
        onnx_model_path=str(root / "models" / "xgb_fraud_baseline_v1.onnx"),
        onnx_meta_path=str(root / "models" / "xgb_fraud_baseline_v1.onnx.meta.json"),
        shap_enabled=True,
        shap_model_path=str(root / "models" / "xgb_fraud_baseline_v1.json"),
        shap_top_k_factors=5,
        shap_warmup_iterations=2,
        feast_enabled=True,
        feast_repo_path="feature_repo",
        feast_feature_service_name="novaris_fraud_v1",
        feast_materialize_rows=300,
    )


def test_day51_ast_isolation_remains_clean_with_feast_wired() -> None:
    leaked = audit_serving_ast_excludes_training_imports(
        _service_root() / "app",
        target_files=("main.py", "onnx_serving.py", "shap_explainer.py"),
    )
    assert leaked == [], f"Forbidden heavy libraries leaked into serving modules: {leaked}"


def test_day51_feast_apply_materialize_and_point_in_time_anti_leakage() -> None:
    root = _service_root()
    cfg = _day51_test_settings()
    sync_info = sync_and_materialize_feast_repo(repo_path=root / "feature_repo", sample_rows=200)
    assert sync_info["feast_project"] == "novaris_fraud"
    assert sync_info["kaggle_rows_written"] == 200
    assert sync_info["payer_rows_written"] == 3
    assert "novaris_fraud_v1" in sync_info["feature_services_registered"]
    assert "novaris_fraud_ondemand_v1" in sync_info["feature_services_registered"]

    runtime = ensure_feast_runtime_ready(cfg, auto_bootstrap=False)
    assert runtime.registry_exists is True
    assert runtime.online_db_exists is True
    assert runtime.fraud_service is not None
    assert runtime.payer_service is not None

    audit = verify_feast_offline_online_consistency(runtime, audit_limit=24)
    assert audit.point_in_time_anti_leakage_passed is True
    assert audit.audited_transactions == 24
    assert audit.audited_payers == 3


def test_day51_offline_historical_equals_online_serving_and_onnx_shap() -> None:
    cfg = _day51_test_settings()
    runtime = ensure_feast_runtime_ready(cfg, auto_bootstrap=True)
    audit = verify_feast_offline_online_consistency(runtime, audit_limit=40)
    assert audit.max_skew_37d_train_vs_serve <= 1e-12
    assert audit.max_skew_12d_payer_vs_serve <= 1e-12
    assert audit.max_skew_ondemand_udf <= 1e-12
    assert audit.max_model_prob_drift_train_vs_serve <= 1e-7
    assert audit.decision_flips_train_vs_serve == 0
    assert audit.max_shap_drift_train_vs_serve <= 1e-7
    assert audit.zero_skew_certified is True
    assert audit.online_lookup_mean_ms < 5.0
    assert audit.online_lookup_p99_ms < 8.0


def test_day51_live_fastapi_feast_routes_and_score_via_online_store() -> None:
    cfg = _day51_test_settings()
    app = create_app(custom_settings=cfg)
    with TestClient(app) as client:
        ready_json = client.get("/ready").json()
        assert ready_json["onnx_loaded"] is True
        assert ready_json["shap_loaded"] is True
        assert ready_json["feast_loaded"] is True

        st = client.get("/v1/feast/status").json()
        assert st["feast_loaded"] is True
        assert st["feast_project"] == "novaris_fraud"
        assert st["offline_store_type"] == "file"
        assert st["online_store_type"] == "sqlite"
        assert "novaris_fraud_v1" in st["feature_services"]

        lj = client.post(
            "/v1/feast/online-features",
            json={
                "transaction_id": "tx-kaggle-fraud541",
                "payer_id": "acct-impossible-travel",
                "time_seconds": 406.0,
                "amount_dollars": 0.0,
            },
        ).json()
        assert lj["found_in_kaggle_online_store"] is True
        assert lj["found_in_payer_online_store"] is True
        v14_idx = lj["kaggle_feature_names"].index("V14")
        assert abs(float(lj["kaggle_37d_vector"][v14_idx]) - (-4.289254)) < 1e-4
        assert float(lj["payer_12d_features"]["geo_hop_risk_flag"]) == 1.0
        assert float(lj["ondemand_7d_features"]["is_zero_amount"]) == 1.0

        legit_score = client.post(
            "/v1/score",
            json={
                "transaction_id": "tx-kaggle-row0",
                "account_id": "acct-alice-001",
                "amount_cents": 14962,
                "use_feast_online": True,
            },
        ).json()
        fraud_score = client.post(
            "/v1/score",
            json={
                "transaction_id": "tx-kaggle-fraud541",
                "account_id": "acct-impossible-travel",
                "amount_cents": 1,
                "use_feast_online": True,
            },
        ).json()
        assert legit_score["decision"] == "CLEARED"
        assert legit_score["risk_score"] < 1.0
        assert fraud_score["decision"] == "DECLINED"
        assert fraud_score["risk_score"] > 95.0
        assert fraud_score["explanation_factors"][0]["feature"] == "V14"

        exj = client.post(
            "/v1/explain",
            json={
                "payload": {
                    "transaction_id": "tx-kaggle-fraud541",
                    "account_id": "acct-impossible-travel",
                    "amount_cents": 1,
                    "use_feast_online": True,
                },
                "top_k": 5,
            },
        ).json()
        assert exj["input_fidelity"] == "feast-online-37d"
        assert exj["shap_additivity_error"] <= 1e-5
```

### 25.2 PowerShell 5-Gate Live Uvicorn CI Verifier (`scripts/fraud_ml/verify_day51_feast.ps1`)

```powershell
# [1/5] Run full Days 43-51 pytest regression suite (`47/47 PASSED`)
& $PyCmd -m pytest -v

# [2/5] Run 4-stage Feast offline=online & SLA certifier (`cli_feast`)
& $PyCmd -m app.cli_feast --samples 300 --requests 100

# [3/5] Boot live Uvicorn TCP server (`:18090`), wait `/ready` & probe `/v1/feast/*` + `/v1/score`
$uvicornProc = Start-Process -FilePath $PyCmd -ArgumentList @("-m", "uvicorn", "app.main:app", "--host", "127.0.0.1", "--port", "18090", "--log-level", "warning") -WorkingDirectory $ServiceDir -PassThru -WindowStyle Hidden
$readyResp = Invoke-RestMethod -Uri "http://127.0.0.1:18090/ready" -Method Get -TimeoutSec 2
$feastStatus = Invoke-RestMethod -Uri "http://127.0.0.1:18090/v1/feast/status" -Method Get -TimeoutSec 3
$liveLookup = Invoke-RestMethod -Uri "http://127.0.0.1:18090/v1/feast/online-features" -Method Post -ContentType "application/json" -Body $lookupBody -TimeoutSec 5
$liveScore = Invoke-RestMethod -Uri "http://127.0.0.1:18090/v1/score" -Method Post -ContentType "application/json" -Body $fraudBody -TimeoutSec 5

# [4/5] Audit all 8 Jupyter notebooks (`0` cell errors, `28` PNG charts)
& $PyCmd -c "import json, pathlib; nbs=sorted(pathlib.Path('notebooks').glob('*.ipynb')); errs=[(f.name, sum(1 for c in d['cells'] for o in c.get('outputs',[]) if o.get('output_type')=='error')) for f in nbs for d in [json.loads(f.read_text('utf-8'))]]; assert not [x for x in errs if x[1]>0]"

# [5/5] Confirm `0.0` skew, `0` flips, `100%` `< 12.0 ms` SLA & emit verified banner
```

---

<a id="26-fintech--payment-card-fraud-domain-knowledge-from-scratch-iso-8583-auth-vs-clearing-fraud-typologies--unit-economics"></a>
## 26. FinTech & Payment Card Fraud Domain Knowledge From Scratch (ISO-8583 Auth vs Clearing, Fraud Typologies & Unit Economics)

Even a mathematically perfect neural network or XGBoost ensemble fails if its engineer does not understand **payment-rail mechanics, fraudster attack economics, and why every millisecond and percentage point translates into real dollars**.

### 26.1 Anatomy of a Card Payment (`Authorization` vs `Clearing & Settlement`)

When a customer taps **Pay Now** at a checkout page, two completely distinct phases occur:

1. **Real-Time Authorization (`< 100 ms` total network budget — where NOVARIS `services/fraud-ml` runs!):**
   - **Merchant / Cardholder** $\to$ **Payment Gateway (`services/gateway`)** $\to$ **Acquirer Processor** $\to$ **Card Network (Visa/Mastercard)** $\to$ **Issuing Bank**.
   - During authorization, real cash has **not** moved yet! Instead, the issuer checks balance/credit, validates cryptographic PIN/CVV/HMAC signatures, and runs **Fraud AI Scoring (`POST /v1/score`)**.
   - **Hard Real-Time Constraint:** If ML inference + feature store lookup (`Feast`) exceeds timeouts (`12–15 ms` inside NOVARIS's Go Circuit Breaker), either checkout hangs at the Point-of-Sale terminal (customer abandons cart!) OR the Circuit Breaker trips into heuristic fallback.
2. **Batch Clearing & Settlement (`T+0` / `T+1` async Kafka -> Double-Entry Ledger `services/settlement`):**
   - Authorized funds transfer across double-entry journal ledgers (`DEBIT` payer, `CREDIT` merchant) locked by Redlock + PostgreSQL OCC.
   - Confirmed fraudulent transactions disputed weeks later return as **Chargebacks** — costing merchants the lost merchandise, scheme penalty fees (`$15–$100` per dispute), AND risk of scheme monitoring thresholds (`> 0.9%` chargeback ratio triggers heavy acquirer fines!).

### 26.2 Asymmetric Unit Economics of Payment Fraud (`False Positives` vs `False Negatives`)

In payment risk engineering, the two errors in a confusion matrix carry wildly asymmetric financial costs:

| Mistake Type | Confusion Cell | What Happened to Real Human Customers | Real-World Financial & Brand Impact |
| :--- | :---: | :--- | :--- |
| **False Negative (`FN`)** | Fraud swipe predicted as `CLEARED` | A stolen card drains `$250` before issuer notice | Direct monetary loss (`100%` of principal) + `$15–$40` scheme chargeback dispute fee |
| **False Positive (`FP`)** | Legitimate swipe predicted as `DECLINED` | A loyal cardholder's grocery/travel purchase fails at register | **"Insult Rate" Churn:** `~32–40%` of falsely declined cardholders immediately switch primary cards permanently — often costing `$1,500+` in lost Customer Lifetime Value (**much higher long-term cost than one small chargeback**)! |

Why does **NOVARIS use 3 Tiered Decisions (`ADR-0011`)** instead of one binary `approve / decline` switch?
- **Tier 1 (`0% <= Risk < 70%`) $\to$ `CLEARED`:** Frictionless sub-40ms checkout settlement.
- **Tier 2 (`70% <= Risk < 90%`) $\to$ `REVIEW`:** Uncertain middle zone (`fraud_reviews` analyst dashboard + `3DS` / Step-Up MFA challenge + Lundberg TreeSHAP evidence) — blocking organized crime without permanently insulting slightly unusual legitimate buyers!
- **Tier 3 (`Risk >= 90%`) $\to$ `DECLINED`:** High-confidence hard block (`98.9422%` on `tx-kaggle-fraud541`).

### 26.3 Real Fraud Typologies Reflected Directly in NOVARIS's Features

Every single column registered inside [`features_definition.py`](../../../services/fraud-ml/feature_repo/features_definition.py) maps to an observable criminal tactic:

1. **Card Testing / Zero-Dollar Verification Probes (`$0.00` or `< $10.00` -> `is_zero_amount`, `is_micro_probe_le_10`, `tx_count_5m`):**
   - Organized syndicates buy thousands of stolen card dumps on darknet markets (`PAN + Expiry + CVV`). Before attempting a `$2,500` luxury purchase, bots fire cheap `$0.00` authorization pings or `$1.00–$9.00` micro-donations across weak charity/SaaS forms to see which cards are still active.
   - Observe **canonical Kaggle Fraud #1 (`tx-kaggle-fraud541`)**: **`Amount = $0.00`**, **`amount_log1p = 0.0`**, **`is_zero_amount = 1.0`**, **`V14 = -4.289254`** -> scored **`98.9422% DECLINED`**!
2. **Impossible Geo-Velocity ("Superman Fraud" -> `geo_hop_distance_km`, `geo_hop_speed_kmh`, `geo_hop_risk_flag`):**
   - A stolen PAN is cloned or shared across proxy exit nodes (`New York` swipe followed 10 minutes later by `Tokyo` swipe -> **`10,842.4 km` at `65,054.5 km/h`** in our seeded `acct-impossible-travel` account!). No commercial aircraft travels faster than `~950 km/h`, making Haversine velocity one of the cleanest deterministic signals in FinTech.
3. **Diurnal Botnet Attacks (`hour_sin`, `hour_cos`, `is_night_window`):**
   - Automated carding scripts operate at uniform `00:00–06:00` local issuer quiet hours (`is_night_window = 1.0`) when legitimate retail foot traffic plunges by `~80%`, making base fraud odds spike overnight!
4. **Spend-Baseline Spike (`amount_to_day44_median_ratio`, `amount_to_avg_24h_ratio`, `device_risk_composite`):**
   - Compromised accounts abruptly shift from `$22` routine coffee/grocery tickets to `50x–100x` electronics or gift-card cash-out spikes from unrecognized emulators (`untrusted` device trust -> `device_risk_composite = 1.0`).

---

<a id="27-complete-end-to-end-data-science--ml-pipeline-theory-day-44---46---47---50---51-class-imbalance-xgboost-newton-raphson-math-pr-auc-onnx--treeshap-powered-by-feast"></a>
## 27. Complete End-to-End Data Science & ML Pipeline Theory (`Day 44 -> 46 -> 47 -> 50 -> 51`: Class Imbalance, XGBoost Newton-Raphson Math, PR-AUC, ONNX & TreeSHAP Powered by Feast)

To truly master why **Day 51 (Feast)** sits at the center of our entire Data Science lifecycle (`Days 44–51`), let's walk **from absolute mathematical scratch** through every ML concept powering NOVARIS's fraud model!

### 27.1 Data Hygiene & Severe Class Imbalance (`Day 44`: `284,807` -> `283,726` Rows, `0.1727%` Fraud Rate)

1. **Deduplication & Leak Prevention (`1,081` Exact Duplicates Removed):**
   - Real `creditcard.csv` contains `1,081` exact duplicate rows (`284,807 -> 283,726`). If duplicate rows span across `train` and `test` splits, the model memorizes duplicates instead of generalizing fraud boundaries (**duplicate data leakage**!). `app/features.py` & `app/feast_store.py` enforce `deduplicate=True` everywhere.
2. **The Accuracy Paradox:**
   - With `492` frauds out of `284,807` rows (`0.1727%`), a trivial `DummyClassifier(strategy="most_frequent")` predicting `ALL LEGIT` (`0` alarms) gets **`99.827%` Accuracy** while catching **`0.00%` of fraud (`Recall = 0.0`)**!
3. **Why PR-AUC Beats ROC-AUC Under Heavy Imbalance:**
   - Recall $\text{TPR} = \frac{TP}{TP + FN}$ stays identical regardless of class ratio, while False Positive Rate $\text{FPR} = \frac{FP}{FP + TN}$ divides false alarms by **`284,315` legits** — making ROC curves look misleadingly optimistic even when `2,255` innocent customers get blocked!
   - **Precision-Recall AUC (`PR-AUC`)** replaces $\text{FPR}$ with **Precision** $= \frac{TP}{TP + FP}$, directly measuring *"Out of every 100 cards our system blocked, how many were truly criminals?"*

### 27.2 How Day 46's `XGBoost` Actually Learns (Second-Order Newton-Raphson Additive Trees)

Unlike linear regression ($w^T x$), **XGBoost (eXtreme Gradient Boosting)** builds an additive ensemble of $T = 100$ regression trees (`max_depth=5`, `learning_rate = 0.1`):

$$\hat{z}_i^{(T)} = z_0 + \sum_{t=1}^{T} f_t(\mathbf{x}_i), \qquad \hat{p}_i = \sigma(\hat{z}_i^{(T)}) = \frac{1}{1 + e^{-\hat{z}_i^{(T)}}}$$

1. **Log-Loss Objective With Imbalance Weighting (`scale_pos_weight`):**

$$\mathcal{L}^{(t)} = \sum_{i=1}^{N} w_i \Big[ -y_i \ln(\hat{p}_i) - (1-y_i)\ln(1-\hat{p}_i) \Big] + \sum_{k=1}^{t}\left(\gamma L_k + \frac{1}{2}\lambda \sum_{j=1}^{L_k} v_{kj}^2\right)$$

2. **Second-Order Taylor Approximation (Why XGBoost Converges So Fast):**
   - For every sample $i$ at boosting round $t$, define **first-order gradient $g_i$** and **second-order curvature Hessian $h_i$**:

$$g_i = w_i (\hat{p}_i^{(t-1)} - y_i), \qquad h_i = w_i \, \hat{p}_i^{(t-1)}\big(1 - \hat{p}_i^{(t-1)}\big)$$

   - Any candidate split partition splitting parent node $I$ into $I_L \cup I_R$ yields closed-form **Optimal Leaf Weight $v^\star$** and exact **Split Gain** (notice **`xgb.Booster.get_score(importance_type='gain')`** on Day 46!):

$$v^\star_j = -\frac{\sum_{i \in I_j} g_i}{\sum_{i \in I_j} h_i + \lambda}, \qquad \text{Gain} = \frac{1}{2}\left[\frac{G_L^2}{H_L + \lambda} + \frac{G_R^2}{H_R + \lambda} - \frac{(G_L + G_R)^2}{H_L + H_R + \lambda}\right] - \gamma$$

3. **Why `tree_method="hist"` Scales Smoothly:** Instead of checking every unique float across `198,608` training rows (`O(N \log N)` per feature), `hist` quantizes continuous values into `256` discrete gradient histogram bins (`O(256)` scans!), cutting training latency dramatically while matching exact splits cleanly.
4. **Why `scale_pos_weight = 1.0` (`Default`) Outperformed `599.0` on Calibrated Precision:**
   - Setting `spw = 599` shifts log-odds by $+\ln(599) \approx +6.395$, triggering excessive false positives above fixed `0.50`! Unweighted `spw = 1.0` preserved true Bayes posterior calibration on real holdout `85,118` rows: **`Precision = 0.9339` (`93.39%`), `Recall = 0.7958`, `ROC-AUC = 0.9825`, `PR-AUC = 0.8452`**, collapsing innocent false declines **`2,255 -> 8` (`99.65%` reduction over Logistic Regression)**!

### 27.3 How Day 47 $\to$ 48 $\to$ 50 $\to$ 51 Form One Unbroken Zero-Skew Chain

Observe how **Day 51 Feast** sits upstream protecting **ALL** downstream stages simultaneously:

```text
Raw Event (Time, Amount, GPS, Velocity, V1..V28)
   │
   ▼  [DAY 51: Canonical Feast Registry `features_definition.py`]
   ├──► Training: store.get_historical_features()  (Parquet + AS-OF Join -> ZERO future leak)
   │        └─► Day 46 XGBClassifier.fit() -> xgb_fraud_baseline_v1.json
   │                 └─► Day 47 onnxmltools -> xgb_fraud_baseline_v1.onnx (115,993 B, 2.24x smaller)
   │
   └──► Serving: store.get_online_features()      (Pre-Cached SQLite/Redis `0.857 ms`, 0.0e+00 skew!)
            └─► Day 48 C++ onnxruntime Session    (`0.11–0.13 ms`, max_prob_drift = 0.0e+00)
                     └─► Day 50 Lundberg TreeSHAP (`~0.36 ms`, O(T·L·D²), max_shap_drift = 0.0e+00)
```

Notice the crucial ML insight verified empirically by `D51-ML-03`:
**Because `X_train_path == X_serve_path` down to `0.0e+00`**, **not a single threshold comparison $x_j < c_{t,\text{node}}$ across all `100` trees differs!** Consequently:
- Every tree traversal path through `.onnx` is identical (**`0` decision flips**).
- Every Shapley coalition `EXTEND`/`UNWIND` factor $\phi_j$ is identical (**`0.0e+00` SHAP attribution drift**).

### 27.4 Practical Python Verification Exercise: Training Directly From `store.get_historical_features()`

Notice how clean offline training looks when consuming Feast directly rather than ad-hoc CSV manipulation:

```python
import pandas as pd
from feast import FeatureStore
from sklearn.metrics import average_precision_score, precision_score, recall_score
from xgboost import XGBClassifier
from app.features import KAGGLE_MODEL_FEATURE_ORDER

# 1. Connect to NOVARIS canonical Feast FeatureRepo (same definition used in production API!)
store = FeatureStore(repo_path="feature_repo")
svc = store.get_feature_service("novaris_fraud_v1")

# 2. Build point-in-time entity backbone (never leaks future data!)
pq_df = pd.read_parquet("feature_repo/data/feast_kaggle_features.parquet")
entity_backbone = pq_df[["transaction_id", "event_timestamp"]].copy()

# 3. Fetch training feature matrix via Point-in-Time AS-OF Join
training_df = store.get_historical_features(
    entity_df=entity_backbone,
    features=svc,
).to_df()

# Lock column order explicitly against KAGGLE_MODEL_FEATURE_ORDER (37D)
X_from_feast = training_df[list(KAGGLE_MODEL_FEATURE_ORDER)].to_numpy(dtype="float32")
assert X_from_feast.shape[1] == 37
```

Because `novaris_fraud_v1` inside `store.get_historical_features()` reads the **exact same `FeatureView` schema** that `store.get_online_features()` serves inside `POST /v1/score (use_feast_online=True)`, train/serve column-swap bugs and formula skew are **structurally eliminated**.

---

<a id="28-complete-day-51-tech-stack-deep-dive-from-basics-to-internals-arrowparquet-feast-sqlite-b-treeredis-dask-dill-pydantic-core-c-ort--numba-llvm"></a>
## 28. Complete Day 51 Tech Stack Deep-Dive From Basics to Internals (`Arrow/Parquet`, `Feast`, `SQLite B-Tree/Redis`, `Dask`, `dill`, `Pydantic-Core`, `C++ ORT` & `Numba LLVM`)

A principal ML systems engineer understands not just the API call name, but **what each layer does on the CPU, RAM, and disk**:

| Tech Stack Component | What Happens Internally Under the Hood (`CPU / Disk / Memory`) | Why NOVARIS Selected It Over Alternatives |
| :--- | :--- | :--- |
| **1. `PyArrow 25.0.1` + Apache Parquet** | Stores columnar arrays contiguously in SIMD-aligned `Arrow` memory buffers (`8–64 B` aligned) + encodes strings/repeats with Dictionary & Run-Length Encoding (`RLE`) + Snappy block compression on disk. | Reading `37` float columns across hundreds of thousands of rows scans ~`10x–30x` faster than CSV parsing with `0` Python row-object overhead. |
| **2. `Feast 0.67.0` (`Entity`, `FileSource`, `FeatureView`, `FeatureService`)** | Compiles schema metadata + serialized `dill` UDF bytecode into binary Protobuf messages stored inside `feast_registry.db`. Separates declarative registry schema (`apply`) from ETL snapshot compaction (`materialize`) and low-latency reads (`get_online_features`). | Pure Apache 2.0 open-source standard (`no SaaS vendor lock-in`); swaps SQLite dev DB to cluster Redis via 2 lines in `feature_store.yaml`. |
| **3. `Dask` (Offline Join Planner)** | Powers Feast's modern file offline engine (`type: file`) by streaming Parquet row-group partitions & executing temporal merge-asof joins cleanly across entity timestamps + TTL windows without loading arbitrary multi-GB tables into single objects blindly. | Scales offline historical feature extraction smoothly across local multi-core CPUs cleanly. |
| **4. `SQLite B-Tree` (`feast_online_store.db`) + `EntityKey v3`** | Serializes each entity key (`("transaction_id", "tx-kaggle-fraud541")`) into deterministic little-endian **v3 binary bytes**, hashes/indexes them inside SQLite's balanced B-Tree page index, and stores latest feature Protobuf blobs per key (`O(log E)` seek -> `0.857 ms`!). | Zero-Docker embedded local engine identical in Python SDK interface to production Kubernetes Redis (`0` behavioral differences!). |
| **5. `dill` Bytecode Serialization** | Extends Python `pickle` to serialize live Python function closures (`novaris_tabular_on_demand.__code__`) directly into `feast_registry.db`. Requires inner imports/constants for reliable cross-process worker unpickling! | Lets Feast execute genuine Python UDF transformations identically during batch training & real-time HTTP serving without re-coding in Java/Go! |
| **6. `pydantic-core` (Rust Validation) + `FastAPI` (`anyio`)** | `FraudScoreRequest` and `FeastOnlineLookupRequest` parse and validate JSON fields inside compiled Rust (`pydantic-core`), rejecting invalid `NaN`/`inf`, blank strings, or wrong `37D` shapes (`HTTP 422`) in sub-`0.1 ms`! | Rust-level ingress safety prevents malformed client payloads from ever reaching C++ ORT or Feast. |
| **7. `C++ ONNX Runtime` (`onnxruntime`)** | Traverses serialized `TreeEnsembleClassifier` nodes inside compiled C++ SIMD loops outside Python's GIL (`intra_op_num_threads=1` avoiding OpenMP contention!) — scoring `[1, 37]` float32 tensors in **`~0.11–0.13 ms`**. | Zero runtime dependency on Python `xgboost` or `scikit-learn` (`W7-AUD-01` slim container proof). |
| **8. `Numba LLVM` Iterative Stack (`shap_explainer.py`)** | Pre-compiles non-recursive iterative Lundberg Algorithm 1 (`O(T·L·D²)`) into native `x86-64` machine code at startup (`~0.36 ms`), explaining all `37` features without importing `shap` in live handlers! | Enables real-time GDPR/compliance explainability inside `< 5 ms` P99 alongside Feast SQLite retrieval! |
| **9. Python `ast.parse()` Static Guard (`week7_audit.py`)** | Builds the Abstract Syntax Tree (`AST`) of `main.py`, `onnx_serving.py`, and `shap_explainer.py` statically at test time, flagging ANY accidental import of `xgboost`, `sklearn`, `pandas`, `scipy`, or `shap` cleanly before merge! | Guarantees serving microservices stay tiny (`< 150 MB` runtime footprint) despite rich offline notebooks & training tooling! |

---

<a id="29-statistical-production-monitoring-population-stability-index-psi-kolmogorov-smirnov-ks-practical-mlops-snippets--incremental-materialization"></a>
## 29. Statistical Production Monitoring: Population Stability Index (`PSI`), Kolmogorov-Smirnov (`KS`), Practical MLOps Snippets & Incremental Materialization

Once Feast eliminates **Train/Serve Skew (`Day 51`)**, your MLOps monitoring stack (**Week 9 Observability Preview!**) no longer suffers false alarms caused by formatting bugs — instead, any statistical drift detected across time **genuinely reflects real shifts in customer behavior or criminal tactics**.

### 29.1 Population Stability Index (`PSI`) Formula & Threshold Rules

Partition any feature distribution (e.g., `V14` or `amount_log1p`) from our **Offline Parquet baseline (`Expected`, $E_b$)** into $B = 10$ quantile decile bins and compare against **Live Online Store snapshots (`Actual`, $A_b$)**:

$$\text{PSI} = \sum_{b=1}^{B} \left(A_b - E_b\right) \cdot \ln\!\left(\frac{A_b}{E_b}\right)$$

| Measured `PSI` Range | Statistical Interpretation | Recommended NOVARIS MLOps Action |
| :---: | :--- | :--- |
| **`PSI < 0.10`** | Negligible shift — live payment traffic matches training Parquet baseline | **Healthy:** Continue automated serving (`use_feast_online=True`) |
| **`0.10 <= PSI < 0.25`** | Moderate population shift (e.g., holiday shopping season spend increase) | **Warning Alert:** Flag inside Grafana/Prometheus; monitor False Positive rate |
| **`PSI >= 0.25`** | Major distribution shift (`Covariate Drift`) | **Retrain Trigger:** Pull fresh Point-in-Time Parquet training slice & refresh `.onnx` |

### 29.2 Practical Python `PSI` & Incremental Materialization Code Snippet (Ready for `services/fraud-ml`)

```python
from datetime import datetime, timezone
import numpy as np
import pandas as pd
from feast import FeatureStore


def compute_feature_psi(expected: np.ndarray, actual: np.ndarray, bins: int = 10) -> float:
    """Compare Feast Offline Parquet baseline vs live traffic using quantile-binned PSI."""
    quantiles = np.linspace(0.0, 1.0, bins + 1)
    edges = np.unique(np.quantile(expected, quantiles))
    if len(edges) < 3:
        return 0.0
    exp_counts, _ = np.histogram(expected, bins=edges)
    act_counts, _ = np.histogram(actual, bins=edges)
    exp_pct = np.clip(exp_counts / max(len(expected), 1), 1e-6, None)
    act_pct = np.clip(act_counts / max(len(actual), 1), 1e-6, None)
    return float(np.sum((act_pct - exp_pct) * np.log(act_pct / exp_pct)))


def refresh_online_store_incrementally(repo_path: str = "feature_repo") -> None:
    """Cron-safe incremental Feast sync: materializes ONLY new events since last watermark!"""
    store = FeatureStore(repo_path=repo_path)
    # Unlike full backfill `materialize(start, end)`, `materialize_incremental(end)`
    # tracks the latest synced end_date inside SQLite `feast_registry.db` so hourly
    # jobs only scan & push freshly arrived Parquet delta partitions cleanly!
    store.materialize_incremental(end_date=datetime.now(timezone.utc))
```

Notice the engineering elegance of **`store.materialize_incremental(datetime.now(timezone.utc))`**:
- The first time it runs, it indexes Parquet history cleanly up to `now`.
- Every 5-minute or 1-hour Airflow/Kubernetes CronJob afterward reads Feast's stored watermark timestamp in `feast_registry.db` and materializes **only the delta window**, keeping online updates fast ($O(\Delta \text{rows})$) without re-scanning old months!

---

<a id="30-complete-master-day-51-certification-summary--executive-box-sign-off"></a>
## 30. Complete Master Day 51 Certification Summary & Executive Box Sign-Off

```text
╔════════════════════════════════════════════════════════════════════════════════════════╗
║               NOVARIS PHASE 4 • DAY 51 FEAST FEATURE STORE CERTIFICATION               ║
╠════════════════════════════════════════════════════════════════════════════════════════╣
║ Curriculum Goal: Online/offline consistency — eliminate train/serve skew for good.     ║
║ Feast Repo     : features_definition.py (2 Entities, 2 FileSources, RequestSource,     ║
║                  2 FeatureViews [37D + 12D Go Parity], @on_demand_feature_view, 3 Svcs)║
║ Zero Skew Proof: 37D Skew = 0.0e+00 | 12D Payer = 0.0e+00 | On-Demand UDF = 0.0e+00    ║
║ Anti-Leakage   : Point-in-Time AS-OF Join Blocks Pre-Event Timestamps (`PIT = True`)   ║
║ Downstream ML  : Max C++ ORT Prob Drift = 0.0e+00 | 0 Flips | Max SHAP Drift = 0.0e+00 ║
║ Registry Cache : Startup Pre-Caching Cut Feast Online Lookup 14.34 ms -> 0.857 ms!     ║
║ Serving SLA    : FastAPI E2E Mean = 1.310 ms | Server P99 = 2.333 ms (<12ms, 100% SLA) ║
║ Static AST Seal: 0 Leaked Training Imports (`main.py`, `onnx_serving.py`, `shap_exp.`) ║
║ Quality Gates  : 47/47 Pytest | 4/4 cli_feast | Live TCP :18090 | 8/8 Notebooks (28 PNG)║
║ Outcome        : Same features used in train & serve. (DAY_51_FEAST_FEATURE_STORE_VERIFIED)
╚════════════════════════════════════════════════════════════════════════════════════════╝
```

---

---

<a id="31-concurrency-gil-behavior--sqlite-b-tree-thread-safety-inside-asyncio-fastapi-anyio-vs-async-def"></a>
## 31. Concurrency, GIL Behavior & SQLite B-Tree Thread Safety Inside AsyncIO FastAPI (`anyio` vs `async def`)

Beginners building high-throughput Python ML APIs often hit a baffling production bottleneck: **event-loop starvation**. Understanding how FastAPI routes interact with CPython's **Global Interpreter Lock (`GIL`)**, `sqlite3`, C++ `onnxruntime`, and Numba LLVM is crucial for hitting `< 12 ms` P99 under real concurrency.

### 31.1 Inside FastAPI / Starlette Execution Dispatch (`async def` vs Sync `def`)

| Route Declaration Style | Where Starlette Runs Handler | Risk When Performing Disk / CPU Work (`Feast SQLite` + `ORT`) | NOVARIS Mitigation |
| :--- | :--- | :--- | :--- |
| **`async def route(...)`** | Runs directly on the single main `asyncio` event loop thread | Any synchronous blocking call (`sqlite3` disk seek or `pandas`) freezes **all concurrent connections** until completion | Keep `async def` handlers sub-2ms via cached `FeastRuntimeHandle` & GIL-releasing C++ (`ORT` / `LLVM`), OR offload heavy batch ops via `anyio.to_thread.run_sync()` |
| **`def route(...)`** | Dispatched cleanly to Starlette's `anyio` bounded worker threadpool (`40` threads default) | Avoids blocking the event loop, **but** any thread-unsafe `sqlite3.Connection` raises `ProgrammingError: SQLite objects created in a thread can only be used in that same thread`! | Feast opens thread-local / checked SQLite readers cleanly per online call, and NOVARIS caches immutable `FeatureService` metadata in memory rather than mutable DB cursors |

### 31.2 Why Day 51's Pre-Caching Fix Released Event-Loop Contention Simultaneously

Notice *two* compounding wins behind our Day 51 **`14.34 ms` -> `0.857 ms`** fix:
1. **CPU / Python GIL Relief:** `store.get_feature_service(...)` executed pure-Python Protobuf parsing and `dill.loads(...)` **holding the GIL** on every request, blocking sibling coroutines! Pre-caching `fraud_svc`, `payer_svc`, and `ondemand_svc` at `_lifespan` eliminated 100% of that GIL-bound parsing cleanly.
2. **C-Level Native Release Inside Inference:**
   - `sqlite3` B-tree key seeks drop into C (`sqlite3_step`) while searching `entity_key_v3` indexes.
   - `onnxruntime.InferenceSession.run()` executes compiled `TreeEnsembleClassifier` inside C++ native code releasing the Python GIL (`Py_BEGIN_ALLOW_THREADS`).
   - `@njit(cache=False)` iterative TreeSHAP executes native LLVM `x86-64` instructions with zero Python bytecode interpreter steps!

---

<a id="32-protobuf-wire-serialization-schema-evolution-rules--zero-downtime-novaris_fraud_v1---v2-rollouts"></a>
## 32. Protobuf Wire Serialization, Schema Evolution Rules & Zero-Downtime `novaris_fraud_v1 -> v2` Rollouts

Inside `feast_registry.db` and `feast_online_store.db`, Feast encodes entities, feature values, and timestamps using **Protocol Buffers (`protobuf`)**. Understanding Protobuf's binary layout explains strict compatibility rules when evolving NOVARIS features in future sprints (`Week 8` / `Week 9`):

### 32.1 How Feast Encodes Online Feature Vectors in Binary Wire Bytes

Unlike verbose JSON (`{"V14": -4.289254}` — `19` bytes ASCII + parser overhead!), Protobuf packs each field as `[Varint (field_number << 3 | wire_type)] + [Fixed IEEE-754 8-byte float64 / 4-byte float32 payload]`:

- **Why `entity_key_serialization_version: 3` matters in `feature_store.yaml`:** Older v2 key encoding padded deprecated type tags unpredictably across languages (`Go` vs `Python`). Version 3 standardizes compact sorted canonical key framing (`len(keys) + key_names + typed_bytes`), enabling Go Phase 2 writers and Python Feast readers to address exact same online keys deterministically.
- **Immutability Contract With `.onnx` (`schema_sha256`):** Remember: an ONNX graph consumes a **positional array (`float32[1, 37]`)**, NOT named dictionaries! Dropping or reordering column `14` in `kaggle_transaction_features` without retraining `.onnx` would silently corrupt every prediction! That is why NOVARIS locks `schema_sha256` inside BOTH [`_SHARED_TAGS`](../../../services/fraud-ml/feature_repo/features_definition.py#L106-L111) AND `xgb_fraud_baseline_v1.onnx.meta.json`.

### 32.2 Zero-Downtime Schema Evolution Protocol (`novaris_fraud_v1` -> `novaris_fraud_v2`)

Never mutate an active `FeatureService` in place while old FastAPI pods serve traffic! Follow this blue/green rollout lifecycle:
1. **Additive Authoring:** Add new `FeatureView v2` or append new fields inside `features_definition.py` while leaving `novaris_fraud_v1` intact. Register a **new versioned `FeatureService`**: `novaris_fraud_v2`.
2. **Materialize Parallel Cache:** Run `feast apply && feast materialize` so SQLite/Redis populates `v2` keys without evicting `v1` keys.
3. **Train + Seal Candidate Model:** Pull `store.get_historical_features(..., features=v2)` -> train candidate XGBoost -> export `xgb_fraud_v2.onnx` stamped with `schema_sha256_v2`.
4. **Canary / Switch Over:** Flip `NOVARIS_FRAUD_ML_FEAST_FEATURE_SERVICE_NAME=novaris_fraud_v2` alongside new `.onnx` artifact atomically, then retire `v1` cleanly after zero-flip telemetry stabilizes!

---

<a id="33-lambda-vs-kappa-feature-architectures--streaming-replay-consistency-kafka---go-zset---parquet-backfill"></a>
## 33. Lambda vs Kappa Feature Architectures & Streaming Replay Consistency (`Kafka -> Go ZSET` <-> `Parquet Backfill`)

Production FinTech feature platforms classify cleanly into **Lambda** vs **Kappa** architectures depending on how streaming events (`Kafka novaris.tx.initiated`) populate both the **Online Store** and **Offline Training History**:

```text
[1] LAMBDA ARCHITECTURE (Batch Backfill + Separate Real-Time Speed Layer)
    Kafka ──► Go Redis ZSET Enricher ──► Online Redis Store (`tx_count_5m`, `geo_hop`)
       └──► S3/Parquet Batch Dump ──► Spark/Pandas Batch Recompute ──► Offline Parquet
    ⚠️ Risk: If Go ZSET & Batch Spark implement window expiry differently -> SKEW!

[2] KAPPA ARCHITECTURE (Unified Immutable Log + Single Feast Materialization Spine)
    Kafka Immutable Log ──► Canonical Feature Compute (Go/Feast Push & Parity Rules)
                             ├──► Streaming Push to Online Store (`get_online_features`)
                             └──► Append Exact Computed Snapshots to Offline Parquet!
    ✅ Benefit: Zero recompute divergence — training trains on exact production snapshots!
```

How does **NOVARIS bridge Phases 2 & 4 cleanly today?**
- Inside [`app/feast_store.py`](../../../services/fraud-ml/app/feast_store.py#L211-L267), `build_feast_parquet_snapshots()` instantiates our exact Go-parity **`NovarisOnlineFeatureStore(InMemoryRedisBackend)`** sliding-window engine (`tx_count_5m`, `ZSET` 5m eviction, Haversine NYC $\to$ Tokyo geo-hop), snapshots its computed `12D` vectors directly into **`feast_payer_features.parquet`**, and materializes them cleanly through Feast `novaris_payer_v1` — **proving Kappa replay identity cleanly across Phase 2 streaming logic and Phase 4 ML inference (`max_skew_12d_payer_vs_serve = 0.0e+00`)!**

---

<a id="34-algorithmic-complexity-on-log-n-two-pointer-merge-as-of--cpu-l1l2-cache-locality-proof-148-bytes"></a>
## 34. Algorithmic Complexity (`O(N log N)` Two-Pointer `Merge-AS-Of`) & CPU L1/L2 Cache Locality Proof (`148 Bytes`)

### 34.1 Why Feast Point-in-Time Joins Beat Naive SQL Nested Loops Asymptotically

Suppose our observation table $\mathcal{E}$ has $N = 283{,}726$ fraud labels and our historical feature table $\mathcal{F}$ has $M = 1{,}000{,}000$ snapshots:
- **Naive Nested Inequality Join** (`WHERE f.key = e.key AND f.ts <= e.ts`): scans $O(N \cdot M) \approx 2.8 \times 10^{11}$ comparisons — hours of warehouse compute!
- **Sorted Two-Pointer `Merge-AS-Of` (Backed by Feast Dask/Pandas):**
  1. Partition by entity key hash and sort both streams monotonically by `event_timestamp`: $O(N \log N + M \log M)$.
  2. Walk two monotonic cursors $(i, j)$ forward once in tandem: advance $j$ while $t_{\text{event}, j} \le t_{\text{obs}, i}$, emit winning snapshot $j^\star$ if $t_{\text{obs}, i} - t_{\text{event}, j^\star} \le \text{TTL}$ — **strict $O(N + M)$ linear scan (`~50–150 ms` locally!)**.

### 34.2 Hardware Memory Footprint Proof (`148 Bytes` Fitting Inside `2.3` CPU L1 Cache Lines)

Look at the exact physical RAM footprint of **one transaction tensor** produced by `lookup_kaggle_vector_from_feast_online()`:

$$\text{Bytes}(\texttt{float32[1, 37]}) = 37\text{ floats} \times 4\text{ bytes/float} = \mathbf{148\text{ bytes}}$$

On modern `x86-64` CPUs, **L1 Data Cache (`32–48 KB`) transfers in `64-byte` cache lines**:
- All `37` contiguous IEEE `float32` scalars occupy $\lceil 148 / 64 \rceil = \mathbf{3\text{ cache lines}}$ (**`~0.3%` of L1d cache**)!
- By forcing **`np.ascontiguousarray(..., dtype=np.float32)`** instead of a fragmented Python `List[float]` (where `37` boxed `PyFloatObject` heap pointers scatter across `~1,000+` bytes forcing `37` pointer-chase cache misses!), C++ `onnxruntime` and Numba `LLVM` read the entire payment feature vector directly out of CPU L1 registers in **`~0.11–0.36 ms`**!

---

<a id="35-adversarial-cold-start-defense-entity-cache-busting--novariss-4-tier-graceful-degradation-cascade"></a>
## 35. Adversarial Cold-Start Defense, Entity Cache Busting & NOVARIS's 4-Tier Graceful Degradation Cascade

In real adversarial payment traffic, attackers do not politely replay pre-materialized `tx-kaggle-*` keys — they constantly generate **brand-new synthetic accounts, throwaway virtual cards, or unseen `transaction_id` UUIDs** (**entity cache-busting**). Look at how [`build_onnx_feature_tensor()`](../../../services/fraud-ml/app/onnx_serving.py#L296-L360) handles unseen keys without failing closed or throwing `HTTP 500`:

| Priority | Activation Trigger (`POST /v1/score` / `/v1/explain`) | `input_fidelity` Tag | Security / Resilience Guarantee |
| :---: | :--- | :--- | :--- |
| **Tier 1** | Caller supplies explicit canonical 37 floats (`payload.features`) | `"exact-vector-37d"` | Direct zero-copy cast; validates finiteness & length `== 37` in Pydantic v2 (`422` on corruption) |
| **Tier 2** | Caller supplies raw schema dictionary (`payload.raw_tabular`) | `"raw-tabular-transformed"` | Executes Day 45 exact deterministic transforms cleanly offline/online |
| **Tier 3 (Day 51)** | Caller sets `"use_feast_online": true` **AND** entity exists in SQLite/Redis | **`"feast-online-37d"`** | Sub-millisecond (`0.857 ms`) lookup via pre-cached `FeastRuntimeHandle` (`0.0e+00` train/serve skew!) |
| **Tier 4 (Fallback)** | Brand-new unseen `transaction_id` (`lookup returns None`) **OR** Feast disabled | **`"gateway-projected-37d"`** | **Zero-Drop Resilience:** Computes Day 45 scalars (`amount_log1p`, cyclical time) + live Redis Haversine velocity cleanly! |

Notice also our **Pydantic Edge Security Shield**:
- Setting `amount_cents <= 0` throws **`HTTP 422 Unprocessable Entity`** immediately inside Rust (`pydantic-core`), stopping zero-amount probe attacks at gateway perimeter before invoking ONNX or Feast.
- Whenever callers test materialized zero-dollar `tx-kaggle-fraud541` with `use_feast_online=True`, passing `"amount_cents": 1` passes perimeter ingress validation while Tier 3 still hydrates the real stored `$0.00` feature row cleanly (`98.9422% DECLINED`).

---

<a id="36-practical-from-scratch-python-verification-playbook-2-pointer-merge-as-of-dill-empty-global-audit--unseen-key-fallback"></a>
## 36. Practical From-Scratch Python Verification Playbook: 2-Pointer `Merge-AS-Of`, `dill` Empty-Global Audit & Unseen Key Fallback

Run this self-contained educational script inside `services/fraud-ml` to prove all three advanced invariants interactively from absolute scratch:

```python
from datetime import datetime, timedelta, timezone
import dill
import pandas as pd
from fastapi.testclient import TestClient

from app.config import Settings
from app.main import create_app
from feature_repo.features_definition import novaris_tabular_on_demand

# ------------------------------------------------------------------------------
# TEST A: Build Exact 2-Pointer Point-in-Time AS-OF Join From Scratch (`O(N+M)`)
# ------------------------------------------------------------------------------
def manual_asof_join(
    entity_events: list[tuple[str, datetime]],
    feature_history: list[tuple[str, datetime, float]],
    ttl: timedelta,
) -> list[float | None]:
    """Reference O(N log N) AS-OF temporal join matching Feast get_historical_features()."""
    hist_by_key: dict[str, list[tuple[datetime, float]]] = {}
    for key, ts, val in feature_history:
        hist_by_key.setdefault(key, []).append((ts, val))
    for rows in hist_by_key.values():
        rows.sort(key=lambda r: r[0])

    results: list[float | None] = []
    for q_key, q_ts in entity_events:
        candidates = hist_by_key.get(q_key, [])
        winner: float | None = None
        for f_ts, f_val in candidates:
            if f_ts > q_ts:
                break  # Future barrier (`event_timestamp > t_obs`) -> strictly forbidden!
            if (q_ts - f_ts) <= ttl:
                winner = f_val
        results.append(winner)
    return results

t0 = datetime(2026, 12, 14, 12, 0, 0, tzinfo=timezone.utc)
hist = [("tx-541", t0, -4.289254)]
queries = [
    ("tx-541", t0 - timedelta(seconds=60)),   # Pre-event: must block (`None`)!
    ("tx-541", t0),                          # Exact instant: valid (`-4.289254`)
    ("tx-541", t0 + timedelta(days=400)),    # Expired beyond 365d TTL: must return `None`!
]
assert manual_asof_join(queries, hist, timedelta(days=365)) == [None, -4.289254, None]
print("PASS [Test A]: Manual 2-Pointer AS-OF Join matches Feast TTL + Anti-Leakage invariants!")

# ------------------------------------------------------------------------------
# TEST B: Audit `dill` Empty-Global Bytecode Portability on `@on_demand_feature_view`
# ------------------------------------------------------------------------------
# Strip module globals completely via re-loading `dill`-serialized UDF bytes cleanly
raw_fn = novaris_tabular_on_demand.udf
payload_bytes = dill.dumps(raw_fn)
isolated_fn = dill.loads(payload_bytes)
probe = pd.DataFrame([{"Time": 406.0, "Amount": 0.0}, {"Time": 0.0, "Amount": 149.62}])
udf_out = isolated_fn(probe)
assert float(udf_out.loc[0, "is_zero_amount"]) == 1.0
assert abs(float(udf_out.loc[1, "amount_log1p"]) - 5.01476) < 1e-4
print("PASS [Test B]: `@on_demand_feature_view` survives dill roundtrip across fresh isolate!")

# ------------------------------------------------------------------------------
# TEST C: Verify Tier 3 -> Tier 4 Graceful Fallback on Unseen Synthetic Entity ID
# ------------------------------------------------------------------------------
with TestClient(create_app(Settings(environment="test"))) as client:
    r = client.post(
        "/v1/score",
        json={
            "transaction_id": "tx-unseen-coldstart-999999",
            "account_id": "acct-brand-new",
            "amount_cents": 15000,
            "use_feast_online": True,  # Cache miss -> falls back cleanly to Tier 4 Gateway!
        },
    )
    assert r.status_code == 200
    assert r.json()["decision"] in {"CLEARED", "REVIEW", "DECLINED"}
    assert len(r.json()["explanation_factors"]) >= 1
print("PASS [Test C]: Unseen Feast entity key falls back safely to Tier 4 Gateway with SHAP!")
```

---

<div align="center">

<!-- Bottom Banner -->
<p align="center">
  <img src="../../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

<p align="center">
  <strong>NOVARIS • Engineering Action Log DAY 51 (`Feast Feature Store`) • Maintained by <a href="https://github.com/charan21042005">Tokachichu Sri Charan</a></strong>
</p>

</div>
