# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 4: FRAUD AI ENGINE (Phase 4, Day 46: Baseline XGBoost Training Engine)
# FILE: services/fraud-ml/app/train_baseline.py
# PURPOSE: Train, Benchmark & Persist a Reproducible Non-Linear XGBoost Baseline
# ==============================================================================
#
# 📚 COMPUTER SCIENCE & GRADIENT BOOSTING THEORY FOR BEGINNERS:
#
# 1. WHY MOVE FROM LOGISTIC REGRESSION (DAY 44) TO XGBOOST (DAY 46)?
#    On Day 44, our cost-sensitive Logistic Regression model caught `91.22%` of
#    frauds (`135 / 148`), YET triggered `1,942` False Positives (`Precision = 0.0650`)!
#    Why? Logistic Regression draws ONE flat hyperplane across 30+ dimensions:
#      p = sigmoid(w0 + w1*V1 + ... + w_amt*Amount)
#    In reality, financial fraud occupies multiple non-linear islands:
#      - Island A: `$0.00` carding probe + midnight hour (`is_night_window = 1`)
#      - Island B: Large drain (`Amount > $1,000`) + extreme negative `V14 / V17`
#    **XGBoost** builds an additive ensemble of sequential decision trees:
#      F_M(x) = f_0 + eta * sum_{m=1..M} f_m(x)
#    where each tree `f_m(x)` explicitly splits rectangular boxes around residual
#    mistakes left behind by trees `1 .. m-1`!
#
# 2. SECOND-ORDER NEWTON OPTIMIZATION & REGULARIZED SPLIT GAIN:
#    Instead of noisy vanilla gradient descent alone, XGBoost fits BOTH first-order
#    gradients `g_i = p_i - y_i` AND second-order Hessians `h_i = p_i * (1 - p_i)`:
#      Gain = 0.5 * [G_L^2/(H_L + lambda) + G_R^2/(H_R + lambda) - (G^2/(H + lambda))] - gamma
#    Tree splits fire ONLY when purity improvement clears L2 (`lambda`) & complexity
#    (`gamma`) penalties — eliminating runaway overfitting!
#
# 3. DAY 46 DISCIPLINE ("GET A REAL NUMBER BEFORE OPTIMIZING ANYTHING"):
#    We train TWO clean XGBoost configurations atop Day 45's deduplicated `37`-feature
#    Kaggle matrix (`283,726` rows) alongside Day 44's `Dummy` & `Logistic` baselines
#    on the EXACT same stratified split (`random_state=46`, zero test leakage):
#      a) `XGBClassifier (Baseline Default, scale_pos_weight=1.0)` — crisp precision-focused
#         baseline using out-of-the-box `n_estimators=100, max_depth=5, lr=0.1`.
#      b) `XGBClassifier (Balanced scale_pos_weight = n_neg_train / n_pos_train)` —
#         reveals how cost-sensitive weighting shifts the Precision vs. Recall frontier!
# ==============================================================================

from __future__ import annotations

from dataclasses import asdict, dataclass
from datetime import datetime, timezone
import json
from pathlib import Path
import time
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
from xgboost import XGBClassifier

from app.eda import ModelEvaluationMetrics, TARGET_COLUMN, load_fraud_dataset
from app.features import (
    FEATURE_STORE_VERSION,
    KAGGLE_MODEL_FEATURE_ORDER,
    engineer_tabular_features_batch,
    schema_fingerprint,
)


# ==============================================================================
# 1. IMMUTABLE DATA CONTRACTS FOR DAY 46 BASELINE METRICS & ARTIFACTS
# ==============================================================================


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


@dataclass(frozen=True)
class FeatureGainEntry:
    """Single feature importance ranked cleanly by XGBoost average split `gain`."""

    rank: int
    feature: str
    gain_importance: float
    weight_splits: float

    def to_dict(self) -> Dict[str, Any]:
        return asdict(self)


@dataclass(frozen=True)
class XGBoostBaselineReport:
    """Complete reproducible record of Day 46 baseline training & benchmark comparison."""

    day: int
    generated_at_utc: str
    dataset_source: str
    feature_store_version: str
    schema_sha256: str
    feature_count: int
    raw_rows: int
    deduplicated_rows: int
    train_rows: int
    test_rows: int
    train_frauds: int
    test_frauds: int
    computed_scale_pos_weight: float
    hyperparameters: Dict[str, Any]
    xgb_train_time_ms: float
    xgb_batch_infer_ms: float
    xgb_per_tx_infer_ms: float
    dummy_baseline: ModelEvaluationMetrics
    logistic_baseline: ModelEvaluationMetrics
    xgb_default_baseline: ModelEvaluationMetrics
    xgb_weighted_baseline: ModelEvaluationMetrics
    threshold_sweep: List[ThresholdOperatingPoint]
    top_gain_features: List[FeatureGainEntry]
    model_artifact_path: str
    model_size_bytes: int
    outcome_certified: str

    def to_dict(self) -> Dict[str, Any]:
        """Convert nested immutable dataclasses cleanly into JSON-serializable primitives."""
        payload = asdict(self)
        return payload


# ==============================================================================
# 2. METRICS, THRESHOLD SWEEP & DETERMINISTIC MODEL ARTIFACT HELPERS
# ==============================================================================


def evaluate_predictions(
    model_name: str,
    y_true: np.ndarray,
    y_pred: np.ndarray,
    y_prob: np.ndarray,
) -> ModelEvaluationMetrics:
    """Evaluate binary fraud predictions cleanly using imbalanced-aware ML metrics."""
    # Always pass `labels=[0, 1]` so even all-zero predictions (e.g. DummyClassifier)
    # return a guaranteed 2x2 matrix `[TN, FP, FN, TP]` instead of shrinking to 1x1!
    tn, fp, fn, tp = confusion_matrix(y_true, y_pred, labels=[0, 1]).ravel()
    return ModelEvaluationMetrics(
        model_name=model_name,
        # Note: Accuracy (`99.83%+`) is logged only for reference — PR-AUC & Precision rule <1% fraud!
        accuracy=round(float(accuracy_score(y_true, y_pred)), 6),
        # `zero_division=0` prevents sklearn warnings when a blind baseline flags zero positives.
        precision=round(float(precision_score(y_true, y_pred, zero_division=0)), 4),
        recall=round(float(recall_score(y_true, y_pred, zero_division=0)), 4),
        f1=round(float(f1_score(y_true, y_pred, zero_division=0)), 4),
        # Both AUCs consume continuous probability estimates (`y_prob`), evaluating ALL cutoffs at once!
        roc_auc=round(float(roc_auc_score(y_true, y_prob)), 4),
        pr_auc=round(float(average_precision_score(y_true, y_prob)), 4),
        true_negatives=int(tn),
        false_positives=int(fp),
        false_negatives=int(fn),
        true_positives=int(tp),
    )


def evaluate_threshold_sweep(
    y_true: np.ndarray,
    y_prob: np.ndarray,
    thresholds: Tuple[float, ...] = (0.20, 0.50, 0.70, 0.90),
) -> List[ThresholdOperatingPoint]:
    """Sweep decision boundaries cleanly matching NOVARIS CLEARED / REVIEW / DECLINED tiers."""
    # Maps numeric probability cutoffs (`0.0..1.0`) to NOVARIS risk policy tiers (`ADR-0011`, `0..100` scale).
    band_labels = {
        0.20: "Aggressive Capture (Low Cutoff)",
        0.50: "Standard Classifier Cutoff",
        0.70: "NOVARIS Human Review Gate (`>= 70`)",
        0.90: "NOVARIS Auto-Decline Gate (`>= 90`)",
    }
    points: List[ThresholdOperatingPoint] = []
    for thr in thresholds:
        # Vectorized cutoff: convert continuous risk probabilities into binary hard decisions `{0, 1}`.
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
                # Total alerts (`TP + FP`) directly measures compliance analyst workload queue volume!
                alert_volume=int(fp + tp),
            )
        )
    return points


def _extract_top_gain_features(
    model: XGBClassifier,
    feature_names: Tuple[str, ...],
    top_k: int = 10,
) -> List[FeatureGainEntry]:
    """Extract learned split gain & frequency directly from the trained XGBoost Booster."""
    # Drop down to native C++ `xgb.Booster` handle to inspect internal split statistics:
    #   - `gain`:   mean log-loss reduction per split (TRUE predictive signal contribution)
    #   - `weight`: number of times a feature was selected across all 100 trees (split count)
    booster = model.get_booster()
    gain_scores = booster.get_score(importance_type="gain")
    weight_scores = booster.get_score(importance_type="weight")

    # Map both raw feature names AND fallback `f0..f36` keys safely
    # (XGBoost uses column names for DataFrames, or `f{idx}` when trained on raw NumPy arrays / ONNX!)
    ranked_raw: List[Tuple[str, float, float]] = []
    for idx, feat in enumerate(feature_names):
        fallback_key = f"f{idx}"
        g_val = float(gain_scores.get(feat, gain_scores.get(fallback_key, 0.0)))
        w_val = float(weight_scores.get(feat, weight_scores.get(fallback_key, 0.0)))
        ranked_raw.append((feat, g_val, w_val))

    # Sort descending by average `gain` so the strongest split anchors sit at Rank #1 (`V14`)!
    ranked_raw.sort(key=lambda item: item[1], reverse=True)
    return [
        FeatureGainEntry(
            rank=rank,
            feature=feat,
            gain_importance=round(gain_val, 4),
            weight_splits=round(weight_val, 1),
        )
        for rank, (feat, gain_val, weight_val) in enumerate(ranked_raw[:top_k], start=1)
    ]


def save_xgb_baseline_model(
    model: XGBClassifier,
    model_path: Path,
    *,
    report_metadata: Optional[Dict[str, Any]] = None,
) -> int:
    """Persist XGBoost booster deterministically in native JSON + schema sidecar metadata."""
    model_path.parent.mkdir(parents=True, exist_ok=True)
    # Save native JSON representation (`get_booster().save_model`) consumed by Day 47 ONNX & Day 51 SHAP.
    # NEVER use Python `pickle` here: pickle opens CWE-502 code-execution risks & breaks across upgrades!
    model.get_booster().save_model(str(model_path))

    if report_metadata is not None:
        # Pair the weights with an adjacent `.meta.json` locking the exact 37-column SHA-256 fingerprint.
        meta_path = model_path.with_suffix(".meta.json")
        meta_path.write_text(json.dumps(report_metadata, indent=2) + "\n", encoding="utf-8")

    return int(model_path.stat().st_size)


def load_xgb_baseline_model(model_path: Path) -> XGBClassifier:
    """Reload serialized Day 46 XGBoost baseline cleanly from disk for inference verification."""
    if not model_path.exists():
        raise FileNotFoundError(f"XGBoost baseline model artifact not found: {model_path}")
    clf = XGBClassifier()
    clf.load_model(str(model_path))
    return clf


# ==============================================================================
# 3. CORE END-TO-END BASELINE TRAINING ORCHESTRATOR
# ==============================================================================


def train_and_evaluate_xgb_baseline(
    *,
    csv_path: Optional[str | Path] = None,
    synthetic_rows: int = 28_480,
    seed: int = 46,
    n_estimators: int = 100,
    max_depth: int = 5,
    learning_rate: float = 0.1,
    eval_threshold: float = 0.50,
    model_out_path: Optional[Path] = None,
) -> Tuple[XGBoostBaselineReport, XGBClassifier]:
    """Train Day 46 baseline XGBoost models atop Day 45 deduplicated engineered features.

    Workflow Integrity Guarantees:
      1. Deduplicates exact identical rows BEFORE `train_test_split` (`1,081` Kaggle dupes
         removed so zero duplicate transactions cross the train/test barrier!).
      2. Stratified 70/30 split keeps identical `< 1%` fraud rate in train & holdout.
      3. Computes `scale_pos_weight = n_neg_train / n_pos_train` ONLY from `y_train`!
      4. Benchmarks ALL 4 tiers side-by-side (`Dummy`, `Balanced Logistic`, `XGB Default`,
         `XGB Weighted`) on the exact same holdout set!
    """
    # Step 1: Load genuine Kaggle `creditcard.csv` (or clean synthetic schema if CSV omitted in tests)
    raw_df, source_label = load_fraud_dataset(
        csv_path=csv_path,
        synthetic_rows=synthetic_rows,
        seed=seed,
    )
    raw_rows = len(raw_df)

    # Step 2: Apply Day 45 finalized feature pipeline CLEANLY (`deduplicate=True`) -> 37 ordered columns.
    # CRITICAL LEAKAGE BARRIER: Deduplicating BEFORE `train_test_split` drops 1,081 duplicate swipes
    # so identical transactions NEVER sit in both Train & Test splits!
    feat_df = engineer_tabular_features_batch(raw_df, deduplicate=True)
    dedup_rows = len(feat_df)

    # Lock exact canonical column ordering (`Time, V1..V28, Amount, 7 engineered`) + float64 matrix
    feature_cols = list(KAGGLE_MODEL_FEATURE_ORDER)
    X = feat_df[feature_cols].astype(np.float64)
    y = feat_df[TARGET_COLUMN].to_numpy(dtype=np.int64)

    # Step 3: Stratified 70/30 split preserves identical ~0.1667% fraud prevalence across train & holdout.
    X_train, X_test, y_train, y_test = train_test_split(
        X, y, test_size=0.30, random_state=seed, stratify=y
    )

    train_frauds = int(y_train.sum())
    train_legits = int(len(y_train) - train_frauds)
    test_frauds = int(y_test.sum())
    # Step 4: Cost-sensitive ratio derived STRICTLY on training partition (`~599.02`) — zero test snooping!
    scale_pos_weight = float(train_legits) / float(max(train_frauds, 1))

    # --------------------------------------------------------------------------
    # BENCHMARK TIER 1: Naive Blind Majority Baseline ("Always Predict 0 Legit")
    # --------------------------------------------------------------------------
    # Proves visually why raw 99.83% Accuracy is worthless when Recall = 0.0000!
    dummy = DummyClassifier(strategy="most_frequent")
    dummy.fit(X_train, y_train)
    dummy_metrics = evaluate_predictions(
        "DummyClassifier (Always Not Fraud)",
        y_test,
        dummy.predict(X_test),
        dummy.predict_proba(X_test)[:, 1],
    )

    # --------------------------------------------------------------------------
    # BENCHMARK TIER 2: Day 44 Linear Reference (`Pipeline` Prevents Scaling Leakage)
    # --------------------------------------------------------------------------
    # StandardScaler computes mean/std inside `X_train` ONLY; LogisticRegression draws ONE linear plane.
    logistic_pipe = Pipeline(
        [
            ("scaler", StandardScaler()),
            ("clf", LogisticRegression(max_iter=500, class_weight="balanced", random_state=seed)),
        ]
    )
    logistic_pipe.fit(X_train, y_train)
    logistic_metrics = evaluate_predictions(
        "LogisticRegression (class_weight=balanced)",
        y_test,
        logistic_pipe.predict(X_test),
        logistic_pipe.predict_proba(X_test)[:, 1],
    )

    # --------------------------------------------------------------------------
    # BENCHMARK TIER 3: Day 46 Primary Baseline (`XGBoost Default`, `spw=1.0`, `hist`)
    # --------------------------------------------------------------------------
    # - `tree_method="hist"`: buckets 37 numeric columns into 256 bins once up front (~8.9s train!).
    # - `subsample=0.8 / colsample_bytree=0.8`: reduces tree correlation & stabilizes generalization.
    # - `eval_metric="aucpr"`: tracks Precision-Recall AUC directly matched to <1% fraud.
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

    # Measure high-resolution monotonic wall latency (`perf_counter_ns`) for reproducible MLOps tracking
    train_start_ns = time.perf_counter_ns()
    xgb_default.fit(X_train, y_train)
    xgb_train_ms = (time.perf_counter_ns() - train_start_ns) / 1_000_000.0

    infer_start_ns = time.perf_counter_ns()
    xgb_def_prob = xgb_default.predict_proba(X_test)[:, 1]
    xgb_batch_infer_ms = (time.perf_counter_ns() - infer_start_ns) / 1_000_000.0
    xgb_per_tx_ms = xgb_batch_infer_ms / float(max(len(X_test), 1))

    xgb_def_pred = (xgb_def_prob >= eval_threshold).astype(np.int64)
    xgb_def_metrics = evaluate_predictions(
        f"XGBoost Baseline (n={n_estimators}, depth={max_depth}, spw=1.0)",
        y_test,
        xgb_def_pred,
        xgb_def_prob,
    )

    # --------------------------------------------------------------------------
    # BENCHMARK TIER 4: Cost-Sensitive `XGBoost Weighted` (`scale_pos_weight = neg/pos`)
    # --------------------------------------------------------------------------
    # Multiplies positive gradients & Hessians by `599.02` so rare frauds weigh as heavily as 599 legits!
    xgb_weighted = XGBClassifier(**xgb_params, scale_pos_weight=round(scale_pos_weight, 4))
    xgb_weighted.fit(X_train, y_train)
    xgb_w_prob = xgb_weighted.predict_proba(X_test)[:, 1]
    xgb_w_pred = (xgb_w_prob >= eval_threshold).astype(np.int64)
    xgb_w_metrics = evaluate_predictions(
        f"XGBoost Weighted (scale_pos_weight={scale_pos_weight:.1f})",
        y_test,
        xgb_w_pred,
        xgb_w_prob,
    )

    # Evaluate calibrated primary XGBoost across 4 NOVARIS operating thresholds & inspect Gain leaders
    sweep = evaluate_threshold_sweep(y_test, xgb_def_prob)
    top_gains = _extract_top_gain_features(xgb_default, KAGGLE_MODEL_FEATURE_ORDER, top_k=10)

    # Persist primary baseline weights cleanly for Day 47 `.onnx` serialization
    default_model_path = (
        model_out_path
        if model_out_path is not None
        else Path(__file__).resolve().parent.parent / "models" / "xgb_fraud_baseline_v1.json"
    )
    meta_sidecar = {
        "day": 46,
        "feature_store_version": FEATURE_STORE_VERSION,
        "schema_sha256": schema_fingerprint(),
        "feature_names": list(KAGGLE_MODEL_FEATURE_ORDER),
        "hyperparameters": {**xgb_params, "scale_pos_weight": 1.0},
        "holdout_metrics": asdict(xgb_def_metrics),
    }
    model_size = save_xgb_baseline_model(
        xgb_default,
        default_model_path,
        report_metadata=meta_sidecar,
    )

    report = XGBoostBaselineReport(
        day=46,
        generated_at_utc=datetime.now(timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ"),
        dataset_source=source_label,
        feature_store_version=FEATURE_STORE_VERSION,
        schema_sha256=schema_fingerprint(),
        feature_count=len(KAGGLE_MODEL_FEATURE_ORDER),
        raw_rows=int(raw_rows),
        deduplicated_rows=int(dedup_rows),
        train_rows=int(len(X_train)),
        test_rows=int(len(X_test)),
        train_frauds=train_frauds,
        test_frauds=test_frauds,
        computed_scale_pos_weight=round(scale_pos_weight, 2),
        hyperparameters={**xgb_params, "eval_threshold": eval_threshold},
        xgb_train_time_ms=round(xgb_train_ms, 2),
        xgb_batch_infer_ms=round(xgb_batch_infer_ms, 2),
        xgb_per_tx_infer_ms=round(xgb_per_tx_ms, 6),
        dummy_baseline=dummy_metrics,
        logistic_baseline=logistic_metrics,
        xgb_default_baseline=xgb_def_metrics,
        xgb_weighted_baseline=xgb_w_metrics,
        threshold_sweep=sweep,
        top_gain_features=top_gains,
        model_artifact_path=default_model_path.name,
        model_size_bytes=model_size,
        outcome_certified="Precision/recall/AUC baseline recorded.",
    )
    return report, xgb_default
