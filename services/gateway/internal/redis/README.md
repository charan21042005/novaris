<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# 📦 NOVARIS Redis In-Memory Engine (`/services/gateway/internal/redis`)
### Ultra-Low Latency Key-Value Storage, Distributed Leases (`SETNX`), TTL Lifecycle & Sliding-Window Velocity Counters (Days 19–20)

<p align="center">
  <img src="https://img.shields.io/badge/Milestone-Phase_2_Days_19--20-00E5FF?style=flat-square&logo=redis&logoColor=white" alt="Days 19-20" />
  <img src="https://img.shields.io/badge/Phase_2_Capstone-COMPLETED_(100%25_Verified)-00E676?style=flat-square&logo=checkbox&logoColor=white" alt="Phase 2 Capstone" />
  <img src="https://img.shields.io/badge/Phase_3_Capstone-COMPLETED_(10x_Zero_Race)-00E676?style=flat-square&logo=shield&logoColor=white" alt="Phase 3 Capstone" />
  <img src="https://img.shields.io/badge/Feature_Cache-Sliding--Window_ZSET-FF6D00?style=flat-square&logo=redis&logoColor=white" alt="Feature Cache" />
  <img src="https://img.shields.io/badge/Engine-Redis_7.2_+_In--Memory_Mock-DC382D?style=flat-square&logo=redis&logoColor=white" alt="Engine" />
  <img src="https://img.shields.io/badge/Latency-%3C_0.5ms_P99-00C853?style=flat-square&logo=speedtest&logoColor=white" alt="Latency" />
  <img src="https://img.shields.io/badge/Pattern-Engine_Interface_Segregation-7C4DFF?style=flat-square&logo=go&logoColor=white" alt="Pattern" />
</p>

---

</div>

## 📌 Architectural Overview

The `internal/redis` package provides an industrial-grade, interface-segregated in-memory datastore abstraction for the NOVARIS API Gateway. It serves as the speed-critical perimeter cache powering:

1. **Sub-Millisecond Idempotency Leases (`SETNX`):** Prevents duplicate financial transfers from executing concurrently by acquiring atomic, expiring mutexes in under $500\mu\text{s}$.
2. **Ephemeral Time-To-Live (`TTL`) Management:** Automatically purges processed request signatures and velocity windows without requiring periodic background vacuum jobs.
3. **Real-Time Sliding-Window Feature Cache (`VelocityTracker`):** Uses Redis Sorted Sets (`ZSET`) to compute 5-minute rolling transaction counts, cumulative volume, and spike anomalies in RAM ($< 0.4\text{ms}$), shielding PostgreSQL from expensive range aggregate scans.
4. **Atomic Numeric Counters (`INCR` / `INCRBY`):** Provides lock-free arithmetic primitives for distributed token-bucket rate limiting (Day 23).
5. **Hermetic In-Memory Testing:** Features a high-performance `MockClient` with virtual clock fast-forwarding (`FastForward()`), enabling deterministic TTL and sliding-window unit tests without sleeping or external Docker dependencies.

---

## 🏗️ Architectural Topology

```mermaid
flowchart TD
    subgraph GATEWAY ["Go API Gateway Ingress"]
        Handler["HTTP paymentsHandler"]
        IdempMW["Idempotency Middleware"]
        VelocityAPI["GET /v1/features/velocity"]
    end

    subgraph ENGINE_INTERFACE ["Engine Interface (internal/redis)"]
        IEngine["type Engine interface {<br/>  Ping(ctx) (time.Duration, error)<br/>  Set/Get/Delete/Exists/TTL/Expire<br/>  ZAdd(ctx, key, score, member) error<br/>  ZRemRangeByScore(ctx, key, min, max) (int64, error)<br/>  ZCount/ZRangeByScore/ZCard<br/>}"]
        VTracker["VelocityTracker (Feature Cache)<br/>RecordTransaction() / GetVelocity()<br/>5-Minute Rolling Window"]
    end

    subgraph IMPLEMENTATIONS ["Concrete Implementations"]
        RealClient["Client (go-redis/v9)<br/>Connection Pool (100 sockets)<br/>Key Prefixing ('novaris:')"]
        MockClient["MockClient (In-Memory)<br/>sync.RWMutex + Sorted Slice<br/>Virtual Clock FastForward()"]
    end

    subgraph STORAGE ["Target Storage Layer"]
        RedisCluster[("Redis 7.2 Container / Cluster<br/>AOF Persistence<br/>Port 6379")]
        RAM[("Hermetic Go Process RAM<br/>100% Deterministic CI")]
    end

    Handler --> VTracker
    VelocityAPI --> VTracker
    VTracker --> IEngine
    IdempMW --> IEngine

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
| [`engine.go`](./engine.go) | Abstract `Engine` interface contract, `ZMember` struct, and sentinel domain errors. |
| [`client.go`](./client.go) | Production implementation wrapping `go-redis/v9` with connection pooling, latency timing, key namespacing, and Sorted Set commands. |
| [`mock.go`](./mock.go) | Thread-safe in-memory mock engine with Sorted Set support and virtual clock fast-forwarding. |
| [`velocity.go`](./velocity.go) | Real-time sliding-window `VelocityTracker` and `VelocitySnapshot` feature cache computation. |
| [`velocity_test.go`](./velocity_test.go) | Exhaustive unit tests for write-through recording, sliding-window boundary eviction, spike triggers, and 50-worker concurrency. |
| [`redis_test.go`](./redis_test.go) | Unit tests covering configuration, CRUD, `SETNX` mutual exclusion, TTL expiration, and atomic increments. |

---

## ⚡ Key Redis Operations & FinTech Invariants

### 1. Atomic Mutual Exclusion (`SETNX`)
In distributed banking systems, two network retries of the exact same payment request can hit different gateway pods simultaneously. Standard `GET` followed by `SET` is vulnerable to the **Time-Of-Check to Time-Of-Use (TOCTOU)** race condition.

Redis solves this with `SET key val NX EX ttl`:
```
CLIENT 1 ──► SETNX novaris:idemp:tx_001 "pod_1" EX 60 ──► (integer) 1  [ACQUIRED! Proceed to settle]
CLIENT 2 ──► SETNX novaris:idemp:tx_001 "pod_2" EX 60 ──► (integer) 0  [REJECTED! Return HTTP 409 Conflict]
```

### 2. Sliding-Window Velocity Tracking (`ZSET`)
To evaluate whether an account is undergoing rapid-fire carding or account takeover:
1. **Prune Stale:** `ZREMRANGEBYSCORE novaris:velocity:acc_01 -inf (cutoff_ms)`
2. **Record Event:** `ZADD novaris:velocity:acc_01 now_ms "pay_1001:15000:nano"`
3. **Query Active Window:** `ZRANGEBYSCORE novaris:velocity:acc_01 cutoff_ms +inf`
4. **Auto-Eviction Lease:** `EXPIRE novaris:velocity:acc_01 360` (window + margin)

Execution completes in sub-millisecond RAM time ($< 0.4\text{ms}$), replacing heavy relational table scans.

---

## 🧪 Unit Test Execution

```powershell
cd services/gateway
go test -v ./internal/redis/...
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
