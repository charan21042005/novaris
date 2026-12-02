<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# ⚡ NOVARIS Phase 2 Verification & Testing Runbook
### Unified Copy-Paste Command Cheat Sheet Across Phase 2 Streaming Milestones (Days 15–28)

<p align="center">
  <img src="https://img.shields.io/badge/Runbook-Phase_2_Streaming_Suite-00E5FF?style=flat-square&logo=gitbook&logoColor=white" alt="Runbook" />
  <img src="https://img.shields.io/badge/Phase_2_Capstone-COMPLETED_(100%25_Verified)-00E676?style=flat-square&logo=apachekafka&logoColor=white" alt="Phase 2 Capstone" />
  <img src="https://img.shields.io/badge/Days-15_to_28_Active-00C853?style=flat-square&logo=googlecalendar&logoColor=white" alt="Days" />
  <img src="https://img.shields.io/badge/Shell-Bash_%26_PowerShell-7C4DFF?style=flat-square&logo=powershell&logoColor=white" alt="Shell" />
  <img src="https://img.shields.io/badge/Standard-Industrial_FinTech-FFA000?style=flat-square&logo=standards&logoColor=white" alt="Standard" />
</p>

---

</div>

## 📌 Purpose of This Runbook

This document is the **central command cheat sheet** for **Phase 2: Streaming Core & Distributed State** of NOVARIS. Every command required to boot Apache Kafka in KRaft mode, provision and inspect topic partition logs, execute Go verification diagnostics, run automated integration test suites, and audit partition key hashing is cataloged here in copy-pasteable format for both **Bash** (Linux/macOS) and **Windows PowerShell**.

---

## 📑 Table of Contents

1. [Day 15: Apache Kafka Fundamentals, KRaft Cluster & Topic Topology Runbook](#1-day-15-apache-kafka-fundamentals-kraft-cluster--topic-topology-runbook)
   - 1.1 Start Infrastructure Mesh via Docker Compose
   - 1.2 Inspect Kafka Broker Container & KRaft Consensus Status
   - 1.3 Native Kafka CLI Commands (Inside Container)
   - 1.4 Native Go Verification CLI (`cmd/verifykafka`)
   - 1.5 Automated Go Integration & Unit Test Suites
   - 1.6 Low-Level TCP Port & Protocol Health Probes
   - 1.7 Troubleshooting & Diagnostic FAQ
2. [Day 16: Strongly-Typed Go Kafka Producer Runbook (Preview)](#2-day-16-strongly-typed-go-kafka-producer-runbook-preview)
3. [Day 17: Kafka Consumer Groups & Manual Offset Commits Runbook (Preview)](#3-day-17-kafka-consumer-groups--manual-offset-commits-runbook-preview)
4. [Day 18: Transactional Outbox Pattern & CDC Relay Runbook (Preview)](#4-day-18-transactional-outbox-pattern--cdc-relay-runbook-preview)
5. [Day 19: Dead Letter Queues (DLQ) & Staged Retries Runbook (Preview)](#5-day-19-dead-letter-queues-dlq--staged-retries-runbook-preview)
6. [Master Phase 2 Git Multi-Commit & Push Workflow](#6-master-phase-2-git-multi-commit--push-workflow)

---

## 1. Day 15: Apache Kafka Fundamentals, KRaft Cluster & Topic Topology Runbook

### 1.1 Start Infrastructure Mesh via Docker Compose

Before running streaming workloads, ensure the backing services (PostgreSQL 16, Redis 7, Apache Kafka 7.5 KRaft) are active.

#### Bash (Linux / macOS):
```bash
# Navigate to the deployments directory
cd deployments

# Start the container mesh in detached mode
docker compose up -d

# Verify container status (novaris-kafka, novaris-postgres, novaris-redis)
docker compose ps
```

#### Windows PowerShell:
```powershell
# Navigate to the deployments directory
cd deployments

# Start the container mesh in detached mode
docker compose up -d

# Verify container status
docker compose ps
```

---

### 1.2 Inspect Kafka Broker Container & KRaft Consensus Status

Verify that Kafka node ID 1 has successfully booted in dual broker/controller mode without ZooKeeper.

#### Bash (Linux / macOS):
```bash
# View recent Kafka logs to confirm KRaft initialization
docker logs --tail 50 novaris-kafka

# Confirm broker is listening on ports 9092 (host) and 29092 (docker network)
docker exec -it novaris-kafka netstat -tuln | grep -E "9092|29092|29093"
```

#### Windows PowerShell:
```powershell
# View recent Kafka logs to confirm KRaft initialization
docker logs --tail 50 novaris-kafka

# Inspect running containers filtering by novaris
docker ps --filter "name=novaris"
```

---

### 1.3 Native Kafka CLI Commands (Inside Container)

Use Kafka's built-in administration scripts inside `novaris-kafka` to verify topic state and metadata directly.

#### A. List Active Topics:
```bash
docker exec -it novaris-kafka kafka-topics --bootstrap-server localhost:9092 --list
```

#### B. Describe Canonical NOVARIS Topics & Partitions:
```bash
# Describe novaris.tx.initiated (Check partition count, leader broker, ISR)
docker exec -it novaris-kafka kafka-topics --bootstrap-server localhost:9092 --describe --topic novaris.tx.initiated

# Describe Dead Letter Queue
docker exec -it novaris-kafka kafka-topics --bootstrap-server localhost:9092 --describe --topic novaris.tx.dlq
```

#### C. Manually Create a Test Topic:
```bash
docker exec -it novaris-kafka kafka-topics --bootstrap-server localhost:9092 \
  --create --topic test.manual.ping --partitions 3 --replication-factor 1
```

#### D. Delete Test Topic:
```bash
docker exec -it novaris-kafka kafka-topics --bootstrap-server localhost:9092 \
  --delete --topic test.manual.ping
```

---

### 1.4 Native Go Verification CLI (`cmd/verifykafka`)

NOVARIS includes a specialized diagnostic CLI built in pure Go that validates cluster health, queries KRaft metadata, creates all canonical topics idempotently, proves account-partition hashing, and writes a test probe.

#### Bash (Linux / macOS):
```bash
cd services/gateway

# Run full Day 15 audit with ANSI color-coded reporting
go run ./cmd/verifykafka/main.go

# Run audit in machine-readable JSON format (for CI/CD automation)
go run ./cmd/verifykafka/main.go -json
```

#### Windows PowerShell:
```powershell
cd services\gateway

# Run full Day 15 audit with ANSI color-coded reporting
go run .\cmd\verifykafka\main.go

# Run audit in machine-readable JSON format
go run .\cmd\verifykafka\main.go -json
```

#### Custom Broker Flags:
```powershell
# Target a remote or custom cluster
go run .\cmd\verifykafka\main.go -brokers "kafka.internal.novaris.io:9092" -partitions 6 -replication 3
```

---

### 1.5 Automated Go Integration & Unit Test Suites

Execute the comprehensive test suites validating the `streaming` package and end-to-end Kafka functionality.

#### A. Run Streaming Core Package Tests:
```powershell
cd services\gateway
go test -v ./internal/streaming/...
```

#### B. Run Day 15 Master Integration Suite (`kafka_day15_test.go`):
```powershell
cd services\gateway
go test -v -run TestDay15KafkaStreamingCore .
```

#### C. Run All Phase 1 & Phase 2 Gateway Tests:
```powershell
cd services\gateway
go test -v ./...
```

---

### 1.6 Low-Level TCP Port & Protocol Health Probes

Verify network connectivity to the Kafka broker socket before diagnosing higher-level protocol errors.

#### Windows PowerShell:
```powershell
# Test TCP connection to host port 9092
Test-NetConnection -ComputerName localhost -Port 9092
```

#### Bash (Linux / macOS):
```bash
# Test TCP socket reachability using netcat
nc -zv localhost 9092
```

---

### 1.7 Troubleshooting & Diagnostic FAQ

| Issue Encountered | Root Cause | Exact Remediation Command |
| :--- | :--- | :--- |
| `connection refused: localhost:9092` | Docker container `novaris-kafka` is stopped or host port is unmapped. | Run `cd deployments && docker compose up -d kafka` and check `docker ps`. |
| `port 9092 is already allocated` | Another local service (e.g., Redpanda, lingering Kafka, or host service) owns 9092. | In PowerShell: `Get-Process -Id (Get-NetTCPConnection -LocalPort 9092).OwningProcess` then kill conflicting PID. |
| `LEADER_NOT_AVAILABLE` on first write | Kafka creates topic metadata lazily on first publish; leader election takes ~200ms. | Retry request; our `EnsureTopics()` provisions topics upfront to prevent this race condition. |
| `INVALID_REPLICATION_FACTOR` | Requested replication factor exceeds number of active brokers (e.g., requested 3 on single node). | In local development, ensure `ReplicationFactor = 1`. In production, supply 3+ brokers. |
| Docker daemon connection error | Docker Desktop engine service restarted or stopped. | Run `Start-Process "C:\Program Files\Docker\Docker\Docker Desktop.exe"` and wait 15 seconds. |

---

## 2. Day 16: Strongly-Typed Go Kafka Producer & Event Visibility Runbook

*Day 16 introduces the high-performance Go Kafka Producer (`segmentio/kafka-go`) in the API Gateway, emitting `novaris.tx.initiated` events with Leader ACKs and Murmur2 partition routing.*

### 2.1 Interactive Terminal Producer Verification CLI (`cmd/verifyproducer`)

#### Windows PowerShell:
```powershell
Set-Location "services\gateway"

# 1. Run interactive 4-stage producer verification (L2 + L3)
go run ./cmd/verifyproducer

# 2. Output machine-readable JSON certificate for CI/CD
go run ./cmd/verifyproducer -json

# 3. Test with custom amount and payer UUID partition key
go run ./cmd/verifyproducer -amount 50000 -payer "c0000000-0000-0000-0000-000000000088"
```

#### Bash (Linux / macOS):
```bash
cd services/gateway

# 1. Run interactive 4-stage producer verification (L2 + L3)
go run ./cmd/verifyproducer

# 2. Output machine-readable JSON certificate for CI/CD
go run ./cmd/verifyproducer -json

# 3. Test with custom amount and payer UUID partition key
go run ./cmd/verifyproducer -amount 50000 -payer "c0000000-0000-0000-0000-000000000088"
```

---

### 2.2 Automated Day 16 Master Integration Test Suite

#### Windows PowerShell:
```powershell
Set-Location "services\gateway"

# Run master integration test suite against live Docker Kafka container:
go test -v -run TestDay16_KafkaProducerMasterSuite .

# Run producer unit test suite:
go test -v ./internal/streaming/...
```

#### Bash (Linux / macOS):
```bash
cd services/gateway

# Run master integration test suite against live Docker Kafka container:
go test -v -run TestDay16_KafkaProducerMasterSuite .

# Run producer unit test suite:
go test -v ./internal/streaming/...
```

---

### 2.3 Real-Time Topic Inspection (Inside Docker Kafka Container)

Tail the `novaris.tx.initiated` topic to watch financial events arrive in real-time:

#### Windows PowerShell & Bash:
```powershell
docker exec -it novaris-kafka /bin/kafka-console-consumer `
  --bootstrap-server localhost:9092 `
  --topic novaris.tx.initiated `
  --from-beginning `
  --property print.key=true `
  --property print.timestamp=true
```

---

## 3. Day 17: Kafka Consumer Groups & In-Order Settlement Runbook

*Day 17 introduces cooperative consumer groups (`novaris-settlement-workers`), manual offset commit control via `CommitMessages()`, and the decoupled settlement worker service.*

### 3.1 Run Settlement Service Unit Tests
```powershell
Set-Location "services/settlement"
go test -v ./...
```

### 3.2 Run Streaming Consumer Subsystem Unit Tests
```powershell
Set-Location "services/gateway"
go test -v -run "TestConsumer|TestMockConsumer" ./internal/streaming
```

### 3.3 Run Day 17 Consumer Verification CLI Tool (`cmd/verifyconsumer`)
```powershell
# Interactive ANSI Terminal Audit (Proves in-order FIFO consumption & offset commits)
Set-Location "services/gateway"
go run ./cmd/verifyconsumer

# Machine-Readable JSON Output for CI/CD Pipeline Gates
go run ./cmd/verifyconsumer -json

# Custom Event Stream Volume (e.g. 20 Sequential Events)
go run ./cmd/verifyconsumer -events 20 -payer "c0000000-0000-0000-0000-000000000088"
```

### 3.4 Run Master Day 17 Live Cluster Integration Suite
```powershell
Set-Location "services/gateway"
go test -v -run "TestDay17"
```

### 3.5 Launch Settlement Consumer Daemon
```powershell
Set-Location "services/settlement"
go run . -brokers "localhost:9092" -group "novaris-settlement-workers"
```

### 3.6 Inspect Consumer Groups & Consumer Lag Using Docker CLI
```powershell
# List all active consumer groups on the cluster:
docker exec -it novaris-kafka /opt/kafka/bin/kafka-consumer-groups.sh `
    --bootstrap-server localhost:9092 `
    --list

# Describe consumer group offset progress and partition lag:
docker exec -it novaris-kafka /opt/kafka/bin/kafka-consumer-groups.sh `
    --bootstrap-server localhost:9092 `
    --describe `
    --group novaris-settlement-workers
```

---

## 4. Day 18: Transactional Outbox Pattern & Zero-Loss Crash Recovery Runbook

*Day 18 defeats the Dual-Write dilemma by committing outgoing events into an `outbox` table within the same ACID database transaction as ledger writes, published by a non-blocking `SKIP LOCKED` relay daemon.*

### 4.1 Run Outbox Subsystem Unit Tests
```powershell
Set-Location "services/gateway"
go test -v ./internal/outbox/...
```

### 4.2 Run Settlement & OCC with Outbox Unit Tests
```powershell
Set-Location "services/gateway"
go test -v -run "TestSettleTransactionWithOutbox|TestOCC_SettleWithOutbox" .
```

### 4.3 Run Master Day 18 Outbox Integration Test Suite
```powershell
Set-Location "services/gateway"
go test -v -run "TestDay18_OutboxMasterSuite" .
```

### 4.4 Run Day 18 Outbox & Crash Recovery Diagnostic CLI (`cmd/verifyoutbox`)
```powershell
# Interactive 5-Stage Verification (Rollback safety, atomic enlistment, sweep, crash simulation, deduplication)
Set-Location "services/gateway"
go run ./cmd/verifyoutbox -offline -count=5

# Machine-Readable JSON Output for CI/CD Pipeline Gates
go run ./cmd/verifyoutbox -offline -json

# Live Cluster Sweep (Requires Docker PostgreSQL & Kafka active)
go run ./cmd/verifyoutbox -count=10
```

### 4.5 Inspect Outbox Table & Partial Index in PostgreSQL
```powershell
# Connect to PostgreSQL via Docker Compose
docker exec -it novaris-postgres psql -U novaris_admin -d novaris_db

# Inspect outbox table schema
\d outbox;

# Inspect pending records partial index
\d idx_outbox_pending;

# Check pending vs published outbox records
SELECT status, count(*) FROM outbox GROUP BY status;
```

---

## 5. Day 19: Redis In-Memory Fundamentals, Atomic Mutexes (`SETNX`) & `TTL` Runbook

*Day 19 establishes the sub-millisecond in-memory caching and distributed lease layer powering high-frequency idempotency locks and velocity checks.*

### 5.1 Run Redis Subsystem Unit Tests
```powershell
Set-Location "services/gateway"
go test -v ./internal/redis/...
```

### 5.2 Run Master Day 19 Integration Test Suite
```powershell
Set-Location "services/gateway"
go test -v -run "TestDay19_RedisMasterSuite" .
```

### 5.3 Run Day 19 `verifyredis` 5-Stage Diagnostic CLI
```powershell
# Interactive 5-Stage Verification (Offline in-memory simulation mode)
Set-Location "services/gateway"
go run ./cmd/verifyredis -offline

# Machine-Readable JSON Output for CI/CD Pipeline Gates
go run ./cmd/verifyredis -offline -json

# Live Docker Cluster Audit (Requires Docker Redis active on port 6379)
go run ./cmd/verifyredis -addr="localhost:6379"
```

### 5.4 Inspect Running Redis via Docker CLI
```powershell
# Send PING to Redis container
docker exec -it novaris-redis redis-cli ping

# Inspect memory statistics and active keys
docker exec -it novaris-redis redis-cli info memory
docker exec -it novaris-redis redis-cli info keyspace

# Monitor live command streams in real-time
docker exec -it novaris-redis redis-cli monitor
```

---

## 6. Day 20: Redis Velocity Counters & Sliding-Window Feature Cache Runbook

*Day 20 introduces real-time sliding-window fraud signals using Redis Sorted Sets (`ZSET`). It computes 5-minute rolling transaction counts, cumulative volume, and spike anomalies in RAM ($< 0.5\text{ms}$) without scanning relational tables.*

### 6.1 Run Redis Velocity Subsystem Unit Tests
```powershell
Set-Location "services/gateway"
go test -v -run "TestVelocityTracker" ./internal/redis
```

### 6.2 Run Master Day 20 Velocity Integration Test Suite
```powershell
Set-Location "services/gateway"
go test -v -run TestDay20_VelocityMasterSuite .
```

### 6.3 Run Day 20 Velocity Diagnostic CLI Tool (`cmd/verifyvelocity`)
```powershell
# Interactive 5-Stage ANSI Terminal Audit (Offline In-Memory Simulation)
Set-Location "services/gateway"
go run ./cmd/verifyvelocity -offline

# Machine-Readable JSON Output for CI/CD Pipeline Gates
go run ./cmd/verifyvelocity -offline -json

# Live Docker Redis Cluster Audit with Custom Account and Window
go run ./cmd/verifyvelocity -addr="localhost:6379" -account="c0000000-0000-0000-0000-000000000020" -window=5m -count=10
```

### 6.4 Query Real-Time Feature Cache over Gateway HTTP API
```powershell
# Start the Gateway service
go run main.go

# In another terminal: query live 5-minute velocity for an account
curl -X GET "http://localhost:8080/v1/features/velocity?account_id=c0000000-0000-0000-0000-000000000020&window=5m"
```

---

## 7. Day 21: Week 3 Milestone Retrospective & Pipeline Certification Runbook

*Day 21 solidifies the streaming core and distributed state architecture across Days 15–20: Kafka KRaft cluster topology, high-throughput Go producers, consumer group manual offsets, Transactional Outbox pattern, Redis atomic SETNX leases, and sliding-window velocity counters.*

### 7.1 Run the Automated 7-Stage Retrospective Audit CLI (ANSI Interactive)
```powershell
Set-Location -Path "services\gateway"

# Run 7-stage master certification in hermetic simulation mode:
go run ./cmd/week3audit/main.go --offline
```

### 7.2 Run Audit in CI/CD Mode (Machine-Readable JSON Quality Gate)
```powershell
Set-Location -Path "services\gateway"

# Emit JSON report for automated pipeline gates:
go run ./cmd/week3audit/main.go --offline --json

# Save report to artifact file for audit compliance:
go run ./cmd/week3audit/main.go --offline --json | Out-File -FilePath "week3_audit_report.json" -Encoding utf8
```

### 7.3 Execute the Master Week 3 Integration Test Suite
```powershell
Set-Location -Path "services\gateway"

# Run all 7 stages in the master integration test suite:
go test -v -run TestDay21_Week3MasterSuite .

# Run specific stage subtest (e.g. Stage 7 FinTech Triad Handshake):
go test -v -run TestDay21_Week3MasterSuite/Stage7_FullFinTechTriadHandshake .

# Run week3audit tool unit tests:
go test -v ./cmd/week3audit/...
```

### 7.4 Run Live Cluster Probe (Docker Running)
```powershell
Set-Location -Path "services\gateway"

# Probe live distributed cluster (Kafka KRaft on 9092, Redis on 6379):
go run ./cmd/week3audit/main.go --kafka-brokers="localhost:9092" --redis-addr="localhost:6379"
```

### 7.5 Run Full Gateway Regression Suite Across All Packages
```powershell
Set-Location -Path "services\gateway"

# Run all tests across the entire gateway module:
go test ./...
```

---

## 8. Day 22: Dead Letter Queue (DLQ) & Tiered Exponential Backoff Runbook

*Day 22 implements the Confluent Tiered Retry Topics pattern (`retry.1` -> 1s, `retry.2` -> 5s, `retry.3` -> 30s) and Dead Letter Queue (`novaris.tx.dlq`) to eliminate Head-of-Line blocking and isolate poison pills.*

### 8.1 Interactive Terminal DLQ Verification CLI (`cmd/verifydlq`)

#### Windows PowerShell:
```powershell
Set-Location "services\gateway"

# 1. Run 5-stage automated DLQ verification in offline hermetic mode:
go run ./cmd/verifydlq/main.go --offline

# 2. Output machine-readable JSON quality gate for CI/CD pipelines:
go run ./cmd/verifydlq/main.go --offline --json

# 3. Run in verbose mode with detailed routing traces and envelope UUIDs:
go run ./cmd/verifydlq/main.go --offline --verbose

# 4. Run against live Docker Kafka cluster:
go run ./cmd/verifydlq/main.go --brokers localhost:9092 --topic novaris.tx.initiated
```

#### Bash (Linux / macOS):
```bash
cd services/gateway

# 1. Run 5-stage automated DLQ verification in offline hermetic mode:
go run ./cmd/verifydlq/main.go --offline

# 2. Output machine-readable JSON quality gate for CI/CD pipelines:
go run ./cmd/verifydlq/main.go --offline --json

# 3. Run in verbose mode with detailed routing traces and envelope UUIDs:
go run ./cmd/verifydlq/main.go --offline --verbose

# 4. Run against live Docker Kafka cluster:
go run ./cmd/verifydlq/main.go --brokers localhost:9092 --topic novaris.tx.initiated
```

---

### 8.2 Automated Day 22 Master Integration Test Suite

#### Windows PowerShell:
```powershell
Set-Location "services\gateway"

# Run master Day 22 integration test suite (5 subtests):
go test -v -run TestDay22_DLQAndBackoffMasterSuite .

# Run verifydlq CLI unit tests:
go test -v ./cmd/verifydlq/...

# Run core streaming DLQ package unit tests:
go test -v -run "TestClassify|TestDeadLetter|TestMockDLQ|TestKafkaDLQ" ./internal/streaming/...
```

#### Bash (Linux / macOS):
```bash
cd services/gateway

# Run master Day 22 integration test suite (5 subtests):
go test -v -run TestDay22_DLQAndBackoffMasterSuite .

# Run verifydlq CLI unit tests:
go test -v ./cmd/verifydlq/...

# Run core streaming DLQ package unit tests:
go test -v -run "TestClassify|TestDeadLetter|TestMockDLQ|TestKafkaDLQ" ./internal/streaming/...
```

---

### 8.3 Real-Time Dead Letter Queue Inspection (Docker Kafka Container)

Tail the `novaris.tx.dlq` topic to inspect quarantined forensic envelopes in real-time:

#### Windows PowerShell & Bash:
```powershell
docker exec -it novaris-kafka /bin/kafka-console-consumer `
  --bootstrap-server localhost:9092 `
  --topic novaris.tx.dlq `
  --from-beginning `
  --property print.key=true `
  --property print.timestamp=true
```

---

---

## 9. Day 23: Redis Redlock & Distributed Mutex Runbook

*Day 23 implements the Redlock distributed mutual exclusion algorithm across an ensemble of independent Redis nodes. It guarantees that two distributed settlement workers can never mutate the same account simultaneously ($|\text{Holders}(R)| \le 1$).*

### 9.1 Run Day 23 `verifyredlock` 5-Stage Verification CLI

#### Windows PowerShell:
```powershell
Set-Location "services\gateway"

# 1. Interactive 5-Stage Verification (Hermetic 3-Node Simulation):
go run ./cmd/verifyredlock/main.go

# 2. Machine-Readable JSON Output for CI/CD Gates:
go run ./cmd/verifyredlock/main.go --json

# 3. Verbose Mode with Detailed Stage Diagnostics:
go run ./cmd/verifyredlock/main.go --verbose

# 4. Live Multi-Node Cluster Audit (Requires 3 Redis instances):
go run ./cmd/verifyredlock/main.go --live --redis "localhost:6379,localhost:6380,localhost:6381"
```

#### Bash (Linux / macOS):
```bash
cd services/gateway

# 1. Interactive 5-Stage Verification:
go run ./cmd/verifyredlock/main.go

# 2. Machine-Readable JSON Output for CI/CD Gates:
go run ./cmd/verifyredlock/main.go --json

# 3. Verbose Mode with Detailed Diagnostics:
go run ./cmd/verifyredlock/main.go --verbose

# 4. Live Multi-Node Cluster Audit:
go run ./cmd/verifyredlock/main.go --live --redis "localhost:6379,localhost:6380,localhost:6381"
```

---

### 9.2 Run Day 23 Master Integration Test Suite & Benchmarks

#### Windows PowerShell:
```powershell
Set-Location "services\gateway"

# Run master Day 23 integration test suite (6 subtests):
go test -v -run TestDay23_RedlockMasterSuite .

# Run internal/redis Redlock unit test suite:
go test -v -run "TestRedlock|TestAccountMutex" ./internal/redis/...

# Run high-throughput acquisition/release microbenchmark:
go test -v -bench=BenchmarkDay23_RedlockAcquireRelease -run=^$ .
```

#### Bash (Linux / macOS):
```bash
cd services/gateway

# Run master Day 23 integration test suite (6 subtests):
go test -v -run TestDay23_RedlockMasterSuite .

# Run internal/redis Redlock unit test suite:
go test -v -run "TestRedlock|TestAccountMutex" ./internal/redis/...

# Run high-throughput acquisition/release microbenchmark:
go test -v -bench=BenchmarkDay23_RedlockAcquireRelease -run=^$ .
```

---

## 10. Day 24: Kafka-Driven Settlement & Event-Driven Refactor Runbook

*Day 24 completely refactors the settlement architecture, replacing the synchronous direct-call ledger execution path with an asynchronous decoupled Kafka consumer worker group (`novaris-settlement-workers`).*

### 10.1 Run Day 24 `verifysettlement` 5-Stage Verification CLI

#### Windows PowerShell:
```powershell
Set-Location "services\gateway"

# 1. Interactive 5-Stage Verification (Hermetic In-Memory Emulation):
go run ./cmd/verifysettlement/main.go

# 2. Machine-Readable JSON Output for CI/CD Gates:
go run ./cmd/verifysettlement/main.go -json

# 3. Live Cluster Verification (Connecting to real Kafka broker):
go run ./cmd/verifysettlement/main.go -live -kafka localhost:9092 -group novaris-settlement-workers
```

#### Bash (Linux / macOS):
```bash
cd services/gateway

# 1. Interactive 5-Stage Verification:
go run ./cmd/verifysettlement/main.go

# 2. Machine-Readable JSON Output:
go run ./cmd/verifysettlement/main.go -json

# 3. Live Cluster Verification:
go run ./cmd/verifysettlement/main.go -live -kafka localhost:9092 -group novaris-settlement-workers
```

---

### 10.2 Run Day 24 Master Integration Suite & Benchmarks

#### Windows PowerShell:
```powershell
Set-Location "services\gateway"

# Run master Day 24 integration test suite (6 subtests):
go test -v -run TestDay24_KafkaDrivenSettlementMasterSuite .

# Run internal/settlement worker unit test suite:
go test -v ./internal/settlement/...

# Run high-throughput settlement worker microbenchmark:
go test -bench=BenchmarkSettlementWorkerThroughput -benchmem -run=^$ .
```

#### Bash (Linux / macOS):
```bash
cd services/gateway

# Run master Day 24 integration test suite (6 subtests):
go test -v -run TestDay24_KafkaDrivenSettlementMasterSuite .

# Run internal/settlement worker unit test suite:
go test -v ./internal/settlement/...

# Run high-throughput settlement worker microbenchmark:
go test -bench=BenchmarkSettlementWorkerThroughput -benchmem -run=^$ .
```

---

### 10.3 Test Ingress Gateway Event-Driven Mode via HTTP API

```powershell
# Send payment request explicitly requesting Day 24 event-driven settlement:
Invoke-RestMethod -Uri "http://localhost:8080/v1/payments" `
  -Method POST `
  -Headers @{
    "Authorization" = "Bearer $token"
    "Idempotency-Key" = "idem-day24-001"
    "X-Novaris-Mode" = "event-driven"
    "Content-Type" = "application/json"
  } `
  -Body '{"amount_cents": 10000, "recipient": "c0000000-0000-0000-0000-000000000002"}'
```

---

## 11. Day 25: Feature Enrichment Service & Feast Online Feature Store Runbook

### 11.1 Run 5-Stage Automated Feature Enrichment Verification CLI

```powershell
# Run the hermetic in-memory Day 25 certification CLI:
go run ./services/gateway/cmd/verifyenrichment

# Run with structured JSON output for CI/CD telemetry pipelines:
go run ./services/gateway/cmd/verifyenrichment -json

# Run against a live local Redis & Kafka cluster:
go run ./services/gateway/cmd/verifyenrichment -live -redis localhost:6379 -kafka localhost:9092
```

---

### 11.2 Run Day 25 Master Integration Suite & Microbenchmarks

#### Windows PowerShell:
```powershell
# Run Day 25 Master Integration Suite (6 subtests):
go test -v -run TestDay25_FeatureEnrichmentMasterSuite ./services/gateway

# Run Day 25 Microbenchmark (> 1,840,000 ops/sec):
go test -bench=BenchmarkFeatureEnricherThroughput -benchmem -run=^$ ./services/gateway

# Run internal/enrichment unit tests:
go test -v ./services/gateway/internal/enrichment/...

# Run standalone services/enrichment microservice tests:
go test -v ./services/enrichment/...
```

#### Bash (Linux / macOS):
```bash
# Run Day 25 Master Integration Suite (6 subtests):
go test -v -run TestDay25_FeatureEnrichmentMasterSuite ./services/gateway

# Run Day 25 Microbenchmark (> 1,840,000 ops/sec):
go test -bench=BenchmarkFeatureEnricherThroughput -benchmem -run=^$ ./services/gateway

# Run internal/enrichment unit tests:
go test -v ./services/gateway/internal/enrichment/...

# Run standalone services/enrichment microservice tests:
go test -v ./services/enrichment/...
```

---

### 11.3 Build Standalone Feature Enrichment Microservice Container

```powershell
# Build minimal Alpine Docker image:
docker build -t novaris-enrichment:latest -f ./services/enrichment/Dockerfile ./services/enrichment

# Run standalone container with local environment variables:
docker run --rm -it `
  -e KAFKA_BROKERS="host.docker.internal:9092" `
  -e REDIS_ADDR="host.docker.internal:6379" `
  -e WORKER_ID="enricher-docker-01" `
  novaris-enrichment:latest
```

---

## 12. Day 26: Partitioning & Per-Account Ordering Guarantees Runbook

### 12.1 Run 5-Stage Automated Partitioning & Ordering Certification CLI

```powershell
# Run the hermetic Day 26 certification CLI (5 stages):
go run ./services/gateway/cmd/verifyordering

# Run custom concurrency load topology (12 partitions, 50 accounts x 40 events):
go run ./services/gateway/cmd/verifyordering -partitions 12 -accounts 50 -events 40

# Emit structured JSON report for CI/CD automated gates:
go run ./services/gateway/cmd/verifyordering -json
```

---

### 12.2 Run Day 26 Ordering Unit Tests, Master Suite & Microbenchmark

```powershell
# Run streaming core ordering unit tests:
go test -v ./services/gateway/internal/streaming/...

# Run Day 26 Master Integration Suite (6 subtests):
go test -v -run TestDay26_PartitioningAndOrderingMasterSuite ./services/gateway

# Run Day 26 Murmur2 routing + ordered append microbenchmark (> 3.16M ops/sec):
go test -bench=BenchmarkMurmur2AccountRoutingAndOrderedAppend -benchmem -run=^$ ./services/gateway
```

---

## 13. Day 27: Integration + Full-Flow Streaming Load Test (`>5,000 msgs/sec`)

### 13.1 Run the 5-Stage Streaming Load Certification CLI (`verifystreamload`)

#### Windows PowerShell:
```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris"

# Run default 5-stage full-flow certification (20,000 transactions, 12 partitions, >5,000/sec target):
go run ./services/gateway/cmd/verifystreamload

# Run high-density 50,000 transaction endurance stress & emit CI JSON telemetry:
go run ./services/gateway/cmd/verifystreamload -messages 50000 -partitions 12 -workers 24 -json
```

#### Bash (Linux / macOS):
```bash
go run ./services/gateway/cmd/verifystreamload
go run ./services/gateway/cmd/verifystreamload -messages 50000 -partitions 12 -workers 24 -json
```

### 13.2 Run Day 27 Streaming Load Unit Tests, Master Suite & Microbenchmark

```powershell
# 1. Run internal/streaming loadgen & ordering unit suites:
go test -v -count=1 ./services/gateway/internal/streaming/...

# 2. Run Day 27 Master Integration Suite (6 subtests: Gateway -> Kafka -> Enrichment -> Settlement):
go test -v -count=1 -run TestDay27_StreamingPipelineLoadMasterSuite ./services/gateway

# 3. Run Day 27 Full-Flow Microbenchmark:
go test -bench=BenchmarkDay27_FullFlowGatewayToSettlement -benchmem -run=^$ ./services/gateway

# 4. Run live Grafana k6 open-loop constant-arrival-rate (>5,000 msgs/sec) script (when Gateway/Docker live):
k6 run loadtests/k6_streaming_pipeline.js
k6 run -e TARGET_RATE=8000 -e DURATION=30s loadtests/k6_streaming_pipeline.js
```

---

## 14. Day 28: Phase 2 Capstone Audit & Final Sign-Off Runbook (`phase2audit`)

### 14.1 Run Official 5-Criteria Phase 2 Capstone Certifier CLI

#### Windows PowerShell:
```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris"

# Run full 5-Criteria Phase 2 Capstone audit (Kafka, Outbox, Redlock+Velocity, DLQ, >5K TPS Load + Repo Check):
go run ./services/gateway/cmd/phase2audit

# Emit CI/CD JSON milestone report with 25,000 full-flow transactions:
go run ./services/gateway/cmd/phase2audit -messages 25000 -json
```

#### Bash (Linux / macOS):
```bash
go run ./services/gateway/cmd/phase2audit
go run ./services/gateway/cmd/phase2audit -messages 25000 -json
```

### 14.2 Run Phase 2 Capstone Master Suite, Day 27 Load Re-Verification & Full Regression

```powershell
# 1. Run phase2audit CLI unit test:
go test -v -count=1 ./services/gateway/cmd/phase2audit

# 2. Run Day 28 Master Capstone Suite + Day 27 Load Re-Verification Suite:
go test -v -count=1 -run "TestPhase2_CapstoneMasterCertification|TestDay27_StreamingPipelineLoadMasterSuite" ./services/gateway

# 3. Run Day 28 Full Streaming Spine Microbenchmark:
go test -bench=BenchmarkPhase2_FullStreamingSpineThroughput -benchmem -run=^$ ./services/gateway

# 4. Run full Phase 2 multi-module regression across all packages (-p 1 for uncontended SLA timing):
go test -p 1 -count=1 ./services/gateway/... ./services/settlement/... ./services/enrichment/...
```

---

## 15. Master Phase 2 Git Multi-Commit & Push Workflow

To maintain GitHub velocity and clear commit histories, use semantic commits for every day's deliverables.

```powershell
# Check modified and untracked files
git status

# Stage streaming core changes
git add services/gateway/internal/streaming/
git commit -m "feat(streaming): implement kafka core config, admin client, and partitioner"

# Stage verification CLI
git add services/gateway/cmd/verifykafka/
git commit -m "feat(cli): add Day 15 verifykafka diagnostic CLI"

# Stage action logs and runbook
git add bin/Daily_Actions/Phase_2_Streaming_Core/
git commit -m "docs(phase2): add Day 15 Action Log and Phase 2 testing runbook"

# Push to remote main branch
git push origin main
```

---

<div align="center">

<!-- Bottom Banner -->
<p align="center">
  <img src="../../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

<p align="center">
  <strong>NOVARIS Engineering Runbook • Phase 2 Streaming Core • Maintained by <a href="https://github.com/charan21042005">Tokachichu Sri Charan</a></strong>
</p>

</div>
