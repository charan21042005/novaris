<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# 📅 NOVARIS • Daily Engineering Action Logs
### Comprehensive Day-by-Day Implementation, Explanations & Learning Records Across the 84-Day Master Curriculum

<p align="center">
  <img src="https://img.shields.io/badge/Phase_1_Capstone-COMPLETED_(100%25_Verified)-00C853?style=flat-square&logo=checkbox&logoColor=white" alt="Phase 1 Capstone" />
  <img src="https://img.shields.io/badge/Phase_2_Capstone-COMPLETED_(Streaming_Core)-00E676?style=flat-square&logo=apachekafka&logoColor=white" alt="Phase 2 Capstone" />
  <img src="https://img.shields.io/badge/Phase_3_Capstone-COMPLETED_(10x_Zero_Race)-00E676?style=flat-square&logo=shield&logoColor=white" alt="Phase 3 Capstone" />
  <img src="https://img.shields.io/badge/Phase_4_Capstone-COMPLETED_(Fraud_AI_Engine_%7C_k6_9.54ms)-00C853?style=flat-square&logo=onnx&logoColor=white" alt="Phase 4 Capstone" />
  <img src="https://img.shields.io/badge/Phase_5_Progress-Day_70_VERIFIED_(Phase_5_Capstone_COMPLETE)-00C853?style=flat-square&logo=react&logoColor=white" alt="Phase 5 Capstone Complete" />
  <img src="https://img.shields.io/badge/Progress-Day_1_to_84-00E5FF?style=flat-square&logo=gitbook&logoColor=white" alt="Progress" />
  <img src="https://img.shields.io/badge/Target-Zero_to_Production-00C853?style=flat-square&logo=target&logoColor=white" alt="Target" />
  <img src="https://img.shields.io/badge/Architecture-Modular_Phase_Vaults-7C4DFF?style=flat-square&logo=visualstudiocode&logoColor=white" alt="Architecture" />
  <img src="https://img.shields.io/badge/Documentation-Textbook_Standard-FFA000?style=flat-square&logo=readthedocs&logoColor=white" alt="Docs" />
</p>

---

</div>

## 🎯 Purpose of This Directory

This directory acts as the **central day-by-day learning journal and technical breakdown** of everything built in NOVARIS. To maintain clean ergonomics across the 12-week, 84-day master build, all daily logs are partitioned into **Phase-specific vaults**:

1. **Plain-English Explanations:** Every architectural concept explained so clearly that even a beginner or non-technical stakeholder can follow.
2. **Line-by-Line Code Walkthroughs:** Why each line of Go, Python, SQL, or Docker config was written and what alternative approaches were rejected.
3. **Local Testing & Verification:** Concrete CLI commands and expected outputs proving the day's milestone was met.
4. **Interview Talking Points:** What questions hiring managers ask about that day's work and how to answer them with confidence.

---

## ⚡ Phase 1 Testing & CLI Verification Runbook

Looking for copy-pasteable commands to run or probe any Phase 1 milestone? Check the centralized cheat sheet:  
👉 **[`Phase_1_Design_and_Ledger/COMMANDS_RUNBOOK.md`](./Phase_1_Design_and_Ledger/COMMANDS_RUNBOOK.md)** — Master copy-paste runbook containing all Docker setup commands, `curl` probes, CLI generators, Postman collections, and PowerShell scripts for Phase 1.

---

## 📂 Phase Vaults Directory Structure

```
bin/Daily_Actions/
├── README.md                                   # Root directory index (this file)
│
├── Phase_1_Design_and_Ledger/                 # 🏛️ Phase 1: Weeks 1-2 (Days 01–14) — [COMPLETED VAULT]
│   ├── README.md                               # Phase 1 master index, architecture overview & badges
│   ├── COMMANDS_RUNBOOK.md                     # Centralized test & run cheat sheet for Phase 1 milestones
│   ├── Day_01_Action_Log.md                    # Day 01: Monorepo, Docker Compose & Ledger Schema Foundation
│   ├── Day_02_Action_Log.md                    # Day 02: JWT Authentication & Middleware Pipeline
│   ├── Day_03_Action_Log.md                    # Day 03: HMAC-SHA256 Request Signing & Replay Defense
│   ├── Day_04_Action_Log.md                    # Day 04: Token-Bucket Rate Limiter & Concurrency Defense
│   ├── Day_05_Action_Log.md                    # Day 05: Ledger Schema, Human Fraud Reviews & Composite Indexes
│   ├── Day_06_Action_Log.md                    # Day 06: Atomic Settlement Logic, Double-Entry Writes & Rollbacks
│   ├── Day_07_Action_Log.md                    # Day 07: Testing Discipline, Table-Driven Tests & Mock Isolation
│   ├── Day_08_Action_Log.md                    # Day 08: Concurrency Stress Testing & Race Detection
│   ├── Day_09_Action_Log.md                    # Day 09: Optimistic Concurrency Control (OCC) & Version Columns
│   ├── Day_10_Action_Log.md                    # Day 10: Idempotent API Design, Request Hashing & Cached Replays
│   ├── Day_11_Action_Log.md                    # Day 11: Integration Wiring, End-to-End Contracts & Postman Suite
│   ├── Day_12_Action_Log.md                    # Day 12: Documentation Discipline: OpenAPI 3.0 & ADR Repository
│   ├── Day_13_Action_Log.md                    # Day 13: Concurrency Load Scripting (k6 & Hot-Wallet Contention)
│   └── Day_14_Action_Log.md                    # Day 14: Phase 1 Capstone Review & Final Sign-Off (COMPLETED)
│
├── Phase_2_Streaming_Core/                     # 🚀 Phase 2: Weeks 3-4 (Days 15–28) — [COMPLETED VAULT]
│   ├── COMMANDS_RUNBOOK.md                     # Phase 2 master verification cheat sheet & testing runbook
│   ├── Day_15_Action_Log.md                    # Day 15: Apache Kafka Fundamentals, Topics, Partitions, Brokers & KRaft
│   ├── Day_16_Action_Log.md                    # Day 16: Go Kafka Producer, tx.initiated Event Publishing & Topic Visibility
│   ├── Day_17_Action_Log.md                    # Day 17: Resilient Consumer Groups, Offsets & Decoupled Settlement Worker
│   ├── Day_18_Action_Log.md                    # Day 18: Transactional Outbox Pattern, Atomicity & Zero-Loss Crash Recovery
│   ├── Day_19_Action_Log.md                    # Day 19: Redis Fundamentals, In-Memory Leases, SETNX & TTL Engine
│   ├── Day_20_Action_Log.md                    # Day 20: Redis Velocity Counters, Sliding-Window Signals & Live Feature Cache
│   ├── Day_21_Action_Log.md                    # Day 21: Buffer & Review — Week 3 Milestone Retrospective & Pipeline Certification
│   ├── Day_22_Action_Log.md                    # Day 22: Dead Letter Queues (DLQ), Confluent Retry Topics & Exponential Backoff
│   ├── Day_23_Action_Log.md                    # Day 23: Redis Redlock, Multi-Node Quorum Consensus & Account Concurrency Control
│   ├── Day_24_Action_Log.md                    # Day 24: Kafka-Driven Settlement, Event-Driven Refactor & Consumer Groups
│   ├── Day_25_Action_Log.md                    # Day 25: Feature Enrichment Service & Feast Online Feature Store
│   ├── Day_26_Action_Log.md                    # Day 26: Partitioning & Ordering Guarantees (`account_id` FIFO)
│   ├── Day_27_Action_Log.md                    # Day 27: Integration + Full-Flow Load Test (`>5,000 msgs/sec` Sustained)
│   ├── Day_28_Action_Log.md                    # Day 28: Phase 2 Capstone Review & Streaming Core Sign-Off (COMPLETED)
│   └── README.md                               # Phase 2 master index, Kafka/Redis architecture & roadmap
├── Phase_3_Concurrency_Safety/                 # 🛡️ Phase 3: Weeks 5-6 (Days 29–42) — [COMPLETED VAULT]
│   ├── COMMANDS_RUNBOOK.md                     # Phase 3 master copy-paste testing, 10x capstone & chaos runbook
│   ├── Day_29_Action_Log.md                    # Day 29: Distributed Systems Theory (CAP Theorem & Race Conditions)
│   ├── Day_30_Action_Log.md                    # Day 30: Redlock Refinement (Lock Expiry, Quorum Crashes & Lua CAS)
│   ├── Day_31_Action_Log.md                    # Day 31: OCC Refinement (Auto-Retry vs Redlock Division)
│   ├── Day_32_Action_Log.md                    # Day 32: Circuit Breaker Pattern (`Closed -> Open -> Half-Open`)
│   ├── Day_33_Action_Log.md                    # Day 33: Load Testing Setup (Open-Loop Grafana `k6` Baselines)
│   ├── Day_34_Action_Log.md                    # Day 34: Adversarial Testing (`100` Parallel Double-Spend Defense)
│   ├── Day_35_Action_Log.md                    # Day 35: Week 5 Buffer, Spaced Recall & Concurrency Findings (`week5audit`)
│   ├── Day_36_Action_Log.md                    # Day 36: Chaos Engineering (Mid-Batch Container Kills & Zero-Loss Recovery)
│   ├── Day_37_Action_Log.md                    # Day 37: Delve Distributed Debugging Pass & Race Fixes
│   ├── Day_38_Action_Log.md                    # Day 38: Expanded `100`-Test Concurrent `-race` Suite (`D38-001..100`)
│   ├── Day_39_Action_Log.md                    # Day 39: Performance Profiling (`go tool pprof` + `ADR-0014`)
│   ├── Day_40_Action_Log.md                    # Day 40: Concurrency Documentation (`docs/ADR-002` + `ADR-0015`)
│   ├── Day_41_Action_Log.md                    # Day 41: Full Integrated Phases 1–3 Regression Testing (`verifyregression`)
│   ├── Day_42_Action_Log.md                    # Day 42: Phase 3 Capstone Review & Sign-Off (`10x` Zero-Race Complete)
│   └── README.md                               # Phase 3 master index, Redlock/OCC hardening, Chaos & 10x capstone hub
├── Phase_4_Fraud_AI_Engine/                    # 🧠 Phase 4: Weeks 7-8 (Days 43–56) — [CAPSTONE COMPLETE — FRAUD AI ENGINE CERTIFIED]
│   ├── README.md                               # Phase 4 master index, FastAPI/XGBoost/ONNX/SHAP/Feast/Kafka/CircuitBreaker roadmap
│   ├── COMMANDS_RUNBOOK.md                     # Complete Phase 4 verification runbook (Days 43–56)
│   ├── Day_43_Action_Log.md                    # Day 43: FastAPI Service Setup, Pydantic v2 Contracts, Lifespan & Live Probes
│   ├── Day_44_Action_Log.md                    # Day 44: Kaggle Fraud EDA, <1% Imbalance, Accuracy Paradox & Feature Separation
│   ├── Day_45_Action_Log.md                    # Day 45: Feature Engineering, Redis/Feast Parity (`37`-Col Schema) & Geo-Hop
│   ├── Day_46_Action_Log.md                    # Day 46: XGBoost Baseline Model (`P=0.9339`, `R=0.7958`, `PR-AUC=0.8452`)
│   ├── Day_47_Action_Log.md                    # Day 47: Deterministic `.onnx` Export (`116 KB`, `3.58e-7` Parity, `0.054ms` ORT)
│   ├── Day_48_Action_Log.md                    # Day 48: Live FastAPI ONNX Runtime HTTP Serving (`P99=0.34ms` ORT, `100% <12ms`)
│   ├── Day_49_Action_Log.md                    # Day 49: Week 7 Buffer, Spaced Recall (`ADR-0017`), `ast.parse()` Audit & `6/6` Stability Gate
│   ├── Day_50_Action_Log.md                    # Day 50: Exact Lundberg TreeSHAP Explainability (`2.75e-6` Parity, `1.43ms` P99, `/v1/explain`)
│   ├── Day_51_Action_Log.md                    # Day 51: Canonical Feast Feature Store (`0.0e+00` Skew, `0.857ms` SQLite, `4.35ms` P99)
│   ├── Day_52_Action_Log.md                    # Day 52: Kafka Integration (`segmentio/kafka-go` <-> Live ONNX+SHAP `1.475ms` Mean, `2.736ms` P99)
│   ├── Day_53_Action_Log.md                    # Day 53: Circuit Breaker Wiring (`POST /v1/payments`, `verifyday53` `5/5`, `0.014ms` OPEN rules)
│   ├── Day_54_Action_Log.md                    # Day 54: Model Tuning & Blueprint `0-30/30-70/70-100` Thresholds (`PR-AUC=0.8452`, `verifyday54` `5/5`)
│   ├── Day_55_Action_Log.md                    # Day 55: Load & Latency Testing (`k6` HTTP P99 `9.24ms`, Go TCP `5.83ms`, `66/66` Pytest)
│   └── Day_56_Action_Log.md                    # Day 56: Phase 4 Capstone Sign-Off (`Fraud AI engine complete.`, `k6 9.54ms`, `71/71`, `13/13` NBs)
├── Phase_5_Frontend_MLOps/                     # 🎨🔄 Phase 5: Weeks 9-10 (Days 57–70) — [CAPSTONE COMPLETE — FRONTEND + MLOPS CERTIFIED]
│   ├── README.md                               # Phase 5 master index, React 19/WS/ECharts/SHAP/Checkout/TanStack + Airflow/MLflow/Evidently roadmap
│   ├── COMMANDS_RUNBOOK.md                     # Complete Phase 5 verification & operations runbook (Days 57–70)
│   ├── Day_57_Action_Log.md                    # Day 57: React 19 + TypeScript 7 + Vite 8 Operations Dashboard Setup
│   ├── Day_58_Action_Log.md                    # Day 58: UI Foundation (TailwindCSS v4 + Shadcn UI + Dark/Light Polarity)
│   ├── Day_59_Action_Log.md                    # Day 59: Full-Duplex WebSocket Stream (Go RFC 6455 Hub + React LiveOpsFeedPane)
│   ├── Day_60_Action_Log.md                    # Day 60: Ops Dashboard (Tree-Shaken Apache ECharts + Go Sliding Quantiles)
│   ├── Day_61_Action_Log.md                    # Day 61: Analyst Triage UI (Flagged REVIEW Queue + TreeSHAP ECharts & SQL Verdicts)
│   ├── Day_62_Action_Log.md                    # Day 62: Buffer & Review (Week 9 Certifier cmd/week9audit, ADR-0019 & Zero-Refresh Proof)
│   ├── Day_63_Action_Log.md                    # Day 63: Checkout Simulator (React Events + Go BFF JWT/HMAC + E2E WS->Ops->Triage)
│   ├── Day_64_Action_Log.md                    # Day 64: Full Wiring (TanStack Query, All 7 Live Endpoint Probes, 0 Mock Data)
│   ├── Day_65_Action_Log.md                    # Day 65: Airflow Setup (Apache Airflow 2.10.4 DAG, Scheduled Runs & MLOps UI)
│   ├── Day_66_Action_Log.md                    # Day 66: Nightly Retraining DAG (`novaris_day66_fraud_retraining` + Champion Gate)
│   ├── Day_67_Action_Log.md                    # Day 67: MLflow Model Registry (SQLite Tracking, Run Diff & Alias Promotion)
│   ├── Day_68_Action_Log.md                    # Day 68: Evidently AI Drift Monitoring (KS/Wasserstein/PSI Automated Reports)
│   ├── Day_69_Action_Log.md                    # Day 69: Full Loop Testing (`Retrain -> MLflow -> Drift -> ONNX Hot-Reload`)
│   └── Day_70_Action_Log.md                    # Day 70: Phase 5 Capstone Sign-Off (`Frontend + MLOps complete` & Weeks 11-12 Plan)
├── Phase_6_Cloud_and_SRE/                      # ☁️🛡️ Phase 6: Weeks 11-12 (Days 71–84) — [READY FOR DAY 71]
│   ├── README.md                               # Phase 6 Weeks 11–12 Cloud, Kubernetes, Terraform, Prometheus, OTel & SRE roadmap
│   └── COMMANDS_RUNBOOK.md                     # Living Phase 6 verification runbook (Days 71–84)
```

---

## 🗺️ Master Daily Logs Index

| Phase | Day | Focus / Milestone | Document Link | Status |
| :---: | :---: | :--- | :--- | :---: |
| **Phase 1** | **Day 01** | **Monorepo Layout, Docker Compose & Ledger Schema Foundation** | [Day_01_Action_Log.md](./Phase_1_Design_and_Ledger/Day_01_Action_Log.md) | ✅ *COMPLETED* |
| **Phase 1** | **Day 02** | **JWT Authentication & Security Middleware Pipeline** | [Day_02_Action_Log.md](./Phase_1_Design_and_Ledger/Day_02_Action_Log.md) | ✅ *COMPLETED* |
| **Phase 1** | **Day 03** | **Cryptographic HMAC-SHA256 Request Signing & Replay Defense** | [Day_03_Action_Log.md](./Phase_1_Design_and_Ledger/Day_03_Action_Log.md) | ✅ *COMPLETED* |
| **Phase 1** | **Day 04** | **Token-Bucket Rate Limiting, Concurrency Safety & Fail-Fast Gateway** | [Day_04_Action_Log.md](./Phase_1_Design_and_Ledger/Day_04_Action_Log.md) | ✅ *COMPLETED* |
| **Phase 1** | **Day 05** | **Full Ledger Schema: Human Fraud Reviews, Feature Snapshots & Composite JSONB Indexing** | [Day_05_Action_Log.md](./Phase_1_Design_and_Ledger/Day_05_Action_Log.md) | ✅ *COMPLETED* |
| **Phase 1** | **Day 06** | **Atomic Settlement Logic: Double-Entry Ledger Writes, Go Transactions & Rollbacks** | [Day_06_Action_Log.md](./Phase_1_Design_and_Ledger/Day_06_Action_Log.md) | ✅ *COMPLETED* |
| **Phase 1** | **Day 07** | **Testing Discipline: Table-Driven Testing Safety Nets, Mock Isolation & Benchmarking** | [Day_07_Action_Log.md](./Phase_1_Design_and_Ledger/Day_07_Action_Log.md) | ✅ *COMPLETED* |
| **Phase 1** | **Day 08** | **Concurrency Testing: Goroutines, Start-Gate Synchronization & The Race Detector** | [Day_08_Action_Log.md](./Phase_1_Design_and_Ledger/Day_08_Action_Log.md) | ✅ *COMPLETED* |
| **Phase 1** | **Day 09** | **Optimistic Concurrency Control: Version Columns & Conditional Database Updates** | [Day_09_Action_Log.md](./Phase_1_Design_and_Ledger/Day_09_Action_Log.md) | ✅ *COMPLETED* |
| **Phase 1** | **Day 10** | **Idempotent API Design: Network Retry Deduplication & Response Caching** | [Day_10_Action_Log.md](./Phase_1_Design_and_Ledger/Day_10_Action_Log.md) | ✅ *COMPLETED* |
| **Phase 1** | **Day 11** | **Integration Wiring & End-to-End API Contracts (Postman & Full-Stack Gateway Pipeline)** | [Day_11_Action_Log.md](./Phase_1_Design_and_Ledger/Day_11_Action_Log.md) | ✅ *COMPLETED* |
| **Phase 1** | **Day 12** | **Documentation Discipline: OpenAPI Specifications & Architecture Decision Records (ADR-001)** | [Day_12_Action_Log.md](./Phase_1_Design_and_Ledger/Day_12_Action_Log.md) | ✅ *COMPLETED* |
| **Phase 1** | **Day 13** | **Concurrency Load Scripting (k6 & Hot-Wallet Contention)** | [Day_13_Action_Log.md](./Phase_1_Design_and_Ledger/Day_13_Action_Log.md) | ✅ *COMPLETED* |
| **Phase 1** | **Day 14** | **Phase 1 Capstone Milestone Review & Comprehensive Production Verification** | [Day_14_Action_Log.md](./Phase_1_Design_and_Ledger/Day_14_Action_Log.md) | ✅ *COMPLETED* |
| **Phase 2** | **Day 15** | **Apache Kafka Fundamentals & Topic Topology** | [Day_15_Action_Log.md](./Phase_2_Streaming_Core/Day_15_Action_Log.md) | ✅ *COMPLETED* |
| **Phase 2** | **Day 16** | **High-Performance Strongly-Typed Go Producer** | [Day_16_Action_Log.md](./Phase_2_Streaming_Core/Day_16_Action_Log.md) | ✅ *COMPLETED* |
| **Phase 2** | **Day 17** | **Resilient Consumer Groups & Manual Offsets** | [Day_17_Action_Log.md](./Phase_2_Streaming_Core/Day_17_Action_Log.md) | ✅ *COMPLETED* |
| **Phase 2** | **Day 18** | **Transactional Outbox Pattern & CDC Relay** | [Day_18_Action_Log.md](./Phase_2_Streaming_Core/Day_18_Action_Log.md) | ✅ *COMPLETED* |
| **Phase 2** | **Day 19** | **Redis Fundamentals: In-Memory Layer, SETNX & TTL** | [Day_19_Action_Log.md](./Phase_2_Streaming_Core/Day_19_Action_Log.md) | ✅ *COMPLETED* |
| **Phase 2** | **Day 20** | **Redis Velocity Counters & Sliding-Window Signals** | [Day_20_Action_Log.md](./Phase_2_Streaming_Core/Day_20_Action_Log.md) | ✅ *COMPLETED* |
| **Phase 2** | **Day 21** | **Buffer & Review: Week 3 Milestone Retrospective & Pipeline Certification** | [Day_21_Action_Log.md](./Phase_2_Streaming_Core/Day_21_Action_Log.md) | ✅ *COMPLETED* |
| **Phase 2** | **Day 22** | **Dead Letter Queues (DLQ), Confluent Retry Topics & Exponential Backoff** | [Day_22_Action_Log.md](./Phase_2_Streaming_Core/Day_22_Action_Log.md) | ✅ *COMPLETED* |
| **Phase 2** | **Day 23** | **Redis Redlock & Distributed Mutex Architecture** | [Day_23_Action_Log.md](./Phase_2_Streaming_Core/Day_23_Action_Log.md) | ✅ *COMPLETED* |
| **Phase 2** | **Day 24** | **Kafka-Driven Settlement & Event-Driven Refactor** | [Day_24_Action_Log.md](./Phase_2_Streaming_Core/Day_24_Action_Log.md) | ✅ *COMPLETED* |
| **Phase 2** | **Day 25** | **Feature Enrichment Service & Feast Online Feature Store** | [Day_25_Action_Log.md](./Phase_2_Streaming_Core/Day_25_Action_Log.md) | ✅ *COMPLETED* |
| **Phase 2** | **Day 26** | **Partitioning & Ordering Guarantees (`account_id` FIFO)** | [Day_26_Action_Log.md](./Phase_2_Streaming_Core/Day_26_Action_Log.md) | ✅ *COMPLETED* |
| **Phase 2** | **Day 27** | **Integration + Full-Flow Streaming Load Test (`>5,000 msgs/sec`)** | [Day_27_Action_Log.md](./Phase_2_Streaming_Core/Day_27_Action_Log.md) | ✅ *COMPLETED* |
| **Phase 2** | **Day 28** | **Phase 2 Capstone Review, Buffer & Streaming Core Sign-Off** | [Day_28_Action_Log.md](./Phase_2_Streaming_Core/Day_28_Action_Log.md) | ✅ *COMPLETED* |
| **Phase 3** | **Day 29** | **Distributed Systems Theory: CAP Theorem, PACELC & Race Conditions** | [Day_29_Action_Log.md](./Phase_3_Concurrency_Safety/Day_29_Action_Log.md) | ✅ *COMPLETED* |
| **Phase 3** | **Day 30** | **Redlock Refinement: Lock Expiry, Quorum Crashes & Lua CAS** | [Day_30_Action_Log.md](./Phase_3_Concurrency_Safety/Day_30_Action_Log.md) | ✅ *COMPLETED* |
| **Phase 3** | **Day 31** | **OCC Refinement: Full-Jitter Auto-Retries vs Redlock Separation** | [Day_31_Action_Log.md](./Phase_3_Concurrency_Safety/Day_31_Action_Log.md) | ✅ *COMPLETED* |
| **Phase 3** | **Day 32** | **Circuit Breaker Pattern (`Closed -> Open -> Half-Open` + Fraud Fallback)** | [Day_32_Action_Log.md](./Phase_3_Concurrency_Safety/Day_32_Action_Log.md) | ✅ *COMPLETED* |
| **Phase 3** | **Day 33** | **Load Testing Setup: Open-Loop Grafana `k6` Baselines & SLA Gates** | [Day_33_Action_Log.md](./Phase_3_Concurrency_Safety/Day_33_Action_Log.md) | ✅ *COMPLETED* |
| **Phase 3** | **Day 34** | **Adversarial Testing: `100`-Attacker Double-Spend Attack Defense** | [Day_34_Action_Log.md](./Phase_3_Concurrency_Safety/Day_34_Action_Log.md) | ✅ *COMPLETED* |
| **Phase 3** | **Day 35** | **Week 5 Review & Buffer: Spaced Recall & Findings (`cmd/week5audit`)** | [Day_35_Action_Log.md](./Phase_3_Concurrency_Safety/Day_35_Action_Log.md) | ✅ *COMPLETED* |
| **Phase 3** | **Day 36** | **Chaos Engineering: Mid-Transaction Container Crash Zero-Loss Proof** | [Day_36_Action_Log.md](./Phase_3_Concurrency_Safety/Day_36_Action_Log.md) | ✅ *COMPLETED* |
| **Phase 3** | **Day 37** | **Bug Fixing Pass: Interactive Delve Debugging & Race Resolution** | [Day_37_Action_Log.md](./Phase_3_Concurrency_Safety/Day_37_Action_Log.md) | ✅ *COMPLETED* |
| **Phase 3** | **Day 38** | **Expanded Test Suite: `100` Concurrent `-race` Tests (`D38-001..100`)** | [Day_38_Action_Log.md](./Phase_3_Concurrency_Safety/Day_38_Action_Log.md) | ✅ *COMPLETED* |
| **Phase 3** | **Day 39** | **Performance Profiling: `go tool pprof` CPU/Heap Bottlenecks (`ADR-0014`)** | [Day_39_Action_Log.md](./Phase_3_Concurrency_Safety/Day_39_Action_Log.md) | ✅ *COMPLETED* |
| **Phase 3** | **Day 40** | **Concurrency Documentation: Permanent `docs/ADR-002` & `ADR-0015`** | [Day_40_Action_Log.md](./Phase_3_Concurrency_Safety/Day_40_Action_Log.md) | ✅ *COMPLETED* |
| **Phase 3** | **Day 41** | **Full Integrated Phases 1–3 Regression Testing (`cmd/verifyregression`)** | [Day_41_Action_Log.md](./Phase_3_Concurrency_Safety/Day_41_Action_Log.md) | ✅ *COMPLETED* |
| **Phase 3** | **Day 42** | **Phase 3 Capstone Sign-Off (`10x` Zero-Race Complete & Weeks 7–8 Plan)** | [Day_42_Action_Log.md](./Phase_3_Concurrency_Safety/Day_42_Action_Log.md) | ✅ *COMPLETED* |
| **Phase 4** | **Day 43** | **Python Service Setup (`services/fraud-ml` FastAPI, Pydantic v2 & Probes)** | [Day_43_Action_Log.md](./Phase_4_Fraud_AI_Engine/Day_43_Action_Log.md) | ✅ *COMPLETED* |
| **Phase 4** | **Day 44** | **Dataset & EDA (Real Kaggle `284,807` Txns, `0.1727%` Skew & `0.7437` PR-AUC)** | [Day 44 Action Log](./Phase_4_Fraud_AI_Engine/Day_44_Action_Log.md) | ✅ *COMPLETED* |
| **Phase 4** | **Day 45** | **Feature Engineering (Velocity/Geo-Hop, Feast Parity & `37`-Col SHA-256 Lock)** | [Day 45 Action Log](./Phase_4_Fraud_AI_Engine/Day_45_Action_Log.md) | ✅ *COMPLETED* |
| **Phase 4** | **Day 46** | **Baseline XGBoost Model (`P=0.9339`, `R=0.7958`, `PR-AUC=0.8452`, `FP=8`)** | [Day 46 Action Log](./Phase_4_Fraud_AI_Engine/Day_46_Action_Log.md) | ✅ *COMPLETED* |
| **Phase 4** | **Day 47** | **ONNX Serialization Export (`2.24x` Smaller, `3.58e-7` Drift, `0.0537ms` ORT)** | [Day 47 Action Log](./Phase_4_Fraud_AI_Engine/Day_47_Action_Log.md) | ✅ *COMPLETED* |
| **Phase 4** | **Day 48** | **ONNX Runtime HTTP Serving (`P99=0.3402ms` ORT, `100% <12ms` SLA, Zero-XGBoost)** | [Day 48 Action Log](./Phase_4_Fraud_AI_Engine/Day_48_Action_Log.md) | ✅ *COMPLETED* |
| **Phase 4** | **Day 49** | **Week 7 Buffer & Review (`ADR-0017`, `6/6` Audit, `0` Boundary Flips & `37/37` Pytest)** | [Day 49 Action Log](./Phase_4_Fraud_AI_Engine/Day_49_Action_Log.md) | ✅ *COMPLETED* |
| **Phase 4** | **Day 50** | **Exact Game-Theoretic SHAP Explainability (`2.75e-6` Parity, `1.78e-14` Additivity, `1.43ms` P99)** | [Day 50 Action Log](./Phase_4_Fraud_AI_Engine/Day_50_Action_Log.md) | ✅ *COMPLETED* |
| **Phase 4** | **Day 51** | **Canonical Feast Feature Store (`0.0e+00` Skew, `0.857ms` SQLite, `4.35ms` P99, `47/47` Pytest)** | [Day 51 Action Log](./Phase_4_Fraud_AI_Engine/Day_51_Action_Log.md) | ✅ *COMPLETED* |
| **Phase 4** | **Day 52** | **Kafka Integration (`segmentio/kafka-go` <-> Live ONNX+SHAP+Feast, `1.475ms` Mean, `2.736ms` P99)** | [Day 52 Action Log](./Phase_4_Fraud_AI_Engine/Day_52_Action_Log.md) | ✅ *COMPLETED* |
| **Phase 4** | **Day 53** | **Circuit Breaker Wiring (`POST /v1/payments`, `fallback_rules`, `/v1/fault/mode`, `verifyday53` `5/5`, `0.014ms` OPEN rules)** | [Day 53 Action Log](./Phase_4_Fraud_AI_Engine/Day_53_Action_Log.md) | ✅ *COMPLETED* |
| **Phase 4** | **Day 54** | **Model Tuning & Threshold Calibration (`0-30/30-70/70-100` Spec, `PR-AUC=0.8452`, `62/62` Pytest, `verifyday54` `5/5`)** | [Day_54_Action_Log.md](./Phase_4_Fraud_AI_Engine/Day_54_Action_Log.md) | ✅ *COMPLETED* |
| **Phase 4** | **Day 55** | **Load & Latency Testing (`k6` HTTP P99 `9.24ms`, Go TCP `5.83ms`, Pure ASGI+`gc.freeze()`, `66/66` Pytest)** | [Day_55_Action_Log.md](./Phase_4_Fraud_AI_Engine/Day_55_Action_Log.md) | ✅ *COMPLETED* |
| **Phase 4** | **Day 56** | **Phase 4 Capstone Sign-Off (`Fraud AI engine complete.`, `k6 9.54ms`, Go `6.88ms`, `ADR-0018`, `71/71`, `13/13` NBs)** | [Day_56_Action_Log.md](./Phase_4_Fraud_AI_Engine/Day_56_Action_Log.md) | ✅ *COMPLETED* |
| **Phase 5** | **Day 57** | **React Project Setup (`React 19.3.1`, `TypeScript 7.1.2` Strict, `Vite 8.4.5` Native ESM `313ms`, `5/5` Vitest, `0` Vulnerabilities)** | [Day_57_Action_Log.md](./Phase_5_Frontend_MLOps/Day_57_Action_Log.md) | ✅ *COMPLETED* |
| **Phase 5** | **Day 58** | **UI Foundation (`TailwindCSS v4.3.5 + Shadcn UI + Radix`, Collapsible Nav Rail, Mobile Drawer & Dark/Light Polarity, `10/10` Vitest)** | [Day_58_Action_Log.md](./Phase_5_Frontend_MLOps/Day_58_Action_Log.md) | ✅ *COMPLETED* |
| **Phase 5** | **Day 59** | **WebSocket Basics (Go RFC 6455 Hub + React `LiveOpsFeedPane`, Zero Polling, `15/15` Vitest)** | [Day_59_Action_Log.md](./Phase_5_Frontend_MLOps/Day_59_Action_Log.md) | ✅ *COMPLETED* |
| **Phase 5** | **Day 60** | **Ops Dashboard (Tree-Shaken `echarts/core` 4-Panel Deck, Go `O(1)` Quantiles, `20`-PNG NB, `19/19` Vitest)** | [Day_60_Action_Log.md](./Phase_5_Frontend_MLOps/Day_60_Action_Log.md) | ✅ *COMPLETED* |
| **Phase 5** | **Day 61** | **Analyst Triage UI (Go `internal/triage`, Diverging TreeSHAP ECharts, `fraud_reviews` Verdict, `25`-PNG NB, `23/23` Vitest)** | [Day_61_Action_Log.md](./Phase_5_Frontend_MLOps/Day_61_Action_Log.md) | ✅ *COMPLETED* |
| **Phase 5** | **Day 62** | **Buffer & Review (Week 9 `cmd/week9audit` `6/6`, `ADR-0019`, `25/25` Vitest Zero-Refresh Proof, `25`-PNG NB)** | [Day_62_Action_Log.md](./Phase_5_Frontend_MLOps/Day_62_Action_Log.md) | ✅ *COMPLETED* |
| **Phase 5** | **Day 63** | **Checkout Simulator (React Events + Go BFF `POST /v1/checkout/simulate`, `35`-PNG NB, `30/30` Vitest)** | [Day_63_Action_Log.md](./Phase_5_Frontend_MLOps/Day_63_Action_Log.md) | ✅ *COMPLETED* |
| **Phase 5** | **Day 64** | **Full Wiring (`@tanstack/react-query`, Live 7-Endpoint Probes, Zero Mocks, `40`-PNG NB, `35/35` Vitest)** | [Day_64_Action_Log.md](./Phase_5_Frontend_MLOps/Day_64_Action_Log.md) | ✅ *COMPLETED* |
| **Phase 5** | **Day 65** | **Airflow Setup (`Apache Airflow 2.10.4` TaskFlow DAG, Cron Scheduler Tick, Go `internal/mlops` & `37/37` Vitest)** | [Day_65_Action_Log.md](./Phase_5_Frontend_MLOps/Day_65_Action_Log.md) | ✅ *COMPLETED* |
| **Phase 5** | **Day 66** | **Nightly Retraining DAG (`novaris_day66_fraud_retraining`, Stratified Re-Train + Promotion Gate)** | [Day_66_Action_Log.md](./Phase_5_Frontend_MLOps/Day_66_Action_Log.md) | ✅ *COMPLETED* |
| **Phase 5** | **Day 67** | **MLflow Registry (`MLflow 2.22.5` SQLite Backend, Champion Alias Promotion & Version Compare)** | [Day_67_Action_Log.md](./Phase_5_Frontend_MLOps/Day_67_Action_Log.md) | ✅ *COMPLETED* |
| **Phase 5** | **Day 68** | **Drift Monitoring (`Evidently AI 0.7.23`, KS/Wasserstein/PSI Auto-Reports & Live Telemetry)** | [Day_68_Action_Log.md](./Phase_5_Frontend_MLOps/Day_68_Action_Log.md) | ✅ *COMPLETED* |
| **Phase 5** | **Day 69** | **MLOps Integration (`Full Loop Test`, Zero-Downtime `POST /v1/models/reload` Atomic Swap)** | [Day_69_Action_Log.md](./Phase_5_Frontend_MLOps/Day_69_Action_Log.md) | ✅ *COMPLETED* |
| **Phase 5** | **Day 70** | **Phase 5 Capstone Sign-Off (`Frontend + MLOps complete`, Bi-Directional Push & Weeks 11-12 Plan)** | [Day_70_Action_Log.md](./Phase_5_Frontend_MLOps/Day_70_Action_Log.md) | ✅ *COMPLETED* |
| **Phase 6** | **Days 71–84** | **Cloud Infrastructure, Kubernetes, Terraform, Prometheus/OTel, HPA, Chaos & Final Capstone** | [Phase 6 Vault](./Phase_6_Cloud_and_SRE/README.md) • [Runbook](./Phase_6_Cloud_and_SRE/COMMANDS_RUNBOOK.md) | ⏳ *READY (Day 71 Next)* |

---

<div align="center">

<p align="center">
  <img src="../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

</div>
