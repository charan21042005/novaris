<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# 🧠 NOVARIS CAP Theorem & Concurrency Theory Verifier (`/cmd/verifycap`)
### Phase 3 Day 29 Diagnostic CLI • Verifying Concrete NOVARIS CP/AP Trade-Offs, Partition Simulation & Race Conservation

<p align="center">
  <img src="https://img.shields.io/badge/Phase_1_Capstone-COMPLETED_(100%25_Verified)-00C853?style=flat-square&logo=checkbox&logoColor=white" alt="Phase 1 Capstone" />
  <img src="https://img.shields.io/badge/Phase_2_Capstone-COMPLETED_(100%25_Verified)-00E676?style=flat-square&logo=apachekafka&logoColor=white" alt="Phase 2 Capstone" />
  <img src="https://img.shields.io/badge/Phase_3_Capstone-COMPLETED_(10x_Zero_Race)-00E676?style=flat-square&logo=shield&logoColor=white" alt="Phase 3 Capstone" />
  <img src="https://img.shields.io/badge/Milestone-Phase_3_Day_29-00E5FF?style=flat-square&logo=target&logoColor=white" alt="Day 29" />
  <img src="https://img.shields.io/badge/Stages-5_Automated_CAP_Probes-7C4DFF?style=flat-square&logo=checkmarx&logoColor=white" alt="Stages" />
</p>

---

</div>

## 📌 Tool Overview

`verifycap` automates all 5 stages of **Phase 3, Day 29 (`Distributed Systems Theory`)**:
1. **`CAP-D29-01`:** Verifies all 5 concrete NOVARIS CAP/PACELC subsystems map to physical source files in the repository.
2. **`CAP-D29-02`:** Simulates a 5-node Redlock minority network cut (`2/5` nodes reachable) confirming **CP safety refusal** (`0c` divergence risk).
3. **`CAP-D29-03`:** Simulates a Redis online feature store outage (`0/3` nodes) confirming **AP availability fallback**.
4. **`CAP-D29-04`:** Executes 16 simultaneous goroutines proving **Mutex** and **OCC Version CAS** preserve `0.00%` drift against TOCTOU races.
5. **`CAP-D29-05`:** Validates [ADR-0012](../../../../docs/adr/0012-cap-theorem-pacelc-and-concurrency-safety-model.md) exists on disk with explicit concrete NOVARIS trade-off notes.

```bash
go run ./services/gateway/cmd/verifycap
go run ./services/gateway/cmd/verifycap -json
go test -v ./services/gateway/cmd/verifycap
```

---

<div align="center">

<p align="center">
  <img src="../../../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

</div>
