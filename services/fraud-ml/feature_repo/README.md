<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# 🍽️ NOVARIS Canonical Feast Feature Repository (`/services/fraud-ml/feature_repo`)
### Single-Definition Offline Parquet Point-in-Time Store & Sub-Millisecond Online Feature Store (`Day 51 — Zero Train/Serve Skew`)

<p align="center">
  <img src="https://img.shields.io/badge/Phase_1_Capstone-COMPLETED_(100%25_Verified)-00C853?style=flat-square&logo=checkbox&logoColor=white" alt="Phase 1 Capstone" />
  <img src="https://img.shields.io/badge/Phase_2_Capstone-COMPLETED_(100%25_Verified)-00E676?style=flat-square&logo=apachekafka&logoColor=white" alt="Phase 2 Capstone" />
  <img src="https://img.shields.io/badge/Phase_3_Capstone-COMPLETED_(10x_Zero_Race)-00E676?style=flat-square&logo=shield&logoColor=white" alt="Phase 3 Capstone" />
  <img src="https://img.shields.io/badge/Phase_4-Day_51_Feast_Verified-00E5FF?style=flat-square&logo=python&logoColor=white" alt="Day 51 Feast" />
  <img src="https://img.shields.io/badge/Feast_SDK-v0.67.0_%2B_PyArrow_25.0.1-00ADD8?style=flat-square&logo=python&logoColor=white" alt="Feast SDK" />
  <img src="https://img.shields.io/badge/Train%2FServe_Skew-0.0e+00_(ZERO_SKEW)-00C853?style=flat-square&logo=checkmarx&logoColor=white" alt="Zero Skew" />
  <img src="https://img.shields.io/badge/Outcome-Same_features_used_in_train_%26_serve.-00C853?style=flat-square&logo=shield&logoColor=white" alt="Outcome" />
</p>

---

</div>

## 📌 Repository Overview

The [`services/fraud-ml/feature_repo`](../README.md) directory is NOVARIS's **canonical Feature Store registry (`feast v0.67.0`)** built on **Day 51** to eliminate **train/serve skew** permanently. Instead of maintaining two disconnected feature implementations across training notebooks and live production handlers, one declarative Python schema governs both:

- **Offline Training (`store.get_historical_features()`):** Executes Point-in-Time (`AS-OF`) temporal joins across compressed **Apache Parquet** event history inside [`./data/`](./data/README.md) with zero future data leakage (`t_feature <= t_query`).
- **Online Live Serving (`store.get_online_features()`):** Retrieves the newest materialized feature vectors per entity key from indexed **SQLite** ([`./data/`](./data/README.md), swappable 1:1 in Kubernetes `feature_store.yaml` to Phase 2 Redis) in **`0.857 ms` mean** when paired with startup `FeastRuntimeHandle` pre-caching inside [`../app/feast_store.py`](../app/feast_store.py).

```mermaid
flowchart LR
    Repo["feature_repo/features_definition.py\nEntities • FileSources • @on_demand UDF"] -->|"store.apply()"| Reg[("data/feast_registry.db")]
    Parquet[("data/*.parquet\nOffline History")] -->|"get_historical_features()\nPoint-in-Time Join"| Train["XGBoost / ORT Audit"]
    Parquet -->|"store.materialize()"| Online[("data/feast_online_store.db\nSQLite / Prod Redis")]
    Online -->|"get_online_features()\n(0.857 ms Cached)"| FastAPI["POST /v1/score\nuse_feast_online=true"]
```

---

## 📂 Directory Contents & Canonical Registry Objects

| File / Folder | Responsibility | Key Entities, Views & Services | Link |
| :--- | :--- | :--- | :---: |
| **`__init__.py`** | Package marker for `feature_repo` imports | Clean import target from `services/fraud-ml` root | [`__init__.py`](./__init__.py) |
| **`feature_store.yaml`** | Declarative Feast project configuration (`novaris_fraud`) | `offline_store: file`, `online_store: sqlite`, `registry: data/feast_registry.db`, `entity_key_serialization_version: 3` | [`feature_store.yaml`](./feature_store.yaml) |
| **`features_definition.py`** | Canonical Entities, FileSources, FeatureViews, `@on_demand_feature_view`, & `FeatureService`s | `transaction_entity`, `payer_entity`, `kaggle_transaction_features` (`37D`), `payer_behavioral_features` (`12D`), `transaction_request_source`, `novaris_tabular_on_demand` (`7D`), `novaris_fraud_v1`, `novaris_payer_v1`, `novaris_fraud_ondemand_v1` | [`features_definition.py`](./features_definition.py) |
| **`data/`** | `.gitignore`-protected runtime Parquet snapshots, Protobuf Registry & SQLite Online Store | [`data/README.md`](./data/README.md) • rebuilt automatically by `cli_feast` & `_lifespan` | [`data/README.md`](./data/README.md) |

---

## 🚀 Quick Execution & Verification

```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"

# Build Parquet snapshots, run feast apply + materialize, verify 0.0e+00 skew & <12ms SLA
.\.venv\Scripts\python.exe -m app.cli_feast --samples 300 --requests 100

# Inspect live Feast Entities, FeatureViews, On-Demand UDF & FeatureServices
.\.venv\Scripts\python.exe -c "from feast import FeatureStore; s = FeatureStore('feature_repo'); print('Entities:', [e.name for e in s.list_entities()]); print('Views:', [v.name for v in s.list_feature_views()]); print('OnDemand:', [o.name for o in s.list_on_demand_feature_views()]); print('Services:', [fs.name for fs in s.list_feature_services()])"

# Execute targeted Day 51 pytest suite (5/5 gates)
.\.venv\Scripts\python.exe -m pytest tests/test_day51_feast.py -v
```

> 📖 **Related Documentation:** [Day 51 Action Log](../../../bin/Daily_Actions/Phase_4_Fraud_AI_Engine/Day_51_Action_Log.md) • [Feast Bridge (`app/feast_store.py`)](../app/feast_store.py) • [Day 51 Parity Report](../reports/day51_feast_report.md)

---

<div align="center">

<!-- Bottom Banner -->
<p align="center">
  <img src="../../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

<p align="center">
  <strong>NOVARIS Canonical Feast Feature Repository • Maintained by <a href="https://github.com/charan21042005">Tokachichu Sri Charan</a></strong>
</p>

</div>
