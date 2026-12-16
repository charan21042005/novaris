# NOVARIS Day 55: Grafana `k6` Fraud Scoring Benchmark Summary

- **Profile:** `baseline` (http://127.0.0.1:18090)
- **Outcome:** **Sub-12ms P99 achieved.**
- **Captured At (UTC):** 2026-12-16T05:52:36.929Z
- **Total HTTP Requests:** 2868 (136.5413 req/s)
- **Band Mix (`CLEARED / REVIEW / DECLINED`):** 1999 / 381 / 260
- **Pure C++ ONNX Compute (`P50 / P95 / P99`):** 0.2067 ms / 0.3909 ms / **0.4959 ms**
- **TreeSHAP Explain (`P50 / P99`):** 0.7861 ms / 1.3907 ms
- **ASGI Server E2E (`P50 / P95 / P99`):** 2.141 ms / 3.435 ms / **4.3084 ms** (< 12.0 ms SLA)
- **Full HTTP `/v1/score` (`P50 / P95 / P99`):** 3.5015 ms / 6.2267 ms / **10.1557 ms** (< 12.0 ms SLA)
- **HTTP `< 12ms` Compliance / 5xx Rate / Checks:** 99.58% / 0 / 100.00%
