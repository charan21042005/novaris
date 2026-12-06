# ADR-0015 (ADR-002): Distributed Concurrency Design Decisions & Phase 3 Safety Invariants

**Date:** 2026-12-06  
**Status:** Accepted  
**Curriculum Mapping:** `Phase 3, Week 6, Day 40 (Documentation / ADR Writing)` — **Canonical Publication Twin:** [`docs/ADR-002-concurrency-design-decisions.md`](../ADR-002-concurrency-design-decisions.md)  
**Outcome Certified:** **`ADR-002 published.`** (`DAY_40_ADR_CERTIFIED`)

---

## 1. Context

Across Days 29–39 of Phase 3 (`Concurrency Safety`), NOVARIS hardened every distributed boundary across its Gateway HTTP pipeline, Redlock coordination layer, PostgreSQL MVCC Optimistic Concurrency Control (`OCC`) settlement engine, Martin Fowler 3-state Circuit Breaker, Outbox/Kafka streaming spine, `100` parallel `-race` unit tests, and `go tool pprof` telemetry. Per **Day 40 (`ADR writing`)**, this vault entry indexes and preserves the canonical concurrency design specification ([`docs/ADR-002-concurrency-design-decisions.md`](../ADR-002-concurrency-design-decisions.md)) cleanly within `docs/adr/`.

---

## 2. Decision Summary (`D1`–`D8`)

1. **`D1` — Subsystem-Scoped CAP & PACELC Partitioning:** [`services/gateway/internal/concurrency/theory.go`](../../services/gateway/internal/concurrency/theory.go) (`CP` / `PC/EC` on Ledger, 5-Node Redlock Quorum & Kafka KRaft vs. `AP` / `PA/EL` on Online Feature Enricher & Token-Bucket Limiter).
2. **`D2` — Multi-Node Redlock + Lease Renewal + Monotonic Fencing Tokens:** [`services/gateway/internal/redis/redlock.go`](../../services/gateway/internal/redis/redlock.go) (`N=3/5`, $\lfloor N/2 \rfloor + 1$ majority quorum, atomic Lua Compare-And-Delete release, `WithLockAutoRenew`, and strictly increasing `FencingToken`).
3. **`D3` — Optimistic Concurrency Control + Full-Jitter Retry Policy:** [`services/gateway/internal/occ/retry.go`](../../services/gateway/internal/occ/retry.go) (`WHERE version = $old AND balance >= $amt`, SQLSTATE `40001`/`40P01` handling, immediate fail-fast on domain errors, and full random jitter preventing retry herds).
4. **`D4` — Lock-Guarded Gateway HTTP Idempotency State Machine:** [`services/gateway/idempotency.go`](../../services/gateway/idempotency.go) (atomic `StatusFailed -> StatusInProgress` reclaim + immutable value-copy returns eliminating post-unlock aliasing races).
5. **`D5` — Three-State Circuit Breaker (`CLOSED -> OPEN -> HALF_OPEN`):** [`services/gateway/internal/resilience/circuit_breaker.go`](../../services/gateway/internal/resilience/circuit_breaker.go) (lock-free remote invocation outside `mu`, dual count/percentage + slow-call trips, and `HalfOpenMaxProbes` stampede cap).
6. **`D6` — Streaming Memory Safety, Outbox Crash Survival & Shutdown Hygiene:** [`services/gateway/internal/settlement/worker.go`](../../services/gateway/internal/settlement/worker.go) (defensive payload cloning `RACE-D37-02`, buffered idempotent shutdown signals `RACE-D37-03/04`, atomic DB+Outbox recovery).
7. **`D7` — Full Multi-Module `-race` Verification & `//go:build race` Tagging:** [`services/gateway/cmd/verifytests/main.go`](../../services/gateway/cmd/verifytests/main.go) (`100` `t.Parallel()` tests + all `41` NOVARIS packages passing 64-bit `-race` while preserving native `>= 5,000 msgs/sec` SLAs).
8. **`D8` — Loopback-Only `net/http/pprof` & Empirical Tuning (`ADR-0014`):** [`services/gateway/pprof.go`](../../services/gateway/pprof.go) + [`docs/adr/0014-pprof-cpu-memory-bottlenecks-and-findings.md`](./0014-pprof-cpu-memory-bottlenecks-and-findings.md) (`404` public ingress vs loopback diagnostics; `-diff_base` + `-race` gate before Phase 4 optimization).

---

## 3. Alternatives Considered & Consequences

* Rejected single-mechanism designs (`Pessimistic SQL Locks Everywhere`, `Redlock Without OCC`, `OCC Without Redlock`, `Single-Node Redis SET NX`, `Unbounded Downstream Calls Without Breaker`, `Public /debug/pprof/`).
* Accepted documented trade-off: Redlock watchdog + per-node timer objects generate `~56.37%` of Settlement `alloc_space` (`STL-B1` in `ADR-0014`) in exchange for deterministic distributed exclusion prior to targeted Phase 4 pooling optimization.
* Complete long-form analysis, formal invariants, and Days 29–32 Spaced Recall Q&As reside permanently in [`docs/ADR-002-concurrency-design-decisions.md`](../ADR-002-concurrency-design-decisions.md) and are programmatically validated by [`services/gateway/cmd/verifyadr`](../../services/gateway/cmd/verifyadr).
