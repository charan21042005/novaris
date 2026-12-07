<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# NOVARIS Phase 3 Capstone Audit CLI (`cmd/phase3audit`)

<p align="center">
  <img src="https://img.shields.io/badge/Phase_1_Capstone-COMPLETED_(100%25_Verified)-00C853?style=flat-square&logo=checkbox&logoColor=white" alt="Phase 1 Capstone" />
  <img src="https://img.shields.io/badge/Phase_2_Capstone-COMPLETED_(100%25_Verified)-00E676?style=flat-square&logo=apachekafka&logoColor=white" alt="Phase 2 Capstone" />
  <img src="https://img.shields.io/badge/Phase_3_Capstone-COMPLETED_(10x_Zero_Race)-00E676?style=flat-square&logo=shield&logoColor=white" alt="Phase 3 Capstone" />
</p>

</div>

Certifies all 5 Phase 3 Project Requirements and the **Day 42 Milestone Target (`Zero race conditions under a 10x concurrent load test.`)**:

1. **`P3-CAP-01`**: Redlock 3/5 quorum crash survival, Lua stale release guard, Kleppmann fencing & OCC conflict auto-retry
2. **`P3-CAP-02`**: Fraud-scoring Circuit Breaker shell (`CLOSED -> OPEN -> HALF_OPEN -> CLOSED`, 0 leaked RPCs, AP fallback)
3. **`P3-CAP-03`**: Deliberate double-spend & overdraft exploit blocking (`100` concurrent goroutines, split, zombie, negative)
4. **`P3-CAP-04`**: Chaos engineering mid-transaction container crash & zero-loss recovery verification
5. **`P3-CAP-05`**: `100` concurrent `-race` test catalog (`cmd/verifytests`), `ADR-002` + `ADR-0016`, & Full Regression (`cmd/verifyregression`)
6. **`P3-CAP-06`**: `10x` concurrent load gate (`k6_day42_phase3_capstone_10x_latest.json` + `TestPhase3_CapstoneMasterCertification`)

```bash
go run ./services/gateway/cmd/phase3audit
go run ./services/gateway/cmd/phase3audit -json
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
