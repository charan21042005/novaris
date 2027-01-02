<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# 🏛️ NOVARIS Architecture Decision Records (ADRs)
### Systematic Historical Documentation of Key Architectural Decisions, Invariants, and Trade-Offs

<p align="center">
  <img src="https://img.shields.io/badge/Phase_1_Capstone-COMPLETED_(100%25_Verified)-00C853?style=flat-square&logo=checkbox&logoColor=white" alt="Phase 1 Capstone" />
  <img src="https://img.shields.io/badge/Phase_2_Capstone-COMPLETED_(100%25_Verified)-00C853?style=flat-square&logo=apachekafka&logoColor=white" alt="Phase 2 Capstone" />
  <img src="https://img.shields.io/badge/Phase_3_Capstone-COMPLETED_(10x_Zero_Race)-00E676?style=flat-square&logo=shield&logoColor=white" alt="Phase 3 Capstone" />
  <img src="https://img.shields.io/badge/Phase_5-Day_62_Week_9_Review_VERIFIED_(ADR--0019)-00E5FF?style=flat-square&logo=react&logoColor=black" alt="Phase 5 Day 62" />
  <img src="https://img.shields.io/badge/Documentation-ADR_Standard-00E5FF?style=flat-square&logo=gitbook&logoColor=white" alt="Standard" />
  <img src="https://img.shields.io/badge/Format-Michael_Nygard_RFC-00C853?style=flat-square&logo=markdown&logoColor=white" alt="Format" />
  <img src="https://img.shields.io/badge/Status-Living_Repository-7C4DFF?style=flat-square&logo=target&logoColor=white" alt="Status" />
  <img src="https://img.shields.io/badge/Audit-FinTech_Grade-FFA000?style=flat-square&logo=securityscorecard&logoColor=white" alt="Audit" />
</p>

---

</div>

## 📌 Purpose of Architecture Decision Records (ADRs)

In distributed financial platforms handling millions of dollars in transaction throughput, **architecture drift and tribal knowledge are critical operational liabilities**. When architectural decisions are made verbally, in transient chat threads, or inside pull request comment histories, new engineers and auditors cannot answer the fundamental question:

> *"Why was this system built this way instead of the obvious alternative?"*

An **Architecture Decision Record (ADR)** is a lightweight, immutable document that captures a significant architectural decision along with its context, considered alternatives, and evaluated consequences.

### The ADR Lifecycle:
```
  ┌──────────┐     Accepted     ┌──────────┐     Superceded By ADR-YYYY     ┌────────────┐
  │ Proposed │ ───────────────► │ Accepted │ ─────────────────────────────► │ Superseded │
  └──────────┘                  └──────────┘                                └────────────┘
       │                              │
       │ Rejected                     │ Deprecated
       ▼                              ▼
  ┌──────────┐                  ┌────────────┐
  │ Rejected │                  │ Deprecated │
  └──────────┘                  └────────────┘
```

---

## 🗺️ Master Index of Architecture Decisions

| ADR Number | Decision Title | Decision Date | Status | Impact Area |
| :---: | :--- | :---: | :---: | :--- |
| **[ADR-0001](./0001-optimistic-concurrency-control-for-payment-settlement.md)** | **Optimistic Concurrency Control (OCC) vs. Pessimistic Row Locking for Ledger Settlement** | 2026-11-25 | ✅ **Accepted** | Database Ledger, Concurrency, Settlement Core |
| **[ADR-0002](./0002-five-layer-defense-in-depth-gateway-pipeline.md)** | **Five-Layer Defense-in-Depth Middleware Pipeline Ordering and Ingress Gateways** | 2026-11-25 | ✅ **Accepted** | API Gateway, Security, Rate Limiting, Idempotency |
| **[ADR-0007](./0007-kafka-driven-event-driven-settlement-refactor.md)** | **Event-Driven Kafka Settlement Replacing Synchronous Direct-Call Path** | 2026-11-30 | ✅ **Accepted** | Event-Driven Architecture, Kafka, Redlock, Settlement |
| **[ADR-0008](./0008-feature-store-separation-and-streaming-enrichment.md)** | **Feast-Compatible Online Feature Store Separation and Streaming Enrichment** | 2026-11-30 | ✅ **Accepted** | Feature Store, ML Pipeline, Redis, Streaming Enrichment |
| **[ADR-0009](./0009-partition-key-selection-and-per-account-fifo-ordering.md)** | **Deterministic `account_id` Partition Key Selection and Per-Account FIFO Ordering Guarantees** | 2026-12-01 | ✅ **Accepted** | Kafka Partitioning, Murmur2 Routing, FIFO Ordering, Outbox |
| **[ADR-0010](./0010-full-flow-streaming-load-testing-and-k6-sla-gates.md)** | **Full-Flow Streaming Load Testing & Open-Loop k6 SLA Gates (>5,000 msgs/sec)** | 2026-12-01 | ✅ **Accepted** | k6 Load Testing, Coordinated Omission, Full-Flow Integration, SLA Certification |
| **[ADR-0011](./0011-phase2-capstone-signoff-and-phase3-fraud-ml-blueprint.md)** | **Phase 2 Capstone Sign-Off & Weeks 5–6 Adaptive Fraud ML Architecture Blueprint** | 2026-12-02 | ✅ **Accepted** | Phase 2 Capstone, Streaming Core Sign-Off, ONNX Fraud ML Handoff |
| **[ADR-0012](./0012-cap-theorem-pacelc-and-concurrency-safety-model.md)** | **CAP Theorem, PACELC Trade-Offs & Distributed Concurrency Safety Mental Model** | 2026-12-02 | ✅ **Accepted** | Phase 3 Concurrency Safety, CAP/PACELC Trade-Offs, Race Taxonomy |
| **[ADR-0013](./0013-week5-concurrency-safety-review-and-findings.md)** | **Week 5 Concurrency Safety Review, CAP/Redlock/OCC/Breaker Synthesis & Findings** | 2026-12-04 | ✅ **Accepted** | Week 5 Retrospective, CAP vs Redlock vs OCC, Empirical Findings |
| **[ADR-0014](./0014-pprof-cpu-memory-bottlenecks-and-findings.md)** | **Go `pprof` CPU & Memory Profiling Bottlenecks & Optimization Blueprint (`Day 39`)** | 2026-12-06 | ✅ **Accepted** | Performance Profiling (`go tool pprof`), Gateway & Settlement Bottlenecks |
| **[ADR-0015 (`ADR-002`)](./0015-concurrency-design-decisions-adr002.md)** | **Phase 3 Concurrency Design Decisions & Safety Invariants ([`docs/ADR-002`](../ADR-002-concurrency-design-decisions.md))** | 2026-12-06 | ✅ **Accepted** | Phase 3 Concurrency Architecture (`CAP`, `Redlock`, `OCC`, `CircuitBreaker`, `Idempotency`, `pprof`) |
| **[ADR-0016 (`Phase 3 Capstone`)](./0016-phase3-capstone-signoff-and-phase4-fraud-ai-blueprint.md)** | **Phase 3 Capstone Sign-Off (`Day 42`) & Weeks 7–8 Fraud AI Engine Architecture Blueprint** | 2026-12-07 | ✅ **Accepted** | Phase 3 Capstone Sign-Off, `10x` Zero-Race Milestone, Phase 4 FastAPI/ONNX/SHAP Handoff |
| **[ADR-0017 (`Week 7 Review`)](./0017-week7-fraud-ai-review-and-onnx-serving-readiness.md)** | **Week 7 Fraud AI Review (`Day 49`), Class-Imbalance Proof, ONNX vs Python Rationale & Stability Gate** | 2026-12-08 | ✅ **Accepted** | Phase 4 Week 7 Sign-Off, `3.58e-7` ONNX Parity Re-Run, Zero-`xgboost` Serving & Day 50 Readiness |
| **[ADR-0018 (`Phase 4 Capstone`)](./0018-phase4-capstone-signoff-and-phase5-observability-blueprint.md)** | **Phase 4 Capstone Sign-Off (`Day 56`) & Weeks 9–10 Observability & SRE Blueprint** | 2026-12-23 | ✅ **Accepted** | Phase 4 Capstone Sign-Off (`Fraud AI Engine Complete`), `Sub-12ms P99` Sealed, Phase 5 Prometheus/OTel Handoff |
| **[ADR-0019 (`Week 9 Review`)](./0019-week9-frontend-core-architecture-and-review-signoff.md)** | **Week 9 Frontend Core Review (`Day 62`), React Fiber Diffs, Kafka->Analyst Flow & Zero-Refresh Sign-Off** | 2026-12-26 | ✅ **Accepted** | Phase 5 Week 9 Sign-Off (`Frontend core functional`), `useNovarisWebSocket`, `Apache ECharts`, `TreeSHAP` Triage & `cmd/week9audit` |
| **[ADR-0020 (`Phase 5 Capstone`)](./0020-phase5-capstone-signoff-and-phase6-cloud-sre-blueprint.md)** | **Phase 5 Capstone Sign-Off (`Day 70`) & Weeks 11–12 Cloud, Kubernetes & SRE Blueprint** | 2027-01-02 | ✅ **Accepted** | Phase 5 Capstone Sign-Off (`Frontend + MLOps complete`), Bi-Directional WS Push, 5 Project Deliverables, & Phase 6 K8s/Terraform/OTel Handoff |

---

## 📋 ADR Authoring Standards (Michael Nygard Pattern)

Every ADR in NOVARIS adheres strictly to the following structural sections:
1. **Title:** Sequential number and concise imperative verb phrase (`0001-optimistic-concurrency-control...`).
2. **Status:** `Proposed`, `Accepted`, `Rejected`, `Deprecated`, or `Superseded by ADR-XXXX`.
3. **Context:** The technical, financial, or operational problem forcing the decision.
4. **Decision:** The chosen architecture or technology and the explicit commitment.
5. **Alternatives Considered:** What other designs were evaluated and why they were rejected.
6. **Consequences:** Positive benefits, negative trade-offs, and mitigation strategies.
7. **Compliance & Invariants:** Specific mathematical, cryptographic, or relational proofs guaranteed by the decision.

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
