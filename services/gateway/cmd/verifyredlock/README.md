<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# `verifyredlock` — Day 23 Redis Redlock Distributed Mutex Verification CLI

<p align="center">
  <img src="https://img.shields.io/badge/Phase_2_Capstone-COMPLETED_(100%25_Verified)-00E676?style=flat-square&logo=apachekafka&logoColor=white" alt="Phase 2 Capstone" />
  <img src="https://img.shields.io/badge/Phase_3_Capstone-COMPLETED_(10x_Zero_Race)-00E676?style=flat-square&logo=shield&logoColor=white" alt="Phase 3 Capstone" />
  <img src="https://img.shields.io/badge/Milestone-Phase_2_Day_23-00C853?style=flat-square&logo=redis&logoColor=white" alt="Day 23" />
</p>

`verifyredlock` is the official diagnostic audit and verification tool for **Day 23 (Redis Redlock)** in the **NOVARIS** distributed streaming and settlement architecture.

---

</div>

## 🎯 Verification Objectives

| Objective | Description | Certified Invariant |
| :--- | :--- | :--- |
| **Lab L2** | Build a Redlock mutex prototype for account-level locking. | Distributed mutual exclusion across independent Redis nodes: $|\text{Holders}(R)| \le 1$. |
| **Lab L3** | Confirm the lock genuinely prevents concurrent writes to the same account. | 20 concurrent settlement workers serialized with zero double debits and zero lost updates. |
| **Outcome** | **Lock prevents concurrent account writes.** | Bank account balance preserved with exact mathematical conservation ($Balance_{\text{final}} = Balance_{\text{init}} - N \times Debit$). |

---

## 📐 Systems Architecture

```mermaid
flowchart TD
    subgraph Workers["Distributed Settlement Mesh"]
        W1["Worker 1 (Debit $50)"]
        W2["Worker 2 (Debit $50)"]
    end

    subgraph RedlockEnsemble["N=3 Independent Redis Nodes (Zero Replication)"]
        N1[("Redis Node 1")]
        N2[("Redis Node 2")]
        N3[("Redis Node 3")]
    end

    subgraph Ledger["PostgreSQL 16 Ledger"]
        DB[("Account 8891 Balance<br/>Initial: $100.00")]
    end

    W1 -->|SET account:8891:mutex token_A NX PX 3000| N1
    W1 -->|SET account:8891:mutex token_A NX PX 3000| N2
    W1 -->|SET account:8891:mutex token_A NX PX 3000| N3

    N1 & N2 & N3 -->|Majority Quorum 3/3 >= 2| W1
    W1 -->|Safe Serialized Debit| DB

    W2 -.->|Attempt Lock: Held by W1 -> REJECT| N1 & N2 & N3
    W2 -.->|Jittered Exponential Backoff| W2
```

---

## 🚀 Usage & Commands

### 1. Hermetic Multi-Node Simulation Mode (Default)
Runs against 3 in-memory mock Redis engines with simulated network latency, clock drift, and fault injection:
```bash
go run ./cmd/verifyredlock/main.go
```

### 2. Machine-Readable JSON Mode (CI/CD Quality Gate)
```bash
go run ./cmd/verifyredlock/main.go --json
```

### 3. Verbose Diagnostic Mode
```bash
go run ./cmd/verifyredlock/main.go --verbose
```

### 4. Live Multi-Node Cluster Audit
Connects to live physical or containerized Redis nodes:
```bash
go run ./cmd/verifyredlock/main.go --live --redis "localhost:6379,localhost:6380,localhost:6381"
```

---

## 📊 Verification Stages Executed

1. **Stage 1: Mutual Exclusion & Token Isolation:** Verifies exclusive lock acquisition and proves imposter releases using mismatched tokens are rejected.
2. **Stage 2: Multi-Node Majority Quorum & Fault Tolerance:** Proves $M \ge \lfloor N/2 \rfloor + 1$ consensus. Tolerates 1 node failure out of 3, and safely rolls back when 2 nodes fail.
3. **Stage 3: Clock Drift & Validity Window Bound:** Enforces $\text{ValidityTime} = \text{TTL} - \Delta t - \text{Drift} > 0$.
4. **Stage 4: High-Concurrency Account Contention (Lab L2 & L3 Proof):** Spawns 20 parallel workers contending for the same account; proves $|ActiveWriters| \le 1$ at all times and balance conservation.
5. **Stage 5: Watchdog Heartbeat Auto-Renewal:** Verifies background lease extension keeps long-running tasks safe.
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
