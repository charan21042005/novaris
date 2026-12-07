<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# NOVARIS Day 38 — 100-Test Concurrent Suite Verifier (`verifytests`)

<p align="center">
  <img src="https://img.shields.io/badge/Phase_1_Capstone-COMPLETED_(100%25_Verified)-00C853?style=flat-square&logo=checkbox&logoColor=white" alt="Phase 1 Capstone" />
  <img src="https://img.shields.io/badge/Phase_2_Capstone-COMPLETED_(100%25_Verified)-00E676?style=flat-square&logo=apachekafka&logoColor=white" alt="Phase 2 Capstone" />
  <img src="https://img.shields.io/badge/Phase_3_Capstone-COMPLETED_(10x_Zero_Race)-00E676?style=flat-square&logo=shield&logoColor=white" alt="Phase 3 Capstone" />
</p>

</div>

Verifies NOVARIS's **Day 38 (`Expanded Test Suite`)** milestone across 5 automated stages:

1. **`TST-D38-01`**: Confirms all **100 concurrent tests (`D38-001` .. `D38-100`)** and counts repository-wide `*_test.go` & `Test*` coverage.
2. **`TST-D38-02`**: Enforces genuine `t.Parallel()` + `sync.WaitGroup` concurrency and zero skipped (`t.Skip`) assertions.
3. **`TST-D38-03`**: Executes live multi-goroutine invariant probes across OCC, Redlock, CircuitBreaker, and MockProducer.
4. **`TST-D38-04`**: Verifies cross-platform `-race` runners in [`scripts/tests/`](../../../scripts/tests/).
5. **`TST-D38-05`**: Confirms multi-module `go.work` alignment (`gateway`, `settlement`, `enrichment`).

```bash
go run ./services/gateway/cmd/verifytests
go run ./services/gateway/cmd/verifytests -json
go test -v ./services/gateway/cmd/verifytests/...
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
