# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 4: FRAUD AI ENGINE (Phase 4, Day 46: Baseline Training Runner CLI)
# FILE: services/fraud-ml/app/cli_train.py
# USAGE: python -m app.cli_train [--csv path/to/creditcard.csv] [--json]
# PURPOSE: Train Baseline XGBoost Model, Record Precision/Recall/AUC & Artifacts
# ==============================================================================
#
# 📚 HOW THIS CLI SATISFIES DAY 46 LABS L2 & L3 END-TO-END:
#   1. Executes `train_and_evaluate_xgb_baseline()` against real `creditcard.csv`
#      (or offline synthetic equivalent cleanly inside CI test isolation).
#   2. Records Precision, Recall, F1, ROC-AUC, PR-AUC, Confusion Matrix (`TN/FP/FN/TP`),
#      threshold sweep (`0.20..0.90`), training/inference timings, & Top-10 Gain splits.
#   3. Persists serialized XGBoost weights (`models/xgb_fraud_baseline_v1.json`) ready
#      for Day 47 `.onnx` serialization, plus JSON & styled Markdown benchmark reports!
# ==============================================================================

from __future__ import annotations

import argparse
import json
from pathlib import Path
from typing import List, Optional

from app.config import get_settings
from app.train_baseline import (
    XGBoostBaselineReport,
    train_and_evaluate_xgb_baseline,
)


def _service_root() -> Path:
    return Path(__file__).resolve().parent.parent


def render_baseline_report_markdown(report: XGBoostBaselineReport) -> str:
    """Render richly styled NOVARIS Day 46 Benchmark Markdown matching Days 44-45."""
    # Unpack the 4 model benchmarks cleanly for concise table interpolation below
    d = report.dummy_baseline
    lr = report.logistic_baseline
    xgb_def = report.xgb_default_baseline
    xgb_w = report.xgb_weighted_baseline

    # Build Markdown table rows dynamically across every evaluated cutoff (0.20, 0.50, 0.70, 0.90)
    threshold_rows = "\n".join(
        f"| **`{t.threshold:.2f}`** | {t.novaris_action_band} | `{t.precision:.4f}` | `{t.recall:.4f}` | `{t.f1:.4f}` | `{t.true_positives}` | `{t.false_positives}` | `{t.false_negatives}` | `{t.alert_volume}` |"
        for t in report.threshold_sweep
    )
    # Format Top-10 split Gain rankings (`Gain` = average log-loss drop, `Weight` = split frequency)
    gain_rows = "\n".join(
        f"| **#{g.rank}** | `{g.feature}` | `{g.gain_importance:.4f}` | `{g.weight_splits:.0f}` |"
        for g in report.top_gain_features
    )

    return f"""<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# 🌲 NOVARIS Day 46 — XGBoost Baseline Training & Evaluation Report
### Non-Linear Gradient-Boosted Decision Trees vs. Day 44 Linear Baseline (`{report.feature_count}` Engineered Features)

<p align="center">
  <img src="https://img.shields.io/badge/Phase_1_Capstone-COMPLETED_(100%25_Verified)-00C853?style=flat-square&logo=checkbox&logoColor=white" alt="Phase 1 Capstone" />
  <img src="https://img.shields.io/badge/Phase_2_Capstone-COMPLETED_(100%25_Verified)-00E676?style=flat-square&logo=apachekafka&logoColor=white" alt="Phase 2 Capstone" />
  <img src="https://img.shields.io/badge/Phase_3_Capstone-COMPLETED_(10x_Zero_Race)-00E676?style=flat-square&logo=shield&logoColor=white" alt="Phase 3 Capstone" />
  <img src="https://img.shields.io/badge/Phase_4-Day_46_XGBoost_Baseline-00E5FF?style=flat-square&logo=xgboost&logoColor=white" alt="Day 46 XGBoost" />
  <img src="https://img.shields.io/badge/XGB_Default_PR--AUC-{xgb_def.pr_auc:.4f}-00C853?style=flat-square&logo=scikitlearn&logoColor=white" alt="PR-AUC" />
  <img src="https://img.shields.io/badge/XGB_Precision-{xgb_def.precision:.4f}-00E676?style=flat-square&logo=target&logoColor=white" alt="Precision" />
  <img src="https://img.shields.io/badge/XGB_Recall-{xgb_def.recall:.4f}-FF6D00?style=flat-square&logo=speedtest&logoColor=white" alt="Recall" />
  <img src="https://img.shields.io/badge/Outcome-Precision%2Frecall%2FAUC_baseline_recorded.-00C853?style=flat-square&logo=checkmarx&logoColor=white" alt="Outcome" />
</p>

---

</div>

> **Generated UTC:** `{report.generated_at_utc}` | **Dataset Source:** `{report.dataset_source}`  
> **Schema Digest (`{report.feature_store_version}`):** `{report.schema_sha256}` | **Outcome:** **`{report.outcome_certified}`**

---

## 📌 1. Benchmark Architecture Flow (`37` Deduplicated Engineered Columns)

```mermaid
flowchart LR
    Data["Deduplicated Split ({report.deduplicated_rows:,} Rows)\nTrain={report.train_rows:,} ({report.train_frauds} Frauds)\nHoldout={report.test_rows:,} ({report.test_frauds} Frauds)"]
    Data --> Dummy["Dummy (Always 0)\nPR-AUC={d.pr_auc:.4f} | FP={d.false_positives}"]
    Data --> LR["Balanced Logistic (Day 44)\nPR-AUC={lr.pr_auc:.4f} | Precision={lr.precision:.4f} | FP={lr.false_positives}"]
    Data --> XGB["XGBoost Baseline (spw=1.0)\nPR-AUC={xgb_def.pr_auc:.4f} | Precision={xgb_def.precision:.4f} | FP={xgb_def.false_positives}"]
    Data --> XGBW["XGBoost Weighted (spw={report.computed_scale_pos_weight:.1f})\nPR-AUC={xgb_w.pr_auc:.4f} | Precision={xgb_w.precision:.4f} | FP={xgb_w.false_positives}"]
```

---

## 📊 2. Complete 4-Model Baseline Comparison (`Holdout N = {report.test_rows:,}, Frauds = {report.test_frauds}`)

| Model Strategy | Accuracy | Precision | Recall | F1 Score | ROC-AUC | PR-AUC | `TP` | `FP` | `FN` | `TN` |
| :--- | :---: | :---: | :---: | :---: | :---: | :---: | :---: | :---: | :---: | :---: |
| **`{d.model_name}`** | `{d.accuracy*100:.2f}%` | `{d.precision:.4f}` | `{d.recall:.4f}` | `{d.f1:.4f}` | `{d.roc_auc:.4f}` | `{d.pr_auc:.4f}` | `{d.true_positives}` | `{d.false_positives}` | `{d.false_negatives}` | `{d.true_negatives:,}` |
| **`{lr.model_name}`** | `{lr.accuracy*100:.2f}%` | `{lr.precision:.4f}` | `{lr.recall:.4f}` | `{lr.f1:.4f}` | `{lr.roc_auc:.4f}` | `{lr.pr_auc:.4f}` | `{lr.true_positives}` | `{lr.false_positives}` | `{lr.false_negatives}` | `{lr.true_negatives:,}` |
| **`{xgb_def.model_name}`** | `{xgb_def.accuracy*100:.4f}%` | **`{xgb_def.precision:.4f}`** | `{xgb_def.recall:.4f}` | **`{xgb_def.f1:.4f}`** | **`{xgb_def.roc_auc:.4f}`** | **`{xgb_def.pr_auc:.4f}`** | `{xgb_def.true_positives}` | **`{xgb_def.false_positives}`** | `{xgb_def.false_negatives}` | `{xgb_def.true_negatives:,}` |
| **`{xgb_w.model_name}`** | `{xgb_w.accuracy*100:.4f}%` | `{xgb_w.precision:.4f}` | **`{xgb_w.recall:.4f}`** | `{xgb_w.f1:.4f}` | `{xgb_w.roc_auc:.4f}` | `{xgb_w.pr_auc:.4f}` | **`{xgb_w.true_positives}`** | `{xgb_w.false_positives}` | **`{xgb_w.false_negatives}`** | `{xgb_w.true_negatives:,}` |

* **Training Runtime (`tree_method="hist"`):** `{report.xgb_train_time_ms:.2f} ms`
* **Holdout Batch Inference (`{report.test_rows:,}` txns):** `{report.xgb_batch_infer_ms:.2f} ms` (`{report.xgb_per_tx_infer_ms:.6f} ms/row`!)
* **Serialized Model Artifact:** [`../models/{report.model_artifact_path}`](../models/{report.model_artifact_path}) (`{report.model_size_bytes:,}` bytes)

---

## 🎯 3. Decision Threshold Sweep (`ADR-0011` Operational Cutoffs on XGBoost Default)

| Threshold ($p \\ge \\tau$) | NOVARIS Operational Tier | Precision | Recall | F1 Score | Caught (`TP`) | False Pos (`FP`) | Missed (`FN`) | Total Alerts |
| :---: | :--- | :---: | :---: | :---: | :---: | :---: | :---: | :---: |
{threshold_rows}

---

## 🌲 4. Top-10 Learned Split Features Ranked by Average XGBoost `Gain`

| Rank | Feature Name | Avg Split Gain (`gain`) | Tree Splits Used (`weight`) |
| :---: | :--- | :---: | :---: |
{gain_rows}

---

<div align="center">

<!-- Bottom Banner -->
<p align="center">
  <img src="../../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

<p align="center">
  <strong>NOVARIS XGBoost Baseline Report (Day 46 Verified) • Maintained by <a href="https://github.com/charan21042005">Tokachichu Sri Charan</a></strong>
</p>

</div>
"""


def write_baseline_artifacts(
    report: XGBoostBaselineReport,
    out_dir: Path,
) -> tuple[Path, Path]:
    """Persist structured JSON baseline telemetry and styled Markdown audit report."""
    out_dir.mkdir(parents=True, exist_ok=True)
    json_path = out_dir / "day46_xgb_baseline_metrics.json"
    md_path = out_dir / "day46_xgb_baseline_report.md"

    # Emit machine-readable JSON for CI/verifier gates + visual Markdown summary for GitHub UI
    json_path.write_text(json.dumps(report.to_dict(), indent=2) + "\n", encoding="utf-8")
    md_path.write_text(render_baseline_report_markdown(report), encoding="utf-8")
    return json_path, md_path


def build_arg_parser() -> argparse.ArgumentParser:
    """Configure CLI flags allowing CI tests to swap CSV inputs or output directories cleanly."""
    parser = argparse.ArgumentParser(
        description="NOVARIS Day 46 XGBoost Baseline Training & Evaluation Runner"
    )
    parser.add_argument("--csv", type=str, default=None, help="Explicit path to Kaggle creditcard.csv.")
    parser.add_argument("--rows", type=int, default=28_480, help="Offline synthetic row count fallback.")
    parser.add_argument("--seed", type=int, default=46, help="Deterministic random seed.")
    parser.add_argument(
        "--out-dir",
        type=str,
        default=str(_service_root() / "reports"),
        help="Directory for JSON metrics and Markdown audit report.",
    )
    parser.add_argument(
        "--model-out",
        type=str,
        default=str(_service_root() / "models" / "xgb_fraud_baseline_v1.json"),
        help="Destination path for serialized XGBoost native JSON model.",
    )
    parser.add_argument("--json", action="store_true", help="Print full JSON metrics to stdout.")
    return parser


def main(argv: Optional[List[str]] = None) -> int:
    """Orchestrate Day 46 training from CLI: load settings, fit models, save weights & report."""
    args = build_arg_parser().parse_args(argv)
    # Pull reproducible Group E XGBoost baseline hyperparameters from centralized Pydantic Settings
    settings = get_settings()

    report, _ = train_and_evaluate_xgb_baseline(
        csv_path=args.csv,
        synthetic_rows=args.rows,
        seed=args.seed,
        n_estimators=settings.xgb_n_estimators,
        max_depth=settings.xgb_max_depth,
        learning_rate=settings.xgb_learning_rate,
        eval_threshold=settings.xgb_eval_threshold,
        model_out_path=Path(args.model_out),
    )
    json_path, md_path = write_baseline_artifacts(report, Path(args.out_dir))

    # Optional `--json` mode lets shell/CI pipelines pipe structured telemetry cleanly via jq/PowerShell
    if args.json:
        print(json.dumps(report.to_dict(), indent=2))
        return 0

    lr = report.logistic_baseline
    xd = report.xgb_default_baseline
    xw = report.xgb_weighted_baseline
    print("========================================================================")
    print(" NOVARIS Phase 4 - Day 46 XGBoost Baseline Model Training & Evaluation")
    print("========================================================================")
    print(f"Dataset Source   : {report.dataset_source} ({report.deduplicated_rows:,} dedup rows, {report.feature_count} cols)")
    print(f"Holdout Split    : {report.test_rows:,} txns ({report.test_frauds} frauds) | Train spw={report.computed_scale_pos_weight:.1f}")
    print("------------------------------------------------------------------------")
    print(f"Logistic (Day44) : P={lr.precision:.4f} R={lr.recall:.4f} F1={lr.f1:.4f} ROC={lr.roc_auc:.4f} PR-AUC={lr.pr_auc:.4f} FP={lr.false_positives}")
    print(f"XGB Default      : P={xd.precision:.4f} R={xd.recall:.4f} F1={xd.f1:.4f} ROC={xd.roc_auc:.4f} PR-AUC={xd.pr_auc:.4f} FP={xd.false_positives} TP={xd.true_positives}")
    print(f"XGB Weighted     : P={xw.precision:.4f} R={xw.recall:.4f} F1={xw.f1:.4f} ROC={xw.roc_auc:.4f} PR-AUC={xw.pr_auc:.4f} FP={xw.false_positives} TP={xw.true_positives}")
    print("------------------------------------------------------------------------")
    print(f"Train / Infer    : train={report.xgb_train_time_ms:.1f}ms | batch_infer={report.xgb_batch_infer_ms:.2f}ms ({report.xgb_per_tx_infer_ms:.5f}ms/row)")
    print(f"Model Artifact   : models/{report.model_artifact_path} ({report.model_size_bytes:,} bytes)")
    print(f"Reports Exported : {json_path.name}, {md_path.name}")
    print(f"Outcome Gate     : {report.outcome_certified}")
    print("========================================================================")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
