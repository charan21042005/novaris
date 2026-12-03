# NOVARIS Day 33 — Captured Grafana k6 Load Baseline Report

- **Captured At (UTC):** `2026-12-03T07:08:27.949Z`
- **Profile:** `smoke` (Quick 5-second functional & cryptographic sanity verification (10 req/s))
- **Target Gateway:** `http://127.0.0.1:18080` (Mode: `event-driven` | Hot-Wallet: `false`)
- **Outcome Status:** **PASSED — Baseline latency/throughput captured.**

## Throughput Summary
| Metric | Observed Value |
| :--- | :---: |
| Total HTTP Requests | `112` |
| HTTP Throughput (RPS) | `22.376 req/s` |
| Full-Flow Throughput | `10.189 flows/s` |
| Payments Succeeded | `51` |
| Idempotent Replays Verified | `9` |
| Velocity Queries Verified | `51` |
| Checks Pass Rate | `100.00%` |

## Latency Percentiles (Milliseconds)
| Stage / Metric | Avg | P50 (Median) | P90 | P95 | P99 | Max |
| :--- | :---: | :---: | :---: | :---: | :---: | :---: |
| **All HTTP Requests (`http_req_duration`)** | 0.702 | 0.583 | 1.19 | **1.277** | **2.112** | 2.448 |
| **`POST /v1/payments`** | 1.01 | 1.053 | - | **1.889** | 2.286 | - |
| **`GET /v1/features/velocity`** | 0.419 | 0.538 | - | **0.703** | 1.091 | - |
| **Full Multi-Step Flow** | 2.059 | 2 | - | **4** | 4.5 | - |
