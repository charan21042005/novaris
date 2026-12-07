<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# `verifyenrichment`: Feature Enrichment Service Verification Diagnostic CLI

<p align="center">
  <img src="https://img.shields.io/badge/Phase_2_Capstone-COMPLETED_(100%25_Verified)-00E676?style=flat-square&logo=apachekafka&logoColor=white" alt="Phase 2 Capstone" />
  <img src="https://img.shields.io/badge/Phase_3_Capstone-COMPLETED_(10x_Zero_Race)-00E676?style=flat-square&logo=shield&logoColor=white" alt="Phase 3 Capstone" />
  <img src="https://img.shields.io/badge/Milestone-Phase_2_Day_25-00C853?style=flat-square&logo=apachekafka&logoColor=white" alt="Day 25" />
</p>

</div>

## Overview

The `verifyenrichment` diagnostic tool provides an automated five-stage verification suite for **Phase 2, Day 25: Feature Enrichment Service** in the NOVARIS platform.

It validates the core architectural objective:
> **"Feature store concepts — start separating 'compute a signal' from 'use a signal'."**

It confirms that Feast-compatible online feature vectors are extracted from Redis and attached to every transaction event passing through the streaming pipeline.

---

## The 5 Verification Stages

```
   ┌────────────────────────────────────────────────────────────────────────┐
   │                         VERIFICATION PIPELINE                          │
   └────────────────────────────────────────────────────────────────────────┘
                                      │
   ▼ STAGE 1: Feature Store Interface & Schema Contract Compliance
     Ensures EntityKeys validation, canonical event contracts, and Feast-compatible
     default metadata auto-population.
                                      │
   ▼ STAGE 2: Redis Online Feature Store Retrieval & Latency SLA (< 1ms)
     Tests sub-millisecond retrieval from Redis Sorted Sets (velocity) and Redis
     Hashes (behavioral baselines), asserting retrieval latency < 5ms.
                                      │
   ▼ STAGE 3: Feature Vector Attachment Invariant (Certified Lab L3)
     Tests across 100 events that 100.0% emerge with an attached, fully populated
     FeatureVector. Certified Outcome: "Features attached to every event."
                                      │
   ▼ STAGE 4: Resilient Graceful Degradation on Cache Miss / Timeout
     Simulates complete Redis outage and asserts that the enricher attaches
     safe baseline features (`fallback_used: true`) without dropping payments.
                                      │
   ▼ STAGE 5: End-to-End Decoupled Pipeline (tx.initiated -> tx.enriched)
     Proves complete decoupled flow: Raw event from Kafka -> FeatureEnricher ->
     Online Feature Store -> Enriched event emitted to `novaris.tx.enriched`.
```

---

## CLI Usage & Commands

### 1. Hermetic Offline Execution (Fastest, In-Memory)
```powershell
go run ./services/gateway/cmd/verifyenrichment
```

### 2. Live Cluster Probing (Connects to Live Kafka & Redis)
```powershell
go run ./services/gateway/cmd/verifyenrichment -live -kafka localhost:9092 -redis localhost:6379
```

---

## Certified Invariants

| Invariant | Validation Metric | Target | Certified Result |
|:---|:---:|:---:|:---:|
| **Features Attached to Every Event** | Batch Attachment Rate | $100.0\%$ | **100.0% (100/100 PASS)** |
| **Online Feature Retrieval Latency** | Point Lookup SLA | $< 5.0\text{ms}$ | **$< 0.35\text{ms}$ (PASS)** |
| **Graceful Degradation** | Availability on Cache Outage | $100\%$ | **Zero Dropped Payments** |
| **Head-of-Line Blocking Defense** | Poison Pill Quarantine | DLQ Route | **Zero Partition Halts** |
| **Partition Key Preservation** | Downstream Egress Key | `PayerID` | **Per-Account FIFO Preserved** |

---

<div align="center">

**NOVARIS Platform Engineering • Distributed Core Architecture Team**  
*Certified Production-Ready for Phase 2 Milestone*

</div>
---

<div align="center">

<!-- Bottom Banner -->
<p align="center">
  <img src="../../../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

<p align="center">
  <strong>NOVARIS Architecture & Diagnostic Suite • Maintained by <a href="https://github.com/charan21042005">Tokachichu Sri Charan</a></strong>
</p>

</div>
