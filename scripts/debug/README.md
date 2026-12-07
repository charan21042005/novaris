<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# 🪲 NOVARIS Delve Distributed Debugging Runners (`/scripts/debug`)
### Day 37 Automation: Interactive Delve Debugging & `-race` Reproduction Harnesses (`cmd/verifyfixes`)

<p align="center">
  <img src="https://img.shields.io/badge/Phase_1_Capstone-COMPLETED_(100%25_Verified)-00C853?style=flat-square&logo=checkbox&logoColor=white" alt="Phase 1 Capstone" />
  <img src="https://img.shields.io/badge/Phase_2_Capstone-COMPLETED_(100%25_Verified)-00E676?style=flat-square&logo=apachekafka&logoColor=white" alt="Phase 2 Capstone" />
  <img src="https://img.shields.io/badge/Phase_3_Capstone-COMPLETED_(10x_Zero_Race)-00E676?style=flat-square&logo=shield&logoColor=white" alt="Phase 3 Capstone" />
  <img src="https://img.shields.io/badge/Milestone-Day_37_Delve_Debugging-00E5FF?style=flat-square&logo=go&logoColor=white" alt="Day 37" />
</p>

---

</div>

## 📌 Scripts Included

1. **[`delve_debug_race.ps1`](./delve_debug_race.ps1)** & **[`delve_debug_race.sh`](./delve_debug_race.sh):** Attach Delve (`dlv test`) cleanly onto concurrent Gateway/Settlement tests and run `TestDay37_RaceAndFailureFixesMasterSuite` + `cmd/verifyfixes`, ensuring every subtle slice-aliasing or lock-window race exposed in Days 34 & 36 stays permanently resolved.

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\debug\delve_debug_race.ps1
```

---

<div align="center">

<p align="center">
  <img src="../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

</div>
