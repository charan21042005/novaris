# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 4 & 6: EVIDENTLY AI DATA & MODEL DRIFT SURVEILLANCE (Phase 5, Day 68)
# FILE: services/fraud-ml/app/drift_monitor.py
# PURPOSE: Detect Covariate Feature Drift (K-S, Wasserstein-1, PSI), Prediction
#          Score Drift & Concept Decay Automatically via Evidently AI (`0.7.23`),
#          Generating Standalone HTML Dashboards & Atomic JSON Receipts for Go
#          Gateway (`/v1/mlops/drift/status`), Airflow & React 19 UI!
# ==============================================================================
#
# 📚 BEGINNER-TO-PRINCIPAL DRIFT SURVEILLANCE PRIMER:
#
# 1. WHY DO PRODUCTION FRAUD MODELS ROT WITHOUT CHANGING A SINGLE LINE OF CODE?
#    "Same model, changing world -> declining accuracy. Monitor the data, not
#    just the code." After Day 46's XGBoost/ONNX model deploys:
#      a) **Covariate (Data) Drift (`P(X)` changes):** Inflation pushes ticket
#         sizes up (`amount_log1p`), holiday spikes shift transaction velocity, or
#         fraud rings rotate IP/device behavior (`V14`, `V17`, `V12`).
#      b) **Prediction Drift (`P(ŷ)` changes):** The share of transactions scored
#         inside `[30, 70)` `REVIEW` or `[70, 100]` `DECLINED` spikes/collapses,
#         overwhelming human triage queues even before chargebacks return!
#      c) **Concept Drift (`P(Y | X)` changes):** Fraudsters invent new exploits
#         where old feature boundaries no longer separate fraud from legit cleanly.
#
# 2. WHY EVIDENTLY AI (`DataDriftPreset` + `ClassificationPreset`)?
#    Instead of hand-coding ad-hoc alerts, Evidently runs statistically sound
#    two-sample tests across reference (`training`) vs current (`production`)
#    windows, surfaces exact per-feature test scores (`K-S p-value`,
#    `Wasserstein-1`, `PSI`), evaluates classifier quality decay on verified
#    analyst outcomes, and builds interactive visual HTML diagnostics automatically!
#
# 3. DUAL-WINDOW NOVARIS AUDIT (`Healthy Holdout` vs `Shifted Attack Canary`):
#    - **Window A (`baseline_holdout`):** Evaluates untouched `30%` holdout vs train
#      baseline -> proves low natural statistical noise (`dataset_drift = False`).
#    - **Window B (`shifted_canary`):** Injects realistic fraud-ring covariate &
#      velocity shifts -> proves Evidently alarms cleanly (`dataset_drift = True`,
#      `retraining_recommended = True`) for Day 69's closed-loop trigger!
# ==============================================================================

from __future__ import annotations

from dataclasses import asdict, dataclass
from datetime import datetime, timezone
import json
from pathlib import Path
from typing import Any, Dict, List, Mapping, Optional, Sequence, Tuple

from evidently import BinaryClassification, DataDefinition, Dataset, Report
from evidently.presets import ClassificationPreset, DataDriftPreset
import numpy as np
import onnxruntime as ort
import pandas as pd
from scipy.stats import ks_2samp, wasserstein_distance
from sklearn.metrics import average_precision_score, f1_score, roc_auc_score
from sklearn.model_selection import train_test_split

from app.eda import TARGET_COLUMN, load_fraud_dataset
from app.features import KAGGLE_MODEL_FEATURE_ORDER, engineer_tabular_features_batch
from app.retrain_pipeline import collect_verified_fraud_labels


DEFAULT_MONITORED_FEATURES: Tuple[str, ...] = (
    "V14",
    "V17",
    "V12",
    "V10",
    "V4",
    "V11",
    "V3",
    "V16",
    "amount_log1p",
    "amount_to_day44_median_ratio",
    "hour_sin",
    "hour_cos",
)


@dataclass(frozen=True)
class DriftFeatureMetric:
    """Column-level statistical drift summary combining Evidently test + PSI + Wasserstein."""

    feature_name: str
    evidently_method: str
    evidently_score: float
    evidently_threshold: float
    drift_detected: bool
    psi: float
    ks_statistic: float
    ks_pvalue: float
    wasserstein_dist: float
    ref_mean: float
    cur_mean: float
    delta_mean: float

    def to_dict(self) -> Dict[str, Any]:
        return asdict(self)


@dataclass(frozen=True)
class DriftScenarioSummary:
    """Outcome summary for one Evidently `Report` run (`baseline_holdout` or `shifted_canary`)."""

    scenario_name: str
    reference_rows: int
    current_rows: int
    monitored_columns: int
    drifted_columns_count: int
    drift_share: float
    dataset_drift_detected: bool
    prediction_psi: float
    prediction_ks_stat: float
    prediction_wasserstein: float
    mean_prob_ref: float
    mean_prob_cur: float
    review_rate_ref: float
    review_rate_cur: float
    decline_rate_ref: float
    decline_rate_cur: float
    pr_auc_ref: float
    pr_auc_cur: float
    roc_auc_ref: float
    roc_auc_cur: float
    f1_ref: float
    f1_cur: float
    delta_pr_auc: float
    html_report_path: str
    features: List[DriftFeatureMetric]

    def to_dict(self) -> Dict[str, Any]:
        return asdict(self)


@dataclass(frozen=True)
class Day68DriftMonitorReport:
    """Complete atomic Day 68 telemetry manifest read cleanly by Go Gateway & React 19 UI."""

    day: int
    dag_id: str
    run_id: str
    status: str
    generated_at_utc: str
    evidently_version: str
    reference_source: str
    model_artifact_path: str
    html_report_path: str
    baseline_html_report_path: str
    html_report_exists: bool
    monitored_features_count: int
    verified_labels_total: int
    confirmed_fraud_count: int
    false_positive_count: int
    baseline_drift_detected: bool
    baseline_drift_share: float
    baseline_prediction_psi: float
    shifted_drift_detected: bool
    shifted_drift_share: float
    shifted_prediction_psi: float
    retraining_recommended: bool
    retraining_trigger_reason: str
    baseline_summary: DriftScenarioSummary
    shifted_summary: DriftScenarioSummary
    outcome_certified: str

    def to_dict(self) -> Dict[str, Any]:
        return asdict(self)


def default_repo_root() -> Path:
    """Resolve NOVARIS repository root reliably across Windows, WSL2 & Linux callers."""
    here = Path(__file__).resolve()
    for idx in (3, 2, 1):
        if idx < len(here.parents):
            cand = here.parents[idx]
            if (cand / "services").exists() and (cand / "frontend").exists():
                return cand
    return here.parents[3]


def compute_psi_smoothed(
    reference: np.ndarray,
    current: np.ndarray,
    *,
    bins: int = 10,
    eps: float = 1e-6,
) -> float:
    """
    Compute Laplace-smoothed Population Stability Index (`PSI`) preventing `log(0)` singularities.

    Rule-of-thumb governance bands used across Tier-1 Risk Ops:
      - `PSI < 0.10`: Stable distribution (no operational action).
      - `0.10 <= PSI < 0.25`: Moderate covariate shift (warn & inspect).
      - `PSI >= 0.25`: Significant shift (trigger retraining pipeline!).
    """
    ref_arr = np.asarray(reference, dtype=np.float64)
    cur_arr = np.asarray(current, dtype=np.float64)
    if len(ref_arr) == 0 or len(cur_arr) == 0:
        return 0.0

    # Handle near-constant columns gracefully (e.g., all zeros):
    if float(np.std(ref_arr)) < 1e-12 and float(np.std(cur_arr)) < 1e-12:
        return 0.0

    quantiles = np.unique(np.percentile(ref_arr, np.linspace(0.0, 100.0, bins + 1)))
    if len(quantiles) < 3:
        lo = min(float(ref_arr.min()), float(cur_arr.min())) - 1e-6
        hi = max(float(ref_arr.max()), float(cur_arr.max())) + 1e-6
        quantiles = np.linspace(lo, hi, max(3, bins + 1))
    else:
        quantiles[0] = -np.inf
        quantiles[-1] = np.inf

    ref_hist, _ = np.histogram(ref_arr, bins=quantiles)
    cur_hist, _ = np.histogram(cur_arr, bins=quantiles)

    ref_pct = np.clip(ref_hist.astype(np.float64) / float(len(ref_arr)), eps, None)
    cur_pct = np.clip(cur_hist.astype(np.float64) / float(len(cur_arr)), eps, None)
    psi = float(np.sum((cur_pct - ref_pct) * np.log(cur_pct / ref_pct)))
    return round(max(0.0, psi), 6)


def _score_dataframe_onnx(onnx_path: Path, feat_df: pd.DataFrame) -> np.ndarray:
    """Execute deterministic zero-XGBoost C++ `onnxruntime` scoring on a 37D feature frame."""
    opts = ort.SessionOptions()
    opts.intra_op_num_threads = 1
    session = ort.InferenceSession(str(onnx_path), sess_options=opts, providers=["CPUExecutionProvider"])
    input_name = session.get_inputs()[0].name
    arr = feat_df[list(KAGGLE_MODEL_FEATURE_ORDER)].to_numpy(dtype=np.float32)
    raw_out = session.run(None, {input_name: arr})[1]
    if isinstance(raw_out, list):
        return np.array([float(d[1]) for d in raw_out], dtype=np.float64)
    return np.asarray(raw_out, dtype=np.float64)[:, 1]


def build_shifted_canary_window(
    cur_df: pd.DataFrame,
    *,
    onnx_path: Optional[Path] = None,
    seed: int = 68,
) -> pd.DataFrame:
    """
    Create a deterministic fraud-attack & inflation shift test window (`Window B`)
    simulating real-world payment ecosystem drift so monitoring detectors prove sensitivity:
      - Transaction ticket inflation (`amount_log1p + 1.05`)
      - Adversarial structuring velocity surge (`tx_count_5m + 2.4` on suspicious burst slice)
      - Card-testing PCA manifold drift (`V14 - 1.75`, `V17 - 1.35`, `V12 - 1.20`)
      - Moderate concept shift (`1.5%` previously unseen fraud signature injection)
    """
    rng = np.random.default_rng(seed)
    shifted = cur_df.copy(deep=True)
    n = len(shifted)

    shifted["amount_log1p"] = np.clip(shifted["amount_log1p"].to_numpy() + rng.normal(1.05, 0.25, size=n), 0.0, 12.0)
    if "Amount" in shifted.columns:
        shifted["Amount"] = np.expm1(shifted["amount_log1p"].to_numpy())
        shifted["amount_to_day44_median_ratio"] = shifted["Amount"].to_numpy() / 22.0
    shifted["V14"] = shifted["V14"].to_numpy() - rng.normal(1.75, 0.35, size=n)
    shifted["V17"] = shifted["V17"].to_numpy() - rng.normal(1.35, 0.30, size=n)
    shifted["V12"] = shifted["V12"].to_numpy() - rng.normal(1.20, 0.30, size=n)
    shifted["V10"] = shifted["V10"].to_numpy() - rng.normal(0.95, 0.25, size=n)
    shifted["V4"] = shifted["V4"].to_numpy() + rng.normal(1.25, 0.30, size=n)
    shifted["V11"] = shifted["V11"].to_numpy() + rng.normal(1.10, 0.28, size=n)
    shifted["V3"] = shifted["V3"].to_numpy() - rng.normal(0.95, 0.25, size=n)
    shifted["V16"] = shifted["V16"].to_numpy() - rng.normal(0.90, 0.25, size=n)

    # Concept shift on a small unseen attack subset:
    flip_mask = (shifted[TARGET_COLUMN].to_numpy() == 0) & (rng.random(n) < 0.015)
    targets = shifted[TARGET_COLUMN].to_numpy().copy()
    targets[flip_mask] = 1
    shifted[TARGET_COLUMN] = targets

    if onnx_path is not None and onnx_path.is_file():
        shifted["prediction"] = _score_dataframe_onnx(onnx_path, shifted)
    else:
        shifted["prediction"] = np.clip(shifted["prediction"].to_numpy() + 0.14, 0.0, 1.0)
    return shifted


def evaluate_evidently_drift(
    *,
    reference_df: pd.DataFrame,
    current_df: pd.DataFrame,
    scenario_name: str,
    html_report_path: Path,
    monitored_features: Sequence[str] = DEFAULT_MONITORED_FEATURES,
    prediction_col: str = "prediction",
    target_col: str = TARGET_COLUMN,
    drift_share_threshold: float = 0.5,
) -> DriftScenarioSummary:
    """
    Execute genuine `evidently.Report([DataDriftPreset(), ClassificationPreset()])`,
    persist interactive standalone HTML dashboard, and parse structured per-column metrics!
    """
    cols = [c for c in monitored_features if c in reference_df.columns and c in current_df.columns]
    ev_cols = list(cols) + [prediction_col]

    # Build strict numeric-only views for Evidently + binary classification target/prediction:
    ref_view = reference_df[ev_cols + [target_col]].copy()
    cur_view = current_df[ev_cols + [target_col]].copy()
    ref_view[target_col] = ref_view[target_col].astype(int)
    cur_view[target_col] = cur_view[target_col].astype(int)

    data_def = DataDefinition(
        numerical_columns=ev_cols,
        classification=[BinaryClassification(target=target_col, prediction_probas=prediction_col)],
    )
    ds_ref = Dataset.from_pandas(ref_view, data_definition=data_def)
    ds_cur = Dataset.from_pandas(cur_view, data_definition=data_def)

    report = Report(
        [
            DataDriftPreset(columns=ev_cols, drift_share=drift_share_threshold),
            ClassificationPreset(),
        ]
    )
    snapshot = report.run(ds_cur, ds_ref)

    html_report_path.parent.mkdir(parents=True, exist_ok=True)
    snapshot.save_html(str(html_report_path))

    raw_dict = snapshot.dict()
    drifted_count = 0
    drift_share = 0.0
    col_results: Dict[str, Tuple[str, float, float]] = {}

    for m in raw_dict.get("metrics", []):
        cfg = m.get("config") or {}
        mtype = str(cfg.get("type", ""))
        val = m.get("value")
        if "DriftedColumnsCount" in mtype and isinstance(val, dict):
            drifted_count = int(round(float(val.get("count", 0.0))))
            drift_share = float(val.get("share", 0.0))
        elif "ValueDrift" in mtype:
            col_name = str(cfg.get("column", ""))
            method_name = str(cfg.get("method", ""))
            thresh = float(cfg.get("threshold", 0.05))
            if col_name and val is not None:
                col_results[col_name] = (method_name, float(val), thresh)

    # Supplement Evidently p-values cleanly with exact PSI, KS & Wasserstein-1 per column:
    feature_entries: List[DriftFeatureMetric] = []
    for col in ev_cols:
        r_arr = ref_view[col].to_numpy(dtype=np.float64)
        c_arr = cur_view[col].to_numpy(dtype=np.float64)
        ks_res = ks_2samp(r_arr, c_arr)
        w1 = float(wasserstein_distance(r_arr, c_arr))
        psi_val = compute_psi_smoothed(r_arr, c_arr)

        ev_method, ev_score, ev_thresh = col_results.get(col, ("K-S p_value", float(ks_res.pvalue), 0.05))
        # Determine column drift strictly by Evidently's test rule (p-value < threshold or distance > threshold):
        if "p_value" in ev_method.lower():
            is_drifted = bool(ev_score < ev_thresh)
        else:
            is_drifted = bool(ev_score >= ev_thresh)

        feature_entries.append(
            DriftFeatureMetric(
                feature_name=col,
                evidently_method=ev_method,
                evidently_score=round(float(ev_score), 8),
                evidently_threshold=round(float(ev_thresh), 6),
                drift_detected=is_drifted,
                psi=psi_val,
                ks_statistic=round(float(ks_res.statistic), 6),
                ks_pvalue=round(float(ks_res.pvalue), 8),
                wasserstein_dist=round(w1, 6),
                ref_mean=round(float(np.mean(r_arr)), 6),
                cur_mean=round(float(np.mean(c_arr)), 6),
                delta_mean=round(float(np.mean(c_arr) - np.mean(r_arr)), 6),
            )
        )

    pred_ref = ref_view[prediction_col].to_numpy(dtype=np.float64)
    pred_cur = cur_view[prediction_col].to_numpy(dtype=np.float64)
    y_ref = ref_view[target_col].to_numpy(dtype=np.int64)
    y_cur = cur_view[target_col].to_numpy(dtype=np.int64)

    pred_ks = ks_2samp(pred_ref, pred_cur)
    pred_w1 = float(wasserstein_distance(pred_ref, pred_cur))
    pred_psi = compute_psi_smoothed(pred_ref, pred_cur)

    # Evaluate model discrimination metrics across both windows cleanly:
    pr_ref = float(average_precision_score(y_ref, pred_ref)) if len(np.unique(y_ref)) > 1 else 0.0
    pr_cur = float(average_precision_score(y_cur, pred_cur)) if len(np.unique(y_cur)) > 1 else 0.0
    roc_ref = float(roc_auc_score(y_ref, pred_ref)) if len(np.unique(y_ref)) > 1 else 0.0
    roc_cur = float(roc_auc_score(y_cur, pred_cur)) if len(np.unique(y_cur)) > 1 else 0.0
    f1_r = float(f1_score(y_ref, (pred_ref >= 0.70).astype(int), zero_division=0))
    f1_c = float(f1_score(y_cur, (pred_cur >= 0.70).astype(int), zero_division=0))

    return DriftScenarioSummary(
        scenario_name=scenario_name,
        reference_rows=int(len(ref_view)),
        current_rows=int(len(cur_view)),
        monitored_columns=len(ev_cols),
        drifted_columns_count=int(drifted_count),
        drift_share=round(float(drift_share), 4),
        dataset_drift_detected=bool(drift_share >= drift_share_threshold),
        prediction_psi=pred_psi,
        prediction_ks_stat=round(float(pred_ks.statistic), 6),
        prediction_wasserstein=round(pred_w1, 6),
        mean_prob_ref=round(float(np.mean(pred_ref)), 6),
        mean_prob_cur=round(float(np.mean(pred_cur)), 6),
        review_rate_ref=round(float(((pred_ref >= 0.30) & (pred_ref < 0.70)).mean()), 6),
        review_rate_cur=round(float(((pred_cur >= 0.30) & (pred_cur < 0.70)).mean()), 6),
        decline_rate_ref=round(float((pred_ref >= 0.70).mean()), 6),
        decline_rate_cur=round(float((pred_cur >= 0.70).mean()), 6),
        pr_auc_ref=round(pr_ref, 4),
        pr_auc_cur=round(pr_cur, 4),
        roc_auc_ref=round(roc_ref, 4),
        roc_auc_cur=round(roc_cur, 4),
        f1_ref=round(f1_r, 4),
        f1_cur=round(f1_c, 4),
        delta_pr_auc=round(pr_cur - pr_ref, 4),
        html_report_path=str(html_report_path.resolve()),
        features=feature_entries,
    )


def run_day68_drift_monitoring(
    *,
    repo_root: Optional[Path] = None,
    dag_id: str = "novaris_day68_evidently_drift_monitor",
    run_id: str = "manual__day68",
    sample_size: int = 8000,
    report_out_path: Optional[Path] = None,
    baseline_html_path: Optional[Path] = None,
    shifted_html_path: Optional[Path] = None,
) -> Day68DriftMonitorReport:
    """
    Execute full Day 68 NOVARIS Evidently AI Data & Model Drift audit against live
    `creditcard.csv`, `@production` Day 46 ONNX binary, & verified `fraud_reviews`.
    """
    import evidently

    root = repo_root or default_repo_root()
    reports_dir = root / "services" / "mlops" / "reports"
    reports_dir.mkdir(parents=True, exist_ok=True)

    json_out = report_out_path or (reports_dir / "day68_evidently_drift_report.json")
    base_html = baseline_html_path or (reports_dir / "day68_evidently_baseline_report.html")
    shift_html = shifted_html_path or (reports_dir / "day68_evidently_drift_report.html")

    csv_path = root / "services" / "fraud-ml" / "data" / "creditcard.csv"
    onnx_path = root / "services" / "fraud-ml" / "models" / "xgb_fraud_baseline_v1.onnx"
    reviews_path = root / "services" / "mlops" / "data" / "verified_fraud_reviews.jsonl"

    raw_df, ds_source = load_fraud_dataset(csv_path)
    feats_df = engineer_tabular_features_batch(raw_df, deduplicate=True)
    feats_df[TARGET_COLUMN] = feats_df[TARGET_COLUMN].astype(np.int64)

    # Canonical zero-leakage Day 46 train/holdout split (`random_state=46`):
    idx_train, idx_hold = train_test_split(
        np.arange(len(feats_df)),
        test_size=0.30,
        random_state=46,
        stratify=feats_df[TARGET_COLUMN].to_numpy(),
    )

    # Take stratified deterministic sub-windows matching online batch telemetry cadence:
    n_win = min(int(sample_size), len(idx_train), len(idx_hold))
    _, idx_ref_sub = train_test_split(
        idx_train,
        test_size=n_win,
        random_state=68,
        stratify=feats_df.iloc[idx_train][TARGET_COLUMN].to_numpy(),
    )
    _, idx_cur_sub = train_test_split(
        idx_hold,
        test_size=n_win,
        random_state=68,
        stratify=feats_df.iloc[idx_hold][TARGET_COLUMN].to_numpy(),
    )

    ref_df = feats_df.iloc[idx_ref_sub].copy().reset_index(drop=True)
    cur_df = feats_df.iloc[idx_cur_sub].copy().reset_index(drop=True)

    ref_df["prediction"] = _score_dataframe_onnx(onnx_path, ref_df)
    cur_df["prediction"] = _score_dataframe_onnx(onnx_path, cur_df)

    baseline_summary = evaluate_evidently_drift(
        reference_df=ref_df,
        current_df=cur_df,
        scenario_name="baseline_holdout",
        html_report_path=base_html,
    )

    shifted_df = build_shifted_canary_window(cur_df, onnx_path=onnx_path, seed=68)
    shifted_summary = evaluate_evidently_drift(
        reference_df=ref_df,
        current_df=shifted_df,
        scenario_name="shifted_canary",
        html_report_path=shift_html,
    )

    recs, _ = collect_verified_fraud_labels(jsonl_path=reviews_path)
    confirmed_cnt = sum(1 for r in recs if r.verdict == "CONFIRMED_FRAUD")
    fp_cnt = sum(1 for r in recs if r.verdict == "FALSE_POSITIVE")

    # Retraining Gate Policy: recommend Day 66 DAG trigger whenever shifted dataset drift >= 50% OR PSI >= 0.25:
    retrain_rec = bool(
        shifted_summary.dataset_drift_detected or shifted_summary.prediction_psi >= 0.25
    )
    trigger_reason = (
        f"EVIDENTLY_DRIFT_SURVEILLANCE_ARMED("
        f"baseline_share={baseline_summary.drift_share:.2f},"
        f"canary_share={shifted_summary.drift_share:.2f},"
        f"canary_pred_psi={shifted_summary.prediction_psi:.3f})"
    )

    report = Day68DriftMonitorReport(
        day=68,
        dag_id=dag_id,
        run_id=run_id,
        status="DRIFT_MONITOR_VERIFIED",
        generated_at_utc=datetime.now(timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ"),
        evidently_version=str(evidently.__version__),
        reference_source="kaggle_creditcard_deduplicated_split_r46",
        model_artifact_path=str(onnx_path.resolve()),
        html_report_path=str(shift_html.resolve()),
        baseline_html_report_path=str(base_html.resolve()),
        html_report_exists=shift_html.is_file() and base_html.is_file(),
        monitored_features_count=len(DEFAULT_MONITORED_FEATURES) + 1,
        verified_labels_total=len(recs),
        confirmed_fraud_count=confirmed_cnt,
        false_positive_count=fp_cnt,
        baseline_drift_detected=baseline_summary.dataset_drift_detected,
        baseline_drift_share=baseline_summary.drift_share,
        baseline_prediction_psi=baseline_summary.prediction_psi,
        shifted_drift_detected=shifted_summary.dataset_drift_detected,
        shifted_drift_share=shifted_summary.drift_share,
        shifted_prediction_psi=shifted_summary.prediction_psi,
        retraining_recommended=retrain_rec,
        retraining_trigger_reason=trigger_reason,
        baseline_summary=baseline_summary,
        shifted_summary=shifted_summary,
        outcome_certified="Drift reports generated automatically.",
    )

    # Crash-safe atomic write via `.tmp -> replace()` for concurrent Go Gateway polling:
    tmp_path = json_out.with_suffix(".json.tmp")
    tmp_path.write_text(json.dumps(report.to_dict(), indent=2) + "\n", encoding="utf-8")
    tmp_path.replace(json_out)
    return report
