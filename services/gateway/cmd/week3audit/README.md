<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# 🎖️ NOVARIS Week 3 Master Milestone & Retrospective Audit CLI (`week3audit`)

<p align="center">
  <img src="https://img.shields.io/badge/Phase_2_Capstone-COMPLETED_(100%25_Verified)-00E676?style=flat-square&logo=apachekafka&logoColor=white" alt="Phase 2 Capstone" />
  <img src="https://img.shields.io/badge/Phase_3_Capstone-COMPLETED_(10x_Zero_Race)-00E676?style=flat-square&logo=shield&logoColor=white" alt="Phase 3 Capstone" />
  <img src="https://img.shields.io/badge/Milestone-Week_3_(Days_15--21)_COMPLETE-00C853?style=flat-square&logo=checkmarx&logoColor=white" alt="Week 3" />
</p>

</div>

## 📌 Executive Summary

`week3audit` is an automated, production-grade certification tool designed for **Phase 2 (Streaming Core & Distributed State), Day 21 (Revision / Buffer Day)** of the NOVARIS payment settlement engine.

It performs a rigorous, 7-stage regression audit across the entire event-driven and distributed state pipeline built throughout Week 3 (Days 15–21). The tool validates both **live distributed infrastructure** (Kafka KRaft, Redis 7.2, PostgreSQL 16) and **hermetic in-memory mock environments** for air-gapped CI/CD build runners.

---

## 🏗️ 7-Stage Pipeline Audit Architecture

```mermaid
flowchart TD
    CLI["week3audit CLI"] --> S1["Stage 1: Day 15<br/>Kafka KRaft & Topic Topology"]
    S1 --> S2["Stage 2: Day 16<br/>Go Producer & Schema Validation"]
    S2 --> S3["Stage 3: Day 17<br/>Consumer Groups & FIFO Offset Commits"]
    S3 --> S4["Stage 4: Day 18<br/>Transactional Outbox & Crash Recovery"]
    S4 --> S5["Stage 5: Day 19<br/>Redis Fundamentals, SETNX & TTL"]
    S5 --> S6["Stage 6: Day 20<br/>Redis Velocity Counters & Feature Cache"]
    S6 --> S7["Stage 7: Day 21 Master<br/>FinTech Triad Pipeline Handshake"]
    S7 --> OUT["Diagnostic Output<br/>ANSI Terminal Table / CI/CD JSON"]
```

---

## 🛠️ CLI Flags & Parameters

| Flag | Type | Default | Description |
| :--- | :--- | :--- | :--- |
| `--offline` | `bool` | `false` | Force hermetic in-memory simulation mode (zero external network dependencies). |
| `--json` | `bool` | `false` | Output machine-readable JSON report for CI/CD gates and audit automation. |
| `--kafka-brokers` | `string` | `localhost:9092` | Comma-separated list of target Kafka broker addresses. |
| `--redis-addr` | `string` | `localhost:6379` | Target Redis server address (`host:port`). |

---

## 🚀 Usage Guide & Examples

### 1. Interactive Diagnostic Audit (Human-Readable ANSI Table)

```powershell
Set-Location -Path "services\gateway"
go run ./cmd/week3audit/main.go --offline
```

### 2. CI/CD Gate Execution (JSON Output for Automated Quality Gates)

```powershell
Set-Location -Path "services\gateway"
go run ./cmd/week3audit/main.go --offline --json > week3_audit_report.json
```

### 3. Live Cluster Verification (Docker / Kubernetes Running)

```powershell
Set-Location -Path "services\gateway"
go run ./cmd/week3audit/main.go --kafka-brokers="localhost:9092" --redis-addr="localhost:6379"
```

---

## 📊 Sample CI/CD Output Schema

```json
{
  "timestamp": "2026-11-29T07:55:53Z",
  "mode": "Hermetic In-Memory Simulation (-offline)",
  "total_stages": 7,
  "passed_stages": 7,
  "all_passed": true,
  "total_duration": "4.98ms",
  "stages": [
    {
      "stage": 1,
      "day_reference": "Day 15",
      "name": "Kafka Fundamentals & Topic Topology",
      "passed": true,
      "details": "Hermetic mode: Murmur2 key routing verified (Key: ... -> Partition: 1 / 3)"
    },
    {
      "stage": 2,
      "day_reference": "Day 16",
      "name": "High-Performance Go Producer",
      "passed": true,
      "details": "Published event to topic novaris.tx.initiated"
    },
    {
      "stage": 3,
      "day_reference": "Day 17",
      "name": "Consumer Groups & Manual Offsets",
      "passed": true,
      "details": "Consumed 5 / 5 events in strict FIFO sequence with manual offset commits"
    },
    {
      "stage": 4,
      "day_reference": "Day 18",
      "name": "Transactional Outbox & Crash Recovery",
      "passed": true,
      "details": "Transactional Outbox verified: 3 pending records fetched, marked processed, zero lost events"
    },
    {
      "stage": 5,
      "day_reference": "Day 19",
      "name": "Redis Fundamentals, SETNX & TTL",
      "passed": true,
      "details": "Redis verified: Ping RTT: 0.10 ms, SETNX mutual exclusion proven, TTL: 30s"
    },
    {
      "stage": 6,
      "day_reference": "Day 20",
      "name": "Redis Velocity Counters (Feature Cache)",
      "passed": true,
      "details": "Velocity cache verified: Count=3, Volume=$600.00, Average=$200.00 in 5m window"
    },
    {
      "stage": 7,
      "day_reference": "Day 21",
      "name": "FinTech Triad End-to-End Pipeline Handshake",
      "passed": true,
      "details": "Full FinTech Triad verified: 25 concurrent payments processed across Redis, Outbox & Kafka with zero drift"
    }
  ]
}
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
