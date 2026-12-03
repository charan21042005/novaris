# `verifyadversarial` — Day 34 Double-Spend Attack Defense Verifier

> **Phase 3 — Concurrency Safety, Day 34:** `Adversarial Testing`  
> **Outcome:** *`Double-spend impossible under load.`*

## Usage

```powershell
# Run 5-stage human-readable adversarial attack simulation audit
go run ./services/gateway/cmd/verifyadversarial

# Emit machine-readable JSON certificate
go run ./services/gateway/cmd/verifyadversarial -json

# Run CI regression test suite
go test -v -count=1 ./services/gateway/cmd/verifyadversarial/...
```
