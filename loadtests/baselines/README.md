<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# 📊 NOVARIS Performance & Telemetry Baselines (`/loadtests/baselines`)
### Machine-Readable Grafana `k6` & Go Load Artifacts Across Phases 1–3 (`Days 33–42`)

<p align="center">
  <img src="https://img.shields.io/badge/Phase_1_Capstone-COMPLETED_(100%25_Verified)-00C853?style=flat-square&logo=checkbox&logoColor=white" alt="Phase 1 Capstone" />
  <img src="https://img.shields.io/badge/Phase_2_Capstone-COMPLETED_(100%25_Verified)-00E676?style=flat-square&logo=apachekafka&logoColor=white" alt="Phase 2 Capstone" />
  <img src="https://img.shields.io/badge/Phase_3_Capstone-COMPLETED_(10x_Zero_Race)-00E676?style=flat-square&logo=shield&logoColor=white" alt="Phase 3 Capstone" />
  <img src="https://img.shields.io/badge/10x_k6_Load-37%2C592_Reqs_%40_6%2C256%2Fs-7C4DFF?style=flat-square&logo=k6&logoColor=white" alt="10x k6 Load" />
  <img src="https://img.shields.io/badge/HTTP_5xx_Rate-0.00%25_Drift-00C853?style=flat-square&logo=checkmarx&logoColor=white" alt="Zero 5xx" />
  <img src="https://img.shields.io/badge/Day_55_Fraud_ML_k6-HTTP_P99_10.1557ms_(ORT_0.4959ms)-00C853?style=flat-square&logo=k6&logoColor=white" alt="Day 55 k6" />
</p>

---

</div>

## 📌 Purpose of This Directory

`loadtests/baselines/` stores **verifiable, versioned JSON & Markdown telemetry snapshots** emitted automatically by Grafana `k6` (`handleSummary`) and Go benchmarking CLIs (`cmd/verifybaseline`). Saving empirical latency and throughput checkpoints directly in Git prevents accidental performance regressions across future Phases 4–6 (`cmd/verifyregression`, `cmd/phase3audit`).

## 🗂️ Telemetry Artifacts Inventory

| JSON / Markdown Artifact Pair | Generator Source | Milestone & Purpose |
| :--- | :--- | :--- |
| **`k6_smoke_latest.*`** | `k6 run loadtests/run_baseline.ps1 -Profile smoke` | Day 33 quick 10 req/s cryptographic sanity baseline |
| **`k6_baseline_latest.*`** | `k6 run loadtests/run_baseline.ps1 -Profile baseline` | Day 33 canonical 174.4 req/s full-flow baseline checkpoint |
| **`k6_stress_latest.*`** | `k6 run loadtests/run_baseline.ps1 -Profile stress` | Day 33 459.6 req/s ramp saturation & tail P99 baseline |
| **`go_baseline_latest.*`** | `go run ./services/gateway/cmd/verifybaseline -save-dir ./loadtests/baselines` | Native Go HTTP load baseline verified by `REG`/Week 5 auditors |
| **`k6_adversarial_latest.*`** | `loadtests/k6_adversarial_doublespend.js` | Day 34 live HTTP double-spend & replay attack block proof |
| **`k6_day41_regression_latest.*`** | `loadtests/k6_integrated_regression.js` (`run_day41_full_regression.ps1`) | Day 41 dual-scenario Phases 1–3 integrated regression (`0` 5xx) |
| **`k6_day42_phase3_capstone_10x_latest.*`** | `loadtests/k6_phase3_capstone_10x.js` (`run_day42_phase3_capstone.ps1`) | **Day 42 `10x` Capstone telemetry (`450/s` open-loop + `16` hot-wallet/security VUs, `0` 5xx)** |
| **`k6_day55_fraud_ml_latest.json` / `_summary.md`** | `loadtests/k6_fraud_scoring_benchmark.js` (`run_day55_fraud_bench.ps1`) | **Day 55 Fraud AI k6 baseline (`2,868` reqs @ `136.54 req/s`, `ORT P99=0.4959ms`, `ASGI P99=4.3084ms`, `HTTP P99=10.1557ms`, `0` 5xx)** |

```powershell
# Inspect Day 42 10x Capstone JSON & Markdown artifacts
Get-Content .\loadtests\baselines\k6_day42_phase3_capstone_10x_summary.md
Get-Content .\loadtests\baselines\k6_day42_phase3_capstone_10x_latest.json
```

---

<div align="center">

<p align="center">
  <img src="../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

</div>
