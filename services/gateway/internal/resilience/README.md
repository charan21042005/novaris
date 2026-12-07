<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# 🛡️ NOVARIS Circuit Breaker & Phase 4 Fraud Resilience Shell (`/internal/resilience`)
### Martin Fowler 3-State FSM (`Closed -> Open -> Half-Open`) + AP Fraud Fallback Guard (`Phase 3, Day 32 -> Phase 4`)

<p align="center">
  <img src="https://img.shields.io/badge/Phase_1_Capstone-COMPLETED_(100%25_Verified)-00C853?style=flat-square&logo=checkbox&logoColor=white" alt="Phase 1 Capstone" />
  <img src="https://img.shields.io/badge/Phase_2_Capstone-COMPLETED_(100%25_Verified)-00E676?style=flat-square&logo=apachekafka&logoColor=white" alt="Phase 2 Capstone" />
  <img src="https://img.shields.io/badge/Phase_3_Capstone-COMPLETED_(10x_Zero_Race)-00E676?style=flat-square&logo=shield&logoColor=white" alt="Phase 3 Capstone" />
  <img src="https://img.shields.io/badge/Milestone-Day_32_Circuit_Breaker-00C853?style=flat-square&logo=circuitverse&logoColor=white" alt="Day 32" />
  <img src="https://img.shields.io/badge/Language-Go_1.22+-00ADD8?style=flat-square&logo=go&logoColor=white" alt="Go" />
</p>

---

</div>

## 📌 Package Overview

`internal/resilience` implements NOVARIS's thread-safe **3-state Circuit Breaker** (`CLOSED -> OPEN -> HALF_OPEN -> CLOSED`) and the **`ResilientFraudScorer`** production wrapper built specifically to protect Gateway & Settlement goroutines when integrating **Phase 4's Python/ONNX Fraud ML Engine (`services/fraud-ml`)** (`Phase 3 Pillar 2`).

## ⚙️ Core Exports ([`circuit_breaker.go`](./circuit_breaker.go) & [`fraud_scorer.go`](./fraud_scorer.go))

| Symbol | Role & Functionality |
| :--- | :--- |
| **`CircuitBreaker` / `Execute[T]`** | Thread-safe generic FSM tracking consecutive failures, sliding-window error rates, slow calls, `CooldownTimeout`, & `HalfOpenMaxProbes` |
| **`ResilientFraudScorer`** | Enforces strict `<15ms` ML timeout budget; catches `ErrCircuitOpen` cleanly in microseconds via `EvaluateWithFallback` |
| **`EvaluateWithFallback`** | AP degraded fallback: clears normal payments while safely holding high-value (`>= $5,000`) or bursty (`velocity_5m >= 10`) transfers in `REVIEW` |
| **`SimulatedFraudClient`** | Fault-injectable client (`FaultHealthy`, `FaultDownstream503`, `FaultLatencyTimeout`) verifying `0` leaked RPCs while `OPEN` |

```bash
go test -v ./services/gateway/internal/resilience/...
```

---

<div align="center">

<p align="center">
  <img src="../../../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

</div>
