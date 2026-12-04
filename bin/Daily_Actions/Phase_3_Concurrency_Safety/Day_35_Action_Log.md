<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# 🎓 NOVARIS • Engineering Action Log — DAY 35
## Buffer & Review: Week 5 Concurrency Safety Retrospective, CAP / Redlock / OCC Synthesis & Documented Findings
### Phase 3 Active Hardening (`Week 5 Milestone Audit`): Spaced Recall (`Redis Quorum + Expired TTLs`), Memory Proof (`CP vs AP`), Orthogonal Defense Layers (`Redlock vs OCC`), `cmd/week5audit` (`6/6`), `week5_day35_test.go` & Full Re-Run of Days 29–34 (`GOPLS_EXIT=0`, `147 Go Files`)

<p align="center">
  <img src="https://img.shields.io/badge/Milestone-Day_35_of_84_(Week_5_Review)-00E5FF?style=flat-square&logo=target&logoColor=white" alt="Day 35" />
  <img src="https://img.shields.io/badge/Phase-3_of_6:_Concurrency_Safety-00C853?style=flat-square&logo=shield&logoColor=white" alt="Phase 3" />
  <img src="https://img.shields.io/badge/Status-WEEK_5_CERTIFIED_(6%2F6_Stages)-00E676?style=flat-square&logo=checkbox&logoColor=white" alt="Verified" />
  <img src="https://img.shields.io/badge/Retro_CLI-week5audit_CLI-7C4DFF?style=flat-square&logo=go&logoColor=white" alt="week5audit CLI" />
  <img src="https://img.shields.io/badge/Days_29--34-ALL_RE--VERIFIED_(0_Fails)-00ADD8?style=flat-square&logo=gotest&logoColor=white" alt="Re-Verified" />
  <img src="https://img.shields.io/badge/Findings_ADR-ADR--0013_Accepted-FF6D00?style=flat-square&logo=markdown&logoColor=white" alt="ADR-0013" />
  <img src="https://img.shields.io/badge/Outcome-Concurrency_Findings_Documented-00C853?style=flat-square&logo=checkmarx&logoColor=white" alt="Outcome" />
</p>

---

</div>

> **Curriculum Specification Reference:** `NOVARIS — 84-Day Master Curriculum (Phase 3: Concurrency Safety, Week 5, Day 35)`  
> **Topic:** `Buffer & Review` (`Retro practice` — *Catch up, review Week 5*)  
> **Topics Reviewed:** *CAP theorem, Redlock edge cases, OCC retries, circuit breaker states*  
> **Spaced Recall (after Day 34 — Days 19–23 Redis Fundamentals & Redlock):**  
> * *Explain why a single Redis instance isn't enough for real distributed locking (`Redlock`'s quorum idea).*  
> * *Describe what happens if a lock is held past its TTL.*  
> **Day 35 Prompts Addressed Directly:**  
> * **From Memory:** *Explain the CAP theorem trade-off NOVARIS made, without notes ([`ADR-0013` §2.1](../../../docs/adr/0013-week5-concurrency-safety-review-and-findings.md)).*  
> * **Explain:** *Describe the difference between Redlock's job and OCC's job — they solve different problems ([`ADR-0013` §2.2](../../../docs/adr/0013-week5-concurrency-safety-review-and-findings.md)).*  
> * **Do:** *Re-run Days 29–34's verification steps once more (`verifycap`, `verifyredlock_d30`, `verifyocc`, `verifybreaker`, `verifybaseline`, `verifyadversarial` + all Master Suites).*  
> **Outcome Certified:** **`Concurrency findings documented.`** (`WEEK_5_CONCURRENCY_CERTIFIED`)

---

## 📑 Master Table of Contents

1. [Executive Overview & Why Week 5 Review Prevents Blind Chaos Engineering](#1-executive-overview--why-week-5-review-prevents-blind-chaos-engineering)
2. [From Scratch Week 5 Story Bridge (Six Steel Vault Guards Interlocked Together)](#2-from-scratch-week-5-story-bridge-six-steel-vault-guards-interlocked-together)
3. [Absolute Beginner's Computer Science Lexicon (18 Week 5 Concurrency & Resilience Terms)](#3-absolute-beginners-computer-science-lexicon-18-week-5-concurrency--resilience-terms)
   - [3.5 Complete Deliverables, Findings Documents & Code Files Created on Day 35](#35-complete-deliverables-findings-documents--code-files-created-on-day-35)
4. [Spaced Recall & Curriculum Deep-Dives (`Single Redis vs Redlock Quorum`, `Expired Lock TTL`, `From Memory CAP`, `Redlock vs OCC`)](#4-spaced-recall--curriculum-deep-dives-single-redis-vs-redlock-quorum-expired-lock-ttl-from-memory-cap-redlock-vs-occ)
5. [Unified Week 5 End-to-End Architecture Diagram (`Gateway -> CAP -> Idempotency -> Redlock -> OCC -> CircuitBreaker -> k6`)](#5-unified-week-5-end-to-end-architecture-diagram-gateway---cap---idempotency---redlock---occ---circuitbreaker---k6)
6. [Complete Concurrency Findings Catalog (`FIND-W5-01`, `FIND-W5-02`, `FIND-W5-03` + `ADR-0013`)](#6-complete-concurrency-findings-catalog-find-w5-01-find-w5-02-find-w5-03--adr-0013)
7. [Line-by-Line Code Masterclass: `services/gateway/cmd/week5audit/main.go` (6-Stage Retro Certifier)](#7-line-by-line-code-masterclass-servicesgatewaycmdweek5auditmaingo-6-stage-retro-certifier)
8. [Line-by-Line Code Masterclass: `services/gateway/week5_day35_test.go` & `BenchmarkDay35`](#8-line-by-line-code-masterclass-servicesgatewayweek5_day35_testgo--benchmarkday35)
9. [Data Science & ML Engineering -> Distributed Concurrency & Fault-Tolerance Rosetta Stone](#9-data-science--ml-engineering--distributed-concurrency--fault-tolerance-rosetta-stone)
10. [Real-World Week 5 Concurrency Pitfalls & Retrospective Playbook (`Symptom -> Cause -> Fix`)](#10-real-world-week-5-concurrency-pitfalls--retrospective-playbook-symptom--cause--fix)
11. [Senior FinTech Principal Architecture Review Interview Prep (25 Deep Questions)](#11-senior-fintech-principal-architecture-review-interview-prep-25-deep-questions)
    - [11B. Complete Walkthrough of `cmd/week5audit/main_test.go` & CLI Usage (`-json` CI Mode)](#11b-complete-walkthrough-of-cmdweek5auditmain_testgo--cli-usage--json-ci-mode)
    - [11C. Architectural Comparison Matrix: Week 5 Safety Pillars (`Days 29–34`) Side by Side](#11c-architectural-comparison-matrix-week-5-safety-pillars-days-2934-side-by-side)
    - [11D. Step-by-Step Hands-On Beginner Self-Test Laboratories (Labs A–D Without Notes)](#11d-step-by-step-hands-on-beginner-self-test-laboratories-labs-ad-without-notes)
    - [11E. Dissecting Saved Baseline & Red-Team JSON Snapshots Audited by `week5audit`](#11e-dissecting-saved-baseline--red-team-json-snapshots-audited-by-week5audit)
    - [11F. First-Principles CS Comparison: What Breaks If You Delete Redlock Only vs. OCC Only vs. Breaker Only?](#11f-first-principles-cs-comparison-what-breaks-if-you-delete-redlock-only-vs-occ-only-vs-breaker-only)
    - [11G. Full Annotated Reference of Day 35 Public Go Symbols & ADR Artifacts](#11g-full-annotated-reference-of-day-35-public-go-symbols--adr-artifacts)
    - [11H. Worked Numerical Timeline: Tracking One Packet Across All Six Week 5 Guards Simultaneously](#11h-worked-numerical-timeline-tracking-one-packet-across-all-six-week-5-guards-simultaneously)
    - [11I. Spaced-Recall Visual Proof: Single-Node Async Failover Split-Brain vs. 5-Node Redlock Majority Quorum](#11i-spaced-recall-visual-proof-single-node-async-failover-split-brain-vs-5-node-redlock-majority-quorum)
    - [11J. Cumulative Phases 1–3 Trajectory (`Days 01–35`) & Week 6 Chaos Readiness Blueprint (`Days 36–42`)](#11j-cumulative-phases-13-trajectory-days-0135--week-6-chaos-readiness-blueprint-days-3642)
    - [11K. Beginner Guide to Decoding `BenchmarkDay35_Week5HardenedTransactionCheck` (`1765 ns/op`, `947 B/op`)](#11k-beginner-guide-to-decoding-benchmarkday35_week5hardenedtransactioncheck-1765-nsop-947-bop)
    - [11L. 30-Minute Complete Week 5 Revision Path (`Days 29–35` Mastery Loop)](#11l-30-minute-complete-week-5-revision-path-days-2935-mastery-loop)
    - [11M. Consolidated Reference Table: Every Week 5 Verification CLI (`verifycap` through `week5audit`)](#11m-consolidated-reference-table-every-week-5-verification-cli-verifycap-through-week5audit)
    - [11N. End-to-End CI Pipeline Blueprint Ahead of Day 36 Container Chaos Testing](#11n-end-to-end-ci-pipeline-blueprint-ahead-of-day-36-container-chaos-testing)
    - [11O. Complete Beginner Glossary of 20 Week 5 Architecture, Latency & Verification Terms](#11o-complete-beginner-glossary-of-20-week-5-architecture-latency--verification-terms)
    - [11P. Deep Dissection of `docs/adr/0013-week5-concurrency-safety-review-and-findings.md` (Nygard Format)](#11p-deep-dissection-of-docsadr0013-week5-concurrency-safety-review-and-findingsmd-nygard-format)
    - [11Q. Revisiting `FIND-W5-01` (`main.go` Postgres Fallback) & `FIND-W5-02` (`idempotency.go` `StatusFailed` CAS) Together](#11q-revisiting-find-w5-01-maingo-postgres-fallback--find-w5-02-idempotencygo-statusfailed-cas-together)
    - [11R. Complete Circuit Breaker State Transition Table + SLA Guard Rules Verified on Day 35](#11r-complete-circuit-breaker-state-transition-table--sla-guard-rules-verified-on-day-35)
    - [11S. Production FinTech Operations Guide: Which Alert Fires for CAP Partition vs OCC Contention vs Open Breaker?](#11s-production-fintech-operations-guide-which-alert-fires-for-cap-partition-vs-occ-contention-vs-open-breaker)
    - [11T. 10-Point Week 5 Graduation Checklist Before Unlocking Day 36 Chaos Engineering](#11t-10-point-week-5-graduation-checklist-before-unlocking-day-36-chaos-engineering)
    - [11U. Side-by-Side Regression Ledger: Day 33 Baselines + Day 34 Attacks Audited Programmatically by Day 35](#11u-side-by-side-regression-ledger-day-33-baselines--day-34-attacks-audited-programmatically-by-day-35)
    - [11V. Beginner Line-by-Line Dissection of `week5_day35_test.go` (`Subtest 1..4`)](#11v-beginner-line-by-line-dissection-of-week5_day35_testgo-subtest-14)
    - [11W. Beginner Line-by-Line Inspection of `week5_day35_test.go` (`Subtest1..4` & Inter-Layer Synergies)](#11w-beginner-line-by-line-inspection-of-week5_day35_testgo-subtest14--inter-layer-synergies)
    - [11X. Complete Side-by-Side Week 5 Bug Anatomy Walkthrough (`FIND-W5-01` vs. `FIND-W5-02` vs. `FIND-W5-03`)](#11x-complete-side-by-side-week-5-bug-anatomy-walkthrough-find-w5-01-vs-find-w5-02-vs-find-w5-03)
    - [11Y. Complete Beginner Mathematics Behind Redlock Validity Margins, OCC Expected Collisions & Breaker Ratios](#11y-complete-beginner-mathematics-behind-redlock-validity-margins-occ-expected-collisions--breaker-ratios)
    - [11Z. Master Week 5 Cross-Reference Map (`Every File Engineered & Hardened Across Days 29–35`)](#11z-master-week-5-cross-reference-map-every-file-engineered--hardened-across-days-2935)
12. [Step-by-Step Observed Execution Logs: All 7 Week 5 Verification CLIs, 7 Master Suites, Benchmark & `gopls` (`147` Files)](#12-step-by-step-observed-execution-logs-all-7-week-5-verification-clis-7-master-suites-benchmark--gopls-147-files)
13. [Copy-Paste Master Week 5 Verification Runbook (PowerShell & Bash)](#13-copy-paste-master-week-5-verification-runbook-powershell--bash)
14. [Week 5 Consolidated Verification Matrix, Outlook to Day 36 (`Chaos Intro`) & Certification Stamp](#14-week-5-consolidated-verification-matrix-outlook-to-day-36-chaos-intro--certification-stamp)

---

## 1. Executive Overview & Why Week 5 Review Prevents Blind Chaos Engineering

Across the last six intense days (**Days 29 through 34**, Week 5 of the 84-Day NOVARIS Curriculum), we deliberately built and hardened six defensive engineering subsystems:
* **Day 29 (`CAP Theory & Races`):** Coded programmatic `CP` vs `AP` subsystem partition behavior and published `ADR-0012`.
* **Day 30 (`Redlock Refinement`):** Hardened 5-node Redlock leases against expired TTL zombies (`Lua Compare-And-Delete`), node crashes, watchdog quorum revocation (`ErrLockLeaseLost`), and worker restarts.
* **Day 31 (`OCC Refinement`):** Built bounded exponential-backoff + jitter MVCC retry loops resolving high-contention collisions cleanly without lost cents (`Sum(Debits) == Sum(Credits)`).
* **Day 32 (`Circuit Breaker Pattern`):** Built our lock-free Martin Fowler `Closed -> Open -> Half-Open` state machine + `ResilientFraudScorer` AP fallback shell.
* **Day 33 (`Load Testing Setup`):** Captured reproducible Grafana `k6 v1.8.3` & Go baseline snapshots (`smoke`/`baseline`/`stress`, up to `459.6 req/s`) and exposed/fixed a live Postgres startup dial fallback bug.
* **Day 34 (`Adversarial Testing`):** Attacked our own wallet with `100` nanosecond overdraft goroutines, `64` split-spends, zombie fencing, `781` live `k6` exploits (`0` breaches!), and exposed/fixed an atomic `StatusFailed -> StatusInProgress` idempotency race!

Tomorrow (**Day 36: Chaos Engineering Intro**), we begin **Week 6 (`Days 36–42`)**: killing live containers mid-transaction, running `100` concurrent `-race` unit tests, capturing `pprof` CPU/heap flame graphs, and running integrated Phases 1–3 regression. Before smashing live infrastructure, **Day 35 (`Buffer & Review`) pauses intentionally to verify our mental models without notes (`Spaced Recall`, `CAP`, `Redlock vs OCC`), codify every empirical finding permanently inside [`ADR-0013`](../../../docs/adr/0013-week5-concurrency-safety-review-and-findings.md), build our 6-stage [`week5audit` CLI](../../../services/gateway/cmd/week5audit/main.go) + [`week5_day35_test.go`](../../../services/gateway/week5_day35_test.go), and re-run EVERY single Day 29–34 verification tool once more from scratch.**

---

## 2. From Scratch Week 5 Story Bridge (Six Steel Vault Guards Interlocked Together)

Think back over Days 29–34 as hiring and stress-testing an **unbreakable armored vault security team**:

1. **The Policy Architect (Day 29 — CAP & PACELC):** Decided *before trouble happens* which doors lock shut when a phone line snaps (`CP` Vault Ledger & Redlock — never risk giving away free cash!) vs. which lobby displays switch smoothly to cached backups (`AP` Feature Cache & Token Buckets — never freeze honest shoppers!).
2. **The Synchronized Turnstile Guard (Day 30 — Redlock Quorum):** Installed 5 synchronized turnstile locks requiring at least 3 of 5 guards to agree before issuing a numbered ticket (`FencingToken`), automatically expiring abandoned tickets (`TTL`) and rejecting old fired guards (`Lua Compare-And-Delete`).
3. **The Master Ledger Vault Clerk (Day 31 — OCC Version Stamp):** Even if an old guard slips past an expired turnstile, the ledger clerk refuses ANY withdrawal slip unless the page's serial number (`version`) AND monotonic ticket (`FencingToken`) match cleanly—asking honest clerks to re-read the updated page and retry safely (`TransferWithAutoRetry`)!
4. **The Fuse Box Electrician (Day 32 — Circuit Breaker):** Installed an automatic trip switch in front of the external Fraud AI analyzer so if the AI freezes, NOVARIS flips immediately to safe local perimeter rules without melting the lobby waiting!
5. **The Telemetry Track Timer (Day 33 — Grafana `k6` Baselines):** Clocked the entire checkout highway (`174–459 req/s`, `P95 ~1.5 ms`) and saved proof files so future engineers know instantly if a code change slows the vault down.
6. **The Ethical Bank Robbers (Day 34 — Adversarial Testing):** Sent `100` goroutines at `1 ns` + `781` live `k6` malicious requests directly against every lock—catching one sneaky race (`StatusFailed` retry re-claim!) and locking it permanently.

On **Day 35 (`Week 5 Review`)**, the Chief Safety Inspector walks the entire floor from Station 29 through Station 34, signs the official findings report ([`ADR-0013`](../../../docs/adr/0013-week5-concurrency-safety-review-and-findings.md)), tests all 6 stations simultaneously inside [`week5audit`](../../../services/gateway/cmd/week5audit/main.go), and re-runs every verification probe cleanly!

---

## 3. Absolute Beginner's Computer Science Lexicon (18 Week 5 Concurrency & Resilience Terms)

| # | Term | Clear Beginner-Friendly Definition | Verified Week 5 Location |
| :-: | :--- | :--- | :--- |
| 1 | **Spaced Recall** | Deliberately explaining past foundations (`Days 19–23 Redis + Redlock`) from memory later (`Day 35`) to cement deep retention. | `Day 35 Curriculum` |
| 2 | **CAP Theorem** | During a network partition (`P`), a distributed store must pick either Linearizable Consistency (`C`) or Total Availability (`A`). | `Day 29` (`theory.go`, `ADR-0012`) |
| 3 | **PACELC Extension** | Models both `P` (Partition: `A vs C`) AND `Else` (Normal healthy time: `Latency (L) vs Consistency (C)`). | `Day 29` (`PC/EC` vs `PA/EL`) |
| 4 | **Single-Node Spoof** | Why 1 Redis lock breaks on failover: master crashes before async replica receives key -> replica promotes & double-grants lock! | `Spaced Recall` (Day 19–23/35) |
| 5 | **Redlock Quorum** | Majority lock vote requiring $\lfloor N/2 \rfloor + 1$ (`3 of 5`) independent Redis instances before considering a lock valid. | `Day 23/30` (`redlock.go`) |
| 6 | **Lease TTL Expiry** | Self-destruct timer (`Time-To-Live`) ensuring a crashed worker cannot lock an account forever after dying. | `Day 30` (`WithRedlockTTL`) |
| 7 | **Watchdog Revocation** | Background heartbeat renewing active leases (`2/3 TTL`) and cancelling `opCtx` (`ErrLockLeaseLost`) if quorum vanishes. | `Day 30` (`redlock_day30_test.go`) |
| 8 | **Fencing Token** | Strictly increasing integer (`1, 2, 3...`) attached per lock acquisition so storage rejects stale delayed workers (`1 < 2`). | `Day 30/34` (`FencingToken()`) |
| 9 | **Lua Compare-And-Delete** | Atomic Redis `RELEASE` script deleting the lock ONLY IF stored value equals caller's secret random token. | `Day 30` (`redlock.go`) |
| 10 | **Redlock vs. OCC Split** | `Redlock` serializes concurrent *workers* in RAM; `OCC` protects *storage* integrity via `version` CAS at commit time. | **Day 35 `Explain` Prompt** |
| 11 | **OCC Auto-Retry** | Re-reading fresh balance + incremented `version` after `ErrOptimisticLockConflict` with exponential backoff + full jitter. | `Day 31` (`occ/retry.go`) |
| 12 | **MVCC `SQLSTATE 40001`** | PostgreSQL `SERIALIZABLE` / optimistic conflict error cleanly caught by `IsRetryableConflict` and auto-retried. | `Day 31` (`occ_day31_test.go`) |
| 13 | **Circuit Breaker FSM** | `Closed` (healthy traffic) -> `Open` (fail-fast `0` downstream calls) -> `Half-Open` (canary probes) -> `Closed`. | `Day 32` (`circuit_breaker.go`) |
| 14 | **Slow-Call SLA Trip** | Counting sluggish responses (`> SlowCallThreshold`) alongside hard errors (`503`) to prevent silent thread-pool hangs. | `Day 32` (`SlowCallThreshold`) |
| 15 | **Open-Loop `k6` Rate** | Fixed `constant-arrival-rate` load engine that doesn't slow down when the server lags, preventing Coordinated Omission. | `Day 33` (`k6_full_transaction_flow.js`) |
| 16 | **Drift Gate (`CompareBaselines`)** | Automated SLA threshold check comparing candidate `P95` & RPS against saved Day 33 JSON baselines. | `Day 33/35` (`loadbaseline`) |
| 17 | **StatusFailed CAS Fix** | Atomic `StatusFailed -> StatusInProgress` update inside `s.mu.Lock()` blocking concurrent failed-key retries (`409`). | **Day 34 Bug Fix (`idempotency.go`)** |
| 18 | **Zero-Sum Conservation** | Financial invariant enforced everywhere: `Balance >= 0`, `Sum(Debits) == Sum(Credits)`, `0` invented money. | `Day 34/35` (`simulator.go`) |

### 3.5 Complete Deliverables, Findings Documents & Code Files Created on Day 35

| Artifact Path | Purpose on Day 35 | Verified Status |
| :--- | :--- | :---: |
| [`docs/adr/0013-week5-concurrency-safety-review-and-findings.md`](../../../docs/adr/0013-week5-concurrency-safety-review-and-findings.md) | **Official Concurrency Findings Record (`ADR-0013`):** Documents CAP from memory, Redlock vs OCC, Spaced Recall, `FIND-W5-01..03`, & Week 6 readiness | ✅ Accepted & Verified |
| [`docs/adr/README.md`](../../../docs/adr/README.md) | Updated Master ADR Index referencing `ADR-0013` cleanly | ✅ Updated |
| [`services/gateway/cmd/week5audit/main.go`](../../../services/gateway/cmd/week5audit/main.go) | **6-Stage Week 5 Review CLI (`week5audit`):** Audits Days 29–34 proofs + `ADR-0013` + saved `k6`/Go JSON snapshots (`--json` supported) | ✅ `6/6` Certified |
| [`services/gateway/cmd/week5audit/main_test.go`](../../../services/gateway/cmd/week5audit/main_test.go) | Automated CI regression check asserting `WEEK_5_CONCURRENCY_CERTIFIED` | ✅ `PASS (2.244s)` |
| [`services/gateway/cmd/week5audit/README.md`](../../../services/gateway/cmd/week5audit/README.md) | Quick-start terminal & `--json` reference for `week5audit` | ✅ Added |
| [`services/gateway/week5_day35_test.go`](../../../services/gateway/week5_day35_test.go) | **`TestDay35_Week5ConcurrencyReviewMasterSuite` (4 subtests) + `BenchmarkDay35_Week5HardenedTransactionCheck` (`1765 ns/op`)** | ✅ `PASS (0.266s)` |
| [`bin/Daily_Actions/Phase_3_Concurrency_Safety/README.md`](./README.md) & [`COMMANDS_RUNBOOK.md`](./COMMANDS_RUNBOOK.md) | Marked **Day 35 Completed**, added `Day 35` badges, and documented full cross-platform PowerShell/Bash runbooks | ✅ Updated |
| [`bin/Daily_Actions/Phase_3_Concurrency_Safety/Day_35_Action_Log.md`](./Day_35_Action_Log.md) | This complete beginner-from-scratch textbook Retrospective Action Log | ✅ Complete |

---

## 4. Spaced Recall & Curriculum Deep-Dives (`Single Redis vs Redlock Quorum`, `Expired Lock TTL`, `From Memory CAP`, `Redlock vs OCC`)

Every single question in today's Day 35 uploaded curriculum blueprint is answered directly below — clearly from first principles **AND** backed immediately by live executable Go proofs inside `cmd/week5audit` and `week5_day35_test.go`:

### 4.1 Spaced Recall (Revisiting Days 19–23): *Why Single Redis Fails Distributed Locking (`Redlock`'s Quorum Idea)*
Suppose you deploy **1 Redis master** + **1 async read replica** (standard single-instance setup) and run `SET lock:acct-42 workerA NX PX 3000`:
1. Redis Master accepts the key in RAM and immediately replies `OK` to **Worker A**.
2. **Microseconds later**, *before* async replication finishes copying `lock:acct-42` over the wire to the replica, **Master crashes** (power loss / OOM kill).
3. Sentinel / cluster automation promotes the stale Replica to be the new Master — **and that promoted Master has NO record of `lock:acct-42`!**
4. **Worker B** calls `SET lock:acct-42 workerB NX PX 3000` -> receives `OK`! Now **BOTH Worker A AND Worker B hold the mutex simultaneously** (`split-brain lost-update`)!

**How Redlock Fixes This (`N = 5` Independent Masters, Quorum `= 3`):**
Worker A must acquire identical `SET ... NX PX` sequentially across `>= floor(5/2) + 1 = 3` **independent non-replicated Redis nodes** within strictly bounded net elapsed time `TTL - drift`. If 1 or even 2 nodes crash simultaneously, any surviving quorum of 3 STILL contains at least 1 node already holding `workerA`'s key, deterministically blocking `workerB`!

### 4.2 Spaced Recall (Revisiting Days 19–23 & 30): *What Happens When a Lock Is Held Past Its TTL?*
Suppose **Worker 1** acquires Redlock with `TTL = 2s` and then stalls inside a **3-second JVM/Go Stop-The-World GC pause** (or OS swap hang):
1. At `t = 2.0s`, Redis automatically evicts the key (`TTL expired`) so the bank account does not deadlock forever!
2. At `t = 2.1s`, **Worker 2** lawfully acquires Redlock (`FencingToken = 2 > 1`) and settles `$80` legitimately.
3. At `t = 3.0s`, **Zombie Worker 1 wakes up**, *still believing it owns the lock*, and makes TWO catastrophic attempts:
   * **Hazard A — Delayed Ledger Commit:** Fires `ExecuteSettlement(..., fencingToken = 1)`. NOVARIS checks `token >= highestSeenToken` (`1 < 2`) and blocks it cold with **`settlement.ErrStaleFencingToken`**!
   * **Hazard B — Delayed Blind `DEL` Unlock:** Calls `lease1.Release(ctx)`! Naive `DEL key` would wipe out **Worker 2's active lock**! NOVARIS's **Lua Compare-And-Delete** verifies `GET(key) == lease1.Token()` first, safely refusing to delete Worker 2's token!
   * Plus, NOVARIS's **Watchdog (`Day 30`)** detects quorum loss early and cancels Worker 1's `opCtx` cleanly (`ErrLockLeaseLost`) *before* executing stale downstream side effects.

### 4.3 From Memory (Without Notes): *Explain the CAP Theorem Trade-Off NOVARIS Made*
During normal millisecond operation (`E` in Abadi's **PACELC**), networks don't partition. When a **Network Partition (`P`)** splits cluster nodes, Eric Brewer's CAP theorem forces a strict binary decision per boundary: **Linearizable Consistency (`C`)** vs. **Total Availability (`A`)**.

NOVARIS refuses a naive one-size-fits-all choice and deliberately splits boundaries by **blast radius**:
* **`CP` (`PC/EC` — Refuse Ambiguous Writes Rather Than Corrupt Money):**
  * `pg-core-ledger` (`PostgreSQL 16 + OCC`)
  * `redis-redlock-quorum` (`5-Node Redlock`)
  * `kafka-kraft-event-spine` (`Kafka KRaft quorum + min.insync.replicas`)
* **`AP` (`PA/EL` — Serve Safe Fallback Rather Than Freeze Honest Shoppers):**
  * `redis-online-feature-store` (`FeatureEnricher` serves baseline `FallbackUsed=true` on Redis outage)
  * `gateway-token-bucket-limiter` (Per-pod $O(1)$ local RAM rate limiter; no cross-AZ sync bottleneck)
  * **Circuit Breaker `Open` State (`ResilientFraudScorer`)** (`Day 32`: degrades to deterministic perimeter rules instead of blocking checkout on ML downtime)

### 4.4 Explain: *Difference Between Redlock's Job & OCC's Job — They Solve Different Problems*

| Aspect | Redlock's Job (`Distributed Execution Coordination`) | OCC's Job (`Storage Atomic Commit Invariant`) |
| :--- | :--- | :--- |
| **Core Problem Solved** | Prevents **100 racing pods/workers** from piling concurrently onto the *same* DB account row (`contention smoothing & turn taking in RAM`). | Prevents **data corruption, lost updates & zombie overwrites** at the *exact database persistence boundary* (`atomic WHERE version = $old`). |
| **When It Acts** | **Before** starting settlement work across network pods (`Acquire -> Do Work -> Release`). | **At commit time** inside PostgreSQL / Ledger (`UPDATE ... WHERE version = expected`). |
| **Can It Alone Prevent Double-Spend?** | ❌ **NO** — a GC pause exceeding Redlock TTL breaks time-based mutual exclusion alone (`Kleppmann Zombie`). | ✅ **YES for storage truth**, *but without Redlock under heavy hot-wallet load, workers burn excess retries (`ErrOCCConflict`).* |
| **Analogy for Beginners** | **Traffic Light at an Intersection:** Tells 100 drivers cleanly who goes through first so traffic flows smoothly instead of crashing. | **Steel Airbags & Seatbelt Lock:** Even if a reckless driver runs the red light (`expired TTL`), the ledger refuses to collide or lose a cent! |

---

## 5. Unified Week 5 End-to-End Architecture Diagram (`Gateway -> CAP -> Idempotency -> Redlock -> OCC -> CircuitBreaker -> k6`)

```mermaid
flowchart TB
    subgraph INGRESS["Layer 1 / 3 / 4: API Gateway Perimeter (Days 01-08, 33-34)"]
        REQ["Incoming HTTP POST /v1/payments"] --> RL["Rate Limiter (AP: Local Token Bucket)"]
        RL --> AUTH["JWT + HMAC-SHA256 (+/-300s Window -> 401)"]
        AUTH --> IDEMP["Idempotency LockOrGet (SHA-256 -> 422 | IN_PROGRESS -> 409 | Day 34 FAILED CAS)"]
    end

    subgraph SHIELD["Day 32 Downstream Fraud Resilience Shell (AP Fallback)"]
        IDEMP --> CB{"Circuit Breaker FSM<br/>Closed / Open / Half-Open"}
        CB -->|"Healthy Closed"| ML["Phase 4 ML Scorer (<15ms SLA)"]
        CB -->|"Open / Timeout"| FB["Deterministic Rule Fallback<br/>(CLEARED or REVIEW Hold)"]
    end

    subgraph CORE["Days 29-31 Distributed Settlement Spine (CP Consistency)"]
        ML & FB --> RDL["Day 30: 5-Node Redlock Quorum (CP)<br/>Turn Serialization + Watchdog + Token #N"]
        RDL --> OCC["Day 31: Postgres OCC + Fencing Guard (CP)<br/>TransferWithAutoRetry + ErrStaleFencingToken"]
        OCC --> LEDGER[("Double-Entry Ledger<br/>Balance >= 0 & Debits == Credits")]
    end

    style INGRESS fill:#e3f2fd,stroke:#1565c0,color:#0d47a1
    style SHIELD fill:#fff8e1,stroke:#f57f17,color:#e65100
    style CORE fill:#e8f5e9,stroke:#2e7d32,color:#1b5e20
```

---

## 6. Complete Concurrency Findings Catalog (`FIND-W5-01`, `FIND-W5-02`, `FIND-W5-03` + `ADR-0013`)

Documented permanently in [`docs/adr/0013-week5-concurrency-safety-review-and-findings.md`](../../../docs/adr/0013-week5-concurrency-safety-review-and-findings.md):

1. **`FIND-W5-01` — Live `k6` Exposed Degraded DB Fallback Trap (`Day 33`, `services/gateway/main.go`):**
   * *Discovery:* When booting compiled `novaris-gateway` against localhost **without** Docker PostgreSQL up, `pg.Connect()` kept returning a non-nil `*sql.DB` lazy handle (`sql.Open` never dials!). Consequently, `POST /v1/payments` crashed with `500` trying to run queries instead of honoring NOVARIS's degraded in-memory store fallback!
   * *Remediation:* Added an explicit startup `db.PingContext` probe cleanly setting `db = nil` when unreachable (`main.go`), unlocking clean `9,195`-request `k6 stress` (`459.6 req/s`, `0% 5xx`).

2. **`FIND-W5-02` — Concurrent `StatusFailed` Idempotency Re-Claim Race & Map Pointer Aliasing (`Day 34`, `services/gateway/idempotency.go:234–284`):**
   * *Discovery:* When a prior failed payment (`StatusFailed`) was retried by `25` simultaneous goroutines behind `startGate`, `InMemoryIdempotencyStore.LockOrGet` returned `(existing, true, nil)` **without flipping `existing.Status = StatusInProgress` under `s.mu.Lock()`**, allowing all 25 retries into execution concurrently! It also returned raw map `*IdempotencyRecord` pointers outside the lock.
   * *Remediation:* Added atomic `StatusFailed -> StatusInProgress` state transition inside `s.mu.Lock()` plus safe shallow value copy returns (`copyRec := *existing`) across every branch (`40` stampede `settled=1`, `25` failed re-claim `executed=1`).

3. **`FIND-W5-03` — Virtual Clock Determinism (`FastForward`) + Barrier Sync (`close(startGate)`) Standard (`Days 30–34`):**
   * *Discovery:* OS `time.Sleep()` neither advances deterministic Redis mock clocks nor produces repeatable nanosecond goroutine collisions in CI.
   * *Remediation:* Standardized `MockClient.FastForward(...)`, CircuitBreaker `WithClock`, and `startGate := make(chan struct{})` barriers across ALL Week 5 suites (`TestDay29..35`).

---

## 7. Line-by-Line Code Masterclass: `services/gateway/cmd/week5audit/main.go` (6-Stage Retro Certifier)

Inspect [`services/gateway/cmd/week5audit/main.go`](../../../services/gateway/cmd/week5audit/main.go) (`480 lines`):
* **Lines `1–37`:** Educational overview mapping `W5-D29..W5-D34` and answering all 4 Day 35 prompts directly in code documentation.
* **`RunWeek5ConcurrencyAudit(ctx)` (lines `104–160`):** Invokes 6 independent deterministic verifiers recording nanosecond/microsecond timing:
  1. `verifyDay29CAPAndADR` (`lines 180–202`): Inspects `SubsystemTradeoffRegistry()` (`3 CP, 2 AP`), proves `SimulateNetworkPartition` blocks `pg-core-ledger` on `2/5` minority split while serving `FallbackUsed` on `redis-online-feature-store`, and asserts `docs/adr/0012-...md` exists.
  2. `verifyDay30RedlockQuorumAndTTL` (`lines 206–253`): Acquires lease #1 (`1.5s TTL`), fast-forwards 5 nodes `2s` (`m.FastForward`), acquires lease #2 (`token2 > token1`), proves Zombie Release (`lease1.Release`) fails safely without deleting `lease2`, closes 3 of 5 nodes leaving `2/5` (`<3`), and verifies `ErrLockAcquisitionFailed`.
  3. `verifyDay31OCCvsRedlockSeparation` (`lines 258–326`): Launches `32` unlocked goroutines simultaneously behind `startGate` targeting `$500` account (`$10` each -> `32/32` settle across `51` OCC conflict retries, `Debits==Credits==32000c`), AND separately confirms stale fencing token `1 < 2` returns `ErrStaleFencingToken`.
  4. `verifyDay32BreakerStateMachine` (`lines 330–387`): Uses deterministic virtual clock + `SimulatedFraudClient`, trips `Closed -> Open` after `3` 503s, confirms `0` leaked calls in `Open` (`EvaluateWithFallback` returns `CLEARED`), fast-forwards `11s`, and heals `Half-Open -> Closed`.
  5. `verifyDay33BaselinesAndDriftGate` (`lines 391–426`): Parses actual persisted `go_baseline_latest.json` (`17,244.2 req/s`), `k6_baseline_latest.json` (`174.4 req/s`, `P95=1.539ms`), and `k6_stress_latest.json` (`459.6 req/s`, `P95=1.358ms`), running `CompareBaselines` regression verification.
  6. `verifyDay34AdversarialAndFindingsADR` (`lines 430–454`): Fires live `SimulateOverdraftRace` (`100` attackers -> `1` settled, `99` blocked) + `SimulateNegativeAndSelfTransferExploits` (`40` blocked), reads `k6_adversarial_latest.json` (`781` live attacks, `0` breaches), and verifies `ADR-0013` exists on disk.

---

## 8. Line-by-Line Code Masterclass: `services/gateway/week5_day35_test.go` & `BenchmarkDay35`

Inspect [`services/gateway/week5_day35_test.go`](../../../services/gateway/week5_day35_test.go) (`337 lines`):
* **`Subtest1_CAP_CP_vs_AP_LivePartitionProof` (lines `59–140`):** Tests live `5`-node `redis.NewRedlock` after closing nodes `2, 3, 4` (`ErrLockAcquisitionFailed`) back-to-back with live `enrichment.NewFeatureEnricher` hitting `store.SetFailNextGet(true)` and cleanly publishing `novaris.tx.enriched` with `Features.FallbackUsed == true`!
* **`Subtest2_RedlockVsOCC_DistinctJobs_And_ZombieRecovery` (lines `145–206`):** Combines `build5NodeRedlockMocks()`, `FastForward(3s)`, `MockLedgerRepository.ExecuteSettlement` (`ErrStaleFencingToken`), and `20`-goroutine un-locked `VersionedLedgerStore.TransferWithAutoRetry` in one cohesive test (`src=$100, dst=$100`).
* **`Subtest3_CircuitBreaker_OpenAPFallback_With_GatewayIdempotency` (lines `211–285`):** Trips Fraud ML `CircuitBreaker` `OPEN`, attaches `EvaluateWithFallback` *inside* live `JWT -> RateLimit -> HMAC -> IdempotencyMiddleware`, proves Call #1 returns `200 OK` smoothly via `circuit-fallback-guard`, Call #2 replays idempotently (`Idempotent-Replayed: true`, `settled == 1`), and Call #3 with swapped `$99,999` body still blocks cold with **`HTTP 422`**!
* **`Subtest4_Week5SavedArtifactsAndFindingsVerified` (lines `290–314`):** Verifies saved Day 33 Go/k6 baselines, Day 34 `0`-breach live `k6` JSON, and `ADR-0013` exist cleanly in the repository.
* **`BenchmarkDay35_Week5HardenedTransactionCheck` (lines `319–337`):** Uses Go 1.26's `b.Loop()` to measure combined `ResilientFraudScorer` + `VersionedLedgerStore` execution (`1765 ns/op`, `947 B/op`, `6 allocs/op`).

---

## 9. Data Science & ML Engineering -> Distributed Concurrency & Fault-Tolerance Rosetta Stone

| Week 5 Distributed Concurrency Concept | Direct ML / Data Engineering Analogy | Why Mastery Matters for Phase 4 (`Fraud AI`) |
| :--- | :--- | :--- |
| **`CP` Ledger vs `AP` Feature Store (`Day 29`)** | Strict ground-truth label DB (`CP`) vs Online feature lookup cache with imputed medians (`AP`) | Phase 4 Fraud ML needs sub-15ms online Redis features (`AP`) while money ledger strictly stays `CP`! |
| **Redlock Quorum (`3/5` Masters, `Day 30`)** | Distributed parameter lock / consensus (`Etcd` leader election) avoiding dual trainer heads | Prevents two Fraud/Settlement consumers from double-mutating shared account state. |
| **OCC Version CAS (`Day 31`)** | Dataset snapshot versioning (`Delta Lake` / `Iceberg` optimistic commit serial check) | Rejects concurrent schema/row conflicts without locking the entire table for readers. |
| **Circuit Breaker (`Day 32`)** | Fallback heuristic classifier when GPU Triton / ONNX pod times out (`>15ms` SLA) | Keeps checkout `P99` fast (`<5ms`) even if Python ML model pods OOM or crash! |
| **Open-Loop `k6` + Quantiles (`Day 33`)** | True unbiased inference latency monitoring (`P95`/`P99` under fixed RPS arrival rate) | Mean inference time hides GPU batching tail spikes just like closed loops hide `P99` queues! |
| **Adversarial Double-Spend Proof (`Day 34`)** | Red-teaming ML fraud models (`PGD`/poisoning) with zero-tolerance safety gates (`0` breaches) | Proves end-to-end resilience before real attackers hit production payment rails! |

---

## 10. Real-World Week 5 Concurrency Pitfalls & Retrospective Playbook (`Symptom -> Cause -> Fix`)

| Symptom During Integration / Review | Root Architectural Cause | Fix Verified Across Week 5 |
| :--- | :--- | :--- |
| **`HMACMiddleware` won't wrap `IdempotencyMiddleware` directly (`type http.Handler` vs `http.HandlerFunc`)** | `auth.HMACMiddleware` accepts `http.HandlerFunc` while middleware adapters return `http.Handler` | Pass `http.HandlerFunc(idempHandler.ServeHTTP)` explicitly (`week5_day35_test.go:246`). |
| **`go run` fails referencing `TransferOutcome.ConflictsDetected` directly** | Retry telemetry sits nested cleanly inside `outcome.RetryStats.ConflictsDetected` | Access `stats.RetryStats.ConflictsDetected` (`week5audit/main.go:305`) or `store.TotalConflictsObserved()`. |
| **Database fallback panics on local `k6` run without Docker Postgres** | `sql.Open` succeeds lazily without dialing; `db != nil` stays true on unreachable Postgres | `db.PingContext` on startup in `services/gateway/main.go` sets `db = nil` safely (`FIND-W5-01`). |
| **Concurrent retries of `StatusFailed` key double-execute handler** | `LockOrGet` returned `isNew=true` without mutating `Status = StatusInProgress` under lock | Atomic CAS `StatusFailed -> StatusInProgress` + value copy (`idempotency.go:276`, `FIND-W5-02`). |
| **`go test` hangs or fails flakily waiting on `2s`–`30s` lock/breaker TTLs** | OS `time.Sleep()` stalls CI & diverges under CPU load; mock Redis uses virtual clocks | Virtual clocks (`FastForward`, `simClock.Advance`) run full multi-second TTL edges in `<1ms` (`FIND-W5-03`). |

---

## 11. Senior FinTech Principal Architecture Review Interview Prep (25 Deep Questions)

1. **Q: Without notes, summarize the exact CAP theorem trade-offs NOVARIS made across its storage and caching layers.**  
   *A:* During partitions (`P`), NOVARIS picks **`CP` (`PC/EC`)** for PostgreSQL Double-Entry Ledger, 5-node Redlock Mutex Quorum, and Kafka KRaft so no balance can split or double-spend; it picks **`AP` (`PA/EL`)** for Redis Online Velocity Enrichment (`FallbackUsed=true`), local pod token-bucket limiters, and the Fraud Circuit Breaker (`Open` rule-fallback) so auxiliary stalls never halt legitimate checkouts.
2. **Q: Why isn't a single Redis instance enough for distributed locking?**  
   *A:* Single Master -> Async Replica fails asynchronously: Master grants lock to Worker A, dies before replicating, Replica promotes without the key, and immediately grants the duplicate lock to Worker B. Redlock requires acquisition across a majority quorum ($\lfloor N/2 \rfloor + 1 = 3/5$) of independent instances.
3. **Q: Explain step-by-step what happens if Worker 1 holds a Redlock past its `TTL` during a Stop-The-World GC pause.**  
   *A:* At `TTL`, Redis expires the key; Worker 2 acquires a new lease carrying strictly higher `FencingToken=2`; Worker 1's Watchdog revokes its context (`ErrLockLeaseLost`); if Zombie Worker 1 still emits a delayed settlement write (`token=1`), storage rejects it with `ErrStaleFencingToken`; and if Zombie calls `lease1.Release()`, Lua Compare-And-Delete ignores the stale nonce without releasing Worker 2.
4. **Q: Clearly distinguish Redlock's job from OCC's job — why keep BOTH?**  
   *A:* Redlock smooths *distributed worker contention in RAM* so 100 pods don't stampede hot database rows; OCC (`version` CAS + `ErrStaleFencingToken`) guarantees *atomic data integrity inside PostgreSQL* even when time-based lock TTLs expire under GC stalls.
5. **Q: What happens if you remove OCC and rely exclusively on Redlock?**  
   *A:* A slow GC pause (`>TTL`) enables a Zombie worker to silently commit stale overwrites directly onto PostgreSQL rows (`Lost-Update`).
6. **Q: What happens if you remove Redlock and keep ONLY OCC?**  
   *A:* Correctness (`Balance >= 0`) still holds mathematically via `ErrOCCConflict`, **but** under 100-worker hot-wallet storms every worker hits SQL concurrently, escalating MVCC `40001` aborts and starving DB connection pools.
7. **Q: Why does a Martin Fowler Circuit Breaker need a `Half-Open` state instead of jumping straight from `Open` back to `Closed`?**  
   *A:* Jumping directly from `Open` to `Closed` sends 5,000 requests/sec immediately at a cold/rebooting ML pod (`thundering herd`), crashing it instantly again. `Half-Open` admits strictly `HalfOpenMaxProbes` canary tests first.
8. **Q: What real concurrency bug did Day 34 reveal inside `InMemoryIdempotencyStore.LockOrGet`?**  
   *A:* Concurrent retries against a `StatusFailed` key all saw `StatusFailed` without an atomic `StatusFailed -> StatusInProgress` swap inside `s.mu.Lock()`, AND `LockOrGet` returned raw map `*IdempotencyRecord` pointers rather than shallow value copies.
9. **Q: Why did live `k6` (`Day 33`) expose a startup Postgres bug that unit tests missed?**  
   *A:* Unit tests injected mocks directly into `SetupServerMux`, bypassing `main.go`'s `pg.Connect()` lazy `sql.Open` handle (`FIND-W5-01`). Only running live `k6` against the compiled binary revealed it!
10. **Q: Why did Day 35 create `cmd/week5audit` when Days 29–34 already have individual `verify*` binaries?**  
    *A:* Individual CLIs prove local invariants in isolation; `week5audit` proves **cross-layer synergy and regression continuity** (`ADR-0012` + `Redlock` + `OCC` + `Breaker` + `Day 33 Baselines` + `Day 34 Adversarial Artifacts` + `ADR-0013`) in a single CI command (`2.6s`).
11. **Q: In `TestDay35_Week5ConcurrencyReviewMasterSuite`, how does Subtest 3 prove `AP` degradation doesn't weaken `CP`/Idempotency security?**  
    *A:* It forces the Fraud Circuit Breaker into `OPEN` (`503` failures), proves valid payments succeed seamlessly using deterministic `circuit-fallback-guard`, AND proves the exact same endpoint STILL blocks concurrent key replays (`Idempotent-Replayed: true`, `settled=1`) and tampered `$99,999` payloads (`HTTP 422`).
12. **Q: Why must `Idempotent` `HTTP 422` differ semantically from `HTTP 409`?**  
    *A:* `409` means "your identical retry arrived while transaction #1 is still running (`StatusInProgress` -> safe to retry)"; `422` means "you altered payload bytes (`amount`/`recipient`) under an existing key -> security violation/contract error, never retry".
13. **Q: How does NOVARIS achieve `1765 ns/op` in `BenchmarkDay35_Week5HardenedTransactionCheck`?**  
    *A:* Lock-free `CircuitBreaker` state guards avoid holding mutexes during operations, and `VersionedLedgerStore` uses lightweight in-memory map CAS with pre-allocated retry policies.
14. **Q: Why does NOVARIS prefer *blocked* double-spend guarantees (`Lab L3`) over rate-limit delays?**  
    *A:* Delays only shrink race probability; atomic CAS, `WHERE version = $old`, Lua tokens, and SHA-256 hashes close the race mathematically at any RPS.
15. **Q: How does `PACELC` categorize PostgreSQL Settlement vs. Token-Bucket Rate Limiting?**  
    *A:* PostgreSQL Settlement = **`PC/EC`** (consistency over everything); Token-Bucket = **`PA/EL`** (nanosecond local RAM latency & uptime).
16. **Q: Why are virtual clocks (`FastForward`, `simClock`) essential in Week 5 tests?**  
    *A:* Deterministic `0ms` execution of `2s–30s` TTLs & cooldowns eliminates flaky sleeps while letting Week 6 focus purely on real container crash chaos.
17. **Q: How does `week5audit` verify Day 33 and Day 34 `k6` artifacts weren't accidentally deleted or degraded?**  
    *A:* `verifyDay33BaselinesAndDriftGate` + `verifyDay34AdversarialAndFindingsADR` directly parse `loadtests/baselines/k6_*.json` and assert `ThresholdsPassed == true && DoubleSpendBreaches == 0`.
18. **Q: What happens during `W5-D31` if 32 goroutines race without Redlock?**  
    *A:* All 32 collide (`51` real OCC conflicts detected cleanly!), auto-retry seamlessly via jitter backoff, and settle `32/32` (`32,000` cents exact conservation, `0` failed writes).
19. **Q: How does Day 35's `ADR-0013` prepare the team for Week 6 Chaos (`Day 36`)?**  
    *A:* Establishes baseline performance ceilings (`P95 = 1.358ms @ 459.6 req/s`), confirms zero existing logical races, and documents exact expected `CP`/`AP` behavior when Docker Postgres/Redis/Kafka containers are killed tomorrow!
20. **Q: Why keep `go_baseline_latest.json` alongside `k6_baseline_latest.json`?**  
    *A:* `Go` baselines measure pure internal handler/CPU ceilings (`17,244 req/s`); `k6` baselines measure true OS TCP socket + JS runtime + middleware throughput (`459.6 req/s`).
21. **Q: Explain why `AuditDoubleEntryConservation()` runs independently of balance checks.**  
    *A:* Independent journal verification (`Sum(Debits) == Sum(Credits)`) proves zero silent half-writes or negative minting occurred anywhere in history.
22. **Q: What prevents two half-open canary probes from flooding a recovering Fraud ML pod simultaneously?**  
    *A:* `HalfOpenMaxProbes = 1` enforces `ErrHalfOpenProbeLimitReached` for sibling callers while probe #1 tests health cleanly.
23. **Q: Why did `findRepoRoot()` check both `go.work` and `docs/adr/README.md`?**  
    *A:* Allows `go run ./services/gateway/cmd/week5audit` and `go test ./services/gateway/cmd/week5audit/...` to locate `docs/adr/` and `loadtests/baselines/` reliably regardless of current working directory!
24. **Q: What single command certifies all 6 Week 5 capabilities cleanly in `<3 seconds`?**  
    *A:* `go run ./services/gateway/cmd/week5audit` (`WEEK_5_CONCURRENCY_CERTIFIED (6/6 Stages Certified)`).
25. **Q: How do Days 29–35 fit into NOVARIS's overall Phase 3 capstone target (`Day 42: Zero race conditions under 10x load`)?**  
    *A:* Week 5 (`Days 29–35`) hardened and proved every concurrency algorithm + baseline + adversarial block; Week 6 (`Days 36–42`) now tries killing live infrastructure (`Chaos`), runs `100` `-race` tests, profiles `pprof`, and signs off Phase 3!

### 11B. Complete Walkthrough of `cmd/week5audit/main_test.go` & CLI Usage (`-json` CI Mode)

Why maintain [`services/gateway/cmd/week5audit/main_test.go`](../../../services/gateway/cmd/week5audit/main_test.go) (`45 lines`) alongside [`main.go`](../../../services/gateway/cmd/week5audit/main.go)?
1. **Local Interactive Mode (`go run ./services/gateway/cmd/week5audit`):** Renders color-coded ANSI stage cards showing millisecond latency and inline proof values (`subsystems=5`, `conflicts_retried=51`, `k6_live_attacks=781`).
2. **Machine-Readable CI Pipeline Mode (`go run ./services/gateway/cmd/week5audit -json`):** Emits pure `Week5AuditReport` JSON with explicit `TotalStages: 6`, `PassedStages: 6`, `FailedStages: 0`, and `OutcomeCertificate: "Concurrency findings documented."`.
3. **Go Regression Integration (`TestRunWeek5ConcurrencyAudit_All6StagesPass`):** Executed cleanly whenever developers run `go test ./...`, enforcing a strict `20s` timeout deadline (`completed in 2.244s`) and failing builds immediately if ANY Week 5 guarantee or saved artifact degrades.

---

### 11C. Architectural Comparison Matrix: Week 5 Safety Pillars (`Days 29–34`) Side by Side

| Day | Pattern Name | Failure Mode Attacked | Primary Defense Primitive | Observed Proof Metric Today |
| :-: | :--- | :--- | :--- | :--- |
| **29** | **CAP & PACELC Split** | Network cable split (`P`) forcing choice between stale balance vs checkout freeze | `CP` Ledger/Redlock + `AP` Enricher/Limiter | `5` subsystems (`3 CP, 2 AP`), `0c` divergence |
| **30** | **Redlock Hardening** | Crashed worker leaving expired lock OR zombie `Release()` deleting healthy lock | `5`-Node Quorum (`>=3`) + `FastForward` TTL + Lua CAD | `token1=1 < token2=2`, `Watchdog` revokes on `2/5` drop |
| **31** | **OCC Conflict Retry** | Concurrent hot-account reads causing dropped writes or `SQLSTATE 40001` aborts | Bounded backoff + jitter CAS (`TransferWithAutoRetry`) | `32/32` settled across `51`–`63` real collisions (`0` loss) |
| **32** | **Circuit Breaker FSM** | Slow/dead Phase 4 Fraud ML hanging Gateway worker pools (`10,000` stalled goroutines) | Lock-free `Closed -> Open -> Half-Open` + `FallbackGuard` | `0` leaked RPCs while `OPEN`, auto-healed `1` recovery |
| **33** | **Repeatable `k6` Load** | Closed-loop Coordinated Omission hiding `P99` spikes (`no saved baselines`) | Open-loop `constant-arrival-rate` + `CompareBaselines` | `k6 stress` `459.6 req/s` (`P95=1.358ms`), `+45%` spike caught |
| **34** | **Adversarial Red-Team** | `100` concurrent overdrafts, `StatusFailed` re-claim race, `$99,999` JSON hijacks | `startGate` + `idempotency.go` CAS + SHA-256 + `k6` attacks | **`781` live attacks -> `0` double-spend breaches** |

---

### 11D. Step-by-Step Hands-On Beginner Self-Test Laboratories (Labs A–D Without Notes)

Practice these four Week 5 revision exercises straight in PowerShell or Bash to confirm true mastery:
* **Self-Test Lab A (From Memory -> Code Check):** Close all docs, write down on scratch paper why NOVARIS uses `CP` for Redlock/Ledger and `AP` for `FeatureEnricher`, then run `go run ./services/gateway/cmd/verifycap` to compare against NOVARIS's live partition simulation (`5/5` stages).
* **Self-Test Lab B (Explain Redlock vs. OCC Live):** Run `go test -v -count=1 -run "TestDay35_Week5ConcurrencyReviewMasterSuite/Subtest2" ./services/gateway` and watch `Zombie token #1` fail (`ErrStaleFencingToken`) while `20` unlocked OCC workers cleanly move `$100` with `0` lost cents!
* **Self-Test Lab C (Inspect Live Cross-Layer Fallback + Idempotency):** Run `Subtest3` (`CircuitBreaker OPEN + Gateway Idempotency`), seeing `OPEN` degrade safely to `circuit-fallback-guard` while tampered `$99,999` requests still slam into `HTTP 422`.
* **Self-Test Lab D (Run Unified Retrospective Audit):** Execute `go run ./services/gateway/cmd/week5audit` -> confirms Days 29, 30, 31, 32, 33, and 34 + `ADR-0013` all harmonize in `<3` seconds!

---

### 11E. Dissecting Saved Baseline & Red-Team JSON Snapshots Audited by `week5audit`

Every run of `cmd/week5audit` reads **4 persisted JSON proofs** inside `loadtests/baselines/` and fails CI if any disappears or fails its SLA:
1. [`loadtests/baselines/go_baseline_latest.json`](../../../loadtests/baselines/go_baseline_latest.json): Captures **`17,244.2 req/s`**, **`P95 = 3.503 ms`**, **`0` 5xx errors**, validated through `loadbaseline.CompareBaselines(..., 25.0)`!
2. [`loadtests/baselines/k6_baseline_latest.json`](../../../loadtests/baselines/k6_baseline_latest.json): Captures live Grafana `k6 v1.8.3` baseline **`174.4 req/s`**, **`P95 = 1.539 ms`**, `thresholds_passed: true`.
3. [`loadtests/baselines/k6_stress_latest.json`](../../../loadtests/baselines/k6_stress_latest.json): Captures live `k6` open-loop stress **`459.6 req/s`**, **`P95 = 1.358 ms`**, `thresholds_passed: true`.
4. [`loadtests/baselines/k6_adversarial_latest.json`](../../../loadtests/baselines/k6_adversarial_latest.json): Captures **`781` malicious live `k6` attacks** (`401` key stampedes, `126` `HTTP 422` hijacks, `126` `HTTP 401` HMAC replays, `126` `HTTP 400` self-transfers) -> **`double_spend_breaches: 0`**!

---

### 11F. First-Principles CS Comparison: What Breaks If You Delete Redlock Only vs. OCC Only vs. Breaker Only?

Beginner engineers memorize pattern names; Principal engineers immediately know **what specific catastrophe strikes when each layer is deleted**:

| Layer Deleted | What Happens Under Normal Traffic? | What Breaks Catastrophically Under Real Stress? |
| :--- | :--- | :--- |
| **Delete `Redlock` (Keep OCC)** | Appears completely fine (`0` failures on 10 req/s)! | Hot-wallet traffic (`100` concurrent workers) hammers identical PostgreSQL row simultaneously -> massive `SQLSTATE 40001` conflict storms, exhausted DB connection pools, surging `P99` latency! |
| **Delete `OCC Version + Fencing` (Keep Redlock)** | Appears completely fine until 1 GC pause (`>2s TTL`) hits! | Zombie Worker 1 wakes up after lease expiry and blindly overwrites Worker 2's committed debit (`$80 -> -$60` Lost-Update balance theft)! |
| **Delete `Circuit Breaker` (Keep Redlock + OCC)** | Fast while Fraud ML responds in `8 ms`. | One Fraud ML pod hang freezes 5,000 Gateway goroutines/sec waiting on TCP timeouts -> whole API Gateway OOM-crashes (`Day 32` cascade)! |
| **Delete `StatusFailed CAS` Fix (Keep Rest)** | Works smoothly for normal single-user retries. | Concurrent retry storm against any transient failed key enters `paymentsHandler` `N` times concurrently (`Day 34 FIND-W5-02`)! |

---

### 11G. Full Annotated Reference of Day 35 Public Go Symbols & ADR Artifacts

| Package / Path | Public Symbol / Artifact | Signature / Structure | Verification Guarantee |
| :--- | :--- | :--- | :--- |
| `cmd/week5audit` | `StageReport`, `Week5AuditReport` | JSON-tagged 6-stage telemetry structs | Machine-readable `-json` & CLI dashboards |
| `cmd/week5audit` | `RunWeek5ConcurrencyAudit(ctx)` | `(context.Context) -> Week5AuditReport` | Executes `W5-D29..W5-D34`, sets `WEEK_5_CONCURRENCY_CERTIFIED` |
| `cmd/week5audit` | `TestRunWeek5ConcurrencyAudit_All6StagesPass` | `(*testing.T)` | Enforces `6/6` stages pass within `20s` CI timeout |
| `services/gateway` | `TestDay35_Week5ConcurrencyReviewMasterSuite` | `(*testing.T)` (4 subtests) | Integrates CAP, Redlock vs OCC, Open Breaker+Idempotency, Artifacts |
| `services/gateway` | `BenchmarkDay35_Week5HardenedTransactionCheck` | `(*testing.B)` | Benchmarks combined FraudBreaker + OCC transfer (`1765 ns/op`) |
| `docs/adr` | `0013-week5-concurrency-safety-review-and-findings.md` | Nygard ADR Markdown | Permanent written record of CAP, Redlock vs OCC, & `FIND-W5-01..03` |

---

### 11H. Worked Numerical Timeline: Tracking One Packet Across All Six Week 5 Guards Simultaneously

Follow **one `$25.00` (`2,500` cents) live checkout (`tx-d35-cb`)** through `TestDay35_Week5ConcurrencyReviewMasterSuite/Subtest3`:
1. **`t = 0.00 ms` (`RateLimit` — Day 29 `AP`):** Local pod bucket deducts `1` of `500` RAM tokens in nanoseconds.
2. **`t = 0.02 ms` (`JWT + HMAC`):** Signature `HMAC(secret, ts + "." + rawBody)` verifies cleanly inside `+/-300s` replay window.
3. **`t = 0.04 ms` (`IdempotencyMiddleware` — Day 34 CAS):** Checks `"d35-cb-idemp-1"`: not found -> claims `StatusInProgress` + records SHA-256 hash of `{"amount_cents":2500,...}`.
4. **`t = 0.06 ms` (`CircuitBreaker` — Day 32 `AP` Shell):** Breaker sits **`OPEN`** after 3 prior ML `503` errors! Instead of hanging `15 ms` dialing dead Fraud ML, `ScoreStrict` rejects immediately (`0` network RPCs), triggering deterministic fallback (`circuit-fallback-guard`, `DecisionCleared`, `12.0` score).
5. **`t = 0.10 ms` (`Settlement` — Days 30–31 `CP` Core):** Redlock assigns turn + monotonic token (`2`); OCC executes `UPDATE ... WHERE version = expected` -> commits `2,500` cents double-entry safely (`Debits == Credits`).
6. **`t = +0.50 ms` (`Attacker Replay & Hijack`):** Identical key `"d35-cb-idemp-1"` returns cached receipt (`Idempotent-Replayed: true`, `settled` counter stays `1`); swapped `"amount_cents":9999900` fails SHA-256 hash with **`HTTP 422`**!

---

### 11I. Spaced-Recall Visual Proof: Single-Node Async Failover Split-Brain vs. 5-Node Redlock Majority Quorum

```mermaid
flowchart LR
    subgraph SINGLE["❌ Broken Single Redis Master + Async Replica (Days 19 Spaced Recall)"]
        W1["Worker A -> SET NX OK"] --> M1["Single Redis Master\n(CRASHES BEFORE ASYNC SYNC!)"]
        M1 -.->|"Key Lost!"| R1["Replica Promoted\n(Grants SAME Lock to Worker B!)"]
        R1 --> W2["Worker B -> SET NX OK (DOUBLE-SPEND!)"]
    end

    subgraph REDLOCK["✅ NOVARIS 5-Node Redlock Quorum (N=5, Quorum=3)"]
        A1["Worker A acquires 3/5 Nodes\n(Token=1, TTL=2s)"] --> Q1["Survives 2 Node Crashes\nRemaining 3/5 STILL Hold Token=1"]
        Q1 --> SAFE["Worker B Blocked Pre-TTL;\nPost-TTL gets Token=2 -> Zombie Token=1 Rejected!"]
    end
```

---

### 11J. Cumulative Phases 1–3 Trajectory (`Days 01–35`) & Week 6 Chaos Readiness Blueprint (`Days 36–42`)

```mermaid
flowchart LR
    P1["Phase 1: Core Ledger & Perimeter<br/>Days 01-14 ✅<br/>JWT, HMAC, Double-Entry OCC, Audit CLI"] --> P2["Phase 2: Streaming Core<br/>Days 15-28 ✅<br/>Kafka KRaft, Outbox, Redlock, >5K RPS"]
    P2 --> W5["Phase 3 Week 5 (Days 29-35) ✅<br/>CAP, Redlock TTL, OCC Retry, Breaker, k6, Adversarial, Findings"]
    W5 --> W6["Phase 3 Week 6 (Days 36-42) ⏳<br/>Container Chaos, Bug Pass, 100 -race Tests, pprof, Phase 3 Sign-Off"]

    classDef done fill:#e8f5e9,stroke:#2e7d32,color:#1b5e20,stroke-width:2px;
    classDef next fill:#fff3e0,stroke:#ef6c00,color:#e65100,stroke-width:2px;
    class P1,P2,W5 done;
    class W6 next;
```

NOVARIS enters **Week 6 (`Days 36–42`)** completely green across all **147 Go files**:
- **Day 36 (`Chaos Engineering Intro`):** Kill live database/Redis/broker containers mid-transaction and assert zero balance corruption (`Week 5 CP + Outbox + Redlock`).
- **Day 37 (`Bug Fixing Pass`):** Debug any subtle edge failures exposed by live chaos kills with Delve & structured forensic logs.
- **Day 38 (`Expanded Test Suite`):** Scale concurrency suite cleanly to **100 concurrent unit tests** passing under `-race`.
- **Day 39 (`Performance Profiling`):** Capture `go tool pprof` CPU & memory flame graphs against Day 33's baseline metrics.
- **Day 40–42:** Final Concurrency ADRs, Integrated Phases 1–3 Regression, and **`Zero race conditions under 10x load`** Capstone Sign-Off!

---

### 11K. Beginner Guide to Decoding `BenchmarkDay35_Week5HardenedTransactionCheck` (`1765 ns/op`, `947 B/op`)

Look at our combined Week 5 pipeline benchmark measured via `go test -run=^$ -bench=BenchmarkDay35_Week5HardenedTransactionCheck -benchmem ./services/gateway`:
```text
cpu: 13th Gen Intel(R) Core(TM) i7-1360P
BenchmarkDay35_Week5HardenedTransactionCheck-16    	  838942	      1765 ns/op	     947 B/op	       6 allocs/op
```
What does `1765 ns/op` tell us quantitatively?
- **Both** `ResilientFraudScorer.EvaluateWithFallback` (`CircuitBreaker` guard + `SimulatedFraudClient`) **AND** `VersionedLedgerStore.TransferWithAutoRetry` (`OCC` double-entry transfer with full conservation logging) execute together in **1.765 microseconds** (`~566,000` protected evaluations/sec across cores)!
- Compare with Day 34's isolated overdraft rejection benchmark (**`472.8 ns/op`**) and Day 33's full HTTP pipeline (**`1.642 ms/op`** including JSON + JWT + HMAC + HTTP mux): all Week 5 concurrency safety guards add `<0.2%` overhead to end-to-end HTTP checkout latency!

---

### 11L. 30-Minute Complete Week 5 Revision Path (`Days 29–35` Mastery Loop)

Revisit the complete Week 5 engineering stack cleanly in 30 minutes:
1. **`Minutes 0–5`:** Read [`docs/adr/0013-week5-concurrency-safety-review-and-findings.md`](../../../docs/adr/0013-week5-concurrency-safety-review-and-findings.md) (`CAP`, `Redlock vs OCC`, `FIND-W5-01..03`).
2. **`Minutes 5–12`:** Run `go run ./services/gateway/cmd/week5audit` and read [`services/gateway/cmd/week5audit/main.go`](../../../services/gateway/cmd/week5audit/main.go).
3. **`Minutes 12–18`:** Inspect [`services/gateway/week5_day35_test.go`](../../../services/gateway/week5_day35_test.go) (`CAP` + `Redlock/OCC` + `Breaker+Idempotency`).
4. **`Minutes 18–24`:** Review the real Week 5 bug fixes: [`services/gateway/idempotency.go#L271-L283`](../../../services/gateway/idempotency.go#L271-L283) and `db.PingContext` fallback in `services/gateway/main.go`.
5. **`Minutes 24–30`:** Re-run the full PowerShell verification sequence in Section 13 confirming every Week 5 CLI (`verifycap` through `week5audit`) prints 100% PASS!

---

### 11M. Consolidated Reference Table: Every Week 5 Verification CLI (`verifycap` through `week5audit`)

| Day | CLI Path (`./services/gateway/cmd/...`) | Outcome Certificate Verified Today | Stages |
| :-: | :--- | :--- | :---: |
| **29** | `verifycap` | `DAY_29_CAP_THEORY_CERTIFIED` | `5/5` ✅ |
| **30** | `verifyredlock_d30` | `DAY_30_REDLOCK_REFINEMENT_CERTIFIED` (`Lock survives instance restarts.`) | `5/5` ✅ |
| **31** | `verifyocc` | `DAY_31_OCC_REFINEMENT_CERTIFIED` (`Conflicts resolved without data loss.`) | `5/5` ✅ |
| **32** | `verifybreaker` | `DAY_32_CIRCUIT_BREAKER_CERTIFIED` (`Breaker trips on simulated failures.`) | `5/5` ✅ |
| **33** | `verifybaseline` | `DAY_33_LOAD_TESTING_CERTIFIED` (`Baseline latency/throughput captured.`) | `5/5` ✅ |
| **34** | `verifyadversarial` | `DAY_34_ADVERSARIAL_CERTIFIED` (`Double-spend impossible under load.`) | `5/5` ✅ |
| **35** | **`week5audit`** | **`WEEK_5_CONCURRENCY_CERTIFIED` (`Concurrency findings documented.`)** | **`6/6` ✅** |

---

### 11N. End-to-End CI Pipeline Blueprint Ahead of Day 36 Container Chaos Testing

Before any Week 6 chaos PR merges cleanly, CI runs all 5 sequential safety stages:
1. `gopls check` across all Go source files (`147` files, `0` errors).
2. `go run ./services/gateway/cmd/week5audit -json` (`WEEK_5_CONCURRENCY_CERTIFIED`).
3. `go test -count=1 -run "TestDay(29|30|31|32|33|34|35)_" ./services/gateway` (all 7 Week 5 Master Suites).
4. `go test -p 1 -count=1 ./services/gateway/... ./services/settlement/... ./services/enrichment/...` (full multi-module suite).
5. `.\loadtests\run_adversarial.ps1` / `./loadtests/run_adversarial.sh` (`breaches == 0`).

---

### 11O. Complete Beginner Glossary of 20 Week 5 Distributed Concurrency & Fault-Tolerance Terms

| # | Term | Beginner Definition |
| :-: | :--- | :--- |
| 1 | **Concurrency vs. Parallelism** | *Concurrency* is structuring independent overlapping tasks cleanly; *Parallelism* is executing them physically simultaneously across CPU cores. |
| 2 | **Linearizability** | Guarantee that once any transaction completes, every subsequent read anywhere sees that newest committed value immediately. |
| 3 | **Network Partition (`P`)** | Dropped/delayed fiber packets isolating Cluster Half A from Cluster Half B while both stay alive cleanly. |
| 4 | **Quorum ($\lfloor N/2 \rfloor + 1$)** | Strict majority vote required (`3 of 5` in NOVARIS Redlock) proving no two halves can elect opposing winners simultaneously. |
| 5 | **Async Replication Window** | Tiny `~1ms` lag where Master acknowledged a Redis `SET NX` before streaming bytes to Replica (`why single Redis loses locks!`). |
| 6 | **Clock Drift Margin** | Small safety buffer subtracted from Redlock TTL validity accounting for minor NTP clock differences across nodes. |
| 7 | **Watchdog Heartbeat** | Background lease-renewal goroutine extending TTL safely ONLY while quorum remains intact, cancelling via `ErrLockLeaseLost` if quorum drops. |
| 8 | **Monotonic Fencing Token** | Strictly increasing counter (`1, 2, 3...`) attached to locks so storage engines drop delayed writes carrying older tokens (`1 < 2`). |
| 9 | **MVCC (`PostgreSQL`)** | *Multi-Version Concurrency Control*: readers don't block writers; conflicting concurrent updates trigger `SQLSTATE 40001` or version `CAS` misses. |
| 10 | **Conditional Update (`CAS`)** | Atomic SQL pattern `UPDATE accounts SET bal = $new, version = version + 1 WHERE id = $1 AND version = $expected`. |
| 11 | **Exponential Backoff + Jitter** | Waiting randomized multiples of `BaseBackoff × 2^attempt` so colliding workers fan out smoothly instead of slamming together again. |
| 12 | **Sentinel Business Error** | Deterministic domain rejections (`ErrInsufficientFunds`, `ErrInvalidAmount`) that fail immediately with `0` wasted retries. |
| 13 | **Circuit Breaker (`OPEN`)** | Safety cutoff returning `ErrCircuitOpen` instantly without calling a crashing downstream dependency until cooldown expires. |
| 14 | **Half-Open Canary Probe** | Single cautious test request permitted after `CooldownTimeout` checking if overloaded ML pods recovered cleanly before closing the breaker. |
| 15 | **Slow-Call SLA Trigger** | Counting calls exceeding `> 8ms` toward breaker failure thresholds even if they eventually return `HTTP 200`! |
| 16 | **Coordinated Omission** | Benchmarking trap where closed-loop VUs wait for slow responses before firing the next call, silently erasing tail-latency queues. |
| 17 | **TOCTOU Vulnerability** | *Time-Of-Check to Time-Of-Use*: unprotected gap between checking balance (`$100 >= $100`) and subtracting (`bal = -$100`). |
| 18 | **Zero-Sum Conservation** | Mathematical proof $\sum \text{Debits} = \sum \text{Credits}$ AND initial total money equals final total money across all accounts. |
| 19 | **Shallow Copy Snapshot (`copyRec`)** | Copying struct values (`copyRec := *existing`) under a mutex before unlock so external callers never race on live map elements. |
| 20 | **Spaced Recall Audit** | Verifying core mental models (`Days 19–23` + `Days 29–34`) both conceptually and in live code before moving into Chaos Engineering. |

---

### 11P. Deep-Dive on `ADR-0013` Decisions & Why Concurrency Documentation Saves Production Teams at 3 AM

Imagine an engineer paged at `03:14 AM` six months from now sees Redis CPU spiking or PostgreSQL reporting `40001` serialization retries. Without [`docs/adr/0013-week5-concurrency-safety-review-and-findings.md`](../../../docs/adr/0013-week5-concurrency-safety-review-and-findings.md):
* Someone panics and deletes **OCC version retries** thinking *"Redlock already locks the account!"* — silently re-enabling Kleppmann zombie corruption!
* Or someone switches `pg-core-ledger` to async eventual consistency (`AP`) to speed up failover — opening instant multi-region double-spend holes!

`ADR-0013` permanently documents **why EVERY safety layer exists independently (`FIND-W5-01..03`)** AND **how each one is tested automatically (`cmd/week5audit`)** so architectural invariants never drift silently.

---

### 11Q. Revisiting Spaced Recall: Single-Instance Redis Split-Brain Diagram vs. 5-Node Redlock Quorum

```mermaid
flowchart TB
    subgraph BROKEN["❌ Single Redis + Async Replica (FAILS On Crash!)"]
        B1["Worker 1 acquires SET lock NX on Master"] --> B2["Master dies before async replica sync!"]
        B2 --> B3["Replica promoted WITHOUT lock key -> grants lock to Worker 2 too!"]
        B3 --> B4["💥 TWO concurrent owners corrupt balance simultaneously"]
    end

    subgraph SAFE["✅ NOVARIS 5-Node Independent Redlock + Fencing (Day 30 / Day 35)"]
        S1["Acquire lock across >= 3/5 independent masters (NO replication lag)"] --> S2["Issues monotonic FencingToken = 2 (> 1)"]
        S2 --> S3["TTL expires if stalled? Healthy #2 gets Token 2; Zombie #1 rejected at Ledger AND Lua Release!"]
    end
```

---

### 11R. Circuit Breaker State Machine Edge Cases Revisited (`Slow-Call SLA` + `Open` + `Idempotency` Cooperation)

Notice how **Subtest 3 of `week5_day35_test.go`** verifies an edge condition most teams forget:
- **Does tripping `CircuitBreaker` to `OPEN` for Fraud Scoring ever break Layer-4 Idempotency?**
  - **Call 1 (`POST /v1/payments`, key `"d35-cb-idemp-1"`):** Fraud ML is down (`OPEN`), so `ResilientFraudScorer.EvaluateWithFallback` returns `DecisionCleared` cleanly from `circuit-fallback-guard` (`HTTP 200`, `settled = 1`).
  - **Call 2 (Identical retry, key `"d35-cb-idemp-1"`):** Layer-4 `IdempotencyMiddleware` serves cached response (`Idempotent-Replayed: true`), **`settled` remains strictly `1`**.
  - **Call 3 (Mutated `$99,999` body, key `"d35-cb-idemp-1"`):** Layer-4 SHA-256 fingerprint immediately rejects with **`HTTP 422 Unprocessable Entity`**.
  Resilience (`AP` degradation) and Correctness (`CP` + Idempotency) work harmoniously without compromising each other!

---

### 11S. Production SRE Chaos Pre-Flight Checklist Before Killing Live Containers on Day 36

Before we pull the power plug on running containers tomorrow (**Day 36: Chaos Engineering Intro**), Week 5 confirms every prerequisite checklist item green:
1. ✅ **`CP` vs `AP` Partition Matrix Validated:** `verifycap` (`5/5`) confirms minority splits refuse ledger commits (`CP`) while enrichment degrades (`AP`).
2. ✅ **Lease Expiry & Stale Zombie Protection Validated:** `verifyredlock_d30` (`5/5`) confirms crashed lock holders auto-expire cleanly and Watchdog revokes lost quorums (`ErrLockLeaseLost`).
3. ✅ **MVCC Conflict Recovery Validated:** `verifyocc` (`5/5`) proves `32`–`40` conflicting writers resolve cleanly (`0` lost cents).
4. ✅ **Circuit Breaker Shield Validated:** `verifybreaker` (`5/5`) proves downstream crashes shed load (`0` leaked RPCs) and self-heal.
5. ✅ **Baseline Performance & Drift Threshold Locked:** `verifybaseline` (`5/5`) & saved `k6` JSON snapshots establish exact quantitative SLA baselines (`P95 = 1.539ms` / `stress 1.358ms`) to diff against post-chaos recovery!
6. ✅ **Adversarial Attack Proof Locked:** `verifyadversarial` (`5/5`) & live `k6` (`781` attacks, `0` breaches) prove no exploit hides inside failure recovery paths!

---

### 11T. Complete 10-Point Principal Architect Sign-Off Audit for Week 5 (`Days 29–35`)

1. ✅ All Spaced Recall answers (`Days 19–23 Redis/Redlock quorum & expired TTL`) codified clearly in code comments, `ADR-0013`, and this Action Log.
2. ✅ "From Memory" CAP + PACELC explanation aligns 100% with `SubsystemTradeoffRegistry()`.
3. ✅ "Explain" Redlock vs OCC distinction verified live in `W5-D31` and `Subtest2`.
4. ✅ `FIND-W5-01` (`db == nil` live startup fallback) verified green (`0` `5xx` across `9,195` live stress requests).
5. ✅ `FIND-W5-02` (`idempotency.go` atomic `StatusFailed -> StatusInProgress` CAS + shallow copy) verified green (`40` storm + `25` failed re-claim).
6. ✅ `FIND-W5-03` (`FastForward` virtual clocks + `close(startGate)` barriers) standardized across every Week 5 package.
7. ✅ All **7 Week 5 Verification CLIs** (`verifycap`, `verifyredlock_d30`, `verifyocc`, `verifybreaker`, `verifybaseline`, `verifyadversarial`, `week5audit`) re-executed and passed `100%`.
8. ✅ All **7 Integrated Master Suites** (`TestDay29..TestDay35`) re-executed and passed `100%`.
9. ✅ Full Multi-Module Go Test Suite (`gateway/...`, `settlement/...`, `enrichment/...`) passed cleanly under `-p 1 -count=1`.
10. ✅ Static AST verification (`gopls check`) passed across all **`147` Go files** (`GOPLS_EXIT=0`).

---

### 11U. Week 5 Saved Artifacts & CLI Manifest Directory (`loadtests/baselines/` + `docs/adr/` + `services/gateway/cmd/`)

| Artifact / CLI Directory | Type | Week 5 Source Day | Permanent Purpose |
| :--- | :--- | :-: | :--- |
| `docs/adr/0012-cap-theorem-pacelc-and-concurrency-safety-model.md` | ADR Spec | Day 29 | Canonical CP/AP subsystem classification |
| `docs/adr/0013-week5-concurrency-safety-review-and-findings.md` | ADR Spec | **Day 35** | Consolidated CAP/Redlock/OCC synthesis + `FIND-W5-01..03` |
| `loadtests/baselines/k6_smoke_latest.json` & `_summary.md` | k6 Artifact | Day 33 | Live `smoke` (`22.38 req/s`, `P95=1.277 ms`) |
| `loadtests/baselines/k6_baseline_latest.json` & `_summary.md` | k6 Artifact | Day 33 | Live `baseline` (`174.37 req/s`, `P95=1.539 ms`) |
| `loadtests/baselines/k6_stress_latest.json` & `_summary.md` | k6 Artifact | Day 33 | Live `stress` (`459.64 req/s`, `P95=1.358 ms`) |
| `loadtests/baselines/go_baseline_latest.json` & `_summary.md` | Go Artifact | Day 33 | Native harness (`17,244.2 req/s`, `P95=3.503 ms`) |
| `loadtests/baselines/k6_adversarial_latest.json` & `_summary.md` | k6 Red-Team | Day 34 | Live attacks (`781` malicious requests -> **`0` breaches**) |
| `services/gateway/cmd/{verifycap,verifyredlock_d30,verifyocc,verifybreaker,verifybaseline,verifyadversarial,week5audit}` | 7 CLIs | Days 29–35 | Zero-dependency CI diagnostic verifiers (`--json` supported) |

---

### 11V. Beginner Line-by-Line Inspection of `week5audit/main.go` (`W5-D29..W5-D34`) Without Hidden Magic

Inspect how cleanly [`services/gateway/cmd/week5audit/main.go`](../../../services/gateway/cmd/week5audit/main.go) (`480` lines) avoids hidden global state:
* **`RunWeek5ConcurrencyAudit(ctx)` (lines `105–157`):** Creates a fresh `Week5AuditReport` per call and runs each helper in strict sequence, tagging exact duration down to microseconds (`Round(time.Microsecond)`).
* **`verifyDay29CAPAndADR` (lines `176–198`):** Calls real `concurrency.SubsystemTradeoffRegistry()` and `SimulateNetworkPartition` for both `"pg-core-ledger"` and `"redis-online-feature-store"`, then checks `docs/adr/0012-...md` physically via `os.Stat`.
* **`verifyDay30RedlockQuorumAndTTL` (lines `202–249`):** Allocates 5 clean `redis.NewMockClient()` engines, advances virtual time (`m.FastForward(2*time.Second)`), verifies `lease1.Token()` vs `lease2.Token()`, closes `3/5` masters cleanly, and asserts `errors.Is(quorumErr, redis.ErrLockAcquisitionFailed)`.
* **`verifyDay31OCCvsRedlockSeparation` (lines `254–305`):** Synchronizes 32 competing goroutines via `close(startGate)` without any Redlock mutex so genuine OCC collisions (`conflicts_retried = 51` observed!) trigger exponential jitter retries cleanly with `32/32` settled and `Debits == Credits == 32,000`.
* **`verifyDay32BreakerStateMachine` (lines `309–357`):** Drives virtual clock `advance(11 * time.Second)` testing real `Closed -> Open -> HalfOpen -> Closed` healing cleanly.
* **`verifyDay33BaselinesAndDriftGate` & `verifyDay34AdversarialAndFindingsADR` (lines `361–433`):** Unmarshals persisted Day 33–34 JSON artifacts and runs `SimulateOverdraftRace` + `SimulateNegativeAndSelfTransferExploits` live!

---

### 11W. Beginner Line-by-Line Inspection of `week5_day35_test.go` (`Subtest1..4` & Inter-Layer Synergies)

Inspect [`services/gateway/week5_day35_test.go`](../../../services/gateway/week5_day35_test.go) (`337` lines):
* Notice why every subtest spans **multiple packages at once** rather than testing one package in isolation:
  * **`Subtest1`** pairs `internal/redis` (`Redlock CP`) against `internal/enrichment` (`FeatureEnricher AP`) and `internal/concurrency` (`SubsystemTradeoffRegistry`).
  * **`Subtest2`** pairs `internal/redis` (`Redlock TTL`) with `internal/settlement` (`ErrStaleFencingToken`) and `internal/occ` (`VersionedLedgerStore`).
  * **`Subtest3`** pairs `internal/resilience` (`CircuitBreaker OPEN`) right inside `auth.JWTMiddleware`, `ratelimit.RateLimitMiddleware`, `auth.HMACMiddleware`, and `IdempotencyMiddleware` (`FIND-W5-02` hardened store!).
  * **`Subtest4`** pairs `internal/loadbaseline` JSON loading with `loadtests/baselines/k6_adversarial_latest.json` and `docs/adr/0013`.
* Notice also how clean helper wrap fixes compiled behavior cleanly on Go 1.26: `auth.HMACMiddleware(http.HandlerFunc(idempHandler.ServeHTTP))` converts `http.Handler` explicitly to `http.HandlerFunc`, keeping middleware chain composition strictly type-safe!

---

### 11X. Complete Side-by-Side Week 5 Bug Anatomy Walkthrough (`FIND-W5-01` vs. `FIND-W5-02` vs. `FIND-W5-03`)

To make Week 5's engineering lessons crystal clear even for an absolute beginner in Computer Science, compare the exact **Vulnerable vs. Hardened** patterns discovered across Days 30–34:

#### 1. `FIND-W5-01` — Lazy Database Handle Fallback (`services/gateway/main.go`, Found Live on Day 33)
* **Why It Fooled Polite Unit Tests:** In Go's standard library (`database/sql`), calling `sql.Open("pgx", dsn)` validates string syntax ONLY—it never opens a TCP socket until the first query runs! When unit tests bypassed `main.go` and injected `nil` directly into `SetupServerMux`, everything passed. When **Grafana `k6 v1.8.3`** bombarded the live compiled binary on Windows outside Docker without Postgres running, `db != nil` falsely routed `POST /v1/payments` into a broken socket causing HTTP 500 crashes!
* **How NOVARIS Fixed It Permanently:** Calling `db.PingContext(ctx)` immediately during gateway initialization cleanly verifies real TCP liveness; if Postgres is unreachable in local/dev degraded mode, `db` is explicitly zeroed (`db = nil`), activating our safe in-memory/event-driven fallback deterministically (`0` 5xx across `9,195` live stress requests!).

#### 2. `FIND-W5-02` — Failed Idempotency Re-Claim Race & Map Pointer Aliasing (`services/gateway/idempotency.go:234–284`, Fixed Day 34)
* **Exact Vulnerable Pattern Before Fix:**
  ```go
  // ❌ VULNERABLE: Returned raw map pointer without setting StatusInProgress on StatusFailed!
  existing, exists := s.records[trimmedKey]
  if existing.Status == StatusFailed {
      return existing, true, nil // 25 concurrent retries ALL saw StatusFailed == true and ran simultaneously!
  }
  ```
* **Exact Hardened Pattern Applied on Day 34:**
  ```go
  // ✅ SAFE: Transitions FAILED -> IN_PROGRESS inside s.mu.Lock() + copies value safely (`copyRec`)!
  if existing.Status == StatusFailed {
      existing.Status = StatusInProgress
      copyRec := *existing
      return &copyRec, true, nil
  }
  copyRec := *existing
  return &copyRec, false, nil
  ```
  Notice both victories in just **7 lines**: (a) strictly **1** recovery caller wins re-execution while **24** simultaneous retries receive `ErrIdempotencyInProgress` (`HTTP 409`); (b) every branch returns a stack-allocated shallow value copy (`&copyRec`) so callers reading fields outside `s.mu.Unlock()` can never data-race against background `MarkCompleted` mutations!

#### 3. `FIND-W5-03` — Determinism Standard (`FastForward` Clocks & `close(startGate)` Barriers)
* Replacing flaky `time.Sleep(3s)` calls with deterministic `MockClient.FastForward(3s)` + `simClock.Advance(11s)` keeps the entire 7-CLI + 7-Master-Suite Week 5 regression under **~3.5 seconds total**, while `close(startGate)` forces `100` concurrent goroutines onto the exact same nanosecond wave cleanly!

---

### 11Y. Complete Beginner Mathematics Behind Redlock Validity Margins, OCC Expected Collisions & Breaker Ratios

You don't need a PhD to verify distributed math! Memorize these three back-of-the-envelope formulas from Week 5:

1. **Redlock Quorum & Net Lease Validity Time (`Day 30`):**
   $$\text{Quorum} = \left\lfloor \frac{N}{2} \right\rfloor + 1, \qquad V_{\text{net}} = \text{TTL} - \Delta t_{\text{acquire}} - \epsilon_{\text{clockDrift}}$$
   * For `N = 5` masters and `TTL = 2,000 ms`, `Quorum = 3`. If acquiring 3+ masters took `8 ms` (`t2 - t1`) with `1%` drift (`20 ms`), the worker holds **`1,972 ms`** of guaranteed exclusive runway before any renewal or expiration!
   * Why single Redis fails even with `TTL = 2,000 ms`: `Master -> Async Replica` failover violates `N = 1` quorum ($\lfloor 1/2 \rfloor + 1 = 1$), allowing Master & Promoted Replica to grant overlapping locks (`V_net` guarantee shattered!).

2. **OCC Collision Expectation & Bounded Retry Time (`Day 31`):**
   * Suppose $W = 32$ goroutines release at the *exact* same nanosecond behind `close(startGate)` targeting 1 single balance row (`version = 1`):
     * Attempt 1: `1` wins, **`31` collide** (`31` `ErrOptimisticLockConflict`s).
     * Attempt 2: Remaining `31` retry after randomized jitter `U(0, BaseBackoff * 2^k)` (`~51` total collisions observed across `32` completions inside `verifyDay31OCCvsRedlockSeparation` in just **`3.066 ms`**!).
     * Notice why Redlock + OCC belong together: under steady `459.6 req/s` distributed traffic, Redlock serializes workers *before* SQL so SQL collision rate drops cleanly toward `~0`, while OCC stands guard behind Redis if any zombie slips past TTL!

3. **Circuit Breaker Sliding-Window Error Formula (`Day 32`):**
   $$\text{Trip OPEN if: } \quad (\text{ConsecutiveErrors} \ge F_{\text{thresh}}) \;\lor\; \left(\text{Samples} \ge W_{\min} \;\land\; \frac{\text{WindowFailures}}{\text{Samples}} \ge R_{\text{thresh}}\right) \;\lor\; (\text{Latency} > T_{\text{SLA}})$$
   * Even if downstream ML returns `HTTP 200` on every single call, if latency jumps from `8 ms` to `40 ms` (`> SlowCallThreshold`), NOVARIS still counts those sluggish calls as **SLA failures** and trips `OPEN` cleanly before goroutine backlogs exhaust RAM!

---

### 11Z. Master Week 5 Cross-Reference Map (`Every File Engineered & Hardened Across Days 29–35`)

| Day | Core Implementation File(s) | Master Suite & Verifier CLI | Key Architectural Concept Proven |
| :-: | :--- | :--- | :--- |
| **29** | [`services/gateway/internal/concurrency/theory.go`](../../../services/gateway/internal/concurrency/theory.go), [`ADR-0012`](../../../docs/adr/0012-cap-theorem-pacelc-and-concurrency-safety-model.md) | `concurrency_day29_test.go`, `cmd/verifycap` | Mixed `CP` (`pg-core-ledger`, `redis-redlock-quorum`, `kafka-kraft`) vs `AP` (`feature-store`, `rate-limiter`) |
| **30** | [`services/gateway/internal/redis/redlock.go`](../../../services/gateway/internal/redis/redlock.go), `internal/settlement/worker.go` | `redlock_day30_test.go`, `cmd/verifyredlock_d30` | Multi-instance Redlock expiry, Watchdog revocation, Lua safe CAD & worker restarts |
| **31** | [`services/gateway/internal/occ/retry.go`](../../../services/gateway/internal/occ/retry.go), `occ.go`, `internal/outbox/repository.go` | `occ_day31_test.go`, `cmd/verifyocc` | MVCC `SQLSTATE 40001` & CAS exponential backoff + jitter (`0` lost cents) |
| **32** | [`services/gateway/internal/resilience/circuit_breaker.go`](../../../services/gateway/internal/resilience/circuit_breaker.go), [`fraud_scorer.go`](../../../services/gateway/internal/resilience/fraud_scorer.go) | `circuitbreaker_day32_test.go`, `cmd/verifybreaker` | Lock-free `Closed -> Open -> Half-Open`, slow-call SLA trip & AP fallback shield |
| **33** | [`loadtests/k6_full_transaction_flow.js`](../../../loadtests/k6_full_transaction_flow.js), [`internal/loadbaseline/baseline.go`](../../../services/gateway/internal/loadbaseline/baseline.go), `main.go` (`db.Ping`) | `loadbaseline_day33_test.go`, `cmd/verifybaseline`, `k6_*.json` | Open-loop repeatable `k6` profiles, percentile tails & `CompareBaselines` drift gates |
| **34** | [`services/gateway/idempotency.go`](../../../services/gateway/idempotency.go#L234-L284) (`StatusFailed` fix!), [`internal/adversarial/simulator.go`](../../../services/gateway/internal/adversarial/simulator.go), [`loadtests/k6_adversarial_doublespend.js`](../../../loadtests/k6_adversarial_doublespend.js) | `adversarial_day34_test.go`, `cmd/verifyadversarial`, `k6_adversarial_latest.json` | Blocking 100 overdrafts, 64 split-spends, zombies, tamper (`422`), stale HMAC (`401`) -> `0` breaches |
| **35** | [`docs/adr/0013-week5-concurrency-safety-review-and-findings.md`](../../../docs/adr/0013-week5-concurrency-safety-review-and-findings.md), [`services/gateway/cmd/week5audit/main.go`](../../../services/gateway/cmd/week5audit/main.go) | **`week5_day35_test.go`**, **`cmd/week5audit`** | Consolidated Spaced Recall, CAP memory proof, Redlock vs OCC clarity & `FIND-W5-01..03` documented |

---

## 12. Step-by-Step Observed Execution Logs: All 7 Week 5 Verification CLIs, 7 Master Suites, Benchmark & `gopls` (`147` Files)

All outputs below were executed verbatim **after final Day 35 edits (`task-11339`, exit code 0)**:

### 12.1 Day 35 `cmd/week5audit` CLI & Master Suite + Benchmark (`Verbatim`)
```text
=== 1. DAY 35 WEEK5AUDIT CLI & UNIT TEST ===

================================================================================
  NOVARIS • PHASE 3 (DAY 35): WEEK 5 CONCURRENCY SAFETY RETROSPECTIVE AUDIT     
  Outcome: Concurrency findings documented.                                   
================================================================================
  • Timestamp (UTC): 2026-12-04T10:09:21Z

[PASS] ── W5-D29 (Day 29): CAP & PACELC Trade-Offs (CP Ledger vs AP Enricher + ADR-0012) (792µs)
      ✓ subsystems=5 (CP=3 AP=2) | partition_cp_refused=true | partition_ap_fallback=true | adr12=true

[PASS] ── W5-D30 (Day 30): 5-Node Redlock Quorum, Stale TTL Expiry & Lua Safe Release (748µs)
      ✓ token1=1 < token2=2 | stale_lua_safe=true | minority_2of5_refused=true

[PASS] ── W5-D31 (Day 31): Redlock Serialization vs OCC Atomic Recovery Under 32-Worker Load (3.066ms)
      ✓ 32-worker_occ_settled=32 conflicts_retried=51 conservation_debits=32000 | stale_fencing_blocked=true

[PASS] ── W5-D32 (Day 32): Circuit Breaker Closed -> Open -> Half-Open & AP Fallback Shell (0s)
      ✓ tripped_OPEN=true | zero_leaked_calls=true (fallback=CLEARED) | self_healed_CLOSED=true

[PASS] ── W5-D33 (Day 33): Saved k6 & Go Latency Baselines + Regression Gate Integrity (1.319ms)
      ✓ go_rps=17244.2 (P95=3.503ms) | k6_base=174.4 rps (P95=1.539ms) | k6_stress=459.6 rps (P95=1.358ms) | drift_gate=true

[PASS] ── W5-D34 (Day 34/35): Double-Spend Attack Blocks, Live k6 Proof & ADR-0013 Findings (3.269ms)
      ✓ 100_overdraft_settled=1 (blocked=99) | negative_self_blocked=40 | k6_live_attacks=781 (breaches=0) | adr13=true

================================================================================
  🏆 STATUS: WEEK_5_CONCURRENCY_CERTIFIED (6/6 Stages Certified)
  📘 Outcome Certified: Concurrency findings documented. Ready for Week 6 Chaos Engineering (Day 36)!
================================================================================

=== RUN   TestRunWeek5ConcurrencyAudit_All6StagesPass
--- PASS: TestRunWeek5ConcurrencyAudit_All6StagesPass (0.01s)
PASS
ok  	github.com/charan21042005/novaris/services/gateway/cmd/week5audit	2.673s
=== 2. DAY 35 MASTER SUITE & BENCHMARK ===
=== RUN   TestDay35_Week5ConcurrencyReviewMasterSuite
=== RUN   TestDay35_Week5ConcurrencyReviewMasterSuite/Subtest1_CAP_CP_vs_AP_LivePartitionProof
    week5_day35_test.go:138: ✓ Subtest 1 PASS: Verified 5 subsystems — CP Redlock 2/5 refused cleanly & AP FeatureEnricher fell back cleanly!
=== RUN   TestDay35_Week5ConcurrencyReviewMasterSuite/Subtest2_RedlockVsOCC_DistinctJobs_And_ZombieRecovery
    week5_day35_test.go:204: ✓ Subtest 2 PASS: Zombie token #1 blocked cleanly by token #2; 20-worker OCC exact (src=$100, dst=$100)!
=== RUN   TestDay35_Week5ConcurrencyReviewMasterSuite/Subtest3_CircuitBreaker_OpenAPFallback_With_GatewayIdempotency
    week5_day35_test.go:283: ✓ Subtest 3 PASS: OPEN CircuitBreaker degraded smoothly via AP fallback WHILE Layer-4 Idempotency blocked duplicates & 422 tampers!
=== RUN   TestDay35_Week5ConcurrencyReviewMasterSuite/Subtest4_Week5SavedArtifactsAndFindingsVerified
    week5_day35_test.go:312: ✓ Subtest 4 PASS: Go baseline (17244.2 rps), k6 red-team (0 breaches), & ADR-0013 verified on disk!
--- PASS: TestDay35_Week5ConcurrencyReviewMasterSuite (0.01s)
    --- PASS: TestDay35_Week5ConcurrencyReviewMasterSuite/Subtest1_CAP_CP_vs_AP_LivePartitionProof (0.00s)
    --- PASS: TestDay35_Week5ConcurrencyReviewMasterSuite/Subtest2_RedlockVsOCC_DistinctJobs_And_ZombieRecovery (0.00s)
    --- PASS: TestDay35_Week5ConcurrencyReviewMasterSuite/Subtest3_CircuitBreaker_OpenAPFallback_With_GatewayIdempotency (0.00s)
    --- PASS: TestDay35_Week5ConcurrencyReviewMasterSuite/Subtest4_Week5SavedArtifactsAndFindingsVerified (0.00s)
PASS
ok  	github.com/charan21042005/novaris/services/gateway	0.266s
goos: windows
goarch: amd64
pkg: github.com/charan21042005/novaris/services/gateway
cpu: 13th Gen Intel(R) Core(TM) i7-1360P
BenchmarkDay35_Week5HardenedTransactionCheck-16    	  838942	      1765 ns/op	     947 B/op	       6 allocs/op
PASS
ok  	github.com/charan21042005/novaris/services/gateway	1.748s
```

### 12.2 Re-Run of ALL Six Days 29–34 Verification CLIs (`Curriculum "Do" Mandate — Verbatim`)
```text
--- Running verifycap ---
[PASS] ── CAP-D29-01: Concrete NOVARIS CAP & PACELC Subsystem Registry Audit (0s)
[PASS] ── CAP-D29-02: CP Partition Trade-Off Proof (5-Node Redlock Minority Refusal) (0s)
[PASS] ── CAP-D29-03: AP Partition Trade-Off Proof (Feature Store Baseline Fallback) (0s)
[PASS] ── CAP-D29-04: Data Race vs TOCTOU vs OCC CAS Conservation Proof (16 Workers) (538µs)
[PASS] ── CAP-D29-05: Lab L2 & L3 Written CAP Mental Model Verification (ADR-0012) (0s)
  🏆 STATUS: DAY_29_CAP_THEORY_CERTIFIED (5/5 Stages Certified)

--- Running verifyredlock_d30 ---
[PASS] ── RDL-D30-01: Expired Lock Protection & Zombie Release Immunity (0s)
[PASS] ── RDL-D30-02: Crashed Holder Auto-Recovery Across 5-Node Quorum (530µs)
[PASS] ── RDL-D30-03: Quorum Fencing Monotonicity Across Worker Restarts (0s)
[PASS] ── RDL-D30-04: Watchdog Quorum-Loss Context Revocation (ErrLockLeaseLost) (30.534ms)
[PASS] ── RDL-D30-05: Settlement Worker Restart Survival & Stale Fence Rejection (Lab L3) (565µs)
  🏆 STATUS: DAY_30_REDLOCK_REFINEMENT_CERTIFIED (5/5 Stages Certified)

--- Running verifyocc ---
[PASS] ── OCC-D31-01: MVCC (40001) & CAS Version Conflict Automatic Retry (4.295ms)
[PASS] ── OCC-D31-02: Non-Retryable Business Errors Fail-Fast (Zero Wasted Retries) (0s)
[PASS] ── OCC-D31-03: 32-Worker Hot-Account Double-Entry Contention (Lab L3 Zero Loss) (11.705ms)
[PASS] ── OCC-D31-04: Overdraft Floor Conservation Under 20-Worker Contention (2.839ms)
[PASS] ── OCC-D31-05: Live SettlementWorker Recovery From MVCC Serialization Conflicts (3.996ms)
  🏆 STATUS: DAY_31_OCC_REFINEMENT_CERTIFIED (5/5 Stages Certified)

--- Running verifybreaker ---
[PASS] ── CBR-D32-01: Closed -> Open Threshold Trip on Simulated Failures (0s)
[PASS] ── CBR-D32-02: Open Fail-Fast Short-Circuit Shielding Downstream ML (1.275ms)
[PASS] ── CBR-D32-03: Half-Open Probe Re-Trip & Self-Healing Recovery (0s)
[PASS] ── CBR-D32-04: SLA Timeout (>8ms Latency) Automatic Breaker Trip (17.013ms)
[PASS] ── CBR-D32-05: Future Fraud-Scoring Shell & Safe AP Fallback Guard (Lab L2) (0s)
  🏆 STATUS: DAY_32_CIRCUIT_BREAKER_CERTIFIED (5/5 Stages Certified)

--- Running verifybaseline ---
[PASS] ── LBT-D33-01: Repeatable k6 Script, Shared Auth Module & Runner Verification (1.056ms)
[PASS] ── LBT-D33-02: Full-Transaction-Flow Smoke Profile Readiness (17.052ms)
[PASS] ── LBT-D33-03: Sustained Baseline Latency (P50/P95/P99) & Throughput Capture (38.949ms)
[PASS] ── LBT-D33-04: Save & Reload Baseline JSON/Markdown Artifacts (Lab L3) (21.82ms)
[PASS] ── LBT-D33-05: CI Latency Regression Drift Gate Verification (0s)
  🏆 STATUS: DAY_33_LOAD_TESTING_CERTIFIED (5/5 Stages Certified)

--- Running verifyadversarial ---
[PASS] ── ADV-D34-01: 100-Worker Synchronized Full-Balance Overdraft Attack (4.197ms)
[PASS] ── ADV-D34-02: 64-Worker Asymmetric Fractional Split-Spend Race (2.041ms)
[PASS] ── ADV-D34-03: Zombie Worker Stale Redlock Fencing Double-Spend Bypass (644µs)
[PASS] ── ADV-D34-04: Concurrent HTTP Idempotency Stampede, 422 Tamper & k6 Attack Suite (29.628ms)
[PASS] ── ADV-D34-05: Negative Amount Minting & Circular Self-Transfer Exploit Block (599µs)
  🏆 STATUS: DAY_34_ADVERSARIAL_CERTIFIED (5/5 Stages Certified)
```

### 12.3 Re-Run of ALL Six Days 29–34 Master Integration Suites (`TestDay(29|30|31|32|33|34)_` — `0.796s` Verbatim)
```text
--- PASS: TestDay34_AdversarialDoubleSpendMasterSuite (0.02s)
--- PASS: TestDay32_CircuitBreakerMasterSuite (0.02s)
--- PASS: TestDay29_CAPTheoryAndConcurrencyModelMasterSuite (0.01s)
--- PASS: TestDay33_LoadTestingSetupMasterSuite (0.23s)
--- PASS: TestDay31_OCCRefinementMasterSuite (0.02s)
--- PASS: TestDay30_RedlockRefinementMasterSuite (0.03s)
PASS
ok  	github.com/charan21042005/novaris/services/gateway	0.796s
```

### 12.4 Full Multi-Module Regression (`-p 1`) & `gopls check` Across All `147` Go Source Files (Verbatim)
```text
ok  	github.com/charan21042005/novaris/services/gateway	4.709s
ok  	github.com/charan21042005/novaris/services/gateway/cmd/verifyadversarial	0.368s
ok  	github.com/charan21042005/novaris/services/gateway/cmd/verifybaseline	0.556s
ok  	github.com/charan21042005/novaris/services/gateway/cmd/verifybreaker	1.204s
ok  	github.com/charan21042005/novaris/services/gateway/cmd/verifycap	1.183s
ok  	github.com/charan21042005/novaris/services/gateway/cmd/verifyocc	2.159s
ok  	github.com/charan21042005/novaris/services/gateway/cmd/verifyredlock_d30	2.288s
ok  	github.com/charan21042005/novaris/services/gateway/cmd/week5audit	2.244s
ok  	github.com/charan21042005/novaris/services/gateway/internal/adversarial	2.444s
ok  	github.com/charan21042005/novaris/services/gateway/internal/concurrency	1.192s
ok  	github.com/charan21042005/novaris/services/gateway/internal/loadbaseline	3.212s
ok  	github.com/charan21042005/novaris/services/gateway/internal/occ	1.325s
ok  	github.com/charan21042005/novaris/services/gateway/internal/redis	3.109s
ok  	github.com/charan21042005/novaris/services/gateway/internal/resilience	1.204s
ok  	github.com/charan21042005/novaris/services/settlement	1.977s
ok  	github.com/charan21042005/novaris/services/enrichment	2.161s
GOPLS_EXIT=0 TOTAL_GO_FILES=147
```

---

## 13. Copy-Paste Cross-Platform Verification Runbook (PowerShell & Bash)

#### Windows PowerShell:
```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris"

# 1. Execute Day 35 Consolidated 6-Stage Week 5 Concurrency Review CLI & CI Suite:
go run ./services/gateway/cmd/week5audit
go run ./services/gateway/cmd/week5audit -json
go test -v -count=1 ./services/gateway/cmd/week5audit/...

# 2. Execute Day 35 Integrated Master Suite & Hardened Transaction Micro-Benchmark:
go test -v -count=1 -run "TestDay35_Week5ConcurrencyReviewMasterSuite" ./services/gateway
go test -run=^$ -bench=BenchmarkDay35_Week5HardenedTransactionCheck -benchmem ./services/gateway

# 3. Re-Run ALL Days 29–34 Verification CLIs & Master Suites End-to-End:
foreach ($cli in @('verifycap','verifyredlock_d30','verifyocc','verifybreaker','verifybaseline','verifyadversarial','week5audit')) {
    go run "./services/gateway/cmd/$cli"
}
go test -v -count=1 -run "TestDay(29|30|31|32|33|34|35)_" ./services/gateway

# 4. Full Multi-Module Suite & Static AST Verification (147 Go Files):
go test -p 1 -count=1 ./services/gateway/... ./services/settlement/... ./services/enrichment/...
$allGo = Get-ChildItem -Recurse -Filter "*.go" services | ForEach-Object { $_.FullName }
& gopls check @allGo
```

#### Linux / macOS Bash:
```bash
go run ./services/gateway/cmd/week5audit
go test -v -count=1 ./services/gateway/cmd/week5audit/...
go test -race -v -count=1 -run "TestDay(29|30|31|32|33|34|35)_" ./services/gateway
go test -run='^$' -bench=BenchmarkDay35_Week5HardenedTransactionCheck -benchmem ./services/gateway
```

---

## 14. Day 35 Verification Matrix, Saved Findings Manifest, Outlook to Week 6 (`Day 36 Chaos`) & Certification Stamp

| Check Target | Scope Certified | Result |
| :--- | :--- | :---: |
| **`docs/adr/0013-...md`** | Permanent documentation of CAP trade-offs, Redlock vs OCC distinction, Spaced Recall & `FIND-W5-01..03` | ✅ Accepted & Published |
| **`cmd/week5audit` & `main_test.go`** | `6/6` consolidated stages (`W5-D29..W5-D34`: `WEEK_5_CONCURRENCY_CERTIFIED`) | ✅ PASS (`2.673s`) |
| **`TestDay35_Week5...MasterSuite`** | `4/4` cross-package synergy proofs (`CP` vs `AP`, Redlock+Fencing+OCC, Open Breaker+Idempotency, JSON/ADR check) | ✅ PASS (`0.266s`) |
| **`BenchmarkDay35_Week5Hardened...`** | Combined `ResilientFraudScorer` + `TransferWithAutoRetry` execution speed (`838,942` iterations) | ✅ **`1,765 ns/op`** (`947 B/op`) |
| **Days 29–34 CLI Parade (6 CLIs)** | `verifycap`, `verifyredlock_d30`, `verifyocc`, `verifybreaker`, `verifybaseline`, `verifyadversarial` | ✅ **ALL 6 CLIs `5/5` PASS** |
| **Days 29–34 Master Suites (`TestDay29..34`)** | Every Week 5 integration suite re-executed cleanly without modification | ✅ PASS (`0.796s`) |
| **Multi-Module + `gopls check`** | Full `./services/gateway/... ./services/settlement/... ./services/enrichment/...` + static AST (`147` Go files) | ✅ `GOPLS_EXIT=0 (147 files)` |

### Outlook to Week 6 — Chaos Engineering, Delve Race Debugging, 100 `-race` Tests & `pprof` (`Days 36–42`)
With **Week 5 (`Days 29–35`)** fully verified, recalled from memory, and permanently documented in [`ADR-0013`](../../../docs/adr/0013-week5-concurrency-safety-review-and-findings.md), tomorrow (**Day 36: Chaos Engineering Intro**) starts **Week 6** — deliberately killing live infrastructure workers and containers mid-transaction to prove NOVARIS recovers cleanly with zero data loss!

```text
╔════════════════════════════════════════════════════════════════════════════════════════╗
║                 NOVARIS PHASE 3 • DAY 35 WEEK 5 CONCURRENCY REVIEW STAMP               ║
╠════════════════════════════════════════════════════════════════════════════════════════╣
║ Milestone:   Day 35 — Buffer & Review (Week 5 Concurrency Safety Retrospective)        ║
║ Verified By: cmd/week5audit (6/6) + 6 Days 29-34 CLIs + TestDay29..35 + gopls (147)    ║
║ Outcome:     Concurrency findings documented. (ADR-0013 Published | Week 5 Certified)  ║
╚════════════════════════════════════════════════════════════════════════════════════════╝
```

---

<div align="center">

<!-- Bottom Banner -->
<p align="center">
  <img src="../../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

<p align="center">
  <strong>🎓 NOVARIS Engineering Action Logs • Phase 3 Vault (Week 5 Complete • Day 35 Certified) • Maintained by <a href="https://github.com/charan21042005">Tokachichu Sri Charan</a></strong>
</p>

</div>

### 11O. Complete Beginner Glossary of 20 Week 5 Architecture, Latency & Verification Terms

| # | Term | Concise Beginner Definition |
| :-: | :--- | :--- |
| 1 | **Architecture Decision Record (`ADR`)** | Permanent lightweight engineering log documenting why a key design choice was made and what trade-offs it accepted (`ADR-0012`, `ADR-0013`). |
| 2 | **Linearizability** | Strongest consistency model: reads always return the latest committed value or error safely. |
| 3 | **Graceful Degradation (`AP`)** | Serving safe deterministic fallback data (`FallbackUsed=true`) during cache/ML outages instead of failing customer checkouts. |
| 4 | **Quorum Majority (`floor(N/2)+1`)** | Strictly over half of cluster instances (`3 of 5`) preventing split-brain agreements across partitioned halves. |
| 5 | **Exponential Backoff + Jitter** | Increasing retry delays progressively with randomness so colliding goroutines spread cleanly instead of re-colliding together. |
| 6 | **MVCC (`SQLSTATE 40001`)** | PostgreSQL Multi-Version Concurrency Control serialization abort signaling safe application retry (`IsRetryableConflict`). |
| 7 | **Canary Probe (`Half-Open`)** | Sending strictly 1 test request (`HalfOpenMaxProbes=1`) after cooldown timeout to check whether a crashed dependency recovered. |
| 8 | **Coordinated Omission** | Load-testing measurement bias where closed-loop callers wait for slow responses, under-reporting true `P99` queuing stalls. |
| 9 | **Virtual Clock (`FastForward`)** | Programmable deterministic clock advancing TTLs instantaneously in tests (`0ms`) without flaky OS `time.Sleep`. |
| 10 | **Barrier Channel (`close(gate)`)** | Blocking `N` test goroutines on `<-gate` then closing `gate` once so every thread attacks on the identical nanosecond. |
| 11 | **Copy-on-Read Map Snapshot** | Copying struct values (`copyRec := *existing`) inside a mutex lock instead of returning shared heap pointers (`FIND-W5-02`). |
| 12 | **Shallow Pointer Aliasing** | Concurrency hazard where callers read/write a returned map pointer simultaneously after releasing the owning mutex. |
| 13 | **Idempotent Receipt Replay** | Returning original saved JSON + `Idempotent-Replayed: true` cleanly for identical legitimate retries without re-running settlement. |
| 14 | **Tamper Fingerprinting (`422`)** | Comparing SHA-256 hash of incoming JSON body against stored `IdempotencyRecord.RequestHash` (`422 Unprocessable Entity` on swap). |
| 15 | **Anti-Replay Window (`+/-300s`)** | Rejecting captured valid requests outside 5 minutes (`X-Novaris-Timestamp` checked inside `HMACMiddleware` -> `401`). |
| 16 | **Circular Self-Transfer (`A -> A`)** | Blocking payments where payer and recipient UUIDs match cleanly (`400 Bad Request` / `ErrSelfTransferDenied`). |
| 17 | **Fencing Token (`monotonic int`)** | Storage-checked increasing lock epoch rejecting stalled zombie writers (`1 < 2` -> `ErrStaleFencingToken`). |
| 18 | **Regression Drift Gate** | Automated `CompareBaselines()` SLA failure triggered if candidate `P95` latency regresses beyond configured budget. |
| 19 | **Static AST Audit (`gopls check`)** | Compiler-grade type & diagnostic check verifying all `147` Go source files without leaving hidden dead/broken code. |
| 20 | **Chaos Readiness Gate** | Pre-chaos review proving locks, OCC, breakers, and baselines work cleanly before killing live containers on Day 36. |

---

### 11P. Deep Dissection of `docs/adr/0013-week5-concurrency-safety-review-and-findings.md` (Nygard Format)

Inspect [`docs/adr/0013-week5-concurrency-safety-review-and-findings.md`](../../../docs/adr/0013-week5-concurrency-safety-review-and-findings.md) (`84 lines`) cleanly following Michael Nygard's canonical ADR standard:
* **Section 1 (`Context & Purpose`):** Explains why pausing at Day 35 closes cognitive & architectural drift before Day 36 chaos container kills.
* **Section 2 (`Spaced Recall & Architectural Clarity`):** Permanently records our answers to **CAP Trade-Offs (`From Memory`)**, **Redlock's Job vs. OCC's Job (`Explain`)**, **Why Single Redis Fails Quorum**, and **Expired Lock TTL Behavior**.
* **Section 3 (`Documented Concurrency Findings`):** Catalogs `FIND-W5-01` (live `k6` `db == nil` Postgres dial trap), `FIND-W5-02` (`idempotency.go` `StatusFailed` concurrent re-claim CAS + pointer aliasing), and `FIND-W5-03` (virtual clocks + `close(startGate)` determinism).
* **Section 4 (`Consolidated Scorecard`):** Maps every milestone (`Days 29–35`) directly to its verified certifier binary and observed passing metric.
* **Section 5 (`Decision & Sign-Off Readiness`):** Records formal **`Accepted`** approval unlocking Week 6 (`Days 36–42`).

---

### 11Q. Revisiting `FIND-W5-01` (`main.go` Postgres Fallback) & `FIND-W5-02` (`idempotency.go` `StatusFailed` CAS) Together

Why were `FIND-W5-01` and `FIND-W5-02` the two highest-value bugs caught during all of Week 5?
- **Both passed 100% of naive unit tests!**
  * `FIND-W5-01` only manifested when the **real compiled `novaris-gateway` binary** booted outside Docker with no local Postgres port open while **Grafana `k6 v1.8.3`** hammered `POST /v1/payments`.
  * `FIND-W5-02` only manifested during **adversarial concurrency review** when `25` goroutines collided behind `startGate` retrying a previously *failed* (`StatusFailed`) `Idempotency-Key`!
- Fixing both at the root (`db.PingContext` startup zeroing + atomic `StatusFailed -> StatusInProgress` CAS inside `s.mu.Lock()`) transformed Week 5 from textbook theory into hardened production Go software!

---

### 11R. Complete Circuit Breaker State Transition Table + SLA Guard Rules Verified on Day 35

| Current State | Trigger Event Observed | Next State | Downstream Call Behavior Verified (`week5audit`) |
| :--- | :--- | :---: | :--- |
| **`CLOSED`** | Failures `< FailureThreshold` (`< 3`) | **`CLOSED`** | RPC forwarded normally (`invocations++`) |
| **`CLOSED`** | `3` consecutive `503` errors OR `>8ms` slow calls | **`OPEN`** | Breaker trips (`TripCount = 1`) |
| **`OPEN`** | Call arrives before `CooldownTimeout` (`10s`) | **`OPEN`** | **Fail-Fast `ErrCircuitOpen` (`0` leaked RPCs -> `EvaluateWithFallback` returns `CLEARED`/`REVIEW`)** |
| **`OPEN`** | Virtual clock / wall time `>= CooldownTimeout` | **`HALF_OPEN`** | Permits strictly `HalfOpenMaxProbes = 1` canary test request |
| **`HALF_OPEN`** | Probe fails or exceeds SLA | **`OPEN`** | Resets cooldown immediately shielding downstream pod |
| **`HALF_OPEN`** | `HalfOpenSuccessTarget = 2` consecutive clean probes | **`CLOSED`** | Self-heals (`RecoveryCount = 1`), full ML traffic resumes |

---

### 11S. Production FinTech Operations Guide: Which Alert Fires for CAP Partition vs OCC Contention vs Open Breaker?

| Operational Scenario in Prod | Subsystem Alert Signature | Automatic Self-Healing Action Already Built | On-Call Runbook Action |
| :--- | :--- | :--- | :--- |
| **3 of 5 Redis Masters Cut** | `ErrLockAcquisitionFailed` spike (`CP` refusal) | Prevents split-brain writes cleanly; Watchdog revokes active context (`ErrLockLeaseLost`) | Restore cut Redis quorum pods / inspect network ACLs |
| **Redis Feature Cache Down** | `Features.FallbackUsed == true` metric climbs | `FeatureEnricher` serves baseline `AP` vectors without stalling `>5K RPS` stream | Recover Redis instance while zero payments drop |
| **PostgreSQL Row Contention Burst** | `occ_conflicts_detected` increases | Bounded exponential backoff + jitter retries cleanly (`32/32` resolved in `3.066ms`) | Monitor `P95`; confirm Redlock key sharding healthy |
| **Phase 4 Fraud ML Pod OOM** | `circuit_breaker_state == OPEN` | `ResilientFraudScorer` quarantines `$5,000+` to `REVIEW`, clears safe low-risk (`0` gateway crashes) | Restart Fraud ML pod; breaker auto-heals via `HALF_OPEN` |
| **Bot Attacking `Idempotency-Key`** | `HTTP 409 / 422 / 401` spike (`5xx == 0`) | Deterministic rejection in `<1 µs`, `0` double-spend breaches | Block attacker JWT `sub` / IP at WAF cleanly |

---

### 11T. 10-Point Week 5 Graduation Checklist Before Unlocking Day 36 Chaos Engineering

1. ✅ All 5 CAP/PACELC subsystems audited programmatically (`3 CP`, `2 AP`) in [`theory.go`](../../../services/gateway/internal/concurrency/theory.go) & [`ADR-0012`](../../../docs/adr/0012-cap-theorem-pacelc-and-concurrency-safety-model.md).
2. ✅ Spaced Recall proofs verified: single Redis failover race vs `3/5` Redlock quorum + stale TTL fencing token & Lua Compare-And-Delete.
3. ✅ Clear orthogonal boundary proven between Redlock's job (RAM contention serialization) and OCC's job (`version` + fencing storage invariant).
4. ✅ Circuit Breaker state machine (`Closed -> Open -> Half-Open -> Closed`) verified protecting downstream Fraud ML calls + AP fallback.
5. ✅ Reproducible Grafana `k6 v1.8.3` & Go baselines persisted (`loadtests/baselines/`) with zero-regression `CompareBaselines` gate.
6. ✅ Adversarial `100` overdraft + `64` split + `781` live `k6` double-spend storm verified (`0` breaches).
7. ✅ All 3 real Week 5 bugs documented & regression-locked inside [`ADR-0013`](../../../docs/adr/0013-week5-concurrency-safety-review-and-findings.md).
8. ✅ Consolidated 6-stage [`week5audit` CLI](../../../services/gateway/cmd/week5audit/main.go) (`6/6` certified) + [`week5_day35_test.go`](../../../services/gateway/week5_day35_test.go) (`4/4` subtests + benchmark) passing cleanly.
9. ✅ Re-ran EVERY Day 29–34 verification CLI (`verifycap`, `verifyredlock_d30`, `verifyocc`, `verifybreaker`, `verifybaseline`, `verifyadversarial`) + ALL Master Suites (`TestDay29..34`).
10. ✅ Full multi-module Go test regression (`-p 1`) & `gopls check` across all **`147` Go source files** exited cleanly (`0` errors).

---

### 11U. Side-by-Side Regression Ledger: Day 33 Baselines + Day 34 Attacks Audited Programmatically by Day 35

| Persisted JSON File (`loadtests/baselines/`) | Verified Schema & Key Fields | Audited Today by `W5-D33` / `W5-D34` |
| :--- | :--- | :--- |
| [`go_baseline_latest.json`](../../../loadtests/baselines/go_baseline_latest.json) | `17,244.2 req/s`, `P95=3.503ms`, `SLAGate.Passed=true` | ✅ `PASS` via `LoadBaselineReport` + `CompareBaselines` |
| [`k6_baseline_latest.json`](../../../loadtests/baselines/k6_baseline_latest.json) | `174.4 req/s`, `P95=1.539ms`, `thresholds_passed=true` | ✅ `PASS` verified live on disk |
| [`k6_stress_latest.json`](../../../loadtests/baselines/k6_stress_latest.json) | `459.6 req/s`, `P95=1.358ms`, `thresholds_passed=true` | ✅ `PASS` verified live on disk |
| [`k6_adversarial_latest.json`](../../../loadtests/baselines/k6_adversarial_latest.json) | `781` live malicious attacks -> `double_spend_breaches: 0` | ✅ `PASS` verified live on disk |

---

### 11V. Beginner Line-by-Line Dissection of `week5_day35_test.go` (`Subtest 1..4`)

Trace every key block inside [`services/gateway/week5_day35_test.go`](../../../services/gateway/week5_day35_test.go) (`337 lines`):
* **`Subtest1` (`lines 59–140`):** Creates `5` mock Redis nodes, closes nodes `2, 3, 4` leaving `2/5` (`<3`), confirms `rl.Acquire(...)` returns `redis.ErrLockAcquisitionFailed` (`CP`), then swaps over to `FeatureEnricher` with `fStore.SetFailNextGet(true)` confirming `HandleMessage` still publishes `novaris.tx.enriched` cleanly with `FallbackUsed == true` (`AP`).
* **`Subtest2` (`lines 145–206`):** Calls `build5NodeRedlockMocks()`, acquires `lease1` (`FencingToken=1`), fast-forwards `3s` past `2s TTL`, settles `$70` safely using `lease2` (`FencingToken=2`), proves stale `lease1` is rejected with `settlement.ErrStaleFencingToken`, then fires `20` unlocked OCC transfers concurrently proving `o-src = $100` and `o-dst = $100`.
* **`Subtest3` (`lines 211–285`):** Trips `ResilientFraudScorer` into `OPEN` state, mounts the full Gateway auth + rate-limit + `IdempotencyMiddleware` chain calling `scorer.EvaluateWithFallback`, verifies Call #1 clears smoothly via `circuit-fallback-guard`, Call #2 replays idempotently (`Idempotent-Replayed: true`, `settled=1`), and Call #3 tampers `$99,999` failing cleanly with `HTTP 422`.
* **`Subtest4` (`lines 290–314`):** Walks cleanly to repo root (`filepath.Join(wd, "..", "..")`) verifying saved baselines + red-team JSON + `ADR-0013` are physically persisted and valid.

---

### 11W. Beginner Line-by-Line Dissection of `verifyDay30RedlockQuorumAndTTL` & `verifyDay31OCCvsRedlockSeparation`

Look closely at [`week5audit/main.go`](../../../services/gateway/cmd/week5audit/main.go) lines `206–326`:
* Inside **`verifyDay30RedlockQuorumAndTTL` (`lines 206–253`)**: Instead of slowing CI with real timers, `m.FastForward(2 * time.Second)` advances all 5 nodes past `1500ms TTL`, `lease2` grabs `token2 = 2 > token1 = 1`, zombie `lease1.Release(ctx)` attempts deletion and leaves `insp.ActiveTokens[lease2.Token()] == 5` untouched (`stale_lua_safe=true`), and closing 3 of 5 nodes produces `minority_2of5_refused=true`!
* Inside **`verifyDay31OCCvsRedlockSeparation` (`lines 258–326`)**: `32` concurrent goroutines release behind `startGate` without Redlock; all `32` hit version collisions (`conflicts_retried = 51`), retry automatically cleanly (`32-worker_occ_settled = 32`, `conservation_debits = 32000`), AND separately `MockLedgerRepository` blocks stale zombie `token = 1` cleanly (`stale_fencing_blocked=true`) — giving hands-on mathematical proof that Redlock coordinates turns while OCC protects storage commits!

---

## 12. Step-by-Step Observed Execution Logs: `week5audit`, `TestDay35`, Re-Run of All Days 29–34 CLIs & Suites, and `gopls` (`147 Go Files`)

All outputs below were captured verbatim in our unified verification run after all final code, ADR, and comment edits completed (`exit code 0`):

### 12.1 Day 35 `cmd/week5audit` CLI & CI Unit Check Output (Verbatim)
```text
=== 1. DAY 35 WEEK5AUDIT CLI & UNIT TEST ===

================================================================================
  NOVARIS • PHASE 3 (DAY 35): WEEK 5 CONCURRENCY SAFETY RETROSPECTIVE AUDIT     
  Outcome: Concurrency findings documented.                                   
================================================================================
  • Timestamp (UTC): 2026-12-04T10:09:21Z

[PASS] ── W5-D29 (Day 29): CAP & PACELC Trade-Offs (CP Ledger vs AP Enricher + ADR-0012) (792µs)
      ✓ subsystems=5 (CP=3 AP=2) | partition_cp_refused=true | partition_ap_fallback=true | adr12=true

[PASS] ── W5-D30 (Day 30): 5-Node Redlock Quorum, Stale TTL Expiry & Lua Safe Release (748µs)
      ✓ token1=1 < token2=2 | stale_lua_safe=true | minority_2of5_refused=true

[PASS] ── W5-D31 (Day 31): Redlock Serialization vs OCC Atomic Recovery Under 32-Worker Load (3.066ms)
      ✓ 32-worker_occ_settled=32 conflicts_retried=51 conservation_debits=32000 | stale_fencing_blocked=true

[PASS] ── W5-D32 (Day 32): Circuit Breaker Closed -> Open -> Half-Open & AP Fallback Shell (0s)
      ✓ tripped_OPEN=true | zero_leaked_calls=true (fallback=CLEARED) | self_healed_CLOSED=true

[PASS] ── W5-D33 (Day 33): Saved k6 & Go Latency Baselines + Regression Gate Integrity (1.319ms)
      ✓ go_rps=17244.2 (P95=3.503ms) | k6_base=174.4 rps (P95=1.539ms) | k6_stress=459.6 rps (P95=1.358ms) | drift_gate=true

[PASS] ── W5-D34 (Day 34/35): Double-Spend Attack Blocks, Live k6 Proof & ADR-0013 Findings (3.269ms)
      ✓ 100_overdraft_settled=1 (blocked=99) | negative_self_blocked=40 | k6_live_attacks=781 (breaches=0) | adr13=true

================================================================================
  🏆 STATUS: WEEK_5_CONCURRENCY_CERTIFIED (6/6 Stages Certified)
  📘 Outcome Certified: Concurrency findings documented. Ready for Week 6 Chaos Engineering (Day 36)!
================================================================================

=== RUN   TestRunWeek5ConcurrencyAudit_All6StagesPass
--- PASS: TestRunWeek5ConcurrencyAudit_All6StagesPass (0.01s)
PASS
ok  	github.com/charan21042005/novaris/services/gateway/cmd/week5audit	2.673s
```

### 12.2 Day 35 Consolidated Master Suite & Benchmark Output (Verbatim)
```text
=== 2. DAY 35 MASTER SUITE & BENCHMARK ===
=== RUN   TestDay35_Week5ConcurrencyReviewMasterSuite
=== RUN   TestDay35_Week5ConcurrencyReviewMasterSuite/Subtest1_CAP_CP_vs_AP_LivePartitionProof
    week5_day35_test.go:138: ✓ Subtest 1 PASS: Verified 5 subsystems — CP Redlock 2/5 refused cleanly & AP FeatureEnricher fell back cleanly!
=== RUN   TestDay35_Week5ConcurrencyReviewMasterSuite/Subtest2_RedlockVsOCC_DistinctJobs_And_ZombieRecovery
    week5_day35_test.go:204: ✓ Subtest 2 PASS: Zombie token #1 blocked cleanly by token #2; 20-worker OCC exact (src=$100, dst=$100)!
=== RUN   TestDay35_Week5ConcurrencyReviewMasterSuite/Subtest3_CircuitBreaker_OpenAPFallback_With_GatewayIdempotency
    week5_day35_test.go:283: ✓ Subtest 3 PASS: OPEN CircuitBreaker degraded smoothly via AP fallback WHILE Layer-4 Idempotency blocked duplicates & 422 tampers!
=== RUN   TestDay35_Week5ConcurrencyReviewMasterSuite/Subtest4_Week5SavedArtifactsAndFindingsVerified
    week5_day35_test.go:312: ✓ Subtest 4 PASS: Go baseline (17244.2 rps), k6 red-team (0 breaches), & ADR-0013 verified on disk!
--- PASS: TestDay35_Week5ConcurrencyReviewMasterSuite (0.01s)
    --- PASS: TestDay35_Week5ConcurrencyReviewMasterSuite/Subtest1_CAP_CP_vs_AP_LivePartitionProof (0.00s)
    --- PASS: TestDay35_Week5ConcurrencyReviewMasterSuite/Subtest2_RedlockVsOCC_DistinctJobs_And_ZombieRecovery (0.00s)
    --- PASS: TestDay35_Week5ConcurrencyReviewMasterSuite/Subtest3_CircuitBreaker_OpenAPFallback_With_GatewayIdempotency (0.00s)
    --- PASS: TestDay35_Week5ConcurrencyReviewMasterSuite/Subtest4_Week5SavedArtifactsAndFindingsVerified (0.00s)
PASS
ok  	github.com/charan21042005/novaris/services/gateway	0.266s
goos: windows
goarch: amd64
pkg: github.com/charan21042005/novaris/services/gateway
cpu: 13th Gen Intel(R) Core(TM) i7-1360P
BenchmarkDay35_Week5HardenedTransactionCheck-16    	  838942	      1765 ns/op	     947 B/op	       6 allocs/op
PASS
ok  	github.com/charan21042005/novaris/services/gateway	1.748s
```

### 12.3 Re-Run of ALL Six Days 29–34 CLIs & Integration Suites (`Do: Re-run Days 29-34's verification steps once more`) (Verbatim)
```text
--- Running verifycap ---
  🏆 STATUS: DAY_29_CAP_THEORY_CERTIFIED (5/5 Stages Certified)
--- Running verifyredlock_d30 ---
  🏆 STATUS: DAY_30_REDLOCK_REFINEMENT_CERTIFIED (5/5 Stages Certified)
--- Running verifyocc ---
  🏆 STATUS: DAY_31_OCC_REFINEMENT_CERTIFIED (5/5 Stages Certified)
--- Running verifybreaker ---
  🏆 STATUS: DAY_32_CIRCUIT_BREAKER_CERTIFIED (5/5 Stages Certified)
--- Running verifybaseline ---
  🏆 STATUS: DAY_33_LOAD_TESTING_CERTIFIED (5/5 Stages Certified)
--- Running verifyadversarial ---
  🏆 STATUS: DAY_34_ADVERSARIAL_CERTIFIED (5/5 Stages Certified)

=== 4. RE-RUN DAYS 29-34 MASTER SUITES ===
--- PASS: TestDay34_AdversarialDoubleSpendMasterSuite (0.02s)
--- PASS: TestDay32_CircuitBreakerMasterSuite (0.02s)
--- PASS: TestDay29_CAPTheoryAndConcurrencyModelMasterSuite (0.01s)
--- PASS: TestDay33_LoadTestingSetupMasterSuite (0.23s)
--- PASS: TestDay31_OCCRefinementMasterSuite (0.02s)
--- PASS: TestDay30_RedlockRefinementMasterSuite (0.03s)
PASS
ok  	github.com/charan21042005/novaris/services/gateway	0.796s
```

### 12.4 Full Multi-Module Regression (`-p 1`) & `gopls check` Across All 147 Go Source Files (Verbatim)
```text
ok  	github.com/charan21042005/novaris/services/gateway	4.709s
ok  	github.com/charan21042005/novaris/services/gateway/cmd/verifyadversarial	0.368s
ok  	github.com/charan21042005/novaris/services/gateway/cmd/verifybaseline	0.556s
ok  	github.com/charan21042005/novaris/services/gateway/cmd/verifybreaker	1.204s
ok  	github.com/charan21042005/novaris/services/gateway/cmd/verifycap	1.183s
ok  	github.com/charan21042005/novaris/services/gateway/cmd/verifyocc	2.159s
ok  	github.com/charan21042005/novaris/services/gateway/cmd/verifyredlock_d30	2.288s
ok  	github.com/charan21042005/novaris/services/gateway/cmd/week5audit	2.244s
ok  	github.com/charan21042005/novaris/services/gateway/internal/adversarial	2.444s
ok  	github.com/charan21042005/novaris/services/gateway/internal/concurrency	1.192s
ok  	github.com/charan21042005/novaris/services/gateway/internal/loadbaseline	3.212s
ok  	github.com/charan21042005/novaris/services/gateway/internal/occ	1.325s
ok  	github.com/charan21042005/novaris/services/gateway/internal/redis	3.109s
ok  	github.com/charan21042005/novaris/services/gateway/internal/resilience	1.204s
ok  	github.com/charan21042005/novaris/services/settlement	1.977s
ok  	github.com/charan21042005/novaris/services/enrichment	2.161s
GOPLS_EXIT=0 TOTAL_GO_FILES=147
```

---

## 13. Copy-Paste Master Week 5 Verification Runbook (PowerShell & Bash)

#### Windows PowerShell:
```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris"

# 1. Execute Day 35 Consolidated 6-Stage Week 5 Concurrency Review CLI & Test:
go run ./services/gateway/cmd/week5audit
go run ./services/gateway/cmd/week5audit -json
go test -v -count=1 ./services/gateway/cmd/week5audit/...

# 2. Execute Day 35 Integrated Master Suite & Hardened Transaction Micro-Benchmark:
go test -v -count=1 -run "TestDay35_Week5ConcurrencyReviewMasterSuite" ./services/gateway
go test -run=^$ -bench=BenchmarkDay35_Week5HardenedTransactionCheck -benchmem ./services/gateway

# 3. Re-Run ALL Days 29–34 Verification CLIs & Integration Suites ("Do" Curriculum Mandate):
foreach ($cli in @('verifycap','verifyredlock_d30','verifyocc','verifybreaker','verifybaseline','verifyadversarial')) {
    go run "./services/gateway/cmd/$cli"
}
go test -v -count=1 -run "TestDay(29|30|31|32|33|34)_" ./services/gateway

# 4. Full Multi-Module Regression & Static AST Type Verification (147 Go Files):
go test -p 1 -count=1 ./services/gateway/... ./services/settlement/... ./services/enrichment/...
$allGo = Get-ChildItem -Recurse -Filter "*.go" services | ForEach-Object { $_.FullName }
& gopls check @allGo
```

#### Linux / macOS Bash:
```bash
go run ./services/gateway/cmd/week5audit
go test -v -count=1 ./services/gateway/cmd/week5audit/...
go test -race -v -count=1 -run "TestDay(29|30|31|32|33|34|35)_" ./services/gateway
go test -run='^$' -bench=BenchmarkDay35_Week5HardenedTransactionCheck -benchmem ./services/gateway
```

---

## 14. Week 5 Consolidated Verification Matrix, Outlook to Day 36 (`Chaos Intro`) & Certification Stamp

| Check Target | Scope Certified | Result |
| :--- | :--- | :---: |
| **`docs/adr/0013-...md`** | Written CAP trade-offs, Redlock vs OCC separation, Spaced Recall (single Redis + expired TTL), & `FIND-W5-01..03` | ✅ Accepted |
| **`cmd/week5audit`** | `6/6` consolidated stages (`W5-D29..W5-D34`: `WEEK_5_CONCURRENCY_CERTIFIED`) + CI test | ✅ PASS (`2.673s`) |
| **`TestDay35_...MasterSuite`** | `4/4` cross-layer integration proofs + `BenchmarkDay35_Week5HardenedTransactionCheck` (`1765 ns/op`) | ✅ PASS (`0.266s`) |
| **Days 29–34 CLI Re-Runs** | `verifycap`, `verifyredlock_d30`, `verifyocc`, `verifybreaker`, `verifybaseline`, `verifyadversarial` | ✅ `6/6` Certified |
| **Days 29–34 Suites Re-Run** | `TestDay29..34_*` integration suites unified run | ✅ PASS (`0.796s`) |
| **Multi-Module + `gopls check`** | Full `./services/gateway/... ./services/settlement/... ./services/enrichment/...` regression + static AST (`147` Go files) | ✅ `GOPLS_EXIT=0 (147 files)` |

### Outlook to Day 36 — Chaos Engineering Intro (`Week 6 Begins!`)
With **Week 5 (`Days 29–35`)** formally certified, every concurrency invariant documented cleanly in `ADR-0013`, and every Day 29–34 verification probe green, **Day 36 (`Chaos Engineering Intro`)** steps into Week 6 by deliberately **killing containers mid-transaction** (`Docker` / failure injection) and verifying NOVARIS recovers seamlessly with zero lost or duplicated money!

```text
╔════════════════════════════════════════════════════════════════════════════════════════╗
║              NOVARIS PHASE 3 • DAY 35 WEEK 5 CONCURRENCY CERTIFICATION STAMP           ║
╠════════════════════════════════════════════════════════════════════════════════════════╣
║ Milestone:   Day 35 — Buffer & Review (Week 5 Concurrency Safety Retrospective)        ║
║ Verified By: cmd/week5audit (6/6) + TestDay29..35 Suites + ADR-0013 + 147 gopls files  ║
║ Outcome:     Concurrency findings documented. (Week 5 Complete -> Ready for Chaos!)    ║
╚════════════════════════════════════════════════════════════════════════════════════════╝
```

---

<div align="center">

<!-- Bottom Banner -->
<p align="center">
  <img src="../../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

<p align="center">
  <strong>🎓 NOVARIS Engineering Action Logs • Phase 3 Vault (Concurrency Safety • Day 35 Complete) • Maintained by <a href="https://github.com/charan21042005">Tokachichu Sri Charan</a></strong>
</p>

</div>
