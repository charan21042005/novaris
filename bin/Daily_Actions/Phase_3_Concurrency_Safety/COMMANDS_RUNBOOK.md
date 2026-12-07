<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# ⚡ NOVARIS Phase 3 Verification & Testing Runbook
### Unified Copy-Paste Command Cheat Sheet Across Phase 3 Concurrency Safety Milestones (Days 29–42)

<p align="center">
  <img src="https://img.shields.io/badge/Phase_1_Capstone-COMPLETED_(100%25_Verified)-00C853?style=flat-square&logo=checkbox&logoColor=white" alt="Phase 1 Capstone" />
  <img src="https://img.shields.io/badge/Phase_2_Capstone-COMPLETED_(100%25_Verified)-00E676?style=flat-square&logo=apachekafka&logoColor=white" alt="Phase 2 Capstone" />
  <img src="https://img.shields.io/badge/Runbook-Phase_3_Concurrency_Safety-00E5FF?style=flat-square&logo=gitbook&logoColor=white" alt="Runbook" />
  <img src="https://img.shields.io/badge/Day_29-VERIFIED_(CAP_%26_Races)-00C853?style=flat-square&logo=target&logoColor=white" alt="Day 29 Verified" />
  <img src="https://img.shields.io/badge/Day_30-VERIFIED_(Redlock_Recovery)-00C853?style=flat-square&logo=redis&logoColor=white" alt="Day 30 Verified" />
  <img src="https://img.shields.io/badge/Day_31-VERIFIED_(OCC_AutoRetry)-00C853?style=flat-square&logo=postgresql&logoColor=white" alt="Day 31 Verified" />
  <img src="https://img.shields.io/badge/Day_32-VERIFIED_(Circuit_Breaker)-00C853?style=flat-square&logo=circuitverse&logoColor=white" alt="Day 32 Verified" />
  <img src="https://img.shields.io/badge/Day_33-VERIFIED_(k6_Baseline)-00C853?style=flat-square&logo=k6&logoColor=white" alt="Day 33 Verified" />
  <img src="https://img.shields.io/badge/Day_34-VERIFIED_(Red--Team_Certified)-00C853?style=flat-square&logo=shield&logoColor=white" alt="Day 34 Verified" />
  <img src="https://img.shields.io/badge/Day_35-VERIFIED_(Week_5_Review)-00E676?style=flat-square&logo=checkbox&logoColor=white" alt="Day 35 Verified" />
  <img src="https://img.shields.io/badge/Day_36-VERIFIED_(Chaos_Recovery)-00C853?style=flat-square&logo=lightning&logoColor=white" alt="Day 36 Verified" />
  <img src="https://img.shields.io/badge/Day_37-VERIFIED_(Races_Resolved_+_Delve)-00C853?style=flat-square&logo=bugatti&logoColor=white" alt="Day 37 Verified" />
  <img src="https://img.shields.io/badge/Shell-PowerShell_%26_Bash-7C4DFF?style=flat-square&logo=powershell&logoColor=white" alt="Shell" />
</p>

---

</div>

## 📌 Purpose of This Runbook

This document is the **central command cheat sheet** for **Phase 3: Concurrency Safety (`Days 29–42`)** of NOVARIS. Every command needed to verify distributed systems CAP/PACELC invariants, partition simulators, race detectors, Redlock hardening, OCC conflict retries, Circuit Breakers, k6 `10x` load scripts, Chaos pod-kills, and `pprof` flame graphs is cataloged here for **Windows PowerShell** and **Linux/macOS Bash**.

---

## 🧠 Day 29: Distributed Systems Theory (`CAP Theorem & Race Conditions`)

### 1. Run Official 5-Stage CAP & Concurrency Theory Verifier (`cmd/verifycap`)

#### Windows PowerShell:
```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris"

# 1. Run interactive 5-stage CAP Theorem & TOCTOU vs OCC certification CLI:
go run ./services/gateway/cmd/verifycap

# 2. Emit machine-readable JSON certification payload (includes concrete CP/AP registry):
go run ./services/gateway/cmd/verifycap -json

# 3. Run verifycap unit regression test:
go test -v -count=1 ./services/gateway/cmd/verifycap
```

#### Linux / macOS Bash:
```bash
go run ./services/gateway/cmd/verifycap
go run ./services/gateway/cmd/verifycap -json
go test -v -count=1 ./services/gateway/cmd/verifycap
```

---

### 2. Run `internal/concurrency` Simulators & Integration Suite

#### Windows PowerShell:
```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris"

# 1. Run unit tests (CAP/PACELC registry, partition refusal vs AP fallback, TOCTOU vs Mutex vs OCC):
go test -v -count=1 ./services/gateway/internal/concurrency/...

# 2. Run Day 29 Integration Suite (Live Redlock CP refusal + Live FeatureEnricher AP fallback):
go test -v -count=1 -run TestDay29_CAPTheoryAndConcurrencyModelMasterSuite ./services/gateway

# 3. Run Day 29 Partition Simulator microbenchmark:
go test -bench=BenchmarkDay29_PartitionSimulator -benchmem -run=^$ ./services/gateway

# 4. Run zero-warning static analysis (gopls):
$allGo = Get-ChildItem -Recurse -Filter "*.go" services | ForEach-Object { $_.FullName }
& gopls check @allGo
```

#### Linux / macOS Bash:
```bash
go test -v -count=1 ./services/gateway/internal/concurrency/...
go test -v -count=1 -run TestDay29_CAPTheoryAndConcurrencyModelMasterSuite ./services/gateway
go test -bench=BenchmarkDay29_PartitionSimulator -benchmem -run=^$ ./services/gateway
# On Linux/macOS with gcc installed, also run ThreadSanitizer -race:
go test -race -count=1 ./services/gateway/internal/concurrency/...
```

---

### 3. Run Cross-Phase Combined Regression (After Day 29 Edits)

```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris"
go test -p 1 -count=1 ./services/gateway/... ./services/settlement/... ./services/enrichment/...
```

---

## 🔒 Day 30: Redlock Refinement (`Lock Expiry, Crashed Holders & Instance Restarts`)

### 1. Run Official 5-Stage Day 30 Redlock Expiry & Instance Restart CLI (`cmd/verifyredlock_d30`)

#### Windows PowerShell:
```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris"

# 1. Run 5-stage Day 30 Redlock refinement verifier (`RDL-D30-01`..`05`):
go run ./services/gateway/cmd/verifyredlock_d30

# 2. Emit structured JSON certification output (`Lock survives instance restarts.`):
go run ./services/gateway/cmd/verifyredlock_d30 -json

# 3. Run CLI unit regression test:
go test -v -count=1 ./services/gateway/cmd/verifyredlock_d30
```

#### Linux / macOS Bash:
```bash
go run ./services/gateway/cmd/verifyredlock_d30
go run ./services/gateway/cmd/verifyredlock_d30 -json
go test -v -count=1 ./services/gateway/cmd/verifyredlock_d30
```

---

### 2. Run Day 30 Package Tests, Worker Restart Recovery, Benchmarks & `gopls`

#### Windows PowerShell:
```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris"

# 1. Run Redlock edge-case suite (crashed holder, zombie Release(), quorum fencing, watchdog revocation):
go test -v -count=1 -run TestDay30 ./services/gateway/internal/redis/...

# 2. Run SettlementWorker instance restart & stale fencing rejection suite:
go test -v -count=1 -run TestDay30 ./services/gateway/internal/settlement/...

# 3. Run Day 23 + Day 30 Master Integration Suites cleanly:
go test -v -count=1 -run "TestDay23_RedlockMasterSuite|TestDay30_RedlockRefinementMasterSuite" ./services/gateway

# 4. Run Day 30 Redlock acquire + InspectLease + release microbenchmark:
go test -bench=BenchmarkDay30_RedlockRestartRecovery -benchmem -run=^$ ./services/gateway

# 5. Run full multi-module regression & static AST type verification:
go test -p 1 -count=1 ./services/gateway/... ./services/settlement/... ./services/enrichment/...
$allGo = Get-ChildItem -Recurse -Filter "*.go" services | ForEach-Object { $_.FullName }
& gopls check @allGo
```

#### Linux / macOS Bash:
```bash
go test -v -count=1 -run TestDay30 ./services/gateway/internal/redis/... ./services/gateway/internal/settlement/...
go test -v -count=1 -run TestDay30_RedlockRefinementMasterSuite ./services/gateway
go test -bench=BenchmarkDay30_RedlockRestartRecovery -benchmem -run=^$ ./services/gateway
# On Linux/macOS with gcc installed, also run ThreadSanitizer -race:
go test -race -count=1 -run TestDay30 ./services/gateway/internal/redis/... ./services/gateway/internal/settlement/... ./services/gateway
```

---

## 🔄 Day 31: OCC Refinement (`MVCC & Automatic Conflict-Retry Loops`)

### 1. Run Official 5-Stage Day 31 OCC Refinement Verifier (`cmd/verifyocc`)

#### Windows PowerShell:
```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris"

# 1. Run 5-stage Day 31 OCC Conflict-Retry & MVCC Conservation verifier (`OCC-D31-01`..`05`):
go run ./services/gateway/cmd/verifyocc

# 2. Emit structured JSON certification output (`Conflicts resolved without data loss.`):
go run ./services/gateway/cmd/verifyocc -json

# 3. Run CLI unit regression test:
go test -v -count=1 ./services/gateway/cmd/verifyocc
```

#### Linux / macOS Bash:
```bash
go run ./services/gateway/cmd/verifyocc
go run ./services/gateway/cmd/verifyocc -json
go test -v -count=1 ./services/gateway/cmd/verifyocc
```

---

### 2. Run Day 31 `internal/occ`, Worker MVCC Retries, Master Suite, SQL Probe & `gopls`

#### Windows PowerShell:
```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris"

# 1. Run hermetic MVCC & Full-Jitter retry unit suite (32-worker zero-loss contention):
go test -v -count=1 ./services/gateway/internal/occ/...

# 2. Run SettlementWorker MVCC 40001 auto-retry & fail-fast tests:
go test -v -count=1 -run TestDay31 ./services/gateway/internal/settlement/...

# 3. Run Day 09 backwards-compatible OCC tests + Day 31 Master Integration Suite:
go test -v -count=1 -run "TestOCC|TestDay31_OCCRefinementMasterSuite" ./services/gateway

# 4. Run Day 31 OCC contention microbenchmark:
go test -bench=BenchmarkDay31_OCCRetryUnderContention -benchmem -run=^$ ./services/gateway

# 5. Optional (Docker Postgres running): Verify PostgreSQL SQL MVCC OCC conflict & retry script:
# psql "$DATABASE_URL" -f ./migrations/verify_day31_occ_retry.sql

# 6. Run full multi-module regression & static AST type verification:
go test -p 1 -count=1 ./services/gateway/... ./services/settlement/... ./services/enrichment/...
$allGo = Get-ChildItem -Recurse -Filter "*.go" services | ForEach-Object { $_.FullName }
& gopls check @allGo
```

#### Linux / macOS Bash:
```bash
go test -v -count=1 ./services/gateway/internal/occ/... ./services/gateway/internal/settlement/...
go test -v -count=1 -run "TestOCC|TestDay31_OCCRefinementMasterSuite" ./services/gateway
go test -bench=BenchmarkDay31_OCCRetryUnderContention -benchmem -run=^$ ./services/gateway
# On Linux/macOS with gcc installed, also run ThreadSanitizer -race:
go test -race -count=1 ./services/gateway/internal/occ/... ./services/gateway/internal/settlement/...
```

---

## Day 32 — Circuit Breaker Pattern (`Closed` $\to$ `Open` $\to$ `Half-Open` Safety Net for Phase 4 Fraud Scoring)

> Full beginner walkthrough: [`Day_32_Action_Log.md`](./Day_32_Action_Log.md)

#### Windows PowerShell:
```powershell
# 1. Run full internal resilience unit suite (FSM, sliding window, slow calls, Half-Open cap, ShouldTrip, FraudScorer fault injection)
go test -v -count=1 ./services/gateway/internal/resilience/...

# 2. Run the 5-stage Day 32 Circuit Breaker Verification CLI & its CI test suite
go run ./services/gateway/cmd/verifybreaker
go test -v -count=1 ./services/gateway/cmd/verifybreaker/...

# 3. Run the Gateway Day 32 Master Suite + Closed vs Open latency microbenchmark
go test -v -count=1 -run "TestDay32_CircuitBreakerMasterSuite" ./services/gateway
go test -bench=BenchmarkDay32_CircuitBreakerClosedVsOpen -benchmem -run=^$ ./services/gateway

# 4. Run full Phase 1-3 regression and static AST check
go test -p 1 -count=1 ./services/gateway/... ./services/settlement/... ./services/enrichment/...
gopls check ./services/gateway/internal/resilience/circuit_breaker.go ./services/gateway/internal/resilience/fraud_scorer.go ./services/gateway/circuitbreaker_day32_test.go ./services/gateway/cmd/verifybreaker/main.go
```

#### Linux / macOS Bash:
```bash
go test -v -count=1 ./services/gateway/internal/resilience/...
go run ./services/gateway/cmd/verifybreaker
go test -v -count=1 ./services/gateway/cmd/verifybreaker/...
go test -v -count=1 -run "TestDay32_CircuitBreakerMasterSuite" ./services/gateway
go test -bench=BenchmarkDay32_CircuitBreakerClosedVsOpen -benchmem -run=^$ ./services/gateway
# On Linux/macOS with gcc installed, also run ThreadSanitizer -race:
go test -race -count=1 ./services/gateway/internal/resilience/...
```

---

## Day 33 — Load Testing Setup (`Repeatable k6 Scripting & Saved Latency/Throughput Baselines`)

> Full beginner walkthrough: [`Day_33_Action_Log.md`](./Day_33_Action_Log.md)

#### Windows PowerShell:
```powershell
# 1. Run repeatable Grafana k6 full-transaction-flow baseline runner (boots ephemeral Gateway + saves JSON/MD)
powershell -NoProfile -ExecutionPolicy Bypass -File .\loadtests\run_baseline.ps1 -Profile smoke
powershell -NoProfile -ExecutionPolicy Bypass -File .\loadtests\run_baseline.ps1 -Profile baseline
powershell -NoProfile -ExecutionPolicy Bypass -File .\loadtests\run_baseline.ps1 -Profile stress

# 2. Run internal Go loadbaseline package unit tests (percentile math, drift comparison, persistence)
go test -v -count=1 ./services/gateway/internal/loadbaseline/...

# 3. Run the 5-stage Day 33 Baseline Verifier CLI (and save Go baseline artifacts cleanly) + CI test
go run ./services/gateway/cmd/verifybaseline -save-dir ./loadtests/baselines
go test -v -count=1 ./services/gateway/cmd/verifybaseline/...

# 4. Run Gateway Day 33 Master Suite + Full-Transaction-Flow Benchmark
go test -v -count=1 -run "TestDay33_LoadTestingSetupMasterSuite" ./services/gateway
go test -bench=BenchmarkDay33_FullTransactionFlowPipeline -benchmem -run=^$ ./services/gateway

# 5. Run full Phase 1-3 regression and static AST check
go test -p 1 -count=1 ./services/gateway/... ./services/settlement/... ./services/enrichment/...
gopls check ./services/gateway/internal/loadbaseline/baseline.go ./services/gateway/loadbaseline_day33_test.go ./services/gateway/cmd/verifybaseline/main.go
```

#### Linux / macOS Bash:
```bash
./loadtests/run_baseline.sh baseline
go test -v -count=1 ./services/gateway/internal/loadbaseline/... ./services/gateway/cmd/verifybaseline/...
go run ./services/gateway/cmd/verifybaseline -save-dir ./loadtests/baselines
go test -v -count=1 -run "TestDay33_LoadTestingSetupMasterSuite" ./services/gateway
go test -bench=BenchmarkDay33_FullTransactionFlowPipeline -benchmem -run=^$ ./services/gateway
# On Linux/macOS with gcc installed, also run ThreadSanitizer -race:
go test -race -count=1 ./services/gateway/internal/loadbaseline/...
```

---

## 🛡️ Day 34 — Adversarial Testing (`Double-Spend Attack Defense Simulation`)

### PowerShell (Windows)

```powershell
# 1. Verify internal 4-vector double-spend simulator (100-attacker start-gate overdraft, asymmetric split-spend, zombie Redlock fencing bypass, negative/self-transfer exploits)
go test -v -count=1 ./services/gateway/internal/adversarial/...

# 2. Verify Idempotency-Key StatusFailed atomic re-claim concurrency & HTTP attack integration suite + adversarial benchmark
go test -v -count=1 -run "TestIdempotency|TestDay34_AdversarialDoubleSpendMasterSuite" ./services/gateway
go test -run=^$ -bench=BenchmarkDay34_AdversarialDoubleSpendRejection -benchmem ./services/gateway

# 3. Execute 5-Stage Day 34 Adversarial Verifier CLI (Outcome Certificate: "Double-spend impossible under load.")
go run ./services/gateway/cmd/verifyadversarial
go test -v -count=1 ./services/gateway/cmd/verifyadversarial/...

# 4. Run live Grafana k6 4-scenario red-team attack storm (identical-key stampede, $99,999 payload hijack, stale/forged HMAC replay, circular self-transfer)
powershell -NoProfile -ExecutionPolicy Bypass -File .\loadtests\run_adversarial.ps1
```

### Bash (Linux / macOS / WSL)

```bash
go test -race -v -count=1 ./services/gateway/internal/adversarial/...
go test -race -v -count=1 -run "TestIdempotency|TestDay34_AdversarialDoubleSpendMasterSuite" ./services/gateway
go test -run='^$' -bench=BenchmarkDay34_AdversarialDoubleSpendRejection -benchmem ./services/gateway
go run ./services/gateway/cmd/verifyadversarial
go test -v -count=1 ./services/gateway/cmd/verifyadversarial/...
bash ./loadtests/run_adversarial.sh
```

---

## 📋 Day 35 — Buffer & Review (`Week 5 Concurrency Safety Retrospective`)

### PowerShell (Windows)

```powershell
# 1. Execute consolidated 6-Stage Week 5 Concurrency Review CLI (Outcome: "Concurrency findings documented.")
go run ./services/gateway/cmd/week5audit
go run ./services/gateway/cmd/verifycap
go test -v -count=1 ./services/gateway/cmd/week5audit/...

# 2. Execute Day 35 Consolidated Week 5 Master Suite & Hardened Transaction Micro-Benchmark
go test -v -count=1 -run "TestDay35_Week5ConcurrencyReviewMasterSuite" ./services/gateway
go test -run=^$ -bench=BenchmarkDay35_Week5HardenedTransactionCheck -benchmem ./services/gateway

# 3. Re-Run ALL Days 29–34 Verification CLIs & Master Suites ("Do: Re-run Days 29-34's verification steps once more")
foreach ($cli in @('verifycap','verifyredlock_d30','verifyocc','verifybreaker','verifybaseline','verifyadversarial','week5audit')) {
    go run "./services/gateway/cmd/$cli"
}
go test -v -count=1 -run "TestDay(29|30|31|32|33|34|35)_" ./services/gateway

# 4. Full Multi-Module Regression & Static AST Type Verification
go test -p 1 -count=1 ./services/gateway/... ./services/settlement/... ./services/enrichment/...
```

### Bash (Linux / macOS / WSL)

```bash
go run ./services/gateway/cmd/week5audit
go test -v -count=1 ./services/gateway/cmd/week5audit/...
go test -race -v -count=1 -run "TestDay(29|30|31|32|33|34|35)_" ./services/gateway
go test -run='^$' -bench=BenchmarkDay35_Week5HardenedTransactionCheck -benchmem ./services/gateway
```

---

## ⚡ Day 36 — Chaos Engineering Intro (`Failure Injection & Mid-Transaction Container Kill Recovery`)

### PowerShell (Windows)

```powershell
# 1. Verify internal 4-experiment Chaos Engineering suite (`Outbox SIGKILL`, `Settlement Pod Kill`, `Redis Quorum Cascade`, `Kafka+Feature Blackout`)
go test -v -count=1 ./services/gateway/internal/chaos/...

# 2. Execute 5-Stage Day 36 Chaos Certification CLI (`Outcome: System recovers without data loss.`)
go run ./services/gateway/cmd/verifychaos
go run ./services/gateway/cmd/verifychaos -json
go test -v -count=1 ./services/gateway/cmd/verifychaos/...

# 3. Run Day 36 Master Suite (includes real compiled Gateway OS Process.Kill() mid-flight & reboot recovery!) + Benchmark
go test -v -count=1 -run "TestDay36_ChaosEngineeringMasterSuite" ./services/gateway
go test -run=^$ -bench=BenchmarkDay36_ChaosOutboxRecoveryLatency -benchmem ./services/gateway

# 4. Run manual/automated live container kill & recovery harness (auto-detects Docker Compose OR live Gateway OS subprocess SIGKILL)
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\chaos\chaos_kill_container.ps1 -Mode auto
```

### Bash (Linux / macOS / WSL)

```bash
go test -race -v -count=1 ./services/gateway/internal/chaos/...
go run ./services/gateway/cmd/verifychaos
go test -v -count=1 ./services/gateway/cmd/verifychaos/...
go test -race -v -count=1 -run "TestDay36_ChaosEngineeringMasterSuite" ./services/gateway
go test -run='^$' -bench=BenchmarkDay36_ChaosOutboxRecoveryLatency -benchmem ./services/gateway
bash ./scripts/chaos/chaos_kill_container.sh
```

---

## 🔧 Day 37 — Bug Fixing Pass (`Distributed Debugging With Delve & Race Resolution`)

### PowerShell (Windows)

```powershell
# 1. Execute 5-Stage Day 37 Race Resolution & Bug-Fix Verifier CLI (`Outcome: All known races resolved.`)
go run ./services/gateway/cmd/verifyfixes
go run ./services/gateway/cmd/verifyfixes -json
go test -v -count=1 ./services/gateway/cmd/verifyfixes/...

# 2. Verify Day 37 Master Race Resolution Suite (Idempotency trim+clone+TTL, MockProducer buffer isolation, OutboxRelay doneChan fix, Days 34+36)
go test -v -count=1 -run "TestDay37_AllKnownRacesResolvedMasterSuite" ./services/gateway
go test -run=^$ -bench=BenchmarkDay37_RaceFreeIdempotencyAndProducer -benchmem ./services/gateway

# 3. Verify cancelled-context zombie guard in Settlement Consumer
go test -v -count=1 ./services/settlement/...

# 4. Run live Delve (dlv) breakpoint & goroutine stack trace session on LockOrGet!
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\debug\delve_debug_race.ps1
```

### Bash (Linux / macOS / WSL)

```bash
go run ./services/gateway/cmd/verifyfixes
go test -v -count=1 ./services/gateway/cmd/verifyfixes/...
go test -race -v -count=1 -run "TestDay37_AllKnownRacesResolvedMasterSuite" ./services/gateway
go test -race -v -count=1 ./services/gateway/internal/outbox/... ./services/gateway/internal/streaming/...
go test -race -v -count=1 ./services/settlement/...
bash ./scripts/debug/delve_debug_race.sh
```

---

## 🧪 Day 38 — Expanded Test Suite (`100 Concurrent Unit Tests Passing With -race`)

### PowerShell (Windows + Automatic WSL2 `-race` Bridge)

```powershell
# 1. Execute 5-Stage Day 38 Test Expansion Verifier CLI (`Outcome: Full suite passes with -race.`)
go run ./services/gateway/cmd/verifytests
go run ./services/gateway/cmd/verifytests -json
go test -v -count=1 ./services/gateway/cmd/verifytests/...

# 2. Run all 100 Day 38 concurrent unit tests + benchmark natively or under WSL2 `-race`
go test -v -count=1 -run "TestDay38_" ./services/gateway
go test -run="^$" -bench=BenchmarkDay38_100TestConcurrentPipeline -benchmem ./services/gateway

# 3. Full multi-module `-race` verification via automated WSL2 ThreadSanitizer bridge
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\tests\run_day38_race_suite.ps1
```

### Bash (Linux / macOS / WSL2 — Native 64-bit `-race`)

```bash
go run ./services/gateway/cmd/verifytests
go test -race -v -count=1 -run "TestDay38_" ./services/gateway
go test -race -p 1 -count=1 ./services/gateway/... ./services/settlement/... ./services/enrichment/...
go test -run='^$' -bench=BenchmarkDay38_100TestConcurrentPipeline -benchmem ./services/gateway
bash ./scripts/tests/run_day38_race_suite.sh
```

---

## 🔥 Day 39 — Performance Profiling (`Go pprof CPU & Heap Diagnostics`)

### PowerShell (Windows)

```powershell
# 1. Run 5-Stage Day 39 Performance Profiling Verifier CLI (`Outcome: Bottlenecks identified and logged.`)
go run ./services/gateway/cmd/verifypprof
go run ./services/gateway/cmd/verifypprof -json
go test -v -count=1 ./services/gateway/cmd/verifypprof/...

# 2. Run Programmatic `internal/profiler` + `TestDay39_PprofDiagnosticsMasterSuite`
go test -v -count=1 ./services/gateway/internal/profiler/...
go test -v -count=1 -run "TestDay39_PprofDiagnosticsMasterSuite" ./services/gateway

# 3. Capture & analyze real CPU + Heap profiles via `go tool pprof` for Gateway & Settlement Worker
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\pprof\profile_gateway_settlement.ps1
# Optional interactive flame-graph browser UI:
# .\scripts\pprof\profile_gateway_settlement.ps1 -WebUI
```

### Bash (Linux / macOS / WSL2)

```bash
go run ./services/gateway/cmd/verifypprof
go test -race -v -count=1 ./services/gateway/internal/profiler/...
go test -race -v -count=1 -run "TestDay39_PprofDiagnosticsMasterSuite" ./services/gateway
bash ./scripts/pprof/profile_gateway_settlement.sh
```

---

## 📜 Day 40 — Concurrency Documentation (`ADR-002 Published & Verified`)

### PowerShell (Windows)

```powershell
# 1. Execute 5-Stage Day 40 ADR Publication Verifier CLI (`Outcome: ADR-002 published.`)
go run ./services/gateway/cmd/verifyadr
go run ./services/gateway/cmd/verifyadr -json
go test -v -count=1 ./services/gateway/cmd/verifyadr/...

# 2. Run Programmatic `internal/concurrency` ADR-002 Publication & Spaced-Recall Parity Tests
go test -v -count=1 -run "TestDay40_" ./services/gateway/internal/concurrency/...

# 3. Execute automated cross-platform Day 40 ADR verification harness
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\docs\verify_day40_adr.ps1
```

### Bash (Linux / macOS / WSL2)

```bash
go run ./services/gateway/cmd/verifyadr
go test -race -v -count=1 ./services/gateway/internal/concurrency/... ./services/gateway/cmd/verifyadr/...
bash ./scripts/docs/verify_day40_adr.sh
```

---

## 🔄 Day 41 — Full Integrated Regression (`Phases 1–3 Together + Live k6`)

### PowerShell (Windows)

```powershell
# 1. Run complete end-to-end Phases 1–3 Integrated Regression (Live Gateway + k6 + ALL 3 Go modules + verifyregression)
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\regression\run_day41_full_regression.ps1

# 2. Execute 6-Stage Master verifyregression CLI (+ JSON telemetry & unit test)
go run ./services/gateway/cmd/verifyregression
go run ./services/gateway/cmd/verifyregression -json
go test -v -count=1 ./services/gateway/cmd/verifyregression/...

# 3. Run Integrated Phases 1–3 Pipeline Go Suite independently
go test -v -count=1 -run "TestDay41_Phases1To3IntegratedRegressionSuite" ./services/gateway
```

### Bash (Linux / macOS / WSL2 — Full 3-Module `-race` Regression)

```bash
bash ./scripts/regression/run_day41_full_regression.sh
go run ./services/gateway/cmd/verifyregression
```

---

## 🏆 Day 42 — Phase 3 Capstone Review, `10x` Zero-Race Certification & Weeks 7–8 Handoff

### PowerShell (Windows)

```powershell
# 1. Execute COMPLETE Phase 3 Capstone Pipeline (Live k6 10x Load + k6 Full Regression Re-Run + ALL 3 Go Modules + verifyregression + phase3audit)
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\capstone\run_day42_phase3_capstone.ps1

# 2. Execute 6-Criterion Phase 3 Capstone Auditor CLI (+ JSON CI report + unit test)
go run ./services/gateway/cmd/phase3audit
go run ./services/gateway/cmd/phase3audit -json
go test -v -count=1 ./services/gateway/cmd/phase3audit/...

# 3. Execute all 5 Phase 3 Capstone Pillars in Go (`TestPhase3_CapstoneMasterCertification`)
go test -v -count=1 -run "TestPhase3_CapstoneMasterCertification" ./services/gateway
```

### Bash (Linux / macOS / WSL2 — Full 3-Module 64-Bit `-race` Capstone Verification)

```bash
# 1. Run full 3-module 64-bit `-race` verification + 10x Capstone + Phase 3 Auditor
bash ./scripts/capstone/run_day42_phase3_capstone.sh

# 2. Direct `-race` commands across 10x Capstone, Day 41 regression, Day 38 100-test suite, and companion modules
go test -race -p 1 -count=1 ./services/gateway/... ./services/settlement/... ./services/enrichment/...
go run ./services/gateway/cmd/phase3audit
```

---

<div align="center">

<!-- Bottom Banner -->
<p align="center">
  <img src="../../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

<p align="center">
  <strong>NOVARIS Phase 3 Concurrency Safety Runbook • Maintained by <a href="https://github.com/charan21042005">Tokachichu Sri Charan</a></strong>
</p>

</div>
