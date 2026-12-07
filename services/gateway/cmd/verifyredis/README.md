<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# ⚡ NOVARIS Redis Diagnostic Verifier (`cmd/verifyredis`)
### Automated 5-Stage Infrastructure & In-Memory Layer Prober • Phase 2 Day 19

<p align="center">
  <img src="https://img.shields.io/badge/Phase_2_Capstone-COMPLETED_(100%25_Verified)-00E676?style=flat-square&logo=apachekafka&logoColor=white" alt="Phase 2 Capstone" />
  <img src="https://img.shields.io/badge/Phase_3_Capstone-COMPLETED_(10x_Zero_Race)-00E676?style=flat-square&logo=shield&logoColor=white" alt="Phase 3 Capstone" />
  <img src="https://img.shields.io/badge/Utility-cmd%2Fverifyredis-00E5FF?style=flat-square&logo=redis&logoColor=white" alt="verifyredis" />
  <img src="https://img.shields.io/badge/Milestone-Phase_2_Day_19-00C853?style=flat-square&logo=target&logoColor=white" alt="Day 19" />
  <img src="https://img.shields.io/badge/Stages-5_Automated_Probes-7C4DFF?style=flat-square&logo=gitbook&logoColor=white" alt="Stages" />
  <img src="https://img.shields.io/badge/Modes-Live_%2B_Offline_Simulation-FFA000?style=flat-square&logo=docker&logoColor=white" alt="Modes" />
</p>

---

</div>

## 📌 Tool Overview

The `verifyredis` command-line utility is the official diagnostic and verification harness engineered for **Phase 2 Day 19 (Redis Fundamentals)**. It executes an end-to-end audit proving that:
1. **Connectivity & Latency:** Redis is reachable and responds to `PING` within sub-millisecond thresholds.
2. **Key-Value CRUD:** String values are accurately stored, read with exact byte fidelity, and deleted.
3. **Atomic Mutual Exclusion (`SETNX`):** Concurrency leases allow exactly one worker to acquire a lock while rejecting simultaneous contenders.
4. **Time-To-Live (`TTL`) Lifecycles:** Keys expire automatically when their TTL elapses, preventing memory bloat.
5. **Atomic Arithmetic (`INCR`):** Numeric counters increment without row locks, establishing the foundation for Day 20 fraud velocity counters.

---

## 🏗️ 5-Stage Diagnostic Pipeline

```mermaid
flowchart TD
    Start(["🚀 Start verifyredis CLI"]) --> S1["[Stage 1/5] PING / PONG Handshake<br/>(Network Socket & RTT Latency Audit)"]
    S1 --> S2["[Stage 2/5] Key-Value Storage & Retrieval<br/>(SET / GET / DEL String Parity)"]
    S2 --> S3["[Stage 3/5] Atomic SETNX Mutual Exclusion<br/>(Worker 1 Wins Lease, Worker 2 Rejected)"]
    S3 --> S4["[Stage 4/5] Time-To-Live (TTL) Lifecycle<br/>(Countdown Query & Automatic Eviction)"]
    S4 --> S5["[Stage 5/5] Atomic Numeric Counters<br/>(INCR & INCRBY Lock-Free Arithmetic)"]
    S5 --> Certify["🏆 Day 19 Outcome Certified:<br/>Redis Reachable, Keys Set and Read"]
```

---

## 🛠️ CLI Flags & Options

| Flag | Type | Default | Description |
| :--- | :---: | :---: | :--- |
| `-addr` | `string` | `localhost:6379` | Network address of the target Redis server. |
| `-password` | `string` | `""` | AUTH secret for password-protected Redis instances. |
| `-db` | `int` | `0` | Logical database index (allowed: 0 through 15). |
| `-offline` | `bool` | `false` | Forces hermetic in-memory simulation mode (zero external network dependencies). |
| `-json` | `bool` | `false` | Emits machine-readable JSON for CI/CD automated gates. |

---

## 🚀 Usage Examples

### 1. Interactive Terminal Diagnostic (Hermetic Offline Mode)
```powershell
cd services/gateway
go run cmd/verifyredis/main.go -offline
```

### 2. Machine-Readable JSON Export (for CI/CD Gates)
```powershell
go run cmd/verifyredis/main.go -offline -json
```

### 3. Live Docker Cluster Audit
```powershell
go run cmd/verifyredis/main.go -addr="localhost:6379"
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
