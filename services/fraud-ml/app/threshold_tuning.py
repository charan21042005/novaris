# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 4: FRAUD AI ENGINE (Phase 4, Day 54: Threshold Calibration & Model Tuning)
# FILE: services/fraud-ml/app/threshold_tuning.py
# PURPOSE: scikit-learn Precision-Recall Curve Calibration, Cost-Sensitive Expected
#          Value Analysis, & Verification Against NOVARIS's Blueprint Score Bands
#          (`0-30 APPROVE / 30-70 REVIEW / 70-100 DECLINE`)
# ==============================================================================
#
# 📚 COMPUTER SCIENCE & APPLIED DATA SCIENCE PRIMER FOR BEGINNERS:
#
# 1. WHY IS THRESHOLD CALIBRATION SEPARATE FROM MODEL TRAINING (`Day 46` vs `Day 54`)?
#    Training (`Day 46` XGBoost -> `Day 47` `.onnx`) learns a continuous ranking
#    score `risk_score in [0.0, 100.0]` so frauds rank sharply higher than normal
#    purchases (`ROC-AUC = 0.9825`, `PR-AUC = 0.8452`). However, XGBoost itself
#    never decides what threshold sends a cardholder into **Approve**, **Human Review**,
#    or **Decline** — turning scores into actions is a **business risk decision**!
#
# 2. PRECISION-RECALL CURVE (`Day 54 R1: scikit-learn: Precision-Recall`):
#    Because real fraud sits under `< 1%` (`0.1727%`, `577.9:1` imbalance),
#    `roc_curve` looks deceptively optimistic even with thousands of false alarms.
#    `sklearn.metrics.precision_recall_curve(y_true, y_prob)` plots the exact
#    business trade-off:
#      - **Lower cutoff (`tau = 0.30` / score `30`)**: Higher **Recall** (catches
#        more real fraud!), triggers modest **Human Review** alerts (`30-70` band).
#      - **Higher cutoff (`tau = 0.70` / score `70`)**: Higher **Precision** (fewer
#        innocent cardholders wrongly declined!), stops confident attacks immediately.
#
# 3. WHY THE BLUEPRINT SPEC (`0-30 / 30-70 / 70-100`) MATCHES NOVARIS POSTGRESQL (`Day 5`):
#    Back on Day 5, `migrations/002_fraud_and_features.sql` defined `fraud_reviews`:
#      *"When transactions fall into the ambiguous risk band (Risk Score 30 - 70),
#      they are queued for human analyst review."*
#    Day 54 aligns ML serving (`score_bands.py` + `onnx_serving.py`) directly onto:
#      - **`0–30`** (`[0, 30)`): **`CLEARED`** (`novaris.tx.fraud_cleared` — Auto-Approve)
#      - **`30–70`** (`[30, 70)`): **`REVIEW`** (`novaris.tx.fraud_reviews` — Analyst Queue)
#      - **`70–100`** (`[70, 100]`): **`DECLINED`** (`novaris.tx.declined` — Hard Block)
# ==============================================================================

from __future__ import annotations

from dataclasses import dataclass
from datetime import datetime, timezone
from pathlib import Path
from typing import Any, Dict, List, Optional, Sequence

import numpy as np
from sklearn.metrics import (
    average_precision_score,
    confusion_matrix,
    f1_score,
    precision_recall_curve,
    precision_score,
    recall_score,
    roc_auc_score,
)
from sklearn.model_selection import train_test_split

from app.config import Settings, get_settings
from app.eda import TARGET_COLUMN, load_fraud_dataset
from app.features import KAGGLE_MODEL_FEATURE_ORDER, engineer_tabular_features_batch
from app.onnx_export import load_onnx_session, predict_proba_onnx
from app.score_bands import (
    BLUEPRINT_APPROVE_UPPER,
    BLUEPRINT_DECLINE_LOWER,
    BLUEPRINT_SPEC_ID,
    describe_blueprint_bands,
)
from app.train_baseline import load_xgb_baseline_model


@dataclass(frozen=True)
class ThresholdOperatingPoint:
    """Precision, Recall, F1, Confusion Counts & Business Cost at one probability cutoff."""

    threshold_prob: float
    score_cutoff: float
    novaris_band_role: str
    precision: float
    recall: float
    f1: float
    f2: float
    fpr: float
    alert_rate_pct: float
    tp: int
    fp: int
    tn: int
    fn: int
    net_savings_usd: float


@dataclass(frozen=True)
class ThreeBandPartitionStats:
    """Traffic & Fraud Capture Breakdown Across Blueprint `[0-30) / [30-70) / [70-100]` Bands."""

    approve_count: int
    approve_pct_traffic: float
    approve_frauds_missed: int
    review_count: int
    review_pct_traffic: float
    review_frauds_caught: int
    review_false_positives: int
    decline_count: int
    decline_pct_traffic: float
    decline_frauds_caught: int
    decline_false_positives: int
    decline_precision: float
    combined_fraud_recall: float
    combined_review_plus_decline_frauds: int
    total_frauds_in_split: int
    total_transactions_in_split: int


@dataclass(frozen=True)
class Day54ThresholdReport:
    """Complete Serializable Day 54 Precision-Recall & Blueprint Score-Band Audit Artifact."""

    generated_utc: str
    dataset_source: str
    total_dedup_rows: int
    holdout_rows: int
    holdout_frauds: int
    holdout_fraud_prevalence_pct: float
    spec_id: str
    approve_upper_threshold: float
    decline_lower_threshold: float
    matches_blueprint_0_30_70_100: bool
    blueprint_bands: Dict[str, Any]
    onnx_pr_auc: float
    onnx_roc_auc: float
    xgb_vs_onnx_flips_at_30: int
    xgb_vs_onnx_flips_at_70: int
    max_abs_prob_diff_xgb_vs_onnx: float
    max_f1_threshold_prob: float
    max_f1_score: float
    max_f2_threshold_prob: float
    max_f2_score: float
    brier_score_onnx: float
    pr_curve_samples: List[Dict[str, float]]
    threshold_sweep: List[ThresholdOperatingPoint]
    three_band_partition: ThreeBandPartitionStats


def evaluate_threshold_point(
    y_true: np.ndarray,
    y_prob: np.ndarray,
    threshold_prob: float,
    *,
    role_label: str = "Calibration Point",
    avg_fraud_loss_usd: float = 125.0,
    fp_friction_cost_usd: float = 15.0,
) -> ThresholdOperatingPoint:
    """Compute exact confusion matrix, Precision/Recall/F1/F2 & Net EV savings at cutoff `tau`."""
    tau = float(threshold_prob)
    y_pred = (y_prob >= tau).astype(np.int64)
    tn, fp, fn, tp = confusion_matrix(y_true, y_pred, labels=[0, 1]).ravel()

    prec = float(precision_score(y_true, y_pred, zero_division=0))
    rec = float(recall_score(y_true, y_pred, zero_division=0))
    f1 = float(f1_score(y_true, y_pred, zero_division=0))
    denom_f2 = 4.0 * prec + rec
    f2 = float((5.0 * prec * rec) / denom_f2) if denom_f2 > 0.0 else 0.0
    fpr = float(fp) / float(max(fp + tn, 1))
    alert_rate = float(tp + fp) / float(max(len(y_true), 1)) * 100.0
    # Net financial savings vs zero-defense baseline (`tp` prevented - `fp` friction):
    net_savings = float(tp) * avg_fraud_loss_usd - float(fp) * fp_friction_cost_usd

    return ThresholdOperatingPoint(
        threshold_prob=round(tau, 4),
        score_cutoff=round(tau * 100.0, 2),
        novaris_band_role=role_label,
        precision=round(prec, 6),
        recall=round(rec, 6),
        f1=round(f1, 6),
        f2=round(f2, 6),
        fpr=round(fpr, 6),
        alert_rate_pct=round(alert_rate, 4),
        tp=int(tp),
        fp=int(fp),
        tn=int(tn),
        fn=int(fn),
        net_savings_usd=round(net_savings, 2),
    )


def partition_three_blueprint_bands(
    y_true: np.ndarray,
    y_prob: np.ndarray,
    *,
    approve_upper: float = BLUEPRINT_APPROVE_UPPER,
    decline_lower: float = BLUEPRINT_DECLINE_LOWER,
) -> ThreeBandPartitionStats:
    """Partition predictions into Blueprint `[0-30) APPROVE / [30-70) REVIEW / [70-100] DECLINE`."""
    scores = np.clip(y_prob * 100.0, 0.0, 100.0)
    mask_approve = scores < float(approve_upper)
    mask_review = (scores >= float(approve_upper)) & (scores < float(decline_lower))
    mask_decline = scores >= float(decline_lower)

    total = max(len(y_true), 1)
    total_frauds = int(np.sum(y_true == 1))

    app_cnt = int(np.sum(mask_approve))
    app_missed = int(np.sum(y_true[mask_approve] == 1))

    rev_cnt = int(np.sum(mask_review))
    rev_caught = int(np.sum(y_true[mask_review] == 1))
    rev_fp = int(np.sum(y_true[mask_review] == 0))

    dec_cnt = int(np.sum(mask_decline))
    dec_caught = int(np.sum(y_true[mask_decline] == 1))
    dec_fp = int(np.sum(y_true[mask_decline] == 0))
    dec_prec = float(dec_caught) / float(max(dec_cnt, 1))

    combined_caught = rev_caught + dec_caught
    combined_recall = float(combined_caught) / float(max(total_frauds, 1))

    return ThreeBandPartitionStats(
        approve_count=app_cnt,
        approve_pct_traffic=round(app_cnt / total * 100.0, 4),
        approve_frauds_missed=app_missed,
        review_count=rev_cnt,
        review_pct_traffic=round(rev_cnt / total * 100.0, 4),
        review_frauds_caught=rev_caught,
        review_false_positives=rev_fp,
        decline_count=dec_cnt,
        decline_pct_traffic=round(dec_cnt / total * 100.0, 4),
        decline_frauds_caught=dec_caught,
        decline_false_positives=dec_fp,
        decline_precision=round(dec_prec, 6),
        combined_fraud_recall=round(combined_recall, 6),
        combined_review_plus_decline_frauds=combined_caught,
        total_frauds_in_split=total_frauds,
        total_transactions_in_split=int(len(y_true)),
    )


def run_day54_threshold_calibration(
    *,
    csv_path: Optional[str | Path] = None,
    synthetic_rows: int = 28_480,
    seed: int = 46,
    sweep_cutoffs: Sequence[float] = (0.05, 0.10, 0.20, 0.30, 0.40, 0.50, 0.60, 0.70, 0.80, 0.90, 0.95),
    settings: Optional[Settings] = None,
) -> Day54ThresholdReport:
    """Calibrate NOVARIS decision thresholds on holdout Kaggle scores via `scikit-learn` PR curves."""
    cfg = settings or get_settings()
    raw_df, source_label = load_fraud_dataset(
        csv_path=csv_path,
        synthetic_rows=synthetic_rows,
        seed=seed,
    )
    feat_df = engineer_tabular_features_batch(raw_df, deduplicate=True)
    X = feat_df[list(KAGGLE_MODEL_FEATURE_ORDER)].astype(np.float64)
    y = feat_df[TARGET_COLUMN].to_numpy(dtype=np.int64)

    _, X_test, _, y_test = train_test_split(
        X, y, test_size=0.30, random_state=seed, stratify=y
    )
    # Cast unseen holdout features once into C-contiguous `float32` so C++ ORT avoids runtime strides/copies:
    X_test_f32 = np.ascontiguousarray(X_test.to_numpy(dtype=np.float32))

    # Score unseen holdout payments via BOTH serialized C++ ONNX (`float32`) and reference XGBoost (`float64`):
    onnx_sess = load_onnx_session(Path(cfg.onnx_model_path))
    _, probs_onnx = predict_proba_onnx(onnx_sess, X_test_f32)
    xgb_model = load_xgb_baseline_model(Path(cfg.shap_model_path))
    probs_xgb = xgb_model.predict_proba(X_test)[:, 1]

    # Critical IEEE-754 Parity Audit: Confirm `float64 -> float32` ONNX conversion flips ZERO business
    # decisions on EITHER `0.30` (`REVIEW` entry) OR `0.70` (`DECLINED` entry) across all 85,118 holdouts!
    max_prob_diff = float(np.max(np.abs(probs_onnx - probs_xgb)))
    flips_30 = int(np.sum((probs_onnx >= 0.30) != (probs_xgb >= 0.30)))
    flips_70 = int(np.sum((probs_onnx >= 0.70) != (probs_xgb >= 0.70)))

    # R1 Core: scikit-learn Precision-Recall curve across every unique threshold (`N_thresh <= 85,118`).
    # Note for beginners: `precision_recall_curve` appends an extra sentinel `(precision=1.0, recall=0.0)`
    # endpoint with NO corresponding threshold, so `len(pr_prec) == len(pr_thresh) + 1`.
    pr_prec, pr_rec, pr_thresh = precision_recall_curve(y_test, probs_onnx)
    pr_auc = float(average_precision_score(y_test, probs_onnx))
    roc_auc = float(roc_auc_score(y_test, probs_onnx))
    brier = float(np.mean((probs_onnx - y_test) ** 2))

    # Drop the trailing synthetic `(1.0, 0.0)` sentinel so arrays align 1-to-1 with `pr_thresh` before `argmax`:
    p_cut = pr_prec[:-1]
    r_cut = pr_rec[:-1]
    f1_arr = np.where((p_cut + r_cut) > 0, (2.0 * p_cut * r_cut) / (p_cut + r_cut), 0.0)
    f2_arr = np.where((4.0 * p_cut + r_cut) > 0, (5.0 * p_cut * r_cut) / (4.0 * p_cut + r_cut), 0.0)
    idx_f1 = int(np.argmax(f1_arr))
    idx_f2 = int(np.argmax(f2_arr))

    # Subsample 80 monotonic points for compact JSON serialization & charting
    step_idx = np.linspace(0, max(len(pr_thresh) - 1, 0), min(80, max(len(pr_thresh), 1)), dtype=int)
    pr_curve_samples = [
        {
            "threshold": round(float(pr_thresh[i]), 6),
            "precision": round(float(pr_prec[i]), 6),
            "recall": round(float(pr_rec[i]), 6),
        }
        for i in step_idx
    ] if len(pr_thresh) > 0 else []

    role_map = {
        0.30: "BLUEPRINT_REVIEW_START (30-70)",
        0.50: "DEFAULT_SIGMOID_MIDPOINT (50)",
        0.70: "BLUEPRINT_DECLINE_START (70-100)",
        0.90: "PRE_TUNING_LEGACY_DECLINE (90)",
    }
    sweep_points = [
        evaluate_threshold_point(
            y_test,
            probs_onnx,
            tau,
            role_label=role_map.get(round(float(tau), 2), "Operating Sweep"),
        )
        for tau in sweep_cutoffs
    ]

    band_stats = partition_three_blueprint_bands(
        y_test,
        probs_onnx,
        approve_upper=cfg.approve_upper_threshold,
        decline_lower=cfg.decline_lower_threshold,
    )

    exact_bp = (
        abs(cfg.approve_upper_threshold - BLUEPRINT_APPROVE_UPPER) < 1e-9
        and abs(cfg.decline_lower_threshold - BLUEPRINT_DECLINE_LOWER) < 1e-9
    )

    return Day54ThresholdReport(
        generated_utc=datetime.now(timezone.utc).isoformat(),
        dataset_source=source_label,
        total_dedup_rows=int(len(feat_df)),
        holdout_rows=int(len(y_test)),
        holdout_frauds=int(np.sum(y_test == 1)),
        holdout_fraud_prevalence_pct=round(float(np.mean(y_test == 1) * 100.0), 4),
        spec_id=BLUEPRINT_SPEC_ID,
        approve_upper_threshold=cfg.approve_upper_threshold,
        decline_lower_threshold=cfg.decline_lower_threshold,
        matches_blueprint_0_30_70_100=exact_bp,
        blueprint_bands=describe_blueprint_bands(cfg.approve_upper_threshold, cfg.decline_lower_threshold),
        onnx_pr_auc=round(pr_auc, 6),
        onnx_roc_auc=round(roc_auc, 6),
        xgb_vs_onnx_flips_at_30=flips_30,
        xgb_vs_onnx_flips_at_70=flips_70,
        max_abs_prob_diff_xgb_vs_onnx=max_prob_diff,
        max_f1_threshold_prob=round(float(pr_thresh[idx_f1]), 6) if len(pr_thresh) else 0.50,
        max_f1_score=round(float(f1_arr[idx_f1]), 6) if len(f1_arr) else 0.0,
        max_f2_threshold_prob=round(float(pr_thresh[idx_f2]), 6) if len(pr_thresh) else 0.30,
        max_f2_score=round(float(f2_arr[idx_f2]), 6) if len(f2_arr) else 0.0,
        brier_score_onnx=round(brier, 8),
        pr_curve_samples=pr_curve_samples,
        threshold_sweep=sweep_points,
        three_band_partition=band_stats,
    )
