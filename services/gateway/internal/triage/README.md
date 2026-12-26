<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# 🕵️ NOVARIS Analyst Triage & Explainable SHAP Queue (`/services/gateway/internal/triage`)
### Bounded Flagged Case Repository (`REVIEW` / `DECLINED`), Live `/v1/explain` Hydration & `fraud_reviews` Audit Persistence (`Day 61+`)

<p align="center">
  <img src="https://img.shields.io/badge/Phase_1_to_4-COMPLETED_(Backend_%2B_Fraud_AI)-00C853?style=flat-square&logo=checkbox&logoColor=white" alt="Phases 1-4" />
  <img src="https://img.shields.io/badge/Phase_5-Day_61_VERIFIED_(SHAP_Triage_Queue)-00E5FF?style=flat-square&logo=go&logoColor=white" alt="Day 61" />
  <img src="https://img.shields.io/badge/Explainability-Lundberg_TreeSHAP_Local_Accuracy-7C4DFF?style=flat-square&logo=onnx&logoColor=white" alt="TreeSHAP" />
  <img src="https://img.shields.io/badge/Concurrency-sync.RWMutex_%2B_O(1)_Bounded_Ring_(200)-00ADD8?style=flat-square&logo=go&logoColor=white" alt="Bounded Ring" />
  <img src="https://img.shields.io/badge/SQL_Target-fraud__reviews_(CONFIRMED__FRAUD%2FFALSE__POSITIVE)-4169E1?style=flat-square&logo=postgresql&logoColor=white" alt="Postgres" />
</p>

---

</div>

## 📌 Package Overview

[`services/gateway/internal/triage`](../README.md) bridges NOVARIS's sub-12ms Fraud AI engine (`POST /v1/score` + `POST /v1/explain`) and human fraud analysts inspecting the Day 61 **Analyst Triage UI** (`AnalystTriagePane.tsx`).

Whenever a live transaction or WebSocket probe lands in Day 54's flagged score bands — **`REVIEW` `[30, 70)`** or **`DECLINED` `[70, 100]`** — `QueueStore.RecordFlagged` captures it in constant `O(1)` memory (`DefaultQueueCap = 200`, `CLEARED < 30` cases ignored), enforces strict `|ShapLogOdds|` descending factor ranking, verifies Shapley Local Accuracy additivity ($\phi_0 + \sum \phi_j = z$), hydrates missing attributions from Fraud-ML's `/v1/explain` endpoint when needed, and persists verified human verdicts (`CONFIRMED_FRAUD` / `FALSE_POSITIVE`) back into PostgreSQL `fraud_reviews` for **Day 66 Nightly Airflow Retraining**.

```mermaid
flowchart LR
    Pay["POST /v1/payments\n(REVIEW / DECLINED)"] -->|"SetOnFlaggedEvent Hook"| Store["QueueStore\n(Bounded 200-Case Ring)"]
    Store -->|"Factors Missing?"| Explain["POST Fraud-ML /v1/explain\n(Exact Lundberg TreeSHAP)"]
    Store -->|"GET /v1/triage/queue\nGET /v1/triage/cases/{id}"| UI["Day 61 React Triage UI\n(ShapDriversChart ECharts)"]
    UI -->|"POST /v1/triage/cases/{id}/verdict"| Store
    Store -->|"INSERT ON CONFLICT DO UPDATE"| PG[("PostgreSQL fraud_reviews\nDay 66 Retraining Labels")]
    Store -->|"novaris.fraud.triaged"| WS["Go ws.Hub\nLive Multi-Tab Broadcast"]
```

---

## 📂 Package Files & Exported API Contract

| File | Key Types / Functions | Responsibility | Link |
| :--- | :--- | :--- | :---: |
| **`queue.go`** | `QueueStore`, `FlaggedCase`, `QueueSummary`, `VerdictRequest`, `RecordFlagged`, `List`, `Get`, `SubmitVerdict`, `BuildDiagnosticProbeCases` | Bounded FIFO eviction ring, strict `\|ShapLogOdds\|` ranking, Shapley additivity computation, live `/v1/explain` hydration, `CONFIRMED_FRAUD` / `FALSE_POSITIVE` SQL persistence | [`queue.go`](./queue.go) |
| **`queue_test.go`** | `TestQueueStore_FiltersFlaggedBandsVerifiesSHAPSortAndPersistsVerdict`, `TestQueueStore_HydratesLiveSHAPFromFraudMLWhenFactorsMissing` | Unit proof verifying `CLEARED` filtering, factor ranking order, invalid verdict rejection, `FALSE_POSITIVE` transitions, & mock `/v1/explain` hydration | [`queue_test.go`](./queue_test.go) |

---

## ⚡ Quick Verification Command

```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\gateway"
go test -v -count=1 ./internal/triage
```

---

<div align="center">

<!-- Bottom Banner -->
<p align="center">
  <img src="../../../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

<p align="center">
  <strong>NOVARIS Analyst Triage Package • Maintained by <a href="https://github.com/charan21042005">Tokachichu Sri Charan</a></strong>
</p>

</div>
