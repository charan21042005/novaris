<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# 🛡️ NOVARIS • `cmd/verifyday53` (Day 53 Circuit Breaker & Rule Fallback Certifier)
### Live 5-Stage Cross-Process CLI Connecting Phase 3 `CircuitBreaker` to Running Python `services/fraud-ml`, Simulating HTTP `503` & Slow Latency Failures, Proving Rule-Based Fallback (`CLEARED` / `REVIEW` / `DECLINED`) & Self-Healing

<p align="center">
  <img src="https://img.shields.io/badge/Phase_1_Capstone-COMPLETED_(100%25_Verified)-00C853?style=flat-square&logo=checkbox&logoColor=white" alt="Phase 1 Capstone" />
  <img src="https://img.shields.io/badge/Phase_2_Capstone-COMPLETED_(100%25_Verified)-00E676?style=flat-square&logo=apachekafka&logoColor=white" alt="Phase 2 Capstone" />
  <img src="https://img.shields.io/badge/Phase_3_Capstone-COMPLETED_(10x_Zero_Race)-00E676?style=flat-square&logo=shield&logoColor=white" alt="Phase 3 Capstone" />
  <img src="https://img.shields.io/badge/Milestone-Day_53_of_84_(Circuit_Breaker_Wiring)-00E5FF?style=flat-square&logo=go&logoColor=white" alt="Day 53" />
  <img src="https://img.shields.io/badge/Pattern-Martin_Fowler_CircuitBreaker_(R1)-00ADD8?style=flat-square&logo=shield&logoColor=white" alt="CircuitBreaker" />
  <img src="https://img.shields.io/badge/Stages-5%2F5_CERTIFIED__PASSED-00C853?style=flat-square&logo=checkbox&logoColor=white" alt="5/5 Stages" />
  <img src="https://img.shields.io/badge/OPEN_Fallback_SLA-%3C_1.0ms_P99_(0_Leaked_RPCs)-FF9100?style=flat-square&logo=lightning&logoColor=white" alt="OPEN SLA" />
  <img src="https://img.shields.io/badge/Outcome-Fallback_to_rules_on_service_failure.-00E676?style=flat-square&logo=checkmarx&logoColor=white" alt="Outcome" />
</p>

---

</div>

> [!IMPORTANT]
> **Curriculum Alignment (`Day 53 L2 & L3`):** Proves live over TCP sockets that Go's Phase 3 `CircuitBreaker` (`services/gateway/internal/resilience`) calls real Python `services/fraud-ml` (`ml-onnx-model`), trips `OPEN` during both HTTP `503` crashes and `45 ms` latency tarpits, degrades seamlessly onto deterministic multi-factor rules (`fallback_rules.go`), and auto-heals back to `CLOSED` once healthy!

## 🧭 End-to-End Verification Topology

```mermaid
flowchart LR
    CLI["cmd/verifyday53\n(Go 1.22+ HTTP Client)"] -->|"D53-CB-01: GET /ready + POST /v1/score"| Py["Live Python FastAPI\n(:8090 / :18090 C++ ONNX)"]
    CLI -->|"D53-CB-02: POST /v1/fault/mode (error_503)"| Py
    Py -.->|"HTTP 503 x3 -> Trip OPEN"| Rules["Go EvaluateFallbackRules()\n(CLEARED / REVIEW / DECLINED)"]
    CLI -->|"D53-CB-03: latency_timeout (45ms > 15ms)"| Rules
    CLI -->|"D53-CB-04: Restore healthy + cooldown -> CLOSED"| Py
    CLI -->|"D53-CB-05: 50 OPEN Calls (<1ms SLA)"| Rules
```

---

## 📌 Verification Stages (`D53-CB-01 .. 05`)

| Stage ID | Verification Check | Success Criteria |
| :---: | :--- | :--- |
| **`D53-CB-01`** | Connect `HTTPFraudScoringClient` + `ResilientFraudScorer` to live Python `/ready` & `/v1/score` | `HTTP 200`, `Warmup(3)`, `source=ml-onnx-model`, `fallback=false`, `breaker=CLOSED` |
| **`D53-CB-02`** | Inject live Python `error_503` via `POST /v1/fault/mode`, trip `CircuitBreaker` `OPEN`, & verify fallback rules | `$22 -> CLEARED`, `$7.5k -> REVIEW`, `$30k -> DECLINED`, `$1.5k_untrusted -> REVIEW`, `TotalRejectedOpen=2` |
| **`D53-CB-03`** | Inject live `latency_timeout` (`45 ms` > `15 ms` Go timeout) confirming slow downstream hangs trip `OPEN` | Slow calls time out cleanly (`context.DeadlineExceeded`), trip `OPEN`, fast-fail 3rd request |
| **`D53-CB-04`** | Restore Python `/v1/fault/mode` to `healthy` & advance cooldown clock (`+16s`) | `HALF_OPEN -> CLOSED` auto-recovery back to `ml-onnx-model` (`fallback=false`) |
| **`D53-CB-05`** | Benchmark `50` short-circuited `OPEN` rule-fallback evaluations | `P99 < 1.0 ms`, `TotalRejectedOpen == 50` (`0` leaked downstream RPCs) |

---

## 🚀 Flags, Usage & Verified Output

| Flag | Default | Description |
| :--- | :--- | :--- |
| `-ml-url` | `http://localhost:8090` (`NOVARIS_FRAUD_ML_URL`) | Live Python FastAPI base URL |
| `-json` | `false` | Emit structured JSON `VerifyDay53Report` instead of ANSI terminal scorecard |

### Windows PowerShell / Linux Bash Commands

```powershell
# Terminal 1 — Start live Python Fraud-ML server (from services/fraud-ml/)
.\.venv\Scripts\python.exe -m uvicorn app.main:app --host 127.0.0.1 --port 8090 --log-level warning

# Terminal 2 — Execute 5-Stage Go Verifier live against Python (from repo root)
go run ./services/gateway/cmd/verifyday53 -ml-url http://127.0.0.1:8090
go run ./services/gateway/cmd/verifyday53 -ml-url http://127.0.0.1:8090 -json
```

```bash
# Automated single-command cross-platform CI runner (auto-boots Uvicorn & cleans up):
bash ./scripts/fraud_ml/verify_day53_breaker.sh
```

<div align="center">

---

<!-- Bottom Banner -->
<p align="center">
  <img src="../../../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

<p align="center">
  <strong>NOVARIS Day 53 Circuit Breaker Wiring • Maintained by <a href="https://github.com/charan21042005">Tokachichu Sri Charan</a></strong>
</p>

</div>
