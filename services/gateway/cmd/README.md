<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# 🛠️ NOVARIS Gateway CLI Suite (`/services/gateway/cmd`)
### Developer Utilities, Cryptographic Token Generation & Request Signing Tools

<p align="center">
  <img src="https://img.shields.io/badge/Phase_1_Capstone-COMPLETED_(100%25_Verified)-00C853?style=flat-square&logo=checkbox&logoColor=white" alt="Phase 1 Capstone" />
  <img src="https://img.shields.io/badge/Phase_2_Capstone-COMPLETED_(100%25_Verified)-00E676?style=flat-square&logo=apachekafka&logoColor=white" alt="Phase 2 Capstone" />
  <img src="https://img.shields.io/badge/Phase_3_Capstone-COMPLETED_(10x_Zero_Race)-00E676?style=flat-square&logo=shield&logoColor=white" alt="Phase 3 Capstone" />
  <img src="https://img.shields.io/badge/Language-Go_1.22+-00ADD8?style=flat-square&logo=go&logoColor=white" alt="Go" />
  <img src="https://img.shields.io/badge/Pattern-cmd_Standard_Layout-00C853?style=flat-square&logo=gitbook&logoColor=white" alt="Pattern" />
  <img src="https://img.shields.io/badge/Security-JWT_+_HMAC--SHA256-7C4DFF?style=flat-square&logo=jsonwebtokens&logoColor=white" alt="Security" />
  <img src="https://img.shields.io/badge/Environment-Local_Dev_%26_CI-FFA000?style=flat-square&logo=gnubash&logoColor=white" alt="Env" />
</p>

---

</div>

## 📌 Directory Purpose & Go Project Layout

The `cmd/` directory adheres to the **Standard Go Project Layout** (`golang-standards/project-layout`). In idiomatic Go architecture:
* Each subdirectory under `cmd/` represents an **independent executable binary** (package `main`).
* Code inside `cmd/` acts as thin client or CLI wrappers that import reusable business and cryptographic logic from `internal/`.
* Code here is designed for developer testing, automated continuous integration (CI) probes, and operational troubleshooting.

---

## 🧰 Available CLI Utilities

```
services/gateway/cmd/
├── e2eprobe/         # End-to-end API contract verification runner (Day 11)
│   ├── main.go
│   ├── main_test.go
│   └── README.md
├── gentoken/         # Mints cryptographically signed JWT Bearer tokens (Day 2)
│   ├── main.go
│   └── README.md
├── signrequest/      # Computes canonical HMAC-SHA256 signatures over request bodies (Day 3)
│   ├── main.go
│   └── README.md
├── verifyopenapi/    # Validates OpenAPI 3.0 schema conformance & status codes (Day 12)
│   ├── main.go
│   ├── main_test.go
│   └── README.md
├── verifyschema/     # Verifies database schema, composite indexes & migration compliance (Day 5, 10)
│   ├── main.go
│   ├── main_test.go
│   └── README.md
├── loadtest/         # High-concurrency load generator & tail latency benchmark (Day 13)
│   ├── main.go
│   ├── main_test.go
│   └── README.md
├── phase1audit/      # Phase 1 Capstone automated audit & certification runner (Day 14)
│   ├── main.go
│   ├── main_test.go
│   └── README.md
├── verifykafka/      # Phase 2 Day 15 Kafka cluster & streaming core verification CLI
│   ├── main.go
│   └── README.md
├── verifyproducer/   # Phase 2 Day 16 Kafka producer & event visibility verification CLI
│   ├── main.go
│   ├── main_test.go
│   └── README.md
├── verifyconsumer/   # Phase 2 Day 17 Kafka consumer & in-order audit verification CLI
│   ├── main.go
│   ├── main_test.go
│   └── README.md
├── verifyoutbox/     # Phase 2 Day 18 Transactional Outbox & simulated crash recovery verifier
│   ├── main.go
│   ├── main_test.go
│   └── README.md
├── verifyredis/      # Phase 2 Day 19 Redis fundamentals, atomic SETNX & TTL verifier
│   ├── main.go
│   ├── main_test.go
│   └── README.md
├── verifyvelocity/   # Phase 2 Day 20 Redis sliding-window velocity counters & feature cache verifier
│   ├── main.go
│   ├── main_test.go
│   └── README.md
├── week3audit/       # Phase 2 Day 21 Master Week 3 Retrospective Milestone & Pipeline Certifier
│   ├── main.go
│   ├── main_test.go
│   └── README.md
├── verifydlq/        # Phase 2 Day 22 Dead Letter Queue (DLQ) & Tiered Backoff verifier
│   ├── main.go
│   ├── main_test.go
│   └── README.md
├── verifyredlock/    # Phase 2 Day 23 Redis Redlock & Distributed Mutex verifier
│   ├── main.go
│   └── README.md
├── verifysettlement/ # Phase 2 Day 24 Kafka-Driven Settlement & Event-Driven Refactor verifier
│   ├── main.go
│   └── README.md
├── verifyenrichment/ # Phase 2 Day 25 Feature Enrichment Service & Feast Online Store verifier
│   ├── main.go
│   └── README.md
├── verifyordering/   # Phase 2 Day 26 Partitioning & Per-Account FIFO Ordering verifier
│   ├── main.go
│   └── README.md
├── verifystreamload/ # Phase 2 Day 27 Full-Flow Streaming Load Certifier (>5,000 msgs/sec)
│   ├── main.go
│   └── README.md
├── phase2audit/      # Phase 2 Day 28 Capstone Automated 5-Criteria Certifier (Streaming Core Complete)
│   ├── main.go
│   ├── main_test.go
│   └── README.md
├── verifycap/        # Phase 3 Day 29 CAP Theorem & Concurrency Theory Verifier CLI
│   ├── main.go
│   ├── main_test.go
│   └── README.md
└── README.md         # This master CLI documentation
```

### 🧭 Subfolder Documentation Directory:
* 🔍 **[cmd/e2eprobe](./e2eprobe/README.md):** Automated black-box API contract probe runner.
* 🔑 **[cmd/gentoken](./gentoken/README.md):** RFC 7519 HMAC-SHA256 JWT minting utility.
* ✍️ **[cmd/signrequest](./signrequest/README.md):** RFC 2104 HMAC-SHA256 request signing and replay test tool.
* 🗄️ **[cmd/verifyschema](./verifyschema/README.md):** PostgreSQL schema compliance and static DDL validator.
* 📑 **[cmd/verifyopenapi](./verifyopenapi/README.md):** OpenAPI 3.0.3 contract gatekeeper and status code auditor.
* 🚀 **[cmd/loadtest](./loadtest/README.md):** High-concurrency worker pool load tester and OCC benchmark.
* 🎖️ **[cmd/phase1audit](./phase1audit/README.md):** Phase 1 Capstone automated audit and milestone certifier.
* ⚡ **[cmd/verifykafka](./verifykafka/README.md):** Phase 2 Kafka KRaft cluster diagnostic and partition routing tool.
* 📤 **[cmd/verifyproducer](./verifyproducer/README.md):** Phase 2 Kafka Producer diagnostic, event publisher and visibility audit tool.
* 📥 **[cmd/verifyconsumer](./verifyconsumer/README.md):** Phase 2 Kafka Consumer diagnostic, in-order FIFO audit and manual offset verifier.
* 📬 **[cmd/verifyoutbox](./verifyoutbox/README.md):** Phase 2 Transactional Outbox diagnostic, atomic dual-write and crash recovery verifier.
* ⚡ **[cmd/verifyredis](./verifyredis/README.md):** Phase 2 Redis diagnostic, atomic SETNX mutual exclusion and TTL expiration verifier.
* 📈 **[cmd/verifyvelocity](./verifyvelocity/README.md):** Phase 2 Redis sliding-window velocity counters and live feature cache verifier.
* 🎖️ **[cmd/week3audit](./week3audit/README.md):** Phase 2 Day 21 Master Week 3 Retrospective Milestone & FinTech Triad Pipeline Certifier.
* 🛡️ **[cmd/verifydlq](./verifydlq/README.md):** Phase 2 Day 22 Dead Letter Queue (DLQ) diagnostic, tiered retry progression and poison pill verifier.
* 🔒 **[cmd/verifyredlock](./verifyredlock/README.md):** Phase 2 Day 23 Redis Redlock diagnostic, majority quorum consensus, account mutex and concurrency defense verifier.
* ⚡ **[cmd/verifysettlement](./verifysettlement/README.md):** Phase 2 Day 24 Kafka-Driven Settlement diagnostic, direct-call bypass, consumer group and ledger commitment verifier.
* 🧠 **[cmd/verifyenrichment](./verifyenrichment/README.md):** Phase 2 Day 25 Feature Enrichment Service, Feast online store and graceful fallback verifier.
* 🧭 **[cmd/verifyordering](./verifyordering/README.md):** Phase 2 Day 26 Partitioning & Ordering Guarantees (`account_id` FIFO & Outbox affinity) verifier.
* 🚀 **[cmd/verifystreamload](./verifystreamload/README.md):** Phase 2 Day 27 Full-Flow Integration & Load Certifier (`>5,000 msgs/sec` sustained).
* 🏆 **[cmd/phase2audit](./phase2audit/README.md):** Phase 2 Day 28 Capstone Review & Automated 5-Criteria Streaming Core Certifier.
* 🧠 **[cmd/verifycap](./verifycap/README.md):** Phase 3 Day 29 Distributed Systems Theory (CAP Theorem & Race Conditions) verifier.
* 🌐 **[cmd/week9audit](./week9audit/README.md):** Phase 5 Day 62 Week 9 Frontend Core Review (`6/6` RFC 6455 + SHAP + Zero-Refresh) certifier.
* 🏆 **[cmd/phase5audit](./phase5audit/README.md):** Phase 5 Day 70 Capstone Sign-Off (`6/6` Bi-Directional WS Push, `60/60` Fan-Out, ECharts, SHAP, Airflow, MLflow, Drift & `ADR-0020`) certifier.

---

## 1. `gentoken` — Developer JWT Minting Engine

Located at [`cmd/gentoken/main.go`](./gentoken/main.go), this utility generates signed HMAC-SHA256 JSON Web Tokens (RFC 7519) on demand.

### Supported CLI Flags:
| Flag | Type | Default | Description |
| :--- | :---: | :---: | :--- |
| `-merchant` | `string` | `merchant_123` | Merchant identifier embedded in the token payload (`merchant_id` and `sub`). |
| `-role` | `string` | `merchant` | Access control role (`merchant`, `admin`, `settlement_worker`). |
| `-mins` | `int` | `60` | Validity duration in minutes. |
| `-expired` | `bool` | `false` | Generates a deliberately expired token (10 minutes in the past) for negative testing. |

### Usage Examples:
```bash
# Generate a standard merchant token valid for 15 minutes
go run cmd/gentoken/main.go -merchant merchant_stripe_live -role merchant -mins 15

# Generate an admin token for audit inspection
go run cmd/gentoken/main.go -merchant merchant_super_admin -role admin

# Generate a deliberately expired token to verify HTTP 401 Unauthorized handling
go run cmd/gentoken/main.go -expired
```

---

## 2. `signrequest` — Developer HMAC-SHA256 Request Signer

Located at [`cmd/signrequest/main.go`](./signrequest/main.go), this utility simulates a merchant client SDK by constructing the canonical payload (`<timestamp>.<raw_body>`) and computing the hex-encoded HMAC-SHA256 digest using the shared secret.

### Supported CLI Flags:
| Flag | Type | Default | Description |
| :--- | :---: | :---: | :--- |
| `-body` | `string` | `{"amount_cents":5000,"recipient":"merchant_456"}` | Raw JSON request body to sign. |
| `-offset` | `int64` | `0` | Offset in seconds applied to the timestamp (e.g. `-600` simulates a 10-minute stale replay attack). |
| `-secret` | `string` | `""` | Custom HMAC secret (defaults to `HMAC_SECRET` env var or dev fallback). |
| `-tamper` | `bool` | `false` | Computes signature over original body, but emits a modified body to verify tamper rejection. |

### Usage Examples:
```bash
# Compute HMAC signature for default payload and print ready-to-run curl command
go run cmd/signrequest/main.go

# Sign a custom settlement payload
go run cmd/signrequest/main.go -body '{"amount_cents":100000,"recipient":"vendor_xyz"}'

# Simulate a Replay Attack (generates timestamp 600s in the past)
go run cmd/signrequest/main.go -offset -600

# Simulate In-Flight Tampering (computes signature on $50, outputs $50,000 payload)
go run cmd/signrequest/main.go -tamper
```

---

## 3. `verifyschema` — Database Schema & Migration Verifier

Located at [`cmd/verifyschema/main.go`](./verifyschema/main.go), this utility validates that the live PostgreSQL instance or offline SQL migration files strictly match the NOVARIS SRS Capstone Blueprint:
* Confirms the existence of all 7 core tables: `accounts`, `transactions`, `journal_entries`, `outbox`, `fraud_reviews`, `feature_snapshots`, and `idempotency_keys` (Day 10).
* Checks column data types, JSONB binary storage format, and CHECK constraints.
* Validates composite B-Tree indexes (`idx_feature_snapshots_account_time`, `idx_idemp_expires_at`).

### Supported CLI Flags:
| Flag | Type | Default | Description |
| :--- | :---: | :---: | :--- |
| `-offline` | `bool` | `false` | Executes deterministic static analysis over SQL migration files without requiring a running database. |
| `-sql` | `string` | `""` | Optional explicit path to an individual SQL migration file to inspect. |

### Usage Examples:
```bash
# Run static migration verification (ideal for CI/CD and offline development)
go run cmd/verifyschema/main.go -offline

# Verify live schema against running PostgreSQL container
go run cmd/verifyschema/main.go

# Run automated Go unit test suite
go test -v ./cmd/verifyschema
```

---

## 4. `e2eprobe` — End-to-End API Contract Verification Probe (Day 11)

Located at [`cmd/e2eprobe/main.go`](./e2eprobe/main.go), this interactive CLI test runner validates that a running gateway instance fulfills all Day 11 API contract specifications in sequence:
* Probes `/healthz` liveness and `/` service discovery.
* Verifies missing authentication defense (HTTP 401).
* Mints valid JWT, signs canonical body with HMAC-SHA256, and executes end-to-end payment settlement (HTTP 200).
* Fires immediate network retry with identical `Idempotency-Key` and verifies cached response with `Idempotent-Replayed: true` (HTTP 200).
* Attempts key reuse with mismatched payload and confirms security halt (HTTP 422).
* Asserts missing idempotency key rejection (HTTP 400).

### Supported CLI Flags:
| Flag | Type | Default | Description |
| :--- | :---: | :---: | :--- |
| `-url` | `string` | `http://localhost:8080` | Target gateway base URL. |
| `-merchant` | `string` | `c0000000-0000-0000-0000-000000000001` | Payer merchant account UUID. |
| `-recipient` | `string` | `c0000000-0000-0000-0000-000000000002` | Payee recipient account UUID. |
| `-amount` | `int64` | `5000` | Transfer magnitude in integer cents ($50.00 = 5000). |

### Usage Examples:
```bash
# Run probe sequence against local gateway on port 8080
go run cmd/e2eprobe/main.go

# Probe custom staging environment
go run cmd/e2eprobe/main.go -url https://staging-gateway.novaris.io

# Run automated Go unit test suite
go test -v ./cmd/e2eprobe
```

---

## 5. `verifyopenapi` — OpenAPI 3.0 Contract Verification Validator

Validates machine-readable OpenAPI schemas (`api/openapi.json`) statically against NOVARIS platform standards before deployment.

### Features:
1. **OAS Version Conformance:** Asserts specification version `3.0.x`.
2. **Metadata Integrity:** Verifies title, contact details, and server specifications.
3. **Mandatory Ingress Coverage:** Asserts presence of `/healthz`, `/`, `/openapi.json`, `/docs`, and `/v1/payments`.
4. **Complete Status Code Taxonomy:** Enforces documentation for all 7 standard HTTP response codes (`200`, `400`, `401`, `409`, `422`, `429`, `500`).
5. **Component Model Auditing:** Verifies presence of `PaymentRequest`, `PaymentReceipt`, `HealthResponse`, `RootDiscoveryResponse`, and `ErrorResponse`.

### Usage Examples:
```bash
# Validate default OpenAPI JSON specification
go run cmd/verifyopenapi/main.go

# Validate custom spec path
go run cmd/verifyopenapi/main.go -spec ../../api/openapi.json

# Run unit tests
go test -v ./cmd/verifyopenapi/...
```

---

## 6. `loadtest` — High-Concurrency Load Testing Engine & Hot-Wallet Stress Generator (Day 13)

Located at [`cmd/loadtest/main.go`](./loadtest/main.go), this high-throughput, native Go load testing utility executes concurrent stress tests against a live gateway instance:
* **Zero External Dependencies:** Built with pure Go standard library; runs immediately without installing k6 or Node.js.
* **Worker Pool Concurrency:** Spawns configurable worker goroutines (`-workers 50` or `-workers 100`) fed by thread-safe job channels.
* **Hot-Wallet Database Contention:** Stresses Optimistic Concurrency Control (OCC) version increments by directing all workers at the exact same account UUID.
* **Multi-Tenant Rate Limiting:** Simulates distinct merchant identities to evaluate per-merchant token-bucket isolation.
* **High-Precision Telemetry:** Measures nanosecond socket turnaround times to report min, average, p50 (median), p90, p95, p99, and max latency percentiles alongside full HTTP status code distributions (200, 400, 401, 409, 422, 429, 500).

### Supported CLI Flags:
| Flag | Type | Default | Description |
| :--- | :---: | :---: | :--- |
| `-url` | `string` | `http://localhost:8080` | Target gateway base URL. |
| `-workers` | `int` | `50` | Number of concurrent worker goroutines. |
| `-requests` | `int` | `250` | Total number of payment transactions to dispatch. |
| `-hotwallet` | `bool` | `true` | Direct all workers at the same hot-wallet account. |
| `-tenants` | `int` | `1` | Number of distinct merchant tenants (when `-hotwallet=false`). |
| `-amount` | `int64` | `100` | Transfer magnitude in integer cents ($1.00 = 100). |
| `-timeout` | `int` | `10` | Per-request client timeout in seconds. |

### Usage Examples:
```bash
# Quick verification: 50 concurrent workers, 250 total payment transactions
go run cmd/loadtest/main.go -workers 50 -requests 250

# Extreme hot-wallet stress test: 100 concurrent workers hitting 1 wallet
go run cmd/loadtest/main.go -workers 100 -requests 1000 -hotwallet

# Multi-tenant distributed test across 10 distinct merchants
go run cmd/loadtest/main.go -workers 50 -requests 500 -hotwallet=false -tenants 10

# Run automated unit test suite
go test -v ./cmd/loadtest/...
```

---

## 7. `cmd/phase1audit`: Phase 1 Capstone Milestone Certification Runner (Day 14)

### Purpose:
The `phase1audit` utility programmatically validates that NOVARIS satisfies all five core deliverables of **Phase 1: The Core Ledger Engine**:
1. **Criterion 1:** Go Gateway 5-Layer Security Perimeter (JWT Auth, HMAC Signatures, Token-Bucket Rate Limiter).
2. **Criterion 2:** Full PostgreSQL Double-Entry Ledger Schema (5 Core Tables, Integer Cents, Constraints).
3. **Criterion 3:** Atomic ACID Settlement Engine (Balanced Journal Entries, Rollback Safety Nets).
4. **Criterion 4:** Idempotency Deduplication & DB-Level OCC (SHA-256 Hashes, Monotonic Version CAS).
5. **Criterion 5:** 100 Concurrent Unit Tests with Zero Race Conditions.

### Supported CLI Flags:
| Flag | Type | Default | Description |
| :--- | :---: | :---: | :--- |
| `-json` | `bool` | `false` | Output audit report as machine-readable JSON for CI/CD pipelines. |

### Usage Examples:
```bash
# Run interactive ANSI terminal audit
go run cmd/phase1audit/main.go

# Output machine-readable JSON certificate for CI/CD
go run cmd/phase1audit/main.go -json

# Run unit test harness for the audit CLI
go test -v ./cmd/phase1audit/...
```

---

## 8. `verifykafka` — Kafka Cluster & Streaming Verification CLI (Phase 2, Day 15)

Located at [`cmd/verifykafka/main.go`](./verifykafka/main.go), this diagnostic tool audits the Phase 2 Kafka event backbone:
* **KRaft Quorum Health:** Validates TCP connectivity, queries controller node IDs, and audits registered active brokers.
* **Canonical Topic Provisioning:** Idempotently ensures all 6 core Novaris streaming topics (`novaris.tx.initiated`, `settled`, `failed`, `dlq`, `retry.1`, `retry.2`) exist with 3 partitions.
* **Deterministic Partition Routing Proof:** Mathematically verifies that transactions for a given account key consistently map to the identical partition ($P = |\text{Murmur2}(\text{Key})| \pmod 3$) preserving per-account FIFO invariants.
* **Diagnostic Probe Write Path:** Publishes an authentic probe event and validates synchronous broker Leader ACK.

### Supported CLI Flags:
| Flag | Type | Default | Description |
| :--- | :---: | :---: | :--- |
| `-brokers` | `string` | `localhost:9092` | Comma-separated list of target Kafka brokers. |
| `-client-id` | `string` | `novaris-verifykafka-cli` | Client identifier string sent during TCP wire handshakes. |
| `-json` | `bool` | `false` | Emits full audit findings as machine-readable JSON for CI/CD pipelines. |

### Usage Examples:
```bash
# Run interactive ANSI terminal audit against local KRaft cluster
go run cmd/verifykafka/main.go

# Export machine-readable JSON audit report
go run cmd/verifykafka/main.go -json
```

---

## 9. `verifyproducer` — Kafka Producer & Event Visibility Verification CLI (Phase 2, Day 16)

Located at [`cmd/verifyproducer/main.go`](./verifyproducer/main.go), this diagnostic tool certifies the Day 16 milestone by turning a payment request into a durable event on Kafka and confirming that events are **visible in the Kafka topic**:
* **Direct Event Production:** Serializes and publishes strongly-typed `TransactionInitiatedEvent` records to `novaris.tx.initiated` with Murmur2 deterministic partition keys.
* **Topic Visibility Audit:** Reads committed events directly back from the physical partition log using a lightweight reader to prove end-to-end event visibility.
* **Schema & Financial Invariant Validation:** Asserts 100% field parity across EventID, TransactionID, AmountCents, and Payer Account UUID.

### Supported CLI Flags:
| Flag | Type | Default | Description |
| :--- | :---: | :---: | :--- |
| `-brokers` | `string` | `localhost:9092` | Comma-separated list of target Kafka brokers. |
| `-topic` | `string` | `novaris.tx.initiated` | Target event topic for verification. |
| `-amount` | `int64` | `12500` | Payment magnitude in integer cents ($125.00 = 12500). |
| `-payer` | `string` | `c0000000-0000-0000-0000-000000000001` | Payer account UUID (Kafka Partition Key). |
| `-json` | `bool` | `false` | Emits full audit findings as machine-readable JSON for CI/CD pipelines. |

### Usage Examples:
```bash
# Run interactive ANSI terminal audit
go run cmd/verifyproducer/main.go

# Export machine-readable JSON audit report
go run cmd/verifyproducer/main.go -json
```

---

## 10. `verifyconsumer` — Kafka Consumer & In-Order Audit Engine (Day 17)

The `verifyconsumer` CLI is the dedicated diagnostic tool developed for **Phase 2 Day 17 (Kafka Consumer)**. It executes an end-to-end verification proving that consumer groups reliably read every published event in strict FIFO chronological sequence without message loss and commit offsets back to Kafka.

### Key Capabilities:
* **Broker & Group Handshake:** Probes TCP reachability and initializes dynamic consumer groups (`novaris-verifyconsumer-<uuid>`).
* **Sequential Batch Production:** Emits $N$ sequentially numbered events using a fixed Payer Account UUID, guaranteeing single-partition alignment.
* **In-Order FIFO Audit (Day 17 Outcome):** Reads the event batch, asserts that sequence numbers are strictly monotonic ($1 \rightarrow 2 \rightarrow 3 \rightarrow 4 \rightarrow 5$), and asserts zero message loss.
* **Offset Commit Proving:** Confirms offset checkpoints are durably registered in Kafka's `__consumer_offsets`.

### Supported CLI Flags:
| Flag | Type | Default | Description |
| :--- | :---: | :---: | :--- |
| `-brokers` | `string` | `localhost:9092` | Comma-separated list of target Kafka brokers. |
| `-topic` | `string` | `novaris.tx.initiated` | Target event topic for verification. |
| `-events` | `int` | `5` | Number of sequential events to publish and verify. |
| `-payer` | `string` | `c0000000-0000-0000-0000-000000000088` | Payer account UUID (Kafka Partition Key). |
| `-json` | `bool` | `false` | Emits full audit findings as machine-readable JSON for CI/CD pipelines. |

### Usage Examples:
```bash
# Run interactive ANSI terminal consumer audit
go run cmd/verifyconsumer/main.go

# Export machine-readable JSON audit report
go run cmd/verifyconsumer/main.go -json

# Verify 20-event high-volume stream
go run cmd/verifyconsumer/main.go -events 20
```

---

## 11. Transactional Outbox & Simulated Crash Recovery Verifier (`cmd/verifyoutbox`)

The `verifyoutbox` CLI is the dedicated diagnostic tool developed for **Phase 2 Day 18 (Transactional Outbox)**. It executes an end-to-end 5-stage automated audit proving that events are atomically enlisted within database transactions, safely polled by background relays using `FOR UPDATE SKIP LOCKED`, and that **zero events are dropped or duplicated** even when a worker process suffers a catastrophic mid-flight crash.

### Key Capabilities:
* **Infrastructure Health Check:** Validates live PostgreSQL and Kafka reachability, with automatic fallback to deterministic memory simulation (`-offline`).
* **Atomic Dual-Write Isolation:** Proves that an aborted transaction rolls back both ledger mutations and outbox records simultaneously.
* **Relay Sweep Verification:** Verifies background polling, Murmur2 partition key alignment, and `status = 'PUBLISHED'` transitions.
* **Simulated Crash Fault Injection (Day 18 Outcome):** Injects a mid-flight crash hook between Kafka publish and database status commit, asserting that a replacement worker recovers and completes the stream with **zero lost events**.
* **Downstream Deduplication Audit:** Confirms that re-transmitted messages are recognized and safely deduplicated by downstream idempotent consumers.

### Supported CLI Flags:
| Flag | Type | Default | Description |
| :--- | :---: | :---: | :--- |
| `-brokers` | `string` | `localhost:9092` | Comma-separated list of target Kafka brokers. |
| `-topic` | `string` | `novaris.tx.initiated` | Target event topic for verification. |
| `-count` | `int` | `5` | Number of transactions to test. |
| `-offline` | `bool` | `true` | Runs hermetic in-memory simulation without external infrastructure. |
| `-json` | `bool` | `false` | Emits full audit findings as machine-readable JSON for CI/CD pipelines. |

### Usage Examples:
```bash
# Run 5-stage automated crash recovery diagnostic
go run cmd/verifyoutbox/main.go -offline -count=5

# Emit machine-readable JSON report
go run cmd/verifyoutbox/main.go -offline -json
```

---

## 12. Redis Fundamentals, Atomic Mutexes & TTL Verifier (`cmd/verifyredis`)

The `verifyredis` CLI is the dedicated diagnostic tool developed for **Phase 2 Day 19 (Redis Fundamentals)**. It executes an end-to-end 5-stage automated audit proving that the in-memory layer is reachable, that atomic `SETNX` mutual exclusion leases reject concurrent double-spends, and that keys expire cleanly according to Time-To-Live policies.

### Key Capabilities:
* **Infrastructure Reachability & RTT Benchmark:** Pings Redis with microsecond timing, reporting round-trip latency.
* **Key-Value CRUD Operations:** Validates `SET`, `GET`, and `DEL` with exact string and byte equality.
* **Atomic `SETNX` Concurrency Contest:** Simulates two worker pods competing for the same transaction lease; proves worker 1 wins (`true`) and worker 2 is rejected (`false`).
* **Time-To-Live (TTL) Lifecycle Audit:** Validates remaining duration queries, deadline countdowns, and automatic key eviction.
* **Atomic Numeric Counters:** Tests lock-free `INCR` and `INCRBY` arithmetic establishing the foundation for Day 20 sliding-window velocity checks.

### Supported CLI Flags:
| Flag | Type | Default | Description |
| :--- | :---: | :---: | :--- |
| `-addr` | `string` | `localhost:6379` | Network address of the target Redis server. |
| `-password` | `string` | `""` | AUTH secret for password-protected Redis instances. |
| `-db` | `int` | `0` | Logical database index (0-15). |
| `-offline` | `bool` | `false` | Forces in-memory hermetic simulation mode (zero external network dependencies). |
| `-json` | `bool` | `false` | Emits full audit findings as machine-readable JSON for CI/CD gates. |

### Usage Examples:
```bash
# Run 5-stage automated Redis diagnostic in offline simulation mode
go run cmd/verifyredis/main.go -offline

# Emit machine-readable JSON report
go run cmd/verifyredis/main.go -offline -json

# Probe live local Redis container
go run cmd/verifyredis/main.go -addr="localhost:6379"
```

---

## 13. `cmd/verifyvelocity`: Redis Velocity Counters & Feature Cache Verifier (Day 20)

The `verifyvelocity` CLI tool executes a comprehensive 5-stage health and precision diagnostic on the NOVARIS In-Memory Feature Cache (`VelocityTracker`), verifying sliding-window counters over Redis Sorted Sets (`ZSET`).

### Architectural Capabilities:
* **Sorted Set (ZSET) Capability Probe:** Validates sub-millisecond PING and Sorted Set primitive operations (`ZADD`, `ZCARD`).
* **Live Write-Through Ingestion:** Ingests $N$ sequential financial events, validating that the feature cache updates live on every event without touching PostgreSQL.
* **Sliding-Window Feature Precision:** Verifies mathematical accuracy of event count, rolling volume sum, arithmetic average, and velocity spike triggers.
* **Automatic Stale Event Eviction:** Simulates passage of time past the 5-minute rolling window and verifies `ZREMRANGEBYSCORE` boundary pruning removes expired events.
* **Multi-Account Isolation & Concurrency:** Firing concurrent transactions across multiple account IDs under load, validating strict tenant boundary separation and zero lost updates.

### Supported CLI Flags:
| Flag | Type | Default | Description |
| :--- | :---: | :---: | :--- |
| `-addr` | `string` | `localhost:6379` | Network address of the target Redis server. |
| `-password` | `string` | `""` | AUTH secret for password-protected Redis instances. |
| `-db` | `int` | `0` | Logical database index (0-15). |
| `-account` | `string` | `c0000000-0000-0000-0000-000000000020` | Account UUID target for velocity auditing. |
| `-window` | `duration` | `5m` | Sliding observation window duration. |
| `-count` | `int` | `8` | Number of synthetic payment events to record. |
| `-amount` | `int64` | `12500` | Integer cents per transaction ($125.00). |
| `-offline` | `bool` | `false` | Forces in-memory hermetic simulation mode (zero external network dependencies). |
| `-json` | `bool` | `false` | Emits full audit findings as machine-readable JSON for CI/CD gates. |

### Usage Examples:
```bash
# Run 5-stage automated velocity diagnostic in offline simulation mode
go run cmd/verifyvelocity/main.go -offline

# Emit machine-readable JSON report
go run cmd/verifyvelocity/main.go -offline -json

# Audit live Redis cluster with custom 5m window and 10 payments
go run cmd/verifyvelocity/main.go -addr="localhost:6379" -account="acc_merchant_01" -window=5m -count=10
```

---

## 14. `week3audit` — Phase 2 Week 3 Master Retrospective & FinTech Triad Certifier

Located at [`cmd/week3audit/main.go`](./week3audit/main.go), this master certification CLI executes an end-to-end regression audit across the entire Week 3 distributed streaming and in-memory caching pipeline (Days 15–20):
1. **Stage 1 (Day 15):** Kafka KRaft cluster reachability, topic topology, and deterministic Murmur2 partition hashing.
2. **Stage 2 (Day 16):** Strong-typed Go Kafka producer validation, event envelopes (`novaris.tx.initiated`), and micro-batch accumulator buffers.
3. **Stage 3 (Day 17):** Consumer Group coordination, in-order FIFO audit, and manual offset commit verification.
4. **Stage 4 (Day 18):** Transactional Outbox pattern, zero dual-write data drift, and simulated crash recovery.
5. **Stage 5 (Day 19):** Redis fundamentals, atomic mutual exclusion leases (`SETNX`), and monotonic Time-To-Live (`TTL`) expiration.
6. **Stage 6 (Day 20):** Redis Sorted Sets (`ZSET`) sliding-window velocity counters, sub-0.4ms feature caching, and boundary pruning.
7. **Stage 7 (Day 21 Master):** Concurrent FinTech Triad end-to-end integration handshake (Redis + PostgreSQL Outbox + Kafka).

### Supported CLI Flags:
| Flag | Type | Default | Description |
| :--- | :---: | :---: | :--- |
| `--offline` | `bool` | `false` | Force hermetic in-memory simulation mode (zero external network dependencies). |
| `--json` | `bool` | `false` | Emit machine-readable JSON report for automated CI/CD quality gates. |
| `--kafka-brokers` | `string` | `localhost:9092` | Target Kafka broker addresses (comma-separated). |
| `--redis-addr` | `string` | `localhost:6379` | Target Redis server address (`host:port`). |

### Usage Examples:
```bash
# Run interactive 7-stage master certification in hermetic simulation mode:
go run cmd/week3audit/main.go --offline

# Emit machine-readable JSON report for CI/CD gates:
go run cmd/week3audit/main.go --offline --json

# Audit live distributed infrastructure cluster:
go run cmd/week3audit/main.go --kafka-brokers="localhost:9092" --redis-addr="localhost:6379"
```

---

## 15. `verifyenrichment` — Phase 2 Day 25 Feature Enrichment Service & Feast Online Store Certifier

Located at [`cmd/verifyenrichment/main.go`](./verifyenrichment/main.go), this diagnostic CLI validates the decoupled Feast-compatible feature enrichment pipeline:
1. **Stage 1:** Feature Store Interface & Schema Contract Compliance (Feast-style multi-dimensional `EntityKeys` and `EnrichedTransactionEvent` validation).
2. **Stage 2:** Redis Online Feature Store Retrieval & Latency SLA ($< 1\text{ms}$ retrieval budget across Sorted Sets and Entity Hashes).
3. **Stage 3:** Feature Vector Attachment Invariant (Certified Lab L3: confirms 100% of transaction events receive a full 10-signal `FeatureVector`).
4. **Stage 4:** Resilient Graceful Degradation on Cache Miss / Timeout (simulated network failure, zero dropped transactions, `fallback_used: true`).
5. **Stage 5:** End-to-End Decoupled Pipeline (`novaris.tx.initiated` -> `FeatureEnricher` -> `novaris.tx.enriched` with `Key = PayerID`).

### Supported CLI Flags:
| Flag | Type | Default | Description |
| :--- | :---: | :---: | :--- |
| `-live` | `bool` | `false` | Enables live cluster mode targeting real Redis and Kafka brokers. |
| `-json` | `bool` | `false` | Emits machine-readable JSON certification telemetry for CI/CD gates. |
| `-redis` | `string` | `localhost:6379` | Target Redis server address (`host:port`). |
| `-kafka` | `string` | `localhost:9092` | Target Kafka broker address (`host:port`). |

### Usage Examples:
```bash
# Run 5-stage automated certification in hermetic simulation mode:
go run cmd/verifyenrichment/main.go

# Emit machine-readable JSON report:
go run cmd/verifyenrichment/main.go -json

# Verify against live Redis & Kafka cluster:
go run cmd/verifyenrichment/main.go -live -redis localhost:6379 -kafka localhost:9092
```

---

## 16. `verifyordering` — Phase 2 Day 26 Partitioning & Per-Account FIFO Ordering Certifier

Located at [`cmd/verifyordering/main.go`](./verifyordering/main.go), this diagnostic CLI certifies strict per-account chronological event ordering across partitioned Apache Kafka topics:
1. **Stage 1:** Canonical `account_id` Key Guards & Murmur2 Determinism across repeated probes.
2. **Stage 2:** Partition by `account_id` & Transactional Outbox Crash-Safety (Spaced Recall).
3. **Stage 3:** Multi-Partition Load Uniformity & Hot-Partition Skew Audit.
4. **Stage 4:** High-Concurrency Per-Account FIFO Ordering Under Load (Certified Lab L3).
5. **Stage 5:** Multi-Topic Pipeline Partition & `AccountSeq` Affinity (`tx.initiated` $\to$ `tx.enriched` $\to$ `tx.settled` & `tx.dlq`).

```bash
# Run 5-stage ordering certification CLI:
go run cmd/verifyordering/main.go

# Run custom stress topology and output JSON:
go run cmd/verifyordering/main.go -partitions 12 -accounts 50 -events 40 -json
```

---

## 17. `verifystreamload` — Phase 2 Day 27 Full-Flow Integration & Streaming Load Certifier

Located at [`cmd/verifystreamload/main.go`](./verifystreamload/main.go), this automated 5-stage diagnostic CLI certifies the Day 27 capstone performance outcome (**`>5,000 msgs/sec sustained`** across `Gateway -> Kafka -> Enrichment -> Settlement`):
1. **Stage 1:** Gateway Non-Blocking Event-Driven HTTP Ingestion Burst (`> 5,000 req/sec`).
2. **Stage 2:** Multi-Partition Kafka Commit Log Routing Throughput (`12` Murmur2 partitions, `P50/P95/P99`).
3. **Stage 3:** Full-Flow Integration Load (`Gateway -> Kafka -> Feature Enrichment -> Settlement`).
4. **Stage 4:** Zero-Drift Double-Entry Ledger Conservation & Per-Account FIFO Ordering Audit.
5. **Stage 5:** Sustained Multi-Window Endurance Check (confirming zero regression across consecutive load windows).

```bash
# Run default 5-stage full-flow streaming load certification (20,000 transactions):
go run ./cmd/verifystreamload

# Run high-density 50,000 tx burst with JSON CI gate telemetry:
go run ./cmd/verifystreamload -messages 50000 -partitions 12 -workers 24 -min-rate 5000 -json
```

---

## 18. `phase2audit` — Phase 2 Day 28 Capstone 5-Criteria Streaming Core Certifier

Located at [`cmd/phase2audit/main.go`](./phase2audit/main.go), this automated milestone binary certifies completion of **Phase 2: The Event-Driven Backbone (Days 15–28)**:
1. **`CAP-P2-01`:** Canonical Kafka topic catalog + Gateway event publishing + Murmur2 `account_id` partitioning.
2. **`CAP-P2-02`:** Transactional Outbox Pattern + simulated relay crash recovery (`0` dropped events).
3. **`CAP-P2-03`:** Redis `ZSET` velocity counters + 5-node Redlock `AccountMutex` serialization (`0%` balance drift).
4. **`CAP-P2-04`:** Confluent exponential backoff retry escalation + 0-retry immediate poison-pill DLQ isolation.
5. **`CAP-P2-05`:** Full-flow throughput bench (`>5,000 msgs/sec` verified), double-entry conservation, FIFO ordering, and Phase 2 repository file verification.

```bash
# Run interactive 5-criteria Phase 2 Capstone certification:
go run ./services/gateway/cmd/phase2audit

# Emit JSON certificate for CI/CD quality gates:
go run ./services/gateway/cmd/phase2audit -messages 25000 -json
```

---

## 19. `week9audit` — Phase 5 Day 62 Week 9 Frontend Core Review Certifier

Located at [`cmd/week9audit/main.go`](./week9audit/main.go) ([`week9audit/README.md`](./week9audit/README.md)), this 6-stage automated CLI verifies **Days 57–61 (`Frontend core functional`)** end-to-end:
1. **`W9-01`:** Verifies all 10 core React 19 / TypeScript / Tailwind / ECharts / SHAP modules cleanly exist on disk.
2. **`W9-02`:** Real loopback TCP RFC 6455 `/ws` handshake -> unsolicited `ws.hello` -> masked `client.ping -> server.pong` echo.
3. **`W9-03`:** Validates Day 60 `OpsMetricsTracker` `P50 <= P95 <= P99` invariants & `<= 12.0 ms` SLA tracking.
4. **`W9-04`:** Proves Day 61 `CLEARED` bypass, `REVIEW` queue capture, descending `|phi_j|` rank, `phi_0 + sum(phi_j)` exactness, and sticky `CONFIRMED_FRAUD` immunity against stale WS replays.
5. **`W9-05`:** Broadcasts `90` zero-refresh frames simultaneously across `3` active WebSocket clients (`0` drops).
6. **`W9-06`:** Verifies [`ADR-0019`](../../../docs/adr/0019-week9-frontend-core-architecture-and-review-signoff.md) & emits **`WEEK_9_FRONTEND_CORE_FUNCTIONAL`**.

```bash
go run ./cmd/week9audit -json
```

---

## 20. `phase5audit` — Phase 5 Day 70 Capstone Master Certifier

Located at [`cmd/phase5audit/main.go`](./phase5audit/main.go) ([`phase5audit/README.md`](./phase5audit/README.md)), this 6-stage automated CLI certifies **all 5 Phase 5 Deliverables + Milestone Target (`Real-time bi-directional push verified end-to-end.`)**:
1. **`P5-CAP-01`:** React 19, TypeScript, ECharts, SHAP Triage, Checkout Simulator & MLOps UI module check.
2. **`P5-CAP-02`:** Real RFC 6455 `/ws` handshake + bi-directional `client.ping -> server.pong`, `client.emit_probe -> tx.event`, & `60/60` zero-drop 3-tab fan-out.
3. **`P5-CAP-03`:** Ops quantiles (`P50 <= P95 <= P99 <= 12.0ms`), `CLEARED` triage bypass, ranked `|phi_j|` TreeSHAP additivity, & sticky `CONFIRMED_FRAUD` verdict preservation.
4. **`P5-CAP-04`:** Scheduled Airflow DAGs, Day 66 nightly retraining (`PR-AUC >= 0.80`), & MLflow Registry `@production` version tracking.
5. **`P5-CAP-05`:** Evidently AI drift HTML/JSON reports, Day 69 zero-downtime hot-reload receipt, & Day 70 `6/6` Python capstone report.
6. **`P5-CAP-06`:** [`ADR-0020`](../../../docs/adr/0020-phase5-capstone-signoff-and-phase6-cloud-sre-blueprint.md) & [`Phase_6_Cloud_and_SRE`](../../../bin/Daily_Actions/Phase_6_Cloud_and_SRE/README.md) Weeks 11–12 blueprint presence.

```bash
go run ./cmd/phase5audit -json
```

---

## 🔒 Security Best Practices for Local Development

1. **Fallback Secrets:** If `JWT_SECRET` or `HMAC_SECRET` environment variables are omitted, both utilities fall back to predefined development keys.
2. **Production Isolation:** In staging and production environments, real merchant secrets **must never be committed to source code or hardcoded**. Secrets must be injected via AWS Secrets Manager, HashiCorp Vault, or Kubernetes Secrets.
3. **Canonical Consistency:** Both `signrequest` and the gateway's `HMACMiddleware` compute signatures over the exact byte sequence `<timestamp>.<raw_body>`. Modifying whitespace, key order, or line endings in transit breaks canonical alignment.

---

<div align="center">

<!-- Bottom Banner -->
<p align="center">
  <img src="../../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

### 🎓 NOVARIS API Gateway Developer Tooling
*Standard Go Project Layout • Cryptographic Utilities*

</div>
