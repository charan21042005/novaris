<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>


# 🏆 `phase2audit` — Phase 2 Capstone Automated Certifier CLI (Day 28)
### Programmatic Sign-Off Across All 5 Event-Driven Backbone Deliverables (`>5,000 msgs/sec` Certified)

<p align="center">
  <img src="https://img.shields.io/badge/Phase_2_Capstone-COMPLETED_(100%25_Verified)-00E676?style=flat-square&logo=checkbox&logoColor=white" alt="Phase 2 Capstone" />
  <img src="https://img.shields.io/badge/Phase_3_Capstone-COMPLETED_(10x_Zero_Race)-00E676?style=flat-square&logo=shield&logoColor=white" alt="Phase 3 Capstone" />
  <img src="https://img.shields.io/badge/Criteria-5%2F5_Passed-00C853?style=flat-square&logo=target&logoColor=white" alt="5/5 Criteria" />
  <img src="https://img.shields.io/badge/Throughput-%3E5%2C000_msgs%2Fsec-FF6D00?style=flat-square&logo=apachekafka&logoColor=white" alt="Throughput" />
</p>

</div>

---

## 📌 Purpose

Located at [`services/gateway/cmd/phase2audit/main.go`](./main.go), this standalone diagnostic executable certifies completion of **NOVARIS Phase 2: The Event-Driven Backbone (Days 15–28)** across five measurable engineering criteria:

| Criterion ID | Days Covered | Milestone Proof |
| :---: | :---: | :--- |
| **`CAP-P2-01`** | Days 15–17, 24, 26 | Kafka cluster canonical topic catalog (`>=5`), event publishing (`novaris.tx.initiated`), and deterministic `account_id` Murmur2 partition routing |
| **`CAP-P2-02`** | Day 18 | Transactional Outbox enlistment and simulated relay mid-batch crash recovery with **zero dropped messages** |
| **`CAP-P2-03`** | Days 19–20, 23, 25 | Redis `ZSET` 5-minute velocity feature tracking + 5-node Redlock `AccountMutex` serializing 16 racing account debits (**0% drift**) |
| **`CAP-P2-04`** | Day 22 | Confluent exponential backoff retry tiers (`retry.1 -> retry.2 -> retry.3 -> dlq`) + 0-retry immediate poison-pill quarantine |
| **`CAP-P2-05`** | Days 27–28 | Full-flow throughput re-certified **`> 5,000 msgs/sec sustained`** (`Gateway -> Kafka -> Enrichment -> Settlement`) + zero FIFO inversions + repository file audit |

---

## 🚀 Usage Commands

```powershell
# Run interactive 5-criteria Phase 2 Capstone certification (20,000 transactions):
go run ./services/gateway/cmd/phase2audit

# Custom 30,000 transaction throughput certification with CI/CD JSON output:
go run ./services/gateway/cmd/phase2audit -messages 30000 -json

# Run unit tests for phase2audit:
go test -v -count=1 ./services/gateway/cmd/phase2audit
```
---

<div align="center">

<!-- Bottom Banner -->
<p align="center">
  <img src="../../../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

<p align="center">
  <strong>NOVARIS Architecture & Diagnostic Suite • Maintained by <a href="https://github.com/charan21042005">Tokachichu Sri Charan</a></strong>
</p>

</div>
