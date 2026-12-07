# ADR-0016: Phase 3 Capstone Sign-Off & Weeks 7–8 Fraud AI Engine Architecture Blueprint

**Date:** 2026-12-07  
**Status:** Accepted  
**Phase / Milestone:** Phase 3 Capstone Review & Sign-Off (`Day 42: Concurrency Safety Complete`)  
**Milestone Target:** `Zero race conditions under a 10x concurrent load test.`  
**Authors:** NOVARIS Core Engineering  

---

## 1. Context

Across **Weeks 5 & 6 (Days 29–42)**, NOVARIS evolved from an event-driven streaming core (`Phase 2`) into a mathematically proven, concurrency-hardened distributed settlement engine (`Phase 3: Concurrency Safety`). Every subtle failure mode that breaks real payment systems in production—concurrent overdraft races, GC pauses expiring distributed locks mid-write, cascading timeouts across downstream fraud ML calls, mid-transaction container OOM crashes, shared global test pollution, and hidden CPU/heap allocation bottlenecks—was systematically attacked, profiled, documented, and locked under automated regression gates.

Before advancing cleanly into **Weeks 7–8 (Phase 4: Fraud AI Engine — Days 43–56)**, this formal Capstone Sign-Off Architecture Decision Record locks all **five official Phase 3 Project Deliverables**, captures retrospective lessons on chaos recovery and `go tool pprof`, and freezes the exact integration contracts uniting Go settlement services with the upcoming Python **FastAPI + XGBoost + ONNX Runtime + SHAP** fraud engine (`services/fraud-ml/`).

---

## 2. Phase 3 Formal Capstone Deliverables Certified Complete (`Day 42`)

All five formal project requirements and the Phase 3 Milestone Target are programmatically certified through [`services/gateway/phase3_capstone_test.go`](../../services/gateway/phase3_capstone_test.go), [`services/gateway/cmd/phase3audit/main.go`](../../services/gateway/cmd/phase3audit/main.go), [`loadtests/k6_phase3_capstone_10x.js`](../../loadtests/k6_phase3_capstone_10x.js), and full 3-module Go `-race` verification:

1. **Pillar 1 — Redlock & Optimistic Concurrency Control (`OCC`) Battle-Tested Against Real Edge Cases:**
   - **5-Node Redlock Majority Quorum (`services/gateway/internal/redis/redlock.go`):** Survives `floor(N/2)` simultaneous node crashes (`3/5` quorum holds safety), validates remaining lease validity minus drift (`validity = TTL - elapsed - drift`), rejects expired leases via Lua Compare-And-Delete atomic scripts, and issues strictly monotonic **Martin Kleppmann Fencing Tokens** (`>= highest_seen_fencing_token`).
   - **PostgreSQL MVCC OCC Full-Jitter Retries (`services/gateway/internal/occ/retry.go`):** Storage-layer `WHERE version = $expected` optimistic Compare-And-Swap + cryptographic Full-Jitter exponential backoff resolves `50+` concurrent hot-wallet version conflicts with `0` lost updates and strict double-entry conservation (`Debits == Credits`).
2. **Pillar 2 — Fraud-Scoring Circuit Breaker Shell Ready for Phase 4:**
   - **`ResilientFraudScorer` + 3-State FSM (`services/gateway/internal/resilience/`):** Implements `CLOSED -> OPEN -> HALF_OPEN -> CLOSED` guarding `FraudScoringClient` under a strict `< 15ms` inference timeout budget and AP degraded rule-based fallback (`EvaluateWithFallback`: low-velocity payments clear cleanly; amounts `>= $5,000` or 5-min velocity `>= 10 tx` hold in `REVIEW`) with **zero wasted downstream RPCs** while tripped `OPEN`.
3. **Pillar 3 — Documented, Deliberate Double-Spend Attacks Blocked (`0` Breaches):**
   - **Red-Team Suite (`services/gateway/internal/adversarial/simulator.go`):** `100` concurrent goroutines simultaneously attacking one `$100.00` wallet (`SimulateOverdraftRace`), asymmetric multi-recipient split spends (`SimulateAsymmetricSplitSpend`), stalled-lease zombie writes (`SimulateZombieFencingDoubleSpend`), and malformed negative/self transfers (`SimulateNegativeAndSelfTransferExploits`) are **deterministically blocked (`DoubleSpendFound = false`, `FinalBalanceCents >= 0`)**, not merely rate-limited.
4. **Pillar 4 — Chaos Engineering Proving Mid-Transaction Container Crash Recovery:**
   - **Netflix `principlesofchaos.org` Suite (`services/gateway/internal/chaos/injector.go`):** Injects mid-batch `OutboxRelay` kills before `MarkPublished`, mid-transaction `SettlementWorker` crashes, live `Redlock` majority node blackouts + restarts, and Kafka/FeatureStore partial outages—proving `ZeroDataLoss = true`, `ZeroDoubleSpends = true`, and mathematical conservation (`SteadyStateHeld = true`).
5. **Pillar 5 & Milestone Target — `100+` Concurrent Tests Passing Under `10x` Load With Zero Race Conditions:**
   - Verified **`D38-001`..`D38-100` (`cmd/verifytests`)** + **6-stage cross-phase regression (`cmd/verifyregression`)** + **64-bit WSL2 `-race` ThreadSanitizer across all 3 `go.work` workspace modules** (`services/gateway`, `services/settlement`, `services/enrichment`) + **10x concurrent Go/HTTP + live `k6_phase3_capstone_10x.js` throughput sweep (`0` 5xx, `0` data races)**.

---

## 3. Retrospective Findings Synthesized on Day 42

* **Chaos Experiment Proof ("Without Notes"):** Killing `OutboxRelay` immediately *after* Kafka message `#k` reaches the broker and *before* PostgreSQL marks the row `PUBLISHED` proves **at-least-once relay safety paired with idempotent settlement deduplication**: recovery worker pod #2 replays rows still marked `PENDING`, and `SettlementWorker`'s idempotent transaction journal + OCC version guard drops duplicate ledger mutations cleanly so **exact balance conservation holds without losing a cent**.
* **Profiling Surprise (`go tool pprof`, Day 39 / `ADR-0014`):** Intuitive guesses blamed JSON parsing or AES/HMAC math as the gateway's #1 bottleneck; actual CPU flame graphs proved **synchronous `log.Printf` stdout locking accounted for `63.17%` of Gateway cumulative CPU** (`2.83s / 4.48s`), while **Redlock per-node `context.WithDeadlineCause` timers drove `56.37%` of Settlement heap allocation space (`402.97 MB`)**—establishing data-driven evidence ahead of Phase 4.

---

## 4. Decision: Weeks 7–8 (`Phase 4: Fraud AI Engine`, Days 43–56) Architecture Contract

We formally mark **Phase 3 (`Concurrency Safety`) COMPLETE (`PHASE_3_CAPSTONE_COMPLETED`)** and adopt the following engineering blueprint for **Phase 4 (`Days 43–56`)**:

1. **Service Topology (`services/fraud-ml/` — FastAPI + ONNX Runtime + SHAP):**
   - **Days 43–44:** Scaffold Python FastAPI scoring microservice (`services/fraud-ml`) + run exploratory data analysis on Kaggle Credit Card Fraud (`< 1%` severe class imbalance $\implies$ optimize Precision/Recall & PR-AUC over misleading accuracy).
   - **Days 45–46:** Wire Feast-aligned Redis sliding-window velocity & geo-hop features into training/serving parity (`Phase 2 FeatureEnricher` contract) and train an **XGBoost** gradient-boosted baseline recording verified Precision, Recall, and ROC-AUC / PR-AUC.
   - **Days 47–49:** Serialize the trained model deterministically to **`.onnx`** (verifying numerical prediction parity between XGBoost and ONNX Runtime), serve predictions inside FastAPI cleanly under the **`< 12ms` Milestone Inference Latency SLA**, and generate per-prediction **TreeSHAP** feature explanations for human compliance triage.
2. **Connecting Phase 3's Circuit Breaker Shell (`Day 50`) & Asynchronous Event Spine (`Days 51–55`):**
   - Connect `services/gateway/internal/resilience.ResilientFraudScorer` directly over HTTP/gRPC to the live `services/fraud-ml` `/score` endpoint so ML crashes, cold starts, or tail-latency spikes (`> 15ms`) fail open/review safely (`EvaluateWithFallback`) with zero payment outage.
   - Persist explainable SHAP vectors into audit storage, integrate Kafka `novaris.tx.enriched` -> scoring -> `fraud_cleared` / `fraud_reviews` / `tx.declined`, and close Phase 4 (`Day 56`) certifying **`Sub-12ms model inference latency under synthetic load`**.

---

## 5. Consequences & Compliance Gates

* **Zero Unverified Transition Into ML:** Phase 4 begins ONLY atop certified `PHASE_3_CAPSTONE_COMPLETED` (`phase3audit` + `verifyregression` + `-race`).
* **Immutability:** This ADR captures the historical Phase 3 sign-off boundary permanently alongside [`ADR-002`](../ADR-002-concurrency-design-decisions.md) and [`ADR-0015`](./0015-concurrency-design-decisions-adr002.md).
