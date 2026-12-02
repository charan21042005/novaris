# ADR-0011: Phase 2 Capstone Sign-Off & Weeks 5–6 Adaptive Fraud ML Architecture Blueprint

**Date:** 2026-12-02  
**Status:** Accepted  
**Phase / Milestone:** Phase 2 Capstone Review & Buffer (`Day 28: Streaming Core Complete`)  
**Authors:** NOVARIS Core Engineering  

---

## 1. Context

Across Weeks 3 & 4 (Days 15–28), NOVARIS systematically replaced its single-process synchronous Phase 1 ledger execution model with a decoupled, partition-ordered, fault-tolerant event-streaming spine (`Gateway -> Kafka -> Enrichment -> Settlement`) anchored by five capstone requirements:

1. **Event-Driven Gateway & Kafka Cluster:** Gateway emits typed `novaris.tx.initiated` events cleanly into a partitioned Kafka KRaft cluster partitioned deterministically by `account_id`.
2. **Dual-Write Elimination (Transactional Outbox):** PostgreSQL ledger commits and outbox records enlist inside the exact same ACID transaction so relay crashes never drop or duplicate money.
3. **Redis Velocity & Redlock Protection:** Sub-millisecond Redis Sorted Set (`ZSET`) sliding-window signals feed downstream fraud detection while 5-node Redlock quorums serialize concurrent balance writes against Lost-Update races.
4. **Tiered Retries & DLQ Quarantine:** Transient timeouts retry exponentially (`retry.1 -> retry.2 -> retry.3 -> dlq`) while malformed poison pills isolate immediately (`0` retries) so healthy traffic never stalls behind Head-of-Line failures.
5. **Sustained Throughput Benchmark (`>5,000 msgs/sec`):** Open-loop Grafana k6 scripting (`constant-arrival-rate`) + Go load testing (`verifystreamload`, `phase2audit`) confirm end-to-end streaming clears well above 5,000 msgs/sec with 0% financial drift and 0 FIFO sequence errors.

Before transitioning cleanly into **Weeks 5–6 (Phase 3: Adaptive Fraud Engine — Real-Time ML Scoring)**, we must formally lock Phase 2 invariants and define exact architectural contracts for the ML consumer pipeline (`services/fraud-ml/`).

---

## 2. Decision

We formally certify **Phase 2: The Event-Driven Backbone** as **COMPLETE (`PHASE_2_CAPSTONE_COMPLETED`)** via automated program gates (`cmd/phase2audit` and `phase2_capstone_test.go`), and adopt the following event-contract handoff for **Phase 3 (Weeks 5–6)**:

1. **Decoupled Feature-to-Inference Boundary:**
   - Phase 2's Go `FeatureEnricher` (`novaris.tx.enriched`) remains the single owner of Redis feature hydration (`Velocity1H`, `Velocity5M`, `TxAmountAvgCents`, `FallbackUsed`), eliminating database/Redis lookup contention from Python ML inference pods ("compute a signal" vs. "use a signal" separation established on Day 25 / ADR-0008).
2. **Phase 3 Consumer Contract (`services/fraud-ml/`):**
   - Python FastStream / AsyncIO workers subscribe to `novaris.tx.enriched` using Kafka consumer groups keyed by `account_id`.
   - Workers execute compiled **ONNX Runtime / XGBoost** scoring strictly under a **`< 12ms` inference SLA** over the embedded `FeatureVector` payload.
   - Decision thresholds emit deterministically onto downstream outcomes:
     - `Score < 70` (Low Risk) $\longrightarrow$ `novaris.tx.fraud_cleared`
     - `70 <= Score < 90` (Ambiguous) $\longrightarrow$ hold & enqueue to PostgreSQL `fraud_reviews` (Day 5 schema) for human compliance triage
     - `Score >= 90` (High Risk Fraud) $\longrightarrow$ `novaris.tx.declined` + explainable SHAP attribution vector persisted cleanly in `feature_snapshots`

---

## 3. Considered Alternatives for Weeks 5–6 ML Integration

| Alternative | Why Considered | Why Rejected |
| :--- | :--- | :--- |
| **A: Synchronous HTTP ML Call Inside Gateway** | Simple RPC call from Go Gateway to Python FastAPI. | Re-introduces blocking edge latency, breaks `<40ms` settlement SLA under GPU/Python GIL jitter, and recreates Phase 1 failure coupling. |
| **B: Direct PostgreSQL Feature Queries Inside Python Scorer** | Simplifies Go `FeatureEnricher`. | Multiplies database load at `5,000+ TPS` and violates `O(1)` in-memory ML scoring isolation. |
| **C: Unverified Phase Transition Without `phase2audit` Gate** | Saves half a day. | Risks entering Phase 3 atop silent regressions in FIFO partitioning, DLQ poison handling, or Redlock drift. |

---

## 4. Consequences

### Positive
- **Zero-Regression Safety Net:** `cmd/phase2audit` + `phase2_capstone_test.go` programmatically certify every Phase 2 requirement before a single line of ML code consumes `novaris.tx.enriched`.
- **Polyglot Readiness:** Because `EnrichedTransactionEvent` JSON schemas and Murmur2 partition keys are frozen in `internal/streaming/`, Python 3.11+ `fraud-ml` services integrate natively without touching Go gateway or settlement code.
- **Deterministic Throughput Margin:** Re-running the Day 27 load proof on Day 28 guarantees headroom well past the `>5,000 msgs/sec` Phase 2 target before adding ML scoring stages.
