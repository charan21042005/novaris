<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# 🌊 NOVARIS • `cmd/fraudconsumer` (Day 52 Kafka ML Worker Daemon)
### Long-Running `segmentio/kafka-go` Consumer Group (`novaris-fraud-scoring-workers`) Bridging `novaris.tx.enriched` -> Keep-Alive HTTP ONNX+TreeSHAP -> Decision Topics

<p align="center">
  <img src="https://img.shields.io/badge/Phase_1_Capstone-COMPLETED_(100%25_Verified)-00C853?style=flat-square&logo=checkbox&logoColor=white" alt="Phase 1 Capstone" />
  <img src="https://img.shields.io/badge/Phase_2_Capstone-COMPLETED_(100%25_Verified)-00E676?style=flat-square&logo=apachekafka&logoColor=white" alt="Phase 2 Capstone" />
  <img src="https://img.shields.io/badge/Phase_3_Capstone-COMPLETED_(10x_Zero_Race)-00E676?style=flat-square&logo=shield&logoColor=white" alt="Phase 3 Capstone" />
  <img src="https://img.shields.io/badge/Milestone-Day_52_(Kafka_Integration)-00E5FF?style=flat-square&logo=apachekafka&logoColor=white" alt="Day 52" />
  <img src="https://img.shields.io/badge/Kafka_Client-segmentio%2Fkafka--go_v0.4.51-00ADD8?style=flat-square&logo=go&logoColor=white" alt="kafka-go" />
  <img src="https://img.shields.io/badge/Circuit_Breaker-ResilientFraudScorer_(15ms_SLA)-00C853?style=flat-square&logo=shield&logoColor=white" alt="Circuit Breaker" />
  <img src="https://img.shields.io/badge/Outcome-Live_transactions_get_real_scores.-00E676?style=flat-square&logo=checkmarx&logoColor=white" alt="Outcome" />
</p>

---

</div>

## 📌 Purpose & Architecture

`cmd/fraudconsumer` is NOVARIS's production **Phase 4 Event-Driven ML Worker** built with `segmentio/kafka-go`:
1. Consumes enriched payment payloads from **`novaris.tx.enriched`** under consumer group **`novaris-fraud-scoring-workers`** with `CommitInterval: 0` (manual commit-after-publish).
2. Evaluates each transaction over a persistent HTTP/1.1 Keep-Alive connection pool (`HTTPFraudScoringClient`) calling Python **`services/fraud-ml`** (`POST /v1/score` -> C++ ONNX + TreeSHAP + Feast) inside Day 32's **`ResilientFraudScorer`** Circuit Breaker.
3. Routes verdicts keyed by `PayerID` (`Murmur2Balancer`) onto:
   - `novaris.tx.fraud_cleared` (`score < 70`)
   - `novaris.tx.fraud_reviews` (`70 <= score < 90` or high-value degraded fallback)
   - `novaris.tx.declined` (`score >= 90`)
   - `novaris.tx.dlq` (poison JSON / invalid financial envelopes isolated with 0 Head-of-Line stalls)

## 🚀 Quick Run Commands

```powershell
# Boot Python FastAPI Fraud ML pod first (from services/fraud-ml/)
.\.venv\Scripts\python.exe -m uvicorn app.main:app --host 127.0.0.1 --port 8090

# Run the live Go Kafka Fraud Consumer worker (from repository root)
go run ./services/gateway/cmd/fraudconsumer -brokers localhost:9092 -ml-url http://127.0.0.1:8090
```

<div align="center">

---

<p align="center">
  <img src="../../../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

<p align="center">
  <strong>NOVARIS FraudConsumer Daemon • Maintained by <a href="https://github.com/charan21042005">Tokachichu Sri Charan</a></strong>
</p>

</div>
