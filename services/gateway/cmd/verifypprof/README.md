# NOVARIS Day 39 — Go `pprof` Profiling Verifier (`verifypprof`)

<p align="center">
  <img src="https://img.shields.io/badge/Phase_1_Capstone-COMPLETED_(100%25_Verified)-00C853?style=flat-square&logo=checkbox&logoColor=white" alt="Phase 1 Capstone" />
  <img src="https://img.shields.io/badge/Phase_2_Capstone-COMPLETED_(100%25_Verified)-00E676?style=flat-square&logo=apachekafka&logoColor=white" alt="Phase 2 Capstone" />
  <img src="https://img.shields.io/badge/Phase_3_Capstone-COMPLETED_(10x_Zero_Race)-00E676?style=flat-square&logo=shield&logoColor=white" alt="Phase 3 Capstone" />
</p>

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
