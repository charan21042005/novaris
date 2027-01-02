<div align="center">

<!-- High-Definition Native Static Banner -->
<p align="center">
  <img src="assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

<p align="center">
  <strong>An industrial-grade, event-driven financial engine engineering sub-40ms P99 settlement, zero-drift double-entry ledgers, and real-time sub-12ms adaptive ML fraud scoring.</strong>
</p>

<!-- Metric & Phase Milestone Badges -->
<p align="center">
  <img src="https://img.shields.io/badge/Phase_1-Ledger_%26_Gateway-00C853?style=flat-square&logo=checkbox&logoColor=white" alt="Phase 1 Completed" />
  <img src="https://img.shields.io/badge/Phase_2-Streaming_Core-00E676?style=flat-square&logo=apachekafka&logoColor=white" alt="Phase 2 Completed" />
  <img src="https://img.shields.io/badge/Phase_3-Zero--Race_Safety-00E676?style=flat-square&logo=shield&logoColor=white" alt="Phase 3 Completed" />
  <img src="https://img.shields.io/badge/Phase_4-Fraud_AI_Engine-00E676?style=flat-square&logo=xgboost&logoColor=white" alt="Phase 4 Completed" />
  <img src="https://img.shields.io/badge/Phase_5-COMPLETED_(Frontend_%2B_MLOps_Verified)-00C853?style=flat-square&logo=apacheairflow&logoColor=white" alt="Phase 5 Complete" />
  <br />
  <img src="https://img.shields.io/badge/Throughput-3%2C500%2B_TPS-00C853?style=flat-square&logo=speedtest&logoColor=white" alt="Throughput" />
  <img src="https://img.shields.io/badge/P99_Latency-%3C_40ms-0288D1?style=flat-square&logo=clockify&logoColor=white" alt="Latency" />
  <img src="https://img.shields.io/badge/ML_Inference-%3C_12ms-7B1FA2?style=flat-square&logo=lightning&logoColor=white" alt="ML Inference" />
  <img src="https://img.shields.io/badge/Ledger_Drift-0.00%25_Drift-00B0FF?style=flat-square&logo=checkmarx&logoColor=white" alt="Ledger Drift" />
  <img src="https://img.shields.io/badge/License-MIT-64748B?style=flat-square&logo=git&logoColor=white" alt="License" />
</p>

<!-- Core Tech Stack Badges -->
<p align="center">
  <img src="https://img.shields.io/badge/Go-1.22+-00ADD8?style=for-the-badge&logo=go&logoColor=white" alt="Go" />
  <img src="https://img.shields.io/badge/Python-3.11+-3776AB?style=for-the-badge&logo=python&logoColor=white" alt="Python" />
  <img src="https://img.shields.io/badge/Apache_Kafka-KRaft-231F20?style=for-the-badge&logo=apachekafka&logoColor=white" alt="Kafka" />
  <img src="https://img.shields.io/badge/PostgreSQL-16-4169E1?style=for-the-badge&logo=postgresql&logoColor=white" alt="PostgreSQL" />
  <img src="https://img.shields.io/badge/Redis-7-DC382D?style=for-the-badge&logo=redis&logoColor=white" alt="Redis" />
  <img src="https://img.shields.io/badge/React-19-61DAFB?style=for-the-badge&logo=react&logoColor=black" alt="React 19" />
  <img src="https://img.shields.io/badge/TanStack_Query-v5-FF4154?style=for-the-badge&logo=reactquery&logoColor=white" alt="TanStack Query" />
  <img src="https://img.shields.io/badge/Apache_Airflow-2.10.4-017CEE?style=for-the-badge&logo=apacheairflow&logoColor=white" alt="Apache Airflow" />
  <img src="https://img.shields.io/badge/Apache_ECharts-6.1-E43961?style=for-the-badge&logo=apacheecharts&logoColor=white" alt="Apache ECharts 6.1" />
  <img src="https://img.shields.io/badge/Docker-24+-2496ED?style=for-the-badge&logo=docker&logoColor=white" alt="Docker" />
  <img src="https://img.shields.io/badge/Kubernetes-Orchestration-326CE5?style=for-the-badge&logo=kubernetes&logoColor=white" alt="Kubernetes" />
</p>

---

</div>

## 📌 Executive Overview

**NOVARIS** is an enterprise-grade distributed payment settlement and adaptive fraud intelligence platform. It resolves the classic FinTech paradox: **how to authorize and clear payments in sub-second timeframes without ever dropping money, executing double-charges, or letting adversarial fraud pass through.**

Unlike typical CRUD payment demos, NOVARIS operates as a true **fault-tolerant, event-driven banking core**. It combines mathematical ledger safety (debits always balance credits) with an ultra-fast streaming machine learning inference pipeline (scoring every payment in under 12ms with explainable SHAP vectors).

### 🎯 Key Performance Targets & SLAs

| Metric | Target SLA | Engineering Mechanism |
| :--- | :--- | :--- |
| **Sustained Throughput** | `> 3,500 TPS` | Non-blocking Go Gateway, partitioned Kafka event streaming |
| **End-to-End P99 Latency** | `< 40 ms` | Asynchronous feature store caching & CQRS read/write separation |
| **Fraud Model Inference** | `< 12 ms` | Compiled ONNX Runtime execution over pre-warmed Redis feature tensors |
| **Ledger Integrity** | `100.00%` | Double-entry journal entries + PostgreSQL ACID transactions |
| **Double-Spending Rate** | `0.00%` | Redis Redlock distributed mutex + Optimistic Concurrency Control (`version`) |
| **Fault Recovery** | `Zero Loss` | Transactional Outbox pattern + Dead Letter Queue with exponential backoff |

---

## 🏛️ End-to-End System Architecture

The following diagram illustrates the lifecycle of a transaction through NOVARIS—from external ingestion to distributed validation, real-time ML scoring, transactional ledger settlement, and closed-loop retraining:

```mermaid
flowchart TD
    subgraph ClientLayer ["1. Client & Merchant Edge"]
        Client["Client / Merchant App"]
        WebhookClient["Merchant Webhook Receiver"]
    end

    subgraph IngestionLayer ["2. Edge Security & Ingestion"]
        Gateway["Go API Gateway (Port 8080)"]
        HMAC["HMAC-SHA256 Signature Validator"]
        RateLimiter["Token-Bucket Rate Limiter"]
        IdempCache[("Redis 7: SETNX Idempotency Cache")]
    end

    subgraph StreamingMesh ["3. Resilient Streaming Mesh"]
        OutboxRelay["Transactional Outbox Relay"]
        KafkaIn["Kafka: tx.initiated (KRaft)"]
        KafkaSettled["Kafka: tx.settled"]
        KafkaDeclined["Kafka: tx.declined"]
        DLQ["Kafka: Dead Letter Queue (tx.dlq)"]
    end

    subgraph FeatureML ["4. Real-Time Feature Store & AI Engine"]
        FeastRedis[("Feast Feature Store / Redis\n(Velocity & Geo-Hops)")]
        MLService["Fraud Engine (Python / ONNX Runtime)"]
        XGBoostModel["XGBoost + TreeSHAP (<12ms)"]
        CircuitBreaker["Circuit Breaker (sony/gobreaker)"]
    end

    subgraph DecisionTriage ["5. Decision Routing"]
        Decider{"Risk Score\nEvaluation"}
    end

    subgraph SettlementCore ["6. Financial Settlement & Ledger Core"]
        Redlock[("Redis Redlock Mutex")]
        SettlementWorker["Go Settlement Engine"]
        PostgresDB[("PostgreSQL 16 Engine\n(Double-Entry Accounts & Journal)")]
    end

    subgraph OperationsUI ["7. Observability & Human-in-the-Loop"]
        SocketServer["WebSocket Event Dispatcher"]
        AnalystUI["React 19 Dashboard\n(SHAP Explainability Waterfall)"]
    end

    subgraph MLOpsLoop ["8. Adaptive MLOps Closed Feedback Loop"]
        Airflow["Apache Airflow Retraining DAG"]
        MLflow["MLflow Model Registry"]
        Evidently["Evidently AI Drift Monitor"]
    end

    %% Flow Connections
    Client -->|"POST /v1/transactions\n(HMAC + Idempotency-Key)"| Gateway
    Gateway --> HMAC
    HMAC --> RateLimiter
    RateLimiter --> IdempCache
    Gateway -->|"Write DB Outbox Row"| PostgresDB
    PostgresDB -.->|"Poll / Stream WAL"| OutboxRelay
    OutboxRelay -->|"Publish Partitioned by account_id"| KafkaIn

    KafkaIn --> MLService
    MLService --> FeastRedis
    MLService --> CircuitBreaker
    CircuitBreaker --> XGBoostModel
    XGBoostModel -->|"Score (0-100) + SHAP"| Decider

    Decider -->|"Score < 30 (Auto-Approve)"| SettlementWorker
    Decider -->|"30 <= Score <= 70 (Flagged)"| SocketServer
    Decider -->|"Score > 70 (Auto-Decline)"| KafkaDeclined

    SettlementWorker --> Redlock
    SettlementWorker -->|"Atomic Debit/Credit Journal Entry"| PostgresDB
    SettlementWorker -->|"Publish"| KafkaSettled
    KafkaSettled --> WebhookClient
    KafkaDeclined --> WebhookClient

    SocketServer -->|"Live WS Push"| AnalystUI
    AnalystUI -->|"Analyst Verdict (Fraud / False Positive)"| PostgresDB
    PostgresDB -.->|"Nightly Batch"| Airflow
    Airflow --> MLflow
    Airflow --> Evidently
    MLflow -.->|"Deploy New ONNX Artifact"| MLService
    SettlementWorker -.->|"Poison Pill Error"| DLQ
```

---

## 💡 How NOVARIS Works (In Simple Terms)

For engineers, recruiters, and technical leaders, here is what happens when someone clicks **"Pay Now"**:

```
[1. The Handshake]  ──►  [2. The Memory Lock]  ──►  [3. The Ingestion Stream]
   HMAC Check               Idempotency Guard           Kafka KRaft Topic
        │                           │                           │
        ▼                           ▼                           ▼
[4. The 12ms Brain] ──►  [5. The Double Vault] ──►  [6. The Self-Learning Loop]
   ONNX Risk Scoring        Double-Entry Ledger         Nightly MLOps Retrain
```

1. **The Handshake & Gatekeeper:** The incoming request is cryptographically verified using an HMAC-SHA256 signature to guarantee payload integrity. A token-bucket rate limiter immediately throttles burst attacks.
2. **The Memory Lock (No Double Charging):** A unique `Idempotency-Key` is locked into Redis using atomic `SETNX`. If an unstable mobile network drops and resends the exact same charge, NOVARIS returns the original state without executing another transaction.
3. **The Reliable Publisher (Outbox Pattern):** Rather than blindly sending to Kafka (which could fail mid-way), the event is committed to a PostgreSQL `outbox` table in the exact same transaction. A background relay guarantees at-least-once delivery to Kafka.
4. **The Sub-12ms Brain (Fraud Detection):** While the payment is in flight, the fraud service pulls real-time behavioral features from Redis (e.g. *5 purchases in 60 seconds*, *geo-hop impossible velocity*). An ONNX-compiled XGBoost model scores the transaction (0-100) in under 12ms, generating SHAP attribution factors.
5. **The Double Vault (Financial Settlement):** If approved, the settlement worker acquires a distributed **Redis Redlock** mutex on the payer's account and updates balances using a **PostgreSQL double-entry journal entry** (every credit strictly matches a debit) with an optimistic locking `version` check.
6. **The Human-in-the-Loop Cockpit:** Borderline cases (scores 30–70) are piped over WebSockets into a React 19 analyst dashboard. The analyst inspects the SHAP waterfall graph explaining exactly *why* the transaction was flagged, and submits a verdict.
7. **The Adaptive Feedback Loop:** Confirmed verdicts are compiled into a training dataset. Nightly Airflow DAGs retrain the model, test for drift with Evidently AI, and publish new model checkpoints to MLflow.

---

## ⚙️ Core Technical Pillars

### 1. Zero-Drift Double-Entry Accounting
In NOVARIS, **an account balance is never modified with a naive `UPDATE balance = balance - amount` query**. A direct balance update destroys the audit trail and invites silent race conditions under concurrent load. 

Every financial event creates balanced ledger rows in `journal_entries`:
$$\sum \text{Debits} = \sum \text{Credits}$$

```sql
-- Atomic Journal Entry Creation
BEGIN;
  INSERT INTO journal_entries (transaction_id, account_id, entry_type, amount_cents)
  VALUES ('tx_123', 'sender_acc_uuid', 'DEBIT', 5000);

  INSERT INTO journal_entries (transaction_id, account_id, entry_type, amount_cents)
  VALUES ('tx_123', 'receiver_acc_uuid', 'CREDIT', 5000);

  -- Balance cache updated under Optimistic Concurrency Control
  UPDATE accounts 
  SET balance_cents = balance_cents - 5000, version = version + 1 
  WHERE id = 'sender_acc_uuid' AND version = 3;
COMMIT;
```

### 2. Concurrency Safety: Distributed Redlock + OCC
To guarantee 100% prevention of double-spending under high-concurrency spikes:
- **Redis Redlock Mutex:** Distributed locks are held across independent Redis nodes during critical settlement operations.
- **Optimistic Concurrency Control (OCC):** Each account contains a strictly incrementing `version` column. If two concurrent transactions read version 3, the first to commit updates to version 4; the second write fails atomically and is safely retried.

### 3. Dual-Write Elimination via Transactional Outbox
Writing to a database and publishing to an Apache Kafka message broker in two independent application calls creates an impossible failure mode: if the network breaks between steps, money is charged without notifying downstream systems.

NOVARIS implements the **Transactional Outbox Pattern**:
- The transaction record and an `outbox` event record are committed inside the **exact same ACID PostgreSQL transaction**.
- A decoupled worker reads unpublished events from `outbox` and publishes them to Kafka with delivery acknowledgments (`acks=all`), marking them `PUBLISHED`.

### 4. Circuit Breaker on Real-Time Inference
If the Machine Learning inference pod experiences an unexpected crash or network partition, checkouts should not grind to a halt. NOVARIS integrates `sony/gobreaker`:
- **Closed State:** Normal traffic routes to the ONNX model.
- **Open State (Error Rate > 5%):** Instant fallback to fast, heuristic velocity rules (e.g. maximum transaction size thresholds) so payment authorization latency remains low.
- **Half-Open State:** Periodically tests the ML service with trial canary requests to safely close the circuit upon recovery.

---

## 🗂️ Monorepo Structure

```text
novaris/
├── api/                              # OpenAPI 3.0 specifications (openapi.yaml, openapi.json)
├── assets/                           # SVG header/footer banners & visual documentation assets
├── bin/Daily_Actions/                # Phase 1–5 Daily Engineering Action Logs & Runbooks
├── deployments/
│   ├── docker-compose.yml            # Local dev mesh (Postgres 16, Redis 7, Kafka KRaft)
│   └── postman/                      # End-to-end Postman gateway verification collections
├── docs/
│   ├── adr/                          # Architecture Decision Records (`ADR-0001` .. `ADR-0019`)
│   ├── ADR-002-concurrency-design-decisions.md
│   └── README.md
├── frontend/                         # [Phase 5 Active: Days 57–63 Verified] React 19 + TS + Tailwind v4 + Shadcn UI + WS + ECharts + SHAP Triage + Checkout Simulator
│   ├── components.json               # Shadcn UI CLI config (`new-york`, `rsc: false`, Lucide)
│   ├── src/                          # App, CheckoutSimulatorPane, LiveOpsFeedPane, AnalystTriagePane, charts/{EChartCanvas,OpsChartsDeck,ShapDriversChart}, hooks/, lib/
│   ├── tests/                        # Vitest 5.1.2 + JSDOM + Testing Library specs (`30/30 PASSED` across Days 57–63)
│   └── vite.config.ts                # Native ESM dev server (:5173), @tailwindcss/vite, /api & /ws proxies, echarts-vendor (-49%)
├── loadtests/                        # Grafana k6 load & adversarial stress scripts + baselines
├── migrations/                       # PostgreSQL 16 ledger, fraud & idempotency SQL schemas
├── scripts/                          # PowerShell & Bash runners (frontend/verify_day57..63, chaos, pprof, regression)
├── services/
│   ├── gateway/                      # Ingestion API, RFC 6455 WS Hub, `/v1/checkout/simulate` (`/v1/ops/metrics`, `/v1/triage/*`) & Core Ledger (Go 1.22+, HTTP 8080)
│   │   ├── cmd/                      # 36+ audit, verifier, token & benchmark CLI entrypoints (incl. `week9audit`)
│   │   └── internal/                 # auth, ratelimit, outbox, occ, redis/redlock, settlement, resilience, streaming, ws, triage, checkout
│   ├── settlement/                   # Async Kafka Settlement Worker (main.go, consumer.go, pprof.go)
│   ├── enrichment/                   # Real-Time Kafka -> Redis Feast Feature Enricher (Dockerfile, consumer.go)
│   └── fraud-ml/                     # Adaptive ML Risk Engine (Python 3.10+, FastAPI, Feast, ONNX Runtime, TreeSHAP)
│       ├── app/                      # FastAPI server, Pydantic v2, EDA, Feast bridge, XGBoost, ONNX & TreeSHAP
│       ├── feature_repo/             # Canonical Feast Feature Store (Entities, FileSources, @on_demand UDF, SQLite/Redis)
│       ├── data/                     # Kaggle creditcard.csv (gitignored) & dataset docs
│       ├── models/                   # Serialized xgb_fraud_baseline_v1.{json,onnx} + SHA-256 .meta.json
│       ├── notebooks/                # Executed notebooks (Days 44–56 & Days 60–64: 18 notebooks, 252 PNG multi-panel visuals, err=0)
│       ├── reports/                  # JSON telemetry manifests & Markdown EDA/ML/ONNX/SHAP/Feast/Kafka/Breaker/Threshold/Load reports
│       ├── tests/                    # Automated pytest suite (66/66 tests across Days 43–55)
│       ├── Dockerfile                # Unprivileged runtime container bundling app/ + models/
│       └── requirements.txt          # Pinned Python ML, FastAPI, Feast, TreeSHAP & ONNX Runtime dependencies
├── go.work                           # Multi-module Go workspace across gateway, settlement & enrichment
└── README.md
```

---

## 🚀 Quickstart & Local Setup

### Prerequisites
Ensure your local development machine has:
- **Go:** `v1.22` or later
- **Python:** `v3.10` or later
- **Node.js:** `v20+` or `v24+`
- **Docker Desktop & Docker Compose** (running)

### 1. Clone the Repository
```bash
git clone https://github.com/charan21042005/novaris.git
cd novaris
```

### 2. Boot Up the Local Infrastructure Mesh
Launch PostgreSQL 16, Redis 7, and Apache Kafka (KRaft mode) in Docker:
```bash
docker compose -f deployments/docker-compose.yml up -d
```

### 3. Verify System Health
```bash
# Check PostgreSQL
docker exec -it novaris-postgres pg_isready -U novaris_admin

# Check Redis
docker exec -it novaris-redis redis-cli ping

# Check Go API Gateway Health Endpoint & Day 60 Live Metrics
curl -X GET http://localhost:8080/healthz
curl -X GET http://localhost:8080/v1/ops/metrics
```

### 4. Launch the Live Phase 5 Operations & SHAP Triage Dashboard (`Days 57–62`)
```bash
# Terminal 1 — Go API Gateway + RFC 6455 WebSocket Hub (:8080):
cd services/gateway && go run .

# Terminal 2 — React 19 + Apache ECharts Console (http://127.0.0.1:5173):
cd frontend && npm run dev -- --host 127.0.0.1 --port 5173
```

---

## 📚 Daily Implementation & Theory Action Logs

Every milestone across the 84-day curriculum is documented with textbook-grade depth across dedicated **Phase Action Vaults** in [`bin/Daily_Actions/`](bin/Daily_Actions/README.md), covering first-principles computer science theory, line-by-line code masterclasses, and live verification matrices:

| Phase | Milestone Scope | Core Architectural Deliverables | Action Vault & Master Index | Status |
| :---: | :---: | :--- | :---: | :---: |
| **Phase 1** | Days 01–14 | PostgreSQL 16 Double-Entry Ledger, Go API Gateway, HMAC, Rate Limiting, OCC, Idempotency & Capstone Audit | [Phase 1 Vault](bin/Daily_Actions/Phase_1_Design_and_Ledger/README.md) • [Runbook](bin/Daily_Actions/Phase_1_Design_and_Ledger/COMMANDS_RUNBOOK.md) | ✅ *Completed (100% Certified)* |
| **Phase 2** | Days 15–28 | Distributed Streaming Core, Apache Kafka KRaft, Transactional Outbox Relay, DLQ Routing, Redlock & Event-Driven Settlement | [Phase 2 Vault](bin/Daily_Actions/Phase_2_Streaming_Core/README.md) • [Runbook](bin/Daily_Actions/Phase_2_Streaming_Core/COMMANDS_RUNBOOK.md) | ✅ *Completed (100% Certified)* |
| **Phase 3** | Days 29–42 | Concurrency Safety (`CAP`, 5-Node Redlock, MVCC OCC, Circuit Breaker, Live `k6` 10x Load, Red-Team Double-Spend Block, Chaos Recovery, `pprof`, `ADR-002`) | [Phase 3 Vault](bin/Daily_Actions/Phase_3_Concurrency_Safety/README.md) • [Runbook](bin/Daily_Actions/Phase_3_Concurrency_Safety/COMMANDS_RUNBOOK.md) | ✅ *Completed (100% Certified)* |
| **Phase 4** | Days 43–56 | Real-Time Adaptive Fraud Intelligence Engine (FastAPI, XGBoost $\to$ ONNX `<12ms`, TreeSHAP, Canonical Feast `0.67.0` Store, Kafka `segmentio/kafka-go`, Live Go `CircuitBreaker` Fallback, Calibrated `0-30/30-70/70-100` Bands, Grafana `k6` `HTTP P99 = 9.54ms`, Go `phase4audit` `6.88ms`, `71/71` Pytest, `13/13` Notebooks & [`ADR-0018`](docs/adr/0018-phase4-capstone-signoff-and-phase5-observability-blueprint.md)) | [Phase 4 Vault](bin/Daily_Actions/Phase_4_Fraud_AI_Engine/README.md) • [Runbook](bin/Daily_Actions/Phase_4_Fraud_AI_Engine/COMMANDS_RUNBOOK.md) | ✅ *Completed (100% Certified)* |
| **Phase 5** | Days 57–70 | **COMPLETED (`100% Certified`: `React 19`, `Vite 8`, `TailwindCSS v4`, `Shadcn UI`, Pure-Go RFC 6455 `WebSockets`, Tree-Shaken `Apache ECharts 6.1` `191.57 kB`, Explainable `TreeSHAP` Analyst Triage Queue + `fraud_reviews` Verdicts, Wired `Checkout Simulator` + `TanStack Query`, `Apache Airflow 2.10.4` Nightly Retrain + Integration DAGs (`27/27`), `MLflow 2.22.5` Registry, `Evidently AI 0.7.23` Drift Monitoring, Zero-Downtime `/v1/models/reload` E2E Loop (`47.36 ms`), `38/38` Vitest, `6/6` `cmd/phase5audit`, `6/6` `cli_phase5_capstone`, `467` Notebook PNGs, [`ADR-0020`](docs/adr/0020-phase5-capstone-signoff-and-phase6-cloud-sre-blueprint.md))** | [Phase 5 Vault](bin/Daily_Actions/Phase_5_Frontend_MLOps/README.md) • [Runbook](bin/Daily_Actions/Phase_5_Frontend_MLOps/COMMANDS_RUNBOOK.md) • [Day 70 Capstone Log](bin/Daily_Actions/Phase_5_Frontend_MLOps/Day_70_Action_Log.md) | ✅ *Completed (100% Certified)* |
| **Phase 6** | Days 71–84 | **Weeks 11–12 Cloud Infrastructure, Multi-Stage Docker, Kubernetes, Terraform, Prometheus/Grafana, OpenTelemetry, HPA, Chaos Engineering & Final 84-Day Capstone** | [Phase 6 Vault](bin/Daily_Actions/Phase_6_Cloud_and_SRE/README.md) • [Runbook](bin/Daily_Actions/Phase_6_Cloud_and_SRE/COMMANDS_RUNBOOK.md) | ⏳ *Ready (Day 71 Next)* |

> 💡 **Detailed Day-by-Day Logs:** Consult the [Phase 5 Daily Action Logs (`Days 57–62`)](bin/Daily_Actions/Phase_5_Frontend_MLOps/README.md), [Day 62 Action Log](bin/Daily_Actions/Phase_5_Frontend_MLOps/Day_62_Action_Log.md), [Phase 1 Action Logs Index](bin/Daily_Actions/Phase_1_Design_and_Ledger/README.md#-phase-1-daily-action-logs-index-days-0114), or the [Master Daily Actions Index](bin/Daily_Actions/README.md).

---

## 📊 12-Week Roadmap & Implementation Milestones

```
Phase 1: Design & Ledger (Weeks 1-2)  ──►  Phase 2: Streaming Core (Weeks 3-4)
Postgres Double-Entry, Go Gateway,           Kafka KRaft Ingestion, DLQ,
HMAC & Rate Limiting                         Outbox Relay, Partitioning
                 │                                        │
                 ▼                                        ▼
Phase 3: Concurrency Safety (Weeks 5-6)  Phase 4: Fraud AI Engine (Weeks 7-8)
Redis Redlock, Optimistic Locking,           XGBoost + ONNX (<12ms), Feast
Race Condition Stress Testing                Feature Store, TreeSHAP
                 │                                        │
                 ▼                                        ▼
Phase 5: Frontend & MLOps (Weeks 9-10) ──► Phase 6: Cloud & SRE (Weeks 11-12)
React 19 WebSockets, Triage UI,              K8s, ArgoCD GitOps, k6 Load Test,
Airflow Automated Retraining DAG             Litmus Chaos Engineering
```

---

## 📄 License & Attribution

This project is licensed under the **MIT License** — see the [LICENSE](LICENSE) file for complete details.

<div align="center">

<!-- High-Definition Native Static Footer -->
<p align="center">
  <img src="assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

<p align="center">
  <strong>Engineered by <a href="https://github.com/charan21042005">Tokachichu Sri Charan</a></strong><br>
  <em>Distributed Systems • FinTech Engineering • Applied Machine Learning • SRE</em>
</p>

</div>
