<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# ⚡ NOVARIS: verifyvelocity Diagnostic CLI Tool

<p align="center">
  <img src="https://img.shields.io/badge/Phase_2_Capstone-COMPLETED_(100%25_Verified)-00E676?style=flat-square&logo=apachekafka&logoColor=white" alt="Phase 2 Capstone" />
  <img src="https://img.shields.io/badge/Phase_3_Capstone-COMPLETED_(10x_Zero_Race)-00E676?style=flat-square&logo=shield&logoColor=white" alt="Phase 3 Capstone" />
  <img src="https://img.shields.io/badge/Milestone-Phase_2_Day_20-00C853?style=flat-square&logo=redis&logoColor=white" alt="Day 20" />
</p>

### Day 20: Redis Velocity Counters & Sliding-Window Feature Cache Verifier
**Binary Path:** `services/gateway/cmd/verifyvelocity`  
**Standard Execution Mode:** `go run ./cmd/verifyvelocity/main.go [flags]`

---

</div>

## 📌 Architectural Purpose

The `verifyvelocity` diagnostic utility provides an automated, five-stage health and precision audit of the NOVARIS In-Memory Feature Cache (`VelocityTracker`). It rigorously validates that high-frequency behavioral velocity signals (e.g. "transaction count and dollar volume in the last 5 minutes") update live with sub-millisecond latency on every write-through event and cleanly prune expired entries across time boundaries.

```mermaid
flowchart TD
    CLI["verifyvelocity CLI"] --> S1["[Stage 1] Reachability & Sorted Set Capability Probe"]
    S1 --> S2["[Stage 2] Live Write-Through Event Ingestion"]
    S2 --> S3["[Stage 3] Sliding-Window Feature Precision Evaluation"]
    S3 --> S4["[Stage 4] Automatic Stale Event Eviction (Window Pruning)"]
    S4 --> S5["[Stage 5] Multi-Account Isolation & Concurrency Stress"]
    S5 --> CERT{"All 5 Stages Passed?"}
    CERT -->|Yes| OK["🏆 Outcome Certified: Feature Value Updates Live (Exit 0)"]
    CERT -->|No| FAIL["⚠️ Diagnostic Failure Detected (Exit 1)"]
```

---

## 🚀 CLI Flag Reference

| Flag | Type | Default | Description |
| :--- | :---: | :--- | :--- |
| `-addr` | `string` | `"localhost:6379"` | Target Redis host:port network socket. |
| `-password` | `string` | `""` | AUTH secret for password-protected Redis instances. |
| `-db` | `int` | `0` | Logical Redis database index (0 to 15). |
| `-account` | `string` | `"c0000000-0000-0000-0000-000000000020"` | Account UUID target for velocity auditing. |
| `-window` | `duration`| `5m` | Sliding observation window duration (e.g., `1m`, `5m`, `15m`). |
| `-count` | `int` | `8` | Number of synthetic payment events to ingest. |
| `-amount` | `int64` | `12500` | Integer cents per transaction ($125.00). |
| `-offline` | `bool` | `false` | Force hermetic in-memory simulation mode (zero external dependencies). |
| `-json` | `bool` | `false` | Emit structured machine-readable JSON report for CI/CD ingestion. |

---

## 💻 Example Usage

### 1. Hermetic In-Memory Verification (Standard Offline CI/CD):
```bash
go run ./cmd/verifyvelocity/main.go --offline
```

### 2. Live Redis Cluster Verification:
```bash
go run ./cmd/verifyvelocity/main.go -addr localhost:6379 -account acc_merchant_01 -window 5m -count 10
```

### 3. Machine-Readable JSON Export:
```bash
go run ./cmd/verifyvelocity/main.go --offline --json > velocity_report.json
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
