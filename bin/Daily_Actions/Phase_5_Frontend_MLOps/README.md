<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# 🎨🔄 Phase 5: Frontend Operations Dashboard & Self-Improving MLOps
### Master Engineering Action Logs • Days 57 through 70 (Weeks 9–10)
#### Making NOVARIS Observable & Self-Improving: React 19 + TypeScript + Vite + TailwindCSS/Shadcn UI + Full-Duplex WebSockets + Apache ECharts + TreeSHAP Analyst Triage + TanStack Query + Airflow Nightly Retraining DAGs + MLflow Registry + Evidently AI Drift Monitoring

<p align="center">
  <img src="https://img.shields.io/badge/Phase_1_Capstone-COMPLETED_(100%25_Verified)-00C853?style=flat-square&logo=checkbox&logoColor=white" alt="Phase 1 Capstone" />
  <img src="https://img.shields.io/badge/Phase_2_Capstone-COMPLETED_(100%25_Verified)-00E676?style=flat-square&logo=apachekafka&logoColor=white" alt="Phase 2 Capstone" />
  <img src="https://img.shields.io/badge/Phase_3_Capstone-COMPLETED_(10x_Zero_Race)-00E676?style=flat-square&logo=shield&logoColor=white" alt="Phase 3 Capstone" />
  <img src="https://img.shields.io/badge/Phase_4_Capstone-COMPLETED_(Fraud_AI_Engine_%7C_k6_9.54ms)-00E676?style=flat-square&logo=onnx&logoColor=white" alt="Phase 4 Capstone" />
  <img src="https://img.shields.io/badge/Phase-5_of_6:_Frontend_%2B_MLOps-00E5FF?style=flat-square&logo=react&logoColor=white" alt="Phase 5" />
  <img src="https://img.shields.io/badge/Milestones-Days_57_to_70_(Weeks_9--10)-7C4DFF?style=flat-square&logo=target&logoColor=white" alt="Milestones" />
  <img src="https://img.shields.io/badge/Target-Real--Time_Bi--Directional_Push_Verified_E2E-00C853?style=flat-square&logo=socketdotio&logoColor=white" alt="Milestone Target" />
  <img src="https://img.shields.io/badge/Status-CAPSTONE_COMPLETE_(Day_70_Frontend_%2B_MLOps_Verified)-00C853?style=flat-square&logo=checkmarx&logoColor=white" alt="Phase 5 Complete" />
  <img src="https://img.shields.io/badge/Tech_Stack-React_19_%7C_TypeScript_%7C_WS_%7C_ECharts_%7C_Airflow_%7C_MLflow_%7C_Evidently-61DAFB?style=flat-square&logo=react&logoColor=black" alt="Tech Stack" />
</p>

---

</div>

## 📌 Phase 5 Overview: Making the System Observable & Self-Improving

Across **Phases 1–4 (`Days 01–56`)**, NOVARIS engineered and certified its complete high-integrity backend & AI brain: a double-entry PostgreSQL core ledger, 5-layer cryptographic Go API Gateway, Apache Kafka KRaft + Outbox streaming spine, 5-node Redlock + OCC concurrency hardening, and a sub-`12 ms` (`9.5443 ms` live Grafana `k6` P99) FastAPI + C++ ONNX + Lundberg TreeSHAP + Canonical Feast `0.67.0` + `CircuitBreaker` Fraud AI Engine ([`Phase 4 Vault`](../Phase_4_Fraud_AI_Engine/README.md), [`ADR-0018`](../../../docs/adr/0018-phase4-capstone-signoff-and-phase5-observability-blueprint.md)).

In **Phase 5 (Weeks 9 & 10, Days 57–70)**, NOVARIS builds two transformative layers:
1. **The Live Operations & Analyst Triage Dashboard (`Week 9`, Days 57–64):** A modern **React 19 + TypeScript + Vite + TailwindCSS + Shadcn UI** portal powered by persistent **full-duplex WebSockets**, **Apache ECharts**, interactive **TreeSHAP visual attribution breakdowns**, a **Merchant Checkout Simulator**, and zero-mock **TanStack Query** live wiring so human operators and fraud analysts see transactions stream and intervene live without refreshing.
2. **Closed-Loop Self-Improving MLOps (`Week 10`, Days 65–70):** Automated **Apache Airflow** nightly retraining DAGs pulling newly verified fraud analyst labels from PostgreSQL (`fraud_reviews`), versioned experiment tracking & promotion gates via **MLflow Model Registry**, and continuous feature/prediction drift surveillance via **Evidently AI**—closing the loop cleanly back into `services/fraud-ml`!

```mermaid
flowchart LR
    subgraph WEEK9["Week 9: Real-Time React 19 Ops Dashboard & SHAP Analyst Triage (Days 57–64)"]
        D57["Day 57: React 19\n+ TS + Vite Setup"]
        D58["Day 58: TailwindCSS\n+ Shadcn UI Shell"]
        D59["Day 59: WebSocket\nFull-Duplex Live Stream"]
        D60["Day 60: ECharts\nTPS & Latency Graphs"]
        D61["Day 61: Analyst Triage\n+ SHAP Factors UI"]
        D62["Day 62: Buffer & Review\n(Week 9 Functional)"]
        D63["Day 63: Merchant\nCheckout Simulator"]
        D64["Day 64: TanStack Query\nFull Live Wiring"]
        D57 --> D58 --> D59 --> D60 --> D61 --> D62 --> D63 --> D64
    end

    subgraph WEEK10["Week 10: Autonomous Retraining, Versioning & Drift Surveillance (Days 65–70)"]
        D65["Day 65: Airflow\nSetup & First DAG"]
        D66["Day 66: Nightly Fraud\nRetraining DAG"]
        D67["Day 67: MLflow\nModel Registry"]
        D68["Day 68: Evidently AI\nDrift Monitoring"]
        D69["Day 69: Full Retrain\n-> Deploy E2E Loop"]
        D70["Day 70: Phase 5 Sign-Off\n(Weeks 11-12 Plan)"]
        D65 --> D66 --> D67 --> D68 --> D69 --> D70
    end

    WEEK9 ==> WEEK10
```

### Mandatory Phase 5 Capstone Deliverables (`PROJECT — Phase 5: Ops Dashboard & Self-Improving Models`)
1. **React 19 Live Operations Dashboard:** Real-time WebSocket transaction feed paired with interactive Apache ECharts throughput and `<12ms` latency panels.
2. **Explainable Analyst Triage Queue:** Interactive human-review workflow rendering calibrated `[30, 70)` flagged payments alongside live **TreeSHAP** positive/negative risk driver attributions.
3. **End-to-End Merchant Checkout Simulator:** Live merchant UX demonstrating payment submission $\to$ Go Gateway $\to$ Fraud AI scoring $\to$ Kafka $\to$ WebSocket ops push cleanly.
4. **Automated Nightly Airflow Retraining DAG:** Scheduled pipeline ingesting analyst-verified labels (`fraud_reviews`) cleanly into reproducible XGBoost $\to$ ONNX retraining runs.
5. **MLflow Registry + Evidently AI Drift Detection:** Formal staging/production model versioning combined with automated statistical distribution & model-drift reporting.

> 🏁 **Official Phase 5 Milestone Target (Day 70):** **`Real-time bi-directional push verified end-to-end.`** (`Frontend + MLOps complete`)

---

## ⚡ Phase 5 Testing & CLI Verification Runbook

Copy-pasteable `npm`/`vite` dev commands, WebSocket live event probes, React/Playwright/Vitest checks, Airflow DAG triggers, MLflow UI/registry checks, and Evidently AI drift CLI commands will be maintained progressively day-by-day in:  
📖 **[`./COMMANDS_RUNBOOK.md`](./COMMANDS_RUNBOOK.md)** *(scaffolded and ready to expand as Days 57–70 are built)*

---

## 🗺️ Phase 5 Daily Action Logs Index (Days 57–70)

*(Curriculum-aligned scaffold per `Novaris_84Day_Roadmap_Elaborated.docx` (`Pages 25–30`) and [`ADR-0018`](../../../docs/adr/0018-phase4-capstone-signoff-and-phase5-observability-blueprint.md). Each Action Log will be authored upon day completion and verification.)*

| Day | Milestone Focus | Objective, Core Tech Stack & Outcome Target | Action Log Document | Status |
| :---: | :--- | :--- | :---: | :---: |
| **Day 57** | **React Project Setup** | Scaffold dashboard with `React 19.3.1`, `TypeScript 7.1.2`, `Vite 8.4.5` (`313ms` ready, `5/5` Vitest, `tsc 0 errors`, live HTTP `200` probe -> *Dev server running, blank shell live*) | [**`Day_57_Action_Log.md`**](./Day_57_Action_Log.md) | ✅ *VERIFIED (Day 57)* |
| **Day 58** | **UI Foundation** | Tailwind v4 `@theme inline` + Shadcn UI (`Button`, `Badge`, `Card`, `Tabs`, `Separator`), collapsible `SidebarNav` + mobile drawer, & Dark/Light toggle (`10/10` Vitest -> *Core UI shell styled and responsive*) | [**`Day_58_Action_Log.md`**](./Day_58_Action_Log.md) | ✅ *VERIFIED (Day 58)* |
| **Day 59** | **WebSocket Basics** | Pure-Go RFC 6455 Hub (`internal/ws`, `/ws`, `/v1/payments` live push) + React `useNovarisWebSocket` & `LiveOpsFeedPane` (`15/15` Vitest, live proxied push `DAY_59_WEBSOCKET_LIVE_VERIFIED` -> *Live events appear with no refresh*) | [**`Day_59_Action_Log.md`**](./Day_59_Action_Log.md) | ✅ *VERIFIED (Day 59)* |
| **Day 60** | **Ops Dashboard** | Tree-shaken `echarts/core` 4-panel Ops Deck (`30s TPS`, `P50/P95/P99 vs 12.0ms SLA`, `Histogram`, `Verdict Donut`) + Go `OpsMetricsTracker` (`/v1/ops/metrics`) + `day60_ops_telemetry_visualization.ipynb` (`6` PNGs) + `19/19` Vitest (`DAY_60_ECHARTS_DASHBOARD_VERIFIED` -> *Live metrics visualized*) | [**`Day_60_Action_Log.md`**](./Day_60_Action_Log.md) | ✅ *VERIFIED (Day 60)* |
| **Day 61** | **Analyst Triage UI** | Go `internal/triage` queue (`/v1/triage/*`) + live WS SHAP factors + React `AnalystTriagePane` & diverging ECharts `ShapDriversChart` + `CONFIRMED_FRAUD`/`FALSE_POSITIVE` -> `fraud_reviews` SQL + `day61_analyst_triage_shap_ui.ipynb` (`25` PNGs) + `23/23` Vitest (`DAY_61_ANALYST_SHAP_TRIAGE_VERIFIED` -> *Analyst can see risk factors per case*) | [**`Day_61_Action_Log.md`**](./Day_61_Action_Log.md) | ✅ *VERIFIED (Day 61)* |
| **Day 62** | **Buffer & Review (Week 9)** | Go `cmd/week9audit` (`6/6` -> `WEEK_9_FRONTEND_CORE_FUNCTIONAL`) + [`ADR-0019`](../../../docs/adr/0019-week9-frontend-core-architecture-and-review-signoff.md) + React Fiber `week9audit.test.tsx` (`25/25` Vitest) + `verify_day62_week9_review` + `day62_week9_review_stability.ipynb` (`25` PNGs -> *Frontend core functional*) | [**`Day_62_Action_Log.md`**](./Day_62_Action_Log.md) | ✅ *VERIFIED (Day 62)* |
| **Day 63** | **Checkout Simulator** | Go `internal/checkout` + `POST /v1/checkout/simulate` (`JWT+RateLimit+HMAC+Idemp+Fraud`) + React `CheckoutSimulatorPane` + `day63_checkout_simulator_e2e.ipynb` (`35` PNGs) + `30/30` Vitest (`DAY_63_CHECKOUT_SIMULATOR_VERIFIED` -> *End-to-end demo flow works visually*) | [**`Day_63_Action_Log.md`**](./Day_63_Action_Log.md) | ✅ *VERIFIED (Day 63)* |
| **Day 64** | **Full Wiring (`TanStack Query`)** | Installed `@tanstack/react-query`, wired `BlankWorkspaceCanvas` (`7`-route probes), `LiveOpsFeedPane` (`/v1/ops/metrics` strip), `AnalystTriagePane`, `CheckoutSimulatorPane` (`GET /presets`), & `ArchitectureBlueprintPane` with WebSocket `lastSequence` invalidation, removed `DEFAULT_CHECKOUT_PRESETS`, `35/35` Vitest (`8` files), `TestDay64`, & `day64_tanstack_query_full_wiring.ipynb` (`40` PNGs -> **`DAY_64_FULL_WIRING_VERIFIED` — *No mock data remaining***) | [**`Day_64_Action_Log.md`**](./Day_64_Action_Log.md) | ✅ *VERIFIED (Day 64)* |
| **Day 65** | **Airflow Setup** | Installed Apache Airflow `2.10.4` inside WSL2 (`novaris_day65_pipeline_heartbeat` cron `* * * * *`), Kahn topological check (`6/6` Pytest), live scheduled tick (`scheduled__... -> success`), Go `internal/mlops` (`/v1/mlops/airflow/status`) & `MlopsConsolePane` (`37/37` Vitest -> **`DAY_65_AIRFLOW_SCHEDULE_VERIFIED` — *DAG runs on schedule locally***) | [**`Day_65_Action_Log.md`**](./Day_65_Action_Log.md) | ✅ *VERIFIED (Day 65)* |
| **Day 66** | **Retraining DAG** | Built closed-loop `novaris_day66_nightly_retraining` 6-stage Airflow DAG + `retrain_pipeline.py` ingesting `48` verified `fraud_reviews` labels -> Candidate XGBoost (`PR-AUC=0.8411`, `Brier=0.000384`, `ECE=0.000162`) -> compiled `.onnx` (`max_abs_diff=1.8e-7`) + Go `/v1/mlops/retraining/status` + React Champion-vs-Candidate UI + `day66_nightly_retraining_dag.ipynb` (`36` PNGs / `40` Visuals) + real `scheduled__` cron tick (`DAY_66_RETRAINING_DAG_VERIFIED` — *New model trained from verified data*) | [**`Day_66_Action_Log.md`**](./Day_66_Action_Log.md) | ✅ *VERIFIED (Day 66)* |
| **Day 67** | **MLflow Registry** | Installed `MLflow 2.22.5`, stood up ACID SQLite `services/mlops/mlflow/mlflow.db` + artifact store, built `mlflow_registry.py` (`Day_46 @production v1`, `Day_66 @staging v2`, `Day_67 @challenger v3`, safety-gated promotion/rollback), wired 4-stage `novaris_day67_mlflow_registry_sync` Airflow DAG (`5/5` WSL2 + `airflow dags test`), Go `/v1/mlops/mlflow/registry`, React 19 + ECharts cross-version comparison (`37/37` Vitest, `191.57 kB`), `day67_mlflow_model_registry.ipynb` (`39` PNGs), & `verify_day67_mlflow.ps1` (`DAY_67_MLFLOW_REGISTRY_VERIFIED` — *Model versions tracked and comparable*) | [**`Day_67_Action_Log.md`**](./Day_67_Action_Log.md) | ✅ *VERIFIED (Day 67)* |
| **Day 68** | **Drift Monitoring (`Evidently AI`)** | Installed `evidently 0.7.23`, built `drift_monitor.py` + `cli_drift_monitor.py` auditing `13` features + prediction scores (`baseline_holdout` `0.0%` drift vs `shifted_canary` `84.62%` drift, `pred_psi=5.6193`, standalone `4.77 MB` HTML dashboards + atomic JSON), wired 4-stage `novaris_day68_evidently_drift_monitor` Airflow DAG (`5/5` WSL2 + `airflow dags test`), Go `/v1/mlops/drift/status`, React ECharts PSI comparison chart (`37/37` Vitest, `191.57 kB`), `day68_evidently_drift_monitoring.ipynb` (`54` PNGs), & `verify_day68_drift.ps1` (`DAY_68_EVIDENTLY_DRIFT_VERIFIED` — *Drift reports generated automatically*) | [**`Day_68_Action_Log.md`**](./Day_68_Action_Log.md) | ✅ *VERIFIED (Day 68)* |
| **Day 69** | **MLOps Integration** | Built zero-downtime `POST /v1/models/reload` + `GET /v1/models/active` + `X-Model-Version`/`X-Model-SHA256` headers, full 5-stage `mlops_loop.py` (`Drift -> Retrain+ONNX -> MLflow Promote -> Live /v1/score -> Rollback -> Restore`), 5-stage `novaris_day69_e2e_mlops_loop` Airflow DAG (`5/5` WSL2 + `airflow dags test -> success`), Go `GET /v1/mlops/integration/status`, React E2E stage chart (`37/37` Vitest, `191.57 kB`), `day69_mlops_integration_e2e.ipynb` (`30` PNGs / `90` charts), & `verify_day69_mlops_loop.ps1` (`DAY_69_MLOPS_INTEGRATION_VERIFIED` — *New model version reaches scoring service*) | [**`Day_69_Action_Log.md`**](./Day_69_Action_Log.md) | ✅ *VERIFIED (Day 69)* |
| **Day 70** | **Phase 5 Review & Sign-Off** | Certified `6/6` `cli_phase5_capstone` + `cmd/phase5audit` (`Real-time bi-directional push verified end-to-end.`), re-ran closed-loop `v1 -> v2` (`47.36 ms` hot-reload), `27/27` WSL2 Airflow, `38/38` Vitest (`191.57 kB` ECharts), `30`-PNG / `90`-visual `day70_phase5_capstone_signoff.ipynb`, [`ADR-0020`](../../../docs/adr/0020-phase5-capstone-signoff-and-phase6-cloud-sre-blueprint.md) & [`Phase_6_Cloud_and_SRE`](../Phase_6_Cloud_and_SRE/README.md) (`Frontend + MLOps complete`) | [**`Day_70_Action_Log.md`**](./Day_70_Action_Log.md) | ✅ *COMPLETED (Day 70 Capstone)* |

---

## 🧠 Foundational Phase 5 Engineering Concepts Preview

```mermaid
flowchart TB
    Shopper["Day 63 Checkout Simulator\n(React 19 UI)"] -->|"HTTP POST /v1/payments"| GW["Go Gateway + Fraud-ML ONNX\n(< 12ms Scoring + TreeSHAP)"]
    GW -->|"Full-Duplex WebSocket Push"| Ops["Days 59–61 Live Ops & Triage UI\n(ECharts + SHAP Attribution Bars)"]
    Ops -->|"Analyst Confirm / Override"| PG[("PostgreSQL fraud_reviews\nVerified Ground-Truth Labels")]
    PG -->|"Day 66 Nightly Airflow DAG"| Train["XGBoost + ONNX Export\n(Logged to Day 67 MLflow)"]
    Train --> Ev["Day 68 Evidently AI\nData & Concept Drift Audit"]
    Ev -->|"Promote Model Version"| GW
```

### Core Architectural Principles Governing Weeks 9–10:
1. **Event-Driven UI Without Polling (`Virtual DOM + WebSockets`):** Instead of burning Gateway threads with 1-second HTTP polling timers, React subscribes cleanly to one full-duplex WebSocket stream and diffs only changed Virtual DOM nodes (`0` full-page reloads).
2. **Closed-Loop Human-in-the-Loop Feedback:** Every analyst triage click in **Week 9** becomes clean verified label signal inside `fraud_reviews`, solving fraud label delay (`chargebacks take weeks; analyst verdicts arrive same-day!`) for **Week 10** retraining DAGs!
3. **Zero Silent Model Rot (`MLflow + Evidently`):** Data distributions evolve constantly as attackers adapt (`concept drift`) or shopper patterns shift (`covariate drift`). Versioning artifacts cleanly via MLflow + automated Evidently statistical checks eliminates undocumented notebook overwrites permanently.

> 🔗 **Related Phase Contracts:** [`Phase 4 Fraud AI Vault`](../Phase_4_Fraud_AI_Engine/README.md) • [`ADR-0018`](../../../docs/adr/0018-phase4-capstone-signoff-and-phase5-observability-blueprint.md) • [`services/fraud-ml/README.md`](../../../services/fraud-ml/README.md) • [`services/gateway/README.md`](../../../services/gateway/README.md)

---

<div align="center">

<!-- Bottom Banner -->
<p align="center">
  <img src="../../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

<p align="center">
  <strong>NOVARIS Engineering Action Logs • Phase 5 Vault (Frontend + MLOps) • Maintained by <a href="https://github.com/charan21042005">Tokachichu Sri Charan</a></strong>
</p>

</div>
