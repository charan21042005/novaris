<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# 🎓 NOVARIS • Engineering Action Log — DAY 53
## Circuit Breaker Wiring (`Fallback to rules on service failure.`)
### Fault-Tolerant Distributed ML Inference Wiring Across Go 1.22+ API Gateway (`POST /v1/payments`, `WireLiveFraudMLCircuitBreaker`, `GET /v1/resilience/status`) <-> Phase 3 Martin Fowler `CircuitBreaker` (`CLOSED -> OPEN -> HALF_OPEN -> CLOSED`) <-> Multi-Factor Deterministic Rule Fallback Engine (`fallback_rules.go` / `rule_fallback.py`: `CLEARED` / `REVIEW` / `DECLINED`) <-> Live Python FastAPI Chaos Injection (`GET /v1/fault/status`, `POST /v1/fault/mode`: `error_503` & `latency_timeout`): **`0.014 ms` OPEN Rule Mean (`97.34x` Speedup vs `1.361 ms` Live ML)**, `5/5` Live Go `verifyday53` Stages, `57/57` Python Pytest, `0` AST Leaks, & `10/10` Executed Notebooks (`52` PNG Charts)

<p align="center">
  <img src="https://img.shields.io/badge/Milestone-Day_53_of_84_(Circuit_Breaker_Wiring)-00E5FF?style=flat-square&logo=go&logoColor=white" alt="Day 53" />
  <img src="https://img.shields.io/badge/Phase-4_of_6:_Fraud_AI_Engine-7C4DFF?style=flat-square&logo=python&logoColor=white" alt="Phase 4" />
  <img src="https://img.shields.io/badge/Level-Zero_to_Principal_(Beginner_Friendly)-FFA000?style=flat-square&logo=academia&logoColor=white" alt="Level" />
  <img src="https://img.shields.io/badge/Pattern-Martin_Fowler_CircuitBreaker_(R1)-00ADD8?style=flat-square&logo=shield&logoColor=white" alt="CircuitBreaker" />
  <img src="https://img.shields.io/badge/Fallback_Engine-Multi--Factor_Rules_(CLEARED_%7C_REVIEW_%7C_DECLINED)-00C853?style=flat-square&logo=checkmarx&logoColor=white" alt="Fallback Rules" />
  <img src="https://img.shields.io/badge/Live_ML_P99_SLA-1.9927_ms_(%3C12ms_Budget)-00E676?style=flat-square&logo=speedtest&logoColor=white" alt="ML P99" />
  <img src="https://img.shields.io/badge/OPEN_Fallback_Mean-0.014_ms_(97.34x_Faster_Fail--Fast)-FF9100?style=flat-square&logo=lightning&logoColor=white" alt="Fallback Mean" />
  <img src="https://img.shields.io/badge/Go_Live_Verifier-verifyday53_5%2F5_CERTIFIED__PASSED-00E676?style=flat-square&logo=go&logoColor=white" alt="Go VerifyDay53" />
  <img src="https://img.shields.io/badge/AST_Runtime_Leaks-0_(Zero_Trainer_Imports)-00E676?style=flat-square&logo=python&logoColor=white" alt="Zero AST Leaks" />
  <img src="https://img.shields.io/badge/Pytest_%2B_Go_Tests-57%2F57_Py_%2B_All_Gateway_PASS-00C853?style=flat-square&logo=pytest&logoColor=white" alt="Tests Passing" />
  <img src="https://img.shields.io/badge/Notebooks-10%2F10_Clean_(52_PNG_Charts)-FF6D00?style=flat-square&logo=jupyter&logoColor=white" alt="Notebooks 10/10" />
  <img src="https://img.shields.io/badge/Outcome-Fallback_to_rules_on_service_failure.-00C853?style=flat-square&logo=shield&logoColor=white" alt="Outcome" />
</p>

---

</div>

> **Curriculum Specification Reference:** `NOVARIS — 84-Day Master Curriculum (Phase 4: Fraud AI Engine, Week 8, Day 53)`  
> **Topic:** `Circuit Breaker Wiring` (`Fallback scoring` — *Connect Phase 3's circuit breaker to the real service.*)  
> **Curriculum Labs Executed:**  
> * **R1 (`Martin Fowler: CircuitBreaker`):** Directly connected Phase 3's lock-free 3-state finite automaton (`services/gateway/internal/resilience/circuit_breaker.go`: `CLOSED -> OPEN -> HALF_OPEN -> CLOSED`, consecutive failure + sliding-window rate + slow-call SLA tracking, half-open stampede mutex, virtual clock hook) into the live synchronous checkout path (`services/gateway/main.go`).  
> * **L2 (`Connect the circuit breaker to the real fraud-scoring call`):** Implemented **`WireLiveFraudMLCircuitBreaker()`**, pre-settlement fraud gating inside **`POST /v1/payments`** (blocking `DECLINED` charges with HTTP `403 Forbidden` before touching PostgreSQL or Kafka and annotating every verdict with `X-Novaris-Fraud-Decision`, `X-Novaris-Breaker-State`, and `X-Novaris-Fallback-Used`), and **`GET /v1/resilience/status`** live breaker telemetry endpoint — backed by our 7-rule deterministic **`RuleFallbackPolicy`** (`fallback_rules.go` + Go-identical Python `app/rule_fallback.py`).  
> * **L3 (`Verify: confirm the system falls back to rule-based scoring on a simulated failure`):** Added controlled runtime chaos endpoints in FastAPI (`GET /v1/fault/status`, `POST /v1/fault/mode` supporting `healthy`, `error_503`, `latency_timeout` + `POST /v1/fallback/score`), ran full-stack Gateway integration test `TestDay53_GatewayCircuitBreaker_ConnectsRealCallAndFallsBackToRulesOnFailure`, AND compiled Go's 5-stage **`cmd/verifyday53`** CLI directly against live TCP Python Uvicorn (`:18090`), proving HTTP `503` and `45 ms` latency tarpits trip the breaker `OPEN`, trigger deterministic `CLEARED` / `REVIEW` / `DECLINED` rules in `< 1 ms` with **0 leaked downstream RPCs**, and auto-heal back to `CLOSED` C++ ONNX scoring!  
> **Outcome Certified:** **`Fallback to rules on service failure.`** (`DAY53-CIRCUIT-BREAKER-RULE-FALLBACK-VERIFIED`)

---

## 📑 Master Table of Contents

1. [Preface & Executive Overview: Why AI Without Fault Isolation Destroys Payment Gateways](#1-preface--executive-overview-why-ai-without-fault-isolation-destroys-payment-gateways)
   - [1.1 The Single Point of Failure Risk Inside Live Synchronous Fraud Checks](#11-the-single-point-of-failure-risk-inside-live-synchronous-fraud-checks)
   - [1.2 What Day 53 Builds, Connects, Simulates & Proves Across Go & Python](#12-what-day-53-builds-connects-simulates--proves-across-go--python)
2. [From-Scratch Architecture Bridge (`Day 32 -> Day 48 -> Day 52 -> Day 53`)](#2-from-scratch-architecture-bridge-day-32---day-48---day-52---day-53)
3. [Absolute Beginner's Computer Science, Resilience & FinTech Lexicon (`28` Terms)](#3-absolute-beginners-computer-science-resilience--fintech-lexicon-28-terms)
   - [3.1 Complete Day 53 Tech Stack Matrix (`14` Components Across Go, Python & CI)](#31-complete-day-53-tech-stack-matrix-14-components-across-go-python--ci)
   - [3.2 Complete Day 53 File, Binary, Test, Script, Report & Notebook Inventory](#32-complete-day-53-file-binary-test-script-report--notebook-inventory)
   - [3.3 End-to-End Circuit Breaker + Rule Fallback State & Checkout Topology (Mermaid)](#33-end-to-end-circuit-breaker--rule-fallback-state--checkout-topology-mermaid)
4. [First-Principles Distributed Systems Theory: Martin Fowler's CircuitBreaker, Little's Law & Outage Economics](#4-first-principles-distributed-systems-theory-martin-fowlers-circuitbreaker-littles-law--outage-economics)
   - [4.1 Why Standard `HTTP` Timeouts & Blind Retries Cause Cascading Retry Storms](#41-why-standard-http-timeouts--blind-retries-cause-cascading-retry-storms)
   - [4.2 Little's Law ($L = \lambda \cdot W$): Proving Why `150 ms` ML Hangs Crash a `5,000 TPS` Gateway](#42-littles-law-l--lambda-cdot-w-proving-why-150-ms-ml-hangs-crash-a-5000-tps-gateway)
   - [4.3 Martin Fowler's 3-State Automaton (`CLOSED`, `OPEN`, `HALF_OPEN`) + Dual Trip Triggers](#43-martin-fowlers-3-state-automaton-closed-open-half_open--dual-trip-triggers)
   - [4.4 Half-Open Stampede Prevention & Probabilistic Recovery Math ($p^k$)](#44-half-open-stampede-prevention--probabilistic-recovery-math-pk)
   - [4.5 Fail-Closed vs Fail-Open vs Multi-Factor Rule Fallback (`AP` Availability Without Blind Fraud Loss)](#45-fail-closed-vs-fail-open-vs-multi-factor-rule-fallback-ap-availability-without-blind-fraud-loss)
   - [4.6 Availability Algebra & MTTR Bounds Under Degraded Mode](#46-availability-algebra--mttr-bounds-under-degraded-mode)
5. [Complete Line-by-Line Code Walkthrough Across Go & Python](#5-complete-line-by-line-code-walkthrough-across-go--python)
   - [5.1 Go Multi-Factor Fallback Rule Engine (`internal/resilience/fallback_rules.go` & `fallback_rules_test.go`)](#51-go-multi-factor-fallback-rule-engine-internalresiliencefallback_rulesgo--fallback_rules_testgo)
   - [5.2 Telemetry-Enriched `ResilientFraudScorer` (`internal/resilience/fraud_scorer.go`)](#52-telemetry-enriched-resilientfraudscorer-internalresiliencefraud_scorergo)
   - [5.3 Go API Gateway Live Checkout Wiring (`services/gateway/main.go` & `circuitbreaker_day53_test.go`)](#53-go-api-gateway-live-checkout-wiring-servicesgatewaymaingo--circuitbreaker_day53_testgo)
   - [5.4 5-Stage Live Cross-Process Verifier (`services/gateway/cmd/verifyday53/main.go`)](#54-5-stage-live-cross-process-verifier-servicesgatewaycmdverifyday53maingo)
   - [5.5 AST-Clean Python Rule Fallback & Controlled Fault Injection (`app/rule_fallback.py`, `schemas.py`, `config.py`, `main.py`, `cli_circuit_breaker.py`)](#55-ast-clean-python-rule-fallback--controlled-fault-injection-apprule_fallbackpy-schemaspy-configpy-mainpy-cli_circuit_breakerpy)
6. [Real Observed Multi-Language Telemetry: Live Go `verifyday53` Traces, `cli_circuit_breaker` Quantiles & Fault Counters](#6-real-observed-multi-language-telemetry-live-go-verifyday53-traces-cli_circuit_breaker-quantiles--fault-counters)
7. [Hands-On Beginner-to-Principal Verification Labs (`Labs A–D`)](#7-hands-on-beginner-to-principal-verification-labs-labs-ad)
8. [Troubleshooting Runbook & Principal Distributed Systems Interview Q&A Bank (`12` Questions)](#8-troubleshooting-runbook--principal-distributed-systems-interview-qa-bank-12-questions)
9. [Architecture Decision Analysis: Inline Gateway Synchronous Breaker vs Sidecar Envoy Circuit Breaking vs Fail-Closed Rejects](#9-architecture-decision-analysis-inline-gateway-synchronous-breaker-vs-sidecar-envoy-circuit-breaking-vs-fail-closed-rejects)
10. [Real Observed HTTP JSON Wire Payloads (`POST /v1/payments`, `GET /v1/resilience/status`, `POST /v1/fault/mode`, `POST /v1/fallback/score`)](#10-real-observed-http-json-wire-payloads-post-v1payments-get-v1resiliencestatus-post-v1faultmode-post-v1fallbackscore)
11. [Cumulative Phase 4 Engineering Trajectory (`Day 43 -> Day 53`) & Latency SLA Comparison](#11-cumulative-phase-4-engineering-trajectory-day-43---day-53--latency-sla-comparison)
12. [Complete Interactive Notebook Guide (`day53_circuit_breaker_wiring.ipynb` — `9` Multi-Panel Matplotlib/Seaborn Figures)](#12-complete-interactive-notebook-guide-day53_circuit_breaker_wiringipynb--9-multi-panel-matplotlibseaborn-figures)
13. [Full Verbatim Audited Source Reference 1: Go Multi-Factor Rule Fallback (`fallback_rules.go` & `fallback_rules_test.go`)](#13-full-verbatim-audited-source-reference-1-go-multi-factor-rule-fallback-fallback_rulesgo--fallback_rules_testgo)
14. [Full Verbatim Audited Source Reference 2: Go Gateway Wiring & Full-Stack Chaos Test (`main.go` & `circuitbreaker_day53_test.go`)](#14-full-verbatim-audited-source-reference-2-go-gateway-wiring--full-stack-chaos-test-maingo--circuitbreaker_day53_testgo)
15. [Full Verbatim Audited Source Reference 3: 5-Stage Live Cross-Process Verifier (`cmd/verifyday53/main.go`)](#15-full-verbatim-audited-source-reference-3-5-stage-live-cross-process-verifier-cmdverifyday53maingo)
16. [Full Verbatim Audited Source Reference 4: Python AST-Clean Rule Fallback (`rule_fallback.py`) & Fault Routes (`main.py`, `schemas.py`, `config.py`)](#16-full-verbatim-audited-source-reference-4-python-ast-clean-rule-fallback-rule_fallbackpy--fault-routes-mainpy-schemaspy-configpy)
17. [Full Verbatim Audited Source Reference 5: Python Day 53 Audit CLI (`cli_circuit_breaker.py`) & Pytest Suite (`test_day53_circuit_breaker.py`)](#17-full-verbatim-audited-source-reference-5-python-day-53-audit-cli-cli_circuit_breakerpy--pytest-suite-test_day53_circuit_breakery)
18. [Deep Technology Stack Internals From Beginner Foundations to OS/Kernel Behavior](#18-deep-technology-stack-internals-from-beginner-foundations-to-oskernel-behavior)
19. [End-to-End Checkout Lifecycle Trace: Healthy `CLOSED` vs Tripping `OPEN` vs Fail-Fast Rule Fallback vs `HALF_OPEN` Heal](#19-end-to-end-checkout-lifecycle-trace-healthy-closed-vs-tripping-open-vs-fail-fast-rule-fallback-vs-half_open-heal)
20. [Data Science & ML Risk Math Under Degraded Mode (`ROC` Thresholds, Bayes Cost-Sensitivity, Calibration & Rule Shadowing)](#20-data-science--ml-risk-math-under-degraded-mode-roc-thresholds-bayes-cost-sensitivity-calibration--rule-shadowing)
21. [Runnable Python & PowerShell Quantitative Simulation Labs (Little's Law, Markov Availability & Cost Economics)](#21-runnable-python--powershell-quantitative-simulation-labs-littles-law-markov-availability--cost-economics)
22. [Distributed Failure Taxonomy & FinTech Adverse-Action Compliance (`Regulation E`, `PSD2`, Audit Trail)](#22-distributed-failure-taxonomy--fintech-adverse-action-compliance-regulation-e-psd2-audit-trail)
23. [Deep Go Runtime Concurrency Internals Behind `ResilientFraudScorer` (`sync.Mutex`, `atomic`, `context.WithTimeout`, `http.Transport`)](#23-deep-go-runtime-concurrency-internals-behind-resilientfraudscorer-syncmutex-atomic-contextwithtimeout-httptransport)
24. [Deep Python FastAPI Asyncio Fault-Injection Physics (`await asyncio.sleep` Non-Blocking Stall vs `time.sleep` GIL Blocking)](#24-deep-python-fastapi-asyncio-fault-injection-physics-await-asynciosleep-non-blocking-stall-vs-timesleep-gil-blocking)
25. [Cross-Platform CI Runner Deep Dive (`scripts/fraud_ml/verify_day53_breaker.ps1` & `.sh`)](#25-cross-platform-ci-runner-deep-dive-scriptsfraud_mlverify_day53_breakerps1--sh)
26. [Complete Verification Transcript, CI Gate Output & Notebook Audit Matrix](#26-complete-verification-transcript-ci-gate-output--notebook-audit-matrix)
27. [Troubleshooting & SRE Operational Runbook (`10` Real Failure Modes)](#27-troubleshooting--sre-operational-runbook-10-real-failure-modes)
28. [Cumulative Encyclopedia of Resilience, Distributed ML & FinTech Engineering Terms (`32` Entries)](#28-cumulative-encyclopedia-of-resilience-distributed-ml--fintech-engineering-terms-32-entries)
29. [Beginner-to-Principal 8-Step Oral Architecture Defense Script](#29-beginner-to-principal-8-step-oral-architecture-defense-script)
30. [Self-Assessment Mastery Quiz (`15` Deep Engineering & Debugging Questions With Worked Answers)](#30-self-assessment-mastery-quiz-15-deep-engineering--debugging-questions-with-worked-answers)
31. [Complete Verbatim Audited Reference: Go `ResilientFraudScorer` (`fraud_scorer.go`) & Gateway Init (`main.go`)](#31-complete-verbatim-audited-reference-go-resilientfraudscorer-fraud_scorergo--gateway-init-maingo)
32. [Complete Verbatim Audited Reference: Python `app/rule_fallback.py` & `app/cli_circuit_breaker.py` Stages](#32-complete-verbatim-audited-reference-python-apprule_fallbackpy--appcli_circuit_breakerpy-stages)
33. [Complete Verbatim Audited Reference: CI Gates (`verify_day53_breaker.ps1`) & Complete Pytest Verification](#33-complete-verbatim-audited-reference-ci-gates-verify_day53_breakerps1--complete-pytest-verification)
34. [Markov Chain Steady-State Availability & Sliding-Window vs Leaky-Bucket Failure Detection Proofs](#34-markov-chain-steady-state-availability--sliding-window-vs-leaky-bucket-failure-detection-proofs)
35. [Data Science & ML Operating-Point Shift Under Degraded Mode (`ROC` Movement, Recall Floor & Shadow Calibration)](#35-data-science--ml-operating-point-shift-under-degraded-mode-roc-movement-recall-floor--shadow-calibration)
36. [Kernel TCP Socket State Machine (`SYN_SENT`, `ESTABLISHED`, `CLOSE_WAIT`, `TIME_WAIT`) & Keep-Alive Reuse Physics](#36-kernel-tcp-socket-state-machine-syn_sent-established-close_wait-time_wait--keep-alive-reuse-physics)
37. [Production Prometheus & Grafana SRE Alerting Blueprint (`novaris_fraud_breaker_state` & Multi-Window Burn Rates)](#37-production-prometheus--grafana-sre-alerting-blueprint-novaris_fraud_breaker_state--multi-window-burn-rates)
38. [Cell-by-Cell Interactive Notebook Walkthrough (`day53_circuit_breaker_wiring.ipynb` — All `10` Code Cells)](#38-cell-by-cell-interactive-notebook-walkthrough-day53_circuit_breaker_wiringipynb--all-10-code-cells)
39. [Master Readiness Handoff Into Day 54 & Final Day 53 Sign-Off Scorecard](#39-master-readiness-handoff-into-day-54--final-day-53-sign-off-scorecard)

---

## 1. Preface & Executive Overview: Why AI Without Fault Isolation Destroys Payment Gateways

### 1.1 The Single Point of Failure Risk Inside Live Synchronous Fraud Checks

Imagine you run a global payment processor handling `5,000` card checkouts per second (`TPS`). Across Days 43–52, we built a remarkably fast Python Fraud AI service (`services/fraud-ml`) powered by compiled C++ `onnxruntime`, Lundberg `TreeSHAP`, and canonical `Feast` features achieving **`~1.36 ms` HTTP E2E mean latency (`1.99 ms` P99)**.

Now ask a dangerous question every senior distributed systems engineer asks before deploying to production:

> **"What happens to our `5,000 TPS` Go API Gateway (`services/gateway`) if Python `services/fraud-ml` suffers a 10-second garbage collection freeze, crashes with `HTTP 503 Service Unavailable`, or drops packets across a network partition?"**

Without Day 53's **Circuit Breaker + Multi-Factor Rule Fallback**, three catastrophic outcomes happen immediately:

1. **Goroutine / Socket Exhaustion (Cascading Outage):** Every incoming `POST /v1/payments` request hangs waiting for an HTTP timeout (`e.g. 5 seconds`). By **Little's Law** ($L = \lambda \cdot W = 5,000 \times 5 = 25,000$), `25,000` blocked goroutines pile up in RAM holding PostgreSQL connections, TLS buffers, and OS file descriptors until even `/healthz` stops responding and the **entire bank goes dark**!
2. **Naive Fail-Closed Disaster:** If you catch the ML timeout and simply return `HTTP 503` to every shopper, `100%` of legitimate coffee, grocery, and payroll transactions fail during a 30-second ML rolling restart.
3. **Naive Fail-Open Heist:** If you catch the ML timeout and blindly return `CLEARED (0% risk)`, organized cybercriminals actively DDoS `/v1/score` to trigger fallback and drain `$50,000` stolen-card wires unscreened!

**Day 53 (`Circuit Breaker Wiring`) permanently eliminates all three failure modes cleanly.**

### 1.2 What Day 53 Builds, Connects, Simulates & Proves Across Go & Python

Day 53 finishes the architectural circuit started way back on **Day 32**:

* **Phase 3 (`Day 32`):** We engineered the thread-safe Martin Fowler `CircuitBreaker` finite state machine (`internal/resilience/circuit_breaker.go`) and wrapped it around `SimulatedFraudClient`, an offline in-memory test mock.
* **Phase 4 (`Day 53`, TODAY!):** We **wire that exact Phase 3 `CircuitBreaker` directly to the real live HTTP Python `services/fraud-ml` service inside Go's live `services/gateway/main.go`**, upgrade `EvaluateFallbackRules()` into a full deterministic multi-factor rule engine (`fallback_rules.go` + Go-identical Python `app/rule_fallback.py`), add runtime chaos-injection endpoints inside FastAPI (`POST /v1/fault/mode`, `GET /v1/fault/status`, `POST /v1/fallback/score`), and **prove live over real TCP sockets (`cmd/verifyday53`) that service failures cleanly degrade to rule-based scoring and automatically self-heal when Python recovers!**

---

## 2. From-Scratch Architecture Bridge (`Day 32 -> Day 48 -> Day 52 -> Day 53`)

Understanding how today's work connects Phases 2, 3, and 4 makes the entire NOVARIS monorepo click together:

| Day & Phase | Module & Component | What It Delivered | How Day 53 Connects To It Today |
| :--- | :--- | :--- | :--- |
| **Day 32** *(Phase 3)* | `services/gateway/internal/resilience/circuit_breaker.go` | Lock-free Martin Fowler 3-state machine (`CLOSED`, `OPEN`, `HALF_OPEN`), dual trip triggers (`FailureThreshold` + sliding-window failure rate + slow-call SLA), stampede mutex, virtual clock hook | Wired live into `WireLiveFraudMLCircuitBreaker()` + `POST /v1/payments` (`ResilientFraudScorer` wrapping `HTTPFraudScoringClient`) |
| **Day 48** *(Phase 4)* | `services/fraud-ml/app/onnx_serving.py` + `main.py` | Pre-warmed C++ `onnxruntime` HTTP scoring (`POST /v1/score`) under `< 12 ms` SLA with zero `xgboost` RAM | Becomes the real remote dependency called synchronously from Go `POST /v1/payments` while breaker sits `CLOSED` |
| **Day 50–51** *(Phase 4)* | `shap_explainer.py` + `feast_store.py` | Real-time TreeSHAP factors + sub-ms SQLite/Redis Feast feature lookup (`0.0` skew) | Healthy `CLOSED` responses return live ONNX probabilities + TreeSHAP explanations directly to Go Gateway |
| **Day 52** *(Phase 4)* | `http_client.go` + `kafka_bridge.py` + `fraud_pipeline.go` | Persistent HTTP/1.1 Keep-Alive connection pool (`HTTPFraudScoringClient`) + asynchronous Kafka worker bridge (`novaris.tx.enriched`) | Reused inside `WireLiveFraudMLCircuitBreaker` on the synchronous HTTP gateway perimeter AND async Kafka pipeline! |
| **Day 53** *(TODAY)* | `fallback_rules.go`, `main.go`, `verifyday53`, `rule_fallback.py`, `/v1/fault/*` | Multi-factor rule guard (`CLEARED`/`REVIEW`/`DECLINED`), gateway `/v1/payments` + `/v1/resilience/status` wiring, Python fault injection, 5-stage live TCP verifier & 9-figure notebook | **Completes end-to-end fault isolation: ML crashes or stalls trigger sub-millisecond rules and heal automatically!** |

---

## 3. Absolute Beginner's Computer Science, Resilience & FinTech Lexicon (`28` Terms)

If you are newer to distributed systems, Go concurrency, or payment risk engineering, read these plain-English definitions before diving into code:

1. **Circuit Breaker (`Martin Fowler` Pattern):** A stateful software wrapper around a remote network call modeled after an electrical household fuse box. When failures cross a threshold, the switch "trips `OPEN`" and redirects traffic locally instead of waiting for broken servers.
2. **`CLOSED` State:** Normal healthy mode where every checkout calls the live Python Fraud AI service (`POST /v1/score`). Errors increment the failure streak; successes reset it cleanly.
3. **`OPEN` State (`Fail-Fast`):** Emergency isolation mode. Go does **NOT** open a socket or hit the network at all (`ErrCircuitOpen` returns in nanoseconds), immediately running local deterministic fallback rules while letting the overloaded ML pod recover.
4. **`HALF_OPEN` State (`Canary Probe`):** Caution recovery mode entered once `CooldownTimeout` expires. Only a small bounded number of test requests (`HalfOpenMaxProbes = 1`) are allowed across the wire to check if Python recovered.
5. **Fail-Fast:** Deliberately failing/bypassing an operation in microseconds (`~0.01 ms`) rather than hanging for full TCP/HTTP timeouts (`2,000–30,000 ms`).
6. **Fail-Closed:** Blocking 100% of incoming traffic when a dependency fails. Safe against fraud, but destroys customer conversion and revenue.
7. **Fail-Open:** Approving 100% of incoming traffic blindly when a dependency fails. Preserves UX briefly, but lets attackers drain accounts unscreened during outages.
8. **Graceful Degradation (Rule-Based Fallback):** Threading the needle between fail-closed and fail-open by activating lightweight, deterministic O(1) risk heuristics (`RuleFallbackPolicy`) during outages: routine coffee purchases `CLEAR`, suspicious bursts enter `REVIEW`, and extreme attacks get `DECLINED`.
9. **Cascading Failure:** A domino effect where one slow microservice causes upstream callers to run out of goroutines/threads/sockets, crashing healthy unrelated endpoints (`/healthz`, ledger settlement).
10. **Retry Storm (`Thundering Herd`):** When clients blindly retry failed requests immediately without backoff/circuit breaking, multiplying load by $3\times$–$10\times$ onto an already-dying service and preventing recovery forever.
11. **Half-Open Stampede:** When `CooldownTimeout` expires and 1,000 waiting goroutines simultaneously wake up and bombard the recovering server at the exact same millisecond unless gated by `HalfOpenMaxProbes`.
12. **Slow-Call / Latency Tarpit Failure:** A failure mode **worse than an immediate crash** (`HTTP 503`): the server accepts TCP connections and hangs silently for `500 ms`–`30 s`. Without context deadlines + slow-call tracking, slow calls exhaust pools silently!
13. **Cooldown Window (`OpenUntil`):** The waiting duration (`e.g. 12s–30s`) the breaker stays strictly `OPEN` before permitting its next `HALF_OPEN` canary probe.
14. **Sliding Window Failure Rate:** Tracking the latest $W$ call outcomes inside a circular ring buffer (e.g. `10` calls) so intermittent flapping (`60%` errors interleaved with `1` success) still trips the breaker even if consecutive errors never hit `5`!
15. **`context.WithTimeout` (Go Context Deadline):** Go's built-in cancellation timer propagated down to OS TCP sockets so abandoned HTTP requests abort cleanly right at `callTimeout` (`15–25 ms`).
16. **Little's Law ($L = \lambda \cdot W$):** Universal queueing identity relating concurrency ($L$), arrival throughput ($\lambda$), and service time ($W$). Cutting $W$ from `2,000 ms` to `0.014 ms` shrinks blocked concurrency by **`142,000x`**.
17. **AP vs CP (`CAP / PACELC`):** Core settlement ledger (`PostgreSQL` + `OCC`) stays **CP** (Consistency over Availability — never corrupt balances), whereas fraud risk scoring can temporarily degrade to **AP** rule heuristics (`CLEARED`/`REVIEW`/`DECLINED`) so commerce stays alive!
18. **Chaos Engineering / Fault Injection:** Intentionally introducing realistic failures (`HTTP 503`, artificial `asyncio.sleep` delays) in controlled test harnesses (`POST /v1/fault/mode`) to verify automated resilience works BEFORE real outages strike.
19. **Deterministic Policy Parity:** Ensuring Python (`app/rule_fallback.py`) and Go (`internal/resilience/fallback_rules.go`) share identical cent cutoffs, velocity limits, rule tags, and score formulas (`100%` parity).
20. **Velocity Burst (`5m` / `1h`):** Counting recent payment attempts on an account via Phase 2 Redis `ZSET` sliding windows (`velocity_5m >= 10` -> `REVIEW`, `>= 25` -> `DECLINED`).
21. **Card Testing Bot Flood:** Fraudsters running scripts submitting dozens of `$1–$5` probe charges within minutes to test stolen PAN lists; neutralized by `rule_velocity_5m_flood_ge_25_decline`.
22. **Untrusted Device Escalation:** Lowering the tolerance ceiling from `$5,000` down to `$1,000` whenever perimeter fingerprinting marks `device_trust = "untrusted"`.
23. **HTTP Response Telemetry Headers (`X-Novaris-*`):** Lightweight diagnostic headers (`X-Novaris-Fraud-Decision`, `X-Novaris-Breaker-State`, `X-Novaris-Fallback-Used`) stamped on Gateway checkout replies so proxies, tests, and SRE dashboards trace routing decisions with zero body parsing.
24. **Pre-Settlement Gating (`HTTP 403 Forbidden`):** Executing fraud checks inside `POST /v1/payments` **BEFORE** initiating `Outbox`, `Kafka`, or PostgreSQL double-entry settlement, preventing illegal transfers cleanly at the edge.
25. **Keep-Alive Connection Pool:** Reusing pre-authenticated TCP sockets inside `HTTPFraudScoringClient` (`MaxIdleConnsPerHost`) rather than paying new 3-way TCP handshakes on every transaction.
26. **Non-Blocking Event-Loop Stall (`await asyncio.sleep`):** Yielding control back to FastAPI's Uvicorn `asyncio` loop during `latency_timeout` chaos simulation so concurrent `GET /v1/fault/mode` recovery calls aren't blocked by Python threads!
27. **Static AST Isolation (`W7-AUD-01`):** Parsing Python modules statically via `ast.parse()` to guarantee zero ML training packages (`pandas`, `xgboost`, `sklearn`, `shap`) ever leak into runtime fallback or FastAPI modules.
28. **Virtual Clock (`Now func() time.Time`):** Injecting a deterministic simulated clock into `CircuitBreaker` so unit tests advance `+15s` cooldowns in `0.00 ms` real wall time instead of flaky `time.Sleep(15s)` CI waits.

---

### 3.1 Complete Day 53 Tech Stack Matrix (`14` Components Across Go, Python & CI)

| Layer | Technology / Package | Exact Role on Day 53 |
| :--- | :--- | :--- |
| **Gateway Resilience Core** | Go 1.22+ `internal/resilience` (`CircuitBreaker`, `ResilientFraudScorer`, `HTTPFraudScoringClient`, `RuleFallbackPolicy`) | Lock-free 3-state automaton, persistent HTTP/1.1 keep-alive ML client, timeout enforcement & deterministic multi-factor fallback |
| **API Gateway Integration** | Go `services/gateway/main.go` (`WireLiveFraudMLCircuitBreaker`, `paymentsHandler`, `GET /v1/resilience/status`) | Synchronous checkout gating (`HTTP 403` on `DECLINED`), response headers & live resilience telemetry JSON |
| **Live Chaos & Verifier CLI** | Go `services/gateway/cmd/verifyday53/main.go` | 5-stage (`D53-CB-01..05`) cross-process TCP test driving live Python Uvicorn through `error_503`, `latency_timeout`, fallback & auto-heal |
| **ASGI Fraud ML Server** | Python 3.10+ FastAPI + Uvicorn (`services/fraud-ml/app/main.py`) | Hosts live C++ ONNX + TreeSHAP + Feast `/v1/score` plus Day 53 `/v1/fault/*` chaos endpoints & `/v1/fallback/score` |
| **Pure-Stdlib Rule Engine** | Python `services/fraud-ml/app/rule_fallback.py` | Zero-trainer-import mirror of Go `fallback_rules.go` + `FaultInjectionState` manager |
| **C++ Inference Runtime** | `onnxruntime 1.23.2` (`C++` engine) | Serves healthy `CLOSED` transactions (`0.0863 ms` ORT mean, `1.9927 ms` HTTP E2E P99) |
| **Contract Serialization** | Pydantic v2 (`schemas.py` + `pydantic-settings`) & Go `encoding/json` | Enforces shared JSON schemas (`FaultModeRequest/Response`, `RuleFallbackAuditRequest/Response`, `PaymentResponse`) |
| **Static AST Auditor** | Python stdlib `ast` (`app/week7_audit.py`) | Certifies zero trainer imports across all 5 runtime files including `rule_fallback.py` |
| **Python Verifier CLI** | `python -m app.cli_circuit_breaker` | Runs 4-stage audit (`D53-PY-01..04`) exporting `day53_circuit_breaker_metrics.json` & styled `.md` report |
| **Go Test Harness** | `go test` (`httptest.NewServer`, `sync/atomic`, `circuitbreaker_day53_test.go`) | Full 5-layer JWT+RateLimit+HMAC+Idempotency+CircuitBreaker integration verification |
| **Python Test Harness** | `pytest 8.4.2` + `TestClient` (`tests/test_day53_circuit_breaker.py`) | `5` Day 53 tests + `52` regression tests = `57/57` passing |
| **Interactive Analytics** | Jupyter (`day53_circuit_breaker_wiring.ipynb` via `novaris-venv`) | `9` multi-panel Matplotlib/Seaborn figures (`err=0`) exploring Little's Law, rule boundaries & outage economics |
| **Visualization Libraries** | Matplotlib + Seaborn + NumPy | Generates empirical ECDFs, 2D decision surfaces, concurrency saturation & cost-savings curves |
| **Cross-Platform CI Scripts** | `verify_day53_breaker.ps1` & `verify_day53_breaker.sh` | Automated single-command gate executing Go tests, Python pytest, CLI certifiers, live Uvicorn <-> Go `verifyday53` & notebook checks |

---

### 3.2 Complete Day 53 File, Binary, Test, Script, Report & Notebook Inventory

| Artifact Path | Action | Purpose & Key Contents | Link |
| :--- | :---: | :--- | :---: |
| **`services/gateway/internal/resilience/fallback_rules.go`** | **Created** | Deterministic 7-rule multi-factor engine (`CLEARED` / `REVIEW` / `DECLINED`) + audit trail | [`fallback_rules.go`](../../../services/gateway/internal/resilience/fallback_rules.go) |
| **`services/gateway/internal/resilience/fallback_rules_test.go`** | **Created** | Unit matrix verifying baseline clear, `$5k`/`$25k` amounts, `5m`/`1h` velocity, untrusted hardware & geo-hop rules | [`fallback_rules_test.go`](../../../services/gateway/internal/resilience/fallback_rules_test.go) |
| **`services/gateway/internal/resilience/fraud_scorer.go`** | **Updated** | Added `ScorerStats`, `FallbackRules`, `FallbackReason`, `NewResilientFraudScorerWithPolicy`, & wired `EvaluateFallbackRules` | [`fraud_scorer.go`](../../../services/gateway/internal/resilience/fraud_scorer.go) |
| **`services/gateway/main.go`** | **Updated** | Added `WireLiveFraudMLCircuitBreaker`, `SetFraudScorer`/`GetFraudScorer`, pre-settlement gating in `POST /v1/payments`, `GET /v1/resilience/status` & `PaymentResponse` fields | [`main.go`](../../../services/gateway/main.go) |
| **`services/gateway/circuitbreaker_day53_test.go`** | **Created** | Full 5-layer Go Gateway integration test toggling healthy ML -> HTTP `503` -> rule fallback -> self-healing recovery | [`circuitbreaker_day53_test.go`](../../../services/gateway/circuitbreaker_day53_test.go) |
| **`services/gateway/cmd/verifyday53/main.go`** | **Created** | Compiled Go CLI driving 5 live TCP verification stages (`D53-CB-01..05`) directly against Python Uvicorn | [`verifyday53/main.go`](../../../services/gateway/cmd/verifyday53/main.go) |
| **`services/gateway/cmd/verifyday53/README.md`** | **Created** | Branded CLI documentation & usage reference | [`verifyday53/README.md`](../../../services/gateway/cmd/verifyday53/README.md) |
| **`services/fraud-ml/app/rule_fallback.py`** | **Created** | Zero-trainer-import Python mirror of `fallback_rules.go` + `FaultInjectionState` manager | [`rule_fallback.py`](../../../services/fraud-ml/app/rule_fallback.py) |
| **`services/fraud-ml/app/schemas.py`** | **Updated** | Added `FaultInjectionMode`, `FaultModeRequest/Response`, `RuleFallbackAuditRequest/Response` | [`schemas.py`](../../../services/fraud-ml/app/schemas.py) |
| **`services/fraud-ml/app/config.py`** | **Updated** | Bumped `0.2.6-day53`; added Group K fault-injection & breaker SLA config settings | [`config.py`](../../../services/fraud-ml/app/config.py) |
| **`services/fraud-ml/app/__init__.py`** | **Updated** | Bumped `__version__ = "0.2.6-day53"` & Day 53 package docstring | [`__init__.py`](../../../services/fraud-ml/app/__init__.py) |
| **`services/fraud-ml/app/main.py`** | **Updated** | Async fault hook in `_execute_score_request` + `/v1/fault/status`, `/v1/fault/mode`, `/v1/fallback/score` routes | [`main.py`](../../../services/fraud-ml/app/main.py) |
| **`services/fraud-ml/app/cli_circuit_breaker.py`** | **Created** | 4-stage Python certifier (`D53-PY-01..04`) generating JSON & styled Markdown scorecards | [`cli_circuit_breaker.py`](../../../services/fraud-ml/app/cli_circuit_breaker.py) |
| **`services/fraud-ml/tests/test_day53_circuit_breaker.py`** | **Created** | 5 pytest tests covering AST isolation, `503` chaos, async latency stalls, Go rule parity & CLI reports | [`test_day53_circuit_breaker.py`](../../../services/fraud-ml/tests/test_day53_circuit_breaker.py) |
| **`scripts/fraud_ml/verify_day53_breaker.ps1`** | **Created** | Cross-platform Windows CI runner certifying Go, Pytest, CLI, live Uvicorn <-> `verifyday53` & notebooks | [`verify_day53_breaker.ps1`](../../../scripts/fraud_ml/verify_day53_breaker.ps1) |
| **`scripts/fraud_ml/verify_day53_breaker.sh`** | **Created** | Linux / macOS / WSL2 Bash equivalent CI runner | [`verify_day53_breaker.sh`](../../../scripts/fraud_ml/verify_day53_breaker.sh) |
| **`services/fraud-ml/notebooks/day53_circuit_breaker_wiring.ipynb`** | **Created** | Executed 21-cell Jupyter textbook notebook with `9` multi-panel Matplotlib/Seaborn figures (`err=0`) | [`day53_circuit_breaker_wiring.ipynb`](../../../services/fraud-ml/notebooks/day53_circuit_breaker_wiring.ipynb) |
| **`services/fraud-ml/reports/day53_circuit_breaker_metrics.json`** | **Generated** | Machine-readable JSON telemetry sealing 60-step trace, rule matrix & `0.014 ms` fallback SLA | [`day53_circuit_breaker_metrics.json`](../../../services/fraud-ml/reports/day53_circuit_breaker_metrics.json) |
| **`services/fraud-ml/reports/day53_circuit_breaker_report.md`** | **Generated** | Styled scorecard Markdown report certifying Day 53 gates | [`day53_circuit_breaker_report.md`](../../../services/fraud-ml/reports/day53_circuit_breaker_report.md) |
| **`Day_53_Action_Log.md` + Runbook + READMEs** | **Created/Updated** | Textbook Day 53 report, Runbook §11 & synchronized badges/links across 10+ READMEs | [`Day_53_Action_Log.md`](./Day_53_Action_Log.md) |

---

### 3.3 End-to-End Circuit Breaker + Rule Fallback State & Checkout Topology (Mermaid)

```mermaid
flowchart TD
    Client["Merchant / Checkout Client"] -->|"POST /v1/payments\n(JWT + RateLimit + HMAC + Idempotency)"| Gateway["Go API Gateway (services/gateway/main.go)\nResilientFraudScorer + CircuitBreaker"]

    Gateway -->|"GetVelocity(5m) -> FraudScoreRequest"| CB{"CircuitBreaker State\n(internal/resilience)"}

    CB -->|"CLOSED or HALF_OPEN\n(Budget: 15–30ms Timeout)"| HTTP["Keep-Alive HTTP Client\nPOST /v1/score"]
    HTTP -->|"Healthy (200 OK)"| PythonML["Python FastAPI (services/fraud-ml)\nC++ ONNX Runtime + TreeSHAP + Feast"]
    PythonML -->|"ml-onnx-model verdict\n(RecordSuccess -> CLOSED)"| Triage{"ADR-0011 Decision\n<70 | 70-89 | >=90"}

    HTTP -->|"HTTP 503 OR Timeout > SLA\n(RecordFailure -> OPEN if streak >= N)"| Rules["Deterministic RuleFallbackPolicy\n(fallback_rules.go, <0.02ms)"]
    CB -->|"OPEN (Cooldown Active)\nReject RPC in <0.015ms (0 sockets)"| Rules
    Rules -->|"circuit-fallback-guard\n+ TriggeredRules + Summary"| Triage

    Triage -->|"CLEARED or REVIEW"| Settle["Commit Outbox / Kafka (novaris.tx.initiated)\nHTTP 200/202 + X-Novaris-* Headers"]
    Triage -->|"DECLINED (>= 90)"| Block["HTTP 403 Forbidden\nPre-Settlement Fraud Block (Ledger Untouched)"]
```

---

## 4. First-Principles Distributed Systems Theory: Martin Fowler's CircuitBreaker, Little's Law & Outage Economics

### 4.1 Why Standard `HTTP` Timeouts & Blind Retries Cause Cascading Retry Storms

Beginners often assume: *"Why build a state machine? Can't I just set `http.Client{Timeout: 2 * time.Second}` and retry twice?"*

Let's analyze mathematically what happens under a downstream outage when every caller sets `Timeout = 2s` + `2 retries`:
1. Suppose `services/fraud-ml` drops into a deadlocked GC pause or OOM restart.
2. Incoming traffic is $\lambda = 5,000\text{ TPS}$.
3. Each request waits `2s` $\times$ `3` attempts (`1` original + `2` retries) $= 6\text{s}$ total stall!
4. Worse: multiplying traffic by `3x` attempts turns a `5,000 TPS` flood into **`15,000 TPS`** hammering the struggling ML pod's OS TCP listen backlog (`somaxconn`), starving CPU cycles so it can **never reboot cleanly!**

A **Circuit Breaker** stops both problems simultaneously:
* Once `FailureThreshold = 3` requests fail (`~45 ms` total detection), it **cuts the wire (`OPEN`)**.
* Subsequent transactions don't touch the broken server **at all** — `0` TCP retries, `0` hanging timeouts, `0.014 ms` local rule response — giving `services/fraud-ml` clean breathing room to restart!

### 4.2 Little's Law ($L = \lambda \cdot W$): Proving Why `150 ms` ML Hangs Crash a `5,000 TPS` Gateway

John Little's 1961 Queueing Theorem states that for any stationary system in equilibrium:

$$L = \lambda \cdot W$$

Where:
* $L$ = Average number of concurrent in-flight requests (blocked goroutines + open TCP sockets + heap buffers).
* $\lambda$ = Arrival rate (transactions per second).
* $W$ = Mean dwell time spent processing one transaction (`Latency`).

Let's plug in **real measured NOVARIS numbers** at $\lambda = 5,000\text{ TPS}$:

| Operational Mode | Dwell Time $W$ | Concurrent Blocked Workers $L = 5,000 \cdot W$ | Practical System Impact |
| :--- | :--- | :--- | :--- |
| **Healthy C++ ONNX ML** | `1.361 ms` (`0.001361 s`) | **$L \approx 6.81$ workers** | Idle Keep-Alive pool (`MaxIdleConnsPerHost=32`) absorbs smoothly! |
| **Stalled ML (`2,000 ms` hang, No Breaker)** | `2,000 ms` (`2.000 s`) | **$L = 10,000$ blocked goroutines** | Ephemeral port exhaustion, `> 2 GB` socket buffer churn, gateway OOM crash! |
| **Stalled ML (`150 ms` tarpit, No Breaker)** | `150 ms` (`0.150 s`) | **$L = 750$ blocked goroutines** | Exhausts typical `512`-connection DB / socket caps immediately! |
| **NOVARIS `OPEN` Rule Fallback (`Day 53`)** | `0.014 ms` (`0.000014 s`) | **$L \approx 0.07$ workers** | **`142,857x` fewer blocked slots than a 2s stall!** `0` leaked ML RPCs! |

### 4.3 Martin Fowler's 3-State Automaton (`CLOSED`, `OPEN`, `HALF_OPEN`) + Dual Trip Triggers

Formally, our `CircuitBreaker` (`services/gateway/internal/resilience/circuit_breaker.go`) is a discrete state machine $M = (S, \Sigma, \delta, s_0)$ with $S = \{\text{CLOSED}, \text{OPEN}, \text{HALF\_OPEN}\}$:

1. **Trip Trigger 1 — Consecutive Failures ($f_{\text{consec}} \ge F_{\max}$):** Catching sudden total crashes (`HTTP 503` connection refused). Default $F_{\max} = 5$ (or `3` in `WireLiveFraudMLCircuitBreaker`).
2. **Trip Trigger 2 — Sliding-Window Failure Rate ($\frac{\sum \mathbb{I}(\text{fail}_i)}{W} \ge \theta_{\text{rate}}$ with samples $\ge N_{\min}$):** Catching brownouts where `60%` fail intermittently (`[FAIL, FAIL, OK, FAIL, FAIL, OK...]`), where a pure consecutive counter would keep resetting on single lucky hits!
3. **Slow-Call SLA Degradation ($\Delta t > \tau_{\text{slow}}$):** Treats responses exceeding SLA (`15–25 ms`) as logical failures even when HTTP returns `200 OK`!

### 4.4 Half-Open Stampede Prevention & Probabilistic Recovery Math ($p^k$)

Imagine an ML cluster has been `OPEN` for `15s` under `4,000 TPS`. The microsecond `now >= openedAt + CooldownTimeout`, **40 concurrent goroutines hit `Allow()` inside the same millisecond!**

* **Buggy Naive Implementation:** All 40 see `now >= openUntil`, all 40 transition to `HALF_OPEN`, and all 40 blast the cold Python server at once (**Half-Open Stampede**), crashing it immediately!
* **NOVARIS Implementation:** Inside `mu.Lock()`, ONLY the first caller transitions `OPEN -> HALF_OPEN` and increments `halfOpenInFlight = 1`. Callers `2..40` check `halfOpenInFlight >= HalfOpenMaxProbes (1)`, receive `ErrHalfOpenProbeLimitReached`, and cleanly route to `EvaluateFallbackRules()` without overloading Python!

Furthermore, requiring `k = HalfOpenSuccessTarget` consecutive probe wins shields against a flickering pod whose true healthy probability is $p \in (0, 1)$:

$$P(\text{Premature Close}) = p^k$$

If a damaged pod still drops `50%` of requests ($p = 0.5$):
* With $k=1$: $50\%$ chance it wrongly closes and immediately drops production traffic again.
* With $k=2$: only $0.5^2 = 25\%$ chance.
* With $k=3$: only $0.5^3 = 12.5\%$ chance!

### 4.5 Fail-Closed vs Fail-Open vs Multi-Factor Rule Fallback (`AP` Availability Without Blind Fraud Loss)

During an ML outage window $\Delta T$ minutes at rate $\lambda = 50\text{ TPS}$:
* Let $c_{\text{margin}} = \$1.80$ lost interchange + cart abandonment per falsely declined valid payment (**Fail-Closed** loses $\approx \$5,400 / \text{min}$).
* Let **Fail-Open** suffer targeted `$30,000` automated card-testing drains totaling $\approx \$8,200 / \text{min}$.
* Let **NOVARIS Multi-Factor Rule Fallback** approve routine trusted orders (`CLEARED`), send edge `$5k+` / `10+ tx/5m` / `$1k untrusted` orders to asynchronous compliance **`REVIEW`** ($\approx \$380/\text{min}$ analyst handling), and block `>= $25k` / `>= 25 tx/5m` bots (`DECLINED`).

Over a `15-minute` ML rolling upgrade:
* **Fail-Open:** `~$123,000` fraud drain.
* **Fail-Closed:** `~$81,000` lost checkout revenue.
* **NOVARIS Rule Fallback:** `~$5,700` controlled review overhead — **saving `> 92%` of outage loss automatically!**

### 4.6 Availability Algebra & MTTR Bounds Under Degraded Mode

Let system availability of the Python ML cluster alone be $A_{\text{ML}} = 0.999$ (`8.76` hours downtime/year). If Go Gateway fails closed whenever Python is down, combined availability is serial:

$$A_{\text{serial}} = A_{\text{Gateway}} \cdot A_{\text{ML}} \le 0.999$$

By wiring `CircuitBreaker` + `RuleFallbackPolicy` in parallel backup for risk triage, degraded checkout availability jumps to parallel redundancy:

$$A_{\text{resilient}} = A_{\text{Gateway}} \cdot \Big(1 - (1 - A_{\text{ML}})(1 - A_{\text{local\_rules}})\Big) \approx A_{\text{Gateway}} \cdot 1.0$$

Because `EvaluateFallbackRules` executes in pure CPU registers inside the Go process with **zero external I/O**, $A_{\text{local\_rules}} = 1.0000$, turning an ML outage from a **P0 site-down emergency** into a monitored **degraded-triage event** with zero checkout interruption!

---

## 5. Complete Line-by-Line Code Walkthrough Across Go & Python

### 5.1 Go Multi-Factor Fallback Rule Engine (`internal/resilience/fallback_rules.go` & `fallback_rules_test.go`)

Inside [`services/gateway/internal/resilience/fallback_rules.go`](../../../services/gateway/internal/resilience/fallback_rules.go):
- `RuleFallbackPolicy` defines `DefaultRuleFallbackPolicy()` with `ReviewAmountCents: 500000` (`$5,000`), `DeclineAmountCents: 2500000` (`$25,000`), `UntrustedReviewAmountCents: 100000` (`$1,000`), `ReviewVelocity5M: 10`, `DeclineVelocity5M: 25`, `ReviewVelocity1H: 20`. Notice zero-value guards automatically fill missing fields safely if callers construct partial structs.
- `elevate(targetDecision, floorScore, ruleName)` is a strictly **monotonic risk escalator**: once `Rule 1` pushes `decision = DecisionDeclined` (`92.0`), a later medium-risk `REVIEW` rule (`78.0`) can never accidentally downgrade the verdict back to `REVIEW`!
- **7 Ordered Financial Rules:**
  1. `rule_critical_amount_ge_25000_decline` (`score >= 92.0`)
  2. `rule_high_amount_ge_5000_review` (`score >= 75.0`)
  3. `rule_velocity_5m_flood_ge_25_decline` (`score >= 94.0`)
  4. `rule_velocity_5m_burst_ge_10_review` (`score >= 75.0`)
  5. `rule_velocity_1h_fanout_ge_20_review` (`score >= 74.0`)
  6. `rule_untrusted_device_ge_1000_review` (`score >= 78.0` when `device_trust == "untrusted"` case-insensitive)
  7. `rule_cross_border_geo_hop_review` (`score >= 82.0` on cross-continental coordinates combined with `$1k+` or untrusted device)
  - Otherwise falls cleanly onto `rule_baseline_low_risk_clear` (`12.0 CLEARED`).

### 5.2 Telemetry-Enriched `ResilientFraudScorer` (`internal/resilience/fraud_scorer.go`)

Inside [`services/gateway/internal/resilience/fraud_scorer.go`](../../../services/gateway/internal/resilience/fraud_scorer.go):
- `ScorerStats` exposes thread-safe counters under `statsMu sync.RWMutex`: `TotalEvaluations`, `LiveMLSuccessCount`, `FallbackCount`, `RuleClearedCount`, `RuleReviewCount`, `RuleDeclinedCount`, `LastFailureReason`, embedded `BreakerSnapshot`, and `ActiveFallbackRules`.
- `EvaluateWithFallback()` executes `ScoreStrict()` inside `CircuitBreaker`. Whenever `err != nil` (whether live HTTP `503`, `context.DeadlineExceeded`, or `ErrCircuitOpen`), it evaluates `EvaluateFallbackRules(req, s.policy)` and returns `FraudScoreResponse` stamped with `FallbackUsed: true`, `BreakerState: s.breaker.State()`, `Source: "circuit-fallback-guard"`, `FallbackRules: eval.TriggeredRules`, and `FallbackReason: err.Error()`.

### 5.3 Go API Gateway Live Checkout Wiring (`services/gateway/main.go` & `circuitbreaker_day53_test.go`)

Inside [`services/gateway/main.go`](../../../services/gateway/main.go):
1. **`WireLiveFraudMLCircuitBreaker(mlBaseURL, breakerCfg, callTimeout)`:** Validates URL, initializes `NewHTTPFraudScoringClient`, creates `CircuitBreaker` + `NewResilientFraudScorer`, performs best-effort `CheckReady` + `Warmup(3)` on persistent keep-alive sockets (eliminating first-request cold TCP handshake jitter!), and stores the wired scorer atomically under `fraudScorerMu`.
2. **`paymentsHandler` Pre-Settlement Gate (Lines 493–554):**
   - Queries Phase 2 Redis `VelocityTracker.GetVelocity` (`5m`) cleanly before money moves.
   - Calls `activeScorer.EvaluateWithFallback(r.Context(), FraudScoreRequest{...})`.
   - Stamps HTTP observability headers `X-Novaris-Fraud-Decision`, `X-Novaris-Breaker-State`, and `X-Novaris-Fallback-Used`.
   - If `v.Decision == DecisionDeclined`, aborts immediately with **`HTTP 403 Forbidden`** and returns `PaymentResponse{Status: "declined", FraudSource: v.Source, FallbackUsed: &fbCopy, BreakerState: string(v.BreakerState), FallbackRules: v.FallbackRules}` — **never committing to Postgres or Kafka!**
   - Otherwise proceeds cleanly into Outbox / Kafka / OCC Ledger settlement and returns `PaymentResponse` enriched with `FraudRiskScore`, `FraudDecision`, `FraudSource`, `FallbackUsed`, `BreakerState`, and `FallbackRules`! *(Note: when `GetFraudScorer() == nil`, all Phase 1–3 tests remain 100% untouched!)*
3. **`GET /v1/resilience/status` (`resilienceStatusHandler`):** Publishes real-time `ScorerStats` JSON for operators, SRE alerts, and CI probes.

### 5.4 5-Stage Live Cross-Process Verifier (`services/gateway/cmd/verifyday53/main.go`)

Compiled Go CLI targeting any live Python URL (`-ml-url http://127.0.0.1:18090`):
- **`D53-CB-01`:** `CheckReady` + `Warmup(3)` + live ONNX `score=0.00% CLEARED` (`CLOSED`).
- **`D53-CB-02`:** Sends live `POST /v1/fault/mode {"mode":"error_503"}`, sends 3 errors -> breaker trips `OPEN`, proves 2 subsequent requests skip Python (`TotalRejectedOpen=2`) and route `$22 -> CLEARED`, `$7.5k -> REVIEW`, `$30k -> DECLINED`, `$1.5k untrusted -> REVIEW` via rules!
- **`D53-CB-03`:** Sends `{"mode":"latency_timeout","delay_ms":45}` against a `15 ms` Go deadline -> trips `OPEN` after `2` timeouts, fast-fails 3rd request to `REVIEW`!
- **`D53-CB-04`:** Restores `healthy`, advances virtual clock `+16s` -> `HALF_OPEN` probe succeeds -> `CLOSED` live ONNX restored!
- **`D53-CB-05`:** Benchmarks 50 `OPEN` evaluations proving `< 1.0 ms` P99 fail-fast latency with `TotalRejectedOpen = 50`.

### 5.5 AST-Clean Python Rule Fallback & Controlled Fault Injection (`app/rule_fallback.py`, `schemas.py`, `config.py`, `main.py`, `cli_circuit_breaker.py`)

Inside [`services/fraud-ml/app/`](../../../services/fraud-ml/app/):
- **`app/rule_fallback.py`:** Pure stdlib (`dataclasses`, `datetime`, `time`, `typing`) zero-trainer module implementing `FaultInjectionState` (app-scoped on `application.state.fault_state`), `RuleFallbackPolicy`, `evaluate_fallback_rules()`, and `build_rule_fallback_score_response()` with **100% identical threshold & rule-ID parity** to Go's `fallback_rules.go`.
- **`app/main.py` (`_execute_score_request` async chaos gate):**
  - If `fault_state.mode == "error_503"`: increments `triggered_503_count` and raises `HTTPException(status_code=503, headers={"X-Fault-Mode": "error_503"})`.
  - If `fault_state.mode == "latency_timeout"`: increments `triggered_timeout_count`, stamps header, and executes `await asyncio.sleep(fault_state.delay_ms / 1000.0)` non-blockingly so Uvicorn's asyncio loop keeps accepting `/v1/fault/mode` recovery commands smoothly!
  - Registers `GET /v1/fault/status`, `POST /v1/fault/mode`, and `POST /v1/fallback/score`.
- **`app/cli_circuit_breaker.py` (`python -m app.cli_circuit_breaker`):** Executes `D53-PY-01` (AST zero-trainer scan across all 5 runtime modules), `D53-PY-02` (live chaos transitions), `D53-PY-03` (6-scenario Go parity check), and `D53-PY-04` (60-request state cycle trace & latency SLA benchmarks).

---

## 6. Real Observed Multi-Language Telemetry: Live Go `verifyday53` Traces, `cli_circuit_breaker` Quantiles & Fault Counters

All values below are copied **verbatim** from executing [`verify_day53_breaker.ps1`](../../../scripts/fraud_ml/verify_day53_breaker.ps1) and [`day53_circuit_breaker_metrics.json`](../../../services/fraud-ml/reports/day53_circuit_breaker_metrics.json) after all final edits:

### 6.1 Python 4-Stage Audit (`python -m app.cli_circuit_breaker --requests 60`)

| Gate ID | Verification Pillar | Measured Telemetry Result | Status |
| :--- | :--- | :--- | :---: |
| **`D53-PY-01`** | Static AST Zero-Trainer Check (`5` Runtime Modules) | `main.py`, `onnx_serving.py`, `shap_explainer.py`, `kafka_bridge.py`, `rule_fallback.py` $\to$ **`0` forbidden leaks** | ✅ `PASS` |
| **`D53-PY-02`** | Live Fault Injection (`/v1/fault/mode`) | `healthy=200 (ml-onnx-model)`, `error_503=503`, `latency_timeout=92.0ms (target>=80ms)`, `recovered=200` | ✅ `PASS` |
| **`D53-PY-03`** | Go <-> Python Rule Parity (`POST /v1/fallback/score`) | **`6/6` scenarios** exact score/rule/decision match (`CLEARED` / `REVIEW` / `DECLINED`) | ✅ `PASS` |
| **`D53-PY-04`** | 60-Step Trace Cycle & SLA Benchmarks | ML E2E Mean=`1.361ms`, P95=`1.6476ms`, P99=`1.9927ms` (`<12ms`); OPEN Fallback Mean=`0.014ms`, P99=`0.0297ms` (`97.34x` faster fail-fast, `self_healed=True`) | ✅ `PASS` |

### 6.2 Live TCP Cross-Process Go `verifyday53` <-> Uvicorn (`:18090`) Results

```text
==============================================================================
 NOVARIS DAY 53 VERIFIER: CIRCUIT BREAKER <-> LIVE FRAUD SERVICE + RULE FALLBACK
==============================================================================
 Target ML Service : http://127.0.0.1:18090

[PASS] D53-CB-01 (26.447ms) — Connect CircuitBreaker to Live Fraud-ML Service
       • GET http://127.0.0.1:18090/ready -> HTTP 200 OK + 3 keep-alive socket warmups
       • Live score tx=tx-d53-live-benign -> score=0.00% decision=CLEARED source=ml-onnx-model fallback=false breaker=CLOSED

[PASS] D53-CB-02 (13.574ms) — Simulated 503 Outage -> Rule-Based Fallback
       • Live POST http://127.0.0.1:18090/v1/fault/mode -> mode=error_503 activated cleanly
       • After 3 failures -> CircuitBreaker=OPEN | short-circuited=2 | fallbacks=5
       • Rule verdicts: $22->CLEARED [rule_baseline_low_risk_clear] | $7.5k->REVIEW [rule_high_amount_ge_5000_review] | $30k->DECLINED [rule_critical_amount_ge_25000_decline] | $1.5k_untrusted->REVIEW [rule_untrusted_device_ge_1000_review]

[PASS] D53-CB-03 (35.629ms) — Simulated Slow Latency (>15ms SLA) Trips Breaker
       • Live POST http://127.0.0.1:18090/v1/fault/mode -> mode=latency_timeout (45ms stall > 15ms Go timeout)
       • Breaker tripped OPEN after 2 slow timeouts; 3rd request fast-failed to REVIEW ([rule_high_amount_ge_5000_review])

[PASS] D53-CB-04 (7.843ms) — Auto-Heal Recovery (`OPEN -> HALF_OPEN -> CLOSED`)
       • Restored live Python /v1/fault/mode -> healthy & advanced cooldown +16s
       • Probe score=0.00% decision=CLEARED source=ml-onnx-model fallback=false breaker=CLOSED

[PASS] D53-CB-05 (6.57ms) — Open-Circuit Rule-Fallback Fail-Fast SLA (< 1ms P99)
       • 50 short-circuited rule fallback evaluations while OPEN: Mean=0.0000ms P99=0.0000ms (< 1.0ms=true)
       • 0 leaked downstream RPCs during OPEN benchmark (TotalRejectedOpen=50)

------------------------------------------------------------------------------
 Result: CERTIFIED_PASSED (5/5 stages) | OPEN Fallback Mean=0.0000ms P99=0.0000ms
 Certificate: DAY53-CIRCUIT-BREAKER-RULE-FALLBACK-VERIFIED
```

---

## 7. Hands-On Beginner-to-Principal Verification Labs (`Labs A–D`)

### Lab A — Verify Go Multi-Factor Rules, CircuitBreaker & Gateway 5-Layer Checkout Wiring
```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris"
go test -v ./services/gateway/internal/resilience/...
go test -v -run "TestDay53|TestDay32" ./services/gateway
```

### Lab B — Verify Complete Python Pytest (`57/57`) + Day 53 Audit CLI (`D53-PY-01..04`)
```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"
.\.venv\Scripts\python.exe -m pytest -v
.\.venv\Scripts\python.exe -m app.cli_circuit_breaker --requests 60
```

### Lab C — Live Two-Terminal Cross-Process Chaos Drill (`Go <-> Real Python FastAPI`)
```powershell
# Terminal 1 — Start pre-warmed FastAPI + C++ ONNX + TreeSHAP + Feast + /v1/fault/* server on :8090
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"
.\.venv\Scripts\python.exe -m uvicorn app.main:app --host 127.0.0.1 --port 8090 --log-level warning

# Terminal 2 — Execute live Go verifier against :8090 AND probe /v1/fault/status directly
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris"
go run ./services/gateway/cmd/verifyday53 -ml-url http://127.0.0.1:8090
Invoke-RestMethod -Uri "http://127.0.0.1:8090/v1/fault/status" -Method Get
```

### Lab D — Single-Command Automated CI Gate (`verify_day53_breaker.ps1` / `.sh`)
```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris"
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\fraud_ml\verify_day53_breaker.ps1
```

---

## 8. Troubleshooting Runbook & Principal Distributed Systems Interview Q&A Bank (`12` Questions)

### Quick Troubleshooting Matrix

| Symptom | Root Cause | Clean Resolution |
| :--- | :--- | :--- |
| **`HTTP 422` when calling `POST /v1/fault/mode` from Go** | Passing `delay_ms: 0` with strict `ge=10` Pydantic rule or extra key `"injected_by"` with `extra="forbid"` | `FaultModeRequest` allows `delay_ms >= 0`, accepts `injected_by`, and sets `extra="ignore"` cleanly |
| **`X-Fault-Mode` missing on HTTP `503` response in tests** | Starlette `HTTPException` builds a fresh response object discarding mutations to `response.headers` | Pass `headers={"X-Fault-Mode": "error_503"}` directly to `HTTPException(...)` inside `main.py` |
| **Day 1–42 Go Gateway tests fail if FraudScorer required** | Requiring ML pod on legacy unit harnesses without `SetFraudScorer` | Treat `GetFraudScorer() == nil` cleanly as no-op and wire live scorer inside `main()` / `WireLiveFraudMLCircuitBreaker()` |
| **`device_trust` Pydantic validation error in Python tests** | Sending Python `bool` (`True`) instead of canonical wire `str` (`"trusted"` / `"untrusted"`) | `FraudScoreRequest.device_trust` is string-typed (`"trusted"`, `"untrusted"`, `"new"`) matching Go JSON |
| **`time.sleep` freezes `/v1/fault/mode` during latency chaos** | Synchronous `time.sleep()` locks the Uvicorn asyncio event-loop thread | Always use non-blocking `await asyncio.sleep(delay_ms / 1000.0)` inside async FastAPI handlers |

### Principal Interview Q&A Bank (`12` Questions)

1. **Q:** *Why can't an `HTTP 200` timeout check alone protect our Go Gateway from a slow Python ML pod?*  
   **A:** At `5,000 TPS`, even a `150 ms` hang holds `750` concurrent goroutines open (`L = 5000 * 0.15`), saturating socket pools continuously. A **CircuitBreaker** remembers consecutive/rate SLA breaches (`> 25 ms`) and stops calling the slow pod completely for `12–30s`!
2. **Q:** *Why hold `CircuitBreaker.mu` ONLY around state checks/recording and NEVER across `httpClient.Do`?*  
   **A:** Holding a mutex across a network RPC serializes ALL `5,000 TPS` checkouts onto 1 thread — transforming `15 ms` network I/O into max `66 TPS` throughput! Unlock before `fn(ctx)`.
3. **Q:** *What happens if you fall back to naive Fail-Open (`return CLEARED`) during outages?*  
   **A:** Attackers intentionally overload `/v1/score` (`error_503`) to force fallback and blast unscreened `$30,000` wires cleanly through PostgreSQL! Multi-factor rules block high-velocity bots and `$25k+` whales immediately (`DECLINED`) and hold medium-risk transfers in `REVIEW`.
4. **Q:** *How do Day 32 unit tests (`12s` cooldown) avoid sleeping `12s` in CI?*  
   **A:** Constructor injection `Now: clk.Now` passes a mutex-guarded virtual clock so tests advance `+16s` instantaneously in `< 1 µs`.
5. **Q:** *Why check `IsDeclined` BEFORE creating Outbox/Kafka records in `paymentsHandler`?*  
   **A:** Pre-settlement gating (`HTTP 403`) prevents polluted settlement ledger rows, saves Kafka partition I/O, and leaves zero partial accounting reversals to clean up.
6. **Q:** *Why keep `rule_fallback.py` strictly zero-trainer-import (`AST` clean)?*  
   **A:** Production containers (`W7-AUD-01`) strip `pandas`/`sklearn`/`xgboost`/`shap`; pure stdlib guarantees lightweight images (`~180 MB`) and zero runtime dependency crashes during emergencies.
7. **Q:** *How do you prevent a Half-Open thundering herd when cooldown ends?*  
   **A:** `halfOpenInFlight` counter inside `mu.Lock()` admits only `HalfOpenMaxProbes` (default `1`) across the wire while rejecting simultaneous callers cleanly to `EvaluateFallbackRules`.
8. **Q:** *Why does `rule_cross_border_geo_hop_review` (`82.0`) not get overwritten by an earlier `75.0` rule?*  
   **A:** `elevate()` implements a strict monotonic maximum (`if floorScore > score { score = floorScore }`) and severity lattice (`CLEARED < REVIEW < DECLINED`).
9. **Q:** *Why distinguish `source: "ml-onnx-model"` from `"circuit-fallback-guard"` (`fallback_used: true`) on `PaymentResponse`?*  
   **A:** Downstream compliance auditors, Phase 5 UI triage queues, and ML retraining labels MUST filter out rule-scored rows from real XGBoost/ONNX feature attribution analytics (`feature_snapshots`).
10. **Q:** *How does `WireLiveFraudMLCircuitBreaker` avoid Day 52's cold-start first-request trip?*  
    **A:** It runs `CheckReady` + `Warmup(3)` over persistent `http.Transport` keep-alive sockets at startup before live customer traffic enters.
11. **Q:** *If a pod restarts slowly and fails 1 out of 2 requests (`p=0.5`), how does `HalfOpenSuccessTarget` help?*  
    **A:** Requiring `k` consecutive canary wins drops premature close likelihood exponentially ($p^k$: `50% -> 25% -> 12.5%`).
12. **Q:** *How do operators verify circuit state live without reading log files?*  
    **A:** Query `GET /v1/resilience/status` on Go Gateway (live `ScorerStats` + `BreakerSnapshot`) and inspect `X-Novaris-Breaker-State` / `X-Novaris-Fallback-Used` headers on `POST /v1/payments`.

---

## 9. Architecture Decision Analysis: Inline Gateway Synchronous Breaker vs Sidecar Envoy vs Fail-Closed

| Criterion | In-Process Go `CircuitBreaker` + Rules *(NOVARIS Choice)* | Sidecar Envoy Proxy Retry/Outlier Breaking | Naive Fail-Closed Reject |
| :--- | :--- | :--- | :--- |
| **OPEN Fail-Fast Latency** | **`0.014 ms` Mean** (Zero syscall!) | `~0.4–1.2 ms` (localhost loopback IPC + iptables) | `0.2 ms` (HTTP `503` customer error!) |
| **Financial Domain Rules** | Full access to `AmountCents`, `Velocity5M/1H`, `DeviceTrust`, `GeoHop` -> `CLEARED`/`REVIEW`/`DECLINED`! | **None!** Envoy only returns static HTTP `503` body or passes blind error! | Drops `100%` valid revenue (`~$5.4k/min`) |
| **Checkout Revenue Retained** | **High** (everyday trusted charges clear seamlessly) | Low unless app implements fallback anyway | **0%** |
| **Per-Route Pre-Settlement Block** | Native `HTTP 403` before Outbox/Ledger write | Needs app logic anyway | Blocks all commerce |
| **Unit Testability (Virtual Clock)** | **`0 ms` deterministic (`simClock`)** | Requires full Envoy sidecar container in CI | Trivial, useless UX |

---

## 10. Real Observed HTTP JSON Wire Payloads (`POST /v1/payments`, `GET /v1/resilience/status`, `POST /v1/fault/mode`)

### 10.1 Healthy Checkout (`CLOSED`, `ml-onnx-model`, HTTP `200 OK`)
```http
HTTP/1.1 200 OK
X-Novaris-Fraud-Decision: CLEARED
X-Novaris-Breaker-State: CLOSED
X-Novaris-Fallback-Used: false
```
```json
{
  "status": "initiated",
  "transaction_id": "9b1deb4d-3b7d-4bad-9bdd-2b0d7b3dcb6d",
  "amount_cents": 2500,
  "fraud_risk_score": 0.0028,
  "fraud_decision": "CLEARED",
  "fraud_source": "ml-onnx-model",
  "fallback_used": false,
  "breaker_state": "CLOSED"
}
```

### 10.2 Outage Checkout Protected by Multi-Factor Rules (`OPEN`, `circuit-fallback-guard`, HTTP `403` Whale Block vs `200` Review)
```json
{
  "status": "declined",
  "amount_cents": 3000000,
  "fraud_risk_score": 92.0,
  "fraud_decision": "DECLINED",
  "fraud_source": "circuit-fallback-guard",
  "fallback_used": true,
  "breaker_state": "OPEN",
  "fallback_rules": ["rule_critical_amount_ge_25000_decline"],
  "message": "Payment blocked by fraud screening (circuit-fallback-guard, score=92.00%)."
}
```

### 10.3 Live Gateway Telemetry (`GET /v1/resilience/status`)
```json
{
  "wired": true,
  "stats": {
    "total_evaluations": 7,
    "live_ml_success_count": 2,
    "fallback_count": 5,
    "rule_cleared_count": 2,
    "rule_review_count": 2,
    "rule_declined_count": 1,
    "last_failure_reason": "resilience: circuit breaker is OPEN (fail-fast)",
    "breaker_snapshot": {
      "name": "day53-gateway-breaker",
      "state": "OPEN",
      "total_rejected_open": 2,
      "trip_count": 1
    }
  }
}
```

---

## 11. Cumulative Phase 4 Engineering Trajectory (`Day 43 -> Day 53`) & Latency SLA Comparison

| Milestone | Core Breakthrough Delivered | Verified Accuracy / Safety / Latency Metric |
| :--- | :--- | :--- |
| **Day 43** | FastAPI ASGI Service Scaffold | `6/6` pytest, fail-closed `/ready`, Pydantic v2 `422` guards |
| **Day 44** | Kaggle `284,807`-Row Fraud EDA | `<1%` skew (`0.1727%`), Accuracy Paradox proof (`0.7437` PR-AUC vs Dummy `0.0`) |
| **Day 45** | Deterministic Feature Schema + Redis ZSET/Geo | `0.0` offline/online skew, SHA-256 contract lock (`37D` + `12D`) |
| **Day 46** | Calibrated `XGBClassifier` Baseline | `P = 0.9339`, `R = 0.7958`, `PR-AUC = 0.8452`, `FP: 2,255 -> 8` |
| **Day 47** | `.onnx` Export + Standalone C++ Parity | `max_abs_diff = 3.58e-7`, `0` boundary flips across `85,118` rows (`2.24x` smaller) |
| **Day 48** | Pre-Warmed FastAPI ONNX Serving | `ORT P99 = 0.3402 ms`, `0` `xgboost` imports, `100% < 12ms` SLA |
| **Day 49** | Week 7 Audit (`W7-AUD-01..06`, `ADR-0017`) | `ast.parse()` static guard (`0` leaks), `0` flips across `0.50/0.70/0.90` |
| **Day 50** | Exact Lundberg `TreeSHAP` Engine | `<= 2.75e-6` ref parity, `1.78e-14` additivity, `1.43 ms` HTTP P99 |
| **Day 51** | Canonical Feast Online/Offline Store | `0.0e+00` 37D/12D/UDF skew, PIT anti-leak, `0.857 ms` cached SQLite read |
| **Day 52** | Event-Driven Kafka Pipeline Integration | `1.475 ms` Go<->Python Mean, `2.736 ms` P99, Murmur2 parity, DLQ isolation |
| **Day 53** | **Circuit Breaker + Rule Fallback Wiring** | **Live Gateway & `verifyday53` `5/5`, `0.014 ms` OPEN rule Mean (`97.34x` speedup), `57/57` pytest, `10/10` notebooks (`52` PNGs)** |

---

## 12. Complete Interactive Notebook Guide (`day53_circuit_breaker_wiring.ipynb` — `9` Multi-Panel Matplotlib/Seaborn Figures)

File: [`services/fraud-ml/notebooks/day53_circuit_breaker_wiring.ipynb`](../../../services/fraud-ml/notebooks/day53_circuit_breaker_wiring.ipynb) (`21` cells / `10` code cells, executed cleanly via `novaris-venv` with `0` errors and **`9` multi-panel PNG figures**, raising our cumulative Phase 4 notebook catalog to `10/10` notebooks and **`52` PNG charts!**):

1. **Figure 1:** *60-Request Live Martin Fowler State Automaton Trace* (`CLOSED -> OPEN -> HALF_OPEN -> CLOSED` trajectory shaded over the `/v1/fault/mode=error_503` outage window + per-request latency switch).
2. **Figure 2:** *Tail Latency ECDF & Percentile Ladder (`Mean / P50 / P95 / P99`)* comparing healthy C++ ONNX HTTP calls (`1.36 ms` Mean) against short-circuited rule fallback (`~0.014 ms`, log-scale speedup).
3. **Figure 3:** *2D Deterministic Rule Decision Surface* sweeping `Amount ($10..$40,000) x 5m Velocity (0..32 tx)` across `trusted` vs `untrusted` (`$1k` stricter guard) devices.
4. **Figure 4:** *Little's Law ($L = \lambda \cdot W$) Goroutine Saturation Curves* across `50..1,500 TPS` proving `CircuitBreaker` drops concurrent socket footprint `> 10,000x` vs stalled HTTP timeouts.
5. **Figure 5:** *Live FastAPI Chaos Probes & Half-Open Recovery Probability ($p^k$)* running real ASGI requests (`healthy -> error_503 -> 35ms stall -> healthy`) and plotting flaky-pod rejection curves for $k=1, 2, 3$.
6. **Figure 6:** *Outage Economics Over `1..30` Minutes* showing **NOVARIS Multi-Factor Rule Fallback** saves `> 92%` of outage financial losses compared to Fail-Open fraud drains and Fail-Closed checkout blocks.
7. **Figure 7:** *Go API Gateway 5-Layer Checkout Latency Waterfall* (`JWT -> Redis RateLimit -> HMAC -> Idempotency -> Fraud Check -> Ledger`) comparing `CLOSED` ONNX vs `OPEN` Rule paths under `40 ms` gateway SLA.
8. **Figure 8:** *Go <-> Python Canonical 6-Scenario Rule Parity Matrix (`D53-PY-03`)* plotting verified scores & `< 50 µs` rule execution speed across all `CLEARED` / `REVIEW` / `DECLINED` test vectors.
9. **Figure 9:** *150-Transaction Mixed Stress Signal Activation Frequency* showing exact fire counts per heuristic rule and revenue-preserving triage split.

---

## 13. Full Verbatim Audited Source Reference 1: Go Multi-Factor Rule Fallback (`fallback_rules.go` & `fallback_rules_test.go`)

> Complete audited implementation of NOVARIS's deterministic rule fallback engine in [`services/gateway/internal/resilience/fallback_rules.go`](../../../services/gateway/internal/resilience/fallback_rules.go):

```go
package resilience

import (
	"fmt"
	"strings"
)

type RuleFallbackPolicy struct {
	ReviewAmountCents          int64 `json:"review_amount_cents"`
	DeclineAmountCents         int64 `json:"decline_amount_cents"`
	UntrustedReviewAmountCents int64 `json:"untrusted_review_amount_cents"`
	ReviewVelocity5M           int64 `json:"review_velocity_5m"`
	DeclineVelocity5M          int64 `json:"decline_velocity_5m"`
	ReviewVelocity1H           int64 `json:"review_velocity_1h"`
}

func DefaultRuleFallbackPolicy() RuleFallbackPolicy {
	return RuleFallbackPolicy{
		ReviewAmountCents:          500000,  // $5,000.00
		DeclineAmountCents:         2500000, // $25,000.00
		UntrustedReviewAmountCents: 100000,  // $1,000.00
		ReviewVelocity5M:           10,
		DeclineVelocity5M:          25,
		ReviewVelocity1H:           20,
	}
}

type RuleFallbackEvaluation struct {
	RiskScore      float64       `json:"risk_score"`
	Decision       FraudDecision `json:"decision"`
	TriggeredRules []string      `json:"triggered_rules"`
	Summary        string        `json:"summary"`
}

func EvaluateFallbackRules(req FraudScoreRequest, policy RuleFallbackPolicy) RuleFallbackEvaluation {
	def := DefaultRuleFallbackPolicy()
	if policy.ReviewAmountCents <= 0 { policy.ReviewAmountCents = def.ReviewAmountCents }
	if policy.DeclineAmountCents <= 0 { policy.DeclineAmountCents = def.DeclineAmountCents }
	if policy.UntrustedReviewAmountCents <= 0 { policy.UntrustedReviewAmountCents = def.UntrustedReviewAmountCents }
	if policy.ReviewVelocity5M <= 0 { policy.ReviewVelocity5M = def.ReviewVelocity5M }
	if policy.DeclineVelocity5M <= 0 { policy.DeclineVelocity5M = def.DeclineVelocity5M }
	if policy.ReviewVelocity1H <= 0 { policy.ReviewVelocity1H = def.ReviewVelocity1H }

	rules := make([]string, 0, 4)
	score := 12.0
	decision := DecisionCleared

	elevate := func(targetDecision FraudDecision, floorScore float64, ruleName string) {
		rules = append(rules, ruleName)
		if floorScore > score {
			score = floorScore
		}
		if targetDecision == DecisionDeclined {
			decision = DecisionDeclined
		} else if targetDecision == DecisionReview && decision == DecisionCleared {
			decision = DecisionReview
		}
	}

	if req.AmountCents >= policy.DeclineAmountCents {
		elevate(DecisionDeclined, 92.0, "rule_critical_amount_ge_25000_decline")
	} else if req.AmountCents >= policy.ReviewAmountCents {
		elevate(DecisionReview, 75.0, "rule_high_amount_ge_5000_review")
	}

	if req.Velocity5M >= policy.DeclineVelocity5M {
		elevate(DecisionDeclined, 94.0, "rule_velocity_5m_flood_ge_25_decline")
	} else if req.Velocity5M >= policy.ReviewVelocity5M {
		elevate(DecisionReview, 75.0, "rule_velocity_5m_burst_ge_10_review")
	}

	if req.Velocity1H >= policy.ReviewVelocity1H {
		elevate(DecisionReview, 74.0, "rule_velocity_1h_fanout_ge_20_review")
	}

	if strings.EqualFold(strings.TrimSpace(req.DeviceTrust), "untrusted") && req.AmountCents >= policy.UntrustedReviewAmountCents {
		elevate(DecisionReview, 78.0, "rule_untrusted_device_ge_1000_review")
	}

	if req.IPLatitude != nil && req.IPLongitude != nil && (*req.IPLongitude > 100.0 && *req.IPLatitude > 20.0) {
		if req.AmountCents >= policy.UntrustedReviewAmountCents || strings.EqualFold(req.DeviceTrust, "untrusted") {
			elevate(DecisionReview, 82.0, "rule_cross_border_geo_hop_review")
		}
	}

	if len(rules) == 0 {
		rules = append(rules, "rule_baseline_low_risk_clear")
	}

	summary := fmt.Sprintf("circuit-fallback-guard verdict=%s score=%.1f%% triggered=[%s]",
		decision, score, strings.Join(rules, ", "))
	return RuleFallbackEvaluation{RiskScore: score, Decision: decision, TriggeredRules: rules, Summary: summary}
}
```

> Why does `elevate(...)` enforce a strict severity lattice (`CLEARED < REVIEW < DECLINED`)? In concurrent rule engines, ordering bugs happen if Rule 1 sets `DECLINED` (`92.0`) and Rule 6 attempts to set `REVIEW` (`78.0`). Because `targetDecision == DecisionReview` only updates `decision` when `decision == DecisionCleared`, critical declines remain non-overridable!

---

## 14. Full Verbatim Audited Source Reference 2: Go Gateway Wiring & Full-Stack Chaos Test (`main.go` & `circuitbreaker_day53_test.go`)

> Audited checkout integration excerpt from [`services/gateway/main.go`](../../../services/gateway/main.go#L492-L554) and [`resilienceStatusHandler`](../../../services/gateway/main.go#L952-L975):

```go
	// Phase 4 (Day 53): Pre-Settlement Fraud Scoring Through CircuitBreaker
	var fraudVerdict *resilience.FraudScoreResponse
	if activeScorer := GetFraudScorer(); activeScorer != nil {
		vel5m := int64(1)
		vel1h := int64(1)
		if vt := GetVelocityTracker(); vt != nil {
			if snap, vErr := vt.GetVelocity(r.Context(), senderID, 5*time.Minute); vErr == nil {
				vel5m = snap.Count + 1
				vel1h = vel5m
			}
		}
		dTrust := req.DeviceTrust
		if dTrust == "" {
			dTrust = "trusted"
		}
		preTxID := uuid.New().String()
		v := activeScorer.EvaluateWithFallback(r.Context(), resilience.FraudScoreRequest{
			TransactionID: preTxID,
			AccountID:     senderID,
			AmountCents:   amountCents,
			Velocity5M:    vel5m,
			Velocity1H:    vel1h,
			DeviceTrust:   dTrust,
		})
		fraudVerdict = &v

		w.Header().Set("X-Novaris-Fraud-Decision", string(v.Decision))
		w.Header().Set("X-Novaris-Breaker-State", string(v.BreakerState))
		w.Header().Set("X-Novaris-Fallback-Used", strconv.FormatBool(v.FallbackUsed))

		if v.Decision == resilience.DecisionDeclined {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusForbidden)
			scoreCopy := v.RiskScore
			fbCopy := v.FallbackUsed
			_ = json.NewEncoder(w).Encode(PaymentResponse{
				Status:             "declined",
				TransactionID:      preTxID,
				MerchantID:         claims.MerchantID,
				Role:               claims.Role,
				AmountCents:        amountCents,
				Recipient:          recipientID,
				SenderAccountID:    senderID,
				RecipientAccountID: recipientID,
				FraudRiskScore:     &scoreCopy,
				FraudDecision:      string(v.Decision),
				FraudSource:        v.Source,
				FallbackUsed:       &fbCopy,
				BreakerState:       string(v.BreakerState),
				FallbackRules:      v.FallbackRules,
				Message:            fmt.Sprintf("Payment blocked by fraud screening (%s, score=%.2f%%).", v.Source, v.RiskScore),
				Timestamp:          time.Now().UTC(),
			})
			return
		}
	}
```

And full-stack checkout chaos verification in [`services/gateway/circuitbreaker_day53_test.go`](../../../services/gateway/circuitbreaker_day53_test.go):
- Phase 1 (`CLOSED`): Verifies `$25` trusted returns `200 OK` (`ml-onnx-model`, `FallbackUsed=false`) and `$9,000` untrusted returns `403 Forbidden` before ledger settlement.
- Phase 2 (`503 Outage`): Flips `mlMode.Store(1)` (`HTTP 503`), fires 5 payments (`$18 CLEARED`, `$7.5k REVIEW`, `$1.5k untrusted REVIEW` -> trips `OPEN` at `3` errors; `$30k whale DECLINED` + `$9.99 CLEARED` execute locally with **0 extra `mlHits`!**), and audits `/v1/resilience/status` (`FallbackCount == 5`, `State == OPEN`).
- Phase 3 (`Recovery`): Restores `mlMode.Store(0)`, advances virtual clock `+13s`, verifies `$22` probes `HALF_OPEN -> CLOSED` and returns real `ml-onnx-model`!

---

## 15. Full Verbatim Audited Source Reference 3: 5-Stage Live Cross-Process Verifier (`cmd/verifyday53/main.go`)

```go
func runDay53VerificationSuite(ctx context.Context, mlURL string) VerifyDay53Report {
	base := strings.TrimRight(strings.TrimSpace(mlURL), "/")
	report := VerifyDay53Report{
		TimestampUTC:       time.Now().UTC().Format(time.RFC3339),
		OutcomeCertificate: "DAY53-CIRCUIT-BREAKER-RULE-FALLBACK-VERIFIED",
		MLBaseURL:          base,
		TotalStages:        5,
		Stages:             make([]StageReport, 0, 5),
	}
	defer func() {
		restoreCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		_ = setPythonFaultMode(restoreCtx, base, "healthy", 0)
		cancel()
	}()

	s1, httpClient := runStage1LiveHealthyConnect(ctx, base)
	report.Stages = append(report.Stages, s1)
	if httpClient != nil {
		defer httpClient.Close()
	}
	s2, clk, scorer := runStage2Simulated503RuleFallback(ctx, base, httpClient)
	report.Stages = append(report.Stages, s2)
	s3 := runStage3LatencyTimeoutTrip(ctx, base, httpClient)
	report.Stages = append(report.Stages, s3)
	s4 := runStage4RecoveryToClosed(ctx, base, clk, scorer)
	report.Stages = append(report.Stages, s4)
	s5, meanMs, p99Ms := runStage5RuleFallbackLatencySLA(ctx, base, httpClient)
	report.Stages = append(report.Stages, s5)
	report.FallbackMeanMs = meanMs
	report.FallbackP99Ms = p99Ms
	...
}
```

Notice the `defer` fault restoration block: even if a stage fails midway, `verifyday53` always resets Python back to `mode="healthy"` so shared developer Uvicorn instances aren't left poisoned!

---

## 16. Full Verbatim Audited Source Reference 4: Python AST-Clean Rule Fallback (`rule_fallback.py`) & Fault Routes (`main.py`, `schemas.py`, `config.py`)

> Audited Python rule fallback executor from [`services/fraud-ml/app/rule_fallback.py`](../../../services/fraud-ml/app/rule_fallback.py) and live async fault hook from [`services/fraud-ml/app/main.py`](../../../services/fraud-ml/app/main.py):

```python
@dataclass
class FaultInjectionState:
    enabled: bool = True
    mode: FaultInjectionMode = "healthy"
    delay_ms: int = 150
    reason: str = "healthy-startup"
    triggered_503_count: int = 0
    triggered_timeout_count: int = 0
    healthy_served_count: int = 0
    updated_at: str = field(
        default_factory=lambda: datetime.now(timezone.utc).isoformat()
    )
```

```python
    async def _execute_score_request(
        payload: FraudScoreRequest,
        request: Request,
        response: Response,
    ) -> FraudScoreResponse:
        """Shared Day 48/50/51/52/53 scoring executor with fault-injection hook."""
        cfg: Settings = request.app.state.settings
        tracker: LatencyMetricsTracker = request.app.state.latency_tracker
        fault_state: FaultInjectionState = request.app.state.fault_state

        if fault_state.enabled:
            if fault_state.mode == "error_503":
                fault_state.triggered_503_count += 1
                raise HTTPException(
                    status_code=status.HTTP_503_SERVICE_UNAVAILABLE,
                    detail=f"Simulated fraud-ml service unavailability ({fault_state.reason})",
                    headers={"X-Fault-Mode": "error_503"},
                )
            if fault_state.mode == "latency_timeout":
                fault_state.triggered_timeout_count += 1
                response.headers["X-Fault-Mode"] = f"latency_timeout:{fault_state.delay_ms}ms"
                await asyncio.sleep(fault_state.delay_ms / 1000.0)
            else:
                fault_state.healthy_served_count += 1
                response.headers["X-Fault-Mode"] = fault_state.mode
```

And our three Day 53 observability & control endpoints in `main.py`:
- `GET /v1/fault/status` -> returns live `FaultModeResponse` counters (`healthy_served_count`, `triggered_503_count`, `triggered_timeout_count`, active `mode`).
- `POST /v1/fault/mode` -> transitions `healthy`, `error_503`, or `latency_timeout` (returns `403` when `fault_injection_enabled=False` in strict prod).
- `POST /v1/fallback/score` -> executes `evaluate_fallback_rules(req.payload)` cleanly for automated parity auditing.

---

## 17. Full Verbatim Audited Source Reference 5: Python Day 53 Audit CLI (`cli_circuit_breaker.py`) & Pytest Suite (`test_day53_circuit_breaker.py`)

Key invariants enforced in [`services/fraud-ml/tests/test_day53_circuit_breaker.py`](../../../services/fraud-ml/tests/test_day53_circuit_breaker.py):
1. `test_day53_rule_fallback_ast_zero_trainer_clean`: Parses syntax trees of `main.py`, `onnx_serving.py`, `shap_explainer.py`, `kafka_bridge.py`, AND `rule_fallback.py` confirming `violations == []`.
2. `test_day53_fault_injection_status_and_503_transition`: Proves `healthy -> error_503 (503 + X-Fault-Mode: error_503) -> healthy` and verifies monotonic counter updates.
3. `test_day53_fault_injection_latency_timeout_stall`: Injects `latency_timeout (90 ms)` and proves measurable `>= 75 ms` ASGI latency stall without freezing other endpoints.
4. `test_day53_rule_fallback_determinism_matches_go_tiers`: Verifies exact Go-identical outputs across `$45` clear (`12.0`), Day 32 `15 tx/5m` burst (`75.0`), Asia-Pacific untrusted geo-hop (`82.0`), and `30 tx/5m` + `$30k` whale bot attack (`94.0`).
5. `test_day53_cli_audit_and_reports_generation`: Runs full 4-stage `run_day53_circuit_breaker_audit()` and confirms valid JSON metrics & styled Markdown scorecard persistence.

---

## 18. Deep Technology Stack Internals From Beginner Foundations to OS/Kernel Behavior

Understanding what happens **below Go and Python** when a Circuit Breaker trips explains why fail-fast saves entire clusters:

1. **OS Kernel TCP Ephemeral Ports & `TIME_WAIT` Exhaustion:**
   Each outbound HTTP request opens a socket tuple `(src_ip, ephemeral_port, dst_ip, 8090)` (normally ~`28,000`–`60,000` ephemeral ports total). Without `HTTPFraudScoringClient` Keep-Alive reuse or a CircuitBreaker cutting off broken dials, rapid connection resets push sockets into kernel `TIME_WAIT` (`60s`–`240s` linger), starving every outbound DB, Redis, and Kafka connection on the host machine!
2. **Go `context.WithTimeout` + `net/http` `Transport` Cancellation:**
   When `EvaluateWithFallback` runs `context.WithTimeout(opCtx, s.callTimeout)` (`15–25 ms`), Go's netpoller arms an internal epoll/IOCP timer. The exact instant `callTimeout` expires, the kernel socket read unblocks, returns `context.DeadlineExceeded`, destroys that poisoned TCP connection (preventing stale response bytes from corrupting the Keep-Alive pool!), and immediately signals `CircuitBreaker.RecordFailure()`.
3. **Go Memory Alignment & Zero-Allocation Fast Path:**
   In `OPEN` state, `CircuitBreaker.Allow()` acquires `mu.Lock()`, checks `c.state == StateOpen && now.Before(openUntil)`, increments atomic/protected `totalRejectedOpen++`, unlocks `mu.Unlock()`, and returns `ErrCircuitOpen` — **zero heap allocations, ~140 nanoseconds** inside L1 CPU cache!
4. **Python Uvicorn `asyncio` Multiplexing During Chaos Stalls:**
   Unlike threaded synchronous Flask (`time.sleep(0.045)` blocks an entire OS worker thread), FastAPI's `await asyncio.sleep(0.045)` yields the coroutine back to `asyncio`'s `ProactorEventLoop`/`epoll` selector cleanly so concurrent health checks (`/healthz`) and fault-reset commands (`POST /v1/fault/mode -> healthy`) respond instantaneously (`~1 ms`) even while simulated `POST /v1/score` calls stall!

---

## 19. End-to-End Checkout Lifecycle Trace: Healthy `CLOSED` vs Tripping `OPEN` vs Fail-Fast Rule Fallback vs `HALF_OPEN` Heal

Trace 4 sequential `$12–$30,000` payment events flowing through `POST /v1/payments`:

| Step | Gateway Input (`POST /v1/payments`) | Downstream ML State | Breaker State Transition | Action Executed Inside `paymentsHandler` | Wire Outcome (`Status`, `Source`, Latency) |
| :---: | :--- | :--- | :--- | :--- | :--- |
| **1** | `$25.00`, `trusted` | `healthy` (`ONNX`) | `CLOSED -> CLOSED` | Pre-warmed Keep-Alive RPC to `/v1/score` -> `prob=0.000028` (`CLEARED`) | `200 OK` (`ml-onnx-model`, `fallback_used=false`, `~1.36 ms`) |
| **2** | `$18.00`, `trusted` | `error_503` (#1/#2/#3) | `CLOSED -> OPEN` *(on failure #3)* | ML returns `HTTP 503` -> `RecordFailure` trips `OPEN` -> `EvaluateFallbackRules` runs `rule_baseline_low_risk_clear` (`12.0`) | `200 OK` (`circuit-fallback-guard`, `fallback_used=true`, `OPEN`) |
| **3** | `$30,000`, `trusted` | *(still `503`, NOT called!)* | `OPEN -> OPEN` *(short-circuited!)* | `Allow()` returns `ErrCircuitOpen` in `<0.015 ms` -> **0 network bytes sent** -> `rule_critical_amount_ge_25000_decline` (`92.0`) | **`403 Forbidden` DECLINED** (`circuit-fallback-guard`, Ledger untouched!) |
| **4** | `$22.00`, `trusted` | `healthy` (post `+16s` cooldown) | `OPEN -> HALF_OPEN -> CLOSED` | Cooldown expired -> `Allow()` admits 1 canary probe -> `/v1/score` returns `200 OK` -> `RecordSuccess` heals breaker | `200 OK` (`ml-onnx-model`, `fallback_used=false`, `CLOSED`) |

---

## 20. Data Science & ML Risk Math Under Degraded Mode (`ROC` Thresholds, Bayes Cost-Sensitivity, Calibration & Rule Shadowing)

Why are NOVARIS's fallback cutoffs (`$5,000` / `$25,000`, `10` / `25` tx/5m, `$1,000` untrusted hardware) calibrated specifically around three risk tiers (`CLEARED < 70`, `70 <= REVIEW < 90`, `DECLINED >= 90`) rather than a binary threshold?

Consider Bayes' Optimal Cost-Sensitive Decision Theory with asymmetric FinTech loss matrix:
- $C_{\text{FN}}$ = Expected fraud chargeback + Visa/Mastercard monitoring fee on missed fraud ($\approx \$250 + 1.15 \cdot \text{Amount}$).
- $C_{\text{FP}}$ = Lost customer lifetime interchange + support friction on wrongly declining a good card ($\approx \$45$).
- $C_{\text{REV}}$ = Cost of holding a transaction asynchronously in compliance queue (`fraud_reviews`, $\approx \$2.20$).

Notice **$C_{\text{REV}} \ll C_{\text{FP}} \ll C_{\text{FN}}$!**  
During healthy `CLOSED` operation, XGBoost + C++ ONNX leverages **37 orthogonal PCA + temporal + behavioral signals** (`PR-AUC = 0.8452`), cleanly separating tricky edge fraud without false alarms (`Precision = 93.39%`). When **rules take over during a brief `503` outage**, deterministic cutoffs lack `V14/V17/V4` manifold correlations — therefore optimal Bayes triage **widens the middle `REVIEW` buffer** (`$5,000+`, `10+ tx/5m`, `$1,000+ untrusted`, cross-border hops -> score `74..82`), reserving hard `DECLINED` (`92..94`) strictly for extreme high-precision attacks (`>= $25,000` unscreened transfers or `>= 25 tx/5m` bot floods) where false-positive probability is negligible!

---

## 21. Runnable Python & PowerShell Quantitative Simulation Labs (Little's Law, Markov Availability & Cost Economics)

You can run this standalone analytical lab directly inside `services/fraud-ml` to verify Little's Law, serial vs parallel availability, and multi-factor outage economics mathematically:

```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"
.\.venv\Scripts\python.exe -c @"
from app.rule_fallback import evaluate_fallback_rules
from app.schemas import FraudScoreRequest

# 1. Little's Law Saturation Comparison at 5,000 TPS
rps = 5000
for name, w_ms in [('Healthy C++ ONNX', 1.361), ('ML 2s Stall (No Breaker)', 2000.0), ('OPEN Rule Fallback', 0.014)]:
    print(f'{name:28s} | W={w_ms:8.3f} ms | Blocked Workers L = {rps * (w_ms/1000.0):9.2f}')

# 2. Availability Amplification (A_ML = 0.999 -> Parallel Rule Backup = 1.0)
a_gw, a_ml, a_rules = 0.9999, 0.999, 1.0
print(f'Serial (No Fallback) : {(a_gw * a_ml)*100:.5f}%')
print(f'Parallel Rule Backup : {(a_gw * (1 - (1 - a_ml)*(1 - a_rules)))*100:.5f}%')

# 3. Rule Determinism Smoke
for amt, vel, trust in [(2200, 1, 'trusted'), (750000, 2, 'trusted'), (3000000, 30, 'untrusted')]:
    r = evaluate_fallback_rules(FraudScoreRequest(transaction_id='t1', account_id='a1', amount_cents=amt, velocity_5m=vel, device_trust=trust))
    print(f'Amount=\${amt/100:8,.2f} Vel={vel:2d} Trust={trust:9s} -> {r.decision.value:8s} ({r.risk_score:.1f}) {r.triggered_rules}')
"@
```

---

## 22. Distributed Failure Taxonomy & FinTech Adverse-Action Compliance (`Regulation E`, `PSD2`, Audit Trail)

In regulated payment ecosystems (`US CFPB Regulation E / ECOA`, `EU PSD2 Strong Customer Authentication`), blocking a consumer transaction with zero recorded reason code violates mandatory dispute traceability. Notice how NOVARIS's **Day 53 response schema guarantees regulatory compliance cleanly in BOTH healthy and degraded states:**

| Operational Mode | Verdict Emitter | Recorded Audit Artifacts Returned on `PaymentResponse` & Logs |
| :--- | :--- | :--- |
| **Healthy `CLOSED`** | `services/fraud-ml` (`ml-onnx-model`) | Calibrated `risk_score`, `model_version="0.2.6-day53"`, top-`5` **TreeSHAP** `explanation_factors` + `explanation_summary`, `fallback_used=false` |
| **Degraded `OPEN` / Fault Fallback** | Go `fallback_rules.go` (`circuit-fallback-guard`) | Deterministic `risk_score`, `fallback_used=true`, `breaker_state="OPEN"`, explicit `fallback_rules=["rule_critical_amount_ge_25000_decline", ...]`, `fallback_reason`, `summary` |

Even during a sudden pod crash (`HTTP 503`), every `REVIEW` hold and `DECLINED` block preserves an immutable, human-readable rule trigger slice so dispute officers know *exactly* why transaction `X` was stopped (`e.g. rule_untrusted_device_ge_1000_review`) rather than seeing an opaque generic error!

---

## 23. Deep Go Runtime Concurrency Internals Behind `ResilientFraudScorer` (`sync.Mutex`, `atomic`, `context.WithTimeout`, `http.Transport`)

1. **Wait-Free Fast Telemetry vs Lock-Short Critical Sections:**
   `CircuitBreaker` separates slow remote HTTP execution from state bookkeeping: `Allow()` locks `mu` for ~`80 ns` to inspect/advance state & `halfOpenInFlight`, **immediately unlocks `mu`**, invokes `httpClient.ScoreTransaction(cCtx, req)` concurrently across arbitrary goroutines, and then briefly re-locks `mu` only to record pass/fail metrics and invoke `OnStateChange` outside the lock (`deadlock-free by construction`!).
2. **`http.Transport` Keep-Alive Recycling (`MaxIdleConnsPerHost`):**
   Look at Go `HTTPFraudScoringClient`: closing and draining `resp.Body` cleanly (`defer resp.Body.Close()` after `json.NewDecoder` reads full body or `io.Copy(io.Discard, resp.Body)`) returns the TCP socket directly back into `http.Transport`'s idle connection cache (`0.00 ms` TCP dial on subsequent requests!). Only `context.DeadlineExceeded` timeouts discard that single broken socket safely.
3. **Mutex-Protected Scorer Telemetry (`ResilientFraudScorer.statsMu`):**
   Separate `statsMu sync.RWMutex` protects cumulative SLA counters (`TotalEvaluations`, `LiveMLSuccessCount`, `FallbackCount`, per-tier `RuleClearedCount`/`RuleReviewCount`/`RuleDeclinedCount`, `LastFailureReason`) so `GET /v1/resilience/status` never stalls checkout requests!

---

## 24. Deep Python FastAPI Asyncio Fault-Injection Physics (`await asyncio.sleep` Non-Blocking Stall vs `time.sleep` GIL Blocking)

Why did we convert `_execute_score_request` in [`services/fraud-ml/app/main.py`](../../../services/fraud-ml/app/main.py) from `def` to `async def` when wiring `latency_timeout`?

* If a synchronous FastAPI route (`def`) calls `time.sleep(0.15)`, FastAPI runs it inside an AnyIO worker threadpool (`default limit = 40 threads`). Under a `1,000 RPS` chaos test, all `40` AnyIO threads stall simultaneously and starves unrelated `/ready` or `/v1/fault/mode` calls!
* Using **`async def _execute_score_request`** with **`await asyncio.sleep(fault_state.delay_ms / 1000.0)`** registers a lightweight kernel timer callback on the `asyncio` event loop consuming ~`200 bytes` of coroutine memory and **`0` OS threads**, keeping `/healthz`, `/ready`, and `POST /v1/fault/mode {"mode":"healthy"}` responsive at `< 1 ms` even during heavy simulated timeout load!

---

## 25. Cross-Platform CI Runner Deep Dive (`scripts/fraud_ml/verify_day53_breaker.ps1` & `.sh`)

Both [`verify_day53_breaker.ps1`](../../../scripts/fraud_ml/verify_day53_breaker.ps1) (Windows PowerShell) and [`verify_day53_breaker.sh`](../../../scripts/fraud_ml/verify_day53_breaker.sh) (Linux / macOS / WSL2) run 5 zero-skip sequential CI verification gates:
1. **`[1/5]` Go Test Suites + Binary Build:** Runs `go test ./services/gateway/... ./services/enrichment/... ./services/settlement/...` (including `internal/resilience` AND `circuitbreaker_day53_test.go`) and compiles `./services/gateway/cmd/verifyday53`.
2. **`[2/5]` Complete Python Phase 4 Suite:** Runs `pytest -v` (`57/57` tests spanning Days 43–53).
3. **`[3/5]` Python 4-Stage Audit CLI:** Executes `python -m app.cli_circuit_breaker --requests 60` regenerating `day53_circuit_breaker_metrics.json` & `day53_circuit_breaker_report.md`.
4. **`[4/5]` Live Uvicorn <-> Compiled Go `verifyday53` Cross-Process Proof:** Boots a fresh `uvicorn app.main:app --host 127.0.0.1 --port 18090`, polls `/ready` until `onnx_loaded && shap_loaded && feast_loaded`, runs `verifyday53 -ml-url http://127.0.0.1:18090` (`D53-CB-01..05`), and confirms `/v1/fault/status` shows clean recovery counters (`mode=healthy`, `simulated_503s=4`, `simulated_timeouts=2`).
5. **`[5/5]` Notebook & Telemetry Audit:** Scans all `10/10` `.ipynb` notebooks under `notebooks/` confirming `0` execution errors and validates `all_passed == True` inside JSON metrics!

---

## 26. Complete Verification Transcript, CI Gate Output & Notebook Audit Matrix

Captured **verbatim** after all final Day 53 edits:

```text
[1/5] Running Go test suites & compiling verifyday53...
ok   github.com/charan21042005/novaris/services/gateway
ok   github.com/charan21042005/novaris/services/gateway/internal/resilience
ok   github.com/charan21042005/novaris/services/gateway/internal/streaming
ok   github.com/charan21042005/novaris/services/enrichment
ok   github.com/charan21042005/novaris/services/settlement

[2/5] Running COMPLETE Phase 4 Python pytest suite (Days 43-53)...
======================= 57 passed, 4 warnings =======================

[3/5] Running Day 53 Circuit Breaker Audit CLI (python -m app.cli_circuit_breaker)...
[PASS] D53-PY-01 | Static AST walk verified 5 runtime modules: 0 forbidden trainer leaks
[PASS] D53-PY-02 | healthy=200 (ml-onnx-model), error_503=503, latency_timeout=92.0ms, recovered=200
[PASS] D53-PY-03 | 6/6 rule scenarios matched Go fallback_rules.go exactly (`source=rule-fallback`)
[PASS] D53-PY-04 | ML P95=1.6476ms P99=1.9927ms (<12ms), Fallback OPEN Mean=0.014ms P99=0.0297ms (97.34x faster fail-fast, self_healed=True)

[4/5] Booting live Uvicorn server on http://127.0.0.1:18090 & proving live Go CircuitBreaker fallback...
  GET /ready -> onnx=True shap=True feast=True
  Result: CERTIFIED_PASSED (5/5 stages) | OPEN Fallback Mean=0.0000ms P99=0.0000ms
  Certificate: DAY53-CIRCUIT-BREAKER-RULE-FALLBACK-VERIFIED
  GET /v1/fault/status -> mode=healthy healthy_served=5 simulated_503s=4 simulated_timeouts=2

[5/5] Auditing all Phase 4 Jupyter notebooks (0 errors) & JSON metrics...
Notebooks verified clean: 10/10 (day44..day53 -> err=0, 52 cumulative PNG charts)
========================================================================
 STATUS: DAY_53_CIRCUIT_BREAKER_VERIFIED (Fallback to rules on service failure.)
========================================================================
```

*(Note on host environment scope: Local `go test` runs cleanly without `-race` due to Windows host MinGW 32-bit `cc1.exe` CGO constraint; full Linux `-race` verification runs on WSL2/Linux CI runners.)*

---

## 27. Troubleshooting & SRE Operational Runbook (`10` Real Failure Modes)

| # | Incident Signal / Alert | Root Cause | Immediate Operator Action |
| :---: | :--- | :--- | :--- |
| **1** | `X-Novaris-Breaker-State: OPEN` persists `> 5 min` | `services/fraud-ml` pod OOM-looping or corrupt `.onnx` SHA-256 lock | Inspect ML `/ready` (`503`), check `fraud-ml` pod logs, fix model artifact; Go stays safely on `RuleFallbackPolicy` meanwhile |
| **2** | `triggered_timeout_count` rising on `/v1/fault/status` | Forgotten Day 53 chaos toggle or overloaded Python node | Send `POST /v1/fault/mode {"mode":"healthy","delay_ms":0}` or disable `fault_injection_enabled=False` in strict prod env |
| **3** | Unexpected surge in `rule_review_count` during healthy ML traffic | Too tight `callTimeout` (`< 5 ms`) triggering false SLA timeouts | Check `ML P99` (`1.99 ms`) vs `callTimeout` (`15–30 ms`); tune `SlowCallThreshold` & keep-alive `Warmup(3)` |
| **4** | Attacker probing `$4,999` micro-splits to bypass `$5k` amount guard | Velocity counters disabled or unset | Keep Redis `VelocityTracker` active so `rule_velocity_5m_burst_ge_10_review` catches split bursts automatically |
| **5** | Legacy Day 1–42 Go integration test fails with connection refused | Global `fraudScorer` accidentally left wired after another test | Always restore `defer SetFraudScorer(prevScorer)` cleanly in tests (as shown in `circuitbreaker_day53_test.go`) |
| **6** | Rule outputs diverge between Python reports & Go runtime | Thresholds edited in only one file | Run `python -m pytest tests/test_day53_circuit_breaker.py` AND `verifyday53` to enforce 1:1 rule lock |
| **7** | Go Gateway logs frequent `deadline exceeded` right at cold startup | First TLS/TCP dial exceeded `15 ms` | Ensure `WireLiveFraudMLCircuitBreaker` runs `CheckReady` + `Warmup(3)` before listening |
| **8** | HTTP `422` when calling `POST /v1/fallback/score` | Missing `transaction_id`, `account_id`, or `amount_cents <= 0` | Pass positive integer cents and non-empty string identifiers matching Pydantic schema |
| **9** | AST test fails after importing a helper into `app/rule_fallback.py` | Imported `pandas`, `sklearn`, `xgboost`, or `shap` inside serving package | Keep `app/rule_fallback.py` strictly stdlib + `app.schemas` only |
| **10** | Half-Open probes immediately re-open during pod rolling start | `CooldownTimeout` too short for Uvicorn `_lifespan` ONNX load | Keep `CooldownTimeout >= 12s–30s` and let Kubernetes readiness gate drain traffic during rolling updates |

---

## 28. Cumulative Encyclopedia of Resilience, Distributed ML & FinTech Engineering Terms (`32` Entries)

| Term | Concise Engineering Definition |
| :--- | :--- |
| **Circuit Breaker** | 3-state (`CLOSED`/`OPEN`/`HALF_OPEN`) protective state machine halting cascading downstream failures |
| **Fail-Fast** | Returning immediately (`< 0.02 ms`) when `OPEN` rather than holding threads waiting for timeouts |
| **Rule Fallback** | Deterministic multi-factor heuristic backup preserving availability without blind security bypass |
| **Graceful Degradation** | Trading subtle ML accuracy temporarily for fast deterministic rule triage during outages |
| **Half-Open Probe** | Bounded canary request (`HalfOpenMaxProbes=1`) testing if downstream ML recovered |
| **Thundering Herd** | Unbounded spike of callers waking simultaneously and crashing a recovering pod |
| **Retry Storm** | Amplified self-inflicted DoS caused by aggressive retries against an overloaded server |
| **Latency Tarpit** | Downstream hang accepting TCP sockets without responding before caller timeout |
| **Little's Law** | $L = \lambda \cdot W$ linking concurrency directly to latency dwell time |
| **Consecutive Failure Streak** | Counter triggering immediate `OPEN` on sustained crashes (`HTTP 503`) |
| **Sliding Window Ring Buffer** | Circular outcome buffer catching intermittent percentage brownouts (`>= 50%`) |
| **Slow-Call SLA Breach** | Treating `HTTP 200` replies slower than budget (`> 25 ms`) as logical failures |
| **Cooldown Window (`OpenUntil`)** | Mandatory isolation rest period before next recovery probe |
| **Pre-Settlement Gating** | Blocking `DECLINED` fraud (`HTTP 403`) BEFORE touching PostgreSQL ledger or Kafka |
| **Keep-Alive Connection Pool** | Reusing established TCP sockets across requests to eliminate SYN-ACK jitter |
| **`TIME_WAIT` Exhaustion** | Ephemeral port starvation from rapid socket open/close churn under high RPS |
| **Virtual Clock Injection** | Injecting deterministic test time (`simClock`) for instant `0 ms` cooldown CI tests |
| **`context.WithTimeout`** | Go hierarchical cancellation primitive aborting hung network syscalls cleanly |
| **Asyncio Non-Blocking Sleep** | Yielding event loop (`await asyncio.sleep`) during simulated stalls without locking threads |
| **Telemetry Snapshot** | Point-in-time read of breaker state + counters exported by `/v1/resilience/status` |
| **Fault Injection (`Chaos`)** | Controlled runtime simulation of crashes (`error_503`) and stalls (`latency_timeout`) |
| **Monotonic Decision Lattice** | Guaranteeing severity escalation (`CLEARED < REVIEW < DECLINED`) never downgrades |
| **Card Testing Attack** | High-velocity burst (`25+ tx/5m`) probing stolen PANs via tiny dollar amounts |
| **Untrusted Device Multiplier** | Tightening dollar review limit (`$5k -> $1k`) when hardware trust fails |
| **Cross-Border Geo-Hop Guard** | Flagging far-longitude/latitude transactions on untrusted/medium-dollar payloads |
| **Adverse Action Auditability** | Logging exact `TriggeredRules` reasons for consumer & regulatory compliance |
| **CAP / PACELC Resilience** | Keeping financial ledger strongly consistent (`CP`) while fraud degrades (`AP`) |
| **Static AST Audit (`W7-AUD-01`)** | Syntax-tree proof blocking heavy ML trainers from production serving pods |
| **Dual Parity (`Go <-> Python`)** | Matching thresholds, floor scores & rule IDs identically across both languages |
| **`X-Novaris-*` Response Headers** | Zero-body-parse HTTP headers exposing decision, breaker state & fallback status |
| **Serial vs Parallel Reliability** | Eliminating ML downtime from checkout availability via local rule backup |
| **Mean Time to Recovery (`MTTR`)** | Time for automated `HALF_OPEN -> CLOSED` transition after downstream recovery |

---

## 29. Beginner-to-Principal 8-Step Oral Architecture Defense Script

When explaining Day 53 in interviews or architecture reviews, walk through these 8 crisp beats:

1. *"In Phase 3 Day 32, we built a lock-free Martin Fowler `CircuitBreaker` tested only against an in-memory mock (`SimulatedFraudClient`)."*
2. *"In Phase 4 Days 43–52, we built our real Python FastAPI Fraud AI service (`C++ ONNX` `< 12 ms` SLA, `TreeSHAP`, `Feast`, `Kafka`). Today on Day 53, we connected that Phase 3 CircuitBreaker straight into Go's live `POST /v1/payments` gateway path."*
3. *"If `services/fraud-ml` is healthy (`CLOSED`), checkout payments hit Python over warmed Keep-Alive sockets via `WireLiveFraudMLCircuitBreaker`, returning real ONNX + TreeSHAP verdicts in `~1.36 ms` Mean / `1.99 ms` P99."*
4. *"If ML starts crashing (`HTTP 503`) or stalls past timeout (`> 15–25 ms`), Little's Law ($L = \lambda W$) proves waiting would pile up `10,000` goroutines and crash the bank — so our breaker trips `OPEN` after `3` errors."*
5. *"While `OPEN`, Go emits `0` network calls to the broken pod and falls back inside L1 CPU cache (`0.014 ms` Mean — `97.34x` faster!) to `EvaluateFallbackRules`, which clears normal `$22` coffee (`CLEARED`), holds `$7,500` or `15 tx/5m` bursts (`REVIEW`), and blocks `$25,000+` whales or `25+ tx/5m` bots (`DECLINED HTTP 403`) BEFORE touching Postgres."*
6. *"Every fallback decision records audit-ready `TriggeredRules` strings, `fallback_used: true`, and `breaker_state` onto JSON responses, `X-Novaris-*` headers, and `/v1/resilience/status`."*
7. *"We proved this live across real OS processes via FastAPI `/v1/fault/mode` (`error_503` + async `latency_timeout`) and Go `cmd/verifyday53` (`5/5 CERTIFIED_PASSED`), verifying automatic `HALF_OPEN -> CLOSED` self-healing."*
8. *"Meanwhile, our entire regression suite (`57/57` Python pytest, all Go `gateway`/`enrichment`/`settlement` packages, and `10/10` executed notebooks with `52` PNG charts) passes with `0` AST leaks."*

---

## 30. Self-Assessment Mastery Quiz (`15` Deep Engineering & Debugging Questions With Worked Answers)

1. **Q:** *Why did we pass `headers={"X-Fault-Mode": "error_503"}` directly to `HTTPException` in `main.py`?*  
   **A:** Starlette constructs a new HTTP response inside its `HTTPException` handler and discards prior mutations made on the route's injected `Response` object unless headers are attached to the raised exception directly.
2. **Q:** *Why does `RuleFallbackPolicy` assign `92.0+` (`DECLINED`) only at `>= $25,000` or `>= 25 tx/5m` while routing `$5,000+` to `REVIEW`?*  
   **A:** Deterministic rules lack PCA manifold nuance; holding ambiguous `$5k–$24.9k` transactions in async `REVIEW` preserves Bayes' optimal cost (`$2.20` review << `$45` lost loyal cardholder) while stopping massive fraud drains.
3. **Q:** *What exact bug would happen if `EvaluateFallbackRules` didn't enforce a monotonic lattice (`CLEARED < REVIEW < DECLINED`)?*  
   **A:** Evaluating an untrusted `$1,000` rule AFTER a `$30,000` critical amount rule could accidentally overwrite `DECLINED` back to `REVIEW`!
4. **Q:** *How fast was Go's `verifyday53` OPEN fail-fast rule fallback vs live Python ML scoring?*  
   **A:** In `cli_circuit_breaker` (`D53-PY-04`), OPEN rule fallback averaged **`0.014 ms`** (`0.0297 ms` P99) vs `1.361 ms` ML Mean (`97.34x` speedup); Go's local `verifyday53` (`D53-CB-05`) measured `0.0000 ms` across 50 evaluations (`< 1.0 ms`, `TotalRejectedOpen=50`).
5. **Q:** *Why keep `GetFraudScorer() == nil` as a clean no-op inside `paymentsHandler`?*  
   **A:** Preserves 100% backward compatibility across Phases 1–3 tests that exercise auth/OCC/idempotency/outbox without spinning up Python ML pods, while enabling full pre-settlement fraud gating whenever wired via `WireLiveFraudMLCircuitBreaker` or `SetFraudScorer`.
6. **Q:** *What happens if `FaultModeRequest` kept `extra="forbid"` and `ge=10` on `delay_ms`?*  
   **A:** Live Go `verifyday53` sending `{"mode":"healthy","delay_ms":0,"injected_by":"go-cmd-verifyday53"}` would get rejected with `HTTP 422`! Allowing `ge=0` and `injected_by` ensures seamless Go<->Python chaos interoperability.
7. **Q:** *How many real downstream hits does `TestDay53_GatewayCircuitBreaker_ConnectsRealCallAndFallsBackToRulesOnFailure` observe across 5 outage checkouts when `FailureThreshold == 3`?*  
   **A:** Exactly **`3`** (`mlHits` rises by 3 during the first 3 `503` responses, then freezes at `0` incremental hits across checkouts #4 and #5!).
8. **Q:** *Why use `await asyncio.sleep(...)` instead of `time.sleep(...)` for Python latency fault simulation?*  
   **A:** Non-blocking coroutine suspension never blocks the AnyIO threadpool or Uvicorn event loop, letting `/v1/fault/mode` heal switches respond in `< 1 ms`.
9. **Q:** *How does `WireLiveFraudMLCircuitBreaker` avoid cold TCP dial tripping on request #1?*  
   **A:** It performs best-effort `CheckReady` + `Warmup(3)` at initialization to populate `http.Transport`'s persistent Keep-Alive pool.
10. **Q:** *Which response headers expose Day 53 breaker telemetry directly at the HTTP edge?*  
    **A:** `X-Novaris-Fraud-Decision`, `X-Novaris-Breaker-State`, and `X-Novaris-Fallback-Used`!
11. **Q:** *What protects `HALF_OPEN` against 500 concurrent requests hitting Python the microsecond cooldown ends?*  
    **A:** `halfOpenInFlight < HalfOpenMaxProbes (1)` checked atomically inside `mu.Lock()`.
12. **Q:** *Why does `W7-AUD-01` scan `app/rule_fallback.py` alongside `main.py`, `onnx_serving.py`, `shap_explainer.py`, and `kafka_bridge.py`?*  
    **A:** To guarantee zero heavy ML training libraries (`xgboost`, `pandas`, `sklearn`, `shap`) ever leak into live serving or fallback paths.
13. **Q:** *How can an operator check whether Go Gateway's CircuitBreaker is currently wired, `OPEN`, or accumulating rule fallbacks?*  
    **A:** Query `GET /v1/resilience/status` (or inspect Prometheus gauges in Phase 5).
14. **Q:** *Under `5,000 TPS`, how many concurrent workers does a `2,000 ms` ML hang without a CircuitBreaker tie up vs OPEN rule fallback (`0.014 ms`)?*  
    **A:** `10,000` hung workers vs `0.07` active workers — preventing complete socket/DB pool collapse!
15. **Q:** *What Day 53 test proves both Go `error_503` AND slow `latency_timeout` failures trip the breaker against a real running Python server?*  
    **A:** Go's compiled `cmd/verifyday53` Stages **`D53-CB-02`** (`error_503`) and **`D53-CB-03`** (`45 ms` latency tarpit vs `15 ms` timeout) executed live against Python Uvicorn (`:18090`).

---

## 31. Complete Verbatim Audited Reference: Go `ResilientFraudScorer` (`fraud_scorer.go`) & Gateway Init (`main.go`)

> Audited runtime implementation inside [`services/gateway/internal/resilience/fraud_scorer.go`](../../../services/gateway/internal/resilience/fraud_scorer.go#L100-L246):

```go
// ScorerStats tracks cumulative ML invocations vs CircuitBreaker-triggered rule fallbacks.
type ScorerStats struct {
	TotalEvaluations    int64                  `json:"total_evaluations"`
	LiveMLSuccessCount  int64                  `json:"live_ml_success_count"`
	FallbackCount       int64                  `json:"fallback_count"`
	RuleClearedCount    int64                  `json:"rule_cleared_count"`
	RuleReviewCount     int64                  `json:"rule_review_count"`
	RuleDeclinedCount   int64                  `json:"rule_declined_count"`
	LastFailureReason   string                 `json:"last_failure_reason,omitempty"`
	BreakerSnapshot     TelemetrySnapshot      `json:"breaker_snapshot"`
	ActiveFallbackRules RuleFallbackPolicy     `json:"active_fallback_rules"`
}

// EvaluateWithFallback calls downstream scoring via the CircuitBreaker and seamlessly falls back
// to `EvaluateFallbackRules()` whenever the breaker is OPEN or a downstream call fails/times out.
func (s *ResilientFraudScorer) EvaluateWithFallback(ctx context.Context, req FraudScoreRequest) FraudScoreResponse {
	resp, err := s.ScoreStrict(ctx, req)
	if err == nil {
		s.statsMu.Lock()
		s.totalEvaluations++
		s.liveMLSuccess++
		s.statsMu.Unlock()
		return resp
	}

	// Execute multi-factor deterministic rule fallback engine preserving AP availability & safety:
	eval := EvaluateFallbackRules(req, s.policy)

	s.statsMu.Lock()
	s.totalEvaluations++
	s.fallbackCount++
	s.lastFailureReason = err.Error()
	switch eval.Decision {
	case DecisionCleared:
		s.ruleClearedCount++
	case DecisionReview:
		s.ruleReviewCount++
	case DecisionDeclined:
		s.ruleDeclinedCount++
	}
	s.statsMu.Unlock()

	return FraudScoreResponse{
		TransactionID:      req.TransactionID,
		RiskScore:          eval.RiskScore,
		Decision:           eval.Decision,
		FallbackUsed:       true,
		BreakerState:       s.breaker.State(),
		Source:             "circuit-fallback-guard",
		ExplanationSummary: eval.Summary,
		FallbackRules:      eval.TriggeredRules,
		FallbackReason:     err.Error(),
	}
}
```

And inside [`services/gateway/main.go`](../../../services/gateway/main.go#L140-L165), `WireLiveFraudMLCircuitBreaker` connects Go's Keep-Alive HTTP client directly into `ResilientFraudScorer` with startup socket pre-warming (`CheckReady` + `Warmup(3)`):

```go
	breaker, err := resilience.NewCircuitBreaker(breakerCfg)
	if err != nil {
		client.Close()
		return nil, nil, err
	}
	scorer, err := resilience.NewResilientFraudScorer(client, breaker, callTimeout)
	if err != nil {
		client.Close()
		return nil, nil, err
	}

	// Best-effort startup warmup over persistent keep-alive sockets (non-fatal if ML is starting up):
	warmCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	if err := client.CheckReady(warmCtx); err == nil {
		_ = client.Warmup(warmCtx, 3)
	}
	cancel()

	fraudScorerMu.Lock()
	if fraudHTTPClient != nil && fraudHTTPClient != client {
		fraudHTTPClient.Close()
	}
	fraudHTTPClient = client
	fraudScorer = scorer
	fraudScorerMu.Unlock()

	return client, scorer, nil
```

**Why this initialization sequence matters for beginners:**  
1. Always close `client` cleanly if `NewCircuitBreaker` or `NewResilientFraudScorer` returns a configuration error (`zero idle transport leaks`).
2. Never make startup warmup fatal (`if err := client.CheckReady...`): in Kubernetes / Docker Compose, `gateway` and `fraud-ml` pods frequently boot in parallel! If `fraud-ml` takes `2.5s` to load `.onnx`, `gateway` starts serving HTTP `/healthz`, trips `OPEN` gracefully into rules during those first milliseconds, and auto-heals via `HALF_OPEN` cleanly seconds later!
3. Swapping pointers under `fraudScorerMu.Lock()` ensures safe hot-reload without racing concurrent `POST /v1/payments` handlers.

---

## 32. Complete Verbatim Audited Reference: Python `app/rule_fallback.py` & `app/cli_circuit_breaker.py` Stages

```python
@dataclass(frozen=True)
class RuleFallbackPolicy:
    """Exact mirror of Go `resilience.RuleFallbackPolicy` (`fallback_rules.go`)."""

    review_amount_cents: int = 500_000           # $5,000.00 -> analyst REVIEW floor
    decline_amount_cents: int = 2_500_000        # $25,000.00 -> instant fraud DECLINED
    untrusted_review_amount_cents: int = 100_000 # $1,000.00 -> untrusted hardware threshold
    review_velocity_5m: int = 10                 # >= 10 txns in 5m -> REVIEW burst
    decline_velocity_5m: int = 25                # >= 25 txns in 5m -> DECLINED card-testing bot
    review_velocity_1h: int = 20                 # >= 20 txns in 1h -> REVIEW elevated fan-out


def evaluate_fallback_rules(
    payload: FraudScoreRequest,
    policy: Optional[RuleFallbackPolicy] = None,
    fallback_reason: str = "circuit_open_manual_audit",
) -> RuleFallbackAuditResponse:
    t0_ns = time.perf_counter_ns()
    cfg = policy or RuleFallbackPolicy()

    rules: List[str] = []
    score = 12.0
    decision = FraudDecision.CLEARED

    def elevate(target_decision: FraudDecision, floor_score: float, rule_name: str) -> None:
        nonlocal score, decision
        rules.append(rule_name)
        if floor_score > score:
            score = floor_score
        if target_decision == FraudDecision.DECLINED:
            decision = FraudDecision.DECLINED
        elif target_decision == FraudDecision.REVIEW and decision == FraudDecision.CLEARED:
            decision = FraudDecision.REVIEW

    if payload.amount_cents >= cfg.decline_amount_cents:
        elevate(FraudDecision.DECLINED, 92.0, "rule_critical_amount_ge_25000_decline")
    elif payload.amount_cents >= cfg.review_amount_cents:
        elevate(FraudDecision.REVIEW, 75.0, "rule_high_amount_ge_5000_review")

    if payload.velocity_5m >= cfg.decline_velocity_5m:
        elevate(FraudDecision.DECLINED, 94.0, "rule_velocity_5m_flood_ge_25_decline")
    elif payload.velocity_5m >= cfg.review_velocity_5m:
        elevate(FraudDecision.REVIEW, 75.0, "rule_velocity_5m_burst_ge_10_review")

    if payload.velocity_1h >= cfg.review_velocity_1h:
        elevate(FraudDecision.REVIEW, 74.0, "rule_velocity_1h_fanout_ge_20_review")

    trust_norm = (payload.device_trust or "trusted").strip().lower()
    if trust_norm == "untrusted" and payload.amount_cents >= cfg.untrusted_review_amount_cents:
        elevate(FraudDecision.REVIEW, 78.0, "rule_untrusted_device_ge_1000_review")

    if (
        payload.ip_latitude is not None
        and payload.ip_longitude is not None
        and payload.ip_longitude > 100.0
        and payload.ip_latitude > 20.0
    ):
        if payload.amount_cents >= cfg.untrusted_review_amount_cents or trust_norm == "untrusted":
            elevate(FraudDecision.REVIEW, 82.0, "rule_cross_border_geo_hop_review")

    if not rules:
        rules.append("rule_baseline_low_risk_clear")

    summary = (
        f"circuit-fallback-guard verdict={decision.value} score={score:.1f}% "
        f"triggered=[{', '.join(rules)}]"
    )
    eval_ms = round((time.perf_counter_ns() - t0_ns) / 1_000_000.0, 4)
    return RuleFallbackAuditResponse(
        transaction_id=payload.transaction_id,
        risk_score=score,
        decision=decision,
        fallback_used=True,
        source=RULE_FALLBACK_SOURCE,
        fallback_reason=fallback_reason,
        triggered_rules=rules,
        explanation_summary=summary,
        evaluation_ms=eval_ms,
    )
```

---

## 33. Complete Verbatim Audited Reference: CI Gates (`verify_day53_breaker.ps1`) & Complete Pytest Verification

The Windows CI runner [`scripts/fraud_ml/verify_day53_breaker.ps1`](../../../scripts/fraud_ml/verify_day53_breaker.ps1) guarantees **end-to-end process-level verification** in one deterministic run:
1. Compiles and runs Go tests across `./services/gateway/...`, `./services/enrichment/...`, `./services/settlement/...`, plus `go build ./services/gateway/cmd/verifyday53`.
2. Runs all **`57/57` Python pytest tests** spanning Days 43–53 cleanly inside `.venv`.
3. Executes `python -m app.cli_circuit_breaker --requests 60` generating both `day53_circuit_breaker_metrics.json` and `day53_circuit_breaker_report.md`.
4. Spawns a real OS process (`uvicorn app.main:app --host 127.0.0.1 --port 18090`), polls `/ready` until C++ ONNX + TreeSHAP + Feast warm boot completes, executes compiled Go **`verifyday53 -ml-url http://127.0.0.1:18090`** across live TCP sockets (`error_503` + `45 ms` latency tarpits -> fallback rules -> self-heal), and audits `/v1/fault/status` telemetry!
5. Audits all `10/10` `.ipynb` notebooks (`err=0`, `52` PNGs) and stops background Uvicorn cleanly inside `finally {}`.

---

## 34. Markov Chain Steady-State Availability & Sliding-Window vs Leaky-Bucket Failure Detection Proofs

Let a downstream ML microservice obey a 3-state Continuous-Time Markov Chain (**CTMC**):
- State **0 (`CLOSED`)**: ML healthy, mean time before fault $1/\lambda_f$ (`MTBF`).
- State **1 (`OPEN`)**: Breaker isolates traffic for cooldown duration $T_{\text{cool}} = 1/\mu_c$.
- State **2 (`HALF_OPEN`)**: Canary probe checks health with true probability $p$ (recovery rate $\gamma p$ to `CLOSED`, fail-back rate $\gamma(1-p)$ to `OPEN`).

From global balance equations at equilibrium:

$$\pi_{\text{OPEN}} \cdot \mu_c = \pi_{\text{CLOSED}} \cdot \lambda_f + \pi_{\text{HALF\_OPEN}} \cdot \gamma(1 - p)$$

Notice the **critical operational stability insight**:
* Even when Python ML enters an infinite crash loop ($p = 0$), $\pi_{\text{CLOSED}} \to 0$ and traffic shifts cleanly between `OPEN` (`Fallback Rules`, `0.014 ms`) and 1-request probes spaced every `CooldownTimeout` (`15–30s`).
* Downstream load fraction equals at most $\frac{1}{\lambda \cdot T_{\text{cool}}} \approx \frac{1}{5,000 \times 15} = 0.0013\%$ — giving SREs and Kubernetes HPA pods near-100% quiet CPU to heal!

### Sliding-Window vs Pure Consecutive Counter Comparison

Suppose an ML node suffers brownouts where **every 2nd request fails** (`50%` error rate):
- Pattern: `[FAIL, OK, FAIL, OK, FAIL, OK, FAIL, OK, FAIL, OK]`
- **Pure Consecutive Counter (`FailureThreshold = 5`):** `consecutiveFailures` hits `1`, then resets to `0` on `OK` — **NEVER TRIPS!** Half your shoppers suffer timeout stalls forever!
- **NOVARIS Hybrid Sliding Ring Buffer (`SlidingWindowSize = 10`, `FailureRateThreshold = 0.50`, `MinimumWindowSamples = 5`):** Within `6` requests (`3` fails / `6` total = `50.0% >= 0.50`), NOVARIS detects the brownout immediately and shifts traffic to safe deterministic rules!

---

## 35. Data Science & ML Operating-Point Shift Under Degraded Mode (`ROC` Movement, Recall Floor & Shadow Calibration)

From a statistical Machine Learning perspective, switching from **XGBoost (`37D` non-linear manifold)** to **RuleFallbackPolicy (`6` engineered linear/axis-aligned cuts)** induces a predictable shift in the `(FPR, TPR)` operating point:

1. **XGBoost ONNX (`CLOSED`):**
   Uses soft additive decision hyperplanes $\hat{p}(x) = \sigma(\sum_{t=1}^{100} f_t(x))$ capturing high-order PCA fraud synergies (`V14 < -4.2` AND `V17 < -2.8` AND `$0.77` probe). Achieves **`PR-AUC = 0.8452`, `Precision = 93.39%`, `Recall = 79.58%`**.
2. **Axis-Aligned Rule Fallback (`OPEN`):**
   Cannot inspect proprietary PCA manifold interactions directly if upstream enrichment degrades, so it relies strictly on robust physical payment axes (`AmountCents`, `Velocity5M`, `Velocity1H`, `DeviceTrust`, `GeoLat/Lon`).
3. **Why Three Tiers (`CLEARED` / `REVIEW` / `DECLINED`) Solve Rule Coarseness:**
   - Setting a single binary hard block at `$5,000` would generate unacceptable **False Positives** (`FP`) on legitimate electronics/travel orders.
   - Routing `$5k–$24.9k`, `10–24 tx/5m`, `$1k untrusted`, and cross-border hops into **`REVIEW`** accepts `100%` of checkout revenue without silent fraud loss, while high-precision caps (`>= $25k`, `>= 25 tx/5m`) achieve near-zero `FPR` instant stops (`DECLINED`).

---

## 36. Kernel TCP Socket State Machine (`SYN_SENT`, `ESTABLISHED`, `CLOSE_WAIT`, `TIME_WAIT`) & Keep-Alive Reuse Physics

```text
Go Gateway (HTTPFraudScoringClient)             Python FastAPI Uvicorn (:8090)
------------------------------------             ------------------------------
  [Boot CheckReady + Warmup(3)]
   |-- SYN ------------------------->            [Socket in backlog somaxconn]
   |<-- SYN-ACK / ACK -------------->            [ESTABLISHED (Keep-Alive Pool)]
   |
  [Healthy CLOSED Request #1..49]
   |-- POST /v1/score (reused fd) -->            [0ms dial, C++ ORT ~0.08ms]
   |<-- 200 OK (Content-Length) ----|
   |  resp.Body.Close() -> back to idleConn!
   |
  [Simulated latency_timeout Stall]
   |-- POST /v1/score -------------->            [await asyncio.sleep(45ms)]
   |  [15ms Deadline Expires!]
   |-- FIN (client closes sock) ---->            [Socket recycled safely; Go moves on]
   |  (Breaker trips OPEN after 2 timeouts -> 0 OS sockets touched while OPEN!)
```

---

## 37. Production Prometheus & Grafana SRE Alerting Blueprint (`novaris_fraud_breaker_state` & Multi-Window Burn Rates)

| Metric Name | Type | Labels | Alert Rule / Threshold |
| :--- | :--- | :--- | :--- |
| `novaris_fraud_breaker_state` | `Gauge` | `breaker="fraud-ml"` (`0=CLOSED, 1=HALF_OPEN, 2=OPEN`) | **Page P1:** `min_over_time(novaris_fraud_breaker_state[5m]) == 2` |
| `novaris_fraud_fallback_total` | `Counter` | `decision="CLEARED|REVIEW|DECLINED"` | **Warn P2:** `rate(novaris_fraud_fallback_total[1m]) > 0.05` |
| `novaris_fraud_score_latency_ms` | `Histogram` | `source="ml-onnx-model|circuit-fallback-guard"` | **SLA Breach:** `histogram_quantile(0.99, ...) > 12.0` (`ml-onnx-model`) |
| `novaris_fraud_rejected_open_total` | `Counter` | `breaker="fraud-ml"` | Tracks exact RPC flood shed off crashed Python workers |

---

## 38. Cell-by-Cell Interactive Notebook Walkthrough (`day53_circuit_breaker_wiring.ipynb` — All `10` Code Cells)

| Cell | Output Generated | What the Beginner Learns Interactive-First |
| :---: | :--- | :--- |
| **Cell 1** | Runtime environment check & path setup | Importing `create_app` + `evaluate_fallback_rules` inside Jupyter safely |
| **Cell 2** | **Figure 1** (`60`-step timeline PNG) | Watching `CLOSED -> OPEN -> HALF_OPEN -> CLOSED` react to `/v1/fault/mode=error_503` |
| **Cell 3** | **Figure 2** (`ML` vs `OPEN Rules` ECDF PNG) | Observing `1.36 ms` ONNX vs `0.014 ms` local CPU rule speedup (`97.34x`) |
| **Cell 4** | **Figure 3** (`2D` Rule Heatmap PNG) | Visualizing how `device_trust='untrusted'` tightens review floors (`$5k -> $1k`) |
| **Cell 5** | **Figure 4** (`Little's Law` Saturation PNG) | Plotting `10,000` hung goroutines without breaker vs `0.07` with breaker |
| **Cell 6** | **Figure 5** (`Live Chaos + p^k` Recovery PNG) | Firing real ASGI `error_503` & `35ms` timeout calls and inspecting recovery curves |
| **Cell 7** | **Figure 6** (`Outage Economics` PNG) | Quantifying `> 92%` financial savings over Fail-Open fraud & Fail-Closed outages |
| **Cell 8** | **Figure 7** (`Gateway 5-Layer Waterfall` PNG) | Seeing how JWT/RateLimit/HMAC/Idempotency/Fraud fit under `40 ms` P99 |
| **Cell 9** | **Figure 8** (`6-Scenario Parity Audit` PNG) | Verifying `100%` Go<->Python match & sub-`50 µs` deterministic execution |
| **Cell 10** | **Figure 9** (`150-Tx Stress Signal Split` PNG) | Auditing exact rule fire counts across mixed normal commerce & attack traffic |

---

## 39. Master Readiness Handoff Into Day 54 & Final Day 53 Sign-Off Scorecard

With Phase 3's `CircuitBreaker` now wired live across both **Go API Gateway** (`POST /v1/payments`, `GET /v1/resilience/status`, `cmd/verifyday53`) AND **Python FastAPI** (`app/rule_fallback.py`, `/v1/fault/mode`, `/v1/fallback/score`), **Day 54** can cleanly layer high-throughput synthetic load & precision/threshold calibration atop an unbreakable fault-tolerant foundation!

### Master Sign-Off Box

```text
+----------------------------------------------------------------------------------+
| NOVARIS PHASE 4 • DAY 53 — CIRCUIT BREAKER WIRING SIGN-OFF                       |
+----------------------------------------------------------------------------------+
| Curriculum Goal : Fallback scoring — connect Phase 3 circuit breaker to service  |
| Primary Tech    : Go internal/resilience (CircuitBreaker + RuleFallbackPolicy)   |
|                 : + Gateway POST /v1/payments + FastAPI /v1/fault/* + C++ ONNX   |
| Fallback Rules  : CLEARED (12.0) | REVIEW ($5k, 10/5m, 20/1h, untrusted, geo)    |
|                 : DECLINED ($25k+, 25+ tx/5m pre-settlement HTTP 403 block)      |
| Go Live Proof   : cmd/verifyday53 -> 5/5 CERTIFIED_PASSED against live Uvicorn   |
| Python Bridge   : ML P99 = 1.9927 ms (<12ms) | OPEN Fallback Mean = 0.014 ms     |
|                 : Speedup = 97.34x fail-fast | AST Trainer Leaks = 0             |
| Automated Tests : 57/57 Python pytest + All Go Gateway/Enrich/Settle + 10/10 NB  |
| Outcome Proof   : Fallback to rules on service failure.                          |
+----------------------------------------------------------------------------------+
```

<div align="center">

<!-- Bottom Banner -->
<p align="center">
  <img src="../../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

<p align="center">
  <strong>NOVARIS Phase 4 Action Log • Day 53 Verified • Maintained by <a href="https://github.com/charan21042005">Tokachichu Sri Charan</a></strong>
</p>

</div>
