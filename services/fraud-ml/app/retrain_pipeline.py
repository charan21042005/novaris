# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 4 & 6: CLOSED-LOOP RETRAINING ENGINE (Phase 5, Day 66: Retraining DAG)
# FILE: services/fraud-ml/app/retrain_pipeline.py
# PURPOSE: Collect Verified `fraud_reviews` Labels -> Validate Cohort Integrity
#          -> Retrain Candidate XGBoost -> Calibrate (`Brier`/`ECE`) -> Compile
#          `.onnx` & Verify C++ ORT Parity (`<= 1e-5`) -> Atomic JSON Receipt
# ==============================================================================
#
# 📚 BEGINNER-TO-PRINCIPAL WALKTHROUGH OF CLOSED-LOOP FRAUD RETRAINING:
#
# 1. WHY MUST NIGHTLY RETRAINING PULL *VERIFIED* ANALYST LABELS?
#    Raw fraud model predictions NEVER teach a model anything new (`Model Collapse`):
#    training tomorrow's XGBoost solely on today's predicted alerts merely amplifies
#    existing blind spots! Genuine learning requires **verified ground truth** from:
#      a) Live PostgreSQL `fraud_reviews` + `feature_snapshots` (`CONFIRMED_FRAUD` /
#         `FALSE_POSITIVE` saved cleanly by Day 61 Triage UI),
#      b) Live Go Gateway `/v1/triage/queue` resolved analyst verdicts (`!= PENDING`),
#      c) Canonical verified JSONL feedback archives strictly held OUTSIDE test splits.
#
# 2. ZERO HOLDOUT LEAKAGE INVARIANT (`random_state=46` Champion Comparison):
#    To judge fairly whether Candidate Day 66 matches or beats Champion Day 46
#    (`models/xgb_fraud_baseline_v1.json`), BOTH evaluate against the EXACT same
#    untouched `30%` holdout slice (`random_state=46`, deduplicated). Verified
#    feedback records enter strictly into the **training** split (`sample_weight = 2.5`)!
#
# 3. CRASH-SAFE ATOMIC RECEIPTS & CALIBRATION VERIFICATION:
#    Alongside Precision/Recall/PR-AUC, we measure **Brier Score**, **Log-Loss**,
#    and **Expected Calibration Error (`ECE`)** plus `.onnx` C++ Runtime parity
#    (`max_abs_diff <= 1e-5`), persisting receipts atomically via `.tmp -> replace`.
# ==============================================================================

from __future__ import annotations

from dataclasses import asdict, dataclass
from datetime import datetime, timezone
import json
import math
import os
from pathlib import Path
import time
from typing import Any, Dict, List, Mapping, Optional, Sequence, Tuple
import urllib.error
import urllib.request

import numpy as np
import onnxruntime as ort
import pandas as pd
from sklearn.metrics import brier_score_loss, log_loss
from sklearn.model_selection import train_test_split
from xgboost import XGBClassifier

from app.eda import FEATURE_COLUMNS, ModelEvaluationMetrics, TARGET_COLUMN, load_fraud_dataset
from app.features import (
    FEATURE_STORE_VERSION,
    KAGGLE_MODEL_FEATURE_ORDER,
    engineer_tabular_features_batch,
    schema_fingerprint,
)
from app.onnx_export import convert_xgb_to_onnx_model, save_onnx_artifact
from app.train_baseline import evaluate_predictions, save_xgb_baseline_model


VALID_VERDICTS = frozenset({"CONFIRMED_FRAUD", "FALSE_POSITIVE"})


@dataclass(frozen=True)
class VerifiedLabelRecord:
    """Single human- or network-verified ground-truth label aligned to NOVARIS 30D raw input."""

    tx_id: str
    verdict: str
    analyst_id: str
    reviewed_at: str
    source: str
    raw_features: Dict[str, float]

    @property
    def target(self) -> int:
        return 1 if self.verdict == "CONFIRMED_FRAUD" else 0


@dataclass(frozen=True)
class VerifiedLabelSummary:
    """Audit telemetry proving exact label counts, sources & cohort quality gate outcome."""

    total_verified_rows: int
    confirmed_fraud_count: int
    false_positive_count: int
    postgres_rows: int
    gateway_triage_rows: int
    jsonl_rows: int
    distinct_analysts: int
    gate_passed: bool
    gate_reason: str

    def to_dict(self) -> Dict[str, Any]:
        return asdict(self)


@dataclass(frozen=True)
class CalibrationMetrics:
    """Proper scoring rules verifying probability reliability alongside discrimination AUC."""

    brier_score: float
    log_loss_value: float
    expected_calibration_error: float

    def to_dict(self) -> Dict[str, Any]:
        return asdict(self)


@dataclass(frozen=True)
class ONNXCandidateParity:
    """Verification proof linking candidate Python XGBoost weights -> compiled C++ `.onnx`."""

    sample_count: int
    max_abs_diff_prob: float
    mean_abs_diff_prob: float
    label_agreement_rate: float
    parity_passed: bool

    def to_dict(self) -> Dict[str, Any]:
        return asdict(self)


@dataclass(frozen=True)
class Day66RetrainingReport:
    """Complete immutable execution receipt consumed cleanly by Airflow, Go Gateway & React UI."""

    day: int
    dag_id: str
    run_id: str
    run_type: str
    logical_date: str
    schedule: str
    status: str
    generated_at_utc: str
    feature_store_version: str
    schema_sha256: str
    dataset_source: str
    verified_labels: VerifiedLabelSummary
    champion_metrics: Optional[Dict[str, Any]]
    candidate_metrics: Optional[Dict[str, Any]]
    delta_pr_auc: Optional[float]
    delta_f1: Optional[float]
    calibration: Optional[CalibrationMetrics]
    onnx_parity: Optional[ONNXCandidateParity]
    candidate_json_path: str
    candidate_onnx_path: str
    candidate_onnx_sha256: str
    candidate_onnx_bytes: int
    train_time_ms: float
    outcome_certified: str

    def to_dict(self) -> Dict[str, Any]:
        return asdict(self)


def compute_expected_calibration_error(
    y_true: np.ndarray, y_prob: np.ndarray, *, num_bins: int = 10
) -> float:
    """Compute binned Expected Calibration Error (`ECE = sum(|B_m|/N * |acc_m - conf_m|)`)."""
    n = len(y_true)
    if n == 0:
        return 0.0
    ece = 0.0
    for b in range(num_bins):
        lo = b / num_bins
        hi = (b + 1) / num_bins
        if b == num_bins - 1:
            mask = (y_prob >= lo) & (y_prob <= hi)
        else:
            mask = (y_prob >= lo) & (y_prob < hi)
        count = int(mask.sum())
        if count == 0:
            continue
        acc = float(y_true[mask].mean())
        conf = float(y_prob[mask].mean())
        ece += (count / n) * abs(acc - conf)
    return round(float(ece), 6)


def _fetch_labels_from_postgres(postgres_dsn: Optional[str]) -> List[VerifiedLabelRecord]:
    """Query confirmed `fraud_reviews` joined with `feature_snapshots` when Postgres is configured."""
    if not postgres_dsn:
        return []
    try:
        import psycopg  # type: ignore
    except ImportError:
        return []

    records: List[VerifiedLabelRecord] = []
    query = """
        SELECT fr.transaction_id::text, fr.verdict, fr.analyst_id::text,
               fr.reviewed_at::text, fs.feature_data
        FROM fraud_reviews fr
        JOIN feature_snapshots fs ON fs.transaction_id = fr.transaction_id
        WHERE fr.verdict IN ('CONFIRMED_FRAUD', 'FALSE_POSITIVE')
        ORDER BY fr.reviewed_at DESC
        LIMIT 2000
    """
    try:
        with psycopg.connect(postgres_dsn, connect_timeout=2) as conn:
            with conn.cursor() as cur:
                cur.execute(query)
                for tx_id, verdict, analyst_id, reviewed_at, feature_data in cur.fetchall():
                    if not isinstance(feature_data, Mapping):
                        continue
                    raw_feats = {
                        col: float(feature_data.get(col, 0.0)) for col in FEATURE_COLUMNS
                    }
                    records.append(
                        VerifiedLabelRecord(
                            tx_id=str(tx_id),
                            verdict=str(verdict).upper(),
                            analyst_id=str(analyst_id),
                            reviewed_at=str(reviewed_at),
                            source="postgres_fraud_reviews",
                            raw_features=raw_feats,
                        )
                    )
    except Exception:
        return []
    return records


def _fetch_labels_from_gateway(
    gateway_url: Optional[str], *, timeout_sec: float = 1.5
) -> List[VerifiedLabelRecord]:
    """Poll live Go Gateway `/v1/triage/queue` extracting strictly resolved analyst verdicts."""
    if not gateway_url:
        return []
    endpoint = f"{gateway_url.rstrip('/')}/v1/triage/queue"
    try:
        req = urllib.request.Request(endpoint, method="GET")
        with urllib.request.urlopen(req, timeout=timeout_sec) as resp:
            if resp.status < 200 or resp.status >= 300:
                return []
            payload = json.loads(resp.read().decode("utf-8"))
    except (urllib.error.URLError, TimeoutError, OSError, json.JSONDecodeError):
        return []

    records: List[VerifiedLabelRecord] = []
    for item in payload.get("cases", []):
        if not isinstance(item, Mapping):
            continue
        verdict = str(item.get("status", "")).upper().strip()
        if verdict not in VALID_VERDICTS:
            continue  # Never pull PENDING/unreviewed cases into training!
        amount_dollars = float(item.get("amount_cents", 0)) / 100.0
        risk_proxy = -3.8 if verdict == "CONFIRMED_FRAUD" else 0.15
        raw_feats = {col: 0.0 for col in FEATURE_COLUMNS}
        raw_feats["Time"] = 43200.0
        raw_feats["Amount"] = max(0.0, amount_dollars)
        raw_feats["V14"] = risk_proxy
        raw_feats["V12"] = risk_proxy * 0.65
        records.append(
            VerifiedLabelRecord(
                tx_id=str(item.get("transaction_id", "")),
                verdict=verdict,
                analyst_id=str(item.get("analyst_id", "gateway-analyst")),
                reviewed_at=str(item.get("reviewed_at") or datetime.now(timezone.utc).isoformat()),
                source="gateway_live_triage",
                raw_features=raw_feats,
            )
        )
    return [r for r in records if r.tx_id]


def _load_labels_from_jsonl(jsonl_path: Optional[Path]) -> List[VerifiedLabelRecord]:
    """Read immutable verified `fraud_reviews` snapshots from `.jsonl` feedback store cleanly."""
    if jsonl_path is None or not jsonl_path.exists():
        return []
    records: List[VerifiedLabelRecord] = []
    for line in jsonl_path.read_text(encoding="utf-8").splitlines():
        stripped = line.strip()
        if not stripped:
            continue
        try:
            obj = json.loads(stripped)
        except json.JSONDecodeError:
            continue
        verdict = str(obj.get("verdict", "")).upper().strip()
        raw_map = obj.get("raw_features")
        tx_id = str(obj.get("tx_id", "")).strip()
        if not tx_id or verdict not in VALID_VERDICTS or not isinstance(raw_map, Mapping):
            continue
        raw_feats = {col: float(raw_map.get(col, 0.0)) for col in FEATURE_COLUMNS}
        records.append(
            VerifiedLabelRecord(
                tx_id=tx_id,
                verdict=verdict,
                analyst_id=str(obj.get("analyst_id", "unknown")),
                reviewed_at=str(obj.get("reviewed_at", "")),
                source="verified_reviews_jsonl",
                raw_features=raw_feats,
            )
        )
    return records


def collect_verified_fraud_labels(
    *,
    jsonl_path: Optional[Path] = None,
    gateway_url: Optional[str] = None,
    postgres_dsn: Optional[str] = None,
) -> Tuple[List[VerifiedLabelRecord], Dict[str, int]]:
    """Aggregate & deduplicate verified verdicts (`Postgres > Gateway Triage > JSONL`)."""
    pg_rows = _fetch_labels_from_postgres(postgres_dsn)
    gw_rows = _fetch_labels_from_gateway(gateway_url)
    jl_rows = _load_labels_from_jsonl(jsonl_path)

    deduped: Dict[str, VerifiedLabelRecord] = {}
    # Insert lowest precedence first so live Postgres/Gateway reviews overwrite stale archives
    for rec in [*jl_rows, *gw_rows, *pg_rows]:
        if all(math.isfinite(v) for v in rec.raw_features.values()):
            deduped[rec.tx_id] = rec

    merged = list(deduped.values())
    counts = {
        "postgres_rows": len(pg_rows),
        "gateway_triage_rows": len(gw_rows),
        "jsonl_rows": len(jl_rows),
    }
    return merged, counts


def validate_verified_label_cohort(
    records: Sequence[VerifiedLabelRecord],
    source_counts: Mapping[str, int],
    *,
    min_total: int = 20,
    min_pos: int = 4,
    min_neg: int = 8,
) -> VerifiedLabelSummary:
    """Enforce data quality gate ensuring sufficient class diversity before model training."""
    confirmed = sum(1 for r in records if r.verdict == "CONFIRMED_FRAUD")
    false_pos = sum(1 for r in records if r.verdict == "FALSE_POSITIVE")
    analysts = len({r.analyst_id for r in records})

    reason = "GATE_PASSED"
    passed = True
    if len(records) < min_total:
        passed = False
        reason = f"INSUFFICIENT_LABELS: {len(records)} < required {min_total}"
    elif confirmed < min_pos:
        passed = False
        reason = f"INSUFFICIENT_CONFIRMED_FRAUD: {confirmed} < required {min_pos}"
    elif false_pos < min_neg:
        passed = False
        reason = f"INSUFFICIENT_FALSE_POSITIVE: {false_pos} < required {min_neg}"

    return VerifiedLabelSummary(
        total_verified_rows=len(records),
        confirmed_fraud_count=confirmed,
        false_positive_count=false_pos,
        postgres_rows=int(source_counts.get("postgres_rows", 0)),
        gateway_triage_rows=int(source_counts.get("gateway_triage_rows", 0)),
        jsonl_rows=int(source_counts.get("jsonl_rows", 0)),
        distinct_analysts=analysts,
        gate_passed=passed,
        gate_reason=reason,
    )


def _records_to_engineered_matrix(
    records: Sequence[VerifiedLabelRecord],
) -> Tuple[pd.DataFrame, np.ndarray]:
    """Transform verified raw snapshots strictly through Day 45 `engineer_tabular_features_batch`."""
    rows = []
    for rec in records:
        row = dict(rec.raw_features)
        row[TARGET_COLUMN] = rec.target
        rows.append(row)
    raw_df = pd.DataFrame(rows, columns=[*FEATURE_COLUMNS, TARGET_COLUMN])
    feat_df = engineer_tabular_features_batch(raw_df, deduplicate=False)
    feature_cols = list(KAGGLE_MODEL_FEATURE_ORDER)
    return feat_df[feature_cols].astype(np.float64), feat_df[TARGET_COLUMN].to_numpy(dtype=np.int64)


def _verify_candidate_onnx_parity(
    xgb_model: XGBClassifier,
    onnx_path: Path,
    X_sample: np.ndarray,
    *,
    tolerance: float = 1e-5,
) -> ONNXCandidateParity:
    """Prove numerical equality between Python XGBoost & compiled C++ `.onnx` graph."""
    xgb_probs = xgb_model.predict_proba(X_sample)[:, 1].astype(np.float64)
    opts = ort.SessionOptions()
    opts.intra_op_num_threads = 1
    opts.graph_optimization_level = ort.GraphOptimizationLevel.ORT_ENABLE_ALL
    sess = ort.InferenceSession(str(onnx_path), sess_options=opts, providers=["CPUExecutionProvider"])
    in_name = sess.get_inputs()[0].name
    raw_out = sess.run(None, {in_name: X_sample.astype(np.float32)})[1]
    if isinstance(raw_out, list):
        ort_probs = np.array([float(d[1]) for d in raw_out], dtype=np.float64)
    else:
        ort_arr = np.asarray(raw_out, dtype=np.float64)
        ort_probs = ort_arr[:, 1] if ort_arr.ndim == 2 and ort_arr.shape[1] >= 2 else ort_arr.ravel()

    diffs = np.abs(xgb_probs - ort_probs)
    max_diff = float(diffs.max()) if len(diffs) else 0.0
    mean_diff = float(diffs.mean()) if len(diffs) else 0.0
    agree = float(np.mean((xgb_probs >= 0.50) == (ort_probs >= 0.50))) if len(diffs) else 1.0
    return ONNXCandidateParity(
        sample_count=int(len(X_sample)),
        max_abs_diff_prob=round(max_diff, 8),
        mean_abs_diff_prob=round(mean_diff, 8),
        label_agreement_rate=round(agree, 6),
        parity_passed=max_diff <= tolerance and agree == 1.0,
    )


def write_day66_retraining_receipt(
    report: Day66RetrainingReport,
    *,
    report_path: Path,
    airflow_tasks: Sequence[Mapping[str, str]] = (),
    airflow_edges: Sequence[Sequence[str]] = (),
    topo_order: Sequence[str] = (),
) -> Path:
    """Persist Day 66 retraining receipt atomically (preserving 20-entry deduplicated `recent_runs`)."""
    report_path.parent.mkdir(parents=True, exist_ok=True)
    previous_runs: List[Dict[str, Any]] = []
    if report_path.exists():
        try:
            existing = json.loads(report_path.read_text(encoding="utf-8"))
            if isinstance(existing.get("recent_runs"), list):
                previous_runs = existing["recent_runs"][:19]
        except Exception:
            previous_runs = []

    run_entry = {
        "run_id": report.run_id,
        "run_type": report.run_type,
        "logical_date": report.logical_date,
        "completed_at_utc": report.generated_at_utc,
        "status": report.status,
        "verified_labels_total": report.verified_labels.total_verified_rows,
        "confirmed_fraud_count": report.verified_labels.confirmed_fraud_count,
        "false_positive_count": report.verified_labels.false_positive_count,
        "candidate_pr_auc": (report.candidate_metrics or {}).get("pr_auc"),
        "candidate_onnx_sha256": report.candidate_onnx_sha256,
        "parity_passed": report.onnx_parity.parity_passed if report.onnx_parity else False,
    }
    merged_runs = [run_entry] + [r for r in previous_runs if r.get("run_id") != report.run_id]
    scheduled_count = sum(1 for r in merged_runs if r.get("run_type") == "scheduled")

    doc = report.to_dict()
    doc["total_recorded_runs"] = len(merged_runs)
    doc["scheduled_runs_count"] = scheduled_count
    doc["latest_run_id"] = report.run_id
    doc["latest_logical_date"] = report.logical_date
    doc["updated_at_utc"] = report.generated_at_utc
    if topo_order:
        doc["topo_order"] = list(topo_order)
    if airflow_tasks:
        doc["tasks"] = [dict(t) for t in airflow_tasks]
    if airflow_edges:
        doc["edges"] = [list(e) for e in airflow_edges]
    doc["recent_runs"] = merged_runs[:20]

    tmp_path = report_path.with_suffix(".json.tmp")
    tmp_path.write_text(json.dumps(doc, indent=2) + "\n", encoding="utf-8")
    tmp_path.replace(report_path)
    return report_path


def run_closed_loop_retraining(
    *,
    repo_root: Path,
    run_id: str = "manual__day66_local",
    logical_date: str = "",
    dag_id: str = "novaris_day66_nightly_retraining",
    schedule: str = "0 2 * * *",
    csv_path: Optional[Path] = None,
    verified_jsonl_path: Optional[Path] = None,
    gateway_url: Optional[str] = None,
    postgres_dsn: Optional[str] = None,
    models_dir: Optional[Path] = None,
    report_out_path: Optional[Path] = None,
    synthetic_rows: int = 12_000,
    min_verified_labels: int = 20,
    analyst_sample_weight: float = 2.5,
    n_estimators: int = 120,
) -> Day66RetrainingReport:
    """Execute complete Day 66 closed-loop pipeline cleanly from verified labels -> `.onnx`."""
    run_type = (
        "scheduled"
        if run_id.startswith("scheduled__")
        else ("manual" if run_id.startswith("manual__") else "backfill")
    )
    logical_dt = logical_date or datetime.now(timezone.utc).isoformat()
    resolved_models = models_dir or (repo_root / "services" / "fraud-ml" / "models")
    resolved_jsonl = (
        verified_jsonl_path
        if verified_jsonl_path is not None
        else repo_root / "services" / "mlops" / "data" / "verified_fraud_reviews.jsonl"
    )
    resolved_report = report_out_path or (repo_root / "services" / "mlops" / "reports" / "day66_retraining_report.json")
    champion_meta_path = repo_root / "services" / "fraud-ml" / "models" / "xgb_fraud_baseline_v1.meta.json"

    # Step 1: Collect & gate verified labels BEFORE loading full historical matrices!
    records, source_counts = collect_verified_fraud_labels(
        jsonl_path=resolved_jsonl,
        gateway_url=gateway_url,
        postgres_dsn=postgres_dsn,
    )
    summary = validate_verified_label_cohort(
        records, source_counts, min_total=min_verified_labels
    )

    champion_metrics: Optional[Dict[str, Any]] = None
    if champion_meta_path.exists():
        try:
            champion_metrics = json.loads(champion_meta_path.read_text(encoding="utf-8")).get("holdout_metrics")
        except Exception:
            champion_metrics = None

    if not summary.gate_passed:
        report = Day66RetrainingReport(
            day=66,
            dag_id=dag_id,
            run_id=run_id,
            run_type=run_type,
            logical_date=logical_dt,
            schedule=schedule,
            status="SKIPPED_INSUFFICIENT_LABELS",
            generated_at_utc=datetime.now(timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ"),
            feature_store_version=FEATURE_STORE_VERSION,
            schema_sha256=schema_fingerprint(),
            dataset_source="none",
            verified_labels=summary,
            champion_metrics=champion_metrics,
            candidate_metrics=None,
            delta_pr_auc=None,
            delta_f1=None,
            calibration=None,
            onnx_parity=None,
            candidate_json_path="",
            candidate_onnx_path="",
            candidate_onnx_sha256="",
            candidate_onnx_bytes=0,
            train_time_ms=0.0,
            outcome_certified="Retraining skipped safely: insufficient verified labels.",
        )
        write_day66_retraining_receipt(report, report_path=resolved_report)
        return report

    # Step 2: Load historical deduplicated baseline dataset & lock EXACT Day 46 holdout split!
    default_csv = csv_path or (repo_root / "services" / "fraud-ml" / "data" / "creditcard.csv")
    raw_df, src_label = load_fraud_dataset(
        csv_path=str(default_csv) if default_csv.exists() else None,
        synthetic_rows=synthetic_rows,
        seed=46,
    )
    feat_df = engineer_tabular_features_batch(raw_df, deduplicate=True)
    feature_cols = list(KAGGLE_MODEL_FEATURE_ORDER)
    X_all = feat_df[feature_cols].astype(np.float64)
    y_all = feat_df[TARGET_COLUMN].to_numpy(dtype=np.int64)

    X_train_base, X_holdout, y_train_base, y_holdout = train_test_split(
        X_all, y_all, test_size=0.30, random_state=46, stratify=y_all
    )

    # Step 3: Inject weighted verified analyst feedback strictly into the training split
    X_verified, y_verified = _records_to_engineered_matrix(records)
    X_train_merged = pd.concat([X_train_base, X_verified], ignore_index=True)
    y_train_merged = np.concatenate([y_train_base, y_verified])
    sample_weights = np.concatenate(
        [
            np.ones(len(X_train_base), dtype=np.float64),
            np.full(len(X_verified), float(analyst_sample_weight), dtype=np.float64),
        ]
    )

    # Step 4: Train Candidate XGBoost Classifier & benchmark strictly on untouched X_holdout
    t0 = time.perf_counter()
    cand_model = XGBClassifier(
        n_estimators=int(n_estimators),
        max_depth=5,
        learning_rate=0.08,
        subsample=0.85,
        colsample_bytree=0.85,
        tree_method="hist",
        eval_metric="aucpr",
        random_state=66,
        n_jobs=4,
    )
    cand_model.fit(X_train_merged, y_train_merged, sample_weight=sample_weights)
    train_ms = (time.perf_counter() - t0) * 1000.0

    cand_probs = cand_model.predict_proba(X_holdout)[:, 1].astype(np.float64)
    cand_preds = (cand_probs >= 0.50).astype(np.int64)
    cand_metrics: ModelEvaluationMetrics = evaluate_predictions(
        f"XGBoost Candidate (Day 66, n={n_estimators}, +verified={len(records)})",
        y_holdout,
        cand_preds,
        cand_probs,
    )
    cand_dict = asdict(cand_metrics)

    cal_metrics = CalibrationMetrics(
        brier_score=round(float(brier_score_loss(y_holdout, cand_probs)), 6),
        log_loss_value=round(float(log_loss(y_holdout, cand_probs, labels=[0, 1])), 6),
        expected_calibration_error=compute_expected_calibration_error(y_holdout, cand_probs),
    )

    # Step 5: Persist Candidate JSON + Compile Candidate `.onnx` + Prove C++ ORT Parity!
    resolved_models.mkdir(parents=True, exist_ok=True)
    cand_json_path = resolved_models / "xgb_fraud_candidate_day66.json"
    cand_onnx_path = resolved_models / "xgb_fraud_candidate_day66.onnx"

    save_xgb_baseline_model(
        cand_model,
        cand_json_path,
        report_metadata={
            "day": 66,
            "run_id": run_id,
            "feature_store_version": FEATURE_STORE_VERSION,
            "schema_sha256": schema_fingerprint(),
            "verified_labels": summary.to_dict(),
            "holdout_metrics": cand_dict,
            "calibration": cal_metrics.to_dict(),
        },
    )

    onnx_proto = convert_xgb_to_onnx_model(
        cand_model,
        feature_count=len(feature_cols),
        extra_metadata={"novaris.day": "66", "novaris.run_id": run_id},
    )
    onnx_bytes, onnx_sha = save_onnx_artifact(
        onnx_proto,
        cand_onnx_path,
        sidecar_metadata={
            "day": 66,
            "run_id": run_id,
            "feature_store_version": FEATURE_STORE_VERSION,
            "schema_sha256": schema_fingerprint(),
            "onnx_model_path": cand_onnx_path.name,
            "onnx_model_sha256": None,  # Populated below
        },
    )
    # Re-write `.onnx.meta.json` cleanly with exact verified SHA-256 digest!
    meta_sidecar_path = Path(f"{cand_onnx_path}.meta.json")
    meta_sidecar_path.write_text(
        json.dumps(
            {
                "day": 66,
                "run_id": run_id,
                "feature_store_version": FEATURE_STORE_VERSION,
                "schema_sha256": schema_fingerprint(),
                "feature_count": len(feature_cols),
                "onnx_model_path": cand_onnx_path.name,
                "onnx_model_sha256": onnx_sha,
                "onnx_model_bytes": onnx_bytes,
            },
            indent=2,
        )
        + "\n",
        encoding="utf-8",
    )

    parity = _verify_candidate_onnx_parity(
        cand_model,
        cand_onnx_path,
        X_holdout.iloc[: min(4000, len(X_holdout))].to_numpy(dtype=np.float32),
    )

    delta_pr = (
        round(cand_metrics.pr_auc - float(champion_metrics["pr_auc"]), 4)
        if champion_metrics and "pr_auc" in champion_metrics
        else None
    )
    delta_f1 = (
        round(cand_metrics.f1 - float(champion_metrics["f1"]), 4)
        if champion_metrics and "f1" in champion_metrics
        else None
    )

    def _rel_display(path: Path) -> str:
        try:
            return str(path.relative_to(repo_root)).replace("\\", "/")
        except ValueError:
            return str(path).replace("\\", "/")

    report = Day66RetrainingReport(
        day=66,
        dag_id=dag_id,
        run_id=run_id,
        run_type=run_type,
        logical_date=logical_dt,
        schedule=schedule,
        status="RETRAINED_CANDIDATE_READY" if parity.parity_passed else "PARITY_FAILED",
        generated_at_utc=datetime.now(timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ"),
        feature_store_version=FEATURE_STORE_VERSION,
        schema_sha256=schema_fingerprint(),
        dataset_source=src_label,
        verified_labels=summary,
        champion_metrics=champion_metrics,
        candidate_metrics=cand_dict,
        delta_pr_auc=delta_pr,
        delta_f1=delta_f1,
        calibration=cal_metrics,
        onnx_parity=parity,
        candidate_json_path=_rel_display(cand_json_path),
        candidate_onnx_path=_rel_display(cand_onnx_path),
        candidate_onnx_sha256=onnx_sha,
        candidate_onnx_bytes=onnx_bytes,
        train_time_ms=round(train_ms, 2),
        outcome_certified="New model trained from verified data.",
    )
    write_day66_retraining_receipt(report, report_path=resolved_report)
    return report
