<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# ⚡ NOVARIS Day 55 — Grafana `k6` Fraud Inference Benchmark Summary
### Open-Loop `ramping-arrival-rate` + Poisson-Jittered Concurrency Certification (`Sub-12ms P99 Achieved`)

<p align="center">
  <img src="https://img.shields.io/badge/Day_55-Sub--12ms_P99_achieved.-00C853?style=flat-square&logo=k6&logoColor=white" alt="Day 55 Outcome" />
  <img src="https://img.shields.io/badge/Profile-baseline-7C4DFF?style=flat-square&logo=speedtest&logoColor=white" alt="Profile" />
  <img src="https://img.shields.io/badge/HTTP_Score_P99-9.2388_ms-00C853?style=flat-square&logo=fastapi&logoColor=white" alt="HTTP P99" />
  <img src="https://img.shields.io/badge/ORT_Compute_P99-0.4824_ms-00B0FF?style=flat-square&logo=onnx&logoColor=white" alt="ORT P99" />
  <img src="https://img.shields.io/badge/Throughput-110.8857_req%2Fs-00E5FF?style=flat-square&logo=apachekafka&logoColor=white" alt="RPS" />
  <img src="https://img.shields.io/badge/SLA_Compliance-99.53%25_(0_5xx)-00E676?style=flat-square&logo=checkmarx&logoColor=white" alt="SLA Compliance" />
</p>

---

</div>

| Metric Dimension | Observed Day 55 Measurement | Certified Target |
| :--- | :--- | :---: |
| **Profile & Target Endpoint** | `baseline` (`http://127.0.0.1:18090`) | `baseline / stress` |
| **Certified Milestone Outcome** | **Sub-12ms P99 achieved.** (`2026-12-22T10:01:51.318Z`) | **`Sub-12ms P99 achieved.`** |
| **Total Requests & Sustained Rate** | `2551` calls @ `110.8857 req/s` | Realistic concurrent load |
| **Blueprint Decision Mix** | `CLEARED=1731` / `REVIEW=315` / `DECLINED=219` | `0-30 / 30-70 / 70-100` |
| **Pure C++ ONNX Runtime (`P50 / P95 / P99`)** | `0.1681 ms` / `0.3354 ms` / **`0.4824 ms`** | `< 12.0 ms` |
| **Native TreeSHAP Explain (`P50 / P99`)** | `0.5623 ms` / `1.3821 ms` | Asynchronous/Inline safe |
| **FastAPI Pure ASGI (`P50 / P95 / P99`)** | `1.647 ms` / `3.098 ms` / **`4.3432 ms`** | `< 12.0 ms` |
| **Full HTTP `/v1/score` (`P50 / P95 / P99`)** | `2.6743 ms` / `5.6991 ms` / **`9.2388 ms`** | **`< 12.0 ms P99`** |
| **HTTP `/v1/thresholds/evaluate` P99** | `10.5859 ms` | `< 12.0 ms P99` |
| **SLA Compliance / `5xx` / Checks** | `99.53%` (`<= 12ms`) / `0` / `100.00%` | `0% 5xx`, `> 99.5% checks` |

---

<div align="center">

<!-- Bottom Banner -->
<p align="center">
  <img src="../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

<p align="center">
  <strong>NOVARIS Performance &amp; Load Engineering • Maintained by <a href="https://github.com/charan21042005">Tokachichu Sri Charan</a></strong>
</p>

</div>
