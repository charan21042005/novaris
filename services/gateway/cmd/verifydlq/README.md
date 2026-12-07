<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# `verifydlq` — Day 22 Dead Letter Queue & Backoff Verification CLI

<p align="center">
  <img src="https://img.shields.io/badge/Phase_2_Capstone-COMPLETED_(100%25_Verified)-00E676?style=flat-square&logo=apachekafka&logoColor=white" alt="Phase 2 Capstone" />
  <img src="https://img.shields.io/badge/Phase_3_Capstone-COMPLETED_(10x_Zero_Race)-00E676?style=flat-square&logo=shield&logoColor=white" alt="Phase 3 Capstone" />
  <img src="https://img.shields.io/badge/Milestone-Phase_2_Day_22-00C853?style=flat-square&logo=apachekafka&logoColor=white" alt="Day 22" />
</p>

`verifydlq` is the official diagnostic audit and verification tool for **Day 22 (DLQ & Backoff)** in the **NOVARIS** distributed streaming architecture.

---

</div>

## 🎯 Verification Objectives

| Objective | Description | Certified Invariant |
| :--- | :--- | :--- |
| **Lab L2** | Implement retry topics with increasing backoff (`retry.1`, `retry.2`, `retry.3`). | Exponential backoff (1s, 5s, 30s) prevents thundering herds. |
| **Lab L3** | Confirm permanently malformed message lands in DLQ instead of retrying forever. | Poison pills isolated immediately with 0 retries. |
| **Outcome** | Poisoned messages isolated, not blocking. | Primary topic partition unblocked; healthy transactions continue. |

---

## 📐 Systems Architecture

```mermaid
flowchart TD
    subgraph Primary["Primary Stream: novaris.tx.initiated"]
        M1["Tx 1: $50.00 (Valid)"] --> S1["Settled"]
        M2["Tx 2: Corrupted JSON (Poison)"] --> CLASSIFY{"Classify Failure"}
        M3["Tx 3: $120.00 (Valid)"] --> S3["Settled"]
        M4["Tx 4: DB Timeout (Transient)"] --> CLASSIFY
        M5["Tx 5: $75.00 (Valid)"] --> S5["Settled"]
    end

    CLASSIFY -- "Poison Pill / Non-Transient" --> DLQ["novaris.tx.dlq<br/>(Forensic Envelope, Retain 14 Days)"]
    CLASSIFY -- "Transient Attempt 1" --> R1["novaris.tx.retry.1<br/>(Delay: 1s)"]
    R1 -- "Attempt 2" --> R2["novaris.tx.retry.2<br/>(Delay: 5s)"]
    R2 -- "Attempt 3" --> R3["novaris.tx.retry.3<br/>(Delay: 30s)"]
    R3 -- "Exhausted" --> DLQ

    DLQ -. "Commit Original Offset" .-> COMMIT["Unblock Primary Partition!"]
    R1 -. "Commit Original Offset" .-> COMMIT
```

---

## 🚀 Usage & Commands

### 1. Hermetic Offline Run (Local Development & CI/CD)
```bash
go run ./cmd/verifydlq/main.go --offline
```

### 2. Live Kafka Cluster Verification
```bash
go run ./cmd/verifydlq/main.go --brokers localhost:9092 --topic novaris.tx.initiated
```

### 3. Machine-Readable JSON Output (Automated Gates)
```bash
go run ./cmd/verifydlq/main.go --offline --json
```

### 4. Verbose Diagnostic Mode
```bash
go run ./cmd/verifydlq/main.go --offline --verbose
```

---

## 📋 Diagnostic Stages

1. **Stage 1: Failure Classification & Diagnostic Triage:** Evaluates transient vs permanent vs poison pill error signatures.
2. **Stage 2: Staged Tiered Retry Progression (Lab L2):** Proves escalation across `novaris.tx.retry.1` (1s), `novaris.tx.retry.2` (5s), `novaris.tx.retry.3` (30s), and DLQ.
3. **Stage 3: Poison-Pill Immediate Isolation (Lab L3):** Proves malformed records skip retry topics and land straight in `novaris.tx.dlq`.
4. **Stage 4: Head-of-Line Blocking Prevention:** Ingests a mixed stream of healthy and bad transactions; verifies healthy transactions complete without starvation.
5. **Stage 5: Forensic DLQ Envelope Integrity:** Verifies 100% preservation of metadata, stack traces, headers, and unaltered payloads.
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
