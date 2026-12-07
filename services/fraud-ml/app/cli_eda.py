# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 4: FRAUD AI ENGINE (Phase 4, Day 44: Dataset & EDA Runner CLI)
# FILE: services/fraud-ml/app/cli_eda.py
# USAGE: python -m app.cli_eda [--csv path/to/creditcard.csv] [--json]
# ==============================================================================
#
# 📚 CLI DESIGN NOTE FOR BEGINNERS:
#   Wrapping `app/eda.py` inside a clean `argparse` CLI lets developers, CI jobs,
#   and PowerShell/Bash verification scripts execute Day 44 analysis identically —
#   saving structured artifacts into `services/fraud-ml/reports/` and emitting
#   either executive terminal tables or raw `-json` certification telemetry!
# ==============================================================================

from __future__ import annotations

import argparse
import json
from pathlib import Path
from typing import List, Optional

from app.eda import EdaReport, run_full_eda, write_eda_artifacts


def build_arg_parser() -> argparse.ArgumentParser:
    """Construct strict CLI argument parser for Day 44 EDA execution."""
    parser = argparse.ArgumentParser(
        description="NOVARIS Day 44 Fraud Dataset & Class Imbalance EDA Runner"
    )
    parser.add_argument(
        "--csv",
        type=str,
        default=None,
        help="Optional path to Kaggle Credit Card Fraud `creditcard.csv` dataset.",
    )
    parser.add_argument(
        "--rows",
        type=int,
        default=28_480,
        help="Row count for deterministic offline ULB-schema synthetic sample (default: 28480).",
    )
    parser.add_argument(
        "--seed",
        type=int,
        default=44,
        help="Deterministic random seed (default: 44).",
    )
    parser.add_argument(
        "--out-dir",
        type=str,
        default=str(Path(__file__).resolve().parent.parent / "reports"),
        help="Output directory for `day44_eda_summary.json` and `day44_eda_report.md`.",
    )
    parser.add_argument(
        "--json",
        action="store_true",
        help="Emit pure machine-readable JSON summary to stdout cleanly.",
    )
    return parser


def _print_console_summary(report: EdaReport, json_path: Path, md_path: Path) -> None:
    """Print concise executive Day 44 EDA findings to standard output."""
    imb = report.imbalance
    ap = report.accuracy_paradox
    d = ap.naive_baseline
    lr = ap.balanced_logistic_baseline

    print("========================================================================")
    print(" NOVARIS Phase 4 - Day 44 Dataset & Class Imbalance EDA Runner")
    print("========================================================================")
    print(f"Dataset Source   : {imb.dataset_source} ({report.column_count} cols, schema_valid={report.schema_valid})")
    print(f"Total Rows       : {imb.total_rows:,} | Missing={imb.missing_values_total} | Duplicates={imb.duplicate_rows}")
    print(f"Class Split      : Legit={imb.legit_count:,} ({imb.legit_pct:.4f}%) | Fraud={imb.fraud_count:,} ({imb.fraud_pct:.4f}%)")
    print(f"Imbalance Ratio  : {imb.imbalance_ratio_legit_per_fraud:.1f} : 1 (Severely Imbalanced <1%: {imb.is_severely_imbalanced_under_1pct})")
    print("------------------------------------------------------------------------")
    print(f"Naive Baseline   : Accuracy={d.accuracy*100:.2f}% | Recall={d.recall:.4f} | PR-AUC={d.pr_auc:.4f} | TP={d.true_positives} FN={d.false_negatives}")
    print(f"Balanced Logistic: Accuracy={lr.accuracy*100:.2f}% | Recall={lr.recall:.4f} | Precision={lr.precision:.4f} | ROC-AUC={lr.roc_auc:.4f} | PR-AUC={lr.pr_auc:.4f} | TP={lr.true_positives}")
    print("------------------------------------------------------------------------")
    print("Top 5 Fraud-Separating Features (by |Cohen's d|):")
    for idx, feat in enumerate(report.top_discriminating_features[:5], start=1):
        print(f"  #{idx} {feat.feature:<6} |d|={abs(feat.cohens_d):.3f}  Legit={feat.legit_mean:+.3f}  Fraud={feat.fraud_mean:+.3f}  corr={feat.pearson_corr_with_class:+.4f}")
    print("------------------------------------------------------------------------")
    print(f"Artifacts Saved  : {json_path.name}, {md_path.name} -> {json_path.parent}")
    print(f"Outcome          : {report.outcome_certified}")
    print("========================================================================")


def main(argv: Optional[List[str]] = None) -> int:
    """CLI entrypoint returning exit code 0 only if imbalance & accuracy paradox gates hold."""
    parser = build_arg_parser()
    args = parser.parse_args(argv)

    report = run_full_eda(csv_path=args.csv, synthetic_rows=args.rows, seed=args.seed)
    json_path, md_path = write_eda_artifacts(report, output_dir=args.out_dir)

    if args.json:
        print(json.dumps(report.to_dict(), indent=2))
    else:
        _print_console_summary(report, json_path, md_path)

    if not report.imbalance.is_severely_imbalanced_under_1pct:
        return 1
    if not report.accuracy_paradox.accuracy_paradox_confirmed:
        return 1
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
