# `verifyadr` — Day 40 Concurrency ADR Publication Verifier (`ADR-002`)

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
