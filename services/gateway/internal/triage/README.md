<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# 🕵️ NOVARIS Analyst Triage & Explainable SHAP Queue (`/services/gateway/internal/triage`)
### Bounded Flagged Case Repository (`REVIEW` / `DECLINED`), Live `/v1/explain` Hydration, Full-Duplex WS Broadcast Sync & `fraud_reviews` Audit Persistence (`Day 61+`)

<p align="center">
  <img src="https://img.shields.io/badge/Phase_1_to_4-COMPLETED_(Backend_%2B_Fraud_AI)-00C853?style=flat-square&logo=checkbox&logoColor=white" alt="Phases 1-4" />
  <img src="https://img.shields.io/badge/Phase_5-Day_61_VERIFIED_(SHAP_Triage_Queue)-00E5FF?style=flat-square&logo=go&logoColor=white" alt="Day 61" />
  <img src="https://img.shields.io/badge/Explainability-Lundberg_TreeSHAP_Local_Accuracy-7C4DFF?style=flat-square&logo=onnx&logoColor=white" alt="TreeSHAP" />
  <img src="https://img.shields.io/badge/Concurrency-sync.RWMutex_%2B_O(1)_Bounded_Ring_(200)-00ADD8?style=flat-square&logo=go&logoColor=white" alt="Bounded Ring" />
  <img src="https://img.shields.io/badge/SQL_Target-fraud__reviews_(CONFIRMED__FRAUD%2FFALSE__POSITIVE)-4169E1?style=flat-square&logo=postgresql&logoColor=white" alt="Postgres" />
  <img src="https://img.shields.io/badge/Hot_Path_Impact-Zero_Lock_Contention_on_CLEARED-00E676?style=flat-square&logo=speedtest&logoColor=white" alt="Zero Hot Path Impact" />
  <img src="https://img.shields.io/badge/Fallback-Day_53_Deterministic_Rules_Safe-FFA000?style=flat-square&logo=shield&logoColor=white" alt="Rule Fallback" />
  <img src="https://img.shields.io/badge/Tests-2%2F2_Unit_%2B_Day_61_Gateway_E2E_PASSED-6E9F18?style=flat-square&logo=gotest&logoColor=white" alt="Tests Passing" />
</p>

---

</div>

## 📌 Package Overview: Turning Black-Box Risk Scores Into Actionable Evidence

[`services/gateway/internal/triage`](../README.md) bridges NOVARIS's sub-12ms Fraud AI engine (`POST /v1/score` + `POST /v1/explain`) and human fraud investigators operating the Day 61 **Analyst Triage UI** (`AnalystTriagePane.tsx`).

Whenever a live transaction or WebSocket probe lands inside Day 54's flagged score bands — **`REVIEW` `[30, 70)`** or **`DECLINED` `[70, 100]`** — `QueueStore.RecordFlagged` captures it cleanly in constant `O(1)` bounded RAM (`DefaultQueueCap = 200`), enforces strict `|ShapLogOdds|` descending factor ranking, verifies **Shapley Local Accuracy additivity** ($\phi_0 + \sum \phi_j = z$), lazily hydrates missing attributions from Fraud-ML's `/v1/explain` endpoint when needed, and persists verified human verdicts (`CONFIRMED_FRAUD` / `FALSE_POSITIVE`) back into PostgreSQL `fraud_reviews` for **Day 66 Nightly Airflow Retraining**.

```mermaid
flowchart LR
    Pay["POST /v1/payments\n(REVIEW 30–70 | DECLINED >= 70)"] -->|"SetOnFlaggedEvent\n(CLEARED < 30 Bypassed)"| Store["QueueStore\n(Bounded 200-Case Ring)"]
    Store -->|"Factors Missing?"| Explain["POST Fraud-ML /v1/explain\n(Real Lundberg TreeSHAP)"]
    Store -->|"GET /v1/triage/queue\nGET /v1/triage/cases/{id}"| UI["Day 61 React Triage UI\n(ShapDriversChart ECharts)"]
    UI -->|"POST /v1/triage/cases/{id}/verdict"| Store
    Store -->|"INSERT INTO fraud_reviews\n(CONFIRMED_FRAUD / FALSE_POSITIVE)"| PG[("PostgreSQL 16\nDay 66 Retraining Labels")]
    Store -->|"novaris.fraud.triaged"| WS["Go ws.Hub\nMulti-Tab Live Sync"]
```

---

## 🔒 Architectural & Concurrency Guarantees

1. **Wait-Free `CLEARED` Traffic Bypass (`< 30` Risk Score):** Over 99% of legitimate transactions clear automatically. `RecordFlagged` checks `Decision` upfront and exits before acquiring `s.mu.Lock()`, preserving NOVARIS's `11,000+ msgs/sec` settlement fast path.
2. **Off-Lock Network & Database I/O:** Remote `POST /v1/explain` hydration (`fetchLiveShapFromML`, bounded `600 ms` timeout) and PostgreSQL inserts (`db.ExecContext`) always execute **outside** `s.mu.Lock()` / `s.mu.RLock()`, eliminating mutex starvation.
3. **Human Determination Immunity:** If an asynchronous Kafka replay or late WebSocket packet re-delivers a case already marked `CONFIRMED_FRAUD` or `FALSE_POSITIVE`, `RecordFlagged` preserves `Status`, `AnalystID`, `AnalystNotes`, and `ReviewedAt` atomically.
4. **Defensive Slice & Pointer Cloning:** Incoming `ExplanationFactors` slices are deep-copied (`factorsCopy` / `cloneCase`) so concurrent reads and caller mutations never trigger Go `-race` warnings.

---

## 📡 Exposed Gateway REST Routes & JSON Contracts

| Route | Method | Query / Body Parameters | Behavior & Output |
| :--- | :---: | :--- | :--- |
| **`/v1/triage/queue`** | `GET` | `?status=ALL\|PENDING\|RESOLVED` `&decision=ALL\|REVIEW\|DECLINED` | Returns `QueueSummary` (`pending_count`, `confirmed_fraud_count`, `false_positive_count`, `review_band_count`, `declined_band_count`, newest-first `cases[]`) |
| **`/v1/triage/probe`** | `POST` | None | Seeds mathematically reconciled `REVIEW` (`54.6%`) + `DECLINED` (`92.4%`) SHAP cases (`is_probe: true`) and pushes live over `ws.Hub` |
| **`/v1/triage/cases/{id}`** | `GET` | Path param `transaction_id` | Returns single `FlaggedCase`, hydrating missing SHAP drivers via Fraud-ML `POST /v1/explain` if `mlURL` is configured |
| **`/v1/triage/cases/{id}/verdict`** | `POST` | `{"verdict": "CONFIRMED_FRAUD" \| "FALSE_POSITIVE", "analyst_id": "...", "notes": "..."}` | Validates verdict (`ErrInvalidVerdict`), writes to `fraud_reviews` SQL if attached, returns `200 FlaggedCase`, and emits WS `novaris.fraud.triaged` |

---

## 🗄️ Downstream PostgreSQL Persistence (`migrations/002_fraud_and_features.sql`)

When a PostgreSQL `*sql.DB` pool is attached, `SubmitVerdict` writes verified labels directly into Day 5's `fraud_reviews` audit table (`verdict IN ('CONFIRMED_FRAUD', 'FALSE_POSITIVE')`) indexed by `idx_fraud_reviews_verdict_time (verdict, reviewed_at DESC)` so Day 66's nightly Airflow DAG reads same-day analyst truth immediately rather than waiting 30–90 days for bank chargebacks.

---

## 📂 Package Files & Symbols Index

| File | Key Types / Functions | Responsibility | Link |
| :--- | :--- | :--- | :---: |
| **`queue.go`** | `QueueStore`, `FlaggedCase`, `QueueSummary`, `VerdictRequest`, `RecordFlagged`, `List`, `Get`, `SubmitVerdict`, `BuildDiagnosticProbeCases` | Bounded FIFO eviction ring, strict `\|ShapLogOdds\|` ranking, Shapley additivity computation, live `/v1/explain` hydration, `CONFIRMED_FRAUD` / `FALSE_POSITIVE` SQL persistence | [`queue.go`](./queue.go) |
| **`queue_test.go`** | `TestQueueStore_FiltersFlaggedBandsVerifiesSHAPSortAndPersistsVerdict`, `TestQueueStore_HydratesLiveSHAPFromFraudMLWhenFactorsMissing` | Unit proof verifying `CLEARED` filtering, factor ranking order, invalid verdict rejection, `FALSE_POSITIVE` transitions, & mock `/v1/explain` hydration | [`queue_test.go`](./queue_test.go) |

---

## ⚡ Quick Verification Commands

```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\gateway"

# 1. Run Go unit tests on internal/triage & internal/ws:
go test -v -count=1 ./internal/triage ./internal/ws

# 2. End-to-end Gateway Day 61 WebSocket + /v1/triage/* + /verdict integration suite:
go test -v -count=1 -run "TestDay59|TestDay60|TestDay61" .

# (On 64-bit Linux/WSL2/CI CGO hosts, also enable `-race`:)
# go test -v -race -count=1 ./internal/triage ./internal/ws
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
