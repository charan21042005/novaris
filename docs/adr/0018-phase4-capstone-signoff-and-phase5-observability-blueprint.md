<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# 🏛️ ADR-0018: Phase 4 Capstone Sign-Off (`Fraud AI engine complete.`) & Weeks 9–10 Observability Blueprint

<p align="center">
  <img src="https://img.shields.io/badge/ADR-0018_(Accepted)-00E676?style=flat-square&logo=markdown&logoColor=white" alt="ADR-0018 Accepted" />
  <img src="https://img.shields.io/badge/Milestone-Day_56_of_84_(Phase_4_Capstone)-00E5FF?style=flat-square&logo=target&logoColor=white" alt="Day 56" />
  <img src="https://img.shields.io/badge/Phase-4_of_6:_Fraud_AI_Engine-00C853?style=flat-square&logo=python&logoColor=white" alt="Phase 4 Complete" />
  <img src="https://img.shields.io/badge/Python_%2B_Go_Gates-6%2F6_%2B_5%2F5_PASSED-00E676?style=flat-square&logo=checkbox&logoColor=white" alt="Gates Passed" />
  <img src="https://img.shields.io/badge/k6_HTTP_P99-9.5443_ms_(99.65%25_%E2%89%A4_12ms)-00C853?style=flat-square&logo=k6&logoColor=white" alt="k6 HTTP P99" />
  <img src="https://img.shields.io/badge/Go_TCP_P99-6.881_ms_(320_Checkouts_1.21ms_AI)-00ADD8?style=flat-square&logo=go&logoColor=white" alt="Go TCP P99" />
  <img src="https://img.shields.io/badge/Pytest_%2B_NBs-71%2F71_%2B_13%2F13_(109_PNGs)-7C4DFF?style=flat-square&logo=pytest&logoColor=white" alt="Tests and Notebooks" />
  <img src="https://img.shields.io/badge/Outcome-Fraud_AI_engine_complete.-00C853?style=flat-square&logo=checkmarx&logoColor=white" alt="Outcome" />
</p>

---

</div>

> **Date:** `2026-12-23` | **Status:** `Accepted`  
> **Phase / Milestone:** Phase 4 Capstone Review & Sign-Off (`Day 56: Fraud AI Engine Complete`)  
> **Milestone Target:** `Sub-12ms model inference latency under synthetic load.`  
> **Outcome Certified:** **`Fraud AI engine complete.`** (`PHASE_4_CAPSTONE_COMPLETED`)  
> **Authors:** NOVARIS Core & Fraud ML Engineering  

---

## 1. Context

Across **Weeks 7 & 8 (`Days 43–56`)**, NOVARIS engineered and hardened a complete, real-time polyglot **Fraud AI Engine (`services/fraud-ml`)** tightly integrated into Go's 5-layer payment perimeter (`services/gateway`) and Kafka streaming fabric (`services/enrichment`, `services/settlement`). Every data-science, schema-parity, numerical-export, explainability, stream-routing, fail-safe fallback, threshold-calibration, and tail-latency risk was empirically audited and verified before production sign-off.

This formal Phase 4 Capstone ADR seals all **five official Phase 4 Project Deliverables**, preserves the exact retrospective engineering answers required on Day 56, and freezes the Weeks 9–10 **Phase 5 (`Observability & Production Readiness`)** architecture contract.

---

## 2. Phase 4 Formal Capstone Deliverables Certified Complete (`Day 56`)

All five formal Phase 4 deliverables and the Sub-12ms Milestone Target are certified via [`services/fraud-ml/app/phase4_capstone.py`](../../services/fraud-ml/app/phase4_capstone.py), [`services/gateway/phase4_capstone_test.go`](../../services/gateway/phase4_capstone_test.go), [`services/gateway/cmd/phase4audit/main.go`](../../services/gateway/cmd/phase4audit/main.go), and live Grafana `k6 v1.8.3` re-execution:

1. **Pillar 1 — Trained XGBoost Fraud Model -> ONNX Export (`Days 44, 46, 47`):**
   - Deduplicated Kaggle `creditcard.csv` (`283,726` rows, `0.172%` severe class imbalance) -> trained `XGBClassifier` (`PR-AUC = 0.8452`, `ROC-AUC > 0.97`, evaluated properly beyond misleading `99.83%` majority accuracy) -> exported to compact `xgb_fraud_baseline_v1.onnx` (`115,993 B`) with **`max |p_ort - p_xgb| <= 3.58e-7`** and **`0` boundary flips** across `85,118` holdout rows.
2. **Pillar 2 — FastAPI Service + Synchronous TreeSHAP Explanations (`Days 43, 48, 50`):**
   - `_lifespan`-warmed `onnxruntime` + exact polynomial-time $O(TLD^2)$ **Lundberg TreeSHAP** (`app/shap_explainer.py`) attaches human-readable ranked risk attributions (`shap_additivity_error < 1e-4`) onto **every** live `POST /v1/score` & `POST /v1/explain` response (`TreeSHAP P99 ~ 1.38 ms`).
3. **Pillar 3 — Feast Canonical Feature Store (`Days 45, 51`):**
   - Unified Feast offline Parquet historical joins (`get_historical_features`) and SQLite online lookups (`get_online_features`) behind canonical `novaris_fraud_v1` + immutable `schema_sha256` contract (`max_skew_37d_train_vs_serve == 0.0`, point-in-time AS-OF anti-leakage verified).
4. **Pillar 4 — Live Kafka Pipeline + Circuit Breaker Fallback + Calibrated Bands (`Days 52, 53, 54`):**
   - Deterministic `Murmur2` routing (`novaris.tx.enriched -> fraud_cleared / fraud_reviews / tx.declined`), Go Martin Fowler `CircuitBreaker` (`CLOSED <-> OPEN <-> HALF_OPEN`) backed by `/v1/fault/mode` simulation & deterministic rule fallback (`0` dropped payments under simulated outage), and calibrated **`0-30 CLEARED / 30-70 REVIEW / 70-100 DECLINED`** score bands (`std = 0.0` across 120 concurrent anchors).
5. **Pillar 5 & Milestone Target — Sub-12ms P99 Inference Latency Verified Under Load (`Days 55, 56`):**
   - Static AST isolation (`0` leaked training imports across all 6 serving files), Pure ASGI middleware, CPython `gc.freeze()`, Rust `.model_dump_json()`, `WindowsSelectorEventLoopPolicy()`, and Windows `AboveNormal` runner scheduling hold **live Grafana `k6` HTTP `P99 < 12.0 ms`** and **Go cross-process Keep-Alive TCP `P99 < 12.0 ms`** (`0` HTTP 5xx, `0` data races).

---

## 3. Day 56 Retrospective Synthesis (`From Memory`, `Explain`, `Do`)

* **From Memory — What a SHAP Value Represents for One Prediction:**  
  For one transaction $x$, a SHAP value $\phi_j$ is the exact game-theoretic marginal contribution of feature $j$ in log-odds units relative to the expected baseline $\phi_0 = E[f(X)]$:
  $$\phi_0 + \sum_{j=1}^{37} \phi_j(x) = z(x) \qquad \text{(raw model margin before } \sigma(z)\text{)}$$
  Positive $\phi_j$ (`e.g. V14 = -6.59 -> +3.12`) pushes fraud risk upward; negative $\phi_j$ lowers risk cleanly.
* **Explain — Trade-Off When Lowering the Fraud Approval Threshold:**  
  Lowering the `CLEARED` upper threshold (e.g., `30 -> 15`) shrinks the auto-approve band (`[0, 15)`), sending more borderline transactions into `REVIEW` or `DECLINED`. That **reduces False Negatives** (more fraud caught earlier), at the explicit operational cost of **higher analyst manual-review queue volume, higher False Positives, and increased legitimate cardholder friction ("insult rate" & cart abandonment)**.
* **Do — Re-Run Confirmation:**  
  Re-running the full Day 55 Grafana `k6` load pipeline (`run_day55_fraud_bench.ps1` via Day 56 runners) alongside `cmd/phase4audit`, `TestPhase4_CapstoneMasterCertification`, and `python -m app.cli_phase4_capstone` confirms **sub-12ms P99 strictly continues to hold**.

---

## 4. Decision: Weeks 9–10 (`Phase 5: Observability, Distributed Tracing & Production SRE`, Days 57–70) Blueprint

We formally mark **Phase 4 (`Fraud AI Engine`) COMPLETE (`PHASE_4_CAPSTONE_COMPLETED`)** and lock these integration boundaries for Phase 5:
1. Export Prometheus `/metrics` histograms with banking buckets `[0.25, 0.5, 1, 2, 4, 6, 8, 10, 12, 16, 25, 40] ms` across both Go Gateway and Python Fraud-ML (`zero coarse P99 linear-interpolation false alarms`).
2. Wire W3C `traceparent` / `X-Request-ID` OpenTelemetry distributed spans linking `Gateway -> Kafka Outbox -> Enricher -> Fraud-ML ONNX -> Settlement`.
3. Add SLO alerting (`Apdex T=6ms`, `P99 > 12ms`, `CircuitBreaker OPEN > 0`, `PSI feature drift > 0.25`).

---

## 5. Consequences & Non-Negotiable Verification Invariants

* **Positive Consequences:** Locks training-serving identity (`0.00e+00` Feast skew), synchronous game-theoretic explanations (`1.51e-14` TreeSHAP additivity), circuit-breaker payment continuity (`0.014 ms` OPEN rule fallback), calibrated `[0,30) / [30,70) / [70,100]` verdicts, and certified sub-12ms `P99` across Grafana `k6` (`9.5443 ms`), Go `cmd/phase4audit` (`6.881 ms`), and Python ASGI sweeps (`3.7388 ms`).
* **Trade-Offs Accepted:** Gateway checkouts without external enriched Kafka snapshots use calibrated behavioral feature projections (`PR-AUC = 0.845239`), and automated Windows baseline CI enforces `-NoNewWindow` + `AboveNormal` P-core scheduling to avoid hidden-console `EcoQoS` throttling.
* **Non-Negotiable CI Gate:** Every commit entering Phase 5 (`Days 57–70`) MUST keep all `71/71` Pytest cases, `6/6` `cli_phase4_capstone`, `5/5` `cmd/phase4audit`, `TestPhase4_CapstoneMasterCertification`, `13/13` zero-error notebooks (`109` PNGs), and live `k6 < 12ms` gates green via [`run_day56_phase4_capstone.ps1`](../../scripts/capstone/run_day56_phase4_capstone.ps1).

---

<div align="center">

<!-- Bottom Banner -->
<p align="center">
  <img src="../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

<p align="center">
  <strong>NOVARIS Architecture Decision Record • ADR-0018 (Phase 4 Capstone Sign-Off &amp; Weeks 9–10 Blueprint) • Maintained by <a href="https://github.com/charan21042005">Tokachichu Sri Charan</a></strong>
</p>

</div>
