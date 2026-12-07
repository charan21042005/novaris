<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# 🛡️ Phase 3: Concurrency Safety & Chaos Hardening
### Master Engineering Action Logs • Days 29 through 42
#### Proving the Distributed Settlement & Streaming Spine Cannot Be Broken Under 10x Load, Clock Skew, Double-Spend Attacks, or Mid-Transaction Container Crashes

<p align="center">
  <img src="https://img.shields.io/badge/Phase_1_Capstone-COMPLETED_(100%25_Verified)-00C853?style=flat-square&logo=checkbox&logoColor=white" alt="Phase 1 Capstone" />
  <img src="https://img.shields.io/badge/Phase_2_Capstone-COMPLETED_(100%25_Verified)-00E676?style=flat-square&logo=apachekafka&logoColor=white" alt="Phase 2 Capstone" />
  <img src="https://img.shields.io/badge/Phase-3_of_6:_Concurrency_Safety-00E5FF?style=flat-square&logo=shield&logoColor=white" alt="Phase 3" />
  <img src="https://img.shields.io/badge/Milestones-Days_29_to_42_(Weeks_5--6)-7C4DFF?style=flat-square&logo=target&logoColor=white" alt="Milestones" />
  <img src="https://img.shields.io/badge/Day_29-VERIFIED_(100%25)-00C853?style=flat-square&logo=checkbox&logoColor=white" alt="Day 29 Verified" />
  <img src="https://img.shields.io/badge/Day_30-VERIFIED_(100%25)-00C853?style=flat-square&logo=redis&logoColor=white" alt="Day 30 Verified" />
  <img src="https://img.shields.io/badge/Day_31-VERIFIED_(100%25)-00C853?style=flat-square&logo=postgresql&logoColor=white" alt="Day 31 Verified" />
  <img src="https://img.shields.io/badge/Day_32-VERIFIED_(100%25)-00C853?style=flat-square&logo=circuitverse&logoColor=white" alt="Day 32 Verified" />
  <img src="https://img.shields.io/badge/Day_33-VERIFIED_(k6_Baseline)-00C853?style=flat-square&logo=k6&logoColor=white" alt="Day 33 Verified" />
  <img src="https://img.shields.io/badge/Day_34-VERIFIED_(Red--Team_Certified)-00C853?style=flat-square&logo=shield&logoColor=white" alt="Day 34 Verified" />
  <img src="https://img.shields.io/badge/Day_35-VERIFIED_(Week_5_Review)-00E676?style=flat-square&logo=checkbox&logoColor=white" alt="Day 35 Verified" />
  <img src="https://img.shields.io/badge/Day_36-VERIFIED_(Chaos_Recovery)-00C853?style=flat-square&logo=lightning&logoColor=white" alt="Day 36 Verified" />
  <img src="https://img.shields.io/badge/Day_37-VERIFIED_(Races_Resolved_+_Delve)-00C853?style=flat-square&logo=bugatti&logoColor=white" alt="Day 37 Verified" />
  <img src="https://img.shields.io/badge/Day_38-VERIFIED_(100_Concurrent_Tests_%2B_-race)-00C853?style=flat-square&logo=checkbox&logoColor=white" alt="Day 38 Verified" />
  <img src="https://img.shields.io/badge/Day_39-VERIFIED_(pprof_CPU_%2B_Heap_Bottlenecks)-00C853?style=flat-square&logo=go&logoColor=white" alt="Day 39 Verified" />
  <img src="https://img.shields.io/badge/Day_40-VERIFIED_(ADR--002_Published)-00C853?style=flat-square&logo=gitbook&logoColor=white" alt="Day 40 Verified" />
  <img src="https://img.shields.io/badge/Day_41-VERIFIED_(0_Regressions_+_k6)-00C853?style=flat-square&logo=k6&logoColor=white" alt="Day 41 Verified" />
  <img src="https://img.shields.io/badge/Day_42-PHASE_3_CAPSTONE_COMPLETED_(10x_Zero_Race)-00E676?style=flat-square&logo=checkbox&logoColor=white" alt="Day 42 Verified" />
  <img src="https://img.shields.io/badge/Target-Zero_Race_Conditions_@_10x_Load-00C853?style=flat-square&logo=speedtest&logoColor=white" alt="Milestone Target" />
  <img src="https://img.shields.io/badge/Status-PHASE_3_CAPSTONE_COMPLETED-00E676?style=flat-square&logo=gitbook&logoColor=white" alt="Status" />
  <img src="https://img.shields.io/badge/Tech_Stack-Redlock_%7C_OCC_%7C_Circuit_Breaker_%7C_k6_%7C_Chaos_%7C_pprof-00ADD8?style=flat-square&logo=go&logoColor=white" alt="Tech Stack" />
</p>

---

</div>

## 📌 Phase 3 Overview: Proving the System Cannot Be Broken on Purpose

Across **Phase 1 (Days 01–14)** and **Phase 2 (Days 15–28)**, NOVARIS constructed its double-entry core vault, cryptographic 5-layer security perimeter, Apache Kafka KRaft event backbone, Transactional Outbox zero-drop relay, Redis sliding-window velocity counters, 5-node Redlock consensus locks, Feast-style feature enrichment, and `>5,000 msgs/sec` sustained throughput spine.

In **Phase 3 (Weeks 5 & 6, Days 29–42)**, we switch from *building features* to **adversarial hardening and empirical fault proof**. Every distributed lock, version check, circuit breaker, and container recovery loop is deliberately attacked under `10x` concurrent stress, network partitions, adversarial double-spend scripts, and live container kills—turning theoretical safety into machine-verified certainty before attaching the **Phase 4 Adaptive Fraud AI Engine (Days 43–56)**.

```mermaid
flowchart LR
    subgraph WEEK5["Week 5: Theory, Edge Hardening & Adversarial Attacks (Days 29–35)"]
        D29["Day 29: CAP Theory\n& Race Models"]
        D30["Day 30: Redlock Expiry\n& Crash Survival"]
        D31["Day 31: OCC Auto-Retry\nOn Version Conflict"]
        D32["Day 32: Circuit Breaker\nClosed / Open / Half-Open"]
        D33["Day 33: Repeatable k6\nFull-Flow Baselines"]
        D34["Day 34: Deliberate\nDouble-Spend Attack"]
        D35["Day 35: Week 5 Review\n& Spaced Recall"]
        D29 --> D30 --> D31 --> D32 --> D33 --> D34 --> D35
    end

    subgraph WEEK6["Week 6: Chaos, Profiling, 100 Tests & Integrated Regression (Days 36–42)"]
        D36["Day 36: Chaos Intro\nMid-Tx Container Kill"]
        D37["Day 37: Race Debugging\n& Bug Fixing Pass"]
        D38["Day 38: 100 Concurrent\nTests Passing (-race)"]
        D39["Day 39: Go pprof\nCPU & Memory Flames"]
        D40["Day 40: Concurrency ADR\nDocumentation"]
        D41["Day 41: Integrated\nPhases 1–3 Regression"]
        D42["Day 42: Phase 3 Sign-Off\n& Phase 4 Blueprint"]
        D36 --> D37 --> D38 --> D39 --> D40 --> D41 --> D42
    end

    WEEK5 ==> WEEK6
```

### Mandatory Phase 3 Capstone Deliverables (`PROJECT — Phase 3: Concurrency Hardening`)
1. **Redlock & OCC Edge-Case Resilience:** Both Redis Redlock (`AccountMutex`) and PostgreSQL Optimistic Concurrency Control (`version` CAS retries) battle-tested against crashed lock holders, expired TTLs, and conflicting multi-worker writes without data loss.
2. **Fault-Tolerant Circuit Breaker Shell (`Closed` $\to$ `Open` $\to$ `Half-Open`):** Fail-fast wrapper ready to isolate downstream fraud-scoring calls cleanly in **Phase 4** whenever latency spikes or ML pods degrade.
3. **Adversarial Double-Spend Defense Proof:** Documented, deliberate simultaneous double-spend exploit scripts actively verifying attacks are blocked cleanly under concurrent load.
4. **Chaos Engineering Mid-Transaction Crash Recovery:** Deliberate container kills and failure injections mid-flight proving zero dropped transactions and zero corrupted balances after restart.
5. **100 Concurrent Tests Under `10x` Load (`0` Races):** Full expanded concurrent test suite passing cleanly with the Go race detector alongside captured `go tool pprof` flame-graph diagnostics and published concurrency ADRs.

> 🏁 **Official Phase 3 Milestone Target (Day 42):** **`Zero race conditions under a 10x concurrent load test.`**

---

## ⚡ Phase 3 Testing & CLI Verification Runbook

Copy-pasteable CLI probes, k6 `10x` concurrent load commands, `-race` verification invocations, chaos scripts, and `go tool pprof` workflows will be maintained as each milestone completes in:  
📖 **[`./COMMANDS_RUNBOOK.md`](./COMMANDS_RUNBOOK.md)** *(to be populated progressively from Day 29 through Day 42)*

---

## 🗺️ Phase 3 Daily Action Logs Index (Days 29–42)

*(Curriculum-aligned roadmap per `Novaris_84Day_Roadmap_Overview.docx`, `Novaris_84Day_Roadmap_Elaborated.docx`, and `Novaris_SRS_Capstone_Blueprint.docx`. Action Logs and verification artifacts will be updated day-by-day as each milestone is built and verified.)*

| Day | Milestone Focus | Objective, Core CS & Architectural Concept | Action Log Document | Status |
| :---: | :--- | :--- | :---: | :---: |
| **Day 29** | **Distributed Systems Theory** | CAP theorem (`C` vs `A` during partitions), race conditions & documenting concrete NOVARIS CAP trade-offs | [Day 29 Action Log](./Day_29_Action_Log.md) | ✅ *Completed (100% Certified)* |
| **Day 30** | **Redlock Refinement** | Lock timeout & expiry edge cases, crashed holder recovery, proving leases survive worker restarts | [Day 30 Action Log](./Day_30_Action_Log.md) | ✅ *Completed (100% Certified)* |
| **Day 31** | **OCC Refinement** | Automatic retry-on-conflict loops under Postgres MVCC version collisions (`0` data loss) | [Day 31 Action Log](./Day_31_Action_Log.md) | ✅ *Completed (100% Certified)* |
| **Day 32** | **Circuit Breaker Pattern** | `Closed` $\to$ `Open` $\to$ `Half-Open` state machine guarding future Phase 4 fraud scoring calls | [Day 32 Action Log](./Day_32_Action_Log.md) | ✅ *Completed (100% Certified)* |
| **Day 33** | **Load Testing Setup** | Repeatable end-to-end Grafana `k6` scripts capturing reproducible latency & throughput baselines | [Day 33 Action Log](./Day_33_Action_Log.md) | ✅ *Completed (100% Certified)* |
| **Day 34** | **Adversarial Testing** | Deliberate double-spend attack simulation proving simultaneous exploits are blocked cleanly | [Day 34 Action Log](./Day_34_Action_Log.md) | ✅ *Completed (100% Certified)* |
| **Day 35** | **Buffer & Review (Week 5)** | CAP vs OCC vs Redlock Spaced Recall, re-verifying Days 29–34 & logging concurrency findings | [Day 35 Action Log](./Day_35_Action_Log.md) | ✅ *Completed (100% Certified)* |
| **Day 36** | **Chaos Engineering Intro** | Deliberate failure injection (killing containers mid-transaction) proving zero-loss recovery | [Day 36 Action Log](./Day_36_Action_Log.md) | ✅ *Completed (100% Certified)* |
| **Day 37** | **Bug Fixing Pass** | Distributed debugging with Delve / logs to resolve every race or failure exposed on Days 34 & 36 | [Day 37 Action Log](./Day_37_Action_Log.md) | ✅ *Completed (100% Certified)* |
| **Day 38** | **Expanded Test Suite** | Expanding concurrent verification cleanly to **100 concurrent unit tests** passing with `-race` | [Day 38 Action Log](./Day_38_Action_Log.md) | ✅ *Completed (100% Certified)* |
| **Day 39** | **Performance Profiling** | `go tool pprof` CPU & heap flame-graph sampling across Gateway & Settlement workers | [Day 39 Action Log](./Day_39_Action_Log.md) | ✅ *Completed (100% Certified)* |
| **Day 40** | **Concurrency Documentation** | Authoring permanent Architecture Decision Record (`docs/ADR-002` + `ADR-0015`) capturing concurrency trade-offs | [Day 40 Action Log](./Day_40_Action_Log.md) | ✅ *Completed (100% Certified)* |
| **Day 41** | **Full Integrated Regression Day** | End-to-end Phases 1–3 regression testing (`k6` multi-scenario + `41` pkgs + `verifyregression`) confirming zero regressions | [Day 41 Action Log](./Day_41_Action_Log.md) | ✅ *Completed (100% Certified)* |
| **Day 42** | **Phase 3 Review & Capstone Sign-Off** | Chaos/profiling retro, `10x` zero-race certification (`Concurrency Safety Complete`), `cmd/phase3audit`, & Weeks 7–8 Fraud AI blueprint (`ADR-0016`) | [Day 42 Action Log](./Day_42_Action_Log.md) | ✅ *Completed (100% Certified)* |

---

## 🧠 Core Phase 3 Engineering Concepts & Spaced Recall Gates

```mermaid
stateDiagram-v2
    [*] --> Closed: Normal Fraud Scoring Traffic
    Closed --> Open: Failure Rate Crosses Threshold\n(Trips Immediately to Protect Latency)
    Open --> HalfOpen: Cooldown Timeout Expires\n(Allows Limited Probe Requests)
    HalfOpen --> Closed: Probe Succeeds\n(Fraud ML Dependency Healthy)
    HalfOpen --> Open: Probe Fails\n(Reset Cooldown & Fail Fast)
```

### Curricular Mental Models Anchored in Days 29–42:
1. **CAP Theorem & Redlock vs. OCC Separation of Concerns (Days 29–31, 35):**
   * *Network partition occurs $\implies$ NOVARIS chooses strict Consistency (`CP`) on core ledger settlements.*
   * *Redlock's job vs. OCC's job:* Distributed Redlock serializes competing workers across Redis quorum in RAM *before* contending on SQL rows; PostgreSQL OCC (`version` CAS) guarantees atomic storage integrity even if a GC stall bypasses a lock TTL.
2. **Circuit Breaker Resiliency (`Closed -> Open -> Half-Open`, Day 32):**
   * Wraps external calls (starting with the upcoming Phase 4 Python ONNX fraud service) so downstream slowness trips fail-fast mode instead of cascading thread exhaustion across Go payment workers.
3. **Empirical Chaos Engineering & Spaced Recall Checkpoints (Days 34–36, 40):**
   * **Spaced Recall after Day 34:** Revisit Days 19–23 Redis & Redlock quorum invariants + expired TTL failure safety.
   * **Spaced Recall after Day 40:** Recall all three Circuit Breaker state transitions + concrete NOVARIS CAP trade-offs from memory.
4. **Data-Driven Profiling (`pprof`, Day 39) & Immutable Decisions (`ADR`, Day 40):**
   * Replace intuition with CPU/memory flame graphs (`go tool pprof`) and record *Context $\to$ Decision $\to$ Consequences* permanently in Git before entering **Phase 4: Fraud AI Engine (Days 43–56)**.

---

<div align="center">

<!-- Bottom Banner -->
<p align="center">
  <img src="../../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

<p align="center">
  <strong>NOVARIS Engineering Action Logs • Phase 3 Vault (Concurrency Safety) • Maintained by <a href="https://github.com/charan21042005">Tokachichu Sri Charan</a></strong>
</p>

</div>
