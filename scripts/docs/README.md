<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# 📜 NOVARIS ADR Publication & Parity Verification Scripts (`/scripts/docs`)
### Day 40 Automation: Machine-Verifying `docs/ADR-002` & `ADR-0015` Cross-Links & Runtime FSM Parity

<p align="center">
  <img src="https://img.shields.io/badge/Phase_1_Capstone-COMPLETED_(100%25_Verified)-00C853?style=flat-square&logo=checkbox&logoColor=white" alt="Phase 1 Capstone" />
  <img src="https://img.shields.io/badge/Phase_2_Capstone-COMPLETED_(100%25_Verified)-00E676?style=flat-square&logo=apachekafka&logoColor=white" alt="Phase 2 Capstone" />
  <img src="https://img.shields.io/badge/Phase_3_Capstone-COMPLETED_(10x_Zero_Race)-00E676?style=flat-square&logo=shield&logoColor=white" alt="Phase 3 Capstone" />
  <img src="https://img.shields.io/badge/Milestone-Day_40_ADR--002_Verified-7C4DFF?style=flat-square&logo=gitbook&logoColor=white" alt="Day 40" />
</p>

---

</div>

## 📌 Scripts Included

1. **[`verify_day40_adr.ps1`](./verify_day40_adr.ps1)** & **[`verify_day40_adr.sh`](./verify_day40_adr.sh):** Run `go run ./services/gateway/cmd/verifyadr`, `internal/concurrency` ADR-002 parity unit tests, and 64-bit `-race` verification confirming every concurrency decision in `docs/ADR-002` resolves cleanly to real code paths.

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\docs\verify_day40_adr.ps1
```

---

<div align="center">

<p align="center">
  <img src="../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

</div>
