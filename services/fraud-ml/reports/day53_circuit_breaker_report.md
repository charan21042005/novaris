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
  <img src="https://img.shields.io/badge/ML_P99_Latency-4.135_ms_(%3C12ms_SLA)-00C853?style=flat-square&logo=speedtest&logoColor=white" alt="ML P99" />
  <img src="https://img.shields.io/badge/OPEN_Fallback_Mean-0.0256_ms-FF9100?style=flat-square&logo=lightning&logoColor=white" alt="Fallback" />
  <img src="https://img.shields.io/badge/Fail--Fast_Speedup-129.3x-00ADD8?style=flat-square&logo=speedtest&logoColor=white" alt="Speedup" />
  <img src="https://img.shields.io/badge/AST_Leaks-0_(Zero_Trainers)-00E676?style=flat-square&logo=python&logoColor=white" alt="AST Clean" />
  <img src="https://img.shields.io/badge/Outcome-Fallback_to_rules_on_service_failure.-00C853?style=flat-square&logo=shield&logoColor=white" alt="Outcome" />
</p>

---

</div>

> [!IMPORTANT]
> **Generated UTC:** `2026-12-15T05:36:10.355793+00:00` | **Service Version:** `0.2.6-day53`  
> **ML SLA Budget:** `< 12.0 ms` | **Go Breaker Timeout:** `25.0 ms`  
> **Outcome Certified:** **`Fallback to rules on service failure.`**

---

## 🏗️ 1. Circuit Breaker State Machine & Rule Fallback Flow

```mermaid
flowchart LR
    Req["Checkout /v1/payments"] --> CB{"CircuitBreaker"}
    CB -->|"CLOSED"| ML["FastAPI C++ ONNX (< 12ms)"]
    CB -->|"503 / >25ms Stall (x3)"| Open["Trip OPEN"]
    Open -->|"0 Network Calls (< 0.05ms)"| Rules["RuleFallbackPolicy\nCLEARED | REVIEW | DECLINED"]
    Open -->|"Cooldown Expired"| Half["HALF_OPEN Canary Probe"]
    Half -->|"HTTP 200 Success"| CB
```

## 🧭 2. Martin Fowler Circuit Breaker + Multi-Factor Rule Fallback Gates

| Gate ID | Verification Pillar | Status | Measured Evidence |
| :--- | :--- | :---: | :--- |
| `D53-PY-01` | **Zero-Trainer AST Isolation Across Live Serving & Rule Fallback Modules** | `✅ PASS` | Static AST walk verified 5 runtime modules (including rule_fallback.py): 0 forbidden trainer leaks |
| `D53-PY-02` | **Controlled Fault Injection (`error_503` & `latency_timeout` & Recovery)** | `✅ PASS` | healthy=200 (ml-onnx-model), error_503=503, latency_timeout=101.7ms (target>=80ms), recovered=200 |
| `D53-PY-03` | **Go <-> Python Multi-Factor Rule Fallback Parity (`CLEARED` / `REVIEW` / `DECLINED`)** | `✅ PASS` | 6/6 rule scenarios matched Go fallback_rules.go exactly (`source=rule-fallback`, `fallback_used=True`) |
| `D53-PY-04` | **Closed -> Open -> Half-Open -> Closed Cycle & Sub-Millisecond Fallback SLA** | `✅ PASS` | ML P95=3.9804ms P99=4.1345ms (<12ms), Fallback OPEN Mean=0.0256ms P99=0.0352ms (129.3x faster fail-fast, self_healed=True) |

## ⚖️ 3. Deterministic Rule Fallback Parity Matrix (Go <-> Python)

| Scenario | Amount | 5m Vel | Device Trust | Expected | Verdict | Score | Eval Time |
| :--- | ---: | ---: | :---: | :---: | :---: | ---: | ---: |
| Low-Risk Everyday Coffee ($45, Trusted Device) | `$45.00` | `1` | `trusted` | `CLEARED` | **`CLEARED`** | `12.0` | `0.0157 ms` |
| High-Value Wire Transfer ($6,500, Trusted) | `$6,500.00` | `1` | `trusted` | `REVIEW` | **`REVIEW`** | `75.0` | `0.0371 ms` |
| Rapid 5m Velocity Burst (Day 32 Contract: 15 tx/5m) | `$120.00` | `15` | `trusted` | `REVIEW` | **`REVIEW`** | `75.0` | `0.0392 ms` |
| Untrusted Hardware High-Value ($1,500, device_trust='untrusted') | `$1,500.00` | `2` | `untrusted` | `REVIEW` | **`REVIEW`** | `78.0` | `0.0321 ms` |
| Cross-Border Geo-Hop Anomaly (Untrusted Asia-Pacific Hop) | `$1,200.00` | `1` | `untrusted` | `REVIEW` | **`REVIEW`** | `82.0` | `0.0402 ms` |
| Card-Testing Bot Flood (32 tx/5m + $30k Whale) | `$30,000.00` | `32` | `untrusted` | `DECLINED` | **`DECLINED`** | `94.0` | `0.0423 ms` |

## ⚡ 4. Healthy ML vs Open-Circuit Fallback SLA Comparison

| Path | Requests | Mean (ms) | P95 (ms) | P99 (ms) | Contract Status |
| :--- | ---: | ---: | ---: | ---: | :--- |
| **Healthy FastAPI + C++ ONNX** | `19` | `3.3083` | `3.9804` | `4.1345` | `< 12.0 ms SLA` (`100.0%`) |
| **OPEN Circuit Rule Fallback** | `11` | `0.0256` | `—` | `0.0352` | `129.3x` faster fail-fast |

> [!NOTE]
> **Why Fail-Fast Matters (`Little's Law`):** During an ML outage, short-circuiting from `3.308 ms` (or multi-second hangs) down to **`0.0256 ms`** prevents goroutine/socket pool saturation while blocking high-value whales (`$25k+`) and bot floods (`25+ tx/5m`) deterministically.

---

<div align="center">

<!-- Bottom Banner -->
<p align="center">
  <img src="../../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

<p align="center">
  <strong>NOVARIS Day 53 Circuit Breaker & Rule Fallback Certification • Maintained by <a href="https://github.com/charan21042005">Tokachichu Sri Charan</a></strong>
</p>

</div>
