<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# 🛡️ NOVARIS Adversarial Double-Spend Engine (`/internal/adversarial`)
### Red-Team Concurrency Exploit Simulation & Mathematical Invariant Proofs (`Phase 3, Day 34`)

<p align="center">
  <img src="https://img.shields.io/badge/Phase_1_Capstone-COMPLETED_(100%25_Verified)-00C853?style=flat-square&logo=checkbox&logoColor=white" alt="Phase 1 Capstone" />
  <img src="https://img.shields.io/badge/Phase_2_Capstone-COMPLETED_(100%25_Verified)-00E676?style=flat-square&logo=apachekafka&logoColor=white" alt="Phase 2 Capstone" />
  <img src="https://img.shields.io/badge/Phase_3_Capstone-COMPLETED_(10x_Zero_Race)-00E676?style=flat-square&logo=shield&logoColor=white" alt="Phase 3 Capstone" />
  <img src="https://img.shields.io/badge/Milestone-Day_34_Adversarial_Defense-FF6D00?style=flat-square&logo=target&logoColor=white" alt="Day 34" />
  <img src="https://img.shields.io/badge/Language-Go_1.22+-00ADD8?style=flat-square&logo=go&logoColor=white" alt="Go" />
</p>

---

</div>

## 📌 Package Overview

`internal/adversarial` executes **deliberate, synchronized red-team attacks** proving mathematically that exploits are **blocked (`Blocked=true`, `FinalBalanceCents >= 0`, `Debits == Credits`)**, rather than merely slowed down by sleeps (`Phase 3 Pillar 3`).

## 🧪 Exported Attack Vectors ([`simulator.go`](./simulator.go) & [`simulator_test.go`](./simulator_test.go))

| Function | Attack Simulated | Verified Defense Guarantee |
| :--- | :--- | :--- |
| **`SimulateOverdraftRace`** | `100` parallel attackers racing one `$100.00` wallet at the same nanosecond behind a start gate | Strictly `1` succeeds, `99` blocked via OCC `ErrInsufficientFunds` |
| **`SimulateAsymmetricSplitSpend`** | Concurrent split transfers attempting partial concurrent drains | Zero negative drift; `TotalDebits == TotalCredits` |
| **`SimulateZombieFencingDoubleSpend`** | Stale paused GC worker attempting write with expired fencing token | Blocked monotonically (`F2 > F1` fencing + Lua CAS) |
| **`SimulateNegativeAndSelfTransferExploits`** | Negative amounts & payer==recipient self-transfers | Immediately rejected (`ErrInvalidAmount` / `ErrSelfTransferDenied`) |

```bash
go test -v ./services/gateway/internal/adversarial/...
```

---

<div align="center">

<p align="center">
  <img src="../../../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

</div>
