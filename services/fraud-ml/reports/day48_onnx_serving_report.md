<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# ⚡ NOVARIS Day 48 — ONNX Runtime HTTP Serving & Latency Benchmark Report
### Pre-Warmed C++ `onnxruntime.InferenceSession` Inside FastAPI `POST /v1/score` Measured Across `514` Live Requests

<p align="center">
  <img src="https://img.shields.io/badge/Phase_1_Capstone-COMPLETED_(100%25_Verified)-00C853?style=flat-square&logo=checkbox&logoColor=white" alt="Phase 1 Capstone" />
  <img src="https://img.shields.io/badge/Phase_2_Capstone-COMPLETED_(100%25_Verified)-00E676?style=flat-square&logo=apachekafka&logoColor=white" alt="Phase 2 Capstone" />
  <img src="https://img.shields.io/badge/Phase_3_Capstone-COMPLETED_(10x_Zero_Race)-00E676?style=flat-square&logo=shield&logoColor=white" alt="Phase 3 Capstone" />
  <img src="https://img.shields.io/badge/Phase_4-Day_48_ONNX_HTTP_Serving-00E5FF?style=flat-square&logo=fastapi&logoColor=white" alt="Day 48 Serving" />
  <img src="https://img.shields.io/badge/ORT_Compute_P99-0.3402_ms-00C853?style=flat-square&logo=speedtest&logoColor=white" alt="ORT P99" />
  <img src="https://img.shields.io/badge/Server_ASGI_P99-0.4120_ms_(%3C_12ms_SLA)-00E676?style=flat-square&logo=checkmarx&logoColor=white" alt="Server ASGI P99" />
  <img src="https://img.shields.io/badge/SLA_Compliance-100.00%25_(PASS)-00C853?style=flat-square&logo=target&logoColor=white" alt="SLA Compliance" />
  <img src="https://img.shields.io/badge/Outcome-Inference_latency_measured.-00C853?style=flat-square&logo=checkmarx&logoColor=white" alt="Outcome" />
</p>

---

</div>

> **Generated UTC:** `2026-12-08T11:07:42Z` | **Target Mode:** `live-http:http://127.0.0.1:18090`  
> **ONNX SHA-256:** `fde725299700db6f...` | **Schema Digest:** `e4daf4861c024f1d...` | **Outcome:** **`Inference latency measured.`**

---

## 📌 1. FastAPI Lifespan Boot & Real-Time Scoring Request Flow

```mermaid
flowchart LR
    Boot["Uvicorn Worker Boot (_lifespan)"] -->|"SHA-256 + schema_sha256 Lock
(26.05 ms cold load)"| Warm["5 Warm-Up Passes
(0.94 ms total)"]
    Warm -->|"app.state.ready = True"| Ready["GET /ready -> 200 OK"]
    Client["Client / Go CircuitBreaker"] -->|"POST /v1/score"| Val["Pydantic v2 Rust Validation"]
    Val -->|"contiguous float32[1, 37]"| ORT["C++ onnxruntime
Mean: 0.1201 ms | P99: 0.3402 ms"]
    ORT -->|"X-Inference-Time-Ms"| Tracker["GET /v1/metrics/latency
SLA Compliance: 100.00%"]
```

---

## ⚡ 2. Measured HTTP & C++ ORT Inference Latency Percentiles (`N = 514`)

| Latency Metric (`< 12.0 ms` Budget) | Pure C++ ORT Compute | FastAPI Server Handler | Client Loopback (`TCP`) | Engineering Meaning |
| :--- | :---: | :---: | :---: | :--- |
| **Mean Latency** | **`0.1201 ms`** | **`0.1571 ms`** | `2.6492 ms` | Sub-millisecond server scoring inside FastAPI + ORT |
| **`P50` Median** | **`0.0994 ms`** | — | `2.2245 ms` | Typical single-payment execution latency |
| **`P95` Tail** | **`0.2449 ms`** | — | `5.0810 ms` | Stable across continuous request stream |
| **`P99` Tail (`SLA Check`)** | **`0.3402 ms`** | **`0.4120 ms`** | `6.7473 ms` | **`97.2%` ORT / `96.6%` Server headroom** under `12.0 ms` SLA |
| **Cold Boot + `5` Warmups** | `26.050 ms` + `0.939 ms` | — | — | Paid strictly ONCE before `/ready` turns `200 OK` |

---

## 🎯 3. Live Sample End-to-End Scoring Verdicts (`POST /v1/score`)

| Sample Profile | Decision | Risk Score (`0..100`) | Server Inference Latency |
| :--- | :---: | :---: | :---: |
| **Go Gateway Low (`$45.00`, `1 tx/5m`, `trusted`)** | **`CLEARED`** | `0.0028` | `0.2081 ms` |
| **Go Gateway Extreme (`$15,000`, `20 tx/5m`, `emulator`)** | **`DECLINED`** | `98.2935` | `0.2181 ms` |
| **Real Kaggle Legit (`#0`)** | `CLEARED` | `0.0096` | `0.3420 ms` |
| **Real Kaggle Fraud (`#0`)** | `DECLINED` | `98.9422` | `0.2225 ms` |

---

<div align="center">

<!-- Bottom Banner -->
<p align="center">
  <img src="../../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

<p align="center">
  <strong>NOVARIS ONNX Runtime HTTP Serving Report (Day 48 Verified) • Maintained by <a href="https://github.com/charan21042005">Tokachichu Sri Charan</a></strong>
</p>

</div>
