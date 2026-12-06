# NOVARIS Day 39 — Go `pprof` Profiling Verifier (`verifypprof`)

Verifies NOVARIS's **Day 39 (`Performance Profiling`)** milestone across 5 automated gates:

1. **`PRF-D39-01`**: Captures live Gateway CPU & Heap `runtime/pprof` files and inspects valid protobuf output.
2. **`PRF-D39-02`**: Captures live Settlement Worker CPU & Heap `runtime/pprof` files and inspects valid protobuf output.
3. **`PRF-D39-03`**: Confirms isolated `net/http/pprof` routes respond cleanly on loopback mux.
4. **`PRF-D39-04`**: Confirms documented empirical bottlenecks in [`docs/adr/0014-pprof-cpu-memory-bottlenecks-and-findings.md`](../../../docs/adr/0014-pprof-cpu-memory-bottlenecks-and-findings.md).
5. **`PRF-D39-05`**: Validates PowerShell & Bash profiling runners in [`scripts/pprof/`](../../../scripts/pprof/).

```bash
go run ./services/gateway/cmd/verifypprof
go run ./services/gateway/cmd/verifypprof -json
go test -v ./services/gateway/cmd/verifypprof/...
```
