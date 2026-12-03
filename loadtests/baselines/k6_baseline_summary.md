# NOVARIS Day 33 — Captured Grafana k6 Load Baseline Report

- **Captured At (UTC):** `2026-12-03T07:08:43.703Z`
- **Profile:** `baseline` (Day 33 canonical reproducible baseline (ramp 40 -> 120 req/s full transaction flow))
- **Target Gateway:** `http://127.0.0.1:18080` (Mode: `event-driven` | Hot-Wallet: `false`)
- **Outcome Status:** **PASSED — Baseline latency/throughput captured.**

## Throughput Summary
| Metric | Observed Value |
| :--- | :---: |
| Total HTTP Requests | `2093` |
| HTTP Throughput (RPS) | `174.367 req/s` |
| Full-Flow Throughput | `83.226 flows/s` |
| Payments Succeeded | `999` |
| Idempotent Replays Verified | `94` |
| Velocity Queries Verified | `999` |
| Checks Pass Rate | `100.00%` |

## Latency Percentiles (Milliseconds)
| Stage / Metric | Avg | P50 (Median) | P90 | P95 | P99 | Max |
| :--- | :---: | :---: | :---: | :---: | :---: | :---: |
| **All HTTP Requests (`http_req_duration`)** | 0.752 | 0.617 | 1.319 | **1.539** | **2.105** | 4.648 |
| **`POST /v1/payments`** | 0.97 | 1.022 | - | **1.79** | 2.2 | - |
| **`GET /v1/features/velocity`** | 0.548 | 0.566 | - | **1.221** | 1.57 | - |
| **Full Multi-Step Flow** | 2.22 | 2 | - | **4** | 5 | - |
