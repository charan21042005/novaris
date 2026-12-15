<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# 🎯 NOVARIS Day 54 — Threshold Calibration & Blueprint Score-Band Report
### `scikit-learn` Precision-Recall Optimization -> Tuned `0-30 APPROVE / 30-70 REVIEW / 70-100 DECLINE` Spec

<p align="center">
  <img src="https://img.shields.io/badge/Milestone-Day_54_of_84_(Model_Tuning)-00E5FF?style=flat-square&logo=scikitlearn&logoColor=white" alt="Day 54" />
  <img src="https://img.shields.io/badge/Phase-4_of_6:_Fraud_AI_Engine-7C4DFF?style=flat-square&logo=python&logoColor=white" alt="Phase 4" />
  <img src="https://img.shields.io/badge/Calibration_Gates-4%2F4_PASSED-00E676?style=flat-square&logo=checkbox&logoColor=white" alt="Gates" />
  <img src="https://img.shields.io/badge/Blueprint_Bands-0--30_%7C_30--70_%7C_70--100-00C853?style=flat-square&logo=checkmarx&logoColor=white" alt="Blueprint Spec" />
  <img src="https://img.shields.io/badge/ONNX_PR--AUC-0.8452-FF9100?style=flat-square&logo=onnx&logoColor=white" alt="PR AUC" />
  <img src="https://img.shields.io/badge/AST_Leaks-0_(Zero_Trainers)-00E676?style=flat-square&logo=python&logoColor=white" alt="AST Clean" />
  <img src="https://img.shields.io/badge/Outcome-Score_bands_tuned_to_blueprint_spec.-00C853?style=flat-square&logo=target&logoColor=white" alt="Outcome" />
</p>

---

</div>

> [!IMPORTANT]
> **Generated UTC:** `2026-12-15T12:18:01.152612+00:00` | **Service Version:** `0.2.7-day54`  
> **Holdout Split Evaluated:** `85,118` unseen deduplicated Kaggle transactions (`142` frauds = `0.1668%`)  
> **Outcome Certified:** **`Score bands tuned to blueprint spec.`** (`0-30 / 30-70 / 70-100` aligned with `migrations/002_fraud_and_features.sql`)

---

## 🧭 1. Day 54 Verification Gates (`D54-CAL-01 .. 04`)

| Gate ID | Calibration Pillar | Status | Measured Evidence |
| :--- | :--- | :---: | :--- |
| `D54-CAL-01` | **Zero-Trainer AST Isolation Across Serving & Blueprint Score-Band Modules** | `✅ PASS` | Static AST parse scanned 6 runtime modules (including score_bands.py): 0 forbidden sklearn/xgboost leaks |
| `D54-CAL-02` | **scikit-learn Precision-Recall Calibration & Float32/Float64 Flip Proof** | `✅ PASS` | PR-AUC=0.8452, ROC-AUC=0.9825, MaxF1=0.8727 (@24.9), Flips@30=0, Flips@70=0 |
| `D54-CAL-03` | **Blueprint `0-30 / 30-70 / 70-100` Band Partition & Queue Load Audit** | `✅ PASS` | Approve(0-30)=84,988 (99.85%), Review(30-70)=12 (0.014% queue), Decline(70-100)=118 (Prec=0.9407, Combined Recall=0.8310) |
| `D54-CAL-04` | **Live FastAPI `/v1/thresholds/*` & `/v1/score` Blueprint Band Verification** | `✅ PASS` | /v1/thresholds/spec=Blueprint(0-30/30-70/70-100), 7/7 exact boundary cuts matched, X-Score-Bands header=True |

## 🎚️ 2. Blueprint `0-30 / 30-70 / 70-100` Three-Band Operational Partition

| Blueprint Band | Range | Decision | Volume (`N`) | Traffic Share | Frauds Intercepted | False Positives | Precision |
| :--- | :---: | :---: | ---: | ---: | ---: | ---: | ---: |
| **Auto-Approve** | `0–30` | `CLEARED` | `84,988` | `99.847%` | `24` *(missed)* | `—` | `—` |
| **Human Analyst Triage** | `30–70` | `REVIEW` | `12` | `0.0141%` | `7` | `5` | `0.5833` |
| **Automated Block** | `70–100` | `DECLINED` | `118` | `0.1386%` | `111` | `7` | **`0.9407`** |

## 📈 3. `scikit-learn` Precision-Recall Threshold Sweep (`tau = 0.05 .. 0.95`)

| Cutoff (`score >= tau*100`) | Business Band Role | Precision | Recall | F1 | FPR | Net Savings (`$125` fraud / `$15` FP) |
| :---: | :--- | ---: | ---: | ---: | ---: | ---: |
| **`5`** (`0.05`) | Operating Sweep | `0.8026` | `0.8592` | `0.8299` | `0.000353` | `$14,800.00` |
| **`10`** (`0.10`) | Operating Sweep | `0.8841` | `0.8592` | `0.8714` | `0.000188` | `$15,010.00` |
| **`20`** (`0.20`) | Operating Sweep | `0.9023` | `0.8451` | `0.8727` | `0.000153` | `$14,805.00` |
| **`30`** (`0.30`) | BLUEPRINT_REVIEW_START (30-70) | `0.9077` | `0.8310` | `0.8676` | `0.000141` | `$14,570.00` |
| **`40`** (`0.40`) | Operating Sweep | `0.9268` | `0.8028` | `0.8604` | `0.000106` | `$14,115.00` |
| **`50`** (`0.50`) | DEFAULT_SIGMOID_MIDPOINT (50) | `0.9339` | `0.7958` | `0.8593` | `0.000094` | `$14,005.00` |
| **`60`** (`0.60`) | Operating Sweep | `0.9339` | `0.7958` | `0.8593` | `0.000094` | `$14,005.00` |
| **`70`** (`0.70`) | BLUEPRINT_DECLINE_START (70-100) | `0.9407` | `0.7817` | `0.8538` | `0.000082` | `$13,770.00` |
| **`80`** (`0.80`) | Operating Sweep | `0.9561` | `0.7676` | `0.8516` | `0.000059` | `$13,550.00` |
| **`90`** (`0.90`) | PRE_TUNING_LEGACY_DECLINE (90) | `0.9712` | `0.7113` | `0.8211` | `0.000035` | `$12,580.00` |
| **`95`** (`0.95`) | Operating Sweep | `0.9670` | `0.6197` | `0.7554` | `0.000035` | `$10,955.00` |

---

<div align="center">

<!-- Bottom Banner -->
<p align="center">
  <img src="../../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

<p align="center">
  <strong>NOVARIS Day 54 Threshold Calibration Certification • Maintained by <a href="https://github.com/charan21042005">Tokachichu Sri Charan</a></strong>
</p>

</div>
