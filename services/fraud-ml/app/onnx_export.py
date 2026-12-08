# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 4: FRAUD AI ENGINE (Phase 4, Day 47: Deterministic ONNX Export & Parity)
# FILE: services/fraud-ml/app/onnx_export.py
# PURPOSE: Compile Day 46 XGBoost Trees -> Portable `.onnx` Graph & Prove Parity
# ==============================================================================
#
# 📚 COMPUTER SCIENCE & ONNX SERIALIZATION PRIMER FOR BEGINNERS:
#
# 1. WHY EXPORT `.onnx` INSTEAD OF LOADING `xgboost` INSIDE EVERY API WORKER?
#    Think of Python ML libraries like heavy factory machinery vs. a compiled engine:
#      - Training needs `pandas`, `scikit-learn`, `scipy`, `xgboost` (~200+ MB RSS),
#        DataFrame dtype validation, and multi-thread DMatrix allocators. On Day 46,
#        one single-row pandas `predict_proba` call averaged `21.04 ms` locally —
#        nearly DOUBLE NOVARIS's `< 12 ms` real-time inference budget!
#      - **ONNX (Open Neural Network Exchange)** compiles our `100` XGBoost trees ONCE
#        into a language-neutral **Protobuf binary graph** (`ai.onnx.ml.TreeEnsembleClassifier`).
#      - At runtime, C++ **`onnxruntime`** executes compiled SIMD tree traversal directly
#        over contiguous `float32[1, 37]` buffers in **`~0.05–0.20 ms` (`~100x+` faster!)**
#        — completely outside Python ML training dependencies!
#
# 2. WHY `f0 .. f36` FEATURE RENAMING IS MANDATORY FOR `onnxmltools`:
#    When `XGBClassifier.fit(df)` trains on a pandas `DataFrame`, XGBoost embeds column
#    names like `"V14"` or `"hour_sin"` inside the JSON booster. However, `onnxmltools`'s
#    tree parser enforces positional `f0, f1, ..., f{D-1}` indices matching tensor slots.
#    `_clone_booster_with_onnx_feature_names()` clones raw JSON weights safely into an
#    isolated temporary model and maps names deterministically (`0 -> "f0"` .. `36 -> "f36"`)
#    WITHOUT mutating your original saved Day 46 artifact!
#
# 3. NUMERICAL PARITY (`max_abs_diff < 1e-5` & IEEE-754 FLOAT32 VS FLOAT64):
#    ONNX TreeEnsemble stores split thresholds and leaf outputs in **32-bit IEEE-754
#    floats** (`~7` decimal digits of precision), while Day 46 Python runs `float64`.
#    Proving `max |p_onnx - p_xgb| <= 1e-5` across ALL `85,118` holdout payments guarantees
#    zero threshold boundary flips (`TP/FP/FN/TN` remain mathematically locked!).
# ==============================================================================

from __future__ import annotations

from dataclasses import asdict, dataclass
from datetime import datetime, timezone
import hashlib
import json
from pathlib import Path
import time
from typing import Any, Dict, List, Optional, Tuple

import numpy as np
import onnx
from onnx import helper as onnx_helper
import onnxmltools
from onnxmltools.convert.common.data_types import FloatTensorType
import onnxruntime as ort
import pandas as pd
from sklearn.model_selection import train_test_split
from xgboost import XGBClassifier

from app.eda import TARGET_COLUMN, load_fraud_dataset
from app.features import (
    FEATURE_STORE_VERSION,
    KAGGLE_MODEL_FEATURE_ORDER,
    engineer_tabular_features_batch,
    schema_fingerprint,
)
from app.train_baseline import load_xgb_baseline_model


# ==============================================================================
# 1. IMMUTABLE DATA CONTRACTS FOR DAY 47 ONNX TELEMETRY & PARITY VERIFICATION
# ==============================================================================


@dataclass(frozen=True)
class ONNXParityMetrics:
    """Numerical equality proof comparing compiled C++ ONNX Runtime vs original XGBoost."""

    sample_count: int
    max_abs_diff_prob: float
    mean_abs_diff_prob: float
    p99_abs_diff_prob: float
    label_agreement_rate: float
    label_mismatches: int
    parity_tolerance: float
    parity_passed: bool

    def to_dict(self) -> Dict[str, Any]:
        return asdict(self)


@dataclass(frozen=True)
class ONNXBenchmarkLatency:
    """Side-by-side latency comparison motivating Day 48 ONNX FastAPI deployment."""

    warmup_runs: int
    benchmark_runs: int
    batch_rows: int
    xgb_batch_infer_ms: float
    onnx_batch_infer_ms: float
    xgb_single_row_df_mean_ms: float
    onnx_single_row_mean_ms: float
    onnx_single_row_p50_ms: float
    onnx_single_row_p95_ms: float
    onnx_single_row_p99_ms: float
    single_row_speedup_x: float

    def to_dict(self) -> Dict[str, Any]:
        return asdict(self)


@dataclass(frozen=True)
class ONNXExportReport:
    """Complete reproducible record of Day 47 `.onnx` serialization, validation & parity."""

    day: int
    generated_at_utc: str
    dataset_source: str
    feature_store_version: str
    schema_sha256: str
    feature_count: int
    source_xgb_model_path: str
    source_xgb_bytes: int
    onnx_model_path: str
    onnx_model_sha256: str
    onnx_model_bytes: int
    compression_ratio_vs_json: float
    opset_version: int
    ml_opset_version: int
    ir_version: int
    graph_nodes_count: int
    input_tensor_name: str
    input_tensor_shape: str
    output_names: List[str]
    onnx_execution_providers: List[str]
    parity: ONNXParityMetrics
    latency: ONNXBenchmarkLatency
    outcome_certified: str

    def to_dict(self) -> Dict[str, Any]:
        """Serialize nested dataclasses cleanly into JSON primitives."""
        return asdict(self)


# ==============================================================================
# 2. DETERMINISTIC XGBOOST -> ONNX CONVERTER & PROTOBUF GRAPH VALIDATOR
# ==============================================================================


def _clone_booster_with_onnx_feature_names(
    model: XGBClassifier,
    num_features: int,
) -> XGBClassifier:
    """Clone an XGBClassifier cleanly with positional `f0..f{D-1}` feature names for ONNX.

    We export raw JSON bytes in-memory and reload into a fresh XGBClassifier so the
    caller's model object (carrying human names like `V14` for SHAP) stays untouched.
    """
    # Clone in memory via raw UTF-8 JSON bytes (`save_raw("json")`) so we NEVER mutate
    # the caller's trained XGBClassifier `feature_names` needed by Day 51 TreeSHAP!
    raw_booster_json = bytearray(model.get_booster().save_raw("json"))
    cloned = XGBClassifier()
    cloned.load_model(raw_booster_json)
    # Assign deterministic positional identifiers (`f0`..`f36`) required by onnxmltools parser
    cloned.get_booster().feature_names = [f"f{idx}" for idx in range(num_features)]
    return cloned


def convert_xgb_to_onnx_model(
    model: XGBClassifier,
    *,
    feature_count: int = len(KAGGLE_MODEL_FEATURE_ORDER),
    input_name: str = "float_input",
    target_opset: int = 15,
    extra_metadata: Optional[Dict[str, str]] = None,
) -> onnx.ModelProto:
    """Convert a trained `XGBClassifier` into a validated `.onnx` Protobuf computation graph."""
    if feature_count < 1:
        raise ValueError(f"feature_count must be >= 1, got {feature_count}")

    # Step 1: Isolate a clean positional copy (`f0..f{D-1}`) safe for onnxmltools XML translation
    cloned_model = _clone_booster_with_onnx_feature_names(model, num_features=feature_count)
    # Dynamic batch axis (`None`) lets ONE `.onnx` binary serve both 1-row live traffic & 85k batches
    initial_types = [(input_name, FloatTensorType([None, int(feature_count)]))]

    # Step 2: Compile trees into ONNX `ai.onnx.ml.TreeEnsembleClassifier`.
    # Note: pass integer `target_opset=15` (`onnxmltools 1.16.0` rejects dict opsets cleanly!).
    onnx_model = onnxmltools.convert_xgboost(
        cloned_model,
        initial_types=initial_types,
        target_opset=int(target_opset),
    )

    # Step 3: Stamp immutable NOVARIS governance metadata inside `.onnx` Protobuf properties cleanly
    # so even standalone `.onnx` copies retain their exact Day 45 `schema_sha256` lock!
    props = {
        "novaris.day": "47",
        "novaris.feature_store_version": FEATURE_STORE_VERSION,
        "novaris.schema_sha256": schema_fingerprint(),
        "novaris.feature_count": str(feature_count),
    }
    if extra_metadata:
        props.update({str(k): str(v) for k, v in extra_metadata.items()})
    onnx_helper.set_model_props(onnx_model, props)

    # Step 4: Strict official Protobuf structural validation: checks opset types, edges, shapes & nodes!
    onnx.checker.check_model(onnx_model)
    return onnx_model


def save_onnx_artifact(
    onnx_model: onnx.ModelProto,
    onnx_path: Path,
    *,
    sidecar_metadata: Optional[Dict[str, Any]] = None,
) -> Tuple[int, str]:
    """Write validated `.onnx` graph to disk cleanly, returning `(byte_size, sha256_hex)`."""
    # Ensure destination `models/` folder exists before writing binary Protobuf weights
    onnx_path.parent.mkdir(parents=True, exist_ok=True)
    onnx.save_model(onnx_model, str(onnx_path))

    # Hash exact serialized `.onnx` file bytes for Day 48 startup integrity checks
    raw_bytes = onnx_path.read_bytes()
    sha256_hex = hashlib.sha256(raw_bytes).hexdigest()
    size_bytes = len(raw_bytes)

    if sidecar_metadata is not None:
        # Store human-readable sidecar (`*.onnx.meta.json`) beside compact Protobuf weights
        meta_path = Path(f"{onnx_path}.meta.json")
        payload = {
            **sidecar_metadata,
            "onnx_model_sha256": sha256_hex,
            "onnx_model_bytes": size_bytes,
        }
        meta_path.write_text(json.dumps(payload, indent=2) + "\n", encoding="utf-8")

    return size_bytes, sha256_hex


# ==============================================================================
# 3. C++ ONNX RUNTIME SESSION LOADER, PREDICTION ADAPTER & PARITY AUDITOR
# ==============================================================================


def load_onnx_session(
    onnx_path: Path,
    *,
    intra_op_threads: int = 1,
) -> ort.InferenceSession:
    """Load compiled `.onnx` model into C++ `onnxruntime.InferenceSession` cleanly from disk."""
    # Fail loudly if binary missing so serving pods never boot half-initialized (`/ready = 503`)
    if not onnx_path.exists():
        raise FileNotFoundError(f"Serialized ONNX fraud model not found: {onnx_path}")

    opts = ort.SessionOptions()
    # Pin single-thread execution per session for ultra-low single-row latency without OpenMP contention!
    opts.intra_op_num_threads = int(max(intra_op_threads, 1))
    opts.inter_op_num_threads = 1
    # Run constant folding, layout optimization & tree fusion ONCE during session creation
    opts.graph_optimization_level = ort.GraphOptimizationLevel.ORT_ENABLE_ALL

    return ort.InferenceSession(
        str(onnx_path),
        sess_options=opts,
        providers=["CPUExecutionProvider"],
    )


def predict_proba_onnx(
    session: ort.InferenceSession,
    features: np.ndarray | pd.DataFrame,
    *,
    input_name: Optional[str] = None,
) -> Tuple[np.ndarray, np.ndarray]:
    """Execute ONNX Runtime inference cleanly and extract `(labels_int64, fraud_probs_float64)`."""
    # Auto-detect ONNX input tensor slot (`"float_input"`) if caller omits explicit name
    resolved_input = input_name or session.get_inputs()[0].name
    # Cast cleanly into contiguous C-order `float32` so C++ ORT avoids runtime strides or copies
    if isinstance(features, pd.DataFrame):
        x32 = np.ascontiguousarray(features.to_numpy(dtype=np.float32), dtype=np.float32)
    else:
        x32 = np.ascontiguousarray(features, dtype=np.float32)

    # Seamlessly promote single-transaction 1D vectors `(37,)` -> 2D batch shape `(1, 37)`
    if x32.ndim == 1:
        x32 = x32.reshape(1, -1)

    outputs = session.run(None, {resolved_input: x32})
    labels = np.asarray(outputs[0], dtype=np.int64).ravel()

    # Handle both compact float32[N, 2] probability tensors AND ZipMap dict lists defensively
    raw_probs = outputs[1]
    if isinstance(raw_probs, list):
        fraud_probs = np.array([float(row[1]) for row in raw_probs], dtype=np.float64)
    else:
        prob_arr = np.asarray(raw_probs, dtype=np.float64)
        fraud_probs = prob_arr[:, 1] if prob_arr.ndim == 2 and prob_arr.shape[1] >= 2 else prob_arr.ravel()

    return labels, fraud_probs


def verify_xgb_vs_onnx_parity(
    xgb_model: XGBClassifier,
    ort_session: ort.InferenceSession,
    X_frame: pd.DataFrame,
    *,
    atol: float = 1e-5,
    threshold: float = 0.50,
    input_name: Optional[str] = None,
) -> ONNXParityMetrics:
    """Prove mathematical prediction equality across every holdout transaction."""
    # Compute Python float64 baseline probabilities vs standalone C++ ORT float32 probabilities
    xgb_probs = xgb_model.predict_proba(X_frame.astype(np.float64))[:, 1]
    _, ort_probs = predict_proba_onnx(ort_session, X_frame, input_name=input_name)

    # Measure pointwise absolute probability differences across all N holdout transactions
    abs_diffs = np.abs(ort_probs - xgb_probs)
    max_diff = float(np.max(abs_diffs))
    mean_diff = float(np.mean(abs_diffs))
    p99_diff = float(np.percentile(abs_diffs, 99))

    # Verify thresholded hard decisions (`>= threshold`) match cleanly with zero boundary flips!
    xgb_labels = (xgb_probs >= threshold).astype(np.int64)
    ort_labels = (ort_probs >= threshold).astype(np.int64)
    mismatches = int(np.sum(xgb_labels != ort_labels))
    agreement = float(np.mean(xgb_labels == ort_labels))

    return ONNXParityMetrics(
        sample_count=int(len(X_frame)),
        max_abs_diff_prob=float(f"{max_diff:.10g}"),
        mean_abs_diff_prob=float(f"{mean_diff:.10g}"),
        p99_abs_diff_prob=float(f"{p99_diff:.10g}"),
        label_agreement_rate=round(agreement, 6),
        label_mismatches=mismatches,
        parity_tolerance=float(atol),
        parity_passed=bool(max_diff <= atol and mismatches == 0),
    )


def benchmark_single_row_and_batch_latency(
    xgb_model: XGBClassifier,
    ort_session: ort.InferenceSession,
    X_frame: pd.DataFrame,
    *,
    warmup_runs: int = 25,
    benchmark_runs: int = 250,
    input_name: Optional[str] = None,
) -> ONNXBenchmarkLatency:
    """Measure vectorized batch vs single-row real-time runtime speedup cleanly."""
    # Prepare both float64 DataFrame (Python XGBoost) & C-order float32 array (ONNX Runtime)
    resolved_input = input_name or ort_session.get_inputs()[0].name
    X64 = X_frame.astype(np.float64)
    X32 = np.ascontiguousarray(X_frame.to_numpy(dtype=np.float32), dtype=np.float32)

    # Batch inference comparison over entire holdout frame using nanosecond clock precision
    t0 = time.perf_counter_ns()
    _ = xgb_model.predict_proba(X64)[:, 1]
    xgb_batch_ms = (time.perf_counter_ns() - t0) / 1_000_000.0

    t1 = time.perf_counter_ns()
    _ = ort_session.run(None, {resolved_input: X32})
    onnx_batch_ms = (time.perf_counter_ns() - t1) / 1_000_000.0

    # Warm-up CPU instruction caches for fair single-transaction API simulation
    row_df = X64.iloc[[0]]
    row_32 = X32[[0]]
    for _ in range(warmup_runs):
        _ = xgb_model.predict_proba(row_df)
        _ = ort_session.run(None, {resolved_input: row_32})

    # Measure Python/pandas XGBoost single-row overhead across repeated requests (cap 50 due to ~30ms/row)
    xgb_runs = min(benchmark_runs, 50)
    xgb_times: List[float] = []
    for _ in range(xgb_runs):
        s = time.perf_counter_ns()
        _ = xgb_model.predict_proba(row_df)
        xgb_times.append((time.perf_counter_ns() - s) / 1_000_000.0)

    # Measure C++ ONNX Runtime single-row inference latency over raw `float32[1, 37]` slice
    ort_times: List[float] = []
    for _ in range(benchmark_runs):
        s = time.perf_counter_ns()
        _ = ort_session.run(None, {resolved_input: row_32})
        ort_times.append((time.perf_counter_ns() - s) / 1_000_000.0)

    # Aggregate mean, percentiles & speedup factor motivating Day 48 FastAPI ONNX integration
    ort_arr = np.asarray(ort_times, dtype=np.float64)
    xgb_mean = float(np.mean(xgb_times))
    ort_mean = float(np.mean(ort_arr))
    speedup = xgb_mean / max(ort_mean, 1e-6)

    return ONNXBenchmarkLatency(
        warmup_runs=int(warmup_runs),
        benchmark_runs=int(benchmark_runs),
        batch_rows=int(len(X_frame)),
        xgb_batch_infer_ms=round(xgb_batch_ms, 3),
        onnx_batch_infer_ms=round(onnx_batch_ms, 3),
        xgb_single_row_df_mean_ms=round(xgb_mean, 4),
        onnx_single_row_mean_ms=round(ort_mean, 4),
        onnx_single_row_p50_ms=round(float(np.percentile(ort_arr, 50)), 4),
        onnx_single_row_p95_ms=round(float(np.percentile(ort_arr, 95)), 4),
        onnx_single_row_p99_ms=round(float(np.percentile(ort_arr, 99)), 4),
        single_row_speedup_x=round(speedup, 2),
    )


# ==============================================================================
# 4. END-TO-END DAY 47 SERIALIZATION, DISK RELOAD & PARITY ORCHESTRATOR
# ==============================================================================


def export_and_verify_day47_onnx(
    *,
    xgb_model_path: Optional[Path] = None,
    onnx_out_path: Optional[Path] = None,
    csv_path: Optional[str | Path] = None,
    synthetic_rows: int = 12_000,
    seed: int = 46,
    target_opset: int = 15,
    parity_atol: float = 1e-5,
    input_tensor_name: str = "float_input",
    warmup_runs: int = 25,
    benchmark_runs: int = 250,
) -> ONNXExportReport:
    """Export Day 46 XGBoost weights to `.onnx`, reload cleanly in C++ ORT & prove parity.

    If `xgb_model_path` is provided and exists on disk, Day 46's exact trained artifact
    (`xgb_fraud_baseline_v1.json`) is converted directly. Otherwise (e.g. isolated unit
    tests), trains a clean synthetic baseline automatically before exporting `.onnx`!
    """
    default_root = Path(__file__).resolve().parent.parent
    src_xgb_path = xgb_model_path or (default_root / "models" / "xgb_fraud_baseline_v1.json")
    dst_onnx_path = onnx_out_path or (default_root / "models" / "xgb_fraud_baseline_v1.onnx")

    raw_df, source_label = load_fraud_dataset(
        csv_path=csv_path,
        synthetic_rows=synthetic_rows,
        seed=seed,
    )
    feat_df = engineer_tabular_features_batch(raw_df, deduplicate=True)
    feature_cols = list(KAGGLE_MODEL_FEATURE_ORDER)
    X = feat_df[feature_cols].astype(np.float64)
    y = feat_df[TARGET_COLUMN].to_numpy(dtype=np.int64)

    # Recreate exact Day 46 holdout partition (`test_size=0.30, stratify=y, seed=46`)
    X_train, X_test, y_train, _ = train_test_split(
        X, y, test_size=0.30, random_state=seed, stratify=y
    )

    if src_xgb_path.exists():
        xgb_model = load_xgb_baseline_model(src_xgb_path)
    else:
        # Clean synthetic fallback path when unit-testing isolated empty directories
        xgb_model = XGBClassifier(
            n_estimators=50,
            max_depth=4,
            learning_rate=0.1,
            subsample=0.8,
            colsample_bytree=0.8,
            tree_method="hist",
            eval_metric="aucpr",
            random_state=seed,
        )
        xgb_model.fit(X_train, y_train)
        src_xgb_path.parent.mkdir(parents=True, exist_ok=True)
        xgb_model.get_booster().save_model(str(src_xgb_path))

    source_xgb_bytes = int(src_xgb_path.stat().st_size)

    # Convert to `.onnx`, validate Protobuf schema, persist & reload cleanly in C++ runtime
    onnx_model = convert_xgb_to_onnx_model(
        xgb_model,
        feature_count=len(feature_cols),
        input_name=input_tensor_name,
        target_opset=target_opset,
        extra_metadata={"novaris.source_xgb": src_xgb_path.name},
    )

    sidecar_meta = {
        "day": 47,
        "feature_store_version": FEATURE_STORE_VERSION,
        "schema_sha256": schema_fingerprint(),
        "feature_names": feature_cols,
        "input_tensor_name": input_tensor_name,
        "input_shape": ["batch", len(feature_cols)],
        "target_opset": int(target_opset),
        "parity_tolerance": float(parity_atol),
        "source_xgb_model": src_xgb_path.name,
    }
    onnx_bytes, onnx_sha256 = save_onnx_artifact(
        onnx_model,
        dst_onnx_path,
        sidecar_metadata=sidecar_meta,
    )

    # Reload strictly from disk inside isolated ONNX Runtime session (`outside Python XGBoost!`)
    ort_session = load_onnx_session(dst_onnx_path, intra_op_threads=1)
    parity = verify_xgb_vs_onnx_parity(
        xgb_model,
        ort_session,
        X_test,
        atol=parity_atol,
        input_name=input_tensor_name,
    )
    if not parity.parity_passed:
        raise AssertionError(
            f"ONNX parity check failed: max_abs_diff={parity.max_abs_diff_prob} > {parity_atol} "
            f"(label_mismatches={parity.label_mismatches})"
        )

    latency = benchmark_single_row_and_batch_latency(
        xgb_model,
        ort_session,
        X_test,
        warmup_runs=warmup_runs,
        benchmark_runs=benchmark_runs,
        input_name=input_tensor_name,
    )

    ml_opset = next((int(imp.version) for imp in onnx_model.opset_import if imp.domain == "ai.onnx.ml"), 0)
    default_opset = next((int(imp.version) for imp in onnx_model.opset_import if imp.domain in ("", "ai.onnx")), int(target_opset))

    return ONNXExportReport(
        day=47,
        generated_at_utc=datetime.now(timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ"),
        dataset_source=source_label,
        feature_store_version=FEATURE_STORE_VERSION,
        schema_sha256=schema_fingerprint(),
        feature_count=len(feature_cols),
        source_xgb_model_path=src_xgb_path.name,
        source_xgb_bytes=source_xgb_bytes,
        onnx_model_path=dst_onnx_path.name,
        onnx_model_sha256=onnx_sha256,
        onnx_model_bytes=onnx_bytes,
        compression_ratio_vs_json=round(float(source_xgb_bytes) / float(max(onnx_bytes, 1)), 2),
        opset_version=default_opset,
        ml_opset_version=ml_opset,
        ir_version=int(onnx_model.ir_version),
        graph_nodes_count=len(onnx_model.graph.node),
        input_tensor_name=input_tensor_name,
        input_tensor_shape=f"[None, {len(feature_cols)}]",
        output_names=[out.name for out in ort_session.get_outputs()],
        onnx_execution_providers=list(ort_session.get_providers()),
        parity=parity,
        latency=latency,
        outcome_certified="ONNX model loads and predicts correctly.",
    )
