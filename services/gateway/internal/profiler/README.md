<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# 🔥 NOVARIS `pprof` CPU & Memory Profiling Engine (`/internal/profiler`)
### Programmatic `runtime/pprof` Flame-Graph Sampling & Allocation Telemetry (`Phase 3, Day 39`)

<p align="center">
  <img src="https://img.shields.io/badge/Phase_1_Capstone-COMPLETED_(100%25_Verified)-00C853?style=flat-square&logo=checkbox&logoColor=white" alt="Phase 1 Capstone" />
  <img src="https://img.shields.io/badge/Phase_2_Capstone-COMPLETED_(100%25_Verified)-00E676?style=flat-square&logo=apachekafka&logoColor=white" alt="Phase 2 Capstone" />
  <img src="https://img.shields.io/badge/Phase_3_Capstone-COMPLETED_(10x_Zero_Race)-00E676?style=flat-square&logo=shield&logoColor=white" alt="Phase 3 Capstone" />
  <img src="https://img.shields.io/badge/Milestone-Day_39_Performance_Profiling-FF6D00?style=flat-square&logo=go&logoColor=white" alt="Day 39" />
  <img src="https://img.shields.io/badge/Language-Go_1.22+-00ADD8?style=flat-square&logo=go&logoColor=white" alt="Go" />
</p>

---

</div>

## 📌 Package Overview

`internal/profiler` enables controlled CPU and heap allocation profiling (`runtime/pprof`) cleanly without leaking profiling routes onto public payment ingress (`SetupServerMux` returns `404` on `/debug/pprof/` while internal diagnostic muxes expose live telemetry safely — [`ADR-0014`](../../../../docs/adr/0014-pprof-cpu-memory-bottlenecks-and-findings.md)).

## 🛠️ Core Exports ([`profiler.go`](./profiler.go) & [`profiler_test.go`](./profiler_test.go))

| Capability | Purpose |
| :--- | :--- |
| **Programmatic CPU/Heap Capture** | Safely records bounded CPU & heap profiles inside `$env:TEMP` without repo binary clutter |
| **Flame-Graph Hotspot Discovery** | Backing engine behind `ADR-0014` (`log.Printf` `63.17%` Gateway CPU + Redlock `WithDeadlineCause` `56.37%` Settlement heap findings) |
| **Dedicated Diagnostics Port Binding** | Pairs cleanly with `services/gateway/pprof.go` (`NewPprofMux`) & `cmd/verifypprof` |

```bash
go test -v ./services/gateway/internal/profiler/...
```

---

<div align="center">

<p align="center">
  <img src="../../../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

</div>
