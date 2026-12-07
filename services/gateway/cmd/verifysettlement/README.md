<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# `verifysettlement`: Kafka-Driven Settlement Verification Diagnostic CLI

<p align="center">
  <img src="https://img.shields.io/badge/Phase_2_Capstone-COMPLETED_(100%25_Verified)-00E676?style=flat-square&logo=apachekafka&logoColor=white" alt="Phase 2 Capstone" />
  <img src="https://img.shields.io/badge/Phase_3_Capstone-COMPLETED_(10x_Zero_Race)-00E676?style=flat-square&logo=shield&logoColor=white" alt="Phase 3 Capstone" />
  <img src="https://img.shields.io/badge/Milestone-Phase_2_Day_24-00C853?style=flat-square&logo=apachekafka&logoColor=white" alt="Day 24" />
</p>

</div>

## Overview

The `verifysettlement` diagnostic tool provides a five-stage automated verification suite for **Phase 2, Day 24: Kafka-Driven Settlement & Event-Driven Refactor** in the NOVARIS platform.

It mathematically and architecturally validates the total replacement of the legacy synchronous direct-call settlement path with an asynchronous, decoupled, Kafka consumer worker topology.

---

## The 5 Verification Stages

```
   ┌────────────────────────────────────────────────────────────────────────┐
   │                         VERIFICATION PIPELINE                          │
   └────────────────────────────────────────────────────────────────────────┘
                                      │
   ▼ STAGE 1: Direct-Call Ingestion Bypass
     Ensures API Gateway emits `novaris.tx.initiated` and sets `direct_call_bypassed=true`
     WITHOUT running synchronous PostgreSQL ledger writes on HTTP threads.
                                      │
   ▼ STAGE 2: Kafka Consumer Group Ingestion
     Confirms `SettlementWorker` under consumer group `novaris-settlement-workers`
     pulls messages from the Kafka commit log and tracks offsets.
                                      │
   ▼ STAGE 3: Account-Level Redlock Mutex Concurrency Guard
     Confirms 25 concurrent workers contending for the same payer account acquire
     Redis Redlock distributed locks (`account:{payer_id}:mutex`) without race conditions.
                                      │
   ▼ STAGE 4: PostgreSQL Double-Entry Commitment & Downstream Emission
     Confirms atomic debit/credit journal insertion, `SETTLED` state transition,
     and downstream publishing to `novaris.tx.settled` with fencing tokens.
                                      │
   ▼ STAGE 5: Complete Direct-Path Replacement & Resilience Audit
     Validates idempotent duplicate deduplication (Kafka redelivery skip) and
     poison-pill routing to DLQ without blocking consumer partitions.
```

---

## CLI Usage & Commands

### 1. Hermetic Offline Execution (Fastest, In-Memory)
```powershell
go run ./services/gateway/cmd/verifysettlement
```

### 2. Machine-Readable JSON Export
```powershell
go run ./services/gateway/cmd/verifysettlement -json
```

### 3. Live Cluster Verification (Connecting to real Kafka broker)
```powershell
go run ./services/gateway/cmd/verifysettlement -live -kafka localhost:9092 -group novaris-settlement-workers
```

---

## Output Verification

When all invariants hold, the CLI certifies:
```
=================================================================
 VERIFICATION SUMMARY & OUTCOME CERTIFICATION
=================================================================
 Total Stages:       5
 Stages Passed:      5 / 5
 Total Duration:     202.0917ms
 Lab L2 (Rewire):    true
 Lab L3 (Verify):    true
 Outcome Certified:  Direct-call path fully replaced.
=================================================================
```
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
