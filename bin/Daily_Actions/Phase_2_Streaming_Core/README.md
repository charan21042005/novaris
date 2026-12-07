<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# 🚀 Phase 2: Streaming Core & Distributed State
### Master Engineering Action Logs • Days 15 through 28
#### Establishing the Apache Kafka Event Backbone, Redis Distributed Caching, and Asynchronous Settlement Architecture

<p align="center">
  <img src="https://img.shields.io/badge/Phase_1_Capstone-COMPLETED_(100%25_Verified)-00C853?style=flat-square&logo=checkbox&logoColor=white" alt="Phase 1 Capstone" />
  <img src="https://img.shields.io/badge/Phase-2_of_6:_Streaming_Core-00E5FF?style=flat-square&logo=apachekafka&logoColor=white" alt="Phase" />
  <img src="https://img.shields.io/badge/Milestones-Days_15_to_28-7C4DFF?style=flat-square&logo=target&logoColor=white" alt="Milestones" />
  <img src="https://img.shields.io/badge/Day_15-VERIFIED_(100%25)-00C853?style=flat-square&logo=apachekafka&logoColor=white" alt="Day 15 Verified" />
  <img src="https://img.shields.io/badge/Day_16-VERIFIED_(100%25)-00C853?style=flat-square&logo=apachekafka&logoColor=white" alt="Day 16 Verified" />
  <img src="https://img.shields.io/badge/Day_17-VERIFIED_(100%25)-00C853?style=flat-square&logo=apachekafka&logoColor=white" alt="Day 17 Verified" />
  <img src="https://img.shields.io/badge/Day_18-VERIFIED_(100%25)-00C853?style=flat-square&logo=apachekafka&logoColor=white" alt="Day 18 Verified" />
  <img src="https://img.shields.io/badge/Day_19-VERIFIED_(100%25)-00C853?style=flat-square&logo=redis&logoColor=white" alt="Day 19 Verified" />
  <img src="https://img.shields.io/badge/Day_20-VERIFIED_(100%25)-00C853?style=flat-square&logo=redis&logoColor=white" alt="Day 20 Verified" />
  <img src="https://img.shields.io/badge/Day_21-VERIFIED_(100%25)-00C853?style=flat-square&logo=target&logoColor=white" alt="Day 21 Verified" />
  <img src="https://img.shields.io/badge/Day_22-VERIFIED_(100%25)-00C853?style=flat-square&logo=apachekafka&logoColor=white" alt="Day 22 Verified" />
  <img src="https://img.shields.io/badge/Day_23-VERIFIED_(100%25)-00C853?style=flat-square&logo=redis&logoColor=white" alt="Day 23 Verified" />
  <img src="https://img.shields.io/badge/Day_24-VERIFIED_(100%25)-00C853?style=flat-square&logo=apachekafka&logoColor=white" alt="Day 24 Verified" />
  <img src="https://img.shields.io/badge/Day_25-VERIFIED_(100%25)-00C853?style=flat-square&logo=redis&logoColor=white" alt="Day 25 Verified" />
  <img src="https://img.shields.io/badge/Day_26-VERIFIED_(100%25)-00C853?style=flat-square&logo=apachekafka&logoColor=white" alt="Day 26 Verified" />
  <img src="https://img.shields.io/badge/Day_27-VERIFIED_(%3E5K_TPS)-00C853?style=flat-square&logo=k6&logoColor=white" alt="Day 27 Verified" />
  <img src="https://img.shields.io/badge/Day_28-PHASE_2_CAPSTONE_COMPLETED-00E676?style=flat-square&logo=checkbox&logoColor=white" alt="Day 28 Capstone" />
  <img src="https://img.shields.io/badge/Phase_3_Capstone-COMPLETED_(10x_Zero_Race)-00E676?style=flat-square&logo=shield&logoColor=white" alt="Phase 3 Capstone" />
  <img src="https://img.shields.io/badge/Status-COMPLETED_VAULT-00C853?style=flat-square&logo=gitbook&logoColor=white" alt="Status" />
  <img src="https://img.shields.io/badge/Tech_Stack-Apache_Kafka_%7C_Redis_7.2_%7C_CDC-FFA000?style=flat-square&logo=redis&logoColor=white" alt="Tech Stack" />
</p>

---

</div>

## 📌 Phase 2 Overview: From Synchronous Ingress to Asynchronous Event Streaming

In Phase 1, NOVARIS established an unshakeable financial foundation: double-entry ledgers, JWT/HMAC perimeter defense, optimistic concurrency control (OCC), and idempotent request deduplication. All settlement occurred synchronously within a single PostgreSQL transaction.

In **Phase 2 (Weeks 3 & 4, Days 15–28)**, NOVARIS undergoes a major architectural evolution: **decoupling perimeter request ingress from backend clearing and analytics via asynchronous event streaming and distributed in-memory caching**.

```mermaid
flowchart LR
    subgraph INGRESS["1. Perimeter Ingress (< 15ms)"]
        Client["Merchant Client"] --> GW["Go API Gateway"]
        GW --> DB[("PostgreSQL 16 (Outbox Table)")]
        GW --> ClientResp["HTTP 202 Accepted"]
    end

    subgraph STREAMING["2. Event Backbone & Caching"]
        DB -->|CDC / Relay Daemon| KAFKA["Apache Kafka 3.7+ (KRaft)"]
        GW <--> REDIS[("Redis 7.2 (Distributed State)")]
    end

    subgraph CONSUMERS["3. Downstream Worker Mesh"]
        KAFKA --> C1["Fraud Intelligence ML"]
        KAFKA --> C2["Async Settlement Pool"]
        KAFKA --> C3["Notification Webhook Relay"]
    end
```

### Core Architectural Pillars Established in Phase 2:
1. **Apache Kafka 3.7+ in KRaft Mode:** High-throughput, distributed event log eliminating Apache ZooKeeper dependencies. Partitioning strictly by `merchant_id` to guarantee causal ordering per tenant.
2. **The Transactional Outbox Pattern:** Defeating the infamous **Dual-Write Hazard**. Payment intents and outbox events commit inside the exact same ACID database transaction before an asynchronous relay publishes them to Kafka with zero dropped messages.
3. **Distributed Multi-Pod Rate Limiting with Redis Lua:** Migrating in-memory token buckets into atomic server-side Redis Lua scripts, enabling horizontally scaled gateway replicas to enforce global merchant quotas seamlessly.
4. **Sub-Millisecond In-Memory Account Balance Caching:** Caching account balances in Redis with write-through updates, automated invalidation, and `singleflight` mutexes to eliminate cache stampedes.
5. **Resilient Consumer Groups & Dead-Letter Queues (DLQ):** Manual offset commits (`CommitMessages`), cooperative rebalance listeners, tiered retry topics (`.retry-1`, `.retry-2`), and poison-pill isolation queues.
6. **Asynchronous Tier 2 Settlement Worker Pools:** High-density worker pools that consume settlement events from Kafka and perform asynchronous clearing, AML compliance checks, and cross-ledger reconciliations.

---

## 🗺️ Phase 2 Daily Action Logs Index (Days 15–28)

> 📖 **Phase 2 Runbook:** For the complete copy-paste testing cheat sheet, see [Phase 2 Commands Runbook](COMMANDS_RUNBOOK.md).

| Day | Milestone Focus | Core CS & Architectural Concept | Action Log Document | Status |
| :---: | :--- | :--- | :---: | :---: |
| **Day 15** | **Apache Kafka Fundamentals & Topic Topology** | KRaft metadata mode, commit log anatomy, deterministic partition routing, verification CLI | [Day 15 Action Log](Day_15_Action_Log.md) | ✅ *Completed (100% Certified)* |
| **Day 16** | **High-Performance Strongly-Typed Go Producer** | `segmentio/kafka-go`, async batching, partition routing by merchant UUID | [Day 16 Action Log](Day_16_Action_Log.md) | ✅ *Completed (100% Certified)* |
| **Day 17** | **Resilient Consumer Groups & Manual Offsets** | Cooperative sticky assignor, manual offset commit control, at-least-once delivery | [Day 17 Action Log](Day_17_Action_Log.md) | ✅ *Completed (100% Certified)* |
| **Day 18** | **Transactional Outbox Pattern & CDC Relay** | Defeating the Dual-Write dilemma, atomic relational outbox writes, relay daemon | [Day 18 Action Log](Day_18_Action_Log.md) | ✅ *Completed (100% Certified)* |
| **Day 19** | **Redis Fundamentals: In-Memory Layer, SETNX & TTL** | In-memory key-value store, atomic SETNX leases, TTL expiration, verifyredis CLI | [Day 19 Action Log](Day_19_Action_Log.md) | ✅ *Completed (100% Certified)* |
| **Day 20** | **Redis Velocity Counters & Sliding-Window Signals** | Sliding-window fraud signals, sorted sets, ZADD & ZREMRANGEBYSCORE | [Day 20 Action Log](Day_20_Action_Log.md) | ✅ *Completed (100% Certified)* |
| **Day 21** | **Buffer & Review: Week 3 Milestone Retrospective** | Kafka producers/consumers, Redis fundamentals, velocity counters, FinTech Triad handshake | [Day 21 Action Log](Day_21_Action_Log.md) | ✅ *Completed (100% Certified)* |
| **Day 22** | **Dead Letter Queue (DLQ) & Tiered Backoff** | Confluent retry topics (retry.1..3), exponential backoff, poison pill isolation, HoL prevention | [Day 22 Action Log](Day_22_Action_Log.md) | ✅ *Completed (100% Certified)* |
| **Day 23** | **Redis Redlock & Distributed Mutex** | Multi-node majority quorum, account-level serialization, clock drift, verifyredlock CLI | [Day 23 Action Log](Day_23_Action_Log.md) | ✅ *Completed (100% Certified)* |
| **Day 24** | **Kafka-Driven Settlement & Event-Driven Refactor** | Event-driven refactor, direct-call path replaced, consumer groups, verifysettlement CLI | [Day 24 Action Log](Day_24_Action_Log.md) | ✅ *Completed (100% Certified)* |
| **Day 25** | **Feature Enrichment Service & Feast Online Store** | Feast concepts, separating compute from use, Redis feature vectors, verifyenrichment CLI | [Day 25 Action Log](Day_25_Action_Log.md) | ✅ *Completed (100% Certified)* |
| **Day 26** | **Partitioning & Ordering Guarantees** | Partition keys (`account_id`), Murmur2 affinity, monotonic sequence, `verifyordering` CLI | [Day 26 Action Log](Day_26_Action_Log.md) | ✅ *Completed (100% Certified)* |
| **Day 27** | **Integration + Load Test (`>5,000 msgs/sec`)** | `k6` open-loop arrival rate, full flow (`gateway -> Kafka -> settlement`), `verifystreamload` CLI | [Day 27 Action Log](Day_27_Action_Log.md) | ✅ *Completed (100% Certified)* |
| **Day 28** | **Phase 2 Capstone Review, Buffer & Streaming Core Sign-Off** | Outbox/Redlock recall, DLQ + FIFO audit, `phase2audit` CLI, >5K TPS sign-off, Phase 3 ML blueprint | [Day 28 Action Log](Day_28_Action_Log.md) | ✅ *Completed (Phase 2 Capstone)* |

---

<div align="center">

<!-- Bottom Banner -->
<p align="center">
  <img src="../../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

<p align="center">
  <strong>NOVARIS Engineering Action Logs • Phase 2 Vault • Maintained by <a href="https://github.com/charan21042005">Tokachichu Sri Charan</a></strong>
</p>

</div>
