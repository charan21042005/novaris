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
14. [Cumulative Phase 4 Engineering Trajectory Matrix (`Day 43` -> `Day 50`) & Final Sign-Off](#14-cumulative-phase-4-engineering-trajectory-matrix-day-43---day-50--final-sign-off)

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

```text
╔════════════════════════════════════════════════════════════════════════════════════════╗
║               NOVARIS PHASE 4 • DAY 50 SHAP EXPLAINABILITY CERTIFICATION               ║
╠════════════════════════════════════════════════════════════════════════════════════════╣
║ Curriculum Goal: Feature attribution — make every score defensible, not just a number  ║
║ Algorithm      : Pre-warmed Non-Recursive Iterative Lundberg TreeSHAP O(T·L·D²)        ║
║ Parity Check   : max|diff vs shap.TreeExplainer| = 2.75e-06 | vs xgb contribs = 2.75e-6║
║ Efficiency     : |phi_0 + sum(phi_j) - raw_margin| <= 1.78e-14 (phi_0 = -7.85841)      ║
║ Static AST Seal: 0 Leaked Training/SHAP Imports (main.py, onnx_serving.py, shap_exp.)  ║
║ Serving SLA    : ORT + TreeSHAP E2E Mean = 0.4533ms | P99 = 0.9486ms (<12ms, 100% SLA) ║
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
