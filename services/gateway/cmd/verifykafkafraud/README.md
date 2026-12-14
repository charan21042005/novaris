<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# ✅ NOVARIS • `cmd/verifykafkafraud` (Day 52 5-Stage Live Certifier)
### Automated Go Verifier Proving Live Enriched Kafka Transactions Receive Real Python C++ ONNX + TreeSHAP Scores Inside `< 12 ms`

<p align="center">
  <img src="https://img.shields.io/badge/Phase_1_Capstone-COMPLETED_(100%25_Verified)-00C853?style=flat-square&logo=checkbox&logoColor=white" alt="Phase 1 Capstone" />
  <img src="https://img.shields.io/badge/Phase_2_Capstone-COMPLETED_(100%25_Verified)-00E676?style=flat-square&logo=apachekafka&logoColor=white" alt="Phase 2 Capstone" />
  <img src="https://img.shields.io/badge/Phase_3_Capstone-COMPLETED_(10x_Zero_Race)-00E676?style=flat-square&logo=shield&logoColor=white" alt="Phase 3 Capstone" />
  <img src="https://img.shields.io/badge/Milestone-Day_52_(Kafka_Integration)-00E5FF?style=flat-square&logo=apachekafka&logoColor=white" alt="Day 52" />
  <img src="https://img.shields.io/badge/Stages-5%2F5_Automated_Checks-00C853?style=flat-square&logo=checkbox&logoColor=white" alt="5/5 Stages" />
  <img src="https://img.shields.io/badge/Target-Live_HTTP_services%2Ffraud--ml-7C4DFF?style=flat-square&logo=fastapi&logoColor=white" alt="Target" />
  <img src="https://img.shields.io/badge/Outcome-Live_transactions_get_real_scores.-00E676?style=flat-square&logo=checkmarx&logoColor=white" alt="Outcome" />
</p>

---

</div>

## 📌 Verification Stages (`D52-KAFKA-01 .. 05`)

| Stage ID | Verification Check |
| :---: | :--- |
| `D52-KAFKA-01` | Validate 3 fraud verdict + 11 total platform Kafka topics, hit live `GET /ready`, & run 3 HTTP keep-alive warmup probes |
| `D52-KAFKA-02` | Push benign & suspicious `EnrichedTransactionEvent` records through `KafkaFraudPipeline`, proving non-fallback `ml-onnx-model` scores & 5 TreeSHAP drivers |
| `D52-KAFKA-03` | Assert per-account `Murmur2` partition affinity across output topics & official `segmentio/kafka-go.Murmur2Balancer` parity (`-live` option probes `:9092`) |
| `D52-KAFKA-04` | Quarantine malformed JSON poison pills to `novaris.tx.dlq` with zero consumer stalls & benchmark N live Go->Python requests `< 12 ms` P95 |
| `D52-KAFKA-05` | Inject HTTP `503` failures verifying CircuitBreaker trips `OPEN` and safely diverts `$5,000+` orders to `novaris.tx.fraud_reviews` |

## 🚀 Usage

```powershell
# Verify against live Python Fraud ML server (hermetic Kafka partition log)
go run ./services/gateway/cmd/verifykafkafraud -ml-url http://127.0.0.1:8090 -batch 30

# Include real live Apache Kafka broker (:9092) round-trip write verification
go run ./services/gateway/cmd/verifykafkafraud -ml-url http://127.0.0.1:8090 -live -brokers localhost:9092
```

<div align="center">

---

<p align="center">
  <img src="../../../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

<p align="center">
  <strong>NOVARIS Day 52 Go <-> Python Certifier • Maintained by <a href="https://github.com/charan21042005">Tokachichu Sri Charan</a></strong>
</p>

</div>
