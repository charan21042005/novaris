# ADR-0014: Go `pprof` CPU & Memory Profiling Bottlenecks & Optimization Blueprint (`Day 39`)

**Date:** 2026-12-06  
**Status:** Accepted  
**Phase / Milestone:** Phase 3 — Concurrency Safety (`Day 39: Performance Profiling — Go pprof Basics`)  
**Authors:** NOVARIS Core Engineering  
**Curriculum Mapping:** `Phase 3, Week 6, Day 39` — *Objective: Go's pprof — find out where time is actually going, not where you assume it's going + Lab L2: Profile CPU & memory of gateway and settlement worker + Lab L3: Confirm bottlenecks are identified and written down*  
**Outcome Certified:** **`Bottlenecks identified and logged.`** (`DAY_39_PPROF_CERTIFIED`)

---

## 1. Context & Empirically Captured Benchmarks

Before modifying any performance path blindly, NOVARIS executed controlled multi-second `go test -cpuprofile -memprofile` runs on BOTH core services alongside programmatic `runtime/pprof` sampling (`services/gateway/internal/profiler` + `services/gateway/pprof_day39_test.go`):

* **API Gateway (`BenchmarkDay39_GatewayFullPipelineProfile-16`):**
  * Measured throughput/footprint: **`80,935` ops (`42,152 ns/op`, `16,924 B/op`, `141 allocs/op`)** over `3.42s` (`4.48s` total CPU samples, `1,382.64 MB` cumulative `alloc_space` across `11,631,222` objects).
* **Settlement Consumer Worker (`BenchmarkDay39_SettlementWorkerProfile-16`):**
  * Measured throughput/footprint: **`66,488` ops (`50,236 ns/op`, `10,659 B/op`, `139 allocs/op`)** over `3.34s` (`3.65s` total CPU samples, `714.86 MB` cumulative `alloc_space` across `9,142,057` objects).

---

## 2. Empirical Bottlenecks Identified by `go tool pprof`

### 2.1 API Gateway (`novaris-gateway`) Top Bottlenecks (`go tool pprof -top -cum`)

| Rank | Symbol / Hot Path | Empirical `pprof` Metric | Root Architectural Cause | Recommended Engineering Optimization |
| :---: | :--- | :--- | :--- | :--- |
| **`GW-B1`** | **`loggingMiddleware -> log.Printf -> os.(*File).Write -> runtime.cgocall`** | **`63.17%` cum CPU (`2.83s / 4.48s`), `26.56%–27.23%` flat syscalls (`1.22s`)** | Every HTTP call acquires `log.Logger` mutex and executes blocking OS stdout writes synchronously before returning. | Replace stdlib `log.Printf` in hot middleware with buffered/sampled structured async logging (`slog`/ring buffer) or access-log toggle at peak TPS. |
| **`GW-B2`** | **`JWTMiddleware -> jwt/v5.(*Parser).ParseUnverified`** | **`34.38%` cum CPU (`1.54s`), `31.70%` cum objects (`3,686,702` allocs)** | Each request splits dot-separated JWT segments (`strings.genSplit`: `731,851` allocs), base64-decodes JSON (`315,100` allocs), and parses `RegisteredClaims` on heap. | Cache short-TTL validated token digests (`LRU/arc` keyed by SHA-256 token hash) & reuse pre-configured `jwt.Parser`. |
| **`GW-B3`** | **`HMACMiddleware -> hmac.New -> sha256.New` & `hex.EncodeToString`** | **`35.51%` cum alloc_space (`490.97 MB`), `2.23%` cum CPU in `hmac.New`** | Allocates a fresh HMAC-SHA256 closure + hex string + canonical payload buffer (`[]byte`) per HTTP request. | Pool HMAC hashers via `sync.Pool` (calling `.Reset()`) and write canonical `<ts>.<body>` directly via `mac.Write` without allocating concatenated buffers! |
| **`GW-B4`** | **`RateLimitMiddleware` + `VelocityTracker.computeSnapshot`** | **`37.72%` cum alloc_space (`521.48 MB`), `11.25%` cum objects (`1,309,070` allocs)** | Synchronous `MIMEHeader.Set` string formatting + sorting/scanning sliding-window velocity scores inline per request. | Reuse pre-formatted limit headers and update velocity counters asynchronously via buffered worker channel (`Phase 4` batch path). |
| **`GW-B5`** | **`encoding/json.Unmarshal` / `json.Marshal`** | **`23.96%` cum objects (`2,787,220` allocs), `15.96%` in `literalStore`** | Reflection-based `encoding/json` validates & allocates map/struct fields on every request/event cycle. | Pre-allocate `bytes.Buffer` via `sync.Pool`, avoid intermediate `map[string]interface{}`, or evaluate `encoding/json/v2` streaming decoders. |

### 2.2 Settlement Consumer Worker (`novaris-settlement-worker`) Top Bottlenecks

| Rank | Symbol / Hot Path | Empirical `pprof` Metric | Root Architectural Cause | Recommended Engineering Optimization |
| :---: | :--- | :--- | :--- | :--- |
| **`STL-B1`** | **`AccountMutex.ExecuteGuardedSettlementWithLock -> Redlock.WithLockAutoRenew`** | **`33.70%` cum CPU (`1.23s`), `56.37%` cum alloc_space (`402.97 MB`)** | Per-node fan-out creates per-request `context.WithDeadlineCause` (**`1,729,764` objects = `18.92%` flat / `26.30%` cum**) + `time.newTimer` (**`725,653` objects = `7.94%`**) + child goroutine scheduling (`semawakeup` `6.85%`, `runqgrab` `5.48%`). | Reuse worker-level reusable timers (`Reset`), acquire fast sequential/pooled context timeouts for local mock clusters, and skip spawning watchdog goroutines for sub-`50ms` operations (`WithLock` fast path). |
| **`STL-B2`** | **`encoding/json.Unmarshal` (`checkValid` + `unquoteBytes` + `literalStore`)** | **`22.47%` cum CPU (`0.82s`), `16.05%` cum objects (`1,467,337` allocs)** | Reflection decoding of every `TransactionInitiatedEvent` + RFC3339 `time.Time.MarshalJSON` (`229,386` allocs) inside settlement worker loop. | Transmit integer Unix nanoseconds (`int64`) or adopt schema-generated codecs (`Protobuf` in Phase 4+) instead of string JSON reflection timestamps. |
| **`STL-B3`** | **`MockProducer.Publish` + `MockLedgerRepository.ExecuteSettlement`** | **`18.11%` cum alloc_space (`129.44 MB`) & `11.33%` (`81.00 MB`), `uuid.New` `764,609` allocs** | Deep cloning (`append([]byte(nil), payload...)` safety invariant) + OS `crypto/rand` UUID generation per settled journal leg (`DEBIT`/`CREDIT`). | Keep defensive slice cloning (required by Day 37 `RACE-D37-02`!), while batching OS entropy reads (`uuid.EnableRandPool()`) to slash `crypto/rand` syscalls in high-TPS loops! |

---

## 3. Isolated `net/http/pprof` Architecture Decision

We deliberately mount `/debug/pprof/*` ONLY inside isolated localhost listeners (`services/gateway/pprof.go` `NewPprofMux()` via `NOVARIS_PPROF_ADDR`, and `services/settlement/pprof.go` `NewSettlementPprofMux()` via `-pprof` / `NOVARIS_SETTLEMENT_PPROF_ADDR`), never exposing `/debug/pprof/` on public `SetupServerMux` ingress (`verified 404 Not Found` in `TestDay39_PprofDiagnosticsMasterSuite/Subtest1`).

---

## 4. Consequences & Verification Gate
- Every claimed percentage and allocation count in this ADR is backed verbatim by `go test -cpuprofile -memprofile` + `go tool pprof -top` captured on Day 39.
- Automated enforcement runs via [`services/gateway/cmd/verifypprof`](../../services/gateway/cmd/verifypprof) (`PRF-D39-01..05`).
