# 📦 NOVARIS Redis In-Memory Engine (`/services/gateway/internal/redis`)
### Ultra-Low Latency Key-Value Storage, Distributed Atomic Leases (`SETNX`) & Time-To-Live (`TTL`) Lifecycle

<p align="center">
  <img src="https://img.shields.io/badge/Milestone-Phase_2_Day_19-00E5FF?style=flat-square&logo=redis&logoColor=white" alt="Day 19" />
  <img src="https://img.shields.io/badge/Engine-Redis_7.2_+_In--Memory_Mock-DC382D?style=flat-square&logo=redis&logoColor=white" alt="Engine" />
  <img src="https://img.shields.io/badge/Latency-%3C_0.5ms_P99-00C853?style=flat-square&logo=speedtest&logoColor=white" alt="Latency" />
  <img src="https://img.shields.io/badge/Pattern-Engine_Interface_Segregation-7C4DFF?style=flat-square&logo=go&logoColor=white" alt="Pattern" />
</p>

---

## 📌 Architectural Overview

The `internal/redis` package provides an industrial-grade, interface-segregated in-memory datastore abstraction for the NOVARIS API Gateway. It serves as the speed-critical perimeter cache powering:

1. **Sub-Millisecond Idempotency Leases (`SETNX`):** Prevents duplicate financial transfers from executing concurrently by acquiring atomic, expiring mutexes in under $500\mu\text{s}$.
2. **Ephemeral Time-To-Live (`TTL`) Management:** Automatically purges processed request signatures and velocity windows without requiring periodic background vacuum jobs.
3. **Atomic Numeric Counters (`INCR` / `INCRBY`):** Provides lock-free arithmetic primitives for sliding-window fraud detection (Day 20) and distributed token-bucket rate limiting (Day 23).
4. **Hermetic In-Memory Testing:** Features a high-performance `MockClient` with virtual clock fast-forwarding (`FastForward()`), enabling deterministic TTL unit tests without sleeping or external Docker dependencies.

---

## 🏗️ Architectural Topology

```mermaid
flowchart TD
    subgraph GATEWAY ["Go API Gateway Ingress"]
        Handler["HTTP paymentsHandler"]
        IdempMW["Idempotency Middleware"]
        RateMW["RateLimit Middleware"]
    end

    subgraph ENGINE_INTERFACE ["Engine Interface (internal/redis)"]
        IEngine["type Engine interface {<br/>  Ping(ctx) (time.Duration, error)<br/>  Set(ctx, key, val, ttl) error<br/>  Get(ctx, key) (string, error)<br/>  SetNX(ctx, key, val, ttl) (bool, error)<br/>  Expire(ctx, key, ttl) (bool, error)<br/>  TTL(ctx, key) (time.Duration, error)<br/>  Delete(ctx, keys...) (int64, error)<br/>  Increment(ctx, key) (int64, error)<br/>}"]
    end

    subgraph IMPLEMENTATIONS ["Concrete Implementations"]
        RealClient["Client (go-redis/v9)<br/>Connection Pool (100 sockets)<br/>Key Prefixing ('novaris:')"]
        MockClient["MockClient (In-Memory)<br/>sync.RWMutex<br/>Virtual Clock FastForward()"]
    end

    subgraph STORAGE ["Target Storage Layer"]
        RedisCluster[("Redis 7.2 Container / Cluster<br/>AOF Persistence<br/>Port 6379")]
        RAM[("Hermetic Go Process RAM<br/>100% Deterministic CI")]
    end

    Handler --> IEngine
    IdempMW --> IEngine
    RateMW --> IEngine

    IEngine <|.. RealClient
    IEngine <|.. MockClient

    RealClient -->|RESP TCP Protocol| RedisCluster
    MockClient -->|Direct Memory Pointer| RAM
```

---

## 📂 Package Files

| File | Description |
| :--- | :--- |
| [`config.go`](./config.go) | Cloud-native Redis configuration, environment variable loaders, and parameter validation. |
| [`engine.go`](./engine.go) | Abstract `Engine` interface contract and canonical sentinel domain errors (`ErrCacheMiss`, `ErrLockNotAcquired`). |
| [`client.go`](./client.go) | Production implementation wrapping `go-redis/v9` with connection pooling, latency timing, and automatic key namespacing. |
| [`mock.go`](./mock.go) | Thread-safe in-memory mock engine with virtual clock time advancement for deterministic TTL testing. |
| [`redis_test.go`](./redis_test.go) | Exhaustive unit tests covering configuration, CRUD, `SETNX` mutual exclusion, TTL expiration, and 50-goroutine concurrency races. |

---

## ⚡ Key Redis Operations & FinTech Invariants

### 1. Atomic Mutual Exclusion (`SETNX`)
In distributed banking systems, two network retries of the exact same payment request can hit different gateway pods simultaneously. Standard `GET` followed by `SET` is vulnerable to the **Time-Of-Check to Time-Of-Use (TOCTOU)** race condition.

Redis solves this with `SET key val NX EX ttl`:
```
CLIENT 1 ──► SETNX novaris:idemp:tx_001 "pod_1" EX 60 ──► (integer) 1  [ACQUIRED! Proceed to settle]
CLIENT 2 ──► SETNX novaris:idemp:tx_001 "pod_2" EX 60 ──► (integer) 0  [REJECTED! Return HTTP 409 Conflict]
```
The Redis single-threaded event loop evaluates `SETNX` atomically: only the first incoming packet wins.

### 2. Time-To-Live Lifecycle (`TTL`)
Keys are assigned an explicit lifespan in seconds or milliseconds:
* `TTL > 0`: Key is active and has an associated expiration deadline.
* `TTL = -1`: Key is persistent (does not expire).
* `TTL = -2`: Key does not exist (or has already been evicted).

---

## 🧪 Unit Test Execution

```powershell
cd services/gateway
go test -v ./internal/redis/...
```
