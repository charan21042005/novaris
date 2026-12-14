<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# 🗄️ NOVARIS Feast Materialized Stores Directory (`/services/fraud-ml/feature_repo/data`)
### Auto-Generated Apache Parquet Offline History, Protobuf Registry & SQLite Online Store (`.gitignore` Protected)

<p align="center">
  <img src="https://img.shields.io/badge/Phase_4-Day_51_Feast_Data_Layer-00E5FF?style=flat-square&logo=python&logoColor=white" alt="Day 51 Data" />
  <img src="https://img.shields.io/badge/Offline_Format-Apache_Parquet_(PyArrow)-00ADD8?style=flat-square&logo=apache&logoColor=white" alt="Parquet" />
  <img src="https://img.shields.io/badge/Online_Format-SQLite_B--Tree_(Prod%3A_Redis)-00C853?style=flat-square&logo=sqlite&logoColor=white" alt="SQLite" />
  <img src="https://img.shields.io/badge/Git_Policy-Binary_Artifacts_Ignored-64748B?style=flat-square&logo=git&logoColor=white" alt="Gitignore" />
</p>

---

</div>

## 📌 Directory Purpose & Artifact Lifecycle

This subfolder stores Feast's generated local runtime storage files referenced by [`../feature_store.yaml`](../feature_store.yaml). Because binary `.parquet` and SQLite `.db` files are machine-built artifacts that change timestamps upon every `feast apply` / `materialize`, `.gitignore` excludes them cleanly while keeping this `README.md` tracked.

| Runtime File (Generated Locally) | Purpose Inside Feast Architecture | Git Tracked? | How Rebuilt Automatically |
| :--- | :--- | :---: | :--- |
| **`feast_kaggle_features.parquet`** | Time-stamped `300`-row stratified Kaggle `37D` offline history (`tx-kaggle-row0`, `tx-kaggle-fraud541`, `100` frauds) | ❌ `.gitignore` | `sync_and_materialize_feast_repo()` |
| **`feast_payer_features.parquet`** | Time-stamped `12D` Go Phase 2 behavioral vectors (`acct-alice-001`, `acct-velocity-attack`, `acct-impossible-travel`) | ❌ `.gitignore` | `sync_and_materialize_feast_repo()` |
| **`feast_registry.db`** | Binary Protobuf + `dill` catalog of Entities, FeatureViews, `@on_demand_feature_view`, & FeatureServices | ❌ `.gitignore` | `store.apply(...)` inside `cli_feast` / boot |
| **`feast_online_store.db`** | Indexed SQLite B-tree holding only the single newest feature snapshot per entity key (`0.857 ms` cached read) | ❌ `.gitignore` | `store.materialize(...)` inside `cli_feast` / boot |

---

## 🔄 Zero-Config Rebuild on Fresh Clone

Whenever you start FastAPI (`_lifespan` calls `ensure_feast_runtime_ready(auto_bootstrap=True)`) or invoke `cli_feast`, missing Parquet/SQLite files are bootstrapped deterministically:

```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"
.\.venv\Scripts\python.exe -m app.cli_feast --samples 300 --requests 100
```

> 🔗 **Parent Directory:** [`feature_repo/README.md`](../README.md) • **Sibling Raw Dataset Staging:** [`services/fraud-ml/data/README.md`](../../data/README.md)

---

<div align="center">

<!-- Bottom Banner -->
<p align="center">
  <img src="../../../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

<p align="center">
  <strong>NOVARIS Feast Materialized Storage • Maintained by <a href="https://github.com/charan21042005">Tokachichu Sri Charan</a></strong>
</p>

</div>
