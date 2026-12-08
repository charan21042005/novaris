<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# ⚡ NOVARIS • Engineering Action Log — DAY 47
## ONNX Serialization & Parity Verification: Compiling Day 46's `100`-Tree XGBoost Booster (`259,998 B`) Into a Standalone `115,993 B` `.onnx` Protobuf Graph (`2.24x` Smaller), Proving `max_abs_diff = 3.58e-7` (`0` Flips Across `85,118` Holdout Transactions) & Accelerating Single-Row Scoring `605.9x` (`32.55ms -> 0.0537ms`) Inside C++ `onnxruntime`
### Phase 4 Model Serving Foundation (`Week 7, Day 47`): "Make the Model Runnable Outside of Python Training Libraries" Inside `services/fraud-ml`

<p align="center">
  <img src="https://img.shields.io/badge/Milestone-Day_47_of_84_(ONNX_Export)-00E5FF?style=flat-square&logo=onnx&logoColor=white" alt="Day 47" />
  <img src="https://img.shields.io/badge/Phase-4_of_6:_Fraud_AI_Engine-7C4DFF?style=flat-square&logo=python&logoColor=white" alt="Phase 4" />
  <img src="https://img.shields.io/badge/Level-Zero_to_Production_(Beginner_Friendly)-FFA000?style=flat-square&logo=academia&logoColor=white" alt="Level" />
  <img src="https://img.shields.io/badge/Status-VERIFIED_(100%25_Certified)-00E676?style=flat-square&logo=checkbox&logoColor=white" alt="Verified" />
  <img src="https://img.shields.io/badge/Max_Prob_Drift-3.58e--07_(%3C%3D_1e--5)-00C853?style=flat-square&logo=checkmarx&logoColor=white" alt="Parity" />
  <img src="https://img.shields.io/badge/Holdout_Agreement-100.00%25_(85%2C118%2F85%2C118)-00E676?style=flat-square&logo=target&logoColor=white" alt="Agreement" />
  <img src="https://img.shields.io/badge/1--Row_Latency-0.0537_ms_(605.9x_Speedup)-00C853?style=flat-square&logo=speedtest&logoColor=white" alt="ORT Speedup" />
  <img src="https://img.shields.io/badge/Binary_Footprint-115%2C993_B_(2.24x_Smaller)-FF6D00?style=flat-square&logo=onnx&logoColor=white" alt="Footprint" />
  <img src="https://img.shields.io/badge/IR_%2F_Opset-v8_%7C_ai.onnx%3D15_%7C_ml%3D1-0288D1?style=flat-square&logo=onnx&logoColor=white" alt="Opset" />
  <img src="https://img.shields.io/badge/Pytest_Suite-27%2F27_PASSED_(Days_43--47)-00E676?style=flat-square&logo=pytest&logoColor=white" alt="Pytest 27/27" />
  <img src="https://img.shields.io/badge/Outcome-ONNX_model_loads_and_predicts_correctly.-00C853?style=flat-square&logo=checkmarx&logoColor=white" alt="Outcome" />
</p>

---

</div>

> **Curriculum Specification Reference:** `NOVARIS — 84-Day Master Curriculum (Phase 4: Fraud AI Engine, Week 7, Day 47)`  
> **Topic:** `ONNX Export` (`Model serialization — make the model runnable outside of Python`)  
> **Resources & Labs:**  
> * **R1 (Resource):** *ONNX: Introduction (`Open Neural Network Exchange`) — Train in Python -> export to `.onnx` -> serve with ONNX Runtime without Python training libraries.*  
> * **L2 (Serialization Lab):** *Compile Day 46's trained `XGBClassifier` (`xgb_fraud_baseline_v1.json`) cleanly into a validated Protobuf `.onnx` binary (`xgb_fraud_baseline_v1.onnx`) inside [`services/fraud-ml/app/onnx_export.py`](../../../services/fraud-ml/app/onnx_export.py) & [`app/cli_onnx.py`](../../../services/fraud-ml/app/cli_onnx.py).*  
> * **L3 (Verification Lab):** *Prove strict numerical equality (`max |p_onnx - p_xgb| <= 1e-5`, `0` label flips across all `85,118` real Kaggle holdout payments), verify standalone C++ `onnxruntime.InferenceSession` scoring completely outside `xgboost`, benchmark live latency (`0.0537 ms` vs `32.5509 ms`), and persist [`day47_onnx_parity_metrics.json`](../../../services/fraud-ml/reports/day47_onnx_parity_metrics.json), [`day47_onnx_parity_report.md`](../../../services/fraud-ml/reports/day47_onnx_parity_report.md), [`test_day47_onnx.py`](../../../services/fraud-ml/tests/test_day47_onnx.py), and [`verify_day47_onnx.ps1`](../../../scripts/fraud_ml/verify_day47_onnx.ps1).*  
> **Outcome Certified:** **`ONNX model loads and predicts correctly.`** (`DAY_47_ONNX_EXPORT_VERIFIED`)

---

## 📑 Master Table of Contents

1. [Preface & Executive Summary: Why Compiling Models Out of Python Runtime Saves Live FinTech Systems](#1-preface--executive-summary-why-compiling-models-out-of-python-runtime-saves-live-fintech-systems)
   - [1.2 The `12 ms` SLA Crisis Uncovered on Day 46 — And Solved Today by `605.9x`](#12-the-12-ms-sla-crisis-uncovered-on-day-46--and-solved-today-by-6059x)
2. [Story Bridge Across Days 43–47: FastAPI -> EDA -> Feast Features -> XGBoost -> ONNX Binary](#2-story-bridge-across-days-4347-fastapi---eda---feast-features---xgboost---onnx-binary)
   - [2.2 Why Production Teams Strictly Separate Training Runtimes From Inference Runtimes (`Train Anywhere, Serve Everywhere`)](#22-why-production-teams-strictly-separate-training-runtimes-from-inference-runtimes-train-anywhere-serve-everywhere)
   - [2.3 Real-World Serialization Risks Eliminated: `pickle` (`CWE-502`), Library Coupling, `pandas` GC Stalls & GIL Contention](#23-real-world-serialization-risks-eliminated-pickle-cwe-502-library-coupling-pandas-gc-stalls--gil-contention)
3. [Absolute Beginner's CS, Compilers & ONNX Runtime Lexicon (`24` Terms Explained From Scratch)](#3-absolute-beginners-cs-compilers--onnx-runtime-lexicon-24-terms-explained-from-scratch)
   - [3.2 Anatomy of an `.onnx` File: Protobuf Schema, `IR v8`, `Opsets` (`ai.onnx=15`, `ai.onnx.ml=1`) & `TreeEnsembleClassifier`](#32-anatomy-of-an-onnx-file-protobuf-schema-ir-v8-opsets-aionnx15-aionnxml1--treeensembleclassifier)
   - [3.2b Complete Day 47 Tech Stack Ecosystem (`onnx`, `onnxruntime`, `onnxmltools`, `skl2onnx`, `protobuf`, `flatbuffers`, `ml_dtypes`) & Live `3,704`-Node Attribute Inspection](#32b-complete-day-47-tech-stack-ecosystem-onnx-onnxruntime-onnxmltools-skl2onnx-protobuf-flatbuffers-ml_dtypes--live-3704-node-attribute-inspection)
   - [3.3 Complete Day 47 Code, Binary Artifact & Verification Inventory](#33-complete-day-47-code-binary-artifact--verification-inventory)
   - [3.4 End-to-End Compilation, Disk Reload & Verification Architecture Diagram (Mermaid)](#34-end-to-end-compilation-disk-reload--verification-architecture-diagram-mermaid)
4. [First-Principles Mathematics & Systems Internals of XGBoost-to-ONNX Compilation](#4-first-principles-mathematics--systems-internals-of-xgboost-to-onnx-compilation)
   - [4.1 How `TreeEnsembleClassifier` Encodes `100` Depth-5 Decision Trees Inside One Fused Operator Node](#41-how-treeensembleclassifier-encodes-100-depth-5-decision-trees-inside-one-fused-operator-node)
   - [4.2 Why `onnxmltools` Requires Positional `f0..f36` Naming — And Non-Mutating Booster Cloning Preserves Day 51 `TreeSHAP`](#42-why-onnxmltools-requires-positional-f0f36-naming--and-non-mutating-booster-cloning-preserves-day-51-treeshap)
   - [4.3 IEEE-754 `float32` vs `float64` Quantization Mathematics: Explaining Exact `3.576e-07` Drift & Why `0` Flips Occur Across `85,118` Txns](#43-ieee-754-float32-vs-float64-quantization-mathematics-explaining-exact-3576e-07-drift--why-0-flips-occur-across-85118-txns)
   - [4.4 Dense Tensor `probabilities[N, 2]` vs Legacy `ZipMap` Dict Lists (`Why Contiguous C-Order np.float32 Wins`)](#44-dense-tensor-probabilitiesn-2-vs-legacy-zipmap-dict-lists-why-contiguous-c-order-npfloat32-wins)
   - [4.5 The Single-Thread vs Multi-Thread Latency Paradox (`0.0537 ms` Single-Row ORT vs `1,438 ms` Single-Thread Batch)](#45-the-single-thread-vs-multi-thread-latency-paradox-00537-ms-single-row-ort-vs-1438-ms-single-thread-batch)
   - [4.6 Storage & Network Efficiency Math (`259,998 B` JSON -> `115,993 B` Binary Protobuf = `2.24x` Reduction)](#46-storage--network-efficiency-math-259998-b-json---115993-b-binary-protobuf--224x-reduction)
   - [4.7 Cryptographic Provenance: `onnx_model.metadata_props`, `onnx.checker`, SHA-256 Locking & Zero-Drift Deployment](#47-cryptographic-provenance-onnx_modelmetadata_props-onnxchecker-sha-256-locking--zero-drift-deployment)
   - [4.8 Statistical Parity Verification Formula Suite (`L_infinity`, `L1`, `P99`, Exact Hard Label Agreement Rate)](#48-statistical-parity-verification-formula-suite-l_infinity-l1-p99-exact-hard-label-agreement-rate)
   - [4.9 Practical Worked Example: Tracing Tensor Shape `[None, 37]` Through Sigmoid Logits & `float32` Bounds by Hand](#49-practical-worked-example-tracing-tensor-shape-none-37-through-sigmoid-logits--float32-bounds-by-hand)
   - [4.10 Cross-Language Ecosystem: How One `.onnx` Runs Across Python, C++, Go (`onnxruntime_go`) & Rust (`ort`)](#410-cross-language-ecosystem-how-one-onnx-runs-across-python-c-go-onnxruntime_go--rust-ort)
   - [4.11 IEEE-754 Single-Precision (`32-Bit`) Bit Anatomy Proof Explaining Observed `3.057e-8` Mean & `3.576e-7` Max ULP Bounds](#411-ieee-754-single-precision-32-bit-bit-anatomy-proof-explaining-observed-3057e-8-mean--3576e-7-max-ulp-bounds)
   - [4.12 C++ `onnxruntime` Compilation Pipeline (`ORT_ENABLE_ALL`: Constant Folding, Node Fusion & Memory Planning)](#412-c-onnxruntime-compilation-pipeline-ort_enable_all-constant-folding-node-fusion--memory-planning)
   - [4.13 Contiguous C-Order Memory Layouts (`np.ascontiguousarray`) & Why Pandas Strides Waste Microseconds](#413-contiguous-c-order-memory-layouts-npascontiguousarray--why-pandas-strides-waste-microseconds)
   - [4.14 Probability Calibration & Triage Consistency Across `ADR-0011` Cutoffs (`CLEARED` / `REVIEW` / `DECLINED`)](#414-probability-calibration--triage-consistency-across-adr-0011-cutoffs-cleared--review--declined)
   - [4.15 Protobuf Binary Wire Format (`Varint` + Packed `float32` Arrays) vs. UTF-8 Text JSON (`2.24x` Reduction)](#415-protobuf-binary-wire-format-varint--packed-float32-arrays-vs-utf-8-text-json-224x-reduction)
   - [4.16 Uvicorn Multi-Worker Concurrency & Thread-Pool Tuning (`intra_op=1` Preventing OpenMP Thrashing)](#416-uvicorn-multi-worker-concurrency--thread-pool-tuning-intra_op1-preventing-openmp-thrashing)
   - [4.17 Numerical Analysis of Tree Split Discontinuities vs. Smooth Sigmoid Margins (`Why Zero Flips Occur`)](#417-numerical-analysis-of-tree-split-discontinuities-vs-smooth-sigmoid-margins-why-zero-flips-occur)
   - [4.18 Complete Imbalanced Metric & Calibration Parity (`ROC-AUC`, `PR-AUC`, `Log-Loss`, `Brier` & All `4` `ADR-0011` Cutoffs)](#418-complete-imbalanced-metric--calibration-parity-roc-auc-pr-auc-log-loss-brier--all-4-adr-0011-cutoffs)
   - [4.19 Computer Architecture Comparison: Static Ahead-of-Time (`AOT`) Compiled Graphs vs. Dynamic Python Eager Execution](#419-computer-architecture-comparison-static-ahead-of-time-aot-compiled-graphs-vs-dynamic-python-eager-execution)
   - [4.20 Production MLOps Rollout Governance (`Shadow Mode -> Canary Traffic Split -> Blue/Green Hot-Swap`)](#420-production-mlops-rollout-governance-shadow-mode---canary-traffic-split---bluegreen-hot-swap)
   - [4.21 Inside C++ ONNX Runtime's `TreeEnsembleClassifier` Kernel (`Struct-of-Arrays Traversal, Branch Prediction & NaN Bitmasks`)](#421-inside-c-onnx-runtimes-treeensembleclassifier-kernel-struct-of-arrays-traversal-branch-prediction--nan-bitmasks)
   - [4.22 Protobuf Binary Wire Format Deep Dive (`Varint Tags`, `Packed Fixed32` & Why `259,998 B -> 115,993 B`)](#422-protobuf-binary-wire-format-deep-dive-varint-tags-packed-fixed32--why-259998-b---115993-b)
   - [4.23 Opset Versioning Contract & Compatibility Theory (`IR v8`, `ai.onnx=15`, `ai.onnx.ml=1` & Integer-vs-Dict Safety)](#423-opset-versioning-contract--compatibility-theory-ir-v8-aionnx15-aionnxml1--integer-vs-dict-safety)
   - [4.24 `Protobuf` (Disk Portability) vs. `FlatBuffers` (Zero-Copy C++ Runtime Layouts Inside `onnxruntime`)](#424-protobuf-disk-portability-vs-flatbuffers-zero-copy-c-runtime-layouts-inside-onnxruntime)
   - [4.25 Calculus Proof of Sigmoid Derivative Contraction (Bounded <= 0.25) Explaining Logit-to-Probability Stability](#425-calculus-proof-of-sigmoid-derivative-contraction-bounded--025-explaining-logit-to-probability-stability)
   - [4.26 Container Footprint & Runtime Image Decomposition (`Slim ONNX Serving Image` vs `Full ML Training Stack`)](#426-container-footprint--runtime-image-decomposition-slim-onnx-serving-image-vs-full-ml-training-stack)
   - [4.27 Imbalanced Tail Calibration Theory (`0.1727%` Base Rate, Precision-Recall Invariance & Zero Cutoff Regressions)](#427-imbalanced-tail-calibration-theory-01727-base-rate-precision-recall-invariance--zero-cutoff-regressions)
5. [Complete Line-by-Line Code Walkthrough: Dissecting Every Day 47 File From Scratch](#5-complete-line-by-line-code-walkthrough-dissecting-every-day-47-file-from-scratch)
   - [5.1 Progressive Dependencies (`requirements.txt`) & Typed ONNX Settings (`app/config.py` Group F)](#51-progressive-dependencies-requirementstxt--typed-onnx-settings-appconfigpy-group-f)
   - [5.2 Immutable Parity & Latency Contracts (`services/fraud-ml/app/onnx_export.py#L64-L141`)](#52-immutable-parity--latency-contracts-servicesfraud-mlapponnx_exportpyl64-l141)
   - [5.3 Non-Mutating Booster Cloning & `convert_xgb_to_onnx_model()` (`app/onnx_export.py#L148-L220`)](#53-non-mutating-booster-cloning--convert_xgb_to_onnx_model-apponnx_exportpyl148-l220)
   - [5.4 Standalone C++ Runtime Loader & Defensive Tensor Extraction (`load_onnx_session`, `predict_proba_onnx`)](#54-standalone-c-runtime-loader--defensive-tensor-extraction-load_onnx_session-predict_proba_onnx)
   - [5.5 Parity Proof, Dual Latency Benchmark & End-to-End Orchestrator (`export_and_verify_day47_onnx`)](#55-parity-proof-dual-latency-benchmark--end-to-end-orchestrator-export_and_verify_day47_onnx)
   - [5.6 CLI Runner & Stylized Report Renderer (`services/fraud-ml/app/cli_onnx.py`)](#56-cli-runner--stylized-report-renderer-servicesfraud-mlappcli_onnxpy)
   - [5.7 Pytest Verification Harness (`tests/test_day47_onnx.py`) & Cross-Platform Scripts (`verify_day47_onnx.{ps1,sh}`)](#57-pytest-verification-harness-teststest_day47_onnxpy--cross-platform-scripts-verify_day47_onnxps1sh)
   - [5.8 Complete Verbatim End-to-End Orchestrator (`export_and_verify_day47_onnx`) & PowerShell Gate (`verify_day47_onnx.ps1`)](#58-complete-verbatim-end-to-end-orchestrator-export_and_verify_day47_onnx--powershell-gate-verify_day47_onnxps1)
   - [5.9 Verbatim Benchmarking Core (`benchmark_single_row_and_batch_latency`), CLI Entrypoint (`cli_onnx.py#L160-L213`) & Bash Verifier (`verify_day47_onnx.sh`)](#59-verbatim-benchmarking-core-benchmark_single_row_and_batch_latency-cli-entrypoint-cli_onnxpyl160-l213--bash-verifier-verify_day47_onnxsh)
   - [5.10 Complete Verbatim Styled Dashboard Renderer (`cli_onnx.py#L38-L118`) & Shields/Mermaid Construction](#510-complete-verbatim-styled-dashboard-renderer-cli_onnxpyl38-l118--shieldsmermaid-construction)
   - [5.11 Complete Verbatim Pytest Suite Dissection (`services/fraud-ml/tests/test_day47_onnx.py#L40-L164`)](#511-complete-verbatim-pytest-suite-dissection-servicesfraud-mlteststest_day47_onnxpyl40-l164)
   - [5.12 Practical End-to-End Bash Gate (`verify_day47_onnx.sh`) & Notebook Execution Flow (`day47_onnx_export_parity.ipynb`)](#512-practical-end-to-end-bash-gate-verify_day47_onnxsh--notebook-execution-flow-day47_onnx_export_parityipynb)
   - [5.13 Complete Verbatim Dissection of `app/config.py#L192-L230` (Group F Bounds & `SettingsConfigDict`)](#513-complete-verbatim-dissection-of-appconfigpyl192-l230-group-f-bounds--settingsconfigdict)
   - [5.14 Complete Verbatim Dissection of Immutable Telemetry Dataclasses (`app/onnx_export.py#L72-L140`)](#514-complete-verbatim-dissection-of-immutable-telemetry-dataclasses-apponnx_exportpyl72-l140)
   - [5.15 Line-by-Line Execution Trace: `convert_xgb_to_onnx_model()` Validation (`#L166-L206`) & Batch Timer Core (`#L337-L361`)](#515-line-by-line-execution-trace-convert_xgb_to_onnx_model-validation-l166-l206--batch-timer-core-l337-l361)
   - [5.16 Complete Verbatim CLI Parser, Entrypoint & Residual Tests (`cli_onnx.py#L143-L219` & `test_day47_onnx.py#L136-L164`)](#516-complete-verbatim-cli-parser-entrypoint--residual-tests-cli_onnxpyl143-l219--test_day47_onnxpyl136-l164)
6. [Empirical Benchmark Findings Across All `85,118` Real Kaggle Holdout Payments](#6-empirical-benchmark-findings-across-all-85118-real-kaggle-holdout-payments)
   - [6.2 Real-Time Percentile Distribution (`P50 = 0.0503ms`, `P95 = 0.1101ms`, `P99 = 0.2283ms`) vs `< 12ms` SLA Budget](#62-real-time-percentile-distribution-p50--00503ms-p95--01101ms-p99--02283ms-vs-12ms-sla-budget)
   - [6.3 Positional Tensor Alignment Verification (`f0..f36` -> `KAGGLE_MODEL_FEATURE_ORDER`)](#63-positional-tensor-alignment-verification-f0f36---kaggle_model_feature_order)
   - [6.4 Verbatim `xgb_fraud_baseline_v1.onnx.meta.json` Startup Seal & Zero-Drift Guard](#64-verbatim-xgb_fraud_baseline_v1onnxmetajson-startup-seal--zero-drift-guard)
   - [6.5 Exact Protobuf Byte-Budget & Euler Binary-Tree Identity Proof (`1,802 + 100 = 1,902` Leaves)](#65-exact-protobuf-byte-budget--euler-binary-tree-identity-proof-1802--100--1902-leaves)
   - [6.6 Production SLA Headroom & Single-Worker Concurrency Envelope (`0.2283 ms` P99 vs `< 12.0 ms` Budget)](#66-production-sla-headroom--single-worker-concurrency-envelope-02283-ms-p99-vs--120-ms-budget)
7. [Executed Companion Jupyter Notebook (`day47_onnx_export_parity.ipynb`) & Model Registry Update (`models/`)](#7-executed-companion-jupyter-notebook-day47_onnx_export_parityipynb--model-registry-update-models)
   - [7.2 Complete 9-Cell Walkthrough of `day47_onnx_export_parity.ipynb` (`nbformat 4.5`)](#72-complete-9-cell-walkthrough-of-day47_onnx_export_parityipynb-nbformat-45)
8. [Architectural Trade-Off Analysis ("`onnxmltools` Compiled Graph + `intra_op=1` C++ ORT vs Native Python XGBoost vs TorchScript")](#8-architectural-trade-off-analysis-onnxmltools-compiled-graph--intra_op1-c-ort-vs-native-python-xgboost-vs-torchscript)
9. [Hands-On Beginner Laboratories (`Labs A–E`): Protobuf Metadata, Standalone Zero-XGBoost Probes & Latency Benchmarks](#9-hands-on-beginner-laboratories-labs-ae-protobuf-metadata-standalone-zero-xgboost-probes--latency-benchmarks)
   - [9.2 Live Binary Inspection Cookbook: Inspecting `TreeEnsembleClassifier` Attributes & Multi-Cutoff Consistency](#92-live-binary-inspection-cookbook-inspecting-treeensembleclassifier-attributes--multi-cutoff-consistency)
   - [9.3 Extended Protobuf Byte-Anatomy & Euler Tree Invariant Verification Lab](#93-extended-protobuf-byte-anatomy--euler-tree-invariant-verification-lab)
10. [Common Production ONNX Export Traps (`Symptom -> Root Cause -> Exact Fix`)](#10-common-production-onnx-export-traps-symptom---root-cause---exact-fix)
    - [10.2 Beginner ONNX & Inference Session Cheat Sheet](#102-beginner-onnx--inference-session-cheat-sheet)
11. [Senior MLOps & Systems Engineering Interview Prep (`25` Deep Q&As)](#11-senior-mlops--systems-engineering-interview-prep-25-deep-qs)
    - [11.2 Complete 47-Day Cross-Phase Continuity Matrix (`Phases 1 -> 2 -> 3 -> Days 43–47`)](#112-complete-47-day-cross-phase-continuity-matrix-phases-1---2---3---days-4347)
    - [11.3 Production Incident & Schema-Evolution Playbook (`4` Real Failure Drills)](#113-production-incident--schema-evolution-playbook-4-real-failure-drills)
12. [Complete Verbatim Executed Command Outputs & Telemetry Payloads](#12-complete-verbatim-executed-command-outputs--telemetry-payloads)
    - [12.2 Persisted `day47_onnx_parity_metrics.json` & `xgb_fraud_baseline_v1.onnx.meta.json` Payloads](#122-persisted-day47_onnx_parity_metricsjson--xgb_fraud_baseline_v1onnxmetajson-payloads)
    - [12.3 Complete Verbatim Full Phase 4 `pytest -v` Execution Output (`27/27 PASSED` Across Days 43–47)](#123-complete-verbatim-full-phase-4-pytest--v-execution-output-2727-passed-across-days-4347)
13. [Step-by-Step Beginner Reproduction Commands (PowerShell, Linux/macOS/WSL2 Bash & CLI Flags)](#13-step-by-step-beginner-reproduction-commands-powershell-linuxmacoswsl2-bash--cli-flags)
    - [13.2 Live Interactive Companion Notebook Output (`day47_onnx_export_parity.ipynb`)](#132-live-interactive-companion-notebook-output-day47_onnx_export_parityipynb)
    - [13.3 CLI Flag Reference Matrix (`--csv`, `--rows`, `--seed`, `--xgb-in`, `--onnx-out`, `--out-dir`, `--json`)](#133-cli-flag-reference-matrix---csv---rows---seed---xgb-in---onnx-out---out-dir---json)
14. [Day 47 Certification Matrix, Outlook to Day 48 (`FastAPI /v1/score < 12ms` Integration) & Sign-Off Stamp](#14-day-47-certification-matrix-outlook-to-day-48-fastapi-v1score--12ms-integration--sign-off-stamp)
    - [14.2 Remaining Phase 4 Milestones Roadmap (`Days 43 -> 56`)](#142-remaining-phase-4-milestones-roadmap-days-43---56)

---

## 1. Preface & Executive Summary: Why Compiling Models Out of Python Runtime Saves Live FinTech Systems

Building a high-accuracy gradient-boosted fraud model (`Precision = 0.9339, PR-AUC = 0.8452`) on Day 46 solves **half** of the engineering problem. The other half is **systems physics**: can that exact mathematical model run reliably **outside** Python's heavyweight ML training ecosystem (`pandas`, `scikit-learn`, `scipy`, `xgboost`), inside lean production containers under a hard **`< 12 ms`** latency ceiling?!

Yesterday we discovered an eye-opening empirical bottleneck: calling `.predict_proba(row_df)` on a **single transaction** using Python XGBoost + `pandas.DataFrame` averaged **`21.038 ms`–`45.193 ms`** on local CPU — **`2x` to `3.7x` slower than our entire `< 12 ms` SLA!**

Today (**Day 47 — ONNX Serialization & Numerical Parity**), we solved that bottleneck permanently by compiling Day 46's `100`-tree XGBoost ensemble into a standalone binary **`.onnx` Protobuf graph**, validating it cleanly outside Python XGBoost inside C++ **`onnxruntime`**, and proving exact numerical equivalence across **all `85,118` real holdout transactions**:

| Metric Measured (`Real Kaggle Holdout N = 85,118`) | Day 46 Python `XGBClassifier` | **Day 47 C++ `.onnx` (`onnxruntime`)** | Verification Result |
| :--- | :---: | :---: | :---: |
| **Artifact Format & Storage Size** | `xgb_fraud_baseline_v1.json` (`259,998 B`) | **`xgb_fraud_baseline_v1.onnx` (`115,993 B`)** | **`2.24x` Smaller Protobuf!** |
| **Max Probability Drift (`max \|p_ort - p_xgb\|`)** | Reference Baseline (`float64`) | **`3.57627869e-07`** | **Passes `<= 1.0e-5` by `27.9x`!** |
| **Mean / `P99` Probability Drift** | `0.0000` | **`3.06e-08` Mean / `7.28e-08` P99** | Microscopic `float32` rounding |
| **Hard Classification Agreement (`p >= 0.50`)** | Reference Labels | **`100.0000%` (`0` mismatches in `85,118`)** | **Zero `TP/FP/FN/TN` flips!** |
| **Single-Transaction Mean Latency (`1` row)** | `32.5509 ms` *(Exceeds `12 ms` SLA!)* | **`0.0537 ms`** (`53.7 microseconds`) | **`605.91x` Faster!** |
| **Single-Transaction `P50` / `P95` / `P99` (`ms`)** | — | **`0.0503` / `0.1101` / `0.2283 ms`** | **`52x` headroom under `12 ms`!** |
| **Compiled Operator Graph Signature** | `100` Python JSON trees | `IR v8` • `ai.onnx=15` • `ai.onnx.ml=1` • **`1` Node (`TreeEnsembleClassifier`)** | ✅ **`onnx.checker` Verified!** |

---

### 1.2 The `12 ms` SLA Crisis Uncovered on Day 46 — And Solved Today by `605.9x`

Look closely at what happens inside a live checkout authorization when a user taps Apple Pay or submits a card:
1. Total card-network gateway budget (`Phase 1–3 SLA`): **`< 40 ms P99`** across Go API Gateway (`HMAC`, Rate Limit, Redis), Kafka Outbox persistence, Redis velocity lookup, and ML fraud scoring combined.
2. ML scoring slice allocated (`ADR-0016` Milestone Target): **`< 12 ms` end-to-end**!
3. If Python spends **`32.55 ms`** creating a `pandas.DataFrame`, copying `37` float series into a C++ `DMatrix`, spinning up 4 OpenMP threads to evaluate ONE transaction, and tearing them back down, **every single live payment breaks SLA**, tripping Phase 3's Go `ResilientFraudScorer` Circuit Breaker straight to `OPEN` fallback!
4. Compiling to **`xgb_fraud_baseline_v1.onnx`** + pre-warming a single-thread **`onnxruntime.InferenceSession`** collapses scoring work to one `float32[1, 37]` memcpy straight into SIMD compiled tree instructions — finishing in **`0.0537 ms` mean (`0.2283 ms P99`)**!

---

## 2. Story Bridge Across Days 43–47: FastAPI -> EDA -> Feast Features -> XGBoost -> ONNX Binary

Trace the unbroken architectural chain built so far inside [`services/fraud-ml/`](../../../services/fraud-ml/README.md):
* **Day 43 (`app/main.py`, `app/schemas.py`):** Scaffolded FastAPI ASGI server (`/healthz`, `/ready`, `/v1/score` stub) cleanly matching Phase 3's Go Circuit Breaker wire contract.
* **Day 44 (`app/eda.py`):** Audited all `284,807` real Kaggle swipes (`0.1727%` fraud), quantified `<1%` skew, exposed the Accuracy Paradox, and set linear PR-AUC (`0.7054–0.7437`) benchmarks.
* **Day 45 (`app/features.py`, `app/feature_store.py`):** Deduplicated `1,081` identical rows (`283,726`), built `37` immutable columns sealed by SHA-256 `e4daf486...`, and unified offline/online math (`max_abs_diff = 0.0`) with Phase 2 Redis velocity/geo-hop ZSETs.
* **Day 46 (`app/train_baseline.py`):** Trained non-linear `XGBClassifier` (`n=100, depth=5, hist`), jumping Precision `17.1x` (`0.0545 -> 0.9339`), eliminating `99.65%` of false alarms (`2,255 -> 8 FP`), achieving `PR-AUC = 0.8452`, and saving `xgb_fraud_baseline_v1.json`.
* **Day 47 (`TODAY — app/onnx_export.py`):** Compiles that Day 46 booster deterministically into **`xgb_fraud_baseline_v1.onnx` (`115,993 bytes`)**, proving **`max_abs_diff = 3.58e-7`** and **`0.0537 ms` C++ `onnxruntime` scoring** completely decoupled from `xgboost`, `pandas`, or `scikit-learn`!

---

### 2.2 Why Production Teams Strictly Separate Training Runtimes From Inference Runtimes (`Train Anywhere, Serve Everywhere`)

| Concern | Training Image (`Research / Batch Jobs`) | Inference Runtime (`Live Production Pods`) |
| :--- | :--- | :--- |
| **Installed Libraries** | `pandas`, `scipy`, `scikit-learn`, `xgboost`, `matplotlib`, `shap`, Jupyter (`> 1.5 GB`) | **Minimal `onnxruntime` + `numpy` + `fastapi` (`~100 MB`)!** |
| **Memory & Cold-Start** | Heavy interpreter initialization (`seconds`) | Loads `116 KB` `.onnx` Protobuf graph in **`< 5 ms`**! |
| **Language Portability** | Locked strictly inside Python `xgboost 2.1.4` | **Identical `.onnx` binary executes natively in C++, Go (`onnxruntime_go`), Rust (`ort`), Java, C# or Python ORT!** |
| **Security Attack Surface** | Wide Python dependency chain | Zero `pickle`, zero training libs, signed SHA-256 read-only binary! |

---

### 2.3 Real-World Serialization Risks Eliminated: `pickle` (`CWE-502`), Library Coupling, `pandas` GC Stalls & GIL Contention

1. **Arbitrary Code Execution (`pickle` / `joblib`):** Deserializing untrusted `.pkl` files executes arbitrary `__reduce__()` Python opcodes cleanly blocked by replacing pickle entirely with structured `.onnx` Protobuf graphs validated by `onnx.checker.check_model`.
2. **Version-Break Rot:** Upgrading Python `3.10 -> 3.12` or `scikit-learn 1.5 -> 1.7` frequently refuses to unpickle saved objects. ONNX's versioned **`IR v8` + `opset 15`** contract remains backward-compatible across years of `onnxruntime` upgrades!
3. **Python GIL & `pandas` Garbage Collection Stalls:** Every `pandas.DataFrame([[...]])` allocation triggers dozens of small Python heap objects causing tail-latency spikes (`45.19 ms`). C++ `onnxruntime` runs natively inside compiled C/C++ releasing Python's Global Interpreter Lock (`GIL`) during scoring!

---

## 3. Absolute Beginner's CS, Compilers & ONNX Runtime Lexicon (`24` Terms Explained From Scratch)

| # | Term | Plain-English Beginner Meaning | Exact Day 47 Role in `services/fraud-ml` |
| :-: | :--- | :--- | :--- |
| **1** | **ONNX (`Open Neural Network Exchange`)** | Open binary file specification representing ML models as a standardized mathematical computation graph readable across languages & hardware. | Compiles Day 46 trees cleanly into `models/xgb_fraud_baseline_v1.onnx`. |
| **2** | **Serialization** | Freezing an in-memory mathematical model (`100` Python XGBoost trees) into deterministic disk bytes so any process can reload it without retraining. | Goal of Day 47 ("make the model runnable outside of Python"). |
| **3** | **Protocol Buffers (`Protobuf`)** | Google's strongly-typed binary encoding (`ModelProto`) that packs numbers and graphs cleanly `2x–10x` tighter than text JSON. | Encodes our entire 100-tree ensemble inside `115,993 bytes` (`2.24x` smaller!). |
| **4** | **ONNX `IR Version` (`IR v8`)** | Structural file format version governing top-level `ModelProto`, `GraphProto`, and `TensorProto` containers. | Exported model reports `ir_version = 8`. |
| **5** | **Standard Opset (`ai.onnx = 15`)** | Versioned catalog of core math & tensor operators (Add, MatMul, Cast, ArgMax) guaranteeing identical operator semantics across versions. | Configured explicitly via `Settings().onnx_target_opset = 15`. |
| **6** | **ML Extension Opset (`ai.onnx.ml = 1`)** | Classical machine learning operator extension inside ONNX providing hardware-accelerated decision tree, SVM, and scaler primitives. | Powers `TreeEnsembleClassifier` cleanly inside ONNX! |
| **7** | **`TreeEnsembleClassifier` Node** | Specialized ONNX operator packing ALL `100` decision trees, thresholds, child pointers, and post-transform sigmoid cleanly into **ONE** C++ kernel! | `len(onnx_model.graph.node) == 1` (`['TreeEnsembleClassifier']`)! |
| **8** | **Post-Transform (`LOGISTIC`)** | Built-in ONNX tail step applying sigmoid $\sigma(z) = \frac{1}{1+e^{-z}}$ cleanly to raw summed tree logits inside C++ without Python math! | Automatically emits `[P(legit), P(fraud)]` floats! |
| **9** | **`onnxmltools`** | Microsoft/ONNX open converter translating classical frameworks (`XGBoost`, `LightGBM`, `SparkML`) into standard ONNX graphs. | `onnxmltools 1.16.0` translates our XGBoost booster cleanly. |
| **10** | **`FloatTensorType([None, 37])`** | Declarative ONNX input type signature: dynamic batch size (`None` = 1 row OR 85,118 rows!) $\times$ exactly `37` float32 features. | Bound to input tensor `"float_input"`. |
| **11** | **`onnx.checker.check_model()`** | Official structural linter walking every node, input tensor, output shape, and opset version before trusting an `.onnx` artifact. | Run automatically inside `convert_xgb_to_onnx_model()`. |
| **12** | **`onnxruntime` (`ORT`)** | High-speed C++ inference engine compiling `.onnx` graphs into optimized CPU SIMD (`AVX2/AVX-512`) or GPU kernels. | `onnxruntime 1.23.2` scores `1` row in **`0.0537 ms`**! |
| **13** | **Execution Provider (`CPUExecutionProvider`)** | Pluggable hardware backend inside `onnxruntime` (CPU, CUDA, TensorRT, DirectML, OpenVINO) running the exact same `.onnx` graph! | Locked to `"CPUExecutionProvider"` matching stateless containers. |
| **14** | **`SessionOptions` & `ORT_ENABLE_ALL`** | Graph compiler flags telling ORT to fuse operators, prune dead nodes, and fold constants once during startup before traffic hits. | Executed inside `load_onnx_session()`. |
| **15** | **`intra_op_num_threads = 1`** | Controls threads spawned *inside* one operator call; pinning `1` thread eliminates costly thread wakeup locks for tiny 1-row transfers! | Explains `0.0537 ms` sub-100µs single-row speed! |
| **16** | **ZipMap Operator (Avoided!)** | Optional legacy ONNX output step wrapping `float32[N, 2]` arrays into slow Python `list[dict]` key maps; omitting it yields crisp dense tensors! | Our graph emits compact `tensor(float) [None, 2]` directly! |
| **17** | **Contiguous C-Order (`np.float32`)** | Tight sequential row-major float layout in RAM letting ORT read raw memory zero-copy without strided slicing or float64 conversions. | Enforced via `np.ascontiguousarray(..., dtype=np.float32)`. |
| **18** | **Positional Features (`f0..f36`)** | Standardized zero-indexed feature names expected by `onnxmltools`'s XGBoost JSON parser instead of arbitrary DataFrame strings. | Handled safely via non-mutating clone inside `_clone_booster_with_onnx_feature_names()`. |
| **19** | **Non-Mutating Model Clone** | Copying raw booster bytes (`save_raw("json")`) before renaming features `f0..f36` so the caller's original model keeps `"V14"` names for SHAP! | Proven explicitly by `test_day47_converter_does_not_mutate_xgb_names...`! |
| **20** | **Numerical Parity (`max_abs_diff`)** | Largest absolute gap $\max_i |\hat{p}_i^{\text{ORT}} - \hat{p}_i^{\text{XGB}}|$ across an entire test set verifying faithful translation. | Measured **`3.57627869e-07`** across `85,118` rows (`<= 1e-5` gate!). |
| **21** | **IEEE-754 Single Precision (`float32`)** | 32-bit float format (`1` sign bit, `8` exponent bits, `23` mantissa bits $\approx 7.2$ decimal digits of precision). | Accounts cleanly for microscopic `~1e-7` ONNX rounding vs `float64`. |
| **22** | **Hard Label Flip / Mismatch** | Any transaction landing strictly on opposite sides of decision threshold `0.50` between XGBoost and ONNX (`(p_xgb>=0.5) != (p_ort>=0.5)`). | Observed **`0` mismatches out of `85,118`** (`100.0000%` agreement!). |
| **23** | **Protobuf `metadata_props`** | Built-in key-value dictionary stamped inside the `.onnx` binary header itself so provenance (`schema_sha256`) travels with the weights! | Stamps `novaris.day=47` + `schema_sha256` inside binary. |
| **24** | **Artifact SHA-256 Sidecar (`*.onnx.meta.json`)** | Human-readable companion JSON sealing the `.onnx` binary digest (`fde72529...`), opsets, input tensor shape, and `<= 1e-5` tolerance. | Detects file corruption or schema drift before Day 48 boot! |

---

### 3.2 Anatomy of an `.onnx` File: Protobuf Schema, `IR v8`, `Opsets` (`ai.onnx=15`, `ai.onnx.ml=1`) & `TreeEnsembleClassifier`

When you open [`xgb_fraud_baseline_v1.onnx`](../../../services/fraud-ml/models/xgb_fraud_baseline_v1.onnx) logically with `onnx.load()`, you are NOT looking at Python code — you are looking at a pure declarative **Protobuf AST (`ModelProto`)** containing five nested components:
```text
ModelProto (xgb_fraud_baseline_v1.onnx — 115,993 bytes binary)
├── ir_version: 8
├── opset_import: [domain="" -> version 15, domain="ai.onnx.ml" -> version 1]
├── metadata_props: {
│     "novaris.day": "47",
│     "novaris.feature_store_version": "feast-novaris-v1.0",
│     "novaris.schema_sha256": "e4daf4861c024f1d18d01f71cce5209ea3d4234a8e32b4677dccb9e3b3c7dd3c",
│     "novaris.feature_count": "37"
│   }
└── GraphProto:
    ├── input[0]:  name="float_input", type=tensor(float32), shape=[None, 37]
    ├── node[0]:   op_type="TreeEnsembleClassifier" (domain="ai.onnx.ml")
    │              └── attributes: base_values, nodes_treeids, nodes_featureids,
    │                  nodes_values, nodes_modes ("BRANCH_LT"), class_weights,
    │                  post_transform="LOGISTIC"
    ├── output[0]: name="label", type=tensor(int64), shape=[None]
    └── output[1]: name="probabilities", type=tensor(float32), shape=[None, 2]
```

Notice something remarkable: **ALL `100` boosted trees and `3,704` nodes collapsed cleanly into ONE single C++ ONNX operator (`node[0]: TreeEnsembleClassifier`)!**

---

### 3.2b Complete Day 47 Tech Stack Ecosystem (`onnx`, `onnxruntime`, `onnxmltools`, `skl2onnx`, `protobuf`, `flatbuffers`, `ml_dtypes`) & Live `3,704`-Node Attribute Inspection

When `pip install -r requirements.txt` runs on Day 47, every single package in `.venv` performs a crisp modular compiler or runtime duty:

| Package (`Installed Version`) | Layer / Ecosystem Role | Exact Purpose in NOVARIS Day 47 Pipeline |
| :--- | :--- | :--- |
| **`onnx` (`1.23.2`)** | Specification & Protobuf Schema | Defines `ModelProto` / `GraphProto` / `TensorProto`, stamps `metadata_props`, and executes strict `onnx.checker.check_model()` validation |
| **`onnxmltools` (`1.16.0`)** | Framework Translator (`XGBoost -> ONNX`) | Parses `XGBoost` JSON trees (`f0..f36`) and compiles splits/leaves into `ai.onnx.ml.TreeEnsembleClassifier` |
| **`skl2onnx` (`1.20.0`)** | Topology Engine & Tensor Type Specs | Provides `FloatTensorType([None, 37])` and shared `convert_topology` core beneath `onnxmltools` |
| **`onnxruntime` (`1.23.2`)** | C++ Production Inference Engine | Runs graph compiler (`ORT_ENABLE_ALL`) and executes compiled `CPUExecutionProvider` SIMD tree kernels in `0.0537 ms`! |
| **`protobuf` (`7.36.2`)** | Google Binary Wire Serializer | Encodes `.onnx` ASTs cleanly into compact binary wire format (`115,993 bytes`, `2.24x` smaller than JSON) |
| **`flatbuffers` (`25.12.19`)** | Zero-Copy Runtime Serialization | Internal C++ zero-allocation binary format used by ONNX Runtime's pre-optimized `.ort` / graph runtime representation |
| **`ml_dtypes` (`0.7.0`)** | Extended Numeric Scalars | Supplies compact IEEE/bfloat scalar types (`float8`, `bfloat16`, `int4`) used cleanly by `onnx >= 1.16` |
| **`numpy` (`2.2.6`)** | Dense Buffer Layout (`float32` / `float64`) | Enforces C-order contiguous memory slices (`np.ascontiguousarray(..., dtype=np.float32)`) & measures `max_abs_diff` |
| **`xgboost` (`2.1.4`)** | Source Training Model (`Day 46` JSON) | Supplies `xgb_fraud_baseline_v1.json` (`259,998 bytes`, `100` trees) + `.save_raw("json")` for non-mutating clone |

#### Live Observed `TreeEnsembleClassifier` Attributes Inside `xgb_fraud_baseline_v1.onnx` (`100` Trees = `3,704` Nodes / `1,902` Leaves)
Inspecting `onnx.load("models/xgb_fraud_baseline_v1.onnx").graph.node[0].attribute` directly prints every internal compiled array:
* **`base_values` (`FLOATS`, len=`1`):** `[-1.9933]` *(Notice: $\sigma(-1.9933) = 0.11990462$, matching Day 46's exact JSON `base_score = 1.1990462E-1` in log-odds space!)*
* **`nodes_treeids` (`INTS`, len=`3704`):** `[0, 0, 0, 0, 0, ...]` (`100` trees indexed `0..99`)
* **`nodes_nodeids` (`INTS`, len=`3704`):** `[0, 1, 2, 3, 4, ...]` (`3,704` total tree nodes matching Day 46 exact JSON node count!)
* **`nodes_featureids` (`INTS`, len=`3704`):** `[14, 7, 16, 0, 0, ...]` (`Tree #0` root splits on `f14` = `V14`!)
* **`nodes_values` (`FLOATS`, len=`3704`):** `[-3.619, -0.6865, -0.7715, 0.0, 0.0, ...]` (`Tree #0` splits cleanly at `-3.619013`, quantized to `float32`!)
* **`nodes_modes` (`STRINGS`, len=`3704`):** `['BRANCH_LT', 'BRANCH_LT', 'BRANCH_LT', 'LEAF', 'LEAF', ...]`
* **`nodes_truenodeids` / `nodes_falsenodeids` (`INTS`, len=`3704`):** `[1, 2, 3, 0, 0, ...]` and `[16, 5, 4, 0, 0, ...]`
* **`nodes_missing_value_tracks_true` (`INTS`, len=`3704`):** `[0, 0, 0, 0, 0, ...]` (`default_left = 0` preserved!)
* **`class_treeids` / `class_nodeids` / `class_weights` (`len=1902`):** Exact **`1,902` leaf margins** (`[0.7154, 0.1849, 0.4192, -0.061, 0.1363, ...]`) across all `100` trees!
* **`post_transform` (`STRING`):** `LOGISTIC` (applies $\sigma(z)$ in C++ before emitting `[P(0), P(1)]`)!

---

### 3.3 Complete Day 47 Code, Binary Artifact & Verification Inventory

| Artifact Path | Language / Format | Exact Day 47 Role | Link |
| :--- | :---: | :--- | :---: |
| **`services/fraud-ml/requirements.txt`** | Pip Manifest | Adds **`onnx>=1.16.0`**, **`onnxruntime>=1.18.0`**, **`onnxmltools>=1.12.0`**, **`skl2onnx>=1.16.0`** (`1.23.2` / `1.16.0` / `1.20.0` installed) | [`requirements.txt`](../../../services/fraud-ml/requirements.txt) |
| **`services/fraud-ml/app/config.py`** | Python (`Pydantic`) | Adds **Group F**: `onnx_model_path`, `onnx_target_opset=15`, `onnx_parity_atol=1e-5`, `onnx_input_tensor_name="float_input"` | [`config.py`](../../../services/fraud-ml/app/config.py) |
| **`services/fraud-ml/app/onnx_export.py`** | Python (`ONNX/ORT`) | Core compiler, `onnx.checker` validator, metadata stamper, C++ ORT session loader, parity auditor & latency benchmarker | [`onnx_export.py`](../../../services/fraud-ml/app/onnx_export.py) |
| **`services/fraud-ml/app/cli_onnx.py`** | Python (`CLI`) | Compiles `.onnx`, audits `85,118` real holdout rows, exports JSON telemetry & bannered Markdown parity report | [`cli_onnx.py`](../../../services/fraud-ml/app/cli_onnx.py) |
| **`services/fraud-ml/models/xgb_fraud_baseline_v1.onnx`** | Binary `.onnx` | Compiled Protobuf `TreeEnsembleClassifier` graph (`115,993 bytes` = `2.24x` smaller than JSON) | [`xgb_fraud_baseline_v1.onnx`](../../../services/fraud-ml/models/xgb_fraud_baseline_v1.onnx) |
| **`services/fraud-ml/models/xgb_fraud_baseline_v1.onnx.meta.json`** | JSON Sidecar | Seals `.onnx` SHA-256 (`fde72529...`), `[None, 37]` shape, opset `15`, & `1e-5` parity tolerance | [`xgb_fraud_baseline_v1.onnx.meta.json`](../../../services/fraud-ml/models/xgb_fraud_baseline_v1.onnx.meta.json) |
| **`services/fraud-ml/reports/day47_onnx_parity_metrics.json`** | JSON Telemetry | Machine-readable parity (`max_abs_diff = 3.576e-7`), zero label flips, & ORT single-row percentiles | [`day47_onnx_parity_metrics.json`](../../../services/fraud-ml/reports/day47_onnx_parity_metrics.json) |
| **`services/fraud-ml/reports/day47_onnx_parity_report.md`** | Styled Markdown | Banner/badge/Mermaid parity & runtime speedup report (`605.9x` single-row speedup!) | [`day47_onnx_parity_report.md`](../../../services/fraud-ml/reports/day47_onnx_parity_report.md) |
| **`services/fraud-ml/tests/test_day47_onnx.py`** | Python (`pytest`) | `5` tests: full export/parity, non-mutation & 1D vector support, standalone ORT sans XGBoost, report export, missing-file check | [`test_day47_onnx.py`](../../../services/fraud-ml/tests/test_day47_onnx.py) |
| **`services/fraud-ml/notebooks/day47_onnx_export_parity.ipynb`** | Jupyter Notebook | Executed human-readable 9-cell walkthrough verifying `85,118`-row parity & ORT speedup live | [`day47_onnx_export_parity.ipynb`](../../../services/fraud-ml/notebooks/day47_onnx_export_parity.ipynb) |
| **`scripts/fraud_ml/verify_day47_onnx.{ps1,sh}`** | PowerShell / Bash | Cross-platform automated 4-stage verifier gate stamping **`DAY_47_ONNX_EXPORT_VERIFIED`** | [`verify_day47_onnx.ps1`](../../../scripts/fraud_ml/verify_day47_onnx.ps1) |

---

### 3.4 End-to-End Compilation, Disk Reload & Verification Architecture Diagram (Mermaid)

```mermaid
flowchart TB
    XGB["Day 46 XGBoost JSON\n(models/xgb_fraud_baseline_v1.json\n259,998 bytes | 100 Trees | V14..is_night)"] -->|"save_raw('json') -> Clone\nRename f0..f36 (Non-Mutating!)"| Clone["Temporary Positional Booster\n(Original XGB Unchanged for Day 51 SHAP)"]
    Clone -->|"onnxmltools.convert_xgboost\nFloatTensorType([None, 37]), opset=15"| Proto["Protobuf GraphProto\n(1 Node: TreeEnsembleClassifier\nPost-Transform: LOGISTIC)"]
    Proto -->|"set_model_props + onnx.checker.check_model()"| Save["Disk Persistence\nmodels/xgb_fraud_baseline_v1.onnx (115,993 B)\n+ .onnx.meta.json (SHA-256: fde72529...)"]
    Save -->|"Fresh ort.InferenceSession(intra_op=1)\n(Zero Python XGBoost Loaded!)"| ORT["C++ CPUExecutionProvider Runtime"]

    Split["Holdout Split (85,118 Unseen Kaggle Rows)"] -->|"XGB Float64 Ref"| P1["p_xgb"]
    Split -->|"C-Order Float32"| ORT -->|"dense probabilities[:, 1]"| P2["p_ort (0.0537 ms/row)"]
    P1 & P2 -->|"Parity Gate (<= 1e-5)"| Proof["max_abs_diff = 3.576e-7 | 0 Flips\n(ONNX model loads and predicts correctly.)"]
```

---

## 4. First-Principles Mathematics & Systems Internals of XGBoost-to-ONNX Compilation

### 4.1 How `TreeEnsembleClassifier` Encodes `100` Depth-5 Decision Trees Inside One Fused Operator Node

Instead of building `3,704` tiny separate `If` / `Less` / `Add` nodes inside ONNX (which would kill CPU instruction cache via `3,704` graph dispatch hops!), `onnxmltools` compiles the entire `100`-tree booster into **`6` flat aligned structure-of-arrays tables** inside **ONE `TreeEnsembleClassifier` C++ node**:

| Attribute Array Inside `TreeEnsembleClassifier` | Data Type & Meaning Inside `xgb_fraud_baseline_v1.onnx` | Why Struct-of-Arrays Runs at Microsecond Speed |
| :--- | :--- | :--- |
| **`nodes_treeids`** | Integer ID `0 .. 99` identifying which boosted tree owns each node | Loops `t = 0..99` sequentially in cache |
| **`nodes_nodeids`** / **`nodes_truenodeids`** / **`nodes_falsenodeids`** | Left & right jump indices encoded as flat integers (no pointer chasing!) | Pure integer array indexing (`idx = node[t]`) |
| **`nodes_featureids`** | Feature slot index `0 .. 36` matching `float_input[b, fid]` | Direct `O(1)` register fetch `x[fid]` |
| **`nodes_values`** | `float32` split cutoff threshold (e.g., `Tree #0` root `V14 < -3.619013`) | Single `CMPSS` / `COMISS` CPU float compare |
| **`nodes_missing_value_tracks_true`** | Exact `1`/`0` boolean per node copied from Day 46's `default_left` | Reproduces exact Day 46 `NaN` sparsity routing! |
| **`class_weights`** / **`class_nodeids`** | `float32` scaled leaf margins $w_j$ summed across all 100 trees before **`LOGISTIC` sigmoid** | Sums raw log-odds + calls fast SIMD `expf` once! |

Notice why **`0.0537 ms` (`53.7 microseconds`)** happens: walking `100` compact array trees of average depth `~4–5` requires only ~`500` tightly packed integer/float reads hitting CPU L1 cache (`115 KB` fits cleanly inside typical L2 CPU cache!!)!

---

### 4.2 Why `onnxmltools` Requires Positional `f0..f36` Naming — And Non-Mutating Booster Cloning Preserves Day 51 `TreeSHAP`

Look at the real engineering trap we prevented cleanly inside `_clone_booster_with_onnx_feature_names()`:
* When Day 46 called `xgb_default.fit(X_train, y_train)` passing a pandas `DataFrame`, XGBoost saved `"feature_names": ["Time", "V1", ..., "is_night_window"]` inside `xgb_fraud_baseline_v1.json`.
* Calling `onnxmltools.convert_xgboost(xgb_default, ...)` directly raises `ValueError: Feature names must be in the form f0, f1, ..., fN` because its XML/JSON node converter parses integer tensor offsets directly via `int(name[1:])`!
* **Bad Fix:** Mutating `xgb_default.get_booster().feature_names = ["f0", ...]` directly in-place — that silently destroys human-readable names needed by downstream **Day 51 TreeSHAP** explainers!
* **Clean NOVARIS Solution:** Serialize in-memory JSON bytes (`bytearray(model.get_booster().save_raw("json"))`), reload into an ephemeral `cloned = XGBClassifier()`, rename ONLY the clone (`[f"f{i}" for i in range(37)]`), compile `.onnx`, and discard the clone — proven via unit test `test_day47_converter_does_not_mutate_xgb_names_and_supports_1d_vectors`!

*(Also note the `onnxmltools 1.16.0` API gotcha we caught cleanly in our probe: `target_opset` MUST be passed as an integer `15`, never `{"": 15}`, which triggers `TypeError: '>' not supported between instances of 'dict' and 'int'` inside `convert_topology()`!)*

---

### 4.3 IEEE-754 `float32` vs `float64` Quantization Mathematics: Explaining Exact `3.576e-07` Drift & Why `0` Flips Occur Across `85,118` Txns

Beginners often ask: *"Why isn't `max_abs_diff` literally `0.00000000`?"* The answer lies in **IEEE-754 floating-point precision arithmetic**:
1. Python `predict_proba(X_test.astype(np.float64))` feeds 64-bit inputs (`53` bits of significand $\approx 15.9$ decimal digits).
2. `FloatTensorType([None, 37])` in ONNX casts inputs and stores tree leaf weights in **32-bit `float32`** (`23` explicit mantissa bits + `1` implicit bit = $2^{-24} \approx 5.96 \times 10^{-8}$ relative unit in the last place (`ULP`)!).
3. When transforming raw summed logits $z = f_0 + \sum_{m=1}^{100} w_m$ through sigmoid $p = \frac{1}{1 + e^{-z}}$, summing `100` `float32` leaf values plus SIMD sigmoid approximation yields worst-case bound $\approx 6 \text{ ULPs} \approx \mathbf{3.576 \times 10^{-7}}$!
4. Look at our measured holdout stats across ALL **`85,118` genuine transactions**:
   * `Mean Abs Diff = 3.0568e-08` (roughly `0.5` ULP of `float32`!)
   * `P99 Abs Diff  = 7.2818e-08`
   * `Max Abs Diff  = 3.5763e-07` (**`27.9x` tighter** than our strict `<= 1.0e-5` gate!)
   * **`Label Mismatches = 0`** across all `85,118` payments (`100.0000%` classification equivalence!)

---

### 4.4 Dense Tensor `probabilities[N, 2]` vs Legacy `ZipMap` Dict Lists (`Why Contiguous C-Order np.float32 Wins`)

On older `skl2onnx` classifiers, ONNX appends an expensive **`ZipMap` operator** converting `[P(0), P(1)]` arrays into Python-style `list[{0: float, 1: float}]` maps — forcing heap allocations per row!
By contrast, `onnxmltools.convert_xgboost(..., target_opset=15)` emits two clean contiguous tensors directly:
1. **`label`:** `tensor(int64) [None]`
2. **`probabilities`:** `tensor(float32) [None, 2]`

Inspecting `predict_proba_onnx()`: passing `np.ascontiguousarray(features.to_numpy(dtype=np.float32), dtype=np.float32)` guarantees row-major C-contiguous RAM layout so ORT needs ZERO internal transpose or stride copies — AND supporting `if isinstance(raw_probs, list)` still protects defensively against any future ZipMap variant!

---

### 4.5 The Single-Thread vs Multi-Thread Latency Paradox (`0.0537 ms` Single-Row ORT vs `1,438 ms` Single-Thread Batch)

Look carefully at **both latency lines** recorded in [`day47_onnx_parity_metrics.json`](../../../services/fraud-ml/reports/day47_onnx_parity_metrics.json):
* **Single-Transaction Live Payment (`1` row at a time — HTTP `/v1/score` simulation):**
  - Python `XGBClassifier`: **`32.5509 ms`** *(Exceeds `12 ms` SLA by `2.7x`!)*
  - C++ `onnxruntime` (`intra_op_num_threads=1`): **`0.0537 ms` (`53.7 µs`)** — **`605.91x` faster!**
* **Full Offline Holdout Dump (`85,118` rows in 1 batch call):**
  - Python `XGBClassifier` (`n_jobs=4`): **`204.429 ms`**
  - C++ `onnxruntime` (`intra_op_num_threads=1`): **`1,438.556 ms`** (`0.0169 ms/row`)

**Why did pinning `intra_op_threads = 1` make 1-row live scoring `605.9x` faster while making an `85k`-row offline batch slower?**
Because launching/synchronizing 4 worker threads across an OpenMP barrier takes `~0.10–0.50 ms` per request! When scoring **one transaction at a time** (real-time authorization traffic!), thread barriers cost `10x` more time than traversing 100 tiny trees — so setting `intra_op_num_threads = 1` eliminates OS thread contention completely (`0.0537 ms`), while concurrent FastAPI workers/replicas scale throughput cleanly horizontally across CPU cores!

---

### 4.6 Storage & Network Efficiency Math (`259,998 B` JSON -> `115,993 B` Binary Protobuf = `2.24x` Reduction)

Text JSON encodes floats (`"-3.6190131664276123"`) as `20` ASCII bytes plus whitespace & string keys (`"split_conditions"`, `"left_children"`). Binary Protobuf stores each `float32` in **exactly `4` fixed bytes**:
$$\text{Compression Ratio} = \frac{259,998 \text{ bytes (XGB JSON)}}{115,993 \text{ bytes (ONNX Protobuf)}} = \mathbf{2.2415 \approx 2.24\text{x}}$$
Saving `113 KB` fits easily inside Kubernetes `ConfigMap` / container layers AND CPU L2 cache (`256 KB–512 KB` per core)!

---

### 4.7 Cryptographic Provenance: `onnx_model.metadata_props`, `onnx.checker`, SHA-256 Locking & Zero-Drift Deployment

Inside `convert_xgb_to_onnx_model()` and `save_onnx_artifact()`, **three independent verification seals** guard against model-swap or silent-drift bugs:
1. **`onnx.checker.check_model(onnx_model)`:** Structural validator rejecting dangling edges, mismatched tensor dims, or unknown opsets before saving a single byte.
2. **In-Binary `metadata_props`:** Embeds `novaris.schema_sha256 = e4daf486...` inside the Protobuf file header itself so even renaming the file cannot erase what 37-feature schema compiled it!
3. **SHA-256 Artifact Hash (`xgb_fraud_baseline_v1.onnx.meta.json`):** `fde725299700db6f60908c154bbe757765b1c85a18f55c185c68e0a1e80cbb6a` allows Day 48's FastAPI startup `_lifespan` hook to verify disk integrity identically before flipping `GET /ready` to `200 OK`!

---

### 4.8 Statistical Parity Verification Formula Suite (`L_infinity`, `L1`, `P99`, Exact Hard Label Agreement Rate)

Over the entire unseen stratified holdout slice $X_{\text{test}}$ ($N = 85,118$):
1. **$L_\infty$ Worst-Case Parity Bound (`max_abs_diff_prob`):**
   $$\Delta_{\infty} = \max_{1 \le i \le N} \big| \hat{p}_i^{\text{ORT}} - \hat{p}_i^{\text{XGB}} \big| = 3.576278687 \times 10^{-7} \le 1.0 \times 10^{-5}$$
2. **$L_1$ Mean Deviation (`mean_abs_diff_prob`):**
   $$\Delta_{1} = \frac{1}{N}\sum_{i=1}^{N} \big| \hat{p}_i^{\text{ORT}} - \hat{p}_i^{\text{XGB}} \big| = 3.056786406 \times 10^{-8}$$
3. **Decision Threshold Flip Count (`p >= 0.50`):**
   $$\text{Mismatches} = \sum_{i=1}^{N} \mathbf{1}\Big[ (\hat{p}_i^{\text{ORT}} \ge 0.50) \neq (\hat{p}_i^{\text{XGB}} \ge 0.50) \Big] = \mathbf{0}$$

---

### 4.9 Practical Worked Example: Tracing Tensor Shape `[None, 37]` Through Sigmoid Logits & `float32` Bounds by Hand

Suppose one single incoming checkout row $x \in \mathbb{R}^{37}$ arrives at `onnxruntime` as `np.ascontiguousarray(row, dtype=np.float32)` (`shape=(1, 37)`):
1. Suppose all `100` trees + base margin sum to raw fraud logit $z = -9.252857$ (in `float64`) vs quantized $z_{32} = -9.252855$ (a `-2e-6` rounding jitter in `float32`).
2. `TreeEnsembleClassifier` applies `LOGISTIC`:
   $$p = \sigma(-9.252857) = \frac{1}{1 + e^{+9.252857}} \approx 0.00009584$$
3. By the Mean Value Theorem, since $\sigma'(z) = p(1 - p) \le 0.25$ everywhere (and near `0.0001` at safe transactions!), the input `float32` logit rounding shrinks sharply on final fraud probabilities:
   $$|\Delta p| \approx p(1 - p) \cdot |\Delta z| = (0.0000958)(0.9999)(2 \times 10^{-6}) \approx 1.9 \times 10^{-10}$$
   Even right at $p = 0.50$ (`max sensitivity 0.25`), $|\Delta p| \le 0.25 \times |\Delta z| \approx \mathbf{10^{-7}}$, guaranteeing **`<= 1e-5`** mathematical stability across every probability bin!

---

### 4.10 Cross-Language Ecosystem: How One `.onnx` Runs Across Python, C++, Go (`onnxruntime_go`) & Rust (`ort`)

Look at why **Day 47's Curriculum Resource R1 (`ONNX: Introduction`)** stresses decoupling *"where the model was built"* from *"where it needs to run in production"*:
* Once `xgb_fraud_baseline_v1.onnx` (`IR v8`, `ai.onnx = 15`, `ai.onnx.ml = 1`) is serialized cleanly onto disk, **every ONNX-compliant language links the exact same C++ `libonnxruntime.so / onnxruntime.dll` shared library**:
  1. **Python (`services/fraud-ml/` on Day 48):** Uses `onnxruntime.InferenceSession` inside FastAPI without bundling `xgboost`, `pandas`, or `scipy` inside lean runtime workers!
  2. **Go (`services/gateway/` or `services/enrichment/`):** Can link `onnxruntime_go` directly in-process with zero Python HTTP hops if latency budgets tighten further!
  3. **Edge / Hardware Portability:** Switching `providers=["CPUExecutionProvider"]` to TensorRT, OpenVINO, or CoreML leaves model weights and business code 100% untouched!

---

### 4.11 IEEE-754 Single-Precision (`32-Bit`) Bit Anatomy Proof Explaining Observed `3.057e-8` Mean & `3.576e-7` Max ULP Bounds

To understand precision bounds mathematically from scratch, inspect how a `32-bit` `float32` word packs numbers into hardware registers compared to Python's `64-bit` `float64`:

| Precision Format | Sign Bit | Exponent Bits | Mantissa (Fraction) Bits | Machine Epsilon ($\epsilon = 2^{-\text{mantissa}}$) | Approx Decimal Precision |
| :--- | :---: | :---: | :---: | :---: | :---: |
| **`IEEE-754 float64`** *(Python Day 46)* | `1` bit | `11` bits | `52` bits | $2^{-52} \approx 2.22 \times 10^{-16}$ | `~15.9` decimal digits |
| **`IEEE-754 float32`** *(ONNX Tensor)* | `1` bit | `8` bits | `23` bits | $2^{-23} \approx \mathbf{1.19 \times 10^{-7}}$ | `~7.2` decimal digits |

* Because any real value rounded cleanly to nearest `float32` incurs at most $\pm \frac{1}{2} \epsilon \approx \mathbf{5.96 \times 10^{-8}}$ relative quantization noise, summing `100` quantized `float32` leaf margins plus sigmoid evaluation introduces a theoretical upper bound of roughly $5\text{–}8 \times 10^{-8}$ mean error and $3\text{–}6 \times 10^{-7}$ worst-case drift!
* Look how accurately our empirical observation matches floating-point physics:
  - Theoretical half-ULP $\approx 5.96 \times 10^{-8}$ $\longleftrightarrow$ **Observed Mean Drift `3.0568e-08`** (`< 0.52` ULP!)
  - Theoretical tail bound $\approx 4 \times 10^{-7}$ $\longleftrightarrow$ **Observed Max Drift across `85,118` rows: `3.5763e-07`**!

---

### 4.12 C++ `onnxruntime` Compilation Pipeline (`ORT_ENABLE_ALL`: Constant Folding, Node Fusion & Memory Planning)

Calling `ort.InferenceSession(path, sess_options=opts, providers=["CPUExecutionProvider"])` with `ORT_ENABLE_ALL` triggers three static graph compiler passes ONCE during startup (zero runtime overhead per payment!):
1. **Level 1 (Basic Structural Optimization):** Eliminates redundant identity casts, folds compile-time constants (`ConstantFolding`), and dead-code prunes unused branches.
2. **Level 2 (Extended Operator Fusion):** Merges sequential tensor operations into fused C++ SIMD hardware kernels; for `TreeEnsembleClassifier`, locks tree node offsets directly into L1/L2 cache-aligned arrays.
3. **Level 3 (Memory Arena & Layout Planning):** Pre-computes static arena allocation slots for intermediate buffers (`label[N]`, `probabilities[N, 2]`), preventing heap churn across repeated `/v1/score` calls!

---

### 4.13 Contiguous C-Order Memory Layouts (`np.ascontiguousarray`) & Why Pandas Strides Waste Microseconds

When FastAPI or pandas holds a DataFrame with mixed columns added sequentially (`V1..V28` loaded first + `amount_log1p`, `hour_sin` appended later in Day 45), columns sit scattered across separate non-contiguous heap blocks!
* Calling `xgb_model.predict_proba(X_frame.iloc[[0]])` traverses Python Series dictionaries, verifies column string names, constructs a dense block copy inside pandas, wraps a `DMatrix`, and enters XGBoost — spending **`32.55 ms`** (`45.19 ms` on busy runs)!
* Conversely, `np.ascontiguousarray(features.to_numpy(dtype=np.float32), dtype=np.float32)` packs all `37` float32 scalars cleanly into **148 consecutive bytes** (`37 * 4 B`) fitting across **`< 3` CPU cache lines (`3 x 64 B`)**, letting `ort_session.run()` complete in **`0.0537 ms` (`53.7 microseconds`)**!

---

### 4.14 Probability Calibration & Triage Consistency Across `ADR-0011` Cutoffs (`CLEARED` / `REVIEW` / `DECLINED`)

Wait: what about NOVARIS's real policy thresholds **above** `0.50` (`REVIEW >= 70`, `DECLINED >= 90`) and aggressive capture (`0.20`)?
* With **`max_abs_diff = 3.576e-07`**, a transaction would only ever cross `0.70` or `0.90` differently between Python XGBoost and C++ ONNX if its exact true score fell inside `[0.69999964, 0.70000036]` (`a 7e-7 window`)!
* Across **all `85,118` real unseen Kaggle transactions**, both binary accuracy (`0` mismatches) and continuous log-odds ranking (`100.00%` agreement) confirm safe deterministic deployment onto **Day 48 FastAPI endpoints**!

---

### 4.15 Protobuf Binary Wire Format (`Varint` + Packed `float32` Arrays) vs. UTF-8 Text JSON (`2.24x` Reduction)

Why does binary Protobuf cut storage sharply by **`2.24x`** (`259,998 bytes -> 115,993 bytes`) while parsing faster at pod startup?
* **Inside `xgb_fraud_baseline_v1.json`:** Every threshold like `"-3.6190131664276123"` requires `20` UTF-8 bytes plus quoted JSON keys (`"split_conditions"`, `"base_weights"`, `"left_children"`, `"right_children"`) repeated cleanly across all `100` trees, followed at load time by slow ASCII-to-float `strtod()` text parsing!
* **Inside `xgb_fraud_baseline_v1.onnx` (`Protocol Buffers`):**
  1. **Packed Repeated `float` Fields:** All `3,704` split thresholds pack back-to-back as raw **`4`-byte IEEE-754 little-endian scalars** (`3,704 x 4 B = 14.8 KB`!).
  2. **Variable-Length `Varint` Integers:** Tree IDs (`0..99`) and child node offsets compress into `1–2` bytes each instead of fixed ASCII digits + commas!
  3. **Zero-Parse mmap Mapping:** C++ `onnxruntime` maps packed binary arrays straight into typed C++ `std::vector<float>` / `int64_t` buffers during session construction!

---

### 4.16 Uvicorn Multi-Worker Concurrency & Thread-Pool Tuning (`intra_op=1` Preventing OpenMP Thrashing)

Imagine running `4` parallel Uvicorn worker processes (`--workers 4`) on a `4`-vCPU container handling live checkouts:
* **If `intra_op_num_threads` stayed default (`4` threads per session):** Four workers $\times$ four threads = **`16` competing threads** battling over `4` physical CPU cores! Thread context-switching and futex spin-locks push single-row `P99` spikes past `5–15 ms` under burst concurrency!
* **Our Day 47 Setting (`intra_op_num_threads=1, inter_op_num_threads=1`):** Each FastAPI worker owns **1 dedicated deterministic execution thread** running `TreeEnsembleClassifier` straight through L1/L2 cache in **`0.0537 ms` mean / `0.2283 ms P99`** — allowing zero-contention horizontal throughput scaling on Day 48!

---

### 4.17 Numerical Analysis of Tree Split Discontinuities vs. Smooth Sigmoid Margins (`Why Zero Flips Occur`)

An essential distinction separates **continuous differentiable neural networks** from **discontinuous axis-aligned decision trees** when casting weights from `float64` -> `float32`:
* In Logistic Regression or MLPs, predictions $f(x) = \sigma(w^\top x)$ are **Lipschitz-continuous** everywhere: shifting weight vector $\Delta w \le 10^{-7}$ guarantees bounded smooth shift $|\Delta p| \le L \|\Delta w\|$.
* In **Decision Trees (`BRANCH_LT`)**, every internal split tests a hard step boundary `x[14] < -3.619013`:
  $$\text{branch}(x) = \begin{cases} \text{Left}, & x_{14} < \tau \\ \text{Right}, & x_{14} \ge \tau \end{cases}$$
  If a transaction happens to land inside a tiny **`7.2e-8`** gap between exact `float64` cutoff $\tau_{64}$ and quantized `float32` cutoff $\tau_{32}$, that row takes a different leaf branch inside one tree (`step jump`!).
* **Why Did Our `85,118`-Row Kaggle Parity Audit Record `0` Mismatches & `3.576e-7` Max Drift?**
  1. Continuous PCA coordinates (`V1..V28`) span floating decimals with near-zero probability (`< 10^-6`) of colliding inside a `10^-7`-wide rounding interval around any tree split threshold!
  2. Even if 1 out of 100 ensemble trees routed slightly differently on an extreme borderline digit, weighted shrinkage ($\eta = 0.1$) averages all `100` trees safely, while our empirical **`max_abs_diff = 3.576e-7 <= 1.0e-5`** proves empirically across all `85,118` rows that zero transactions diverged cleanly!

---

### 4.18 Complete Imbalanced Metric & Calibration Parity (`ROC-AUC`, `PR-AUC`, `Log-Loss`, `Brier` & All `4` `ADR-0011` Cutoffs)

Beyond raw pointwise probability checks, we verified EVERY single ranking, classification, and calibration metric side-by-side on all **`85,118` real deduplicated holdout transactions**:

| Metric / Operating Tier (`Holdout N = 85,118, Frauds = 142`) | Day 46 Python `XGBClassifier` (`float64`) | Day 47 Compiled `.onnx` (`onnxruntime float32`) | Exact Discrepancy / Flips |
| :--- | :---: | :---: | :---: |
| **`ROC-AUC` (`Mann-Whitney Rank`)** | `0.982499` | `0.982496` | `0.000003` (`99.9997%` match!) |
| **`PR-AUC` (`average_precision_score`)** | `0.845240` | `0.845239` | **`0.000001` (`1e-6` match!)** |
| **`Log-Loss` & `Brier Score` (Calibration)** | `0.002382` / `0.000373` | **`0.002382` / `0.000373`** | **`0.000000` (6-decimal parity!)** |
| **Threshold `0.20` (`Capture Floor`)** | `TP=120, FP=13, FN=22` (`P=0.9023`) | **`TP=120, FP=13, FN=22` (`P=0.9023`)** | **`0` Flips!** |
| **Threshold `0.50` (`Standard Classifier`)** | `TP=113, FP=8,  FN=29` (`P=0.9339`) | **`TP=113, FP=8,  FN=29` (`P=0.9339`)** | **`0` Flips!** |
| **Threshold `0.70` (`NOVARIS REVIEW`)** | `TP=111, FP=7,  FN=31` (`P=0.9407`) | **`TP=111, FP=7,  FN=31` (`P=0.9407`)** | **`0` Flips!** |
| **Threshold `0.90` (`NOVARIS DECLINED`)** | `TP=101, FP=3,  FN=41` (`P=0.9712`) | **`TP=101, FP=3,  FN=41` (`P=0.9712`)** | **`0` Flips!** |

Look at that table carefully: **across ALL FOUR operational business thresholds (`0.20, 0.50, 0.70, 0.90`) over `85,118` real payments, compiling to `.onnx` changes LITERALLY ZERO fraud decisions (`0` flips everywhere)!**

---

### 4.19 Computer Architecture Comparison: Static Ahead-of-Time (`AOT`) Compiled Graphs vs. Dynamic Python Eager Execution

Why did single-transaction execution jump from **`32.5509 ms`** down to **`0.0537 ms`** (**`605.9x`** faster)? Trace the physical CPU instructions executed per request:
```text
PYTHON XGBOOST EAGER EXECUTION (32.5509 ms/row — ~600x Slower Per Single Row!):
  [FastAPI Request] -> pandas.DataFrame wrapper -> dtype dictionary inspection
    -> XGBoost DMatrix C-API malloc + nan-mask scan -> OpenMP 4-thread barrier sync
    -> compute 100 trees -> mutex unlock -> allocate numpy float64 -> GC cleanup

C++ ONNX RUNTIME STATIC GRAPH (0.0537 ms/row — P50 50.3 µs!):
  [Pre-allocated float32[1, 37] (148 Bytes in 3 L1 Cache Lines)]
    -> ORT::Run() direct dispatch -> Single fused TreeEnsembleClassifier SIMD kernel
    -> 500 inline CMPSS float comparisons + array index jumps inside L2 cache (`115 KB`)
    -> C++ fast SIGMOID -> direct pre-allocated Arena float32[1, 2] write -> RETURN!
```

---

### 4.20 Production MLOps Rollout Governance (`Shadow Mode -> Canary Traffic Split -> Blue/Green Hot-Swap`)

Even after mathematical equivalence (`max_abs_diff = 3.58e-7`) is certified offline on `85,118` historical transactions, enterprise FinTech infrastructure promotes `.onnx` artifacts cleanly in `3` graduated runtime stages:
1. **Stage 1 — Startup Gate (`Day 48` FastAPI `_lifespan`):** Reads `xgb_fraud_baseline_v1.onnx.meta.json`, recomputes live SHA-256 of `.onnx`, verifies equality against `fde72529...` AND asserts `schema_sha256 == schema_fingerprint()` BEFORE accepting HTTP traffic (`/ready -> 200 OK`).
2. **Stage 2 — Dark/Shadow Scoring (`Day 48–50`):** Emits ORT scores (`model_mode="onnx-v1"`) alongside telemetry histograms (`X-Process-Time-Ms < 12ms`), guarded behind Phase 3's Go **`ResilientFraudScorer` Circuit Breaker**.
3. **Stage 3 — Immutable Artifact Versioning (`v1 -> v2`):** Never overwrites `xgb_fraud_baseline_v1.onnx` silently mid-flight; deploys new snapshots side-by-side (`v2.onnx`) cleanly via Blue/Green container rollouts!

---

### 4.21 Inside C++ ONNX Runtime's `TreeEnsembleClassifier` Kernel (`Struct-of-Arrays Traversal, Branch Prediction & NaN Bitmasks`)

How does `onnxruntime` walk `3,704` decision tree nodes inside `xgb_fraud_baseline_v1.onnx` in just `53.7 microseconds` (`0.0537 ms`)? Look at the two memory layouts below from a CPU systems engineer's perspective:

```text
TRADITIONAL PYTHON OBJECT TREE (Cache-Miss Nightmare):
  struct Node { double threshold; Node* left; Node* right; int feat; }
  -> Scattered heap allocations -> Pointer chasing causes L2/L3 RAM stalls!

ONNX STRUCT-OF-ARRAYS (SoA) FLAT ARRAYS INSIDE `TreeEnsembleClassifier`:
  base_values                    = [-1.9933337]          (1 float scalar)
  nodes_treeids[0..3703]         = [0, 0, ..., 99]       (contiguous int64)
  nodes_featureids[0..3703]      = [14, 7, 16, ...]      (contiguous int64)
  nodes_values[0..3703]          = [-3.619, -0.6865, ...] (contiguous float32)
  nodes_truenodeids[0..3703]     = [1, 2, 3, ...]        (array jump offsets!)
  nodes_falsenodeids[0..3703]    = [16, 5, 4, ...]       (array jump offsets!)
  nodes_modes[0..3703]           = ['BRANCH_LT' | 'LEAF']
  nodes_missing_value_tracks_true= [0, 0, 0, ...]        (IEEE NaN fallback bit)
```

For each tree $t \in \{0, 1, \dots, 99\}$, the C++ kernel initializes `node = root[t]` and executes a deterministic tight loop while `nodes_modes[node] != LEAF`:
1. Loads scalar $v = x[\text{nodes\_featureids}[\text{node}]]$ from the `148-byte` `float32[37]` input buffer (`3` CPU cache lines!).
2. Evaluates IEEE-754 missingness (`std::isnan(v)`): if NaN, jumps strictly via `nodes_missing_value_tracks_true[node]`; otherwise computes $(v < \text{nodes\_values}[\text{node}])$ (`BRANCH_LT`) directly in a CPU `COMISS` scalar compare instruction!
3. Updates `node = next_index` using flat array arithmetic (`0` dynamic `malloc` / `new` calls, `0` Python GIL checks, `0` DataFrame string lookups).
4. Once `LEAF` is hit (average depth `4–5` across trees with `19` to `53` total nodes, mean `37.04` nodes/tree), adds `class_weights[leaf]` (ranging cleanly from `-0.121787` to `+0.715401`) onto accumulator $z = \text{base\_values}[0] + \sum_{t=0}^{99} w_{t,\text{leaf}(x)}$, and calls **one** vectorized `LOGISTIC` sigmoid $\sigma(z) = 1 / (1 + e^{-z})$ to emit `[1 - p, p]`!

---

### 4.22 Protobuf Binary Wire Format Deep Dive (`Varint Tags`, `Packed Fixed32` & Why `259,998 B -> 115,993 B`)

Why does `models/xgb_fraud_baseline_v1.onnx` weigh **`115,993 bytes`** vs. Day 46's **`259,998 bytes`** JSON (`2.24x` compression without even using zip)? Compare how **UTF-8 JSON** vs. **Google Protocol Buffers (`protobuf 7.36.2`)** serialize the exact same `3,704` nodes:

| Storage Component | Day 46 UTF-8 JSON Text (`259,998 B`) | Day 47 Binary Protobuf (`115,993 B`) | Byte-Level Savings |
| :--- | :--- | :--- | :--- |
| **Field Keys / Brackets** | Repeated human text `"split_conditions":`, `"left_children":`, quotes & commas | Compact `1–2 byte` **Varint `(field_num << 3) \| wire_type`** tags! | **>90% key overhead removed** |
| **`nodes_values` (`3,704` thresholds)** | Variable ASCII strings like `-3.619013E0` (`10–14` bytes + `,`) | Exact fixed **4-byte IEEE-754 little-endian** packed floats (`3,704 x 4 = 14,816 B`) | **~3x tighter per threshold** |
| **`class_weights` (`1,902` leaves)** | ASCII decimals (`8–12` bytes each) + `"base_weights"` arrays | Exact **4-byte packed floats** (`1,902 x 4 = 7,608 B`) | **~2.8x tighter per leaf** |
| **`nodes_*` integer topology** | Multiple redundant JSON arrays + tree metadata dictionaries | **Packed Varints (`LEB128`)** encoding small ints `0..52` in `1 byte` each! | **~2–3x tighter node wiring** |

In fact, measuring exact `.ByteSize()` directly on `models/xgb_fraud_baseline_v1.onnx` reveals:
* `onnx_model.graph.node[0].ByteSize()` = **`115,579 bytes`** (`99.64%` of the entire file!).
* `onnx_model.graph.ByteSize()` = **`115,696 bytes`** (`+117 bytes` for tensor shapes `float_input[None, 37]`, `label[None]`, `probabilities[None, 2]`).
* `onnx_model.ByteSize()` = **`115,993 bytes`** (`+297 bytes` for `ir_version=8`, opsets `15` & `1`, and `metadata_props` carrying `schema_sha256`!).

---

### 4.23 Opset Versioning Contract & Compatibility Theory (`IR v8`, `ai.onnx=15`, `ai.onnx.ml=1` & Integer-vs-Dict Safety)

An `.onnx` binary pins **three independent version axes**, each governing a distinct compatibility boundary:

1. **`ir_version = 8` (ONNX Intermediate Representation Format):** Defines the outer binary Protobuf schema (`ModelProto`, `GraphProto`, `AttributeProto`, `TypeProto`) understood cleanly by `onnx 1.23.2` and `onnxruntime 1.23.2`.
2. **Standard Domain `ai.onnx` (empty domain `"" = 15`):** Configured explicitly via `Settings().onnx_target_opset = 15` (`12 <= op <= 21` inside [`app/config.py`](../../../services/fraud-ml/app/config.py#L201-L206)). Pins core tensor semantics across future runtime upgrades.
3. **Classical ML Domain `ai.onnx.ml = 1`:** Standardizes `TreeEnsembleClassifier`, scalers, and linear classifiers independently of deep-learning CNN/Transformer opsets!

**Why passing integer `target_opset=15` prevented an upstream `onnxmltools` crash:** In multi-domain converters (`skl2onnx`), passing `{"" : 15, "ai.onnx.ml": 1}` is valid; however, inside **`onnxmltools 1.16.0`**, passing a Python `dict` hits an unguarded integer comparison (`target_opset > ...`), raising `TypeError: '>' not supported between instances of 'dict' and 'int'`. Passing integer `target_opset=int(target_opset)` (`15`) lets `onnxmltools` automatically derive both `"" = 15` and `ai.onnx.ml = 1` cleanly!

---

### 4.24 `Protobuf` (Disk Portability) vs. `FlatBuffers` (Zero-Copy C++ Runtime Layouts Inside `onnxruntime`)

Inspecting `pip list` inside `services/fraud-ml/.venv` shows **BOTH** `protobuf 7.36.2` and `flatbuffers 25.12.19`. Why does the ONNX ecosystem ship two binary serialization libraries side by side?

| Property | Protocol Buffers (`protobuf 7.36.2` — `.onnx`) | FlatBuffers (`flatbuffers 25.12.19` — ORT Internal `.ort`) |
| :--- | :--- | :--- |
| **Primary Day 47 Role** | **Portable model artifact interchange** saved to [`xgb_fraud_baseline_v1.onnx`](../../../services/fraud-ml/models/xgb_fraud_baseline_v1.onnx) | **Zero-copy in-memory / pre-optimized graph layout** used internally by C++ `onnxruntime 1.23.2` |
| **Deserialization Cost** | Must parse sequential Varint tags & unpack into C++ `Graph` heap objects once during `load_onnx_session()` | Reads fields via direct pointer arithmetic (`vtable` offsets) without allocating/copying intermediate AST trees! |
| **NOVARIS Trade-Off** | Unpack **ONCE** during Day 48 FastAPI `_lifespan` boot (`~10 ms`), then serve `1,000+ RPS` cleanly out of compiled C++ memory! | Reserved for memory-mapped mobile/edge `.ort` bundles (`ORT` format) if embedded on constrained edge devices later |

Because NOVARIS loads `xgb_fraud_baseline_v1.onnx` **once** during server boot (`load_onnx_session`) and keeps that warm `InferenceSession` pinned in RAM across all incoming requests, standard **`.onnx` Protobuf** gives universal cross-framework tooling compatibility (`onnx.checker`, `metadata_props`, Netron visualization, Go/Rust/Python parity) with **zero** per-request Protobuf parsing overhead!

---

### 4.25 Calculus Proof of Sigmoid Derivative Contraction (Bounded <= 0.25) Explaining Logit-to-Probability Stability

Why did converting ALL `3,704` split values and `1,902` leaf margins from `64-bit` Python XGBoost into `32-bit` `float32` inside ONNX produce a tiny **`mean_abs_diff_prob = 3.056786e-08`** (`< 0.000004%`!) across `85,118` real transactions? Apply elementary differential calculus cleanly to the **`LOGISTIC` post-transform**:

Let $z = \text{base\_value} + \sum_{t=0}^{99} w_t$ denote raw summed tree log-odds, with `float32` accumulation error $|\Delta z| = |z_{\text{ORT}} - z_{\text{XGB}}|$. Since predicted fraud probability is $p(z) = \sigma(z) = \frac{1}{1 + e^{-z}}$, its exact derivative is:

$$\frac{dp}{dz} = \sigma'(z) = \sigma(z)\bigl(1 - \sigma(z)\bigr) \le \frac{1}{4} \quad \forall z \in \mathbb{R}$$

By the **Mean Value Theorem**, probability drift obeys a **strict Lipschitz contraction**:

$$|\hat{p}_{\text{ORT}} - \hat{p}_{\text{XGB}}| \le \max_{\xi} \sigma'(\xi) \cdot |\Delta z| \le \frac{1}{4}|\Delta z|$$

Even better for imbalanced fraud data (`0.1727%` positives): for legitimate transactions where $\hat{p} \approx 0.0002$ ($\sigma'(z) \approx 0.0002$) or confident fraud where $\hat{p} \approx 0.99$, the sigmoid derivative shrinks raw float rounding noise by **`100x` to `5,000x`**, concentrating the `75–99th` percentile probability errors cleanly around `3e-8`–`7e-8`!

---

### 4.26 Container Footprint & Runtime Image Decomposition (`Slim ONNX Serving Image` vs `Full ML Training Stack`)

Look at why separating **training/conversion** (`Day 46` + `app/onnx_export.py`) from **inference** (`Day 47/48` `load_onnx_session`) transforms production container engineering cleanly inside Kubernetes (`deployments/k8s`):

| Deployment Layer / Package Group | Training & Evaluation Container (`Day 44–46`) | **Production Inference Container (`Day 47/48+` Target)** | Systems Engineering Payoff |
| :--- | :---: | :---: | :--- |
| **`xgboost` (`2.1.4`) + `scipy` + `scikit-learn` + `pandas`** | ✅ **Installed** *(Hundreds of MB of C++ wheels, BLAS, DataFrame parsers)* | ❌ **NOT NEEDED at Runtime!** | Slashes container image size, cold pull time & CVE surface area! |
| **`jupyter` + `matplotlib` + `seaborn` + `pytest`** | ✅ **Installed** *(Research notebooks & offline reports)* | ❌ **Excluded from Serving** | Zero notebook or visualization bloat in live autoscaling pods! |
| **`onnxruntime` (`1.23.2`) + `numpy` + `fastapi` + `uvicorn`** | ✅ Shared core | ✅ **ONLY Required Runtime Core!** | Lean stateless scoring pods scaling cleanly under `< 12 ms` P99 SLA! |
| **Serialized Model Weights** | `xgb_fraud_baseline_v1.json` (`259,998 B`) | **`xgb_fraud_baseline_v1.onnx` (`115,993 B`)** | **`2.24x` smaller weight payload** + SHA-256 startup seal! |

---

### 4.27 Imbalanced Tail Calibration Theory (`0.1727%` Base Rate, Precision-Recall Invariance & Zero Cutoff Regressions)

On heavily skewed FinTech data (`84,976` legitimate swipes vs `142` frauds in the `85,118`-row holdout split), why can we NEVER rely purely on unweighted accuracy (`99.83%` even for an all-zero classifier!) to validate an `.onnx` conversion? Because if `142` fraud probabilities shifted downward by `0.02`, overall accuracy would look `99.9%` identical while **catastrophically missing real chargebacks**!

Day 47 verifies **three orthogonal imbalanced invariants** instead:
1. **Pointwise Supremum Norm (`L_infinity <= 1e-5`):** Guarantees even the single worst-case row among all `85,118` holdout swipes drifts by at most **`3.576e-07`**, preventing silent tail degradation inside high-risk fraud alerts.
2. **Threshold-Free Ranking & Proper Scoring Rules (`PR-AUC`, `ROC-AUC`, `Log-Loss`, `Brier`):** Empirically preserves **`PR-AUC = 0.845239`** vs `0.845240` (`0.000001` delta!), **`Log-Loss = 0.002382`** (`0.000000` delta), and **`Brier = 0.000373`** (`0.000000` delta).
3. **Full Operational Band Sweep (`0.20`, `0.50`, `0.70`, `0.90`):** Proves **exact `0` decision flips** across NOVARIS `CLEARED`, `REVIEW`, and `DECLINED` policies defined in [`ADR-0011`](../../../docs/adr/0011-phase2-capstone-signoff-and-phase3-fraud-ml-blueprint.md)!

---

## 5. Complete Line-by-Line Code Walkthrough: Dissecting Every Day 47 File From Scratch

### 5.1 Progressive Dependencies (`requirements.txt`) & Typed ONNX Settings (`app/config.py` Group F)

Inside [`services/fraud-ml/requirements.txt`](../../../services/fraud-ml/requirements.txt#L55-L63), we added strictly the four ONNX serialization & C++ runtime wheels:
```text
onnx>=1.16.0,<2.0.0
onnxruntime>=1.18.0,<2.0.0
onnxmltools>=1.12.0,<2.0.0
skl2onnx>=1.16.0,<2.0.0
```
And inside [`services/fraud-ml/app/config.py`](../../../services/fraud-ml/app/config.py#L192-L216), **Group F** binds all `.onnx` export & parity guardrails cleanly via Pydantic v2 environment variables (`NOVARIS_FRAUD_ML_ONNX_*`):
```python
    # services/fraud-ml/app/config.py#L192-L216
    onnx_model_path: str = Field(
        default="models/xgb_fraud_baseline_v1.onnx",
        description="Relative path to compiled Day 47 `.onnx` fraud model artifact.",
    )
    onnx_target_opset: int = Field(
        default=15, ge=12, le=21,
        description="Target ONNX standard opset passed to `onnxmltools.convert_xgboost`.",
    )
    onnx_parity_atol: float = Field(
        default=1e-5, gt=0.0, le=1e-2,
        description="Maximum absolute fraud probability drift permitted vs original XGBoost.",
    )
    onnx_input_tensor_name: str = Field(
        default="float_input", min_length=1,
        description="Canonical ONNX input tensor binding matching `(None, 37)` float32 rows.",
    )
```

---

### 5.2 Immutable Parity & Latency Contracts (`services/fraud-ml/app/onnx_export.py#L64-L141`)

All telemetry recorded during `.onnx` compilation is frozen inside three Pydantic/JSON-ready dataclasses (`ONNXParityMetrics`, `ONNXBenchmarkLatency`, `ONNXExportReport`) exposing deterministic `.to_dict()` (`dataclasses.asdict()`):
* Captures BOTH structural artifact provenance (`source_xgb_bytes`, `onnx_model_sha256`, `onnx_model_bytes`, `compression_ratio_vs_json`, `opset_version`, `ml_opset_version`, `ir_version`, `graph_nodes_count`) AND live behavioral guarantees (`sample_count`, `max_abs_diff_prob`, `label_mismatches`, `parity_passed`, `single_row_speedup_x`).

---

### 5.3 Non-Mutating Booster Cloning & `convert_xgb_to_onnx_model()` (`app/onnx_export.py#L148-L220`)

Inspect the exact defensive cloning & Protobuf compilation implementation inside [`services/fraud-ml/app/onnx_export.py`](../../../services/fraud-ml/app/onnx_export.py#L148-L210):

```python
# services/fraud-ml/app/onnx_export.py#L148-L195
def _clone_booster_with_onnx_feature_names(
    model: XGBClassifier,
    num_features: int,
) -> XGBClassifier:
    """Clone an XGBClassifier cleanly with positional `f0..f{D-1}` feature names for ONNX."""
    raw_booster_json = bytearray(model.get_booster().save_raw("json"))
    cloned = XGBClassifier()
    cloned.load_model(raw_booster_json)
    # Assign deterministic positional identifiers (`f0`..`f36`) required by onnxmltools parser
    cloned.get_booster().feature_names = [f"f{idx}" for idx in range(num_features)]
    return cloned


def convert_xgb_to_onnx_model(
    model: XGBClassifier,
    *,
    feature_count: int = len(KAGGLE_MODEL_FEATURE_ORDER),
    input_name: str = "float_input",
    target_opset: int = 15,
    extra_metadata: Optional[Dict[str, str]] = None,
) -> onnx.ModelProto:
    cloned_model = _clone_booster_with_onnx_feature_names(model, num_features=feature_count)
    initial_types = [(input_name, FloatTensorType([None, int(feature_count)]))]

    onnx_model = onnxmltools.convert_xgboost(
        cloned_model,
        initial_types=initial_types,
        target_opset=int(target_opset),
    )
    onnx_helper.set_model_props(onnx_model, props)
    onnx.checker.check_model(onnx_model)
    return onnx_model
```

---

### 5.4 Standalone C++ Runtime Loader & Defensive Tensor Extraction (`load_onnx_session`, `predict_proba_onnx`)

Look carefully at the complete verbatim implementation of `save_onnx_artifact`, `load_onnx_session`, and `predict_proba_onnx` inside [`services/fraud-ml/app/onnx_export.py`](../../../services/fraud-ml/app/onnx_export.py#L198-L280):

```python
# services/fraud-ml/app/onnx_export.py#L198-L279
def save_onnx_artifact(
    onnx_model: onnx.ModelProto,
    onnx_path: Path,
    *,
    sidecar_metadata: Optional[Dict[str, Any]] = None,
) -> Tuple[int, str]:
    """Write validated `.onnx` graph to disk cleanly, returning `(byte_size, sha256_hex)`."""
    onnx_path.parent.mkdir(parents=True, exist_ok=True)
    onnx.save_model(onnx_model, str(onnx_path))

    raw_bytes = onnx_path.read_bytes()
    sha256_hex = hashlib.sha256(raw_bytes).hexdigest()
    size_bytes = len(raw_bytes)

    if sidecar_metadata is not None:
        # Store human-readable sidecar (`*.onnx.meta.json`) beside compact Protobuf weights
        meta_path = Path(f"{onnx_path}.meta.json")
        payload = {
            **sidecar_metadata,
            "onnx_model_sha256": sha256_hex,
            "onnx_model_bytes": size_bytes,
        }
        meta_path.write_text(json.dumps(payload, indent=2) + "\n", encoding="utf-8")

    return size_bytes, sha256_hex


def load_onnx_session(
    onnx_path: Path,
    *,
    intra_op_threads: int = 1,
) -> ort.InferenceSession:
    """Load compiled `.onnx` model into C++ `onnxruntime.InferenceSession` cleanly from disk."""
    if not onnx_path.exists():
        raise FileNotFoundError(f"Serialized ONNX fraud model not found: {onnx_path}")

    opts = ort.SessionOptions()
    # Pin single-thread execution per session for ultra-low single-row latency without OpenMP contention!
    opts.intra_op_num_threads = int(max(intra_op_threads, 1))
    opts.inter_op_num_threads = 1
    opts.graph_optimization_level = ort.GraphOptimizationLevel.ORT_ENABLE_ALL

    return ort.InferenceSession(
        str(onnx_path),
        sess_options=opts,
        providers=["CPUExecutionProvider"],
    )


def predict_proba_onnx(
    session: ort.InferenceSession,
    features: np.ndarray | pd.DataFrame,
    *,
    input_name: Optional[str] = None,
) -> Tuple[np.ndarray, np.ndarray]:
    """Execute ONNX Runtime inference cleanly and extract `(labels_int64, fraud_probs_float64)`."""
    resolved_input = input_name or session.get_inputs()[0].name
    if isinstance(features, pd.DataFrame):
        x32 = np.ascontiguousarray(features.to_numpy(dtype=np.float32), dtype=np.float32)
    else:
        x32 = np.ascontiguousarray(features, dtype=np.float32)

    if x32.ndim == 1:
        x32 = x32.reshape(1, -1)

    outputs = session.run(None, {resolved_input: x32})
    labels = np.asarray(outputs[0], dtype=np.int64).ravel()

    # Handle both compact float32[N, 2] probability tensors AND ZipMap dict lists defensively
    raw_probs = outputs[1]
    if isinstance(raw_probs, list):
        fraud_probs = np.array([float(row[1]) for row in raw_probs], dtype=np.float64)
    else:
        prob_arr = np.asarray(raw_probs, dtype=np.float64)
        fraud_probs = prob_arr[:, 1] if prob_arr.ndim == 2 and prob_arr.shape[1] >= 2 else prob_arr.ravel()

    return labels, fraud_probs
```

1. **Fail-Fast Existence Check:** `load_onnx_session()` raises `FileNotFoundError` cleanly if `.onnx` is absent — verified by `test_day47_missing_onnx_artifact_fails_clearly`.
2. **Thread Tuning (`ORT_ENABLE_ALL`, `intra_op=1`):** Pre-compiles optimal CPU execution kernels once while eliminating multi-core thread wakeups on single-row calls.
3. **1D -> 2D Vector Safety:** `if x32.ndim == 1: x32 = x32.reshape(1, -1)` seamlessly accepts both single-transaction 1D vectors `(37,)` and batch frames `(N, 37)` cast to contiguous `np.float32`!

---

### 5.5 Parity Proof, Dual Latency Benchmark & End-to-End Orchestrator (`export_and_verify_day47_onnx`)

Inspect how `verify_xgb_vs_onnx_parity`, `benchmark_single_row_and_batch_latency`, and `export_and_verify_day47_onnx` enforce mathematical equivalence before returning a certified `ONNXExportReport`:

```python
# services/fraud-ml/app/onnx_export.py#L282-L315
def verify_xgb_vs_onnx_parity(
    xgb_model: XGBClassifier,
    ort_session: ort.InferenceSession,
    X_frame: pd.DataFrame,
    *,
    atol: float = 1e-5,
    threshold: float = 0.50,
    input_name: Optional[str] = None,
) -> ONNXParityMetrics:
    """Prove mathematical prediction equality across every holdout transaction."""
    xgb_probs = xgb_model.predict_proba(X_frame.astype(np.float64))[:, 1]
    _, ort_probs = predict_proba_onnx(ort_session, X_frame, input_name=input_name)

    abs_diffs = np.abs(ort_probs - xgb_probs)
    max_diff = float(np.max(abs_diffs))
    mean_diff = float(np.mean(abs_diffs))
    p99_diff = float(np.percentile(abs_diffs, 99))

    # Verify thresholded hard decisions (`>= threshold`) match cleanly as well
    xgb_labels = (xgb_probs >= threshold).astype(np.int64)
    ort_labels = (ort_probs >= threshold).astype(np.int64)
    mismatches = int(np.sum(xgb_labels != ort_labels))
    agreement = float(np.mean(xgb_labels == ort_labels))
```

Inside [`export_and_verify_day47_onnx`](../../../services/fraud-ml/app/onnx_export.py#L365-L470):
1. Reconstructs Day 46's exact `70/30` stratified holdout slice (`85,118` deduplicated Kaggle transactions, `random_state=46`).
2. Loads `models/xgb_fraud_baseline_v1.json` (or fits an isolated fast baseline in unit-test `tmp_path` sandboxes).
3. Compiles `.onnx`, stamps `novaris.schema_sha256`, validates via `onnx.checker.check_model`, writes `.onnx` + `.onnx.meta.json`.
4. **Reloads a brand-new `ort.InferenceSession` strictly from disk**, executes parity across all `85,118` rows (`assert parity.parity_passed`), and times `25` warmup runs + `250` ORT benchmark iterations!

---

### 5.6 CLI Runner & Stylized Report Renderer (`services/fraud-ml/app/cli_onnx.py`)

Running `python -m app.cli_onnx` inside [`services/fraud-ml/`](../../../services/fraud-ml/README.md) orchestrates the full Day 47 workflow (`write_onnx_artifacts`, `build_arg_parser`, `main`):
```python
# services/fraud-ml/app/cli_onnx.py#L120-L132
def write_onnx_artifacts(
    report: ONNXExportReport,
    out_dir: Path,
) -> tuple[Path, Path]:
    """Write structured Day 47 JSON parity metrics & styled Markdown audit report."""
    out_dir.mkdir(parents=True, exist_ok=True)
    json_path = out_dir / "day47_onnx_parity_metrics.json"
    md_path = out_dir / "day47_onnx_parity_report.md"

    json_path.write_text(json.dumps(report.to_dict(), indent=2) + "\n", encoding="utf-8")
    md_path.write_text(render_onnx_parity_markdown(report), encoding="utf-8")
    return json_path, md_path
```
Notice inside `render_onnx_parity_markdown(report)`: `diff_badge = f"{p.max_abs_diff_prob:.2e}".replace("-", "--")` doubles negative exponents cleanly (`3.58e--07`) so Shields.io renders `3.58e-07` intact without breaking badge query splitting!

---

### 5.7 Pytest Verification Harness (`tests/test_day47_onnx.py`) & Cross-Platform Scripts (`verify_day47_onnx.{ps1,sh}`)

[`services/fraud-ml/tests/test_day47_onnx.py`](../../../services/fraud-ml/tests/test_day47_onnx.py) verifies **5 automated test invariants** (including proving true XGBoost independence via explicit object deletion & garbage collection):

```python
# services/fraud-ml/tests/test_day47_onnx.py#L105-L128
def test_day47_standalone_ort_predicts_without_xgb_in_memory(tmp_path: Path) -> None:
    """Verify `.onnx` binary loads & scores cleanly even after deleting Python XGBoost model."""
    df = generate_synthetic_kaggle_sample(num_rows=1500, fraud_rate=0.008, seed=77)
    feat_df = engineer_tabular_features_batch(df, deduplicate=True)
    X = feat_df[list(KAGGLE_MODEL_FEATURE_ORDER)].astype(np.float64)
    y = feat_df[TARGET_COLUMN].to_numpy(dtype=np.int64)

    clf = XGBClassifier(n_estimators=25, max_depth=3, random_state=77, tree_method="hist")
    clf.fit(X, y)
    expected_probs = clf.predict_proba(X.iloc[:20])[:, 1]

    onnx_file = tmp_path / "standalone.onnx"
    save_onnx_artifact(convert_xgb_to_onnx_model(clf, feature_count=37), onnx_file)
    # Remove Python XGBoost object completely before instantiating ORT InferenceSession
    del clf
    gc.collect()

    sess = load_onnx_session(onnx_file, intra_op_threads=1)
    _, actual_probs = predict_proba_onnx(sess, X.iloc[:20])
    assert np.allclose(actual_probs, expected_probs, atol=1e-5)
```

*(Note: Every synthetic test reuses `generate_synthetic_kaggle_sample()` with `fraud_rate=0.008 < 0.01`, honoring Day 44 `eda.py#L337`'s strict `< 1%` fraud domain guard, while [`scripts/fraud_ml/verify_day47_onnx.ps1`](../../../scripts/fraud_ml/verify_day47_onnx.ps1) and [`verify_day47_onnx.sh`](../../../scripts/fraud_ml/verify_day47_onnx.sh) automate all 4 production verification stages cleanly!)*

---

### 5.8 Complete Verbatim End-to-End Orchestrator (`export_and_verify_day47_onnx`) & PowerShell Gate (`verify_day47_onnx.ps1`)

Below is the exact core orchestration block inside [`services/fraud-ml/app/onnx_export.py`](../../../services/fraud-ml/app/onnx_export.py#L395-L455) uniting Day 45 deduplicated ingestion, Day 46 exact stratified holdout split (`seed=46`), Protobuf export, disk reload verification, and timing instrumentation cleanly:

```python
# services/fraud-ml/app/onnx_export.py#L395-L455
    raw_df, source_label = load_fraud_dataset(
        csv_path=csv_path,
        synthetic_rows=synthetic_rows,
        seed=seed,
    )
    feat_df = engineer_tabular_features_batch(raw_df, deduplicate=True)
    feature_cols = list(KAGGLE_MODEL_FEATURE_ORDER)
    X = feat_df[feature_cols].astype(np.float64)
    y = feat_df[TARGET_COLUMN].to_numpy(dtype=np.int64)

    # Recreate exact Day 46 holdout partition (`test_size=0.30, stratify=y, seed=46`)
    X_train, X_test, y_train, _ = train_test_split(
        X, y, test_size=0.30, random_state=seed, stratify=y
    )

    if src_xgb_path.exists():
        xgb_model = load_xgb_baseline_model(src_xgb_path)
    else:
        xgb_model = XGBClassifier(
            n_estimators=50, max_depth=4, learning_rate=0.1,
            subsample=0.8, colsample_bytree=0.8, tree_method="hist",
            eval_metric="aucpr", random_state=seed,
        )
        xgb_model.fit(X_train, y_train)
        src_xgb_path.parent.mkdir(parents=True, exist_ok=True)
        xgb_model.get_booster().save_model(str(src_xgb_path))

    onnx_model = convert_xgb_to_onnx_model(
        xgb_model,
        feature_count=len(feature_cols),
        input_name=input_tensor_name,
        target_opset=target_opset,
        extra_metadata={"novaris.source_xgb": src_xgb_path.name},
    )
    onnx_bytes, onnx_sha256 = save_onnx_artifact(
        onnx_model, dst_onnx_path, sidecar_metadata=sidecar_meta,
    )

    # Reload strictly from disk inside isolated ONNX Runtime session (`outside Python XGBoost!`)
    ort_session = load_onnx_session(dst_onnx_path, intra_op_threads=1)
    parity = verify_xgb_vs_onnx_parity(
        xgb_model, ort_session, X_test, atol=parity_atol, input_name=input_tensor_name,
    )
    if not parity.parity_passed:
        raise AssertionError(f"ONNX parity check failed: max_abs_diff={parity.max_abs_diff_prob} > {parity_atol}")
```

And here is the exact 4-stage fail-fast production verification gate inside [`scripts/fraud_ml/verify_day47_onnx.ps1`](../../../scripts/fraud_ml/verify_day47_onnx.ps1#L32-L69):

```powershell
# scripts/fraud_ml/verify_day47_onnx.ps1#L32-L69
Push-Location $ServiceDir
try {
    & $PyCmd -m pytest tests/test_day43_app.py tests/test_day47_onnx.py
    if ($LASTEXITCODE -ne 0) { throw "pytest failed with exit code $LASTEXITCODE" }

    & $PyCmd -m app.cli_onnx
    if ($LASTEXITCODE -ne 0) { throw "cli_onnx exited with code $LASTEXITCODE" }

    if (-not (Test-Path $MetricsJson) -or -not (Test-Path $ReportMd) -or -not (Test-Path $OnnxModel)) {
        throw "Expected Day 47 artifacts missing under services/fraud-ml/reports/ or models/"
    }

    $metrics = Get-Content $MetricsJson -Raw | ConvertFrom-Json
    if (-not $metrics.parity.parity_passed) {
        throw "ONNX numerical parity gate FAILED (max_abs_diff=$($metrics.parity.max_abs_diff_prob))!"
    }
    Write-Host " STATUS: DAY_47_ONNX_EXPORT_VERIFIED ($($metrics.outcome_certified))" -ForegroundColor Green
} finally {
    Pop-Location
}
```

---

### 5.9 Verbatim Benchmarking Core (`benchmark_single_row_and_batch_latency`), CLI Entrypoint (`cli_onnx.py#L160-L213`) & Bash Verifier (`verify_day47_onnx.sh`)

Examine how [`benchmark_single_row_and_batch_latency`](../../../services/fraud-ml/app/onnx_export.py#L319-L362) isolates cold startup from hot single-transaction serving latency cleanly using monotonic `time.perf_counter_ns()`:

```python
# services/fraud-ml/app/onnx_export.py#L334-L360
    # Warm-up CPU instruction caches for fair single-transaction API simulation
    row_df = X64.iloc[[0]]
    row_32 = X32[[0]]
    for _ in range(warmup_runs):
        _ = xgb_model.predict_proba(row_df)
        _ = ort_session.run(None, {resolved_input: row_32})

    # Measure Python/pandas XGBoost single-row overhead across repeated requests
    xgb_runs = min(benchmark_runs, 50)
    xgb_times: List[float] = []
    for _ in range(xgb_runs):
        s = time.perf_counter_ns()
        _ = xgb_model.predict_proba(row_df)
        xgb_times.append((time.perf_counter_ns() - s) / 1_000_000.0)

    # Measure C++ ONNX Runtime single-row inference latency over raw `float32[1, 37]` slice
    ort_times: List[float] = []
    for _ in range(benchmark_runs):
        s = time.perf_counter_ns()
        _ = ort_session.run(None, {resolved_input: row_32})
        ort_times.append((time.perf_counter_ns() - s) / 1_000_000.0)
```

And inside [`services/fraud-ml/app/cli_onnx.py#L160-L213`](../../../services/fraud-ml/app/cli_onnx.py), CLI `main()` wires `Settings` Group F parameters (`onnx_target_opset`, `onnx_parity_atol`, `onnx_input_tensor_name`) straight into `export_and_verify_day47_onnx()`, emits both `day47_onnx_parity_metrics.json` & `day47_onnx_parity_report.md`, and prints the exact certification banner matched by both `.ps1` and `.sh` CI gates!

---

### 5.10 Complete Verbatim Styled Dashboard Renderer (`cli_onnx.py#L38-L118`) & Shields/Mermaid Construction

Inspect how [`render_onnx_parity_markdown`](../../../services/fraud-ml/app/cli_onnx.py#L38-L118) compiles `ONNXExportReport` telemetry dynamically into GitHub-ready SVG banners, Mermaid diagrams, and parity tables:

```python
# services/fraud-ml/app/cli_onnx.py#L38-L55
def render_onnx_parity_markdown(report: ONNXExportReport) -> str:
    """Render stylized NOVARIS Day 47 ONNX Export & Numerical Parity Report."""
    # Unpack nested parity & runtime benchmarks for clean table rendering
    p = report.parity
    lat = report.latency
    providers_joined = ", ".join(report.onnx_execution_providers)
    outputs_joined = ", ".join(report.output_names)
    gate_badge = "PASS" if p.parity_passed else "FAIL"
    # Double minus signs in scientific notation (`3.58e--07`) so Shields.io renders hyphens literally!
    diff_badge = f"{p.max_abs_diff_prob:.2e}".replace("-", "--")
```

Notice that subtle detail: Shields.io parses `<label>-<message>-<color>`, so passing literal `3.58e-07` breaks URL token parsing unless formatted cleanly as `3.58e--07`!

---

### 5.11 Complete Verbatim Pytest Suite Dissection (`services/fraud-ml/tests/test_day47_onnx.py#L40-L164`)

Walk through EVERY test function inside [`services/fraud-ml/tests/test_day47_onnx.py`](../../../services/fraud-ml/tests/test_day47_onnx.py) so beginners understand how each production failure mode is unit-tested cleanly under `tmp_path`:

```python
# services/fraud-ml/tests/test_day47_onnx.py#L41-L103
def test_day47_onnx_export_reloads_and_matches_xgb_within_1e_5(tmp_path: Path) -> None:
    """Verify full Day 47 export pipeline validates `.onnx`, reloads & satisfies <= 1e-5 parity."""
    sample_df = generate_synthetic_kaggle_sample(num_rows=4500, fraud_rate=0.008, seed=47)
    csv_path = tmp_path / "synthetic_creditcard.csv"
    sample_df.to_csv(csv_path, index=False)

    report = export_and_verify_day47_onnx(
        xgb_model_path=tmp_path / "models" / "xgb_test.json",
        onnx_out_path=tmp_path / "models" / "xgb_test.onnx",
        csv_path=csv_path,
        seed=47, target_opset=15, parity_atol=1e-5, warmup_runs=5, benchmark_runs=20,
    )
    assert report.day == 47
    assert report.parity.parity_passed is True
    assert report.parity.max_abs_diff_prob <= 1e-5
    assert report.parity.label_mismatches == 0
    onnx.checker.check_model(onnx.load(str(tmp_path / "models" / "xgb_test.onnx")))


def test_day47_converter_does_not_mutate_xgb_names_and_supports_1d_vectors(tmp_path: Path) -> None:
    """Confirm converter keeps original booster feature names intact & scores 1D/2D buffers cleanly."""
    # ... fits XGBClassifier with string names (`Time..is_night_window`), exports `.onnx`,
    # asserts `clf.get_booster().feature_names` was NEVER mutated, and verifies 1D `(37,)` matches 2D `(5, 37)`!
```

1. **Test 1 (`full pipeline parity`):** Proves `.onnx` + `.onnx.meta.json` creation, `onnx.checker`, `<= 1e-5` drift, and `0` label mismatches.
2. **Test 2 (`non-mutation & 1D vector safety`):** Protects Day 51 TreeSHAP's column names and single-transaction API array reshaping.
3. **Test 3 (`standalone C++ runtime`):** Explicitly deletes Python `XGBClassifier` before scoring strictly via `onnxruntime`.
4. **Test 4 (`artifacts & SVG report`):** Asserts top/bottom banners and certified JSON output.
5. **Test 5 (`fail-fast FileNotFoundError`):** Confirms missing binaries crash cleanly on startup.

---

### 5.12 Practical End-to-End Bash Gate (`verify_day47_onnx.sh`) & Notebook Execution Flow (`day47_onnx_export_parity.ipynb`)

Below is the exact Linux/macOS/WSL2 CI gate inside [`scripts/fraud_ml/verify_day47_onnx.sh`](../../../scripts/fraud_ml/verify_day47_onnx.sh#L17-L55):

```bash
#!/usr/bin/env bash
set -euo pipefail
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "${SCRIPT_DIR}/../.." && pwd)"
SERVICE_DIR="${REPO_ROOT}/services/fraud-ml"
PY_CMD="${SERVICE_DIR}/.venv/bin/python"
[[ -x "${PY_CMD}" ]] || PY_CMD="python3"

cd "${SERVICE_DIR}"
"${PY_CMD}" -m pytest tests/test_day43_app.py tests/test_day47_onnx.py
"${PY_CMD}" -m app.cli_onnx
test -f "${SERVICE_DIR}/models/xgb_fraud_baseline_v1.onnx"
test -f "${SERVICE_DIR}/models/xgb_fraud_baseline_v1.onnx.meta.json"
test -f "${SERVICE_DIR}/reports/day47_onnx_parity_metrics.json"
test -f "${SERVICE_DIR}/reports/day47_onnx_parity_report.md"
echo " STATUS: DAY_47_ONNX_EXPORT_VERIFIED (ONNX model loads and predicts correctly.)"
```

---

### 5.13 Complete Verbatim Dissection of `app/config.py#L192-L230` (Group F Bounds & `SettingsConfigDict`)

Beyond Group F's four ONNX fields, examine how [`services/fraud-ml/app/config.py#L192-L230`](../../../services/fraud-ml/app/config.py#L192-L230) locks runtime configuration against malformed environment variables using **Pydantic v2** `SettingsConfigDict`:

```python
# services/fraud-ml/app/config.py#L192-L230
    # Group F: Deterministic `.onnx` Export & Numerical Parity Settings (`Day 47`)
    onnx_model_path: str = Field(
        default="models/xgb_fraud_baseline_v1.onnx",
        description="Relative path to compiled Day 47 `.onnx` fraud model artifact.",
    )
    onnx_target_opset: int = Field(
        default=15, ge=12, le=21,
        description="Target ONNX standard opset passed to `onnxmltools.convert_xgboost`.",
    )
    onnx_parity_atol: float = Field(
        default=1e-5, gt=0.0, le=1e-2,
        description="Maximum absolute fraud probability drift permitted vs original XGBoost.",
    )
    onnx_input_tensor_name: str = Field(
        default="float_input", min_length=1,
        description="Canonical ONNX input tensor binding matching `(None, 37)` float32 rows.",
    )

    model_config = SettingsConfigDict(
        env_prefix="NOVARIS_FRAUD_ML_",
        env_file=".env",
        env_file_encoding="utf-8",
        extra="ignore",
        frozen=True,
    )
```

1. **`ge=12, le=21` on `onnx_target_opset`:** Rejects obsolete pre-12 opsets or unvalidated future opsets cleanly at startup with a descriptive `ValidationError`.
2. **`gt=0.0, le=1e-2` on `onnx_parity_atol`:** Prevents anyone from accidentally setting `NOVARIS_FRAUD_ML_ONNX_PARITY_ATOL=0.5` and silently passing broken conversions!
3. **`frozen=True` + `env_prefix="NOVARIS_FRAUD_ML_"`:** Allows clean Kubernetes ConfigMap overrides (`NOVARIS_FRAUD_ML_ONNX_MODEL_PATH=...`) while forbidding mid-request Python attribute mutation!

---

### 5.14 Complete Verbatim Dissection of Immutable Telemetry Dataclasses (`app/onnx_export.py#L72-L140`)

Examine every typed field inside [`services/fraud-ml/app/onnx_export.py#L72-L140`](../../../services/fraud-ml/app/onnx_export.py#L72-L140) defining the machine-readable schema persisted inside `day47_onnx_parity_metrics.json`:

```python
# services/fraud-ml/app/onnx_export.py#L72-L140
@dataclass(frozen=True)
class ONNXParityMetrics:
    """Numerical equality proof comparing compiled C++ ONNX Runtime vs original XGBoost."""
    sample_count: int
    max_abs_diff_prob: float
    mean_abs_diff_prob: float
    p99_abs_diff_prob: float
    label_agreement_rate: float
    label_mismatches: int
    parity_tolerance: float
    parity_passed: bool

    def to_dict(self) -> Dict[str, Any]:
        return asdict(self)


@dataclass(frozen=True)
class ONNXBenchmarkLatency:
    """Side-by-side latency comparison motivating Day 48 ONNX FastAPI deployment."""
    warmup_runs: int
    benchmark_runs: int
    batch_rows: int
    xgb_batch_infer_ms: float
    onnx_batch_infer_ms: float
    xgb_single_row_df_mean_ms: float
    onnx_single_row_mean_ms: float
    onnx_single_row_p50_ms: float
    onnx_single_row_p95_ms: float
    onnx_single_row_p99_ms: float
    single_row_speedup_x: float

    def to_dict(self) -> Dict[str, Any]:
        return asdict(self)


@dataclass(frozen=True)
class ONNXExportReport:
    """Complete reproducible record of Day 47 `.onnx` serialization, validation & parity."""
    day: int
    generated_at_utc: str
    dataset_source: str
    feature_store_version: str
    schema_sha256: str
    feature_count: int
    source_xgb_model_path: str
    source_xgb_bytes: int
    onnx_model_path: str
    onnx_model_sha256: str
    onnx_model_bytes: int
    compression_ratio_vs_json: float
    opset_version: int
    ml_opset_version: int
    ir_version: int
    graph_nodes_count: int
    input_tensor_name: str
    input_tensor_shape: str
    output_names: List[str]
    onnx_execution_providers: List[str]
    parity: ONNXParityMetrics
    latency: ONNXBenchmarkLatency
    outcome_certified: str

    def to_dict(self) -> Dict[str, Any]:
        """Serialize nested dataclasses cleanly into JSON primitives."""
        return asdict(self)
```

Notice why **`@dataclass(frozen=True)` + nested `dataclasses.asdict()`** is a clean systems design: once `verify_xgb_vs_onnx_parity()` and `benchmark_single_row_and_batch_latency()` return their immutable reports, no downstream CLI formatter can mutate `max_abs_diff_prob` or `parity_passed` before JSON serialization!

---

### 5.15 Line-by-Line Execution Trace: `convert_xgb_to_onnx_model()` Validation (`#L166-L206`) & Batch Timer Core (`#L337-L361`)

Look closely at two critical guardrails inside [`services/fraud-ml/app/onnx_export.py`](../../../services/fraud-ml/app/onnx_export.py#L166-L361):

```python
# 1. Fail-fast metadata stamping & Protobuf linter inside convert_xgb_to_onnx_model (#L175-L205)
    if feature_count < 1:
        raise ValueError(f"feature_count must be >= 1, got {feature_count}")

    cloned_model = _clone_booster_with_onnx_feature_names(model, num_features=feature_count)
    initial_types = [(input_name, FloatTensorType([None, int(feature_count)]))]
    onnx_model = onnxmltools.convert_xgboost(
        cloned_model, initial_types=initial_types, target_opset=int(target_opset),
    )
    props = {
        "novaris.day": "47",
        "novaris.feature_store_version": FEATURE_STORE_VERSION,
        "novaris.schema_sha256": schema_fingerprint(),
        "novaris.feature_count": str(feature_count),
    }
    if extra_metadata:
        props.update({str(k): str(v) for k, v in extra_metadata.items()})
    onnx_helper.set_model_props(onnx_model, props)
    onnx.checker.check_model(onnx_model)
    return onnx_model

# 2. Vectorized 85k Batch Timing Header + Division-by-Zero Guard (#L347-L388)
    resolved_input = input_name or ort_session.get_inputs()[0].name
    X64 = X_frame.astype(np.float64)
    X32 = np.ascontiguousarray(X_frame.to_numpy(dtype=np.float32), dtype=np.float32)

    t0 = time.perf_counter_ns()
    _ = xgb_model.predict_proba(X64)[:, 1]
    xgb_batch_ms = (time.perf_counter_ns() - t0) / 1_000_000.0

    t1 = time.perf_counter_ns()
    _ = ort_session.run(None, {resolved_input: X32})
    onnx_batch_ms = (time.perf_counter_ns() - t1) / 1_000_000.0
    ...
    speedup = xgb_mean / max(ort_mean, 1e-6)
```

* **`onnx_helper.set_model_props` BEFORE `onnx.checker.check_model`:** Ensures even our custom governance tags (`novaris.schema_sha256`) pass official Protobuf type validation before touching disk!
* **`max(ort_mean, 1e-6)`:** Prevents `ZeroDivisionError` on ultra-fast synthetic CI unit tests (`5–20` trees) where single-row C++ execution completes faster than coarse virtual-machine clock resolution!

---

### 5.16 Complete Verbatim CLI Parser, Entrypoint & Residual Tests (`cli_onnx.py#L143-L219` & `test_day47_onnx.py#L136-L164`)

Walk through the complete CLI option binder and terminal certification summary inside [`services/fraud-ml/app/cli_onnx.py#L143-L219`](../../../services/fraud-ml/app/cli_onnx.py#L143-L219):

```python
# services/fraud-ml/app/cli_onnx.py#L143-L219
def build_arg_parser() -> argparse.ArgumentParser:
    """Configure CLI arguments for isolated experiments or full production ONNX compilation."""
    parser = argparse.ArgumentParser(
        description="NOVARIS Day 47 XGBoost-to-ONNX Export & Numerical Parity Verifier"
    )
    parser.add_argument("--csv", type=str, default=None, help="Explicit path to Kaggle creditcard.csv.")
    parser.add_argument("--rows", type=int, default=12_000, help="Offline synthetic row count fallback.")
    parser.add_argument("--seed", type=int, default=46, help="Split seed matching Day 46 holdout partition.")
    parser.add_argument("--xgb-in", type=str, default=str(_service_root() / "models" / "xgb_fraud_baseline_v1.json"))
    parser.add_argument("--onnx-out", type=str, default=str(_service_root() / "models" / "xgb_fraud_baseline_v1.onnx"))
    parser.add_argument("--out-dir", type=str, default=str(_service_root() / "reports"))
    parser.add_argument("--json", action="store_true", help="Print structured JSON output to stdout.")
    return parser


def main(argv: Optional[List[str]] = None) -> int:
    """Execute Day 47 `.onnx` compilation, C++ reload parity proof & artifact export."""
    args = build_arg_parser().parse_args(argv)
    settings = get_settings()

    report = export_and_verify_day47_onnx(
        xgb_model_path=Path(args.xgb_in),
        onnx_out_path=Path(args.onnx_out),
        csv_path=args.csv,
        synthetic_rows=args.rows,
        seed=args.seed,
        target_opset=settings.onnx_target_opset,
        parity_atol=settings.onnx_parity_atol,
        input_tensor_name=settings.onnx_input_tensor_name,
    )
    json_path, md_path = write_onnx_artifacts(report, Path(args.out_dir))

    if args.json:
        print(json.dumps(report.to_dict(), indent=2))
        return 0
    ...
    print(f"Outcome Gate     : {report.outcome_certified}")
    return 0
```

And complete the remaining two automated regression guards inside [`services/fraud-ml/tests/test_day47_onnx.py#L136-L164`](../../../services/fraud-ml/tests/test_day47_onnx.py#L136-L164):

```python
# services/fraud-ml/tests/test_day47_onnx.py#L136-L164
def test_day47_artifacts_export_creates_styled_report_and_json(tmp_path: Path) -> None:
    """Confirm Day 47 CLI artifact writer emits parity JSON and SVG-styled Markdown report."""
    sample_df = generate_synthetic_kaggle_sample(num_rows=2000, fraud_rate=0.008, seed=47)
    csv_path = tmp_path / "credit.csv"
    sample_df.to_csv(csv_path, index=False)

    report = export_and_verify_day47_onnx(
        xgb_model_path=tmp_path / "models" / "src.json",
        onnx_out_path=tmp_path / "models" / "dst.onnx",
        csv_path=csv_path, seed=47, warmup_runs=2, benchmark_runs=10,
    )
    json_path, md_path = write_onnx_artifacts(report, tmp_path / "reports")
    assert json_path.exists() and md_path.exists()
    parsed = json.loads(json_path.read_text(encoding="utf-8"))
    assert parsed["outcome_certified"] == "ONNX model loads and predicts correctly."
    md_text = md_path.read_text(encoding="utf-8")
    assert "banner.svg" in md_text and "footer.svg" in md_text


def test_day47_missing_onnx_artifact_fails_clearly(tmp_path: Path) -> None:
    """Ensure attempting to load a missing `.onnx` graph raises FileNotFoundError explicitly."""
    with pytest.raises(FileNotFoundError):
        load_onnx_session(tmp_path / "nonexistent_fraud_model.onnx")
```

---

## 6. Empirical Benchmark Findings Across All `85,118` Real Kaggle Holdout Payments

Captured verbatim from [`day47_onnx_parity_metrics.json`](../../../services/fraud-ml/reports/day47_onnx_parity_metrics.json):
* **Holistic Holdout Sample Verified:** **`85,118` deduplicated transactions** (`142` genuine frauds, `84,976` legitimate swipes).
* **Parity Accuracy:**
  * `Max Abs Diff`: **`3.576278687e-07`** (`<= 1.0e-5` gate passed!)
  * `Mean Abs Diff`: **`3.056786406e-08`**
  * `P99 Abs Diff`: **`7.28177838e-08`**
  * `Label Agreement Rate`: **`1.0` (`100.0000%`, `0` mismatches!)**
* **Footprint Reduction:** `259,998 bytes` (XGB JSON) -> **`115,993 bytes`** (ONNX binary, **`2.24x` smaller**).
* **Binary Integrity SHA-256:** `fde725299700db6f60908c154bbe757765b1c85a18f55c185c68e0a1e80cbb6a`.

---

### 6.2 Real-Time Percentile Distribution (`P50 = 0.0503ms`, `P95 = 0.1101ms`, `P99 = 0.2283ms`) vs `< 12ms` SLA Budget

Compare single-transaction runtime percentiles over `250` timed C++ `onnxruntime` requests (after `25` cache warmup runs):

| Latency Metric (`Single Transaction Scoring`) | Python `XGBClassifier` | C++ `onnxruntime` (`.onnx`) | Remaining Budget Inside `< 12.0 ms` SLA |
| :--- | :---: | :---: | :---: |
| **Mean Latency** | `32.5509 ms` *(FAIL — `2.7x` over budget)* | **`0.0537 ms`** (`53.7 µs`) | **`11.946 ms` (`99.55%` Headroom!)** |
| **Median (`P50`)** | — | **`0.0503 ms`** (`50.3 µs`) | **`11.950 ms` (`99.58%` Headroom!)** |
| **`P95` Latency** | — | **`0.1101 ms`** (`110.1 µs`) | **`11.890 ms` (`99.08%` Headroom!)** |
| **`P99` Tail Latency** | — | **`0.2283 ms`** (`228.3 µs`) | **`11.772 ms` (`98.10%` Headroom!)** |

Look at what **`P99 = 0.2283 ms`** proves ahead of **Day 48 (`FastAPI ONNX Serving < 12ms`)**:
Pure C++ ML inference consumes **under `2%`** of our entire `12 ms` service budget — leaving **over `11.7 ms`** safely available for HTTP JSON serialization, Pydantic validation, and logging telemetry!

---

### 6.3 Positional Tensor Alignment Verification (`f0..f36` -> `KAGGLE_MODEL_FEATURE_ORDER`)

Why is strict column ordering checked by BOTH `.meta.json` and `schema_sha256` (`e4daf486...`)? Because ONNX's input tensor `float_input` is an unnamed positional matrix `[batch, 37]`, NOT a named dictionary! Every index `k` MUST align monotonically across Day 45 -> Day 46 -> Day 47 -> Day 48:

| Positional Tensor Index (`ONNX Slot`) | Canonical Feature Name (`KAGGLE_MODEL_FEATURE_ORDER`) | Category / Source | Observed Role Inside `TreeEnsembleClassifier` |
| :---: | :--- | :---: | :--- |
| **`f0`** | `Time` | Raw Kaggle Clock (`seconds`) | Diurnal elapsed time reference |
| **`f1 .. f28`** | `V1 .. V28` | Raw PCA Axes (`orthogonal`) | **`#1` Split (`f14`=`V14`), `#2` (`f7`), `#3` (`f10`), `#4` (`f12`), `#5` (`f17`), `#6` (`f4`)** |
| **`f29`** | `Amount` | Raw Euros (`0.0..25,691.16`) | Unscaled transaction size splits |
| **`f30`** | `amount_log1p` | Day 45 Log-Compression ($\ln(1+x)$) | Smoothed spend magnitude bucket |
| **`f31`** | `is_zero_amount` | Day 45 Binary Card Check (`== 0`) | Flags `$0.00` verification probes |
| **`f32`** | `is_micro_probe_le_10` | Day 45 Binary Micro-Probe (`<= 10`) | Flags `<= $10` card-testing scripts |
| **`f33`** | `amount_to_day44_median_ratio` | Day 45 Spend Ratio ($x / 22.00$) | **`#7` Global XGBoost Gain Split (`5.8201`)** |
| **`f34, f35`** | `hour_sin, hour_cos` | Day 45 Cyclical Midnight Projection | Seamless `23:59 <-> 00:01` clock geometry |
| **`f36`** | `is_night_window` | Day 45 Nocturnal Window (`23:00–05:59`) | Highlights `3x` elevated night fraud risk |

---

### 6.4 Verbatim `xgb_fraud_baseline_v1.onnx.meta.json` Startup Seal & Zero-Drift Guard

Captured verbatim from [`services/fraud-ml/models/xgb_fraud_baseline_v1.onnx.meta.json`](../../../services/fraud-ml/models/xgb_fraud_baseline_v1.onnx.meta.json) — providing every immutable startup check needed by Day 48's FastAPI `_lifespan` loader:

```json
{
  "day": 47,
  "feature_store_version": "feast-novaris-v1.0",
  "schema_sha256": "e4daf4861c024f1d18d01f71cce5209ea3d4234a8e32b4677dccb9e3b3c7dd3c",
  "feature_names": [
    "Time", "V1", "V2", "V3", "V4", "V5", "V6", "V7", "V8", "V9", "V10",
    "V11", "V12", "V13", "V14", "V15", "V16", "V17", "V18", "V19", "V20",
    "V21", "V22", "V23", "V24", "V25", "V26", "V27", "V28", "Amount",
    "amount_log1p", "is_zero_amount", "is_micro_probe_le_10",
    "amount_to_day44_median_ratio", "hour_sin", "hour_cos", "is_night_window"
  ],
  "input_tensor_name": "float_input",
  "input_shape": ["batch", 37],
  "target_opset": 15,
  "parity_tolerance": 1e-05,
  "source_xgb_model": "xgb_fraud_baseline_v1.json",
  "onnx_model_sha256": "fde725299700db6f60908c154bbe757765b1c85a18f55c185c68e0a1e80cbb6a",
  "onnx_model_bytes": 115993
}
```

---

### 6.5 Exact Protobuf Byte-Budget & Euler Binary-Tree Identity Proof (`1,802 + 100 = 1,902` Leaves)

Inspecting the live compiled [`models/xgb_fraud_baseline_v1.onnx`](../../../services/fraud-ml/models/xgb_fraud_baseline_v1.onnx) Protobuf buffer directly confirms both tree graph completeness and binary layout overhead:

| Measured Graph Component | Live Observed Value (`xgb_fraud_baseline_v1.onnx`) | Mathematical / Systems Verification |
| :--- | :---: | :--- |
| **Total Trees (`nodes_treeids` unique)** | **`100`** (`min=19`, `max=53`, `mean=37.04` nodes/tree) | Matches Day 46's exact `n_estimators=100` hyperparameter! |
| **Euler Binary-Tree Identity ($B + T = L$)** | **`1,802` branch nodes + `100` trees = `1,902` leaf nodes** | Proves zero truncated splits or dangling branches during export! |
| **Total Graph Nodes (`total_nodes`)** | **`3,704`** (`1,802` internal + `1,902` leaves) | Matches Day 46's exact JSON booster topology node-for-node! |
| **Compiled `base_values[0]` & Leaf Range** | **`-1.993334`**, leaves in **`[-0.121787, +0.715401]`** | $\sigma(-1.993334) = 0.119905$ (exact Day 46 prior margin!) |
| **Serialized `.ByteSize()` Budget** | **`115,579 B` node + `117 B` graph + `297 B` header = `115,993 B`** | `99.64%` pure tree weights (`0.36%` metadata & tensor descriptors!) |

---

### 6.6 Production SLA Headroom & Single-Worker Concurrency Envelope (`0.2283 ms` P99 vs `< 12.0 ms` Budget)

Look at what **`0.0537 ms` mean / `0.2283 ms` P99** ONNX scoring gives NOVARIS before Day 48 HTTP wiring begins:
* **SLA Headroom Remaining:** Out of NOVARIS's **`12.0 ms`** end-to-end `/v1/score` fraud inference budget, C++ ONNX Runtime consumes only **`0.45%` at mean (`0.0537 / 12.0`)** and **`1.90%` at P99 (`0.2283 / 12.0`)**, reserving **over `11.77 ms` (`98.1%`)** cleanly for JSON parsing, Pydantic validation, Redis Feast lookup, and network serialization!
* **Single-Core Theoretical Throughput Ceiling:** Inside a single `intra_op_num_threads=1` FastAPI worker, pure ONNX evaluation runs at $1000 / 0.0537 \approx 18,622$ **scores/sec/worker** in CPU C++ (`> 5x` NOVARIS's `3,500 TPS` Phase 2 Go gateway ceiling)!

---

## 7. Executed Companion Jupyter Notebook (`day47_onnx_export_parity.ipynb`) & Model Registry Update (`models/`)

Inspect every step interactively inside **[`services/fraud-ml/notebooks/day47_onnx_export_parity.ipynb`](../../../services/fraud-ml/notebooks/day47_onnx_export_parity.ipynb)** (`9` cells / `4` live-executed Python code cells with simple line-by-line `#` beginner comments), verifying standalone C++ `onnxruntime` parity across all `85,118` holdout rows (`3.576e-7` max diff, `0` label flips, and live `0.0330 ms` ORT mean vs `17.7412 ms` Python XGBoost inside the interactive kernel!).

Meanwhile [`services/fraud-ml/models/`](../../../services/fraud-ml/models/README.md) now stores BOTH:
* [`xgb_fraud_baseline_v1.json`](../../../services/fraud-ml/models/xgb_fraud_baseline_v1.json) + `.meta.json` (Day 46 Python tree source & Day 51 TreeSHAP weights)
* [`xgb_fraud_baseline_v1.onnx`](../../../services/fraud-ml/models/xgb_fraud_baseline_v1.onnx) + `.onnx.meta.json` (Day 47 compiled production C++ inference graph)

---

### 7.2 Complete 9-Cell Walkthrough of `day47_onnx_export_parity.ipynb` (`nbformat 4.5`)

| Cell Index | Cell Type | Execution | Purpose Inside [`day47_onnx_export_parity.ipynb`](../../../services/fraud-ml/notebooks/day47_onnx_export_parity.ipynb) |
| :---: | :---: | :---: | :--- |
| **Cell `0`** | `Markdown` | — | Title banner & Day 47 `TreeEnsembleClassifier` parity objective |
| **Cell `1`** | `Code` | `[1]` | Imports `onnx 1.23.2`, `onnxruntime 1.23.2`, Day 45 schema helpers & Day 47 converter functions (`line-by-line # commented`) |
| **Cell `2`** | `Markdown` | — | Step 1: Load Kaggle dataset & recreate exact `85,118` holdout slice (`seed=46`) |
| **Cell `3`** | `Code` | `[2]` | Deduplicates `creditcard.csv`, slices `X_test (85,118, 37)` & reloads Day 46 JSON booster (`100` trees) |
| **Cell `4`** | `Markdown` | — | Step 2: Inspect Protobuf `.onnx` graph (`IR v8`, tensor signatures) |
| **Cell `5`** | `Code` | `[3]` | Converts non-mutating clone, runs `onnx.checker.check_model`, loads `load_onnx_session(intra_op=1)` & prints `[label, probabilities]` shapes |
| **Cell `6`** | `Markdown` | — | Step 3: Verify `<= 1e-5` drift & measure live 1-row ORT speedup |
| **Cell `7`** | `Code` | `[4]` | Audits all `85,118` rows (`max_diff=3.576e-7`, `0` flips) & compares `17.7412ms` XGBoost vs `0.0330ms` ORT (`537.6x`) |
| **Cell `8`** | `Markdown` | — | Step 4 takeaways preparing cleanly for **Day 48 FastAPI `< 12ms` live serving** |

---

## 8. Architectural Trade-Off Analysis ("`onnxmltools` Compiled Graph + `intra_op=1` C++ ORT vs Native Python XGBoost vs TorchScript")

| Serving Serialization Choice | Single-Row Speed | Footprint & Portability | Non-Python Deployment | Decision |
| :--- | :---: | :---: | :---: | :--- |
| **1. Pickle + Python `XGBClassifier` (`n_jobs=4`)** | ❌ `32.55 ms` (Breaks `<12ms` SLA!) | Large image + `CWE-502` risk | ❌ Python-locked | Rejected |
| **2. Python `xgb.Booster.inplace_predict()`** | Faster than DataFrame yet still XGB-tied | Still requires `xgboost` runtime binary | ❌ Coupled to `libxgboost` | Deferred |
| **3. `.onnx` (`onnxmltools`, opset `15`) + C++ ORT (`intra_op=1`)** | ✅ **`0.0537 ms` mean / `0.228 ms P99`** | ✅ **`115 KB` Protobuf (`2.24x` smaller)** | ✅ **True cross-language C++/Go/Rust binary!** | **SELECTED** |

---

## 9. Hands-On Beginner Laboratories (`Labs A–E`): Protobuf Metadata, Standalone Zero-XGBoost Probes & Latency Benchmarks

Run inside `C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml`:

* **Lab A (`Compile Full Real .onnx & Parity Audit`):** `.\.venv\Scripts\python.exe -m app.cli_onnx`
* **Lab B (`Verify Standalone C++ Inference Without Importing XGBoost At All!`):**
  ```powershell
  .\.venv\Scripts\python.exe -c "import numpy as np, onnxruntime as ort; s=ort.InferenceSession('models/xgb_fraud_baseline_v1.onnx', providers=['CPUExecutionProvider']); lbl, prob = s.run(None, {'float_input': np.zeros((1, 37), dtype=np.float32)}); print('Standalone ORT prediction (no xgboost imported!):', int(lbl[0]), round(float(prob[0, 1]), 6))"
  ```
* **Lab C (`Inspect Embedded Protobuf Governance Properties Inside .onnx`):**
  ```powershell
  .\.venv\Scripts\python.exe -c "import onnx; m=onnx.load('models/xgb_fraud_baseline_v1.onnx'); print({p.key: p.value for p in m.metadata_props})"
  ```
* **Lab D (`Inspect Compiled ONNX Parity JSON Telemetry`):**
  `(Get-Content .\reports\day47_onnx_parity_metrics.json -Raw | ConvertFrom-Json).parity`
* **Lab E (`Run Day 47 Pytest Suite`):**
  `.\.venv\Scripts\python.exe -m pytest tests/test_day47_onnx.py -v`

---

### 9.2 Live Binary Inspection Cookbook: Inspecting `TreeEnsembleClassifier` Attributes & Multi-Cutoff Consistency

Run these quick interactive probes inside `services/fraud-ml` to verify ONNX internal node attributes and multi-threshold parity across `0.20 / 0.50 / 0.70 / 0.90`:

```powershell
# 1. Inspect TreeEnsembleClassifier internal attribute count, domain, and post_transform inside .onnx!
.\.venv\Scripts\python.exe -c "import onnx; m=onnx.load('models/xgb_fraud_baseline_v1.onnx'); n=m.graph.node[0]; print('Op:', n.op_type, 'Domain:', n.domain, 'Attrs:', [a.name for a in n.attribute][:10]); pt=[a.s.decode() for a in n.attribute if a.name=='post_transform']; print('post_transform:', pt)"

# 2. Check agreement at ALL FOUR ADR-0011 thresholds (0.20, 0.50, 0.70, 0.90) on synthetic sample
@'
import numpy as np, pandas as pd
from pathlib import Path
from app.features import KAGGLE_MODEL_FEATURE_ORDER, engineer_tabular_features_batch
from app.train_baseline import load_xgb_baseline_model
from app.onnx_export import load_onnx_session, predict_proba_onnx

df = engineer_tabular_features_batch(pd.read_csv('data/creditcard.csv', nrows=2000), deduplicate=True)
X = df[list(KAGGLE_MODEL_FEATURE_ORDER)].astype(np.float64)
p_x = load_xgb_baseline_model(Path('models/xgb_fraud_baseline_v1.json')).predict_proba(X)[:, 1]
_, p_o = predict_proba_onnx(load_onnx_session(Path('models/xgb_fraud_baseline_v1.onnx')), X)
for thr in [0.20, 0.50, 0.70, 0.90]:
    flips = int(np.sum((p_x >= thr) != (p_o >= thr)))
    print(f"thr={thr:.2f} -> flips={flips}, max_diff={np.max(np.abs(p_x - p_o)):.3e}")
'@ | .\.venv\Scripts\python.exe -
```

---

### 9.3 Extended Protobuf Byte-Anatomy & Euler Tree Invariant Verification Lab

Run this beginner verification probe inside `services/fraud-ml` to verify the exact **`1,802` branches + `100` trees = `1,902` leaves** Euler identity and exact `node/graph/model.ByteSize()` hierarchy directly from disk:

```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"
@'
import onnx, numpy as np
m = onnx.load("models/xgb_fraud_baseline_v1.onnx")
n = m.graph.node[0]
attrs = {a.name: a for a in n.attribute}
modes = [s.decode() for s in attrs["nodes_modes"].strings]
trees = set(attrs["nodes_treeids"].ints)
leaves = sum(1 for x in modes if x == "LEAF")
branches = len(modes) - leaves
assert branches + len(trees) == leaves, "Euler tree invariant failed!"
print(f"Trees={len(trees)} Branches={branches} Leaves={leaves} Total={len(modes)}")
print(f"ByteSizes: node={n.ByteSize()}B graph={m.graph.ByteSize()}B model={m.ByteSize()}B")
print(f"LeafWeightRange=[{min(attrs['class_weights'].floats):.6f}, {max(attrs['class_weights'].floats):.6f}]")
'@ | .\.venv\Scripts\python.exe -
```

---

## 10. Common Production ONNX Export Traps (`Symptom -> Root Cause -> Exact Fix`)

| Symptom | Hidden Root Cause | Exact NOVARIS Solution (`Day 47`) |
| :--- | :--- | :--- |
| **`TypeError: '>' not supported between 'dict' and 'int'`** | Passing `target_opset={"": 15}` into `onnxmltools 1.16.0` | Pass integer `target_opset=15` directly |
| **`Feature names must be f0..fN` crash** | Calling `convert_xgboost` directly on DataFrame-trained XGBoost with string names (`V14`) | Use non-mutating `_clone_booster_with_onnx_feature_names()` |
| **`TreeSHAP` loses column names after export** | Mutating original booster `feature_names` in place to `f0..f36` | Clone in memory via `save_raw("json")` cleanly before renaming |
| **ONNX batch runs fast yet 1-row spikes >1ms** | Default OpenMP thread pool (`n_jobs` threads) synchronizes on every single transaction | Pin `intra_op_num_threads=1` inside `ort.SessionOptions()` |
| **`Invalid argument: Unexpected input data type float64`** | Feeding default NumPy `float64` arrays directly into `tensor(float)` input | Convert strictly via `np.ascontiguousarray(..., dtype=np.float32)` |

---

### 10.2 Beginner ONNX & Inference Session Cheat Sheet

| Concept / Parameter | NOVARIS Value | Why It Matters |
| :--- | :---: | :--- |
| **`input_tensor_name`** | `"float_input"` | Canonical input binding in `[None, 37]` signature |
| **`target_opset`** | `15` (`ai.onnx.ml=1`) | Stable universal standard across Windows/Linux/Docker |
| **`parity_atol`** | `1e-5` | Ensures zero threshold decision boundary flips |
| **`intra_op_num_threads`** | `1` | Eliminates lock overhead on sub-millisecond 1-row scoring |
| **`graph_optimization_level`** | `ORT_ENABLE_ALL` | Fuses & optimizes tree graph nodes automatically on load |

---

## 11. Senior MLOps & Systems Engineering Interview Prep (`25` Deep Q&As)

1. **Q: Why export XGBoost to `.onnx` when `xgboost` already has a C++ core?**
   *A:* Python `XGBClassifier` requires `xgboost`, `pandas`/`DMatrix` wrappers, and multi-thread synchronization (`32.55 ms` single-row mean locally!). An `.onnx` Protobuf graph (`115 KB`) executes cleanly in standalone `onnxruntime` (`0.0537 ms`, `605.9x` faster) — completely runnable outside Python training libraries, including C++ or Go services!
2. **Q: How does `max_abs_diff = 3.576e-07` happen if the trees are identical?**
   *A:* `FloatTensorType` stores cutoffs, inputs, and leaf sums in `float32` (`~7.2` decimal digits, `ULP ≈ 6e-8`) compared against Python `float64`, shifting sigmoid outputs cleanly by tiny `~1e-7` rounding (`0` flips across `85,118` rows).
3. **Q: Why clone raw booster JSON before renaming features to `f0..f36`?**
   *A:* `onnxmltools` mandates `f0..f36`, while Day 51's TreeSHAP and human auditors need `"V14"`, `"amount_to_day44_median_ratio"`. Cloning preserves the original booster untouched.
4. **Q: Why did `target_opset={"": 15}` fail in `onnxmltools 1.16.0`?**
   *A:* Unlike `skl2onnx`, `onnxmltools`'s `convert_topology()` directly compares `target_opset > opset_from_onnx_version`, expecting a Python `int` (`15`).
5. **Q: Why use `FloatTensorType([None, 37])` instead of `[1, 37]`?**
   *A:* Dynamic batch axis `None` lets ONE `.onnx` graph handle both single live HTTP requests (`(1, 37)`) and full `85,118`-row parity audits (`(85118, 37)`) identically.
6. **Q: What does `TreeEnsembleClassifier` (`nodes=1`) inside the ONNX graph signify?**
   *A:* All `100` trees and `3,704` nodes fuse cleanly into one vectorized C++ ONNX ML operator instead of `3,704` separate Python/ONNX nodes.
7. **Q: Why test `intra_op_num_threads=1` vs multi-threaded XGBoost on single rows vs batches?**
   *A:* Single-row requests suffer OS thread-pool synchronization latency (`>0.1 ms` overhead), whereas batch dumps benefit from parallelism. Pinning `intra_op=1` hits **`0.0537 ms`** mean (`0.2283 ms P99`) cleanly for real-time API traffic!
8. **Q: How do you prove the `.onnx` model truly works "outside Python XGBoost"?**
   *A:* By explicitly deleting the `XGBClassifier` (`del clf; gc.collect()` in pytest AND running standalone `onnxruntime` commands without importing `xgboost`), reading only `xgb_fraud_baseline_v1.onnx` from disk!
9. **Q: Why validate with `onnx.checker.check_model()` before saving to disk?**
   *A:* Rejects invalid graph shapes, opset mismatches, or corrupt topology immediately at build time rather than crashing in production workers.
10. **Q: Why stamp `novaris.schema_sha256` inside `onnx_model.metadata_props` AND `.onnx.meta.json`?**
    *A:* Embedding provenance inside Protobuf means even if someone moves `.onnx` across clusters without sidecars, its exact 37-feature SHA-256 contract travels permanently inside the model binary.
11. **Q: What happens if someone sends `float64` features directly to `ort.InferenceSession.run()`?**
    *A:* `onnxruntime` throws `InvalidArgument`! `predict_proba_onnx()` converts inputs cleanly to C-contiguous `np.float32`.
12. **Q: Why handle BOTH dense `(N, 2)` tensors and legacy `ZipMap` lists inside `predict_proba_onnx()`?**
    *A:* Defends downstream callers seamlessly against different converter presets while preserving fast zero-dict dense float extraction cleanly here.
13. **Q: Why check BOTH `max_abs_diff_prob` AND `label_mismatches == 0`?**
    *A:* Even tiny drift near `0.500000` could flip a hard binary verdict if an edge transaction sat at `0.5000001`. Verifying `0` flips across all `85,118` real payments proves identical triage decisions!
14. **Q: Why did the `.onnx` binary shrink `2.24x` compared to `.json`?**
    *A:* Structured binary Protobuf encodes each float in 4 bytes instead of ~20-character ASCII decimal strings plus JSON key repetition.
15. **Q: What role does `default_left` play inside `TreeEnsembleClassifier`?**
    *A:* Encodes exact missing-value (`NaN`) branch routing learned during XGBoost training into `nodes_missing_value_tracks_true`, keeping Redis timeout resilience intact!
16. **Q: Could `Go` (`services/gateway`) ever load `xgb_fraud_baseline_v1.onnx` directly without Python?**
    *A:* Yes! Because `.onnx` uses standard `IR v8` + `ai.onnx.ml=1`, Go (`onnxruntime_go`) or Rust (`ort`) can execute the exact same verified binary natively in-process.
17. **Q: What Day 44 & 45 guarantees remain preserved inside `.onnx`?**
    *A:* All `37` features remain strictly locked to Day 45's `KAGGLE_MODEL_FEATURE_ORDER` (`feast-novaris-v1.0`, SHA-256 `e4daf486...`), fed deterministically after deduplication.
18. **Q: How does `0.0537 ms` ML inference fit inside NOVARIS's `< 40 ms P99` end-to-end payment SLA?**
    *A:* Consumes just `~0.13%` of total payment SLA and `< 2%` of the `12 ms` ML budget (`P99 = 0.2283 ms`), even leaving buffer for network serialization and Pydantic checks on Day 48!
19. **Q: Why not pass `--csv` duplicates back in during parity verification?**
    *A:* Testing against the exact deduplicated `85,118` unseen holdout slice gives honest evaluation without test duplication.
20. **Q: What happens inside `load_onnx_session()` if a pod boots with missing `.onnx` weights?**
    *A:* Raises `FileNotFoundError` immediately so Kubernetes `/ready` readiness fails loudly (`HTTP 503`), preventing silent blind approvals!
21. **Q: Why run `25` warmup iterations before recording `250` ORT latency runs?**
    *A:* First-call CPU instruction caches, lazy allocator pages, and thread/JIT state distort run #1; warming up isolates steady-state production serving speed accurately.
22. **Q: Why keep BOTH `.json` and `.onnx` inside `services/fraud-ml/models/`?**
    *A:* `.onnx` powers ultra-fast live scoring (`Days 48–50`), while `.json` retains original human column names (`V14`, `amount_to_day44_median_ratio`) for **Day 51 TreeSHAP** attribution!
23. **Q: What happens if a new feature is added on Day 48 without retraining `.onnx`?**
    *A:* Schema SHA-256 check (`e4daf486...`) catches mismatch immediately at startup before corrupting float offsets!
24. **Q: Why check `P99` (`0.2283 ms`) in addition to mean (`0.0537 ms`)?**
    *A:* Payment SLAs (`ADR-0010` & `ADR-0016`) enforce tail latency (`P99`), where OS jitter matters far more than averages.
25. **Q: What changes cleanly tomorrow on Day 48?**
    *A:* `app/main.py`'s `_lifespan` pre-warms `xgb_fraud_baseline_v1.onnx` cleanly at FastAPI startup so `POST /v1/score` serves live ORT verdicts under **`< 12 ms`**!

---

### 11.2 Complete 47-Day Cross-Phase Continuity Matrix (`Phases 1 -> 2 -> 3 -> Days 43–47`)

| Milestone | Concrete Artifact Built | How Day 47 Connects Directly |
| :--- | :--- | :--- |
| **Phase 1 (`Day 5`)** | PostgreSQL `fraud_reviews` & `feature_snapshots` | Awaits Day 48+ live ONNX verdicts & Day 51 TreeSHAP factors |
| **Phase 2 (`Days 20–25`)** | Go Kafka `novaris.tx.enriched` + Redis ZSETs | Supplies clean typed inputs mirroring `feast-novaris-v1.0` |
| **Phase 3 (`Day 32, 42`)** | `ResilientFraudScorer` Circuit Breaker (`< 15ms` budget) | Protected cleanly because ORT runs `0.0537 ms` (`< 12 ms` SLA!) |
| **Days 43–45** | FastAPI core, Kaggle EDA (`0.1727%`), `37`-feature SHA-256 lock | Contract sealed inside `.onnx` `metadata_props` & `.onnx.meta.json` |
| **Day 46** | `XGBClassifier` Baseline (`P=0.9339, PR-AUC=0.8452, 259 KB JSON`) | Source tree booster compiled cleanly today into `.onnx` |
| **Day 47 (`TODAY`)** | **`xgb_fraud_baseline_v1.onnx` (`115 KB`, `3.58e-7` parity, `0.0537ms`)** | **Loaded directly by Day 48 FastAPI `/v1/score`!** |

---

### 11.3 Production Incident & Schema-Evolution Playbook (`4` Real Failure Drills)

How does NOVARIS defend production deployments when ONNX artifacts evolve from **Day 47 (`v1`)** -> **Day 51+ (`v2`, tuned thresholds, Feast feature additions)**?

| Production Incident Scenario | Automatic Detection Trigger | Exact Engineered Defense & Recovery |
| :--- | :--- | :--- |
| **1. Corrupted `.onnx` Binary Uploaded** | Startup `sha256` fails to match `xgb_fraud_baseline_v1.onnx.meta.json` (`fde72529...`) | Abort FastAPI `_lifespan` boot before `/ready` turns `200`; Kubernetes retains healthy old pod! |
| **2. Go/Feast Feature Order Mismatch (`37` cols)** | `novaris.schema_sha256` inside `metadata_props` differs from live `schema_fingerprint()` | Re-export `.onnx` cleanly from matched feature schema (`make verify-day47`), never reorder tensors ad hoc! |
| **3. Uvicorn Latency Spike Under `5k` TPS** | `onnxruntime` OpenMP worker thread oversubscription causes tail `P99 > 12 ms` | Keep `opts.intra_op_num_threads = 1` + `inter_op_num_threads = 1` in `load_onnx_session()` & scale via processes! |
| **4. Retrained Nightly XGBoost Drifts > `1e-5`** | CI `verify_day47_onnx.ps1` catches `parity.parity_passed == False` (`exit != 0`) | Block promotion automatically at GitHub Actions gate before stale or malformed opsets touch production! |

---

## 12. Complete Verbatim Executed Command Outputs & Telemetry Payloads

Executed cleanly via `powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\fraud_ml\verify_day47_onnx.ps1` and `python -m app.cli_onnx` against real [`creditcard.csv`](../../../services/fraud-ml/data/creditcard.csv):

```text
========================================================================
 NOVARIS Phase 4 - Day 47 Deterministic ONNX Export & Parity Proof
========================================================================
Dataset Source   : kaggle-csv:creditcard.csv (Holdout N=85,118 txns)
Source Booster   : models/xgb_fraud_baseline_v1.json (259,998 bytes)
Compiled ONNX    : models/xgb_fraud_baseline_v1.onnx (115,993 bytes | 2.24x smaller)
ONNX Signature   : IR v8 | ai.onnx=15 | ai.onnx.ml=1 | nodes=1
------------------------------------------------------------------------
Max Abs Prob Diff: 3.57627869e-07 (Tolerance <= 1.0e-05) -> PASS
Label Agreement  : 100.0000% (Mismatches=0)
Latency Speedup  : XGB 1-row=32.5509ms -> ORT 1-row=0.0537ms (605.9x faster!)
ORT Percentiles  : P50=0.0503ms | P95=0.1101ms | P99=0.2283ms
------------------------------------------------------------------------
Reports Exported : day47_onnx_parity_metrics.json, day47_onnx_parity_report.md
Outcome Gate     : ONNX model loads and predicts correctly.
========================================================================
```

---

### 12.2 Persisted `day47_onnx_parity_metrics.json` & `xgb_fraud_baseline_v1.onnx.meta.json` Payloads

```json
{
  "day": 47,
  "generated_at_utc": "2026-12-08T10:13:48Z",
  "dataset_source": "kaggle-csv:creditcard.csv",
  "feature_store_version": "feast-novaris-v1.0",
  "schema_sha256": "e4daf4861c024f1d18d01f71cce5209ea3d4234a8e32b4677dccb9e3b3c7dd3c",
  "feature_count": 37,
  "source_xgb_bytes": 259998,
  "onnx_model_sha256": "fde725299700db6f60908c154bbe757765b1c85a18f55c185c68e0a1e80cbb6a",
  "onnx_model_bytes": 115993,
  "compression_ratio_vs_json": 2.24,
  "opset_version": 15,
  "ml_opset_version": 1,
  "ir_version": 8,
  "graph_nodes_count": 1,
  "parity": {
    "sample_count": 85118,
    "max_abs_diff_prob": 3.576278687e-07,
    "mean_abs_diff_prob": 3.056786406e-08,
    "p99_abs_diff_prob": 7.28177838e-08,
    "label_agreement_rate": 1.0,
    "label_mismatches": 0,
    "parity_tolerance": 1e-05,
    "parity_passed": true
  },
  "latency": {
    "xgb_single_row_df_mean_ms": 32.5509,
    "onnx_single_row_mean_ms": 0.0537,
    "onnx_single_row_p50_ms": 0.0503,
    "onnx_single_row_p95_ms": 0.1101,
    "onnx_single_row_p99_ms": 0.2283,
    "single_row_speedup_x": 605.91
  },
  "outcome_certified": "ONNX model loads and predicts correctly."
}
```

---

### 12.3 Complete Verbatim Full Phase 4 `pytest -v` Execution Output (`27/27 PASSED` Across Days 43–47)

Captured verbatim from executing `.\.venv\Scripts\python.exe -m pytest -v` (`task-14022`, `Duration: 60.98s`) across ALL five Phase 4 suites (`test_day43_app.py`, `test_day44_eda.py`, `test_day45_features.py`, `test_day46_xgb_baseline.py`, `test_day47_onnx.py`):

```text
============================= test session starts =============================
platform win32 -- Python 3.10.11, pytest-8.4.2, pluggy-1.7.0 -- C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml\.venv\Scripts\python.exe
cachedir: .pytest_cache
rootdir: C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml
configfile: pyproject.toml
testpaths: tests
plugins: anyio-4.16.0
collecting ... collected 27 items

tests/test_day43_app.py::test_day43_root_discovery_route_responds PASSED [  3%]
tests/test_day43_app.py::test_day43_healthz_liveness_probe PASSED        [  7%]
tests/test_day43_app.py::test_day43_ready_lifespan_state_transitions PASSED [ 11%]
tests/test_day43_app.py::test_day43_score_stub_returns_cleared_review_and_declined_tiers PASSED [ 14%]
tests/test_day43_app.py::test_day43_score_pydantic_validation_blocks_invalid_inputs PASSED [ 18%]
tests/test_day43_app.py::test_day43_request_id_correlation_and_openapi_schema PASSED [ 22%]
tests/test_day44_eda.py::test_day44_kaggle_schema_completeness_and_guard PASSED [ 25%]
tests/test_day44_eda.py::test_day44_csv_ingestion_path_and_missing_explicit_file PASSED [ 29%]
tests/test_day44_eda.py::test_day44_severe_class_imbalance_under_one_percent PASSED [ 33%]
tests/test_day44_eda.py::test_day44_accuracy_paradox_dummy_high_accuracy_zero_recall PASSED [ 37%]
tests/test_day44_eda.py::test_day44_feature_distributions_skew_and_effect_size_ranking PASSED [ 40%]
tests/test_day44_eda.py::test_day44_eda_cli_and_artifact_export PASSED   [ 44%]
tests/test_day45_features.py::test_day45_feature_schema_is_finalized_and_reproducible PASSED [ 48%]
tests/test_day45_features.py::test_day45_offline_online_tabular_feature_parity PASSED [ 51%]
tests/test_day45_features.py::test_day45_cyclical_time_and_amount_log1p_compression PASSED [ 55%]
tests/test_day45_features.py::test_day45_go_phase2_zset_member_wire_parity_and_virtual_clock_eviction PASSED [ 59%]
tests/test_day45_features.py::test_day45_haversine_geo_hop_physics_and_device_composite PASSED [ 62%]
tests/test_day45_features.py::test_day45_graceful_fallback_on_redis_outage_and_fastapi_routes PASSED [ 66%]
tests/test_day46_xgb_baseline.py::test_day46_xgb_baseline_trains_and_beats_dummy_on_metrics PASSED [ 70%]
tests/test_day46_xgb_baseline.py::test_day46_threshold_sweep_and_report_artifacts_export PASSED [ 74%]
tests/test_day46_xgb_baseline.py::test_day46_missing_model_artifact_fails_clearly PASSED [ 77%]
tests/test_day46_xgb_baseline.py::test_day46_threshold_sweep_unit_behavior PASSED [ 81%]
tests/test_day47_onnx.py::test_day47_onnx_export_reloads_and_matches_xgb_within_1e_5 PASSED [ 85%]
tests/test_day47_onnx.py::test_day47_converter_does_not_mutate_xgb_names_and_supports_1d_vectors PASSED [ 88%]
tests/test_day47_onnx.py::test_day47_standalone_ort_predicts_without_xgb_in_memory PASSED [ 92%]
tests/test_day47_onnx.py::test_day47_artifacts_export_creates_styled_report_and_json PASSED [ 96%]
tests/test_day47_onnx.py::test_day47_missing_onnx_artifact_fails_clearly PASSED [100%]

================== 27 passed, 2 warnings in 60.98s (0:01:00) ==================
```

---

## 13. Step-by-Step Beginner Reproduction Commands (PowerShell, Linux/macOS/WSL2 Bash & CLI Flags)

### Windows PowerShell
```powershell
# 1. Install Day 47 ONNX packages (`onnx`, `onnxruntime`, `onnxmltools`, `skl2onnx`)
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"
.\.venv\Scripts\pip.exe install -r requirements.txt

# 2. Run ALL Phase 4 tests (`Days 43-47 -> 27/27`) or Day 47 ONNX tests (`5/5`)
.\.venv\Scripts\python.exe -m pytest -v
.\.venv\Scripts\python.exe -m pytest -k "day47" -v

# 3. Compile .onnx binary & audit real 85,118-row Kaggle holdout parity
.\.venv\Scripts\python.exe -m app.cli_onnx
.\.venv\Scripts\python.exe -m app.cli_onnx --json

# 4. Run full end-to-end automated verifier gate from repo root
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris"
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\fraud_ml\verify_day47_onnx.ps1
```

### Linux / macOS / WSL2 Bash
```bash
cd services/fraud-ml
./.venv/bin/pip install -r requirements.txt
./.venv/bin/python -m pytest -v
./.venv/bin/python -m app.cli_onnx

cd ../..
bash ./scripts/fraud_ml/verify_day47_onnx.sh
```

---

### 13.2 Live Interactive Companion Notebook Output (`day47_onnx_export_parity.ipynb`)

Captured verbatim from executing ALL 4 commented code cells of [`day47_onnx_export_parity.ipynb`](../../../services/fraud-ml/notebooks/day47_onnx_export_parity.ipynb) (`task-14017`, exit `0`):

```text
ONNX version: 1.23.2 | ONNXRuntime: 1.23.2
Holdout rows: 85,118 (frauds=142) | XGB trees: 100
ONNX IR Version: 8 | Nodes: ['TreeEnsembleClassifier']
Input Tensor   : float_input tensor(float) [None, 37]
Output Tensors : [('label', 'tensor(int64)', [None]), ('probabilities', 'tensor(float)', [None, 2])]
Max Abs Prob Diff : 3.57627869e-07 (Tolerance <= 1.0e-05)
Mean Abs Diff     : 3.05678641e-08
Label Mismatches  : 0 out of 85,118 holdout transactions!
XGBoost 1-row mean: 17.7412 ms
ORT 1-row mean    : 0.0330 ms (P50=0.0209 ms, P99=0.1531 ms)
Single-row speedup: 537.6x faster!
```

---

### 13.3 CLI Flag Reference Matrix (`--csv`, `--rows`, `--seed`, `--xgb-in`, `--onnx-out`, `--out-dir`, `--json`)

| CLI Flag | Default Target | When To Use Cleanly |
| :--- | :--- | :--- |
| **`--csv`** | `services/fraud-ml/data/creditcard.csv` | Point explicitly to alternate Kaggle CSV path |
| **`--rows`** | `12,000` | Synthetic fallback sample size in offline CI containers without Kaggle CSV |
| **`--seed`** | `46` | Matches Day 46 holdout split seed cleanly so exact same `85,118` rows are audited |
| **`--xgb-in`** | `models/xgb_fraud_baseline_v1.json` | Convert custom or future retrained XGBoost boosters without touching defaults |
| **`--onnx-out`** | `models/xgb_fraud_baseline_v1.onnx` | Write experimental `.onnx` binaries into `tmp/` for isolated parity checks |
| **`--out-dir`** | `reports/` | Route JSON + Markdown parity reports into staging directories |
| **`--json`** | `False` | Emit raw JSON telemetry cleanly to stdout for CI automation pipelines |

---

## 14. Day 47 Certification Matrix, Outlook to Day 48 (`FastAPI /v1/score < 12ms` Integration) & Sign-Off Stamp

| Check Target | Scope Verified | Exact Result |
| :--- | :--- | :---: |
| **ONNX Compiler & Runtime ([`app/onnx_export.py`](../../../services/fraud-ml/app/onnx_export.py) & [`cli_onnx.py`](../../../services/fraud-ml/app/cli_onnx.py))** | Compiles `100`-tree XGBoost (`259,998 B`) -> `1`-node Protobuf (`115,993 B`, `IR v8`, `ai.onnx=15`), stamps `schema_sha256` & audits `85,118` holdout rows | ✅ **COMPLETE (`100%`)** |
| **Numerical Parity Gate (`85,118` Unseen Kaggle Rows)** | `max_abs_diff = 3.576e-07` (`<= 1e-5`), `mean_abs_diff = 3.057e-08`, **`0` label mismatches (`100.0000%` agreement)** | ✅ **PASS (`100%`)** |
| **C++ `onnxruntime` 1-Row Speedup vs Python XGBoost** | `32.5509 ms` Python -> **`0.0537 ms` mean / `0.2283 ms` P99** (`605.91x` speedup, `< 12 ms` SLA ready!) | ✅ **VERIFIED (`605.9x`)** |
| **Automated Verifiers & Companion Notebook** | `tests/test_day47_onnx.py` (`5/5`), `verify_day47_onnx.{ps1,sh}`, & executed `day47_onnx_export_parity.ipynb` | ✅ **PASS (`DAY_47_ONNX_EXPORT_VERIFIED`)** |

### Outlook to Day 48 — FastAPI ONNX Runtime `< 12ms` Local SLA HTTP Serving
Tomorrow on **Day 48**, [`services/fraud-ml/app/main.py`](../../../services/fraud-ml/app/main.py) replaces the Day 43 heuristic inside `POST /v1/score` with pre-warmed [`xgb_fraud_baseline_v1.onnx`](../../../services/fraud-ml/models/xgb_fraud_baseline_v1.onnx) loaded during FastAPI `_lifespan` startup — converting real `37`-feature vectors into `CLEARED` / `REVIEW` / `DECLINED` HTTP JSON verdicts cleanly under **`< 12 ms` local P99 latency**!

---

### 14.2 Remaining Phase 4 Milestones Roadmap (`Days 43 -> 56`)

| Day | Phase 4 Milestone | Verified Output / Planned Target | Current Status |
| :---: | :--- | :--- | :---: |
| **Day 43** | FastAPI Service Core (`services/fraud-ml`) | `/healthz`, `/ready`, `/v1/score` (`Pydantic v2`, `6/6` tests) | ✅ *COMPLETE* |
| **Day 44** | Kaggle Fraud EDA & Imbalance Analysis | `284,807` txns (`0.1727%`), Accuracy Paradox proof (`6/6` tests) | ✅ *COMPLETE* |
| **Day 45** | Feature Engineering & Redis/Feast Parity | `37`-col `feast-novaris-v1.0` contract (`max_abs_diff = 0.0`, `6/6` tests) | ✅ *COMPLETE* |
| **Day 46** | Baseline `XGBoost` Model | `P=0.9339, R=0.7958, PR-AUC=0.8452, FP=8` (`4/4` tests) | ✅ *COMPLETE* |
| **Day 47** | **ONNX Serialization Export (`TODAY`)** | **`115,993 B` `.onnx`, `3.576e-7` drift (`0` flips), `0.0537ms` ORT (`5/5` tests)** | ✅ ***COMPLETE*** |
| **Day 48** | ONNX Runtime HTTP `/v1/score` (`< 12ms` SLA) | Pre-warmed C++ `InferenceSession` wired into FastAPI `_lifespan` | 📅 *NEXT UP* |
| **Days 49–50** | Week 7 Review + Go Circuit Breaker Integration | Live `ResilientFraudScorer` $\leftrightarrow$ Python `services/fraud-ml` HTTP bridge | 📅 *UPCOMING* |
| **Days 51–56** | TreeSHAP Attribution, Kafka Enriched Triage & Phase 4 Sign-Off | Explainable SHAP factors + `< 12ms` synthetic load milestone (`27`+ tests) | 📅 *UPCOMING* |

```text
╔════════════════════════════════════════════════════════════════════════════════════════╗
║          NOVARIS PHASE 4 • DAY 47 ONNX SERIALIZATION & PARITY CERTIFICATION            ║
╠════════════════════════════════════════════════════════════════════════════════════════╣
║ Compiled Graph : models/xgb_fraud_baseline_v1.onnx (115,993 B, IR v8, opset=15, 2.24x) ║
║ Parity Proven  : N=85,118 Holdout | max_abs_diff=3.576e-07 <= 1e-5 | 0 Label Flips     ║
║ Live Speedup   : 32.5509 ms (XGB) -> 0.0537 ms Mean / 0.2283 ms P99 (ORT 605.9x!)      ║
║ Outcome        : ONNX model loads and predicts correctly. (DAY_47_ONNX_EXPORT_VERIFIED)║
╚════════════════════════════════════════════════════════════════════════════════════════╝
```

---

<div align="center">

<!-- Bottom Banner -->
<p align="center">
  <img src="../../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

<p align="center">
  <strong>⚡ NOVARIS Engineering Action Logs • Phase 4 Vault (Fraud AI Engine • Day 47 Complete) • Maintained by <a href="https://github.com/charan21042005">Tokachichu Sri Charan</a></strong>
</p>

</div>
