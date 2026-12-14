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
For every query row $(k_i, t_{\text{obs}, i}) \in \mathcal{E}$, Feast defines the admissible candidate history set $\mathcal{C}_i$ bounded below by `ttl` (`30 days` in NOVARIS) and **strictly bounded above by $t_{\text{obs}, i}$**:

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

Let's walk a single concrete example from NOVARIS's materialized dataset so a beginner can verify the algebra on paper. Suppose `tx-kaggle-fraud541` was emitted into Parquet at real event timestamp $t_{\text{event}} = \text{12:00:00 UTC}$ (`created = 12:00:02 UTC`) with canonical value **`V14 = -4.289254`**, and `FeatureView` specifies **`ttl = 30 days`**:

| Query Timestamp (`entity_df.event_timestamp`) | Offset vs Event ($t_{\text{obs}} - t_{\text{event}}$) | Condition Checked by Feast (`[t_obs - 30d, t_obs]`) | Candidate Set $\mathcal{C}_i$ | Feast Output Returned | Why? (Security & ML Guarantee) |
| :--- | :---: | :--- | :---: | :---: | :--- |
| **`11:58:00 UTC`** | **`-120 s`** | Is `12:00:00 <= 11:58:00`? **FALSE** | $\emptyset$ | **Blocked (`NaN` / Empty)** | **Anti-Leakage:** At 11:58, this fraud event had not happened yet! Model cannot cheat |
| **`11:59:59 UTC`** | **`-1 s`** | Is `12:00:00 <= 11:59:59`? **FALSE** | $\emptyset$ | **Blocked (`NaN` / Empty)** | Even 1 second before emission, strict inequality $t_j \le t_{\text{obs}}$ blocks the record |
| **`12:00:00 UTC`** | **`0 s`** | Is `12:00:00 <= 12:00:00`? **TRUE** | $\{j_{\text{541}}\}$ | **`-4.289254`** | Exact emission instant inclusive boundary ($t_j = t_{\text{obs}}$) |
| **`12:00:10 UTC`** | **`+10 s`** | Within `[now-30d, 12:00:10]`? **TRUE** | $\{j_{\text{541}}\}$ | **`-4.289254`** | Normal retrospective training/audit query |
| **`31 days later`** | **`+31 days`** | Is `t_event >= t_obs - 30 days`? **FALSE** | $\emptyset$ | **Expired (`NaN` / Empty)** | **Stale Feature Guard:** TTL prevents serving months-old cardholder behavior as live |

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
- **`kaggle_transaction_features`** (`FeatureView`, `ttl=timedelta(days=30)`, `online=True`): registers all `37` canonical features (`Time`, `V1`–`V28`, `Amount`, `amount_log1p`, `is_zero_amount`, `is_micro_probe_le_10`, `amount_to_day44_median_ratio`, `hour_sin`, `hour_cos`, `is_night_window`).
- **`payer_behavioral_features`** (`FeatureView`, `ttl=timedelta(days=7)`, `online=True`): registers all `12` Phase 2 Redis behavioral fields (`tx_count_5m`, `volume_cents_5m`, `avg_amount_5m_cents`, `max_amount_5m_cents`, `velocity_spike_flag`, `tx_count_1h`, `amount_log1p`, `amount_to_avg_24h_ratio`, `geo_hop_distance_km`, `geo_hop_speed_kmh`, `geo_hop_risk_flag`, `device_risk_composite`).
- **`novaris_tabular_on_demand`**: `@on_demand_feature_view(sources=[transaction_request_source], ...)` computing live request-time transformations cleanly identically offline and online:

```python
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
    # Keep all helper constants & imports scoped inside UDF so Feast's dill pickler
    # serializes cleanly into `feast_registry.db` across worker processes.
    import math
    import numpy as np
    import pandas as pd

    out = pd.DataFrame(index=inputs.index)
    amt = np.maximum(inputs["Amount"].astype(np.float64).fillna(0.0), 0.0)
    t_sec = np.maximum(inputs["Time"].astype(np.float64).fillna(0.0), 0.0)

    out["amount_log1p"] = np.log1p(amt)
    out["is_zero_amount"] = (amt == 0.0).astype(np.float64)
    out["is_micro_probe_le_10"] = (amt <= 10.0).astype(np.float64)
    out["amount_to_day44_median_ratio"] = amt / 22.00

    hour_of_day = np.mod(t_sec, 86400.0) / 3600.0
    angle = (2.0 * math.pi * hour_of_day) / 24.0
    out["hour_sin"] = np.sin(angle)
    out["hour_cos"] = np.cos(angle)
    out["is_night_window"] = ((hour_of_day >= 0.0) & (hour_of_day < 6.0)).astype(np.float64)
    return out
```

- **Named `FeatureService` Contracts:**
  1. **`novaris_fraud_v1`**: exact `37D` `kaggle_transaction_features` vector matching `xgb_fraud_baseline_v1.onnx` column order.
  2. **`novaris_payer_v1`**: exact `12D` `payer_behavioral_features` vector matching Go Phase 2 ZSET/Geo metrics.
  3. **`novaris_fraud_ondemand_v1`**: combines stored `V14` from `kaggle_transaction_features` with live request-time transforms from `novaris_tabular_on_demand`.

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

<div align="center">

<!-- Bottom Banner -->
<p align="center">
  <img src="../../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

<p align="center">
  <strong>NOVARIS • Engineering Action Log DAY 51 (`Feast Feature Store`) • Maintained by <a href="https://github.com/charan21042005">Tokachichu Sri Charan</a></strong>
</p>

</div>
