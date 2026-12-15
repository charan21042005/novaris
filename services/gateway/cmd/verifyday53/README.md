<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# 🛡️ NOVARIS • `cmd/verifyday53` (Day 53 Circuit Breaker & Rule Fallback Certifier)
### Live 5-Stage Verifier Connecting Phase 3 `CircuitBreaker` to Running `services/fraud-ml`, Injecting Simulated 503 & Timeout Failures, Proving Rule-Based Fallback & Self-Healing

<p align="center">
  <img src="https://img.shields.io/badge/Phase_1_Capstone-COMPLETED_(100%25_Verified)-00C853?style=flat-square&logo=checkbox&logoColor=white" alt="Phase 1 Capstone" />
  <img src="https://img.shields.io/badge/Phase_2_Capstone-COMPLETED_(100%25_Verified)-00E676?style=flat-square&logo=apachekafka&logoColor=white" alt="Phase 2 Capstone" />
  <img src="https://img.shields.io/badge/Phase_3_Capstone-COMPLETED_(10x_Zero_Race)-00E676?style=flat-square&logo=shield&logoColor=white" alt="Phase 3 Capstone" />
  <img src="https://img.shields.io/badge/Milestone-Day_53_(Circuit_Breaker_Wiring)-00E5FF?style=flat-square&logo=shield&logoColor=white" alt="Day 53" />
  <img src="https://img.shields.io/badge/Stages-5%2F5_Automated_Checks-00C853?style=flat-square&logo=checkbox&logoColor=white" alt="5/5 Stages" />
  <img src="https://img.shields.io/badge/Outcome-Fallback_to_rules_on_service_failure.-00E676?style=flat-square&logo=checkmarx&logoColor=white" alt="Outcome" />
</p>

---

</div>

## 📌 Verification Stages (`D53-CB-01 .. 05`)

| Stage ID | Verification Check |
| :---: | :--- |
| `D53-CB-01` | Connect `HTTPFraudScoringClient` + `ResilientFraudScorer` to live Python `/ready` & `/v1/score` (`ml-onnx-model`, `CLOSED`) |
| `D53-CB-02` | Inject live Python `error_503` via `POST /v1/fault/mode`, trip `CircuitBreaker` `OPEN`, & verify rule-based `CLEARED`/`REVIEW`/`DECLINED` fallbacks |
| `D53-CB-03` | Inject live `latency_timeout` (`45 ms` > `15 ms` SLA) confirming slow downstream hangs trip `OPEN` |
| `D53-CB-04` | Restore Python `/v1/fault/mode` to `healthy` & confirm `HALF_OPEN -> CLOSED` auto-recovery back to C++ ONNX |
| `D53-CB-05` | Benchmark 50 Open-Circuit rule fallback evaluations confirming `< 1.0 ms` P99 fail-fast isolation |

## 🚀 Usage

```powershell
# Boot live Python Fraud-ML server first (from services/fraud-ml/)
.\.venv\Scripts\python.exe -m uvicorn app.main:app --host 127.0.0.1 --port 8090

# Execute 5-Stage Day 53 Circuit Breaker + Rule Fallback Certifier (from repo root)
go run ./services/gateway/cmd/verifyday53 -ml-url http://127.0.0.1:8090
```

<div align="center">

---

<p align="center">
  <img src="../../../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

<p align="center">
  <strong>NOVARIS Day 53 Circuit Breaker Wiring • Maintained by <a href="https://github.com/charan21042005">Tokachichu Sri Charan</a></strong>
</p>

</div>
