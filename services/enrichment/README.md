<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# ⚡ NOVARIS • Feature Enrichment Service (`/services/enrichment`)
### High-Throughput Event-Driven Feature Store Worker, Redis Online Signals & Feast Integration

<p align="center">
  <img src="https://img.shields.io/badge/Phase_2-Streaming_Core-00ADD8?style=flat-square&logo=apachekafka&logoColor=white" alt="Phase 2" />
  <img src="https://img.shields.io/badge/Phase_2_Capstone-COMPLETED_(100%25_Verified)-00E676?style=flat-square&logo=checkbox&logoColor=white" alt="Phase 2 Capstone" />
  <img src="https://img.shields.io/badge/Phase_3_Capstone-COMPLETED_(10x_Zero_Race)-00E676?style=flat-square&logo=shield&logoColor=white" alt="Phase 3 Capstone" />
  <img src="https://img.shields.io/badge/Day_25-Feature_Enrichment-00C853?style=flat-square&logo=feast&logoColor=white" alt="Day 25" />
  <img src="https://img.shields.io/badge/Language-Go_1.23+-00ADD8?style=flat-square&logo=go&logoColor=white" alt="Go" />
  <img src="https://img.shields.io/badge/Consumer_Group-novaris--enrichment--workers-7C4DFF?style=flat-square&logo=apachekafka&logoColor=white" alt="Consumer Group" />
  <img src="https://img.shields.io/badge/Egress_Topic-novaris.tx.enriched-FF6D00?style=flat-square&logo=apachekafka&logoColor=white" alt="Egress Topic" />
  <img src="https://img.shields.io/badge/Online_Store-Redis_7_(<1ms_SLA)-DC382D?style=flat-square&logo=redis&logoColor=white" alt="Redis" />
</p>

---

</div>

## 📌 Service Overview

The **Feature Enrichment Service** (`services/enrichment`) is established on **Phase 2 (Day 25)** to implement the foundational Feature Store principle:
> **"Separate 'compute a signal' from 'use a signal'."**

In legacy fraud systems, the inference engine synchronously executes SQL queries to calculate rolling metrics (e.g. `COUNT(*)`, `SUM(amount)` over the last 5 minutes), stalling transactions and crashing database connection pools.

NOVARIS decouples this path:
1. **Continuous Signal Computation:** Streaming aggregators (like our Day 20 Redis Sliding-Window Velocity Tracker) maintain pre-aggregated counts and baselines in Redis RAM.
2. **Streaming Edge Enrichment:** This service consumes raw `novaris.tx.initiated` payment events from Kafka under group `novaris-enrichment-workers`.
3. **Sub-Millisecond Vector Assembly:** Performs a low-latency pipeline read from Redis, attaches a 10-signal `FeatureVector`, and publishes to `novaris.tx.enriched`.
4. **Zero-Query Fraud Inference:** Downstream XGBoost/ONNX models score transactions in $< 12\text{ms}$ with zero database calls.

---

## 🏗️ Streaming Architecture

```mermaid
flowchart LR
    subgraph INGRESS ["Kafka Ingress Topic"]
        K1[("novaris.tx.initiated<br/>Key: PayerID")]
    end

    subgraph ENRICHMENT ["Feature Enrichment Worker Pod (novaris-enrichment-workers)"]
        W1["FetchMessage()"]
        W2["JSON Deserialization"]
        W3{"Valid Payload?"}
        W4["Query Online Feature Store<br/>(< 1ms SLA)"]
        W5["Attach FeatureVector<br/>(10 Signals)"]
        W6["Publish to novaris.tx.enriched"]
        W7["CommitMessages() Offset"]
        
        DLQ["Route to DLQ<br/>novaris.tx.dlq"]
    end

    subgraph CACHE ["Feast Online Store (Redis 7)"]
        R1[("Redis Sorted Sets<br/>5m Sliding Velocity")]
        R2[("Redis Hashes<br/>24h Baselines & Device")]
    end

    subgraph DOWNSTREAM ["Downstream Consumers"]
        K2[("novaris.tx.enriched")]
        ML["Fraud AI Engine<br/>(XGBoost / ONNX)"]
        ANALYTICS["Risk Stream Analytics"]
    end

    K1 --> W1
    W1 --> W2 --> W3
    W3 -- No (Poison Pill) --> DLQ
    W3 -- Yes --> W4
    W4 <--> R1
    W4 <--> R2
    W4 --> W5 --> W6 --> K2
    W6 --> W7
    K2 --> ML
    K2 --> ANALYTICS
```

---

## 📊 Standardized Feature Vector Schema

Each enriched transaction carries the following Feast-compatible feature signals:

| Feature Name | Type | Description | Source / Derivation |
|:---|:---:|:---|:---|
| `payer_tx_count_5m` | `int64` | Number of transactions initiated in last 5 minutes | Day 20 Redis Sliding Window |
| `payer_volume_cents_5m` | `int64` | Cumulative cents spent in rolling 5m window | Redis Sorted Set score sum |
| `payer_velocity_spike` | `bool` | True if transaction count exceeds threshold ($\ge 10$) | Redis ZCARD threshold check |
| `payer_avg_amount_24h_cents`| `int64` | 24-hour mean transaction size baseline | Feast Online Entity Hash |
| `payer_amount_to_avg_ratio`| `float64`| Current amount divided by 24h average | Dynamic ratio computation |
| `payer_distinct_payees_1h` | `int64` | Unique payees targeted in last 60 minutes | Rolling distinct counter |
| `device_trust_score` | `float64`| Hardware reputation score ($0.0 - 1.0$) | Device fingerprint profile |
| `device_match` | `bool` | Matches account primary device | Identity lookup |
| `geo_hop_risk` | `bool` | Velocity exceeds physical human travel speed | Geolocation hop analysis |
| `ip_distance_km` | `float64`| Distance from last authenticated login | GeoIP coordinate delta |

---

## 🛡️ Invariants & Guarantees

1. **Features Attached to Every Event:** Every event successfully passing through the service is augmented with a valid `FeatureVector` schema.
2. **Graceful Degradation:** If Redis experiences latency spikes or network partitions, the enricher attaches a deterministic safe baseline (`fallback_used = true`). Payment checkout is never aborted due to ML cache degradation.
3. **Head-of-Line Blocking Elimination:** Malformed payloads (poison pills) are isolated to `novaris.tx.dlq`, and the consumer offset commits immediately, unblocking healthy traffic.
4. **Account-Level FIFO Ordering:** Events are republished to `novaris.tx.enriched` with `PayerID` as the partition key, preserving deterministic sequence order for downstream fraud scoring.

---

## 🚀 Execution & Testing Runbook

### 1. Run Hermetic Unit Tests
```powershell
Set-Location "services/enrichment"
go test -v ./...
```

### 2. Launch Local Feature Enrichment Daemon
```powershell
Set-Location "services/enrichment"
go run . -brokers "localhost:9092" -group "novaris-enrichment-workers" -in-topic "novaris.tx.initiated" -out-topic "novaris.tx.enriched"
```

---

<div align="center">

**NOVARIS Platform Engineering • Distributed Core Architecture Team**  
*Certified Production-Ready for Phase 2 Milestone*

</div>
