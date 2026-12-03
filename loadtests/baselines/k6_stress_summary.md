# NOVARIS Day 33 — Captured Grafana k6 Load Baseline Report

- **Captured At (UTC):** `2026-12-03T07:09:23.470Z`
- **Profile:** `stress` (High-pressure ramp up to 400 req/s testing edge throttling & P99 tail stability)
- **Target Gateway:** `http://127.0.0.1:18080` (Mode: `event-driven` | Hot-Wallet: `false`)
- **Outcome Status:** **PASSED — Baseline latency/throughput captured.**

## Throughput Summary
| Metric | Observed Value |
| :--- | :---: |
| Total HTTP Requests | `9195` |
| HTTP Throughput (RPS) | `459.643 req/s` |
| Full-Flow Throughput | `218.649 flows/s` |
| Payments Succeeded | `4374` |
| Idempotent Replays Verified | `446` |
| Velocity Queries Verified | `4374` |
| Checks Pass Rate | `100.00%` |

## Latency Percentiles (Milliseconds)
| Stage / Metric | Avg | P50 (Median) | P90 | P95 | P99 | Max |
| :--- | :---: | :---: | :---: | :---: | :---: | :---: |
| **All HTTP Requests (`http_req_duration`)** | 0.736 | 0.594 | 1.216 | **1.358** | **2.397** | 16.695 |
| **`POST /v1/payments`** | 0.914 | 0.997 | - | **1.649** | 2.506 | - |
| **`GET /v1/features/velocity`** | 0.571 | 0.57 | - | **1.224** | 2.157 | - |
| **Full Multi-Step Flow** | 2.156 | 2 | - | **4** | 7 | - |
