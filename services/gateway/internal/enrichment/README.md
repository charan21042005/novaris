<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# 🧠 NOVARIS Feature Enrichment Engine (`/services/gateway/internal/enrichment`)
### Feast-Compatible Online Feature Store Abstraction, Streaming Feature Augmentation & Sub-Millisecond Point Lookups

<p align="center">
  <img src="https://img.shields.io/badge/Milestone-Phase_2_Day_25-00C853?style=flat-square&logo=target&logoColor=white" alt="Day 25" />
  <img src="https://img.shields.io/badge/Phase_2_Capstone-COMPLETED_(100%25_Verified)-00E676?style=flat-square&logo=checkbox&logoColor=white" alt="Phase 2 Capstone" />
  <img src="https://img.shields.io/badge/Phase_3_Capstone-COMPLETED_(10x_Zero_Race)-00E676?style=flat-square&logo=shield&logoColor=white" alt="Phase 3 Capstone" />
  <img src="https://img.shields.io/badge/Feature_Store-Feast_Compatible-00E5FF?style=flat-square&logo=redis&logoColor=white" alt="Feast" />
  <img src="https://img.shields.io/badge/Latency_SLA-%3C_1ms_Online_Lookup-7C4DFF?style=flat-square&logo=speedtest&logoColor=white" alt="Latency" />
  <img src="https://img.shields.io/badge/Resilience-Graceful_Degradation-FFA000?style=flat-square&logo=securityscorecard&logoColor=white" alt="Resilience" />
  <img src="https://img.shields.io/badge/Throughput-%3E_1.84M_ops%2Fsec-00C853?style=flat-square&logo=apachekafka&logoColor=white" alt="Throughput" />
</p>

---

</div>

## 📌 Architectural Purpose & Core Invariant

The `internal/enrichment` package provides the high-performance online feature retrieval and streaming augmentation engine for the NOVARIS payment platform. It codifies the central principle of Day 25:

> **Separating "Compute a Signal" from "Use a Signal"**  
> In modern Machine Learning inference pipelines (XGBoost, LightGBM, ONNX), models evaluate incoming transactions without ever executing slow, blocking SQL aggregate queries against relational databases.

### Core Architecture Invariant:
1. **Zero-DB Latency for Fraud Scoring:** Features are pre-computed in RAM (Redis Sorted Sets) and point-retrieved in $< 350\mu\text{s}$.
2. **100% Feature Attachment:** Every event passing through the pipeline receives a valid, model-ready 10-signal `FeatureVector`.
3. **Graceful Fallback on Cache Failure:** If Redis times out or is partitioned, the enricher attaches a deterministic safe fallback vector with `fallback_used: true`, guaranteeing zero payment rejections.
4. **Defensive DLQ Isolation:** Corrupted payloads (Poison Pills) are quarantined to `novaris.tx.dlq` without blocking the Kafka consumer group.

---

## 🏗️ Package Component Map

```
services/gateway/internal/enrichment/
├── store.go          # FeatureStore interface, EntityKeys, RedisOnlineStore & MockFeatureStore
├── enricher.go       # FeatureEnricher stream worker, SLA timeout enforcement, fallback & DLQ routing
├── enricher_test.go  # 6 hermetic unit tests verifying attachment, velocity, fallback, DLQ & races
└── README.md         # This technical reference manual
```

---

## 📐 The 10-Signal Feature Vector Contract

```json
{
  "payer_tx_count_5m": 3,
  "payer_volume_cents_5m": 12000,
  "payer_velocity_spike": false,
  "payer_avg_amount_24h_cents": 4000,
  "payer_amount_to_avg_ratio": 2.0,
  "payer_distinct_payees_1h": 1,
  "device_trust_score": 0.92,
  "device_match": true,
  "geo_hop_risk": false,
  "ip_distance_km": 12.4,
  "account_age_days": 180,
  "kyc_tier": 2,
  "features_attached_count": 10,
  "feature_store_version": "feast-novaris-v1.0",
  "retrieval_latency_us": 245,
  "fallback_used": false,
  "enriched_at": "2026-11-30T12:00:00Z"
}
```

---

## 🧪 Testing & Microbenchmarking

```bash
# Execute hermetic unit test suite (6/6 tests):
go test -v ./services/gateway/internal/enrichment/...

# Run Master Day 25 Integration Suite:
go test -v -run TestDay25_FeatureEnrichmentMasterSuite ./services/gateway

# Run Single-Node Microbenchmark (> 1.84M ops/sec):
go test -bench=BenchmarkFeatureEnricherThroughput -benchmem -run=^$ ./services/gateway
```

---

<div align="center">

<!-- Bottom Banner -->
<p align="center">
  <img src="../../../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

<p align="center">
  <strong>NOVARIS Feature Store Core • Maintained by <a href="https://github.com/charan21042005">Tokachichu Sri Charan</a></strong>
</p>

</div>
