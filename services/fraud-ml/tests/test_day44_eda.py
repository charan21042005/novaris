# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 4: FRAUD AI ENGINE (Phase 4, Day 44: Fraud Dataset & EDA Suite)
# FILE: services/fraud-ml/tests/test_day44_eda.py
# PURPOSE: Automated Pytest Verification of Kaggle Schema Loading, < 1% Class
#          Imbalance, Accuracy Paradox Math, Feature Separation & Report Export
# ==============================================================================
#
# 📚 TESTING PRIMER FOR BEGINNERS:
#   Unlike casual exploratory notebooks that lack regression assertions, Day 44
#   turns every EDA discovery into permanent programmatic checks:
#     1. Schema guard fails loudly if any Kaggle column (`V1..V28`, `Amount`, `Class`) drops.
#     2. Both CSV ingestion (`tmp_path / "creditcard.csv"`) and synthetic ULB mode pass cleanly.
#     3. Class imbalance strictly obeys `< 1%` fraud rarity (`imbalance_ratio > 100:1`).
#     4. Naive "Always Not Fraud" scores `>= 99%` accuracy YET `0.0` Recall (`Accuracy Paradox`).
#     5. Balanced baseline achieves meaningful Recall & strictly higher `PR-AUC`.
#     6. Key feature distributions (`Amount` skew, night vs. day `Time`, `|Cohen's d|`) export cleanly!
# ==============================================================================

import json
from pathlib import Path

import pytest

from app.cli_eda import main as cli_eda_main
from app.eda import (
    KAGGLE_COLUMNS,
    generate_synthetic_kaggle_sample,
    load_fraud_dataset,
    run_full_eda,
    validate_kaggle_schema,
    write_eda_artifacts,
)


def test_day44_kaggle_schema_completeness_and_guard() -> None:
    """Verify synthetic ULB generator emits exact 31 columns and invalid schema raises."""
    df = generate_synthetic_kaggle_sample(num_rows=3000, seed=44)
    assert list(df.columns) == KAGGLE_COLUMNS
    assert len(KAGGLE_COLUMNS) == 31

    # Dropping a critical column MUST trigger explicit schema validation error!
    broken = df.drop(columns=["Amount"])
    with pytest.raises(ValueError, match="missing required Kaggle schema"):
        validate_kaggle_schema(broken)


def test_day44_csv_ingestion_path_and_missing_explicit_file(tmp_path: Path) -> None:
    """Verify genuine CSV ingestion returns `kaggle-csv:<file>` and missing path fails clearly."""
    sample = generate_synthetic_kaggle_sample(num_rows=2000, seed=7)
    csv_file = tmp_path / "creditcard.csv"
    sample.to_csv(csv_file, index=False)

    loaded_df, source = load_fraud_dataset(csv_path=csv_file)
    assert source == "kaggle-csv:creditcard.csv"
    assert len(loaded_df) == 2000

    with pytest.raises(FileNotFoundError):
        load_fraud_dataset(csv_path=tmp_path / "nonexistent.csv")


def test_day44_severe_class_imbalance_under_one_percent() -> None:
    """Confirm fraud dataset exhibits strict `< 1%` fraud prevalence & zero missing values."""
    report = run_full_eda(synthetic_rows=15_000, seed=44)
    imb = report.imbalance

    assert report.schema_valid is True
    assert imb.is_severely_imbalanced_under_1pct is True
    assert 0.05 < imb.fraud_pct < 1.0
    assert imb.imbalance_ratio_legit_per_fraud > 100.0
    assert imb.missing_values_total == 0
    assert imb.fraud_count + imb.legit_count == imb.total_rows
    if imb.dataset_source == "kaggle-csv:creditcard.csv":
        assert imb.total_rows == 284_807
        assert imb.fraud_count == 492
    else:
        assert imb.total_rows == 15_000


def test_day44_accuracy_paradox_dummy_high_accuracy_zero_recall() -> None:
    """Prove mathematically that naive guessing yields >=99% Accuracy yet 0.0 Recall."""
    report = run_full_eda(synthetic_rows=12_000, seed=44)
    ap = report.accuracy_paradox
    dummy = ap.naive_baseline
    logistic = ap.balanced_logistic_baseline

    assert ap.accuracy_paradox_confirmed is True
    # Blind "Always Not Fraud" tricks accuracy (>= 99%) yet catches ZERO criminals!
    assert dummy.accuracy >= 0.99
    assert dummy.recall == 0.0
    assert dummy.true_positives == 0
    assert dummy.false_negatives == ap.holdout_fraud_count

    # Cost-sensitive balanced logistic regression dramatically boosts fraud capture & PR-AUC
    assert logistic.recall >= 0.70
    assert logistic.pr_auc > dummy.pr_auc
    assert logistic.roc_auc > 0.85


def test_day44_feature_distributions_skew_and_effect_size_ranking() -> None:
    """Verify right-skewed Amount distribution, 48h Time span, and shifted fraud signals."""
    report = run_full_eda(synthetic_rows=15_000, seed=44)
    at = report.amount_time

    # Right skew invariant: mean transaction amount noticeably exceeds median spend
    assert at.amount_mean_all > at.amount_median_all
    assert at.amount_p99_all > at.amount_p95_all > at.amount_median_all
    assert at.time_span_hours >= 40.0

    # Shifted signature features (`V14`, `V17`, `V12`, etc.) rank cleanly in top predictors
    top_names = [item.feature for item in report.top_discriminating_features]
    assert len(top_names) == 10
    assert any(sig in top_names[:5] for sig in ("V14", "V17", "V12", "V10"))
    assert abs(report.top_discriminating_features[0].cohens_d) > 1.5


def test_day44_eda_cli_and_artifact_export(tmp_path: Path) -> None:
    """Verify `cli_eda.main` exits 0 and persists valid JSON + Markdown EDA reports."""
    out_dir = tmp_path / "reports"
    exit_code = cli_eda_main(["--rows", "6000", "--out-dir", str(out_dir)])
    assert exit_code == 0

    json_file = out_dir / "day44_eda_summary.json"
    md_file = out_dir / "day44_eda_report.md"
    assert json_file.exists() and md_file.exists()

    parsed = json.loads(json_file.read_text(encoding="utf-8"))
    assert parsed["outcome_certified"] == "Data understood, class imbalance noted."
    assert parsed["imbalance"]["is_severely_imbalanced_under_1pct"] is True

    md_text = md_file.read_text(encoding="utf-8")
    assert "Class Imbalance Audit" in md_text
    assert "Accuracy Paradox" in md_text
    # Confirm generated Markdown includes NOVARIS SVG top/bottom banners & badges!
    assert '<div align="center">' in md_text
    assert "banner.svg" in md_text and "footer.svg" in md_text
    assert md_text.count("<div align=\"center\">") == md_text.count("</div>")

    # Also verify standalone `write_eda_artifacts` helper directly
    report = run_full_eda(synthetic_rows=4000, seed=44)
    j2, m2 = write_eda_artifacts(report, tmp_path / "reports2")
    assert j2.exists() and m2.exists()
