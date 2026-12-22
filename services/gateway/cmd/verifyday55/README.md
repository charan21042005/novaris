<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# ⚡ NOVARIS `cmd/verifyday55` — Cross-Process Concurrent Fraud Load Verifier
### Live Go Keep-Alive Workers + CircuitBreaker Endurance Check Against Python FastAPI (`Sub-12ms P99 Achieved`)

<p align="center">
  <img src="https://img.shields.io/badge/Milestone-Day_55_Load_%26_Latency-00E5FF?style=flat-square&logo=go&logoColor=white" alt="Day 55" />
  <img src="https://img.shields.io/badge/SLA_Target-P99_%3C_12.0_ms-00C853?style=flat-square&logo=speedtest&logoColor=white" alt="SLA < 12ms" />
  <img src="https://img.shields.io/badge/Outcome-Sub--12ms_P99_achieved.-00C853?style=flat-square&logo=checkmarx&logoColor=white" alt="Outcome" />
</p>

---

</div>

## 📌 Usage

```powershell
# Ensure Python services/fraud-ml is running cleanly (e.g., via python -m app.main --port 18090)
go run ./services/gateway/cmd/verifyday55 -ml-url http://127.0.0.1:18090 -workers 4 -requests 800 -target-rps 120
```

| Stage ID | Verification Target | Gate Requirement |
| :---: | :--- | :--- |
| **`D55-GO-01`** | `/ready` & `/v1/thresholds/spec` | `onnx_loaded=true`, `shap_loaded=true`, `feast_loaded=true`, Blueprint `0-30/30-70/70-100` |
| **`D55-GO-02`** | `800` paced (`120 req/s`) Keep-Alive `POST /v1/score` calls | `0` errors, `ORT P99 < 12ms`, `ASGI P99 < 12ms`, `Go TCP P99 < 12ms` |
| **`D55-GO-03`** | Phase 3 `ResilientFraudScorer` + `CircuitBreaker` | `State == CLOSED`, `0` fallbacks, `P99 < 12ms` |
| **`D55-GO-04`** | Live `GET /v1/metrics/latency` | `total_scored >= 600`, `E2E P99 < 12ms`, `SLA >= 99%` |

---

<div align="center">

<!-- Bottom Banner -->
<p align="center">
  <img src="../../../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

<p align="center">
  <strong>NOVARIS Go Gateway Verification Tools • Maintained by <a href="https://github.com/charan21042005">Tokachichu Sri Charan</a></strong>
</p>

</div>
