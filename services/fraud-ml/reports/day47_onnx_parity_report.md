<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# ⚡ NOVARIS Day 47 — ONNX Serialization & Numerical Parity Report
### Compiled `TreeEnsembleClassifier` Graph (`ai.onnx.ml`) Validated Across `85,118` Holdout Payments

<p align="center">
  <img src="https://img.shields.io/badge/Phase_1_Capstone-COMPLETED_(100%25_Verified)-00C853?style=flat-square&logo=checkbox&logoColor=white" alt="Phase 1 Capstone" />
  <img src="https://img.shields.io/badge/Phase_2_Capstone-COMPLETED_(100%25_Verified)-00E676?style=flat-square&logo=apachekafka&logoColor=white" alt="Phase 2 Capstone" />
  <img src="https://img.shields.io/badge/Phase_3_Capstone-COMPLETED_(10x_Zero_Race)-00E676?style=flat-square&logo=shield&logoColor=white" alt="Phase 3 Capstone" />
  <img src="https://img.shields.io/badge/Phase_4-Day_47_ONNX_Export-00E5FF?style=flat-square&logo=onnx&logoColor=white" alt="Day 47 ONNX" />
  <img src="https://img.shields.io/badge/Parity_Max_Diff-3.58e--07_(%3C_1e--5)-00C853?style=flat-square&logo=checkmarx&logoColor=white" alt="Parity" />
  <img src="https://img.shields.io/badge/Label_Agreement-100.00%25_(0_Flips)-00E676?style=flat-square&logo=target&logoColor=white" alt="Agreement" />
  <img src="https://img.shields.io/badge/ORT_1--Row_Mean-0.0537_ms_(605.9x_Faster)-00C853?style=flat-square&logo=speedtest&logoColor=white" alt="Latency" />
  <img src="https://img.shields.io/badge/Outcome-ONNX_model_loads_and_predicts_correctly.-00C853?style=flat-square&logo=onnx&logoColor=white" alt="Outcome" />
</p>

---

</div>

> **Generated UTC:** `2026-12-08T10:13:48Z` | **Dataset Source:** `kaggle-csv:creditcard.csv`  
> **Schema Digest (`feast-novaris-v1.0`):** `e4daf4861c024f1d18d01f71cce5209ea3d4234a8e32b4677dccb9e3b3c7dd3c` | **Outcome:** **`ONNX model loads and predicts correctly.`**

---

## 📌 1. Compilation & Cross-Runtime Inference Architecture (`Python XGBoost -> .onnx -> C++ ORT`)

```mermaid
flowchart LR
    Src["Day 46 XGBoost JSON
(259,998 bytes, 100 Trees)"] -->|"Clone + f0..f36
onnxmltools (opset 15)"| Graph["Protobuf .onnx Graph
(115,993 bytes | 2.24x Smaller)"]
    Graph -->|"onnx.checker
check_model()"| Valid["Verified Valid IR v8
(1 Nodes | [None, 37])"]
    Valid -->|"C++ Execution
CPUExecutionProvider"| ORT["onnxruntime InferenceSession
1-Row Mean: 0.0537 ms (605.9x Faster!)"]
    Valid -->|"Strict Parity Gate"| Audit["Holdout N=85,118
max_abs_diff=3.576e-07 <= 1e-05 (PASS)"]
```

---

## 🔬 2. Numerical Equality & Structural Verification (`N = 85,118` Unseen Holdout Transactions)

| Parity / Serialization Dimension | Exact Verified Measurement | Engineering Meaning |
| :--- | :---: | :--- |
| **Max Probability Drift (`max |p_ort - p_xgb|`)** | **`3.57627869e-07`** | Strictly inside `<= 1.0e-05` Day 47 tolerance! |
| **Mean Absolute Probability Drift** | **`3.05678641e-08`** | Sub-microscopic IEEE-754 float32 quantization noise |
| **`P99` Absolute Drift** | **`7.28177838e-08`** | Consistent across extreme fraud tails & benign cards alike |
| **Hard Classification Agreement (`p >= 0.50`)** | **`100.0000%`** (`0` flips) | Zero `TP/FP/FN/TN` shifts across all `85,118` txns! |
| **Source JSON -> `.onnx` Footprint** | **`259,998 B` -> `115,993 B`** | **`2.24x`** compact Protobuf representation (`fde725299700db6f...`) |
| **ONNX IR / Opsets / Graph Nodes** | **`IR v8` / `ai.onnx=15` / `ai.onnx.ml=1`** | `1` compiled nodes; Tensor `float_input` `[None, 37]` -> `[label, probabilities]` |

---

## ⚡ 3. Inference Latency Benchmark (`Python XGBoost` vs. `C++ ONNX Runtime` vs. `< 12ms` NOVARIS SLA)

| Benchmark Mode (`Holdout N = 85,118`) | Python `XGBClassifier` | C++ `onnxruntime` | NOVARIS Architectural Impact |
| :--- | :---: | :---: | :--- |
| **Full Holdout Batch (`85,118` rows)** | `204.429 ms` (`n_jobs=4`) | **`1438.556 ms`** (`1`-thread) | Multi-core OpenMP helps offline 85k batch; single-thread ORT targets live 1-row APIs |
| **Single-Transaction Live Request Mean** | `32.5509 ms` *(Exceeds 12ms SLA!)* | **`0.0537 ms`** | **`605.9x` speedup!** Leaves `>98%` margin inside `< 12ms` SLA |
| **Single-Row Percentiles (`P50 / P95 / P99`)** | — | **`0.0503` / `0.1101` / `0.2283 ms`** | Ready for Day 48 FastAPI `/v1/score` lifespan injection! |

* **Compiled Graph Artifact:** [`../models/xgb_fraud_baseline_v1.onnx`](../models/xgb_fraud_baseline_v1.onnx)
* **Metadata Sidecar:** [`../models/xgb_fraud_baseline_v1.onnx.meta.json`](../models/xgb_fraud_baseline_v1.onnx.meta.json)

---

<div align="center">

<!-- Bottom Banner -->
<p align="center">
  <img src="../../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

<p align="center">
  <strong>NOVARIS ONNX Serialization & Parity Report (Day 47 Verified) • Maintained by <a href="https://github.com/charan21042005">Tokachichu Sri Charan</a></strong>
</p>

</div>
