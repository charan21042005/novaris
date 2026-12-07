<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# 📈 NOVARIS Load Baseline & Drift Detection Engine (`/internal/loadbaseline`)
### Native Go Latency Percentile Math (`P50/P95/P99`), SLA Gates & JSON Persistence (`Phase 3, Day 33`)

<p align="center">
  <img src="https://img.shields.io/badge/Phase_1_Capstone-COMPLETED_(100%25_Verified)-00C853?style=flat-square&logo=checkbox&logoColor=white" alt="Phase 1 Capstone" />
  <img src="https://img.shields.io/badge/Phase_2_Capstone-COMPLETED_(100%25_Verified)-00E676?style=flat-square&logo=apachekafka&logoColor=white" alt="Phase 2 Capstone" />
  <img src="https://img.shields.io/badge/Phase_3_Capstone-COMPLETED_(10x_Zero_Race)-00E676?style=flat-square&logo=shield&logoColor=white" alt="Phase 3 Capstone" />
  <img src="https://img.shields.io/badge/Milestone-Day_33_Load_Baselines-7C4DFF?style=flat-square&logo=k6&logoColor=white" alt="Day 33" />
  <img src="https://img.shields.io/badge/Language-Go_1.22+-00ADD8?style=flat-square&logo=go&logoColor=white" alt="Go" />
</p>

---

</div>

## 📌 Package Overview

`internal/loadbaseline` measures real multi-step Gateway checkouts (`POST /v1/payments` $\to$ Layer-4 `Idempotent-Replayed` retry $\to$ `GET /v1/features/velocity`) over loopback HTTP sockets, computes deterministic latency percentiles, compares saved regression checkpoints, and enforces SLA thresholds cleanly.

## 🛠️ Core Components ([`baseline.go`](./baseline.go) & [`baseline_test.go`](./baseline_test.go))

| Symbol | Role & Functionality |
| :--- | :--- |
| **`MeasureFullTransactionFlow(ctx, cfg)`** | Executes bounded concurrent full checkout journeys returning throughput, `Server5xxErrors`, `FullFlowLatency`, & `SLAGate` verdict |
| **`DefaultBaselineConfig(baseURL)`** | Canonical reproducible baseline defaults (`TotalFlows`, `Workers`, `P95BudgetMs`, `P99BudgetMs`) |
| **`CompareBaselines(...)` / Persistence** | Detects latency regression drift against saved artifacts under `loadtests/baselines/` |

```bash
go test -v ./services/gateway/internal/loadbaseline/...
```

---

<div align="center">

<p align="center">
  <img src="../../../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

</div>
