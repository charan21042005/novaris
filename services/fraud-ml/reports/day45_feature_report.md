<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# ⚡ NOVARIS Day 45 — Finalized Feature Engineering & Redis Parity Report
### Feast-Compatible Feature Registry, Skew/Cyclical Transforms & Real-Time Geo-Hop Vectors

<p align="center">
  <img src="https://img.shields.io/badge/Phase_4-Day_45_VERIFIED-00C853?style=flat-square&logo=redis&logoColor=white" alt="Day 45 Verified" />
  <img src="https://img.shields.io/badge/Contract-feast--novaris--v1.0-00E5FF?style=flat-square&logo=feast&logoColor=white" alt="Feast Parity" />
  <img src="https://img.shields.io/badge/Parity_Max_Diff-0.0-00E676?style=flat-square&logo=checkmarx&logoColor=white" alt="Parity Zero" />
  <img src="https://img.shields.io/badge/Geo--Hop_Proof-10851.7478_km-FF6D00?style=flat-square&logo=googleearth&logoColor=white" alt="Geo-Hop" />
</p>

---

</div>

> **Generated UTC:** `2026-12-07T09:40:32Z` | **Dataset Source:** `kaggle-csv:creditcard.csv`  
> **Schema SHA-256:** `e4daf4861c024f1d18d01f71cce5209ea3d4234a8e32b4677dccb9e3b3c7dd3c` | **Outcome:** `Feature set finalized, wired to Redis.`

---

## 1. Feast-Compatible Feature Views Wired to Phase 2 Redis

```mermaid
flowchart LR
    GoGW["Phase 2 Go Gateway / Enrichment"] -->|"ZADD / SET (novaris:*)"| Redis["Redis Feature Layer (:6379)"]
    Redis -->|"Online 12-Float Vector"| PyML["services/fraud-ml/app/feature_store.py"]
    Kaggle["Kaggle creditcard.csv"] -->|"Batch Transforms (37 cols)"| Parity["verify_offline_online_parity()"]
    PyML -->|"max_abs_diff = 0.0"| Day46["Day 46 XGBoost Training & Serving"]
```

| Feature View | Entity | Redis Key Pattern | TTL | Registered Features |
| :--- | :---: | :--- | :---: | :--- |
| `payer_velocity_stats_5m` | `payer_id` | `novaris:velocity:{payer_id}` | `360s` | `tx_count_5m, volume_cents_5m, avg_amount_5m_cents, max_amount_5m_cents, velocity_spike_flag, tx_count_1h` |
| `payer_profile_24h` | `payer_id` | `novaris:entity:payer:{payer_id}` | `86400s` | `amount_to_avg_24h_ratio, amount_log1p` |
| `payer_geo_hop_physics` | `payer_id` | `novaris:geo:payer:{payer_id}` | `86400s` | `geo_hop_distance_km, geo_hop_speed_kmh, geo_hop_risk_flag` |
| `device_identity_risk` | `device_id` | `novaris:entity:device:{device_id}` | `86400s` | `device_risk_composite` |

---

## 2. Quantitative Tabular Engineering Impact (`creditcard.csv`)

| Metric | Raw Day 44 Baseline | Engineered Day 45 Output | Impact Summary |
| :--- | :---: | :---: | :--- |
| **Deduplicated Training Rows** | `284,807` | `283,726` | Removed `1,081` exact duplicate leak rows |
| **`Amount` Skewness / Kurtosis** | `16.9787` / `844.4564` | **`0.1614` / `-0.6413`** | `amount_log1p` suppresses extreme right-tail outliers cleanly |
| **Zero-Dollar Card Probes (`is_zero_amount`)** | `0.6295%` (Legit) | **`5.2854%` (Fraud)** | Captures automated `$0.00` card-check attacks (`8.7x` fraud lift) |
| **Night Wave Concentration (`is_night_window`)** | `12.2128%` (Legit) | **`27.907%` (Fraud)** | Cyclical `hour_sin`/`hour_cos` + midnight continuity preserved |
| **Offline Batch vs. Online Single-Row Parity** | `atol = 1e-12` | **`max_abs_diff = 0.0`** | Verified across `37` ordered columns (`True`) |

---

## 3. Online Redis Velocity & Impossible-Travel Geo-Hop Verification

* **Backend Used:** `in-memory`
* **Normal Commute Check:** `tx_count_5m = 0`, `geo_hop_distance_km = 11.2325 km`, `geo_hop_speed_kmh = 14.98 km/h`, `geo_hop_risk_flag = 0.0`, `device_risk_composite = 0.06`
* **Carding Burst + Supersonic NYC $\to$ Tokyo Hop Check:** `tx_count_5m = 12` (`velocity_spike_flag = 1.0`), `volume_cents_5m = 12600`, `geo_hop_distance_km = 10851.7478 km`, `geo_hop_speed_kmh = 325552.44 km/h` (`geo_hop_risk_flag = 1.0`), `amount_to_avg_24h_ratio = 60.0`
* **Redis Outage Fallback Proof:** `fallback_used = True` (`store_backend = in-memory-fallback`, zero checkout exception!)

---

<div align="center">

<!-- Bottom Banner -->
<p align="center">
  <img src="../../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

<p align="center">
  <strong>NOVARIS Feature Engineering Report • Maintained by <a href="https://github.com/charan21042005">Tokachichu Sri Charan</a></strong>
</p>

</div>
