# ADR-002: Distributed Concurrency Safety, Isolation & Fault-Tolerance Architecture Decisions

**Curriculum Document ID:** `ADR-002` *(Sequential Repository Index: [ADR-0015](./adr/0015-concurrency-design-decisions-adr002.md))*  
**Date:** 2026-12-06  
**Status:** Accepted *(Immutable — Never Edited Retroactively; Only Superseded by Future ADRs)*  
**Phase / Milestone:** Phase 3 — Concurrency Safety (`Week 6, Day 40: Documentation / ADR Writing`)  
**Authors:** NOVARIS Core Engineering  
**Outcome Certified:** **`ADR-002 published.`** (`DAY_40_ADR_CERTIFIED`)  

> **ADR Philosophy (Michael Nygard Standard / Day 40 R1):**  
> An Architecture Decision Record captures **Context $\to$ Decision $\to$ Consequences** for significant architectural choices while the empirical reasoning, chaos drills, Delve race fixes, `-race` validations, and `pprof` flame graphs are still fresh — so six months later, nobody has to reverse-engineer *why* NOVARIS uses Redlock *and* OCC *and* Circuit Breakers simultaneously instead of removing one layer blindly.

---

## 1. Context

Across **Phases 1, 2, and 3 (`Days 01–39`)**, **NOVARIS** evolved from a synchronous double-entry SQL ledger into a high-throughput distributed payment settlement and streaming core spanning:
- A 5-layer perimeter **API Gateway** (`JWT`, `Token-Bucket Rate Limiter`, `HMAC-SHA256`, `Idempotency`, `Payment Router`) handling `>5,000` ops/sec burst traffic (`k6` & streaming spine),
- An atomic **Transactional Outbox + Kafka KRaft Event Spine** partitioning events deterministically by `account_id` for per-account FIFO execution,
- **Multi-worker Settlement Consumers** updating double-entry ledgers under concurrent retries, lock contention, clock skew, and mid-transaction `SIGKILL` container crashes (`Day 36`),
- Online feature enrichment (`Redis`) feeding upcoming **Phase 4 Adaptive Fraud ML Inference**.

Under naive concurrency assumptions, three classes of catastrophic financial failure emerge immediately:
1. **Lost-Update / Double-Spend Races (TOCTOU):** Two workers read `$100.00` simultaneously and both approve `$80.00` debits — leaving `$20.00` or `-$60.00` while dispensing `$160.00`.
2. **Kleppmann Zombie Lease Overwrites & Single-Redis Split-Brain:** A worker holds a Redis lease, freezes during a Go Garbage Collector (`STW`) or VM pause past TTL, wakes up after a healthy worker already committed, and overwrites newer state or deletes another worker's active lock.
3. **Cascading Thread/Goroutine Exhaustion:** Slow downstream fraud-scoring or external bank rails stall all gateway goroutines until socket pools saturate platform-wide.

Rather than relying on informal tribal knowledge or hoping ad-hoc mutexes suffice, this ADR codifies **all eight binding concurrency design decisions** verified across Phase 3 (`Days 29–39`).

---

## 2. Decision Summary Matrix (`D1` Through `D8`)

| Decision ID | Concurrency Subsystem | Core Mechanism Chosen | CAP / PACELC Profile | Primary Implementation |
| :---: | :--- | :--- | :---: | :--- |
| **`D1`** | **Subsystem Partitioning** | Tiered `CP` (`Ledger`, `Redlock`, `Kafka`) vs. `AP` (`Feature Store`, `Rate Limiter`) | Split `CP` (`PC/EC`) & `AP` (`PA/EL`) | [`services/gateway/internal/concurrency/theory.go`](../services/gateway/internal/concurrency/theory.go) |
| **`D2`** | **Distributed Mutual Exclusion** | Multi-node Redlock Quorum (`N=3/5`) + Watchdog + Monotonic `FencingToken` + Lua CAD | **`CP`** (`PC/EC`) | [`services/gateway/internal/redis/redlock.go`](../services/gateway/internal/redis/redlock.go) |
| **`D3`** | **Database Atomicity** | Optimistic Concurrency Control (`version` CAS + `balance >= amount`) + Full-Jitter Retry | **`CP`** (`PC/EC`) | [`services/gateway/internal/occ/retry.go`](../services/gateway/internal/occ/retry.go) |
| **`D4`** | **Gateway Request Idempotency** | Atomic lock-guarded `StatusInProgress`/`Completed`/`Failed` CAS + Shallow Copy Reads | **`CP` per key** | [`services/gateway/idempotency.go`](../services/gateway/idempotency.go) |
| **`D5`** | **Downstream Fault Isolation** | 3-State Circuit Breaker (`CLOSED -> OPEN -> HALF_OPEN`) with Lock-Free Execution | **`AP` degrade / Fail-Fast** | [`services/gateway/internal/resilience/circuit_breaker.go`](../services/gateway/internal/resilience/circuit_breaker.go) |
| **`D6`** | **Event & Relay Memory Safety** | Outbox Zero-Drop Recovery + Deep-Copied `Publish` + Idempotent `sync.Once` Shutdown | **`CP` delivery** | [`services/gateway/internal/settlement/worker.go`](../services/gateway/internal/settlement/worker.go) |
| **`D7`** | **Automated Race Certification** | `100` `t.Parallel()` Barrier Tests + Dual-OS `-race` (`41` pkgs) + `//go:build race` Tags | Regression Gate | [`services/gateway/cmd/verifytests/main.go`](../services/gateway/cmd/verifytests/main.go) |
| **`D8`** | **Isolated Runtime Profiling** | Loopback-Only `NewPprofMux()` (`404` on `:8080`) + Empirical `ADR-0014` Bottleneck Log | Diagnostics | [`services/gateway/pprof.go`](../services/gateway/pprof.go) |

---

## 3. Detailed Architecture Decisions

### Decision `D1` — Subsystem-Scoped CAP & PACELC Classification (`Day 29`)
- **Decision:** NOVARIS refuses a single global CAP mode and enforces distinct guarantees per financial boundary:
  - **`CP` (`PC/EC`) Tier:** PostgreSQL Double-Entry Ledger (`pg-core-ledger`), 5-Node Redlock Quorum (`redis-redlock-quorum`), and Apache Kafka KRaft Event Spine (`kafka-kraft-event-spine`). When a network partition (`P`) disconnects minority nodes or drops below strict majority ($\lfloor N/2 \rfloor + 1$), writes **fail closed** (`ErrLockAcquisitionFailed` / `ErrPartitionRefusedForConsistency` / `503`) rather than risking double-spent money.
  - **`AP` (`PA/EL`) Tier:** Feast-style Online Feature Store (`redis-online-feature-store`) and In-Memory Gateway Token-Bucket Rate Limiter (`gateway-token-bucket-limiter`). On Redis latency spikes or network splits, `FeatureEnricher` degrades gracefully (`FallbackUsed=true`) with safe deterministic baseline features so valid customer checkouts never stall waiting on auxiliary cache coordination.
- **Why Both Tiers Coexist Cleanly:** Financial balance conservation requires linearizable truth (`C`), whereas fraud velocity caches and local ingress shedding maximize availability (`A`) and sub-millisecond latency (`L`).

---

### Decision `D2` — Multi-Node Redlock + Lease Renewal + Monotonic Fencing Tokens (`Days 23 & 30`)
- **Decision:** Settlement execution (`AccountMutex.ExecuteGuardedSettlementWithLock`) serializes overlapping operations targeting the same account in RAM using **Redlock across $N$ independent Redis instances** (`N=3` dev / `N=5` prod) with three mandatory safeguards:
  1. **Quorum & Validity Window Check:** Acquisition succeeds strictly when $M \ge \lfloor N/2 \rfloor + 1$ instances grant the lease AND `validityTime = TTL - elapsed - clockDrift > 0`.
  2. **Atomic Ownership Release (Lua Compare-And-Delete):** `Release()` executes atomic compare-and-delete verifying `GET(key) == ownerToken` so an expired lease holder can *never* delete a succeeding healthy worker's lock.
  3. **Watchdog Auto-Renewal + Monotonic `FencingToken`:** Long settlements extend active leases cleanly (`WithLockAutoRenew`), while every quorum acquisition emits a strictly increasing `FencingToken` passed into storage checks so Kleppmann zombie workers waking after TTL expiry are blocked permanently.
- **Explicit Division of Labor (`Redlock` vs. `OCC`):** Redlock prevents **contention storms & SQL connection exhaustion** across parallel workers; it is *never* trusted alone as final financial correctness without storage-layer OCC underneath!

---

### Decision `D3` — Optimistic Concurrency Control + Full-Jitter Retry Policy (`Days 09, 31 & 34`)
- **Decision:** Core account debits and credits execute conditional compare-and-swap ledger updates (`WHERE id = $account AND version = $expected AND balance_cents >= $amount`) wrapped in `occ.ExecuteWithRetry(...)` (`internal/occ/retry.go`):
  1. **Conflict Detection:** Stale versions (`0` rows affected $\to$ `ErrOptimisticLockConflict`) and PostgreSQL MVCC driver conflicts (`SQLSTATE 40001` / `40P01`) trigger automatic retries.
  2. **State Refresh & Domain Abort:** Each retry re-reads fresh ledger state and `version` before recomputing invariants; non-transient domain errors (`ErrInsufficientFunds`, duplicate transaction, `context.Canceled`) **abort immediately on attempt #1** without retrying.
  3. **Exponential Backoff With Full Random Jitter:** Sleep follows `rand(0, min(MaxBackoff, BaseBackoff * 2^(attempt-1)))`, preventing synchronized retry thundering herds under 32–100 worker collisions (`Sum(Debits) == Sum(Credits)` mathematically conserved under `100` concurrent overdraft attacks).

---

### Decision `D4` — Lock-Guarded Gateway HTTP Idempotency State Machine (`Days 06, 34 & 37`)
- **Decision:** Every client payment carries an `Idempotency-Key` guarded inside `InMemoryIdempotencyStore` / SQL `idempotency_keys` via strict mutually-exclusive transitions under `s.mu.Lock()`:
  - **Initial Claim:** Absent keys insert `StatusInProgress` atomically before releasing the mutex.
  - **Concurrent In-Flight Rejection:** Overlapping stampede callers seeing `StatusInProgress` receive deterministic **`409 Conflict`** without triggering duplicate ledger writes.
  - **Atomic Failed Reclaim & Shallow-Copy Reads (`Day 34 & Day 37 RACE-D37-01`):** Only **one** concurrent caller transitions `StatusFailed -> StatusInProgress` inside the lock (`99` peers get `409 Conflict`), and every `LockOrGet` / lookup returns an immutable **value copy (`copyRec := *existing`)** rather than leaking shared map pointers outside the mutex!

---

### Decision `D5` — Three-State Circuit Breaker Guarding Downstream Scoring Calls (`Day 32`)
- **Decision:** Calls toward external fraud scoring (`Phase 4 ONNX inference`) and bank partner rails execute inside `resilience.CircuitBreaker` implementing Martin Fowler's deterministic 3-state FSM (`StateClosed`, `StateOpen`, `StateHalfOpen`):
  1. **`CLOSED` $\to$ `OPEN`:** Trips immediately when consecutive failures (`>= ConsecutiveFailuresThreshold`), sliding-window failure ratio (`>= FailureRateThreshold`), OR slow-call SLA breaches (`> SlowCallThreshold`) exceed configured bounds.
  2. **`OPEN` $\to$ Fail-Fast Protection:** Rejects requests in nanoseconds (`ErrCircuitOpen`) without opening network sockets — protecting Gateway worker pools from cascading timeouts while allowing downstream ML pods to recover.
  3. **`OPEN` $\to$ `HALF_OPEN` $\to$ (`CLOSED` | `OPEN`):** After `CooldownTimeout` expires, strictly `HalfOpenMaxProbes` canary requests test dependency health (`ErrHalfOpenProbeLimitReached` guards probe stampedes). Probe success resets counters to `CLOSED`; any probe error or SLA breach trips directly back to `OPEN`.
  4. **Zero-I/O-Under-Lock Invariant:** Internal mutex `mu` protects ONLY nanosecond state transitions and counters — user callback `fn(ctx)` ALWAYS runs **outside `mu.Lock()`** so slow sockets never block sibling state checks or telemetry snapshots!

---

### Decision `D6` — Streaming Memory Isolation, Outbox Recovery & Graceful Shutdown (`Days 36 & 37`)
- **Decision:** Mid-transaction container kills (`SIGKILL` chaos recovery on Day 36) and Delve race audits (`Day 37`) established three non-negotiable Go concurrency hygiene rules:
  1. **Anti-Aliasing Defensive Copy (`RACE-D37-02`):** `MockProducer.Publish` copies caller `payload` bytes (`append([]byte(nil), payload...)`) so caller buffer reuse never mutates queued Kafka messages concurrently.
  2. **Deterministic Idempotent Teardown (`RACE-D37-03/04`):** `OutboxRelay` shutdown uses buffered signal channels protected by `sync.Once`, and Kafka/consumer `Close()` handles concurrent double-close cleanly without closing a channel twice (`panic: close of closed channel`).
  3. **Atomic Outbox Crash Survival:** Database balance mutations + outbox event inserts share a single ACID transaction so un-published payments survive sudden pod termination and replay cleanly on restart with `0` duplicate settlements.

---

### Decision `D7` — Full-Suite `-race` Execution & Dual-OS `//go:build race` Tagging (`Day 38`)
- **Decision:** Every concurrency invariant must survive real 64-bit dynamic ThreadSanitizer (`go test -race`) with **zero** memory races across all `41` packages and `100` parallel barrier tests (`TestDay38_*`):
  - Because `-race` injects `3x–5x` shadow-memory checks, timing-sensitive throughput benchmarks (`>= 5,000 msgs/sec` SLA) are isolated via `//go:build race` (`race_enabled_flag_true.go` / `false.go`) rather than weakening production SLA gates — proving **both** `10,775 req/sec` native speed AND `0` data races under `-race`!

---

### Decision `D8` — Loopback-Isolated `net/http/pprof` & Empirical Bottleneck Discipline (`Day 39` / `ADR-0014`)
- **Decision:** Live runtime profiling endpoints (`/debug/pprof/*`) execute strictly on dedicated opt-in loopback multiplexers (`NewPprofMux()` via `NOVARIS_PPROF_ADDR`, `NewSettlementPprofMux()` via `-pprof`), NEVER mounted on public `:8080` ingress (`404 Not Found` enforced automatically in `TestDay39_PprofDiagnosticsMasterSuite`).
- **Pre-Tuning Measurement Mandate:** Optimization in Phase 4+ targets ONLY empirically verified bottlenecks logged in [`ADR-0014`](./adr/0014-pprof-cpu-memory-bottlenecks-and-findings.md) (`GW-B1` `loggingMiddleware` `63.17%` cum CPU, `GW-B2` `JWTMiddleware` `31.70%` objects, `STL-B1` `Redlock.WithLockAutoRenew` `2.45M` timer/context objects) and MUST pass before/after `pprof -diff_base` plus full `-race` tests.

---

## 4. Alternatives Considered & Why Rejected

| Considered Design Alternative | Layer | Why Rejected in NOVARIS Architecture |
| :--- | :--- | :--- |
| **Pessimistic SQL `SELECT ... FOR UPDATE` Everywhere** | Settlement Ledger | Holds database row locks across cross-service calls/retries, causing thread/connection pool starvation and distributed lock deadlocks (`ADR-0001`). Superseded by **D2 (`Redlock`) + D3 (`OCC`)**. |
| **Redlock Alone (Without Storage OCC Version Check)** | Mutual Exclusion | Vulnerable to **Kleppmann Zombie pauses**: a worker halted by GC past TTL would overwrite newer commits silently if PostgreSQL lacked `WHERE version = $expected` (`D3`). |
| **OCC Alone (Without Redis Redlock Serialization)** | Contention Control | Maintains correctness cleanly, *but* causes excessive retry spin storms on hot merchant wallets under `10x–100x` burst spikes (`D2` absorbs contention in RAM before DB!). |
| **Single-Instance Redis `SET NX` Lock** | Distributed Lock | Violates safety during Master $\to$ Async Replica failover when un-replicated keys disappear on promotion (`D2` multi-node quorum required). |
| **Synchronous Direct-Blocking Calls to Fraud ML Without Circuit Breaker** | Gateway / Enricher | Slow fraud inference hangs every incoming HTTP worker goroutine (`Goroutine exhaustion`) until all merchants experience `504` outage (`D5` fails fast in nanoseconds + falls back to `AP`). |
| **Uniform Global `CP` or Global `AP` Policy** | System-Wide | Uniform `AP` causes financial overdrafts (`Double-Spend`); uniform `CP` turns an auxiliary Redis feature timeout into global checkout downtime (`D1`). |
| **Mounting `_ "net/http/pprof"` on Global `http.DefaultServeMux`** | Observability | Risks leaking raw heap credentials/tokens if exposed on public `:8080` ingress (`D8` isolates loopback `/debug/pprof/*`). |

---

## 5. Consequences (Positive Trade-Offs, Negative Costs & Mitigations)

### Positive Consequences
1. **Mathematical Conservation Proven Under Hostile Stress:** Simultaneous 100x overdraft attacks, mid-transaction `SIGKILL` container crashes, Redlock TTL stalls, and 100 parallel `-race` suites execute with **`0` negative balances**, **`Sum(Debits) == Sum(Credits)`**, and **`0` data races**.
2. **Elimination of Tribal Knowledge:** Every subsystem boundary documents *why* its lock, timeout, state machine, or CAP tier exists before Phase 4 Fraud ML services integrate on Days 43–56.
3. **Machine-Enforced Documentation:** `internal/concurrency/adr002.go` and `cmd/verifyadr` continuously verify that ADR-002's invariants stay synchronized with real source code.

### Negative Trade-Offs & Accepted Costs
1. **Higher Per-Transaction Allocation Overhead (`STL-B1` in `ADR-0014`):** Multi-node Redlock fan-out + `WithLockAutoRenew` watchdog creates `~9–12` `context.WithDeadlineCause` / `time.newTimer` objects per settlement (`56.37%` of worker `alloc_space` measured on Day 39).
   - *Mitigation:* Accepted during Phase 3 correctness hardening; documented in `ADR-0014` for targeted fast-path timer reuse in Phase 4 without weakening quorum/fencing invariants.
2. **Transient Rejections Under Network Partition (`CP` Tier):** If `< 3/5` Redlock masters or Kafka KRaft quorum are unreachable, affected writes fail cleanly (`ErrLockAcquisitionFailed`) instead of queuing unboundedly or compromising balance safety.
   - *Mitigation:* Idempotent HTTP retries + Dead-Letter Queue (`DLQ`) replay pipelines recover gracefully once quorum heals.

---

## 6. Compliance & Formal Concurrency Invariants Verified

1. **Invariant `INV-D40-1` (Mutual Exclusion Safety):** $|\text{ActiveHolders}(\text{account})| \le 1$ inside Redlock validity window + monotonic `FencingToken` guard blocking expired zombies.
2. **Invariant `INV-D40-2` (Monetary Conservation):** $\sum \text{Debits} \equiv \sum \text{Credits}$ AND `balance_cents >= 0` enforced atomically at Postgres OCC layer across retries (`Sum(Balances) == Constant`).
3. **Invariant `INV-D40-3` (Exact Once Settlement Execution):** Concurrent `Idempotency-Key` claims permit strictly `<= 1` active `StatusInProgress` transition cleanly returning shallow copies outside lock scope.
4. **Invariant `INV-D40-4` (Bounded Failure Blast Radius):** Circuit Breaker opens deterministically on threshold breach and caps recovery stampedes via `HalfOpenMaxProbes`.
5. **Invariant `INV-D40-5` (Zero Unsynchronized Shared Mutation):** Full 41-package multi-module codebase verified clean under 64-bit `-race` ThreadSanitizer (`0` data races).

---

## 7. Spaced Recall Synthesis (`Post-Day 40 Curriculum Gate: Days 29–32`)

1. **Circuit Breaker 3 States & Transitions (From First Principles):**
   - **`CLOSED`** (normal flow; monitors failure count/rate & slow calls) $\xrightarrow{\text{Failures } \ge \text{ Threshold OR SlowCalls } \ge \text{ SLA}}$ **`OPEN`** (instant `ErrCircuitOpen` fail-fast; zero remote calls) $\xrightarrow{\text{CooldownTimeout Elapsed}}$ **`HALF_OPEN`** (strictly `HalfOpenMaxProbes` canary probes allowed) $\xrightarrow{\text{All Probes Pass}}$ **`CLOSED`** *(OR $\xrightarrow{\text{Any Probe Fails}}$ **`OPEN`** with reset cooldown)*.
2. **Concrete CAP Mapping Inside NOVARIS:**
   - During a network partition (`P`), `PostgreSQL Ledger` + `5-Node Redlock` + `Kafka KRaft` choose **`CP`** (`refuse split writes to make double-spending impossible`), whereas `Redis Online Feature Store` + `Gateway Rate Limiter` choose **`AP`** (`serve safe fallback features / fast local buckets so healthy checkouts never freeze`).

---

## 8. References & Cross-Linked Codebase Artifacts

* Nygard, M. (2011). *Documenting Architecture Decisions* (`adr.github.io`).
* Kleppmann, M. (2016). *How to do distributed locking* (Fencing Tokens & GC STW Pauses).
* Fowler, M. (2014). *CircuitBreaker* State Machine Pattern.
* Brewer, E. / Abadi, D. *CAP Theorem & PACELC Classifications*.
* NOVARIS Vault Predecessors: [`ADR-0001`](./adr/0001-optimistic-concurrency-control-for-payment-settlement.md), [`ADR-0002`](./adr/0002-five-layer-defense-in-depth-gateway-pipeline.md), [`ADR-0012`](./adr/0012-cap-theorem-pacelc-and-concurrency-safety-model.md), [`ADR-0013`](./adr/0013-week5-concurrency-safety-review-and-findings.md), [`ADR-0014`](./adr/0014-pprof-cpu-memory-bottlenecks-and-findings.md), and sequential twin [`ADR-0015`](./adr/0015-concurrency-design-decisions-adr002.md).
* Automated Parity Verifier: [`services/gateway/internal/concurrency/adr002.go`](../services/gateway/internal/concurrency/adr002.go) & [`services/gateway/cmd/verifyadr/main.go`](../services/gateway/cmd/verifyadr/main.go).
