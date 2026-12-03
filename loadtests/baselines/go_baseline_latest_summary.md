# NOVARIS Day 33 — Captured Go Full-Transaction-Flow Baseline Report

- **Captured At (UTC):** `2026-12-03T07:09:24Z`
- **Profile:** `baseline` (`event-driven`, Workers=`12`, Flows=`400`)
- **Outcome:** **Baseline latency/throughput captured.** (`SLAGate.Passed=true`)

## Throughput Snapshot
| Metric | Value |
| :--- | :---: |
| Total HTTP Requests Executed | `840` |
| **HTTP Throughput (RPS)** | **17244.21 req/s** |
| **Full-Flow Throughput** | **8211.53 flows/s** |
| Payments Settled (`200 OK`) | `400` |
| Idempotent Replays Verified (`Idempotent-Replayed: true`) | `40` |
| Velocity Feature Queries (`GET /v1/features/velocity`) | `400` |
| HTTP 5xx Server Crashes | `0` |

## Latency Percentiles (Milliseconds)
| Operation | Min | Avg | P50 | P90 | P95 | P99 | Max |
| :--- | :---: | :---: | :---: | :---: | :---: | :---: | :---: |
| **Full Transaction Flow** | 0.000 | 1.441 | 1.110 | 2.681 | **3.503** | **6.977** | 8.671 |
| **POST /v1/payments** | 0.000 | 0.773 | 0.556 | 1.695 | 2.297 | 3.490 | 5.826 |
| **Idempotent Replay** | 0.000 | 0.776 | 0.562 | 1.787 | 2.202 | 3.098 | 3.552 |
| **GET /v1/features/velocity** | 0.000 | 0.463 | 0.532 | 1.125 | 1.330 | 2.079 | 4.474 |
