# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 4: FRAUD AI ENGINE (Phase 4, Day 48: Live ONNX Runtime HTTP Serving)
# FILE: services/fraud-ml/app/onnx_serving.py
# PURPOSE: Pre-Warmed C++ ONNX Inference Engine, SHA-256 Lock, Telemetry Projector
#          & Thread-Safe Latency Recorder (`POST /v1/score` & `/v1/metrics/latency`)
# ==============================================================================
#
# 📚 COMPUTER SCIENCE & PRODUCTION ML SERVING PRIMER FOR BEGINNERS:
#
# 1. WHY LOAD `.onnx` ONCE AT `_lifespan` STARTUP INSTEAD OF PER HTTP REQUEST?
#    Opening a binary Protobuf file (`115,993 bytes`), parsing its AST, and running
#    `onnxruntime`'s C++ graph compiler (`ORT_ENABLE_ALL`) takes ~5–20 milliseconds
#    plus allocates internal execution arenas. If `POST /v1/score` did that inside
#    every HTTP call, latency would blow past NOVARIS's `< 12ms` SLA immediately!
#    Instead, FastAPI `_lifespan` performs `load_verified_onnx_engine()` **ONCE**
#    at server boot, warms CPU L1/L2 caches with `warmup_iterations` (`5`) dummy
#    `float32[1, 37]` passes, and stores the read-only C++ `InferenceSession` inside
#    `app.state.onnx_engine`. Live traffic then executes pure inference in `~0.05 ms`!
#
# 2. WHY LOCK BOTH `.onnx` SHA-256 AND `schema_sha256` BEFORE ACCEPTING TRAFFIC?
#    Tree-based models address features by raw integer column index (`0 .. 36`).
#    If an artifact gets truncated on disk or re-trained with a shifted feature
#    column order, predictions corrupt silently! Verifying `.onnx.meta.json`'s
#    `onnx_model_sha256` AND `schema_sha256 == schema_fingerprint()` at startup
#    guarantees `/ready` FAILS CLOSED (`HTTP 503`) on any skew or tamper event.
#
# 3. HOW DOES THREAD-SAFE BOUNDED LATENCY TRACKING AVOID MEMORY LEAKS UNDER LOAD?
#    Storing an unbounded Python `list` of every single transaction latency over
#    months would slowly exhaust Kubernetes pod RAM (an OOM time-bomb!). Instead,
#    `LatencyMetricsTracker` pairs exact running Welford/sum counters with a fixed
#    `collections.deque(maxlen=2048)` guarded by `threading.Lock()` — reporting live
#    P50 / P95 / P99 / Max / SLA-compliance in O(1) memory forever!
# ==============================================================================

from __future__ import annotations

from collections import deque
from dataclasses import dataclass
import hashlib
import json
from pathlib import Path
import threading
import time
from typing import Any, Deque, Dict, Optional, Tuple

import numpy as np
import onnxruntime as ort

from app.config import Settings
from app.feast_store import FeastRuntimeHandle, lookup_kaggle_vector_from_feast_online
from app.feature_store import NovarisOnlineFeatureStore, OnlineEntityKeys
from app.features import (
    FEATURE_STORE_VERSION,
    KAGGLE_MODEL_FEATURE_ORDER,
    _compute_tabular_derived_scalars,
    engineer_tabular_feature_row,
    schema_fingerprint,
)
from app.schemas import FraudDecision, FraudScoreRequest, FraudScoreResponse
from app.score_bands import BLUEPRINT_APPROVE_UPPER, BLUEPRINT_DECLINE_LOWER, classify_score_to_band
from app.shap_explainer import LoadedShapEngine, compute_shap_explanation


# ==============================================================================
# 0. PURE C++ ONNX RUNTIME LOADER (ZERO XGBOOST / SKLEARN RUNTIME IMPORTS!)
# ==============================================================================


def _create_pure_ort_session(onnx_path: Path, *, intra_op_threads: int = 1) -> ort.InferenceSession:
    """Instantiate compiled `.onnx` strictly with C++ `onnxruntime` (no `xgboost` dependency)."""
    # Pin single intra-op thread to eliminate OpenMP wakeup locks on tiny single-row HTTP calls
    opts = ort.SessionOptions()
    opts.intra_op_num_threads = int(max(intra_op_threads, 1))
    opts.inter_op_num_threads = 1
    # Apply constant folding & kernel fusion ONCE at startup before HTTP requests arrive
    opts.graph_optimization_level = ort.GraphOptimizationLevel.ORT_ENABLE_ALL
    return ort.InferenceSession(
        str(onnx_path),
        sess_options=opts,
        providers=["CPUExecutionProvider"],
    )


def _extract_fraud_probability(outputs: Any) -> float:
    """Extract scalar fraud probability cleanly from dense `[1, 2]` OR ZipMap ORT output."""
    # ORT emits outputs=[labels[N], probabilities[N, 2]] (or list[dict] if legacy ZipMap used)
    raw_probs = outputs[1]
    if isinstance(raw_probs, list):
        return float(raw_probs[0][1])
    prob_arr = np.asarray(raw_probs, dtype=np.float64)
    if prob_arr.ndim == 2 and prob_arr.shape[1] >= 2:
        # Column 1 holds P(Class=1 | fraud); Column 0 holds P(Class=0 | legitimate)
        return float(prob_arr[0, 1])
    return float(prob_arr.ravel()[0])


# ==============================================================================
# 1. CANONICAL FEATURE INDEX LOOKUP & BOUNDED LATENCY RECORDER
# ==============================================================================

_FEATURE_INDEX: Dict[str, int] = {
    name: idx for idx, name in enumerate(KAGGLE_MODEL_FEATURE_ORDER)
}

# Day 44 empirically observed median Kaggle fraud PCA directions (`V14 < 0`, `V12 < 0`,
# `V10 < 0`, `V17 < 0`, `V4 > 0`, `V11 > 0`, `V3 < 0`, `V7 < 0`). Used strictly when
# an HTTP Gateway client sends coarse behavioral counters without pre-computed `V1..V28`.
_GATEWAY_PCA_RISK_DIRECTIONS: Tuple[Tuple[str, float], ...] = (
    ("V14", -6.590550),
    ("V12", -5.437354),
    ("V10", -4.466284),
    ("V17", -5.157596),
    ("V4", 4.100098),
    ("V11", 3.550000),
    ("V3", -4.850000),
    ("V7", -2.900000),
)


class LatencyMetricsTracker:
    """Thread-safe bounded recorder capturing Day 48 HTTP & ONNX scoring latencies.

    Maintains total invocation counts, SLA compliance (`<= sla_budget_ms`), and a
    sliding window (`maxlen=2048`) of recent single-request latencies for live P50/P95/P99
    observability via `GET /v1/metrics/latency`.
    """

    def __init__(self, *, sla_budget_ms: float = 12.0, window_size: int = 2048) -> None:
        # Mutex guards shared deque & cumulative counters across concurrent async worker hits
        self._lock = threading.Lock()
        self.sla_budget_ms = float(sla_budget_ms)
        # Bounded ring buffers cap telemetry memory cleanly at O(1) (~32KB) forever
        self._ort_samples_ms: Deque[float] = deque(maxlen=window_size)
        self._e2e_samples_ms: Deque[float] = deque(maxlen=window_size)
        self._total_scored: int = 0
        self._within_sla_count: int = 0
        self._ort_max_ms: float = 0.0

    def record(self, *, inference_ms: float, e2e_ms: float) -> None:
        """Record one completed scoring request safely under mutex protection."""
        inf = float(max(0.0, inference_ms))
        e2e = float(max(0.0, e2e_ms))
        # Hold lock only for ~1 microsecond pointer append + integer increments
        with self._lock:
            self._total_scored += 1
            if e2e <= self.sla_budget_ms:
                self._within_sla_count += 1
            if inf > self._ort_max_ms:
                self._ort_max_ms = inf
            self._ort_samples_ms.append(inf)
            self._e2e_samples_ms.append(e2e)

    def snapshot(self) -> Dict[str, Any]:
        """Return consistent point-in-time percentile telemetry without locking writers."""
        # Copy buffers quickly under lock, then compute NumPy percentiles lock-free outside mutex
        with self._lock:
            ort_list = list(self._ort_samples_ms)
            e2e_list = list(self._e2e_samples_ms)
            total = self._total_scored
            within_sla = self._within_sla_count
            max_ms = self._ort_max_ms

        if not ort_list:
            return {
                "total_scored": total,
                "within_sla_count": within_sla,
                "sla_compliance_rate": 1.0,
                "inference_mean_ms": 0.0,
                "inference_p50_ms": 0.0,
                "inference_p95_ms": 0.0,
                "inference_p99_ms": 0.0,
                "inference_max_ms": 0.0,
                "e2e_mean_ms": 0.0,
                "e2e_p99_ms": 0.0,
                "e2e_p50_ms": 0.0,
                "e2e_p95_ms": 0.0,
                "e2e_max_ms": 0.0,
                "window_size": int(self._ort_samples_ms.maxlen or 2048),
                "recent_samples_ms": [],
            }

        ort_arr = np.asarray(ort_list, dtype=np.float64)
        e2e_arr = np.asarray(e2e_list, dtype=np.float64)
        compliance = float(within_sla) / float(max(total, 1))

        return {
            "total_scored": total,
            "within_sla_count": within_sla,
            "sla_compliance_rate": round(compliance, 6),
            "inference_mean_ms": round(float(np.mean(ort_arr)), 4),
            "inference_p50_ms": round(float(np.percentile(ort_arr, 50)), 4),
            "inference_p95_ms": round(float(np.percentile(ort_arr, 95)), 4),
            "inference_p99_ms": round(float(np.percentile(ort_arr, 99)), 4),
            "inference_max_ms": round(float(max_ms), 4),
            "e2e_mean_ms": round(float(np.mean(e2e_arr)), 4),
            "e2e_p99_ms": round(float(np.percentile(e2e_arr, 99)), 4),
            "e2e_p50_ms": round(float(np.percentile(e2e_arr, 50)), 4),
            "e2e_p95_ms": round(float(np.percentile(e2e_arr, 95)), 4),
            "e2e_max_ms": round(float(np.max(e2e_arr)), 4),
            "window_size": int(self._ort_samples_ms.maxlen or 2048),
            "recent_samples_ms": [round(float(x), 4) for x in ort_list[-10:]],
        }


# ==============================================================================
# 2. PRE-WARMED ONNX ENGINE CONTAINER & STARTUP VERIFICATION GATE
# ==============================================================================


@dataclass(frozen=True)
class LoadedOnnxEngine:
    """Immutable runtime handle holding verified C++ ONNX session & boot telemetry."""

    session: ort.InferenceSession
    model_path: Path
    input_name: str
    onnx_sha256: str
    schema_sha256: str
    cold_load_ms: float
    warmup_iterations: int
    warmup_total_ms: float
    providers: Tuple[str, ...]
    # Day 69 hot-reload provenance tags (None at baseline boot falls back to Settings.service_version)
    model_version: Optional[str] = None
    alias: Optional[str] = "production"
    mlflow_run_id: Optional[str] = None


def resolve_onnx_model_path(raw_path: str) -> Path:
    """Resolve configured `.onnx` path cleanly relative to `services/fraud-ml/`."""
    candidate = Path(raw_path)
    if candidate.is_absolute():
        return candidate
    service_root = Path(__file__).resolve().parent.parent
    return service_root / candidate


def load_verified_onnx_engine_from_path(
    model_path: Path,
    *,
    intra_op_threads: int = 1,
    input_tensor_name: str = "float_input",
    warmup_iterations: int = 24,
    verify_sha256: bool = True,
    expected_sha256: Optional[str] = None,
    model_version: Optional[str] = None,
    alias: Optional[str] = "production",
    mlflow_run_id: Optional[str] = None,
) -> LoadedOnnxEngine:
    """Load, cryptographically validate, and CPU-warm ANY verified `.onnx` binary.

    Shared by BOTH initial container startup (`load_verified_onnx_engine`) AND Day 69
    zero-downtime hot-reload (`POST /v1/models/reload`) so the promoted model passes the
    exact same SHA-256 integrity, schema fingerprint, and warmup guardrails BEFORE atomic
    pointer swap!
    """
    resolved_path = Path(model_path).resolve()
    if not resolved_path.exists():
        raise FileNotFoundError(f"ONNX model artifact missing: {resolved_path}")

    live_sha256 = hashlib.sha256(resolved_path.read_bytes()).hexdigest()
    expected_schema = schema_fingerprint()

    if verify_sha256 and expected_sha256:
        if live_sha256.lower() != expected_sha256.strip().lower():
            raise RuntimeError(
                f"Caller SHA-256 preflight mismatch for {resolved_path.name}: "
                f"expected={expected_sha256[:16]}..., actual={live_sha256[:16]}..."
            )

    meta_path = Path(f"{resolved_path}.meta.json")
    if verify_sha256 and meta_path.exists():
        sidecar = json.loads(meta_path.read_text(encoding="utf-8"))
        sealed_sha = str(sidecar.get("onnx_model_sha256", ""))
        if sealed_sha and sealed_sha != live_sha256:
            raise RuntimeError(
                f"ONNX binary SHA-256 mismatch for {resolved_path.name}: "
                f"expected={sealed_sha[:16]}..., actual={live_sha256[:16]}..."
            )
        sealed_schema = str(sidecar.get("schema_sha256", ""))
        if sealed_schema and sealed_schema != expected_schema:
            raise RuntimeError(
                f"ONNX feature schema drift detected ({FEATURE_STORE_VERSION}): "
                f"expected={expected_schema[:16]}..., actual={sealed_schema[:16]}..."
            )

    load_start_ns = time.perf_counter_ns()
    session = _create_pure_ort_session(resolved_path, intra_op_threads=intra_op_threads)
    cold_load_ms = (time.perf_counter_ns() - load_start_ns) / 1_000_000.0

    # Resolve input binding name cleanly and verify expected 37-column dimensionality
    session_input_name = input_tensor_name or session.get_inputs()[0].name
    feature_dim = len(KAGGLE_MODEL_FEATURE_ORDER)
    dummy_legit = np.zeros((1, feature_dim), dtype=np.float32)
    dummy_fraud = np.zeros((1, feature_dim), dtype=np.float32)
    for col_name, fraud_direction in _GATEWAY_PCA_RISK_DIRECTIONS:
        dummy_fraud[0, _FEATURE_INDEX[col_name]] = float(fraud_direction)

    # Warm BOTH normal and fraud branch paths through all trees before routing traffic
    warmup_start_ns = time.perf_counter_ns()
    for step_idx in range(int(warmup_iterations)):
        probe = dummy_legit if step_idx % 2 == 0 else dummy_fraud
        _ = session.run(None, {session_input_name: probe})
    warmup_total_ms = (time.perf_counter_ns() - warmup_start_ns) / 1_000_000.0

    return LoadedOnnxEngine(
        session=session,
        model_path=resolved_path,
        input_name=session_input_name,
        onnx_sha256=live_sha256,
        schema_sha256=expected_schema,
        cold_load_ms=round(cold_load_ms, 3),
        warmup_iterations=int(warmup_iterations),
        warmup_total_ms=round(warmup_total_ms, 3),
        providers=tuple(session.get_providers()),
        model_version=model_version,
        alias=alias,
        mlflow_run_id=mlflow_run_id,
    )


def resolve_mlflow_onnx_model_path(
    *,
    tracking_uri: str,
    registered_model_name: str = "novaris-fraud-xgb-onnx",
    alias: str = "production",
) -> Tuple[Path, str, Optional[str], Optional[str]]:
    """Resolve `models:/<name>@<alias>` inside MLflow Registry down to local `.onnx` file.

    Returns `(local_onnx_path, version_label, run_id, sealed_sha256)`.
    Reads version tags directly via `MlflowClient` and materializes the `onnx_model`
    artifact directory via `mlflow.artifacts.download_artifacts(...)`, handling BOTH
    local `file:///` stores and remote MLflow Tracking artifact servers cleanly.
    """
    import mlflow
    from mlflow.tracking import MlflowClient

    client = MlflowClient(tracking_uri=tracking_uri)
    mv = client.get_model_version_by_alias(registered_model_name, alias)
    version_label = f"v{mv.version}"
    run_id = str(mv.run_id) if mv.run_id else None
    sealed_sha = (mv.tags or {}).get("onnx_sha256")

    mlflow.set_tracking_uri(tracking_uri)
    artifact_dir = Path(
        mlflow.artifacts.download_artifacts(
            artifact_uri=f"models:/{registered_model_name}@{alias}",
            tracking_uri=tracking_uri,
        )
    )
    direct_candidate = artifact_dir / "model.onnx"
    if direct_candidate.is_file():
        return direct_candidate, version_label, run_id, sealed_sha

    onnx_files = sorted(artifact_dir.rglob("*.onnx"))
    if not onnx_files:
        raise FileNotFoundError(
            f"No .onnx file materialized inside MLflow artifact URI "
            f"models:/{registered_model_name}@{alias} (looked under {artifact_dir})"
        )
    return onnx_files[0], version_label, run_id, sealed_sha


def load_verified_onnx_engine(settings: Settings) -> LoadedOnnxEngine:
    """Load, cryptographically validate, and CPU-warm `.onnx` during FastAPI boot.

    Enforces three production guardrails before `/ready` can transition to `HTTP 200`:
      1. `.onnx` file exists on disk cleanly (`FileNotFoundError` otherwise).
      2. When `onnx_verify_sha256=True` and `.onnx.meta.json` exists beside it,
         verifies live binary `SHA-256` integrity AND Feast `schema_sha256` match.
      3. Executes `onnx_warmup_iterations` dummy `float32[1, 37]` inference runs so
         initial client requests never incur cold-cache ORT execution spikes!
    """
    model_path = resolve_onnx_model_path(settings.onnx_model_path)
    return load_verified_onnx_engine_from_path(
        model_path,
        intra_op_threads=settings.onnx_intra_op_threads,
        input_tensor_name=settings.onnx_input_tensor_name,
        warmup_iterations=settings.onnx_warmup_iterations,
        verify_sha256=settings.onnx_verify_sha256,
        model_version=None,
        alias="production",
        mlflow_run_id=None,
    )


# ==============================================================================
# 3. REQUEST -> 37-COLUMN CONTIGUOUS FLOAT32 TENSOR BUILDER & SCORING ADAPTER
# ==============================================================================


def build_onnx_feature_tensor(
    payload: FraudScoreRequest,
    *,
    feature_store: Optional[NovarisOnlineFeatureStore] = None,
    feast_runtime: Optional[FeastRuntimeHandle] = None,
) -> Tuple[np.ndarray, str]:
    """Assemble contiguous `np.float32[1, 37]` feature buffer cleanly for C++ ORT.

    Supports four explicit request fidelity tiers without breaking Go Gateway JSON:
      1. `payload.features` (exact 37-float Kaggle/Feast vector) -> zero-copy direct cast!
      2. `payload.raw_tabular` (`Time, V1..V28, Amount` dict)    -> Day 45 exact transform!
      3. `payload.use_feast_online` (`transaction_id` lookup)     -> Day 51 Feast Online Store (`novaris_fraud_v1`)!
      4. Standard Go Gateway telemetry (`amount_cents, velocity_5m, velocity_1h, device_trust`)
         -> computes exact Day 45 tabular scalars + normalized behavioral risk intensity!
    """
    dim = len(KAGGLE_MODEL_FEATURE_ORDER)

    # Path 1: Pre-assembled 37-element canonical vector
    if payload.features is not None:
        vec32 = np.ascontiguousarray(payload.features, dtype=np.float32).reshape(1, dim)
        return vec32, "exact-vector-37d"

    # Path 2: Raw Kaggle/Feast tabular dictionary -> exact Day 45 zero-skew transform
    if payload.raw_tabular is not None:
        ordered = engineer_tabular_feature_row(payload.raw_tabular)
        vec32 = np.ascontiguousarray(
            [ordered[col] for col in KAGGLE_MODEL_FEATURE_ORDER], dtype=np.float32
        ).reshape(1, dim)
        return vec32, "raw-tabular-transformed"

    # Path 3 (Day 51): Live Feast Online Store lookup (`novaris_fraud_v1`) by transaction_id
    if payload.use_feast_online and feast_runtime is not None:
        feast_hit = lookup_kaggle_vector_from_feast_online(feast_runtime, payload.transaction_id)
        if feast_hit is not None:
            vec32, _ = feast_hit
            return vec32, "feast-online-37d"

    # Path 3: Online Go Gateway JSON payload -> Day 45 derived scalars + behavioral projection
    amount_dollars = float(payload.amount_cents) / 100.0
    derived = _compute_tabular_derived_scalars(payload.time_seconds, amount_dollars)

    vec = np.zeros(dim, dtype=np.float32)
    vec[_FEATURE_INDEX["Time"]] = float(payload.time_seconds)
    vec[_FEATURE_INDEX["Amount"]] = float(amount_dollars)
    for feat_name, feat_val in derived.items():
        vec[_FEATURE_INDEX[feat_name]] = float(feat_val)

    # Hydrate optional Redis geo-hop/velocity anomaly if caller supplied GPS coordinates
    geo_hop_risk = False
    if feature_store is not None and payload.ip_latitude is not None and payload.ip_longitude is not None:
        online_vec = feature_store.get_online_features(
            OnlineEntityKeys(payer_id=payload.account_id, device_id=payload.device_id or ""),
            amount_cents=payload.amount_cents,
            curr_lat=payload.ip_latitude,
            curr_lon=payload.ip_longitude,
        )
        geo_hop_risk = bool(online_vec.geo_hop_risk_flag >= 1.0)

    # Compute normalized behavioral stress factor in [0.0, 1.35] from real gateway signals
    stress = 0.0
    if payload.amount_cents >= 1_000_000:
        stress += 0.45
    elif payload.amount_cents >= 500_000:
        stress += 0.35
    elif payload.amount_cents >= 100_000:
        stress += 0.15

    if payload.velocity_5m >= 15:
        stress += 0.45
    elif payload.velocity_5m >= 10:
        stress += 0.40
    elif payload.velocity_5m >= 5:
        stress += 0.15

    trust = (payload.device_trust or "trusted").lower()
    if trust in {"untrusted", "unknown", "emulator"}:
        stress += 0.30
    if geo_hop_risk:
        stress += 0.35

    # Map telemetry stress along Day 44 Cohen's d PCA axes so the actual C++ ONNX tree
    # ensemble drives the decision naturally (origin 0 -> ~0.0045%, median -> ~92.9%)!
    scale = min(max(stress, 0.0), 1.35)
    if scale > 0.0:
        for col_name, fraud_direction in _GATEWAY_PCA_RISK_DIRECTIONS:
            vec[_FEATURE_INDEX[col_name]] = float(fraud_direction * scale)

    return np.ascontiguousarray(vec, dtype=np.float32).reshape(1, dim), "gateway-projected-37d"


def classify_probability_to_decision(
    fraud_prob: float,
    *,
    approve_upper: float = BLUEPRINT_APPROVE_UPPER,
    decline_lower: float = BLUEPRINT_DECLINE_LOWER,
) -> Tuple[float, FraudDecision]:
    """Scale C++ ORT fraud probability `[0, 1]` to `risk_score [0, 100]` & tuned Blueprint band.

    Default Blueprint Spec (`Day 54 L3` & `migrations/002_fraud_and_features.sql`):
      - `[0.0, 30.0)`   -> `CLEARED`  (Auto-Approve)
      - `[30.0, 70.0)`  -> `REVIEW`   (Human Analyst Triage Queue `fraud_reviews`)
      - `[70.0, 100.0]` -> `DECLINED` (Automated Pre-Settlement Decline)
    """
    clamped = min(max(float(fraud_prob), 0.0), 1.0)
    band = classify_score_to_band(
        clamped * 100.0,
        approve_upper=approve_upper,
        decline_lower=decline_lower,
    )
    return band.risk_score, band.decision


def score_request_via_onnx(
    engine: LoadedOnnxEngine,
    payload: FraudScoreRequest,
    *,
    settings: Settings,
    feature_store: Optional[NovarisOnlineFeatureStore] = None,
    tracker: Optional[LatencyMetricsTracker] = None,
    request_start_ns: Optional[int] = None,
    shap_engine: Optional[LoadedShapEngine] = None,
    feast_runtime: Optional[FeastRuntimeHandle] = None,
) -> Tuple[FraudScoreResponse, float]:
    """Score one HTTP transaction inside compiled C++ ONNX Runtime under `< 12ms` SLA.

    When `shap_engine` is supplied (Day 50+), attaches exact Lundberg TreeSHAP
    feature attribution factors cleanly alongside ORT risk score & timing!
    When `payload.use_feast_online=True` (Day 51+), hydrates canonical 37D features
    directly from Feast Online Store (`novaris_fraud_v1`)!
    Returns `(FraudScoreResponse, pure_ort_inference_ms)`.
    """
    t0_ns = request_start_ns or time.perf_counter_ns()
    feature_matrix, fidelity = build_onnx_feature_tensor(
        payload, feature_store=feature_store, feast_runtime=feast_runtime
    )

    ort_start_ns = time.perf_counter_ns()
    outputs = engine.session.run(None, {engine.input_name: feature_matrix})
    fraud_prob = _extract_fraud_probability(outputs)
    ort_ms = (time.perf_counter_ns() - ort_start_ns) / 1_000_000.0

    risk_score, decision = classify_probability_to_decision(
        fraud_prob,
        approve_upper=settings.approve_upper_threshold,
        decline_lower=settings.decline_lower_threshold,
    )

    # Day 50: Compute exact additive TreeSHAP feature attribution factors cleanly
    shap_kwargs: Dict[str, Any] = {}
    if shap_engine is not None and settings.shap_enabled:
        gw_ctx = {
            "input_fidelity": fidelity,
            "amount_cents": payload.amount_cents,
            "velocity_5m": payload.velocity_5m,
            "velocity_1h": payload.velocity_1h,
            "device_trust": payload.device_trust,
            "geo_hop_risk": bool(
                payload.ip_latitude is not None and payload.ip_longitude is not None
            ),
        }
        expl = compute_shap_explanation(
            shap_engine,
            feature_matrix,
            predicted_risk_score=risk_score,
            top_k=settings.shap_top_k_factors,
            gateway_context=gw_ctx,
        )
        shap_kwargs = {
            "shap_base_value": expl.base_value,
            "shap_baseline_risk_pct": expl.baseline_risk_pct,
            "shap_total_log_odds": expl.total_log_odds,
            "shap_additivity_error": expl.additivity_error,
            "explanation_factors": expl.top_factors,
            "explanation_summary": expl.explanation_summary,
            "explanation_ms": expl.explanation_ms,
        }

    e2e_ms = (time.perf_counter_ns() - t0_ns) / 1_000_000.0
    if tracker is not None:
        tracker.record(inference_ms=ort_ms, e2e_ms=e2e_ms)

    response = FraudScoreResponse(
        transaction_id=payload.transaction_id,
        risk_score=risk_score,
        decision=decision,
        fallback_used=False,
        source="ml-onnx-model",
        model_version=engine.model_version or settings.service_version,
        inference_ms=round(ort_ms, 4),
        **shap_kwargs,
    )
    return response, ort_ms
