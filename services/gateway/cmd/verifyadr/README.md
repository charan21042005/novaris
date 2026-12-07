# `verifyadr` — Day 40 Concurrency ADR Publication Verifier (`ADR-002`)

<p align="center">
  <img src="https://img.shields.io/badge/Phase_1_Capstone-COMPLETED_(100%25_Verified)-00C853?style=flat-square&logo=checkbox&logoColor=white" alt="Phase 1 Capstone" />
  <img src="https://img.shields.io/badge/Phase_2_Capstone-COMPLETED_(100%25_Verified)-00E676?style=flat-square&logo=apachekafka&logoColor=white" alt="Phase 2 Capstone" />
  <img src="https://img.shields.io/badge/Phase_3_Capstone-COMPLETED_(10x_Zero_Race)-00E676?style=flat-square&logo=shield&logoColor=white" alt="Phase 3 Capstone" />
</p>

Verifies that **Day 40 (`Documentation`)** Architecture Decision Records are published cleanly in `docs/` (`ADR-002-concurrency-design-decisions.md` + `docs/adr/0015-concurrency-design-decisions-adr002.md`), cross-referenced in `docs/adr/README.md`, linked strictly to real existing source files, and aligned with runtime CAP & Circuit Breaker behavior.

## Quick Usage

```powershell
# Interactive certification report
go run ./services/gateway/cmd/verifyadr

# Machine-readable JSON audit
go run ./services/gateway/cmd/verifyadr -json

# Automated unit test
go test -v -count=1 ./services/gateway/cmd/verifyadr/...
```
