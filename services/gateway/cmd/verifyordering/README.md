<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# 🧭 NOVARIS • Partitioning & Ordering Certification CLI (`cmd/verifyordering`)
### Automated 5-Stage Verification Suite for Day 26: Partition Keys & Per-Account FIFO Ordering Guarantees

<p align="center">
  <img src="https://img.shields.io/badge/Phase_2_Capstone-COMPLETED_(100%25_Verified)-00E676?style=flat-square&logo=apachekafka&logoColor=white" alt="Phase 2 Capstone" />
  <img src="https://img.shields.io/badge/Phase_3_Capstone-COMPLETED_(10x_Zero_Race)-00E676?style=flat-square&logo=shield&logoColor=white" alt="Phase 3 Capstone" />
  <img src="https://img.shields.io/badge/Milestone-Phase_2_Day_26-00C853?style=flat-square&logo=apachekafka&logoColor=white" alt="Day 26" />
  <img src="https://img.shields.io/badge/Outcome-Per--Account_Order_Preserved-00E5FF?style=flat-square&logo=checkmarx&logoColor=white" alt="Outcome" />
  <img src="https://img.shields.io/badge/Algorithm-Kafka_Murmur2_Balanced-7C4DFF?style=flat-square&logo=apachekafka&logoColor=white" alt="Murmur2" />
</p>

---

</div>

## 📌 Verification Stages Executed

1. **Stage 1: Canonical `account_id` Key Guards & Murmur2 Determinism:** Verifies empty partition keys are rejected and Murmur2 routing hashes any account deterministically across 1,000 probes.
2. **Stage 2: Partition by `account_id` & Outbox Crash-Safety (Spaced Recall):** Audits that outbox records use `AggregateID = account_id` (not `transaction_id`) and survive simulated mid-batch relay crashes without data loss or key drift.
3. **Stage 3: Multi-Partition Load Uniformity & Hot-Partition Audit:** Measures standard deviation across 1,200 account IDs over N partitions.
4. **Stage 4: Per-Account Event Order Preserved Under Concurrent Load (Lab L3):** Launches parallel publisher and consumer goroutines and asserts zero partition splits and zero out-of-order inversions.
5. **Stage 5: Multi-Topic Pipeline Partition & Sequence Affinity Audit:** Proves identical partition landing and monotonic `AccountSeq` across `novaris.tx.initiated`, `novaris.tx.enriched`, and `novaris.tx.settled`.

## 🚀 Quick Execution Commands

```powershell
# Run 5-stage hermetic verification CLI:
go run ./services/gateway/cmd/verifyordering

# Run with custom concurrency topology (12 partitions, 50 accounts x 40 events):
go run ./services/gateway/cmd/verifyordering -partitions 12 -accounts 50 -events 40

# Emit machine-readable JSON for CI/CD gates:
go run ./services/gateway/cmd/verifyordering -json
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
