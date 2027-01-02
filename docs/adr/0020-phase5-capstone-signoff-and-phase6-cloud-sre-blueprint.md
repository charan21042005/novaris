<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# 🏛️ ADR-0020: Phase 5 Capstone Sign-Off (`Frontend + MLOps complete`) & Weeks 11–12 Cloud / SRE Blueprint

<p align="center">
  <img src="https://img.shields.io/badge/ADR-0020_(Accepted)-00E676?style=flat-square&logo=markdown&logoColor=white" alt="ADR-0020 Accepted" />
  <img src="https://img.shields.io/badge/Milestone-Day_70_of_84_(Phase_5_Capstone)-00E5FF?style=flat-square&logo=target&logoColor=white" alt="Day 70" />
  <img src="https://img.shields.io/badge/Phase-5_of_6:_Frontend_%2B_MLOps-00C853?style=flat-square&logo=react&logoColor=white" alt="Phase 5 Complete" />
  <img src="https://img.shields.io/badge/Deliverables-5%2F5_Project_Pillars_Certified-00E676?style=flat-square&logo=checkbox&logoColor=white" alt="Deliverables Certified" />
  <img src="https://img.shields.io/badge/Target-Real--Time_Bi--Directional_Push_Verified_E2E-00C853?style=flat-square&logo=socketdotio&logoColor=white" alt="Milestone Target" />
  <img src="https://img.shields.io/badge/ECharts_Gzip-191.57_kB_(Zero_Bloat)-00ADD8?style=flat-square&logo=apacheecharts&logoColor=white" alt="ECharts Gzip" />
  <img src="https://img.shields.io/badge/Next-Weeks_11--12:_Cloud_K8s_%26_SRE-7C4DFF?style=flat-square&logo=kubernetes&logoColor=white" alt="Weeks 11-12" />
  <img src="https://img.shields.io/badge/Outcome-Frontend_%2B_MLOps_complete-00C853?style=flat-square&logo=checkmarx&logoColor=white" alt="Outcome" />
</p>

---

</div>

> **Date:** `2027-01-02` | **Status:** `Accepted`  
> **Phase / Milestone:** Phase 5 Capstone Review & Sign-Off (`Day 70: Review & Buffer — Verify milestone, plan Weeks 11-12`)  
> **Milestone Target:** `Real-time bi-directional push verified end-to-end.`  
> **Outcome Certified:** **`Frontend + MLOps complete`** (`PHASE_5_CAPSTONE_COMPLETED`)  
> **Authors:** NOVARIS Core, Frontend & MLOps Engineering  

---

## 1. Context

Across **Weeks 9 & 10 (`Days 57–70`)**, NOVARIS built two tightly coupled operational planes on top of its sub-`12 ms` Payment Gateway, Kafka Outbox spine, and Fraud AI Engine:
1. **Real-Time Operations & Explainable Triage Frontend (`Week 9`, Days 57–64):** React 19 + TypeScript 7 + Vite 8 + TailwindCSS v4 + Shadcn UI shell, pure-Go RFC 6455 full-duplex WebSocket push (`ws.Hub`), tree-shaken Apache ECharts (`191.57 kB` gzip `echarts-vendor`), TreeSHAP analyst triage queue, Merchant Checkout Simulator, and zero-mock TanStack Query (`v5`) wiring.
2. **Closed-Loop Self-Improving MLOps (`Week 10`, Days 65–70):** Scheduled Apache Airflow `2.10.4` nightly retraining DAGs pulling verified analyst `fraud_reviews` labels, MLflow `2.22.5` model registry experiment comparison & champion promotion (`PR-AUC`, `F1`, `Brier` gates), Evidently AI `0.7.23` continuous feature/prediction drift monitoring, and zero-downtime FastAPI ONNX Runtime atomic pointer hot-reload (`POST /v1/models/reload`).

This formal Phase 5 Capstone ADR certifies all **five official Phase 5 Project Deliverables**, records the **Day 70 Retrospective Answers (`From Memory`, `Explain`, `Do`)**, and locks the **Weeks 11–12 (`Days 71–84`, Phase 6: Cloud, Kubernetes & SRE)** engineering blueprint.

---

## 2. Phase 5 Formal Deliverables Certified Complete (`Day 70`)

All five official deliverables from **`PROJECT — Phase 5: Ops Dashboard & Self-Improving Models`** are certified across Python (`services/fraud-ml`), Airflow (`services/mlops`), Go Gateway (`services/gateway`), and React (`frontend`):

1. **Deliverable 1 — React 19 Operations Dashboard + Live WebSocket Feed + Real-Time ECharts (`Days 57–60, 62`):**
   - Full-duplex RFC 6455 `/ws` handshake + bi-directional `client.ping` / `server.pong`, `client.emit_burst` / live telemetry push, bounded ring buffers, and tree-shaken 4-panel `echarts/core` canvas charts rendering TPS, `CLEARED`/`REVIEW`/`DECLINED` decision split, and nearest-rank `P50 <= P95 <= P99` latency vs. the `12.0 ms` SLA.
2. **Deliverable 2 — Analyst Triage Queue Showing SHAP-Based Risk Factors (`Days 61–62`):**
   - Wait-free `CLEARED` bypass paired with synchronous capture of `[30, 70)` `REVIEW` cases sorted by `|phi_j|`, asserting exact Shapley additivity (`phi_0 + sum(phi_j) == z`), diverging horizontal ECharts SHAP bars, and sticky verdict persistence (`CONFIRMED_FRAUD` / `FALSE_POSITIVE` -> `fraud_reviews`).
3. **Deliverable 3 — Fully Wired Checkout Simulator End-to-End (`Days 63–64`):**
   - Merchant Checkout Simulator firing `POST /v1/checkout/simulate` through Go 5-layer JWT/HMAC perimeter + ONNX/CircuitBreaker scoring into PostgreSQL/in-memory stores, live WebSocket broadcast, Ops ECharts counters, and Triage SHAP workbench with zero mock fallbacks (`GATEWAY OFFLINE` / `UNRUN` on empty workspace).
4. **Deliverable 4 — Nightly Airflow DAG Retraining From Newly Verified Data (`Days 65–66, 69`):**
   - Deterministic `novaris_day66_fraud_retraining` & `novaris_day69_e2e_mlops_loop` TaskFlow DAGs running on `0 2 * * *` cron schedules in Apache Airflow `2.10.4` (WSL2 Ubuntu), extracting verified `fraud_reviews` labels, enforcing champion promotion gates, and triggering atomic ONNX serving deployment.
5. **Deliverable 5 — MLflow Model Registry + Automated Evidently AI Drift Monitoring (`Days 67–69`):**
   - MLflow `2.22.5` sqlite-backed registry tracking run hyperparameters, calibration curves, `PR-AUC`, `ROC-AUC`, `F1`, and immutable `.onnx` + `schema_sha256` digests alongside Evidently AI `0.7.23` (`DataDriftPreset`) KS/Wasserstein/PSI drift reports surfaced live in Go `GET /v1/mlops/integration/status` and React `MlopsConsolePane`.

---

## 3. Day 70 Retrospective Synthesis (`From Memory`, `Explain`, `Do`)

* **From Memory — What a DAG Is & Why Retraining Must Be Scheduled, Not Run Ad Hoc:**  
  A **DAG (Directed Acyclic Graph)** is a topological workflow of tasks (`extract -> join -> train -> export -> gate -> reload`) connected by directed dependencies containing **no cycles**, guaranteeing deterministic topological ordering, atomic per-task retry isolation, backfillable `logical_date` windows, and clean upstream failure short-circuiting. Retraining must run on a **scheduled cadence** (`0 2 * * *` off-peak cron) rather than ad hoc scripts so every model version has reproducible data-window lineage, consistent baseline statistical power, automated quality-gate protection against toxic partial data, audit compliance, and zero surprise compute contention against daytime payment traffic.
* **Explain — How MLflow Lets You Compare Two Model Versions:**  
  MLflow records each candidate training execution as an immutable **Run** tied to a Registered Model version (`v1` vs `v2`). Using identical Feast canonical splits and logged keys, engineers and automated promotion gates diff **Parameters** (`max_depth`, `learning_rate`, `scale_pos_weight`), **Metrics** (`pr_auc`, `roc_auc`, `brier_score`, `f1_at_threshold_70`), **Dataset Tags** (`schema_sha256`, `verified_review_rows`), and **Artifacts** (`model.onnx`, calibration curve plots, SHAP summary) side by side—requiring strict non-regression (`delta_pr_auc >= -0.005`, `onnx_max_drift <= 1e-5`) before swapping the `Production` / `@champion` alias.
* **Do — End-to-End Retrain-to-Deploy Loop Re-Run:**  
  Verified on Day 70 by executing `run_day69_full_mlops_loop(...)` end-to-end (Stage 1 labeled review extraction -> Stage 2 retrain + ONNX export -> Stage 3 MLflow compare/promote -> Stage 4 Evidently drift snapshot -> Stage 5 FastAPI `POST /v1/models/reload` atomic `ort.InferenceSession` swap -> post-reload live inference parity verification) plus WSL2 `airflow dags test` and live Go RFC 6455 bi-directional WebSocket verification.

---

## 4. Decision: Weeks 11–12 (`Phase 6: Cloud Infrastructure, Kubernetes & SRE`, Days 71–84) Blueprint

We formally mark **Phase 5 (`Frontend + MLOps`) COMPLETE (`PHASE_5_CAPSTONE_COMPLETED`)** and freeze the following **Weeks 11–12** delivery plan under [`bin/Daily_Actions/Phase_6_Cloud_and_SRE/`](../../bin/Daily_Actions/Phase_6_Cloud_and_SRE/README.md):

| Week | Days | Engineering Scope & Target Architecture |
| :---: | :---: | :--- |
| **Week 11** | **Days 71–77** | **Container Hardening & Cloud Observability Foundation:** Multi-stage non-root/distroless Dockerfiles (`gateway`, `fraud-ml`, `frontend` Nginx/SPA), Kubernetes Deployment/Service/ConfigMap/Secret manifests & Helm/Kustomize overlays, Terraform VPC/RDS/MSK/EKS IaC modules, Prometheus `/metrics` scraping (`ms` banking histogram buckets matching `<12ms` SLA), Grafana SRE dashboards, W3C OpenTelemetry (`traceparent`) distributed tracing across `Gateway -> Kafka -> Fraud-ML`, and Week 11 Checkpoint Review. |
| **Week 12** | **Days 78–84** | **Autonomous Scaling, Chaos Resilience & Final 84-Day Capstone:** Kubernetes HPA (`CPU / RPS / P99`) + PodDisruptionBudgets, controlled Chaos fault injection (pod kills, broker partition, breaker trip recovery under load), CI/CD GitHub Actions pipelines with Canary/Blue-Green gates, Security & mTLS/Secret audit, Full 84-Day System Load Verification, SRE Runbooks, and Final Day 84 End-to-End NOVARIS Capstone Certification. |

---

## 5. Consequences & Non-Negotiable Phase 5 Regression Gates

* **Positive Consequences:** Eliminates blind payment operations and static decaying fraud models—operators see every checkout event live with zero refresh loops, analysts dispose calibrated `[30, 70)` queues via mathematically sound SHAP drivers, and ML models retrain, register, check drift, and hot-swap ONNX engines without dropping TCP connections.
* **Trade-Offs Accepted:** Local host verification bundles WSL2 Airflow orchestration tests alongside standalone Windows/FastAPI/Go harnesses so developers can prove full closed-loop MLOps locally prior to Week 11 Kubernetes Pod deployment.
* **Non-Negotiable CI Gate:** Every PR entering Phase 6 (`Days 71–84`) MUST keep `cli_phase5_capstone`, `go run ./cmd/phase5audit`, `go test ./...` (`internal/ws`, `internal/triage`, `internal/mlops`), `npm run typecheck && npm run test && npm run build` (`echarts-vendor` `191.57 kB` gzip ceiling), and `verify_day70_phase5_capstone.{ps1,sh}` green.

---

<div align="center">

<!-- Bottom Banner -->
<p align="center">
  <img src="../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

<p align="center">
  <strong>NOVARIS Architecture Vault • Maintained by <a href="https://github.com/charan21042005">Tokachichu Sri Charan</a></strong>
</p>

</div>
