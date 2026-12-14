<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# 🌊 NOVARIS Day 52 — Event-Driven Kafka Pipeline & Live ONNX Fraud Scoring Report
### Go `segmentio/kafka-go` (`novaris.tx.enriched`) <-> `ResilientFraudScorer` <-> Python FastAPI C++ ONNX + TreeSHAP + Feast `< 12 ms`

<p align="center">
  <img src="https://img.shields.io/badge/Milestone-Day_52_of_84_(Kafka_Integration)-00E5FF?style=flat-square&logo=apachekafka&logoColor=white" alt="Day 52" />
  <img src="https://img.shields.io/badge/Phase-4_of_6:_Fraud_AI_Engine-7C4DFF?style=flat-square&logo=python&logoColor=white" alt="Phase 4" />
  <img src="https://img.shields.io/badge/Kafka_Bridge_Gates-4%2F4_PASSED-00E676?style=flat-square&logo=checkbox&logoColor=white" alt="Gates" />
  <img src="https://img.shields.io/badge/Bridge_P95_Latency-2.821_ms_(%3C12ms_SLA)-00C853?style=flat-square&logo=speedtest&logoColor=white" alt="P95" />
  <img src="https://img.shields.io/badge/ORT_C%2B%2B_P99-0.261_ms-00ADD8?style=flat-square&logo=onnx&logoColor=white" alt="ORT P99" />
  <img src="https://img.shields.io/badge/Outcome-Live_transactions_get_real_scores.-00C853?style=flat-square&logo=shield&logoColor=white" alt="Outcome" />
</p>

---

</div>

> **Generated UTC:** `2026-12-14T06:14:14.698852+00:00` | **Service Version:** `0.2.5-day52`  
> **Consumer Group:** `novaris-fraud-scoring-workers` | **Input Topic:** `novaris.tx.enriched`  
> **Outcome Certified:** **`Live transactions get real scores.`**

---

## 🧭 1. End-to-End Event-Driven ML Serving Topology

```mermaid
flowchart LR
    Enrich["Go Enrichment (Day 25)\nnovaris.tx.enriched"] -->|"segmentio/kafka-go\nManual Commit=0"| Consumer["KafkaFraudPipeline (Day 52)\nservices/gateway/internal/streaming"]
    Consumer -->|"JSON / Invariant Poison?"| DLQ["Dead Letter Queue\nnovaris.tx.dlq"]
    Consumer -->|"HTTP Keep-Alive + Breaker"| ML["FastAPI services/fraud-ml\nONNX + TreeSHAP + Feast"]
    ML -->|"Score < 70"| Cleared["novaris.tx.fraud_cleared\n-> Double-Entry Ledger"]
    ML -->|"70..89 or Degraded High-Value"| Review["novaris.tx.fraud_reviews\n-> Analyst Compliance UI"]
    ML -->|"Score >= 90"| Declined["novaris.tx.declined\n-> Immediate Rejection"]
```

---

## ✅ 2. Automated Day 52 Certification Gates (`4/4` Python + `5/5` Go Bridge)

| Stage ID | Verification Gate | Status | Verified Result |
| :---: | :--- | :---: | :--- |
| `D52-PY-01` | AST Trainer Isolation & Canonical Kafka Topic Catalog | **PASS** | `0 AST trainer leaks; group=novaris-fraud-scoring-workers, topics=3 verdict + DLQ` |
| `D52-PY-02` | Apache Kafka Murmur2 Partition Key Affinity | **PASS** | `4/4 account keys pinned deterministically across 3 partitions` |
| `D52-PY-03` | Live Enriched Kafka Events -> Real ONNX + TreeSHAP + Feast Routing | **PASS** | `benign->CLEARED (0.0096%) | fraud->DECLINED (98.9422%) on same acct-alice-001 partition=2` |
| `D52-PY-04` | Kafka Enriched HTTP Endpoint < 12 ms Latency SLA | **PASS** | `N=50 live Kafka bridge requests: Mean=0.9301ms P95=2.8209ms P99=1.6923ms (<12ms=True)` |

---

## 📦 3. Live Sample Kafka Enriched Transactions Scored by C++ ONNX + TreeSHAP

| Transaction ID | Payer (`Partition Key`) | Murmur2 Partition | Risk Score (%) | Decision | Output Kafka Topic | Source | Top SHAP Driver |
| :--- | :--- | :---: | :---: | :---: | :--- | :--- | :---: |
| `tx-kaggle-row0` | `acct-alice-001` | `2` | `0.01%` | **CLEARED** | `novaris.tx.fraud_cleared` | `ml-onnx-model` | `V14` |
| `tx-d52-geohop-probe` | `acct-bob-002` | `1` | `96.69%` | **DECLINED** | `novaris.tx.declined` | `ml-onnx-model` | `V14` |
| `tx-kaggle-fraud541` | `acct-alice-001` | `2` | `98.94%` | **DECLINED** | `novaris.tx.declined` | `ml-onnx-model` | `V14` |

---

## ⚡ 4. End-to-End Kafka Enriched Scoring Latency Telemetry (`< 12 ms` SLA)

| Metric | Value | SLA Budget | Status |
| :--- | :---: | :---: | :---: |
| Total Timed Requests (`POST /v1/kafka/score-enriched`) | `50` | `>= 50` | ✅ Verified |
| Mean E2E Latency | `0.9301 ms` | `< 12.00 ms` | ✅ Verified |
| P50 Median Latency | `1.8695 ms` | `< 12.00 ms` | ✅ Verified |
| P95 Tail Latency | `2.8209 ms` | `< 12.00 ms` | ✅ Verified |
| P99 Tail Latency | `1.6923 ms` | `< 12.00 ms` | ✅ Verified |
| Pure C++ ONNX Runtime P99 | `0.2607 ms` | `< 5.00 ms` | ✅ Verified |

<div align="center">

---

<p align="center">
  <img src="https://img.shields.io/badge/NOVARIS-Day_52_Kafka_Integration_Certified-00C853?style=for-the-badge&logo=apachekafka&logoColor=white" alt="Certified" />
</p>

<p align="center">
  <img src="../../../assets/banner.svg" alt="NOVARIS Footer Banner" width="100%" />
</p>

</div>
