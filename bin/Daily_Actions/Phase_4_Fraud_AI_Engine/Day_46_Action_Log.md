<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# 🌲 NOVARIS • Engineering Action Log — DAY 46
## Baseline Model (`XGBoost`): Non-Linear Gradient-Boosted Decision Trees on `283,726` Deduplicated Kaggle Transactions — Crushing Customer False Declines by `99.65%` (`2,255 -> 8 FP`), Jumping Precision `17.1x` (`0.0545 -> 0.9339`), Reaching `0.8452` PR-AUC / `0.9825` ROC-AUC & Saving `254 KB` Native Booster Weights
### Phase 4 Modeling Core (`Week 7, Day 46`): "Get a Real Number Before Optimizing Anything" Inside `services/fraud-ml`

<p align="center">
  <img src="https://img.shields.io/badge/Milestone-Day_46_of_84_(XGBoost_Baseline)-00E5FF?style=flat-square&logo=xgboost&logoColor=white" alt="Day 46" />
  <img src="https://img.shields.io/badge/Phase-4_of_6:_Fraud_AI_Engine-7C4DFF?style=flat-square&logo=python&logoColor=white" alt="Phase 4" />
  <img src="https://img.shields.io/badge/Level-Zero_to_Production_(Beginner_Friendly)-FFA000?style=flat-square&logo=academia&logoColor=white" alt="Level" />
  <img src="https://img.shields.io/badge/Status-VERIFIED_(100%25_Certified)-00E676?style=flat-square&logo=checkbox&logoColor=white" alt="Verified" />
  <img src="https://img.shields.io/badge/Precision_Jump-0.0545_%E2%86%92_0.9339_(17.1x)-00C853?style=flat-square&logo=target&logoColor=white" alt="Precision 17.1x" />
  <img src="https://img.shields.io/badge/PR--AUC_%2F_ROC--AUC-0.8452_%2F_0.9825-00E676?style=flat-square&logo=scikitlearn&logoColor=white" alt="AUC" />
  <img src="https://img.shields.io/badge/False_Positives-2%2C255_%E2%86%92_8_(99.65%25_Drop)-FF6D00?style=flat-square&logo=shield&logoColor=white" alt="FP Drop" />
  <img src="https://img.shields.io/badge/Inference-0.00353_ms%2Frow_(259KB_JSON)-00C853?style=flat-square&logo=speedtest&logoColor=white" alt="Latency" />
  <img src="https://img.shields.io/badge/Pytest_Suite-22%2F22_PASSED_(Days_43--46)-00E676?style=flat-square&logo=pytest&logoColor=white" alt="Pytest 22/22" />
  <img src="https://img.shields.io/badge/Outcome-Precision%2Frecall%2FAUC_baseline_recorded.-00C853?style=flat-square&logo=checkmarx&logoColor=white" alt="Outcome" />
</p>

---

</div>

> **Curriculum Specification Reference:** `NOVARIS — 84-Day Master Curriculum (Phase 4: Fraud AI Engine, Week 7, Day 46)`  
> **Topic:** `Baseline Model` (`Train and evaluate an XGBoost baseline — get a real number before optimizing anything`)  
> **Resources & Labs:**  
> * **R1 (Resource):** *Official XGBoost Gradient Boosting Documentation (`xgboost.XGBClassifier`, `tree_method="hist"`, Second-Order Newton Gain, Regularized Objectives, Native JSON Serialization).*  
> * **L2 (Training Lab):** *Train a clean, reproducible XGBoost baseline (`spw=1.0`) and cost-sensitive weighted variant (`spw=599.0`) on our Day 45 deduplicated `37`-feature Kaggle matrix (`283,726` rows) inside [`services/fraud-ml/app/train_baseline.py`](../../../services/fraud-ml/app/train_baseline.py) and [`app/cli_train.py`](../../../services/fraud-ml/app/cli_train.py).*  
> * **L3 (Verification Lab):** *Confirm Precision, Recall, F1, ROC-AUC, PR-AUC, Confusion Matrix (`TN/FP/FN/TP`), `ADR-0011` threshold sweep, and serialized weights are permanently recorded across [`day46_xgb_baseline_metrics.json`](../../../services/fraud-ml/reports/day46_xgb_baseline_metrics.json), [`day46_xgb_baseline_report.md`](../../../services/fraud-ml/reports/day46_xgb_baseline_report.md), [`xgb_fraud_baseline_v1.json`](../../../services/fraud-ml/models/xgb_fraud_baseline_v1.json), [`test_day46_xgb_baseline.py`](../../../services/fraud-ml/tests/test_day46_xgb_baseline.py), and [`verify_day46_baseline.ps1`](../../../scripts/fraud_ml/verify_day46_baseline.ps1).*  
> **Outcome Certified:** **`Precision/recall/AUC baseline recorded.`** (`DAY_46_XGB_BASELINE_VERIFIED`)

---

## 📑 Master Table of Contents

1. [Preface & Executive Summary: Why Getting an Un-tuned Real Baseline Number Comes Before Hyperparameter Tuning](#1-preface--executive-summary-why-getting-an-un-tuned-real-baseline-number-comes-before-hyperparameter-tuning)
   - [1.2 Visual `2x2` Confusion Matrix Walkthrough on Real Holdout Data (`85,118` Payments)](#12-visual-2x2-confusion-matrix-walkthrough-on-real-holdout-data-85118-payments)
2. [Story Bridge From Day 44 (`0.0545` Linear Precision) & Day 45 (`37`-Feature Matrix) to Day 46 (`0.9339` Tree Precision)](#2-story-bridge-from-day-44-00545-linear-precision--day-45-37-feature-matrix-to-day-46-09339-tree-precision)
   - [2.2 FinTech Business Impact Analysis: What Eliminating `2,247` False Alarms Means for Merchants & Cardholders](#22-fintech-business-impact-analysis-what-eliminating-2247-false-alarms-means-for-merchants--cardholders)
   - [2.3 FinTech Domain Knowledge: How Carding Probes, Account Drains & Late-Night Bursts Map Into XGBoost Tree Paths](#23-fintech-domain-knowledge-how-carding-probes-account-drains--late-night-bursts-map-into-xgboost-tree-paths)
3. [Absolute Beginner's Computer Science & Gradient Boosting Lexicon (`24` Core Terms Explained From Scratch)](#3-absolute-beginners-computer-science--gradient-boosting-lexicon-24-core-terms-explained-from-scratch)
   - [3.2 Dataset Deep Dive: ULB European Credit Card Data (`284,807 -> 283,726`), Duplicate Removal & Why `V1..V28` Are PCA Axes](#32-dataset-deep-dive-ulb-european-credit-card-data-284807---283726-duplicate-removal--why-v1v28-are-pca-axes)
   - [3.3 Complete `37`-Feature Schema Dictionary (`KAGGLE_MODEL_FEATURE_ORDER`): Observed Medians, Scale & Role in Trees](#33-complete-37-feature-schema-dictionary-kaggle_model_feature_order-observed-medians-scale--role-in-trees)
   - [3.4 FinTech Fraud Domain Knowledge: Authorization vs. Clearing, Chargebacks, Carding Bots, ATO & False Decline Insult Costs](#34-fintech-fraud-domain-knowledge-authorization-vs-clearing-chargebacks-carding-bots-ato--false-decline-insult-costs)
   - [3.5 Complete Day 46 Code, Model & Report Inventory](#35-complete-day-46-code-model--report-inventory)
   - [3.6 Complete End-to-End Training, Evaluation & Day 47 `.onnx` Bridge Architecture Diagram (Mermaid)](#36-complete-end-to-end-training-evaluation--day-47-onnx-bridge-architecture-diagram-mermaid)
4. [First-Principles Mathematics & Algorithmic Anatomy of XGBoost](#4-first-principles-mathematics--algorithmic-anatomy-of-xgboost)
   - [4.1 Bagging (`Random Forest`) vs. Boosting (`XGBoost`): Parallel Independent Votes vs. Sequential Error Correction](#41-bagging-random-forest-vs-boosting-xgboost-parallel-independent-votes-vs-sequential-error-correction)
   - [4.2 Binary Cross-Entropy Log-Loss, Sigmoid Logits & Additive Tree Predictions ($F_M(x) = f_0 + \eta \sum f_m(x)$)](#42-binary-cross-entropy-log-loss-sigmoid-logits--additive-tree-predictions-f_mx--f_0--eta-sum-f_mx)
   - [4.3 Second-Order Newton-Raphson Optimization: Gradients ($g_i = p_i - y_i$), Hessians ($h_i = p_i(1-p_i)$) & Exact Leaf Weights](#43-second-order-newton-raphson-optimization-gradients-g_i--p_i---y_i-hessians-h_i--p_i1-p_i--exact-leaf-weights)
   - [4.4 Exact Regularized Split Gain ($\frac{G_L^2}{H_L+\lambda}$) & Why Trees Slice Non-Linear Fraud Islands That Crush Hyperplanes](#44-exact-regularized-split-gain-fracg_l2h_llambda--why-trees-slice-non-linear-fraud-islands-that-crush-hyperplanes)
   - [4.5 Histogram Quantile Binning (`tree_method="hist"`), Subsampling & Regularization Knobs ($\eta, \lambda, \gamma, \text{max\_depth}$)](#45-histogram-quantile-binning-tree_methodhist-subsampling--regularization-knobs-eta-lambda-gamma-textmax_depth)
   - [4.6 Why Unweighted `spw=1.0` (`Precision=0.9339`) vs. `scale_pos_weight=599.0` (`Recall=0.8732`) Shift Log-Odds & Calibration](#46-why-unweighted-spw10-precision09339-vs-scale_pos_weight5990-recall08732-shift-log-odds--calibration)
   - [4.7 Operational Decision Threshold Geometry (`0.20` Capture vs. `0.50` vs. `0.70` Review vs. `0.90` Auto-Decline)](#47-operational-decision-threshold-geometry-020-capture-vs-050-vs-070-review-vs-090-auto-decline)
   - [4.8 Learned Feature Importances (`Gain` vs. `Weight` vs. `Cover`) & Why `V14` Ranked #1 (`50.4847`)](#48-learned-feature-importances-gain-vs-weight-vs-cover--why-v14-ranked-1-504847)
   - [4.9 Complete Worked Hand-Calculation: Building Tree #1 Step-by-Step With Real Gradients & Hessians](#49-complete-worked-hand-calculation-building-tree-1-step-by-step-with-real-gradients--hessians)
   - [4.10 Overfitting Diagnostics (`Train` vs. `Holdout` Measured Gap), PR-AUC Integration & Why Trees Need Zero `StandardScaler`](#410-overfitting-diagnostics-train-vs-holdout-measured-gap-pr-auc-integration--why-trees-need-zero-standardscaler)
   - [4.11 First-Principles Calculus Proof: Deriving $g_i = p_i - y_i$ and $h_i = p_i(1 - p_i)$ From Bernoulli Log-Likelihood](#411-first-principles-calculus-proof-deriving-g_i--p_i---y_i-and-h_i--p_i1---p_i-from-bernoulli-log-likelihood)
   - [4.12 Hyperparameter Coupling Mechanics (`n_estimators` vs `learning_rate`, `max_depth` Interaction Order & `subsample` Variance Control)](#412-hyperparameter-coupling-mechanics-n_estimators-vs-learning_rate-max_depth-interaction-order--subsample-variance-control)
   - [4.13 Full Second-Order Taylor Expansion Derivation ($\tilde{\mathcal{L}}^{(t)} \to w_j^* \to \text{Gain}$)](#413-full-second-order-taylor-expansion-derivation-tildemathcallt-to-w_j-to-textgain)
   - [4.14 Tree Architecture & Complexity (`CART` vs. `Exact` vs. `XGBoost Hist` Weighted Quantile Sketch, `LightGBM`, `CatBoost` & `Sparsity-Aware` Routing)](#414-tree-architecture--complexity-cart-vs-exact-vs-xgboost-hist-weighted-quantile-sketch-lightgbm-catboost--sparsity-aware-routing)
   - [4.15 Multi-Round Boosting Trace (`Tree #1 -> Tree #2`) & Exact Mathematical Proof Why Linear Planes Fail Non-Linear XOR Fraud](#415-multi-round-boosting-trace-tree-1---tree-2--exact-mathematical-proof-why-linear-planes-fail-non-linear-xor-fraud)
   - [4.16 Imbalanced Evaluation Mathematics: `ROC-AUC` (`Mann-Whitney U`), `PR-AUC`, `Log-Loss`, `Brier Score`, `F2` & `MCC`](#416-imbalanced-evaluation-mathematics-roc-auc-mann-whitney-u-pr-auc-log-loss-brier-score-f2--mcc)
   - [4.17 Stratified Splitting Theory (`Hypergeometric Variance`), Duplicate Leakage & Scaler Isolation](#417-stratified-splitting-theory-hypergeometric-variance-duplicate-leakage--scaler-isolation)
   - [4.18 Systems Internals: Column-Block Cache Locality (`CSC`), Histogram Subtraction (`H_R = H_P - H_L`) & OpenMP (`n_jobs=4`)](#418-systems-internals-column-block-cache-locality-csc-histogram-subtraction-h_r--h_p---h_l--openmp-n_jobs4)
   - [4.19 Inference Execution Architecture: `pandas` -> `DMatrix` Allocation Overhead (`21.04 ms`) vs. Vectorized Batch C++ (`3.53 us`)](#419-inference-execution-architecture-pandas---dmatrix-allocation-overhead-2104-ms-vs-vectorized-batch-c-353-us)
   - [4.20 Initial Margin (`base_score`), Early-Stopping Leakage Discipline & FinTech Monotonicity Constraints](#420-initial-margin-base_score-early-stopping-leakage-discipline--fintech-monotonicity-constraints)
   - [4.21 Conditional Higher-Order Interactions (`depth=5`) & Algorithmic Bridge to Day 51 Polynomial-Time `TreeSHAP`](#421-conditional-higher-order-interactions-depth5--algorithmic-bridge-to-day-51-polynomial-time-treeshap)
5. [Complete Line-by-Line Code Walkthrough: Dissecting Every Day 46 File From Scratch](#5-complete-line-by-line-code-walkthrough-dissecting-every-day-46-file-from-scratch)
   - [5.1 Progressive Dependency Addition (`requirements.txt`) & Hyperparameter Governance (`app/config.py`)](#51-progressive-dependency-addition-requirementstxt--hyperparameter-governance-appconfigpy)
   - [5.2 Typed Metrics & Threshold Contracts (`services/fraud-ml/app/train_baseline.py#L60-L150`)](#52-typed-metrics--threshold-contracts-servicesfraud-mlapptrain_baselinepyl60-l150)
   - [5.3 Leakage-Free Stratified Pipeline & Dual XGBoost Benchmark (`app/train_baseline.py#L250-L435`)](#53-leakage-free-stratified-pipeline--dual-xgboost-benchmark-apptrain_baselinepyl250-l435)
   - [5.4 Deterministic JSON Booster Serialization, Metadata Sidecars & Reload Parity (`save_xgb_baseline_model`)](#54-deterministic-json-booster-serialization-metadata-sidecars--reload-parity-save_xgb_baseline_model)
   - [5.5 CLI Training Orchestrator (`app/cli_train.py`), Pytest Suite (`test_day46_xgb_baseline.py`) & Cross-Platform Verifiers](#55-cli-training-orchestrator-appcli_trainpy-pytest-suite-test_day46_xgb_baselinepy--cross-platform-verifiers)
   - [5.6 Verbatim Code Dissection: Sweep, Top-Gain & Booster Engine (`services/fraud-ml/app/train_baseline.py#L177-L435`)](#56-verbatim-code-dissection-sweep-top-gain--booster-engine-servicesfraud-mlapptrain_baselinepyl177-l435)
   - [5.7 Verbatim Code Dissection: Report Generator & Argparse CLI (`services/fraud-ml/app/cli_train.py`)](#57-verbatim-code-dissection-report-generator--argparse-cli-servicesfraud-mlappcli_trainpy)
   - [5.8 Automated Verification Suite: 4 Invariants (`test_day46_xgb_baseline.py`) & Cross-Platform Gates (`verify_day46_baseline.ps1`)](#58-automated-verification-suite-4-invariants-test_day46_xgb_baselinepy--cross-platform-gates-verify_day46_baselineps1)
   - [5.9 Complete Verbatim Configuration Contract & Pydantic Settings (`services/fraud-ml/app/config.py#L159-L209`)](#59-complete-verbatim-configuration-contract--pydantic-settings-servicesfraud-mlappconfigpyl159-l209)
   - [5.10 Complete Annotated Code Walkthrough: Frozen Contracts, Evaluator & Zero-Leakage Training Core (`app/train_baseline.py`)](#510-complete-annotated-code-walkthrough-frozen-contracts-evaluator--zero-leakage-training-core-apptrain_baselinepy)
   - [5.11 End-to-End Code Explanation: Booster Serialization (`save_xgb_baseline_model`), Schema Sidecar & Metadata Injection (`#L240-L472`)](#511-end-to-end-code-explanation-booster-serialization-save_xgb_baseline_model-schema-sidecar--metadata-injection-l240-l472)
   - [5.12 End-to-End Code Explanation: Markdown Dashboard Generator & Argparse Entrypoint (`services/fraud-ml/app/cli_train.py`)](#512-end-to-end-code-explanation-markdown-dashboard-generator--argparse-entrypoint-servicesfraud-mlappcli_trainpy)
   - [5.13 End-to-End Code Explanation: 4-Stage Automated PowerShell & Bash Verifiers (`scripts/fraud_ml/verify_day46_baseline.ps1`)](#513-end-to-end-code-explanation-4-stage-automated-powershell--bash-verifiers-scriptsfraud_mlverify_day46_baselineps1)
6. [Empirical Benchmark Findings From Genuine `creditcard.csv` (`283,726` Deduplicated Rows)](#6-empirical-benchmark-findings-from-genuine-creditcardcsv-283726-deduplicated-rows)
   - [6.2 Complete Side-by-Side Confusion Matrix Dissection & Error Cost Reduction](#62-complete-side-by-side-confusion-matrix-dissection--error-cost-reduction)
   - [6.3 Top-10 Learned Split Importance Matrix (`Gain` vs. `Weight`) & Continuity With Day 44 Rank Metrics](#63-top-10-learned-split-importance-matrix-gain-vs-weight--continuity-with-day-44-rank-metrics)
   - [6.4 Operational Friction vs. Fraud Capture Analysis Across `ADR-0011` Threshold Tiers](#64-operational-friction-vs-fraud-capture-analysis-across-adr-0011-threshold-tiers)
   - [6.5 Probability Calibration Evidence (`Log-Loss = 0.002382`, `Brier = 0.000373`) & Illustrative Business Cost Model](#65-probability-calibration-evidence-log-loss--0002382-brier--000373--illustrative-business-cost-model)
7. [Interactive Jupyter Notebook (`day46_xgboost_baseline.ipynb`) & Serialized Model Registry (`models/`)](#7-interactive-jupyter-notebook-day46_xgboost_baselineipynb--serialized-model-registry-models)
   - [7.2 Complete 9-Cell Walkthrough of `day46_xgboost_baseline.ipynb` (`nbformat 4.5`) & Serialized Artifacts Inventory](#72-complete-9-cell-walkthrough-of-day46_xgboost_baselineipynb-nbformat-45--serialized-artifacts-inventory)
8. [Architectural Trade-Off Analysis ("Unoptimized Interpretable Baseline `n=100, depth=5` + Dual `spw` Benchmark vs. Premature GridSearchCV or Deep Neural Nets")](#8-architectural-trade-off-analysis-unoptimized-interpretable-baseline-n100-depth5--dual-spw-benchmark-vs-premature-gridsearchcv-or-deep-neural-nets)
9. [Hands-On Beginner Laboratories (`Labs A–E`): Live Training, Threshold Sweeps, Reload Parity & Timing Probes](#9-hands-on-beginner-laboratories-labs-ae-live-training-threshold-sweeps-reload-parity--timing-probes)
   - [9.2 Interactive XGBoost Inspection Cookbook: Overfitting Probe, Warm Latency & Raw JSON Tree Inspector](#92-interactive-xgboost-inspection-cookbook-overfitting-probe-warm-latency--raw-json-tree-inspector)
   - [9.3 Live Observed Topology Audit of Saved `xgb_fraud_baseline_v1.json` (`3,704` Total Nodes Across `100` Trees)](#93-live-observed-topology-audit-of-saved-xgb_fraud_baseline_v1json-3704-total-nodes-across-100-trees)
10. [Common Gradient Boosting Pitfalls in Imbalanced Fraud ML (`Symptom -> Cause -> Fix`)](#10-common-gradient-boosting-pitfalls-in-imbalanced-fraud-ml-symptom---cause---fix)
    - [10.2 Beginner XGBoost Hyperparameter & Fraud Baseline Cheat Sheet](#102-beginner-xgboost-hyperparameter--fraud-baseline-cheat-sheet)
    - [10.3 Day 46 -> Day 47 (`.onnx` Conversion & Runtime Optimization) Pre-Flight Readiness Checklist](#103-day-46---day-47-onnx-conversion--runtime-optimization-pre-flight-readiness-checklist)
11. [Senior FinTech ML & Gradient Boosting Interview Prep (`25` Deep Q&As)](#11-senior-fintech-ml--gradient-boosting-interview-prep-25-deep-qs)
    - [11.2 Complete 46-Day Cross-Phase Continuity Matrix (`Phases 1 -> 2 -> 3 -> Day 43 -> Day 44 -> Day 45 -> Day 46`)](#112-complete-46-day-cross-phase-continuity-matrix-phases-1---2---3---day-43---day-44---day-45---day-46)
12. [Complete Verbatim Executed Command Outputs & Certified Baseline Proof](#12-complete-verbatim-executed-command-outputs--certified-baseline-proof)
    - [12.2 Excerpt of Persisted `xgb_fraud_baseline_v1.meta.json` Schema-Lock Telemetry Payload](#122-excerpt-of-persisted-xgb_fraud_baseline_v1metajson-schema-lock-telemetry-payload)
13. [Step-by-Step Beginner Reproduction Commands (PowerShell, Linux/macOS/WSL2 Bash & Python Probes)](#13-step-by-step-beginner-reproduction-commands-powershell-linuxmacoswsl2-bash--python-probes)
    - [13.2 Complete Verbatim Full Phase 4 `pytest -v` Execution Log (`22/22 PASSED` Across Days 43–46)](#132-complete-verbatim-full-phase-4-pytest--v-execution-log-2222-passed-across-days-4346)
    - [13.3 CLI Flag Reference Matrix & Custom Experiment Isolation (`--csv`, `--rows`, `--seed`, `--out-dir`, `--model-out`, `--json`)](#133-cli-flag-reference-matrix--custom-experiment-isolation---csv---rows---seed---out-dir---model-out---json)
14. [Day 46 Verification Matrix, Outlook to Day 47 (`.onnx` Serialization & Parity Proof) & Certification Stamp](#14-day-46-verification-matrix-outlook-to-day-47-onnx-serialization--parity-proof--certification-stamp)
    - [14.2 Remaining Phase 4 Milestones Roadmap (`Days 43 -> 56`)](#142-remaining-phase-4-milestones-roadmap-days-43---56)

---

## 1. Preface & Executive Summary: Why Getting an Un-tuned Real Baseline Number Comes Before Hyperparameter Tuning

Amateurs start a machine learning sprint by tuning `learning_rate=0.037`, stacking five neural networks, and tweaking optuna trials for days without ever recording a **clean, fixed baseline benchmark**. When someone asks *"Did all that complexity actually improve Precision or PR-AUC, or did it just overfit noise?"*, they have no disciplined measuring stick!

Senior ML engineers follow one golden rule summarized explicitly by **Day 46's curriculum objective**:
> **`Train and evaluate an XGBoost baseline — get a real number before optimizing anything.`**

Today, on **all `283,726` genuine deduplicated Kaggle transactions** (`85,118` holdout swipes containing `142` genuine frauds, exact `37`-feature Day 45 schema), we trained an out-of-the-box **`XGBClassifier` (`n_estimators=100, max_depth=5, learning_rate=0.1, tree_method="hist"`)** and measured exact numbers head-to-head against Day 44's `Dummy` and `Balanced LogisticRegression` baselines on the **exact same stratified split**:

| Metric Measured (`85,118` Holdout) | Naive `Dummy` | `LogisticRegression (balanced)` | **`XGBoost Baseline (spw=1.0)`** | **`XGBoost Weighted (spw=599.0)`** |
| :--- | :---: | :---: | :---: | :---: |
| **Precision** *(Alert Accuracy)* | `0.0000` | `0.0545` (`5.45%`) | **`0.9339` (`93.39%` — `17.1x` Leap!)** | `0.6596` (`65.96%`) |
| **Recall** *(Fraud Caught)* | `0.0000` | `0.9155` (`130/142`) | `0.7958` (`113/142`) | **`0.8732` (`124/142`)** |
| **F1 Score** | `0.0000` | `0.1029` | **`0.8593` (`8.35x` Leap!)** | `0.7515` |
| **ROC-AUC** | `0.5000` | `0.9768` | **`0.9825`** | `0.9808` |
| **PR-AUC** *(Gold Standard Metric)* | `0.0017` | `0.7054` | **`0.8452` (`+0.1398` Lift!)** | `0.8374` |
| **False Positives (`FP` — Innocent Users Blocked)** | `0` | `2,255` (`Disaster!`) | **`8` (`99.65%` Eliminated!)** | `64` |
| **Batch Inference Speed (`85,118` rows)** | `< 1 ms` | `~5 ms` | **`300.15 ms` (`0.00353 ms/row`)** | `~300 ms` |

Read that **False Positives** row twice:
Moving from a single flat linear plane (`LogisticRegression`) to rectangular non-linear boosted decision trees (`XGBoost`) dropped **innocent customer false declines from `2,255` down to JUST `8` out of `84,976` normal shoppers** — a **`99.65%` reduction in customer friction** — while scoring each transaction in **`3.5 microseconds` (`0.00353 ms`)**, `3,400x` under our `< 12ms` Day 56 Milestone SLA!

---

### 1.2 Visual `2x2` Confusion Matrix Walkthrough on Real Holdout Data (`85,118` Payments)

If you have never computed **Precision**, **Recall**, or **F1 Score** by hand before, trace our **actual Day 46 Kaggle holdout numbers** inside this exact `2x2` matrix (`XGBoost Baseline (n=100, depth=5, spw=1.0)` at probability cutoff `0.50`):

```text
                                      MODEL PREDICTION (at p >= 0.50)
                                 Predicted Legit (0)       Predicted Fraud (1)
                              ┌─────────────────────────┬─────────────────────────┐
  ACTUAL   Legit (0) [84,976] │  TN = 84,968  (Clean!)  │  FP = 8  (False Alarms) │
  GROUND                      ├─────────────────────────┼─────────────────────────┤
  TRUTH    Fraud (1) [   142] │  FN = 29  (Missed Frauds│  TP = 113  (Caught!)    │
                              └─────────────────────────┴─────────────────────────┘
```

Now plug those exact `4` integer counts directly into every core imbalanced-ML formula:
1. **Precision ("When our fraud engine alerts, how often is it truly fraud?"):**
   $$\text{Precision} = \frac{TP}{TP + FP} = \frac{113}{113 + 8} = \frac{113}{121} = \mathbf{0.93388 \approx 0.9339} \quad (\text{93.39\% Alert Accuracy!})$$
2. **Recall / Sensitivity ("Of all 142 criminals who swiped stolen cards, how many did we catch?"):**
   $$\text{Recall} = \frac{TP}{TP + FN} = \frac{113}{113 + 29} = \frac{113}{142} = \mathbf{0.79577 \approx 0.7958} \quad (\text{79.58\% Fraud Capture!})$$
3. **Harmonic Mean (`F1 Score`):**
   $$F_1 = \frac{2 \cdot P \cdot R}{P + R} = \frac{2 \times 0.93388 \times 0.79577}{0.93388 + 0.79577} = \mathbf{0.8593}$$
4. **False Positive Rate (`FPR` — Innocent Shopper Insult Rate):**
   $$\text{FPR} = \frac{FP}{FP + TN} = \frac{8}{84,976} = \mathbf{0.0000941} \quad (\text{Only 1 innocent reject in every 10,622 legitimate cards!})$$
5. **Why Accuracy Alone Deceives (`99.8332%` Dummy vs `99.9565%` XGBoost):**
   Notice Dummy scores `84,976 / 85,118 = 99.8332%` while catching **`TP = 0`** criminals (`Recall = 0.0000`)! Always inspect **Precision**, **Recall**, and **PR-AUC (`0.8452`)** first!

---

## 2. Story Bridge From Day 44 (`0.0545` Linear Precision) & Day 45 (`37`-Feature Matrix) to Day 46 (`0.9339` Tree Precision)

Look closely at how Days 43–46 interlock like precision gears:
* **Day 43 (`services/fraud-ml/`):** Constructed the FastAPI ASGI service, Pydantic v2 bounds (`HTTP 422`), and `CLEARED / REVIEW / DECLINED` triage boundaries.
* **Day 44 (`app/eda.py`):** Audited all `284,807` real Kaggle swipes (`0.1727%` fraud), proved `99.83%` Dummy Accuracy = `0%` fraud catch, exposed `1,081` duplicates, and demonstrated why `LogisticRegression` hits only `5.45%–6.50%` Precision.
* **Day 45 (`app/features.py` & `app/feature_store.py`):** Removed those `1,081` duplicates (`284,807 -> 283,726`), compressed `Amount` skewness `16.98 -> 0.16` (`amount_log1p`), encoded cyclic `(hour_sin, hour_cos)`, added `$0` & `<= $10` probe indicators, sealed `37` ordered columns under SHA-256 `e4daf486...`, and wired Go Phase 2 Redis velocity/geo-hop keys (`feast-novaris-v1.0`).
* **Day 46 (TODAY — `app/train_baseline.py`):** Trains **`XGBClassifier`** over that sealed `37`-column deduplicated dataset, benchmarks `Precision`, `Recall`, `F1`, `ROC-AUC`, `PR-AUC`, sweeps `ADR-0011` cutoffs (`0.20`, `0.50`, `0.70`, `0.90`), extracts Top-10 Gain signals, and persists native `models/xgb_fraud_baseline_v1.json` (`259,998 bytes`) ready for **Day 47 `.onnx` serialization**!

---

### 2.2 FinTech Business Impact Analysis: What Eliminating `2,247` False Alarms Means for Merchants & Cardholders

Imagine operating NOVARIS across `10,000,000` daily checkouts. On our `85,118`-row holdout slice alone:
1. **`LogisticRegression` (`FP = 2,255`, `TP = 130`):** Every `18` fraud alerts generated **`17` outraged genuine shoppers** whose legitimate grocery, flight, or rent payments bounced (`5.45%` alert precision)! Compliance analysts drown in `2,385` manual review tickets!
2. **`XGBoost Baseline` (`FP = 8`, `TP = 113` at cutoff `0.50`):** Only **`121` total alerts**, of which **`113` (`93.39%`) are genuine criminals** and only **`8` (`0.0094%` of normal shoppers!)** ever get inconvenienced!
3. **And Watch Cutoff `0.90` (`NOVARIS Auto-Decline Gate`):** Precision climbs to **`0.9712` (`97.12%`)** with literally **`3` false declines out of `84,976` legitimate transactions (`TP = 101`)**, while borderline probabilities `0.20 .. 0.89` route safely into PostgreSQL `fraud_reviews` (`Day 5` human compliance triage)!

---

### 2.3 FinTech Domain Knowledge: How Carding Probes, Account Drains & Late-Night Bursts Map Into XGBoost Tree Paths

Why does real payment fraud defeat simple SQL rules (`WHERE amount > 5000`) yet collapse dramatically inside a depth-5 XGBoost tree? Because criminal attack playbooks exhibit **conjunctive multi-signal signatures** discovered across **Days 44–45**:

| Attack Archetype Observed in Payment Rail | Behavioral Signature (`Why SQL Rules Miss It`) | How Depth-5 XGBoost Trees Catch It Cleanly |
| :--- | :--- | :--- |
| **1. Automated `\$0.00–\$10.00` Card-Testing Probe** *(Bots validating stolen CVVs via digital goods before cashing out)* | Ticket amount is tiny (`<= $10.00` — passes naive amount limits!), YET `V14` / `V12` / `V4` sit in extreme tail clusters during late hours (`23:00–05:59`). | **Path A:** `is_micro_probe_le_10 == 1` **AND** `V14 <= -2.8` **AND** `is_night_window == 1` $\implies +2.9$ log-odds! |
| **2. High-Ticket Account Takeover Drain** *(Adversary hijacks a session & drains `50x` typical spend in one transfer)* | `Amount` overlaps benign rent/travel purchases (`$500–$2,500`), so banning high amounts causes massive false positives (`FP`). | **Path B:** `amount_to_day44_median_ratio > 12.0` (`#7` Global Gain `5.8201`!) **AND** `V7 <= -1.9` **AND** `V10 <= -2.1`! |
| **3. Normal Cross-Border Consumer Spend** *(Cardholder buying airline tickets late at night)* | Nighttime purchase (`is_night_window = 1`) + elevated ticket size looks suspicious to a linear classifier (`FP = 2,255`!). | **Path C:** Even though `hour_sin` & `Amount` fire high, clean `V14 > -1.2` AND normal `V12 / V16` anchor a negative leaf (`-6.4` log-odds -> `0.0016` `CLEARED`)! |

Look at **Path C** in particular — that explains in plain English why **False Positives fell `99.65%` (`2,255 -> 8`) today**: linear models blindly ADD suspicion weights together whenever a legitimate traveler buys a flight at 2:00 AM, whereas XGBoost uses `AND` tree branches to veto false alarms unless BOTH behavioral anomalies AND PCA risk signals corroborate!

---

## 3. Absolute Beginner's Computer Science & Gradient Boosting Lexicon (`24` Core Terms Explained From Scratch)

| # | Term | Plain-English Beginner Meaning | Concrete Role in Day 46 (`services/fraud-ml`) |
| :-: | :--- | :--- | :--- |
| **1** | **Decision Tree** | A flowchart of `if / else` threshold splits (`if V14 <= -2.1 and amount_log1p > 1.2 -> leaf risk +0.42`) partitioning data into rectangular regions. | Each base learner inside `XGBClassifier` (`max_depth=5`, up to $2^5=32$ leaves). |
| **2** | **Ensemble Learning** | Combining predictions from many simpler models so individual mistakes cancel out while shared signal amplifies. | Summing `100` sequential regression trees (`n_estimators=100`). |
| **3** | **Gradient Boosting** | Training trees **sequentially** (`tree 1 -> tree 2 -> ... -> tree 100`) where each new tree learns exclusively from residual errors left by previous trees. | Core training loop inside XGBoost (`F_m(x) = F_{m-1}(x) + eta * f_m(x)`). |
| **4** | **Residuals / Gradients ($g_i$)** | Signed gap between predicted probability $p_i$ and true truth $y_i \in \{0, 1\}$ ($g_i = p_i - y_i$); tells tree `m` which direction & how hard to nudge each sample. | Missed fraud ($y=1, p=0.05$) emits large negative gradient $-0.95$. |
| **5** | **Hessian ($h_i$)** | Second derivative measuring curvature / confidence of loss ($h_i = p_i(1 - p_i)$). Samples near $p=0.5$ have max curvature `0.25`; confident points near $0$ or $1$ have tiny Hessian. | Enables fast **Newton-Raphson** single-step leaf sizing in XGBoost! |
| **6** | **Log-Odds (Logit, $z$)** | Raw unconstrained additive score $\ln\frac{p}{1-p} \in (-\infty, +\infty)$ summed across all tree leaves before sigmoid squashes it back to $p \in (0, 1)$. | Trees sum raw log-odds: `z = z0 + f1(x) + f2(x) + ... + f100(x)`. |
| **7** | **Sigmoid Function ($\sigma(z)$)** | Smooth S-curve $\frac{1}{1 + e^{-z}}$ mapping raw summed tree log-odds cleanly into calibrated fraud probabilities `0.0 .. 1.0`. | Output of `.predict_proba(X)[:, 1]`. |
| **8** | **Split Gain (`Gain`)** | Mathematical score quantifying how much one `feature <= threshold` cut reduces regularized loss compared to leaving the node unsplit. | Extracted via `booster.get_score(importance_type="gain")` (`V14 = 50.4847`). |
| **9** | **L2 Leaf Regularization ($\lambda$)** | Penalty term (`reg_lambda=1.0`) in leaf weight denominator $H + \lambda$ shrinking extreme leaf jumps when a leaf holds only a few fraud rows. | Prevents a single noisy outlier from dominating predictions. |
| **10** | **Minimum Split Loss ($\gamma$)** | Complexity cost floor: if a tree split yields less loss reduction than $\gamma$, XGBoost **refuses to split** (post-pruning safety). | Guards against memorizing leaf noise on rare `<1%` targets. |
| **11** | **Learning Rate / Shrinkage ($\eta$)** | Scaling multiplier (`learning_rate=0.1`) damping every tree's contribution by `10%` so boosting walks slowly toward clean generalization. | Keeps `n_estimators=100` balanced without wild early overshooting. |
| **12** | **Max Tree Depth (`max_depth`)** | Maximum number of sequential `if/else` questions from root to leaf (`5` levels = up to `5`-way feature interactions like `V14 & V4 & Night & Amount`). | Depth `5` captures non-linear fraud pockets smoothly without memorizing IDs. |
| **13** | **Histogram Binning (`tree_method="hist"`)** | Pre-bucketing continuous float columns into `~256` quantile bins instead of sorting all `198,608` rows at every single split node (`O(#bins)` vs `O(N log N)`!). | Trains `100` trees across `198k x 37` floats cleanly in `~8.9 seconds`! |
| **14** | **Row Subsampling (`subsample=0.8`)** | Randomly sampling `80%` of training rows before growing each tree (`Stochastic Gradient Boosting`) to reduce tree correlation & variance. | Standard regularization inside our `xgb_params` dict. |
| **15** | **Column Subsampling (`colsample_bytree=0.8`)** | Randomly picking `80%` (`~30` of `37`) features per tree so strong features (`V14`) don't block secondary features (`V7`, `V10`, `amount_to_median`) from growing. | Encourages diverse multi-factor ensembles cleanly! |
| **16** | **Base Score ($f_0$ / `base_score`)** | Initial prior prediction before Tree #1 grows (~base prevalence log-odds). | Default prior anchor before `sum(f_m)`. |
| **17** | **`scale_pos_weight` (`spw`)** | Multiplier scaling positive (`Class=1`) gradients & Hessians (`neg_train / pos_train = 599.02`) so rare frauds exert equal total gradient weight as normal traffic. | Compared head-to-head: `spw=1.0` (`P=0.9339`) vs `spw=599.0` (`R=0.8732`). |
| **18** | **Probability Calibration Shift** | Important subtlety: setting `scale_pos_weight = 599` pushes output probabilities upward (better Recall at `0.50`), so raw values no longer equal true prior odds! | Why `spw=1.0` keeps threshold `0.90` cleanly calibrated at `97.12%` Precision! |
| **19** | **PR-AUC (`average_precision_score`)** | Area under Precision-vs-Recall across ALL thresholds, ignoring massive True Negatives (`84,976` legit rows). | Primary Day 46 benchmark: **`0.8452`** vs Logistic **`0.7054`**! |
| **20** | **ROC-AUC** | Probability that a randomly picked Fraud transaction scores higher risk than a randomly picked Legitimate transaction (`0.9825`). | Complementary ranking metric cleanly beating `0.9768` Logistic. |
| **21** | **F1 Score** | Harmonic mean $\frac{2 \cdot P \cdot R}{P + R}$ rewarding models where *both* Precision and Recall are high simultaneously (`0.8593`). | Jumps **`8.35x`** over Logistic (`0.1029`). |
| **22** | **Threshold Sweep ($\tau$)** | Varying classification cutoff (`0.20`, `0.50`, `0.70`, `0.90`) on frozen model probabilities without re-training weights. | Maps probabilities directly into NOVARIS `REVIEW` (`70`) & `DECLINED` (`90`). |
| **23** | **Native JSON Model (`save_model`)** | Saving trained trees into open, deterministic cross-version JSON (`xgb_fraud_baseline_v1.json`) rather than fragile Python `pickle` files! | Eliminates Python version crashes & feeds Day 47 `.onnx` converter cleanly. |
| **24** | **Sidecar Metadata (`*.meta.json`)** | Paired JSON file sealing exact `feature_names`, `schema_sha256`, hyperparameters, and metrics beside binary/JSON model weights. | Guarantees zero column-order drift when reloading weights tomorrow! |

---

### 3.2 Dataset Deep Dive: ULB European Credit Card Data (`284,807 -> 283,726`), Duplicate Removal & Why `V1..V28` Are PCA Axes

Before touching a single line of XGBoost code, an ML engineer must deeply understand **where the numbers came from, what was scrubbed away for GDPR privacy, and what statistical traps lurk inside the CSV**:

1. **Origin & Time Horizon (`48` Hours of Live European Cardholder Traffic):**
   * Collected by Worldline & the Machine Learning Group at ULB (Université Libre de Bruxelles) over **two consecutive September 2013 days (`0 .. 172,792` seconds)**.
   * Raw row count: **`284,807` transactions**, of which only **`492` (`0.1727%`) are fraudulent (`Class = 1`)** — roughly **`1` fraud inside every `579` swipes**!
2. **Why `1,081` Identical Duplicate Rows Were Removed (`284,807 -> 283,726`, `473` Frauds Remaining):**
   * Real-world payment logs often record retry/settlement echoes with bit-for-bit identical values across all `30` features.
   * If you call `train_test_split(...)` **before deduplicating**, `19` duplicate fraud rows and `1,062` duplicate normal rows leak across BOTH `X_train` and `X_test` — letting decision trees memorize exact split coordinates (`V14 == -8.123456`) and falsely inflate holdout PR-AUC!
   * Calling `engineer_tabular_features_batch(raw_df, deduplicate=True)` inside `train_and_evaluate_xgb_baseline()` strips all `1,081` duplicates FIRST (`N = 283,726`, leaving `198,608` train / `331` frauds + `85,118` test / `142` frauds, true fraud rate **`0.1668%`**).
3. **Why `V1 .. V28` Look Like Abstract Floats Centered Around `0.0` (`PCA Orthogonalization`):**
   * Raw bank merchant descriptors (`merchant_category_code`, `issuer_bin`, `ip_country`, `card_present_flag`, `device_hash`) cannot be published cleanly under European PCI-DSS / GDPR privacy regulations.
   * ULB ran **Principal Component Analysis (`PCA`)**, rotating correlated merchant/device attributes onto **`28` mutually orthogonal (`uncorrelated`) eigen-axes** ordered by explained variance (`V1` captures highest variance -> `V28` captures subtle residual variance).
   * **Crucial Consequence for Models (`Logistic` vs `XGBoost`):**
     * Although PCA vectors have zero global covariance (`Corr(Vi, Vj) ≈ 0` overall), inside the tiny **`0.17%` fraud manifold**, non-linear clusters carve sharp localized islands (e.g., `V14` drops to **`-6.5906` median fraud** vs **`+0.0515` median legit**, while `V4` spikes to **`+4.1001` median fraud** vs **`-0.0245` median legit**!).
     * Linear Logistic Regression assigns each coordinate ONE global monotonic sign weight $w_k$, whereas XGBoost constructs rectangular multi-feature axis rules isolating ONLY those exact negative `V14 / V12 / V17 / V7 / V10` + positive `V4` fraud intersections!

---

### 3.3 Complete `37`-Feature Schema Dictionary (`KAGGLE_MODEL_FEATURE_ORDER`): Observed Medians, Scale & Role in Trees

Every model benchmarked today ingests the **exact same immutable `37`-column matrix** locked by `schema_sha256` (`e4daf4861c024f1d18d01f71cce5209ea3d4234a8e32b4677dccb9e3b3c7dd3c`):

| Feature Range | Column Name(s) | Data Type / Units | Real Kaggle Deduplicated Distribution (`N=283,726`) | Mathematical Transformation & Role in Day 46 XGBoost |
| :---: | :--- | :---: | :--- | :--- |
| **`#1`** | **`Time`** | `float64` (Seconds `0..172,792`) | Spans `48` hours (`2` diurnal merchant cycles) | Kept as monotonic baseline clock reference alongside cyclic Day 45 hour projections |
| **`#2–#29`** | **`V1 .. V28`** | `float64` (`PCA` Z-like components) | Key fraud medians (`V14=-6.59`, `V12=-5.44`, `V17=-5.16`, `V10=-4.47`, `V7=-2.90`, `V4=+4.10`) vs legit medians near `0.0` | Provide the core orthogonal latent signals; **8 of Top-10 Gain splits** (`#1 V14`, `#2 V7`, `#3 V10`, `#4 V12`, `#5 V17`, `#6 V4`, `#8 V1`, `#9 V16`, `#10 V8`!) come cleanly from PCA axes! |
| **`#30`** | **`Amount`** | `float64` (Euros `$0.00..$25,691.16`) | Legit median **`\$22.00`** (`mean=\$88.41`) vs Fraud median **`\$9.82`** (`mean=\$123.87`)! | Captures bimodal criminal ticket sizes: mass micro-probes near `\$1–\$10` PLUS high-ticket drains (`\$100–\$2,125`) |
| **`#31`** | **`amount_log1p`** | `float64` ($\ln(1 + \text{Amount})$) | Legit median `3.1355` vs Fraud median `2.3814`; compresses raw skewness `+16.98 -> +0.16`! | Smooths `StandardScaler` gradients for Logistic Regression & spreads `$0..$50` resolution cleanly inside `hist` quantile bins |
| **`#32`** | **`is_zero_amount`** | `float64` (`0.0` or `1.0`) | Fires when `Amount == 0.0` (`$0` card validation authorizations, `8.7x` fraud rate enrichment!) | Explicit binary indicator letting trees isolate exact `$0.00` carding probes in `1` split instead of boundary hunting |
| **`#33`** | **`is_micro_probe_le_10`** | `float64` (`0.0` or `1.0`) | Fires when `0 <= Amount <= $10.00` (~half of all frauds fall inside micro-probes!) | Explicitly encodes Day 44 micro-testing threshold cleanly (`is_micro_probe_le_10 == 1`) |
| **`#34`** | **`amount_to_day44_median_ratio`** | `float64` ($\text{Amount} / 22.00$) | Legit median `1.0000` (`mean=4.0188`) vs Fraud median `0.4464` (`mean=5.6305`) | **Ranked `#7` Globally by XGBoost Gain (`5.8201`)!** Expresses transaction size directly as multiples of a normal consumer purchase |
| **`#35–#36`** | **`hour_sin`, `hour_cos`** | `float64` ($[-1.0, +1.0]$) | Cyclic clock encoding `2*pi*(Time mod 86400)/86400` | Fixes midnight discontinuity so `23:59` sits continuously next to `00:01` without tree boundary wrap bugs |
| **`#37`** | **`is_night_window`** | `float64` (`0.0` or `1.0`) | Fires between `23:00` and `05:59` UTC (`3.0x` elevated fraud rate discovered in Day 44 EDA!) | Direct nocturnal risk indicator capturing overnight bot attacks while legitimate European sleepers sit inactive |

*(Note: Why are Day 45's **12 online Redis behavioral signals** like `tx_count_5m` and `geo_hop_speed_kmh` tracked in `ONLINE_BEHAVIORAL_FEATURES` yet trained separately? Because the ULB Kaggle CSV intentionally lacks `account_id` and `lat/lon` columns for GDPR anonymity! Day 46 locks the offline Kaggle benchmark over the canonical **`37`-column tabular contract**, while Days 48–55 fuse live Redis `12`-signal velocity + geo-hop scoring alongside `.onnx` inference in `services/fraud-ml`!)*

---

### 3.4 FinTech Fraud Domain Knowledge: Authorization vs. Clearing, Chargebacks, Carding Bots, ATO & False Decline Insult Costs

Every numerical decision threshold inside NOVARIS reflects **real-world card network economics (`Visa / Mastercard / SEPA` rules)**:

1. **Authorization vs. Clearing & Why `< 12 ms` Real-Time Scoring Is Non-Negotiable:**
   * **Authorization (`Real-Time`):** Happens in `150–400 ms` total round-trip while a shopper waits at a checkout terminal or e-commerce page (`Gateway -> Fraud Engine -> Issuer`). If fraud scoring takes `> 12 ms`, payment gateways time out or experience queue collapse under `3,500+ TPS`!
   * **Clearing & Settlement (`Batch / Ledger`):** Final double-entry movement of funds (`services/settlement`). Once fraud settles and money leaves an account, recovery becomes slow and legally expensive!
2. **True Fraud vs. Chargeback Liability (`Reason Code 10.4 — Card-Not-Present`):**
   * When a stolen card completes checkout and the real victim disputes the statement 30 days later, the merchant/processor suffers **double loss**: the stolen goods/cash **PLUS** non-refundable card-network **chargeback dispute fees** (`~$15–$50` penalty per dispute) and elevated `VAMP/ECP` fraud-rate fines (`> 0.90%` triggers processor probation!).
3. **False Decline ("Customer Insult Rate") — The Silent Revenue Killer:**
   * Industry studies consistently show **false declines hurt merchants far more in lifetime churn than raw fraud loss**: blocking a loyal shopper's `\$180` hotel booking (`FP`) often causes them to switch cards permanently!
   * Look back at Day 44's Logistic Regression: **`2,255` False Positives** = blocking **1 in every 38 innocent customers**! Day 46 XGBoost cut that down to **`8` (`0.0094%`)** at `0.50` and just **`3` (`0.0035%`)** at `0.90`!
4. **Card-Testing ("Carding Bots") vs. Account Takeover (`ATO`) vs. Friendly Fraud:**
   * **Carding:** Criminals feed `1,000` dark-web PAN/CVV tuples into automated scripts firing `\$0.00–\$1.00` charity/digital charges to identify live active cards cleanly.
   * **Account Takeover (`ATO`):** Phishing or credential-stuffing compromises a real session -> sudden **Geo-Hop (`Phase 2 / Day 45` `geo_hop_speed_kmh > 800`)** + **`5m` Velocity Burst (`tx_count_5m >= 10`)** + large drain!
   * **NOVARIS Three-Band Operational Policy (`ADR-0011`):**
     * **`0 – 69` (`CLEARED`):** Zero-friction instant approval (`TN = 84,968+`).
     * **`70 – 89` (`REVIEW`):** Soft-hold into PostgreSQL `fraud_reviews` (`Day 5`) or step-up 3DS2 OTP challenge without ruining legitimate users.
     * **`90 – 100` (`DECLINED`):** High-conviction hard block (`97.12%` Precision, only `3` FP out of `84,976` legit cards!).

---

### 3.5 Complete Day 46 Code, Model & Report Inventory

| Artifact Path | Format / Language | Role in Day 46 Pipeline | Link |
| :--- | :---: | :--- | :---: |
| **`services/fraud-ml/requirements.txt`** | Pip Manifest | Layers cleanly **`xgboost>=2.1.0,<3.0.0`** (`2.1.4` installed) atop Day 45 `redis` stack | [`requirements.txt`](../../../services/fraud-ml/requirements.txt) |
| **`services/fraud-ml/app/config.py`** | Python (`Pydantic`) | Adds **Group E**: `xgb_model_path`, `xgb_n_estimators=100`, `xgb_max_depth=5`, `xgb_learning_rate=0.1`, `xgb_eval_threshold=0.50` | [`config.py`](../../../services/fraud-ml/app/config.py) |
| **`services/fraud-ml/app/train_baseline.py`** | Python (`XGBoost/Sklearn`) | Deduplicated `37`-feature training orchestrator benchmarking 4 models, threshold sweeps, gain importances & JSON model save/reload | [`train_baseline.py`](../../../services/fraud-ml/app/train_baseline.py) |
| **`services/fraud-ml/app/cli_train.py`** | Python (`CLI`) | Runs baseline training (`python -m app.cli_train`), writes JSON metrics & richly styled NOVARIS Markdown report | [`cli_train.py`](../../../services/fraud-ml/app/cli_train.py) |
| **`services/fraud-ml/models/xgb_fraud_baseline_v1.json`** | Native XGBoost JSON | Saved `100`-tree boosted ensemble (`259,998 bytes`) consumed directly by Day 47 `.onnx` & Day 51 TreeSHAP | [`xgb_fraud_baseline_v1.json`](../../../services/fraud-ml/models/xgb_fraud_baseline_v1.json) |
| **`services/fraud-ml/models/xgb_fraud_baseline_v1.meta.json`** | JSON Sidecar | Seals `schema_sha256`, `37` ordered features, hyperparameters & holdout baseline metrics | [`xgb_fraud_baseline_v1.meta.json`](../../../services/fraud-ml/models/xgb_fraud_baseline_v1.meta.json) |
| **`services/fraud-ml/models/README.md`** | Styled Docs | Styled directory documentation for serialized NOVARIS fraud models | [`models/README.md`](../../../services/fraud-ml/models/README.md) |
| **`services/fraud-ml/reports/day46_xgb_baseline_metrics.json`** | JSON Benchmark | Complete machine-readable confusion matrices, timing telemetry, threshold sweeps & Top-10 gains | [`day46_xgb_baseline_metrics.json`](../../../services/fraud-ml/reports/day46_xgb_baseline_metrics.json) |
| **`services/fraud-ml/reports/day46_xgb_baseline_report.md`** | Styled Markdown | NOVARIS banner-styled report certifying `P=0.9339 / R=0.7958 / PR-AUC=0.8452` | [`day46_xgb_baseline_report.md`](../../../services/fraud-ml/reports/day46_xgb_baseline_report.md) |
| **`services/fraud-ml/tests/test_day46_xgb_baseline.py`** | Python (`pytest`) | `4` automated tests checking metric beating, train-only `spw`, save/reload `1e-6` parity, threshold monotonicity & missing-file errors | [`test_day46_xgb_baseline.py`](../../../services/fraud-ml/tests/test_day46_xgb_baseline.py) |
| **`services/fraud-ml/notebooks/day46_xgboost_baseline.ipynb`** | Jupyter Notebook | Executed human-style walkthrough notebook showing real Kaggle 4-model benchmark & threshold sweeps | [`day46_xgboost_baseline.ipynb`](../../../services/fraud-ml/notebooks/day46_xgboost_baseline.ipynb) |
| **`scripts/fraud_ml/verify_day46_baseline.{ps1,sh}`** | PowerShell / Bash | Cross-platform automated Day 46 verifier enforcing pytest + live CSV training + metric gate | [`verify_day46_baseline.ps1`](../../../scripts/fraud_ml/verify_day46_baseline.ps1) |

---

### 3.6 Complete End-to-End Training, Evaluation & Day 47 `.onnx` Bridge Architecture Diagram (Mermaid)

```mermaid
flowchart TB
    CSV["Kaggle creditcard.csv\n(284,807 Rows, 31 Raw Cols)"] -->|"Day 45 engineer_tabular_features_batch\ndeduplicate=True (-1,081 rows)"| Feat["283,726 x 37 Ordered Matrix\nschema_sha256: e4daf486..."]
    Feat -->|"Stratified 70/30 Split\nrandom_state=46"| Split["Train: 198,608 (331 Frauds)\nHoldout: 85,118 (142 Frauds)"]

    Split -->|"Baseline 1"| M1["Dummy (Always 0)\nPR-AUC=0.0017 | FP=0"]
    Split -->|"Baseline 2"| M2["Balanced Logistic (Day 44)\nP=0.0545 | R=0.9155 | FP=2,255"]
    Split -->|"Primary Baseline (spw=1.0)"| M3["XGBoost (100 trees, depth=5, hist)\nP=0.9339 | R=0.7958 | PR-AUC=0.8452 | FP=8"]
    Split -->|"Weighted Benchmark (spw=599.0)"| M4["XGBoost Weighted\nP=0.6596 | R=0.8732 | PR-AUC=0.8374 | FP=64"]

    M3 -->|"save_model()"| Art["models/xgb_fraud_baseline_v1.json\n(259,998 bytes) + .meta.json"]
    M3 -->|"Threshold Sweep + Gain"| Rep["reports/day46_xgb_baseline_*\n(JSON + Styled Markdown)"]
    Art -->|"Tomorrow"| Day47["Day 47 Deterministic .onnx Export\n& Day 48 <12ms ONNX Runtime"]
```

---

## 4. First-Principles Mathematics & Algorithmic Anatomy of XGBoost

### 4.1 Bagging (`Random Forest`) vs. Boosting (`XGBoost`): Parallel Independent Votes vs. Sequential Error Correction

Beginners often lump all tree algorithms together. Compare the two paradigms visually:

```text
  RANDOM FOREST (BAGGING — PARALLEL):
    Tree 1 (Bootstrap 1) ──► predict p1 ──┐
    Tree 2 (Bootstrap 2) ──► predict p2 ──┼──► SIMPLE AVERAGE -> Reduces Variance, leaves bias!
    Tree K (Bootstrap K) ──► predict pK ──┘     (Trees ignore each other's failures!)

  XGBOOST (GRADIENT BOOSTING — SEQUENTIAL CORRECTION):
    Prior Log-Odds (f0)
         │ (Residual Errors g1, h1)
         ▼
    Tree 1 ──► learns rough major split (V14 <= -2.1) ──► Residual Errors (g2, h2)
                                                               │
                                                               ▼
                                                          Tree 2 ──► catches missed night probes! ──► ... ──► Tree 100
    FINAL PREDICTION = sigmoid( f0 + 0.1*Tree1(x) + 0.1*Tree2(x) + ... + 0.1*Tree100(x) )
```

Think of **Gradient Boosting** like an adaptive team of `100` fraud specialists passing a difficult case file forward:
* Specialist `#1` quickly catches `60%` of obvious high-value card drains using `V14` and `V17`.
* Specialist `#2` is graded ONLY on **fixing Specialist #1's remaining mistakes** — discovering stealth `$0.00` carding probes at `03:00 AM`!
* Specialist `#3..#100` keep zooming into sharper, rarer fraud islands (`V4`, `V7`, `V12`, `amount_to_day44_median_ratio`) until marginal Gain falls below complexity threshold $\gamma$!

---

### 4.2 Binary Cross-Entropy Log-Loss, Sigmoid Logits & Additive Tree Predictions ($F_M(x) = f_0 + \eta \sum f_m(x)$)

For binary fraud classification ($y_i \in \{0, 1\}$), XGBoost minimizes **Binary Log-Loss (Cross-Entropy)** summed cleanly over all `198,608` training rows plus a **structural complexity penalty $\Omega(f_m)$** keeping trees simple:

$$\mathcal{L}^{(t)} = \sum_{i=1}^{n} l\bigl(y_i,\ \hat{y}_i^{(t-1)} + f_t(x_i)\bigr) + \Omega(f_t)$$

Where each sample's raw tree sum $z_i = \hat{y}_i^{(t)}$ lives in **log-odds space** $(-\infty, +\infty)$ and maps to fraud probability via **Logistic Sigmoid**:

$$p_i = \sigma(z_i) = \frac{1}{1 + e^{-z_i}}, \qquad l(y_i, z_i) = -\Bigl[y_i \ln(p_i) + (1 - y_i) \ln(1 - p_i)\Bigr]$$

And complexity regularization penalizes having too many leaves $T$ (`gamma`) OR huge leaf weights $w_j$ (`lambda`):

$$\Omega(f_t) = \gamma T + \frac{1}{2}\lambda \sum_{j=1}^{T} w_j^2$$

---

### 4.3 Second-Order Newton-Raphson Optimization: Gradients ($g_i = p_i - y_i$), Hessians ($h_i = p_i(1-p_i)$) & Exact Leaf Weights

Why was Tianqi Chen's **XGBoost** algorithm revolutionary compared to 1999 Gradient Boosting (`GBM`)? Because GBM used only first derivatives (slopes), requiring slow line searches, whereas XGBoost applies a **Second-Order Taylor Expansion**:

$$\mathcal{L}^{(t)} \approx \sum_{i=1}^{n} \left[ l(y_i, z_i^{(t-1)}) + g_i f_t(x_i) + \frac{1}{2} h_i f_t^2(x_i) \right] + \gamma T + \frac{1}{2}\lambda \sum_{j=1}^{T} w_j^2$$

Compute the exact calculus derivatives of Binary Cross-Entropy with respect to logit $z_i$:
1. **First Derivative (Gradient — direction & error size):**
   $$g_i = \frac{\partial l}{\partial z_i} = p_i - y_i$$
   - Suppose true label $y_i = 1$ (Fraud!), yet ensemble currently predicts $p_i = 0.05$ (missed it!). Then $g_i = 0.05 - 1 = \mathbf{-0.95}$ (massive negative gradient!).
2. **Second Derivative (Hessian — confidence curvature):**
   $$h_i = \frac{\partial^2 l}{\partial z_i^2} = p_i (1 - p_i)$$
   - Near uncertainty ($p_i = 0.50$), curvature $h_i = \mathbf{0.25}$ is maximized; on easy normal swipes ($p_i = 0.001$), curvature collapses to $h_i = 0.000999$.

Grouping all rows landing inside leaf $j$ ($I_j$), define $G_j = \sum_{i \in I_j} g_i$ and $H_j = \sum_{i \in I_j} h_i$. Setting the derivative with respect to leaf weight $w_j$ to zero yields **XGBoost's exact closed-form optimal leaf weight AND minimum leaf objective** in O(1):

$$w_j^* = -\frac{G_j}{H_j + \lambda}, \qquad \mathcal{L}^* = -\frac{1}{2}\sum_{j=1}^{T}\frac{G_j^2}{H_j + \lambda} + \gamma T$$

*(Look at how L2 smoothing `lambda` prevents tiny leaves: if a leaf accidentally catches 1 fraud row where $H_j = 0.01$, dividing by $0.01 + \lambda$ with $\lambda = 1.0$ caps the leaf jump safely instead of dividing by `0.01 -> 100x` explosion!!)*

---

### 4.4 Exact Regularized Split Gain ($\frac{G_L^2}{H_L+\lambda}$) & Why Trees Slice Non-Linear Fraud Islands That Crush Hyperplanes

When growing a tree node with totals $(G, H)$, testing a candidate threshold cut `V14 <= -2.35` partitions samples into **Left ($G_L, H_L$)** and **Right ($G_R, H_R$)**. XGBoost scores that exact cut in microseconds using **Gain**:

$$\text{Gain} = \frac{1}{2}\left[\frac{G_L^2}{H_L + \lambda} + \frac{G_R^2}{H_R + \lambda} - \frac{(G_L + G_R)^2}{H_L + H_R + \lambda}\right] - \gamma$$

Now see geometrically **why XGBoost raised Precision from `5.45%` (`2,255` FP) all the way to `93.39%` (`8` FP!)** while Logistic Regression struggled:
```text
   DAY 44 LINEAR LOGISTIC HYPERPLANE (1 Straight Cut):
   Feature V4 ^
              │   F   F       /   ← Fraud Island A (high V4, low V14)
              │    F         /
              │  L  L  L    /  F  ← Missed Fraud Island B (or drags 2,255 Legit "L" into Fraud!)
              │    L   L   /  L
              └───────────/──────────► Feature V14

   DAY 46 XGBOOST DECISION TREE (Axis-Aligned Non-Linear Boxes):
   Feature V4 ^
              │ ┌─────┐
              │ │ F F │           ← Box 1 cleanly carves Island A (0 FP!)
              │ └─────┘    ┌───┐
              │  L  L  L   │ F │  ← Box 2 isolates Island B cleanly!
              │    L   L   └───┘
              └──────────────────────► Feature V14
```
Because Day 44 showed payment fraud clusters into disjoint niches (`$0–$9` night probes vs. high-amount drains with extreme `V14`/`V17`/`V4`), a **depth-5 tree isolates tight multi-feature pockets** (`if V14 <= -2.4 and V4 >= 1.8 and hour_sin > 0.2`) without sweeping thousands of innocent normal consumers across a single global line!

---

### 4.5 Histogram Quantile Binning (`tree_method="hist"`), Subsampling & Regularization Knobs ($\eta, \lambda, \gamma, \text{max\_depth}$)

Training exact greedy splits over `198,608` rows $\times$ `37` columns $\times$ `100` trees would require sorting millions of floats at every node (`O(N · d · depth)`). Setting **`tree_method="hist"`** compresses each numeric column ONCE up front into `256` weighted quantile histogram bins (`LightGBM`-inspired sketch), allowing XGBoost to scan **`256` integer bin sums** per node!
* **Observed Training Time on Full Real `creditcard.csv` (`198,608 x 37`, 4 CPU Threads):** **`8,917.18 ms` (`~8.9 seconds`)**!
* **Observed Holdout Batch Scoring (`85,118` rows):** **`300.15 ms`** = **`0.003526 ms/row` (`3.53 microseconds` per payment!!)**!

---

### 4.6 Why Unweighted `spw=1.0` (`Precision=0.9339`) vs. `scale_pos_weight=599.0` (`Recall=0.8732`) Shift Log-Odds & Calibration

Look carefully at **both** XGBoost benchmarks in `day46_xgb_baseline_metrics.json`:
1. **`XGBoost Default` (`scale_pos_weight = 1.0`):**
   - `Precision = 0.9339` (`93.39%`), `Recall = 0.7958` (`113/142`), `F1 = 0.8593`, **`PR-AUC = 0.8452`**, `FP = 8`.
2. **`XGBoost Weighted` (`scale_pos_weight = 599.0`):**
   - Multiplies every positive training sample's Gradient $g_i$ and Hessian $h_i$ by **`599.02`** (`n_neg_train / n_pos_train`).
   - `Precision = 0.6596`, **`Recall = 0.8732` (`124/142` caught — `11` extra criminals trapped!)**, `F1 = 0.7515`, `PR-AUC = 0.8374`, `FP = 64`.

**Crucial ML Theory Lesson (`Why PR-AUC barely moves yet Precision vs Recall shifts massively`):**
Multiplying positive weights by `599` adds an asymptotic positive shift $+\ln(599) \approx \mathbf{+6.395}$ in raw log-odds space! Look at the numbers:
- Probability probabilities become systematically **pushed toward `1.0`** (`miscalibrated` relative to true prevalence `0.17%`), causing cutoff `0.50` to flag `188` alerts instead of `121`!
- Meanwhile, **`PR-AUC`** (`0.8452` vs `0.8374`) measures **overall rank quality across ALL thresholds**! That explains why Day 46 keeps **`spw=1.0`** as the **clean, calibrated baseline** (`FP=8`), while comparing **`spw=599.0`** proves clearly how cost-weighting trades `56` extra manual reviews to catch `11` more frauds! *(On Day 47–48, thresholding `spw=1.0` at `tau = 0.20` actually achieves **`Precision = 0.9023` AND `Recall = 0.8451` (`F1 = 0.8727`, only `13` FP!)** cleanly WITHOUT distorting calibration!!)*

---

### 4.7 Operational Decision Threshold Geometry (`0.20` Capture vs. `0.50` vs. `0.70` Review vs. `0.90` Auto-Decline)

Inspect our exact observed threshold sweep over **`XGBoost Default` (`85,118` holdout txns, `142` frauds)**:

```text
  PROBABILITY AXIS ON REAL KAGGLE HOLDOUT (p = predict_proba(X)[:, 1])
  0.00 ──────────────────── 0.20 ────────────── 0.50 ───────── 0.70 ───────── 0.90 ────► 1.00
                              │                  │               │              │
                     Recall: 0.8451     Recall: 0.7958   NOVARIS REVIEW   NOVARIS DECLINE
                     Prec:   0.9023     Prec:   0.9339   Prec: 0.9407     Prec:  0.9712!
                     FP=13 / TP=120     FP=8  / TP=113   FP=7  / TP=111   FP=3   / TP=101!
```
Notice how well-behaved **`XGBoost Baseline (spw=1.0)`** is cleanly across NOVARIS's **`ADR-0011` thresholds**:
* At **Auto-Decline (`p >= 0.90`):** **`97.12%` Precision**! Only **`3` false rejects** out of nearly **`85,000` honest purchases** (`99.9965%` specificity) while hard-blocking **`101`** clear fraud drains in `< 4 microseconds`!
* Between **`0.20 <= p < 0.90`:** Captures **`19` additional borderline frauds** with only **`10` extra alerts** routed cleanly into PostgreSQL `fraud_reviews` for compliance confirmation!

---

### 4.8 Learned Feature Importances (`Gain` vs. `Weight` vs. `Cover`) & Why `V14` Ranked #1 (`50.4847`)

XGBoost measures three distinct notions of feature importance:
1. **`gain` (Most Important for Truthful Signal):** Average reduction in regularized log-loss achieved whenever splits use feature $X$.
2. **`weight` (Split Frequency):** Total count of tree nodes across all `100` trees splitting on $X$.
3. **`cover`:** Number of observations weighted by Hessians passing through $X$'s splits.

Look at our real Top-10 Gain rankings in [`day46_xgb_baseline_report.md`](../../../services/fraud-ml/reports/day46_xgb_baseline_report.md):
* **`#1 V14` (`gain = 50.4847`, `116` splits):** `2.66x` larger average gain than #2 **`V7` (`18.9442`)**! Remember **Day 44 Section 4.10** predicted mathematically from **non-parametric `Single-Feature AUC = 0.9492` & `KS = 0.8428`** that **`V14` would dominate decision trees over `V17`** — and live XGBoost Gain just proved that prediction **100% right** (`V14 = 50.48` #1 vs `V17 = 10.63` #5)!!
* **`#7 amount_to_day44_median_ratio` (`gain = 5.8201`):** Day 45's engineered median spend ratio entered the **Top-10 global splits** across `37` columns!

---

### 4.9 Complete Worked Hand-Calculation: Building Tree #1 Step-by-Step With Real Gradients & Hessians

To remove every trace of "black-box magic", let us trace **by hand** how XGBoost constructs its **very first split** on `4` concrete payment transactions (`T1`–`T3` legitimate, `T4` stolen card drain) using base prediction $F_0 = 0.0$ ($p_0 = \sigma(0.0) = 0.50$), shrinkage $\eta = 0.1$, L2 leaf regularization $\lambda = 1.0$, and split complexity penalty $\gamma = 0.0$:

| Tx ID | True Label $y_i$ | Feature `V14` | Initial Score $F_0$ | Initial Prob $p_0 = \sigma(F_0)$ | Gradient $g_i = p_0 - y_i$ | Hessian $h_i = p_0(1 - p_0)$ | Split Side (`V14 <= -2.0`) |
| :---: | :---: | :---: | :---: | :---: | :---: | :---: | :---: |
| **`T1`** | `0` (Legit) | `+0.40` | `0.00` | `0.5000` | `0.50 - 0 = +0.50` | `0.50 * 0.50 = 0.25` | Right (`> -2.0`) |
| **`T2`** | `0` (Legit) | `+0.90` | `0.00` | `0.5000` | `0.50 - 0 = +0.50` | `0.50 * 0.50 = 0.25` | Right (`> -2.0`) |
| **`T3`** | `0` (Legit) | `-0.20` | `0.00` | `0.5000` | `0.50 - 0 = +0.50` | `0.50 * 0.50 = 0.25` | Right (`> -2.0`) |
| **`T4`** | `1` (Fraud) | `-7.50` | `0.00` | `0.5000` | `0.50 - 1 = -0.50` | `0.50 * 0.50 = 0.25` | **Left (`<= -2.0`)** |

#### Step 1: Sum Gradients & Hessians Inside Left vs. Right Buckets
* **Root Total (Before Split):**
  $$G_{\text{root}} = (+0.50) + (+0.50) + (+0.50) + (-0.50) = +1.00, \qquad H_{\text{root}} = 4 \times 0.25 = 1.00$$
* **Left Child (`V14 <= -2.0` -> contains `{T4}`):**
  $$G_L = -0.50, \qquad H_L = 0.25$$
* **Right Child (`V14 > -2.0` -> contains `{T1, T2, T3}`):**
  $$G_R = +1.50, \qquad H_R = 0.75$$

#### Step 2: Evaluate Similarity Scores & Exact Regularized Split Gain ($\lambda = 1.0, \gamma = 0.0$)
Notice how XGBoost scores each bucket using $\frac{G^2}{H + \lambda}$ (`quality score`):
1. **Left Score:** $\frac{G_L^2}{H_L + \lambda} = \frac{(-0.50)^2}{0.25 + 1.0} = \frac{0.25}{1.25} = \mathbf{0.2000}$
2. **Right Score:** $\frac{G_R^2}{H_R + \lambda} = \frac{(+1.50)^2}{0.75 + 1.0} = \frac{2.25}{1.75} = \mathbf{1.2857}$
3. **Root Score:** $\frac{G_{\text{root}}^2}{H_{\text{root}} + \lambda} = \frac{(+1.00)^2}{1.00 + 1.0} = \frac{1.00}{2.00} = \mathbf{0.5000}$
4. **Split Gain:**
   $$\text{Gain} = \frac{1}{2}\big[0.2000 + 1.2857 - 0.5000\big] - 0.0 = \frac{0.9857}{2} = \mathbf{+0.4929} > 0 \quad (\text{Keep Split!})$$

#### Step 3: Compute Optimal Newton Leaf Weights $w_j^* = -\frac{G_j}{H_j + \lambda}$ & Advance Probabilities ($\eta = 0.1$)
* **Left Leaf (`Fraud Catcher`):** $w_L^* = -\frac{-0.50}{0.25 + 1.0} = \mathbf{+0.4000}$ -> Scaled update $= 0.1 \times (+0.4000) = +0.0400$.
  * New $T_4$ score $F_1(T_4) = 0.00 + 0.0400 = +0.0400 \implies p_1(T_4) = \sigma(+0.0400) = \mathbf{0.5100}$ *(Fraud confidence rises after Tree #1!)*
* **Right Leaf (`Legitimate Bucket`):** $w_R^* = -\frac{+1.50}{0.75 + 1.0} = \mathbf{-0.8571}$ -> Scaled update $= 0.1 \times (-0.8571) = -0.0857$.
  * New $T_{1..3}$ score $F_1(T_{1..3}) = 0.00 - 0.0857 = -0.0857 \implies p_1(T_{1..3}) = \sigma(-0.0857) = \mathbf{0.4786}$ *(Safe probability drops cleanly toward zero!)*

Across `100` sequential trees, Tree #2 re-evaluates $g_i^{(2)} = p_1 - y_i$ (now `0.5100 - 1 = -0.4900` on `T4`) and shrinks residuals over `V7`, `V10`, `V12`, `V4`, and `amount_to_day44_median_ratio` until fraud transactions climb above `0.95+` while clean swipes sit near `0.0001`!

---

### 4.10 Overfitting Diagnostics (`Train` vs. `Holdout` Measured Gap), PR-AUC Integration & Why Trees Need Zero `StandardScaler`

#### 1. Measured Generalization Gap Across `198,608` Train vs. `85,118` Holdout Transactions
A senior engineer ALWAYS compares **training-set fit vs. unseen holdout performance** immediately after saving a baseline to quantify memorization (`variance`) before tuning anything. We measured both directly on [`models/xgb_fraud_baseline_v1.json`](../../../services/fraud-ml/models/xgb_fraud_baseline_v1.json) against [`creditcard.csv`](../../../services/fraud-ml/data/creditcard.csv):

| Split Evaluated (`Day 46 Baseline`) | Rows (`Frauds`) | `ROC-AUC` | `PR-AUC` *(Average Precision)* | Diagnosis & Day 47–49 Actionability |
| :--- | :---: | :---: | :---: | :--- |
| **Training Partition (`70%`)** | `198,608` (`331`) | `0.9999` | `0.9905` | Near-ceiling separation across `331` training frauds (`train_time = 8.92s`) |
| **Stratified Holdout (`30%`)** | `85,118` (`142`) | **`0.9825`** | **`0.8452`** | Generalization gap: $\Delta \text{ROC} = 0.0174$, $\Delta \text{PR} = 0.1453$ |

Why does a `0.1453` PR-AUC gap naturally appear even with `max_depth=5`, `subsample=0.8`, `colsample_bytree=0.8`?
* Only **`331` fraud rows** exist in `198,608` training payments. Across `100` un-pruned depth-5 trees (`min_child_weight=1` default), later boosting rounds easily carve small leaf pockets around rare borderline frauds that do not repeat identically inside the `142` holdout frauds!
* That measured **`0.8452` holdout PR-AUC baseline** becomes our immutable yardstick: any future regularization (`min_child_weight`, `reg_lambda`, `early_stopping_rounds`, or `max_depth=4`) MUST **exceed `0.8452` holdout PR-AUC** (and shrink the `0.1453` train-test gap) to graduate!

#### 2. How `average_precision_score` (`PR-AUC`) Computes Step-Function Area Without Optimism Bias
Unlike smooth trapezoidal `ROC-AUC`, `sklearn.metrics.average_precision_score` integrates Precision-Recall cleanly via exact step-function weighting over sorted unique score thresholds $n = 1 \dots K$:

$$\text{PR-AUC} = \text{AP} = \sum_{n=1}^{K} \big(R_n - R_{n-1}\big) \cdot P_n$$

* Every time raising the threshold sensitivity captures one more true fraud ($\Delta R_n = R_n - R_{n-1} = \frac{1}{142} = 0.00704$), that slice is weighted directly by **exact Precision $P_n$ at that rank**!
* If the model places **`8` False Positives** among the top **`121` highest scores** (our real Day 46 count at `p >= 0.50`: `113 TP, 8 FP`), $P_n$ stays above `0.93`, driving **PR-AUC = `0.8452`** vs. Logistic Regression's **`0.7054`** (`2,255` False Positives dragging $P_n$ down to `0.05`!).

#### 3. Warm Single-Row Latency vs. Vectorized Batch Latency (`Why Day 47 ONNX Matters!`)
We also timed `100` consecutive **single-transaction warm Python inference calls** (`row = X_test.iloc[[0]]`, excluding cold load):
* **Vectorized Batch (`85,118` rows in 1 call):** **`300.15 ms`** = **`0.00353 ms/row` (`3.53 µs`)** — C++ OpenMP tree traversal dominates!
* **Single-Row Python + pandas `DataFrame` Call (`100`-run average):** **`21.038 ms`** per request — Python object validation, `pandas -> DMatrix` dtype inspection, and DataFrame indexing consume **`>99%` of that `21 ms` overhead**, exceeding NOVARIS's **`< 12 ms` real-time inference budget**!
* **Direct Architectural Payoff (`Days 47–48`):** Exporting `xgb_fraud_baseline_v1.json` -> `.onnx` and feeding dense `float32[1, 37]` NumPy buffers into C++ **`onnxruntime`** eliminates pandas + `DMatrix` construction overhead on every HTTP `/v1/score` call, collapsing single-row latency from `~21 ms` down below **`1–2 ms`**!

#### 4. Monotonic Transform Invariance & Native Default `NaN` Split Routing
Unlike Logistic Regression (where multiplying `Amount` by `1,000` corrupts L2 gradient step sizes unless wrapped in `StandardScaler`), XGBoost trees test pure inequality orderings (`feature <= threshold`):
* **Scale Invariance:** Multiplying any feature monotonically preserves **every rank ordering and every tree split point**, requiring **zero feature scaling**!
* **Native Sparsity / Missing-Value Routing:** If upstream Redis misses a velocity field (`NaN`), XGBoost does not crash (`ValueError: Input X contains NaN` as `LogisticRegression` does!). During training, every split node tests assigning missing samples **Left vs. Right**, permanently storing whichever default direction yields higher regularized Gain!

---

### 4.11 First-Principles Calculus Proof: Deriving $g_i = p_i - y_i$ and $h_i = p_i(1 - p_i)$ From Bernoulli Log-Likelihood

Beginners often ask: *"Where do those clean formulas $g_i = p_i - y_i$ and $h_i = p_i(1 - p_i)$ in `binary:logistic` actually come from?"* Follow these `4` lines of differential calculus:

1. **Sigmoid Probability Link From Raw Tree Log-Odds $\hat{y}_i$:**
   $$p_i = \sigma(\hat{y}_i) = \frac{1}{1 + e^{-\hat{y}_i}}, \qquad \text{whose derivative is famously } \frac{dp_i}{d\hat{y}_i} = p_i(1 - p_i)$$
2. **Negative Log-Likelihood (`Binary Cross-Entropy` Loss) on Label $y_i \in \{0, 1\}$:**
   $$l(y_i, \hat{y}_i) = -\big[y_i \ln(p_i) + (1 - y_i)\ln(1 - p_i)\big] = -y_i \hat{y}_i + \ln(1 + e^{\hat{y}_i})$$
3. **First Derivative (`Gradient` $g_i$) With Respect to Raw Margin $\hat{y}_i$:**
   $$g_i = \frac{\partial l}{\partial \hat{y}_i} = -y_i + \frac{e^{\hat{y}_i}}{1 + e^{\hat{y}_i}} = -y_i + p_i = \mathbf{p_i - y_i}$$
4. **Second Derivative (`Hessian` $h_i$ — Local Curvature!) With Respect to $\hat{y}_i$:**
   $$h_i = \frac{\partial^2 l}{\partial \hat{y}_i^2} = \frac{\partial}{\partial \hat{y}_i}(p_i - y_i) = \frac{dp_i}{d\hat{y}_i} = \mathbf{p_i(1 - p_i)}$$

Look at what that mathematical identity achieves automatically during fraud training:
* Whenever the model is **already super confident and right** ($p_i \approx 0.0001$ on legit $y_i=0$), $h_i \approx 0.0001$ is tiny -> future trees barely disturb safe shoppers (`FP = 8`!).
* Whenever a transaction sits right on an **uncertain borderline pocket** ($p_i \approx 0.50$), curvature $h_i = 0.25$ peaks at its mathematical maximum — concentrating tree-splitting effort precisely on ambiguous borderline cases!

---

### 4.12 Hyperparameter Coupling Mechanics (`n_estimators` vs `learning_rate`, `max_depth` Interaction Order & `subsample` Variance Control)

Beginners often memorize hyperparameter names without understanding **how every knob physically bends the decision boundary**:

| Hyperparameter Pair / Knob | Physical Role in Tree Ensembles | What Happens If Set Too Low vs. Too High on `creditcard.csv`? |
| :--- | :--- | :--- |
| **`max_depth = 5`** *(Interaction Order)* | A single split tests **1 feature** (1st-order effect). A depth-$d$ root-to-leaf path evaluates **`d` features jointly** (logical `AND` conjuncts up to `32` leaves/tree)! | `max_depth=1` (`stumps`) cannot model multi-feature islands (`FP` rises cleanly); `max_depth=12` can allocate `4,096` leaves/tree and memorize individual training frauds (`331` frauds -> severe overfitting!) |
| **`learning_rate` ($\eta = 0.1$) $\times$ `n_estimators = 100`** | Shrinks every tree's leaf jump $w_j^* \mapsto \eta w_j^*$ so early coarse trees leave room for later nuanced residual corrections | High $\eta = 0.8$ overshoots narrow fraud valleys early; tiny $\eta = 0.01$ with only `n_estimators = 100` under-fits (`total budget` $\eta \times M = 1.0$ vs our baseline's $\eta \times M = 10.0$!) |
| **`subsample = 0.8`** *(Stochastic Bagging)* | Randomly samples `80%` of training transactions **without replacement** per boosting round | Eliminates correlated variance spikes when single borderline outliers repeatedly steer every consecutive tree |
| **`colsample_bytree = 0.8`** *(Feature Dropout)* | Exposes a fresh `80%` (`~30` of `37`) random feature subset per tree | Forces XGBoost to discover complementary fraud patterns (`V7`, `V4`, **`amount_to_day44_median_ratio`** Rank `#7`!) whenever dominant `V14` is masked out on ~20% of trees! |

Look closely at that fourth row (`colsample_bytree = 0.8`):
Without `colsample_bytree = 0.8`, greedy splitters lock onto **`V14`** (`Gain = 50.48`) inside the root of almost every early tree. Randomly hiding `20%` of columns per round forced Day 46's ensemble to evaluate **`amount_to_day44_median_ratio`**, unlocking an extra Top-10 clean split (`Gain = 5.8201`) and boosting holdout generalization!

---

### 4.13 Full Second-Order Taylor Expansion Derivation ($\tilde{\mathcal{L}}^{(t)} \to w_j^* \to \text{Gain}$)

Why can XGBoost score a tree split in **constant $O(1)$ closed-form arithmetic** without running numerical optimizers at every candidate threshold? Follow this complete mathematical proof step by step:

1. **Additive Loss at Boosting Round $t$:**
   $$\mathcal{L}^{(t)} = \sum_{i=1}^{n} l\bigl(y_i,\ z_i^{(t-1)} + f_t(x_i)\bigr) + \Omega(f_t), \qquad \Omega(f_t) = \gamma T + \frac{1}{2}\lambda \sum_{j=1}^{T} w_j^2$$
2. **Apply Second-Order Taylor Series Around Known Score $z_i^{(t-1)}$** ($f(z + \Delta z) \approx f(z) + f'(z)\Delta z + \frac{1}{2}f''(z)(\Delta z)^2$):
   $$\mathcal{L}^{(t)} \approx \sum_{i=1}^{n} \left[ l(y_i, z_i^{(t-1)}) + g_i f_t(x_i) + \frac{1}{2} h_i f_t^2(x_i) \right] + \gamma T + \frac{1}{2}\lambda \sum_{j=1}^{T} w_j^2$$
3. **Drop Constant Term $l(y_i, z_i^{(t-1)})$ (Independent of Tree $f_t$) & Group Observations By Leaf Index $I_j = \{i \mid q(x_i) = j\}$:**
   $$\tilde{\mathcal{L}}^{(t)} = \sum_{j=1}^{T} \left[ \left(\sum_{i \in I_j} g_i\right) w_j + \frac{1}{2}\left(\sum_{i \in I_j} h_i + \lambda\right) w_j^2 \right] + \gamma T = \sum_{j=1}^{T} \left[ G_j w_j + \frac{1}{2}(H_j + \lambda) w_j^2 \right] + \gamma T$$
4. **Minimize Each Independent Quadratic Parabola $a_j w_j^2 + b_j w_j$ by Setting $\frac{\partial \tilde{\mathcal{L}}}{\partial w_j} = 0$:**
   $$G_j + (H_j + \lambda) w_j = 0 \quad \implies \quad \boxed{w_j^* = -\frac{G_j}{H_j + \lambda}}$$
5. **Substitute $w_j^*$ Back Into $\tilde{\mathcal{L}}^{(t)}$:**
   $$\tilde{\mathcal{L}}^* = \sum_{j=1}^{T} \left[ -\frac{G_j^2}{H_j + \lambda} + \frac{1}{2}\frac{G_j^2}{H_j + \lambda} \right] + \gamma T = \boxed{-\frac{1}{2}\sum_{j=1}^{T}\frac{G_j^2}{H_j + \lambda} + \gamma T}$$
6. **Exact Split Gain ($\text{Loss}_{\text{before}} - \text{Loss}_{\text{after}}$):**
   Before splitting parent node $I = I_L \cup I_R$ (`1` leaf), its objective contribution is $-\frac{1}{2}\frac{(G_L + G_R)^2}{H_L + H_R + \lambda} + \gamma$. After splitting (`2` leaves), it becomes $-\frac{1}{2}\left(\frac{G_L^2}{H_L+\lambda} + \frac{G_R^2}{H_R+\lambda}\right) + 2\gamma$. Subtracting yields:
   $$\boxed{\text{Gain} = \frac{1}{2}\left[\frac{G_L^2}{H_L + \lambda} + \frac{G_R^2}{H_R + \lambda} - \frac{(G_L + G_R)^2}{H_L + H_R + \lambda}\right] - \gamma}$$

Every single `xgb_default.fit(X_train, y_train)` split in NOVARIS computes this exact closed-form score — guaranteeing **exact second-order optimal leaf sizing for ANY differentiable loss function**!

---

### 4.14 Tree Architecture & Complexity: `CART` vs. `Exact` vs. `XGBoost Hist` (`Weighted Quantile Sketch`), `LightGBM`, `CatBoost` & `Sparsity-Aware` Routing

| Tree Algorithm / Variant | Split Criterion | Continuous Feature Candidate Strategy | Missing / Zero (`NaN`) Handling | NOVARIS Fit Complexity & Notes |
| :--- | :---: | :--- | :--- | :--- |
| **`CART` Decision Tree (`sklearn`)** | Gini $1 - \sum p_k^2$ or Entropy $-\sum p_k \ln p_k$ | Exact sorting $O(n \log n)$ at root -> high variance alone | Imputation required externally in older pipelines | Overfits rare `< 0.2%` fraud pockets when used standalone |
| **`Random Forest` (`Bagging`)** | Independent Gini trees averaged in parallel | Exact/random feature splits | Requires imputer cleanly before `.fit()` | Cannot focus sequentially on hard missed residuals |
| **`XGBoost Exact` (`tree_method="exact"`)** | Second-order Newton Gain ($G^2/(H+\lambda)$) | Scans ALL `198,608` unique thresholds per node | **Sparsity-Aware Default Direction!** | Slow on `> 200k x 37` floats cleanly avoided on Day 46 |
| **`XGBoost Hist` (`SELECTED Today`)** | **Second-order Newton Gain** | **`256`-bin Weighted Quantile Sketch (`Hessian`-weighted!)** | **Sparsity-Aware Default Direction!** | **Trains in `8.92s`**, scores `85k` rows in **`300 ms`** (`3.5 µs/row`)! |
| **`LightGBM` (`Histogram Leaf-Wise`)** | Second-order Newton Gain | GOSS + EFB histograms, **best-first (`leaf-wise`) growth** | Sparsity-aware default direction | Fast too, yet `level-wise` XGBoost transfers cleanest across Day 47 `onnxmltools`! |
| **`CatBoost` (`Oblivious Trees`)** | Symmetric oblivious splits (same split across entire level) | Ordered target statistics | Minimal-value routing | Great on high-cardinality strings (`country`), whereas Kaggle inputs are all dense floats |

#### How XGBoost's `Weighted Quantile Sketch` (`tree_method="hist"`) & `Sparsity-Aware Split Finding` Work
1. **Why Weight Quantile Bins By Hessian $h_i$ Instead of Uniform Sample Counts?!**
   Standard quantiles slice `[0%, 1%, ..., 100%]` assuming every row matters equally. Inside XGBoost, a sample's curvature weight in second-order loss $\frac{1}{2} h_i \bigl(f_t(x_i) - (-g_i/h_i)\bigr)^2$ equals **$h_i$**! Therefore `Weighted Quantile Sketch` places finer split bin resolution directly where **uncertainty weights $h_i = p_i(1-p_i)$ are largest** (rare ambiguous transactions)!
2. **How Sparsity-Aware Split Finding Learns Default `NaN` Branches Automatically:**
   Suppose an upstream Go Redis call times out tomorrow and `tx_count_5m` arrives as `NaN`:
   * During training, XGBoost iterates **ONLY over non-missing entries** left-to-right (putting all missing points into Left), then repeats scanning right-to-left (putting all missing points into Right) — permanently storing whichever branch yields higher regularized Gain inside JSON attribute `default_left`!

---

### 4.15 Multi-Round Boosting Trace (`Tree #1 -> Tree #2`) & Exact Mathematical Proof Why Linear Planes Fail Non-Linear XOR Fraud

First see cleanly **why Day 44's `LogisticRegression` emitted `2,255` False Positives (`Precision = 5.45%`) even on engineered features**:
Suppose legitimate shoppers reside in **Quadrants `(+, +)` and `(-, -)`** while automated fraud scripts operate in **`(+, -)` and `(-, +)`** (the classic non-linear `XOR` configuration across two PCA coordinates `V14` and `V4`):

| Point Class | Coordinate $(x_1 = V_{14}, x_2 = V_4)$ | True Label $y$ | Linear Logit $\hat{z} = w_0 + w_1 x_1 + w_2 x_2$ | Depth-2 Tree (`if x1 <= 0 then (if x2 > 0 -> +1 else -1)`) |
| :---: | :---: | :---: | :---: | :---: |
| **Legit A** | `(-2, -2)` | `0` | Cannot place `(+, -)` AND `(-, +)` cleanly on one side of a straight cut while keeping BOTH `(-, -)` AND `(+, +)` on the other! | **`-1` -> Clean (`0`)** ✅ |
| **Legit B** | `(+2, +2)` | `0` | Violated by any straight boundary separating Fraud A & B (`50%` ceiling!) | **`-1` -> Clean (`0`)** ✅ |
| **Fraud A** | `(-2, +2)` | `1` | Separated ONLY at cost of misclassifying Legit A or B (`2,255` FP!) | **`+1` -> Fraud (`1`)** ✅ |
| **Fraud B** | `(+2, -2)` | `1` | Separated ONLY by adding curved / tree interactions | **`+1` -> Fraud (`1`)** ✅ |

Now watch **sequential Multi-Round Boosting (`Tree #1 -> Tree #2`)** refine probabilities step by step using our worked transaction `T4` ($y_4=1, V_{14}=-7.50, V_7=-3.10$) from Section `4.9`:
* **After Tree #1 ($\eta = 0.1$):**
  - Score $F_1(T_4) = 0.0 + 0.1(+0.4000) = +0.0400 \implies p_1 = \sigma(+0.0400) = \mathbf{0.5100}$.
* **Entering Tree #2 (`Residual Error Update`):**
  - New Gradient drops cleanly slightly toward $0$: $g_4^{(2)} = p_1 - y_4 = 0.5100 - 1 = \mathbf{-0.4900}$ (still strongly negative -> still demands upward boost!).
  - New Hessian: $h_4^{(2)} = 0.5100 \times 0.4900 = \mathbf{0.2499}$.
  - Suppose Tree #2 isolates `V7 <= -2.5` together with other missed anomalies giving leaf weight $w_{\text{T2}}^* = +0.3600$:
    $$F_2(T_4) = F_1(T_4) + 0.1(+0.3600) = +0.0400 + 0.0360 = +0.0760 \implies p_2 = \sigma(+0.0760) = \mathbf{0.5190}$$
* Repeated across `100` stacked shallow trees ($T_1 \dots T_{100}$), clean cards stay pushed deeply negative (`z ~ -6.5 -> p ~ 0.0015`) while multi-signal stolen transfers climb sharply positive (`z ~ +3.0 -> p ~ 0.953`)!

---

### 4.16 Imbalanced Evaluation Mathematics: `ROC-AUC` (`Mann-Whitney U`), `PR-AUC`, `Log-Loss`, `Brier Score`, `F2` & `MCC`

Day 46 records **6 distinct orthogonal families of ML metrics** so zero blind spots slip through under `< 0.2%` class skew:

1. **`ROC-AUC` = Pairwise Concordance Probability (`Mann-Whitney U Statistic`):**
   $$\text{ROC-AUC} = P\big(\hat{p}(x_{\text{fraud}}) > \hat{p}(x_{\text{legit}})\big) = \frac{1}{N_+ N_-}\sum_{i: y_i=1}\sum_{j: y_j=0} \mathbf{1}\bigl[\hat{p}_i > \hat{p}_j\bigr]$$
   * With **`0.9825`**, a randomly sampled stolen payment outranks a randomly sampled honest shopper **`98.25%` of the time**!
   * *Limitation:* Because $N_- = 84,976$ overwhelms $N_+ = 142$, letting `2,255` legit swipes outrank fraud leaves FPR tiny (`2.65%`) so `ROC-AUC` stays deceptively high (`0.9768` for Logistic!), hiding terrible Precision (`5.45%`).
2. **`PR-AUC` (`average_precision_score` = Exact Step Integration):**
   $$\text{PR-AUC} = \sum_{n=1}^{K} (R_n - R_{n-1}) \cdot P_n$$
   * **Blind baseline (`random / Dummy`):** `0.0017` (`= fraud prevalence`). **Logistic:** `0.7054`. **XGBoost Default:** **`0.8452`** (`+0.1398` leap!).
3. **Matthews Correlation Coefficient (`MCC` — Full `2x2` Balance Score in `[-1, +1]`):**
   $$\text{MCC} = \frac{TP \cdot TN - FP \cdot FN}{\sqrt{(TP+FP)(TP+FN)(TN+FP)(TN+FN)}}$$
   * Penalizes BOTH `FP` AND `FN` symmetrically regardless of imbalance!
4. **Recall-Weighted `F2 Score` (`beta = 2`, weights catching criminals `4x` above false alarms):**
   $$F_\beta = \frac{(1+\beta^2) \cdot P \cdot R}{\beta^2 P + R} \quad \implies \quad F_2 = \frac{5 \cdot P \cdot R}{4 P + R}$$
5. **Proper Scoring Rules Measuring Probability Calibration (`Log-Loss` & `Brier Score`):**
   $$\text{Brier Score} = \frac{1}{N}\sum_{i=1}^{N} (\hat{p}_i - y_i)^2$$
   * A model is **well-calibrated** when items assigned `p = 0.20` truly turn out fraudulent `20%` of the time — and ensemble mean $\bar{p}$ equals true fraud rate `0.001668`!

| Strategy Measured (`Holdout N=85,118`) | `MCC` | `F2` Score | `Log-Loss` *(Lower = Better)* | `Brier Score` *(Lower = Better)* | Predicted $\bar{p}$ vs True `0.001668` |
| :--- | :---: | :---: | :---: | :---: | :---: |
| **`DummyClassifier`** | `0.0000` | `0.0000` | `0.060131` | `0.001668` | `0.000000` (`Blind 0`) |
| **`LogisticRegression (balanced)`** | `0.2198` | `0.2201` | `0.114477` *(48x worse!)* | `0.024991` *(67x worse!)* | `0.076275` (`45.7x` over-confident!) |
| **`XGBoost Weighted (spw=599.0)`** | `0.7585` | `0.8201` | `0.005746` | `0.000881` | `0.004730` (`2.84x` over-shifted) |
| **`XGBoost Baseline (spw=1.0 @ 0.50)`** | **`0.8619`** | **`0.8200`** | **`0.002382`** *(Best!)* | **`0.000373`** *(Best!)* | **`0.001594`** *(Exact Calibration Match!)* |
| **`XGBoost Baseline (spw=1.0 @ 0.20)`** | **`0.8730`** *(Peak!)* | **`0.8559`** *(Peak!)* | *(Same calibrated probs)* | *(Same calibrated probs)* | **`0.001594`** |

---

### 4.17 Stratified Splitting Theory (`Hypergeometric Variance`), Duplicate Leakage & Scaler Isolation

Why does [`train_and_evaluate_xgb_baseline()`](../../../services/fraud-ml/app/train_baseline.py#L285) enforce `stratify=y` AND `deduplicate=True` BEFORE splitting?
1. **Hypergeometric Stability (`stratify=y`):** With only `473` frauds in `283,726` rows (`0.1667%`), naive uniform shuffling introduces variance $\text{Var}(K_{\text{test}}) = n \frac{M}{N}(1-\frac{M}{N})\frac{N-n}{N-1} \approx 99.3 \implies \sigma \approx \pm 10$ frauds across runs! Stratification locks **exact integer count `142` frauds in holdout (`0.1668%`) and `331` in train (`0.1667%`)** on every seed!
2. **Duplicate Row Leakage Math:** Leaving `19` duplicate frauds in before splitting means $P(\text{duplicate appears in BOTH train & test}) = 1 - (0.7^2 + 0.3^2) = 42\%$ of duplicate pairs! Removing all `1,081` duplicates FIRST reduces train-test exact overlap cleanly to **`0` rows**!
3. **Scaler Distribution Isolation:** Wrapping `LogisticRegression` inside `Pipeline([("scaler", StandardScaler()), ("clf", ...)])` ensures $\mu_{\text{train}}, \sigma_{\text{train}}$ never inspect a single `X_test` variance tail!

---

### 4.18 Systems Internals: Column-Block Cache Locality (`CSC`), Histogram Subtraction (`H_R = H_P - H_L`) & OpenMP (`n_jobs=4`)

Why can XGBoost fit `100` depth-5 trees over `198,608` transactions $\times$ `37` float columns (`7.35 million` training scalars!) in only **`8.92 seconds`** on 4 CPU cores while naive tree trainers stall for minutes? Three classic systems-engineering optimizations work together cleanly inside C++:

1. **In-Memory Compressed Column Blocks (`CSC` + Quantile Bin IDs):**
   * Before Tree #1 starts, `tree_method="hist"` compresses every float column ONCE into `uint8` / `uint16` histogram bin indices (`256` discrete buckets per feature) stored contiguously in column-major CPU L2/L3 cache blocks (`37` contiguous arrays!).
   * Every worker thread under `n_jobs=4` sweeps distinct feature blocks linearly (`sequential SIMD memory prefetch`), avoiding random pointer-chasing cache misses!
2. **Histogram Subtraction Trick ($H_{\text{right}} = H_{\text{parent}} - H_{\text{left}}$) — `50%` Free Compute Savings:**
   * When splitting a parent node with $N_P$ samples into Left ($N_L$) and Right ($N_R$) children, you do NOT scan both sub-partitions!
   * Instead, XGBoost accumulates gradient/Hessian histogram sums $(G_b, H_b)$ ONLY over the **smaller child** (`min(N_L, N_R)` rows — often `< 1%` of rows inside skewed fraud branches!), then subtracts element-wise across the `256` bins in $O(256)$ CPU vector instructions:
     $$G_{\text{large}, b} = G_{\text{parent}, b} - G_{\text{small}, b}, \qquad H_{\text{large}, b} = H_{\text{parent}, b} - H_{\text{small}, b}$$
3. **Cache-Aware Buffer Prefetching For Gradients:**
   * Because gradients $g_i$ and Hessians $h_i$ reside inside an indexed array while column blocks hold sorted row IDs, accessing $g_i$ directly could stall memory buses; XGBoost buffers gradient fetches inside thread-local L1 cache scratchpads so multi-core scaling stays linear up to `n_jobs=4`.

---

### 4.19 Inference Execution Architecture: `pandas` -> `DMatrix` Allocation Overhead (`21.04 ms`) vs. Vectorized Batch C++ (`3.53 us`)

Look cleanly at the two timing measurements we recorded today in NOVARIS:
* **85,118-row Batch Inference:** `300.15 ms` -> **`0.003526 ms` (`3.53 microseconds`) per transaction**.
* **Single-Row Python `.predict_proba(X.iloc[[0]])` (100-run warm mean):** **`21.038 ms` per request** (`~6,000x` slower per row!).

Understanding WHY prevents beginners from deploying raw scikit-learn/pandas wrappers straight into high-TPS FastAPI endpoints:
1. Every call to `xgb_default.predict_proba(single_row_df)` allocates Python wrapper objects, checks column dtypes across `37` pandas Series indices, builds a transient C++ `DMatrix` handle over OpenMP thread barriers (`n_jobs=4` synchronization overhead dwarfs scoring `1` row!), invokes `Predictor::PredictBatch`, copies results back into a Python NumPy view, and triggers garbage collection — spending **`> 20.9 ms`** on bookkeeping and **`< 0.01 ms`** on actual tree comparisons!
2. Across `3,704` total nodes (`100` trees $\times \approx 5$ depth checks per tree = **`~500` float comparisons total**!), the mathematical CPU work for ONE transaction is literally **~500 floating-point `if/else` comparisons** (`< 0.005 ms`!).
3. That exact hardware profile explains **NOVARIS Day 47 -> Day 48's architectural roadmap**: export the exact same tree logic to **ONNX (`xgb_fraud_baseline_v1.onnx`)** executed inside single-thread pre-warmed C++ **`onnxruntime.InferenceSession`** over dense `np.float32` buffers (zero `pandas`, zero per-call `DMatrix`!), slashing per-request HTTP `/v1/score` latency well below our **`< 12 ms` SLA**!

---

### 4.20 Initial Margin (`base_score`), Early-Stopping Leakage Discipline & FinTech Monotonicity Constraints

Three subtle modeling concepts separate production FinTech ML from textbook notebooks:

1. **Estimated Base Margin (`base_score = 0.11990462` Observed Inside `xgb_fraud_baseline_v1.json`):**
   * XGBoost 2.x automatically initializes logit bias $F_0 = \sigma^{-1}(\text{base\_score})$ before growing Tree #1 so every early residual centers accurately instead of wasting `5–10` trees solely shifting predictions from `0.50` down toward `0.0017`!
2. **Why Day 46 Does NOT Pass `X_test, y_test` Into `early_stopping_rounds`:**
   * A very common beginner bug is writing `.fit(X_train, y_train, eval_set=[(X_test, y_test)], early_stopping_rounds=20)` — which uses the holdout test set to decide the optimal tree count `M*`, silently leaking holdout noise into model selection!
   * On Day 46, we deliberately freeze clean deterministic **`n_estimators = 100`** with zero test-set peeking; on future hyperparameter tuning days (or nested cross-validation), early stopping uses strictly an internal carved-out validation fold from `X_train`!
3. **Domain Governance Preview (`monotone_constraints`):**
   * Financial compliance teams frequently enforce monotonicity rules cleanly inside tree splits (`e.g. +1 on velocity_spike_flag / tx_count_5m`): forcing XGBoost to block any candidate split where *more velocity* would produce a *lower* fraud score!

---

### 4.21 Conditional Higher-Order Interactions (`depth=5`) & Algorithmic Bridge to Day 51 Polynomial-Time `TreeSHAP`

Look at the geometric beauty of depth-5 binary trees for downstream explainability:
* Each root-to-leaf path encodes an explicit rule such as:
  $$\text{IF } (V_{14} < -3.62) \ \land\ (V_{12} < -2.10) \ \land\ (\text{amount\_to\_day44\_median\_ratio} > 3.5) \implies w = +0.44 \text{ log-odds}$$
* Unlike black-box multi-layer neural networks (`MLP`), tree ensembles obey **Lundberg & Lee's `TreeSHAP` dynamic programming theorem**:
  Shapley credit attributions $\phi_k(x)$ satisfying **Local Accuracy** ($f(x) = \phi_0 + \sum_{k=1}^{37} \phi_k(x)$) and **Consistency** can be computed in exact **$O(T L D^2)$ polynomial time** directly from the JSON booster structure saved today — guaranteeing zero black-box compliance risk when **Day 51** surfaces the Top-3 fraud reasons behind every declined card!

---

## 5. Complete Line-by-Line Code Walkthrough: Dissecting Every Day 46 File From Scratch

### 5.1 Progressive Dependency Addition (`requirements.txt`) & Hyperparameter Governance (`app/config.py`)

Inside [`services/fraud-ml/requirements.txt`](../../../services/fraud-ml/requirements.txt#L49-L53), we added **`xgboost>=2.1.0,<3.0.0`** (`2.1.4` installed cleanly alongside `numpy 2.2.6`, `scipy 1.15.3`, `scikit-learn 1.7.2`, `redis 5.3.1`).

Inside [`services/fraud-ml/app/config.py`](../../../services/fraud-ml/app/config.py#L158-L190), **Group E** exposes typed, environment-overridable hyperparameters (`NOVARIS_FRAUD_ML_XGB_*`) with strict runtime validation (`max_depth` strictly `1..16`, `learning_rate` in `(0.0, 1.0]`, `eval_threshold` in `(0.0, 1.0)`):
```python
    xgb_model_path: str = Field(default="models/xgb_fraud_baseline_v1.json", ...)
    xgb_n_estimators: int = Field(default=100, ge=1, ...)
    xgb_max_depth: int = Field(default=5, ge=1, le=16, ...)
    xgb_learning_rate: float = Field(default=0.1, gt=0.0, le=1.0, ...)
    xgb_eval_threshold: float = Field(default=0.50, gt=0.0, lt=1.0, ...)
```

---

### 5.2 Typed Metrics & Threshold Contracts (`services/fraud-ml/app/train_baseline.py#L60-L150`)

Every Day 46 output is captured inside frozen dataclasses (`ThresholdOperatingPoint`, `FeatureGainEntry`, `XGBoostBaselineReport`) reusing Day 44's `ModelEvaluationMetrics`:
* **Zero Mutable Metric Dictionaries:** Calling `report.to_dict()` recursively expands nested dataclasses via `dataclasses.asdict()`, yielding clean JSON serialization with zero ad-hoc string key typos.
* **`labels=[0, 1]` Inside `confusion_matrix()`:** Always passes explicit `[0, 1]` so tiny test folds or threshold edges never fail `.ravel()` unpacking even if predictions emit all zeros!

---

### 5.3 Leakage-Free Stratified Pipeline & Dual XGBoost Benchmark (`app/train_baseline.py#L250-L435`)

Trace every zero-leakage invariant enforced chronologically inside [`train_and_evaluate_xgb_baseline()`](../../../services/fraud-ml/app/train_baseline.py#L256-L435):
1. **Deduplicate BEFORE Splitting (`raw_rows = 284,807 -> dedup_rows = 283,726`):** `engineer_tabular_features_batch(raw_df, deduplicate=True)` strips all `1,081` identical rows (`19` duplicate frauds) BEFORE `train_test_split`, ensuring zero holdout test row ever hides inside `X_train`!
2. **Stratified `70/30` Split (`stratify=y`, `random_state=46`):** Locks exact `0.1667%` fraud share in both `X_train` (`198,608`, `331` frauds) and `X_test` (`85,118`, `142` frauds).
3. **Train-Only Ratio Calculation (`scale_pos_weight = train_legits / train_frauds`):** Computes `599.02` strictly from `y_train` — never inspecting `y_test` counts!
4. **Identical Holdout Fairness:** Evaluates `DummyClassifier`, `Pipeline([StandardScaler, LogisticRegression(class_weight="balanced")])`, `XGBClassifier(spw=1.0)`, and `XGBClassifier(spw=599.02)` on the **exact same `X_test, y_test` rows** with `perf_counter_ns()` timing!

---

### 5.4 Deterministic JSON Booster Serialization, Metadata Sidecars & Reload Parity (`save_xgb_baseline_model`)

Why NEVER serialize XGBoost models with Python `pickle` in production FinTech?!
- **Pickle Vulnerability #1:** Arbitrary code execution security risk (`CWE-502`).
- **Pickle Vulnerability #2:** Upgrading minor Python/XGBoost versions frequently breaks unpickling silently!
- **NOVARIS Standard (`save_xgb_baseline_model`):** Uses **`model.get_booster().save_model("xgb_fraud_baseline_v1.json")`** (pure platform-independent JSON tree representation, `259,998 bytes`) paired with **`xgb_fraud_baseline_v1.meta.json`** storing `schema_sha256` + `37` canonical feature names — and proven via `test_day46_xgb_baseline.py` to reload with **`<= 1e-6` bit probability equality**!

---

### 5.5 CLI Training Orchestrator (`app/cli_train.py`), Pytest Suite (`test_day46_xgb_baseline.py`) & Cross-Platform Verifiers

Running `python -m app.cli_train` or [`scripts/fraud_ml/verify_day46_baseline.ps1`](../../../scripts/fraud_ml/verify_day46_baseline.ps1):
1. Executes `pytest` (`test_day43_app.py` + `test_day46_xgb_baseline.py` -> `10/10` fast gate; or full suite `22/22` across Days 43–46).
2. Runs full baseline training on genuine `creditcard.csv`, writing [`models/xgb_fraud_baseline_v1.json`](../../../services/fraud-ml/models/xgb_fraud_baseline_v1.json), [`reports/day46_xgb_baseline_metrics.json`](../../../services/fraud-ml/reports/day46_xgb_baseline_metrics.json), and [`reports/day46_xgb_baseline_report.md`](../../../services/fraud-ml/reports/day46_xgb_baseline_report.md).
3. Verifies `xgb_default_baseline.pr_auc > dummy_baseline.pr_auc`, non-zero model bytes, and stamps **`DAY_46_XGB_BASELINE_VERIFIED`**.

---

### 5.6 Verbatim Code Dissection: Sweep, Top-Gain & Booster Engine (`services/fraud-ml/app/train_baseline.py#L177-L435`)

Below is the **exact production implementation** inside [`services/fraud-ml/app/train_baseline.py`](../../../services/fraud-ml/app/train_baseline.py) governing Day 46 evaluation, threshold sweeping, feature Gain extraction, and leakage-free training:

```python
# services/fraud-ml/app/train_baseline.py#L177-L236
def evaluate_threshold_sweep(
    y_true: np.ndarray,
    y_prob: np.ndarray,
    thresholds: Tuple[float, ...] = (0.20, 0.50, 0.70, 0.90),
) -> List[ThresholdOperatingPoint]:
    """Sweep decision boundaries cleanly matching NOVARIS CLEARED / REVIEW / DECLINED tiers."""
    band_labels = {
        0.20: "Aggressive Capture (Low Cutoff)",
        0.50: "Standard Classifier Cutoff",
        0.70: "NOVARIS Human Review Gate (`>= 70`)",
        0.90: "NOVARIS Auto-Decline Gate (`>= 90`)",
    }
    points: List[ThresholdOperatingPoint] = []
    for thr in thresholds:
        preds = (y_prob >= thr).astype(np.int64)
        _, fp, fn, tp = confusion_matrix(y_true, preds, labels=[0, 1]).ravel()
        points.append(
            ThresholdOperatingPoint(
                threshold=round(float(thr), 2),
                novaris_action_band=band_labels.get(round(float(thr), 2), f"Threshold >= {thr}"),
                precision=round(float(precision_score(y_true, preds, zero_division=0)), 4),
                recall=round(float(recall_score(y_true, preds, zero_division=0)), 4),
                f1=round(float(f1_score(y_true, preds, zero_division=0)), 4),
                false_positives=int(fp),
                false_negatives=int(fn),
                true_positives=int(tp),
                alert_volume=int(fp + tp),
            )
        )
    return points
```

**Why Every Engineering Guard Here Matters:**
1. **`labels=[0, 1]` Inside `confusion_matrix(...)`:** On very high thresholds (`0.999`) or small synthetic CI fixtures where zero predictions cross `thr`, calling `confusion_matrix(y_true, preds)` without `labels=[0, 1]` can return a `1x1` matrix and crash tuple unpacking (`ValueError: not enough values to unpack`)! Locking `labels=[0, 1]` guarantees an exact `2x2 -> 4-tuple` every run.
2. **`zero_division=0` on `precision_score` / `recall_score`:** Explicitly silences noisy scikit-learn `UndefinedMetricWarning` when `DummyClassifier` predicts zero frauds (`TP = 0, FP = 0`), cleanly returning `0.0000`.
3. **Dual Feature-Name / Fallback `f{idx}` Resolution (`_extract_top_gain_features#L215-L227`):**
   ```python
   booster = model.get_booster()
   gain_scores = booster.get_score(importance_type="gain")
   weight_scores = booster.get_score(importance_type="weight")

   # Map both raw feature names AND fallback `f0..f36` keys safely
   ranked_raw: List[Tuple[str, float, float]] = []
   for idx, feat in enumerate(feature_names):
       fallback_key = f"f{idx}"
       g_val = float(gain_scores.get(feat, gain_scores.get(fallback_key, 0.0)))
       w_val = float(weight_scores.get(feat, weight_scores.get(fallback_key, 0.0)))
       ranked_raw.append((feat, g_val, w_val))
   ```
   When XGBoost fits on a pandas `DataFrame`, `get_score()` keys on `"V14"`, `"V7"`, etc.; if ever fed raw `np.ndarray`, XGBoost emits positional `"f0".."f36"` keys (`Day 47` ONNX compatibility!). Checking `gain_scores.get(feat, gain_scores.get(fallback_key, 0.0))` keeps Gain extraction 100% immune to input container changes!
4. **Leak-Free Training Core (`train_and_evaluate_xgb_baseline#L343-L407`):**
   ```python
   xgb_params: Dict[str, Any] = {
       "n_estimators": int(n_estimators),
       "max_depth": int(max_depth),
       "learning_rate": float(learning_rate),
       "subsample": 0.8,
       "colsample_bytree": 0.8,
       "tree_method": "hist",
       "eval_metric": "aucpr",
       "random_state": int(seed),
       "n_jobs": 4,
   }
   xgb_default = XGBClassifier(**xgb_params, scale_pos_weight=1.0)

   train_start_ns = time.perf_counter_ns()
   xgb_default.fit(X_train, y_train)
   xgb_train_ms = (time.perf_counter_ns() - train_start_ns) / 1_000_000.0

   infer_start_ns = time.perf_counter_ns()
   xgb_def_prob = xgb_default.predict_proba(X_test)[:, 1]
   xgb_batch_infer_ms = (time.perf_counter_ns() - infer_start_ns) / 1_000_000.0
   ```
   Notice **`perf_counter_ns()`** (monotonic nanosecond clock, never `time.time()`) records exact training runtime (`8,917.18 ms`) and holdout batch scoring (`300.15 ms` -> `0.003526 ms/row`) right inside the immutable JSON telemetry report!

---

### 5.7 Verbatim Code Dissection: Report Generator & Argparse CLI (`services/fraud-ml/app/cli_train.py`)

Inside [`services/fraud-ml/app/cli_train.py`](../../../services/fraud-ml/app/cli_train.py), every baseline training run emits **three synchronized artifacts atomically**:
1. `models/xgb_fraud_baseline_v1.json` + `.meta.json` (model weights & SHA-256 contract lock).
2. `reports/day46_xgb_baseline_metrics.json` (structured machine-readable JSON consumed by verification scripts & Day 47 parity harnesses).
3. `reports/day46_xgb_baseline_report.md` (rendered automatically via `render_baseline_report_markdown(report)` with SVG banners, 8 Shields.io badges, Mermaid architecture DAG, 4-model matrix, threshold sweep, and Top-10 Gain table):

```python
# services/fraud-ml/app/cli_train.py#L141-L175
def write_baseline_artifacts(
    report: XGBoostBaselineReport,
    out_dir: Path,
) -> tuple[Path, Path]:
    """Persist structured JSON baseline telemetry and styled Markdown audit report."""
    out_dir.mkdir(parents=True, exist_ok=True)
    json_path = out_dir / "day46_xgb_baseline_metrics.json"
    md_path = out_dir / "day46_xgb_baseline_report.md"

    json_path.write_text(json.dumps(report.to_dict(), indent=2) + "\n", encoding="utf-8")
    md_path.write_text(render_baseline_report_markdown(report), encoding="utf-8")
    return json_path, md_path
```

CLI operators can override `--csv`, `--rows`, `--seed`, `--out-dir`, `--model-out`, or print pure JSON via `--json` for CI log parsing!

---

### 5.8 Automated Verification Suite: 4 Invariants (`test_day46_xgb_baseline.py`) & Cross-Platform Gates (`verify_day46_baseline.ps1`)

[`services/fraud-ml/tests/test_day46_xgb_baseline.py`](../../../services/fraud-ml/tests/test_day46_xgb_baseline.py) encodes **4 non-negotiable unit & integration assertions** isolated cleanly under pytest's `tmp_path` (so CI runs in seconds without overwriting production `models/`):

| Test Case Name | What It Proves Automatically | Exact Assertion Gate |
| :--- | :--- | :--- |
| **`test_day46_xgb_baseline_trains_and_beats_dummy_on_metrics`** | End-to-end training on synthetic Kaggle-schema CSV (`6,000` rows, `0.8%` fraud), `.meta.json` creation, & JSON save/reload parity | `xd.pr_auc > dummy.pr_auc`, `xd.roc_auc >= 0.90`, `xd.precision > 0.50`, `xw.recall >= 0.80`, `len(top_gain_features) == 10`, **`np.allclose(p_orig, p_load, atol=1e-6)`** |
| **`test_day46_threshold_sweep_and_report_artifacts_export`** | Alert monotonicity as cutoff tightens (`0.20 -> 0.90`) + JSON/MD styling export | `[pt.threshold for pt in sweep] == [0.20, 0.50, 0.70, 0.90]`, `sweep[0].alert_volume >= sweep[-1].alert_volume`, `"banner.svg" in md_text and "footer.svg" in md_text` |
| **`test_day46_missing_model_artifact_fails_clearly`** | Explicit fail-fast exception when loading absent model path | `with pytest.raises(FileNotFoundError): load_xgb_baseline_model(...)` |
| **`test_day46_threshold_sweep_unit_behavior`** | Exact integer arithmetic on confusion matrix boundaries (`>= thr`) | At `0.50`: `TP=2, FP=1, FN=0`; at `0.90`: `TP=1, FP=0, FN=1` |

Meanwhile [`scripts/fraud_ml/verify_day46_baseline.ps1`](../../../scripts/fraud_ml/verify_day46_baseline.ps1) (and its Linux sibling [`verify_day46_baseline.sh`](../../../scripts/fraud_ml/verify_day46_baseline.sh)) acts as the **4-stage production certification gate**: running pytest (`[1/4]`), training on real `creditcard.csv` (`[2/4]`), asserting `metrics.xgb_default_baseline.pr_auc > metrics.dummy_baseline.pr_auc` + verifying model bytes on disk (`[3/4]`), and printing **`STATUS: DAY_46_XGB_BASELINE_VERIFIED`** (`[4/4]`)!

---

### 5.9 Complete Verbatim Configuration Contract & Pydantic Settings (`services/fraud-ml/app/config.py#L159-L209`)

Never hardcode magic numbers inside `.fit(...)` calls across scripts! Look at [`services/fraud-ml/app/config.py`](../../../services/fraud-ml/app/config.py#L159-L209), where Day 46 parameters live side-by-side with FastAPI, EDA, and Redis Feast bounds inside ONE immutable Pydantic v2 singleton:

```python
# services/fraud-ml/app/config.py#L159-L209
    # --------------------------------------------------------------------------
    # Group E: XGBoost Baseline Training & Evaluation Settings (`Day 46`)
    # --------------------------------------------------------------------------
    # Captures reproducible Day 46 baseline hyperparameters and serialized artifact
    # path consumed cleanly by Day 47 deterministic `.onnx` export!
    xgb_model_path: str = Field(
        default="models/xgb_fraud_baseline_v1.json",
        description="Relative path to serialized Day 46 baseline XGBoost tree weights.",
    )
    xgb_n_estimators: int = Field(
        default=100,
        ge=1,
        description="Number of sequential additive decision trees in the XGBoost baseline.",
    )
    xgb_max_depth: int = Field(
        default=5,
        ge=1,
        le=16,
        description="Maximum depth of each boosting tree capturing non-linear interactions.",
    )
    xgb_learning_rate: float = Field(
        default=0.1,
        gt=0.0,
        le=1.0,
        description="Shrinkage step-size (`eta`) scaling each residual tree's contribution.",
    )
    xgb_eval_threshold: float = Field(
        default=0.50,
        gt=0.0,
        lt=1.0,
        description="Default probability cutoff separating predicted legitimate vs. fraud.",
    )

    model_config = SettingsConfigDict(
        env_prefix="NOVARIS_FRAUD_ML_",
        env_file=".env",
        env_file_encoding="utf-8",
        extra="ignore",
        frozen=True,
    )


@lru_cache(maxsize=1)
def get_settings() -> Settings:
    """Return a cached Settings singleton so route handlers share zero-overhead config."""
    return Settings()
```

**Why Beginners Benefit From This Pattern:**
1. **Zero Silent Config Drift:** Setting `NOVARIS_FRAUD_ML_XGB_MAX_DEPTH=99` in Docker fails cleanly on service startup (`ValidationError: Input should be less than or equal to 16`) instead of silently exhausting RAM during overnight training!
2. **Thread-Safe Immutability (`frozen=True`):** No module can mutate `settings.xgb_eval_threshold` mid-flight while scoring live HTTP traffic!
3. **12-Factor Environment Override:** Any CI job can test `NOVARIS_FRAUD_ML_XGB_N_ESTIMATORS=200` with zero code edits!

---

### 5.10 Complete Annotated Code Walkthrough: Frozen Contracts, Evaluator & Zero-Leakage Training Core (`app/train_baseline.py`)

Below is the **complete verbatim immutable contract & training orchestrator flow** inside [`services/fraud-ml/app/train_baseline.py`](../../../services/fraud-ml/app/train_baseline.py#L81-L176) and [`#L292-L385`](../../../services/fraud-ml/app/train_baseline.py#L292-L385) showing beginners how every dataclass field, confusion-matrix calculation, and leak-free benchmark executes end-to-end:

```python
# services/fraud-ml/app/train_baseline.py#L81-L175
@dataclass(frozen=True)
class ThresholdOperatingPoint:
    """Risk probability cutoff evaluation bridging ML scores to NOVARIS triage (`ADR-0011`)."""
    threshold: float
    novaris_action_band: str
    precision: float
    recall: float
    f1: float
    false_positives: int
    false_negatives: int
    true_positives: int
    alert_volume: int

    def to_dict(self) -> Dict[str, Any]:
        return asdict(self)


def evaluate_predictions(
    model_name: str,
    y_true: np.ndarray,
    y_pred: np.ndarray,
    y_prob: np.ndarray,
) -> ModelEvaluationMetrics:
    """Evaluate binary fraud predictions cleanly using imbalanced-aware ML metrics."""
    # Always pass `labels=[0, 1]` so even all-zero predictions (DummyClassifier)
    # return a guaranteed 2x2 matrix `[TN, FP, FN, TP]` instead of shrinking to 1x1!
    tn, fp, fn, tp = confusion_matrix(y_true, y_pred, labels=[0, 1]).ravel()
    return ModelEvaluationMetrics(
        model_name=model_name,
        accuracy=round(float(accuracy_score(y_true, y_pred)), 6),
        precision=round(float(precision_score(y_true, y_pred, zero_division=0)), 4),
        recall=round(float(recall_score(y_true, y_pred, zero_division=0)), 4),
        f1=round(float(f1_score(y_true, y_pred, zero_division=0)), 4),
        roc_auc=round(float(roc_auc_score(y_true, y_prob)), 4),
        pr_auc=round(float(average_precision_score(y_true, y_prob)), 4),
        true_negatives=int(tn),
        false_positives=int(fp),
        false_negatives=int(fn),
        true_positives=int(tp),
    )
```

Now trace the **4-Tier Leakage-Free Training Pipeline (`train_and_evaluate_xgb_baseline`)**:

```python
# services/fraud-ml/app/train_baseline.py#L300-L385 (conceptual verbatim flow)
feat_df = engineer_tabular_features_batch(raw_df, deduplicate=True)
X = feat_df[list(KAGGLE_MODEL_FEATURE_ORDER)].astype(np.float64)
y = feat_df[TARGET_COLUMN].to_numpy(dtype=np.int64)

X_train, X_test, y_train, y_test = train_test_split(
    X, y, test_size=0.30, random_state=seed, stratify=y
)
# Cost-sensitive weight comes ONLY from training partition (`198,277 / 331 = 599.02`)!
scale_pos_weight = float(int(len(y_train) - int(y_train.sum()))) / float(max(int(y_train.sum()), 1))

# Tier 1: Dummy | Tier 2: Pipeline([StandardScaler, LogisticRegression(balanced)])
# Tier 3: XGBClassifier(spw=1.0, hist, aucpr) -> P=0.9339, R=0.7958, PR-AUC=0.8452, FP=8
# Tier 4: XGBClassifier(spw=599.0)             -> P=0.6596, R=0.8732, PR-AUC=0.8374, FP=64
```

Every output is serialized deterministically into **native Booster JSON (`get_booster().save_model`)** — never unsafe Python `pickle` — alongside `.meta.json` locking the exact `37`-feature SHA-256 contract for Day 47 `.onnx` export!

---

### 5.11 End-to-End Code Explanation: Booster Serialization (`save_xgb_baseline_model`), Schema Sidecar & Metadata Injection (`#L240-L472`)

Trace lines `#L240-L472` of [`services/fraud-ml/app/train_baseline.py`](../../../services/fraud-ml/app/train_baseline.py#L240-L472) carefully to understand how weights, schema digests, and holdout proof lock together atomically:

1. **Deterministic JSON Persistence (`save_xgb_baseline_model`):**
   * Calls `model_path.parent.mkdir(parents=True, exist_ok=True)` so creating `models/xgb_fraud_baseline_v1.json` succeeds on fresh containers or clean git checkouts.
   * Executes `model.get_booster().save_model(str(model_path))`, writing plain UTF-8 structured JSON (`259,998 bytes`, `3,704` nodes across `100` trees).
   * Writes companion `model_path.with_suffix(".meta.json")` embedding `feature_store_version` (`feast-novaris-v1.0`), full `schema_sha256`, exact `feature_names` tuple order, exact `hyperparameters`, and holdout metrics.
2. **Fail-Fast Reload (`load_xgb_baseline_model`):**
   * Checks `if not model_path.exists(): raise FileNotFoundError(...)` explicitly before instantiating `XGBClassifier().load_model(...)`, blocking silent zero-prediction bugs verified by `test_day46_missing_model_artifact_fails_clearly`.
3. **Top-Gain Importance Extraction (`_extract_top_gain_features`):**
   * Merges `booster.get_score(importance_type="gain")` AND `weight` across both human feature names (`V14`) and ONNX fallback positional IDs (`f14`), sorting descending so `V14` (`50.4847`), `V7` (`18.9442`), `V10` (`14.9102`), ..., `amount_to_day44_median_ratio` (`5.8201`) populate the audit report deterministically.

---

### 5.12 End-to-End Code Explanation: Markdown Dashboard Generator & Argparse Entrypoint (`services/fraud-ml/app/cli_train.py`)

Trace how [`services/fraud-ml/app/cli_train.py`](../../../services/fraud-ml/app/cli_train.py) turns raw dataclasses into executive documentation & shell automation:
1. **`render_baseline_report_markdown(report)` (`#L36-L138`):**
   * Interpolates live metrics (`xgb_def.precision`, `xgb_def.pr_auc`, `scale_pos_weight`) directly into Shields.io URLs — escaping special characters cleanly (`%2F` for `/`, `--` for literal hyphens inside Shields labels, `urllib`-safe formatting) so every badge renders dynamically on GitHub!
   * Embeds a live **Mermaid `flowchart LR`** comparing all 4 tiers side by side, plus full `ADR-0011` threshold sweep and Top-10 Gain tables framed between NOVARIS `banner.svg` and `footer.svg`.
2. **`write_baseline_artifacts()` & `main()` (`#L141-L228`):**
   * Writes both `reports/day46_xgb_baseline_metrics.json` and `reports/day46_xgb_baseline_report.md` in one call.
   * Supports `--json` for CI pipelines (`python -m app.cli_train --json`) or prints crisp alignment-formatted console diagnostics recording exact `Dataset Source`, 4-model scores, latency (`8917.2ms / 300.15ms`), artifact byte count, and `Outcome Gate`.

---

### 5.13 End-to-End Code Explanation: 4-Stage Automated PowerShell & Bash Verifiers (`scripts/fraud_ml/verify_day46_baseline.ps1`)

Why wrap commands inside [`scripts/fraud_ml/verify_day46_baseline.ps1`](../../../scripts/fraud_ml/verify_day46_baseline.ps1) and [`verify_day46_baseline.sh`](../../../scripts/fraud_ml/verify_day46_baseline.sh)?
* **`$ErrorActionPreference = "Stop"` / `set -euo pipefail`:** Any single test or assertion failure aborts immediately with non-zero exit code (`CI fails loudly, zero false greens!`).
* **`[1/4] Fast Regression Gate`:** Executes `pytest tests/test_day43_app.py tests/test_day46_xgb_baseline.py` confirming FastAPI routes, leakage guards, threshold math, and `<= 1e-6` save/reload parity BEFORE fitting full Kaggle data.
* **`[2/4] Live Kaggle Training`:** Runs `python -m app.cli_train` regenerating models + reports.
* **`[3/4] Machine JSON Assertion`:** Parses `day46_xgb_baseline_metrics.json` natively via `ConvertFrom-Json`, verifying file existence AND mathematically enforcing `$metrics.xgb_default_baseline.pr_auc -gt $metrics.dummy_baseline.pr_auc`!
* **`[4/4] Outcome Certification`:** Prints `STATUS: DAY_46_XGB_BASELINE_VERIFIED` cleanly inside a `try { ... } finally { Pop-Location }` block restoring your terminal working directory safely!

---

## 6. Empirical Benchmark Findings From Genuine `creditcard.csv` (`283,726` Deduplicated Rows)

Captured verbatim from [`day46_xgb_baseline_metrics.json`](../../../services/fraud-ml/reports/day46_xgb_baseline_metrics.json):

* **Dataset Partition:** `284,807` raw -> `283,726` deduplicated (`1,081` duplicates removed). Train = `198,608` (`331` frauds, `198,277` legit, `scale_pos_weight = 599.02`); Holdout = `85,118` (`142` frauds, `84,976` legit).
* **Baseline Metrics Comparison:**
  - `DummyClassifier`: `Acc=99.8332%`, `P=0.0000`, `R=0.0000`, `ROC-AUC=0.5000`, `PR-AUC=0.0017`, `TP=0, FP=0, FN=142`
  - `LogisticRegression (balanced)`: `Acc=97.3366%`, `P=0.0545`, `R=0.9155`, `F1=0.1029`, `ROC-AUC=0.9768`, `PR-AUC=0.7054`, `TP=130, FP=2,255, FN=12`
  - **`XGBoost Baseline (spw=1.0)`:** `Acc=99.9565%`, **`P=0.9339`**, `R=0.7958`, **`F1=0.8593`**, **`ROC-AUC=0.9825`**, **`PR-AUC=0.8452`**, `TP=113`, **`FP=8`**, `FN=29`
  - **`XGBoost Weighted (spw=599.0)`:** `Acc=99.9037%`, `P=0.6596`, **`R=0.8732`**, `F1=0.7515`, `ROC-AUC=0.9808`, `PR-AUC=0.8374`, **`TP=124`**, `FP=64`, **`FN=18`**

---

### 6.2 Complete Side-by-Side Confusion Matrix Dissection & Error Cost Reduction

| Evaluation View (`Holdout = 85,118`) | Logistic (`balanced`) | XGBoost Default (`0.50`) | XGBoost @ `0.20` | XGBoost @ `0.90` Auto-Decline |
| :--- | :---: | :---: | :---: | :---: |
| **True Negatives (`TN` — Clean Clear)** | `82,721` | `84,968` | `84,963` | **`84,973`** (`99.9965%`!) |
| **False Positives (`FP` — Insulted Shoppers)** | `2,255` | **`8`** | `13` | **`3`** (`99.87%` drop vs LR!) |
| **True Positives (`TP` — Caught Criminals)** | `130` | `113` | `120` | `101` |
| **False Negatives (`FN` — Missed Chargebacks)** | `12` | `29` | `22` | `41` *(caught via `0.20–0.89` `REVIEW`!)* |
| **Positive Predictive Value (`Precision`)** | `5.45%` | **`93.39%`** | `90.23%` | **`97.12%`** |

---

### 6.3 Top-10 Learned Split Importance Matrix (`Gain` vs. `Weight`) & Continuity With Day 44 Rank Metrics

Every tree split executed during our `8.92s` real Kaggle training run is archived verbatim inside [`day46_xgb_baseline_metrics.json`](../../../services/fraud-ml/reports/day46_xgb_baseline_metrics.json) (`top_gain_features`). Inspect how cleanly **Day 46 tree splits confirm Day 44's exploratory statistical predictions**:

| Global Rank | Feature Name (`37`-Column Schema) | Avg Split Gain (`gain`) | Tree Splits Used (`weight`) | FinTech & Mathematical Interpretation |
| :---: | :--- | :---: | :---: | :--- |
| **`#1`** | **`V14`** | **`50.4847`** | `116` | **Uncontested root-split anchor:** Over `2.66x` the average loss reduction of #2, confirming Day 44's Single-Feature AUC (`0.9492`) prediction! |
| **`#2`** | **`V7`** | **`18.9442`** | `87` | Primary secondary rectifier partitioning borderline `V14` transactions away from high-value benign swipes |
| **`#3`** | **`V10`** | **`14.9102`** | `83` | Strong orthogonal PCA anomaly vector reinforcing `V14` during upper depth (`2–3`) interactions |
| **`#4`** | **`V12`** | **`11.2776`** | `80` | Deepening separation across negative-tail compromised card clusters |
| **`#5`** | **`V17`** | **`10.6323`** | `80` | High-variance linear tail component (`#1` in parametric Cohen's d, `#5` in non-linear tree Gain) |
| **`#6`** | **`V4`** | **`6.5183`** | **`117`** *(Most frequent!)* | Touched in `117` leaf refinements across `100` trees — fine-tuning probability calibration boundaries |
| **`#7`** | **`amount_to_day44_median_ratio`** | **`5.8201`** | **`1`** | **Day 45 engineered feature!** A single high-conviction early split immediately separated extreme ticket-size deviations cleanly |
| **`#8`** | **`V1`** | **`5.3783`** | `39` | Broad transaction structure projection separating recurring low-risk spend |
| **`#9`** | **`V16`** | **`4.3458`** | `70` | Secondary interaction partner paired frequently beneath `V14` and `V12` branches |
| **`#10`** | **`V8`** | **`3.9879`** | `52` | Residual cleanup splits refining tail probabilities inside deeper trees (`depth 4–5`) |

#### Key Quantitative Insights From Comparing `Gain` vs. `Weight`
1. **Why `V4` (`117` splits, `gain=6.52`) & `amount_to_day44_median_ratio` (`1` split, `gain=5.82`) Tell Opposite Stories:** `V4` acts as a steady **fine-tuning scalpel** (`117` small boundary cuts across leaves), whereas `amount_to_day44_median_ratio` fired ONCE on a critical magnitude division (`gain = 5.8201`) because raw monotonic cousins (`Amount`, `amount_log1p`) sit nearby under `colsample_bytree = 0.8`.
2. **Continuous Phase Continuity:** Even before Phase 4 ends on **Day 51 (TreeSHAP Explainability)**, every compliance auditor can trace exactly WHY the model alerts!

---

### 6.4 Operational Friction vs. Fraud Capture Analysis Across `ADR-0011` Threshold Tiers

Look at the **practical real-world alert triage cost** over the **`85,118` holdout payments** (`142` genuine frauds, `84,976` innocent cardholders):

| Decision Strategy (`Holdout = 85,118`) | Total Alerts Fired (`TP + FP`) | Honest Cardholders Blocked (`FP`) | Frauds Caught (`TP`) | Missed Frauds (`FN`) | Alert-to-Fraud Hit Rate (`Precision`) |
| :--- | :---: | :---: | :---: | :---: | :---: |
| **`LogisticRegression (balanced)`** | `2,385` | **`2,255`** *(1 in 38 shoppers blocked!)* | `130` (`91.55%`) | `12` | **`1` true fraud per `18.3` alerts** (`5.45%`) |
| **`XGBoost Weighted (spw=599.0)` @ `0.50`** | `188` | `64` | `124` (`87.32%`) | `18` | `1` true fraud per `1.52` alerts (`65.96%`) |
| **`XGBoost Baseline` @ `0.20` (`Review Floor`)** | `133` | **`13`** | `120` (`84.51%`) | `22` | `1` true fraud per `1.11` alerts (`90.23%`) |
| **`XGBoost Baseline` @ `0.50` (`Standard`)** | `121` | **`8`** | `113` (`79.58%`) | `29` | **`11` true frauds per `12` alerts (`93.39%`)** |
| **`XGBoost Baseline` @ `0.70` (`NOVARIS Review`)** | `118` | **`7`** | `111` (`78.17%`) | `31` | **`94.07%` valid fraud alerts!** |
| **`XGBoost Baseline` @ `0.90` (`Auto-Decline`)** | `104` | **`3`** *(0.0035% legit impact!)* | `101` (`71.13%`) | `41` | **`97.12%` hard-block confidence!** |

Look closely at the **queue workload drop** between Logistic Regression and NOVARIS XGBoost:
* With **Logistic Regression**, a fraud operations team reviewing `2,385` alerts wastes **94.5% of analyst time** calling angry innocent cardholders!
* With **Day 46 XGBoost Baseline (`spw=1.0`)**, lowering the alert cutoff all the way to **`0.20`** produces **only `133` alerts total** (`17.9x` less manual work!), catches **`120/142` (`84.51%`)** frauds, and triggers only **`13` false alarms** out of **`84,976` legitimate transactions (`99.985%` clean pass rate)**!

---

### 6.5 Probability Calibration Evidence (`Log-Loss = 0.002382`, `Brier = 0.000373`) & Illustrative Business Cost Model

Look at how well probability calibration AND business loss align across our exact **observed holdout counts** (`TP, FP, FN` over `85,118` payments):

#### 1. Measured Calibration vs. Over-Confidence Comparison
* Ground-truth holdout fraud rate: **`0.1668%` (`0.001668`)**.
* **`XGBoost Baseline (spw=1.0)`** outputs mean predicted risk **`0.001594`** (`0.1594%` — matching universe reality within `0.007%`!), achieves **`log_loss = 0.002382`** (`48x` cleaner than Balanced Logistic Regression `0.114477`!), and achieves **`Brier Score = 0.000373`** (`67x` lower squared error than Logistic Regression `0.024991`!).
* Meanwhile **`LogisticRegression (class_weight="balanced")`** inflates average probability to **`0.076275` (`7.63%`)** (`45.7x` above true base risk!), explaining mathematically why thresholding at `0.50` triggers **`2,255` False Positives**.

#### 2. Illustrative Payment Operations Net Value Model (Holdout Slice Example)
Consider an **illustrative unit-economics sensitivity formula** (`L_chargeback = \$150` per missed fraud `FN`, `C_friction = \$15` support/churn cost per false reject `FP`, vs `TP = 0` recovery leakage) applied strictly to our **exact measured holdout counts**:
* **Unprotected (`Dummy`, `0` caught, `142` missed):** Loss = `142 * \$150 = \$21,300` on `85,118` checkouts.
* **`LogisticRegression (balanced)` (`130` caught, `12` missed, `2,255` false declines):** Fraud loss drops to `\$1,800`, YET customer insult/churn explodes (`2,255 * \$15 = \$33,825`) $\implies$ **\$35,625 Total Loss** (actually *worse* than no model due to merchant customer attrition!!).
* **`XGBoost Baseline @ 0.50` (`113` caught, `29` missed, `8` false declines):** `29 * \$150 + 8 * \$15 = \$4,350 + \$120 = \$4,470` (`87.5%` total cost collapse vs Logistic!).
* **`XGBoost Baseline @ 0.20` (`120` caught, `22` missed, `13` false declines):** `22 * \$150 + 13 * \$15 = \$3,300 + \$195 = \mathbf{\$3,495}` (**lowest combined fraud + friction loss**, eliminating `\$17,805` net exposure cleanly on a 2-day slice!).

---

## 7. Interactive Jupyter Notebook (`day46_xgboost_baseline.ipynb`) & Serialized Model Registry (`models/`)

Every command and benchmark above can be inspected visually cell-by-cell inside **[`services/fraud-ml/notebooks/day46_xgboost_baseline.ipynb`](../../../services/fraud-ml/notebooks/day46_xgboost_baseline.ipynb)** (`4` live-executed cells against real `creditcard.csv`), while serialized tree weights live cleanly inside [`services/fraud-ml/models/`](../../../services/fraud-ml/models/README.md) alongside all synchronized docs (`app/README.md`, `reports/README.md`, `tests/README.md`, `notebooks/README.md`, `services/fraud-ml/README.md`).

---

### 7.2 Complete 9-Cell Walkthrough of `day46_xgboost_baseline.ipynb` (`nbformat 4.5`) & Serialized Artifacts Inventory

| Cell Index | Cell Type | Execution Order | Purpose Inside [`day46_xgboost_baseline.ipynb`](../../../services/fraud-ml/notebooks/day46_xgboost_baseline.ipynb) |
| :---: | :---: | :---: | :--- |
| **Cell `0`** | `Markdown` | — | Title banner (`# Day 46 — XGBoost Baseline Training & Imbalanced Fraud Evaluation`) & objective |
| **Cell `1`** | `Code` (`19` lines) | `[1]` | Environment imports (`xgboost`, `sklearn`, `app.features`), path setup & Day 45 schema lock verification |
| **Cell `2`** | `Markdown` | — | Step 1 heading: Kaggle loading, deduplication & `70/30` stratified split guarantee |
| **Cell `3`** | `Code` (`12` lines) | `[2]` | Reads `creditcard.csv`, runs `engineer_tabular_features_batch`, computes `scale_pos_weight` strictly on `y_train` |
| **Cell `4`** | `Markdown` | — | Step 2 heading: 4-strategy benchmark architecture (`Dummy` vs `LR` vs `XGBoost Default` vs `Weighted`) |
| **Cell `5`** | `Code` (`36` lines) | `[3]` | Fits all `4` models cleanly, records wall timings, Precision, Recall, F1, ROC-AUC, PR-AUC & `TN/FP/FN/TP` |
| **Cell `6`** | `Markdown` | — | Step 3 heading: Threshold sweep (`0.20 / 0.50 / 0.70 / 0.90`) & `Gain` feature importance inspection |
| **Cell `7`** | `Code` (`13` lines) | `[4]` | Prints full `ThresholdOperatingPoint` & Top-10 `Gain` tables directly against `creditcard.csv` |
| **Cell `8`** | `Markdown` | — | Step 4 takeaways bridging Day 46 JSON booster weights cleanly into **Day 47 `.onnx` serialization** |

#### Serialized Artifacts Inventory Registered Today (`services/fraud-ml/`)
* [`models/xgb_fraud_baseline_v1.json`](../../../services/fraud-ml/models/xgb_fraud_baseline_v1.json) (`259,998 bytes`): Portable native XGBoost JSON booster (`100` depth-5 trees).
* [`models/xgb_fraud_baseline_v1.meta.json`](../../../services/fraud-ml/models/xgb_fraud_baseline_v1.meta.json) (`69` lines): Locked `feast-novaris-v1.0` contract (`schema_sha256`), exact hyperparameters, and holdout telemetry.
* [`reports/day46_xgb_baseline_metrics.json`](../../../services/fraud-ml/reports/day46_xgb_baseline_metrics.json): Structured machine-readable benchmark telemetry (`4` models + sweep + Top-10 Gain).
* [`reports/day46_xgb_baseline_report.md`](../../../services/fraud-ml/reports/day46_xgb_baseline_report.md): Stylized executive visual report with Mermaid DAG & SVG banners.

---

## 8. Architectural Trade-Off Analysis ("Unoptimized Interpretable Baseline `n=100, depth=5` + Dual `spw` Benchmark vs. Premature GridSearchCV or Deep Neural Nets")

| Modeling Approach | PR-AUC / Precision | Interpretability & Speed | Day 47 `.onnx` Readiness | Decision |
| :--- | :---: | :---: | :---: | :--- |
| **1. Deep Neural Net (`MLP`)** | Requires tuning & scaling | ❌ Black-box weights, slower CPU scoring | Complex graph | Rejected for baseline |
| **2. Exhaustive 500-Trial `GridSearchCV`** | Risk overfitting holdout early | ❌ Slow (`hours`) without benchmark | Cluttered | Deferred past clean baseline |
| **3. Clean `XGBoost (100 trees, depth=5, hist)` + Dual `spw` & Threshold Sweep** | **`0.8452` PR-AUC / `93.39%` Precision (`3.5 µs/row`)** | ✅ **`8.9s` train + Gain + Day 51 TreeSHAP** | ✅ **Native `254 KB` JSON (`onnxmltools`-ready!)** | **SELECTED** |

---

## 9. Hands-On Beginner Laboratories (`Labs A–E`): Live Training, Threshold Sweeps, Reload Parity & Timing Probes

Run inside `C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml`:

* **Lab A (`Train Full Real Kaggle Baseline`):** `.\.venv\Scripts\python.exe -m app.cli_train` (inspect Precision `0.9339`, Recall `0.7958`, PR-AUC `0.8452`, `FP = 8`).
* **Lab B (`Single-Transaction Cold Latency Timing`):**
  ```powershell
  @'
  import time, numpy as np, pandas as pd
  from pathlib import Path
  from app.features import KAGGLE_MODEL_FEATURE_ORDER, engineer_tabular_features_batch
  from app.train_baseline import load_xgb_baseline_model
  m = load_xgb_baseline_model(Path('models/xgb_fraud_baseline_v1.json'))
  row = engineer_tabular_features_batch(pd.read_csv('data/creditcard.csv', nrows=5)).iloc[[0]][list(KAGGLE_MODEL_FEATURE_ORDER)].astype(np.float64)
  t0 = time.perf_counter_ns()
  p = float(m.predict_proba(row)[0, 1])
  print(f"Single-row XGB prob={p:.6f} | elapsed={(time.perf_counter_ns()-t0)/1e6:.3f} ms")
  '@ | .\.venv\Scripts\python.exe -
  ```
* **Lab C (`Verify Save/Reload Probability Parity`):** `.\.venv\Scripts\python.exe -m pytest -k "day46" -v` (asserts `np.allclose(..., atol=1e-6)`).
* **Lab D (`Inspect Top-10 Gain Importances via JSON`):** `(Get-Content .\reports\day46_xgb_baseline_metrics.json -Raw | ConvertFrom-Json).top_gain_features | Format-Table`
* **Lab E (`Open & Inspect Serialized Tree #0 Inside Native JSON`):** `.\.venv\Scripts\python.exe -c "import json; m=json.loads(open('models/xgb_fraud_baseline_v1.json').read()); print('Trees:', m['learner']['gradient_booster']['model']['gbtree_model_param']['num_trees'], 'Features:', m['learner']['feature_names'][:6])"`

---

### 9.2 Interactive XGBoost Inspection Cookbook: Overfitting Probe, Warm Latency & Raw JSON Tree Inspector

Run these interactive diagnostic snippets directly inside `services/fraud-ml` to verify train-vs-holdout generalization gaps, `100`-iteration single-row warm inference speed, and internal JSON tree topology on your own machine:

#### Script 1: Measure Train vs. Holdout Generalization Gap & Warm 1-Row Latency (`~16s`)
```powershell
@'
import time, numpy as np, pandas as pd
from sklearn.metrics import average_precision_score, roc_auc_score
from sklearn.model_selection import train_test_split
from app.config import get_settings
from app.features import KAGGLE_MODEL_FEATURE_ORDER, TARGET_COLUMN, engineer_tabular_features_batch
from app.train_baseline import load_xgb_baseline_model

settings = get_settings()
raw_df = pd.read_csv(settings.dataset_path)
feat_df = engineer_tabular_features_batch(raw_df, deduplicate=True)
X = feat_df[list(KAGGLE_MODEL_FEATURE_ORDER)].astype(np.float64)
y = feat_df[TARGET_COLUMN].to_numpy(dtype=np.int64)
X_train, X_test, y_train, y_test = train_test_split(X, y, test_size=0.30, random_state=46, stratify=y)

model = load_xgb_baseline_model(settings.xgb_model_path)
p_train = model.predict_proba(X_train)[:, 1]
p_test = model.predict_proba(X_test)[:, 1]
print(f"Train ROC-AUC={roc_auc_score(y_train, p_train):.4f}, PR-AUC={average_precision_score(y_train, p_train):.4f}")
print(f"Test  ROC-AUC={roc_auc_score(y_test, p_test):.4f}, PR-AUC={average_precision_score(y_test, p_test):.4f}")

row = X_test.iloc[[0]]
for _ in range(10):
    _ = model.predict_proba(row)
times = []
for _ in range(100):
    t0 = time.perf_counter_ns()
    _ = model.predict_proba(row)
    times.append((time.perf_counter_ns() - t0) / 1_000_000.0)
print(f"Single-row XGBoost warm latency (100 runs avg): {np.mean(times):.3f} ms")
'@ | .\.venv\Scripts\python.exe -
```
*Observed output on local machine (`task-13667` -> `exit 0` in `16s`):*
```text
Train ROC-AUC=0.9999, PR-AUC=0.9905
Test  ROC-AUC=0.9825, PR-AUC=0.8452
Single-row XGBoost warm latency (100 runs avg): 21.038 ms
```

#### Script 2: Inspect Exact Root Split Threshold & Node Count Inside Tree #0 (`xgb_fraud_baseline_v1.json`)
```powershell
@'
import json
from pathlib import Path
raw = json.loads(Path("models/xgb_fraud_baseline_v1.json").read_text(encoding="utf-8"))
trees = raw["learner"]["gradient_booster"]["model"]["trees"]
feat_names = raw["learner"]["feature_names"]
t0 = trees[0]
root_feat = feat_names[t0["split_indices"][0]]
root_thresh = t0["split_conditions"][0]
print(f"Total boosted trees: {len(trees)} | Tree #0 nodes: {t0['tree_param']['num_nodes']}")
print(f"Tree #0 root split : {root_feat} < {root_thresh:.6f} (default_left={t0['default_left'][0]})")
'@ | .\.venv\Scripts\python.exe -
```

#### Script 3: Verify SHA-256 Schema Lock Parity Between `app/features.py` & `.meta.json`
```powershell
.\.venv\Scripts\python.exe -c "import json; from pathlib import Path; from app.features import schema_fingerprint; meta=json.loads(Path('models/xgb_fraud_baseline_v1.meta.json').read_text()); assert meta['schema_sha256']==schema_fingerprint(); print('SCHEMA_LOCK_OK:', meta['schema_sha256'])"
```

---

### 9.3 Live Observed Topology Audit of Saved `xgb_fraud_baseline_v1.json` (`3,704` Total Nodes Across `100` Trees)

Inspecting the actual serialized booster [`models/xgb_fraud_baseline_v1.json`](../../../services/fraud-ml/models/xgb_fraud_baseline_v1.json) directly reveals the exact learned decision geometry saved to disk today:

* **Learned Initial Prior (`base_score`):** `0.11990462` (`1.1990462E-1`) automatically calibrated by XGBoost 2.x.
* **Total Trees & Compact Size:** `100` sequential regression trees containing **`3,704` total nodes** (**`37.04` average nodes per tree**, i.e., ~`19` leaves on average — significantly pruned below the theoretical `max_depth=5` limit of `63` nodes / `32` leaves!).
* **`Tree #0` (`25` Nodes Total):** Splits first at root on **`V14 < -3.619013`** (`default_left = 0`, routing missing `NaN` values cleanly Right).
* **`Tree #1` Residual Refiner:** Immediately shifts its root split to **`V17 < -1.597777`**, proving visually how boosting focuses Tree #2 cleanly onto complementary orthogonal anomalies left unresolved by Tree #1!

---

## 10. Common Gradient Boosting Pitfalls in Imbalanced Fraud ML (`Symptom -> Cause -> Fix`)

| Symptom | Hidden ML Root Cause | NOVARIS Fix (`Day 46`) |
| :--- | :--- | :--- |
| **`PR-AUC = 0.99` locally then drops live** | Trained before removing `1,081` identical duplicates (`test leakage`!) | `engineer_tabular_features_batch(..., deduplicate=True)` strictly BEFORE split |
| **Calibration wildly over-predicts risk (`0.85+` on safe txns)** | Used `scale_pos_weight = 599` directly as uncalibrated probability cutoff | Keep `spw=1.0` calibrated baseline + tune threshold sweep (`0.20 / 0.70 / 0.90`) |
| **Precision explodes (`FP=2,255`) on linear models** | Multi-island non-linear fraud cannot be separated cleanly by 1 hyperplane | Upgrade cleanly to `XGBClassifier (max_depth=5)` (`FP: 2,255 -> 8`!) |
| **Model load fails after Python/lib upgrade** | Saved Python `pickle` binary instead of portable tree spec | `get_booster().save_model("*.json")` + `*.meta.json` sidecar |
| **`train` takes minutes on `284k` rows** | Exact greedy sorting (`tree_method="exact"`) instead of binned quantiles | `tree_method="hist"` trains in **`~8.9s`** cleanly |

---

### 10.2 Beginner XGBoost Hyperparameter & Fraud Baseline Cheat Sheet

| Parameter | Day 46 Value | Plain-English Meaning | What Happens If Increased? |
| :--- | :---: | :--- | :--- |
| **`n_estimators`** | `100` | Sequential error-fixing trees | Higher train fit; more `.onnx` inference hops |
| **`max_depth`** | `5` | Max interaction splits per tree | Models finer pockets; increases overfitting risk |
| **`learning_rate` ($\eta$)** | `0.1` | Step size per tree addition | Faster learning; noisier generalization if too high |
| **`subsample` / `colsample`** | `0.8` / `0.8` | Stochastic row & feature fraction | Reduces correlation & improves variance control |
| **`tree_method`** | `"hist"` | `256`-bin histogram split finder | Massive `10x+` speedup with identical AUC |
| **`scale_pos_weight`** | `1.0` vs `599.0` | Fraud vs legit gradient multiplier | Raises Recall; shifts probabilities toward `1.0` |
| **`eval_metric`** | `"aucpr"` | Monitor PR-AUC during boosting | Aligns optimization directly with `<1%` fraud goal |

---

### 10.3 Day 46 -> Day 47 (`.onnx` Conversion & Runtime Optimization) Pre-Flight Readiness Checklist

Before converting [`models/xgb_fraud_baseline_v1.json`](../../../services/fraud-ml/models/xgb_fraud_baseline_v1.json) into C++-accelerated **`.onnx`** on Day 47, every engineering precondition must hold cleanly (`5/5` satisfied today!):

| Pre-Flight Gate | Verification Detail | Status Today |
| :--- | :--- | :---: |
| **1. Positively Sorted Dense Float Matrix (`float32`/`float64`)** | All `37` columns in `KAGGLE_MODEL_FEATURE_ORDER` are numeric (`float64` -> `float32` ONNX tensor) with zero string/categorical encodings | ✅ **READY** |
| **2. Native Non-Pickle Tree Persistence (`get_booster().save_model`)** | Saved pure structured JSON (`259,998 bytes`), completely free of Python `pickle` opcodes or custom `sklearn` wrappers | ✅ **READY** |
| **3. Feature-Name Mapping Safety (`f0..f36`)** | `_extract_top_gain_features` + Day 47 ONNX converters handle `V14` OR positional `f0..f36` feature mapping without mismatch (`onnxmltools` expects `f{idx}`) | ✅ **READY** |
| **4. Immutable `schema_sha256` Contract** | `e4daf4861c024f1d18d01f71cce5209ea3d4234a8e32b4677dccb9e3b3c7dd3c` locked in `.meta.json` and asserted by automated tests | ✅ **READY** |
| **5. Known Python Baseline Latency Motivation (`21.04 ms` vs `< 12 ms` SLA)** | Measured 100-run single-row Python pandas overhead (`21.038 ms`), proving quantitatively why `.onnx` runtime acceleration is mandatory on Days 47–48! | ✅ **READY** |

---

## 11. Senior FinTech ML & Gradient Boosting Interview Prep (`25` Deep Q&As)

1. **Q: Why did XGBoost eliminate `99.65%` of Logistic Regression's false alarms (`2,255 -> 8 FP`) on exact same features?**
   *A:* Logistic Regression slices space with one linear hyperplane, dragging legitimate customers sitting near fraud pockets into alerts. XGBoost grows rectangular depth-5 trees cleanly carving disjoint fraud islands (`V14, V7, V10, V12, amount_to_median`).
2. **Q: Why record an unoptimized baseline (`n=100, depth=5, lr=0.1`) BEFORE tuning hyperparameters?**
   *A:* Without a clean fixed baseline (`P=0.9339, R=0.7958, PR-AUC=0.8452`), future tuning or feature changes cannot objectively prove real lift.
3. **Q: How does XGBoost use Hessians (`h_i = p_i(1-p_i)`) differently from classic GBM?**
   *A:* XGBoost fits a second-order Taylor approximation yielding closed-form Newton leaf weights $w^* = -G/(H+\lambda)$ and split gain formula automatically weighted by curvature + L2 regularization.
4. **Q: Why did `scale_pos_weight=1.0` get `PR-AUC=0.8452` & `FP=8`, while `spw=599` dropped Precision to `0.6596`?**
   *A:* `spw=599` scales positive gradients by `599x`, shifting predicted probabilities sharply upward (`+ln(599)` log-odds) and catching more frauds (`Recall 0.8732`) at threshold `0.50`, yet emitting `64` FP unless re-calibrated.
5. **Q: How do threshold sweeps replace crude class weighting when you want high Recall cleanly?**
   *A:* On calibrated `spw=1.0` probabilities, simply lowering cutoff to `0.20` achieved **`Precision = 0.9023` AND `Recall = 0.8451` (`13` FP)** — beating `spw=599` (`Precision 0.6596, FP=64`) cleanly on F1 (`0.8727` vs `0.7515`)!
6. **Q: Why compute `scale_pos_weight` ONLY from `y_train` (`599.02`)?**
   *A:* Computing ratios over `y_all` peeks at holdout fraud proportions (`data leakage`).
7. **Q: Why does `tree_method="hist"` accelerate training over exact split enumeration?**
   *A:* Buckets continuous features into 256 discrete quantile bins once upfront, making node split scanning independent of row sort cost.
8. **Q: Why did `V14` rank `#1` in XGBoost Gain (`50.4847`) even though `V17` led Day 44 `Cohen's d`?**
   *A:* Day 44's non-parametric rank analysis showed `V14` leads Single-Feature AUC (`0.9492`) and KS (`0.8428`) cleanly across ALL quantiles, maximizing binary split gain!
9. **Q: Why save `.json` instead of Python `.pkl`?**
   *A:* JSON booster files are human-auditable, immune to `pickle` arbitrary-code vulnerabilities, portable across environments, and consumed natively by Day 47 `.onnx` converters.
10. **Q: Why pair `xgb_fraud_baseline_v1.json` with `.meta.json`?**
    *A:* Seals exact `37` column names (`KAGGLE_MODEL_FEATURE_ORDER`) and `schema_sha256` (`e4daf486...`), blocking positional column swaps during inference.
11. **Q: Why keep `colsample_bytree=0.8` and `subsample=0.8`?**
    *A:* Stochastic feature/row sampling prevents `V14` from starving weaker complementary predictors (`V7, V4, amount_to_day44_median_ratio`) across boosting rounds.
12. **Q: What does L2 regularization `lambda` do inside leaf weight formula `-G / (H + lambda)`?**
    *A:* Dampens extreme leaf log-odds updates when few fraud points land in a small leaf (`high variance suppression`).
13. **Q: Why use `eval_metric="aucpr"` instead of `"logloss"` or `"error"`?**
    *A:* `"error"` tracks raw accuracy (99.83% illusion!), whereas `"aucpr"` tracks exact imbalanced Precision-Recall ranking quality.
14. **Q: How fast did Day 46's baseline score `85,118` holdout payments?**
    *A:* `300.15 ms` total = **`0.00353 ms/row` (`~3.5 µs`)**, leaving huge headroom beneath NOVARIS's **`< 12ms` SLA**!
15. **Q: Why include an engineered feature (`amount_to_day44_median_ratio`) in the tree inputs when `Amount` is already there?**
    *A:* Subsampling (`colsample=0.8`) and clean intuitive splits allowed it to rank `#7` globally by Gain (`5.8201`), making Day 51 TreeSHAP explanations domain-intuitive!
16. **Q: What happens at `ADR-0011` `0.90` threshold?**
    *A:* Auto-Decline achieves **`97.12%` Precision (`FP=3`, `TP=101`)**, while `0.20..0.89` flags suspicious middle ground safely to human review!
17. **Q: Why test model save/reload numerical parity (`np.allclose(..., atol=1e-6)`) on Day 46?**
    *A:* Guarantees serialization round-trip preserves exact floating split boundaries before Day 47 `.onnx` translation!
18. **Q: Why keep fast tests in `test_day46_xgb_baseline.py` using `tmp_path` synthetic ULB CSVs?**
    *A:* Executes CI unit assertions in `~11s` without mutating production `models/` or `reports/`, while `cli_train` runs against real `283,726` Kaggle rows!
19. **Q: What does `gamma` control in split gain?**
    *A:* Minimum gain required before adding a child split; acts as structural pruning against tree bloat.
20. **Q: Can XGBoost handle missing `NaN` values natively?**
    *A:* Yes — XGBoost learns a default Left/Right direction per node for missing values automatically!
21. **Q: How does additive boosting output map back into `0..100` NOVARIS scores?**
    *A:* `predict_proba[:, 1] * 100.0` scales $\sigma(\sum f_m(x)) \in [0, 1]$ straight onto `[0.0, 100.0]` (`CLEARED / REVIEW / DECLINED`).
22. **Q: Why did Accuracy rise from `99.83%` (Dummy) to `99.9565%` (XGBoost)?**
    *A:* Because XGBoost replaced `142` missed frauds (`FN`) with `113` caught frauds while incurring only `8` false alarms (`(113 - 8)` net gain over `85,118`!).
23. **Q: Why check BOTH `Gain` and `Weight` in feature importance?**
    *A:* `weight` counts frequent noisy tweaks (`V4 = 117` splits, gain `6.52`), while `gain` spotlights the true heavy hitters (`V14 = 50.48`, `V7 = 18.94`).
24. **Q: How do Days 47–48 improve upon Day 46's baseline runtime?**
    *A:* Day 47 compiles `xgb_fraud_baseline_v1.json` into a framework-free `.onnx` computation graph (`max_abs_diff < 1e-5`) served inside lightweight `onnxruntime` containers without bundling training libs!
25. **Q: What Day 51 capability unlocks cleanly from today's native tree artifact?**
    *A:* Exact polynomial-time **TreeSHAP** explanations tracing which top 3 signals (`V14`, `V7`, `amount_to_day44_median_ratio`) pushed each declined transfer past `70` or `90`!

---

### 11.2 Complete 46-Day Cross-Phase Continuity Matrix (`Phases 1 -> 2 -> 3 -> Day 43 -> Day 44 -> Day 45 -> Day 46`)

| Milestone | Deliverable | Concrete Link to Day 46 |
| :--- | :--- | :--- |
| **Phase 1 (`Day 5`)** | PostgreSQL `fraud_reviews` & `feature_snapshots` | Consumes Day 46's `REVIEW` (`70..89`) alerts & saves scored feature snapshots |
| **Phase 2 (`Days 20–25`)** | Redis Velocity & Kafka `novaris.tx.enriched` | Streams real-time inputs matching Day 45–46 inference contracts |
| **Phase 3 (`Day 32, 42`)** | `ResilientFraudScorer` Circuit Breaker | Wraps live scoring calls once `.onnx` mounts behind FastAPI on Days 48–50 |
| **Day 43** | `services/fraud-ml` FastAPI Core | Hosts `/v1/score` ready for Day 48 XGBoost/ONNX swap |
| **Day 44** | Kaggle EDA (`0.7054` Linear PR-AUC, `2,255` FP) | Established linear benchmark beaten today cleanly (`0.8452` PR-AUC, `8` FP!) |
| **Day 45** | Deduplicated `37`-Feature Matrix (`feast-novaris-v1.0`) | Supplied exact clean training matrix (`283,726` rows, SHA-256 `e4daf486...`) |
| **Day 46 (TODAY)** | **`xgb_fraud_baseline_v1.json` + Metrics Baseline** | **Feeds Day 47 `.onnx` serialization, Day 48 `<12ms` serving & Day 51 TreeSHAP!** |

---

## 12. Complete Verbatim Executed Command Outputs & Certified Baseline Proof

```text
========================================================================
 NOVARIS Phase 4 - Day 46 XGBoost Baseline Training & Verification
========================================================================
Using Python: C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml\.venv\Scripts\python.exe

[1/4] Running Day 43 + Day 46 FastAPI & XGBoost Baseline tests...
======================= 10 passed, 2 warnings in 11.60s ========================

[2/4] Training Day 46 XGBoost Baseline (python -m app.cli_train)...
========================================================================
 NOVARIS Phase 4 - Day 46 XGBoost Baseline Model Training & Evaluation
========================================================================
Dataset Source   : kaggle-csv:creditcard.csv (283,726 dedup rows, 37 cols)
Holdout Split    : 85,118 txns (142 frauds) | Train spw=599.0
------------------------------------------------------------------------
Logistic (Day44) : P=0.0545 R=0.9155 F1=0.1029 ROC=0.9768 PR-AUC=0.7054 FP=2255
XGB Default      : P=0.9339 R=0.7958 F1=0.8593 ROC=0.9825 PR-AUC=0.8452 FP=8 TP=113
XGB Weighted     : P=0.6596 R=0.8732 F1=0.7515 ROC=0.9808 PR-AUC=0.8374 FP=64 TP=124
------------------------------------------------------------------------
Train / Infer    : train=8917.2ms | batch_infer=300.15ms (0.00353ms/row)
Model Artifact   : models/xgb_fraud_baseline_v1.json (259,998 bytes)
Reports Exported : day46_xgb_baseline_metrics.json, day46_xgb_baseline_report.md
Outcome Gate     : Precision/recall/AUC baseline recorded.
========================================================================

[3/4] Auditing serialized model & baseline JSON/Markdown artifacts...
  Verified Baseline : source=kaggle-csv:creditcard.csv, XGB_P=0.9339, XGB_R=0.7958, ROC-AUC=0.9825, PR-AUC=0.8452, model=259998 bytes

[4/4] Outcome Gate Verification...
========================================================================
 STATUS: DAY_46_XGB_BASELINE_VERIFIED (Precision/recall/AUC baseline recorded.)
========================================================================
```

---

### 12.2 Excerpt of Persisted `xgb_fraud_baseline_v1.meta.json` Schema-Lock Telemetry Payload

Captured verbatim from [`services/fraud-ml/models/xgb_fraud_baseline_v1.meta.json`](../../../services/fraud-ml/models/xgb_fraud_baseline_v1.meta.json) proving immutable binding between **Day 45's 37-feature schema (`feast-novaris-v1.0`)**, **Day 46's hyperparameters**, and **verified Kaggle holdout metrics**:

```json
{
  "day": 46,
  "feature_store_version": "feast-novaris-v1.0",
  "schema_sha256": "e4daf4861c024f1d18d01f71cce5209ea3d4234a8e32b4677dccb9e3b3c7dd3c",
  "feature_names": [
    "Time", "V1", "V2", "V3", "V4", "V5", "V6", "V7", "V8", "V9", "V10",
    "V11", "V12", "V13", "V14", "V15", "V16", "V17", "V18", "V19", "V20",
    "V21", "V22", "V23", "V24", "V25", "V26", "V27", "V28", "Amount",
    "amount_log1p", "is_zero_amount", "is_micro_probe_le_10",
    "amount_to_day44_median_ratio", "hour_sin", "hour_cos", "is_night_window"
  ],
  "hyperparameters": {
    "n_estimators": 100,
    "max_depth": 5,
    "learning_rate": 0.1,
    "subsample": 0.8,
    "colsample_bytree": 0.8,
    "tree_method": "hist",
    "eval_metric": "aucpr",
    "random_state": 46,
    "n_jobs": 4,
    "scale_pos_weight": 1.0
  },
  "holdout_metrics": {
    "model_name": "XGBoost Baseline (n=100, depth=5, spw=1.0)",
    "accuracy": 0.999565,
    "precision": 0.9339,
    "recall": 0.7958,
    "f1": 0.8593,
    "roc_auc": 0.9825,
    "pr_auc": 0.8452,
    "true_negatives": 84968,
    "false_positives": 8,
    "false_negatives": 29,
    "true_positives": 113
  }
}
```

---

## 13. Step-by-Step Beginner Reproduction Commands (PowerShell, Linux/macOS/WSL2 Bash & Python Probes)

### Windows PowerShell
```powershell
# 1. Install Day 46 XGBoost dependency into .venv
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"
.\.venv\Scripts\pip.exe install -r requirements.txt

# 2. Run ALL Phase 4 pytest tests (Days 43-46 -> 22/22 PASSED) or Day 46 alone (`4/4`)
.\.venv\Scripts\python.exe -m pytest -v
.\.venv\Scripts\python.exe -m pytest -k "day46" -v

# 3. Train XGBoost Baseline on real Kaggle CSV & persist `models/` + `reports/`
.\.venv\Scripts\python.exe -m app.cli_train
.\.venv\Scripts\python.exe -m app.cli_train --json

# 4. Run full end-to-end Day 46 verifier script from repo root
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris"
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\fraud_ml\verify_day46_baseline.ps1
```

### Linux / macOS / WSL2 Bash
```bash
cd services/fraud-ml
./.venv/bin/pip install -r requirements.txt
./.venv/bin/python -m pytest -v
./.venv/bin/python -m app.cli_train

cd ../..
bash ./scripts/fraud_ml/verify_day46_baseline.sh
```

---

### 13.2 Complete Verbatim Full Phase 4 `pytest -v` Execution Log (`22/22 PASSED` Across Days 43–46)

Captured verbatim from executing `.\.venv\Scripts\python.exe -m pytest -v` (`task-13713`, `Duration: 60.85s`) across all four cumulative Phase 4 test suites:

```text
============================= test session starts =============================
platform win32 -- Python 3.10.11, pytest-8.4.2, pluggy-1.7.0 -- C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml\.venv\Scripts\python.exe
cachedir: .pytest_cache
rootdir: C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml
configfile: pyproject.toml
testpaths: tests
plugins: anyio-4.16.0
collecting ... collected 22 items

tests/test_day43_app.py::test_day43_root_discovery_route_responds PASSED [  4%]
tests/test_day43_app.py::test_day43_healthz_liveness_probe PASSED        [  9%]
tests/test_day43_app.py::test_day43_ready_lifespan_state_transitions PASSED [ 13%]
tests/test_day43_app.py::test_day43_score_stub_returns_cleared_review_and_declined_tiers PASSED [ 18%]
tests/test_day43_app.py::test_day43_score_pydantic_validation_blocks_invalid_inputs PASSED [ 22%]
tests/test_day43_app.py::test_day43_request_id_correlation_and_openapi_schema PASSED [ 27%]
tests/test_day44_eda.py::test_day44_kaggle_schema_completeness_and_guard PASSED [ 31%]
tests/test_day44_eda.py::test_day44_csv_ingestion_path_and_missing_explicit_file PASSED [ 36%]
tests/test_day44_eda.py::test_day44_severe_class_imbalance_under_one_percent PASSED [ 40%]
tests/test_day44_eda.py::test_day44_accuracy_paradox_dummy_high_accuracy_zero_recall PASSED [ 45%]
tests/test_day44_eda.py::test_day44_feature_distributions_skew_and_effect_size_ranking PASSED [ 50%]
tests/test_day44_eda.py::test_day44_eda_cli_and_artifact_export PASSED   [ 54%]
tests/test_day45_features.py::test_day45_feature_schema_is_finalized_and_reproducible PASSED [ 59%]
tests/test_day45_features.py::test_day45_offline_online_tabular_feature_parity PASSED [ 63%]
tests/test_day45_features.py::test_day45_cyclical_time_and_amount_log1p_compression PASSED [ 68%]
tests/test_day45_features.py::test_day45_go_phase2_zset_member_wire_parity_and_virtual_clock_eviction PASSED [ 72%]
tests/test_day45_features.py::test_day45_haversine_geo_hop_physics_and_device_composite PASSED [ 77%]
tests/test_day45_features.py::test_day45_graceful_fallback_on_redis_outage_and_fastapi_routes PASSED [ 81%]
tests/test_day46_xgb_baseline.py::test_day46_xgb_baseline_trains_and_beats_dummy_on_metrics PASSED [ 86%]
tests/test_day46_xgb_baseline.py::test_day46_threshold_sweep_and_report_artifacts_export PASSED [ 90%]
tests/test_day46_xgb_baseline.py::test_day46_missing_model_artifact_fails_clearly PASSED [ 95%]
tests/test_day46_xgb_baseline.py::test_day46_threshold_sweep_unit_behavior PASSED [100%]

================== 22 passed, 2 warnings in 60.85s (0:01:00) ==================
```

---

### 13.3 CLI Flag Reference Matrix & Custom Experiment Isolation (`--csv`, `--rows`, `--seed`, `--out-dir`, `--model-out`, `--json`)

Use these flags inside [`app/cli_train.py`](../../../services/fraud-ml/app/cli_train.py) whenever experimenting with custom seeds, subsets, or alternate Kaggle paths **without overwriting production weights**:

| CLI Flag | Default Behavior | Example Beginner / CI Invocation |
| :--- | :--- | :--- |
| **`--csv`** | Auto-detects `services/fraud-ml/data/creditcard.csv` | `.\.venv\Scripts\python.exe -m app.cli_train --csv D:\datasets\creditcard.csv` |
| **`--rows`** | Synthetic fallback size (`28,480`) when no CSV exists | `.\.venv\Scripts\python.exe -m app.cli_train --rows 5000` |
| **`--seed`** | Deterministic split & RNG seed (`46`) | `.\.venv\Scripts\python.exe -m app.cli_train --seed 99` |
| **`--out-dir`** | `services/fraud-ml/reports/` | `.\.venv\Scripts\python.exe -m app.cli_train --out-dir .\tmp\reports` |
| **`--model-out`** | `services/fraud-ml/models/xgb_fraud_baseline_v1.json` | `.\.venv\Scripts\python.exe -m app.cli_train --model-out .\tmp\exp_v1.json` |
| **`--json`** | Human summary banner (`False`) | `.\.venv\Scripts\python.exe -m app.cli_train --json \| Out-File metrics.json` |

---

## 14. Day 46 Verification Matrix, Outlook to Day 47 (`.onnx` Serialization & Parity Proof) & Certification Stamp

| Check Target | Scope Verified | Exact Result |
| :--- | :--- | :---: |
| **XGBoost Training Engine ([`app/train_baseline.py`](../../../services/fraud-ml/app/train_baseline.py) & [`cli_train.py`](../../../services/fraud-ml/app/cli_train.py))** | Real `creditcard.csv` (`283,726` dedup rows), 4-model benchmark (`P=0.9339`, `R=0.7958`, `PR-AUC=0.8452`, `FP=8`), threshold sweep & gain splits | ✅ **COMPLETE (`100%`)** |
| **Serialized Model Weights ([`xgb_fraud_baseline_v1.json`](../../../services/fraud-ml/models/xgb_fraud_baseline_v1.json) + `.meta.json`)** | Deterministic portable JSON tree dump (`259,998 bytes`), `schema_sha256` locked, save/reload probability parity `<= 1e-6` | ✅ **VERIFIED (`100%`)** |
| **Combined `pytest` Suite (`Days 43–46`)** | All `22` automated tests across `test_day43_app.py`, `test_day44_eda.py`, `test_day45_features.py` & `test_day46_xgb_baseline.py` | ✅ **PASS (`22/22`)** |
| **Cross-Platform Verifiers & Notebook (`day46_xgboost_baseline.ipynb`)** | `verify_day46_baseline.{ps1,sh}`, JSON/MD audit & live-executed companion notebook | ✅ **PASS (`DAY_46_XGB_BASELINE_VERIFIED`)** |

### Outlook to Day 47 — Deterministic `.onnx` Serialization & Numerical Parity Proof
Now that **Day 46 (`Precision/recall/AUC baseline recorded.`)** trained and sealed [`models/xgb_fraud_baseline_v1.json`](../../../services/fraud-ml/models/xgb_fraud_baseline_v1.json) achieving **`93.39%` Precision**, **`0.8452` PR-AUC**, and **`3.5 microseconds/row`** batch scoring, **Day 47** converts this XGBoost ensemble deterministically into **`.onnx` (`onnxmltools`)** and proves exact numerical equality (`max_abs_diff < 1e-5`) inside standalone C++ `onnxruntime`!

---

### 14.2 Remaining Phase 4 Milestones Roadmap (`Days 43 -> 56`)

| Day | Phase 4 Milestone | Primary Outcome | Current Status |
| :---: | :--- | :--- | :---: |
| **Day 43** | FastAPI Fraud Engine Core (`services/fraud-ml`) | `/healthz`, `/ready`, `/v1/score` (`Pydantic v2`) | ✅ *COMPLETE* |
| **Day 44** | Kaggle Fraud EDA & Imbalance Analysis | `284,807` txns (`0.1727%`), `0.7054` Linear PR-AUC | ✅ *COMPLETE* |
| **Day 45** | Feature Engineering & Redis/Feast Parity | `37`-col Schema (`feast-novaris-v1.0`), Zero Skew | ✅ *COMPLETE* |
| **Day 46** | **Baseline XGBoost Model (`TODAY`)** | **`P=0.9339, R=0.7958, PR-AUC=0.8452, FP=8`** | ✅ ***COMPLETE*** |
| **Day 47** | ONNX Serialization & Parity Verification | Convert `xgb_fraud_baseline_v1.json` -> `.onnx` (`< 1e-5` parity) | 📅 *NEXT UP* |
| **Days 48–50** | Real-Time `<12ms` Serving, PyTorch Geometric / Ensemble & Feature Caching | Production `onnxruntime` scoring inside `/v1/score` | 📅 *UPCOMING* |
| **Day 51** | TreeSHAP Per-Transaction Explainability | Top-3 risk factors emitted on `REVIEW` / `DECLINED` | 📅 *UPCOMING* |
| **Days 52–56** | Kafka Closed-Loop Consumer, Go Circuit Breaker Integration & Phase 4 Sign-Off | End-to-end sub-12ms Fraud AI Capstone Certified | 📅 *UPCOMING* |

```text
╔════════════════════════════════════════════════════════════════════════════════════════╗
║              NOVARIS PHASE 4 • DAY 46 XGBOOST BASELINE CERTIFICATION STAMP             ║
╠════════════════════════════════════════════════════════════════════════════════════════╣
║ Model:       XGBClassifier Baseline (n=100, depth=5, lr=0.1, hist, spw=1.0, 254 KB)    ║
║ Holdout:     Precision=0.9339 | Recall=0.7958 | ROC-AUC=0.9825 | PR-AUC=0.8452 (FP=8)  ║
║ Verified By: pytest (22/22 Passed) + app.cli_train (kaggle-csv:creditcard.csv)         ║
║ Outcome:     Precision/recall/AUC baseline recorded. (DAY_46_XGB_BASELINE_VERIFIED)    ║
╚════════════════════════════════════════════════════════════════════════════════════════╝
```

---

<div align="center">

<!-- Bottom Banner -->
<p align="center">
  <img src="../../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

<p align="center">
  <strong>🌲 NOVARIS Engineering Action Logs • Phase 4 Vault (Fraud AI Engine • Day 46 Complete) • Maintained by <a href="https://github.com/charan21042005">Tokachichu Sri Charan</a></strong>
</p>

</div>
