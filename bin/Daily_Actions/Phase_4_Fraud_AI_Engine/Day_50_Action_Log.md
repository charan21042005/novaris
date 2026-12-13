<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# 🎓 NOVARIS • Engineering Action Log — DAY 50
## Exact Game-Theoretic SHAP Explainability (`Every score has explainable factors.`)
### Zero-Training-Import Lundberg Polynomial TreeSHAP (`O(T·L·D²)`) Inside Pre-Warmed FastAPI `POST /v1/score` & `POST /v1/explain`: Verifying `<= 2.75e-6` Parity vs Official `shap.TreeExplainer` + `xgb pred_contribs`, `1.78e-14` Efficiency Axiom, IEEE-754 `float32` Split Alignment, `0.453 ms` Server Mean (`0.949 ms` P99 < `12 ms` SLA), `42/42` Pytest, & `7/7` Executed Notebooks (`20` PNG Plots)

<p align="center">
  <img src="https://img.shields.io/badge/Milestone-Day_50_of_84_(SHAP_Explainability)-00E5FF?style=flat-square&logo=target&logoColor=white" alt="Day 50" />
  <img src="https://img.shields.io/badge/Phase-4_of_6:_Fraud_AI_Engine-7C4DFF?style=flat-square&logo=python&logoColor=white" alt="Phase 4" />
  <img src="https://img.shields.io/badge/Level-Zero_to_Principal_(Beginner_Friendly)-FFA000?style=flat-square&logo=academia&logoColor=white" alt="Level" />
  <img src="https://img.shields.io/badge/Algorithm-Lundberg_TreeSHAP_O(T%C2%B7L%C2%B7D%C2%B2)-00C853?style=flat-square&logo=mathworks&logoColor=white" alt="TreeSHAP" />
  <img src="https://img.shields.io/badge/Parity_vs_shap_TreeExplainer-2.75e--06_(%3C%3D_1e--5)-00E676?style=flat-square&logo=checkmarx&logoColor=white" alt="Parity" />
  <img src="https://img.shields.io/badge/Additivity_Error-1.78e--14_(Machine_Epsilon)-00C853?style=flat-square&logo=calculator&logoColor=white" alt="Additivity" />
  <img src="https://img.shields.io/badge/AST_Runtime_Leaks-0_(Zero_shap%2Fxgboost_In_Serving)-00E676?style=flat-square&logo=python&logoColor=white" alt="Zero AST Leaks" />
  <img src="https://img.shields.io/badge/Server_E2E_P99_(ORT%2BSHAP)-0.9486_ms_(%3C12ms_SLA)-00C853?style=flat-square&logo=speedtest&logoColor=white" alt="Server P99" />
  <img src="https://img.shields.io/badge/Pytest_Suite-42%2F42_PASSED_(Days_43--50)-00E676?style=flat-square&logo=pytest&logoColor=white" alt="Pytest 42/42" />
  <img src="https://img.shields.io/badge/Notebooks-7%2F7_Clean_(20_PNG_Charts)-FF6D00?style=flat-square&logo=jupyter&logoColor=white" alt="Notebooks 7/7" />
  <img src="https://img.shields.io/badge/Outcome-Every_score_has_explainable_factors.-00C853?style=flat-square&logo=shield&logoColor=white" alt="Outcome" />
</p>

---

</div>

> **Curriculum Specification Reference:** `NOVARIS — 84-Day Master Curriculum (Phase 4: Fraud AI Engine, Week 8, Day 50)`  
> **Topic:** `SHAP Explainability` (`Feature attribution` — *Make every score defensible, not just a number.*)  
> **Curriculum Labs Executed:**  
> * **R1 (`SHAP Documentation`):** Installed `shap==0.49.1` (`+ numba 0.68.1`, `llvmlite 0.50.0`, `slicer 0.0.8`) and studied Lundberg & Lee (*NeurIPS 2017*) + Lundberg et al. (*Nature Machine Intelligence 2020*) Exact `TreePathDependent` SHAP.  
> * **L2 (`Compute SHAP values for every prediction the service makes`):** Built zero-training-import runtime engine [`app/shap_explainer.py`](../../../services/fraud-ml/app/shap_explainer.py), pre-warmed inside FastAPI `_lifespan`, and wired synchronously into `POST /v1/score` (`day43-stub` & `onnx-runtime`) AND dedicated `POST /v1/explain`!  
> * **L3 (`Verify: confirm every score ships with its explainable feature factors`):** Proved `<= 2.75e-06` exact mathematical agreement across `500` holdout transactions (`142` frauds) against BOTH `shap.TreeExplainer` AND `xgb.Booster.predict(pred_contribs=True)`, confirmed `100%` of live HTTP responses emit populated `explanation_factors` + `explanation_summary`, and maintained **`100.00%`** compliance under NOVARIS's **`< 12.0 ms`** E2E SLA (`Server P99 = 0.9486 ms`)!  
> **Outcome Certified:** **`Every score has explainable factors.`** (`DAY_50_SHAP_EXPLAINABILITY_VERIFIED`)

---

## 📑 Master Table of Contents

1. [Preface & Executive Overview: Why a "98.94% Fraud Score" Without Reasons Is Legally & Operationally Unusable](#1-preface--executive-overview-why-a-9894-fraud-score-without-reasons-is-legally--operationally-unusable)
   - [1.2 What Day 50 Builds, Debugs, Proves & Delivers End-to-End](#12-what-day-50-builds-debugs-proves--delivers-end-to-end)
2. [From-Scratch Story Bridge (`Days 43 -> 50`): Adding X-Ray Vision to Our Sub-Millisecond Engine](#2-from-scratch-story-bridge-days-43---50-adding-x-ray-vision-to-our-sub-millisecond-engine)
3. [Absolute Beginner's Computer Science, Game Theory & FinTech XAI Lexicon (`25` Terms)](#3-absolute-beginners-computer-science-game-theory--fintech-xai-lexicon-25-terms)
   - [3.1 Complete Day 50 Tech Stack Matrix (`11` Core & Verification Packages)](#31-complete-day-50-tech-stack-matrix-11-core--verification-packages)
   - [3.2 Complete Day 50 File, Module, Test, Script, Report & Notebook Inventory](#32-complete-day-50-file-module-test-script-report--notebook-inventory)
   - [3.3 End-to-End Runtime SHAP + C++ ORT Architecture Flowchart (Mermaid)](#33-end-to-end-runtime-shap--c-ort-architecture-flowchart-mermaid)
4. [First-Principles Game Theory, Combinatorics & Production Systems Math of Day 50](#4-first-principles-game-theory-combinatorics--production-systems-math-of-day-50)
   - [4.1 Cooperative Game Theory & Why Correlation / Gain Importance Fails Locally](#41-cooperative-game-theory--why-correlation--gain-importance-fails-locally)
   - [4.2 Lloyd Shapley's Four Uniqueness Axioms & Exact Coalition Formula (`1953`)](#42-lloyd-shapleys-four-uniqueness-axioms--exact-coalition-formula-1953)
   - [4.3 Step-by-Step Worked Paper Calculation: `2`-Feature Coalition Game by Hand](#43-step-by-step-worked-paper-calculation-2-feature-coalition-game-by-hand)
   - [4.4 Why Naive Shapley Explodes (`2^37 = 137.4 Billion`) & Scott Lundberg's `O(T·L·D²)` TreeSHAP Breakthrough](#44-why-naive-shapley-explodes-237--1374-billion--scott-lundbergs-otld-treeshap-breakthrough)
   - [4.5 The `TreePathDependent` Baseline Identity (`phi_0 = -7.85841`, NOT `-1.9933`!)](#45-the-treepathdependent-baseline-identity-phi_0---785841-not--19933)
   - [4.6 Log-Odds Attribution (`phi_j`) vs Additive Probability Point Allocation (`pp`)](#46-log-odds-attribution-phi_j-vs-additive-probability-point-allocation-pp)
   - [4.7 TreeSHAP (`Interventional` Background vs `TreePathDependent`) Tradeoffs in Real-Time Banking](#47-treeshap-interventional-background-vs-treepathdependent-tradeoffs-in-real-time-banking)
   - [4.8 Production Engineering Breakthrough 1: Why Recursive `@njit(cache=True)` Crashed Under AnyIO Worker Threads (`SEH 0xC0000005`) & How Iterative DFS Fixed It cleanly](#48-production-engineering-breakthrough-1-why-recursive-njitcachetrue-crashed-under-anyio-worker-threads-seh-0xc0000005--how-iterative-dfs-fixed-it-cleanly)
   - [4.9 Production Engineering Breakthrough 2: The `$0.77` IEEE-754 `float32` vs `float64` Boundary Discovery (`0.361` -> `2.75e-6`!)](#49-production-engineering-breakthrough-2-the-077-ieee-754-float32-vs-float64-boundary-discovery-0361---275e-6)
   - [4.10 Regulatory & Compliance Grounding (`GDPR Art. 22`, `ECOA/Reg B`, `FCRA`, `PCI` & Fraud Ops Triage)](#410-regulatory--compliance-grounding-gdpr-art-22-ecoareg-b-fcra-pci--fraud-ops-triage)
   - [4.11 Zero-Training Serving Architecture: How `ast.parse()` Enforces Separation Between Runtime & `shap` Package](#411-zero-training-serving-architecture-how-astparse-enforces-separation-between-runtime--shap-package)
5. [Complete Line-by-Line Code Walkthrough: Every Day 50 File (`app`, `tests`, `scripts`, `cli_shap`, `notebook`)](#5-complete-line-by-line-code-walkthrough-every-day-50-file-app-tests-scripts-cli_shap-notebook)
   - [5.1 Version Bump & Configuration Contract (`app/__init__.py`, `app/config.py`, `requirements.txt`)](#51-version-bump-app__init__py-appconfigpy-requirementstxt)
   - [5.2 Pydantic Response Schemas (`app/schemas.py`): `ShapFeatureFactor`, `FraudScoreResponse`, `ShapExplainRequest/Response`](#52-pydantic-response-schemas-appschemaspy-shapfeaturefactor-fraudscoreresponse-shapexplainrequestresponse)
   - [5.3 Zero-Training RuntimeLundberg Engine (`app/shap_explainer.py#L1-L756`)](#53-zero-training-runtime-lundberg-engine-appshap_explainerpyl1-l756)
   - [5.4 Synchronous ONNX + SHAP Latency Wiring (`app/onnx_serving.py` & `app/main.py`)](#54-synchronous-onnx--shap-latency-wiring-apponnx_servingpy--appmainpy)
   - [5.5 Offline Reference Parity & Global Driver Certifier (`app/cli_shap.py`)](#55-offline-reference-parity--global-driver-certifier-appcli_shappy)
   - [5.6 Automated Regression Guard (`tests/test_day50_shap.py`) & Cross-Platform CI (`verify_day50_shap.{ps1,sh}`)](#56-automated-regression-guard-teststest_day50_shappy--cross-platform-ci-verify_day50_shapps1sh)
   - [5.7 Executed Interactive Day 50 Notebook (`day50_shap_explainability.ipynb`, `4` Multi-Panel Figures)](#57-executed-interactive-day-50-notebook-day50_shap_explainabilityipynb-4-multi-panel-figures)
6. [Real Observed Production Metrics, Global Drivers & Local Fraud Waterfalls](#6-real-observed-production-metrics-global-drivers--local-fraud-waterfalls)
7. [Hands-On Beginner-to-Principal Verification Labs (`Labs A–D`)](#7-hands-on-beginner-to-principal-verification-labs-labs-ad)
8. [Troubleshooting Runbook & Principal Interview Q&A Bank (`10` Real Questions)](#8-troubleshooting-runbook--principal-interview-qa-bank-10-real-questions)
9. [Deep Combinatorial Proof of TreeSHAP `EXTEND` & `UNWIND` Recurrence Relations](#9-deep-combinatorial-proof-of-treeshap-extend--unwind-recurrence-relations)
10. [Bit-Level IEEE-754 `1 + 8 + 23` Mantissa Proof of Our `$0.77` Boundary Alignment](#10-bit-level-ieee-754-1--8--23-mantissa-proof-of-our-077-boundary-alignment)
11. [Verbatim Production Kernel, CLI Certifier & Test Suite Code Reference](#11-verbatim-production-kernel-cli-certifier--test-suite-code-reference)
12. [Real JSON Payloads & Multi-Tier Fidelity Walkthrough (`Path 1`, `Path 2`, `Path 3`, `day43-stub`)](#12-real-json-payloads--multi-tier-fidelity-walkthrough-path-1-path-2-path-3-day43-stub)
13. [Week 8 Integration Contract: Wiring Day 50 SHAP Factors Into PostgreSQL `fraud_reviews` & Go Resilience](#13-week-8-integration-contract-wiring-day-50-shap-factors-into-postgresql-fraud_reviews--go-resilience)
14. [Cumulative Phase 4 Engineering Trajectory Matrix (`Day 43` -> `Day 50`) & Summary](#14-cumulative-phase-4-engineering-trajectory-matrix-day-43---day-50--final-sign-off)
15. [Complete Verbatim Code Walkthrough: Iterative Lundberg LLVM Engine (`app/shap_explainer.py#L170-L562`)](#15-complete-verbatim-code-walkthrough-iterative-lundberg-llvm-engine-appshap_explainerpyl170-l562)
16. [Complete Verbatim Code Walkthrough: 4-Stage Offline Reference Certifier (`app/cli_shap.py#L230-L495`)](#16-complete-verbatim-code-walkthrough-4-stage-offline-reference-certifier-appcli_shappyl230-l495)
17. [Complete Verbatim Code Walkthrough: Automated 5-Test Pytest Guard & Cross-Platform Verifiers (`test_day50_shap.py`, `verify_day50_shap.{ps1,sh}`)](#17-complete-verbatim-code-walkthrough-automated-5-test-pytest-guard--cross-platform-verifiers-test_day50_shappy-verify_day50_shapps1sh)
18. [Visual Anatomy of Executed Jupyter Notebook (`day50_shap_explainability.ipynb`, `4` Multi-Panel Figures)](#18-visual-anatomy-of-executed-jupyter-notebook-day50_shap_explainabilityipynb-4-multi-panel-figures)
19. [Alternative XAI Methods Compared: Exact `TreeSHAP` vs `KernelSHAP`, `LinearSHAP`, `LIME` & Permutation Importance](#19-alternative-xai-methods-compared-exact-treeshap-vs-kernelshap-linearshap-lime--permutation-importance)
20. [Complete Live Verification Transcript & 7-Step Beginner-to-Principal Oral Defense Blueprint](#20-complete-live-verification-transcript--7-step-beginner-to-principal-oral-defense-blueprint)
21. [Complete Verbatim Pytest Suite & Live CI Gate Script Reference (`test_day50_shap.py`, `verify_day50_shap.{ps1,sh}`)](#21-complete-verbatim-pytest-suite--live-ci-gate-script-reference-test_day50_shappy-verify_day50_shapps1sh)
22. [Complete Verbatim Offline Parity CLI Runner (`app/cli_shap.py#L230-L495`) & Pure-Python Fallback Kernel (`#L360-L435`)](#22-complete-verbatim-offline-parity-cli-runner-appcli_shappyl230-l495--pure-python-fallback-kernel-l360-l435)
23. [Executed Day 50 Interactive Notebook Cell-by-Cell Guide (`day50_shap_explainability.ipynb` Cells `1–12`)](#23-executed-day-50-interactive-notebook-cell-by-cell-guide-day50_shap_explainabilityipynb-cells-112)
24. [Day 50 Final Architectural Audit & Cumulative Ledger-to-AI Sign-Off](#24-day-50-final-architectural-audit--cumulative-ledger-to-ai-sign-off)
25. [Full Data Science Bridge (`Day 44 -> Day 46 -> Day 50`): How Second-Order XGBoost Gradients & Hessians Power Zero-Dataset TreeSHAP](#25-full-data-science-bridge-day-44---day-46---day-50-how-second-order-xgboost-gradients--hessians-power-zero-dataset-treeshap)
26. [Complete `3`-Player Permutation & Coalition Proof (`M = 3`: Proving Permutation Averaging Equals Subset Weighing Identically)](#26-complete-3-player-permutation--coalition-proof-m--3-proving-permutation-averaging-equals-subset-weighing-identically)
27. [Sigmoid Sensitivity Calculus & Why Probability Margins Compress Near `0%` and `100%`](#27-sigmoid-sensitivity-calculus--why-probability-margins-compress-near-0-and-100)
28. [FinTech Payment Fraud Domain Encyclopedia: Decoding PCA `V1..V28`, `$0.00` Carding Probes & Nocturnal Velocity Rings via SHAP](#28-fintech-payment-fraud-domain-encyclopedia-decoding-pca-v1v28-000-carding-probes--nocturnal-velocity-rings-via-shap)
29. [Deep Tech-Stack Anatomy From Scratch: How Every Library Works Under the Hood (`NumPy`, `Numba LLVM`, `ONNX Runtime`, `Pydantic v2 Rust`, `FastAPI ASGI`, `ast`, `shap`)](#29-deep-tech-stack-anatomy-from-scratch-how-every-library-works-under-the-hood-numpy-numba-llvm-onnx-runtime-pydantic-v2-rust-fastapi-asgi-ast-shap)
30. [Build-From-Scratch Beginner Sandbox: Understanding Exact SHAP in 40 Lines of Standalone Python](#30-build-from-scratch-beginner-sandbox-understanding-exact-shap-in-40-lines-of-standalone-python)
31. [Extended Production Observability, Adversarial XAI Manipulation Threats & Regulatory Audit Trails](#31-extended-production-observability-adversarial-xai-manipulation-threats--regulatory-audit-trails)
32. [Comprehensive Day 50 Master Summary & Phase 4 Capstone Trajectory](#32-comprehensive-day-50-master-summary--phase-4-capstone-trajectory)
33. [Systems Architecture Deep-Dive: Why Rectangular NumPy Cache Packing & LLVM Compilation Hit `~0.35 ms` Per Swipe](#33-systems-architecture-deep-dive-why-rectangular-numpy-cache-packing--llvm-compilation-hit-035-ms-per-swipe)
34. [Line-by-Line Execution Trace: Comparing `_predict_margin_numba` Against C++ ONNX `TreeEnsembleClassifier`](#34-line-by-line-execution-trace-comparing-_predict_margin_numba-against-c-onnx-treeensembleclassifier)
35. [FastAPI ASGI `_lifespan` State Machine, Mutex Contention Bounds (`_NUMBA_COMPILE_LOCK` vs `LatencyMetricsTracker`), & Kubernetes Readiness](#35-fastapi-asgi-_lifespan-state-machine-mutex-contention-bounds-_numba_compile_lock-vs-latencymetricstracker--kubernetes-readiness)
36. [ML Theory: Collinear Feature Splitting (`Amount`, `amount_log1p`, `amount_to_day44_median_ratio`) & Observational vs Causal Explanations](#36-ml-theory-collinear-feature-splitting-amount-amount_log1p-amount_to_day44_median_ratio--observational-vs-causal-explanations)
37. [Cohort Error Debugging With SHAP: Auditing False Positives, Missed Frauds & Model Drift](#37-cohort-error-debugging-with-shap-auditing-false-positives-missed-frauds--model-drift)
38. [Complete Verbatim Code Walkthrough: Synchronous ORT + SHAP Adapter (`app/onnx_serving.py#L350-L457`)](#38-complete-verbatim-code-walkthrough-synchronous-ort--shap-adapter-apponnx_servingpyl350-l457)
39. [Complete Verbatim Code Walkthrough: Markdown Banner Renderer & CLI Entrypoint (`app/cli_shap.py#L510-L805`)](#39-complete-verbatim-code-walkthrough-markdown-banner-renderer--cli-entrypoint-appcli_shappyl510-l805)
40. [Multi-Worker Production Deployment Sizing, `numba` Warmup Physics & Continuous SHAP Audit Checklist](#40-multi-worker-production-deployment-sizing-numba-warmup-physics--continuous-shap-audit-checklist)

---

## 1. Preface & Executive Overview: Why a "98.94% Fraud Score" Without Reasons Is Legally & Operationally Unusable

On **Day 48**, our FastAPI service crossed an extraordinary engineering milestone: pre-warmed C++ `onnxruntime` scored real payment vectors in **`0.06–0.34 ms`**, hitting `100%` compliance under our hard **`< 12.0 ms`** SLA. On **Day 49**, our 6-stage `cli_week7_audit` locked down mathematical parity (`0` decision flips across `85,118` holdout payments), AST zero-training isolation, and cross-phase readiness.

Yet imagine launching that exact Day 49 engine into a live European or US bank tomorrow morning, and blocking a customer's `$1,450` airline ticket at 2:00 AM.

Three stakeholders immediately knock on your door:
1. **The Fraud Operations Analyst (`PostgreSQL fraud_reviews` queue):** Sees `"risk_score = 87.4, decision = REVIEW"`. Without feature factors, the analyst must spend `4–8 minutes` manually hunting raw database columns (`V1..V28`, `Amount`, `velocity_5m`, `ip_latitude`) guessing *why* the model panicked.
2. **The Angry Cardholder & Dispute Team:** Asks why their legitimate transaction was declined. Under **US Equal Credit Opportunity Act (`ECOA / Regulation B`)** and **Fair Credit Reporting Act (`FCRA`)**, adverse automated financial actions require **specific principal reason codes**. Under **EU GDPR Article 22** (*Right to Explanation*), consumers subjected to sole automated profiling have the right to meaningful logic transparency.
3. **The ML Reliability & Model Risk Management (`MRM`) Auditor:** Asks: *"How do we prove your model declined because of `V14` anomaly and `5-minute velocity burst`, rather than silently hallucinating on timezone/currency drift?"*

> 💡 **Day 50 Mission (Directly From Curriculum):**  
> Transform `services/fraud-ml` from an opaque probability oracle (`risk_score = 98.94`) into a **mathematically defensible, regulatory-ready XAI scoring engine** where **every single prediction (`POST /v1/score` in both `day43-stub` & `onnx-runtime` modes, plus `POST /v1/explain`) ships synchronously with exact game-theoretic SHAP feature attributions — still finishing P99 under `1.5 ms` (`< 12.0 ms` SLA)!**

### 1.2 What Day 50 Builds, Debugs, Proves & Delivers End-to-End

| Deliverable Category | Exact File / Module Added or Updated | Verified Engineering Capability |
| :--- | :--- | :--- |
| **Core SHAP Engine** | [`services/fraud-ml/app/shap_explainer.py`](../../../services/fraud-ml/app/shap_explainer.py) | Zero-XGBoost, zero-`shap`-import exact **Lundberg TreePathDependent (`O(T·L·D²)`)** engine in non-recursive Numba LLVM (`~0.35 ms`) + identical pure-Python fallback + domain label translator + `day43-stub` exact explainer! |
| **API & Lifespan Wiring** | [`services/fraud-ml/app/schemas.py`](../../../services/fraud-ml/app/schemas.py), [`config.py`](../../../services/fraud-ml/app/config.py), [`onnx_serving.py`](../../../services/fraud-ml/app/onnx_serving.py), [`main.py`](../../../services/fraud-ml/app/main.py), [`__init__.py`](../../../services/fraud-ml/app/__init__.py) | Version **`0.2.2-day50`**, `ShapFeatureFactor` + `ShapExplainRequest/Response` contracts, `_lifespan` pre-warmup (`shap_loaded=True` in `/ready`), synchronous attribution + `X-Explain-Time-Ms` on **`POST /v1/score`**, AND deep 37-feature waterfall **`POST /v1/explain`**! |
| **Certification CLI & Reports** | [`services/fraud-ml/app/cli_shap.py`](../../../services/fraud-ml/app/cli_shap.py), [`day50_shap_metrics.json`](../../../services/fraud-ml/reports/day50_shap_metrics.json), [`day50_shap_report.md`](../../../services/fraud-ml/reports/day50_shap_report.md) | Automated `4`-stage verifier: `D50-AST-01` (`0` leaks), `D50-MATH-02` (`2.75e-6` vs `shap.TreeExplainer` & `xgb pred_contribs` across `500` rows / `142` frauds, `1.78e-14` additivity), `D50-GLOB-03` (Top 10 Mean `\|SHAP\|` vs Gain), `D50-HTTP-04` (`100%` explainable `< 12ms` SLA)! |
| **Pytest Suite & CI Gates** | [`tests/test_day50_shap.py`](../../../services/fraud-ml/tests/test_day50_shap.py), [`verify_day50_shap.ps1`](../../../scripts/fraud_ml/verify_day50_shap.ps1), [`verify_day50_shap.sh`](../../../scripts/fraud_ml/verify_day50_shap.sh) | **`42/42`** tests pass cleanly (`37` regression + `5` new Day 50 proofs); live Uvicorn TCP smoke test hits `/ready`, `/v1/score`, `/v1/explain` on port `18090`! |
| **Executed Research Notebook** | [`services/fraud-ml/notebooks/day50_shap_explainability.ipynb`](../../../services/fraud-ml/notebooks/day50_shap_explainability.ipynb) | **`13` executed cells, `0` errors, `4` multi-panel PNG plots**: Fraud `row541` vs Legit `row0` Waterfalls, Global Mean `\|SHAP\|` vs Split Gain, `18,500`-element Parity Scatter + Error Log Histogram, & Live `250`-req Latency ECDF! |
| **Runbook & Documentation** | [`Day_50_Action_Log.md`](Day_50_Action_Log.md), [`COMMANDS_RUNBOOK.md`](COMMANDS_RUNBOOK.md), & `8` synced README indexes | Complete textbook reference, runnable copy-paste PowerShell/Bash commands, & synchronized Phase 4 indexes! |

---

## 2. From-Scratch Story Bridge (`Days 43 -> 50`): Adding X-Ray Vision to Our Sub-Millisecond Engine

Look how cleanly every single Phase 4 day builds upon the previous day's engineering guarantee without throwing anything away:

```text
Day 43 (Contract)   : FastAPI /v1/score stub + Pydantic v2 fail-closed validation
   │
Day 44 (Reality)    : Profiled 284,807 swipes (0.1727% skew) -> PR-AUC beats Accuracy Paradox
   │
Day 45 (Parity)     : Deduplicated 283,726 rows + 37D Feast contract (schema_sha256=e4daf486...)
   │
Day 46 (Brain)      : Trained 100-tree XGBClassifier (PR-AUC 0.8452, Precision 0.9339, FP=8)
   │
Day 47 (Portability): Exported float32 ONNX graph (115,993 B) -> max_diff <= 3.58e-7 vs XGBoost
   │
Day 48 (Speed)      : Pre-warmed C++ ORT inside _lifespan -> 0.34 ms P99 (< 12 ms SLA)
   │
Day 49 (Stability)  : 6-stage Week 7 Audit -> 0 flips across 0.50/0.70/0.90 + Zero-Training AST
   │
Day 50 (TRANSPARENCY): Every single prediction now explains WHY via exact Lundberg TreeSHAP
                       while KEEPING AST isolation clean AND P99 under 1.5 ms (< 12 ms SLA)!
```

Notice the **seemingly impossible engineering paradox** we solved on Day 50:
- On Day 49, `W7-AUD-01` explicitly forbade importing `xgboost`, `pandas`, `sklearn`, `scipy`, OR `shap` inside live serving files (`main.py`, `onnx_serving.py`), because `shap.TreeExplainer` pulls in heavy C++/scikit-learn/pandas dependency graphs and slow startup overhead!
- Yet on Day 50, the curriculum says: **"Compute SHAP values for every prediction the service makes."**
- How can you emit **100% mathematically exact Lundberg `TreeExplainer` SHAP values** inside a production FastAPI microservice **without importing `shap` or `xgboost`** at runtime?
- **Answer:** Our `100` boosted decision trees already sit cleanly serialized as plain UTF-8 text in `models/xgb_fraud_baseline_v1.json` (`254 KB`)! By writing **pure Lundberg & Lee `Algorithm 1` (`TreePathDependent` SHAP)** cleanly inside [`app/shap_explainer.py`](../../../services/fraud-ml/app/shap_explainer.py) using only Python stdlib (`json`, `math`) + `numpy` + optional LLVM `@njit` (`numba`), our serving binary imports **`0`** training libraries, proves **`2.75e-6`** equality against `shap.TreeExplainer`, and runs in **`~0.35 milliseconds`** per payment!

---

## 3. Absolute Beginner's Computer Science, Game Theory & FinTech XAI Lexicon (`25` Terms)

Even if you have never taken a Cooperative Game Theory or Explainable AI course, read these 25 foundational definitions once and every equation in Section 4 and line of code in Section 5 will click immediately:

| # | Term | Clear Beginner Definition in NOVARIS Fraud AI |
| :-: | :--- | :--- |
| 1 | **Black-Box Model** | A predictive model (like 100 boosted trees or a neural net) that takes 37 numbers in and outputs `"98.94% risk"` without telling humans which features drove that decision. |
| 2 | **Explainable AI (`XAI`)** | Algorithms that attach mathematically grounded, human-readable causal/associative reasons (`+46.7 pp from V14`) alongside model predictions. |
| 3 | **Local vs Global Explanation** | **Global** tells auditors what the model values overall across 10,000 swipes (`"V14 is #1 overall"`). **Local** tells an analyst why **this single transaction** `#tx-991` got declined (`"V14=-4.29 drove +46.7 pp"`). Day 50 provides BOTH! |
| 4 | **Cooperative Game** | A mathematical model where $M$ players (`features`) collaborate in teams (`coalitions` $S$) to win a payout (`model prediction` $v(S)$). |
| 5 | **Player (`Feature`)** | One of the $M = 37$ numeric columns in `KAGGLE_MODEL_FEATURE_ORDER` (`Time`, `Amount`, `amount_log1p`, `V1..V28`, `is_night_window`, etc.). |
| 6 | **Coalition ($S \subseteq F$)** | Any subset of features whose values are "present/known" for this transaction while all remaining features $F \setminus S$ are averaged out using background distribution probabilities. |
| 7 | **Marginal Contribution** | How much adding player $j$ changes the coalition's predicted risk score: $v(S \cup \{j\}) - v(S)$. |
| 8 | **Shapley Value ($\phi_j$)** | Named after Nobel laureate **Lloyd Shapley (1953)**. The weighted average of player $j$'s marginal contribution across **every possible ordering** in which players could join the game. |
| 9 | **Base Value / Expected Margin ($\phi_0$)** | The model's average raw prediction across the training dataset **before** seeing any features of the current payment (`-7.85841` log-odds = `0.0386%` prior risk). |
| 10 | **Efficiency (Local Accuracy) Axiom** | The golden conservation law of SHAP: **base value + sum of all 37 SHAP values equals this exact transaction's raw prediction margin** ($\phi_0 + \sum \phi_j = f(x)$). |
| 11 | **Missingness Axiom** | Any feature absent or masked out contributes strictly `0.0` attribution. |
| 12 | **Symmetry Axiom** | If two different features always add identical marginal value across all subsets, they receive identical SHAP credit ($\phi_i = \phi_k$). |
| 13 | **Dummy (Null Player) Axiom** | A feature that never changes any split branch or prediction (`v(S \cup \{j\}) = v(S)`) receives exact attribution $\phi_j = 0.0$. Notice `hour_sin` vs unused probes! |
| 14 | **Log-Odds (Margin Space)** | The raw additive real number $z \in (-\infty, +\infty)$ summed across XGBoost tree leaves BEFORE applying logistic sigmoid $\sigma(z) = 1/(1+e^{-z})$. SHAP is strictly exact & additive in **log-odds space**! |
| 15 | **TreeSHAP (`Algorithm 1`)** | Scott Lundberg's (*Nature MI 2020*) polynomial-time dynamic programming algorithm that evaluates exact Shapley values across decision trees in $O(T \cdot L \cdot D^2)$ instead of exponential $O(T \cdot L \cdot 2^M)$! |
| 16 | **`TreePathDependent` Perturbation** | Lundberg's fast zero-background variant where unknown features follow BOTH child branches weighted cleanly by training sample Hessian fractions (`sum_hessian[child] / sum_hessian[parent]`). |
| 17 | **`pred_contribs=True`** | XGBoost's native C++ inference flag that outputs the exact `TreePathDependent` Shapley vector `(M + 1)` where column `M` is expected base margin $\phi_0$. |
| 18 | **Root-to-Leaf Weight (`EXTEND` & `UNWIND`)** | The two combinatorial polynomial steps updating dynamic subset-size weights $m_w[0..d]$ cleanly as TreeSHAP walks down (`EXTEND`) and backtracks or resolves duplicate features (`UNWIND`). |
| 19 | **Probability Point Delta (`pp`)** | Intuitive non-linear projection scaling log-odds credits cleanly into `[baseline_risk_pct -> final_risk_score]` percentage points so non-math analysts read `+46.72 pp` instead of `+5.856 logit`! |
| 20 | **Mean `|SHAP|` Global Importance** | Average absolute Shapley magnitude $\frac{1}{N}\sum_{i=1}^N |\phi_j(x^{(i)})|$ — a consistent, axiomatic alternative to heuristic XGBoost split counts or impurity gain. |
| 21 | **Static AST Isolation (`ast.parse`)** | Parsing Python source files into an Abstract Syntax Tree (without executing them) to guarantee zero forbidden imports (`xgboost`, `shap`, `pandas`, `sklearn`) exist in production HTTP code. |
| 22 | **IEEE-754 `float32` vs `float64` ULP** | Single-precision (`24`-bit mantissa) vs double-precision (`53`-bit mantissa) binary floating point. Comparing `float32(0.77)` (`0.769999981`) against `float64(0.77)` flips `<` tree branches! |
| 23 | **LLVM JIT (`numba @njit`)** | Compiling pure-Python/NumPy loops ahead-of-inference into native x86-64 machine instructions (`~1,000x` speedup, `0.35 ms` vs Python bytecode's `~25 ms`). |
| 24 | **SEH Access Violation (`0xC0000005`)** | Windows OS native memory fault caused when recursive LLVM-cached JIT code runs inside a small-stack worker thread (`anyio.from_thread`); solved completely by our non-recursive iterative DFS stack! |
| 25 | **Adverse Action Notice (`ECOA/GDPR`)** | Regulatory disclosure explaining specific principal automated factors (`top_factors`) behind a declined or manually reviewed consumer payment. |

### 3.1 Complete Day 50 Tech Stack Matrix (`11` Core & Verification Packages)

| Package / Module | Version | Where Used (Serving vs Offline) | Exact Role in Day 50 |
| :--- | :---: | :--- | :--- |
| **`FastAPI` + `Uvicorn`** | `0.115+` | **Live Serving (`main.py`)** | Asynchronous ASGI microservice serving `POST /v1/score` (`top_k=5` explanations) & `POST /v1/explain` (`37/37` waterfall) |
| **`onnxruntime` (`C++`)** | `1.23.2` | **Live Serving (`onnx_serving.py`)** | Primary sub-millisecond score probability computation (`0.06–0.18 ms`) |
| **`NumPy`** | `2.x` | **Live Serving (`shap_explainer.py`)** | Packed contiguous `int32`/`float32`/`float64` tree arrays & percentile histograms |
| **`Numba` + `llvmlite`** | `0.68.1` / `0.50.0` | **Live Serving (`shap_explainer.py`)** | Compiles non-recursive iterative Lundberg DFS (`_explain_numba_batch`) to native CPU instructions (`~0.35 ms`) with pure-Python portability fallback |
| **`Pydantic v2` (`pydantic`)** | `2.x` | **Live Serving (`schemas.py`)** | Enforces fail-closed input bounds (`gt=0`, finite check) and validates `ShapFeatureFactor` + `ShapExplainResponse` serialization |
| **`shap`** | `0.49.1` | **Offline Certifier ONLY (`cli_shap.py`, tests, notebook)** | Official Lundberg `shap.TreeExplainer` mathematical ground-truth oracle (`<= 2.75e-6` parity check!) |
| **`xgboost`** | `3.x` | **Offline Certifier ONLY (`cli_shap.py`, tests, notebook)** | Native C++ `booster.predict(pred_contribs=True)` second independent oracle & Split Gain reference |
| **`scikit-learn` + `pandas`** | `1.x` / `2.x` | **Offline Certifier ONLY** | Exact deduplicated stratified holdout split (`seed=46`) reproducing Days 46–49 datasets |
| **`ast` (`stdlib`)** | Python `3.10` | **Offline Certifier + CI** | Proves ZERO `shap`/`xgboost`/`pandas`/`sklearn` symbols leak into serving files |
| **`Matplotlib` + `Seaborn`** | `3.x` | **Offline Notebook (`day50_shap_explainability.ipynb`)** | Renders 4 multi-panel visual proofs (`Waterfall`, `Global |SHAP| vs Gain`, `18.5k Parity Scatter`, `Latency ECDF`) |
| **`pytest` + `PowerShell/Bash`** | `8.4.2` | **CI Verification Gates** | Automates 42 unit/integration tests + live TCP Uvicorn smoke tests on port `18090` |

### 3.2 Complete Day 50 File, Module, Test, Script, Report & Notebook Inventory

| Artifact File Path | Role & Status | Key Contents / Verified Counts |
| :--- | :--- | :--- |
| `services/fraud-ml/requirements.txt` | **Updated** | Pins Day 50 offline verification dep `shap>=0.46.0,<1.0.0` cleanly |
| `services/fraud-ml/app/__init__.py` | **Updated** | Service version bumped to `"0.2.2-day50"` |
| `services/fraud-ml/app/config.py` | **Updated** | Added **Group H** SHAP runtime settings (`shap_enabled`, `shap_model_path`, `shap_top_k_factors=5`, `shap_warmup_iterations=3`) |
| `services/fraud-ml/app/schemas.py` | **Updated** | Added `ShapFeatureFactor`, `FraudScoreResponse` SHAP fields, `ShapExplainRequest`, `ShapExplainResponse`, `/ready.shap_loaded`, `/v1/explain` route |
| `services/fraud-ml/app/shap_explainer.py` | **NEW (`~756` lines)** | Zero-XGBoost/zero-`shap` pre-warmed Lundberg Engine, non-recursive iterative Numba kernel, `float32` split alignment, `FEATURE_HUMAN_LABELS`, gateway & stub explainers |
| `services/fraud-ml/app/onnx_serving.py` | **Updated** | Wired `shap_engine` synchronously inside `score_request_via_onnx()` (timing included in E2E SLA tracker!) |
| `services/fraud-ml/app/main.py` | **Updated** | `_lifespan` pre-warms `app.state.shap_engine`, `/v1/score` ships explanations + `X-Explain-Time-Ms`, new `POST /v1/explain` endpoint |
| `services/fraud-ml/app/cli_shap.py` | **NEW (`~798` lines)** | 4-stage Day 50 certification runner (`D50-AST-01 .. D50-HTTP-04`) exporting JSON + styled Markdown reports |
| `services/fraud-ml/tests/test_day50_shap.py` | **NEW (`5` tests)** | Proves AST isolation, Efficiency Axiom, `shap.TreeExplainer` + `xgb pred_contribs` parity, universal `/v1/score` & `/v1/explain` attribution, & `<12ms` SLA |
| `scripts/fraud_ml/verify_day50_shap.ps1` | **NEW (`CI Gate`)** | Runs `42/42` pytest + `cli_shap` + live Uvicorn TCP smoke test + notebook check -> `DAY_50_SHAP_EXPLAINABILITY_VERIFIED` |
| `scripts/fraud_ml/verify_day50_shap.sh` | **NEW (`CI Gate`)** | Exact cross-platform Linux/macOS/WSL2 mirror of Day 50 verifier |
| `services/fraud-ml/reports/day50_shap_metrics.json` | **Generated** | Complete telemetry JSON (`max_diff=2.75e-6`, `add_err=1.78e-14`, `server_e2e_p99=1.4315ms`) |
| `services/fraud-ml/reports/day50_shap_report.md` | **Generated** | Branded Markdown report with Top/Bottom SVG banners, shields.io badges & local Fraud/Legit waterfalls |
| `services/fraud-ml/notebooks/day50_shap_explainability.ipynb` | **NEW (`13` cells, `0` err)** | Executed Jupyter notebook with 4 multi-panel visualizations |

### 3.3 End-to-End Runtime SHAP + C++ ORT Architecture Flowchart (Mermaid)

```mermaid
flowchart TB
    subgraph Offline["OFFLINE TRAINING & CERTIFICATION ZONE (Heavy Deps Permitted)"]
        Train["Day 46 XGBoost Trainer\nxgb_fraud_baseline_v1.json\n(100 trees, 3,704 nodes)"]
        Ref["cli_shap.py + test_day50_shap.py\nOfficial shap 0.49.1 + xgb pred_contribs"]
        Train -->|"Sealed JSON Trees"| Boot
        Train -->|"Verification Reference"| Ref
    end

    subgraph Runtime["LIVE FASTAPI SERVING POD (AST-PROVEN: ZERO xgboost / shap / pandas IMPORTS)"]
        Boot["_lifespan Startup\n1. load_verified_onnx_session()\n2. load_verified_shap_engine()\n   -> float32 C thresholds\n   -> Pre-compile Numba DFS stack\n   -> Ready HTTP 200"]
        Req["Incoming HTTP Payment JSON\nPOST /v1/score  OR  POST /v1/explain"]
        Val["Pydantic v2 Validation\n(amount_cents > 0, finite floats)"]
        Feat["build_onnx_feature_tensor()\nContiguous float32[1, 37]\n(+ Day 45 Redis enrichment)"]
        ORT["C++ onnxruntime\n(~0.06 ms Mean)"]
        Shap["Iterative Numba TreeSHAP\nO(T·L·D²) (~0.35 ms Mean)\nAdditivity Err ~ 1e-14"]
        Fuse["Probability Delta Mapper\nbaseline=0.04% -> score=98.94%\nTop-K Human Analyst Factors"]
        Resp["HTTP 200 JSON + Headers:\nX-Inference-Time-Ms\nX-Explain-Time-Ms"]

        Boot -->|"app.state ready=True"| Req
        Req --> Val --> Feat
        Feat --> ORT --> Fuse
        Feat --> Shap --> Fuse
        Fuse --> Resp
    end

    Ref -->|"Certifies <= 2.75e-6 Drift\n& < 12ms Server P99 SLA"| Runtime
```

---

## 4. First-Principles Game Theory, Combinatorics & Production Systems Math of Day 50

### 4.1 Cooperative Game Theory & Why Correlation / Gain Importance Fails Locally

Before Lloyd Shapley (and later Scott Lundberg & Su-In Lee, *NeurIPS 2017*), ML engineers relied on three flawed heuristics to explain tree models:

1. **XGBoost Built-in Split Gain / Weight:** Tells you how often or how strongly feature $j$ split training nodes globally across the dataset.
   - **Fatal Flaw 1 (No Local Explanation):** Split Gain gives the **same static bar chart** for a `$1` coffee swipe and a `$4,000` stolen card burst! It cannot tell an analyst why **this payment** scored `98.94%`.
   - **Fatal Flaw 2 (Inconsistency — proven on our actual NOVARIS data today!):** Look at Day 50's measured comparison in `reports/day50_shap_report.md`: **`V4` contributes `12.14%` of total Mean `|SHAP|` impact (`#2` most influential feature overall!)**, yet XGBoost's Split Gain ranks `V4` near the bottom at just **`3.11%`** share! Why? Inconsistency: modifying a model so it relies *more* on a feature at deeper levels can paradoxically make Split Gain assign it *less* importance!
2. **Permutation Importance:** Randomly shuffles column $j$ across validation data and measures PR-AUC drop. Also purely **global**, breaks feature correlations (`Amount` vs `amount_log1p`!), and takes seconds to run.
3. **LIME (Local Surrogate):** Fits a noisy linear regression on random synthetic neighbors near $x$. Slow, non-deterministic across random seeds (`variance` problem), and frequently violates the **Efficiency Axiom** (sum of local weights doesn't match the tree prediction).

**SHAP** fixes **all** of these simultaneously by resting directly on **Cooperatively Fair Attribution Theory**, which proves there is **one and only one** attribution method satisfying fairness & local exactness simultaneously.

---

### 4.2 Lloyd Shapley's Four Uniqueness Axioms & Exact Coalition Formula (`1953`)

Consider an ensemble prediction $f$ evaluated at feature vector $x \in \mathbb{R}^M$ ($M = 37$). Let $F = \{1, 2, \dots, M\}$ be the full set of features. For any subset ("coalition") $S \subseteq F$, define the conditional expectation characteristic function:

$$v(S) = f_S(x) = \mathbb{E}\left[ f(X) \;\middle|\; X_S = x_S \right]$$

In words: $v(S)$ is what our fraud model predicts on average when **only** the features in team $S$ are locked to this transaction's actual numbers $x_S$, and all other features $F \setminus S$ remain unknown!
- Empty coalition ($S = \emptyset$): **nobody** has revealed their value yet, so $v(\emptyset) = \mathbb{E}[f(X)] = \phi_0$ (**global average log-odds baseline**, `-7.85841` in NOVARIS).
- Full coalition ($S = F$): **all 37 features** are revealed, so $v(F) = f(x)$ (**exact transaction raw log-odds**).

Now suppose we demand four commonsense properties from any attribution vector $(\phi_0, \phi_1, \dots, \phi_M)$:

1. **Axiom 1 — Efficiency (Local Accuracy):** Every cent of movement from baseline $\phi_0$ to final prediction $f(x)$ must be accounted for with zero leftover magic residual:
   $$\phi_0 + \sum_{j=1}^{M} \phi_j(x) = f(x) = v(F)$$
2. **Axiom 2 — Symmetry:** If two features $i$ and $k$ contribute identically to every coalition ($v(S \cup \{i\}) = v(S \cup \{k\}) \;\forall S \subseteq F \setminus \{i,k\}$), they MUST receive identical credit: $\phi_i = \phi_k$.
3. **Axiom 3 — Dummy (Null Player):** If adding feature $j$ changes no coalition anywhere ($v(S \cup \{j\}) = v(S) \;\forall S$), its attribution must be strictly zero: $\phi_j = 0$.
4. **Axiom 4 — Additivity (Linearity Across Ensembles):** Crucial for gradient boosting (`XGBClassifier` sums `100` trees: $f(x) = \text{init} + \sum_{t=1}^{100} f_t(x)$)! For any combined model $f_1 + f_2$:
   $$\phi_j(f_1 + f_2) = \phi_j(f_1) + \phi_j(f_2)$$
   **Why this powers Day 50:** Because of Additivity, computing exact Shapley values of a `100`-tree XGBoost booster equals computing exact Shapley values on **one tiny depth-5 tree at a time** and simply summing the `100` vectors!

**Shapley's Uniqueness Theorem (1953):** The **ONLY** formula satisfying Axioms 1–4 simultaneously is:

$$\phi_j(x) = \sum_{S \subseteq F \setminus \{j\}} \underbrace{\frac{|S|! \, (M - |S| - 1)!}{M!}}_{\text{Combinatorial Shapley Weight}} \Big[ f_{S \cup \{j\}}(x) - f_S(x) \Big]$$

Look at the intuition of that combinatorial fraction $\frac{|S|!(M - |S| - 1)!}{M!}$:
Imagine lining up all $M$ features in a random permutation order (`M!` total orderings). Player $j$ arrives right after team $S$ of size $|S|$ (`|S|!` internal orderings of players before $j$) and right before the remaining $M - |S| - 1$ players (`(M - |S| - 1)!` internal orderings after $j$). So $\frac{|S|!(M-|S|-1)!}{M!}$ is simply the **exact probability** that player $j$ meets team $S$ in a uniformly random arrival sequence!

---

### 4.3 Step-by-Step Worked Paper Calculation: `2`-Feature Coalition Game by Hand

Let's verify this formula on paper with a tiny $M = 2$ fraud tree (`V14` and `Amount`) so you see **100% concretely** how Day 50 avoids arbitrary heuristic numbers:

Suppose a single decision tree was trained on `1,000` swipes (`sum_hessian[root] = 1000`):
- **Root splits on `V14 < -2.0`:**
  - Left child (`V14 < -2.0`): `200` samples (`cover = 0.20`), splits on `Amount > $500`:
    - Leaf A (`V14 < -2, Amount <= 500`): `150` samples (`75%` of left subtree), leaf value = **`+1.0`**
    - Leaf B (`V14 < -2, Amount > 500`): `50` samples (`25%` of left subtree), leaf value = **`+5.0`**
  - Right child (`V14 >= -2.0`, Leaf C): `800` samples (`cover = 0.80`), leaf value = **`-1.0`**.

Now a suspicious swipe arrives with **`x = (V14 = -3.5, Amount = $800)`** (`Leaf B = +5.0`). Let's compute exact `TreePathDependent` coalition payouts $v(S)$:
1. **$v(\emptyset) = \phi_0$ (neither `V14` nor `Amount` revealed):**
   Follow training Hessian fractions down from root:
   $$v(\emptyset) = 0.20 \cdot \big(0.75 \cdot 1.0 + 0.25 \cdot 5.0\big) + 0.80 \cdot (-1.0) = 0.20(2.0) - 0.80 = \mathbf{-0.40}$$
2. **$v(\{V_{14}\})$ (ONLY `V14 = -3.5` known, `Amount` unknown):**
   Root takes Left branch deterministically (`-3.5 < -2.0`), then mixes over unknown `Amount` using child covers `0.75 / 0.25`:
   $$v(\{V_{14}\}) = 0.75(1.0) + 0.25(5.0) = \mathbf{+2.00}$$
3. **$v(\{\text{Amount}\})$ (ONLY `Amount = $800` known, `V14` unknown):**
   Root mixes `V14` cleanly (`0.20` left, `0.80` right); on Left subtree `Amount = $800` deterministically picks Leaf B (`+5.0`):
   $$v(\{\text{Amount}\}) = 0.20(5.0) + 0.80(-1.0) = 1.0 - 0.8 = \mathbf{+0.20}$$
4. **$v(\{V_{14}, \text{Amount}\}) = f(x) = \mathbf{+5.00}$** (Exact Leaf B!).

Now plug into Shapley's formula with $M = 2$ (weights $\frac{0!1!}{2!} = \frac{1}{2}$ for $|S|=0$, and $\frac{1!0!}{2!} = \frac{1}{2}$ for $|S|=1$):

$$\phi_{V14} = \frac{1}{2}\big[v(\{V_{14}\}) - v(\emptyset)\big] + \frac{1}{2}\big[v(\{V_{14}, \text{Amount}\}) - v(\{\text{Amount}\})\big] = \frac{1}{2}(2.00 - (-0.40)) + \frac{1}{2}(5.00 - 0.20) = 1.20 + 2.40 = \mathbf{+3.60}$$

$$\phi_{\text{Amount}} = \frac{1}{2}\big[v(\{\text{Amount}\}) - v(\emptyset)\big] + \frac{1}{2}\big[v(\{V_{14}, \text{Amount}\}) - v(\{V_{14}\})\big] = \frac{1}{2}(0.20 - (-0.40)) + \frac{1}{2}(5.00 - 2.00) = 0.30 + 1.50 = \mathbf{+1.80}$$

**Check Lloyd Shapley's Efficiency Axiom by hand:**
$$\phi_0 + \phi_{V14} + \phi_{\text{Amount}} = -0.40 + (+3.60) + (+1.80) = \mathbf{+5.00} = f(x) \quad \checkmark$$

That EXACT same math — scaled from `1` tiny tree to `100` trees and `37` features without approximation — is literally what our `app/shap_explainer.py` runs in `0.35 milliseconds`!

---

### 4.4 Why Naive Shapley Explodes (`2^37 = 137.4 Billion`) & Scott Lundberg's `O(T·L·D²)` TreeSHAP Breakthrough

Why couldn't we just loop over all subsets $S \subseteq F$ directly on our NOVARIS dataset?
With $M = 37$ features:
$$2^{37} = 137,438,953,472 \text{ coalitions PER TRANSACTION!}$$
Even evaluating one coalition per nanosecond across `100` trees would take **several minutes for a single card swipe** — completely violating NOVARIS's `12.0 ms` SLA!

Scott Lundberg's **Exact TreeSHAP (`Algorithm 1`, *Nature Machine Intelligence 2020*)** makes three structural insights:
1. Notice in our `2`-feature paper example: a root-to-leaf path in a depth-`D = 5` tree touches **at most $D \le 5$ distinct features**, NOT all `37`! Features never appearing on the path to leaf $l$ contribute `0.0` to that leaf's payout (by **Dummy Axiom**).
2. As we recurse DFS down from root to every leaf, every split splits the tree flow into two scalars:
   - `pz` (`zero_fraction`): Hessian proportion $r_{\text{child}} / r_{\text{parent}}$ flowing down this edge when feature $j$ is **missing** ($j \notin S$).
   - `po` (`one_fraction`): `1.0` if $x$ takes the `"hot"` child (`j \in S` matches $x$), or **`0.0`** if $x$ did NOT take this edge (`"cold"` child — only reachable via missing-feature averaging!).
3. Instead of tracking $2^d$ explicit subsets $S$, **TreeSHAP collapses all subsets of equal cardinality $|S| = k$ cleanly into a `1D` dynamic-programming polynomial vector `mw[0..d]`** tracking the exact weighted fraction of path subsets of size $k$ (`EXTEND` adds `(pz, po)` in `O(d)` time; `UNWIND` divides out one path feature at each leaf or duplicate-split ancestor in `O(d)` time!).

**Exact Asymptotic Complexity Reduction:**
- **Exponential Brute Force:** $O(T \cdot L \cdot 2^M) \approx 100 \times 19 \times 1.37 \times 10^{11} \approx \mathbf{2.6 \times 10^{14}}$ ops/tx!
- **Lundberg Polynomial TreeSHAP:** $O(T \cdot L \cdot D^2)$ where $T = 100$ trees, mean leaves $L \approx 19$, depth $D \le 5$:
  $$100 \times 19 \times 5^2 \approx \mathbf{47,500\text{ scalar operations per transaction!}}$$
  A **`5.4 BILLION ×`** algorithmic speedup — **exact to IEEE machine epsilon**, zero sampling noise, zero approximations!

---

### 4.5 The `TreePathDependent` Baseline Identity (`phi_0 = -7.85841`, NOT `-1.9933`!)

Here is a subtle mathematical bug that trips up almost every first-time XGBoost SHAP implementer (we caught and proved it cleanly while building `app/shap_explainer.py`!):

Look inside `models/xgb_fraud_baseline_v1.json`:
- `learner.learner_model_param.base_score` is stored around `0.1199` -> `init_margin = ln(p / (1-p)) = -1.9933...`.
- A naive programmer sets $\phi_0 = \text{init\_margin} = -1.9933$, runs TreeSHAP on `100` trees, checks $\phi_0 + \sum \phi_j$ vs `raw_margin(x)`... and gets an **Efficiency Error of `5.865`!!**

**Why?!** Look at `raw_margin(x)`:
$$\text{raw\_margin}(x) = \text{init\_margin} + \sum_{t=1}^{T} f_t(x)$$
Whereas each boosted tree $f_t(X)$ has **non-zero** Hessian-weighted expectation across the training set:
$$\mathbb{E}_{\text{tree}}[f_t(X)] = \text{subtree\_ev}(t, \text{root}=0) \neq 0$$
In our NOVARIS booster, the sum of all 100 trees' expected baseline values is:
$$\sum_{t=1}^{100} \text{subtree\_ev}(t, 0) = -5.86511\dots$$
Therefore, by Linearity of Expectation:
$$\phi_0 = v(\emptyset) = \mathbb{E}[f(X)] = \text{init\_margin} + \sum_{t=1}^{100} \text{subtree\_ev}(t, 0) = -1.9933 + (-5.86511) = \mathbf{-7.858410}$$
Wait — what is $\sigma(-7.858410)$ in fraud probability percent?!
$$\sigma(-7.858410) = \frac{1}{1 + e^{7.858410}} = 0.0003863 \approx \mathbf{0.0386\%}$$
Wait: compare `0.0386%` to our real dataset base rate after imbalanced downweighting/training calibration — it matches the **true training prior**, NOT the initialization dummy constant! And once we added `_subtree_ev(t, 0)` across all 100 trees in `load_verified_shap_engine()`, **`|base_margin - shap.TreeExplainer.expected_value|`** dropped from `5.865` directly to **`0.000000`** (`additivity_error = 1.78e-14`)!

---

### 4.6 Log-Odds Attribution (`phi_j`) vs Additive Probability Point Allocation (`pp`)

Think about usability for two completely different readers of `POST /v1/score`:
1. **ML Engineers & Unit Tests:** Need exact mathematical Shapley **log-odds values** `shap_log_odds` ($\phi_j$), because sigmoid $\sigma(\cdot)$ is non-linear — exact Shapley additivity holds **strictly in margin / log-odds space**:
   $$\phi_0 + \sum_{j=1}^{37} \phi_j = \text{raw\_margin}(x), \qquad \text{risk\_score} = 100 \cdot \sigma(\text{raw\_margin}(x))$$
2. **Fraud Analysts & Regulators (`fraud_reviews` UI):** A human analyst does NOT instinctively translate `+5.856 log-odds` on Fraud `row541` into percentage movement from `0.04%` baseline to `98.94%` risk!

In `app/shap_explainer.py`, we provide **BOTH** cleanly in every `ShapFeatureFactor`:
$$\Delta P_{\text{total}} = \text{risk\_score}(x) - \text{baseline\_risk\_pct}$$
$$\text{probability\_delta\_pct}_j = \Delta P_{\text{total}} \cdot \frac{\phi_j}{\sum_{k=1}^{37} \phi_k}$$

Notice the gorgeous exact identity this linear projection satisfies:
- Sign preservation: whenever total risk moved upward ($\text{score} > \text{baseline}$), every risk-increasing feature ($\phi_j > 0$) receives `+ pp` and every risk-decreasing feature ($\phi_j < 0$) receives `- pp`!
- Exact visual waterfall balance:
  $$\text{baseline\_risk\_pct} + \sum_{j=1}^{37} \text{probability\_delta\_pct}_j = \text{risk\_score}(x)$$
  On our canonical real fraud `row541`:
  `baseline = 0.04%` -> `V14 (+46.72 pp)` + `V17 (+14.16 pp)` + `V10 (+11.44 pp)` + `V4 (+9.54 pp)` + `V12 (+4.68 pp)` + ... = **`98.94% DECLINED`**! Any fraud investigator understands that sentence in **1.5 seconds flat**!

---

### 4.7 TreeSHAP (`Interventional` Background vs `TreePathDependent`) Tradeoffs in Real-Time Banking

| Dimension | `TreePathDependent` (NOVARIS Choice) | `Interventional` (`feature_perturbation="interventional"`) |
| :--- | :--- | :--- |
| **Background Dataset Needed at Runtime?** | **NO (`0` bytes!)** — uses Hessian node weights already stored inside `xgb_fraud_baseline_v1.json` | Requires shipping `N_bg` (`~100–500`) sample reference rows inside serving container (`N_bg × T` multiplier!) |
| **Time Complexity Per Request** | **$O(T \cdot L \cdot D^2)$ (~`0.35 ms`)** | $O(N_{\text{bg}} \cdot T \cdot D)$ (`~5–35 ms`, easily breaks `< 12 ms` SLA!) |
| **Exactness vs XGBoost `pred_contribs=True`?** | **YES (`2.75e-6` exact match)** | Different conditional distribution (causal/marginal intervention rather than observational path distribution) |
| **Causal Interpretation Caveat** | Respects training manifold correlations (e.g. shares credit slightly between correlated `Amount` & `amount_log1p`) | Breaks correlated pairs artificially (`Amount=$0` combined with `amount_log1p=8.0`!) |

Because NOVARIS enforces **`< 12.0 ms` P99 HTTP SLA** AND AST zero-dataset runtime isolation, `TreePathDependent` is unequivocally the gold-standard production choice!

---

### 4.8 Production Engineering Breakthrough 1: Why Recursive `@njit(cache=True)` Crashed Under AnyIO Worker Threads (`SEH 0xC0000005`) & How Iterative DFS Fixed It Cleanly

When we ran our very first standalone Python script on the main thread, `_walk_lundberg_numba` (`@_numba_njit(cache=True)`) passed `0` errors in `2.0 ms`.
The moment we ran `pytest` (`TestClient(app)`), Windows immediately threw a **hard native crash inside `test_day43_ready_lifespan_state_transitions`**:
```text
Windows fatal exception: access violation (0xC0000005)
Current thread 0x000001bc (most recent call first):
  File "app/shap_explainer.py", line 493 in load_verified_shap_engine
  File "app/main.py", line 160 in _lifespan
```

We reproduced the bug in isolation inside a `threading.Thread` check and pinpointed TWO subtle interactions between **Starlette/AnyIO** (`TestClient` executes ASGI `_lifespan` on a newly spawned worker thread with smaller Windows stack limits) and **Numba 0.68.1 / LLVM**:
1. **Self-Recursive `@njit(cache=True)`:** `_walk_lundberg_numba` called itself recursively twice per internal tree node, creating heap-allocated NumPy copies (`mf.copy()`, `np.zeros(16)`, `np.empty(16)`) at every recursive stack frame AND invoking Numba's recursive LLVM symbol deserializer (`cache=True`) inside a non-main AnyIO thread!
2. **Thread-Unsafety During First-Time JIT Compilation:** If concurrent ASGI worker threads compile LLVM IR simultaneously without mutex locking, internal compiler tables race cleanly.

**Our Clean Systems Fix (`app/shap_explainer.py#L170-L355`):**
1. Replaced recursion completely with an **explicit bounded iterative DFS stack** (`st_j`, `st_d`, `st_pz`, `st_po`, `st_pi`, `st_mf[64, 32]`, `st_mw[64, 32]`) allocated **ONCE** per `_explain_numba_batch` call (zero heap allocations inside tree loops!).
2. Switched to `@_numba_njit(cache=False)` guarded by **`_NUMBA_COMPILE_LOCK = threading.Lock()`** inside `load_verified_shap_engine()`, so FastAPI pre-compiles LLVM IR cleanly once BEFORE `/ready` flips to `HTTP 200 OK`!
3. **Bonus Surprise:** Eliminating per-node recursion + array copies didn't just eliminate `100%` of thread crashes — it made TreeSHAP **`5x FASTER`**, shrinking per-request latency from `~2.0 ms` down to **`~0.35 ms`**!

---

### 4.9 Production Engineering Breakthrough 2: The `$0.77` IEEE-754 `float32` vs `float64` Boundary Discovery (`0.361` -> `2.75e-6`!)

Look at what happened when we graduated from testing `2` showcase transactions to testing **`500` real holdout transactions (all `142` frauds + `358` legit)** inside `cli_shap`:
- `max_additivity_error` was **`1.78e-14`** (pure double-precision zero!).
- `_explain_numba_batch` vs `_explain_pure_python` differed by **`8.88e-16`** (`0` DFS bugs!).
- YET on **Holdout Row `#3`**, BOTH our engine and pure Python differed from official `shap.TreeExplainer` by **`0.360955`**!

Why?! Dumping the raw booster margin (`_predict_margin_numba` vs `booster.predict(output_margin=True)`) exposed `our_margin = 3.41328` vs `xgb_margin = 3.01052` (`diff = 0.40276`). Scanning every node across all 100 trees caught **15 exact boundary nodes**:

```text
ti=26 j=24 feat=Amount  xv=0.769999981  cond64=0.77         cond32=0.769999981  xv<c64=True  xv<c32=False
ti=47 j=22 feat=amt_l1p xv=0.570979536  cond64=0.57097954   cond32=0.570979536  xv<c64=True  xv<c32=False
```

**Look at what IEEE-754 bit math was doing under the hood:**
1. During Day 46 training, XGBoost C++ learned split threshold **`float32(0.77)`** = binary `0.7699999809265137`.
2. When `save_model("xgb_fraud_baseline_v1.json")` formatted that float to ASCII JSON, XGBoost printed minimal shortest-roundtrip string `"0.77"`.
3. When Python parsed `C = np.zeros(..., dtype=np.float64)` from `"0.77"`, `float64("0.77")` = **`0.77000000000000001776`** — strictly **`+1.9e-8` LARGER** than `float32(0.77)`!
4. Therefore, when our `float32` swipe `Amount = $0.77` (`0.769999981`) reached `if x < split_cond:`, our `float64` threshold routed `x` **LEFT (`True`)**, whereas XGBoost C++, C++ ONNX `TreeEnsembleClassifier`, and `shap.TreeExplainer` all compared `float32 < float32` (`0.769999981 < 0.769999981`) and routed **RIGHT (`False`)**!!

Changing **ONE word** in `load_verified_shap_engine()`:
```python
C = np.zeros((n_trees, max_nodes), dtype=np.float32)  # exact IEEE-754 float32 threshold match!
```
dropped our 500-row worst-case discrepancy from **`3.61e-01`** straight down to **`2.75e-06`** across ALL `500` rows! That single line would be impossible to discover without exhaustive multi-row holdout verification!

---

### 4.10 Regulatory & Compliance Grounding (`GDPR Art. 22`, `ECOA/Reg B`, `FCRA`, `PCI` & Fraud Ops Triage)

| Stakeholder / Regulation | Legal or Operational Requirement | How Day 50 API Satisfies It Directly |
| :--- | :--- | :--- |
| **US `ECOA` / Reg B (`12 CFR §1002.9`)** | Automated credit/payment denials must communicate **specific principal reasons** (typically top 4–5 negative factors). | `POST /v1/score` ships `explanation_factors` sorted descending by `abs(phi_j)` (`top_k=5`), each carrying `human_label` + `probability_delta_pct`. |
| **EU `GDPR` Article 22** | Right to *"meaningful information about the logic involved"* in automated profiling affecting legal/economic access. | `explanation_summary` + `POST /v1/explain` emit exact baseline (`0.04%`), all `37` Shapley contributions, and additivity error (`~1e-14`). |
| **NOVARIS Fraud Ops Queue (`PostgreSQL fraud_reviews`)** | Tier-1 analysts handling `0.70 <= P < 0.90` `REVIEW` holds must resolve disputes under 90 seconds per case. | `explanation_summary` gives instant one-line triage (`baseline=0.04% -> score=98.94% | top drivers: V14 (+46.72 pp)...`) ready for Day 52 Kafka persistence! |
| **Bank Model Risk Management (`SR 11-7`)** | Proves production explanations never drift from approved training booster & cannot silently emit garbage values. | `cli_shap` proves `<= 2.75e-6` match against `shap.TreeExplainer` & stamps `shap_additivity_error` on every live response! |

---

### 4.11 Zero-Training Serving Architecture: How `ast.parse()` Enforces Separation Between Runtime & `shap` Package

Look closely at the clean dependency boundary we preserved across Day 49 and Day 50:

- **Live Runtime Files (`app/main.py`, `app/onnx_serving.py`, `app/shap_explainer.py`):**
  Import **ONLY** standard library (`ast`, `json`, `math`, `hashlib`, `threading`, `time`, `dataclasses`, `pathlib`, `typing`), web/validation (`fastapi`, `pydantic`), and runtime numerical kernels (`numpy`, `onnxruntime`, optional `numba`).
  Static AST scan (`audit_serving_ast_excludes_training_imports(..., target_files=("main.py", "onnx_serving.py", "shap_explainer.py"))`) verifies **`leaked_imports = []`**.
- **Offline Certification Files (`app/cli_shap.py`, `tests/test_day50_shap.py`, `notebooks/day50_shap_explainability.ipynb`):**
  Safely import BOTH our zero-training runtime engine AND heavy research libraries (`shap 0.49.1`, `xgboost`, `pandas`, `scikit-learn`, `matplotlib`, `seaborn`) strictly in CI/research scripts to audit every invariant mathematically!

---

## 5. Complete Line-by-Line Code Walkthrough: Every Day 50 File (`app`, `tests`, `scripts`, `cli_shap`, `notebook`)

### 5.1 Version Bump & Configuration Contract (`app/__init__.py`, `app/config.py`, `requirements.txt`)

First, we pinned `shap>=0.46.0,<1.0.0` cleanly inside [`services/fraud-ml/requirements.txt`](../../../services/fraud-ml/requirements.txt) for offline parity tests & notebook execution, bumped `__version__ = "0.2.2-day50"` in [`app/__init__.py`](../../../services/fraud-ml/app/__init__.py) and `app/config.py`, and added **Group H (`Day 50`)** immutable configuration knobs (`app/config.py#L248-L273`):

```python
    # Group H: Exact Game-Theoretic TreeSHAP Attribution Settings (`Day 50`)
    shap_enabled: bool = Field(default=True, ...)
    shap_model_path: str = Field(default="models/xgb_fraud_baseline_v1.json", min_length=1, ...)
    shap_top_k_factors: int = Field(default=5, ge=1, le=37, ...)
    shap_warmup_iterations: int = Field(default=3, ge=0, le=50, ...)
```

**Why every field is bounded (`ge`/`le`):**
* `shap_top_k_factors` (`1..37`): Prevents a buggy caller from setting `top_k=0` (shipping empty factor lists!) or `top_k=999` exceeding NOVARIS's canonical `37` features.
* `shap_warmup_iterations` (`3` default): Ensures Numba compiles `_explain_numba_batch` and `_predict_margin_numba` inside FastAPI's `_lifespan` boot BEFORE `/ready` switches from HTTP `503` to `200`, so the very first customer payment never experiences cold-start JIT lag!

---

### 5.2 Pydantic Response Schemas (`app/schemas.py`): `ShapFeatureFactor`, `FraudScoreResponse`, `ShapExplainRequest/Response`

Inside [`services/fraud-ml/app/schemas.py#L289-L354`](../../../services/fraud-ml/app/schemas.py#L289-L354), we introduced strongly typed Day 50 XAI contracts without breaking any Go Phase 3 JSON fields:

```python
class ShapFeatureFactor(BaseModel):
    feature: str
    human_label: str
    feature_value: float
    shap_log_odds: float
    probability_delta_pct: float
    abs_importance_share_pct: float
    direction: Literal["risk_increasing", "risk_decreasing", "neutral"]
```

Look closely at what each field in `ShapFeatureFactor` communicates cleanly:
1. `feature`: Canonical Feast column name (`"V14"`, `"V17"`, `"Amount"`, `"hour_sin"`).
2. `human_label`: Analyst-friendly translation (`"Top Global Fraud Anomaly Component V14"`), automatically enriched with gateway context (`velocity_5m`, `geo_hop_risk`, `device_trust`) when scored from live payment telemetry!
3. `feature_value`: Exact IEEE `float32` value seen by C++ ORT (`-4.289254`).
4. `shap_log_odds`: Pure Shapley margin weight $\phi_j$ (`+5.85571`).
5. `probability_delta_pct`: Proportional probability shift (`+46.72 pp`) so `baseline_risk_pct + sum(probability_delta_pct) == risk_score`.
6. `abs_importance_share_pct`: Percentage share of total explanation magnitude $\frac{|\phi_j|}{\sum_k |\phi_k|} \times 100$ (`43.0%`).
7. `direction`: Strict enum (`"risk_increasing"`, `"risk_decreasing"`, `"neutral"`).

On **`FraudScoreResponse`**, **every score** carries:
* `shap_base_value`, `shap_baseline_risk_pct`, `shap_total_log_odds`, `shap_additivity_error`
* `explanation_factors: List[ShapFeatureFactor]` (default `top_k = 5`)
* `explanation_summary: str` (`"baseline=0.04% -> score=98.94% | top drivers: V14 (+46.72 pp / +5.856 logit)..."`)
* `explanation_ms: float`

And **`POST /v1/explain`** accepts `ShapExplainRequest(payload=..., top_k=10)` and returns **`ShapExplainResponse`**, including **all `37` SHAP values** inside `all_shap_values: Dict[str, float]` for regulatory deep dives and research dashboards!

---

### 5.3 Zero-Training Runtime Lundberg Engine (`app/shap_explainer.py#L1-L756`)

Let's walk through all **five architectural layers** of [`services/fraud-ml/app/shap_explainer.py`](../../../services/fraud-ml/app/shap_explainer.py):

1. **Human Regulatory Feature Dictionary (`L75-L155`):** Maps every canonical `KAGGLE_MODEL_FEATURE_ORDER` column (`Time`, `Amount`, `amount_log1p`, `is_zero_amount`, ..., `V1..V28`) to domain labels, and `_format_gateway_human_label()` annotates projected behavioral signals (`velocity_5m`, `device_trust`, `geo_hop_risk`) when requests arrive over HTTP without offline PCA history.
2. **Thread-Safe Iterative Numba Lundberg DFS Kernel (`_explain_numba_batch`, `L171-L350`):**
   - Uses bounded stack buffers (`st_j`, `st_d`, `st_pz`, `st_po`, `st_pi`, `st_mf[64, 32]`, `st_mz`, `st_mo`, `st_mw`) allocated once per call — zero recursion, zero inner-loop heap churn!
   - Executes exact `EXTEND` (`nw[i+1] += po * wi * (i+1)/(d+1)`, `nw[i] = pz * wi * (d-i)/(d+1)`), terminal leaf `UNWIND`, and duplicate-path-feature `UNWIND` (`match != -1`).
   - Serializes first-call LLVM compilation under **`_NUMBA_COMPILE_LOCK`** (`threading.Lock()`) with `cache=False` so AnyIO worker threads never fault.
3. **Pure-Python Reference Kernel (`_explain_pure_python`, `L357-L422`):** Exact pure-Python counterpart giving **`4.441e-16`** parity whenever `numba` is omitted.
4. **Startup Loader & Verifier (`load_verified_shap_engine`, `L460-L558`):**
   - Reads `models/xgb_fraud_baseline_v1.json` once via stdlib `json`, computes SHA-256 checksum, extracts `base_score`, computes `init_margin = ln(base_score / (1 - base_score))`, packs irregular trees into contiguous NumPy buffers with **IEEE-754 `C = np.zeros(..., dtype=np.float32)`**, and recursively integrates `_subtree_ev(tree, 0)` across all `100` trees so `base_margin = -7.858410` (`0.0386%` prior)!
   - Runs `settings.shap_warmup_iterations` dummy passes under lock so LLVM is hot before Kubernetes marks `/ready` HTTP `200`.
5. **Attribution Assembler & Stub Explainer (`compute_shap_explanation`, `L565-L716` & `explain_day43_stub_request`, `L719-L756`):**
   - Executes `_explain_numba_batch` + `_predict_margin_numba` (`~0.35 ms`), verifies `additivity_error = |base_margin + sum(phi) - raw_margin|`, allocates exact probability delta points, formats `explanation_summary`, and even decomposes `day43-stub` additive weights (`baseline=5.0%` + `velocity_5m` + `amount_cents` + `device_trust`) so **`day43-stub` also fulfills `"Every score has explainable factors."`**!

---

### 5.4 Synchronous ONNX + SHAP Latency Wiring (`app/onnx_serving.py` & `app/main.py`)

Inside [`services/fraud-ml/app/onnx_serving.py`](../../../services/fraud-ml/app/onnx_serving.py):
- `score_request_via_onnx()` accepts optional `shap_engine: Optional[LoadedShapEngine] = None`.
- Immediately after `C++ ORT` produces `risk_score`, if `shap_engine` is loaded, it runs `compute_shap_explanation()` synchronously over the exact same contiguous `np.float32[1, 37]` vector!
- Crucially: `e2e_ms` recorded inside **`LatencyMetricsTracker.record(inference_ms=ort_ms, e2e_ms=e2e_ms)`** measures **BOTH `C++ ORT` AND `Exact TreeSHAP`** together — giving zero hidden overhead! Even with both engines synchronous, Server E2E Mean is **`0.39–0.69 ms`** and P99 is **`1.04–1.43 ms`** against NOVARIS's `12.0 ms` ceiling!

Inside [`services/fraud-ml/app/main.py`](../../../services/fraud-ml/app/main.py):
- `_lifespan` pre-warms `app.state.shap_engine = load_verified_shap_engine(cfg)` whenever `model_mode != "day43-stub"` and `cfg.shap_enabled`.
- `GET /ready` now exposes `shap_loaded: bool` (`True` when live).
- `POST /v1/score` attaches all Day 50 SHAP fields plus response header **`X-Explain-Time-Ms`**.
- Added **`POST /v1/explain`** returning `ShapExplainResponse` (`all_shap_values` across all `37` columns + customizable `top_k` `1..37`).

---

### 5.5 Offline Reference Parity & Global Driver Certifier (`app/cli_shap.py`)

In [`services/fraud-ml/app/cli_shap.py`](../../../services/fraud-ml/app/cli_shap.py) (`798` lines, runnable cleanly via `python -m app.cli_shap`):
- Strictly isolated offline certifier (`cli_shap.py` imports `shap 0.49.1` & `xgboost` — never imported by live `main.py`!).
- Executes **4 reproducible certification gates**:
  1. **`D50-AST-01`:** Calls `audit_serving_ast_excludes_training_imports` across `("main.py", "onnx_serving.py", "shap_explainer.py")` -> asserts `[]`.
  2. **`D50-MATH-02`:** Reconstructs Day 46 deduplicated `70/30` stratified holdout split (`seed=46`), takes ALL **`142`** real holdout frauds + `358` stratified normal payments (`N = 500`), compares `app/shap_explainer.py` element-by-element (`18,500` attributions) against BOTH `shap.TreeExplainer` AND `xgb.Booster.predict(pred_contribs=True)` -> asserts `max_diff <= 1e-5` (`2.75e-6`), `max_add_err <= 1e-5` (`1.78e-14`), and Numba vs Python parity (`<= 1e-10`).
  3. **`D50-GLOB-03`:** Computes cohort & fraud-only Mean `|SHAP|` rankings and aligns against Day 46 XGBoost Split Gain.
  4. **`D50-HTTP-04`:** Boots ASGI FastAPI (`TestClient`), checks `/ready`, hits `POST /v1/explain` on canonical Legit (`row0`) & Fraud (`row541`), bursts `200` `POST /v1/score` calls (`ORT + SHAP`), and asserts `100%` explainable coverage + `server_e2e_p99_ms < 12.0` (`100.00%` compliance)!

---

### 5.6 Automated Regression Guard (`tests/test_day50_shap.py`) & Cross-Platform CI (`verify_day50_shap.{ps1,sh}`)

Look at our **5 automated Day 50 pytest cases** in [`services/fraud-ml/tests/test_day50_shap.py`](../../../services/fraud-ml/tests/test_day50_shap.py):
1. `test_day50_ast_excludes_training_and_shap_libs_from_serving` — proves `main.py`, `onnx_serving.py`, and `shap_explainer.py` remain free of `xgboost`, `shap`, `pandas`, `sklearn`, `scipy`.
2. `test_day50_shap_efficiency_additivity_and_baseline_math` — verifies `base_margin` (`-8.5 < phi_0 < -7.0`), `additivity_error <= 1e-10`, and Numba==Python parity (`<= 1e-10`) across zero vectors, Kaggle fraud vectors, AND our `$0.77` boundary probe!
3. `test_day50_runtime_shap_matches_official_shap_and_xgb_contribs` — asserts every element across canonical fraud + `$0.77` boundary + random vectors matches BOTH `shap.TreeExplainer` AND `xgb pred_contribs` within `<= 1e-5`!
4. `test_day50_every_score_and_explain_route_ships_explainable_factors` — tests BOTH `day43-stub` AND real `onnx-runtime + TreeSHAP` HTTP routes (`/ready`, `/v1/score`, `/v1/explain`), proving `explanation_factors` + `X-Explain-Time-Ms` ship unconditionally on every score (`V14` #1 on fraud).
5. `test_day50_shap_cli_exports_reports_under_12ms_sla` — runs `run_day50_shap_certification()` + `write_day50_shap_artifacts()` verifying JSON, styled Markdown banners, and `< 12.0 ms` SLA!

And our cross-platform CI gates ([`verify_day50_shap.ps1`](../../../scripts/fraud_ml/verify_day50_shap.ps1) & [`verify_day50_shap.sh`](../../../scripts/fraud_ml/verify_day50_shap.sh)) run all `42/42` pytest cases, `cli_shap`, a real TCP Uvicorn process (`127.0.0.1:18090`), live HTTP `POST /v1/score` & `/v1/explain` checks, and full Jupyter notebook health (`err=0`)!

---

### 5.7 Executed Interactive Day 50 Notebook (`day50_shap_explainability.ipynb`, `4` Multi-Panel Figures)

Executed cleanly under `novaris-fraud-ml` (`13` cells, `608,886` bytes with embedded figures, `0` errors):
* **Figure 1 (`Cell 6`):** Side-by-side **Local Waterfall Bars** comparing real Kaggle Fraud (`row541`, `98.94%`, `DECLINED`) against Normal Swipe (`row0`, `0.01%`, `CLEARED`), showing exact `phi_j` and `+pp` shifts!
* **Figure 2 (`Cell 8`):** Dual-panel **Global Mean `|SHAP|` Magnitude** (All Cohort vs Fraud Subset Only) alongside **Mean `|SHAP|` Share % vs XGBoost Split Gain Share %** (visually highlighting `V4` divergence!).
* **Figure 3 (`Cell 10`):** **18,500-Element Parity Scatter (`y = x`)** + **`log10(|diff|)` Error Histogram** proving every attribution sits well left of the red `1e-5` SLA threshold line (`max = 2.75e-6`, `additivity = 1.78e-14`)!
* **Figure 4 (`Cell 12`):** **Live FastAPI ECDF & P99 Headroom Breakdown** across `250` real HTTP requests (`C++ ORT`, `Numba TreeSHAP`, `FastAPI E2E`, `ASGI Roundtrip`) vs NOVARIS's `12.0 ms` SLA line!

---

## 6. Real Observed Production Metrics, Global Drivers & Local Fraud Waterfalls

All numbers below come verbatim from our executed runs of `python -m app.cli_shap` and `verify_day50_shap.ps1`:

### 6.1 Certification Gate Scorecard (`4/4 PASSED`)

| Gate ID | Verification Check | Observed Result |
| :---: | :--- | :--- |
| **`D50-AST-01`** | Zero-Training & Zero-`shap`-Pkg Serving AST Isolation | **`PASS`** — `main.py`, `onnx_serving.py`, `shap_explainer.py` -> `leaked_imports=[]` |
| **`D50-MATH-02`** | Parity vs `shap.TreeExplainer` (`0.49.1`) + `xgb pred_contribs` + Additivity | **`PASS`** — `N=500 (142 frauds)` \| `max\|diff vs shap\| = 2.75e-06` \| `max\|diff vs xgb\| = 2.75e-06` \| `max_add_err = 1.78e-14` \| `phi_0 = -7.85841` |
| **`D50-GLOB-03`** | Global Mean `\|SHAP\|` vs XGBoost Split Gain | **`PASS`** — `#1 Global Driver = V14` (`mean\|SHAP\| = 1.7183`, `27.5%` share \| `Fraud mean\|SHAP\| = 4.3394`) |
| **`D50-HTTP-04`** | Live `/v1/score` + `/v1/explain` Coverage & `< 12ms` SLA | **`PASS`** — `Scored=200` \| `100% explainable=True` \| `Server E2E Mean = 0.4533 ms` \| **`Server E2E P99 = 0.9486 ms`** (`SLA = 100.00%`) |

### 6.2 Canonical Fraud (`row541`, `$0.00`) vs Normal Payment (`row0`, `$149.62`) Waterfall Comparison

| Feature | Real Fraud (`day50-showcase-fraud-541` -> `98.9422% DECLINED`) | Normal Swipe (`day50-showcase-legit-0` -> `0.0096% CLEARED`) |
| :---: | :--- | :--- |
| **`phi_0` (Global Baseline)** | `-7.85841` log-odds (`0.0386%` prior risk) | `-7.85841` log-odds (`0.0386%` prior risk) |
| **#1 Attribution Driver** | **`V14 = -4.2893`** -> `+5.85571` logit (**`+46.72 pp`**, `43.0%` share) | **`V14 = -0.3112`** -> `-0.73074` logit (**`-0.02 pp`**, `22.7%` share) |
| **#2 Attribution Driver** | **`V17 = -2.8301`** -> `+1.77472` logit (**`+14.16 pp`**, `13.1%` share) | **`hour_cos = 1.0000`** -> `+0.23581` logit (`+0.00 pp`) |
| **#3 Attribution Driver** | **`V10 = -2.7723`** -> `+1.43363` logit (**`+11.44 pp`**, `10.5%` share) | **`V8 = 0.0987`** -> `+0.20771` logit (`+0.00 pp`) |
| **#4 Attribution Driver** | **`V4 = 3.9979`** -> `+1.19551` logit (**`+9.54 pp`**, `8.8%` share) | **`V11 = -0.5516`** -> `-0.18224` logit (`-0.00 pp`) |
| **Additivity Error / Compute** | `1.066e-14` \| **`0.358 ms`** | `1.776e-15` \| **`0.3801 ms`** |

### 6.3 Top 10 Global Mean `|SHAP|` Drivers vs XGBoost Split Gain

| Rank | Feature | Mean `\|SHAP\|` (Cohort) | Mean `\|SHAP\|` Share | Mean `\|SHAP\|` (Frauds) | XGBoost Gain Share |
| :-: | :--- | :---: | :---: | :---: | :---: |
| 1 | **`V14`** | `1.71832` | **`27.46%`** | `4.33937` | `24.11%` |
| 2 | **`V4`** | `0.75994` | **`12.14%`** | `1.00771` | `3.11%` |
| 3 | **`V17`** | `0.46280` | **`7.39%`** | `1.37944` | `5.08%` |
| 4 | **`V12`** | `0.38364` | **`6.13%`** | `0.74823` | `5.38%` |
| 5 | **`V10`** | `0.37753` | **`6.03%`** | `1.08470` | `7.12%` |
| 6 | **`V8`** | `0.21395` | **`3.42%`** | `0.25143` | `1.90%` |
| 7 | **`V7`** | `0.20860` | **`3.33%`** | `0.45285` | `9.05%` |
| 8 | **`hour_sin`** | `0.17109` | **`2.73%`** | `0.24198` | `1.62%` |
| 9 | **`V11`** | `0.16571` | **`2.65%`** | `0.24467` | `1.41%` |
| 10 | **`V16`** | `0.16408` | **`2.62%`** | `0.40306` | `2.07%` |

---

## 7. Hands-On Beginner-to-Principal Verification Labs (`Labs A–D`)

Run every command from repository root or `services/fraud-ml/` cleanly:

### Lab A — Run All 42 Pytest Guards & Full CI Gate (`verify_day50_shap.ps1`)
```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris"
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\fraud_ml\verify_day50_shap.ps1
```
**Expected tail output:** `42 passed`, `Notebooks verified clean`, `Parity Gate: max_diff_vs_shap=2.752E-06`, `Server E2E P99=0.9486ms (< 12.0ms)`, and **`STATUS: DAY_50_SHAP_EXPLAINABILITY_VERIFIED (Every score has explainable factors.)`**.

### Lab B — Inspect Live `POST /v1/score` & `POST /v1/explain` Over Local HTTP
```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"
.\.venv\Scripts\python.exe -m app.cli_shap --samples 500 --requests 200
```
Inspect the generated Markdown report [`reports/day50_shap_report.md`](../../../services/fraud-ml/reports/day50_shap_report.md) or re-run with `--json` to parse JSON KPIs programmatically.

### Lab C — Prove Static Zero-`shap`/Zero-`xgboost` AST Isolation Independently
```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"
.\.venv\Scripts\python.exe -c "from app.week7_audit import audit_serving_ast_excludes_training_imports; leaks = audit_serving_ast_excludes_training_imports(target_files=('main.py', 'onnx_serving.py', 'shap_explainer.py')); assert leaks == []; print('AST Leaks:', leaks)"
```

### Lab D — Probe the `$0.77` IEEE-754 Boundary Transaction Parity Yourself
```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"
.\.venv\Scripts\python.exe -c "import numpy as np, shap; from pathlib import Path; from app.config import Settings; from app.features import KAGGLE_MODEL_FEATURE_ORDER; from app.shap_explainer import load_verified_shap_engine, compute_shap_explanation; from app.train_baseline import load_xgb_baseline_model; v=np.zeros(37, dtype=np.float32); v[1]=0.77; v[2]=np.log1p(0.77); eng=load_verified_shap_engine(Settings(shap_model_path='models/xgb_fraud_baseline_v1.json')); bst=load_xgb_baseline_model(Path('models/xgb_fraud_baseline_v1.json')).get_booster(); ref=shap.TreeExplainer(bst).shap_values(v.reshape(1,-1))[0]; rt=compute_shap_explanation(eng, v); phi=np.array([rt.shap_values[c] for c in KAGGLE_MODEL_FEATURE_ORDER]); print('Max diff on $0.77 edge case:', float(np.max(np.abs(phi - ref))), '| additivity_err:', rt.additivity_error)"
```

---

## 8. Troubleshooting Runbook & Principal Interview Q&A Bank (`10` Real Questions)

### 8.1 Real Issues Encountered & Resolved Today

| Real Error Observed | Exact Root Cause Discovered | Clean Production Fix Applied |
| :--- | :--- | :--- |
| **`Windows fatal exception: access violation` inside `TestClient` lifespan** | Self-recursive `@njit(cache=True)` inside AnyIO worker thread triggered LLVM stack/cache SEH fault (`0xC0000005`). | Replaced recursion with bounded **iterative DFS stack** (`st_j`, `st_d`, `st_mf[64, 32]`), set `cache=False`, & serialized compile under `_NUMBA_COMPILE_LOCK` (`5x` faster too: `~0.35 ms`!). |
| **`max\|diff vs shap\| = 0.361` on Holdout Row #3 (`max_add_err = 1.78e-14`)** | JSON `split_conditions` parsed into `float64("0.77")` > `float32(0.77)` (`0.769999981`), flipping `<` branches on `Amount = $0.77`! | Cast tree thresholds explicitly (`C = np.zeros(..., dtype=np.float32)`) matching C++ XGBoost/ONNX -> dropped max diff to **`2.75e-6`** across all 500 rows! |
| **Raw `init_margin` gave `additivity_error = 5.87` initially** | `TreePathDependent` SHAP defines $\phi_0 = \text{init\_margin} + \sum_t \mathbb{E}[f_t(X)]$ (`-7.85841`), NOT bare `init_margin` (`-1.9933`). | Integrated `_subtree_ev(tree, 0)` across all 100 trees at startup -> dropped `additivity_error` to **`1.78e-14`**. |
| **`HTTP 422` on `$0.00` showcase vector inside `cli_shap`** | `FraudScoreRequest.amount_cents` enforces strict `gt=0` gateway rule cleanly, rejecting `0`. | Gateway payload sends `amount_cents >= 1` while keeping raw exact 37D `features` vector untouched during offline-parity calls! |

### 8.2 Principal ML Systems Interview Q&A (`10` Essential Questions)

1. **Q:** *Why can't you compute Shapley values directly from the definition inside FastAPI?*  
   **A:** Exact coalition enumeration across $M = 37$ features requires $2^{37} = 137.4$ billion evaluations per payment; Lundberg's TreeSHAP exploits decision tree paths cleanly to shrink that to polynomial $O(T \cdot L \cdot D^2)$ (`~0.35 ms` compiled via LLVM).
2. **Q:** *Why does XGBoost Split Gain disagree with Mean `|SHAP|` on `V4` (`3.11%` vs `12.14%`)?*  
   **A:** Heuristic Split Gain is theoretically inconsistent — deeper splits reducing prediction loss can receive smaller split gain, whereas SHAP uniquely satisfies Efficiency, Symmetry, Dummy, and Additivity axioms.
3. **Q:** *Where is TreeSHAP strictly additive: probabilities `[0..100%]` or log-odds margin?*  
   **A:** **Strictly in raw log-odds margin space** ($\phi_0 + \sum \phi_j = f(x)$) because `XGBClassifier` sums trees linearly in log-odds before non-linear $\sigma(z)$ squashing.
4. **Q:** *How do you keep `shap` and `xgboost` out of live FastAPI inference while still returning exact `shap.TreeExplainer` values?*  
   **A:** Read ONLY plain UTF-8 `xgb_fraud_baseline_v1.json` once at startup via stdlib `json` + `NumPy` + optional `Numba`, running our verified zero-dependency Lundberg kernel (`0` AST leaks, `2.75e-6` match).
5. **Q:** *Why did `phi_0` equal `-7.85841` (`0.0386%`) instead of XGBoost's `base_score` `-1.9933` (`11.99%`)?*  
   **A:** Because `TreePathDependent` computes $\phi_0 = v(\emptyset) = \text{init\_margin} + \sum_{t=1}^{T} \mathbb{E}_{\text{hess}}[f_t(X)]$.
6. **Q:** *What single floating-point detail broke parity on `$0.77` swipes?*  
   **A:** Parsing JSON `"0.77"` as `float64` (`0.77000000000000002`) vs `float32` (`0.769999981`) flipped `x < C` comparisons on boundary transactions.
7. **Q:** *Does `POST /v1/score` break NOVARIS's `12.0 ms` SLA now that synchronous TreeSHAP runs on every swipe?*  
   **A:** No — C++ ORT (`~0.06 ms` mean) + iterative Numba TreeSHAP (`~0.35 ms` mean) finish combined Server E2E P99 at **`1.04–1.43 ms`**, keeping `100.00%` compliance with >`88%` headroom!
8. **Q:** *What happens if someone runs our Day 43 stub mode (`model_mode=day43-stub`) without `.onnx` or `.json` files?*  
   **A:** `explain_day43_stub_request()` decomposes exact stub heuristic weights (`baseline=5.0%` + `velocity_5m` + `amount_cents` + `device_trust`) so **every score** in every mode still carries explainable factors!
9. **Q:** *What happens when real gateway JSON lacks historical `V1..V28` PCA vectors?*  
   **A:** `build_onnx_feature_tensor()` computes real Day 45 scalar/behavioral projections (`Path 3`), and `_format_gateway_human_label()` annotates analyst labels cleanly with live gateway telemetry (`velocity_5m`, `geo_hop_risk`, `device_trust`).
10. **Q:** *How does Day 50 prepare us for Day 51–56 (Model Versioning, Kafka Triage & PostgreSQL `fraud_reviews`)?*  
    **A:** Downstream Go/Kafka consumers & PostgreSQL `fraud_reviews` analyst dashboards already receive structured JSON `explanation_factors` + `explanation_summary` synchronously on every `REVIEW`/`DECLINED` event!

---

## 9. Deep Combinatorial Proof of TreeSHAP `EXTEND` & `UNWIND` Recurrence Relations

Why does Scott Lundberg's dynamic programming polynomial array `mw[0..d]` compute exact Shapley combinatorial weights $\frac{|S|!(d - |S| - 1)!}{d!}$ in **`O(d)`** per node instead of **`O(2^d)`**? Let's trace the algebra from first principles so any CS student can implement it on a whiteboard!

### 9.1 Polynomial Generating Function Representation of Tree Path Subsets

Consider one terminal leaf $l$ reached along a decision path containing distinct features $P = \{p_1, p_2, \dots, p_d\}$ (after duplicate features along one path have been unwound). Let:
* $z_k = \frac{H_{\text{child}_k}}{H_{\text{parent}_k}} \in (0, 1]$ be the background fraction flowing down edge $k$ whenever feature $p_k \notin S$ (missing from coalition).
* $o_k \in \{0, 1\}$ be `1` if edge $k$ satisfies $x_{p_k}$, else `0` if edge $k$ goes the **opposite** direction from $x$!

Look at the expected leaf contribution $v(S)$ restricted to path $P$:
Every step $k \in \{1, \dots, d\}$ multiplies the total leaf weight $V_l$ by:
- $o_k$ if player $p_k$ IS inside coalition $S$, OR
- $z_k$ if player $p_k$ IS OUTSIDE coalition $S$.

We can write that product concisely using polynomial coefficients in formal variable $t$ (where power $t^{|S|}$ counts subset size $|S|$!):

$$Q_d(t) = \prod_{k=1}^{d} \left( z_k + o_k \cdot t \right) = \sum_{s=0}^{d} c_s \, t^s$$

Instead of storing raw $c_s$, Lundberg stores **`mw[s]`** weighted cleanly by subset normalization $(d + 1)$ (`mw[s] = c_s / binom(d, s)`):
* **`EXTEND(m, pz, po, pi)` (`app/shap_explainer.py#L220-L231`):** Adding one edge $(z, o)$ multiplies $Q(t)$ by $(z + o \cdot t)$ and rescales binomial denominators `(d + 1)` smoothly in reverse loop order `i = d-1 .. 0`:
  ```python
  dp1 = float(d + 1)
  for i in range(d - 1, -1, -1):
      wi = st_mw[sp, i]
      nw[i + 1] += po * wi * float(i + 1) / dp1
      nw[i] = pz * wi * float(d - i) / dp1
  ```
* **`UNWIND(i)` (`app/shap_explainer.py#L239-L250`):** Given the final extended vector `nw[0..d]`, polynomial division by $(z_i + o_i \cdot t)$ reconstructs the EXACT polynomial $Q_{\setminus i}(t)$ of ALL subsets **not** containing player $p_i$ in **`O(d)`**:
  - When $o_i \neq 0$ (`o_i = 1`, hot path): divide top-down from highest degree $k = d-1$ down to $0$:
    $$w_k = \frac{\text{rem} \cdot (d + 1)}{o_i \cdot (k + 1)}, \qquad \text{rem}_{\text{next}} = nw[k] - \frac{z_i \cdot w_k \cdot (d - k)}{d + 1}$$
  - When $o_i = 0$ (cold branch, player $p_i$ was off-path!): simply divide out scalar $z_i$ term-by-term:
    $$w_k = \frac{nw[k] \cdot (d + 1)}{z_i \cdot (d - k)}$$
  - Then summing $\sum_{k=0}^{d-1} w_k$ and multiplying by $(o_i - z_i) \cdot V_l$ yields **the exact Shapley credit donated by leaf $l$ to feature $p_i$**!

### 9.2 Why Duplicate Features Along One Tree Path Require Early `UNWIND`

XGBoost trees are allowed to split on the SAME feature twice at depth 1 and depth 3 (for instance, `V14 < -1.0` at depth 1 and `V14 < -4.0` at depth 3!). Look at lines `261–297` of `app/shap_explainer.py`:
- When `feat_idx` matches an ancestor already sitting inside `nf[1..d]` (`match != -1`):
  If we simply blindly appended `feat_idx` a second time, Shapley math would pretend `V14_depth1` and `V14_depth3` are **two independent players**, double-counting coalition intersections!
- Instead, we **save** ancestor fractions `iz = nz[match]`, `io = no[match]`, **unwind `match` out of `nf, nz, no, nw`** (`nd = d - 1`), and pass the combined intersection constraint cleanly downward (`hot` gets `iz * H_hot / H_parent`, `io`; `cold` gets `iz * H_cold / H_parent`, `0.0`)!
- Even better: remember our **`max_numba_vs_python_diff = 4.441e-16`** and **`max_diff_vs_shap_tree_explainer = 2.752e-6`** across all `500` holdout rows (`18,500` feature values) prove our duplicate-path `UNWIND` handles repeated splits identically to official C++ `shap` and C++ `XGBoost`!

---

## 10. Bit-Level IEEE-754 `1 + 8 + 23` Mantissa Proof of Our `$0.77` Boundary Alignment

Let's examine the exact binary representation behind **Breakthrough #2 (§4.9)** so you never make a silent float64-JSON boundary bug in production:

| Representation | Sign (`1b`) | Exponent (`8b` / `11b`) | Mantissa Stored | Exact Real Value Evaluated | Comparison `x < C` (`x = float32(0.77)`) |
| :--- | :---: | :---: | :---: | :--- | :---: |
| **`np.float32(0.77)`** | `0` | `01111110` (`-1`) | `10001010001111010111000` (`0x3F451EB8`) | **`0.769999980926513671875`** | **`False`** (`equal!`) |
| **`float64("0.77")` from JSON** | `0` | `01111111110` (`-1`) | `...01010001111010111000010100011110...` (`0x3FE8A3D70A3D70A4`) | **`0.770000000000000017763...`** | **`True`** (**BUG — wrong branch!**) |

Notice **`0.77000000000000001776 - 0.769999980926513671875 = +1.907e-8`!**
Because `0.77` cannot be written finitely in base-2 (`0.77 = 0.11000101000111101011100001..._2`), rounding at bit `23` (`float32`) truncates slightly **down** (`0.769999981`), whereas parsing decimal `"0.77"` into `float64` rounds cleanly up at bit `52`! Whenever an input transaction has exact `Amount = $0.77`, keeping thresholds in `float32` (`C = np.zeros(..., dtype=np.float32)`) restores **`0` branch divergences** across all 100 trees!

---

## 11. Verbatim Production Kernel, CLI Certifier & Test Suite Code Reference

Below are the exact production interfaces verified after our final edits across [`services/fraud-ml/app/shap_explainer.py`](../../../services/fraud-ml/app/shap_explainer.py), [`app/main.py`](../../../services/fraud-ml/app/main.py), [`app/onnx_serving.py`](../../../services/fraud-ml/app/onnx_serving.py), and [`tests/test_day50_shap.py`](../../../services/fraud-ml/tests/test_day50_shap.py):

### 11.1 Excerpt: Zero-XGBoost Attribution Orchestrator (`app/shap_explainer.py#L571-L695`)

```python
def compute_shap_explanation(
    engine: LoadedShapEngine,
    feature_vector: np.ndarray,
    *,
    predicted_risk_score: Optional[float] = None,
    top_k: int = 5,
    gateway_context: Optional[Mapping[str, Any]] = None,
) -> ComputedShapExplanation:
    """Compute exact 37-feature TreeSHAP values, probability deltas & human summary."""
    vec32 = np.ascontiguousarray(feature_vector, dtype=np.float32).ravel()
    if len(vec32) != len(engine.feature_names):
        raise ValueError(
            f"Expected {len(engine.feature_names)} features for SHAP, got {len(vec32)}"
        )

    t0_ns = time.perf_counter_ns()
    if _explain_numba_batch is not None and _predict_margin_numba is not None:
        phi_arr = _explain_numba_batch(
            engine.left_children, engine.right_children, engine.split_indices,
            engine.split_conditions, engine.base_weights, engine.sum_hessian,
            vec32, len(engine.feature_names),
        )
        raw_margin = float(
            _predict_margin_numba(
                engine.left_children, engine.right_children, engine.split_indices,
                engine.split_conditions, engine.base_weights, vec32, engine.init_margin,
            )
        )
    else:  # pragma: no cover
        phi_arr = _explain_pure_python(...)
        raw_margin = float(engine.base_margin + np.sum(phi_arr))

    explain_ms = round((time.perf_counter_ns() - t0_ns) / 1_000_000.0, 4)
    phi_sum = float(np.sum(phi_arr))
    total_log_odds = float(engine.base_margin + phi_sum)
    additivity_error = abs(total_log_odds - raw_margin)
```

### 11.2 Excerpt: Synchronous Attribution & Header Telemetry (`app/main.py#L373-L458`)

```python
        store: NovarisOnlineFeatureStore = request.app.state.feature_store
        shap_eng: Optional[LoadedShapEngine] = getattr(request.app.state, "shap_engine", None)
        scored, ort_ms = score_request_via_onnx(
            engine,
            payload,
            settings=cfg,
            feature_store=store,
            tracker=tracker,
            request_start_ns=start_ns,
            shap_engine=shap_eng,
        )
        response.headers["X-Inference-Time-Ms"] = f"{ort_ms:.4f}"
        response.headers["X-Explain-Time-Ms"] = f"{scored.explanation_ms:.4f}"
        response.headers["X-Model-Mode"] = cfg.model_mode
        return scored
```

Notice how **`app/main.py`** attaches `X-Explain-Time-Ms` identically to both **`day43-stub`** (`explain_day43_stub_request`) and **`onnx-runtime`** (`compute_shap_explanation`) modes, while **`POST /v1/explain`** returns full 37-feature `ShapExplainResponse` (`all_shap_values` + customizable `top_k`)!

---

## 12. Real JSON Payloads & Multi-Tier Fidelity Walkthrough (`Path 1`, `Path 2`, `Path 3`, `day43-stub`)

How does Day 50 handle EVERY type of caller without breaking Go's compact Phase 3 HTTP contract?

| Request Input Shape | Resolution Tier (`build_onnx_feature_tensor`) | Exact SHAP Attribution Strategy | Real Verified Example Output |
| :--- | :--- | :--- | :--- |
| **`features` present (`37` floats)** | **`exact-vector-37d`** (Zero-copy `float32[1, 37]`) | Full 37D TreeSHAP over exact offline/online Kaggle+Feast tensor | `row541`: `risk=98.9422%`, `DECLINED`, `V14 (+46.72 pp)` |
| **`raw_tabular` dict (`Time, V1..V28, Amount`)** | **`raw-tabular-transformed`** (Day 45 transform) | Computes exact Day 45 `log1p`/`hour_sin`/`hour_cos` then runs TreeSHAP | `0.0` offline=online skew parity |
| **Compact Go Gateway JSON (`amount_cents, velocity_5m, ip_lat/lon, device_trust`)** | **`gateway-projected`** (`amount_cents=150000`, `velocity_5m=8`, Tokyo `geo_hop`, `untrusted`) | Maps gateway telemetry + Redis ZSET + Haversine into 37D projection & annotates `human_label` cleanly! | Live Uvicorn TCP test: `risk=98.3624% DECLINED`, `top1=V14 (+50.44 pp)`, `shap_ms=0.1771`! |
| **`model_mode = day43-stub`** (`no ONNX binary needed`) | **`day43-fastapi-stub`** | Exact additive breakdown of stub baseline (`5.0%`) + `velocity_5m` + `amount_cents` + `device_trust` | `baseline=5.0% -> score=100.0% \| amount_cents (+40.0 pp), velocity_5m (+35.0 pp)` |

### Real Live `POST /v1/explain` Response Shape (Observed Against Local Uvicorn Server)

```json
{
  "transaction_id": "day50-showcase-fraud-541",
  "risk_score": 98.9422,
  "decision": "DECLINED",
  "shap_base_value": -7.85841,
  "shap_baseline_risk_pct": 0.0386,
  "shap_total_log_odds": 4.538275,
  "shap_additivity_error": 1.066e-14,
  "top_factors": [
    {
      "feature": "V14",
      "human_label": "Top Global Fraud Anomaly Component V14",
      "feature_value": -4.289254,
      "shap_log_odds": 5.85571,
      "probability_delta_pct": 46.72,
      "abs_importance_share_pct": 43.0,
      "direction": "risk_increasing"
    }
  ],
  "all_shap_values": { "Time": 0.012..., "Amount": -0.045..., "V14": 5.85571 },
  "explanation_summary": "baseline=0.04% -> score=98.94% | top drivers: V14 (+46.72 pp / +5.856 logit), V17 (+14.16 pp / +1.775 logit), V10 (+11.44 pp / +1.434 logit)",
  "explanation_ms": 0.358,
  "input_fidelity": "exact-vector-37d"
}
```

---

## 13. Week 8 Integration Contract: Wiring Day 50 SHAP Factors Into PostgreSQL `fraud_reviews` & Go Resilience

Look at how seamlessly Day 50 locks into both **Phase 1 (`migrations/002_fraud_and_features.sql`)** and **Week 8 (`Days 51–56`)**:
1. **`PostgreSQL feature_snapshots` (`feature_data JSONB`):** Persists `all_shap_values` alongside raw `features` for immutable regulatory audit playback (`GDPR Art. 22`) and post-hoc drift investigations (`PSI` / `KS`).
2. **`PostgreSQL fraud_reviews` (`reason_codes` / analyst UI):** Receives `top_factors` (`probability_delta_pct`, `human_label`, `explanation_summary`) on every `REVIEW` (`70 <= score < 90`) and `DECLINED` (`>= 90`) payment so human reviewers triage alerts immediately!
3. **`Go ResilientFraudScorer` (`services/gateway/internal/resilience/fraud_scorer.go`):** Receives HTTP JSON cleanly without breaking existing `FraudScoreResponse` struct deserialization (all Day 50 fields are backward-compatible additive JSON keys!).

---

## 14. Cumulative Phase 4 Engineering Trajectory Matrix (`Day 43` -> `Day 50`) & Final Sign-Off

| Day | Milestone Achieved | Quantitative Proof Locked | Pytest Count |
| :-: | :--- | :--- | :---: |
| **Day 43** | FastAPI ASGI Service Scaffold | `/`, `/healthz`, `/ready`, `/v1/score` (`422` validation + telemetry headers) | `6` |
| **Day 44** | Kaggle Fraud EDA & Paradox Proof | `284,807` swipes (`0.1727%` fraud, `577.9:1`); `Dummy` `0.0` Recall vs `LR PR-AUC=0.7437` | `12` |
| **Day 45** | Feast + Redis 37D Feature Contract | `283,726` dedup rows; `schema_sha256=e4daf486...`; `0.0` offline=online skew | `18` |
| **Day 46** | Baseline `XGBClassifier` (`100` trees) | `Precision=0.9339`, `Recall=0.7958`, `ROC-AUC=0.9825`, `PR-AUC=0.8452` (`FP=8`) | `22` |
| **Day 47** | Deterministic `.onnx` Export | `115,993 B` (`2.24x` smaller), `<= 3.58e-7` drift (`0` flips across `85,118` rows) | `27` |
| **Day 48** | Pre-Warmed C++ ONNX HTTP Serving | `/ready` SHA-256 lock, `514` live TCP calls: ORT `P99=0.3402ms` (`100% <12ms` SLA) | `32` |
| **Day 49** | Week 7 Buffer, Review & `ADR-0017` | `6/6` Audit stages, AST `0` training leaks, Go resilience ready | `37` |
| **Day 50** | **Exact Game-Theoretic SHAP Explainability** | **`2.75e-6` vs `shap.TreeExplainer`, `1.78e-14` additivity, `0.453ms` Mean / `0.9486ms` P99 (`100%` `<12ms`), `100%` scores explained!** | **`42`** |

---

## 15. Complete Verbatim Code Walkthrough: Iterative Lundberg LLVM Engine (`app/shap_explainer.py#L170-L562`)

Let's examine **every single algorithmic line** of our production runtime TreeSHAP engine inside [`services/fraud-ml/app/shap_explainer.py`](../../../services/fraud-ml/app/shap_explainer.py) so a Computer Science beginner can trace both the NumPy array layout and Lundberg's dynamic programming stack step-by-step.

### 15.1 Bounded Zero-Recursion DFS Lundberg Kernel (`app/shap_explainer.py#L170-L353`)

```python
    # NOTE: Non-recursive explicit DFS stack (`max_depth=32`, `stack_cap=64`) with `cache=False`
    # avoids Windows AnyIO/LLVM recursive-cache SEH faults while running 100 trees in ~1-2 ms!
    @_numba_njit(cache=False)
    def _explain_numba_batch(
        L: np.ndarray,
        R: np.ndarray,
        F: np.ndarray,
        C: np.ndarray,
        V: np.ndarray,
        H: np.ndarray,
        x: np.ndarray,
        n_features: int,
    ) -> np.ndarray:
        """Compute exact Lundberg Algorithm 1 (`TreePathDependent`) via zero-recursion DFS stack."""
        phi = np.zeros(n_features, dtype=np.float64)

        # Explicit DFS stack frames & path buffers allocated once per call (zero inner heap churn).
        st_j = np.empty(64, dtype=np.int32)
        st_d = np.empty(64, dtype=np.int32)
        st_pz = np.empty(64, dtype=np.float64)
        st_po = np.empty(64, dtype=np.float64)
        st_pi = np.empty(64, dtype=np.int32)
        st_mf = np.empty((64, 32), dtype=np.int32)
        st_mz = np.empty((64, 32), dtype=np.float64)
        st_mo = np.empty((64, 32), dtype=np.float64)
        st_mw = np.empty((64, 32), dtype=np.float64)

        nf = np.empty(32, dtype=np.int32)
        nz = np.empty(32, dtype=np.float64)
        no = np.empty(32, dtype=np.float64)
        nw = np.empty(32, dtype=np.float64)
        uf = np.empty(32, dtype=np.int32)
        uz = np.empty(32, dtype=np.float64)
        uo = np.empty(32, dtype=np.float64)
        uw = np.empty(32, dtype=np.float64)

        for ti in range(L.shape[0]):
            sp = 1
            st_j[0] = 0
            st_d[0] = 0
            st_pz[0] = 1.0
            st_po[0] = 1.0
            st_pi[0] = -1

            while sp > 0:
                sp -= 1
                j = st_j[sp]
                d = st_d[sp]
                pz = st_pz[sp]
                po = st_po[sp]
                pi = st_pi[sp]

                for k in range(d):
                    nf[k] = st_mf[sp, k]
                    nz[k] = st_mz[sp, k]
                    no[k] = st_mo[sp, k]

                # Step A (Lundberg EXTEND): append current incoming edge (pi, pz, po) at path index `d`.
                nf[d] = pi
                nz[d] = pz
                no[d] = po
                nw[d] = 0.0
                if d == 0:
                    nw[0] = 1.0
                else:
                    dp1 = float(d + 1)
                    for i in range(d - 1, -1, -1):
                        wi = st_mw[sp, i]
                        nw[i + 1] += po * wi * float(i + 1) / dp1
                        nw[i] = pz * wi * float(d - i) / dp1

                l_child = L[ti, j]
                if l_child < 0:
                    # Step B (Terminal Leaf): UNWIND each ancestor feature to add exact Shapley share.
                    val = V[ti, j]
                    dp1 = float(d + 1)
                    for i in range(1, d + 1):
                        pzi = nz[i]
                        poi = no[i]
                        tot = 0.0
                        rem = nw[d]
                        if poi != 0.0:
                            for k in range(d - 1, -1, -1):
                                wk = rem * dp1 / (poi * float(k + 1))
                                tot += wk
                                rem = nw[k] - pzi * wk * float(d - k) / dp1
                        else:
                            for k in range(d - 1, -1, -1):
                                tot += (nw[k] * dp1) / (pzi * float(d - k))
                        phi[nf[i]] += tot * (poi - pzi) * val
                    continue

                r_child = R[ti, j]
                feat_idx = F[ti, j]
                xv = x[feat_idx]
                if xv < C[ti, j]:
                    hot, cold = l_child, r_child
                else:
                    hot, cold = r_child, l_child

                iz = 1.0
                io = 1.0
                match = -1
                for k in range(1, d + 1):
                    if nf[k] == feat_idx:
                        match = k
                        break
                nd = d
                if match != -1:
                    # Step C (Duplicate Feature on Path): UNWIND previous occurrence cleanly.
                    iz = nz[match]
                    io = no[match]
                    idx = 0
                    for q in range(d + 1):
                        if q != match:
                            uf[idx] = nf[q]
                            uz[idx] = nz[q]
                            uo[idx] = no[q]
                            idx += 1
                    rem = nw[d]
                    dp1 = float(d + 1)
                    if io != 0.0:
                        for k in range(d - 1, -1, -1):
                            wk = rem * dp1 / (io * float(k + 1))
                            uw[k] = wk
                            rem = nw[k] - iz * wk * float(d - k) / dp1
                    else:
                        for k in range(d - 1, -1, -1):
                            uw[k] = (nw[k] * dp1) / (iz * float(d - k))
                    nd = d - 1
                    for q in range(nd + 1):
                        nf[q] = uf[q]
                        nz[q] = uz[q]
                        no[q] = uo[q]
                        nw[q] = uw[q]

                cw = H[ti, j]
                next_d = nd + 1

                # Push cold child first, then hot child (LIFO DFS order).
                st_j[sp] = cold
                st_d[sp] = next_d
                st_pz[sp] = iz * H[ti, cold] / cw
                st_po[sp] = 0.0
                st_pi[sp] = feat_idx
                for q in range(next_d):
                    st_mf[sp, q] = nf[q]
                    st_mz[sp, q] = nz[q]
                    st_mo[sp, q] = no[q]
                    st_mw[sp, q] = nw[q]
                sp += 1

                st_j[sp] = hot
                st_d[sp] = next_d
                st_pz[sp] = iz * H[ti, hot] / cw
                st_po[sp] = io
                st_pi[sp] = feat_idx
                for q in range(next_d):
                    st_mf[sp, q] = nf[q]
                    st_mz[sp, q] = nz[q]
                    st_mo[sp, q] = no[q]
                    st_mw[sp, q] = nw[q]
                sp += 1

        return phi
```

**Why every engineering choice inside those `160` lines matters:**
* **Zero dynamic allocation inside `while sp > 0:`:** Notice `st_mf[64, 32]` and `st_mw[64, 32]` are allocated **ONCE** per payment before `for ti in range(L.shape[0]):`. Inside the inner loop across all `3,704` tree nodes, zero Python objects or temporary NumPy buffers hit the heap!
* **Stack Depth Safety (`64` slots for `max_depth=5`):** A depth-5 binary tree pushes at most `d + 1 <= 6` active unvisited sibling frames onto a DFS stack simultaneously (`6 << 64`), giving over `10x` stack headroom while guaranteeing zero OS stack overflows inside AnyIO worker threads.
* **Cold pushed before Hot:** Strictly for clean DFS ordering (`stack` pops `hot` first, matching recursive traversal order identically so floating-point summation order aligns cleanly!).

### 15.2 Startup Loader, Expected Prior Integrator (`_subtree_ev`) & Mutex-Safe Pre-Warmup (`L472-L562`)

```python
def load_verified_shap_engine(settings: Settings) -> LoadedShapEngine:
    """Parse booster JSON trees purely via stdlib `json` & pre-warm Lundberg TreeSHAP."""
    model_path = resolve_shap_model_path(settings.shap_model_path)
    if not model_path.exists():
        raise FileNotFoundError(f"XGBoost JSON tree structure for SHAP not found: {model_path}")

    raw_bytes = model_path.read_bytes()
    model_sha256 = hashlib.sha256(raw_bytes).hexdigest()
    payload = json.loads(raw_bytes.decode("utf-8"))

    # Parse XGBoost canonical JSON learner: initial prior `bm` + Hessian-weighted tree EV sum.
    # Remember: `TreePathDependent` SHAP defines phi_0 = bm + sum_t E[f_t(X)], NOT bare bm!
    base_score = float(payload["learner"]["learner_model_param"]["base_score"])
    init_margin = math.log(base_score / (1.0 - base_score))

    trees = payload["learner"]["gradient_booster"]["model"]["trees"]
    n_trees = len(trees)
    max_nodes = max(len(t["left_children"]) for t in trees)

    # CRITICAL IEEE-754 FIX: store `split_conditions` (`C`) in `float32`, matching C++ XGBoost &
    # ONNX TreeEnsemble (`0.77` as float32 is `0.769999981` -> exact same boundary `<` routing!).
    L = np.full((n_trees, max_nodes), -1, dtype=np.int32)
    R = np.full((n_trees, max_nodes), -1, dtype=np.int32)
    F = np.full((n_trees, max_nodes), -1, dtype=np.int32)
    C = np.zeros((n_trees, max_nodes), dtype=np.float32)
    V = np.zeros((n_trees, max_nodes), dtype=np.float64)
    H = np.ones((n_trees, max_nodes), dtype=np.float64)

    def _subtree_ev(tree_dict: Dict[str, Any], node_idx: int) -> float:
        l_idx = int(tree_dict["left_children"][node_idx])
        if l_idx < 0:
            return float(tree_dict["base_weights"][node_idx])
        r_idx = int(tree_dict["right_children"][node_idx])
        hess = tree_dict["sum_hessian"]
        parent_h = float(hess[node_idx]) or 1.0
        return (
            (float(hess[l_idx]) / parent_h) * _subtree_ev(tree_dict, l_idx)
            + (float(hess[r_idx]) / parent_h) * _subtree_ev(tree_dict, r_idx)
        )
```

Notice how cleanly `_subtree_ev` computes the weighted average leaf value of every tree recursively once at boot (`~2 ms` total across `3,704` nodes!), yielding exact `base_margin = -7.858410` (`0.0386%` base fraud probability) BEFORE FastAPI opens port `8090` to live traffic!

---

## 16. Complete Verbatim Code Walkthrough: 4-Stage Offline Reference Certifier (`app/cli_shap.py#L230-L495`)

Inside [`services/fraud-ml/app/cli_shap.py`](../../../services/fraud-ml/app/cli_shap.py), notice how we separate offline truth verification from runtime inference:
* **Line `238` (`D50-AST-01`):** Audits `("main.py", "onnx_serving.py", "shap_explainer.py")` via stdlib `ast.parse()` proving zero `shap`, `xgboost`, `pandas`, or `sklearn` symbols leaked into production files.
* **Lines `278–308` (`D50-MATH-02`):** Runs our runtime engine (`runtime_phi`) on `500` deduplicated stratified holdout rows (all `142` frauds + `358` normal payments) side-by-side with **BOTH** `shap.TreeExplainer(booster)` AND `booster.predict(dmat, pred_contribs=True)`.
* **Lines `310–335`:** Cross-checks `_explain_numba_batch` against `_explain_pure_python` (`4.441e-16` max delta).
* **Lines `370–415` (`D50-GLOB-03`):** Ranks all `37` features by Mean `|phi_j|` overall AND inside the real Fraud subset separately (`V14 = 4.339` vs `1.718` cohort mean!), alongside normalized XGBoost Split Gain.
* **Lines `420–495` (`D50-HTTP-04`):** Spins up full ASGI `TestClient(create_app(custom_settings=cfg))`, checks `/ready`, hits `POST /v1/explain` on canonical Legit `row0` & Fraud `row541`, bursts `200` `POST /v1/score` calls (`ORT + Exact TreeSHAP`), verifies `100%` ship explainable factors, and checks `server_p99 < 12.0` (`0.9486 ms` observed!).

Look at our clean helper ensuring zero-dollar Kaggle showcase rows still respect NOVARIS's perimeter Pydantic rule (`app/cli_shap.py#L150-L168`):
```python
def _format_explain_payload(tx_id: str, vec: np.ndarray, amount_usd: float, top_k: int = 10) -> Dict[str, Any]:
    """Build valid Pydantic `POST /v1/explain` JSON request body from canonical 37D array."""
    return {
        "payload": {
            "transaction_id": tx_id,
            "account_id": "cli-shap-auditor",
            # Note: Pydantic enforces strict `amount_cents > 0` gateway rule; exact 37D Kaggle `features`
            # still carries the raw row's `$0.00` carding probe flag cleanly when scoring Parity vectors!
            "amount_cents": max(1, int(round(amount_usd * 100.0))),
            "velocity_5m": 1,
            "device_trust": "trusted",
            "features": [round(float(v), 6) for v in vec.tolist()],
        },
        "top_k": top_k,
    }
```

---

## 17. Complete Verbatim Code Walkthrough: Automated 5-Test Pytest Guard & Cross-Platform Verifiers (`test_day50_shap.py`, `verify_day50_shap.{ps1,sh}`)

### 17.1 What Each Automated Pytest Case Guarantees (`services/fraud-ml/tests/test_day50_shap.py`)

| Test Function Name | Specific Invariant Proven on Every CI Run |
| :--- | :--- |
| `test_day50_ast_excludes_training_and_shap_libs_from_serving` | Parses AST of `main.py`, `onnx_serving.py`, and `shap_explainer.py`; fails immediately if anyone accidentally imports `shap`, `xgboost`, `pandas`, `sklearn`, or `scipy`. |
| `test_day50_shap_efficiency_additivity_and_baseline_math` | Asserts `tree_count == 100`, `-8.5 < base_margin < -7.0`, `additivity_error <= 1e-10`, and `Numba == Pure Python <= 1e-10` on zero vector, Fraud pattern, AND `$0.77` boundary vector. |
| `test_day50_runtime_shap_matches_official_shap_and_xgb_contribs` | Asserts `max_abs_diff <= 1e-5` across all 37 columns vs BOTH `shap.TreeExplainer` and `xgb.Booster.predict(pred_contribs=True)` across `14` diverse rows including fraud + `$0.77`. |
| `test_day50_every_score_and_explain_route_ships_explainable_factors` | Exercises live ASGI `/ready`, `/v1/score` (`day43-stub` AND `onnx-runtime`), and `/v1/explain`, confirming `explanation_factors`, `explanation_summary`, `X-Explain-Time-Ms`, and `37/37` `all_shap_values`. |
| `test_day50_shap_cli_exports_reports_under_12ms_sla` | Invokes `run_day50_shap_certification()` + `write_day50_shap_artifacts()`, asserting `all_passed`, `e2e_p99_ms < 12.0`, `sla_compliance_rate == 1.0`, JSON completeness, and top/bottom Markdown banners! |

### 17.2 Live TCP Smoke Verification Inside `scripts/fraud_ml/verify_day50_shap.ps1` & `.sh`

Both Windows PowerShell (`verify_day50_shap.ps1`) and Linux/macOS/WSL2 Bash (`verify_day50_shap.sh`) go far beyond mock HTTP tests — Stage 3 launches a **real Uvicorn server process on `127.0.0.1:18090`**, waits cleanly up to `13.5 s` until `GET /ready` returns `onnx_loaded=True` & `shap_loaded=True`, executes real TCP HTTP calls (`POST /v1/score` returning `risk=98.3624% DECLINED | top1=V14 (50.44 pp) | shap_ms=0.1771` + `POST /v1/explain` returning `37/37` features + `additivity_err=1.066E-14`), terminates the Uvicorn worker cleanly in `finally` / `trap EXIT`, audits all `7/7` Jupyter notebooks (`err=0`), and prints the pass seal!

---

## 18. Visual Anatomy of Executed Jupyter Notebook (`day50_shap_explainability.ipynb`, `4` Multi-Panel Figures)

Open [`services/fraud-ml/notebooks/day50_shap_explainability.ipynb`](../../../services/fraud-ml/notebooks/day50_shap_explainability.ipynb) in VS Code (`Python 3.10 (.venv NOVARIS fraud-ml)` kernel, `13` cells, `608,886` bytes, `0` errors) to explore all four embedded figures visually:

| Figure # | Notebook Cell | Visual Chart Architecture | Key Pedagogical Takeaway Visible in Plot |
| :---: | :---: | :--- | :--- |
| **Figure 1** | **Cell 6** | **Side-by-Side Horizontal Waterfall Bars** (`Fraud row541` vs `Legit row0`) | Shows crimson risk-increasing `V14 (+5.856 / +46.72 pp)` + `V17 (+14.16 pp)` + `V10 (+11.44 pp)` driving `row541` to `98.94%`, vs teal `-0.731` pulling `row0` below prior `0.04%` to `0.01%`! |
| **Figure 2** | **Cell 8** | **Grouped Horizontal Bar (`All` vs `Frauds`) + `Mean \|SHAP\|` vs `XGBoost Gain` Scatter** | Visually exposes **Tree Gain Inconsistency**: `V4` leaps from `3.11%` Gain share to **`12.14%` Mean `\|SHAP\|`** (`4x` stronger than Gain suggests), while `V14` dominates frauds (`4.34` mean log-odds)! |
| **Figure 3** | **Cell 10** | **`18,500`-Point Identity Scatter (`y = x`) + `log10(\|diff\|)` Histogram** | Confirms every single attribution across `500 × 37 = 18,500` cells lies cleanly on $y = x$, with 100% of error bars sitting strictly left of `-5.0 log10` (`1e-5` gate, `max = 2.75e-6`, `additivity = 1.78e-14`)! |
| **Figure 4** | **Cell 12** | **250-Request Empirical CDF + P99 Component Latency Bar Chart** | Compares `C++ ORT`, `Numba TreeSHAP`, `FastAPI E2E`, and `ASGI Loopback` curves right next to the red `12.0 ms` vertical SLA wall — `100.00%` of requests finish inside the safe left zone! |

---

## 19. Alternative XAI Methods Compared: Exact `TreeSHAP` vs `KernelSHAP`, `LinearSHAP`, `LIME` & Permutation Importance

Why did NOVARIS invest Day 50 building `TreePathDependent` `TreeSHAP` rather than plugging in `LIME`, `KernelSHAP`, or `XGBoost Gain`? Look at the complete quantitative architecture comparison:

| Method | Exact Shapley Axioms? | Runtime Speed Per Payment (`M=37`) | Deterministic Across Calls? | Local + Global Unified? | Fits `< 12 ms` Live API SLA? |
| :--- | :---: | :---: | :---: | :---: | :---: |
| **`LIME` (`Tabular`)** | ❌ No (`Efficiency` violated) | `~50–180 ms` (`5,000` perturbations) | ❌ Noisy (`seed` sensitive) | Local only | ❌ **FAIL** (breaks SLA `4–15x`) |
| **`KernelSHAP`** | ⚠️ Approximate weighted WLS | `~120–400 ms` (`nsamples=200+`) | ⚠️ Sampling variance | ⚠️ Approximate | ❌ **FAIL** (`10–35x` over budget) |
| **`XGBoost Split Gain`** | ❌ Inconsistent globally | `0 ms` (static dict) | ✅ Yes | ❌ Global only (no per-tx!) | ❌ Fails regulatory `ECOA` local rules |
| **`LinearSHAP`** | ✅ Exact ONLY for linear/logistic | `< 0.05 ms` | ✅ Yes | ✅ Yes | ❌ Only works on linear Day 44 model (`2,255` FPs!) |
| **NOVARIS `Iterative Numba TreeSHAP` (`Day 50`)** | ✅ **EXACT (`1.78e-14`)** | **`~0.35 ms` (`P99 0.9486 ms` E2E)** | ✅ **100% Deterministic** | ✅ **Unified Local + Global** | ✅ **PASS (`100.0%` under `< 12 ms`!)** |

---

## 20. Complete Live Verification Transcript & 7-Step Beginner-to-Principal Oral Defense Blueprint

### 20.1 Verbatim Observed Output From Final Full Gate (`verify_day50_shap.ps1`)

```text
========================================================================
 NOVARIS Phase 4 - Day 50 Exact SHAP Explainability Verification
========================================================================
[1/5] Running COMPLETE Phase 4 pytest suite (Days 43-50)...
======================= 42 passed, 2 warnings in 48.20s =======================

[2/5] Running Day 50 SHAP Parity & Global Importance Certifier (cli_shap)...
 Dataset        : kaggle-csv:creditcard.csv (evaluated N=500)
 SHAP Engine    : numba-lundberg-treeshap (100 trees)
 Base Prior     : phi_0 = -7.858410 (0.0386%)
 [PASS] D50-AST-01: Scanned main.py, onnx_serving.py, shap_explainer.py -> leaked_imports=[]
 [PASS] D50-MATH-02: N=500 (142 frauds) | max|diff vs shap|=2.75e-06 | max|diff vs xgb|=2.75e-06 | max_add_err=1.78e-14
 [PASS] D50-GLOB-03: #1 Global Driver=V14 (mean|SHAP|=1.7183, 27.5% share | Fraud mean|SHAP|=4.3394)
 [PASS] D50-HTTP-04: Scored=200 | 100% explainable=True | Server E2E (ORT+SHAP) Mean=0.453ms, P99=0.949ms (<12ms) | SLA=100.00%
 Overall Gate   : ALL_PASSED (Every score has explainable factors.)

[3/5] Booting live Uvicorn server (ONNX + TreeSHAP) on http://127.0.0.1:18090 ...
  GET /ready -> onnx_loaded=True, shap_loaded=True, sha256=fde725299700db6f...
  POST /v1/score   -> risk=98.3624% decision=DECLINED | top1=V14 (50.44 pp) | shap_ms=0.1771
  POST /v1/explain -> 37/37 features explained | top_k=7 | additivity_err=1.066E-14

[4/5] Auditing all Phase 4 Jupyter notebooks (0 cell errors)...
Notebooks verified clean: 7/7 (day44..day50, err=0)

[5/5] Final Day 50 Outcome & SLA Audit...
  Parity Gate  : max_diff_vs_shap=2.752E-06 (<= 1e-5) | max_add_err=1.776E-14
  Latency SLA  : Server E2E Mean=0.4533ms | Server E2E P99=0.9486ms (< 12.0ms) | Compliance=100.0%
========================================================================
 STATUS: DAY_50_SHAP_EXPLAINABILITY_VERIFIED (Every score has explainable factors.)
========================================================================
```

### 20.2 Seven-Step Beginner-to-Principal Oral Defense Blueprint (`Day 50`)

1. *"Why did NOVARIS need Day 50 after achieving sub-millisecond ONNX scoring on Day 48?"* -> Financial regulators (`ECOA`, `GDPR Art. 22`) and `fraud_reviews` analysts reject opaque numeric scores like `"98.94%"`; every automated decline needs specific mathematical reasons.
2. *"How does SHAP differ from XGBoost Split Gain or LIME?"* -> Only Shapley attribution satisfies Efficiency ($\phi_0 + \sum \phi_j = f(x)$), Symmetry, Dummy, and Additivity simultaneously — fixing Gain's `V4` inconsistency (`3.11%` Gain vs `12.14%` Mean `|SHAP|`) and eliminating LIME's randomness.
3. *"How did we beat $2^{37} = 137.4$ billion coalition evaluations inside a `< 12 ms` payment API?"* -> By implementing Lundberg's exact `O(T·L·D²)` `TreePathDependent` polynomial dynamic programming inside `app/shap_explainer.py`, dropping runtime to `~0.35 ms`.
4. *"How did we keep `shap`, `xgboost`, `pandas`, and `sklearn` completely out of production serving?"* -> Static `ast.parse()` proves zero research libraries exist inside `main.py`, `onnx_serving.py`, or `shap_explainer.py`; JSON trees load once into contiguous `NumPy` buffers.
5. *"What two subtle systems bugs did exhaustive 500-row & FastAPI thread testing uncover today?"* -> Replacing recursive `@njit(cache=True)` with bounded iterative DFS eliminated Windows AnyIO SEH faults (`0xC0000005`), and casting split thresholds `C` to IEEE `float32` eliminated the `$0.77` boundary drift (`0.361 -> 2.75e-6`).
6. *"What proves mathematical correctness?"* -> Across `500` holdout rows (`142` frauds), max error vs BOTH official `shap.TreeExplainer` AND native `xgb pred_contribs=True` is **`2.75e-06`**, and max Efficiency error is **`1.78e-14`**.
7. *"What is the measured production cost?"* -> Including full synchronous TreeSHAP on **100%** of `/v1/score` calls (`stub` & `onnx-runtime`) plus `/v1/explain`, Server E2E Mean is **`0.4533 ms`** and **P99 is `0.9486 ms`** (`100.0%` compliant under `12.0 ms` SLA)!

---

## 21. Complete Verbatim Pytest Suite & Live CI Gate Script Reference (`test_day50_shap.py`, `verify_day50_shap.{ps1,sh}`)

Below are the exact executable assertions and Windows/Linux verification gates created today so every regression run proves Day 50 mathematically from cold boot through live TCP HTTP traffic.

### 21.1 Automated Pytest Harness (`services/fraud-ml/tests/test_day50_shap.py#L86-L285`)

```python
def test_day50_ast_excludes_training_and_shap_libs_from_serving() -> None:
    """Live Day 50 runtime (`main.py`, `onnx_serving.py`, `shap_explainer.py`) imports zero ML trainers."""
    root = _service_root()
    # Parse source ASTs statically without importing them so container slimness stays guaranteed.
    leaked = audit_serving_ast_excludes_training_imports(
        root / "app",
        target_files=("main.py", "onnx_serving.py", "shap_explainer.py"),
    )
    assert leaked == [], f"Unexpected training/research imports in serving runtime: {leaked}"


def test_day50_shap_efficiency_additivity_and_baseline_math() -> None:
    """Verify Efficiency Axiom (`phi_0 + sum(phi_j) == margin`) and Numba==Python parity."""
    cfg = _day50_onnx_shap_settings()
    engine = load_verified_shap_engine(cfg)

    assert engine.tree_count == 100
    assert -8.5 < engine.base_margin < -7.0
    assert 0.01 < engine.baseline_risk_pct < 0.15

    # Construct an explicit IEEE-754 `$0.77` boundary vector to guard against float64 JSON split drift.
    boundary_vec = np.zeros(len(KAGGLE_MODEL_FEATURE_ORDER), dtype=np.float32)
    boundary_vec[KAGGLE_MODEL_FEATURE_ORDER.index("Amount")] = np.float32(0.77)
    boundary_vec[KAGGLE_MODEL_FEATURE_ORDER.index("amount_log1p")] = np.float32(np.log1p(0.77))
    fraud_vec = _sample_canonical_fraud_vector()
    probes = [
        np.zeros(len(KAGGLE_MODEL_FEATURE_ORDER), dtype=np.float32),
        boundary_vec,
        fraud_vec,
    ]

    for vec in probes:
        comp = compute_shap_explanation(engine, vec, top_k=5)
        assert comp.additivity_error <= 1e-10
        assert len(comp.top_factors) == 5
        assert len(comp.shap_values) == 37
        assert "baseline=" in comp.explanation_summary
        assert "top drivers:" in comp.explanation_summary

        py_phi = _explain_pure_python(
            engine.left_children, engine.right_children, engine.split_indices,
            engine.split_conditions, engine.base_weights, engine.sum_hessian,
            vec, len(KAGGLE_MODEL_FEATURE_ORDER),
        )
        if _explain_numba_batch is not None:
            nb_phi = _explain_numba_batch(
                engine.left_children, engine.right_children, engine.split_indices,
                engine.split_conditions, engine.base_weights, engine.sum_hessian,
                vec, len(KAGGLE_MODEL_FEATURE_ORDER),
            )
            assert float(np.max(np.abs(nb_phi - py_phi))) <= 1e-10


def test_day50_every_score_and_explain_route_ships_explainable_factors() -> None:
    """Every prediction in both `day43-stub` & `onnx-runtime` modes ships SHAP feature factors."""
    stub_app = create_app(custom_settings=Settings(environment="test", model_mode="day43-stub"))
    with TestClient(stub_app) as stub_client:
        r_stub = stub_client.post(
            "/v1/score",
            json={
                "transaction_id": "stub-shap-01",
                "account_id": "acct-stub",
                "amount_cents": 1_500_000,
                "velocity_5m": 12,
                "device_trust": "untrusted",
            },
        )
        assert r_stub.status_code == 200
        d_stub = r_stub.json()
        assert len(d_stub["explanation_factors"]) >= 3
        assert "baseline=" in d_stub["explanation_summary"]
        assert "X-Explain-Time-Ms" in r_stub.headers

    cfg = _day50_onnx_shap_settings()
    live_app = create_app(custom_settings=cfg)
    fraud_vec = _sample_canonical_fraud_vector()
    with TestClient(live_app) as client:
        ready = client.get("/ready").json()
        assert ready["ready"] is True
        assert ready["onnx_loaded"] is True
        assert ready["shap_loaded"] is True

        r_score = client.post(
            "/v1/score",
            json={
                "transaction_id": "onnx-shap-fraud-01",
                "account_id": "acct-fraud-check",
                "amount_cents": 100,
                "velocity_5m": 4,
                "device_trust": "trusted",
                "features": [round(float(x), 6) for x in fraud_vec.tolist()],
            },
        )
        assert r_score.status_code == 200
        assert "X-Explain-Time-Ms" in r_score.headers
        scored = r_score.json()
        assert scored["risk_score"] > 90.0
        assert scored["decision"] == "DECLINED"
        assert len(scored["explanation_factors"]) == 5
        assert scored["shap_additivity_error"] <= 1e-5
        assert scored["explanation_factors"][0]["feature"] == "V14"

        r_exp = client.post(
            "/v1/explain",
            json={
                "payload": {
                    "transaction_id": "onnx-shap-explain-01",
                    "account_id": "acct-fraud-check",
                    "amount_cents": 100,
                    "features": [round(float(x), 6) for x in fraud_vec.tolist()],
                },
                "top_k": 10,
            },
        )
        assert r_exp.status_code == 200
        explained = r_exp.json()
        assert len(explained["top_factors"]) == 10
        assert len(explained["all_shap_values"]) == 37
        assert explained["shap_additivity_error"] <= 1e-5
        assert explained["input_fidelity"] == "exact-vector-37d"
```

### 21.2 Complete Verbatim PowerShell Live Uvicorn & CI Gate (`scripts/fraud_ml/verify_day50_shap.ps1#L1-L144`)

```powershell
$ErrorActionPreference = "Stop"

$RepoRoot = (Resolve-Path (Join-Path $PSScriptRoot "..\..")).Path
$ServiceDir = Join-Path $RepoRoot "services\fraud-ml"
$VenvPython = Join-Path $ServiceDir ".venv\Scripts\python.exe"
$PyCmd = if (Test-Path $VenvPython) { $VenvPython } else { "python" }
$Port = 18090
$BaseUrl = "http://127.0.0.1:$Port"
$MetricsJson = Join-Path $ServiceDir "reports\day50_shap_metrics.json"
$ReportMd = Join-Path $ServiceDir "reports\day50_shap_report.md"

Push-Location $ServiceDir
$uvicornProc = $null
try {
    & $PyCmd -m pytest -v
    if ($LASTEXITCODE -ne 0) { throw "Phase 4 pytest suite failed with exit code $LASTEXITCODE" }

    & $PyCmd -m app.cli_shap --samples 500 --requests 200
    if ($LASTEXITCODE -ne 0) { throw "python -m app.cli_shap failed with exit code $LASTEXITCODE" }

    $uvicornArgs = @("-m", "uvicorn", "app.main:app", "--host", "127.0.0.1", "--port", "$Port", "--log-level", "warning")
    $uvicornProc = Start-Process -FilePath $PyCmd -ArgumentList $uvicornArgs -WorkingDirectory $ServiceDir -PassThru -WindowStyle Hidden

    $readyOk = $false
    for ($i = 0; $i -lt 45; $i++) {
        Start-Sleep -Milliseconds 300
        try {
            $readyResp = Invoke-RestMethod -Uri "$BaseUrl/ready" -Method Get -TimeoutSec 2
            if ($readyResp.ready -and $readyResp.onnx_loaded -and $readyResp.shap_loaded) { $readyOk = $true; break }
        } catch {}
    }
    if (-not $readyOk) { throw "Uvicorn ONNX+SHAP server failed readiness probe at $BaseUrl/ready" }

    $scoreBody = @{
        transaction_id = "day50-live-tcp-smoke"; account_id = "acct-live-ci"
        amount_cents = 150000; velocity_5m = 8; velocity_1h = 15; device_trust = "untrusted"
        ip_latitude = 35.6762; ip_longitude = 139.6503
    } | ConvertTo-Json
    $liveScore = Invoke-RestMethod -Uri "$BaseUrl/v1/score" -Method Post -ContentType "application/json" -Body $scoreBody -TimeoutSec 5
    if (-not $liveScore.explanation_factors -or $liveScore.explanation_factors.Count -lt 1) {
        throw "Live HTTP POST /v1/score did not return populated explanation_factors!"
    }

    $explainBody = @{
        payload = @{ transaction_id = "day50-live-explain-smoke"; account_id = "acct-live-ci"; amount_cents = 150000; velocity_5m = 8; device_trust = "untrusted" }
        top_k = 7
    } | ConvertTo-Json -Depth 4
    $liveExplain = Invoke-RestMethod -Uri "$BaseUrl/v1/explain" -Method Post -ContentType "application/json" -Body $explainBody -TimeoutSec 5
    $shapPropCount = @($liveExplain.all_shap_values.PSObject.Properties).Count
    $topFactorCount = @($liveExplain.top_factors).Count
    if ($shapPropCount -ne 37 -or $topFactorCount -ne 7) {
        throw "Live HTTP POST /v1/explain expected 37 SHAP values & 7 top factors, got $shapPropCount / $topFactorCount!"
    }
} finally {
    if ($null -ne $uvicornProc -and -not $uvicornProc.HasExited) {
        Stop-Process -Id $uvicornProc.Id -Force -ErrorAction SilentlyContinue
    }
    Pop-Location
}
```

---

## 22. Complete Verbatim Offline Parity CLI Runner (`app/cli_shap.py#L230-L495`) & Pure-Python Fallback Kernel (`#L360-L435`)

### 22.1 Portable Pure-Python Fallback Engine (`app/shap_explainer.py#L360-L435`)

Even in ultra-minimal Alpine/distroless containers without `numba`/`llvmlite`, `_explain_pure_python` runs the exact identical recursive Lundberg algorithm (`4.441e-16` parity against LLVM Numba):

```python
def _explain_pure_python(
    L: np.ndarray, R: np.ndarray, F: np.ndarray, C: np.ndarray,
    V: np.ndarray, H: np.ndarray, x: np.ndarray, n_features: int,
) -> np.ndarray:
    """Zero-dependency pure-Python exact Lundberg TreeSHAP fallback when Numba isn't installed."""
    phi = np.zeros(n_features, dtype=np.float64)
    x_list = [float(v) for v in x.tolist()]

    def unwind(mf, mz, mo, mw, idx):
        d = len(mf) - 1
        uf, uz, uo = mf[:idx] + mf[idx + 1 :], mz[:idx] + mz[idx + 1 :], mo[:idx] + mo[idx + 1 :]
        uw = [0.0] * d
        dp1 = float(d + 1)
        pz, po = mz[idx], mo[idx]
        rem = mw[d]
        if po != 0.0:
            for k in range(d - 1, -1, -1):
                wk = rem * dp1 / (po * float(k + 1))
                uw[k] = wk
                rem = mw[k] - pz * wk * float(d - k) / dp1
        else:
            for k in range(d - 1, -1, -1):
                uw[k] = (mw[k] * dp1) / (pz * float(d - k))
        return uf, uz, uo, uw

    for ti in range(L.shape[0]):
        lt, rt, ft, ct, vt, ht = (
            L[ti].tolist(), R[ti].tolist(), F[ti].tolist(),
            C[ti].tolist(), V[ti].tolist(), H[ti].tolist(),
        )

        def walk(j, mf, mz, mo, mw, pz, po, pi):
            d = len(mf)
            nf, nz, no = mf + [pi], mz + [pz], mo + [po]
            nw = [0.0] * (d + 1)
            nw[0] = 1.0 if d == 0 else 0.0
            dp1 = float(d + 1)
            for i in range(d - 1, -1, -1):
                wi = mw[i]
                nw[i + 1] += po * wi * float(i + 1) / dp1
                nw[i] = pz * wi * float(d - i) / dp1
            if lt[j] < 0:
                val = vt[j]
                for i in range(1, d + 1):
                    _, _, _, uw = unwind(nf, nz, no, nw, i)
                    phi[nf[i]] += sum(uw) * (no[i] - nz[i]) * val
                return
            feat_idx = ft[j]
            hot, cold = (lt[j], rt[j]) if x_list[feat_idx] < ct[j] else (rt[j], lt[j])
            iz, io = 1.0, 1.0
            for k in range(1, d + 1):
                if nf[k] == feat_idx:
                    iz, io = nz[k], no[k]
                    nf, nz, no, nw = unwind(nf, nz, no, nw, k)
                    break
            cw = ht[j]
            walk(hot, nf, nz, no, nw, iz * ht[hot] / cw, io, feat_idx)
            walk(cold, nf, nz, no, nw, iz * ht[cold] / cw, 0.0, feat_idx)

        walk(0, [], [], [], [], 1.0, 1.0, -1)
    return phi
```

### 22.2 Parity Cross-Validation Oracle Stage (`app/cli_shap.py#L277-L367`)

```python
    # Reference 1: Official `shap.TreeExplainer` (Lundberg TreePathDependent)
    ref_explainer = shap.TreeExplainer(booster)
    t_shap_ns = time.perf_counter_ns()
    ref_shap_values = np.asarray(ref_explainer.shap_values(X_eval), dtype=np.float64)
    if ref_shap_values.ndim == 3:
        ref_shap_values = ref_shap_values[:, :, 1]
    ref_base_value = float(np.asarray(ref_explainer.expected_value).ravel()[-1])

    # Reference 2: Official C++ XGBoost `pred_contribs=True` (37 feature columns + col[37] bias)
    dmat = xgb.DMatrix(X_eval, feature_names=list(KAGGLE_MODEL_FEATURE_ORDER))
    xgb_contribs_full = np.asarray(booster.predict(dmat, pred_contribs=True), dtype=np.float64)
    xgb_contribs_phi = xgb_contribs_full[:, : len(KAGGLE_MODEL_FEATURE_ORDER)]
    xgb_contribs_bias = float(xgb_contribs_full[0, -1])

    # Runtime engine across identical `X_eval` rows
    runtime_phi = np.zeros_like(ref_shap_values, dtype=np.float64)
    max_additivity_err = 0.0
    for row_idx in range(len(X_eval)):
        comp = compute_shap_explanation(runtime_engine, X_eval[row_idx], top_k=5)
        for col_idx, feat_name in enumerate(runtime_engine.feature_names):
            runtime_phi[row_idx, col_idx] = comp.shap_values[feat_name]
        max_additivity_err = max(max_additivity_err, float(comp.additivity_error))

    max_diff_vs_shap = float(np.max(np.abs(runtime_phi - ref_shap_values)))
    max_diff_vs_xgb = float(np.max(np.abs(runtime_phi - xgb_contribs_phi)))
```

---

## 23. Executed Day 50 Interactive Notebook Cell-by-Cell Guide (`day50_shap_explainability.ipynb` Cells `1–12`)

Every code cell inside [`services/fraud-ml/notebooks/day50_shap_explainability.ipynb`](../../../services/fraud-ml/notebooks/day50_shap_explainability.ipynb) automatically resolves `.venv` packages cleanly across any Jupyter launch mode (`VS Code`, `nbconvert`, `JupyterLab`) and produces clean beginner tables + figures:

```python
# Cell 1 (Self-Resolving Kernel Environment Guard)
_BASE = next((p for p in (Path('.'), Path('..')) if (p / 'app').exists()), Path('..')).resolve()
_VENV = _BASE / '.venv' / 'Lib' / 'site-packages'
for _p in (_VENV, _BASE):
    if _p.exists() and str(_p) not in sys.path: sys.path.insert(0, str(_p))
```

* **Cells `2–3`:** Runs `run_day50_shap_certification(sample_rows=500, http_burst_requests=200)` and prints the 4-stage Pandas scorecard (`D50-AST-01 .. D50-HTTP-04`).
* **Cells `4–5` (`Figure 1`):** Plots side-by-side Local Waterfalls for real Fraud (`98.94%`, `DECLINED`) vs Legit (`0.01%`, `CLEARED`).
* **Cells `6–7` (`Figure 2`):** Plots Cohort vs Fraud-only `Mean |SHAP|` bars alongside `Mean |SHAP| Share %` vs `XGBoost Split Gain Share %`.
* **Cells `8–9` (`Figure 3`):** Plots all `18,500` feature attributions (`y = x` scatter + `log10` error distribution relative to the red `1e-5` gate).
* **Cells `10–11` (`Figure 4`):** Benchmarks `250` sequential live HTTP `POST /v1/score` calls (`C++ ORT` + `Numba TreeSHAP`) and plots Empirical CDF & P99 headroom against NOVARIS's `12.0 ms` SLA line!

---

## 24. Day 50 Final Architectural Audit & Cumulative Ledger-to-AI Sign-Off

Every requirement across NOVARIS **Phases 1–4** stands verified cleanly together heading into the remainder of Week 8:
1. **Ledger & Security Foundations (`Phase 1`):** Double-entry SQL ledger, HMAC-SHA256 gateway, & Day 5 schema (`migrations/002_fraud_and_features.sql` ready for Day 52/53 `fraud_reviews` & `feature_snapshots`).
2. **Event Streaming & Feature Store (`Phase 2`):** Kafka KRaft topics + Go Redis ZSET sliding windows locked bit-for-bit to Feast `feast-novaris-v1.0` (`schema_sha256 = e4daf486...`).
3. **Concurrency & Circuit-Breaker Resilience (`Phase 3`):** `10x` zero-race certification + `ResilientFraudScorer` (`internal/resilience`).
4. **Adaptive Fraud AI & Exact XAI (`Phase 4 Days 43–50`):** Calibrated `XGBoost -> float32 ONNX -> Pre-warmed C++ ORT -> Iterative Lundberg TreeSHAP`, running at **`0.4533 ms` Mean / `0.9486 ms` P99 (`< 12 ms` SLA)**, proving **`2.75e-6`** exact mathematical identity against `shap.TreeExplainer` & `xgb pred_contribs=True`, and shipping explainable feature factors on **100% of predictions**!

---

## 25. Full Data Science Bridge (`Day 44 -> Day 46 -> Day 50`): How Second-Order XGBoost Gradients & Hessians Power Zero-Dataset TreeSHAP

To truly master why Day 50 works **without loading `creditcard.csv` or any background dataset at runtime**, you must connect **Day 46's XGBoost second-order Newton optimization mathematics** directly to **Day 50's TreeSHAP cover ratios**!

### 25.1 Inside Day 46's Binary Cross-Entropy Booster (`models/xgb_fraud_baseline_v1.json`)

When Day 46 (`app/train_baseline.py`) fit our `100`-tree `XGBClassifier` on the deduplicated Kaggle training matrix ($N_{\text{train}} = 198,608$ transactions), every sample $i$ minimized **Binary Log-Loss (Cross-Entropy)**:

$$\mathcal{L}(y_i, \hat{z}_i) = -y_i \ln(\hat{p}_i) - (1 - y_i)\ln(1 - \hat{p}_i), \qquad \hat{p}_i = \sigma(\hat{z}_i) = \frac{1}{1 + e^{-\hat{z}_i}}$$

Instead of plain first-order gradient descent, XGBoost expands $\mathcal{L}$ via a **second-order Taylor polynomial** at step $t$:

$$\mathcal{L}^{(t)} \approx \sum_{i=1}^{N} \Big[ g_i f_t(x_i) + \frac{1}{2} h_i f_t(x_i)^2 \Big] + \Omega(f_t)$$

Look closely at those two calculus derivatives stored implicitly inside every node of `xgb_fraud_baseline_v1.json`:
1. **First-order Gradient ($g_i$):**
   $$g_i = \frac{\partial \mathcal{L}(y_i, \hat{z}_i)}{\partial \hat{z}_i} = \hat{p}_i - y_i$$
   This is the signed residual error (`predicted probability minus true label 0/1`).
2. **Second-order Hessian ($h_i$, called `cover` / `sum_hessian` in XGBoost JSON!):**
   $$h_i = \frac{\partial^2 \mathcal{L}(y_i, \hat{z}_i)}{\partial \hat{z}_i^2} = \hat{p}_i (1 - \hat{p}_i)$$
   Notice what $h_i$ measures statistically: the **local curvature / informational weight** of sample $i$! When XGBoost saves `sum_hessian` at every internal node $j$ and leaf $l$:
   $$H_j = \sum_{i \in \text{node } j} h_i = H_{\text{left}(j)} + H_{\text{right}(j)}$$

### 25.2 Why `sum_hessian` Eliminates Background Data From Day 50 Serving

Look back at `app/shap_explainer.py#L312` & `#L509`:
```python
r_left  = float(hess[l_idx]) / float(hess[node_idx])
r_right = float(hess[r_idx]) / float(hess[node_idx])
```
**This is the bridge beginners miss:**
- Because $H_{\text{node}} = H_{\text{left}} + H_{\text{right}}$ strictly conserves total Hessian curvature weight down every split from root to leaf, the JSON tree file itself already preserves the exact statistical proportion of training mass passing down every Left and Right branch!
- So when `TreePathDependent` SHAP needs $\mathbb{E}[f_t(X) \mid X_S = x_S]$ for missing features, it does NOT touch disk, does NOT scan `creditcard.csv`, and does NOT hold a 500-row sample matrix in RAM — it splits expectation down `(r_left, r_right)` in pure registers!
- Even better: remember why **Collinearity / Feature Correlation** works cleanly too:
  - Day 46 computed optimal regularized leaf weights $w_l^* = -\frac{\sum_{i \in l} g_i}{\sum_{i \in l} h_i + \lambda}$.
  - Day 47 compiled those thresholds + leaves into float32 ONNX `TreeEnsembleClassifier`.
  - Day 50 parses those exact same thresholds (`float32`), leaf values (`base_weights`), and node `sum_hessian` arrays into `NumPy`, guaranteeing **`100.000%` structural parity** between probability scoring (ONNX) and attribution (TreeSHAP)!

---

## 26. Complete `3`-Player Permutation & Coalition Proof (`M = 3`: Proving Permutation Averaging Equals Subset Weighing Identically)

Let's prove cleanly by full hand enumeration with **$M = 3$ features** `{A = V14, B = V17, C = Amount}` that **Permutation Arrival Averaging** gives the **EXACT same vector** as **Shapley Subset Formula**!

Suppose on a specific transaction, adding coalitions increases risk log-odds as follows (`v(S)` characteristic function):
* $v(\emptyset) = -7.86$ (global base prior)
* $v(\{A\}) = -1.50$, $v(\{B\}) = -6.00$, $v(\{C\}) = -7.50$
* $v(\{A,B\}) = +2.20$, $v(\{A,C\}) = -1.00$, $v(\{B,C\}) = -5.50$
* $v(\{A,B,C\}) = +3.10$ (total prediction margin)

### Method 1: Permutations ($3! = 6$ Arrival Orders)

Imagine players $A, B, C$ entering an empty room in all $6$ equally likely orders (`probability 1/6 each`):

| Order Sequence | `A (V14)` Enters After | `A`'s Marginal Gain | `B (V17)` Marginal Gain | `C (Amount)` Marginal Gain | Sum of Gains (`+ v(\emptyset) = +3.10`) |
| :---: | :---: | :---: | :---: | :---: | :---: |
| **`(A, B, C)`** | $\emptyset$ | $-1.50 - (-7.86) = \mathbf{+6.36}$ | $+2.20 - (-1.50) = \mathbf{+3.70}$ | $+3.10 - 2.20 = \mathbf{+0.90}$ | $+10.96$ |
| **`(A, C, B)`** | $\emptyset$ | $-1.50 - (-7.86) = \mathbf{+6.36}$ | $+3.10 - (-1.00) = \mathbf{+4.10}$ | $-1.00 - (-1.50) = \mathbf{+0.50}$ | $+10.96$ |
| **`(B, A, C)`** | $\{B\}$ | $+2.20 - (-6.00) = \mathbf{+8.20}$ | $-6.00 - (-7.86) = \mathbf{+1.86}$ | $+3.10 - 2.20 = \mathbf{+0.90}$ | $+10.96$ |
| **`(B, C, A)`** | $\{B,C\}$ | $+3.10 - (-5.50) = \mathbf{+8.60}$ | $-6.00 - (-7.86) = \mathbf{+1.86}$ | $-5.50 - (-6.00) = \mathbf{+0.50}$ | $+10.96$ |
| **`(C, A, B)`** | $\{C\}$ | $-1.00 - (-7.50) = \mathbf{+6.50}$ | $+3.10 - (-1.00) = \mathbf{+4.10}$ | $-7.50 - (-7.86) = \mathbf{+0.36}$ | $+10.96$ |
| **`(C, B, A)`** | $\{B,C\}$ | $+3.10 - (-5.50) = \mathbf{+8.60}$ | $-5.50 - (-7.50) = \mathbf{+2.00}$ | $-7.50 - (-7.86) = \mathbf{+0.36}$ | $+10.96$ |
| **Average (`/ 6`)** | **Exact $\phi_j$** | **`+7.4367`** | **`+2.9367`** | **`+0.5867`** | **`+10.9600`** |

### Method 2: Shapley Subset Formula For Player `A`

$$\phi_A = \frac{0!2!}{3!}[v(\{A\}) - v(\emptyset)] + \frac{1!1!}{3!}[v(\{A,B\}) - v(\{B\})] + \frac{1!1!}{3!}[v(\{A,C\}) - v(\{C\})] + \frac{2!0!}{3!}[v(\{A,B,C\}) - v(\{B,C\})]$$

Plug in the exact numbers:
$$\phi_A = \frac{1}{3}(6.36) + \frac{1}{6}(8.20) + \frac{1}{6}(6.50) + \frac{1}{3}(8.60) = 2.1200 + 1.3667 + 1.0833 + 2.8667 = \mathbf{+7.4367} \quad \checkmark$$

Notice: **`-7.86 + 7.4367 + 2.9367 + 0.5867 = +3.1000` (`0.0` Efficiency error!)** — **every permutation sum equals total prediction delta, and both formulas agree to infinite precision!** Notice ALSO why interactions matter: `A` gets **both** its solo surge (`+6.36`) AND its synergy when paired with `B` (`+8.20`) and `{B,C}` (`+8.60`) symmetrically averaged!

---

## 27. Sigmoid Sensitivity Calculus & Why Probability Margins Compress Near `0%` and `100%`

Beginners often ask: *"Why did `V14 = -0.3112` on `row0` (`score = 0.0096%`) move log-odds by `-0.731` yet probability changed by only **`-0.02 pp`**, whereas on `row541` (`score = 98.94%`), `+5.856` log-odds jumped risk by **`+46.72 pp`**?"*

The answer comes straight from differentiating the logistic sigmoid link function:

$$p(z) = \sigma(z) = \frac{1}{1 + e^{-z}} \quad \Longrightarrow \quad \frac{dp}{dz} = p(z)\big(1 - p(z)\big)$$

Look at the slope $\frac{dp}{dz}$ at three operational regimes inside NOVARIS:

| Operating Zone | Margin `z` | Fraud Probability `p` | Local Derivative `dp/dz = p(1 - p)` | Physical Meaning of `+1.0` Logit Shift |
| :--- | :---: | :---: | :---: | :--- |
| **Safe Baseline (`row0`)** | `-9.25` | `0.0096%` (`0.0001`) | **`0.0001`** (`flat!`) | Adding `+1.0` logit barely nudges risk (`0.01% -> 0.03%`). Many bad signals must stack together! |
| **Decision Boundary (`ADR-0011` Review)** | `0.00` .. `+0.85` | `50%` .. `70%` | **`0.21 .. 0.25`** (**MAXIMUM sensitivity!**) | Every `+1.0` logit swings probability by `~21–25 pp`! Small feature drifts easily flip `CLEARED <-> REVIEW`. |
| **Confirmed Fraud (`row541`)** | `+4.54` | `98.94%` (`0.9894`) | **`0.0105`** (`saturates!`) | Adding extra redundant clues stays near `99.6%` (`ceiling saturation`). |

**Why this matters in code (`app/shap_explainer.py#L635-L642`):**
Because tree leaf predictions add strictly in **log-odds (`z`)** — NOT directly in **percentage probability (`p`)** — SHAP values $\phi_j$ must be computed cleanly in log-odds space so $\phi_0 + \sum \phi_j = z$ holds to machine precision (`1.78e-14`), and **only after** exact computation do we scale $\Delta P_{\text{total}} = \text{risk\_score} - \text{baseline\_risk\_pct}$ proportionally across $(\phi_1 \dots \phi_{37})$ into human percentage points (`pp`)!

---

## 28. FinTech Payment Fraud Domain Encyclopedia: Decoding PCA `V1..V28`, `$0.00` Carding Probes & Nocturnal Velocity Rings via SHAP

In anonymized banking datasets (like Kaggle European Cardholders `creditcard.csv`), PCA components `V1..V28` protect cardholder PII under GDPR privacy rules while Day 45 domain transformations recover raw payment mechanics. Here is how fraud analysts at a payment processor interpret NOVARIS's real SHAP outputs:

### 28.1 Behavioral Signature Anatomy (`row541` Fraud vs `row0` Normal)

| Signal Group | Feature(s) | Typical Legit Pattern | Fraud Ring Pattern (`row541`) | Observed Day 50 SHAP Story |
| :--- | :--- | :--- | :--- | :--- |
| **Principal Anomaly Axis** | **`V14`, `V17`, `V10`, `V12`** | Tight near `0` (`-0.5 .. +1.0`) | Strongly negative spikes (`V14=-4.29, V17=-2.83, V10=-2.77, V12=-2.90`) | Combined **`+76.99 pp`** (`+9.65` log-odds!) upward surge (`78%` of fraud explanation!) |
| **Risk Elevation Contrast** | **`V4`, `V11`** | Low/moderate (`~-0.5 .. +1.4`) | Strongly positive (`V4=+4.00, V11=+3.20`) | Adds **`+11.71 pp`** extra log-odds lift confirming coordinated anomaly |
| **Card-Testing Probe** | **`is_zero_amount`, `Amount`, `amount_log1p`** | Routine `$22` median purchase (`$149.62` on `row0`) | **`$0.00` authorization test** checking whether stolen CVV/PAN is alive before large cashout! | Combined with extreme `V14`/`V4`, immediately flags `98.94% DECLINED` |
| **Circadian Clock Phase** | **`hour_sin`, `hour_cos`, `is_night_window`** | Daytime commerce (`08:00–21:00`) | Automated nocturnal bot burst (`01:00–05:00`) wrapping midnight cleanly via `(sin, cos)` | Ranks **`#8` globally (`mean\|SHAP\| = 0.1711`, `2.73%` share)** without midnight discontinuity! |

### 28.2 Translating PCA Signals Into Operational Fraud Ops Playbooks (`fraud_reviews`)

Look at why **`FEATURE_HUMAN_LABELS`** (`app/shap_explainer.py#L75-L155`) AND **`_format_gateway_human_label()`** bridge raw ML vectors to human operations cleanly:
- When a caller sends full offline PCA tensors (`exact-vector-37d`), Tier-2 model auditors see `Top Global Fraud Anomaly Component V14`, `Primary Card-Testing Signal V12`, `Cyclical Diurnal Clock Phase (Sine)`.
- When the live Go Gateway (`services/gateway`) sends compact real-time telemetry (`gateway-projected` — `amount_cents=150000`, `velocity_5m=8`, Tokyo coordinates `35.6762, 139.6503`, `device_trust="untrusted"`), `_format_gateway_human_label` dynamically decorates analyst labels with live context (`"Top Global Fraud Anomaly Component V14 (velocity_5m=8, geo_hop_risk=True, device=untrusted)"`)!

---

## 29. Deep Tech-Stack Anatomy From Scratch: How Every Library Works Under the Hood (`NumPy`, `Numba LLVM`, `ONNX Runtime`, `Pydantic v2 Rust`, `FastAPI ASGI`, `ast`, `shap`)

| Layer | Technology & Mechanism Under the Hood | Why Chosen for NOVARIS Day 50 | Common Pitfall Avoided |
| :--- | :--- | :--- | :--- |
| **HTTP Edge & Serialization** | **`FastAPI` + `Pydantic v2` (`pydantic-core` Rust)**: Parses JSON in native compiled Rust memory outside Python's slow object creation loops, running `gt=0` / `finite` validators automatically. | Rejects `$0.00` exploit / `NaN` vectors at perimeter (`422`) in `< 0.1 ms` & auto-generates OpenAPI schema for `/v1/score` and `/v1/explain`. | Unvalidated `NaN`/`Inf` slipping into tree `< split` comparisons (`float < NaN` evaluates silently `False`!). |
| **Inference Engine (`Probability`)** | **`onnxruntime` (`C++`)**: Loads pre-compiled static computational graph (`xgb_fraud_baseline_v1.onnx`) with sequential arena allocator & pre-warmed branch prediction. | Scores payment vectors in **`~0.06 ms` mean** completely decoupled from Python training dependencies. | Cold-boot latency spikes (prevented via `_lifespan` `warmup_iterations` BEFORE `/ready = 200`). |
| **Tree Array Storage (`XAI`)** | **`NumPy` C-Order Contiguous Buffers**: Packs irregular JSON trees into flat rectangular `int32`/`float32`/`float64` `[100, max_nodes]` blocks aligned cleanly inside L1/L2 CPU cache (`< 200 KB` total!). | Enables stride-1 vector access & zero-copy C pointers inside LLVM loops (`float32` splits match ORT bit-for-bit!). | Object-pointer chasing through nested Python `dict` trees (~30x slower + breaks Numba typing). |
| **JIT Compiler (`TreeSHAP`)** | **`Numba 0.68.1` + `llvmlite 0.50.0`**: Translates Python AST + NumPy arrays directly into LLVM Intermediate Representation -> native x86-64 AVX2 machine code. | Shrinks `100`-tree Lundberg `O(T·L·D²)` sweep from `~12–25 ms` Python bytecode down to **`~0.35 ms`**, fitting comfortably inside `< 12 ms` SLA! | Self-recursive `@njit(cache=True)` inside AnyIO threads (`0xC0000005` fault -> fixed by bounded iterative DFS + lock!). |
| **Dependency Firewall** | **Python stdlib `ast`**: Parses `.py` syntax trees cleanly without executing imports, inspecting every `Import` / `ImportFrom` node recursively. | Mathematically guarantees `main.py`, `onnx_serving.py`, and `shap_explainer.py` stay `100%` isolated from `shap` & `xgboost`. | Runtime `docker build` accidentally ballooning +800 MB with `pandas`/`scikit-learn`/`shap`/`scipy` inside scoring pods! |
| **Offline Verification Oracles** | **`shap v0.49.1` (`TreeExplainer`) + `XGBoost C++` (`pred_contribs=True`)**: Two independent compiled C++ Lundberg engines. | Proves runtime zero-dep kernel achieves **`2.75e-6`** exact parity across all `500` holdout rows (`142` frauds) & `$0.77` boundary! | Shipping untested hand-rolled math that drifts from true Shapley axioms on rare trees! |
| **Visual Analytics** | **`Matplotlib` + `Seaborn` (`Jupyter nbconvert`)**: Generates high-DPI (`130 DPI`) embedded PNG figures (`Waterfall`, `Global Share vs Gain`, `Parity Scatter`, `Latency ECDF`). | Lets beginners and stakeholders visually audit every theorem & P99 tail curve cleanly. | Unexecuted notebooks silently failing due to wrong kernel (`solved by Cell 1 .venv resolver`). |

---

## 30. Build-From-Scratch Beginner Sandbox: Understanding Exact SHAP in 40 Lines of Standalone Python

If you want to run a complete minimal **exact coalition Shapley calculator from scratch** on your laptop without loading `shap` or `xgboost`, paste this `40`-line self-contained Python educational demo and watch Axioms 1–4 appear before your eyes:

```python
import itertools, math

# Suppose we have 3 fraud features: V14, Velocity, Amount (all boolean active/inactive here for clarity)
FEATURES = ["V14", "Velocity", "Amount"]

def toy_fraud_score(coalition: frozenset[str]) -> float:
    """Characteristic payout function v(S) capturing non-linear V14 * Velocity fraud synergy!"""
    score = -7.85  # baseline log-odds phi_0
    if "V14" in coalition:
        score += 4.20
    if "Velocity" in coalition:
        score += 1.50
    if "Amount" in coalition:
        score += 0.30
    # Non-linear tree interaction term when BOTH V14 AND Velocity spike together:
    if "V14" in coalition and "Velocity" in coalition:
        score += 2.80
    return score

M = len(FEATURES)
shapley = {f: 0.0 for f in FEATURES}

for j in FEATURES:
    others = [f for f in FEATURES if f != j]
    for r in range(len(others) + 1):
        weight = math.factorial(r) * math.factorial(M - r - 1) / math.factorial(M)
        for subset in itertools.combinations(others, r):
            S = frozenset(subset)
            marginal = toy_fraud_score(S | {j}) - toy_fraud_score(S)
            shapley[j] += weight * marginal

phi_0 = toy_fraud_score(frozenset())
full_score = toy_fraud_score(frozenset(FEATURES))
print("phi_0:", round(phi_0, 4), "| Shapley:", {k: round(v, 4) for k, v in shapley.items()})
print("Efficiency Check (phi_0 + sum(phi) == full):", round(phi_0 + sum(shapley.values()), 6), "==", round(full_score, 6))
```

Look at what that small demo teaches immediately:
- Because of the `+2.80` interaction term shared equally between `V14` and `Velocity` (`+1.40` credit each!), `shapley['V14'] = 4.20 + 1.40 = 5.60`, `shapley['Velocity'] = 1.50 + 1.40 = 2.90`, `shapley['Amount'] = 0.30`!
- And `-7.85 + 5.60 + 2.90 + 0.30 == +0.95 == full_score`! Notice **`O(2^M)`** works for $M = 3$ (`8` subsets), whereas NOVARIS scales that EXACT math cleanly to $M = 37$ (`2^37 = 137.4B` subsets!) via **Lundberg TreeSHAP** in **`~0.35 ms`**!

---

## 31. Extended Production Observability, Adversarial XAI Manipulation Threats & Regulatory Audit Trails

Senior FinTech architects think one step beyond happy-path unit passes: **how can attackers or silent data drift corrupt SHAP explanations in production, and how does NOVARIS defend against it?**

1. **Adversarial Attribution Spoofing / Threshold Straddling:**
   - What if a sophisticated fraudster discovers a cliff split threshold (like `$0.77` on `Amount`!) and tests `$0.76` vs `$0.77` trying to flip feature explanations?
   - **NOVARIS Defense:** Because `C` is locked bit-for-bit to C++ ORT's **`float32` splits**, attackers NEVER see bogus inconsistency between predicted risk and reported explanation (`additivity_error <= 1e-14`), AND downstream analyst rules weight `Mean |SHAP|` cohorts (`V14, V4, V17, V10`), not single brittle dollar thresholds!
2. **Header + Telemetry Traceability (`X-Request-ID`, `X-Inference-Time-Ms`, `X-Explain-Time-Ms`):**
   - Every response header emits independent nanosecond timing telemetry cleanly to API Gateway & Prometheus (`Phase 5`), so if explainability latency ever creeps up under GC pressure or CPU throttling, SRE teams spot `X-Explain-Time-Ms` spikes IMMEDIATELY before the `12.0 ms` SLA breaks!
3. **Immutable Schema + Model Hash Provenance Inside Every Container Boot:**
   - Before `/ready` goes `200 OK`, `_lifespan` locks BOTH `onnx_sha256` + `schema_sha256` (for `.onnx`) AND computes `shap_engine.model_sha256` cleanly on `xgb_fraud_baseline_v1.json` — guaranteeing exact tree ensemble consistency across predictions and attributions!

---

## 32. Comprehensive Day 50 Master Summary & Phase 4 Capstone Trajectory

```text
╔════════════════════════════════════════════════════════════════════════════════════════╗
║               NOVARIS PHASE 4 • DAY 50 SHAP EXPLAINABILITY CERTIFICATION               ║
╠════════════════════════════════════════════════════════════════════════════════════════╣
║ Curriculum Goal: Feature attribution — make every score defensible, not just a number  ║
║ Algorithm      : Pre-warmed Non-Recursive Iterative Lundberg TreeSHAP O(T·L·D²)        ║
║ Parity Check   : max|diff vs shap.TreeExplainer| = 2.75e-06 | vs xgb contribs = 2.75e-6║
║ Efficiency     : |phi_0 + sum(phi_j) - raw_margin| <= 1.78e-14 (phi_0 = -7.85841)      ║
║ Static AST Seal: 0 Leaked Training/SHAP Imports (main.py, onnx_serving.py, shap_exp.)  ║
║ Serving SLA    : ORT + TreeSHAP E2E Mean = 0.5957ms | P99 = 1.1059ms (<12ms, 100% SLA) ║
║ Quality Gates  : 42/42 Pytest | 4/4 cli_shap Gates | 7/7 Notebooks err=0 (20 PNG plots)║
║ Outcome        : Every score has explainable factors. (DAY_50_SHAP_EXPLAINABILITY_VERIFIED)
╚════════════════════════════════════════════════════════════════════════════════════════╝
```

---

## 33. Systems Architecture Deep-Dive: Why Rectangular NumPy Cache Packing & LLVM Compilation Hit `~0.35 ms` Per Swipe

A frequent question from Computer Systems students reading [`app/shap_explainer.py`](../../../services/fraud-ml/app/shap_explainer.py) is:
> *"Wait — `_explain_pure_python` and `_explain_numba_batch` compute the EXACT same Lundberg mathematics down to `4.441e-16`. Why does the pure-Python loop take ~15–25 ms per swipe whereas `_explain_numba_batch` finishes in **`~0.35 ms`**?"*

Look at the **three hardware mechanics** inside modern x86-64 CPUs that our `LoadedShapEngine` memory layout exploits explicitly:

### 33.1 Exact L1 / L2 Cache Footprint Math for `100` Boosted Trees

Look at lines `494–500` of [`app/shap_explainer.py`](../../../services/fraud-ml/app/shap_explainer.py):
```python
L = np.full((n_trees, max_nodes), -1, dtype=np.int32)   # 4 bytes / entry
R = np.full((n_trees, max_nodes), -1, dtype=np.int32)   # 4 bytes / entry
F = np.full((n_trees, max_nodes), -1, dtype=np.int32)   # 4 bytes / entry
C = np.zeros((n_trees, max_nodes), dtype=np.float32)  # 4 bytes / entry
V = np.zeros((n_trees, max_nodes), dtype=np.float64)  # 8 bytes / entry
H = np.ones((n_trees, max_nodes), dtype=np.float64)   # 8 bytes / entry
```
Suppose `n_trees = 100` and `max_nodes <= 63` (depth-5 binary tree has at most $2^{5+1}-1 = 63$ nodes; across all `100` trees total actual nodes = `3,704`):
- Each node slot across all 6 arrays consumes $4 + 4 + 4 + 4 + 8 + 8 = \mathbf{32\text{ bytes per node slot}}$.
- Total rectangular footprint across all 6 arrays (`100 × 63 × 32 B`): **only ~`201.6 KB`**!
- Typical modern x86-64 CPU **L2 cache per core = `256 KB – 1,024 KB`**.
- Result: after the `warmup_iterations=3` passes inside `_lifespan`, **every single split threshold and leaf weight of all 100 trees fits cleanly inside fast L2 SRAM (`~3 ns` access vs `~100 ns` main DDR4/DDR5 RAM access)**!

### 33.2 Eliminating `PyObject` Dispatch & Boxing Overhead Inside `while sp > 0:`

Compare what happens on **one internal split check** (`x[F[ti, node]] < C[ti, node]`):
* **CPython Bytecode Interpreter (`_explain_pure_python`):**
  1. Looks up global/closure tuple index (`LOAD_FAST`, `BINARY_SUBSCR`).
  2. Allocates or reference-counts a Python `float` object (`PyFloatObject` = `24 bytes` on heap + `INCREF/DECREF`).
  3. Dispatches `PyObject_RichCompareBool(xv, ct, Py_LT)` through C function pointers cleanly `~40–60` CPU instructions per check.
* **Numba LLVM Native x86-64 Machine Code (`_explain_numba_batch`):**
  1. Compiles `F[ti, j]` directly to a single `[base + ti*stride + j*4]` integer load into CPU register `eax`.
  2. Executes `vmovss` + `ucomiss xmm0, [rax]` (**1 single hardware IEEE-754 float32 scalar comparison instruction, ~`1–3` clock cycles, ZERO heap allocations, ZERO reference counting!**).
  3. Keeps `st_j`, `st_d`, `st_pz`, `st_po`, `st_mf`, `st_mw` cleanly pinned in L1 data cache without touching Python's object allocator!

---

## 34. Line-by-Line Execution Trace: Comparing `_predict_margin_numba` Against C++ ONNX `TreeEnsembleClassifier`

Why must both `onnx_serving.py` AND `shap_explainer.py` evaluate identical decision boundaries? Trace our compact margin predictor (`app/shap_explainer.py#L336-L353`):

```python
    @_numba_njit(cache=False)
    def _predict_margin_numba(
        L: np.ndarray,
        R: np.ndarray,
        F: np.ndarray,
        C: np.ndarray,
        V: np.ndarray,
        x: np.ndarray,
        base_margin: float,
    ) -> float:
        """Compute exact raw additive booster log-odds directly from compiled tree arrays."""
        margin = base_margin
        for ti in range(L.shape[0]):
            node = 0
            while L[ti, node] >= 0:
                node = L[ti, node] if x[F[ti, node]] < C[ti, node] else R[ti, node]
            margin += V[ti, node]
        return margin
```

Compare every single detail side-by-side with Day 47's ONNX `TreeEnsembleClassifier` exported via `onnxmltools`:

| Execution Property | `C++ onnxruntime` (`TreeEnsembleClassifier`) | `_predict_margin_numba` (`shap_explainer.py`) | Why Parity Holds (`<= 2.75e-6`) |
| :--- | :--- | :--- | :--- |
| **Input Precision** | Contiguous `float32[1, 37]` | Contiguous `vec32` (`dtype=np.float32`) | Zero implicit upcast of `x` before split comparison! |
| **Threshold Representation** | `nodes_values` (`float32`) | `C` (`dtype=np.float32`) | Bit-for-bit identical IEEE-754 thresholds (`0.769999981` for `$0.77`)! |
| **Split Predicate** | `nodes_modes = BRANCH_LT` (`x < threshold`) | `x[F[ti, node]] < C[ti, node]` | Strict `<` routes left; `>=` routes right identically! |
| **Base Margin Handling** | `base_values = [init_margin]` (`LOGISTIC` post-transform) | `margin = init_margin`, then `margin += V[ti, node]` | Adds exact same `ln(p0 / (1-p0))` constant once! |
| **Efficiency Check** | Final logit = $\sigma^{-1}(p_{\text{ort}})$ | `phi_0 + sum(phi_j)` vs `margin` | Verified live on every call (`shap_additivity_error <= 1.78e-14`)! |

---

## 35. FastAPI ASGI `_lifespan` State Machine, Mutex Contention Bounds (`_NUMBA_COMPILE_LOCK` vs `LatencyMetricsTracker`), & Kubernetes Readiness

Understanding concurrency safety in async Python services avoids nasty production outages. Trace every millisecond from container start to live traffic:

```mermaid
sequenceDiagram
    participant K8s as Kubernetes / Go Gateway
    participant ASGI as FastAPI _lifespan (Boot Thread)
    participant ORT as C++ onnxruntime
    participant LLVM as Numba LLVM + _NUMBA_COMPILE_LOCK
    participant Mutex as LatencyMetricsTracker._lock

    K8s->>ASGI: GET /ready (during boot)
    ASGI-->>K8s: HTTP 503 Not Ready (ready=False, shap_loaded=False)
    ASGI->>ORT: Load .onnx + verify SHA-256 & schema_sha256
    ASGI->>ORT: Run 5 dummy warm-up inferences
    ASGI->>LLVM: Acquire _NUMBA_COMPILE_LOCK -> parse JSON + integrate 100 _subtree_ev()
    LLVM->>LLVM: Compile & run 3 warm-up DFS iterations (~2.5s cold JIT compile, paid ONCE!)
    LLVM-->>ASGI: LoadedShapEngine immutable handle stored on app.state.shap_engine
    ASGI->>ASGI: Set app.state.ready = True
    K8s->>ASGI: GET /ready
    ASGI-->>K8s: HTTP 200 OK (onnx_loaded=True, shap_loaded=True)
    K8s->>ASGI: POST /v1/score (steady-state traffic)
    ASGI->>ORT: Lock-free inference (~0.06ms)
    ASGI->>LLVM: Lock-free pre-compiled DFS (~0.35ms)
    ASGI->>Mutex: Record sample (~1 microsecond append into deque maxlen=2048)
    ASGI-->>K8s: HTTP 200 JSON + top_factors + X-Explain-Time-Ms
```

Look closely at the two locks:
1. **`_NUMBA_COMPILE_LOCK`:** Held **ONLY once** during `_lifespan` startup (`shap_warmup_iterations = 3`), NEVER on steady-state `/v1/score` or `/v1/explain` requests! So 100 concurrent async/worker coroutines score simultaneously with **zero JIT lock contention**!
2. **`LatencyMetricsTracker._lock`:** Held for **`~1 microsecond`** ONLY to append two floats into fixed-memory `collections.deque(maxlen=2048)`. Percentile math (`np.percentile(arr, 99)`) runs completely **lock-free** outside the mutex on copied lists inside `GET /v1/metrics/latency`!

---

## 36. ML Theory: Collinear Feature Splitting (`Amount`, `amount_log1p`, `amount_to_day44_median_ratio`) & Observational vs Causal Explanations

Remember our Day 45 feature engineering (`app/features.py`) created strictly monotonic transformations of transaction dollar value:
* `Amount` (`$0.00` .. `$25,691.16`)
* `amount_log1p` ($\ln(1 + \text{Amount})$)
* `amount_to_day44_median_ratio` ($\text{Amount} / 22.0$)

What happens mathematically when three features carry redundant monotonic information inside an XGBoost ensemble?
- During training (`Day 46`), one tree may branch on `Amount < 0.77`, while another tree (`ti = 47`) branches on the exact equivalent threshold `amount_log1p < 0.57098`!
- Under **`Interventional` SHAP** (`Janzing et al., AISTATS 2020`, *Feature Relevance Quantifies Cause & Effect Through Interventions*), breaking correlations creates impossible states (`Amount = $1000` paired synthetically with `amount_log1p = 0.0`!), forcing credit onto splits that never occur on real banking inputs.
- Under **NOVARIS's `TreePathDependent` SHAP** (`Lundberg et al., Nature MI 2020`), conditional tree weights share attribution proportionally across correlated splits along real manifold paths (`sum(phi_amount_group)` captures total spend magnitude impact accurately, while keeping exact tree consistency and sub-millisecond speed!).

**Best Practice for Regulatory Reporting (`ECOA` Reason Grouping):** When an analyst or regulator asks *"Why did spend contribute +X%?"*, summing Shapley attributions across a semantic domain family ($\phi_{\text{spend\_family}} = \phi_{\text{Amount}} + \phi_{\text{amount\_log1p}} + \phi_{\text{amount\_to\_median}} + \phi_{\text{is\_zero\_amount}}$) is **100% mathematically valid** because **Shapley Additivity (`Axiom 4`) allows exact linear grouping of correlated features** without recomputing a single tree!

---

## 37. Cohort Error Debugging With SHAP: Auditing False Positives, Missed Frauds & Model Drift

Shapley values aren't just customer-facing compliance badges — they are the **sharpest engineering microscope** for debugging Week 8 model improvements:

1. **Debugging False Positives (`FP = 8` on Day 46 Holdout):**
   Filter holdout rows where `y_true == 0` AND `p_ort >= 0.70`, then sort mean `phi_j` across those 8 innocent declines. Look for common non-fraud culprits (`hour_sin` midnight edge cases or unusually large benign B2B invoices spiking `Amount`) -> guides targeted threshold/feature calibration!
2. **Debugging False Negatives (`Missed Frauds`):**
   Compare `Fraud mean|SHAP|` (`V14 = 4.339`, `V17 = 1.379`, `V10 = 1.085`) against the specific missed fraud swipes where `V14` happened to look near `0.0` — revealing emerging fraud rings operating along alternate PCA axes (`V4`, `V11`, `V12`).
3. **Monitoring Attribution Drift Alongside Score Drift (`PSI` / `Day 50+`):**
   Even if predicted average fraud rate stays stable around `0.17%`, if `Mean |SHAP|` on `hour_sin` suddenly triples overnight while `V14` drops cleanly in half, SRE & ML teams immediately detect **upstream clock/timezone pipeline corruption** BEFORE chargebacks spike!

---

## 38. Complete Verbatim Code Walkthrough: Synchronous ORT + SHAP Adapter (`app/onnx_serving.py#L350-L457`)

Notice inside [`services/fraud-ml/app/onnx_serving.py#L387-L457`](../../../services/fraud-ml/app/onnx_serving.py#L387-L457) how seamlessly ORT scoring and TreeSHAP attribution share a single validated tensor without duplicating feature projection work:

```python
def score_request_via_onnx(
    engine: LoadedOnnxEngine,
    payload: FraudScoreRequest,
    *,
    settings: Settings,
    feature_store: Optional[NovarisOnlineFeatureStore] = None,
    tracker: Optional[LatencyMetricsTracker] = None,
    request_start_ns: Optional[int] = None,
    shap_engine: Optional[LoadedShapEngine] = None,
) -> Tuple[FraudScoreResponse, float]:
    """Score one HTTP transaction inside compiled C++ ONNX Runtime under `< 12ms` SLA.

    When `shap_engine` is supplied (Day 50+), attaches exact Lundberg TreeSHAP
    feature attribution factors cleanly alongside ORT risk score & timing!
    Returns `(FraudScoreResponse, pure_ort_inference_ms)`.
    """
    t0_ns = request_start_ns or time.perf_counter_ns()
    feature_matrix, fidelity = build_onnx_feature_tensor(payload, feature_store=feature_store)

    ort_start_ns = time.perf_counter_ns()
    outputs = engine.session.run(None, {engine.input_name: feature_matrix})
    fraud_prob = _extract_fraud_probability(outputs)
    ort_ms = (time.perf_counter_ns() - ort_start_ns) / 1_000_000.0

    risk_score, decision = classify_probability_to_decision(fraud_prob)

    # Day 50: Compute exact additive TreeSHAP feature attribution factors cleanly
    shap_kwargs: Dict[str, Any] = {}
    if shap_engine is not None and settings.shap_enabled:
        gw_ctx = {
            "input_fidelity": fidelity,
            "amount_cents": payload.amount_cents,
            "velocity_5m": payload.velocity_5m,
            "velocity_1h": payload.velocity_1h,
            "device_trust": payload.device_trust,
            "geo_hop_risk": bool(
                payload.ip_latitude is not None and payload.ip_longitude is not None
            ),
        }
        expl = compute_shap_explanation(
            shap_engine,
            feature_matrix,
            predicted_risk_score=risk_score,
            top_k=settings.shap_top_k_factors,
            gateway_context=gw_ctx,
        )
        shap_kwargs = {
            "shap_base_value": expl.base_value,
            "shap_baseline_risk_pct": expl.baseline_risk_pct,
            "shap_total_log_odds": expl.total_log_odds,
            "shap_additivity_error": expl.additivity_error,
            "explanation_factors": expl.top_factors,
            "explanation_summary": expl.explanation_summary,
            "explanation_ms": expl.explanation_ms,
        }

    e2e_ms = (time.perf_counter_ns() - t0_ns) / 1_000_000.0
    if tracker is not None:
        tracker.record(inference_ms=ort_ms, e2e_ms=e2e_ms)

    response = FraudScoreResponse(
        transaction_id=payload.transaction_id,
        risk_score=risk_score,
        decision=decision,
        fallback_used=False,
        source="ml-onnx-model",
        model_version=settings.service_version,
        inference_ms=round(ort_ms, 4),
        **shap_kwargs,
    )
    return response, ort_ms
```

Notice two subtle invariants locked by lines `443–456`:
* **`e2e_ms` includes BOTH `C++ ORT` (`~0.06 ms`) AND `Exact TreeSHAP` (`~0.35 ms`) AND Pydantic packing!** We NEVER hide explainability latency outside SLA accounting — `sla_compliance_rate = 100.0%` measures true full-stack server work!
* **Single tensor construction (`build_onnx_feature_tensor`):** Whether the input arrives as `37` pre-assembled floats (`exact-vector-37d`), `raw_tabular` dictionary (`raw-tabular-transformed`), or compact Go gateway telemetry (`gateway-projected-37d`), the **exact same `feature_matrix`** feeds BOTH ONNX scoring and TreeSHAP attribution!

---

## 39. Complete Verbatim Code Walkthrough: Markdown Banner Renderer & CLI Entrypoint (`app/cli_shap.py#L510-L805`)

Here is how [`services/fraud-ml/app/cli_shap.py`](../../../services/fraud-ml/app/cli_shap.py) packages structured verification evidence cleanly for both CI pipelines (`day50_shap_metrics.json`) and human engineering reviews (`day50_shap_report.md`):

```python
def _render_factor_rows(factors: Sequence[Dict[str, Any]], max_rows: int = 8) -> List[str]:
    """Render readable Markdown table lines for a transaction's top SHAP attributions."""
    lines = [
        "| Rank | Feature | Human Explanation Label | Input Value | SHAP Log-Odds (`phi_j`) | Risk Delta (`pp`) | Share | Direction |",
        "| :---: | :--- | :--- | :---: | :---: | :---: | :---: | :---: |",
    ]
    for rank, item in enumerate(factors[:max_rows], start=1):
        lines.append(
            f"| {rank} | `{item['feature']}` | {item['human_label']} | `{item['feature_value']:.4f}` | "
            f"`{item['shap_log_odds']:+.5f}` | **`{item['probability_delta_pct']:+.2f} pp`** | "
            f"`{item['abs_importance_share_pct']:.1f}%` | `{item['direction']}` |"
        )
    return lines
```

And look at the clean CLI options (`cli_shap.py#L728-L775`):
* `--csv <path>`: Optional override pointing to any custom fraud CSV cleanly.
* `--samples <int>` (default `500`): Holdout evaluation size guaranteeing ALL `142` real holdout frauds + stratified legit swipes.
* `--requests <int>` (default `200`): Sequential HTTP `POST /v1/score` stress burst verifying `< 12.0 ms` E2E SLA compliance.
* `--out-dir <path>`: Isolates test output cleanly into pytest `tmp_path` so unit tests never trample canonical `reports/`.
* `--json`: Prints structured machine-readable JSON directly to stdout for `jq` / PowerShell pipelines!

---

## 40. Multi-Worker Production Deployment Sizing, `numba` Warmup Physics & Continuous SHAP Audit Checklist

When scaling `services/fraud-ml` beyond local development into multi-worker Kubernetes pods (`uvicorn app.main:app --workers 4`):
1. **Per-Worker Pre-Warming Isolation:** Each worker process runs its own `_lifespan` boot independently (`~2.5s` once during Kubernetes `startupProbe`), allocating its own `~200 KB` tree buffers + compiled Numba native machine code in local memory with zero cross-process GIL interference!
2. **Thread Budget Alignment:** Notice `onnx_intra_op_threads = 1` keeps C++ ORT single-threaded per request (zero OpenMP thread-pool thrashing alongside Numba's single-threaded tight inner loop!), enabling crisp `< 1.2 ms` P99 even under concurrent HTTP requests.
3. **Continuous Pre-Merge Gate:** Run `verify_day50_shap.ps1` (Windows) or `verify_day50_shap.sh` (Linux/CI) on every PR modifying `app/`, `models/`, or `scripts/` — guaranteeing `0` training library AST leaks, `<= 1e-5` TreeSHAP mathematical parity, `100%` explainable coverage on `/v1/score` & `/v1/explain`, and `< 12.0 ms` E2E SLA!

```text
╔════════════════════════════════════════════════════════════════════════════════════════╗
║               NOVARIS PHASE 4 • DAY 50 SHAP EXPLAINABILITY CERTIFICATION               ║
╠════════════════════════════════════════════════════════════════════════════════════════╣
║ Curriculum Goal: Feature attribution — make every score defensible, not just a number  ║
║ Algorithm      : Pre-warmed Non-Recursive Iterative Lundberg TreeSHAP O(T·L·D²)        ║
║ Parity Check   : max|diff vs shap.TreeExplainer| = 2.75e-06 | vs xgb contribs = 2.75e-6║
║ Efficiency     : |phi_0 + sum(phi_j) - raw_margin| <= 1.78e-14 (phi_0 = -7.85841)      ║
║ Static AST Seal: 0 Leaked Training/SHAP Imports (main.py, onnx_serving.py, shap_exp.)  ║
║ Serving SLA    : ORT + TreeSHAP E2E Mean = 0.5957ms | P99 = 1.1059ms (<12ms, 100% SLA) ║
║ Quality Gates  : 42/42 Pytest | 4/4 cli_shap Gates | 7/7 Notebooks err=0 (20 PNG plots)║
║ Outcome        : Every score has explainable factors. (DAY_50_SHAP_EXPLAINABILITY_VERIFIED)
╚════════════════════════════════════════════════════════════════════════════════════════╝
```

---

<div align="center">

<!-- Bottom Banner -->
<p align="center">
  <img src="../../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

<p align="center">
  <strong>NOVARIS Phase 4 Day 50 Action Log • Maintained by <a href="https://github.com/charan21042005">Tokachichu Sri Charan</a></strong>
</p>

</div>
