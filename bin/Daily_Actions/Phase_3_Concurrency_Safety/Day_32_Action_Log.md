<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# 🎓 NOVARIS • Engineering Action Log — DAY 32
## Circuit Breaker Pattern: `Closed → Open → Half-Open` State Machine & Fault-Tolerant Fraud Scoring Perimeter
### Phase 3 Active Hardening (`Concurrency Safety`): Shielding API Gateways From Cascading Thread Exhaustion Ahead of Phase 4 Adaptive Fraud ML Integration (`internal/resilience` + `ResilientFraudScorer` + `verifybreaker`)

<p align="center">
  <img src="https://img.shields.io/badge/Milestone-Day_32_of_84-00E5FF?style=flat-square&logo=target&logoColor=white" alt="Day 32" />
  <img src="https://img.shields.io/badge/Phase-3_of_6:_Concurrency_Safety-00C853?style=flat-square&logo=shield&logoColor=white" alt="Phase 3" />
  <img src="https://img.shields.io/badge/Status-VERIFIED_(100%25_Certified)-00E676?style=flat-square&logo=checkbox&logoColor=white" alt="Verified" />
  <img src="https://img.shields.io/badge/FSM-CLOSED_%7C_OPEN_%7C_HALF--OPEN-7C4DFF?style=flat-square&logo=fastapi&logoColor=white" alt="FSM" />
  <img src="https://img.shields.io/badge/Diagnostic_CLI-verifybreaker_CLI-00ADD8?style=flat-square&logo=go&logoColor=white" alt="verifybreaker CLI" />
  <img src="https://img.shields.io/badge/Zero_Alloc_Path-89.70_ns%2Fop_(0_allocs)-FF6D00?style=flat-square&logo=speedtest&logoColor=white" alt="Benchmark" />
  <img src="https://img.shields.io/badge/Outcome-Breaker_Trips_On_Simulated_Failures-00C853?style=flat-square&logo=checkmarx&logoColor=white" alt="Outcome" />
</p>

---

</div>

> **Curriculum Specification Reference:** `NOVARIS — 84-Day Master Curriculum (Phase 3: Concurrency Safety, Week 5, Day 32)`  
> **Topic:** `Circuit Breaker Pattern` (`Closed/Open/Half-Open state machine`)  
> **Objective:** *Closed/Open/Half-Open state machine — build the safety net the fraud service will need later.*  
> **Resources & Labs:**  
> * **R1 (Reading):** *Martin Fowler: CircuitBreaker (`martinfowler.com/bliki/CircuitBreaker.html`)*  
> * **L2 (Safety Shell Lab):** *Build a circuit breaker shell around the (future) fraud-scoring call ([`circuit_breaker.go`](../../../services/gateway/internal/resilience/circuit_breaker.go) & [`fraud_scorer.go`](../../../services/gateway/internal/resilience/fraud_scorer.go)).*  
> * **L3 (Failure Simulation Lab):** *Verify: confirm the breaker trips correctly under simulated failures ([`circuit_breaker_test.go`](../../../services/gateway/internal/resilience/circuit_breaker_test.go), [`fraud_scorer_test.go`](../../../services/gateway/internal/resilience/fraud_scorer_test.go), [`circuitbreaker_day32_test.go`](../../../services/gateway/circuitbreaker_day32_test.go), & [`cmd/verifybreaker`](../../../services/gateway/cmd/verifybreaker/main.go)).*  
> **Outcome Certified:** **`Breaker trips on simulated failures.`** (`DAY_32_CIRCUIT_BREAKER_CERTIFIED`)

---

## 📑 Master Table of Contents

1. [Executive Overview & Why Downstream Fraud ML Stalls Crash Unprotected Payment Gateways](#1-executive-overview--why-downstream-fraud-ml-stalls-crash-unprotected-payment-gateways)
2. [From Scratch Story Bridge From Day 31 (The Electrical Fuse Box & The Restaurant Kitchen Bell)](#2-from-scratch-story-bridge-from-day-31-the-electrical-fuse-box--the-restaurant-kitchen-bell)
3. [Absolute Beginner's Computer Science Lexicon (18 Resilience & FSM Engineering Terms)](#3-absolute-beginners-computer-science-lexicon-18-resilience--fsm-engineering-terms)
   - [3.5 Complete Software Components, Primitives & File Directory Created on Day 32](#35-complete-software-components-primitives--file-directory-created-on-day-32)
4. [First-Principles CS Theory: Cascading Thread Exhaustion & Martin Fowler's 3-State FSM](#4-first-principles-cs-theory-cascading-thread-exhaustion--martin-fowlers-3-state-fsm)
5. [Connecting Day 29 (`CAP AP/CP`), Day 30–31 (`Safety`), Day 32 (`Liveness`) & Phase 4 (`Fraud ML`)](#5-connecting-day-29-cap-apcp-day-3031-safety-day-32-liveness--phase-4-fraud-ml)
6. [How NOVARIS Isolates Future Phase 4 Fraud Inference (`ResilientFraudScorer` + Rule Fallback)](#6-how-novaris-isolates-future-phase-4-fraud-inference-resilientfraudscorer--rule-fallback)
7. [Line-by-Line Code Masterclass: `internal/resilience/circuit_breaker.go` (`Execute[T]` & Sliding Ring)](#7-line-by-line-code-masterclass-internalresiliencecircuit_breakergo-executet--sliding-ring)
8. [Line-by-Line Code Masterclass: `internal/resilience/fraud_scorer.go` & `cmd/verifybreaker`](#8-line-by-line-code-masterclass-internalresiliencefraud_scorergo--cmdverifybreaker)
9. [Data Science & ML Engineering → Circuit Breaker Fault Tolerance Rosetta Stone](#9-data-science--ml-engineering--circuit-breaker-fault-tolerance-rosetta-stone)
10. [Real-World Cascading Outages & Circuit Breaker Troubleshooting Playbook (`Symptom → Cause → Fix`)](#10-real-world-cascading-outages--circuit-breaker-troubleshooting-playbook-symptom--cause--fix)
11. [Senior FinTech Distributed Resilience Interview Prep (25 Deep Questions)](#11-senior-fintech-distributed-resilience-interview-prep-25-deep-questions)
    - [11B. Complete Walkthrough of `circuit_breaker_test.go`, `fraud_scorer_test.go` & `circuitbreaker_day32_test.go`](#11b-complete-walkthrough-of-circuit_breaker_testgo-fraud_scorer_testgo--circuitbreaker_day32_testgo)
    - [11C. Architectural Trade-Off Analysis ("Fail-Open Fallback vs. Fail-Closed Halt for Fraud Scoring")](#11c-architectural-trade-off-analysis-fail-open-fallback-vs-fail-closed-halt-for-fraud-scoring)
    - [11D. Step-by-Step Hands-On Beginner Practical Laboratories (Labs A–D)](#11d-step-by-step-hands-on-beginner-practical-laboratories-labs-ad)
    - [11E. Production SRE Telemetry & Prometheus Alert Rules (`Open`, `SlowCalls`, `FallbackRate`)](#11e-production-sre-telemetry--prometheus-alert-rules-open-slowcalls-fallbackrate)
    - [11F. Deep-Dive CS Mechanics: Mutex Released Before I/O, Ring Buffer O(W), & Ordered `OnStateChange` Hooks](#11f-deep-dive-cs-mechanics-mutex-released-before-io-ring-buffer-ow--ordered-onstatechange-hooks)
    - [11G. Full Annotated Reference of Day 32 Public APIs & Errors (`resilience`)](#11g-full-annotated-reference-of-day-32-public-apis--errors-resilience)
    - [11H. Queueing Theory Math: Why a 2-Second Downstream Hang Destroys a 5,000 TPS Gateway (Little's Law)](#11h-queueing-theory-math-why-a-2-second-downstream-hang-destroys-a-5000-tps-gateway-littles-law)
    - [11I. Side-by-Side Architecture Comparison: Naive HTTP Retry vs. Day 32 Circuit Breaker Shell](#11i-side-by-side-architecture-comparison-naive-http-retry-vs-day-32-circuit-breaker-shell)
    - [11J. Cumulative Phases 1–3 Trajectory (`Days 01–32`) & Outlook to Week 5 Load Testing (`Day 33`)](#11j-cumulative-phases-13-trajectory-days-0132--outlook-to-week-5-load-testing-day-33)
    - [11K. Beginner Guide to Decoding `BenchmarkDay32_CircuitBreakerClosedVsOpen` (`89.70 ns/op | 0 allocs`)](#11k-beginner-guide-to-decoding-benchmarkday32_circuitbreakerclosedvsopen-8970-nsop--0-allocs)
    - [11L. 30-Minute Guided Code-Reading Path Across Day 32 Files](#11l-30-minute-guided-code-reading-path-across-day-32-files)
    - [11M. Full Annotated Trace of One Outage Lifecycle (`t=0s` → Trip → Short-Circuit → Probe Failure → Full Heal)](#11m-full-annotated-trace-of-one-outage-lifecycle-t0s--trip--short-circuit--probe-failure--full-heal)
    - [11N. Configuration Cheat Sheet: Tuning Thresholds, Sliding Windows & Half-Open Probes Without False Alarms](#11n-configuration-cheat-sheet-tuning-thresholds-sliding-windows--half-open-probes-without-false-alarms)
    - [11O. Complete Beginner Line-by-Line Dissection of `fraud_scorer.go` & Constructor Defensive Guards](#11o-complete-beginner-line-by-line-dissection-of-fraud_scorergo--constructor-defensive-guards)
    - [11P. Master Resilience Decision Matrix — Timeout vs. Retry vs. Circuit Breaker vs. Fallback vs. Redlock vs. OCC](#11p-master-resilience-decision-matrix--timeout-vs-retry-vs-circuit-breaker-vs-fallback-vs-redlock-vs-occ)
    - [11Q. Phase 4 Production Integration Blueprint (`services/fraud-ml` -> `ResilientFraudScorer` -> Ledger)](#11q-phase-4-production-integration-blueprint-servicesfraud-ml---resilientfraudscorer---ledger)
    - [11R. Beginner Glossary of 20 Core Circuit Breaker & Fault-Tolerance Terms](#11r-beginner-glossary-of-20-core-circuit-breaker--fault-tolerance-terms)
    - [11S. Complete Beginner Checklist: Production-Ready Circuit Breaker Verification Before Shipping](#11s-complete-beginner-checklist-production-ready-circuit-breaker-verification-before-shipping)
    - [11T. End-to-End Concurrency & Zero-Allocation Proof (`50-Goroutine Stampede` & `b.Loop()`)](#11t-end-to-end-concurrency--zero-allocation-proof-50-goroutine-stampede--bloop)
    - [11U. Complete Line-by-Line Dissection of `cmd/verifybreaker` (`CBR-D32-01`..`05`), `simClock` & CI JSON Contract](#11u-complete-line-by-line-dissection-of-cmdverifybreaker-cbr-d32-0105-simclock--ci-json-contract)
12. [Step-by-Step Observed Execution Logs, Benchmark & Static Analysis Proofs](#12-step-by-step-observed-execution-logs-benchmark--static-analysis-proofs)
13. [Copy-Paste Cross-Platform Verification Runbook (PowerShell & Bash)](#13-copy-paste-cross-platform-verification-runbook-powershell--bash)
14. [Day 32 Verification Matrix, Outlook to Day 33 & Certification Stamp](#14-day-32-verification-matrix-outlook-to-day-33--certification-stamp)

---

## 1. Executive Overview & Why Downstream Fraud ML Stalls Crash Unprotected Payment Gateways

Across **Days 29–31**, we fortified NOVARIS against concurrency hazards inside caches (**Day 30 Redlock**) and SQL storage (**Day 31 OCC Auto-Retry**). Yet **Day 32** tackles an equally lethal distributed killer that occurs *across service boundaries*: **Cascading Thread & Socket Exhaustion (`Downstream Brownouts`)**.

Looking ahead in our master curriculum (**ADR-0011** & [`services/fraud-ml/README.md`](../../../services/fraud-ml/README.md)), Phase 4 introduces NOVARIS's real-time Python **ONNX / XGBoost Fraud Scoring** service running behind a strict **`< 15 ms` inference SLA**.  
Now ask a critical Principal Architect question:
> *"What happens to our Go API Gateway (`5,000+ TPS`) when Python ML inference pods crash, hit GPU OOM, or freeze on a garbage-collection/GIL pause taking `2,000 ms` per request—AND we do NOT have a Circuit Breaker?!"*

By **Little's Law** ($L = \lambda \times W$):
* At $\lambda = 5,000\text{ req/s}$ with an unprotected $W = 2\text{ s}$ downstream hang:
  $$L = 5,000 \times 2 = \mathbf{10,000\text{ blocked HTTP goroutines + open TCP sockets piled up simultaneously!}}$$
* Worse yet: **naive automatic retries (Day 31 OCC style!) against a dying ML server DOUBLES/TRIPLES traffic (`15,000 req/s`)** onto a struggling dependency—ensuring it can never reboot cleanly (**Retry Storm Self-DoS**)!

**Day 32 (`Circuit Breaker Pattern`)** solves this cleanly **before Phase 4 ML inference even ships**:
1. Built **[`services/gateway/internal/resilience/circuit_breaker.go`](../../../services/gateway/internal/resilience/circuit_breaker.go)**: Martin Fowler's 3-state machine (`CLOSED` $\to$ `OPEN` $\to$ `HALF_OPEN`) supporting dual triggers (`Consecutive FailureThreshold` AND `SlidingWindowSize` failure percentage + `SlowCallThreshold` latency SLA monitoring), Half-Open stampede protection (`HalfOpenMaxProbes`), custom `ShouldTrip` client-error filters, synchronous lock-free `OnStateChange` transition callbacks, and deterministic virtual-clock testing (`WithClock`) achieving **`89.70 ns/op` (`0` heap allocations!)** on healthy traffic!
2. Built **[`services/gateway/internal/resilience/fraud_scorer.go`](../../../services/gateway/internal/resilience/fraud_scorer.go)** (`Lab L2`): Production-ready **`ResilientFraudScorer`** wrapping `FraudScoringClient` inside the `CircuitBreaker` + `15ms` SLA timeout + deterministic **Rule-Based Fallback Guard** (`DecisionCleared` for small normal payments vs. `DecisionReview` hold when `Amount >= $5,000` or `Velocity5M >= 10`) alongside `SimulatedFraudClient` fault injection!
3. Verified all failure & recovery modes cleanly via [`circuit_breaker_test.go`](../../../services/gateway/internal/resilience/circuit_breaker_test.go), [`fraud_scorer_test.go`](../../../services/gateway/internal/resilience/fraud_scorer_test.go), Gateway Suite [`circuitbreaker_day32_test.go`](../../../services/gateway/circuitbreaker_day32_test.go), and 5-Stage Audit CLI **[`cmd/verifybreaker`](../../../services/gateway/cmd/verifybreaker/main.go)** certifying **`Breaker trips on simulated failures.`**!

---

## 2. From Scratch Story Bridge From Day 31 (The Electrical Fuse Box & The Restaurant Kitchen Bell)

Suppose you have never studied distributed systems patterns before. Think of **two everyday machines** explaining **100% of Day 32** cleanly:

### ⚡ Story 1: Why Your House Has a Circuit Breaker Box (And Doesn't Retry Electrocutions!)
Imagine a faulty toaster short-circuits inside your kitchen wall, pulling huge current through copper wires.
* **Without a Circuit Breaker:** Electricity keeps pushing through the toaster until the wall wires melt and burn down the *entire house*! (Just like a hung Fraud ML pod taking down the *entire Go API Gateway + Postgres ledger*!)
* **With a Physical Electrical Breaker (`CLOSED` $\to$ `OPEN`):** The instant amperage crosses a safety limit (`FailureThreshold`), the physical switch **trips `OPEN` (`click!`)**. Power to the kitchen outlet stops instantaneously in **0.001 seconds**, saving the rest of the house!
* **Checking Recovery Safely (`HALF-OPEN`):** After cooling down (`CooldownTimeout`), an electrician flips one small test probe (`HalfOpenMaxProbes = 1`). Still shorted? It **snaps right back `OPEN`!** Fixed? The house returns to normal **`CLOSED`** power!

### 🍽️ Story 2: Why **Day 31 (`OCC Retry`)** ≠ **Day 32 (`Circuit Breaker`)**
Wait — didn't we *just* tell you on **Day 31** to retry failures automatically?! Here is the **golden boundary** every backend engineer memorizes:
* **Inside Healthy Storage (**Day 31 OCC**):** Worker 1 collided cleanly because the row is healthy and busy—retrying `1ms` later succeeds `100%` of the time!
* **Across Crashed External Services (**Day 32 Circuit Breaker**):** The downstream Fraud ML microservice is **physically down or frozen (`503 / 2s hang`)**! Retrying a dead service every `2ms` only buries it under an avalanche! Instead, you **trip the Circuit Breaker `OPEN`**, serve safe fallback rules cleanly (`AP` availability), and stop hammering the dead server until its cooldown expires!

```mermaid
stateDiagram-v2
    [*] --> CLOSED: Boot Healthy (`TotalFailed=0`, Window Empty)

    CLOSED --> CLOSED: Success / Latency <= SlowCallThreshold\n(Reset ConsecutiveFailures=0)
    CLOSED --> OPEN: ConsecutiveFailures >= FailureThreshold\nOR WindowFailureRate >= FailureRateThreshold\n(Slow calls count as failures!)

    OPEN --> OPEN: All Incoming Requests Short-Circuited Immediately!\n• 0 Downstream RPCs Executed\n• Returns `ErrCircuitOpen` (~635ns) / Runs AP Fallback
    OPEN --> HALF_OPEN: Wall/Virtual Clock >= openedAt + CooldownTimeout

    HALF_OPEN --> OPEN: ANY Canary Probe Fails / Times Out!\n(Resets CooldownTimer immediately!)
    HALF_OPEN --> CLOSED: ConsecutiveSuccesses >= HalfOpenSuccessTarget\n(Clears ring window, increments RecoveryCount!)
```

---

## 3. Absolute Beginner's Computer Science Lexicon (18 Resilience & FSM Engineering Terms)

| # | Term | Plain-English CS Definition | NOVARIS Real-World Analogy |
| :-: | :--- | :--- | :--- |
| **1** | **Circuit Breaker (`FSM`)** | A 3-state wrapper (`CLOSED`, `OPEN`, `HALF_OPEN`) around remote calls that stops sending traffic to a failing service automatically. | Electrical fuse box cutting power to one broken toaster so the whole apartment building stays lit. |
| **2** | **`StateClosed` (Normal Flow)** | Default state where calls pass straight through to the dependency while error counts & SLA durations are monitored silently. | A clear highway toll gate where traffic flows smoothly unless 5 crashes block the lane ahead. |
| **3** | **`StateOpen` (Fail-Fast Shield)** | Tripped state where every caller is rejected **immediately in RAM (`ErrCircuitOpen`)** without touching the broken downstream service! | Putting a *"Bridge Closed — Detour Left"* barricade 2 miles upstream so 5,000 cars don't drive off a broken bridge! |
| **4** | **`StateHalfOpen` (Canary Probe)** | Probation state entered after `CooldownTimeout`, allowing only `1–2` probe requests to test if the downstream pod rebooted cleanly. | Sending **one** empty test train across a repaired bridge before reopening all 6 traffic lanes! |
| **5** | **Cascading Failure** | Chain reaction where one slow downstream service (`fraud-ml`) exhausts threads/pools in its upstream caller (`gateway`), crashing the whole platform. | One fallen domino inside the mailroom blocking deliveries across every floor of the skyscraper. |
| **6** | **Fail-Fast** | Failing in microseconds (`~635ns`) instead of waiting `15s` for TCP socket timeouts, freeing worker goroutines immediately. | A receptionist saying *"Doctor is out today"* in 1 second instead of letting 500 patients sit in the lobby for 2 hours. |
| **7** | **Cooldown / Reset Timeout** | Duration the breaker stays `OPEN` before allowing a single `HALF_OPEN` canary probe (`e.g. 30s` prod / `5–15s` tests). | Giving a tripped kitchen breaker time for hot copper wires to cool before flipping it back on. |
| **8** | **Consecutive Failure Threshold** | Simple integer trigger: trip `OPEN` after $K$ back-to-back errors (`FailureThreshold = 5`). | Three strikes in baseball—3 straight misses end the inning immediately. |
| **9** | **Sliding-Window Failure Rate** | Ring-buffer trigger: trip `OPEN` if $\ge 50\%$ of the last $W$ calls failed (catches 50% brownouts that never hit 5 consecutive fails!). | Measuring *"6 of the last 10 planes missed the runway"* even if no 5 missed cleanly in a row! |
| **10** | **Minimum Window Samples** | Warm-up guard ensuring `1` lone failure on boot (`1/1 = 100%`) doesn't prematurely trip `OPEN` during tiny startup volume. | Requiring at least 5 customer reviews before flagging a 1-star restaurant rating! |
| **11** | **Slow-Call Degradation (`SlowCallThreshold`)** | Counting HTTP calls that eventually returned `200 OK`—yet took **`25ms > 12ms` SLA**—as degraded failures inside the breaker! | Firing a kitchen that technically delivers food right, just 3 hours late after customers left! |
| **12** | **Half-Open Probe Stampede (`HalfOpenMaxProbes`)** | Blocking excess concurrent callers (`ErrHalfOpenProbeLimitReached`) the instant `CooldownTimeout` expires so `1,000` workers don't stampede recovery at once. | Letting ONLY 1 scout through the revolving door while holding the crowd back until the scout gives thumbs-up! |
| **13** | **`ShouldTrip(err)` Predicate** | Filter ignoring non-infra client mistakes (`HTTP 400 Bad Currency`) while tripping ONLY on real dependency faults (`503 / Timeout`). | Never tripping the power grid because a user typed the wrong PIN—only when the transformer sparks! |
| **14** | **Circular Ring Buffer (`window []bool`)** | Fixed-size array wrapping modulo index `(pos + 1) % len` in $O(1)$ time with **zero slice allocations** per call! | A 10-slot chalkboard where writing #11 neatly erases slot #1 in place cleanly. |
| **15** | **Graceful Degradation / Fallback** | Switching seamlessly from ML inference to deterministic safety rules (`EvaluateWithFallback`) when `ErrCircuitOpen` fires. | Airline pilots switching from autopilot radar cleanly to backup instruments instead of stopping mid-air! |
| **16** | **Little's Law ($L = \lambda \cdot W$)** | Queueing theorem relating concurrency $L$, arrival rate $\lambda$, and service time $W$: shrinking $W$ from `2s` to `635ns` cuts goroutine pressure by $3,000,000\times$! | Shortening checkout from 20 minutes to 1 second means zero line outside the grocery store! |
| **17** | **Lock-Free I/O Rule** | Acquiring `cb.mu` ONLY around state checks/updates (~100ns), ALWAYS releasing before running downstream network RPCs! | A traffic cop releasing the intersection light cleanly before each car drives across town. |
| **18** | **Zero-Allocation Hot Path (`0 allocs/op`)** | Writing `StateClosed` admission without creating slices, maps, or formatted strings on healthy calls (`101.1 ns/op`). | Smooth toll pass RFID scanning without printing a paper receipt on healthy highway cars! |

---

### 3.5 Complete Software Components, Primitives & File Directory Created on Day 32

| File / Package Path | Type | Day 32 Engineering Contribution | Why Beginners Should Inspect It |
| :--- | :---: | :--- | :--- |
| [`services/gateway/internal/resilience/circuit_breaker.go`](../../../services/gateway/internal/resilience/circuit_breaker.go) | Production State Machine | Implements `StateClosed/Open/HalfOpen`, generic `Execute[T]`, sliding ring buffer, `SlowCallThreshold`, `HalfOpenMaxProbes`, synchronous `OnStateChange`, & virtual clock `WithClock` | Zero-alloc (`101.1 ns/op`) reusable resilience primitive protecting ANY downstream NOVARIS dependency. |
| [`services/gateway/internal/resilience/fraud_scorer.go`](../../../services/gateway/internal/resilience/fraud_scorer.go) | Production Lab L2 Shell | Defines Phase 4 `FraudScoringClient` interface, `ResilientFraudScorer` (timeout + breaker + rule fallback `CLEARED`/`REVIEW`), and `SimulatedFraudClient` chaos mock | Connects Day 25 velocity signals cleanly to Phase 4 ONNX ML inference with zero future rewrite! |
| [`services/gateway/internal/resilience/circuit_breaker_test.go`](../../../services/gateway/internal/resilience/circuit_breaker_test.go) | Unit Test Suite | Tests full `CLOSED->OPEN->HALF_OPEN->OPEN->HALF_OPEN->CLOSED` trace, slow-call ring trips, Half-Open 2nd-caller cap, `ShouldTrip` filter, & 50-goroutine stampede | Proves every single edge transition deterministically in `0.01s` using virtual clock `fakeClock`. |
| [`services/gateway/internal/resilience/fraud_scorer_test.go`](../../../services/gateway/internal/resilience/fraud_scorer_test.go) | Unit Test Suite | Verifies downstream ML invocations pin cleanly at `5` across `25` outage checkouts, rule fallback quarantines high-risk `$7,500` txns in `REVIEW`, and cooldown heals back `CLOSED` | Demonstrates both Fail-Fast strict protection AND Graceful AP fallback continuity! |
| [`services/gateway/circuitbreaker_day32_test.go`](../../../services/gateway/circuitbreaker_day32_test.go) | Gateway MasterSuite + Bench | Runs 4 integration subtests (FSM trace, ML outage shielding, >8ms SLA timeouts, `streaming.FeatureVector` bridge) + `BenchmarkDay32_CircuitBreakerClosedVsOpen` | Benchmarks exact `101.1 ns/op (0 allocs)` Closed fast-path vs `635.6 ns/op` Open short-circuit! |
| [`services/gateway/cmd/verifybreaker/main.go`](../../../services/gateway/cmd/verifybreaker/main.go), [`main_test.go`](../../../services/gateway/cmd/verifybreaker/main_test.go), [`README.md`](../../../services/gateway/cmd/verifybreaker/README.md) | 5-Stage Verifier CLI + Docs | Executes Stages `CBR-D32-01`..`05` certifying **`Breaker trips on simulated failures.`** in terminal ANSI colors or `--json` CI mode | Automated 1-command Day 32 smoke gate for CI pipelines and operator demos. |
| [`bin/Daily_Actions/Phase_3_Concurrency_Safety/COMMANDS_RUNBOOK.md`](./COMMANDS_RUNBOOK.md) & [`README.md`](./README.md) | Phase 3 Documentation | Updated with Day 32 verification badges, PowerShell/Bash command cheat sheets & index status | Keeps the Phase 3 runbook unified cleanly across Days 29–32. |

---

## 4. First-Principles CS Theory: Cascading Thread Exhaustion & Martin Fowler's 3-State FSM

Why is an unprotected external call inside a `5,000 TPS` gateway infinitely more dangerous than returning a controlled error? Look at the two execution architectures side by side:

```mermaid
flowchart TB
    TRAFFIC["🌊 5,000 TPS Checkout Flood Arrives at Go API Gateway"]

    subgraph NO_BREAKER["❌ WITHOUT DAY 32 CIRCUIT BREAKER (Cascading Collapse)"]
        CALL1["5,000 Goroutines/sec call frozen Fraud ML (2,000ms TCP hang)"]
        PILE["⏳ 10,000+ Concurrent Goroutines Blocked Holding RAM & DB Pools"]
        CRASH["💥 Gateway OOM / OS File Descriptors Exhausted -> Total Bank Outage!"]
        CALL1 --> PILE --> CRASH
    end

    subgraph WITH_BREAKER["✅ WITH DAY 32 CIRCUIT BREAKER (Self-Isolating Perimeter)"]
        FIRST5["First 5 Calls Hit Broken ML -> FailureThreshold=5 Crossed -> Trips 🔴 OPEN!"]
        NEXT["Next 4,995+ Calls Hit Breaker Gate in `635ns` (`ErrCircuitOpen`)"]
        FALLBACK["🛡️ `EvaluateWithFallback` Returns `CLEARED` (Low Risk) or `REVIEW` (Spikes)\n0 Downstream Sockets Blocked! ML Pods Cool Down Cleanly!"]
        FIRST5 --> NEXT --> FALLBACK
    end

    TRAFFIC --> NO_BREAKER
    TRAFFIC --> WITH_BREAKER
```

### Understanding All Four Key Guard Mechanisms in `internal/resilience`:
1. **Consecutive Failures (`FailureThreshold`):** Counts consecutive degraded calls cleanly (`resetting to 0` on any healthy success!). Ideal when a downstream service suffers a hard crash (`503` every call).
2. **Sliding-Window Percentage (`SlidingWindowSize`, `MinimumWindowSamples`, `FailureRateThreshold`):** Stores the last $W$ call booleans inside a zero-alloc ring buffer (`[]bool`). Even if a flaky ML pod succeeds 1 out of every 3 calls (*so consecutive errors only reach 2, never hitting `FailureThreshold = 5`!*), a `66%` window failure rate cleanly crosses `FailureRateThreshold = 0.50` and trips **`OPEN`**!
3. **Slow-Call Latency Detection (`SlowCallThreshold`):** A downstream pod frozen in CPU starvation or Python GIL locks might eventually return `HTTP 200` after `800ms`! Treating any elapsed call duration `> SlowCallThreshold` (`>12ms` SLA) as a degraded failure protects gateway tail latency (`p99 < 40ms`) *even when downstream error rate is 0%*!
4. **Controlled Half-Open Canary (`HalfOpenMaxProbes` & `HalfOpenSuccessTarget`):** Suppose `CooldownTimeout` (`30s`) expires cleanly. If 200 concurrent goroutines hit the breaker in that millisecond and ALL 200 pass through `HALF_OPEN` at once, they crush the freshly booted ML pod before its ONNX weights warm up! Setting `HalfOpenMaxProbes = 1` admits **only 1 test caller**, returning `ErrHalfOpenProbeLimitReached` to the other 199 while keeping `EvaluateWithFallback` protecting uptime!

---

## 5. Connecting Day 29 (`CAP AP/CP`), Day 30–31 (`Safety`), Day 32 (`Liveness`) & Phase 4 (`Fraud ML`)

Look how cleanly **every single piece of Phase 3** fits together into NOVARIS's master CAP/PACELC table from **Day 29 (`ADR-0012`)**:

| NOVARIS Subsystem / Day | CAP Choice When Partition/Failure Strikes | Primary Guarantee Enforced | How Day 32 Completes the Architecture |
| :--- | :---: | :--- | :--- |
| **PostgreSQL Double-Entry + OCC (`Days 08, 09, 31`)** | **`CP` (`PC/EC`)** | Reject/retry conflicting writes (`WHERE version = $v` / `40001`) so `$0.00` ever leaks! | Protected from runaway gateway starvation cleanly. |
| **5-Node Redlock Quorum (`Days 23, 30`)** | **`CP` (`PC/EC`)** | Refuse minority split-brain (`< 3/5`); expire crashed holders safely with monotonic fencing. | Protects core settlement workers independently. |
| **Feature Store + Rate Limiter (`Days 04, 21, 25`)** | **`AP` (`PA/EL`)** | Serve local/fallback baseline signals (`FallbackUsed=true`) in microseconds! | Pairs directly with Day 32 `ResilientFraudScorer`! |
| **Day 32 Fraud-Scoring Circuit Breaker Shell (`Today!`)** | **`AP` Liveness Shield** | Trip `OPEN` on ML faults/slowdowns; return **`FallbackUsed=true`** verdicts in `635ns`! | **Safely isolates future Phase 4 Python ML pods without endangering Gateway SLAs!** |

---

## 6. How NOVARIS Isolates Future Phase 4 Fraud Inference (`ResilientFraudScorer` + Rule Fallback)

Inside [`services/gateway/internal/resilience/fraud_scorer.go`](../../../services/gateway/internal/resilience/fraud_scorer.go), we establish the permanent integration seam between Go (`Phase 3`) and Python ML (`Phase 4`):

1. **`FraudScoringClient` Interface:** Clean Go contract accepting transactional amount + Day 25 Redis sliding-window features (`Velocity5M`, `Velocity1H`, `DeviceTrust`) and emitting ADR-0011's canonical verdicts:
   - `Score < 70` $\implies$ `DecisionCleared`
   - `70 <= Score < 90` $\implies$ `DecisionReview` (Compliance manual hold table `fraud_reviews`)
   - `Score >= 90` $\implies$ `DecisionDeclined`
2. **Per-Call Timeout Enforcement (`callTimeout = 15ms`):** Wraps every `client.ScoreTransaction(cCtx, req)` in `context.WithTimeout`, canceling slow RPCs promptly so they count cleanly as broken-SLA failures inside the `CircuitBreaker`!
3. **Deterministic Fallback Decision Matrix (`EvaluateWithFallback`):** When the Circuit Breaker trips `OPEN` (or a live probe times out):
   - **Normal Traffic (`Amount < $5,000` AND `Velocity5M < 10`):** Emits `DecisionCleared`, `FallbackUsed: true`, `BreakerState: OPEN`, `Source: "circuit-fallback-guard"` — keeping 99%+ honest commerce flowing uninterrupted!
   - **High-Value or Burst Velocity Spike (`Amount >= $5,000` OR `Velocity5M >= 10`):** Emits **`DecisionReview` (`RiskScore: 75.0`)**, routing suspicious transactions directly into PostgreSQL `fraud_reviews` for human compliance inspection rather than blindly approving high-risk fraud while ML is down!

---

## 7. Line-by-Line Code Masterclass: `internal/resilience/circuit_breaker.go` (`Execute[T]` & Sliding Ring)

Let's examine every critical engineering detail inside [`services/gateway/internal/resilience/circuit_breaker.go`](../../../services/gateway/internal/resilience/circuit_breaker.go):

### 7.1 Admission Gate (`beforeCall`) & Release-Before-I/O Pattern (`Lines 284–356`)
```go
func Execute[T any](cb *CircuitBreaker, ctx context.Context, fn func(context.Context) (T, error)) (T, error) {
	var zero T
	if cb == nil {
		return zero, fmt.Errorf("%w: nil CircuitBreaker passed to Execute", ErrInvalidBreakerConfig)
	}
	if ctxErr := ctx.Err(); ctxErr != nil {
		return zero, ctxErr
	}

	generation, err := cb.beforeCall()
	if err != nil {
		return zero, err
	}

	start := cb.cfg.Now()
	res, callErr := fn(ctx)
	dur := cb.cfg.Now().Sub(start)

	cb.afterCall(generation, callErr, dur)
	if callErr != nil {
		return res, callErr
	}
	return res, nil
}
```
Notice why **`cb.mu` NEVER wraps `fn(ctx)`**:
* `cb.beforeCall()` acquires `cb.mu`, increments `totalRequests`, promotes `OPEN -> HALF_OPEN` if cooldown elapsed, checks state/probe slots, and immediately calls **`cb.mu.Unlock()`**!
* `fn(ctx)` executes downstream HTTP/gRPC inference in **full unrestricted Go concurrency** across all CPU cores!
* Even if `fn(ctx)` stalls for `15ms`, **zero other goroutines calling `cb.State()`, `cb.Snapshot()`, or `Execute()` ever block waiting on `cb.mu`!**

### 7.2 Post-Call State Accounting (`afterCall`, Lines `359–421`)
```go
	isSlow := cb.cfg.SlowCallThreshold > 0 && elapsed > cb.cfg.SlowCallThreshold
	if isSlow {
		cb.totalSlowCalls++
	}

	trippableErr := callErr != nil && (cb.cfg.ShouldTrip == nil || cb.cfg.ShouldTrip(callErr))
	isDegraded := trippableErr || isSlow
```
And observe why **`OnStateChange` runs deterministically synchronously after `cb.mu.Unlock()`** across BOTH `afterCall` AND `maybePromoteOpenToHalfOpenLocked`:
* When `State()` or `beforeCall()` sees `now >= openedAt + CooldownTimeout`, `maybePromoteOpenToHalfOpenLocked` returns `(promoted=true, snap, hook)` and unlocks `cb.mu` BEFORE invoking `hook(StateOpen, StateHalfOpen, snap)` synchronously!
* Benefit: Every listener sees strictly sequential transitions **`["CLOSED->OPEN", "OPEN->HALF_OPEN", "HALF_OPEN->CLOSED"]`** with **zero spawned orphan goroutines** and zero deadlocks even if a listener reads `snap`!

### 7.3 Zero-Allocation Circular Ring Buffer (`recordWindowLocked` & `shouldTripClosedLocked`, Lines `449–480`)
```go
func (cb *CircuitBreaker) recordWindowLocked(failed bool) {
	if len(cb.window) == 0 {
		return
	}
	cb.window[cb.windowPos] = failed
	cb.windowPos = (cb.windowPos + 1) % len(cb.window)
	if cb.windowLen < len(cb.window) {
		cb.windowLen++
	}
}
```
Pre-allocated once during `NewCircuitBreaker`, advancing `(pos + 1) % len` overwrites oldest outcomes in place cleanly—achieving **`0 allocs/op`** on every single healthy call (`BenchmarkDay32`: `101.1 ns/op | 0 B/op | 0 allocs/op`)!

---

## 8. Line-by-Line Code Masterclass: `internal/resilience/fraud_scorer.go` & `cmd/verifybreaker`

### 8.1 Two Execution Modes: `ScoreStrict` vs `EvaluateWithFallback`
Inside [`fraud_scorer.go`](../../../services/gateway/internal/resilience/fraud_scorer.go#L88-L130):
1. **`ScoreStrict(ctx, req)`**: Wraps `s.client.ScoreTransaction(cCtx, req)` directly inside `resilience.Execute(s.breaker, ctx, ...)` with strict per-call `context.WithTimeout(..., s.callTimeout)`. If the breaker is `OPEN`, caller immediately receives `ErrCircuitOpen` (useful for background async compliance audits or CLI probes!).
2. **`EvaluateWithFallback(ctx, req)`**: Calls `ScoreStrict`; on any error (including `ErrCircuitOpen`, `ErrHalfOpenProbeLimitReached`, or timeout), invokes NOVARIS's safe perimeter heuristic (`Amount >= $5,000` or `Velocity5M >= 10` $\to$ `DecisionReview`; normal traffic $\to$ `DecisionCleared`) stamping `FallbackUsed = true` and `BreakerState = s.breaker.State()`!

### 8.2 5-Stage Automated Verifier (`cmd/verifybreaker/main.go`)
Each stage verifies one core contract from **Day 32 R1/L2/L3**:
* **`CBR-D32-01`:** Proves exact consecutive threshold tripping (`FailureThreshold = 3` $\implies$ `StateOpen`, `TripCount = 1`).
* **`CBR-D32-02`:** Sends `24` requests into a `FaultDownstream503` client with `FailureThreshold = 4` $\implies$ downstream `Invocations()` freezes strictly at `4` while `TotalRejectedOpen == 20`!
* **`CBR-D32-03`:** Advances virtual clock past `CooldownTimeout` (`HALF_OPEN`), injects 1 bad probe $\implies$ immediately flips back `OPEN`, advances cooldown again, sends `2` good probes (`HalfOpenSuccessTarget = 2`) $\implies$ heals `CLOSED` (`RecoveryCount = 1`)!
* **`CBR-D32-04`:** Sets client artificial latency to `22ms` behind an `8ms` timeout budget (`ScoreStrict`) $\implies$ `2` consecutive deadline timeouts trip the breaker `OPEN`!
* **`CBR-D32-05`:** Verifies `EvaluateWithFallback` under outage keeps a `\$25` checkout `CLEARED` while quarantining an `\$8,000 / vel=15` burst in `REVIEW`!

---

## 9. Data Science & ML Engineering → Circuit Breaker Fault Tolerance Rosetta Stone

| Python / ML Inference Analogy | NOVARIS Day 32 Circuit Breaker Equivalent | Why It Maps Cleanly |
| :--- | :--- | :--- |
| **ONNX Runtime / GPU pod OOM-loop causing 30s FastAPI hangs** | **Downstream Fault Triggering `CLOSED -> OPEN`** | Stopping traffic cleanly lets Kubernetes restart crashed Python inference pods without killing callers! |
| **Falling back from Deep XGBoost model to lightweight heuristic `if amount > 5000: review()`** | **`ResilientFraudScorer.EvaluateWithFallback()`** | Standard production MLOps safety net: never fail user checkout simply because the ML scoring pod blinked! |
| **A/B Canary forwarding 1% traffic to newly deployed `v2` model endpoint before 100%** | **`StateHalfOpen` (`HalfOpenMaxProbes = 1`)** | Tests whether repaired ML pods return healthy `<15ms` predictions before lifting the full traffic barricade! |
| **Monitoring inference latency P99 SLA (`>15ms` treated as degraded even if HTTP 200)** | **`SlowCallThreshold` Ring-Buffer Trigger** | Slow predictions violate checkout SLAs just as fatally as crashed `500` responses! |

---

## 10. Real-World Cascading Outages & Circuit Breaker Troubleshooting Playbook (`Symptom → Cause → Fix`)

| # | Observed Production / Test Symptom | Root Cause Behind Breaker Failure | Exact Fix in `internal/resilience` |
| :-: | :--- | :--- | :--- |
| **1** | **Gateway goroutines jump from `100` to `15,000` (`OOM`) whenever `fraud-ml` slows down (`500ms`) even though HTTP `500` error rate is `0%`!** | Breaker checked *only* `err != nil`, ignoring slow `200 OK` responses violating SLA! | Configure **`SlowCallThreshold`** (`12–15ms`) + **`callTimeout`** so slow stalls count as degraded calls and trip `OPEN`! |
| **2** | **Every Monday morning after 1 transient blip at 09:00 AM, breaker trips `OPEN` cleanly!** | Sliding window tripped on `1/1 = 100%` error rate because **`MinimumWindowSamples`** wasn't enforced! | Set **`MinimumWindowSamples >= 5`** (`DefaultConfig` uses `5`) so tiny cold-start samples cannot false-trip! |
| **3** | **Freshly recovered Python ML pod immediately crashes a 2nd time cleanly every 30s (`flapping`!)** | When `CooldownTimeout` expired, 100 waiting goroutines entered `HALF_OPEN` simultaneously and overwhelmed warming ONNX weights! | Enforce strict **`HalfOpenMaxProbes = 1`** (`ErrHalfOpenProbeLimitReached`) + `HalfOpenSuccessTarget >= 2` before reopening full flow! |
| **4** | **Client sending invalid negative `$amount` triggers 5 `400 Bad Request` errors and cuts off healthy fraud scoring for ALL customers!** | Client validation errors counted against infrastructure failure threshold! | Attach **`ShouldTrip`** predicate ignoring `ErrInvalidInput` / HTTP `4xx` domain errors cleanly! |
| **5** | **`Benchmark` or unit test shows latency spike because `cb.mu` blocked all healthy parallel requests!** | Developer wrapped the downstream network RPC `fn(ctx)` inside `cb.mu.Lock()...Unlock()`! | Release `cb.mu` inside `beforeCall()` cleanly **BEFORE** calling `fn(ctx)`, re-locking nanoseconds later inside `afterCall()`! |
| **6** | **Unit tests using `time.Sleep(31 * time.Second)` make CI crawl for minutes and flake under load!** | Hardcoding `time.Now()` directly inside state promotion instead of injectable clock! | Pass custom virtual clock via **`Config.Now` (`fakeClock.Advance`)** so 30-second cooldown tests finish in `0.00s`! |

---

## 11. Senior FinTech Distributed Resilience Interview Prep (25 Deep Questions)

1. **Q1. Explain Martin Fowler's 3-state Circuit Breaker (`Closed`, `Open`, `Half-Open`) and why each state exists.**  
   *A:* `Closed` allows normal traffic while counting failures; `Open` short-circuits all calls instantly (`fail-fast`) to prevent upstream resource exhaustion and give the broken dependency room to heal; `Half-Open` admits bounded canary probes after cooldown to test recovery before returning to `Closed`.
2. **Q2. When should you **retry** a failure (`Day 31 OCC`) vs **trip a circuit breaker** (`Day 32`)?**  
   *A:* Retry *healthy-contention* collisions inside local storage (e.g., MVCC `40001` where immediate re-read succeeds); trip a Circuit Breaker around *external service outages* where hammering a dying service amplifies collapse!
3. **Q3. Why must `cb.mu` NEVER stay locked while `fn(ctx)` executes downstream I/O?**  
   *A:* Holding a single mutex during HTTP/gRPC inference turns a parallel 5,000-TPS gateway into a single-threaded queue where one slow call freezes every unrelated customer! Release `cb.mu` immediately after `beforeCall()`, run `fn(ctx)` concurrently, and acquire `cb.mu` briefly again in `afterCall()`.
4. **Q4. How does NOVARIS handle high-risk payments if the Fraud ML Circuit Breaker is `OPEN`?**  
   *A:* `ResilientFraudScorer.EvaluateWithFallback` applies AP defensive heuristics: normal low-velocity checkouts proceed cleanly (`DecisionCleared`, `FallbackUsed=true`), while large amounts (`>= \$5,000`) or burst spikes (`Velocity5M >= 10`) route cleanly to human compliance **`DecisionReview`**!
5. **Q5. Why track BOTH `FailureThreshold` AND `SlidingWindowSize` + `FailureRateThreshold`?**  
   *A:* Consecutive failures catch hard outages (`5` dead 503s in a row); sliding-window rates catch partial brownouts (`50%` failing interspersed with `50%` succeeding) that would never hit 5 consecutive fails!
6. **Q6. Why is `SlowCallThreshold` critical alongside error checking?**  
   *A:* Grey failures (a hung GPU thread returning slowly after 10 seconds instead of throwing HTTP 500) exhaust gateway goroutines via Little's Law ($L = \lambda W$) even faster than instant 503 errors!
7. **Q7. Explain `HalfOpenMaxProbes` and what bug occurs if omitted.**  
   *A:* Without capping concurrent Half-Open probes (`HalfOpenMaxProbes = 1`), the moment cooldown ends, thousands of goroutines simultaneously enter `HALF_OPEN` and crush the booting service again (**Half-Open Thundering Herd**).
8. **Q8. What happens if 2 probes are required (`HalfOpenSuccessTarget = 2`), Probe #1 passes, and Probe #2 fails?**  
   *A:* Inside `afterCall`, any failed call in `StateHalfOpen` immediately sets `StateOpen` (`tripToOpenLocked`), resetting cooldown cleanly so flaky flapping dependencies don't falsely re-close the gate!
9. **Q9. Why did we refactor `maybePromoteOpenToHalfOpenLocked` to fire `OnStateChange` synchronously outside `cb.mu` instead of `go hook(...)`?**  
   *A:* Spawning background goroutines for `OPEN->HALF_OPEN` while `afterCall` calls `HALF_OPEN->CLOSED` synchronously races transition ordering! Synchronous invocation after `cb.mu.Unlock()` guarantees strict causal transition order (`CLOSED->OPEN`, `OPEN->HALF_OPEN`, `HALF_OPEN->CLOSED`) with zero race alerts!
10. **Q10. Why does `recordWindowLocked` use a fixed circular ring buffer instead of `append()` + slicing?**  
    *A:* Re-slicing grows/copies arrays continually causing GC allocations on hot paths. A fixed pre-allocated ring buffer runs in $O(1)$ space/time—delivering **`0 allocs/op`** (`101.1 ns/op`) in healthy `StateClosed` execution!
11. **Q11. Give an example where `ShouldTrip(err)` MUST return `false`.**  
    *A:* Client input validation errors (`400 Bad Request: negative transfer`), `ErrInsufficientFunds`, or expected business rejections—those prove the downstream service is *working properly*, not broken!
12. **Q12. How does Day 32 relate directly to Day 29's CAP / PACELC mental model?**  
    *A:* Core Ledger (`Day 30–31`) chooses **`CP` (`PC/EC`)**; auxiliary ML scoring (`Day 32`) chooses **`AP` (`PA/EL`)** via Circuit Breaker + rule fallback so fraud inference hiccups never halt payment checkout availability!
13. **Q13. Compare `ScoreStrict` vs `EvaluateWithFallback` inside `ResilientFraudScorer`.**  
    *A:* `ScoreStrict` propagates `ErrCircuitOpen` directly to callers demanding live ML verdicts (e.g., batch re-scoring); `EvaluateWithFallback` converts failures transparently into safe rule-based AP checkout decisions!
14. **Q14. What does `MinimumWindowSamples` guard against?**  
    *A:* Cold-start noise where the very 1st request returns a transient timeout (`1/1 = 100%` rate); requiring `>= MinimumWindowSamples` ensures statistically meaningful sampling before tripping!
15. **Q15. Explain Little's Law in one crisp production example.**  
    *A:* At $\lambda = 5,000\text{ TPS}$, lowering downstream failure wait time $W$ from `2.0s` (`10,000` pinned goroutines) down to `0.000001s` (`ErrCircuitOpen` in `635ns`) slashes active stalled concurrency from `10,000` down to `< 1` (`>99.99%` drop)!
16. **Q16. Why wrap `Client.ScoreTransaction` in `context.WithTimeout(..., 15ms)` inside `ScoreStrict`?**  
    *A:* Protects callers synchronously against silent infinite socket hangs so blocked connections unwind deterministically at `15ms` SLA!
17. **Q17. What happens if `ctx` passed by the HTTP client is ALREADY canceled before calling `Execute`?**  
    *A:* `Execute` checks `if ctxErr := ctx.Err(); ctxErr != nil` upfront cleanly and returns immediately without tripping downstream breaker counters falsely!
18. **Q18. How do you test 30-second cooldown expiration cleanly without slowing CI builds?**  
    *A:* Pass a thread-safe `fakeClock` via `Config.Now`; calling `clk.Advance(31 * time.Second)` advances time deterministically in nanoseconds!
19. **Q19. Could a slow call succeed (`err == nil`), yet STILL fail-count toward tripping the breaker?**  
    *A:* Yes! `isSlow := cb.cfg.SlowCallThreshold > 0 && elapsed > cb.cfg.SlowCallThreshold` marks `isDegraded = true` so `22ms` zombie stalls trip `OPEN` (`Stage CBR-D32-04`!) even without Go errors!
20. **Q20. Why track both `TripCount` and `RecoveryCount` inside `TelemetrySnapshot`?**  
    *A:* Seeing `TripCount = 14, RecoveryCount = 13` inside 10 minutes proves a **flapping dependency** (healing briefly only to re-trip!)—helping SREs tune cooldowns or scale ML pods!
21. **Q21. Does `Reset()` emit an `OnStateChange` event?**  
    *A:* Yes (`if from != StateClosed && hook != nil { hook(from, StateClosed, snap) }`), firing strictly outside `cb.mu` so dashboards stay accurate during operator manual overrides!
22. **Q22. How does `SimulatedFraudClient.Invocations()` prove `StateOpen` genuinely short-circuits downstream I/O?**  
    *A:* After sending `25` requests during outage (`FailureThreshold = 5`), asserting `client.Invocations() == 5` proves requests `#6` through `#25` **never even entered `ScoreTransaction()`**!
23. **Q23. What Prometheus metrics pair cleanly with NOVARIS Day 32?**  
    *A:* Gauge `novaris_circuit_breaker_state` (`0=Closed, 1=HalfOpen, 2=Open`), Counter `novaris_circuit_breaker_rejected_total`, Counter `novaris_fraud_fallback_used_total`, and Trip Counter `novaris_circuit_breaker_trips_total`.
24. **Q24. How will Phase 4 (`Weeks 7–8`, Python `fraud-ml`) connect into `ResilientFraudScorer`?**  
    *A:* Simply implement an HTTP/gRPC adapter satisfying `FraudScoringClient` and pass it into `NewResilientFraudScorer(httpClient, breaker, 15*time.Millisecond)`—zero changes to breaker or gateway pipeline needed!
25. **Q25. Summarize Day 32 in one Staff-level sentence.**  
    *A:* *"By isolating future Phase 4 Fraud ML scoring inside a lock-free, `0-alloc` `CLOSED -> OPEN -> HALF-OPEN` Circuit Breaker (`internal/resilience`) paired with SLA timeouts and rule-based AP fallback, NOVARIS prevents downstream ML outages from ever cascading into gateway collapse."*

---

### 11B. Complete Walkthrough of `circuit_breaker_test.go`, `fraud_scorer_test.go` & `circuitbreaker_day32_test.go`

1. **[`services/gateway/internal/resilience/circuit_breaker_test.go`](../../../services/gateway/internal/resilience/circuit_breaker_test.go):**  
   Verifies exact transition array `["CLOSED->OPEN", "OPEN->HALF_OPEN", "HALF_OPEN->OPEN", "OPEN->HALF_OPEN", "HALF_OPEN->CLOSED"]`, sliding-window `3/6 = 50%` slow-call tripping, concurrent `HalfOpenMaxProbes = 1` enforcement via channel barrier (`probeStarted` / `releaseProbe`), `ShouldTrip` validation filter, and 50-goroutine concurrent stampede shielding!
2. **[`services/gateway/internal/resilience/fraud_scorer_test.go`](../../../services/gateway/internal/resilience/fraud_scorer_test.go):**  
   Proves healthy scoring (`$25 -> CLEARED`, `$15,000 -> DECLINED`), outage shielding (`client.Invocations()` stops cleanly at `5` across `25` checkouts), fallback heuristic correctness (`$30 -> CLEARED`, `$7,500 -> REVIEW`), and clean recovery back to `StateClosed` post-cooldown!
3. **[`services/gateway/circuitbreaker_day32_test.go`](../../../services/gateway/circuitbreaker_day32_test.go):**  
   Integration MasterSuite certifying full FSM sequence, ML 503 outage protection, `>8ms` slow-call timeout tripping, and direct `streaming.FeatureVector` (`PayerTxCount5m=15`, `PayerVelocitySpike=true`) integration + `BenchmarkDay32_CircuitBreakerClosedVsOpen`!

---

### 11C. Architectural Trade-Off Analysis ("Fail-Open Fallback vs. Fail-Closed Halt for Fraud Scoring")

| Strategy When `fraud-ml` Breaker Trips `OPEN` | Checkout Availability | Fraud Exposure Risk | Chosen in NOVARIS? |
| :--- | :---: | :---: | :---: |
| **Pure Fail-Closed (`Reject 100% of Checkouts With HTTP 503`)** | ❌ `0%` uptime (total bank halt!) | Minimal | ❌ Rejected (`breaks checkout SLAs whenever ML pod blinks`) |
| **Blind Fail-Open (`Approve `$100,000` Wires Unchecked`)** | `100%` | ❌ Severe fraud hole | ❌ Rejected (`unsafe for high-risk spikes`) |
| **Tiered AP Heuristic Fallback (`EvaluateWithFallback`)** | **`100%` safe uptime (`<1ms`)** | **Mitigated (`$5K+` & velocity spikes $\to$ `REVIEW`!)** | 🏆 **CHOSEN (`Day 32 Standard`)** |

---

### 11D. Step-by-Step Hands-On Beginner Practical Laboratories (Labs A–D)

* **Lab A — Watch All 5 Circuit Breaker Stages Trip & Heal Live (`< 25ms`):**
  ```powershell
  go run ./services/gateway/cmd/verifybreaker
  ```
* **Lab B — Inspect Machine-Readable CI Telemetry JSON:**
  ```powershell
  go run ./services/gateway/cmd/verifybreaker -json
  ```
* **Lab C — Run Unit + Master Integration Suites Verbosely:**
  ```powershell
  go test -v -count=1 ./services/gateway/internal/resilience/... ./services/gateway/cmd/verifybreaker
  go test -v -count=1 -run TestDay32_CircuitBreakerMasterSuite ./services/gateway
  ```
* **Lab D — Benchmark Healthy (`0 allocs`) vs Tripped `OPEN` (`635ns`) Latency:**
  ```powershell
  go test -bench=BenchmarkDay32_CircuitBreakerClosedVsOpen -benchmem -run=^$ ./services/gateway
  ```

---

### 11E. Production SRE Telemetry & Prometheus Alert Rules (`Open`, `SlowCalls`, `FallbackRate`)

```yaml
groups:
  - name: novaris.phase3.circuit_breaker
    rules:
      - alert: FraudCircuitBreakerOpened
        expr: novaris_circuit_breaker_state{name="fraud-ml-onnx"} == 2
        for: 30s
        labels:
          severity: critical
        annotations:
          summary: "Fraud ML Circuit Breaker tripped OPEN (Fail-Fast Fallback Active)"
          description: "Downstream fraud-ml inference failed SLA or threw 503s. Check Python ONNX pod health; high-risk payments are automatically held in REVIEW."

      - alert: FraudCircuitBreakerFlapping
        expr: increase(novaris_circuit_breaker_trips_total{name="fraud-ml-onnx"}[10m]) >= 3
        for: 0m
        labels:
          severity: warning
        annotations:
          summary: "Fraud ML Circuit Breaker is flapping (repeated Open/Half-Open cycles)"
          description: "Increase CooldownTimeout or scale up fraud-ml inference replicas before re-closing."
```

---

### 11F. Deep-Dive CS Mechanics: Mutex Released Before I/O, Ring Buffer O(W), & Ordered `OnStateChange` Hooks

1. **Zero-Lock Downstream Execution (`beforeCall` $\to$ Unlock $\to$ `fn(ctx)` $\to$ `afterCall`):** Mutex contention only spans ~40ns integer updates; network sockets never block sibling goroutines.
2. **Wait-Free Virtual Clock Testing (`Config.Now`):** Injecting a custom timestamp provider lets deterministic unit tests validate 30-second cooldown expiration (`clk.Advance(31 * time.Second)`) cleanly in `0.00s`.
3. **Synchronous Causal Listener Dispatch:** Returning `(promoted, snap, hook)` cleanly from `maybePromoteOpenToHalfOpenLocked` lets callers unlock `cb.mu` first and fire listeners in strict causal chronological order (`CLOSED->OPEN` always arrives strictly before `OPEN->HALF_OPEN`!).

---

### 11G. Full Annotated Reference of Day 32 Public APIs & Errors (`resilience`)

| Symbol | Role | Key Guarantee / Field |
| :--- | :--- | :--- |
| **`ErrCircuitOpen`** | Fail-fast sentinel | Returned immediately without running `fn(ctx)` while `StateOpen`. |
| **`ErrHalfOpenProbeLimitReached`** | Stampede shield | Protects recovering service from >`HalfOpenMaxProbes` concurrent callers. |
| **`StateClosed` / `StateOpen` / `StateHalfOpen`** | FSM State strings | Canonical `"CLOSED"`, `"OPEN"`, `"HALF_OPEN"` telemetry labels. |
| **`Execute[T](cb, ctx, fn)`** | Generic wrapper | Runs `fn(ctx)` outside lock; accounts latency + errors + trips cleanly. |
| **`TelemetrySnapshot`** | Live metrics struct | Exposes `State`, `TripCount`, `RecoveryCount`, `TotalSlowCalls`, `TotalRejectedOpen`. |
| **`ResilientFraudScorer`** | Future Fraud-ML shell | Enforces `callTimeout` + breaker + AP fallback (`CLEARED` / `REVIEW`). |
| **`SimulatedFraudClient`** | Fault injector | Dynamically flips `FaultHealthy`, `FaultDownstream503`, `FaultLatencyTimeout`. |

---

### 11H. Queueing Theory Math: Why a 2-Second Downstream Hang Destroys a 5,000 TPS Gateway (Little's Law)

Compare exact steady-state concurrent goroutines ($L = \lambda \times W$) at $\lambda = 5,000\text{ requests/sec}$:
* **Healthy Baseline (`Closed`):** $W = 10\text{ ms} = 0.01\text{ s} \implies L = 5,000 \times 0.01 = \mathbf{50\text{ concurrent requests}}$ (tiny ~1MB footprint!).
* **ML Pod Frozen Without Breaker:** $W = 2\text{ s} \implies L = 5,000 \times 2.0 = \mathbf{10,000\text{ stalled sockets & goroutines}}$ (`gateway hangs globally!`).
* **ML Pod Frozen WITH Day 32 Circuit Breaker (`OPEN`):** $W = 635.6\text{ ns} = 6.356 \times 10^{-7}\text{ s} \implies L = 5,000 \times 6.356 \times 10^{-7} \approx \mathbf{0.003\text{ concurrent requests}}$ (`instant sub-microsecond resilience!`).

---

### 11I. Side-by-Side Architecture Comparison: Naive HTTP Retry vs. Day 32 Circuit Breaker Shell

| Metric During Downstream Outage | Naive HTTP Timeout + 3 Retries | Day 32 Circuit Breaker (`EvaluateWithFallback`) |
| :--- | :--- | :--- |
| **Traffic Sent to Struggling ML Pod** | **$3\times$ (`15,000 req/s` DDoS)** | **`0 req/s` (`+ 1 probe per cooldown`)!** |
| **Checkout API Latency (`P99`)** | `3 x Timeout` (`~6,000 ms` hang) | **`0.0006 ms` (`635 ns`) + instant rule fallback!** |
| **Gateway Memory / Socket Safety** | Exhausts file descriptors cleanly | Completely flat memory & zero hung sockets |
| **Recovery Visibility** | Blind (`spams errors until restart`) | Self-heals via `HALF_OPEN` probes + `RecoveryCount` telemetry |

---

### 11J. Cumulative Phases 1–3 Trajectory (`Days 01–32`) & Outlook to Week 5 Load Testing (`Day 33`)

```mermaid
flowchart LR
    P12["🏛️⚡ Phases 1–2 (Days 01–28)\nVault Ledger + Kafka Spine + >5K TPS"] --> D29["🧠 Day 29: CAP & PACELC Theory\nADR-0012 + verifycap"]
    D29 --> D30["🔒 Day 30: Redlock Refinement\nLock Survives Instance Restarts"]
    D30 --> D31["🔄 Day 31: OCC Refinement\nConflicts Resolved Without Data Loss"]
    D31 --> D32["📍 TODAY — Day 32: Circuit Breaker\nCLOSED -> OPEN -> HALF_OPEN Shell\nBreaker Trips on Simulated Failures!"]
    D32 --> D33["🚀 Day 33 (Next): Load Testing Setup\nRepeatable k6 End-to-End Scripts\nTesting Redlock + OCC + Breaker Together!"]
```

---

### 11K. Beginner Guide to Decoding `BenchmarkDay32_CircuitBreakerClosedVsOpen` (`89.70 ns/op | 0 allocs`)

```text
BenchmarkDay32_CircuitBreakerClosedVsOpen/Closed_Healthy-16               13231329       89.70 ns/op      0 B/op      0 allocs/op
BenchmarkDay32_CircuitBreakerClosedVsOpen/Open_FailFastShortCircuit-16     2020213      510.0 ns/op     208 B/op      5 allocs/op
```
1. **`Closed_Healthy-16` (`89.70 ns/op | 0 B/op | 0 allocs/op`):** Over **`11.1 million` executions per second per core** with **ZERO heap allocations**—wrapping Phase 4 Fraud ML inside `CircuitBreaker` adds literally **0.00009 ms** overhead to healthy checkouts!
2. **`Open_FailFastShortCircuit-16` (`510.0 ns/op`):** Rejects nearly **2.0 million blocked calls/sec** per core in sub-microsecond time without opening a single TCP connection!

---

### 11L. 30-Minute Guided Code-Reading Path Across Day 32 Files

1. **Minute 0–8:** Read [`services/gateway/cmd/verifybreaker/main.go`](../../../services/gateway/cmd/verifybreaker/main.go) for visual stages `CBR-D32-01..05`.
2. **Minute 8–18:** Read [`services/gateway/internal/resilience/circuit_breaker.go`](../../../services/gateway/internal/resilience/circuit_breaker.go) (`Execute[T]`, `beforeCall`, `afterCall`, `recordWindowLocked`).
3. **Minute 18–24:** Read [`services/gateway/internal/resilience/fraud_scorer.go`](../../../services/gateway/internal/resilience/fraud_scorer.go) (`ResilientFraudScorer`, `EvaluateWithFallback`).
4. **Minute 24–30:** Read [`circuit_breaker_test.go`](../../../services/gateway/internal/resilience/circuit_breaker_test.go), [`fraud_scorer_test.go`](../../../services/gateway/internal/resilience/fraud_scorer_test.go) & [`circuitbreaker_day32_test.go`](../../../services/gateway/circuitbreaker_day32_test.go).

---

### 11M. Full Annotated Trace of One Outage Lifecycle (`t=0s` → Trip → Short-Circuit → Probe Failure → Full Heal)

1. **`t = 0.000s` (`CLOSED`):** Calls `#1`, `#2`, `#3` hit failing Fraud ML (`503`). `ConsecutiveFailures` hits `FailureThreshold (3)` $\to$ `afterCall` triggers `tripToOpenLocked()`, sets `openedAt = t0`, fires `OnStateChange("CLOSED", "OPEN")`.
2. **`t = 0.001s`–`9.999s` (`OPEN`):** Calls `#4..#23` invoke `Execute` $\to$ `beforeCall()` sees `now < t0 + 10s` $\implies$ immediately returns `ErrCircuitOpen` in `635ns` (`downstreamHits` stays **frozen at `3`**!). `EvaluateWithFallback` converts every call smoothly to `CLEARED` or `REVIEW` (`FallbackUsed=true`).
3. **`t = 11.000s` (`HALF_OPEN` Probe Fails):** Clock passes cooldown; `beforeCall()` promotes `OPEN -> HALF_OPEN` (`OnStateChange`), admits strictly `1` canary probe (`halfOpenInFlight = 1`). Fraud ML still throws `503` $\implies$ `afterCall` sees `admittedState == StateHalfOpen && isDegraded` $\implies$ immediately calls `tripToOpenLocked(t11)`, firing `HALF_OPEN -> OPEN`!
4. **`t = 22.000s` (`HALF_OPEN` $\to$ `CLOSED` Heal!):** Cooldown #2 expires; Fraud ML recovered cleanly (`200 OK`, `4ms`). Probe #1 & Probe #2 pass cleanly (`ConsecutiveSuccesses == HalfOpenSuccessTarget (2)`), `afterCall` invokes `resetToClosedLocked(t22, true)`, incrementing `RecoveryCount = 1` and emitting `HALF_OPEN -> CLOSED`!

---

### 11N. Configuration Cheat Sheet: Tuning Thresholds, Sliding Windows & Half-Open Probes Without False Alarms

| Parameter | NOVARIS Fraud ML (`DefaultConfig`) | What Happens If Too Small | What Happens If Too Large |
| :--- | :---: | :--- | :--- |
| **`FailureThreshold`** | `5` consecutive | Occasional transient jitter trips `OPEN` prematurely | Slow detection (`gateway absorbs 50x hangs before tripping`) |
| **`SlidingWindowSize` / `MinSamples`** | `10` window / `5` min | `1/1` single network blip trips globally on startup | Takes dozens of seconds of outages before reacting |
| **`FailureRateThreshold`** | `0.50` (`50%`) | Hair-trigger flips under brief bursts | Keeps calling a half-dead cluster losing 45% of requests |
| **`CooldownTimeout`** | `15–30 s` | Probes dead pods too aggressively before reboot finishes | Holds fallback active slightly longer than needed post-fix |
| **`HalfOpenMaxProbes` / `SuccessTarget`** | `1` probe / `2` wins | Too many probes flood recovering ONNX weights | Requires long warmup trickle before full closure |

---

### 11O. Complete Beginner Line-by-Line Dissection of `fraud_scorer.go` & Constructor Defensive Guards

If you are brand new to production Go microservices, the **Resilient Fraud Scorer shell** in [`services/gateway/internal/resilience/fraud_scorer.go`](../../../services/gateway/internal/resilience/fraud_scorer.go) is one of the cleanest real-world patterns you can study. Let us walk through **every single design trick** inside it as if we are reading it together in a pair-programming session!

#### 1. Why Does `NewResilientFraudScorer` Inject Interfaces Instead of HTTP Clients?
Notice our constructor signature:
```go
type FraudScoringClient interface {
    ScoreTransaction(ctx context.Context, req FraudScoreRequest) (FraudScoreResponse, error)
}

func NewResilientFraudScorer(
    client FraudScoringClient,
    breaker *CircuitBreaker,
    callTimeout time.Duration,
) (*ResilientFraudScorer, error)
```
Why did we pass an **interface** (`FraudScoringClient`) instead of hardcoding `http.Post("http://fraud-ml:8080/score")`?
* **Dependency Inversion Principle (Clean Architecture):** Today (Day 32, Phase 3), the Python ML service does not exist yet—only its architectural contract (`ADR-0011`) exists. By programming against a 1-method Go interface:
  1. In **tests**, we plug in `SimulatedFraudClient`, which runs 100% offline in memory with deterministic fault modes (`FaultHealthy`, `FaultDownstream503`, `FaultLatencyTimeout`) and zero flaky sockets!
  2. In **Phase 4 production**, we write a tiny 40-line `HTTPFraudClient` or `GRPCFraudClient` that implements `ScoreTransaction(...)`, pass it into the *exact same* `NewResilientFraudScorer`, and **not a single line of our circuit breaker, timeout, fallback, or unit tests needs to change!**
* **Fail-Fast Nil Guards:** Notice lines 83–88 check `client == nil` and `breaker == nil` immediately at startup (`NewResilientFraudScorer`) instead of waiting until 3:00 AM during a traffic spike to crash with a `nil pointer dereference` panic!
* **Self-Healing Timeout Default:** If a caller forgets to pass a timeout (`callTimeout <= 0`), the constructor safely clamps it to `15 * time.Millisecond`, matching NOVARIS's ADR-0011 SLA budget.

#### 2. How `ScoreStrict` Bounds Hanging Calls Without Deadlocking
Look closely at `ScoreStrict`:
```go
func (s *ResilientFraudScorer) ScoreStrict(ctx context.Context, req FraudScoreRequest) (FraudScoreResponse, error) {
    return Execute(s.breaker, ctx, func(opCtx context.Context) (FraudScoreResponse, error) {
        cCtx, cancel := context.WithTimeout(opCtx, s.callTimeout)
        defer cancel()

        resp, err := s.client.ScoreTransaction(cCtx, req)
        if err != nil {
            return FraudScoreResponse{}, err
        }
        resp.BreakerState = StateClosed
        if resp.Source == "" {
            resp.Source = "ml-onnx-model"
        }
        return resp, nil
    })
}
```
Notice the subtle two-layer context design here:
1. **`opCtx` (Caller Context):** If the shopper closed their mobile browser tab and disconnected (`ctx` cancelled), the inner child `cCtx` inherits that cancellation immediately—we stop wasting CPU on abandoned payments!
2. **`cCtx` (`15ms` Child SLA Timeout):** Even if the caller forgot a timeout (e.g., passed `context.Background()`), `context.WithTimeout(opCtx, s.callTimeout)` creates a tight `15ms` fuse around *only* this single inference attempt. When a Python ONNX worker stalls for `40ms`, `cCtx.Done()` fires at `15ms`, `ScoreTransaction` aborts, `Execute` sees the returned error, increments `ConsecutiveFailures`, and trips the breaker `OPEN`!
3. **`defer cancel()`:** In Go, creating a timer-backed `WithTimeout` without calling `cancel()` leaks a timer object inside the Go runtime until the full deadline expires. Putting `defer cancel()` on the very next line guarantees zero timer leaks even at 10,000 TPS!

#### 3. How `EvaluateWithFallback` Encodes Business Safety During ML Outages (Day 29 AP Trade-Off in Action!)
Recall from **Day 29 (CAP Theorem)** that during a network partition or ML cluster crash, a payment gateway must decide whether to **halt completely (CP)** or **degrade gracefully (AP)**. Look at `EvaluateWithFallback`:
```go
func (s *ResilientFraudScorer) EvaluateWithFallback(ctx context.Context, req FraudScoreRequest) FraudScoreResponse {
    resp, err := s.ScoreStrict(ctx, req)
    if err == nil {
        return resp
    }

    // Deterministic safe fallback preserving checkout uptime while quarantining risky anomalies:
    decision := DecisionCleared
    score := 12.0
    if req.AmountCents >= 500000 || req.Velocity5M >= 10 {
        decision = DecisionReview
        score = 75.0
    }

    return FraudScoreResponse{
        TransactionID: req.TransactionID,
        RiskScore:     score,
        Decision:      decision,
        FallbackUsed:  true,
        BreakerState:  s.breaker.State(),
        Source:        "circuit-fallback-guard",
    }
}
```
Why is this rule-based guard **financially smarter** than a blind `"approve everything"` or `"decline everything"` fallback?
* If you blindly **DECLINE everything (`Fail-Closed`)**: a 10-minute Python pod restart costs NOVARIS 100% of merchant revenue and sparks urgent PagerDuty customer escalations!
* If you blindly **APPROVE everything (`Naive Fail-Open`)**: cyber attackers quickly learn they can DDoS your Fraud ML pods with garbage payloads to trip the breaker, and then drain multi-million-dollar high-velocity stolen cards unchecked while ML is down!
* **Balanced Bounded-Risk Fallback:** Low-value, low-velocity normal consumer purchases (`< \$5,000` AND `< 10 tx / 5m`) continue clearing seamlessly (`DecisionCleared`, `FallbackUsed=true`), keeping `~98%` of everyday commerce uninterrupted, while any anomalous high-ticket or rapid-fire burst (`>= \$5,000` OR `Velocity5M >= 10`) is automatically held in **`DecisionReview` (`75.0`)** for asynchronous human/post-outage re-scoring!

#### 4. Preventing Timer Heap Leaks Inside `SimulatedFraudClient`
Look at lines 202–210 of `fraud_scorer.go`:
```go
if lat > 0 {
    timer := time.NewTimer(lat)
    select {
    case <-ctx.Done():
        timer.Stop()
        return FraudScoreResponse{}, fmt.Errorf("fraud-ml upstream timeout after %v: %w", lat, ctx.Err())
    case <-timer.C:
    }
}
```
Beginners often write `case <-time.After(lat):` inside a `select`. That is an infamous Go memory trap under load: if `ctx.Done()` fires first (for example, at `15ms` when `lat = 5s`), `time.After(5s)` keeps its timer alive in memory for the full `5 seconds`! By calling `time.NewTimer(lat)` and explicitly running **`timer.Stop()`** in the `ctx.Done()` branch, the simulator cleans up every cancelled wait instantaneously.

#### 5. Constructor Self-Healing Defaults (`withDefaults`) in `circuit_breaker.go`
Beginners often ask: *"What happens if someone constructs `Config{Name: "payments"}` and forgets to fill in `CooldownTimeout` or `HalfOpenMaxProbes`?"*
Rather than silently setting `CooldownTimeout = 0` (which would cause the breaker to flip `OPEN -> HALF_OPEN` instantaneously on the very next nanosecond!) or dividing by zero in failure-rate math, `withDefaults` enforces safe production bounds automatically:
* Empty `Name` defaults to `"unnamed-breaker"`.
* `FailureThreshold <= 0` defaults to `5` consecutive errors.
* `CooldownTimeout <= 0` defaults to `30 * time.Second`.
* `HalfOpenMaxProbes <= 0` defaults to `1` probe (strictly preventing thundering-herd stampedes).
* `HalfOpenSuccessTarget <= 0` defaults to `2` consecutive healthy probes.
* `MinimumWindowSamples > SlidingWindowSize` clamps cleanly down to `SlidingWindowSize` (and defaults `MinimumWindowSamples` to `SlidingWindowSize` if omitted).
* `Now == nil` defaults cleanly to `time.Now`.

---

### 11P. Master Resilience Decision Matrix — Timeout vs. Retry vs. Circuit Breaker vs. Fallback vs. Redlock vs. OCC

One of the hardest skills for junior engineers is knowing **when to reach for which concurrency or resilience pattern**—and, even more importantly, **in what order to stack them**! Let us unify everything built across **Days 29, 30, 31, and 32** into one single mental model.

```mermaid
flowchart TD
    IN["Incoming Payment Checkout<br/>(Go API Gateway)"] --> T["1. Request Context Timeout<br/>(Bounds worst-case wait)"]
    T --> CB{"2. Circuit Breaker Guard<br/>(Is downstream ML healthy?)"}

    CB -- "State = OPEN<br/>(Short-circuit ~635 ns)" --> FB["3. AP Degraded Fallback<br/>(Day 32 EvaluateWithFallback:<br/>Low risk -> CLEARED | Anomaly -> REVIEW)"]
    CB -- "State = CLOSED or<br/>1 HALF_OPEN Probe" --> ML["Call Python Fraud ML<br/>(<15ms SLA Budget)"]

    ML -- "Succeeds in <15ms" --> LOCK["4. Redis Redlock / Fencing<br/>(Day 30: Exclusive Ledger Worker<br/>survives crash + lease expiry)"]
    ML -- "Error / Timeout >= Threshold" --> TRIP["Trip Breaker OPEN<br/>(Starts Cooldown Timer)"] --> FB

    LOCK --> DB["5. Postgres MVCC Write +<br/>OCC Auto-Retry Loop<br/>(Day 31: Retry Version Conflicts<br/>with Jittered Backoff)"]
    DB --> DONE["Final Consistent Ledger Commit<br/>(Zero Lost Updates, High Uptime)"]

    style CB fill:#1f6feb,stroke:#fff,color:#fff
    style FB fill:#9e6a03,stroke:#fff,color:#fff
    style LOCK fill:#2ea043,stroke:#fff,color:#fff
    style DB fill:#8957e5,stroke:#fff,color:#fff
```

#### Critical Engineering Rule: **Breaker MUST Wrap Retry (NOT Retry Wrapping Breaker!)**
Pay careful attention to the ordering rule in real systems:
* **WRONG Order (`Retry` outside -> `Breaker` inside, OR naive `Retry` without a `Breaker`):** If an outage starts and your Retry loop blindly retries 3 times per caller, `5,000` users send `15,000` doomed RPCs into a dead service. Wait: even if `Breaker` is *inside* `Retry`, retries 2 and 3 just hit an already-`OPEN` breaker needlessly!
* **RIGHT Order (`Retry` wraps only *transient* single-node blips when appropriate, OR `Circuit Breaker` sits outside non-idempotent / overloaded RPC boundaries to abort retries immediately once `ErrCircuitOpen` is returned!):** Specifically, if you EVER combine retry + circuit breaker:
  1. Never retry when `errors.Is(err, resilience.ErrCircuitOpen)`! Retrying a fast-failed open breaker wastes CPU and defeats the entire purpose of fast failing.
  2. Never retry against an overloaded latency timeout (`DeadlineExceeded`) without exponential backoff + jitter—otherwise you cause a Retry Storm Self-DoS.
  3. Notice how cleanly NOVARIS separates concerns:
     * **Postgres OCC (`Day 31`):** Retries *are* safe and ideal because an OCC version mismatch takes `< 1 ms` in an already-healthy Postgres engine and only reflects two healthy shoppers colliding on the same row.
     * **Fraud ML Service (`Day 32`):** Uses **NO blind retries** when `ML` is timing out/returning `503`—instead, the **Circuit Breaker** absorbs the failure count, trips `OPEN`, shields the ML cluster with `0` traffic during reboot cooldown, and serves sub-microsecond deterministic fallback rules!

| Protection Pattern | NOVARIS Day | What Failure Mode It Solves | What Failure Mode It CANNOT Solve |
| :--- | :---: | :--- | :--- |
| **Per-Call Timeout (`context.WithTimeout`)** | Day 32 | Stops an individual hung socket from blocking forever (`>15ms`) | Does NOT stop the next 10,000 shoppers from hitting the same broken ML service! |
| **Circuit Breaker (`resilience.CircuitBreaker`)** | Day 32 | Stops sending traffic to an already-broken dependency (**Cascade Shielding + Auto Probe**) | Does NOT prevent concurrent wallet balance races inside Postgres (`need OCC/Locks`) |
| **Rule-Based Fallback (`EvaluateWithFallback`)** | Day 32 | Keeps merchant checkouts running safely while ML is offline (**AP Degradation**) | Not as nuanced as full deep-learning behavioral graph embeddings (`only interim guard`) |
| **Optimistic Concurrency Control (`occ`)** | Day 31 | Resolves simultaneous row updates via `version` CAS + auto-retry (`0 lost updates`) | Deadly if used to blindly retry against a crashed external microservice (`Retry Storm`) |
| **Distributed Lock / Redlock (`lock`)** | Day 30 | Ensures mutual exclusion across multiple worker containers for scheduled sweeps/payouts | Cannot fix a sluggish external AI inference endpoint (`locks just pile up behind it`) |
| **Idempotency Keys (`Phase 1`)** | Phase 1 | Prevents double charging if the user clicks "Pay" twice or retries the exact request | Does not protect downstream microservice thread pools from hanging ML inference |

---

### 11Q. Phase 4 Production Integration Blueprint (`services/fraud-ml` -> `ResilientFraudScorer` -> Ledger)

A great beginner question is: *"We built `FraudScoringClient` cleanly in Go today, **how does it actually plug into our Python ONNX/XGBoost Fraud ML service in Phase 4** without rewriting Day 32's safety shell?"*

Below is the exact production integration recipe our codebase is designed for (**matching `services/fraud-ml/README.md` & `ADR-0011`**):

1. **Step 1 — Keep `internal/resilience` Untouched:** Neither `circuit_breaker.go` nor `fraud_scorer.go` imports any `net/http` or Kafka libraries, keeping them zero-dependency and rock solid.
2. **Step 2 — Add a Thin Transport Adapter (`services/gateway/internal/clients/fraud_http_client.go` in Phase 4):**
   * Implements `resilience.FraudScoringClient`:
     ```go
     // Future Phase 4 production adapter (implements resilience.FraudScoringClient):
     func (c *HTTPFraudClient) ScoreTransaction(ctx context.Context, req resilience.FraudScoreRequest) (resilience.FraudScoreResponse, error) {
         // 1. Marshal FraudScoreRequest (including streaming.FeatureVector velocity counts) -> JSON / Protobuf
         // 2. HTTP POST to http://fraud-ml:8080/v1/score with c.httpClient.Do(httpReq.WithContext(ctx))
         // 3. Map HTTP 4xx -> wrap in ValidationError (so ShouldTrip skips tripping on bad client data!)
         // 4. Map HTTP 5xx / network error / context timeout -> return error (so CircuitBreaker counts + trips!)
     }
     ```
3. **Step 3 — Enforce ADR-0011 Score Bands Uniformly:**
   * Regardless of whether the answer came live from Python ONNX (`FallbackUsed = false`, `Source = "ml-onnx-model"`) OR from Day 32's offline safety guard (`FallbackUsed = true`, `Source = "circuit-fallback-guard"`), downstream Checkout Handlers evaluate the exact same **`Decision`** enum:
     * **`CLEARED` (`Score < 70`):** Proceed straight to Ledger Settlement (`Day 30 Redlock` + `Day 31 OCC`).
     * **`REVIEW` (`70 <= Score < 90`):** Persist transaction in `PENDING_MANUAL_REVIEW` queue and alert compliance without dropping customer data.
     * **`DECLINED` (`Score >= 90`):** Reject high-confidence stolen-card fraud immediately before ledger debit.
4. **Step 4 — Expose State Gauge to Grafana (`Day 33–36 Observability`):**
   * Pass an `OnStateChange` hook inside `resilience.Config` that publishes `novaris_circuit_breaker_state{service="fraud-ml"}` (`0=CLOSED`, `1=OPEN`, `2=HALF_OPEN`) and `novaris_fraud_fallback_total` counters directly into Prometheus!

---

### 11R. Beginner Glossary of 20 Core Circuit Breaker & Fault-Tolerance Terms

| # | Term | Plain-English Beginner Definition |
| :-: | :--- | :--- |
| **1** | **Brownout** | A partial failure where a downstream server does not crash cleanly (`Connection Refused`)—instead it stays up and stalls slowly (`2,000ms+`), quietly starving callers. |
| **2** | **Cascading Failure** | When one sick backend (`Fraud ML`) stalls upstream callers (`API Gateway`), which then crash from exhausted threads/sockets, taking down healthy databases and web UIs next! |
| **3** | **Circuit Breaker (`FSM`)** | A 3-state wrapper (`CLOSED`, `OPEN`, `HALF_OPEN`) modeled after an electrical house breaker that stops calling failing dependencies before your whole server burns down. |
| **4** | **`CLOSED` State** | Healthy green-light mode: every request passes straight through to the downstream service while failures and slow calls are quietly monitored. |
| **5** | **`OPEN` State** | Tripped protective cutoff mode: every request immediately fails fast in nanoseconds (`ErrCircuitOpen`) without touching the broken downstream network socket! |
| **6** | **`HALF_OPEN` State** | Cautious recovery testing mode after cooldown expires: allows only a small capped quota of canary probes (`1–2`) to verify downstream health before fully reopening traffic. |
| **7** | **Cooldown Timeout** | How long the breaker refuses traffic in `OPEN` state (e.g., `15s` or `30s`), buying the broken service breathing room to restart pods, clear queues, or warm ONNX models. |
| **8** | **Fail-Fast** | Rejecting a doomed call in `< 1 microsecond` with `ErrCircuitOpen` instead of burning `15–5,000 ms` blocking on an unresponsive socket. |
| **9** | **AP Graceful Fallback** | Switching to an alternate safe local path when live ML fails (`EvaluateWithFallback`: clear low-risk traffic, hold `$5,000+` or `Velocity >= 10` anomalies for `REVIEW`). |
| **10** | **Fail-Open vs. Fail-Closed** | Two fallback philosophies: `Fail-Open` lets traffic continue under degraded local rules (**Availability priority**); `Fail-Closed` hard-blocks traffic when safety checks cannot run (**Strict Consistency/Risk priority**). |
| **11** | **Gray Failure** | A stealthy partial outage (e.g., 55% of requests time out or fail intermittently) that misses a naive "5 consecutive errors" counter—caught cleanly by our **Sliding Window Failure Rate**! |
| **12** | **Circular Ring Buffer** | A fixed-size pre-allocated array (`window []bool`) wrapping index `pos = (pos + 1) % size` that tracks the latest $W$ request outcomes with **O(1) space and zero garbage collection churn**. |
| **13** | **Slow Call Rate** | Treating valid responses whose latency exceeds `SlowCallThreshold` (e.g., `> 15ms`) as SLA failures inside the sliding window—protecting latency even when HTTP codes say `200 OK`! |
| **14** | **Half-Open Thundering Herd** | The dangerous bug where 1,000 waiting goroutines simultaneously wake up when cooldown expires and stampede a fragile just-rebooted ML pod—blocked by `halfOpenInFlight >= HalfOpenMaxProbes`! |
| **15** | **Little's Law ($L = \lambda \times W$)** | Fundamental queueing law proving concurrency demand ($L$) equals arrival rate ($\lambda$) multiplied by wait duration ($W$)—explaining why slow hangs blow up server RAM. |
| **16** | **Retry Storm (Self-DoS)** | When clients blindly retry failing calls against a dying server, multiplying incoming traffic 3x–10x and preventing the dependency from ever recovering cleanly. |
| **17** | **`ShouldTrip` Predicate** | A filter callback distinguishing true downstream system outages (`503`, `timeout` -> **trip breaker**) from bad user input (`400 Bad Request` -> **do NOT blame or trip ML!**). |
| **18** | **Lock-Free I/O Rule** | Never hold `cb.mu.Lock()` while running user network functions or `OnStateChange` hooks—otherwise one slow HTTP call freezes every unrelated goroutine calling `State()`. |
| **19** | **Virtual Clock (`WithClock`)** | Injecting a controllable `func() time.Time` into `Config.Now` so unit tests advance through `30s` cooldown windows in **0.0001 milliseconds** without flaky `time.Sleep()` calls! |
| **20** | **Dependency Inversion** | Having high-level gateway code depend on an abstract Go interface (`FraudScoringClient`) instead of concrete HTTP sockets, enabling offline fault simulation today and drop-in Phase 4 Python ML tomorrow. |

---

### 11S. Complete Beginner Checklist: Production-Ready Circuit Breaker Verification Before Shipping

Before deploying any new external integration (Phase 4 Python ML, external bank ACH rails, webhook dispatchers, or KYC identity providers) behind a `resilience.CircuitBreaker` in NOVARIS, run through this **10-point principal engineering pre-flight audit**:

1. **Dedicated Breaker Per Dependency (Blast-Radius Isolation):**
   Never share a single `CircuitBreaker` instance across unrelated downstreams (e.g., Fraud ML vs. Settlement Bank Webhook). If Fraud ML stalls, Webhook dispatchers must remain `CLOSED` and healthy!
2. **Tight Per-Call SLA Timeout Below Upstream Gateway Deadline:**
   Always wrap the inner call (`ScoreStrict`) with `context.WithTimeout` (`15 ms` for ML) so hung TCP connections abort fast instead of occupying sockets for Linux's default `127-second` SYN/read timeout.
3. **Never Hold `cb.mu.Lock()` Across Network Calls:**
   Confirm `beforeCall()` unlocks *before* `fn(ctx)` runs, and `afterCall()` re-acquires the lock only for nanosecond counter/ring-buffer writes (`89.70 ns/op` overhead).
4. **Separate Client Input Errors from Server Faults via `ShouldTrip`:**
   Validate that HTTP `400/404/422` validation failures and explicit user disconnects (`context.Canceled`) return `false` from `ShouldTrip` so one buggy client cannot trip the breaker globally.
5. **Enforce `HalfOpenMaxProbes = 1` (or `<= 2`) Against Fragile Warm-Up Pods:**
   Guarantee concurrent callers hitting an expired cooldown do NOT trigger a thundering herd against cold caches or JIT-compiling ONNX weights.
6. **Reset Both Counters AND Sliding Ring Buffer When Returning `CLOSED`:**
   Verify `resetToClosedLocked()` zeroes `consecutiveFailures` AND clears `windowLen = 0` so old errors from before the outage cannot immediately re-trip a healthy service on its very first minor hiccup.
7. **Require `MinimumWindowSamples` Before Computing Percentage Failure Rates:**
   Prevent statistical false positives where `1` single timeout out of `1` startup request yields `1 / 1 = 100%` error rate and locks out an otherwise healthy service.
8. **Design Business-Safe Degraded Fallback (`EvaluateWithFallback`):**
   Ensure degraded fallback neither halts low-risk merchant revenue (`DecisionCleared` for `< \$5,000` & velocity `< 10`) nor blindly approves whale/velocity attacks (`DecisionReview` quarantine).
9. **Emit Synchronous Lock-Free State Transition Telemetry (`OnStateChange`):**
   Hook state flips (`CLOSED` $\to$ `OPEN`, `OPEN` $\to$ `HALF_OPEN`, `HALF_OPEN` $\to$ `CLOSED`) into structured logs and Prometheus gauges so on-call engineers immediately see why fallback rate spiked.
10. **Verify Deterministically Without `time.Sleep()`:**
    Use injected virtual clocks (`Config.Now`), `SimulatedFraudClient.Invocations()` assertions proving zero downstream hits during `OPEN`, and the 5-stage [`cmd/verifybreaker`](../../../services/gateway/cmd/verifybreaker/main.go) harness on every commit!

---

### 11T. End-to-End Concurrency & Zero-Allocation Proof (`50-Goroutine Stampede` & `b.Loop()`)

A beginner reading our concurrency safety tests might ask: *"What makes `TestCircuitBreaker_Concurrent50GoroutineStampede` and `BenchmarkDay32_CircuitBreakerClosedVsOpen` mathematically convincing under heavy multi-core load?"*

Let us trace **both proofs** step-by-step:

1. **How `TestCircuitBreaker_Concurrent50GoroutineStampede` Proves Zero Race Conditions & Stampede Safety:**
   * Launches **50 parallel Go goroutines** (`sync.WaitGroup` + `atomic.Int64`) simultaneously hammering the *exact same* `*CircuitBreaker` instance:
     * **Wave 1 (Outage Storm):** `50` goroutines fire concurrently against a failing backend (`FailureThreshold = 5`). Wait—because `beforeCall()` releases `cb.mu` before running the slow I/O function, early in-flight workers already admitted while `CLOSED` finish and increment counters cleanly while later arrivals hit `ErrCircuitOpen` immediately! Total completed requests = `successes + trips + ErrCircuitOpen rejections == 50` with **zero panics, zero deadlocks, and zero missed state accounting**!
     * **Wave 2 (Cooldown Expiry Race):** Next, our virtual clock advances past `CooldownTimeout` and all **50 goroutines race into `HALF_OPEN` simultaneously**! Thanks to `if cb.halfOpenInFlight >= cb.cfg.HalfOpenMaxProbes { return ..., ErrCircuitOpen }` (where `HalfOpenMaxProbes = 1`), **strictly ONE single probe goroutine** is permitted onto the downstream endpoint (`probeHits == 1`), while the remaining **49 goroutines** fail fast with `ErrCircuitOpen` — mathematically proving **100% thundering-herd immunity**!
2. **How `BenchmarkDay32_CircuitBreakerClosedVsOpen` Proves Zero-Allocation Fast Paths via Go 1.26 `b.Loop()`:**
   * Modern Go (`go test -bench`) measures both nanosecond latency (`ns/op`) AND exact Go garbage collector pressure (`B/op` + `allocs/op`).
   * On **`Closed_Healthy-16` (`89.70 ns/op | 0 B/op | 0 allocs/op`)**:
     * Because our circular sliding window (`window []bool`) is **pre-allocated once** inside `NewCircuitBreaker()`, and `Execute[T]` uses compile-time generics instead of `interface{}` boxing, normal healthy payments incur **zero heap allocations**—adding literally zero GC pause risk at 100,000+ TPS!
   * On **`Open_FailFastShortCircuit-16` (`510.0 ns/op | 208 B/op | 5 allocs/op`)**:
     * The `208 B` (`5 allocs`) come purely from `fmt.Errorf("resilience: circuit breaker %q is OPEN (%s): %w", ...)` formatting the diagnostic cooldown timestamp inside the error string for logging—executing in `< 0.5 microseconds` while completely sparing `15–5,000 ms` of stalled TCP socket memory!

---

### 11U. Complete Line-by-Line Dissection of `cmd/verifybreaker` (`CBR-D32-01`..`05`), `simClock` & CI JSON Contract

Why does every Phase 3 day ship a dedicated `cmd/verify*` executable (`verifycap`, `verifyredlock_d30`, `verifyocc`, and today **`verifybreaker`**) in addition to `go test`? Because real distributed engineering teams need **both**:
* Fast offline `go test` assertions during local TDD loops, AND
* A standalone **human-readable + machine-parseable audit certificate binary** (`-json` flag) that CI pipelines, Kubernetes pre-deploy hooks, and capstone evaluators can run with one command!

Let us walk line-by-line through [`services/gateway/cmd/verifybreaker/main.go`](../../../services/gateway/cmd/verifybreaker/main.go):

1. **Thread-Safe Deterministic Virtual Clock (`simClock`, Lines 63–85):**
   ```go
   type simClock struct {
       mu sync.Mutex
       t  time.Time
   }
   ```
   Instead of calling `time.Sleep(11 * time.Second)` twice inside `verifyHalfOpenProbeAndRecovery()` (which would stall CI for 22 real seconds and invite scheduler jitter), `simClock.Advance(11 * time.Second)` jumps simulated UTC time instantaneously in **`0.0001 ms`** under `sync.Mutex`, guaranteeing zero race conditions when `cb.State()` reads `clk.Now()`.

2. **Exact 5-Stage Progressive Proof Matrix (`RunDay32BreakerAudit`):**
   | Stage ID | Helper Function | Invariant Mathematically Proved |
   | :--- | :--- | :--- |
   | **`CBR-D32-01`** | `verifyClosedToOpenTrip` | Configures `FailureThreshold: 3`, injects `3` consecutive `"503"` errors, asserts `snap.State == StateOpen` AND `snap.TripCount == 1`. |
   | **`CBR-D32-02`** | `verifyOpenFailFastShortCircuit` | Sends **`24` sequential requests** to a failing `SimulatedFraudClient` (`FaultDownstream503`, `FailureThreshold: 4`); asserts downstream `sim.Invocations()` freezes **exactly at `4`** while `snap.TotalRejectedOpen == 20` (**83.3% load shed cleanly!**). |
   | **`CBR-D32-03`** | `verifyHalfOpenProbeAndRecovery` | Advances `simClock` by `11s` (`> 10s` cooldown), asserts `OPEN -> HALF_OPEN`, injects a failing canary probe confirming instant `HALF_OPEN -> OPEN` re-trip, advances `11s` again, feeds `2` healthy probes (`HalfOpenSuccessTarget: 2`), and asserts `StateClosed` with `RecoveryCount == 1`. |
   | **`CBR-D32-04`** | `verifyTimeoutLatencyTripping` | Sets simulated downstream latency to `22ms` while setting `ResilientFraudScorer` SLA deadline to `8ms`; fires `2` checkouts confirming deterministic context cancellation + `StateOpen` transition! |
   | **`CBR-D32-05`** | `verifyFraudScorerFallbackGuard` | Keeps ML in `FaultDownstream503` and invokes `EvaluateWithFallback` for BOTH a low-risk `\$25` payment (`FallbackUsed == true`, `DecisionCleared`) AND an anomalous `\$8,000` / `Velocity5M = 15` burst (`FallbackUsed == true`, `DecisionReview`). |

3. **Dual Terminal & JSON CI Schema (`VerifyBreakerReport`, `-json` Flag):**
   * Running `go run ./services/gateway/cmd/verifybreaker` prints an ANSI color dashboard for human review and returns OS exit code `0` iff `report.FailedStages == 0` (else `os.Exit(1)`).
   * Running `go run ./services/gateway/cmd/verifybreaker -json` emits structured `VerifyBreakerReport` JSON (`timestamp_utc`, `outcome_certificate`, `status: "DAY_32_CIRCUIT_BREAKER_CERTIFIED"`, `total_stages`, `passed_stages`, `failed_stages`, and `stages[]`), allowing automated release gates to parse certificates cleanly.
   * Finally, [`main_test.go`](../../../services/gateway/cmd/verifybreaker/main_test.go) binds the full 5-stage runner directly into `go test ./...`, enforcing a strict 10-second context guard and asserting all 4 CI certificate invariants!

---

## 12. Step-by-Step Observed Execution Logs, Benchmark & Static Analysis Proofs

### 12.1 Observed `verifybreaker` 5-Stage CLI Output (Verbatim)
```text
================================================================================
  NOVARIS • PHASE 3 (DAY 32): CIRCUIT BREAKER & FRAUD GUARD VERIFIER          
  Outcome: Breaker trips on simulated failures.                               
================================================================================
  • Timestamp (UTC): 2026-12-03T04:50:02Z

[PASS] ── CBR-D32-01: Closed -> Open Threshold Trip on Simulated Failures (0s)
      ✓ Tripped CLOSED -> OPEN cleanly after exact 3 failures (TripCount=1)

[PASS] ── CBR-D32-02: Open Fail-Fast Short-Circuit Shielding Downstream ML (623µs)
      ✓ Blocked 20/24 requests cleanly in OPEN state (ML hits halted at 4; RejectedOpen=20)

[PASS] ── CBR-D32-03: Half-Open Probe Re-Trip & Self-Healing Recovery (0s)
      ✓ Probe re-trip OPEN verified; subsequent 2 healthy probes healed CLOSED (Recoveries=1)

[PASS] ── CBR-D32-04: SLA Timeout (>8ms Latency) Automatic Breaker Trip (16.979ms)
      ✓ Downstream stalls >8ms cancelled deterministically & tripped breaker OPEN after 2 timeouts

[PASS] ── CBR-D32-05: Future Fraud-Scoring Shell & Safe AP Fallback Guard (Lab L2) (0s)
      ✓ OPEN breaker fallback certified: low-risk=CLEARED ($25) | anomaly=REVIEW ($8,000, vel=15)

================================================================================
  🏆 STATUS: DAY_32_CIRCUIT_BREAKER_CERTIFIED (5/5 Stages Certified)
  📘 Outcome Certified: Breaker trips on simulated failures. Ready for Day 33 Repeatable Load Testing!
================================================================================
```

### 12.2 Observed `internal/resilience`, Gateway MasterSuite & Benchmark Logs (Verbatim)
```text
=== RUN   TestCircuitBreaker_FullLifecycle_ClosedOpenHalfOpenClosed
--- PASS: TestCircuitBreaker_FullLifecycle_ClosedOpenHalfOpenClosed (0.00s)
=== RUN   TestCircuitBreaker_SlidingWindowRateAndSlowCalls
--- PASS: TestCircuitBreaker_SlidingWindowRateAndSlowCalls (0.00s)
=== RUN   TestCircuitBreaker_HalfOpenProbeConcurrencyLimit
--- PASS: TestCircuitBreaker_HalfOpenProbeConcurrencyLimit (0.00s)
=== RUN   TestCircuitBreaker_CustomShouldTripIgnoresClientValidationErrors
--- PASS: TestCircuitBreaker_CustomShouldTripIgnoresClientValidationErrors (0.00s)
=== RUN   TestCircuitBreaker_Concurrent50GoroutineStampede
--- PASS: TestCircuitBreaker_Concurrent50GoroutineStampede (0.00s)
=== RUN   TestResilientFraudScorer_TripsAndProtectsWithFallback
--- PASS: TestResilientFraudScorer_TripsAndProtectsWithFallback (0.00s)
PASS
ok  	github.com/charan21042005/novaris/services/gateway/internal/resilience	1.436s

=== RUN   TestRunDay32BreakerAudit_All5StagesPass
--- PASS: TestRunDay32BreakerAudit_All5StagesPass (0.02s)
PASS
ok  	github.com/charan21042005/novaris/services/gateway/cmd/verifybreaker	1.286s

=== RUN   TestDay32_CircuitBreakerMasterSuite/Subtest1_CircuitBreaker_FSM_TripAndRecovery
    circuitbreaker_day32_test.go:81: ✓ Subtest 1 PASS: Verified FSM trace [CLOSED->OPEN OPEN->HALF_OPEN HALF_OPEN->CLOSED] cleanly
=== RUN   TestDay32_CircuitBreakerMasterSuite/Subtest2_ResilientFraudScorer_ShieldsMLOnOutage
    circuitbreaker_day32_test.go:114: ✓ Subtest 2 PASS: Stopped hitting dead ML after 4 errors; fast-rejected 11 checkouts with AP fallback!
=== RUN   TestDay32_CircuitBreakerMasterSuite/Subtest3_SlowLatencyTimeout_TripsCircuitBreaker
    circuitbreaker_day32_test.go:142: ✓ Subtest 3 PASS: Downstream SLA timeouts (>8ms) cleanly tripped breaker OPEN
=== RUN   TestDay32_CircuitBreakerMasterSuite/Subtest4_EnrichmentFeatureBridge_FallbackAndRecovery
    circuitbreaker_day32_test.go:199: ✓ Subtest 4 PASS: High-velocity checkout quarantined safely via fallback during outage, auto-healed to ML post-cooldown
ok  	github.com/charan21042005/novaris/services/gateway	0.440s

goos: windows
goarch: amd64
pkg: github.com/charan21042005/novaris/services/gateway
cpu: 13th Gen Intel(R) Core(TM) i7-1360P
BenchmarkDay32_CircuitBreakerClosedVsOpen/Closed_Healthy-16               13231329       89.70 ns/op      0 B/op      0 allocs/op
BenchmarkDay32_CircuitBreakerClosedVsOpen/Open_FailFastShortCircuit-16     2020213      510.0 ns/op     208 B/op      5 allocs/op
PASS
ok  	github.com/charan21042005/novaris/services/gateway	2.616s
```

### 12.3 Multi-Module Regression (`-p 1`) & `gopls check` Across All 134 Go Source Files
```text
ok  	github.com/charan21042005/novaris/services/gateway	4.934s
ok  	github.com/charan21042005/novaris/services/gateway/cmd/verifybreaker	1.140s
ok  	github.com/charan21042005/novaris/services/gateway/cmd/verifycap	1.228s
ok  	github.com/charan21042005/novaris/services/gateway/cmd/verifyocc	2.325s
ok  	github.com/charan21042005/novaris/services/gateway/cmd/verifyredlock_d30	2.356s
ok  	github.com/charan21042005/novaris/services/gateway/internal/occ	1.135s
ok  	github.com/charan21042005/novaris/services/gateway/internal/redis	2.954s
ok  	github.com/charan21042005/novaris/services/gateway/internal/resilience	1.132s
ok  	github.com/charan21042005/novaris/services/gateway/internal/settlement	2.176s
ok  	github.com/charan21042005/novaris/services/settlement	1.618s
ok  	github.com/charan21042005/novaris/services/enrichment	2.065s
GOPLS_EXIT=0 TOTAL_GO_FILES=134
```

---

## 13. Copy-Paste Cross-Platform Verification Runbook (PowerShell & Bash)

#### Windows PowerShell:
```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris"

# 1. Run Official Day 32 5-Stage Circuit Breaker Verifier CLI:
go run ./services/gateway/cmd/verifybreaker
go run ./services/gateway/cmd/verifybreaker -json

# 2. Run Unit Tests (`internal/resilience` + `cmd/verifybreaker`):
go test -v -count=1 ./services/gateway/internal/resilience/...
go test -v -count=1 ./services/gateway/cmd/verifybreaker

# 3. Run Gateway Master Integration Suite & Benchmark:
go test -v -count=1 -run TestDay32_CircuitBreakerMasterSuite ./services/gateway
go test -bench=BenchmarkDay32_CircuitBreakerClosedVsOpen -benchmem -run=^$ ./services/gateway

# 4. Full Multi-Module Suite & Static Type Verification (gopls):
go test -p 1 -count=1 ./services/gateway/... ./services/settlement/... ./services/enrichment/...
$allGo = Get-ChildItem -Recurse -Filter "*.go" services | ForEach-Object { $_.FullName }
& gopls check @allGo
```

#### Linux / macOS Bash:
```bash
go run ./services/gateway/cmd/verifybreaker
go run ./services/gateway/cmd/verifybreaker -json
go test -v -count=1 ./services/gateway/internal/resilience/... ./services/gateway/cmd/verifybreaker
go test -v -count=1 -run TestDay32_CircuitBreakerMasterSuite ./services/gateway
go test -bench=BenchmarkDay32_CircuitBreakerClosedVsOpen -benchmem -run=^$ ./services/gateway
# On Linux/macOS with gcc installed, also run ThreadSanitizer -race:
go test -race -count=1 ./services/gateway/internal/resilience/...
```

---

## 14. Day 32 Verification Matrix, Outlook to Day 33 & Certification Stamp

| Check Target | Scope Certified | Result |
| :--- | :--- | :---: |
| **`internal/resilience/...`** | All `6` unit suites (`FSM lifecycle`, slow-call window, Half-Open cap, `ShouldTrip`, 50-goroutine stampede, `ResilientFraudScorer`) | ✅ PASS (`1.436s`) |
| **`cmd/verifybreaker`** | `5/5` Stages Certified (`DAY_32_CIRCUIT_BREAKER_CERTIFIED`, CLI regression test PASS) | ✅ PASS (`1.286s`) |
| **`TestDay32_...MasterSuite`** | All `4` subtests (`FSM trace`, ML shielding, `>8ms` latency trip, `streaming.FeatureVector` bridge) | ✅ PASS (`0.440s`) |
| **`BenchmarkDay32_...`** | `Closed_Healthy`: `89.70 ns/op | 0 allocs/op` \| `Open_FailFast`: `510.0 ns/op` | ✅ PASS (`2.616s`) |
| **Multi-Module + `gopls check`** | Full `./services/...` test regression (`-p 1`: gateway `4.934s`, settlement `1.618s`, enrichment `2.065s`) + static AST across `134` `.go` files | ✅ `GOPLS_EXIT=0 (134 files)` |

### Outlook to Day 33 — Load Testing Setup (`Repeatable k6 End-to-End Flows`)
With **Redlock** (`Day 30`), **OCC Retries** (`Day 31`), and the **Circuit Breaker Guard** (`Day 32`) all hardened, **Day 33** constructs repeatable end-to-end Grafana **k6 load test scripts** hammering the full payment & concurrency pipeline under sustained traffic!

```text
╔════════════════════════════════════════════════════════════════════════════════════════╗
║                 NOVARIS PHASE 3 • DAY 32 MILESTONE VERIFICATION STAMP                  ║
╠════════════════════════════════════════════════════════════════════════════════════════╣
║ Milestone:   Day 32 — Circuit Breaker Pattern (Closed -> Open -> Half-Open + Fallback) ║
║ Verified By: cmd/verifybreaker (5/5) + internal/resilience + Gateway MasterSuite       ║
║ Outcome:     Breaker trips on simulated failures. (Zero-Alloc Fast Path + AP Guard)    ║
╚════════════════════════════════════════════════════════════════════════════════════════╝
```

---

<div align="center">

<!-- Bottom Banner -->
<p align="center">
  <img src="../../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

<p align="center">
  <strong>🎓 NOVARIS Engineering Action Logs • Phase 3 Vault (Concurrency Safety • Day 32 Complete) • Maintained by <a href="https://github.com/charan21042005">Tokachichu Sri Charan</a></strong>
</p>

</div>
