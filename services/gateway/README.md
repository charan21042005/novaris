<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# 🚪 NOVARIS • API Gateway Service (`/services/gateway`)
### High-Throughput Request Ingestion, Rate Limiting & Cryptographic Verification

<p align="center">
  <img src="https://img.shields.io/badge/Phase_1_Capstone-COMPLETED_(100%25_Verified)-00C853?style=flat-square&logo=checkbox&logoColor=white" alt="Phase 1 Capstone" />
  <img src="https://img.shields.io/badge/Phase_2_Capstone-COMPLETED_(100%25_Verified)-00E676?style=flat-square&logo=apachekafka&logoColor=white" alt="Phase 2 Capstone" />
  <img src="https://img.shields.io/badge/Phase_3_Capstone-COMPLETED_(10x_Zero_Race)-00E676?style=flat-square&logo=shield&logoColor=white" alt="Phase 3 Capstone" />
  <img src="https://img.shields.io/badge/Language-Go_1.22+-00ADD8?style=flat-square&logo=go&logoColor=white" alt="Go" />
  <img src="https://img.shields.io/badge/Security-JWT_+_HMAC--SHA256-00C853?style=flat-square&logo=jsonwebtokens&logoColor=white" alt="Security" />
  <img src="https://img.shields.io/badge/Distributed_Lock-Redis_Redlock-FF6D00?style=flat-square&logo=redis&logoColor=white" alt="Redlock" />
  <img src="https://img.shields.io/badge/Settlement_Engine-Kafka_Driven_(Event--Driven)-00E5FF?style=flat-square&logo=apachekafka&logoColor=white" alt="Kafka Settlement" />
  <img src="https://img.shields.io/badge/Feature_Store-Feast_Online_Enrichment-00C853?style=flat-square&logo=redis&logoColor=white" alt="Feature Store" />
  <img src="https://img.shields.io/badge/Partitioning-Per--Account_FIFO_Verified-00E5FF?style=flat-square&logo=apachekafka&logoColor=white" alt="Ordering Verified" />
  <img src="https://img.shields.io/badge/Load_Test-Day_27_VERIFIED_(%3E5K_TPS)-00C853?style=flat-square&logo=k6&logoColor=white" alt="Load Certified" />
  <img src="https://img.shields.io/badge/Rate_Limiter-Token_Bucket_[10_burst,_2/s]-FF6D00?style=flat-square&logo=speedtest&logoColor=white" alt="Rate Limiter" />
  <img src="https://img.shields.io/badge/Port-8080-7C4DFF?style=flat-square&logo=gnubash&logoColor=white" alt="Port" />
  <img src="https://img.shields.io/badge/Resilience-Graceful_Shutdown-FFA000?style=flat-square&logo=shield&logoColor=white" alt="Resilience" />
</p>

---

</div>

## 📌 Service Overview

The **API Gateway** is the single ingress point for all external merchants, payment flows, and client applications interacting with NOVARIS. It sits on the network perimeter and guarantees that no invalid, duplicate, unauthenticated, or tampered traffic touches downstream event streams or financial ledgers.

### Multi-Layer Security Architecture (Defense in Depth):
1. **Liveness & Readiness Probing:** Exposes standardized `/healthz` endpoints for Kubernetes container orchestration.
2. **Cryptographic Identity Verification (Day 2):** Enforces RFC 7519 JSON Web Token (JWT) validation with defenses against the `alg: none` exploit and algorithm confusion attacks.
3. **In-Memory Token-Bucket Rate Limiter (Day 4):** Enforces per-merchant rate quotas (Burst: 10 requests, Sustained: 2 req/sec) using zero-goroutine lazy mathematical refill. Responds with HTTP `429 Too Many Requests` + `Retry-After: <sec>`. *Fail-Fast Optimization:* Drops floods before body hashing.
4. **Payload Integrity & Replay Defense (Day 3):** Enforces HMAC-SHA256 request body signing with `X-Novaris-Timestamp` (±300s replay window) and constant-time signature comparison (`hmac.Equal`) to neutralize side-channel timing attacks.
5. **Structured Observability:** Middleware tracking request method, path, remote IP, and microsecond processing latency.
6. **Graceful Termination:** Intercepts OS signals (`SIGINT`, `SIGTERM`) and allows in-flight connections to drain cleanly with a 5-second deadline.
7. **Relational Ledger & Schema Integrity (Day 5):** Full SRS Blueprint database schema including `accounts`, `transactions`, `journal_entries`, `outbox`, `fraud_reviews` (human ground-truth labels with CHECK constraints), and `feature_snapshots` (JSONB point-in-time features with composite B-Tree indexing).
8. **Atomic Settlement Engine (Day 6):** Pure ACID multi-table writes (`transactions` + 2 `journal_entries`), automatic deferred rollback (`defer tx.Rollback()`), injection-proof parameterized SQL queries (`$1, $2, ...`), and integer-cent precision with decoupled offline fallback.
9. **Exhaustive Table-Driven Testing Safety Net (Day 7):** Complete table-driven test suite (`TestSettleTransaction_TableDriven`) providing **100.0% statement coverage** across settlement logic with 15 parallel subtests, boundary value analysis (\$0.01, \$10M), pre-flight input validation, and in-memory execution benchmarks ($66\mu\text{s/op}$).
10. **Concurrency Stress Testing & Race Detection (Day 8):** High-density goroutine synchronization suite (`concurrency_test.go`) testing 50-100 simultaneous requests with nanosecond channel-close barriers (`chan struct{}`), verifying atomic state isolation on identical UUIDs, full-stack HTTP pipeline race stress through `sync.RWMutex` token buckets (burst saturation), and bidirectional transfer deadlock freedom.
11. **Optimistic Concurrency Control (OCC Engine) (Day 9):** Database-level Compare-And-Swap (CAS) balance updates (`occ.go`) preventing the lost-update anomaly and double-spending across distributed pods. Validates `WHERE id = $1 AND version = $2`, detects collisions when `RowsAffected() == 0`, rolls back partial multi-table mutations, and provides automated jittered exponential-backoff retries (`SettleWithOCCRetry`).
12. **Idempotent Request Engine (Day 10):** Stripe-compliant request deduplication middleware (`idempotency.go`) enforcing exact-once execution semantics on mutating payment routes (`POST /v1/payments`). Computes SHA-256 payload fingerprints, enforces database-level primary key uniqueness, captures and buffers HTTP response streams, and replays cached results with header `Idempotent-Replayed: true` on network retries.
13. **Integration Wiring & End-to-End API Contracts (Day 11):** Connects the entire five-layer stack (`SetupServerMux`) into one unbroken pipeline: `JWTMiddleware` -> `RateLimitMiddleware` -> `HMACMiddleware` -> `IdempotencyMiddleware` -> `paymentsHandler` with OCC consensus. Verified by 10-scenario Postman collection (`deployments/postman/`), `e2eprobe` CLI suite (`cmd/e2eprobe`), and `integration_test.go` proving 100% contract compliance under high-density concurrency!
14. **OpenAPI 3.0 Documentation & Embedded Swagger UI (Day 12):** Serves machine-readable OpenAPI 3.0.3 specification (`GET /openapi.json`) and interactive browser Swagger UI (`GET /docs`) embedded via Go `//go:embed` without external filesystem dependencies. Formally documented by Architecture Decision Records: [ADR-0001](../../docs/adr/0001-optimistic-concurrency-control-for-payment-settlement.md) (OCC vs Pessimistic Locking) and [ADR-0002](../../docs/adr/0002-five-layer-defense-in-depth-gateway-pipeline.md) (Five-Layer Pipeline Ordering). Tested via `openapi_test.go` and verified via CLI `cmd/verifyopenapi`.
15. **Apache Kafka Streaming Core & KRaft Topology (Day 15):** Pure-Go cluster admin client (`internal/streaming/admin.go`), dynamic cluster metadata inspection, automated topic provisioning (`novaris.tx.initiated`), and diagnostic CLI (`cmd/verifykafka`).
16. **High-Performance Resilient Go Producer (Day 16):** Strong-typed Go Kafka Producer (`internal/streaming/producer.go`) with async batching, deterministic Murmur2 partition routing by `merchant_id` UUID, and verification CLI (`cmd/verifyproducer`).
17. **Kafka Consumer Groups & Manual Offset Commits (Day 17):** Production `ConsumerGroup` engine (`internal/streaming/consumer.go`), manual offset commit control (`CommitMessages`), cooperative sticky assignor rebalancing, and 4-stage verification CLI (`cmd/verifyconsumer`).
18. **Transactional Outbox Pattern & Zero-Loss Crash Recovery (Day 18):** Atomic dual-write elimination (`internal/outbox/`), single database transaction outbox enlistment (`SettleTransactionWithOutbox`, `SettleWithOCCRetryAndOutbox`), background polling relay daemon using non-blocking `FOR UPDATE SKIP LOCKED`, and 5-stage simulated crash recovery diagnostic CLI (`cmd/verifyoutbox`).
19. **Redis In-Memory Fundamentals, Atomic Mutexes & TTL Engine (Day 19):** Sub-millisecond in-memory cache and lease layer (`internal/redis/`), atomic mutual exclusion (`SETNX`) eliminating TOCTOU race conditions, Time-To-Live (`TTL`) lifecycle management, connection pooling, and 5-stage automated diagnostic CLI (`cmd/verifyredis`).
20. **Redis Sliding-Window Velocity Counters & Feature Cache (Day 20):** Sub-millisecond in-memory fraud feature calculation (`internal/redis/velocity.go`) using Redis Sorted Sets (`ZSET`). Prunes stale historical events via `ZREMRANGEBYSCORE` and records write-through transactions in RAM ($< 0.5\text{ms}$) without touching PostgreSQL. Computes 5-minute rolling counts, cumulative volume, and velocity spike triggers, verified by automated CLI tool (`cmd/verifyvelocity`).
21. **Week 3 Milestone Retrospective & FinTech Triad Pipeline Certification (Day 21):** Automated 7-stage master regression certification CLI (`cmd/week3audit`) and master integration test suite (`week3_day21_test.go`) validating the complete FinTech Triad: Kafka KRaft cluster topology, Go producer validation, consumer group FIFO manual offset commits, Transactional Outbox zero-loss crash recovery, Redis atomic SETNX leases, and sliding-window velocity counters with 0.00% data drift under concurrent load.
22. **Dead Letter Queue (DLQ) & Tiered Exponential Backoff Engine (Day 22):** Resilient streaming error triage (`internal/streaming/dlq.go`) implementing Confluent Tiered Retry Topics (`novaris.tx.retry.1` -> 1s, `novaris.tx.retry.2` -> 5s, `novaris.tx.retry.3` -> 30s) and Dead Letter Queue (`novaris.tx.dlq`). Quarantines permanent poison pills with 0 retries, commits original partition offsets immediately to eliminate Head-of-Line blocking, and encapsulates forensic audit envelopes, verified by automated 5-stage CLI tool (`cmd/verifydlq`) and master integration test suite (`dlq_day22_test.go`).
23. **Redis Redlock Distributed Mutex & Account-Level Serialization (Day 23):** Multi-master distributed mutual exclusion engine (`internal/redis/redlock.go`) implementing Salvatore Sanfilippo's Redlock consensus algorithm across an ensemble of $N$ independent Redis nodes. Enforces strict majority quorum consensus ($M \ge \lfloor N/2 \rfloor + 1$), clock drift validity bounds, atomic compare-and-swap Lua scripts for safe lock releases, and fencing tokens defending against Garbage Collection process pauses. Provides `AccountMutex` guaranteeing that two settlement workers can never touch the same bank account concurrently, proven by 100% pass on 20-worker contention stress tests, 5-stage diagnostic CLI tool (`cmd/verifyredlock`), and master integration suite (`redlock_day23_test.go`).
24. **Kafka-Driven Settlement & Event-Driven Refactor (Day 24):** Complete architectural refactor eliminating the synchronous direct-call ledger execution path. The API Gateway operates as a non-blocking ingestion portal, validating auth, rate limits, HMAC, and idempotency, emitting `novaris.tx.initiated` into Kafka, and returning HTTP 200/202 with `direct_call_bypassed = true` and `processing_mode = "EVENT_DRIVEN"`. A decoupled Kafka consumer worker group (`novaris-settlement-workers`) consumes events, acquires distributed locks via Redis Redlock (`AccountMutex`), executes double-entry bookkeeping, emits `novaris.tx.settled`, and manually commits offsets. Verified by 5-stage diagnostic CLI tool (`cmd/verifysettlement`), master integration suite (`settlement_day24_test.go`), and microbenchmark achieving 191,175 ops @ 5,447 ns/op (~183,500 TPS).
25. **Feature Enrichment Service & Feast Online Store (Day 25):** Feast-compatible online feature store abstraction and real-time streaming enrichment engine (`internal/enrichment/`). Separates 'compute a signal' from 'use a signal'. Ingests raw events from `novaris.tx.initiated`, executes ultra-low latency point lookups ($< 350\mu\text{s}$) across Redis Sorted Sets (Day 20 Velocity) and Entity Hashes (24h baselines), attaches a standardized 10-signal `FeatureVector`, and emits `novaris.tx.enriched` for zero-database-lookup ML inference ($< 12\text{ms}$). Implements graceful degradation on cache partitions (`fallback_used: true`), DLQ poison-pill isolation, and microbenchmark achieving $> 1.84\text{M}$ enrichments/sec ($542.6\text{ ns/op}$). Verified by 5-stage diagnostic CLI (`cmd/verifyenrichment`) and master integration suite (`enrichment_day25_test.go`).
26. **Partitioning & Per-Account FIFO Ordering Guarantees (Day 26):** Enforces deterministic Murmur2 partition routing keyed by `account_id` (`PayerID`) across all Kafka topics and PostgreSQL transactional outbox records (`AggregateID = senderID`). Provides `CanonicalAccountPartitionKey`, monotonic `AccountSequenceTracker`, `PartitionedTopicLog`, and `VerifyAccountStreamOrdering` auditing 0 cross-partition splits and 0 out-of-order arrivals under high concurrency. Microbenchmark achieves $> 3.16\text{M}$ routed appends/sec ($315.8\text{ ns/op}$). Certified by 5-stage diagnostic CLI (`cmd/verifyordering`), [ADR-0009](../../docs/adr/0009-partition-key-selection-and-per-account-fifo-ordering.md), and master suite (`ordering_day26_test.go`).
27. **Full-Flow Integration & Streaming Load Certification (`>5,000 msgs/sec` Sustained) (Day 27):** Proves end-to-end throughput capacity across the live integrated stack (`API Gateway -> Kafka Partition Log -> Feature Enrichment -> Double-Entry Settlement`) via Grafana k6 open-loop `constant-arrival-rate` load scripting (`loadtests/k6_streaming_pipeline.js`, `6,000 req/sec`, `P95 < 50ms`), reusable native Go streaming load engine (`internal/streaming/loadgen.go`), 5-stage automated load certifier CLI (`cmd/verifystreamload`, `55,077 msgs/sec` full-flow), [ADR-0010](../../docs/adr/0010-full-flow-streaming-load-testing-and-k6-sla-gates.md), and 6-subtest master suite (`load_day27_test.go`, `21,228 req/sec` Gateway HTTP, `15,406 msgs/sec` full-flow with 0.00% ledger drift).
28. **Phase 2 Capstone Sign-Off & Phase 3 ML Blueprint (Day 28):** Automates end-to-end verification of all five Phase 2 pillars via `cmd/phase2audit` (`CAP-P2-01..05`, `16,536 msgs/sec`) and `phase2_capstone_test.go` (`TestPhase2_CapstoneMasterCertification`, proving Redlock Lost-Update prevention, Transactional Outbox crash safety, DLQ poison quarantine, and `22,010 msgs/sec` streaming throughput + [ADR-0011](../../docs/adr/0011-phase2-capstone-signoff-and-phase3-fraud-ml-blueprint.md)).
29. **Live Fraud ML Circuit Breaker Wiring & Multi-Factor Rule Fallback (Day 53):** Connects Phase 3's lock-free `CircuitBreaker` (`internal/resilience`) directly to live Python `services/fraud-ml` inside `POST /v1/payments` (`WireLiveFraudMLCircuitBreaker`, `GET /v1/resilience/status`, pre-settlement `HTTP 403` fraud blocking + `X-Novaris-*` telemetry headers), backed by our 7-rule deterministic fallback engine (`fallback_rules.go`) and verified live against simulated HTTP `503` / `45 ms` latency failures via [`cmd/verifyday53/`](./cmd/verifyday53/README.md) and [`circuitbreaker_day53_test.go`](./circuitbreaker_day53_test.go).
30. **Blueprint `0-30 / 30-70 / 70-100` Threshold Calibration Verification (Day 54):** Validates live Gateway `POST /v1/payments` enforcement (`200 CLEARED` for `< 30`, `200 REVIEW` + `X-Novaris-Fraud-Decision: REVIEW` for `30–70`, `403 DECLINED` for `>= 70`) via [`thresholds_day54_test.go`](./thresholds_day54_test.go) and cross-process CLI [`cmd/verifyday54/`](./cmd/verifyday54/README.md) (`5/5 CERTIFIED_PASSED` against live Python `services/fraud-ml` & `migrations/002_fraud_and_features.sql`).
31. **Cross-Process Concurrent Load & Sub-12ms Inference Benchmarking (Day 55):** Proves sub-12ms P99 latency holds under realistic concurrent bursts across `12`-worker 5-layer Go Gateway checkouts ([`load_day55_test.go`](./load_day55_test.go): `240` checkouts in `0.49s`, `FraudAI_P99 = 1.288 ms`) and live Go Keep-Alive TCP verifier [`cmd/verifyday55/`](./cmd/verifyday55/README.md) (`800` paced `120.1 req/s` calls hitting **`Go TCP P99 = 5.825 ms`**, `ResilientScorer P99 = 3.060 ms`, `0` breaker trips, `100.00%` `< 12ms` SLA).
32. **Phase 4 Capstone Sign-Off (`Fraud AI engine complete.` — Day 56):** Unifies all 5 Phase 4 deliverables and the `<12ms` milestone target inside [`phase4_capstone_test.go`](./phase4_capstone_test.go) (`Pillars 1-4` fault recovery + `320` parallel 5-layer checkouts @ `FraudAI_P99 = 1.212 ms`, `0` races) and cross-process CLI [`cmd/phase4audit/`](./cmd/phase4audit/README.md) (`P4-GO-01..05`, `600` reqs @ `120.2/s`, `Go TCP P99 = 6.881 ms`, `PHASE_4_CAPSTONE_COMPLETED`).

---

## 📡 HTTP API Specification

### 1. `GET /healthz` — Service Health & Probing (Public)
Returns the operational health and environment metadata of the gateway.

* **Response (`200 OK`):**
```json
{
  "status": "ok",
  "service": "novaris-gateway",
  "version": "0.3.0-day3",
  "environment": "development",
  "timestamp": "2026-11-23T06:45:11.717Z"
}
```

### 2. `GET /` — API Discovery (Public)
Provides service discovery details and listed routes.

### 3. `POST /v1/payments` — Payment Ingestion (Protected - Layered Defense)
Requires valid credentials across both security layers:
1. **Identity:** `Authorization: Bearer <valid_jwt>` (Proves WHO is calling).
2. **Integrity & Freshness:** `X-Novaris-Timestamp` + `X-Novaris-Signature` (Proves WHAT was sent hasn't been altered or replayed).

* **Headers Required:**
  ```http
  Authorization: Bearer <jwt_token>
  X-Novaris-Timestamp: <unix_epoch_seconds>
  X-Novaris-Signature: <hmac_sha256_hex_digest>
  Content-Type: application/json
  ```

* **Example JSON Request Body:**
  ```json
  {
    "amount_cents": 5000,
    "recipient": "merchant_456"
  }
  ```

* **Success Response (`200 OK`):**
```json
{
  "status": "settled",
  "transaction_id": "8fa8d39f-e60d-4952-b8ec-f584e44487ce",
  "merchant_id": "merchant_123",
  "role": "merchant",
  "amount_cents": 5000,
  "recipient": "merchant_456",
  "message": "Payment settled atomically: double-entry journal records committed to PostgreSQL ledger.",
  "timestamp": "2026-11-25T08:30:11.608Z"
}
```

* **Rate Limit Exceeded Response (`429 Too Many Requests`):**
  * Emitted when a merchant exceeds their burst capacity ($c=10.0$) and sustains traffic above refill ($r=2.0\text{ tokens/sec}$).
  * Includes RFC 6585 standard `Retry-After` header indicating minimum seconds to wait before retrying.
  ```http
  HTTP/1.1 429 Too Many Requests
  Content-Type: application/json
  Retry-After: 1
  ```
  ```json
  {
    "error": "too_many_requests",
    "merchant_id": "merchant_123",
    "message": "rate limit quota exhausted. Please retry after the specified backoff interval.",
    "retry_after_seconds": 1
  }
  ```

* **Authentication & Integrity Failure Responses (`401 Unauthorized`):**
  * Missing Bearer token: `{"error": "unauthorized", "message": "missing Authorization header"}`
  * Missing HMAC headers: `{"error": "unauthorized", "auth_type": "hmac_sha256", "message": "missing required signature headers..."}`
  * Tampered request body: `{"error": "unauthorized", "auth_type": "hmac_sha256", "message": "HMAC signature verification failed: invalid signature: payload hash mismatch"}`
  * Stale/Replayed timestamp: `{"error": "unauthorized", "auth_type": "hmac_sha256", "message": "request timestamp outside allowed window..."}`

### 4. `GET /v1/features/velocity` — Real-Time In-Memory Velocity Feature Cache (Day 20)
Queries live sliding-window fraud signals for an account without touching PostgreSQL disk storage.

* **Query Parameters:**
  * `account_id` (required, string): Account UUID to evaluate.
  * `window` (optional, string): Rolling window duration (default: `5m`).
* **Response (`200 OK`):**
```json
{
  "account_id": "c0000000-0000-0000-0000-000000000020",
  "window": 300000000000,
  "window_seconds": 300,
  "count": 8,
  "total_amount_cents": 100000,
  "average_amount_cents": 12500,
  "max_amount_cents": 12500,
  "is_velocity_spike": false,
  "threshold": 10,
  "evaluation_time": "2026-11-29T12:00:00Z"
}
```

---

## 🛠️ Developer CLI Utilities

### 1. JWT Minting Utility (`cmd/gentoken`)
```bash
# Generate a standard valid token (15-minute lifespan)
go run cmd/gentoken/main.go -merchant merchant_123 -role merchant -mins 15

# Generate an expired token (for testing 401 rejection)
go run cmd/gentoken/main.go -merchant merchant_test -expired
```

### 2. HMAC Request Signing Utility (`cmd/signrequest`)
```bash
# Compute HMAC signature for default body and output curl command
go run cmd/signrequest/main.go

# Compute HMAC signature for a custom JSON body
go run cmd/signrequest/main.go -body '{"amount_cents":10000,"recipient":"merchant_xyz"}'

# Generate a stale timestamp (10m in the past) to test replay rejection
go run cmd/signrequest/main.go -offset -600

# Simulate payload tampering (computes signature on original, emits tampered body)
go run cmd/signrequest/main.go -tamper
```

### 3. Database Schema Verifier (`cmd/verifyschema`)
```bash
# Run deterministic static analysis over SQL migrations
go run cmd/verifyschema/main.go -offline

# Verify live schema against running PostgreSQL instance
go run cmd/verifyschema/main.go
```

### 4. Kafka Cluster Reachability & Metadata Probe (`cmd/verifykafka`) (Day 15)
```bash
# Probe Kafka KRaft cluster and discover topic metadata
go run cmd/verifykafka/main.go -brokers="localhost:9092"
```

### 5. Kafka Producer Verification Diagnostic CLI (`cmd/verifyproducer`) (Day 16)
```bash
# Publish test event batch with Murmur2 deterministic partition routing
go run cmd/verifyproducer/main.go -brokers="localhost:9092" -topic="novaris.tx.initiated" -count=5
```

### 6. Kafka Consumer Group & FIFO Ordering Diagnostic CLI (`cmd/verifyconsumer`) (Day 17)
```bash
# Run 4-stage diagnostic: broker reachability, sequential publish, FIFO consume & offset commit audit
go run cmd/verifyconsumer/main.go -brokers="localhost:9092" -topic="novaris.tx.initiated" -group="novaris-settlement-verification" -count=5
```

### 7. Transactional Outbox & Simulated Crash Recovery Verifier (`cmd/verifyoutbox`) (Day 18)
```bash
# Run 5-stage automated crash recovery diagnostic (Offline in-memory simulation)
go run cmd/verifyoutbox/main.go -offline -count=5

# Export machine-readable JSON report for CI/CD gates
go run cmd/verifyoutbox/main.go -offline -json
```

### 8. Redis Fundamentals & In-Memory Layer Diagnostic CLI (`cmd/verifyredis`) (Day 19)
```bash
# Run 5-stage automated Redis diagnostic (Offline in-memory simulation)
go run cmd/verifyredis/main.go -offline

# Export machine-readable JSON report for CI/CD gates
go run cmd/verifyredis/main.go -offline -json
```

### 9. Redis Velocity Counters & Live Feature Cache Verifier (`cmd/verifyvelocity`) (Day 20)
```bash
# Run 5-stage automated velocity diagnostic (Offline in-memory simulation)
go run cmd/verifyvelocity/main.go -offline

# Export machine-readable JSON report for CI/CD gates
go run cmd/verifyvelocity/main.go -offline -json

# Audit live Redis cluster with custom account and window
go run cmd/verifyvelocity/main.go -addr="localhost:6379" -account="acc_merchant_01" -window=5m
```

### 10. Week 3 Master Retrospective & FinTech Triad Certification CLI (`cmd/week3audit`) (Day 21)
```bash
# Run 7-stage master retrospective certification in hermetic simulation mode
go run cmd/week3audit/main.go --offline

# Export machine-readable JSON report for automated CI/CD gates
go run cmd/week3audit/main.go --offline --json

# Probe live distributed infrastructure cluster
go run cmd/week3audit/main.go --kafka-brokers="localhost:9092" --redis-addr="localhost:6379"
```

### 11. Dead Letter Queue & Backoff Verification CLI (`cmd/verifydlq`) (Day 22)
```bash
# Run 5-stage automated DLQ verification in offline hermetic simulation mode
go run cmd/verifydlq/main.go --offline

# Export machine-readable JSON certificate for CI/CD pipeline quality gates
go run cmd/verifydlq/main.go --offline --json

# Run against live Kafka broker cluster
go run cmd/verifydlq/main.go --brokers="localhost:9092" --topic="novaris.tx.initiated"
```

### 12. Automated Unit & Integration Test Suites
```bash
# Run all unit tests
go test -v ./...

# Run Day 21 Master Week 3 Integration Test Suite
go test -v -run TestDay21 .
```

---

## 📂 Subdirectory Architecture & Technical Documentation

* 👉 **[`week3_day21_test.go`](./week3_day21_test.go):** Master Week 3 Day 21 integration test suite verifying the 7 stages of the FinTech Triad: Murmur2 partition invariant, producer validation, consumer group FIFO manual offsets, Transactional Outbox crash recovery, Redis atomic SETNX leases, sliding-window velocity counters, and 30-worker concurrent Triad handshake with 0.00% drift.
* 👉 **[`cmd/week3audit/`](./cmd/week3audit/README.md):** Production-grade 7-stage master retrospective certification CLI tool supporting ANSI terminal tables and CI/CD JSON exports.
* 👉 **[`dlq_day22_test.go`](./dlq_day22_test.go):** Master Day 22 DLQ and backoff integration test suite verifying error classification, staged retry progression, poison pill bypass, and partition liveness.
* 👉 **[`cmd/verifydlq/`](./cmd/verifydlq/README.md):** 5-stage automated DLQ and exponential backoff verification CLI supporting offline simulation and live cluster auditing.

* 👉 **[`settlement.go`](./settlement.go):** Atomic financial settlement core implementing double-entry multi-table writes inside a single database transaction with automatic deferred rollback (`defer tx.Rollback()`).
* 👉 **[`settlement_test.go`](./settlement_test.go):** Comprehensive unit and integration test suite using `go-sqlmock` for deterministic rollback validation under foreign key failures.
* 👉 **[`concurrency_test.go`](./concurrency_test.go):** High-density concurrency stress suite (50-100 goroutines) with nanosecond start gate synchronization barriers (`chan struct{}`), asserting atomic thread isolation and rate-limiting burst saturation.
* 👉 **[`occ.go`](./occ.go):** Optimistic Concurrency Control (OCC) engine implementing atomic Compare-And-Swap (CAS) balance updates (`WHERE id = $1 AND version = $2`), collision detection (`RowsAffected == 0`), and jittered exponential-backoff retries.
* 👉 **[`occ_test.go`](./occ_test.go):** Comprehensive OCC unit and 50-worker collision race stress suite, proving that exactly 1 winner succeeds and 49 stale writes are safely rejected.
* 👉 **[`idempotency.go`](./idempotency.go):** Idempotent request engine implementing SHA-256 payload hashing, database-enforced deduplication, in-flight race protection (HTTP 409), payload tampering defense (HTTP 422), and cached response streaming.
* 👉 **[`idempotency_test.go`](./idempotency_test.go):** Idempotency test suite (7 suites) including a 50-concurrent-worker race test proving the underlying settlement handler is executed exactly once across 50 simultaneous identical requests.
* 👉 **[`integration_test.go`](./integration_test.go):** End-to-end integration test suite (9 contract scenarios) verifying full-stack payment settlement, idempotent replay, payload mismatch 422, rate limit 429, cryptographic tamper rejection 401, and 25-goroutine multi-merchant concurrent stress.
* 👉 **[`kafka_day16_test.go`](./kafka_day16_test.go):** Live Kafka cluster producer integration test suite covering end-to-end publish flow, batch draining, and partition distribution uniformity.
* 👉 **[`kafka_day17_test.go`](./kafka_day17_test.go):** Master Kafka consumer group integration test suite covering constructor lifecycle, single group manual commit, strict FIFO ordering, multi-consumer group fan-out, and full Gateway-to-Settlement pipeline.
* 👉 **[`cmd/` CLI Documentation](./cmd/README.md):** Developer CLI suite (`gentoken`, `signrequest`, `verifyschema`, `e2eprobe`, `verifykafka`, `verifyproducer`, and `verifyconsumer`).
* 👉 **[`internal/` Engine Documentation](./internal/README.md):** Go compiler-enforced private package boundary.
* 👉 **[`internal/auth/` Cryptographic Specs](./internal/auth/README.md):** Cryptographic JWT & HMAC-SHA256 engine specifications and test matrices.
* 👉 **[`internal/ratelimit/` Rate Limiter Specs](./internal/ratelimit/README.md):** Token-bucket rate limiter mathematical model, concurrency architecture, and test suites.
* 👉 **[`internal/streaming/` Kafka Specs](./internal/streaming/README.md):** Apache Kafka KRaft cluster architecture, Go producer, consumer group engine, manual offset commit control, and Murmur2 partition routing.
* 👉 **[`internal/resilience/` Circuit Breaker & Rule Fallback](./internal/resilience/README.md):** Phase 3 Martin Fowler `CircuitBreaker` + Day 53 keep-alive `HTTPFraudScoringClient` + 7-rule `RuleFallbackPolicy` (`fallback_rules.go`).
* 👉 **[`cmd/verifyday53/` Day 53 Cross-Process Verifier](./cmd/verifyday53/README.md):** Live 5-stage Go CLI proving simulated `503` & timeout failures fall back cleanly to deterministic rules and auto-heal.
* 👉 **[`circuitbreaker_day53_test.go`](./circuitbreaker_day53_test.go):** Full 5-layer Gateway checkout integration test wiring live fraud scoring, fault injection, `/v1/resilience/status`, and `HALF_OPEN -> CLOSED` self-healing.
* 👉 **[`cmd/verifyday54/` Day 54 Thresholds Verifier](./cmd/verifyday54/README.md):** Live 5-stage Go CLI proving `/v1/thresholds/*`, `X-Score-Bands: 0-30/30-70/70-100`, TreeSHAP parity & Day 5 SQL alignment.
* 👉 **[`thresholds_day54_test.go`](./thresholds_day54_test.go):** Full 5-layer Gateway checkout integration test proving `29.99 -> 200 CLEARED`, `30.00/69.99 -> 200 REVIEW`, and `70.00/96.40 -> 403 DECLINED`.
* 👉 **[`cmd/verifyday55/` Day 55 Cross-Process Load Verifier](./cmd/verifyday55/README.md):** Live 4-stage Go Keep-Alive + `ResilientFraudScorer` verifier (`Go TCP P99 = 5.825 ms`, `0` errors, `CERTIFIED_PASSED`).
* 👉 **[`load_day55_test.go`](./load_day55_test.go):** 12-worker concurrent 5-layer Go Gateway stress test (`240` checkouts, `FraudAI_P99 = 1.288 ms`, `0` races).
* 👉 **[`cmd/phase4audit/`](./cmd/phase4audit/README.md):** Live 5-gate Phase 4 Capstone Go <-> Python cross-process certifier (`Go TCP P99 = 6.881 ms`, `PHASE_4_CAPSTONE_COMPLETED`).
* 👉 **[`phase4_capstone_test.go`](./phase4_capstone_test.go):** Master Phase 4 Gateway integration suite (`Pillars 1-4` CircuitBreaker recovery + `320` checkouts, `FraudAI_P99 = 1.212 ms`).
* 👉 **[`internal/ws/`](./internal/ws/README.md):** Phase 5 Days 59–60 pure-Go RFC 6455 codec, concurrent WebSocket Hub (`GET /ws`, `POST /v1/ws/probe?scenario=burst`), & sliding P50/P95/P99 latency metrics (`GET /v1/ops/metrics`).
* 👉 **[`internal/triage/`](./internal/triage/README.md):** Phase 5 Day 61 thread-safe flagged `REVIEW`/`DECLINED` queue (`QueueStore`), `/v1/explain` SHAP hydration, `GET /v1/triage/queue`, `POST /v1/triage/cases/{id}/verdict` -> `fraud_reviews` SQL persistence.
* 👉 **[`ws_day59_test.go`](./ws_day59_test.go):** Gateway `/v1/payments -> /ws` real-time push, burst telemetry, & `/v1/ops/metrics` integration suite.
* 👉 **[`triage_day61_test.go`](./triage_day61_test.go):** End-to-end Day 61 integration suite verifying `POST /v1/payments` (`REVIEW`) -> WebSocket SHAP factor push -> `/v1/triage/*` -> `CONFIRMED_FRAUD` broadcast.

---

<div align="center">

<p align="center">
  <img src="../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

</div>
