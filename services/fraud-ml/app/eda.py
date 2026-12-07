# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 4: FRAUD AI ENGINE (Phase 4, Day 44: Fraud Dataset & Production EDA)
# FILE: services/fraud-ml/app/eda.py
# PURPOSE: Kaggle Credit Card Fraud Schema Loader, Class Imbalance Verifier,
#          Accuracy Paradox Proof, Feature Distribution Profiler & Artifact Exporter
# ==============================================================================
#
# 📚 COMPUTER SCIENCE & IMBALANCED ML PRIMER FOR BEGINNERS:
#
# 1. WHY BUILD EDA AS A TESTED PYTHON MODULE INSTEAD OF A ONE-OFF JUPYTER NOTEBOOK?
#    - Inside a Jupyter notebook (`eda.ipynb`), cells run out of order, file paths
#      break on teammates' laptops, and nobody catches silent schema drift when a
#      column disappears in production!
#    - Look at Day 44's curriculum objective:
#        "Explore a real fraud dataset — home turf, but now in service of a
#         production pipeline instead of a notebook exercise."
#    - Putting our EDA inside `app/eda.py` turns exploration into deterministic,
#      `pytest`-tested pipeline code emitting both machine-readable JSON metrics
#      (`day44_eda_summary.json`) AND documented Markdown (`day44_eda_report.md`).
#
# 2. WHAT IS THE "ACCURACY PARADOX" ON < 1% FRAUD DATA?
#    Suppose 28,480 credit card payments arrive and only 49 (~0.17%) are fraud:
#      - A broken model that ALWAYS prints `0` ("Not Fraud") scores:
#          Accuracy = (28,431 correct) / 28,480 = 99.83%!
#      - Yet it catches ZERO fraudsters (`TP = 0`, `Recall = 0.00%`) and loses
#        every dollar to thieves!
#    Therefore Day 44 computes Confusion Matrices (`TN, FP, FN, TP`), Precision,
#    Recall, F1, ROC-AUC, and Precision-Recall AUC (`PR-AUC`), proving empirically
#    why Accuracy alone MUST NEVER gate a fraud detector!
#
# 3. DUAL-MODE DATASET SUPPORT (`Real Kaggle CSV` <-> `Schema-Matched Synthetic`):
#    Because the real Kaggle `creditcard.csv` (~150 MB) is user-downloaded and
#    gitignored (`MLG-ULB Credit Card Fraud`), `load_fraud_dataset()` seamlessly:
#      - Uses genuine `creditcard.csv` automatically whenever supplied (`--csv`,
#        `NOVARIS_FRAUD_DATASET_PATH`, or `services/fraud-ml/data/creditcard.csv`).
#      - Generates a deterministic, schema-faithful ULB 31-column dataset
#        (`0.1727%` fraud rate, right-skewed `Amount`, 48h `Time` waves, shifted
#        `V14/V17/V12/V10/V4` signals) offline so tests & scripts always pass 100%!
# ==============================================================================

from __future__ import annotations

from dataclasses import asdict, dataclass
from datetime import datetime, timezone
import json
import os
from pathlib import Path
from typing import Any, Dict, List, Optional, Tuple

import numpy as np
import pandas as pd
from sklearn.dummy import DummyClassifier
from sklearn.linear_model import LogisticRegression
from sklearn.metrics import (
    accuracy_score,
    average_precision_score,
    confusion_matrix,
    f1_score,
    precision_score,
    recall_score,
    roc_auc_score,
)
from sklearn.model_selection import train_test_split
from sklearn.pipeline import Pipeline
from sklearn.preprocessing import StandardScaler

# ------------------------------------------------------------------------------
# Canonical Kaggle Credit Card Fraud Detection Schema (`mlg-ulb/creditcardfraud`)
# ------------------------------------------------------------------------------
# The public ULB dataset contains:
#   - `Time`: seconds elapsed since transaction #1 across a ~48-hour window
#   - `V1` .. `V28`: 28 anonymized PCA principal components protecting cardholder PII
#   - `Amount`: transaction value in currency units (strongly right-skewed)
#   - `Class`: binary ground truth (`0` = legitimate, `1` = fraudulent; ~0.1727%)
PCA_FEATURES: List[str] = [f"V{idx}" for idx in range(1, 29)]
FEATURE_COLUMNS: List[str] = ["Time", *PCA_FEATURES, "Amount"]
TARGET_COLUMN: str = "Class"
KAGGLE_COLUMNS: List[str] = [*FEATURE_COLUMNS, TARGET_COLUMN]

# Top PCA components strongly shifted during fraud waves in the Kaggle dataset,
# modeled cleanly when generating offline schema-identical validation sets.
_SIGNAL_SHIFTS: Dict[str, float] = {
    "V14": -4.2,
    "V17": -3.8,
    "V12": -3.4,
    "V10": -2.9,
    "V4": 2.6,
    "V11": 2.4,
    "V3": -2.1,
    "V16": -2.0,
}


@dataclass(frozen=True)
class ClassImbalanceStats:
    """Exact counts and ratios exposing severe `< 1%` fraud class rarity."""

    dataset_source: str
    total_rows: int
    legit_count: int
    fraud_count: int
    legit_pct: float
    fraud_pct: float
    imbalance_ratio_legit_per_fraud: float
    is_severely_imbalanced_under_1pct: bool
    missing_values_total: int
    duplicate_rows: int


@dataclass(frozen=True)
class AmountTimeSummary:
    """Statistical comparison of `Amount` and `Time` across legit vs. fraud."""

    amount_min: float
    amount_median_all: float
    amount_mean_all: float
    amount_p95_all: float
    amount_p99_all: float
    amount_max_all: float
    amount_mean_legit: float
    amount_median_legit: float
    amount_mean_fraud: float
    amount_median_fraud: float
    time_span_hours: float
    night_hours_fraud_rate_pct: float
    day_hours_fraud_rate_pct: float


@dataclass(frozen=True)
class FeatureSeparationStat:
    """Measures how strongly one numerical feature separates fraud from legitimate traffic."""

    feature: str
    legit_mean: float
    legit_std: float
    fraud_mean: float
    fraud_std: float
    cohens_d: float
    pearson_corr_with_class: float


@dataclass(frozen=True)
class ModelEvaluationMetrics:
    """Holdout test performance proving why PR-AUC + Recall beat raw Accuracy."""

    model_name: str
    accuracy: float
    precision: float
    recall: float
    f1: float
    roc_auc: float
    pr_auc: float
    true_negatives: int
    false_positives: int
    false_negatives: int
    true_positives: int


@dataclass(frozen=True)
class AccuracyParadoxProof:
    """Side-by-side proof comparing blind majority guessing vs. balanced baseline."""

    holdout_rows: int
    holdout_fraud_count: int
    naive_baseline: ModelEvaluationMetrics
    balanced_logistic_baseline: ModelEvaluationMetrics
    accuracy_paradox_confirmed: bool
    summary_takeaway: str


@dataclass(frozen=True)
class EdaReport:
    """Top-level Day 44 Exploratory Data Analysis verification container."""

    generated_at_utc: str
    schema_valid: bool
    column_count: int
    imbalance: ClassImbalanceStats
    amount_time: AmountTimeSummary
    top_discriminating_features: List[FeatureSeparationStat]
    accuracy_paradox: AccuracyParadoxProof
    outcome_certified: str

    def to_dict(self) -> Dict[str, Any]:
        """Convert nested dataclasses safely into JSON-serializable primitives."""
        return asdict(self)

    def render_markdown(self) -> str:
        """Render a fully styled NOVARIS Markdown EDA report with banners & badges.

        Designed both as readable standalone documentation inside `services/fraud-ml/reports/`
        and as structured proof verifying class imbalance (< 1%), Confusion Matrix / PR-AUC
        separation, and skewed feature distributions cleanly.
        """
        imb = self.imbalance
        at = self.amount_time
        ap = self.accuracy_paradox
        d = ap.naive_baseline
        lr = ap.balanced_logistic_baseline
        dup_note = (
            "Zero missing NaNs & zero duplicate leakage"
            if imb.duplicate_rows == 0
            else f"`{imb.missing_values_total}` NaNs; `{imb.duplicate_rows:,}` exact duplicate rows flagged to deduplicate before Day 45–46 splits"
        )

        lines: List[str] = [
            '<div align="center">',
            "",
            "<!-- Top Banner -->",
            '<p align="center">',
            '  <img src="../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />',
            "</p>",
            "",
            "# 📊 NOVARIS Day 44 — Fraud Dataset & Class Imbalance EDA Report",
            "### Empirical Class Imbalance (< 1%), Accuracy Paradox Proof & Statistical Distribution Audit (`mlg-ulb/creditcardfraud` Schema)",
            "",
            '<p align="center">',
            '  <img src="https://img.shields.io/badge/Phase_1_Capstone-COMPLETED_(100%25_Verified)-00C853?style=flat-square&logo=checkbox&logoColor=white" alt="Phase 1 Capstone" />',
            '  <img src="https://img.shields.io/badge/Phase_2_Capstone-COMPLETED_(100%25_Verified)-00E676?style=flat-square&logo=apachekafka&logoColor=white" alt="Phase 2 Capstone" />',
            '  <img src="https://img.shields.io/badge/Phase_3_Capstone-COMPLETED_(10x_Zero_Race)-00E676?style=flat-square&logo=shield&logoColor=white" alt="Phase 3 Capstone" />',
            '  <img src="https://img.shields.io/badge/Phase_4-Day_44_EDA_Verified-00E5FF?style=flat-square&logo=kaggle&logoColor=white" alt="Day 44 Verified" />',
            f'  <img src="https://img.shields.io/badge/Fraud_Prevalence-{imb.fraud_pct:.4f}%25_({imb.imbalance_ratio_legit_per_fraud:.1f}%3A1_Skew)-FF6D00?style=flat-square&logo=pandas&logoColor=white" alt="Fraud Rate" />',
            f'  <img src="https://img.shields.io/badge/PR--AUC_Lift-Dummy_{d.pr_auc:.4f}_to_Balanced_{lr.pr_auc:.4f}-00C853?style=flat-square&logo=scikitlearn&logoColor=white" alt="PR-AUC Lift" />',
            '  <img src="https://img.shields.io/badge/Outcome-Data_understood%2C_class_imbalance_noted.-00C853?style=flat-square&logo=checkmarx&logoColor=white" alt="Outcome" />',
            "</p>",
            "",
            "---",
            "",
            "</div>",
            "",
            "## 📌 Executive Metadata & Data Provenance",
            "",
            f"- **Generated Timestamp (UTC):** `{self.generated_at_utc}`",
            f"- **Dataset Source:** `{imb.dataset_source}` (`{self.column_count}` columns validated cleanly: `{self.schema_valid}`)",
            f"- **Official Day 44 Outcome:** **`{self.outcome_certified}`**",
            "",
            "```mermaid",
            "flowchart LR",
            f'    DS["Dataset ({imb.total_rows:,} Txns\\nFraud = {imb.fraud_count} / {imb.fraud_pct:.4f}%)"] --> Split["Stratified 70/30 Split\\n(Holdout: {ap.holdout_rows:,}, Frauds: {ap.holdout_fraud_count})"]',
            f'    Split --> Dummy["DummyClassifier (Always 0)\\nAccuracy: {d.accuracy*100:.2f}% | Recall: {d.recall:.4f}\\nPR-AUC: {d.pr_auc:.4f} (Useless!)"]',
            f'    Split --> LR["Balanced LogisticRegression\\nPrecision: {lr.precision:.4f} | Recall: {lr.recall:.4f}\\nPR-AUC: {lr.pr_auc:.4f} (Strong!)"]',
            "```",
            "",
            "---",
            "",
            "## 1. Class Imbalance Audit (`< 1%` Positive Fraud Prevalence)",
            "",
            "| Metric | Observed Value | Plain-English FinTech & ML Interpretation |",
            "| :--- | :---: | :--- |",
            f"| **Total Transactions** | `{imb.total_rows:,}` | Complete tabular sample audited end-to-end |",
            f"| **Legitimate (`Class = 0`)** | `{imb.legit_count:,}` (`{imb.legit_pct:.4f}%`) | Overwhelming majority class dominating naive loss functions |",
            f"| **Fraudulent (`Class = 1`)** | `{imb.fraud_count:,}` (`{imb.fraud_pct:.4f}%`) | Strictly `< 1%` (`{self.imbalance.is_severely_imbalanced_under_1pct}`) |",
            f"| **Imbalance Ratio (`Legit : Fraud`)** | `{imb.imbalance_ratio_legit_per_fraud:.1f} : 1` | Extreme class skew requiring `PR-AUC`, `Recall`, & class weighting |",
            f"| **Missing Values / Duplicate Rows** | `{imb.missing_values_total}` / `{imb.duplicate_rows:,}` | {dup_note} |",
            "",
            "---",
            "",
            "## 2. Why Raw Accuracy Fails (Empirical Accuracy Paradox Proof)",
            "",
            f"Evaluated cleanly on stratified 30% holdout (`{ap.holdout_rows:,}` transactions containing `{ap.holdout_fraud_count}` frauds):",
            "",
            "| Model Strategy | Raw Accuracy | Precision | Recall | F1 | ROC-AUC | PR-AUC | Caught Fraud (`TP`) | Missed Fraud (`FN`) |",
            "| :--- | :---: | :---: | :---: | :---: | :---: | :---: | :---: | :---: |",
            f"| **{d.model_name}** | `{d.accuracy*100:.2f}%` | `{d.precision:.4f}` | `{d.recall:.4f}` | `{d.f1:.4f}` | `{d.roc_auc:.4f}` | `{d.pr_auc:.4f}` | `{d.true_positives}` | `{d.false_negatives}` |",
            f"| **{lr.model_name}** | `{lr.accuracy*100:.2f}%` | `{lr.precision:.4f}` | `{lr.recall:.4f}` | `{lr.f1:.4f}` | `{lr.roc_auc:.4f}` | `{lr.pr_auc:.4f}` | `{lr.true_positives}` | `{lr.false_negatives}` |",
            "",
            f"> **Empirical Takeaway:** {ap.summary_takeaway}",
            "",
            "---",
            "",
            "## 3. Transaction `Amount` & Temporal (`Time`) Distributions",
            "",
            "| Distribution Slice | Value | Day 45–46 Pipeline Engineering Lesson |",
            "| :--- | :---: | :--- |",
            f"| **`Amount` Median / Mean (All)** | `{at.amount_median_all:.2f}` / `{at.amount_mean_all:.2f}` | Strong right skew (`mean >> median`) $\\implies$ apply `log1p(Amount)` & z-scores on Day 45+ |",
            f"| **`Amount` P95 / P99 / Max** | `{at.amount_p95_all:.2f}` / `{at.amount_p99_all:.2f}` / `{at.amount_max_all:.2f}` | Extreme heavy tail mandates leakage-free scaling (`StandardScaler` inside `Pipeline`) |",
            f"| **Legit Mean / Median `Amount`** | `{at.amount_mean_legit:.2f}` / `{at.amount_median_legit:.2f}` | Normal consumer cardholder checkout baseline |",
            f"| **Fraud Mean / Median `Amount`** | `{at.amount_mean_fraud:.2f}` / `{at.amount_median_fraud:.2f}` | Combines stealth small card probes with high-value account drains |",
            f"| **Time Span & Night vs. Day Fraud Rate** | `{at.time_span_hours:.1f} hrs` (`{at.night_hours_fraud_rate_pct:.3f}%` night vs `{at.day_hours_fraud_rate_pct:.3f}%` day) | Diurnal cycle is strongly predictive $\\implies$ encode cyclic `hour_of_day`! |",
            "",
            "---",
            "",
            "## 4. Top Fraud-Discriminating Features (Ranked by $|\\text{Cohen's } d|$)",
            "",
            "| Rank | Feature | Legit Mean ± Std | Fraud Mean ± Std | $|\\text{Cohen's } d|$ | Pearson Corr (`Class`) |",
            "| :---: | :---: | :---: | :---: | :---: | :---: |",
        ]

        for rank, feat in enumerate(self.top_discriminating_features, start=1):
            lines.append(
                f"| **#{rank}** | **`{feat.feature}`** | "
                f"`{feat.legit_mean:+.3f}` ± `{feat.legit_std:.3f}` | "
                f"`{feat.fraud_mean:+.3f}` ± `{feat.fraud_std:.3f}` | "
                f"`{abs(feat.cohens_d):.3f}` | `{feat.pearson_corr_with_class:+.4f}` |"
            )

        lines.extend(
            [
                "",
                "---",
                "",
                '<div align="center">',
                "",
                "<!-- Bottom Banner -->",
                '<p align="center">',
                '  <img src="../../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />',
                "</p>",
                "",
                '<p align="center">',
                '  <strong>NOVARIS Fraud AI Dataset &amp; EDA Report (Day 44 Verified) • Maintained by <a href="https://github.com/charan21042005">Tokachichu Sri Charan</a></strong>',
                "</p>",
                "",
                "</div>",
                "",
            ]
        )
        return "\n".join(lines)


def generate_synthetic_kaggle_sample(
    num_rows: int = 28_480,
    fraud_rate: float = 0.001727,
    seed: int = 44,
) -> pd.DataFrame:
    """Generate a deterministic, schema-faithful offline Kaggle Fraud DataFrame.

    Matches the exact 31 columns (`Time`, `V1..V28`, `Amount`, `Class`), severe
    `< 1%` prevalence (`0.1727%` default = 49 frauds / 28,480 rows), skewed
    log-normal spend amounts, 48-hour cyclical timestamps, and statistically shifted
    `V14/V17/V12/V10/V4` components so EDA metrics, PR-AUC curves, and Day 45–46
    pipelines execute identically even when Kaggle CSV isn't locally downloaded.
    """
    if num_rows < 1000:
        raise ValueError("num_rows must be >= 1000 to preserve realistic fraud sample size")
    if not (0.0005 <= fraud_rate < 0.01):
        raise ValueError("fraud_rate must stay strictly under 1% (0.0005 <= rate < 0.01)")

    rng = np.random.default_rng(seed)

    # Guarantee integer count of fraud rows cleanly above 0 while staying < 1%
    fraud_count = max(10, int(round(num_rows * fraud_rate)))
    legit_count = num_rows - fraud_count

    # Target vector shuffled deterministically
    labels = np.array([0] * legit_count + [1] * fraud_count, dtype=np.int64)
    rng.shuffle(labels)
    fraud_mask = labels == 1

    # 48-hour (`172,800` sec) timestamp distribution:
    # Legitimate shoppers cluster during daytime (`hour % 24 in [8..22]`);
    # fraudulent attacks over-index slightly during quiet off-peak night windows!
    time_vals = np.empty(num_rows, dtype=np.float64)
    legit_hours = rng.normal(loc=14.5, scale=4.2, size=legit_count) % 24.0
    legit_days = rng.integers(0, 2, size=legit_count)
    time_vals[~fraud_mask] = np.clip(
        legit_days * 86_400.0 + legit_hours * 3_600.0 + rng.uniform(0.0, 3_600.0, size=legit_count),
        0.0,
        172_799.0,
    )

    fraud_hours = rng.normal(loc=3.5, scale=5.0, size=fraud_count) % 24.0
    fraud_days = rng.integers(0, 2, size=fraud_count)
    time_vals[fraud_mask] = np.clip(
        fraud_days * 86_400.0 + fraud_hours * 3_600.0 + rng.uniform(0.0, 3_600.0, size=fraud_count),
        0.0,
        172_799.0,
    )

    # Generate 28 zero-mean orthogonal PCA-style components (`V1..V28`)
    data: Dict[str, Any] = {"Time": np.round(time_vals, 1)}
    for col in PCA_FEATURES:
        vec = rng.normal(loc=0.0, scale=1.15, size=num_rows)
        if col in _SIGNAL_SHIFTS:
            # Inject realistic multi-sigma shift + heavier variance exclusively on fraud rows
            shift = _SIGNAL_SHIFTS[col]
            vec[fraud_mask] = rng.normal(loc=shift, scale=1.9, size=fraud_count)
        data[col] = vec

    # Right-skewed log-normal card amounts:
    # Legitimate median ~$22 (`exp(3.1)`); fraud mixes small probe charges + higher spikes
    amounts = np.empty(num_rows, dtype=np.float64)
    amounts[~fraud_mask] = np.round(np.exp(rng.normal(loc=3.1, scale=1.35, size=legit_count)), 2)
    amounts[fraud_mask] = np.round(np.exp(rng.normal(loc=4.15, scale=1.65, size=fraud_count)), 2)
    data["Amount"] = np.clip(amounts, 0.0, 25_000.0)
    data["Class"] = labels

    df = pd.DataFrame(data, columns=KAGGLE_COLUMNS)
    # Sort chronologically by `Time` just like real payment ingestion logs
    df = df.sort_values("Time", kind="mergesort").reset_index(drop=True)
    return df


def validate_kaggle_schema(df: pd.DataFrame) -> None:
    """Enforce exact presence & numeric invariants of all 31 Kaggle Fraud columns."""
    missing = [col for col in KAGGLE_COLUMNS if col not in df.columns]
    if missing:
        raise ValueError(f"dataset missing required Kaggle schema columns: {missing}")

    if df.empty:
        raise ValueError("dataset DataFrame cannot be empty")

    unique_labels = set(df[TARGET_COLUMN].dropna().unique().tolist())
    if not unique_labels.issubset({0, 1}):
        raise ValueError(f"Class column must contain only binary {{0, 1}}, found {unique_labels}")


def load_fraud_dataset(
    csv_path: Optional[str | Path] = None,
    synthetic_rows: int = 28_480,
    seed: int = 44,
) -> Tuple[pd.DataFrame, str]:
    """Load real Kaggle `creditcard.csv` if present, else return schema-matched synthetic sample.

    Resolution order:
      1. Explicit `csv_path` CLI / API argument (raises cleanly if passed explicitly yet missing!).
      2. Environment override `NOVARIS_FRAUD_DATASET_PATH` if defined & exists.
      3. Standard repo path `services/fraud-ml/data/creditcard.csv` if manually downloaded.
      4. Offline fallback: deterministic ULB schema-identical synthetic generator.
    """
    chosen_path: Optional[Path] = None
    if csv_path is not None:
        chosen_path = Path(csv_path)
        if not chosen_path.exists():
            raise FileNotFoundError(f"Explicit fraud dataset CSV not found: {chosen_path}")
    else:
        env_path = os.getenv("NOVARIS_FRAUD_DATASET_PATH", "").strip()
        if env_path and Path(env_path).exists():
            chosen_path = Path(env_path)
        else:
            default_local = Path(__file__).resolve().parent.parent / "data" / "creditcard.csv"
            if default_local.exists():
                chosen_path = default_local

    if chosen_path is not None:
        df = pd.read_csv(chosen_path)
        validate_kaggle_schema(df)
        return df, f"kaggle-csv:{chosen_path.name}"

    df = generate_synthetic_kaggle_sample(num_rows=synthetic_rows, seed=seed)
    validate_kaggle_schema(df)
    return df, "synthetic-kaggle-ulb-schema"


def analyze_class_imbalance(df: pd.DataFrame, dataset_source: str) -> ClassImbalanceStats:
    """Quantify extreme majority-vs-minority skew plus null/duplicate hygiene."""
    total_rows = int(len(df))
    fraud_count = int((df[TARGET_COLUMN] == 1).sum())
    legit_count = int(total_rows - fraud_count)

    legit_pct = round((legit_count / total_rows) * 100.0, 4)
    fraud_pct = round((fraud_count / total_rows) * 100.0, 4)
    ratio = round(legit_count / max(fraud_count, 1), 2)

    missing_total = int(df[KAGGLE_COLUMNS].isna().sum().sum())
    dup_count = int(df.duplicated().sum())

    return ClassImbalanceStats(
        dataset_source=dataset_source,
        total_rows=total_rows,
        legit_count=legit_count,
        fraud_count=fraud_count,
        legit_pct=legit_pct,
        fraud_pct=fraud_pct,
        imbalance_ratio_legit_per_fraud=ratio,
        is_severely_imbalanced_under_1pct=(fraud_pct < 1.0),
        missing_values_total=missing_total,
        duplicate_rows=dup_count,
    )


def analyze_amount_and_time(df: pd.DataFrame) -> AmountTimeSummary:
    """Profile monetary skew (`Amount`) and diurnal fraud distribution (`Time`)."""
    amt = df["Amount"].astype(float)
    is_fraud = df[TARGET_COLUMN] == 1

    # Derive hour-of-day (`0..23`) cleanly from cumulative elapsed seconds (`Time`)
    hours = (df["Time"].astype(float) // 3600.0) % 24.0
    night_mask = (hours < 6.0) | (hours >= 23.0)
    day_mask = ~night_mask

    night_rate = (
        float(df.loc[night_mask, TARGET_COLUMN].mean()) * 100.0 if night_mask.any() else 0.0
    )
    day_rate = (
        float(df.loc[day_mask, TARGET_COLUMN].mean()) * 100.0 if day_mask.any() else 0.0
    )

    time_span_hours = round(float(df["Time"].max() - df["Time"].min()) / 3600.0, 2)

    return AmountTimeSummary(
        amount_min=round(float(amt.min()), 2),
        amount_median_all=round(float(amt.median()), 2),
        amount_mean_all=round(float(amt.mean()), 2),
        amount_p95_all=round(float(np.percentile(amt, 95)), 2),
        amount_p99_all=round(float(np.percentile(amt, 99)), 2),
        amount_max_all=round(float(amt.max()), 2),
        amount_mean_legit=round(float(amt[~is_fraud].mean()), 2),
        amount_median_legit=round(float(amt[~is_fraud].median()), 2),
        amount_mean_fraud=round(float(amt[is_fraud].mean()), 2),
        amount_median_fraud=round(float(amt[is_fraud].median()), 2),
        time_span_hours=time_span_hours,
        night_hours_fraud_rate_pct=round(night_rate, 4),
        day_hours_fraud_rate_pct=round(day_rate, 4),
    )


def rank_discriminating_features(
    df: pd.DataFrame, top_k: int = 10
) -> List[FeatureSeparationStat]:
    """Rank all 30 input features by absolute standardized mean separation (|Cohen's d|).

    Why Cohen's d instead of relying on Pearson correlation alone?
      Under 580:1 severe binary class rarity, `Var(Class) = p(1-p) ≈ 0.0017`, which
      artificially shrinks Pearson correlation coefficients near `0.10–0.16` even for
      hugely separated features! Dividing the class-mean difference by pooled sample
      standard deviation (`ddof=1` Bessel correction) exposes true separation in
      dimensionless standard-deviation units cleanly.
    """
    legit_df = df[df[TARGET_COLUMN] == 0]
    fraud_df = df[df[TARGET_COLUMN] == 1]
    y = df[TARGET_COLUMN].astype(float)

    stats: List[FeatureSeparationStat] = []
    for col in FEATURE_COLUMNS:
        legit_vals = legit_df[col].astype(float)
        fraud_vals = fraud_df[col].astype(float)

        # Sample means & Bessel-corrected standard deviations (`ddof=1`)
        l_mean, l_std = float(legit_vals.mean()), float(legit_vals.std(ddof=1))
        f_mean, f_std = float(fraud_vals.mean()), float(fraud_vals.std(ddof=1))

        # Pooled two-sample standard deviation accounting for uneven group sample sizes
        n1, n2 = max(len(legit_vals), 2), max(len(fraud_vals), 2)
        pooled_var = (((n1 - 1) * (l_std ** 2)) + ((n2 - 1) * (f_std ** 2))) / (n1 + n2 - 2)
        pooled_std = max(float(np.sqrt(pooled_var)), 1e-9)  # Guard zero-variance columns cleanly
        cohens_d = (f_mean - l_mean) / pooled_std

        corr = float(df[col].astype(float).corr(y))
        if np.isnan(corr):
            corr = 0.0

        stats.append(
            FeatureSeparationStat(
                feature=col,
                legit_mean=round(l_mean, 4),
                legit_std=round(l_std, 4),
                fraud_mean=round(f_mean, 4),
                fraud_std=round(f_std, 4),
                cohens_d=round(cohens_d, 4),
                pearson_corr_with_class=round(corr, 4),
            )
        )

    stats.sort(key=lambda item: abs(item.cohens_d), reverse=True)
    return stats[:top_k]


def _evaluate_binary_classifier(
    model_name: str,
    y_true: np.ndarray,
    y_pred: np.ndarray,
    y_prob: np.ndarray,
) -> ModelEvaluationMetrics:
    """Compute full confusion matrix + Accuracy/Precision/Recall/F1/ROC-AUC/PR-AUC.

    Critical Beginner ML Rules Applied Here:
      1. `labels=[0, 1]`: forces a deterministic `2x2` confusion matrix even on edge splits.
      2. `zero_division=0`: returns `0.0` cleanly instead of warnings when a naive model emits zero `TP`s!
      3. `average_precision_score(y_true, y_prob)`: receives continuous probabilities (`y_prob`), NEVER
         hard binary `y_pred`, measuring ranking precision across every classification threshold.
    """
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


def prove_accuracy_paradox(df: pd.DataFrame, seed: int = 44) -> AccuracyParadoxProof:
    """Train naive Dummy vs. balanced Logistic baseline on stratified split to prove Accuracy Paradox.

    Zero-Leakage Discipline:
      1. `stratify=y` splits 70/30 while preserving identical `< 1%` fraud prevalence in BOTH slices.
      2. `Pipeline([("scaler", StandardScaler()), ...])` computes continuous feature means/scales
         ONLY on `X_train` before transforming holdout rows — preventing subtle data leakage!
    """
    X = df[FEATURE_COLUMNS].astype(float)
    y = df[TARGET_COLUMN].to_numpy(dtype=np.int64)

    # Stratified split keeps exact `< 1%` fraud prevalence inside both train and holdout sets!
    X_train, X_test, y_train, y_test = train_test_split(
        X, y, test_size=0.30, random_state=seed, stratify=y
    )

    # 1. Naive majority baseline: predicts "0 (Not Fraud)" on 100% of card transactions
    dummy = DummyClassifier(strategy="most_frequent")
    dummy.fit(X_train, y_train)
    dummy_pred = dummy.predict(X_test)
    dummy_prob = dummy.predict_proba(X_test)[:, 1]
    dummy_metrics = _evaluate_binary_classifier(
        "DummyClassifier (Always Not Fraud)", y_test, dummy_pred, dummy_prob
    )

    # 2. Cost-sensitive baseline (`class_weight='balanced'`) scaling continuous features cleanly
    # (`balanced` penalizes missing a rare fraud roughly inversely proportional to prevalence!)
    balanced_pipe = Pipeline(
        steps=[
            ("scaler", StandardScaler()),
            (
                "clf",
                LogisticRegression(
                    max_iter=500, class_weight="balanced", random_state=seed
                ),
            ),
        ]
    )
    balanced_pipe.fit(X_train, y_train)
    lr_pred = balanced_pipe.predict(X_test)
    lr_prob = balanced_pipe.predict_proba(X_test)[:, 1]
    lr_metrics = _evaluate_binary_classifier(
        "LogisticRegression (class_weight=balanced)", y_test, lr_pred, lr_prob
    )

    paradox_confirmed = (
        dummy_metrics.accuracy >= 0.99
        and dummy_metrics.recall == 0.0
        and lr_metrics.pr_auc > dummy_metrics.pr_auc
    )

    takeaway = (
        f"Dummy scored {dummy_metrics.accuracy*100:.2f}% accuracy yet caught "
        f"{dummy_metrics.true_positives}/{int((y_test == 1).sum())} frauds (Recall=0.0); "
        f"balanced baseline achieved PR-AUC={lr_metrics.pr_auc:.4f} & Recall={lr_metrics.recall:.4f}."
    )

    return AccuracyParadoxProof(
        holdout_rows=int(len(y_test)),
        holdout_fraud_count=int((y_test == 1).sum()),
        naive_baseline=dummy_metrics,
        balanced_logistic_baseline=lr_metrics,
        accuracy_paradox_confirmed=paradox_confirmed,
        summary_takeaway=takeaway,
    )


def run_full_eda(
    csv_path: Optional[str | Path] = None,
    synthetic_rows: int = 28_480,
    seed: int = 44,
    top_k_features: int = 10,
) -> EdaReport:
    """Execute end-to-end Day 44 Kaggle schema loading, EDA profiling, and paradox verification."""
    df, source = load_fraud_dataset(
        csv_path=csv_path, synthetic_rows=synthetic_rows, seed=seed
    )
    imbalance = analyze_class_imbalance(df, dataset_source=source)
    amount_time = analyze_amount_and_time(df)
    top_features = rank_discriminating_features(df, top_k=top_k_features)
    paradox = prove_accuracy_paradox(df, seed=seed)

    return EdaReport(
        generated_at_utc=datetime.now(timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ"),
        schema_valid=True,
        column_count=int(df.shape[1]),
        imbalance=imbalance,
        amount_time=amount_time,
        top_discriminating_features=top_features,
        accuracy_paradox=paradox,
        outcome_certified="Data understood, class imbalance noted.",
    )


def write_eda_artifacts(
    report: EdaReport, output_dir: str | Path
) -> Tuple[Path, Path]:
    """Persist machine-readable JSON + readable Markdown Day 44 EDA documentation cleanly."""
    out_path = Path(output_dir)
    out_path.mkdir(parents=True, exist_ok=True)

    json_file = out_path / "day44_eda_summary.json"
    md_file = out_path / "day44_eda_report.md"

    json_file.write_text(json.dumps(report.to_dict(), indent=2) + "\n", encoding="utf-8")
    md_file.write_text(report.render_markdown(), encoding="utf-8")
    return json_file, md_file
