<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# 🛡️ NOVARIS Day 53 — Circuit Breaker Wiring & Rule-Based Fallback Report
### Go `internal/resilience` (`CircuitBreaker` + `RuleFallbackPolicy`) <-> Python FastAPI (`C++ ONNX` + `/v1/fault/mode`)

<p align="center">
  <img src="https://img.shields.io/badge/Milestone-Day_53_of_84_(Circuit_Breaker_Wiring)-00E5FF?style=flat-square&logo=go&logoColor=white" alt="Day 53" />
  <img src="https://img.shields.io/badge/Phase-4_of_6:_Fraud_AI_Engine-7C4DFF?style=flat-square&logo=python&logoColor=white" alt="Phase 4" />
  <img src="https://img.shields.io/badge/Resilience_Gates-4%2F4_PASSED-00E676?style=flat-square&logo=checkbox&logoColor=white" alt="Gates" />
  <img src="https://img.shields.io/badge/ML_P99_Latency-2.114_ms_(%3C12ms_SLA)-00C853?style=flat-square&logo=speedtest&logoColor=white" alt="ML P99" />
  <img src="https://img.shields.io/badge/OPEN_Fallback_Mean-0.0105_ms-FF9100?style=flat-square&logo=lightning&logoColor=white" alt="Fallback" />
  <img src="https://img.shields.io/badge/Outcome-Fallback_to_rules_on_service_failure.-00C853?style=flat-square&logo=shield&logoColor=white" alt="Outcome" />
</p>

---

</div>

> **Generated UTC:** `2026-12-15T04:52:29.249500+00:00` | **Service Version:** `0.2.6-day53`  
> **ML SLA Budget:** `< 12.0 ms` | **Go Breaker Timeout:** `25.0 ms`  
> **Outcome Certified:** **`Fallback to rules on service failure.`**

---

## 🧭 1. Martin Fowler Circuit Breaker + Multi-Factor Rule Fallback Gates

| Gate ID | Verification Pillar | Status | Measured Evidence |
| :--- | :--- | :---: | :--- |
| `D53-PY-01` | **Zero-Trainer AST Isolation Across Live Serving & Rule Fallback Modules** | `✅ PASS` | Static AST walk verified 5 runtime modules (including rule_fallback.py): 0 forbidden trainer leaks |
| `D53-PY-02` | **Controlled Fault Injection (`error_503` & `latency_timeout` & Recovery)** | `✅ PASS` | healthy=200 (ml-onnx-model), error_503=503, latency_timeout=88.9ms (target>=80ms), recovered=200 |
| `D53-PY-03` | **Go <-> Python Multi-Factor Rule Fallback Parity (`CLEARED` / `REVIEW` / `DECLINED`)** | `✅ PASS` | 6/6 rule scenarios matched Go fallback_rules.go exactly (`source=rule-fallback`, `fallback_used=True`) |
| `D53-PY-04` | **Closed -> Open -> Half-Open -> Closed Cycle & Sub-Millisecond Fallback SLA** | `✅ PASS` | ML P95=1.9401ms P99=2.1136ms (<12ms), Fallback OPEN Mean=0.0105ms P99=0.0156ms (129.0x faster fail-fast, self_healed=True) |

## ⚖️ 2. Deterministic Rule Fallback Parity Matrix (Go <-> Python)

| Scenario | Amount | 5m Vel | Device Trust | Expected | Verdict | Score | Eval Time |
| :--- | ---: | ---: | :---: | :---: | :---: | ---: | ---: |
| Low-Risk Everyday Coffee ($45, Trusted Device) | `$45.00` | `1` | `trusted` | `CLEARED` | **`CLEARED`** | `12.0` | `0.0109 ms` |
| High-Value Wire Transfer ($6,500, Trusted) | `$6,500.00` | `1` | `trusted` | `REVIEW` | **`REVIEW`** | `75.0` | `0.0106 ms` |
| Rapid 5m Velocity Burst (Day 32 Contract: 15 tx/5m) | `$120.00` | `15` | `trusted` | `REVIEW` | **`REVIEW`** | `75.0` | `0.0109 ms` |
| Untrusted Hardware High-Value ($1,500, device_trust='untrusted') | `$1,500.00` | `2` | `untrusted` | `REVIEW` | **`REVIEW`** | `78.0` | `0.0104 ms` |
| Cross-Border Geo-Hop Anomaly (Untrusted Asia-Pacific Hop) | `$1,200.00` | `1` | `untrusted` | `REVIEW` | **`REVIEW`** | `82.0` | `0.0146 ms` |
| Card-Testing Bot Flood (32 tx/5m + $30k Whale) | `$30,000.00` | `32` | `untrusted` | `DECLINED` | **`DECLINED`** | `94.0` | `0.0139 ms` |

## ⚡ 3. Healthy ML vs Open-Circuit Fallback SLA Comparison

| Path | Requests | Mean (ms) | P95 (ms) | P99 (ms) | Contract Status |
| :--- | ---: | ---: | ---: | ---: | :--- |
| **Healthy FastAPI + C++ ONNX** | `19` | `1.3531` | `1.9401` | `2.1136` | `< 12.0 ms SLA` (`100.0%`) |
| **OPEN Circuit Rule Fallback** | `11` | `0.0105` | `—` | `0.0156` | `129.0x` faster fail-fast |

---

<div align="center">

<p align="center">
  <img src="../../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

<sub><strong>NOVARIS Day 53 Circuit Breaker & Rule Fallback Certification</strong> · Zero-Outage Fraud Protection</sub>

</div>
