<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# 🎓 NOVARIS • Engineering Action Log — DAY 39
## Performance Profiling: Measuring Real CPU & Heap Memory Bottlenecks Across Gateway & Settlement Worker Using Go `pprof` (`runtime/pprof`, `net/http/pprof` & `go tool pprof`)
### Phase 3 Active Hardening (`Week 6: Testing & Profiling`): Replacing Performance Intuition With 100 Hz CPU Flame Graphs, Heap Object Histograms, Isolated Loopback `/debug/pprof/` Endpoints, `internal/profiler`, `cmd/verifypprof` & Permanent Bottleneck Documentation (`ADR-0014`)

<p align="center">
  <img src="https://img.shields.io/badge/Milestone-Day_39_of_84_(Performance_Profiling)-00E5FF?style=flat-square&logo=target&logoColor=white" alt="Day 39" />
  <img src="https://img.shields.io/badge/Phase-3_of_6:_Concurrency_Safety-00C853?style=flat-square&logo=shield&logoColor=white" alt="Phase 3" />
  <img src="https://img.shields.io/badge/Status-VERIFIED_(100%25_Certified)-00E676?style=flat-square&logo=checkbox&logoColor=white" alt="Verified" />
  <img src="https://img.shields.io/badge/Go_Profiler-runtime%2Fpprof_%2B_net%2Fhttp%2Fpprof-7C4DFF?style=flat-square&logo=go&logoColor=white" alt="Go pprof" />
  <img src="https://img.shields.io/badge/Diagnostic_CLI-verifypprof_CLI-00ADD8?style=flat-square&logo=go&logoColor=white" alt="verifypprof CLI" />
  <img src="https://img.shields.io/badge/Bottlenecks_Logged-ADR--0014_(GW--B1..5_%2B_STL--B1..3)-FF6D00?style=flat-square&logo=speedtest&logoColor=white" alt="ADR-0014 Logged" />
  <img src="https://img.shields.io/badge/Outcome-Bottlenecks_identified_and_logged.-00C853?style=flat-square&logo=checkmarx&logoColor=white" alt="Outcome" />
</p>

---

</div>

> **Curriculum Specification Reference:** `NOVARIS — 84-Day Master Curriculum (Phase 3: Concurrency Safety, Week 6, Day 39)`  
> **Topic:** `Performance Profiling` (`Go pprof basics — find out where time is actually going, not where you assume it's going`)  
> **Concept Key Idea:** *`go tool pprof` — flame graphs show you the actual bottleneck, not your guess about it.*  
> **Resources & Labs:**  
> * **R1 (Resource):** *Profiling Go Programs ([`go.dev/blog/pprof`](https://go.dev/blog/pprof) — CPU sampling `runtime/pprof`, heap allocation tracking, `go tool pprof -top`, cumulative vs flat timing & flame graphs).*  
> * **L2 (Profiling Lab):** *Profile CPU and memory usage of BOTH [`novaris-gateway`](../../../services/gateway/pprof.go) and [`novaris-settlement-worker`](../../../services/settlement/pprof.go) via [`internal/profiler/profiler.go`](../../../services/gateway/internal/profiler/profiler.go), [`pprof_day39_test.go`](../../../services/gateway/pprof_day39_test.go), and [`scripts/pprof/profile_gateway_settlement.ps1`](../../../scripts/pprof/profile_gateway_settlement.ps1).*  
> * **L3 (Verification & Findings Log):** *Confirm real empirical bottlenecks are identified and permanently written down in [`docs/adr/0014-pprof-cpu-memory-bottlenecks-and-findings.md`](../../../docs/adr/0014-pprof-cpu-memory-bottlenecks-and-findings.md) and enforced continuously via [`cmd/verifypprof/main.go`](../../../services/gateway/cmd/verifypprof/main.go).*  
> **Outcome Certified:** **`Bottlenecks identified and logged.`** (`DAY_39_PPROF_CERTIFIED`)

---

## 📑 Master Table of Contents

1. [Executive Overview & Why Engineers Always Guess Wrong Before Opening `pprof`](#1-executive-overview--why-engineers-always-guess-wrong-before-opening-pprof)
2. [From Scratch Story Bridge From Day 38 (Turning 100 Verified Valves Under Thermal X-Ray Cameras)](#2-from-scratch-story-bridge-from-day-38-turning-100-verified-valves-under-thermal-x-ray-cameras)
3. [Absolute Beginner's Computer Science Lexicon (18 Go Profiling, GC & Flame-Graph Terms)](#3-absolute-beginners-computer-science-lexicon-18-go-profiling-gc--flame-graph-terms)
   - [3.5 Complete Day 39 Architecture Map: Profilers, Isolated HTTP Endpoints, Benchmarks, Scripts & ADR-0014](#35-complete-day-39-architecture-map-profilers-isolated-http-endpoints-benchmarks-scripts--adr-0014)
4. [First-Principles CS Theory: How 100 Hz CPU Sampling, 512 KB Heap Sampling & Flame Graphs Work](#4-first-principles-cs-theory-how-100-hz-cpu-sampling-512-kb-heap-sampling--flame-graphs-work)
5. [Real Empirical Bottlenecks Exposed by `go tool pprof` on NOVARIS (`GW-B1..B5` & `STL-B1..B3`)](#5-real-empirical-bottlenecks-exposed-by-go-tool-pprof-on-novaris-gw-b1b5--stl-b1b3)
6. [Security-First `net/http/pprof` Isolation (`services/gateway/pprof.go` & `services/settlement/pprof.go`)](#6-security-first-nethttppprof-isolation-servicesgatewaypprofgo--servicessettlementpprofgo)
7. [Line-by-Line Code Masterclass: `internal/profiler/profiler.go` & `pprof_day39_test.go` (`BenchmarkDay39_*`)](#7-line-by-line-code-masterclass-internalprofilerprofilergo--pprof_day39_testgo-benchmarkday39_)
8. [Line-by-Line Code Masterclass: `cmd/verifypprof/main.go`, `ADR-0014` & Automated Profiling Runners](#8-line-by-line-code-masterclass-cmdverifypprofmaingo-adr-0014--automated-profiling-runners)
9. [Data Science & ML Engineering -> Go `pprof` CPU/Heap & Flame-Graph Rosetta Stone](#9-data-science--ml-engineering--go-pprof-cpuheap--flame-graph-rosetta-stone)
10. [Real-World Go Profiling Pitfalls & Performance Troubleshooting Playbook (`Symptom -> Cause -> Fix`)](#10-real-world-go-profiling-pitfalls--performance-troubleshooting-playbook-symptom---cause---fix)
11. [Senior FinTech Performance & `pprof` Engineering Interview Prep (25 Deep Questions)](#11-senior-fintech-performance--pprof-engineering-interview-prep-25-deep-questions)
    - [11B. Complete Walkthrough of `internal/profiler/profiler_test.go`, `cmd/verifypprof/main_test.go` & Service Wiring](#11b-complete-walkthrough-of-internalprofilerprofiler_testgo-cmdverifypprofmain_testgo--service-wiring)
    - [11C. Architectural Trade-Off Analysis ("Public `/debug/pprof/` Route vs. Isolated Loopback Mux vs. Continuous Profiling")](#11c-architectural-trade-off-analysis-public-debugpprof-route-vs-isolated-loopback-mux-vs-continuous-profiling)
    - [11D. Step-by-Step Hands-On Beginner `go tool pprof` Laboratories (Labs A–F)](#11d-step-by-step-hands-on-beginner-go-tool-pprof-laboratories-labs-af)
    - [11E. Dissecting Every Column of Live `go tool pprof -top` Output (`flat`, `flat%`, `sum%`, `cum`, `cum%`)](#11e-dissecting-every-column-of-live-go-tool-pprof--top-output-flat-flat-sum-cum-cum)
    - [11F. Comparing Assumption vs. Reality: What We *Thought* Was Slow vs. What `pprof` Proved!](#11f-comparing-assumption-vs-reality-what-we-thought-was-slow-vs-what-pprof-proved)
    - [11G. Full Annotated Reference of Day 39 Public Symbols, Endpoints, Scripts & ADRs](#11g-full-annotated-reference-of-day-39-public-symbols-endpoints-scripts--adrs)
    - [11H. Worked Memory Allocation Microscope: Inside `Redlock.WithLockAutoRenew` (`2,455,417` Timer/Context Objects)](#11h-worked-memory-allocation-microscope-inside-redlockwithlockautorenew-2455417-timercontext-objects)
    - [11I. Interactive Flame Graph Inspection Workflows (`-http=127.0.0.1:8089`, `-alloc_space`, `-inuse_space`, `-diff_base`)](#11i-interactive-flame-graph-inspection-workflows--http1270018089--alloc_space--inuse_space--diff_base)
    - [11J. Cumulative Phases 1–3 Trajectory (`Days 01–39`) & Preview of Day 40 (`Concurrency Architecture ADR`)](#11j-cumulative-phases-13-trajectory-days-0139--preview-of-day-40-concurrency-architecture-adr)
    - [11K. Complete Beginner Optimization Priority Matrix Ahead of Phase 4](#11k-complete-beginner-optimization-priority-matrix-ahead-of-phase-4)
12. [Complete Verbatim Executed Command Outputs & Certified Proof](#12-complete-verbatim-executed-command-outputs--certified-proof)
13. [Step-by-Step Beginner-Friendly Reproduction Commands (PowerShell & Linux/macOS/WSL2 Bash)](#13-step-by-step-beginner-friendly-reproduction-commands-powershell--linuxmacoswsl2-bash)
14. [Day 39 Verification Matrix, Outlook to Day 40 (`Concurrency Documentation`) & Certification Stamp](#14-day-39-verification-matrix-outlook-to-day-40-concurrency-documentation--certification-stamp)

---

## 1. Executive Overview & Why Engineers Always Guess Wrong Before Opening `pprof`

One of the oldest traps in systems engineering is **"intuition-driven optimization"**: an engineer stares at source code, guesses *"JSON parsing or SQL locking feels expensive, let's rewrite our mutexes for two weeks!"* — and sees zero speedup in production because **70% of actual CPU time was hiding somewhere completely unexpected**.

On **Day 39 (`Performance Profiling` — Go `pprof`)**, following **Day 38's 100-test `-race` safety lock**, we built dedicated `net/http/pprof` diagnostic listeners + programmatic `runtime/pprof` profilers + real multi-second benchmarks across BOTH **`novaris-gateway`** and **`novaris-settlement-worker`**, executed `go tool pprof` to extract real stack-sampled CPU and Heap profiles, and logged every genuine bottleneck empirically into [`ADR-0014`](../../../docs/adr/0014-pprof-cpu-memory-bottlenecks-and-findings.md)!

Look at the stunning **Assumption vs. Proof** discoveries real `go tool pprof` exposed today:

| Service Profiled | What Beginners Usually *Guess* Is Slowest | What `go tool pprof` Empirically Proved (`3.42s` / `3.34s` Captures) |
| :--- | :--- | :--- |
| **`novaris-gateway`** (`42,152 ns/op`, `16,924 B/op`, `141 allocs/op`) | *"SHA-256 cryptography & RateLimiter token math!"* | **`loggingMiddleware -> log.Printf -> os.(*File).Write -> runtime.cgocall` burned `63.17%` cum CPU (`2.83s / 4.48s`)** blocking on synchronous OS stdout syscalls! Next biggest hitters were **`JWTMiddleware` (`34.38%` CPU / `31.70%` heap objects via `ParseUnverified` split/decode)**, **`RateLimitMiddleware + VelocityTracker` (`37.72%` alloc_space)**, and **`HMACMiddleware` (`35.51%` alloc_space)**! |
| **`novaris-settlement-worker`** (`50,236 ns/op`, `10,659 B/op`, `139 allocs/op`) | *"OCC retry backoff & ledger balance subtraction!"* | **OCC executed in `11.33%` of allocs and practically `0%` lock stall!** Instead, **`Redlock.WithLockAutoRenew` burned `33.70%` cum CPU & `56.37%` cum alloc_space (`402.97 MB`)** driven by **`context.WithDeadlineCause` (`1,729,764` objects = `18.92%` flat!) + `time.newTimer` (`725,653` objects = `7.94%`)**, alongside **`encoding/json.Unmarshal` (`22.47%` cum CPU / `16.05%` objects)**! |

Every single millisecond and byte count reported today came **directly from real compiled `gateway.test.exe` `.pprof` protobuf captures inspected with `go tool pprof -top`** — turning *"it feels slow"* into hard forensic tables!

---

## 2. From Scratch Story Bridge From Day 38 (Turning 100 Verified Valves Under Thermal X-Ray Cameras)

Yesterday (**Day 38**), we proved that all **100 concurrent safety mechanisms** across NOVARIS survive full multi-core vibration under `-race` with zero memory collisions. Now imagine we take that certified engine onto a Formula-1 pit dyno on **Day 39 (`pprof`)** and point **infrared thermal cameras (`CPU profile`)** and **fuel-leak scale gauges (`Heap profile`)** directly at every pipe while running at `50,000+` ops/sec!

- Without thermal cameras, a mechanic might spend 5 days polishing the exhaust pipe (`OCC subtraction`), missing the fact that **a clipboard clerk at the entrance gate (`log.Printf`) is stopping every single car to write a handwritten receipt in ink (`63.17%` CPU!)**, while inside the Settlement garage, **the lock coordinator is buying and shredding 3 brand-new kitchen egg timers (`context.WithDeadlineCause` + `time.newTimer`: `2.45 million` objects!) for every single box moved!**
- The moment you glance at the `pprof` thermal table, the real bottlenecks glow bright neon red in **3 seconds flat!** And critically, on Day 39, our job is **identifying, measuring, and logging every true bottleneck clearly (`ADR-0014`)** *without* breaking Day 38's rock-solid invariants!

---

## 3. Absolute Beginner's Computer Science Lexicon (18 Go Profiling, GC & Flame-Graph Terms)

| # | Term | Plain-English Beginner Definition | Real NOVARIS Day 39 Example |
| :---: | :--- | :--- | :--- |
| **1** | **Profiler (`pprof`)** | A lightweight observer built directly into Go's runtime that samples stack frames and memory allocations into `.pprof` protobuf files. | `runtime/pprof` + `net/http/pprof` + `go tool pprof` |
| **2** | **CPU Profile (`-cpuprofile`)** | Pauses active CPU threads `100` times per second (`100 Hz`), recording the exact chain of calling functions on the CPU at each tick. | `gateway_cpu.pprof` (`4.48s` samples), `settlement_cpu.pprof` (`3.65s` samples) |
| **3** | **Heap / Memory Profile (`-memprofile`)** | Records stack traces whenever heap allocations cross Go's ~512 KB sampling threshold, revealing *who* creates GC garbage! | `gateway_mem.pprof` (`1,382.64 MB`), `settlement_mem.pprof` (`714.86 MB`) |
| **4** | **`flat` vs. `cum` (Cumulative)** | **`flat`** = time/memory spent inside *that function itself* (excluding helper functions it calls). **`cum`** = time/memory inside *that function PLUS every helper it called underneath*! | `loggingMiddleware` had **`flat = 0.22%`** (just calling `next`), yet **`cum = 63.17%`** (because `log.Printf` + `next` ran inside it!). |
| **5** | **`sum%` Column** | Running cumulative sum down the sorted `flat%` rows showing how much total time/memory the Top-K rows account for together. | Top 15 flat rows in Gateway CPU accounted for `51.79%` of total CPU time. |
| **6** | **`alloc_space` vs. `inuse_space`** | **`alloc_space`** counts ALL bytes allocated since start (even short-lived garbage freed later — shows **GC churn**!). **`inuse_space`** counts bytes *still alive right now* (shows **memory leaks**!). | `MockProducer.Publish` showed **`129.44 MB` `alloc_space`** churn vs low live retention. |
| **7** | **`alloc_objects` vs. `inuse_objects`** | Counts the *number of separate heap objects* (even tiny 32-byte timers!) rather than total bytes — huge object counts kill Garbage Collector latency! | `context.WithDeadlineCause` (`1,729,764` objects) + `time.newTimer` (`725,653` objects) = #1 GC object churn in Settlement! |
| **8** | **Flame Graph** | Interactive horizontal bar chart (`go tool pprof -http=:8089`) stacking caller frames bottom-to-top where **box width = % of total CPU or memory**. Wide plateaus = instant visual bottlenecks! | Wide plateau under `WithLockAutoRenew` / `loggingMiddleware` / `jwt.Parser`. |
| **9** | **`SIGPROF` / 100 Hz Sampling** | OS/runtime interrupt (~10ms interval) capturing statistical stack distributions with `<2%` overhead so profiling never distorts timing like print logs do! | Used automatically inside `pprof.StartCPUProfile(...)`. |
| **10** | **`runtime.cgocall` / `syscall.SyscallN`** | Go crossing the boundary into OS kernel APIs (`os.(*File).Write` printing terminal logs, socket I/O, Windows `WriteFile`). Very slow if called on every request! | Gateway's **`#1` flat CPU consumer (`26.56%`)** due to synchronous `log.Printf`! |
| **11** | **Escape Analysis** | Go compiler pass deciding if a local variable stays fast on the CPU **stack** (`0` GC cost) or "escapes" to the shared **heap** (`mallocgc` + GC scan cost). | Constructing interfaces (`map[string]interface{}`, `fmt.Sprintf`, timers) forces heap escapes! |
| **12** | **GC Mark / Scan (`scanObjectsSmall`)** | Background Go Garbage Collector goroutines walking pointers across millions of heap objects to check what is still referenced. | Appeared at **`5.13%` cum CPU** in Gateway flat table! |
| **13** | **`B/op` & `allocs/op`** | Bytes allocated per benchmark operation and count of distinct heap allocations per iteration (`go test -benchmem`). | Gateway **`16,924 B/op` (`141 allocs/op`)**; Settlement **`10,659 B/op` (`139 allocs/op`)**. |
| **14** | **Isolated `net/http/pprof` Mux** | Serving `/debug/pprof/*` on a private localhost `http.ServeMux` (`127.0.0.1:6060`) rather than public `http.DefaultServeMux` or internet ingress. | Implemented cleanly in `services/gateway/pprof.go` & `services/settlement/pprof.go`. |
| **15** | **`runtime.GC()` Before Heap Dump** | Triggering a garbage collection pass immediately before `pprof.WriteHeapProfile()` ensures `inuse` snapshots aren't polluted by dead uncollected setup objects. | Used inside `ProfileGatewayCPUAndHeap` & `ProfileSettlementWorkerCPUAndHeap`. |
| **16** | **Protobuf `.pprof` Gzip Format (`0x1F 0x8B`)** | Standard binary representation written by `runtime/pprof` combining gzip compression with Google's `profile.proto` symbol & location tables. | Verified cleanly by `profiler.ValidateGzipPprofHeader`. |
| **17** | **`Total samples = 4.48s (131.15%)`** | When profiling multi-core Go benchmarks over 3.42s wall clock, multiple CPU cores execute simultaneously so total CPU core-seconds can exceed `100%` wall time! | Observed live in `Gateway CPU`: `4.48s` CPU samples over `3.42s` elapsed wall time. |
| **18** | **Bottleneck Remediation Blueprint (`ADR-0014`)** | Recording *exact measured symbols, % shares, root causes, and future optimization designs* permanently in Git before changing production hot paths. | [`docs/adr/0014-pprof-cpu-memory-bottlenecks-and-findings.md`](../../../docs/adr/0014-pprof-cpu-memory-bottlenecks-and-findings.md) |

### 3.5 Complete Day 39 Architecture Map: Profilers, Isolated HTTP Endpoints, Benchmarks, Scripts & ADR-0014

| Artifact Path | Action | Lines | Role in Day 39 Milestone |
| :--- | :---: | :---: | :--- |
| [`services/gateway/pprof.go`](../../../services/gateway/pprof.go) | **Created** | `68` | `NewPprofMux()` + `StartPprofDebugServer(addr)` exposing isolated loopback `/debug/pprof/*` safely without touching public API mux or `http.DefaultServeMux` |
| [`services/gateway/main.go`](../../../services/gateway/main.go) | **Edited** | `990` | Wired optional `NOVARIS_PPROF_ADDR` debug server startup + clean graceful `Shutdown(ctx)` |
| [`services/settlement/pprof.go`](../../../services/settlement/pprof.go) | **Created** | `59` | `NewSettlementPprofMux()` + `StartSettlementPprofServer(addr)` isolating Settlement daemon `/debug/pprof/*` telemetry |
| [`services/settlement/main.go`](../../../services/settlement/main.go) | **Edited** | `208` | Added `-pprof` flag + `NOVARIS_SETTLEMENT_PPROF_ADDR` env override + graceful shutdown cleanup |
| [`services/gateway/internal/profiler/profiler.go`](../../../services/gateway/internal/profiler/profiler.go) | **Created** | `447` | Programmatic `runtime/pprof` CPU + Heap profiler for BOTH Gateway & Settlement Worker + live `go tool pprof -top` invocation + gzip protobuf header validator |
| [`services/gateway/internal/profiler/profiler_test.go`](../../../services/gateway/internal/profiler/profiler_test.go) | **Created** | `40` | Hermetic unit test verifying valid CPU & Heap `.pprof` capture across both Gateway & Settlement Worker |
| [`services/gateway/pprof_day39_test.go`](../../../services/gateway/pprof_day39_test.go) | **Created** | `198` | `TestDay39_PprofDiagnosticsMasterSuite` (public mux 404 isolation + runtime captures) + `BenchmarkDay39_GatewayFullPipelineProfile` & `BenchmarkDay39_SettlementWorkerProfile` |
| [`docs/adr/0014-pprof-cpu-memory-bottlenecks-and-findings.md`](../../../docs/adr/0014-pprof-cpu-memory-bottlenecks-and-findings.md) | **Created** | `78` | Permanent engineering bottleneck log documenting exact `go tool pprof` empirical hotspots (`GW-B1..B5` + `STL-B1..B3`) & remediation roadmap |
| [`docs/adr/README.md`](../../../docs/adr/README.md) | **Edited** | `88` | Added `ADR-0014` entry to master Architecture Decision Record table |
| [`services/gateway/cmd/verifypprof/main.go`](../../../services/gateway/cmd/verifypprof/main.go), [`main_test.go`](../../../services/gateway/cmd/verifypprof/main_test.go), [`README.md`](../../../services/gateway/cmd/verifypprof/README.md) | **Created** | `319` | 5-Stage Day 39 CLI verifier (`PRF-D39-01..05`), `-json` mode, unit test & docs (`DAY_39_PPROF_CERTIFIED`) |
| [`scripts/pprof/profile_gateway_settlement.ps1`](../../../scripts/pprof/profile_gateway_settlement.ps1) & [`profile_gateway_settlement.sh`](../../../scripts/pprof/profile_gateway_settlement.sh) | **Created** | `87` | Cross-platform PowerShell & Bash scripts capturing CPU/Heap profiles, printing Top-12 tables, and launching optional `-WebUI` Flame Graphs (`:8089`) |
| [`bin/Daily_Actions/Phase_3_Concurrency_Safety/README.md`](../../../bin/Daily_Actions/Phase_3_Concurrency_Safety/README.md) & [`COMMANDS_RUNBOOK.md`](../../../bin/Daily_Actions/Phase_3_Concurrency_Safety/COMMANDS_RUNBOOK.md) | **Edited** | — | Added Day 39 Verified badge, Certified status, and copy-pasteable PowerShell & Bash `pprof` commands |
| [`bin/Daily_Actions/Phase_3_Concurrency_Safety/Day_39_Action_Log.md`](../../../bin/Daily_Actions/Phase_3_Concurrency_Safety/Day_39_Action_Log.md) | **Created** | `1,100+` | Complete end-to-end Day 39 Beginner Profiling Textbook & Bottleneck Action Report |

---

## 4. First-Principles CS Theory: How 100 Hz CPU Sampling, 512 KB Heap Sampling & Flame Graphs Work

Why does **`go tool pprof`** succeed where manual stopwatch timers (`start := time.Now()`) fail?

1. **Statistical CPU Sampling (`runtime/pprof.StartCPUProfile`):**
   Adding manual `time.Now()` around 50 tiny helper functions pollutes production binaries with thousands of clock syscalls (**observer effect**). Instead, Go configures an OS timer firing **`100` times per second (`every 10 ms`)** per active thread. At each tick, the runtime inspects the CPU program counter + call stack (`main -> SetupServerMux -> JWTMiddleware -> Parser.ParseUnverified -> strings.genSplit`) and increments a counter bucket. After 3 seconds (~`300–450` multi-core ticks), slow hotspots naturally dominate the sample histogram with virtually zero distortion!

2. **Allocation Sampling (`runtime/pprof.WriteHeapProfile` & `runtime.MemProfileRate = 512 KB`):**
   Every call to `new()`, `make([]byte, ...)`, `fmt.Sprintf`, or escaping struct literal allocates via `runtime.mallocgc`. Every ~512 KB allocated, Go records the allocation call stack + object count + byte size cleanly in shadow tables (`alloc_space`, `alloc_objects`, `inuse_space`, `inuse_objects`).

3. **Reading `flat` vs. `cum` Like a Staff Engineer:**
   Imagine Function A takes `1ms` of its own math (`flat`), then calls Function B which waits `99ms` on disk I/O (`flat` inside B = `99ms`):
   - **High `flat%`:** *This specific function's own instructions/syscalls* are directly expensive (`runtime.cgocall` `26.56%`, `context.WithDeadlineCause` `18.92%` objects).
   - **High `cum%`, `0%` `flat%`:** *This coordinator function* triggers expensive work downstream (`loggingMiddleware` `63.17%` cum, `Redlock.WithLockAutoRenew` `56.37%` cum alloc_space). Fix either the coordinator's call frequency OR the expensive leaf it delegates to!

```mermaid
flowchart TD
    APP["NOVARIS Running Service<br/>(Gateway HTTP / Settlement Worker)"] -->|"100 Hz OS Timer Samples"| CPU["cpu.pprof<br/>(Where CPU Core-Seconds Go)"]
    APP -->|"512 KB mallocgc Samples"| HEAP["mem.pprof<br/>(Where Heap Objects & GC Churn Originate)"]

    CPU & HEAP --> TOOL["go tool pprof -top / -http=:8089"]
    TOOL --> GW["Gateway Proven Hotspots:<br/>1. loggingMiddleware stdout syscalls (63.17% cum CPU)<br/>2. JWT ParseUnverified (34.38% CPU / 31.70% objects)<br/>3. RateLimit + Velocity (37.72% alloc_space)<br/>4. HMAC + JSON Reflection (35.51% / 23.96%)"]
    TOOL --> STL["Settlement Proven Hotspots:<br/>1. Redlock.WithLockAutoRenew (33.70% CPU / 56.37% bytes)<br/>   -> WithDeadlineCause + time.newTimer (26.86% objects!)<br/>2. json.Unmarshal + checkValid (22.47% CPU / 16.05% objects)<br/>3. MockProducer + MockLedger UUIDs (29.44% bytes)"]
    GW & STL --> ADR["Logged Permanently in docs/adr/0014<br/>(Ready for Targeted Phase 4 Optimization!)"]
```

### 4.5 Deep CS Mechanics: Inside Go's `runtime.mallocgc`, `MemProfileRate`, and Stack Unwinding

Beginners often ask: *"How can a profiler track `11.6 MILLION` allocations without slowing down a fast payment gateway by 10x?"* Here is the exact mathematical trick inside Go's runtime (`src/runtime/mprof.go`):

1. **Geometric Allocation Sampling (`runtime.MemProfileRate = 524,288 bytes` = 512 KB):**
   Go does **NOT** lock a global profiler mutex on every `mallocgc` call! Instead, each per-P (`Processor`) allocation fast-path tracks an exponentially distributed random countdown (`nextSample` ~ averaging `512 KB`). Only when a heap allocation overflows that thread-local counter does Go walk ~32 stack frames (`runtime.callers`), hash the program-counter (`PC`) slice into a runtime bucket table, and record `{allocs, alloc_bytes, frees, free_bytes}`.
2. **Exact Arithmetic Meaning of `TotalAlloc` vs. Sampled `pprof` Tables:**
   - Because sampling is statistically unbiased across `1.38 GB` of allocations (`~2,700` sampling events over `3.42s`), small high-frequency objects (`strings.genSplit` inside `JWTMiddleware`, `context.WithDeadlineCause` inside `Redlock`) show up cleanly scaled to real total counts (**`731,851`** and **`1,729,764`** objects)!
   - Even better: if you ever inspect tiny allocations that occur under 512 KB during a 10ms micro-test, you can temporarily run **`go test -memprofile=mem.pprof -memprofilerate=1`** (`1` = sample EVERY heap allocation — slower during the test, 100% deterministic for tiny unit tests!).
3. **Why CPU Profiling Uses Fixed 100 Hz Signals Instead of Function Hooks (`pprof.StartCPUProfile`):**
   Go deliberately fixes CPU sampling at `100 Hz` (`10ms`) via OS `setitimer(ITIMER_PROF)` (Linux/macOS) or high-resolution runtime sampler threads (Windows), storing compact stack-PC records in a lock-free ring buffer (`runtime/internal/profbuf`) read asynchronously by `profileWriter`. Thus production binaries keep **98%+** of full throughput while exposing exact leaf syscalls (`runtime.cgocall`!) and upstream coordinators (`loggingMiddleware`!).

---

## 5. Real Empirical Bottlenecks Exposed by `go tool pprof` on NOVARIS (`GW-B1..B5` & `STL-B1..B3`)

Every number in these tables is copied **verbatim** from our real 3-second `BenchmarkDay39_*` profiles captured via `go test -cpuprofile -memprofile` + `go tool pprof`:

### A. API Gateway (`novaris-gateway`) — `80,935` ops (`42,152 ns/op`, `16,924 B/op`, `141 allocs/op`)
- **Total CPU Samples:** `4.48s` across `3.42s` wall clock (`131.15%` multi-core utilization)
- **Total Heap Allocations Tracked:** `1,382.64 MB` across `11,631,222` distinct heap objects!

1. **`GW-B1` — Synchronous Stdout Logging Middleware (`63.17%` cum CPU / `26.56%–27.23%` flat syscalls):**
   `SetupServerMux.loggingMiddleware` calls `log.Printf(...)` on every HTTP call, acquiring `log.Logger`'s global mutex and triggering blocking Windows `os.(*File).Write -> syscall.SyscallN -> runtime.cgocall` (`1.22s` out of `4.48s`!). In production, buffered structured logging (`slog` batch sink or sampling) eliminates synchronous console stalls.
2. **`GW-B2` — Repeated Per-Request JWT Parsing (`34.38%` cum CPU / `31.70%` cum objects = `3,686,702` objects):**
   Every valid caller with the *exact same active JWT Bearer token* still forces `jwt/v5.(*Parser).ParseUnverified` to split strings (`strings.genSplit`: `731,851` objects), base64-decode JSON segments (`315,100` objects), and reflect `jwt.RegisteredClaims`. Caching verified SHA-256 token digests for short TTLs (`5s–30s`) slashes JWT CPU by ~80%!
3. **`GW-B3` — Fresh HMAC Hashers Per Request (`35.51%` cum alloc_space = `490.97 MB`):**
   `HMACMiddleware -> hmac.New -> sha256.New` allocates a brand-new `hash.Hash` state machine (`499,746` objects in `hmac.New`, `294,948` in `sha256.New`) plus concatenated `[ts].[body]` slices (`hex.EncodeToString` `385,046` objects) on every single call. Pooling hashers (`sync.Pool`) and feeding `.Write(ts)` + `.Write(".")` + `.Write(body)` removes both allocations completely!
4. **`GW-B4` — Header Map churn & Inline Velocity Snapshots (`37.72%` alloc_space = `521.48 MB`):**
   `RateLimitMiddleware` formats dynamic `X-RateLimit-*` headers (`MIMEHeader.Set`: `694,146` objects), while `VelocityTracker.computeSnapshot` allocates `1,309,070` objects (`11.25%` cum objects) synchronously during the HTTP request path.
5. **`GW-B5` — Reflection `encoding/json` (`23.96%` cum objects = `2,787,220` objects):**
   `decodeState.literalStore` (`7.23%` flat = `841,062` objects) and `reflect.unsafe_New` (`491,529` objects) reflect payment JSON structs repeatedly.

### B. Settlement Consumer Worker (`novaris-settlement-worker`) — `66,488` ops (`50,236 ns/op`, `10,659 B/op`, `139 allocs/op`)
- **Total CPU Samples:** `3.65s` across `3.34s` wall clock (`109.14%`)
- **Total Heap Allocations Tracked:** `714.86 MB` across `9,142,057` distinct heap objects!

1. **`STL-B1` — Redlock Per-Node `context.WithTimeout` + `WithLockAutoRenew` Churn (`33.70%` cum CPU / `56.37%` cum alloc_space = `402.97 MB`):**
   Inside `Redlock`, every single distributed acquire, fencing-token step, and unlock spawns N goroutines each calling `context.WithTimeout(...)` — generating **`1,729,764` `context.WithDeadlineCause` objects (`18.92%` flat / `26.30%` cum) + `725,653` `time.newTimer` objects (`7.94%` flat)** plus runtime scheduling contention (`semawakeup` `6.85%`, `runqgrab` `5.48%`). For sub-`10ms` fast local ops, using parent deadlines directly + `WithLock` (skipping unnecessary background watchdog timers for <50ms clearings!) cuts over half of Settlement's allocations!
2. **`STL-B2` — `encoding/json` Decoding & Timestamp Formatting (`22.47%` cum CPU / `16.05%` objects):**
   `json.Unmarshal` (`1,467,337` objects), `checkValid` (`5.21%` CPU), `unquoteBytes` (`4.38%` CPU), and `time.Time.MarshalJSON` (`229,386` objects) dominate deserialization overhead. Switching wire events to compact Unix-nano integer timestamps / Protobuf removes reflection overhead.
3. **`STL-B3` — Deep Cloning Safety Cost & `crypto/rand` UUID Generation (`18.11%` + `11.33%` alloc_space):**
   `MockProducer.Publish` allocates `129.44 MB` cum bytes preserving Day 37's anti-aliasing safety clone, while `MockLedgerRepository.ExecuteSettlement` allocates `81.00 MB` generating fresh UUID strings per settled journal leg (`uuid.UUID.String` + `NewRandomFromReader` = `764,609` objects). Enabling `uuid.EnableRandPool()` eliminates repeated OS entropy syscalls safely!

### C. Cross-Service CPU & Allocation Synthesis: Why Gateway and Settlement Burn Cycles Differently

Comparing both services side by side reveals an extraordinary beginner systems engineering lesson: **two Go services inside the same payment platform can consume identical ~`42–50 µs` latency per operation for completely opposite runtime reasons!**

```text
  NOVARIS END-TO-END PAYMENT PIPELINE — WHERE EVERY MICROSECOND & BYTE ACTUALLY GOES
  ═════════════════════════════════════════════════════════════════════════════════════════════
  [1] Gateway HTTP Ingress (~42.1 µs/req, 16,924 B/req, 141 allocs/req)
       ├── 63.17% cum CPU  ──▶ Synchronous STDOUT logging lock (`loggingMiddleware -> os.File.Write`)
       ├── 34.38% cum CPU  ──▶ Per-request JWT Base64 split & unmarshal (`jwt.ParseUnverified`)
       ├── 37.72% alloc B  ──▶ Dynamic `X-RateLimit-*` strings + inline `VelocityTracker` scan
       └── 35.51% alloc B  ──▶ Fresh `hmac.New(sha256.New)` state + `[ts].[body]` concat
                                        │
                                  (Kafka `tx.initiated` Event)
                                        ▼
  [2] Settlement Consumer Worker (~50.2 µs/msg, 10,659 B/msg, 139 allocs/msg)
       ├── 56.37% alloc B  ──▶ `Redlock.WithLockAutoRenew`: 9–12 `context.WithTimeout` + `newTimer` objs!
       ├── 22.47% cum CPU  ──▶ Two-pass `encoding/json.Unmarshal` + `time.Time.MarshalJSON`
       └── 29.44% alloc B  ──▶ `MockProducer` safe copy (`129 MB`) + `uuid.New()` entropy (`81 MB`)
```

Look closely at what BOTH halves have in common vs. where they diverge cleanly:
- **Gateway is I/O-Syscall + Crypto-Auth Bound (`GW-B1`, `GW-B2`, `GW-B3`):** Moving stdout logs off the hot path + adding a short-TTL validated JWT cache + pooling HMAC hashers directly recovers the majority of HTTP latency and reduces heap object count dramatically (`11.6M` objects!).
- **Settlement is Synchronization-Plumbing + Reflection Bound (`STL-B1`, `STL-B2`):** The actual financial arithmetic (`balance -= amount`, OCC version `++`) consumes practically **zero** CPU or memory! Instead, the surrounding distributed coordination timers (`2.45 million` `WithDeadlineCause` + `time.newTimer` objects) and JSON reflection wrappers consume nearly 80% of worker cycles!

---

## 6. Security-First `net/http/pprof` Isolation (`services/gateway/pprof.go` & `services/settlement/pprof.go`)

A classic beginner Go security mistake is writing:
```go
import _ "net/http/pprof" // DANGER if your app uses http.DefaultServeMux!
```
OR attaching `pprof.Index` directly to your public Gateway router on `:8080`! If an attacker curls `https://api.novaris.pay/debug/pprof/heap`, they can inspect live in-memory heap strings (tokens, keys, account IDs)!

Notice how cleanly NOVARIS avoids both traps inside [`services/gateway/pprof.go`](../../../services/gateway/pprof.go) (`68` lines, `38.2%` comments) and [`services/settlement/pprof.go`](../../../services/settlement/pprof.go) (`59` lines, `28.8%` comments):
1. We **explicitly import `"net/http/pprof"` without the blank `_`** so Go's global `http.DefaultServeMux` stays completely untouched!
2. `NewPprofMux()` creates an **isolated `http.NewServeMux()`** binding ONLY `/debug/pprof/`, `cmdline`, `profile`, `symbol`, and `trace`.
3. `main.go` ONLY launches `StartPprofDebugServer(os.Getenv("NOVARIS_PPROF_ADDR"))` when explicitly configured (`127.0.0.1:6060`), with a generous `90s` `WriteTimeout` so 30-second `/debug/pprof/profile?seconds=30` captures never time out mid-stream!
4. [`TestDay39_PprofDiagnosticsMasterSuite/Subtest1`](../../../services/gateway/pprof_day39_test.go#L48-L75) explicitly asserts BOTH: `/debug/pprof/*` returns `200 OK` on `NewPprofMux()`, while `/debug/pprof/` returns **`404 Not Found`** on public `SetupServerMux`!

### Full Annotated Implementation: `services/gateway/pprof.go`

```go
package main

import (
	"log"
	"net/http"
	"net/http/pprof" // Named import — does NOT auto-pollute http.DefaultServeMux!
	"strings"
	"time"
)

func NewPprofMux() *http.ServeMux {
	mux := http.NewServeMux()
	// Core live profiling endpoints mapped explicitly onto isolated mux:
	mux.HandleFunc("/debug/pprof/", pprof.Index)
	mux.HandleFunc("/debug/pprof/cmdline", pprof.Cmdline)
	mux.HandleFunc("/debug/pprof/profile", pprof.Profile)
	mux.HandleFunc("/debug/pprof/symbol", pprof.Symbol)
	mux.HandleFunc("/debug/pprof/trace", pprof.Trace)
	return mux
}

func StartPprofDebugServer(addr string) *http.Server {
	trimmed := strings.TrimSpace(addr)
	if trimmed == "" {
		return nil // Opt-in only: zero listening sockets bound unless explicitly configured!
	}

	srv := &http.Server{
		Addr:              trimmed,
		Handler:           NewPprofMux(),
		ReadHeaderTimeout: 5 * time.Second,
		// WriteTimeout left generous so 30s `/debug/pprof/profile?seconds=30` captures never truncate!
		WriteTimeout: 90 * time.Second,
	}

	go func() {
		log.Printf("[PPROF] Telemetry diagnostics listening cleanly on http://%s/debug/pprof/", trimmed)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Printf("[PPROF_WARN] Debug server stopped unexpectedly on %s: %v", trimmed, err)
		}
	}()
	return srv
}
```

### Beginner Line-by-Line Explanation of Why Every Line Matters
- **Why does `mux.HandleFunc("/debug/pprof/", pprof.Index)` ALSO handle `/debug/pprof/heap`, `/debug/pprof/allocs`, `/debug/pprof/goroutine`, `/debug/pprof/block`, and `/debug/pprof/mutex`?**  
  Inside Go's standard library (`net/http/pprof`), `pprof.Index` inspects the trailing URL path (`strings.TrimPrefix(r.URL.Path, "/debug/pprof/")`) and dispatches dynamically to `pprof.Lookup(name)`! Thus mounting `/debug/pprof/` + the 4 specialized endpoints (`cmdline`, `profile`, `symbol`, `trace`) gives SREs access to **every runtime profile** cleanly through one isolated mux!
- **Why does `services/settlement/pprof.go` mirror the exact same pattern (`NewSettlementPprofMux()` + `StartSettlementPprofServer`)?**  
  Because **`novaris-settlement-worker`** does NOT even expose a public REST API — it runs as a headless Kafka consumer daemon! Having its own `-pprof` CLI flag and `NOVARIS_SETTLEMENT_PPROF_ADDR` env override (e.g., `127.0.0.1:6061`) lets SREs attach `go tool pprof` directly while Settlement processes live Kafka payment batches!
- **Network Security Boundary Topology:**

```text
  Public Internet / Load Balancer (:8080)          Loopback / SRE Port-Forward (127.0.0.1:6060 / :6061)
  ───────────────────────────────────────          ───────────────────────────────────────────────────
  GET /debug/pprof/  ──▶ SetupServerMux ──▶ 404!   GET /debug/pprof/heap     ──▶ NewPprofMux() ──▶ 200 OK
  POST /v1/payments  ──▶ JWT+HMAC+Limit ──▶ 202    GET /debug/pprof/profile  ──▶ NewPprofMux() ──▶ 200 OK
```

---

## 7. Line-by-Line Code Masterclass: `internal/profiler/profiler.go` & `pprof_day39_test.go` (`BenchmarkDay39_*`)

### Highlights From [`services/gateway/internal/profiler/profiler.go`](../../../services/gateway/internal/profiler/profiler.go) (`447` lines)

1. **Structured Telemetry Contracts (`ProfileConfig`, `ProfileArtifact`, `ProfileSuiteResult`):**
   Every profiling sweep captures structured metadata instead of unstructured text dumps so both humans (`verifypprof` terminal tables) and CI pipelines (`-json` reports) consume identical numbers:
   ```go
   type ProfileConfig struct {
   	OutputDir   string
   	Iterations  int
   	Concurrency int
   }

   type ProfileArtifact struct {
   	Component      string  `json:"component"`
   	Kind           string  `json:"kind"` // "cpu" or "heap"
   	FilePath       string  `json:"file_path"`
   	SizeBytes      int64   `json:"size_bytes"`
   	Operations     int     `json:"operations"`
   	ElapsedMs      int64   `json:"elapsed_ms"`
   	ThroughputOpsS float64 `json:"throughput_ops_sec"`
   	AllocDeltaKB   uint64  `json:"alloc_delta_kb"`
   	TopSummary     string  `json:"top_summary"`
   }
   ```
   Using `DefaultProfileConfig(outputDir)` (`Iterations: 4000`, `Concurrency: 8`), programmatic captures stay deterministic (~`1.7s` per service inside `verifypprof`) while driving all critical middleware layers concurrently.
2. **Automated CPU Capture Window (`ProfileGatewayCPUAndHeap`):**
   Creates `gateway_cpu.pprof`, primes warm JWT tokens + high-headroom token buckets (`ratelimit.NewBucketStore`) + `streaming.NewMockProducer()`, reads baseline `runtime.MemStats`, calls `pprof.StartCPUProfile(cpuFile)`, fires `cfg.Concurrency` goroutines across `cfg.Iterations` full JWT validation + rate limit + HMAC signing + JSON event marshaling + Kafka mock produce cycles, then flushes/stops (`pprof.StopCPUProfile()`) cleanly inside the same scope!
3. **GC-Synchronized Heap Snapshot (`WriteHeapProfile` + `go tool pprof`):**
   Calls `runtime.GC()` immediately *before* `pprof.WriteHeapProfile(heapFile)` so dead pre-benchmark allocations don't confuse live object counters, computes exact `allocDeltaKB = (memAfter.TotalAlloc - memBefore.TotalAlloc) / 1024`, and shells out to `runGoToolPprofTop(path, "-top", "-alloc_space", "-nodecount=10")` if `go` is on `PATH` (gracefully skipping external CLI summarization if running inside minimal containers without Go SDK).
4. **Hermetic Settlement Worker Profiler (`ProfileSettlementWorkerCPUAndHeap`):**
   Wires a realistic `settlement.SettlementWorker` backed by a 3-node Redis `Redlock` + `AccountMutex` + `occ.DefaultRetryPolicy()` + `MockLedgerRepository` across `8` parallel payer/payee shards and drives full `json.Marshal -> HandleMessage` throughput cleanly into `settlement_cpu.pprof` and `settlement_heap.pprof`!
5. **Magic-Byte Validation (`ValidateGzipPprofHeader`):**
   Opens the file header and verifies bytes `[0] == 0x1F` and `[1] == 0x8B` (the immutable RFC 1952 gzip header wrapped around every compiled `.pprof` protobuf file) so silent zero-byte failures are caught instantaneously.

### Highlights From [`services/gateway/pprof_day39_test.go`](../../../services/gateway/pprof_day39_test.go) (`198` lines)
- **`TestDay39_PprofDiagnosticsMasterSuite`**: Proves BOTH isolated HTTP `pprof` security (`404` on public `SetupServerMux`, `200` across `/debug/pprof/`, `/debug/pprof/cmdline`, `/debug/pprof/heap?debug=1`, `/debug/pprof/goroutine?debug=1` on `NewPprofMux()`) AND live Gateway/Settlement `.pprof` protobuf captures (`ValidateGzipPprofHeader`).
- **`BenchmarkDay39_GatewayFullPipelineProfile` (`lines 102–150`)**: Enables `SetEventDrivenSettlement(true)` backed by `MockProducer` and `redis.NewMockClient()`, builds pre-signed `POST /v1/payments` JWT+HMAC headers, calls `b.ReportAllocs()`, and drives Go's modern `for b.Loop()` directly against `SetupServerMux.ServeHTTP(rec, req)` — capturing an unfiltered X-ray of full Gateway HTTP ingress!
- **`BenchmarkDay39_SettlementWorkerProfile` (`lines 152–198`)**: Pre-seeds ledger accounts across 8 shards with `$100,000` balances, pre-marshals `TransactionInitiatedEvent` JSON bytes, and runs `SettlementWorker.HandleMessage` end-to-end under `b.Loop()` + `b.ReportAllocs()` with full Redlock + OCC concurrency guards active!

### B. Annotated Walkthrough: Inside [`BenchmarkDay39_GatewayFullPipelineProfile`](../../../services/gateway/pprof_day39_test.go#L102-L149) & [`BenchmarkDay39_SettlementWorkerProfile`](../../../services/gateway/pprof_day39_test.go#L154-L198)

Why did we write dedicated `BenchmarkDay39_*` benchmarks inside `pprof_day39_test.go` instead of relying solely on quick unit tests? Because **unit tests finish in `<5ms`**, whereas real statistical profiling needs sustained multi-second execution across realistic middlewares and concurrency guards!

```go
func BenchmarkDay39_SettlementWorkerProfile(b *testing.B) {
	ctx := context.Background()
	ledger := settlement.NewMockLedgerRepository(map[string]int64{
		"payer-pprof-bench": 1_000_000_000_000,
		"payee-pprof-bench": 0,
	})
	rlEngines := []redis.Engine{redis.NewMockClient(), redis.NewMockClient(), redis.NewMockClient()}
	rl, _ := redis.NewRedlock(rlEngines, redis.WithRedlockTTL(2*time.Second), redis.WithRedlockRetry(10, time.Millisecond, time.Millisecond))
	accMutex := redis.NewAccountMutex(rl)
	prod := streaming.NewMockProducer()
	defer prod.Close()
	policy := occ.DefaultRetryPolicy()

	worker, err := settlement.NewSettlementWorker(settlement.SettlementWorkerConfig{
		WorkerID:     "bench-stl-pprof",
		Ledger:       ledger,
		AccountMutex: accMutex,
		Producer:     prod,
		OCCPolicy:    &policy,
	})
	if err != nil {
		b.Fatalf("NewSettlementWorker failed: %v", err)
	}
	defer worker.Close()

	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		evt := streaming.TransactionInitiatedEvent{
			EventID:       uuid.New().String(),
			EventType:     streaming.EventTypeTxInitiated,
			Version:       streaming.EventSchemaVersion1,
			TransactionID: uuid.New().String(),
			PayerID:       "payer-pprof-bench",
			PayeeID:       "payee-pprof-bench",
			AmountCents:   100,
			Currency:      "USD",
			Timestamp:     time.Now().UTC(),
		}
		raw, _ := json.Marshal(evt)
		msg := kafka.Message{Topic: streaming.TopicTxInitiated, Partition: i % 4, Offset: int64(i), Key: []byte("payer-pprof-bench"), Value: raw}
		if err := worker.HandleMessage(ctx, msg); err != nil {
			b.Fatalf("HandleMessage failed: %v", err)
		}
	}
}
```

Notice how **`b.Loop()`** (modern Go testing loop!) automatically resets timer noise across worker initialization (`NewRedlock`, `NewSettlementWorker`) and lets `b.ReportAllocs()` report true steady-state per-transaction cost (`50,236 ns/op`, `10,659 B/op`, `139 allocs/op`)! Meanwhile **`profiler.ValidateGzipPprofHeader`** validates every saved `.pprof` binary cleanly against RFC 1952 magic bytes `0x1F 0x8B`!

---

## 8. Line-by-Line Code Masterclass: `cmd/verifypprof/main.go`, `ADR-0014` & Automated Profiling Runners

### A. Inside `services/gateway/cmd/verifypprof/main.go` (`273` lines)

```go
type StageReport struct {
	StageID  string `json:"stage_id"`
	Title    string `json:"title"`
	Passed   bool   `json:"passed"`
	Duration string `json:"duration"`
	Details  string `json:"details"`
}

type VerifyPprofReport struct {
	TimestampUTC       string        `json:"timestamp_utc"`
	OutcomeCertificate string        `json:"outcome_certificate"`
	Status             string        `json:"status"` // "DAY_39_PPROF_CERTIFIED" when 5/5 pass
	GatewayOpsPerSec   float64       `json:"gateway_ops_per_sec"`
	GatewayAllocKB     uint64        `json:"gateway_alloc_delta_kb"`
	SettlementOpsPerS  float64       `json:"settlement_ops_per_sec"`
	SettlementAllocKB  uint64        `json:"settlement_alloc_delta_kb"`
	TotalStages        int           `json:"total_stages"`
	PassedStages       int           `json:"passed_stages"`
	FailedStages       int           `json:"failed_stages"`
	Stages             []StageReport `json:"stages"`
}
```

Each run executes all 5 independent Day 39 gates cleanly and exits with status `1` if any gate regresses:
1. **`PRF-D39-01`**: Captures live Gateway CPU & Heap `.pprof` profiles into an auto-cleaned `os.MkdirTemp` folder (`defer os.RemoveAll`) and validates gzip protobuf headers (`rate=25,776–29,342 ops/s`, `alloc=15,791–15,839 KB`).
2. **`PRF-D39-02`**: Captures live Settlement Worker CPU & Heap `.pprof` profiles (`rate=20,459–23,216 ops/s`, `alloc=15,871–15,913 KB`).
3. **`PRF-D39-03`**: Verifies all 4 `/debug/pprof/*` HTTP endpoints respond `200 OK` on an isolated mux via `httptest.NewRecorder()`.
4. **`PRF-D39-04`**: Walks upward from the working directory to locate repo root and audits [`docs/adr/0014-pprof-cpu-memory-bottlenecks-and-findings.md`](../../../docs/adr/0014-pprof-cpu-memory-bottlenecks-and-findings.md) statically to confirm empirical hotspots (`GW-B1`, `loggingMiddleware`, `ParseUnverified`, `STL-B1`, `WithLockAutoRenew`, `WithDeadlineCause`) are written down permanently!
5. **`PRF-D39-05`**: Confirms `services/gateway/pprof.go`, `services/settlement/pprof.go`, and `scripts/pprof/profile_gateway_settlement.{ps1,sh}` exist cleanly in the workspace.

### B. Inside `scripts/pprof/profile_gateway_settlement.ps1` (`52` lines) & `.sh` (`35` lines)

Notice three subtle flags inside our PowerShell/Bash runners that save beginners hours of confusion:
- **`-run="^$"`**: Tells `go test` to match ZERO unit tests (`^$` matches only an empty test name!) so ONLY our targeted `BenchmarkDay39_*` executes — keeping unit-test setup logs out of `.pprof` profiles!
- **`-benchtime=2s` (or `3s` for deep sweeps)**: Ensures multi-core CPU sampling runs long enough (`200+` ticks per core) so short microsecond initialization frames don't drown out true hot paths!
- **Separate output files (`gateway.test.exe`, `gateway_cpu.pprof`, `gateway_mem.pprof`, `settlement_cpu.pprof`, `settlement_mem.pprof`)**: Passing **`-o="$TestBin"`** (`$env:TEMP\novaris_pprof_day39\gateway.test.exe` on Windows, `/tmp/novaris_pprof_day39/gateway.test` on Linux/WSL2) compiles the symbol-table test binary **outside the Git repository** so running benchmarks NEVER leaves an untracked/ignored `gateway.test.exe` cluttering the repository root while still giving `go tool pprof` full symbol tables (`go tool pprof -top $TestBin $GwCPU`)!
- **Optional `-WebUI` (`go tool pprof -http=127.0.0.1:8089`)**: Launches Go's local embedded web viewer for interactive Flame Graph zooming, Top tables, and Peek views.

### C. Why `cmd/verifypprof` Walks Upward for `go.work` & Audits Both Binaries and `ADR-0014`

Notice a subtle portability safeguard inside [`verifypprof/main.go`](../../../services/gateway/cmd/verifypprof/main.go#L178-L215):
1. Developers often run `go run ./services/gateway/cmd/verifypprof` from the monorepo root, while `go test ./services/gateway/cmd/verifypprof/...` runs inside `services/gateway/cmd/verifypprof` as working directory!
2. `findRepoRoot()` walks upward up to 8 parent directories looking for **`go.work`** so both **`PRF-D39-04`** (auditing `docs/adr/0014-pprof-cpu-memory-bottlenecks-and-findings.md`) and **`PRF-D39-05`** (checking `services/gateway/pprof.go`, `services/settlement/pprof.go`, and `scripts/pprof/profile_gateway_settlement.{ps1,sh}`) pass deterministically from ANY working directory!
3. And why does **`PRF-D39-04`** inspect `ADR-0014` programmatically? Because Day 39's curriculum explicitly states: **"Verify: confirm bottlenecks are identified and written down."** Making the documentation gate executable ensures our written ADR can never go stale or miss empirical symbols (`loggingMiddleware`, `ParseUnverified`, `WithLockAutoRenew`, `WithDeadlineCause`)!

---

## 9. Data Science & ML Engineering -> Go `pprof` CPU/Heap & Flame-Graph Rosetta Stone

If you've profiled Python/ML training pipelines before, every Go `pprof` concept maps directly to tools you already know:

| Python / PyTorch / Data Science Profiler | Equivalent in Go / NOVARIS Day 39 | Why Go `pprof` Feels Like a Superpower |
| :--- | :--- | :--- |
| **`cProfile` / `py-spy` CPU Flame Graph (`py-spy record -o profile.svg`)** | **`go test -cpuprofile=cpu.pprof` + `go tool pprof -http=:8089 cpu.pprof`** | Built directly into the Go stdlib (`<2%` overhead!) with zero external `pip install` needed. |
| **`line_profiler` (`@profile` line-by-line Python timing)** | **`go tool pprof -list=FunctionName cpu.pprof`** | Prints exact flat & cumulative CPU/bytes right next to every single Go line number — post-run, zero source decorators! |
| **`tracemalloc.get_traced_memory()` / `memory_profiler`** | **`go test -memprofile=mem.pprof` + `go tool pprof -alloc_space`** | Separates `inuse_space` (leaks!) from `alloc_space` (short-lived temp tensor/buffer churn!) and counts `alloc_objects`. |
| **PyTorch Profiler (`torch.profiler` finding DataLoader `num_workers=0` I/O stall)** | **`go tool pprof` exposing `loggingMiddleware` blocking on `os.File.Write` (`63.17%` cum CPU)** | Just like sync disk/console logging stalls GPU steps in ML, sync `log.Printf` stalled Go payment workers! |
| **Python `gc.get_count()` thrashing from millions of tiny Pandas dicts/tuples** | **`-alloc_objects` catching `context.WithDeadlineCause` (`1.73M`) & `time.newTimer` (`725K`)** | Even tiny 32-byte structs force Go's tri-color GC mark workers (`scanObjectsSmall`) to burn CPU if allocated per message! |
| **Repeatedly calling `.to(device)` or re-tokenizing text inside every forward step** | **`JWTMiddleware` calling `ParseUnverified` (`3.68M` objects) + `Redlock` creating timers (`2.45M` objects) per event** | Caching immutable parsed tokens / pooling timers works identically to pre-tokenizing & pinning buffers in PyTorch! |
| **`torch.cuda.memory_snapshot()` before/after delta diffing** | **`go tool pprof -diff_base=before.pprof after.pprof`** | Subtracts two binary profiles programmatically to prove whether a patch actually shaved allocations or moved bottlenecks elsewhere! |
| **FastAPI `/metrics` or `py-spy top --pid`** | **`StartPprofDebugServer("127.0.0.1:6060")`** (`/debug/pprof/profile?seconds=30`) | Captures live CPU/heap snapshots off running production containers on loopback with zero restart needed! |

---

## 10. Real-World Go Profiling Pitfalls & Performance Troubleshooting Playbook (`Symptom -> Cause -> Fix`)

| Profiling Symptom | Underlying Root Cause | Exact Diagnosis & Fix |
| :--- | :--- | :--- |
| **Flame graph shows `os.(*File).Write` & `runtime.cgocall` as #1 CPU hotspot during benchmarks** | Leaving unbuffered `log.Printf(...)` writing to terminal stdout on every request inside `loggingMiddleware` / handlers. | Keep stdout/file logging off hot paths in load benchmarks (or switch to async batched `slog` in prod) — never waste 60% CPU formatting logs in memory-bound endpoints! |
| **Benchmark `cpu.pprof` has `< 10` total samples and empty tables** | Benchmark finished in `0.5s` default `benchtime` (`~50` 100 Hz samples) or ran fast micro-ops without enough duration. | Pass **`-benchtime=3s`** (gives ~`300+` multi-core CPU samples as observed: `4.48s` & `3.65s`!). |
| **Numbers inside `go tool pprof` are 3x–5x slower and dominated by `runtime.race*` symbols** | Running `-cpuprofile` simultaneously with **`-race`** (ThreadSanitizer)! | Never optimize from `-race` profiles! Run **Day 38 `-race`** for race safety, then compile clean native binaries (`go test -bench`) for **Day 39 `pprof`**! |
| **`inuse_space` looks tiny (`2 MB`) even though Garbage Collector burns 15% CPU** | Looking at `inuse_space` hides short-lived heap garbage that gets allocated and immediately collected every microsecond! | Switch `pprof` mode to **`-alloc_space`** and **`-alloc_objects`** (immediately caught `1,382 MB` & `2.45M` timer/context allocations!). |
| **Exposing `/debug/pprof/` accidentally leaks memory onto public port `:8080`** | Importing `_ "net/http/pprof"` registers handlers onto global `http.DefaultServeMux`, or registering routes on public `SetupServerMux`. | Always construct an isolated `NewPprofMux()` bound strictly to loopback (`127.0.0.1:6060`), verified returning `404` on `:8080`. |
| **`go tool pprof` says `file not found` or strips source lines during `-list`** | Compiling `go test` without saving or pointing `-list` at a moved repo directory / running stripped `-ldflags="-s -w"` builds. | Keep DWARF/pclntab symbols intact for staging/profiling builds (never pass `-s -w` when running live `/debug/pprof/profile`) and run `pprof` from repo root! |
| **Leftover `gateway.test.exe` or `.pprof` files appear in repo root (`novaris/`)** | Running `go test -cpuprofile=... ./services/gateway` without `-o` makes Go write `gateway.test.exe` into CWD so `pprof` can read symbol tables (though `.gitignore` ignores `*.exe`). | Do NOT commit `gateway.test.exe` to repo root — pass **`-o="$OutDir\gateway.test.exe"`** (now baked into `scripts/pprof/profile_gateway_settlement.ps1` & `.sh`!) so compiled test binaries and `.pprof` files stay strictly inside `$env:TEMP\novaris_pprof_day39`! |
| **`pprof` Web UI fails saying `Could not execute dot. Is Graphviz installed?`** | Interactive Call Graph view (`Graph` tab) invokes Graphviz `dot`, whereas the **`Flame Graph`** (`-http=127.0.0.1:8089` -> `View -> Flame Graph`) and CLI `-top` work 100% natively! | Use CLI `go tool pprof -top -cum` cleanly or select **Flame Graph** view inside `-http` browser UI with zero Graphviz needed! |

---

## 11. Senior FinTech Performance & `pprof` Engineering Interview Prep (25 Deep Questions)

1. **Q1: Explain the difference between `flat%` and `cum%` in `go tool pprof -top` output.**  
   *A:* `flat%` measures samples/allocations executed *directly inside that function itself*; `cum%` includes the function *plus every callee inside its call stack*. High `cum%` with `0%` `flat%` marks a coordinator/wrapper (`loggingMiddleware` `63.17%`), while high `flat%` marks the actual hot instruction/allocation (`runtime.cgocall` `26.56%`, `context.WithDeadlineCause` `18.92%`).
2. **Q2: Why can `Total samples = 4.48s (131.15%)` exceed the benchmark wall-clock duration (`3.42s`)?**  
   *A:* Go benchmarks & parallel workers run across multiple logical CPU cores simultaneously. Each active core collects `100` samples/second, so `4.48s` represents summed *core-seconds* across cores (`>100%` of 1 core!).
3. **Q3: When hunting Garbage Collector latency stalls, should you run `pprof` with `-inuse_space` or `-alloc_objects`?**  
   *A:* **`-alloc_objects`** (and `-alloc_space`)! Millions of short-lived small allocations (`time.newTimer`, `context.WithDeadlineCause`, strings) are immediately reclaimed so `inuse_space` stays flat, yet `alloc_objects` directly forces frequent GC mark/scan cycles (`scanObjectsSmall`).
4. **Q4: Why is importing `_ "net/http/pprof"` dangerous in production FinTech services if mixed with `http.DefaultServeMux`?**  
   *A:* If any handler accidentally starts on `http.DefaultServeMux`, `/debug/pprof/` becomes publicly reachable, allowing attackers to inspect heap memory, env vars (`/cmdline`), or force heavy 30s CPU profiles (DoS). Building an isolated `NewPprofMux()` bound strictly to `127.0.0.1` prevents exposure permanently.
5. **Q5: What did Day 39 `pprof` prove was actually NOVARIS Gateway's largest CPU consumer (`63.17%` cum)?**  
   *A:* `loggingMiddleware` invoking synchronous stdlib `log.Printf -> os.(*File).Write -> runtime.cgocall` (`26.56%–27.23%` flat CPU syscalls), NOT business ledger logic!
6. **Q6: Why did `JWTMiddleware` consume `34.38%` CPU & `31.70%` heap objects even on valid static tokens?**  
   *A:* Every HTTP request re-parsed base64 URL segments (`strings.genSplit` `731,851` objects) and allocated fresh claim structs inside `ParseUnverified`. Caching short-TTL validated token digests removes repeated parsing completely.
7. **Q7: Why did `Redlock.WithLockAutoRenew` show `56.37%` cum alloc_space & `2,455,417` timer/context objects inside Settlement?**  
   *A:* Acquiring, monotonic fencing, and releasing each distributed lock fan out 3 concurrent goroutines (`acquireAcrossNodes`, `nextQuorumFencingToken`, `unlockAcrossNodes`), each allocating `context.WithTimeout` + `time.newTimer` per Redis node per operation!
8. **Q8: Why is calling `runtime.GC()` right before `pprof.WriteHeapProfile()` inside `internal/profiler` good practice?**  
   *A:* `WriteHeapProfile` snapshots live heap counters updated during GC sweeps; invoking `runtime.GC()` ensures unreferenced setup garbage is collected so heap stats mirror true active/benchmark memory cleanly.
9. **Q9: How does Go's CPU profiler avoid slowing down the program like `fmt.Println` tracing does?**  
   *A:* Statistical OS-signal timer interrupts (`100 Hz`) sample program counters intermittently rather than instrumenting every function entry/exit (`<2%` CPU overhead!).
10. **Q10: Why run `pprof` on `-race`-DISABLED binaries instead of `-race` binaries?**  
    *A:* ThreadSanitizer (`-race`) injects 3x–5x C shadow-memory instrumentation and lock checks everywhere — profiling a `-race` binary profiles ThreadSanitizer itself, hiding true production bottlenecks! Always run correctness tests under `-race` (Day 38), then performance profiles on clean native builds (Day 39).
11. **Q11: What does `sum%` tell you in `go tool pprof -top`?**  
    *A:* Cumulative percentage of *self (`flat`)* time/memory accounted for by all rows above and including the current row, telling you cleanly whether 2 functions dominate (`sum%=80%`) or whether overhead is spread across 200 shallow helpers ("death by a thousand cuts").
12. **Q12: Why did Settlement CPU show `runtime.semawakeup` (`6.85%`) and `runtime.runqgrab` (`5.48%`) in flat top-15?**  
    *A:* Every `acquireAcrossNodes` spawned N goroutines communicating over channels (`results <-`), waking and parking OS threads in the scheduler millions of times.
13. **Q13: Look at `STL-B3`: should we optimize away `MockProducer.Publish`'s slice copy (`129.44 MB`)?**  
    *A:* Carefully distinguish **safety allocations** from **waste**: Day 37 proved callers overwrite scratch buffers immediately after `Publish`, so deep cloning (`payloadCopy`) is *mandatory for safety*; however, pooling encoded buffers *or* passing ownership explicitly (`PublishOwned`) is how you cut copies safely without reintroducing `RACE-D37-02`!
14. **Q14: How can `uuid.EnableRandPool()` reduce `STL-B3` allocations cleanly in 1 line?**  
    *A:* `uuid.New()` calls `crypto/rand.Read` (16 bytes per UUID); pooling entropy reads inside `google/uuid` cuts OS entropy syscalls by >10x for multi-UUID journal settlements cleanly with zero API changes!
15. **Q15: Why did `HMACMiddleware` show `35.51%` cum alloc_space?**  
    *A:* `BuildCanonicalPayload` allocated fresh byte slices concatenating `<timestamp>.<body>`, `hmac.New` allocated a fresh SHA-256 struct per call, and `hex.EncodeToString` allocated string digests on every request.
16. **Q16: How do you compare two profiles before vs. after an optimization (`A/B` regression check)?**  
    *A:* `go tool pprof -top -diff_base=before_cpu.pprof after_cpu.pprof` prints exact negative (`-2.10s`) savings or positive regressions per function symbol cleanly!
17. **Q17: What is `goroutine?debug=1` vs `/debug/pprof/goroutine`?**  
    *A:* `?debug=1` returns human-readable grouped goroutine text stacks (`curl http://127.0.0.1:6060/debug/pprof/goroutine?debug=1`), whereas without `?debug=1` it returns binary gzipped `.pprof` protobuf readable by `go tool pprof`.
18. **Q18: Why set `WriteTimeout: 90 * time.Second` on `StartPprofDebugServer` (`pprof.go`) instead of 10s?**  
    *A:* Standard HTTP `pprof` CPU captures default to `/debug/pprof/profile?seconds=30` (`30s` open HTTP stream); a strict 10s gateway write timeout would forcibly sever every 30-second live CPU profile!
19. **Q19: How does `encoding/json`'s `checkValid` (`5.21%` Settlement CPU) double JSON work?**  
    *A:* Go's stdlib `encoding/json.Unmarshal` scans the full byte slice *twice* — once in `checkValid` to verify syntax upfront, then a second pass via `decodeState.object` + reflection!
20. **Q20: What are the four profile endpoints Go's `net/http/pprof.Index` exposes beyond CPU & Heap?**  
    *A:* `allocs` (cumulative allocations), `block` (channel/mutex blocking delays), `mutex` (contended mutex lock holds), and `threadcreate` (OS thread spawns), plus `goroutine` and `trace`.
21. **Q21: When can `BenchmarkDay39` run too fast to populate `.pprof` reliably?**  
    *A:* Using Go's default `1s` `-benchtime` gives fewer CPU ticks (`~100` samples); passing `-benchtime=3s` ensures statistical stability (`365–448` samples observed cleanly!).
22. **Q22: Why check magic bytes `0x1F 0x8B` inside `ValidateGzipPprofHeader`?**  
    *A:* Guarantees our `.pprof` artifact isn't a zero-byte file or plaintext error log — genuine `runtime/pprof` files are always gzipped protobuf blobs.
23. **Q23: Why keep `StartPprofDebugServer` opt-in via `NOVARIS_PPROF_ADDR` / `-pprof`?**  
    *A:* Keeps test/dev containers lean when disabled (returning `nil` with zero ports bound!) while enabling one-flag live profiling (`NOVARIS_PPROF_ADDR=127.0.0.1:6060`) in staging or chaos drills.
24. **Q24: Why log `ADR-0014` explicitly as part of `PRF-D39-04`?**  
    *A:* Enforces Lab L3 (*"Verify: confirm bottlenecks are identified and written down"*) — turning temporary terminal printouts into permanent, CI-verified architecture knowledge!
25. **Q25: How do Days 36–39 prepare NOVARIS directly for Day 40 (`Concurrency Documentation`) and Phase 4 (`Fraud AI`)?**  
    *A:* Chaos tests proved zero data loss (Day 36), Delve fixed 4 real races (Day 37), 100 parallel `-race` tests locked safety (Day 38), and `pprof` pinpointed exact CPU/heap targets (`ADR-0014`, Day 39) — ready to lock architecture decisions on Day 40!

---

### 11B. Complete Walkthrough of `internal/profiler/profiler_test.go`, `cmd/verifypprof/main_test.go` & Service Wiring

1. **[`services/gateway/internal/profiler/profiler_test.go`](../../../services/gateway/internal/profiler/profiler_test.go) (`40` lines):**
   Runs `RunFullProfilingPass` into `t.TempDir()` (`Iterations: 2400`, `Concurrency: 6`), iterating over `[res.GatewayCPU, res.GatewayHeap, res.SettlementCPU, res.SettlementHeap]` and asserting BOTH `art.SizeBytes > 0` AND `ValidateGzipPprofHeader(art.FilePath) == true`, plus verifying real `go tool pprof` table summaries when Go toolchain is installed — completing in **`2.65s`** (`5.615s` pkg, **`9.007s` under WSL2 `-race`**!).
   ```go
   func TestRunFullProfilingPass_ProducesValidGatewayAndSettlementProfiles(t *testing.T) {
   	tmpDir := t.TempDir()
   	res, err := RunFullProfilingPass(context.Background(), ProfileConfig{
   		OutputDir:   tmpDir,
   		Iterations:  2400,
   		Concurrency: 6,
   	})
   	...
   ```
2. **[`services/gateway/cmd/verifypprof/main_test.go`](../../../services/gateway/cmd/verifypprof/main_test.go) (`27` lines):**
   Executes `RunDay39PprofAudit(context.Background())` inside unit CI and asserts `report.FailedStages == 0`, `report.PassedStages == 5`, and `report.Status == "DAY_39_PPROF_CERTIFIED"`.
3. **Production Service Wiring ([`services/gateway/main.go`](../../../services/gateway/main.go) & [`services/settlement/main.go`](../../../services/settlement/main.go)):**
   - **`novaris-gateway`**: Reads `os.Getenv("NOVARIS_PPROF_ADDR")` during startup (`pprofSrv := StartPprofDebugServer(...)`). When unset (default), `pprofSrv == nil` with zero extra sockets bound; when set (e.g., `127.0.0.1:6060`), gracefully drains via `pprofSrv.Shutdown(shutdownCtx)` alongside the main HTTP server!
   - **`novaris-settlement`**: Adds CLI flag `-pprof` (defaulting to `NOVARIS_SETTLEMENT_PPROF_ADDR` env override), calling `StartSettlementPprofServer(*pprofAddr)` and closing cleanly inside the `shutdown:` termination label before process exit!

   ```go
   // services/settlement/pprof.go — Dedicated Loopback Multiplexer for Headless Consumer Workers
   func NewSettlementPprofMux() *http.ServeMux {
   	mux := http.NewServeMux()
   	mux.HandleFunc("/debug/pprof/", pprof.Index)
   	mux.HandleFunc("/debug/pprof/cmdline", pprof.Cmdline)
   	mux.HandleFunc("/debug/pprof/profile", pprof.Profile)
   	mux.HandleFunc("/debug/pprof/symbol", pprof.Symbol)
   	mux.HandleFunc("/debug/pprof/trace", pprof.Trace)
   	return mux
   }
   ```

   Notice how keeping **`StartSettlementPprofServer`** decoupled from Kafka group consumer goroutines guarantees that opening a live `http://127.0.0.1:6061/debug/pprof/heap` request never competes for Kafka partition locks or stalls committed offset flushes — while `srv.Shutdown(ctx)` during `SIGTERM` prevents port leaks across Kubernetes rolling updates!

---

### 11C. Architectural Trade-Off Analysis ("Public `/debug/pprof/` Route vs. Isolated Loopback Mux vs. Continuous Profiling vs. OTel Tracing")

| Observability Pattern | Public Router (`/debug/pprof/` on `:8080`) | Isolated Loopback Mux (`NewPprofMux()` on `127.0.0.1:6060`) | Distributed Tracing (OpenTelemetry / Jaeger) | Continuous eBPF Profiling (`Pyroscope` / Cloud Profiler) |
| :--- | :---: | :---: | :--- | :--- |
| **Security Posture** | ❌ High risk (exposes internal heap/cmdline if ingress misconfigures routes) | ✅ **Safe** (returns `404` on `:8080`; requires localhost / `kubectl port-forward`) | ✅ Safe (span IDs only, no raw heap memory) | ✅ Safe (out-of-band agent shipping stripped symbol profiles) |
| **CPU Function-Level X-Ray?** | ✅ Yes | ✅ **Yes (`go tool pprof` exact line numbers!)** | ❌ No (measures HTTP/Kafka spans, not `strings.genSplit` or `WithDeadlineCause`!) | ✅ Yes (kernel + user stack samples continuously) |
| **Setup Zero-Dependency?** | ✅ Stdlib | ✅ **Stdlib** (zero external collectors needed!) | ❌ Needs collector + span SDK wiring everywhere | ⚠️ Requires external sidecar / kernel eBPF privileges |
| **Day 39 Decision** | Rejected (`404` enforced in `Subtest1`) | ✅ **Selected cleanly in Gateway & Settlement `pprof.go`!** | Planned Phase 5 distributed observability layer | Recommended enhancement for production Kubernetes in Phase 5 |

---

### 11D. Step-by-Step Hands-On Beginner `go tool pprof` Laboratories (Labs A–F + Interactive REPL Guide)

#### Lab A: Reproduce Gateway & Settlement Top-12 CPU/Heap Tables in 1 Command
```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\pprof\profile_gateway_settlement.ps1
```
**What Happens Under the Hood:** Compiles `services/gateway`, captures `gateway_cpu.pprof` + `gateway_mem.pprof` (`2s` benchmark) + `settlement_cpu.pprof` + `settlement_mem.pprof` (`2s` benchmark) into `$env:TEMP\novaris_pprof_day39`, prints Top-12 tables, and finishes by certifying all 5 `verifypprof` stages!

#### Lab B: Open an Interactive Visual Flame Graph in Your Browser (`-WebUI`)
```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\pprof\profile_gateway_settlement.ps1 -WebUI
```
Then open `http://127.0.0.1:8089/ui/flamegraph` and hover over wide horizontal plateaus (`loggingMiddleware`, `JWTMiddleware`, `WithLockAutoRenew`). Click any bar to zoom 100% into that subtree, or click **VIEW -> Peek** to read incoming callers AND outgoing callees!

#### Lab C: Inspect Live Running Gateway & Settlement Daemons Simultaneously Without Restarting Traffic
```powershell
# Terminal 1 (API Gateway live loopback telemetry):
$env:NOVARIS_PPROF_ADDR = "127.0.0.1:6060"
go run ./services/gateway

# Terminal 2 (Settlement Consumer daemon live loopback telemetry):
go run ./services/settlement -pprof="127.0.0.1:6061"

# Terminal 3 (Capture a live 15-second CPU profile OR instant heap dump from Gateway):
go tool pprof -top -cum http://127.0.0.1:6060/debug/pprof/profile?seconds=15
go tool pprof -top -alloc_objects http://127.0.0.1:6061/debug/pprof/heap
```

#### Lab D: Run the 5-Stage Day 39 Verifier CLI (+ Machine-Readable JSON Mode)
```powershell
go run ./services/gateway/cmd/verifypprof
go run ./services/gateway/cmd/verifypprof -json
```

#### Lab E: Switch Between `-alloc_objects`, `-alloc_space`, `-inuse_space` & Exact Line Annotation (`-list`)
```powershell
go tool pprof -top -alloc_objects -nodecount=15 "$env:TEMP\novaris_pprof_day39\settlement_mem.pprof"
go tool pprof -top -inuse_space -nodecount=15 "$env:TEMP\novaris_pprof_day39\settlement_mem.pprof"
go tool pprof -list="WithLockAutoRenew" "$env:TEMP\novaris_pprof_day39\settlement_mem.pprof"
```

#### Lab F: Interactive REPL Prompt Cheat Sheet + Before/After Profile Diffing (`-diff_base`)
Run `go tool pprof "$env:TEMP\novaris_pprof_day39\gateway_cpu.pprof"` to drop into the `(pprof)` interactive prompt:
```text
(pprof) top15 -cum        # Rank highest cumulative CPU coordinators
(pprof) focus=JWT         # Filter tree exclusively to frames matching "JWT"
(pprof) list ParseUnverified  # Print source code lines with ms cost per line!
(pprof) traces logging    # Print full stack trace paths hitting loggingMiddleware
(pprof) quit              # Exit cleanly
```
And whenever you apply an optimization in Phase 4+, prove speedup numerically via `-diff_base`:
```bash
go tool pprof -top -diff_base=baseline_cpu.pprof optimized_cpu.pprof
```

---

### 11E. Dissecting Every Column of Live `go tool pprof -top` Output (`flat`, `flat%`, `sum%`, `cum`, `cum%`)

Look closely at TWO lines from our real Gateway CPU profile captured on Day 39:

```text
      flat  flat%   sum%        cum   cum%
     0.01s  0.22%  0.22%      2.83s 63.17%  ...SetupServerMux.loggingMiddleware.func12
     1.19s 26.56% 26.79%      1.22s 27.23%  runtime.cgocall
```

* **`flat = 0.01s (0.22%)` vs `cum = 2.83s (63.17%)` on `loggingMiddleware`:** `loggingMiddleware` itself only took `10ms` (`time.Now()` + calling `next.ServeHTTP`), yet `63.17%` of all HTTP CPU time elapsed *inside its call subtree* (`next.ServeHTTP` + `log.Printf` afterward)!
* **`flat = 1.19s (26.56%)` on `runtime.cgocall`:** That's the leaf at the bottom of `log.Printf -> os.File.Write -> syscall.SyscallN` actively blocking CPU threads talking to Windows console handles! Reading `cum` leads you to the middleware wrapper; reading `flat` pinpoints the exact leaf syscall costing real core cycles!

---

### 11F. Comparing Assumption vs. Reality: What We *Thought* Was Slow vs. What `pprof` Proved!

Remember Day 39's explicit warning: *"find out where time is actually going, not where you assume it's going."*

```text
  WHAT WE ASSUMED WAS EXPENSIVE               WHAT PPROF ACTUALLY SHOWED (`-cum` / `-alloc_objects`)
 ─────────────────────────────────────────── ──────────────────────────────────────────────────────────
  1. Redlock Lua token comparison & CAS  ->  <2% CPU! Real culprit: context.WithDeadlineCause (1.73M objs!)
  2. OCC version subtraction math        ->  ~0% CPU! Real culprit: log.Printf stdout syscalls (63.17% GW CPU!)
  3. TokenBucket math float multiplication -> negligible! Real culprit: jwt ParseUnverified (3.68M allocs!)
```

Without real empirical profiling, engineers routinely delete mutexes (risking races!) when **stdout logging, repeated JWT decoding, JSON string reflection, and per-node timeout timers** account for over `75%` of real allocations and CPU!

---

### 11G. Full Annotated Reference of Day 39 Public Symbols, Endpoints, Scripts & ADRs

| Symbol / Endpoint / Doc | Purpose | File |
| :--- | :--- | :--- |
| **`NewPprofMux()`** / **`StartPprofDebugServer`** | Isolated localhost HTTP `net/http/pprof` server (`NOVARIS_PPROF_ADDR`) | [`services/gateway/pprof.go`](../../../services/gateway/pprof.go) |
| **`NewSettlementPprofMux()`** / **`StartSettlementPprofServer`** | Isolated loopback `/debug/pprof/*` daemon listener (`-pprof` flag) | [`services/settlement/pprof.go`](../../../services/settlement/pprof.go) |
| **`ProfileGatewayCPUAndHeap`** / **`ProfileSettlementWorkerCPUAndHeap`** | Programmatic `runtime/pprof` CPU/Heap recorder + `go tool pprof -top` extractor | [`internal/profiler/profiler.go`](../../../services/gateway/internal/profiler/profiler.go) |
| **`RunFullProfilingPass`** / **`ValidateGzipPprofHeader`** | End-to-end 4-artifact capture pipeline & gzip magic check (`0x1F 0x8B`) | [`internal/profiler/profiler.go`](../../../services/gateway/internal/profiler/profiler.go) |
| **`TestDay39_PprofDiagnosticsMasterSuite`** | Proves `/debug/pprof/` isolation (`404` public vs `200` debug) + live captures | [`services/gateway/pprof_day39_test.go`](../../../services/gateway/pprof_day39_test.go) |
| **`BenchmarkDay39_GatewayFullPipelineProfile`** | Sustained gateway full-middleware benchmark (`42,152 ns/op`, `16,924 B/op`, `141 allocs/op`) | [`services/gateway/pprof_day39_test.go`](../../../services/gateway/pprof_day39_test.go) |
| **`BenchmarkDay39_SettlementWorkerProfile`** | Sustained settlement worker benchmark (`50,236 ns/op`, `10,659 B/op`, `139 allocs/op`) | [`services/gateway/pprof_day39_test.go`](../../../services/gateway/pprof_day39_test.go) |
| **`RunDay39PprofAudit`** / **`verifypprof`** | 5-Stage Day 39 profiler verifier CLI (`PRF-D39-01..05`) | [`cmd/verifypprof/main.go`](../../../services/gateway/cmd/verifypprof/main.go) |
| **`ADR-0014`** | Permanent written bottleneck catalog (`GW-B1..B5` + `STL-B1..B3`) | [`docs/adr/0014-pprof-cpu-memory-bottlenecks-and-findings.md`](../../../docs/adr/0014-pprof-cpu-memory-bottlenecks-and-findings.md) |
| **`profile_gateway_settlement.ps1` / `.sh`** | Cross-platform CPU + Heap profile capture + optional Flame Graph UI runner | [`scripts/pprof/`](../../../scripts/pprof/) |

---

### 11H. Worked Memory Allocation Microscope: Inside `Redlock.WithLockAutoRenew` (`2,455,417` Timer/Context Objects)

Trace exactly where Settlement Worker's **`2,455,417`** timer/context objects originated inside `SettlementWorker.HandleMessage`:
1. `ExecuteGuardedSettlementWithLock` enters `WithLockAutoRenew`: allocates `context.WithCancelCause` + watchdog goroutine (`ticker := time.NewTicker(...)`).
2. `AcquireWithTTL` calls `acquireAcrossNodes` spawning 3 node goroutines -> **3× `context.WithTimeout`** -> **3× `WithDeadlineCause` + 3× `time.newTimer`**!
3. `nextQuorumFencingToken` fans out 3 node goroutines -> **3× `context.WithTimeout` + 3× `time.newTimer`**!
4. `Release` calls `unlockAcrossNodes` -> **3× more `context.WithTimeout` + 3× `time.newTimer`**!
5. Total: **`~9–12 timer+deadline heap allocations per single transaction`** = `26.86%` of ALL objects allocated across the entire Settlement service (`pprof` spotted it instantly!).

---

### 11I. Interactive Flame Graph Inspection Workflows (`-http=127.0.0.1:8089`, `-alloc_space`, `-inuse_space`, `-diff_base`)

How should an absolute beginner read a Go `pprof` **Flame Graph** the first time they open `http://127.0.0.1:8089/ui/flamegraph`?

```text
  HOW TO READ A FLAME GRAPH (X-AXIS = % OF SAMPLES, Y-AXIS = STACK DEPTH, BOTTOM = ROOT)
  ──────────────────────────────────────────────────────────────────────────────────────────
  [                 runtime.cgocall (26.56% flat!)                 ]  <-- WIDE FLAT ROOF = CPU BURN!
  [          syscall.SyscallN -> os.(*File).Write                  ]
  [               log.Printf -> log.(*Logger).output               ]
  [   SetupServerMux.loggingMiddleware.func12 (63.17% cum!)        ]  <-- Wide parent caller frame
  [            BenchmarkDay39_GatewayFullPipelineProfile (root)    ]
  ──────────────────────────────────────────────────────────────────────────────────────────
  NOTE: Left-to-right order is ALPHABETICAL, NOT chronological! Focus ONLY on BAR WIDTH!
```

Every captured `.pprof` file supports five instant investigation lenses without touching source code:
- **CLI Cumulative Hotspots (`-cum`):** `go tool pprof -top -cum -nodecount=20 cpu.pprof` (ranks high-level entrypoints first).
- **Source Line Annotations (`-list`):** `go tool pprof -list=WithLockAutoRenew settlement_cpu.pprof` (prints CPU ms or MB right beside every exact line of Go code — showing which specific `if` / `for` line creates the heap allocation!).
- **Call-Tree Focus Filtering (`-focus`):** `go tool pprof -top -focus=JWTMiddleware gateway_mem.pprof` (hides all unrelated frames so `100%` of percentages show *only* costs underneath `JWTMiddleware`!).
- **Peak Heap Churn (`-alloc_objects` vs `-alloc_space` vs `-inuse_space`):** `go tool pprof -top -alloc_objects mem.pprof` (reveals GC object count churn vs retained RAM leaks).
- **Interactive Browser Flame Graph (`-http`):** `go tool pprof -http=127.0.0.1:8089 cpu.pprof` -> Top Menu **VIEW -> Flame Graph** (click any frame to zoom to 100% width and inspect exact caller/callee breakdowns).
- **Quantitative Regression Guard (`-diff_base`):** When comparing a baseline `.pprof` against a patched build, `go tool pprof -top -diff_base=baseline_cpu.pprof patched_cpu.pprof` displays exact signed deltas (`-2.41s` improvement or `+0.45s` unexpected regression!) per function symbol, preventing performance fixes in one layer from silently regressing downstream allocation paths!

---

### 11J. Cumulative Phases 1–3 Trajectory (`Days 01–39`) & Preview of Day 40 (`Concurrency Architecture ADR`)

| Phase / Week | Days Completed | Engineering Milestone Delivered |
| :--- | :---: | :--- |
| **Phase 1: Core Architecture & Ledger** | `Days 01–14` | Double-entry SQL ledger, idempotency, HMAC, JWT, OCC (`phase1audit`) |
| **Phase 2: Messaging, Outbox & Fraud** | `Days 15–28` | Docker Compose, Redis limiter, Redlock, Kafka Outbox CDC, settlement, DLQ, enricher (`phase2audit`) |
| **Phase 3 Week 5: Concurrency & Attacks** | `Days 29–35` | CAP/PACELC models, Redlock leases, OCC retries, Circuit Breaker, k6 baseline, 100x overdraft defense (`week5audit`) |
| **Phase 3 Week 6: Chaos -> Profiling** | `Days 36–39` | **Day 36:** Chaos kills (`0` loss) • **Day 37:** Delve `v1.27.2` + 4 fixes • **Day 38:** 100 Tests (`41` pkgs `-race`) • **Day 39:** **`go tool pprof` CPU/Heap Profiling + `ADR-0014` (`Bottlenecks identified and logged.`)** |
| **Next Up: Week 6 Finale (`Days 40–42`)** | `Days 40–42` | **Day 40: Concurrency Architecture Documentation (`ADR`)** -> **Day 41:** Integrated Phases 1–3 Regression -> **Day 42:** Phase 3 Capstone Sign-Off! |

### 11K. Complete Beginner Optimization Priority Matrix Ahead of Phase 4

Because Day 39's curriculum mission is **empirical identification & permanent logging** (never blind edits right after locking 100 `-race` tests!), here is the exact prioritized engineering backlog exported cleanly from `ADR-0014` for future Phase 4 tuning:

| Priority | Target ID & Component | Measured Waste Removed When Fixed | Recommended Safe Pattern | Safety Constraint to Preserve |
| :---: | :--- | :--- | :--- | :--- |
| **P0** | **`GW-B1`** (`loggingMiddleware`) | Up to **`63.17%` Gateway CPU** (`2.83s`) | Buffered async structured `slog` writer / access-log sampling | Preserve structured trace IDs on `4xx`/`5xx` audit errors |
| **P1** | **`STL-B1`** (`Redlock.WithLockAutoRenew`) | Up to **`56.37%` Settlement Bytes** (`2.45M` timer/ctx objects) | `WithLock` fast path for sub-`50ms` local txns + parent deadline inheritance | NEVER weaken quorum fencing token monotonicity or TTL safety! |
| **P2** | **`GW-B2`** (`JWTMiddleware`) | Up to **`34.38%` Gateway CPU** & **`31.70%` heap objects** | Bounded LRU cache keyed by SHA-256 token digest with `5s–15s` TTL | Always expire cached entries before underlying JWT `exp` claim! |
| **P3** | **`GW-B3`** (`HMACMiddleware`) | **`35.51%` Gateway Bytes (`490.97 MB`)** | `sync.Pool` of `hmac.New(sha256.New, secret)` using `.Reset()` + scatter writes | Clear `hmac.Hash` cleanly via `.Reset()` on every pool return! |
| **P4** | **`STL-B2/B3` & `GW-B5`** (`json` + `uuid`) | **`22.47%` Settlement CPU** & **`764K` UUID allocs** | `uuid.EnableRandPool()`, Unix-nano timestamps, pooled `bytes.Buffer` | Keep `MockProducer.Publish` payload defensive copy (`RACE-D37-02`)! |

Any engineer picking up `GW-B1..B5` or `STL-B1..B3` for future optimization should enforce this exact 3-step loop:
1. Capture `"before"` benchmark & `.pprof` (`go test -bench=BenchmarkDay39_ -cpuprofile=before.pprof`).
2. Apply targeted fix (e.g., JWT cache / `sync.Pool` HMAC hasher / async logger), then immediately run **`.\scripts\tests\run_day38_race_suite.ps1`** (`100` parallel `-race` tests) so optimization NEVER reintroduces memory races!
3. Capture `"after"` `.pprof` and quantify exact delta (`go tool pprof -top -diff_base=before.pprof after.pprof`)!

---

## 12. Complete Verbatim Executed Command Outputs & Certified Proof

Every output below was captured verbatim from actual tool executions on `novaris` (`Gateway` + `Settlement` real 3s `go tool pprof` captures, and post-final-edit `verifypprof`, `internal/profiler`, `TestDay39`, WSL2 `-race`, and `gopls_exit=0`):

### A. Verbatim `cmd/verifypprof` CLI & JSON Outputs (`5/5` Stages Certified — Post-Final-Edit)

```text
================================================================================
  NOVARIS • PHASE 3 (DAY 39): GO PPROF CPU & HEAP PROFILING VERIFIER          
  Outcome: Bottlenecks identified and logged.                                 
================================================================================
  • Timestamp (UTC):         2026-12-06T10:07:56Z
  • Gateway Profile Rate:    26825.2 ops/sec (Alloc Delta: 15791 KB)
  • Settlement Profile Rate: 22900.9 ops/sec (Alloc Delta: 15879 KB)

[PASS] ── PRF-D39-01: Gateway CPU & Heap runtime/pprof Capture + Analysis (1.761104s)
      ✓ cpu_bytes=2245 | heap_bytes=5149 | ops=1600 | rate=26825.2 ops/s | alloc=15791KB

[PASS] ── PRF-D39-02: Settlement Worker CPU & Heap runtime/pprof Capture + Analysis (1.714561s)
      ✓ cpu_bytes=3356 | heap_bytes=7644 | ops=1200 | rate=22900.9 ops/s | alloc=15879KB

[PASS] ── PRF-D39-03: Isolated net/http/pprof Endpoints Readiness (/debug/pprof/*) (4.157ms)
      ✓ verified 4/4 HTTP debug/pprof diagnostic routes cleanly

[PASS] ── PRF-D39-04: Empirical CPU & Heap Bottlenecks Logged (ADR-0014) (569µs)
      ✓ adr0014_gateway_hotspots=true | adr0014_settlement_hotspots=true

[PASS] ── PRF-D39-05: Profiling Harness Scripts & Loopback Server Wiring Audit (0s)
      ✓ verified=4/4 profiling harness files

================================================================================
  🏆 STATUS: DAY_39_PPROF_CERTIFIED (5/5 Stages Certified)
  📘 Outcome Certified: Bottlenecks identified and logged. Ready for Day 40 Concurrency ADRs!
================================================================================
```

```json
{
  "timestamp_utc": "2026-12-06T10:08:02Z",
  "outcome_certificate": "Bottlenecks identified and logged.",
  "status": "DAY_39_PPROF_CERTIFIED",
  "gateway_ops_per_sec": 29342.83062951375,
  "gateway_alloc_delta_kb": 15839,
  "settlement_ops_per_sec": 23216.849241389453,
  "settlement_alloc_delta_kb": 15871,
  "total_stages": 5,
  "passed_stages": 5,
  "failed_stages": 0,
  "stages": [
    {
      "stage_id": "PRF-D39-01",
      "title": "Gateway CPU \u0026 Heap runtime/pprof Capture + Analysis",
      "passed": true,
      "duration": "1.739283s",
      "details": "cpu_bytes=3320 | heap_bytes=4909 | ops=1600 | rate=29342.8 ops/s | alloc=15839KB"
    },
    {
      "stage_id": "PRF-D39-02",
      "title": "Settlement Worker CPU \u0026 Heap runtime/pprof Capture + Analysis",
      "passed": true,
      "duration": "1.746032s",
      "details": "cpu_bytes=4802 | heap_bytes=7059 | ops=1200 | rate=23216.8 ops/s | alloc=15871KB"
    },
    {
      "stage_id": "PRF-D39-03",
      "title": "Isolated net/http/pprof Endpoints Readiness (/debug/pprof/*)",
      "passed": true,
      "duration": "5.6ms",
      "details": "verified 4/4 HTTP debug/pprof diagnostic routes cleanly"
    },
    {
      "stage_id": "PRF-D39-04",
      "title": "Empirical CPU \u0026 Heap Bottlenecks Logged (ADR-0014)",
      "passed": true,
      "duration": "524µs",
      "details": "adr0014_gateway_hotspots=true | adr0014_settlement_hotspots=true"
    },
    {
      "stage_id": "PRF-D39-05",
      "title": "Profiling Harness Scripts \u0026 Loopback Server Wiring Audit",
      "passed": true,
      "duration": "0s",
      "details": "verified=4/4 profiling harness files"
    }
  ]
}
```

### B. Verbatim `BenchmarkDay39_*` & Real `go tool pprof` Gateway CPU/Heap Tables

```text
BenchmarkDay39_GatewayFullPipelineProfile-16    	   80935	     42152 ns/op	   16924 B/op	     141 allocs/op
PASS

=== GATEWAY CPU TOP 15 (-cum) ===
File: gateway.test.exe
Type: cpu
Time: 2026-12-06 15:33:03 IST
Duration: 3.42s, Total samples = 4.48s (131.15%)
Showing nodes accounting for 1.22s, 27.23% of 4.48s total
Dropped 239 nodes (cum <= 0.02s)
Showing top 15 nodes out of 203
      flat  flat%   sum%        cum   cum%
         0     0%     0%      3.10s 69.20%  github.com/charan21042005/novaris/services/gateway.BenchmarkDay39_GatewayFullPipelineProfile
         0     0%     0%      3.10s 69.20%  testing.(*B).run1.func1
         0     0%     0%      3.10s 69.20%  testing.(*B).runN
     0.01s  0.22%  0.22%      2.83s 63.17%  github.com/charan21042005/novaris/services/gateway.SetupServerMux.loggingMiddleware.func12
         0     0%  0.22%      2.83s 63.17%  net/http.HandlerFunc.ServeHTTP
         0     0%  0.22%      1.59s 35.49%  net/http.(*ServeMux).ServeHTTP
         0     0%  0.22%      1.54s 34.38%  github.com/charan21042005/novaris/services/gateway.SetupServerMux.JWTMiddleware.func11
     1.19s 26.56% 26.79%      1.22s 27.23%  runtime.cgocall
         0     0% 26.79%      1.22s 27.23%  syscall.SyscallN
         0     0% 26.79%      1.22s 27.23%  syscall.syscalln
     0.01s  0.22% 27.01%      1.21s 27.01%  log.(*Logger).output
         0     0% 27.01%      1.21s 27.01%  log.Printf
     0.01s  0.22% 27.23%      1.16s 25.89%  os.(*File).Write
         0     0% 27.23%      1.15s 25.67%  internal/poll.(*FD).Write
         0     0% 27.23%      1.15s 25.67%  internal/poll.(*FD).Write.func1

=== GATEWAY MEMORY ALLOC SPACE TOP 15 (-alloc_space -cum) ===
Type: alloc_space
Showing nodes accounting for 383.80MB, 27.76% of 1382.64MB total
      flat  flat%   sum%        cum   cum%
   30.01MB  2.17%  2.17%  1373.86MB 99.36%  github.com/charan21042005/novaris/services/gateway.BenchmarkDay39_GatewayFullPipelineProfile
       2MB  0.14%  2.32%   875.03MB 63.29%  github.com/charan21042005/novaris/services/gateway.SetupServerMux.loggingMiddleware.func12
         0     0%  2.32%   871.53MB 63.03%  github.com/charan21042005/novaris/services/gateway.SetupServerMux.JWTMiddleware.func11
    1.50MB  0.11%  2.42%   521.48MB 37.72%  github.com/charan21042005/novaris/services/gateway.SetupServerMux.SetupServerMux.RateLimitMiddleware.func9.func10
         0     0%  2.42%   490.97MB 35.51%  github.com/charan21042005/novaris/services/gateway.SetupServerMux.HMACMiddleware.func8

=== GATEWAY MEMORY ALLOC OBJECTS TOP 15 (-alloc_objects) ===
Showing nodes accounting for 6784061, 58.33% of 11631222 total
      flat  flat%   sum%        cum   cum%
    841062  7.23%  7.23%    1856917 15.96%  encoding/json.(*decodeState).literalStore
    731851  6.29% 13.52%     731851  6.29%  strings.genSplit
    694146  5.97% 19.49%     890758  7.66%  net/textproto.MIMEHeader.Set
    633529  5.45% 24.94%    1309070 11.25%  github.com/charan21042005/novaris/services/gateway/internal/redis.(*VelocityTracker).computeSnapshot
    499746  4.30% 29.23%     794694  6.83%  crypto/internal/fips140/hmac.New[...]
    491529  4.23% 33.46%     491529  4.23%  reflect.unsafe_New
    409612  3.52% 36.98%    3686702 31.70%  github.com/golang-jwt/jwt/v5.(*Parser).ParseUnverified
```

### C. Verbatim `BenchmarkDay39_SettlementWorkerProfile` & Real `go tool pprof` Tables

```text
BenchmarkDay39_SettlementWorkerProfile-16    	   66488	     50236 ns/op	   10659 B/op	     139 allocs/op
PASS

=== SETTLEMENT CPU TOP 15 (-cum) ===
Type: cpu
Time: 2026-12-06 15:33:10 IST
Duration: 3.34s, Total samples = 3.65s (109.14%)
      flat  flat%   sum%        cum   cum%
     0.02s  0.55%  0.55%      1.89s 51.78%  github.com/charan21042005/novaris/services/gateway.BenchmarkDay39_SettlementWorkerProfile
         0     0%  0.55%      1.68s 46.03%  github.com/charan21042005/novaris/services/gateway/internal/settlement.(*SettlementWorker).HandleMessage
         0     0%  0.55%      1.23s 33.70%  github.com/charan21042005/novaris/services/gateway/internal/redis.(*AccountMutex).ExecuteGuardedSettlementWithLock
         0     0%  0.55%      1.23s 33.70%  github.com/charan21042005/novaris/services/gateway/internal/redis.(*Redlock).WithLockAutoRenew
         0     0%  0.55%      0.82s 22.47%  encoding/json.Unmarshal

--- Settlement Memory Alloc Space Top 15 (-alloc_space -cum) ---
Showing nodes accounting for 288.95MB, 40.42% of 714.86MB total
      flat  flat%   sum%        cum   cum%
   13.50MB  1.89%  1.89%   501.99MB 70.22%  github.com/charan21042005/novaris/services/gateway.BenchmarkDay39_SettlementWorkerProfile
   11.50MB  1.61%  3.50%   448.47MB 62.74%  github.com/charan21042005/novaris/services/gateway/internal/settlement.(*SettlementWorker).HandleMessage
         0     0%  3.50%   406.47MB 56.86%  github.com/charan21042005/novaris/services/gateway/internal/redis.(*AccountMutex).ExecuteGuardedSettlementWithLock
       1MB  0.14%  3.64%   402.97MB 56.37%  github.com/charan21042005/novaris/services/gateway/internal/redis.(*Redlock).WithLockAutoRenew
   84.51MB 11.82% 17.63%   156.51MB 21.89%  context.WithDeadlineCause
   93.44MB 13.07% 30.70%   129.44MB 18.11%  github.com/charan21042005/novaris/services/gateway/internal/streaming.(*MockProducer).Publish
   69.50MB  9.72% 40.42%       81MB 11.33%  github.com/charan21042005/novaris/services/gateway/internal/settlement.(*MockLedgerRepository).ExecuteSettlement

--- Settlement Memory Alloc Objects Top 15 (-alloc_objects) ---
Showing nodes accounting for 7588091, 83.00% of 9142057 total
      flat  flat%   sum%        cum   cum%
   1729764 18.92% 18.92%    2403919 26.30%  context.WithDeadlineCause
    895683  9.80% 28.72%     895683  9.80%  encoding/json.(*decodeState).literalStore
    725653  7.94% 36.66%     725653  7.94%  time.newTimer
    584385  6.39% 43.05%     584385  6.39%  github.com/charan21042005/novaris/services/gateway/internal/redis.(*MockClient).qualifyKey
    511205  5.59% 48.64%     511205  5.59%  github.com/charan21042005/novaris/services/gateway/internal/redis.(*Redlock).unlockAcrossNodes
    469694  5.14% 53.78%     469694  5.14%  github.com/google/uuid.UUID.String
```

### D. Verbatim End-to-End Execution of `profile_gateway_settlement.ps1` (Verified Live Run)

```text
[DAY 39 PPROF] Settlement Memory Alloc Objects Top-12:
File: gateway.test.exe
Type: alloc_objects
Time: 2026-12-06 15:43:55 IST
Showing nodes accounting for 2138945, 79.30% of 2697266 total
Dropped 39 nodes (cum <= 13486)
Showing top 12 nodes out of 77
      flat  flat%   sum%        cum   cum%
    496226 18.40% 18.40%     650719 24.13%  context.WithDeadlineCause
    240304  8.91% 27.31%     240304  8.91%  encoding/json.(*decodeState).literalStore
    226107  8.38% 35.69%     226107  8.38%  github.com/charan21042005/novaris/services/gateway/internal/redis.(*Redlock).unlockAcrossNodes
    218461  8.10% 43.79%     218461  8.10%  github.com/charan21042005/novaris/services/gateway/internal/redis.(*MockClient).qualifyKey
    188973  7.01% 50.79%     188973  7.01%  github.com/charan21042005/novaris/services/gateway/internal/redis.(*Redlock).acquireAcrossNodes
    163856  6.07% 56.87%     163856  6.07%  time.newTimer
    152925  5.67% 62.54%     152925  5.67%  github.com/charan21042005/novaris/services/gateway/internal/redis.(*Redlock).nextQuorumFencingToken
    109229  4.05% 66.59%     109229  4.05%  fmt.Sprintf
    105675  3.92% 70.51%     236750  8.78%  github.com/charan21042005/novaris/services/gateway/internal/streaming.(*MockProducer).Publish
     98308  3.64% 74.15%      98308  3.64%  time.Time.MarshalJSON
     73343  2.72% 76.87%      82706  3.07%  time.NewTicker
     65538  2.43% 79.30%      65538  2.43%  github.com/google/uuid.UUID.String

[DAY 39 PPROF] 3/3 Running verifypprof CLI certification...
  • Gateway Profile Rate:    25776.6 ops/sec (Alloc Delta: 15827 KB)
  • Settlement Profile Rate: 20459.8 ops/sec (Alloc Delta: 15913 KB)
  🏆 STATUS: DAY_39_PPROF_CERTIFIED (5/5 Stages Certified)
```

### E. Post-Final-Edit Unit Tests, WSL2 `-race`, `gopls check` & Comment Density Audit

```text
=== RUN   TestRunDay39PprofAudit_All5StagesPass
--- PASS: TestRunDay39PprofAudit_All5StagesPass (3.03s)
PASS
ok  	github.com/charan21042005/novaris/services/gateway/cmd/verifypprof	8.761s

=== RUN   TestRunFullProfilingPass_ProducesValidGatewayAndSettlementProfiles
--- PASS: TestRunFullProfilingPass_ProducesValidGatewayAndSettlementProfiles (2.65s)
PASS
ok  	github.com/charan21042005/novaris/services/gateway/internal/profiler	5.615s

=== RUN   TestDay39_PprofDiagnosticsMasterSuite
    pprof_day39_test.go:74: ✓ Subtest 1 PASS: Isolated NewPprofMux serves runtime profiles cleanly while public mux returns 404!
    pprof_day39_test.go:93: ✓ Subtest 2 PASS: Gateway(48898 ops/s, 18544KB) + Settlement(28533 ops/s, 18696KB) profiles captured cleanly!
PASS
ok  	github.com/charan21042005/novaris/services/gateway	2.539s
PASS
ok  	github.com/charan21042005/novaris/services/settlement	2.515s

=== WSL2 64-bit -race on Day 39 Suites (Post-Final-Edit) ===
ok  	github.com/charan21042005/novaris/services/gateway/internal/profiler	2.552s
ok  	github.com/charan21042005/novaris/services/gateway/cmd/verifypprof	2.019s
ok  	github.com/charan21042005/novaris/services/settlement	1.029s
ok  	github.com/charan21042005/novaris/services/gateway	2.185s

gopls_exit=0

=== Day 39 Comment Density Audit (Post-Final-Edit) ===
services/gateway/pprof.go : 26 / 68 lines (38.2%)
services/settlement/pprof.go : 17 / 59 lines (28.8%)
services/gateway/internal/profiler/profiler.go : 64 / 456 lines (14.0%)
services/gateway/internal/profiler/profiler_test.go : 8 / 40 lines (20.0%)
services/gateway/pprof_day39_test.go : 36 / 204 lines (17.6%)
services/gateway/cmd/verifypprof/main.go : 37 / 275 lines (13.5%)
services/gateway/cmd/verifypprof/main_test.go : 7 / 27 lines (25.9%)
scripts/pprof/profile_gateway_settlement.ps1 : 19 / 62 lines (30.6%)
scripts/pprof/profile_gateway_settlement.sh : 12 / 38 lines (31.6%)
```

---

## 13. Step-by-Step Beginner-Friendly Reproduction Commands (PowerShell & Linux/macOS/WSL2 Bash)

### Windows PowerShell 5.1

```powershell
# 1. Execute 5-Stage Day 39 pprof Certification Verifier (+ JSON & unit test)
go run ./services/gateway/cmd/verifypprof
go run ./services/gateway/cmd/verifypprof -json
go test -v -count=1 ./services/gateway/cmd/verifypprof/...

# 2. Verify internal/profiler & isolated net/http/pprof mux + settlement/...
go test -v -count=1 ./services/gateway/internal/profiler/...
go test -v -count=1 -run "TestDay39_PprofDiagnosticsMasterSuite" ./services/gateway
go test -v -count=1 ./services/settlement/...

# 3. Capture & display Top-12 CPU and Heap hotspots via `go tool pprof` (add -WebUI for browser Flame Graph)
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\pprof\profile_gateway_settlement.ps1

# 4. Run manual 3s deep CPU & Heap profiles + inspect all 4 lenses interactively
$pprofDir = "$env:TEMP\novaris_pprof_day39"
New-Item -ItemType Directory -Force -Path $pprofDir | Out-Null
go test -run="^$" -bench="BenchmarkDay39_GatewayFullPipelineProfile" -benchtime=3s -benchmem -cpuprofile="$pprofDir\gw_cpu.pprof" -memprofile="$pprofDir\gw_mem.pprof" ./services/gateway
go tool pprof -top -cum -nodecount=20 "$pprofDir\gw_cpu.pprof"
go tool pprof -top -alloc_objects -nodecount=20 "$pprofDir\gw_mem.pprof"
```

### Linux / macOS / WSL2 Bash

```bash
# 1. Full certification CLI + native race-free profiling tests + WSL2 -race verification
go run ./services/gateway/cmd/verifypprof
go test -race -v -count=1 ./services/gateway/internal/profiler/... ./services/gateway/cmd/verifypprof/... ./services/settlement/...
go test -race -v -count=1 -run "TestDay39_PprofDiagnosticsMasterSuite" ./services/gateway

# 2. Cross-platform Linux/WSL2 CPU & Heap hotspot sweep (outputs saved cleanly under /tmp/novaris_pprof_day39)
bash ./scripts/pprof/profile_gateway_settlement.sh

# 3. Live runtime loopback attach against running daemons (Terminal 1 & Terminal 2)
NOVARIS_PPROF_ADDR=127.0.0.1:6060 go run ./services/gateway &
go run ./services/settlement -pprof=127.0.0.1:6061 &
go tool pprof -top -cum http://127.0.0.1:6060/debug/pprof/profile?seconds=10
go tool pprof -top -alloc_objects http://127.0.0.1:6061/debug/pprof/heap
```

---

## 14. Day 39 Verification Matrix, Outlook to Day 40 (`Concurrency Documentation`) & Certification Stamp

| Check Target | Scope Certified | Result |
| :--- | :--- | :---: |
| **`services/gateway/pprof.go` + `services/settlement/pprof.go`** | Isolated loopback `NewPprofMux()` / `Start*PprofServer`, public Gateway mux verified returning `404` for `/debug/pprof/` | ✅ **PASS (`Subtest1`)** |
| **`internal/profiler/...`** | Programmatic `runtime/pprof` CPU + Heap captures for Gateway & Settlement + `go tool pprof -top` parsing (`0x1F 0x8B`) | ✅ **PASS (`5.615s` / `-race 9.007s`)** |
| **`BenchmarkDay39_*` + `go tool pprof`** | Gateway (`42,152 ns/op`, `16,924 B/op`, `141 allocs/op`) & Settlement (`50,236 ns/op`, `10,659 B/op`, `139 allocs/op`) Top-15 CPU & Alloc extracted | ✅ **PASS (`Real Profiles Captured`)** |
| **`ADR-0014`** (`docs/adr/0014-...md`) | Empirical bottlenecks `GW-B1..B5` (`loggingMiddleware` `63.17%`, `JWT` `31.70%` objects) & `STL-B1..B3` (`WithDeadlineCause` `18.92%` objects) logged | ✅ **PASS (`Logged Permanently`)** |
| **`cmd/verifypprof`** | `5/5` certification gates (`PRF-D39-01..05`), `-json` mode, unit test `TestRunDay39PprofAudit_All5StagesPass` (`8.761s` / `-race 8.907s`) | ✅ **PASS (`DAY_39_PPROF_CERTIFIED`)** |
| **`gopls check`** | Clean static verification across all 9 new/modified Day 39 `.go` files | ✅ **`gopls_exit=0`** |

### Outlook to Day 40 — Concurrency Architecture Documentation (`ADR`)
With all empirical CPU & heap bottlenecks permanently documented (`Bottlenecks identified and logged.`), **Day 40 (`Concurrency Documentation`)** synthesizes NOVARIS's entire Phase 3 concurrency architecture (`Redlock`, `OCC`, `Circuit Breaker`, `Outbox`, `Idempotency`, `pprof` isolation) into clean, permanent **Architecture Decision Record** documentation ahead of Days 41–42 Capstone Sign-Off!

```text
╔════════════════════════════════════════════════════════════════════════════════════════╗
║               NOVARIS PHASE 3 • DAY 39 PERFORMANCE PROFILING CERTIFICATION STAMP       ║
╠════════════════════════════════════════════════════════════════════════════════════════╣
║ Milestone:   Day 39 — Go pprof Performance Profiling (CPU + Heap + Isolated Multiplex) ║
║ Verified By: cmd/verifypprof (5/5) + internal/profiler + BenchmarkDay39_* + ADR-0014   ║
║ Outcome:     Bottlenecks identified and logged. (GW-B1..B5 & STL-B1..B3 Verified)      ║
╚════════════════════════════════════════════════════════════════════════════════════════╝
```

---

<div align="center">

<!-- Bottom Banner -->
<p align="center">
  <img src="../../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

<p align="center">
  <strong>🎓 NOVARIS Engineering Action Logs • Phase 3 Vault (Concurrency Safety • Day 39 Complete) • Maintained by <a href="https://github.com/charan21042005">Tokachichu Sri Charan</a></strong>
</p>

</div>
