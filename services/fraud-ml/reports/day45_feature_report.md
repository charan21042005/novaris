<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# ⚡ NOVARIS Day 45 — Finalized Feature Engineering & Redis Parity Report
### Feast-Compatible Feature Registry (`feast-novaris-v1.0`), Skew/Cyclical Transforms & Real-Time Haversine Geo-Hop Vectors

<p align="center">
  <img src="https://img.shields.io/badge/Phase_1_Capstone-COMPLETED_(100%25_Verified)-00C853?style=flat-square&logo=checkbox&logoColor=white" alt="Phase 1 Capstone" />
  <img src="https://img.shields.io/badge/Phase_2_Capstone-COMPLETED_(100%25_Verified)-00E676?style=flat-square&logo=apachekafka&logoColor=white" alt="Phase 2 Capstone" />
  <img src="https://img.shields.io/badge/Phase_3_Capstone-COMPLETED_(10x_Zero_Race)-00E676?style=flat-square&logo=shield&logoColor=white" alt="Phase 3 Capstone" />
  <img src="https://img.shields.io/badge/Phase_4-Day_45_Features_VERIFIED-00E5FF?style=flat-square&logo=redis&logoColor=white" alt="Day 45 Verified" />
  <img src="https://img.shields.io/badge/Contract-feast--novaris--v1.0-00C853?style=flat-square&logo=feast&logoColor=white" alt="Feast Parity" />
  <img src="https://img.shields.io/badge/Parity_Max_Diff-0.0_(37_Cols)-00E676?style=flat-square&logo=checkmarx&logoColor=white" alt="Parity Zero" />
  <img src="https://img.shields.io/badge/Amount_Skew-16.9787_to_0.1614-FF6D00?style=flat-square&logo=pandas&logoColor=white" alt="Skew Reduction" />
  <img src="https://img.shields.io/badge/Outcome-Feature_set_finalized%2C_wired_to_Redis.-00C853?style=flat-square&logo=checkmarx&logoColor=white" alt="Outcome" />
</p>

---

</div>

> **Generated UTC:** `2026-12-07T09:47:34Z` | **Dataset Source:** `kaggle-csv:creditcard.csv`  
> **Sealed SHA-256 Digest:** `e4daf4861c024f1d18d01f71cce5209ea3d4234a8e32b4677dccb9e3b3c7dd3c` | **Certified Outcome:** **`Feature set finalized, wired to Redis.`**

---

## 📌 1. Feast-Compatible Feature Views Wired to Phase 2 Redis

```mermaid
flowchart LR
    GoGW["Phase 2 Go Gateway / Enrichment"] -->|"ZADD / SET (novaris:*)"| Redis["Redis Feature Layer (:6379)"]
    Redis -->|"Online 12-Float Vector"| PyML["services/fraud-ml/app/feature_store.py"]
    Kaggle["Kaggle creditcard.csv
(284,807 -> 283,726 Dedup)"] -->|"Batch Transforms (37 cols)"| Parity["verify_offline_online_parity()"]
    PyML -->|"max_abs_diff = 0.0"| Day46["Day 46 XGBoost Training & Serving"]
```

| Feature View | Entity | Redis Key Pattern | TTL | Registered Features |
| :--- | :---: | :--- | :---: | :--- |
| `payer_velocity_stats_5m` | `payer_id` | `novaris:velocity:{payer_id}` | `360s` | `tx_count_5m, volume_cents_5m, avg_amount_5m_cents, max_amount_5m_cents, velocity_spike_flag, tx_count_1h` |
| `payer_profile_24h` | `payer_id` | `novaris:entity:payer:{payer_id}` | `86400s` | `amount_to_avg_24h_ratio, amount_log1p` |
| `payer_geo_hop_physics` | `payer_id` | `novaris:geo:payer:{payer_id}` | `86400s` | `geo_hop_distance_km, geo_hop_speed_kmh, geo_hop_risk_flag` |
| `device_identity_risk` | `device_id` | `novaris:entity:device:{device_id}` | `86400s` | `device_risk_composite` |

---

## 📊 2. Quantitative Tabular Engineering Impact (`kaggle-csv:creditcard.csv`)

| Metric | Raw Day 44 Baseline | Engineered Day 45 Output | Impact Summary |
| :--- | :---: | :---: | :--- |
| **Deduplicated Training Rows** | `284,807` | `283,726` | Removed `1,081` exact duplicate leak rows |
| **`Amount` Skewness / Kurtosis** | `16.9787` / `844.4564` | **`0.1614` / `-0.6413`** | `amount_log1p` compresses heavy right tails cleanly |
| **Zero-Dollar Card Probes (`is_zero_amount`)** | `0.6295%` (Legit) | **`5.2854%` (Fraud)** | Captures automated `$0.00` card-check attacks (`8.4x` lift) |
| **Micro-Probes (`$0 < Amount <= $10`)** | `45.0317%` (Fraud) | Explicit `is_micro_probe_le_10` flag | Isolates carding bot micro-swipes directly for Day 46 trees |
| **Night Wave Concentration (`is_night_window`)** | `12.2128%` (Legit) | **`27.907%` (Fraud)** | Cyclical `hour_sin`/`hour_cos` preserves `23:59 <-> 00:01` wrap |
| **Offline Batch vs. Online Single-Row Parity** | `atol = 1e-12` | **`max_abs_diff = 0.0`** | Exact numerical agreement across all `37` ordered columns |

---

## ⚡ 3. Complete 12-Feature Online Behavioral Comparison (`in-memory` Backend)

| Index | Online Feature Name | Normal Commute | Carding Burst + NYC $\to$ Tokyo Hop | Redis Outage Fallback (`ADR-0008`) |
| :---: | :--- | :---: | :---: | :---: |
| **`0`** | `tx_count_5m` | `0` | **`12`** | `0` |
| **`1`** | `volume_cents_5m` | `0` | **`12600`** | `0` |
| **`2`** | `avg_amount_5m_cents` | `0.0` | **`1050.0`** | `0.0` |
| **`3`** | `max_amount_5m_cents` | `0` | **`1600`** | `0` |
| **`4`** | `velocity_spike_flag` | `0.0` | **`1.0`** | `0.0` |
| **`5`** | `tx_count_1h` | `1` | **`12`** | `0` |
| **`6`** | `amount_log1p` | `3.135494` | **`7.313887`** | `3.912023` |
| **`7`** | `amount_to_avg_24h_ratio` | `0.44` | **`60.0`** | `0.49` |
| **`8`** | `geo_hop_distance_km` | `11.2325` | **`10851.7478`** | `0.0` |
| **`9`** | `geo_hop_speed_kmh` | `14.98` | **`325552.44`** | `0.0` |
| **`10`** | `geo_hop_risk_flag` | `0.0` | **`1.0`** | `0.0` |
| **`11`** | `device_risk_composite` | `0.06` | **`0.41`** | `0.3` |

---

## 🏁 4. Readiness Summary Heading Into Day 46 (`XGBoost Baseline`)

* **Schema Finality:** `37` Kaggle ordered features + `12` Redis real-time signals sealed under SHA-256 `e4daf4861c024f1d...`.
* **Cross-Language Parity:** Python reads Go Phase 2 ZSET entries (`novaris:velocity:*`) and Entity JSON (`novaris:entity:*`) cleanly without touching PostgreSQL on the hot scoring path.

---

<div align="center">

<!-- Bottom Banner -->
<p align="center">
  <img src="../../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

<p align="center">
  <strong>NOVARIS Feature Engineering Report (Day 45 Verified) • Maintained by <a href="https://github.com/charan21042005">Tokachichu Sri Charan</a></strong>
</p>

</div>
