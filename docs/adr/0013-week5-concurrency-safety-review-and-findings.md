# ADR-0013: Week 5 Concurrency Safety Review, CAP/Redlock/OCC/Breaker Synthesis & Documented Findings

**Date:** 2026-12-04  
**Status:** Accepted  
**Phase / Milestone:** Phase 3 — Concurrency Safety (`Day 35: Buffer & Review — Week 5 Concurrency Review`)  
**Authors:** NOVARIS Core Engineering  
**Curriculum Mapping:** `Phase 3, Week 5, Day 35` — *Review: CAP theorem, Redlock edge cases, OCC retries, circuit breaker states + Spaced Recall (Days 19–23 Redis fundamentals & Redlock) + Do: Re-run Days 29–34 verification steps*  
**Outcome Certified:** **`Concurrency findings documented`** (`WEEK_5_CONCURRENCY_CERTIFIED`)

---

## 1. Context & Purpose of the Week 5 Concurrency Review

Across **Days 29 through 34 (`Week 5` of the 84-Day NOVARIS Curriculum)**, we systematically hardened NOVARIS against every class of concurrent corruption, lock failure, split-brain write, cascading downstream hang, and malicious double-spend attack before entering **Week 6 (`Days 36–42`: Chaos Container Kills, Race Debugging, 100 Concurrent `-race` Tests, and `pprof` Flame-Graph Profiling)**.

Day 35 serves two critical Principal Engineering mandates:
1. **Conscious Recall & First-Principles Architecture Clarity:** Ensuring every engineer can explain *without notes* why NOVARIS split its CAP choices (`CP` vs `AP`), why a single Redis lock fails quorum safety, what happens when a Redlock lease expires mid-stall, and why **Redlock's job** and **OCC's job** are fundamentally orthogonal layers.
2. **Written Concurrency Findings & Empirical Verification Gate:** Documenting the concrete defects uncovered *by* our Week 5 adversarial and load testing tools, proving every defense holds end-to-end as a cohesive whole (`cmd/week5audit` + `week5_day35_test.go`), and re-executing Days 29–34 verification steps cleanly.

---

## 2. Curriculum Spaced Recall & Core Architectural Clarity

### 2.1 From Memory — The CAP Theorem Trade-Off NOVARIS Made (`Without Notes`)
> *"If a network partition (`P`) cuts cluster nodes in half, a distributed store must choose between Linearizable Consistency (`C`) and Total Availability (`A`). During normal healthy runs (`Else`), PACELC asks whether to optimize Latency (`L`) or Consistency (`C`)."*

NOVARIS intentionally refuses a single rigid global mode and assigns per-subsystem guarantees (`services/gateway/internal/concurrency/theory.go`):
* **`CP` (`PC/EC`) on Financial Truth & Mutual Exclusion:**
  1. **PostgreSQL Double-Entry Ledger + OCC (`pg-core-ledger`):** Refuses split/stale writes (`ErrOCCConflict` / `ErrInsufficientFunds`). Accepting stale writes across a partition directly creates double-spent money (`Balance < 0`).
  2. **5-Node Redis Redlock Quorum (`redis-redlock-quorum`):** Requires strict majority $\lfloor N/2 \rfloor + 1 = 3$ instances (`ErrLockAcquisitionFailed` on `2/5` minority split).
  3. **Apache Kafka KRaft Spine (`kafka-kraft-event-spine`):** Majority quorum + `min.insync.replicas` rejects un-replicated minority writes to prevent split-brain transaction stream forks.
* **`AP` (`PA/EL`) on Auxiliary Speed & Safety Shielding:**
  1. **Redis Online Feature Store + `FeatureEnricher` (`redis-online-feature-store`):** On Redis partition/timeout (`>10ms`), degrades gracefully with deterministic safe baseline features (`FallbackUsed=true`) so checkout never halts.
  2. **Gateway Token-Bucket Rate Limiter (`gateway-token-bucket-limiter`):** Enforces $O(1)$ per-pod RAM token buckets without blocking payments waiting on cross-AZ quota synchronization.

### 2.2 Explain — Redlock's Job vs. OCC's Job (`They Solve Different Problems`)

| Dimension | Distributed Locking (`Redis Redlock` — Days 23 & 30) | Optimistic Concurrency Control (`Postgres OCC` — Days 09 & 31) |
| :--- | :--- | :--- |
| **Layer Where It Runs** | Distributed Coordinator in RAM (`services/gateway/internal/redis/redlock.go`) **before** ledger writes execute | Storage Engine Durability Guard (`internal/occ/retry.go` & PostgreSQL `WHERE version = $old`) **at commit time** |
| **Primary Job** | **Mutual Exclusion & Contention Serialization** — turns 100 overlapping settlement workers targeting the same wallet into orderly 1-at-a-time execution turns so SQL pools do not thrash | **Atomic Data Integrity & Stale-Write Rejection** — ensures no commit can EVER overwrite a modified balance or spend stale funds (`ErrOCCConflict` triggers safe auto-retry) |
| **Failure Mode If Removed Alone** | **Retry Stampedes & Lock/Pool Exhaustion** — 100 parallel hot-wallet workers hammer PostgreSQL simultaneously causing massive `ErrOCCConflict` storms (`Lost-Update` when unprotected) | **Silent Split-Brain Corruption (Kleppmann Zombie)** — a Redlock worker paused by Stop-The-World GC past its `2s` TTL wakes up after a healthy worker already committed and silently overwrites `$80 -> -$60`! |
| **How They Pair Together** | Issues monotonically increasing `FencingToken` (`1, 2, 3...`), auto-renews heartbeats (`Watchdog`), and safely unlocks via Lua Compare-And-Delete | Validates both `version == expectedVer` AND `fencingToken >= highestSeenToken` (`ErrStaleFencingToken`), automatically retrying transient conflicts cleanly via exponential backoff + jitter |

### 2.3 Spaced Recall (Days 19–23) — Why Single Redis Fails Quorum & Expired TTL Mechanics
1. **Why Single Redis Isn't Enough:** In a single Master -> Async Replica Redis deployment, Master acquires `SET account:123:mutex token NX PX 2000`, responds `OK` to Worker A, then crashes **before** replicating `token` asynchronously to Replica. Replica is promoted to Master without the key and immediately grants the *exact same lock* to Worker B — shattering mutual exclusion! Redlock eliminates single-node spoofing by requiring acquisition across $\lfloor N/2 \rfloor + 1$ independent instances within `(TTL - clockDrift)` net validity window.
2. **What Happens If a Lock Is Held Past Its TTL:** When Worker 1 stalls in a GC pause longer than `TTL`, Redis automatically evicts `account:123:mutex`. Healthy Worker 2 acquires a new lease carrying `FencingToken = 2` (`> 1`). When Zombie Worker 1 resumes:
   * Its delayed commit carrying stale `FencingToken = 1` is **blocked cold** by `ErrStaleFencingToken`.
   * Its delayed `Release()` runs Redlock's atomic Lua Compare-And-Delete (`GET == token ? DEL : 0`), which refuses to delete Worker 2's active mutex (`zombie` cannot unlock healthy owner!).

---

## 3. Documented Concurrency Findings From Week 5 (`Days 29–34`)

Hardening Week 5 uncovered **three subtle production-grade concurrency/resilience findings** that pure happy-path tests completely missed — all three were fixed and regression-locked cleanly:

| ID | Discovery Context | Subtle Bug / Edge Condition Found | Root Architectural Remediation | Verification Proof |
| :-: | :--- | :--- | :--- | :--- |
| **`FIND-W5-01`** | **Day 33 Live Grafana `k6` Against Real Compiled Gateway** | `pg.Connect` fallback in `services/gateway/main.go` left a non-nil `*sql.DB` handle after dial timeout when local Postgres wasn't running, causing live `POST /v1/payments` to throw `500` instead of cleanly falling back to event-driven / in-memory store. | Verified connectivity cleanly with `db.PingContext` on startup and explicitly zeroed `db = nil` upon unreachable startup ping so degraded dev/container boots serve gracefully. | Live `k6 v1.8.3` `stress` baseline (`9,195` HTTP calls, `459.6 req/s`, `P95=1.358 ms`, `0` `5xx`). |
| **`FIND-W5-02`** | **Day 34 Concurrent Failed-Key Recovery Audit (`idempotency.go`)** | In `InMemoryIdempotencyStore.LockOrGet`, when an initial request transitioned to `StatusFailed` and `25` retries arrived simultaneously, ALL `25` read `StatusFailed` cleanly and re-entered `paymentsHandler` concurrently! Additionally, returning raw map `*IdempotencyRecord` pointers risked data races outside `s.mu.Unlock()`. | Atomically transitioned `StatusFailed -> StatusInProgress` inside `s.mu.Lock()` so strictly `1` caller re-claims execution while `24` receive `409 Conflict`; changed all return paths to shallow copies (`copyRec := *existing`). | `Subtest1_HTTPIdempotencyStampede_AndFailedReclaimBlocked` (`40` key storm `settled=1, 409=39`; `25` failed re-claim `executed=1`). |
| **`FIND-W5-03`** | **Day 30–34 Deterministic Mock Clock Parity (`FastForward` vs `time.Sleep`)** | Under tight unit/red-team tests, calling OS `time.Sleep(3s)` against virtual-clock Redis mocks did not expire leases AND bloated test times with scheduler nondeterminism, while `close(startGate)` nanosecond barriers exposed true collision paths missed by staggered loops. | Standardized virtual-clock TTL advancement (`m.FastForward`) in Redlock/Breaker harnesses AND `close(startGate)` goroutine synchronization across all race/adversarial tests. | `TestDay30_RedlockRefinementMasterSuite` + `TestDay32_CircuitBreakerMasterSuite` + `TestAdversarial_AllCoreDoubleSpendVectorsBlocked`. |

---

## 4. Week 5 Consolidated Subsystem Verification Scorecard (`Days 29–35`)

| Day | Subsystem Hardened | Official Certifier & Master Suite | Key Verified Metrics / Invariants |
| :-: | :--- | :--- | :--- |
| **29** | **CAP Theorem & Races** | `cmd/verifycap`, `internal/concurrency`, `TestDay29` | `5` subsystems (`3 CP`, `2 AP`), minority partition refused (`0` drift), `FeatureEnricher` AP fallback (`FallbackUsed=true`) |
| **30** | **Redlock Crash & Expiry** | `cmd/verifyredlock_d30`, `internal/redis`, `TestDay30` | `Watchdog` auto-renewal across `4.2x TTL`, Lua stale release safety, quorum failover preservation |
| **31** | **OCC Retry-On-Conflict** | `cmd/verifyocc`, `internal/occ`, `TestDay31` | Exponential backoff + jitter resolves `32`-worker hot-wallet conflicts (`100%` data conservation, `Sum(Debits) == Sum(Credits)`) |
| **32** | **Circuit Breaker FSM** | `cmd/verifybreaker`, `internal/resilience`, `TestDay32` | `Closed -> Open -> HalfOpen -> Closed`, slow-call `>8ms` SLA trip, `0` leaked RPCs while `Open`, `AP` fraud fallback |
| **33** | **Load Baseline Setup** | `cmd/verifybaseline`, `internal/loadbaseline`, `k6_baseline_latest.json` | Live `k6 v1.8.3` `baseline` `174.37 req/s (P95=1.539ms)` & `stress` `459.64 req/s (P95=1.358ms)`, `+60%` drift gate active |
| **34** | **Adversarial Red-Team** | `cmd/verifyadversarial`, `internal/adversarial`, `k6_adversarial_latest.json` | `100` overdraft + `64` split + zombie fencing + `781` live `k6` attacks -> **`0` double-spend breaches**, `472.8 ns/op` reject |
| **35** | **Week 5 Review & Audit** | **`cmd/week5audit` (`6/6`)**, **`TestDay35_Week5ConcurrencyReviewMasterSuite`** | Unified end-to-end verification + `ADR-0013` documenting CAP, Redlock vs OCC, TTL expiry & findings cleanly |

---

## 5. Decision & Sign-Off Readiness for Week 6 (`Day 36 Chaos Engineering`)

We formally **Accept and Certify Week 5 (`Concurrency Safety — Days 29–35`)**:
1. Every theoretical decision (`CP` Ledger/Redlock/Kafka vs `AP` Feature Store/Rate Limiter) is enforced programmatically in Go and validated against network partition & fault-injection suites.
2. Live Grafana `k6 v1.8.3` performance baselines and adversarial attack certificates are persisted cleanly inside `loadtests/baselines/` for automated regression comparison during **Week 6 (`Days 36–42`: Container Kill Chaos, Delve Debugging, 100 `-race` Tests, and `go tool pprof`)**.
3. NOVARIS enters **Day 36 (`Chaos Engineering Intro`)** with **`Double-spend impossible under load`** and **`Concurrency findings documented`** verified across every module.
