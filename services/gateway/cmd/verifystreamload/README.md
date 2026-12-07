<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# ⚡ NOVARIS • Full-Flow Streaming Load Certification CLI (`cmd/verifystreamload`)
### Automated 5-Stage End-to-End Throughput Verifier: Proving `>5,000 msgs/sec Sustained` (`Gateway -> Kafka -> Settlement`)

<p align="center">
  <img src="https://img.shields.io/badge/Phase_2_Capstone-COMPLETED_(100%25_Verified)-00E676?style=flat-square&logo=apachekafka&logoColor=white" alt="Phase 2 Capstone" />
  <img src="https://img.shields.io/badge/Phase_3_Capstone-COMPLETED_(10x_Zero_Race)-00E676?style=flat-square&logo=shield&logoColor=white" alt="Phase 3 Capstone" />
  <img src="https://img.shields.io/badge/Milestone-Phase_2_Day_27-00C853?style=flat-square&logo=speedtest&logoColor=white" alt="Day 27" />
  <img src="https://img.shields.io/badge/Outcome-%3E5%2C000_msgs%2Fsec_Sustained-00E5FF?style=flat-square&logo=apachekafka&logoColor=white" alt="Outcome" />
  <img src="https://img.shields.io/badge/Ledger_Drift-0.00%25_Verified-7C4DFF?style=flat-square&logo=checkmarx&logoColor=white" alt="Zero Drift" />
</p>

---

</div>

## 📌 Automated 5-Stage Verification Pipeline

1. **Stage 1:** Gateway Non-Blocking Event-Driven HTTP Ingestion Burst (`POST /v1/payments` returning `direct_call_bypassed: true`).
2. **Stage 2:** Multi-Partition Murmur2 Kafka Commit Log Routing Throughput across 12 partitions.
3. **Stage 3:** Full-Flow Integration Load (`Gateway -> Kafka -> Feature Enrichment -> Settlement Worker -> Ledger Commit`).
4. **Stage 4:** Zero-Drift Double-Entry Ledger Conservation (`Total Debits == Total Credits`) + Per-Account FIFO Order Verification (`0 splits, 0 inversions`).
5. **Stage 5:** Sustained Multi-Window Endurance Check confirming minimum window throughput stays well above `5,000 msgs/sec` without GC stalls or tail collapse.

## 🚀 Run Commands

```powershell
# Run default 5-stage Day 27 certification suite (20,000 full-flow messages):
go run ./services/gateway/cmd/verifystreamload

# Run heavy 50,000-message load benchmark with custom parameters:
go run ./services/gateway/cmd/verifystreamload -messages 50000 -partitions 12 -workers 16

# Emit structured JSON report for CI/CD automated gates:
go run ./services/gateway/cmd/verifystreamload -json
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
