# ADR-0010: Full-Flow Streaming Load Testing & Open-Loop k6 SLA Gates

**Date:** 2026-12-01  
**Status:** Accepted  
**Phase / Milestone:** Phase 2 — Week 4, Day 27 (`Integration + Load Test`)  
**Authors:** NOVARIS Core Engineering  

---

## 1. Context

Across Days 15–26, NOVARIS transitioned its core settlement path from a Phase 1 synchronous, blocking database-locking monolith into an asynchronous, event-driven pipeline:

```text
API Gateway (Edge Validation)
   ──► Apache Kafka (novaris.tx.initiated, Murmur2 Partitioned by account_id)
       ──► Feature Enrichment Service (Redis Online Feature Vectors -> tx.enriched)
           ──► Settlement Worker Pool (Consumer Group + Double-Entry OCC + Redlock -> tx.settled)
```

Before advancing to Phase 2 capstone hardening (Day 28), engineering needed empirical proof that the **entire integrated pipeline**—not isolated unit functions—sustains **more than 5,000 messages per second (`>5,000 msgs/sec`)** without:
1. **Coordinated Omission:** Hidden client stalls making a failing, queued system appear artificially healthy under closed-loop benchmarks.
2. **Tail-Latency Explosions:** Acceptable P50 latency masking P99 pauses caused by lock contention, GC churn, or uneven partition keys.
3. **Accounting Drift or FIFO Violations:** Money creation/loss or out-of-order balance updates under multi-thousand TPS saturation.

---

## 2. Decision

We adopted a **dual-harness load certification architecture** combining:

1. **Open-Loop Grafana k6 HTTP/Pipeline Stress Suite ([`loadtests/k6_streaming_pipeline.js`](../../loadtests/k6_streaming_pipeline.js)):**
   - Uses k6's **`constant-arrival-rate`** executor (open-loop) rather than closed-loop VU iteration loops, explicitly firing **6,000 iterations/sec** (`TARGET_RATE=6000`) to test above the **5,000 msgs/sec** floor regardless of backend stall duration.
   - Injects `X-Novaris-Mode: event-driven`, dynamic HS256 JWT tokens, and HMAC-SHA256 request signatures, enforcing hard SLA thresholds (`iterations rate >= 5000`, `p(95) < 50ms`, `http_req_failed rate < 0.01`).

2. **Hermetic Native Go Full-Flow Load Engine & CLI Certifier:**
   - **Reusable Streaming Engine** ([`services/gateway/internal/streaming/loadgen.go`](../../services/gateway/internal/streaming/loadgen.go)): Multi-producer, multi-partition (`Murmur2` by `account_id`) commit-log and consumer-worker harness measuring P50/P90/P95/P99 latency and running `VerifyAccountStreamOrdering` automatically on every run.
   - **5-Stage Automated Load Certifier CLI** ([`services/gateway/cmd/verifystreamload/main.go`](../../services/gateway/cmd/verifystreamload/main.go)): Certifies Gateway non-blocking ingress, Kafka multi-partition commit log throughput, end-to-end `Gateway -> Kafka -> Enrichment -> Settlement` volume conservation, FIFO ordering, and multi-window endurance both locally and in CI without requiring external broker/Docker dependencies.

---

## 3. Considered Alternatives

| Alternative | Why Considered | Why Rejected / Not Used Alone |
| :--- | :--- | :--- |
| **A: Closed-Loop `vus: 100` Only** | Simple to write in k6 or Go loops. | Suffers from **Coordinated Omission**: when the server slows down, fixed VUs wait instead of sending at real-world arrival rates, under-reporting P99 latency. |
| **B: Microbenchmarking Individual Functions Only** | Fast (`go test -bench`). | Violates **Amdahl's Law / System Integration**: fast Gateway + fast Kafka can still choke on downstream Feature Enrichment or Ledger serialization. |
| **C: Live Docker/Kafka-Only Testing** | Exercises TCP sockets against real brokers. | Flaky in developer workstations and headless CI runners; lacks hermetic sub-second regression gating before commits. |

---

## 4. Consequences

### Positive
- **True Open-Loop Real-World Simulation:** `constant-arrival-rate` faithfully reveals queue build-up and P99 saturation when exceeding backend capacity.
- **Deterministic CI/CD Quality Gate:** `go test ./services/gateway/...` and `go run ./services/gateway/cmd/verifystreamload` run hermetic >5,000 TPS + double-entry zero-drift proofs in under 1 second.
- **Zero Per-Account Order Regression Under Load:** Every load run executes Day 26's FIFO ordering verifier (`CrossPartitionSplits == 0`, `OrderingErrors == 0`).

### Trade-offs & Guardrails
- **Hermetic Runs Measure In-Process Compute + Serialization + Concurrency Limits:** Physical network RTT and NVMe WAL flush costs are separately accounted for via real-broker Compose stacks (`deployments/docker-compose.yml`) + k6 open-loop profiles.
- **Pre-Allocated VU Sizing:** Open-loop k6 runs require `preAllocatedVUs` (150) and `maxVUs` (500) sized via **Little's Law** ($L = \lambda \times W$) so the load generator itself does not starve under burst queues.
