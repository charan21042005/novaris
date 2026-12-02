# ADR-0012: CAP Theorem, PACELC Trade-Offs & Distributed Concurrency Safety Mental Model

**Date:** 2026-12-02  
**Status:** Accepted  
**Phase / Milestone:** Phase 3 — Concurrency Safety (`Day 29: Distributed Systems Theory`)  
**Authors:** NOVARIS Core Engineering  
**Curriculum Mapping:** `Phase 3, Week 5, Day 29` — *Resources: CAP Theorem | Lab L2: Notes explaining CAP in NOVARIS's context | Lab L3: Concrete CAP trade-off inventory*

---

## 1. Context

Entering **Phase 3 (Concurrency Safety — Days 29–42)**, NOVARIS transitions from building distributed features (**Phase 1 Vault + Phase 2 Streaming Core**) to **deliberately attacking and hardening them** under `10x` concurrency, double-spend simulations, expired lease edge cases, and container-kill chaos engineering.

Before hardening locks (`Redlock`), retry loops (`OCC`), or circuit breakers (`Day 32`), every engineer maintaining NOVARIS must share a rigorous, concrete **Distributed Systems Theoretical Vocabulary**:

1. **Eric Brewer's CAP Theorem (2000, formally proved by Seth Gilbert & Nancy Lynch, 2002):**  
   In an asynchronous distributed data store spanning unreliable network links, whenever a **Network Partition (`P`)** breaks communication between nodes, a system must choose strictly between:
   * **Linearizable Consistency (`C`):** Every read returns the most recent completed write (or an explicit error). No node ever serves conflicting versions of truth.
   * **Total Availability (`A`):** Every non-failing node guarantees a timely non-error response—even if cut off from the latest writes on the other side of the partition.
2. **Daniel Abadi's PACELC Extension (2012):**  
   CAP only addresses rare partition outages (`P`). What about the other `99.9%` of normal healthy milliseconds (`Else` — `E`)?
   $$\text{If } \mathbf{P} \text{ (Partition)} \implies \mathbf{A} \text{ vs } \mathbf{C}; \qquad \mathbf{EL}\text{se (Normal)} \implies \mathbf{L}\text{ (Latency) vs } \mathbf{C}\text{ (Consistency)}.$$
3. **Memory Data Race vs. Logical Race Condition vs. Distributed Split-Brain:**  
   * **Data Race:** Unsynchronized concurrent Go heap/memory read+write (causes torn reads & undefined UB, detected by Go `-race` ThreadSanitizer).
   * **Race Condition / Time-of-Check-to-Time-of-Use (TOCTOU):** Thread-safe memory primitives (`mutex.Unlock()` between balance check and debit) that still corrupt business balances due to interleaved worker execution timing.

---

## 2. Decision: Concrete CAP & PACELC Classifications Across NOVARIS Subsystems

NOVARIS does **NOT** force one blunt `CP` or `AP` policy across the entire platform. Instead, we intentionally partition architecture layers by financial risk profile (traceable programmatically via [`services/gateway/internal/concurrency/theory.go`](../../services/gateway/internal/concurrency/theory.go)):

| Subsystem ID | Concrete NOVARIS Component & Location | CAP Choice During `P` | PACELC Profile | Concrete Behavior When Partition Strikes (`P`) | Engineering Justification |
| :--- | :--- | :---: | :---: | :--- | :--- |
| **`pg-core-ledger`** | **PostgreSQL 16 Double-Entry Ledger + OCC** (`migrations/`, `settle.go`, `outbox/repository.go`) | **`CP`** | **`PC/EC`** | Minority/disconnected writers **refuse commits** (`503 / Retry`) or fail `WHERE version = $old` CAS cleanly. | In core money movement, serving stale reads enables catastrophic **double-spending / negative balances**. Availability yields to exact conservation (`Sum(Debits) == Sum(Credits)`). |
| **`redis-redlock-quorum`** | **5-Node Redlock Mutual Exclusion** (`internal/redis/redlock.go`, `AccountMutex`) | **`CP`** | **`PC/EC`** | If partition leaves fewer than $\lfloor N/2 \rfloor + 1 = 3$ reachable Redis masters, `Acquire()` **fails fast (`ErrLockAcquisitionFailed`)**. | Never grants dual leases on separate sides of a split network (`|Holders(account)| <= 1`), preventing concurrent Lost-Update corruption (`$800 != $500`). |
| **`redis-online-feature-store`** | **Feast Online Velocity Cache + `FeatureEnricher`** (`internal/enrichment/store.go`, `enricher.go`) | **`AP`** | **`PA/EL`** | On Redis timeout (`>10ms`) or partition, `FeatureEnricher` **does not fail payment**—it emits deterministic safe baseline (`FallbackUsed=true`). | Blocking checkout payments because an auxiliary feature cache blip occurred breaks merchant revenue (`Availability` & `<1ms Latency` win here cleanly). |
| **`kafka-kraft-event-spine`** | **Apache Kafka KRaft Broker Cluster** (`internal/streaming/config.go`, `producer.go`) | **`CP` (Tunable)** | **`PC/EC`** | KRaft controller quorum requires strict majority to elect partition leaders; `acks=all`/`min.insync.replicas` refuses un-replicated minority writes. | Guarantees committed payment events (`novaris.tx.initiated`, `.settled`) survive broker crashes with zero split-brain offset forks. |
| **`gateway-token-bucket-limiter`** | **In-Memory Lazy Token-Bucket Rate Limiter** (`internal/ratelimit/limiter.go`) | **`AP`** | **`PA/EL`** | Each Gateway pod enforces local RAM buckets in $O(1)$ microseconds (`sync.RWMutex`) without cross-pod coordination latency. | Fast perimeter DDoS/burst shedding prioritizes nanosecond `Latency` (`L`) over global millisecond-exact cross-pod quota synchronization. |

---

## 3. Alternatives Considered

| Alternative | Why Rejected |
| :--- | :--- |
| **Uniform `AP` Everywhere (Allow Overdrafts During DB Split)** | Immediately permits concurrent attackers or network partitions to spend the same balance twice across disconnected replicas (`Flexcoin`-style balance collapse). |
| **Uniform `CP` Everywhere (Block Checkout If Feature Redis Stalls)** | Turns every transient auxiliary cache timeout into full platform downtime; degrades throughput below Day 27's `>5,000 msgs/sec` milestone. |
| **Single-Instance Naive Redis Lock (`SET NX` Only)** | Fails asymmetric master-slave failover (`Master` crashes before async replication -> promoted `Replica` grants duplicate lock -> splits `CP` invariant). |

---

## 4. Consequences & Phase 3 Hardening Strategy (Days 30–42)

1. **Clear Separation of Concerns Ahead of Chaos Testing (`Day 36`):**  
   * **Redlock's job (Day 30)** = Serializing competing settlement workers across pods in RAM before contention hits SQL.  
   * **OCC's job (Day 31)** = Final storage-level atomic version CAS guaranteeing `0` data corruption even if a worker pauses past TTL during a GC stall.  
   * **Circuit Breaker's job (Day 32)** = Fast-fail isolation boundary (`Closed -> Open -> Half-Open`) protecting Gateway/Enricher latency when Phase 4 Fraud ML dependencies slow down.
2. **Programmatic Enforcement (`verifycap` & `concurrency_day29_test.go`):**  
   CAP classifications are not dead prose—`services/gateway/internal/concurrency` encodes every subsystem trade-off in Go structs audited continuously by CI (`cmd/verifycap` + `concurrency_day29_test.go`).

---

## 5. References

* Brewer, E. (2000). *Towards Robust Distributed Systems* (PODC Keynote).
* Gilbert, S., & Lynch, N. (2002). *Brewer's Conjecture and the Feasibility of Consistent, Available, Partition-Tolerant Web Services* (ACM SIGACT News).
* Abadi, D. (2012). *Consistency Tradeoffs in Modern Distributed Database System Design (PACELC)*.
* Internal Subsystems: `services/gateway/internal/concurrency/theory.go`, `services/gateway/internal/redis/redlock.go`, `services/gateway/internal/enrichment/enricher.go`.
