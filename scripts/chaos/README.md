<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# ⚡ NOVARIS Chaos Engineering Runners (`/scripts/chaos`)
### Day 36 Automation: Mid-Transaction Container `SIGKILL` Injection & Zero-Loss Recovery Harnesses

<p align="center">
  <img src="https://img.shields.io/badge/Phase_1_Capstone-COMPLETED_(100%25_Verified)-00C853?style=flat-square&logo=checkbox&logoColor=white" alt="Phase 1 Capstone" />
  <img src="https://img.shields.io/badge/Phase_2_Capstone-COMPLETED_(100%25_Verified)-00E676?style=flat-square&logo=apachekafka&logoColor=white" alt="Phase 2 Capstone" />
  <img src="https://img.shields.io/badge/Phase_3_Capstone-COMPLETED_(10x_Zero_Race)-00E676?style=flat-square&logo=shield&logoColor=white" alt="Phase 3 Capstone" />
  <img src="https://img.shields.io/badge/Milestone-Day_36_Chaos_Engineering-FF6D00?style=flat-square&logo=lightning&logoColor=white" alt="Day 36" />
</p>

---

</div>

## 📌 Scripts Included

1. **[`chaos_kill_container.ps1`](./chaos_kill_container.ps1)** & **[`chaos_kill_container.sh`](./chaos_kill_container.sh):** Automate Day 36 failure-injection experiments (`ExperimentOutboxRelayMidBatchKill`, `ExperimentSettlementPodKillMidTransaction`, `ExperimentRedisQuorumNodeKillsAndRecovery`, `ExperimentKafkaAndFeatureContainerBlackout`) plus `cmd/verifychaos` and optional live Docker container termination drills proving **zero dropped cents** and **zero duplicate debits**.

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\chaos\chaos_kill_container.ps1
```

---

<div align="center">

<p align="center">
  <img src="../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

</div>
