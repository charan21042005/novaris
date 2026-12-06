# `verifyregression` — Day 41 Integrated Phases 1–3 Regression Verifier

Orchestrates full-system regression testing across **Phases 1, 2, and 3** (`phase1audit`, `phase2audit -messages 10000`, `week5audit`, `verifyadr`, `loadtests/k6_integrated_regression.js`, and `TestDay41_Phases1To3IntegratedRegressionSuite`).

## Quick Usage

```powershell
# Run full integrated regression (boots Gateway + k6 + all 3 modules + WSL2 -race + verifyregression)
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\regression\run_day41_full_regression.ps1

# Run verifier CLI directly
go run ./services/gateway/cmd/verifyregression
go run ./services/gateway/cmd/verifyregression -json
go test -v -count=1 ./services/gateway/cmd/verifyregression/...
```
