<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# 🏷️ NOVARIS Verified Fraud Labels (`/services/mlops/data`)
### Human-Verified Analyst Verdicts (`CONFIRMED_FRAUD` & `FALSE_POSITIVE`) Fueling Day 66 Nightly Retraining

<p align="center">
  <img src="https://img.shields.io/badge/Phase_5-Day_66_Retraining_Data-00E5FF?style=flat-square&logo=apacheairflow&logoColor=white" alt="Day 66" />
  <img src="https://img.shields.io/badge/Schema-fraud__reviews_%2B_feature__snapshots-7C4DFF?style=flat-square&logo=postgresql&logoColor=white" alt="PostgreSQL Schema" />
  <img src="https://img.shields.io/badge/Cohort-48_Verified_Labels_(16_Fraud_%7C_32_FP)-FF6D00?style=flat-square&logo=target&logoColor=white" alt="48 Verified Labels" />
  <img src="https://img.shields.io/badge/Zero_Leakage-Strict_Train_Partition_Isolation-00C853?style=flat-square&logo=checkmarx&logoColor=white" alt="Zero Leakage" />
</p>

---

</div>

## 📌 Directory Overview

This folder stores immutable, schema-aligned verified analyst feedback cohorts matching [`migrations/002_fraud_and_features.sql`](../../../migrations/002_fraud_and_features.sql) (`fraud_reviews` joined with `feature_snapshots`) for reproducible local/CI closed-loop retraining alongside live PostgreSQL & Go Gateway `/v1/triage/queue` verdicts.

```mermaid
flowchart LR
    Triage["Day 61 Triage UI\nCONFIRMED_FRAUD / FALSE_POSITIVE"] --> JSONL["verified_fraud_reviews.jsonl\n(48 Zero-Leakage Rows)"]
    JSONL --> Gate["Day 66 Quality Gate\n(total >= 20, pos >= 4, neg >= 8)"]
    Gate --> Train["XGBoost + ONNX Retrain\n(sample_weight = 2.5)"]
```

| Artifact | Purpose | Link |
| :--- | :--- | :---: |
| **`verified_fraud_reviews.jsonl`** | Canonical 48-row verified analyst feedback cohort (`16` `CONFIRMED_FRAUD`, `32` `FALSE_POSITIVE`) with full `Time`/`V1..V28`/`Amount` snapshots drawn strictly outside holdout splits | [`verified_fraud_reviews.jsonl`](./verified_fraud_reviews.jsonl) |

---

<div align="center">

<!-- Bottom Banner -->
<p align="center">
  <img src="../../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

<p align="center">
  <strong>NOVARIS Closed-Loop Training Data Vault • Maintained by <a href="https://github.com/charan21042005">Tokachichu Sri Charan</a></strong>
</p>

</div>
