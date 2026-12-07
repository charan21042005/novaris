<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# `verifyregression` — Day 41 Integrated Phases 1–3 Regression Verifier

<p align="center">
  <img src="https://img.shields.io/badge/Phase_1_Capstone-COMPLETED_(100%25_Verified)-00C853?style=flat-square&logo=checkbox&logoColor=white" alt="Phase 1 Capstone" />
  <img src="https://img.shields.io/badge/Phase_2_Capstone-COMPLETED_(100%25_Verified)-00E676?style=flat-square&logo=apachekafka&logoColor=white" alt="Phase 2 Capstone" />
  <img src="https://img.shields.io/badge/Phase_3_Capstone-COMPLETED_(10x_Zero_Race)-00E676?style=flat-square&logo=shield&logoColor=white" alt="Phase 3 Capstone" />
</p>

Orchestrates full-system regression testing across **Phases 1, 2, and 3** (`phase1audit`, `phase2audit -messages 10000`, `week5audit`, `verifyadr`, `loadtests/k6_integrated_regression.js`, and `TestDay41_Phases1To3IntegratedRegressionSuite`).

</div>

## Quick Usage

```powershell
# Run full integrated regression (boots Gateway + k6 + all 3 modules + WSL2 -race + verifyregression)
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\regression\run_day41_full_regression.ps1

# Run verifier CLI directly
go run ./services/gateway/cmd/verifyregression
go run ./services/gateway/cmd/verifyregression -json
go test -v -count=1 ./services/gateway/cmd/verifyregression/...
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
