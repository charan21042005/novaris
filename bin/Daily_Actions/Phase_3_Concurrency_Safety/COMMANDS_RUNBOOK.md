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

<div align="center">

<!-- Bottom Banner -->
<p align="center">
  <img src="../../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

<p align="center">
  <strong>NOVARIS Phase 3 Concurrency Safety Runbook • Maintained by <a href="https://github.com/charan21042005">Tokachichu Sri Charan</a></strong>
</p>

</div>
