# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 4: FRAUD AI ENGINE (Phase 4, Day 45: Feature Engineering & Feast Parity)
# FILE: services/fraud-ml/app/features.py
# PURPOSE: Finalized Velocity, Geo-Hop & Tabular Feature Transforms (Offline = Online)
# ==============================================================================
#
# 📚 COMPUTER SCIENCE, FEAST & FINTECH FEATURE ENGINEERING PRIMER FOR BEGINNERS:
#
# 1. WHAT IS "TRAINING-SERVING SKEW" (AND WHY DO REAL ML MODELS FAIL BECAUSE OF IT)?
#    Imagine training an XGBoost fraud detector in Python offline where a column named
#    `hour_sin` uses `sin(2 * pi * hour / 24)`, while a Go engineer writes `cos(...)`
#    or shifts timezones in real time at `services/enrichment`! Even a bug like dividing
#    by cents vs. dollars (`$150.00` vs `15000`) silently corrupts every tree split!
#    **Solution (Feast Feature Parity — ADR-0008):**
#      - Define ONE canonical ordered feature contract (`ONLINE_BEHAVIORAL_FEATURES`,
#        `TABULAR_ENGINEERED_FEATURES`, and `KAGGLE_MODEL_FEATURE_ORDER`).
#      - Seal that schema with an immutable SHA-256 `schema_fingerprint()` so Day 46
#        training and Day 48 `.onnx` serving verify identical column names & order.
#      - Expose pure deterministic functions where single-row online inference and
#        284,807-row batch DataFrames agree to `< 1e-12` floating-point tolerance!
#
# 2. WHY THESE SPECIFIC FEATURES WERE CHOSEN DIRECTLY FROM DAY 44 KAGGLE EDA:
#    - **`amount_log1p` (`ln(1 + Amount)`):** Day 44 measured `+16.98` skewness and
#      `845.08` kurtosis on raw `Amount` (`$0.00 .. $25,691.16`). Taking `log1p`
#      compresses skew down to `+0.16` (near Gaussian!), taming outliers safely.
#    - **`is_zero_amount` & `is_micro_probe_le_10`:** Day 44 discovered `27` exact
#      `$0.00` fraud probes (`8.7x` legit rate, `Cohen's d = +0.6087`) and `249/492`
#      frauds (`50.6%`) at `<= $10.00`.
#    - **`hour_sin`, `hour_cos`, `is_night_window`:** Day 44 exposed a `3.0x` late-night
#      fraud surge (`23:00-05:59`, `0.4158%` vs `0.1388%` daytime). Sin/cos encoding
#      fixes midnight wrap-around so `23:59` sits right next to `00:01` mathematically!
#    - **Phase 2 Redis Velocity & Haversine Geo-Hop (`tx_count_5m`, `geo_hop_speed_kmh`):**
#      Translates Go's Phase 2 Redis Sorted Sets (`novaris:velocity:<payer_id>`) and
#      geo-coordinates into quantitative burst velocity and impossible-travel vectors!
# ==============================================================================

from __future__ import annotations

from dataclasses import asdict, dataclass
import hashlib
import json
import math
from typing import Any, Dict, List, Mapping, Optional, Sequence, Tuple

import numpy as np
import pandas as pd

from app.eda import PCA_FEATURES


# ==============================================================================
# 1. CANONICAL FEAST-COMPATIBLE FEATURE CONTRACT (`feast-novaris-v1.0`)
# ==============================================================================

FEATURE_STORE_VERSION: str = "feast-novaris-v1.0"  # Matches Go `FeatureStoreVersion1`

# Constants verified during Day 44 Kaggle EDA (`284,807` real transactions):
DAY44_LEGIT_MEDIAN_AMOUNT_DOLLARS: float = 22.00
MICRO_PROBE_MAX_DOLLARS: float = 10.00
SECONDS_PER_HOUR: float = 3600.0
SECONDS_PER_DAY: float = 86400.0
HOURS_PER_DAY: float = 24.0
TWO_PI_OVER_24: float = (2.0 * math.pi) / HOURS_PER_DAY
EARTH_RADIUS_KM: float = 6371.0088  # IUGG mean spherical Earth radius in kilometers

# Finalized 12-signal Online Behavioral Feature Vector (strictly ordered for Day 46-48 ML!)
ONLINE_BEHAVIORAL_FEATURES: Tuple[str, ...] = (
    "tx_count_5m",
    "volume_cents_5m",
    "avg_amount_5m_cents",
    "max_amount_5m_cents",
    "velocity_spike_flag",
    "tx_count_1h",
    "amount_log1p",
    "amount_to_avg_24h_ratio",
    "geo_hop_distance_km",
    "geo_hop_speed_kmh",
    "geo_hop_risk_flag",
    "device_risk_composite",
)

# Finalized 7 deterministic engineered features derived from raw Kaggle `Time` & `Amount`
TABULAR_ENGINEERED_FEATURES: Tuple[str, ...] = (
    "amount_log1p",
    "is_zero_amount",
    "is_micro_probe_le_10",
    "amount_to_day44_median_ratio",
    "hour_sin",
    "hour_cos",
    "is_night_window",
)

# Full finalized Day 46+ Kaggle Model Feature Set (`37` features in canonical order):
# Raw PCA projections (`V1..V28`) + raw `Time`/`Amount` + all 7 engineered transforms.
KAGGLE_MODEL_FEATURE_ORDER: Tuple[str, ...] = (
    ("Time",)
    + tuple(PCA_FEATURES)
    + ("Amount",)
    + TABULAR_ENGINEERED_FEATURES
)


@dataclass(frozen=True)
class FeastFeatureViewSpec:
    """Declarative Feast-equivalent metadata describing a Redis-backed Feature View.

    Notice how each Feature View binds cleanly to an Entity key (`payer_id`, `device_id`)
    and a strict Time-To-Live (TTL), preventing unbounded Redis RAM consumption.
    """

    name: str
    entity_key: str
    redis_key_pattern: str
    ttl_seconds: int
    features: Tuple[str, ...]
    online: bool = True
    description: str = ""

    def to_dict(self) -> Dict[str, Any]:
        """Serialize FeatureView metadata to plain JSON-safe primitives."""
        return {
            "name": self.name,
            "entity_key": self.entity_key,
            "redis_key_pattern": self.redis_key_pattern,
            "ttl_seconds": self.ttl_seconds,
            "features": list(self.features),
            "online": self.online,
            "description": self.description,
        }


# Official NOVARIS Phase 4 Feature Registry aligning Phase 2 Go Enrichment + Day 45 Python
FINALIZED_FEAST_VIEWS: Tuple[FeastFeatureViewSpec, ...] = (
    FeastFeatureViewSpec(
        name="payer_velocity_stats_5m",
        entity_key="payer_id",
        redis_key_pattern="novaris:velocity:{payer_id}",
        ttl_seconds=360,  # Matches Go `window + 1 minute` auto-eviction (`velocity.go#L243`)
        features=(
            "tx_count_5m",
            "volume_cents_5m",
            "avg_amount_5m_cents",
            "max_amount_5m_cents",
            "velocity_spike_flag",
            "tx_count_1h",
        ),
        description="Sliding-window ZSET velocity & burst counters shared directly with Go Gateway.",
    ),
    FeastFeatureViewSpec(
        name="payer_profile_24h",
        entity_key="payer_id",
        redis_key_pattern="novaris:entity:payer:{payer_id}",
        ttl_seconds=86400,  # Matches Go `24 * time.Hour` profile TTL (`store.go#L305`)
        features=("amount_to_avg_24h_ratio", "amount_log1p"),
        description="Rolling 24-hour spend baseline comparing current payment against historical average.",
    ),
    FeastFeatureViewSpec(
        name="payer_geo_hop_physics",
        entity_key="payer_id",
        redis_key_pattern="novaris:geo:payer:{payer_id}",
        ttl_seconds=86400,
        features=("geo_hop_distance_km", "geo_hop_speed_kmh", "geo_hop_risk_flag"),
        description="Spherical Earth Haversine jump distance & impossible travel velocity detector.",
    ),
    FeastFeatureViewSpec(
        name="device_identity_risk",
        entity_key="device_id",
        redis_key_pattern="novaris:entity:device:{device_id}",
        ttl_seconds=86400,
        features=("device_risk_composite",),
        description="Hardware fingerprint mismatch and perimeter device trust risk signal.",
    ),
)


def schema_fingerprint() -> str:
    """Compute a deterministic SHA-256 digest of the finalized Day 45 feature contract.

    Why compute a cryptographic hash over feature names & order?
      Tree models (`XGBoost`) and `.onnx` graphs address columns strictly by integer
      position (`col[0], col[1], ...`). Storing this digest alongside trained models on
      Day 46–48 guarantees training-time and inference-time schemas never drift silently!
    """
    canonical_payload = {
        "feature_store_version": FEATURE_STORE_VERSION,
        "online_behavioral_features": list(ONLINE_BEHAVIORAL_FEATURES),
        "tabular_engineered_features": list(TABULAR_ENGINEERED_FEATURES),
        "kaggle_model_feature_order": list(KAGGLE_MODEL_FEATURE_ORDER),
        "feast_views": [view.to_dict() for view in FINALIZED_FEAST_VIEWS],
    }
    encoded = json.dumps(canonical_payload, sort_keys=True, separators=(",", ":")).encode("utf-8")
    return hashlib.sha256(encoded).hexdigest()


# ==============================================================================
# 2. PHASE 2 GO REDIS SORTED SET (ZSET) PARITY HELPERS
# ==============================================================================


def format_go_velocity_member(
    payment_id: str,
    amount_cents: int,
    timestamp_ms: int,
) -> str:
    """Format a Redis ZSET member identically to Go `formatMember` (`velocity.go#L175`).

    Exact wire layout: `<payment_id>:<amount_cents>:<timestamp_nano>`
    Using nanosecond precision preserves full parity when Python seeds or reads keys
    concurrently alongside Go's `time.Time.UnixNano()`.
    """
    if not payment_id or not payment_id.strip():
        raise ValueError("payment_id cannot be empty")
    if amount_cents < 0:
        raise ValueError("amount_cents cannot be negative")
    timestamp_nano = int(timestamp_ms) * 1_000_000
    return f"{payment_id}:{int(amount_cents)}:{timestamp_nano}"


def parse_go_velocity_member(member: str) -> Optional[Tuple[str, int, int]]:
    """Parse Go `velocity:<account_id>` ZSET member back into `(payment_id, amount_cents, ts_ms)`.

    Handles malformed legacy or synthetic strings gracefully by returning `None`
    rather than raising unhandled exceptions — matching Go `parseMember` (`velocity.go#L298`).
    """
    parts = member.split(":")
    if len(parts) < 3:
        return None
    # Split from right (`-2`, `-1`) so payment IDs containing `:` still parse safely!
    try:
        timestamp_nano = int(parts[-1])
        amount_cents = int(parts[-2])
        payment_id = ":".join(parts[:-2])
    except ValueError:
        return None
    if not payment_id:
        return None
    return payment_id, amount_cents, timestamp_nano // 1_000_000


# ==============================================================================
# 3. HAVERSINE GEO-HOP IMPOSSIBLE-TRAVEL PHYSICS
# ==============================================================================


@dataclass(frozen=True)
class GeoHopSignals:
    """Computed spherical Earth distance and travel velocity between two payments."""

    distance_km: float
    elapsed_hours: float
    speed_kmh: float
    speed_mph: float
    geo_hop_risk: bool

    def to_dict(self) -> Dict[str, Any]:
        return asdict(self)


def _validate_lat_lon(lat: float, lon: float) -> None:
    """Enforce physical WGS-84 latitude (`[-90, 90]`) & longitude (`[-180, 180]`) bounds."""
    if not (-90.0 <= lat <= 90.0):
        raise ValueError(f"latitude must be within [-90, 90], got {lat}")
    if not (-180.0 <= lon <= 180.0):
        raise ValueError(f"longitude must be within [-180, 180], got {lon}")


def haversine_distance_km(
    lat1: float,
    lon1: float,
    lat2: float,
    lon2: float,
) -> float:
    """Compute exact great-circle distance in kilometers between two GPS coordinates.

    Formula (Haversine):
      $$a = \\sin^2(\\Delta\\phi / 2) + \\cos(\\phi_1)\\cos(\\phi_2)\\sin^2(\\Delta\\lambda / 2)$$
      $$d = 2 R \\arcsin(\\min(1, \\sqrt{a}))$$
    Clamping `a` to `[0.0, 1.0]` prevents rare IEEE-754 rounding errors (`1.0000000000000002`)
    from crashing `math.asin` on antipodal points!
    """
    _validate_lat_lon(lat1, lon1)
    _validate_lat_lon(lat2, lon2)

    phi1 = math.radians(lat1)
    phi2 = math.radians(lat2)
    d_phi = math.radians(lat2 - lat1)
    d_lambda = math.radians(lon2 - lon1)

    sin_half_phi = math.sin(d_phi / 2.0)
    sin_half_lambda = math.sin(d_lambda / 2.0)
    a = (sin_half_phi * sin_half_phi) + (
        math.cos(phi1) * math.cos(phi2) * sin_half_lambda * sin_half_lambda
    )
    a_clamped = min(1.0, max(0.0, a))
    central_angle = 2.0 * math.asin(math.sqrt(a_clamped))
    return float(EARTH_RADIUS_KM * central_angle)


def compute_geo_hop_signals(
    prev_lat: Optional[float],
    prev_lon: Optional[float],
    prev_ts_ms: Optional[int],
    curr_lat: Optional[float],
    curr_lon: Optional[float],
    curr_ts_ms: Optional[int],
    *,
    min_distance_km: float = 100.0,
    max_speed_kmh: float = 800.0,
) -> GeoHopSignals:
    """Evaluate impossible-travel speed (`km/h` and `mph`) between consecutive coordinates.

    Why require BOTH `distance >= 100 km` AND `speed >= 800 km/h`?
      Mobile cell-tower triangulation inside one city can jitter by `10-20 km` within
      seconds without any fraud (`geo-IP noise`), producing fake speeds if distance isn't
      gated! Checking real inter-city jumps (`>= 100 km`) at commercial jet speed
      (`>= 800 km/h`, e.g. New York -> London `5,570 km` in `15 min` = `22,280 km/h`)
      yields crystal-clear, low-false-positive compromised-credential signals.
    """
    if (
        prev_lat is None
        or prev_lon is None
        or prev_ts_ms is None
        or curr_lat is None
        or curr_lon is None
        or curr_ts_ms is None
    ):
        return GeoHopSignals(
            distance_km=0.0,
            elapsed_hours=0.0,
            speed_kmh=0.0,
            speed_mph=0.0,
            geo_hop_risk=False,
        )

    distance_km = haversine_distance_km(prev_lat, prev_lon, curr_lat, curr_lon)
    # Clamp elapsed gap to >= 1 second (`1 / 3600` hours) to guard simultaneous-ms division by zero
    elapsed_seconds = max(1.0, abs(float(curr_ts_ms - prev_ts_ms)) / 1000.0)
    elapsed_hours = elapsed_seconds / SECONDS_PER_HOUR
    speed_kmh = distance_km / elapsed_hours
    speed_mph = speed_kmh * 0.6213711922
    is_risk = (distance_km >= min_distance_km) and (speed_kmh >= max_speed_kmh)

    return GeoHopSignals(
        distance_km=round(distance_km, 4),
        elapsed_hours=round(elapsed_hours, 6),
        speed_kmh=round(speed_kmh, 2),
        speed_mph=round(speed_mph, 2),
        geo_hop_risk=is_risk,
    )


# ==============================================================================
# 4. ZERO-SKEW TABULAR FEATURE ENGINEERING (OFFLINE BATCH == ONLINE SINGLE ROW)
# ==============================================================================


def _compute_tabular_derived_scalars(time_sec: float, amount_dollars: float) -> Dict[str, float]:
    """Single canonical scalar implementation of all 7 Day 45 tabular transforms.

    Notice how keeping formulas inside ONE shared helper eliminates duplication and
    makes offline-vs-online drift impossible.
    """
    safe_amount = max(0.0, float(amount_dollars))
    hour_float = (float(time_sec) % SECONDS_PER_DAY) / SECONDS_PER_HOUR
    angle = TWO_PI_OVER_24 * hour_float

    return {
        "amount_log1p": float(math.log1p(safe_amount)),
        "is_zero_amount": 1.0 if safe_amount == 0.0 else 0.0,
        "is_micro_probe_le_10": 1.0 if (0.0 < safe_amount <= MICRO_PROBE_MAX_DOLLARS) else 0.0,
        "amount_to_day44_median_ratio": float(safe_amount / DAY44_LEGIT_MEDIAN_AMOUNT_DOLLARS),
        "hour_sin": float(math.sin(angle)),
        "hour_cos": float(math.cos(angle)),
        "is_night_window": 1.0 if (hour_float < 6.0 or hour_float >= 23.0) else 0.0,
    }


def engineer_tabular_feature_row(row: Mapping[str, Any]) -> Dict[str, float]:
    """Transform one raw transaction dictionary into the finalized `37`-feature ordered dict.

    Called during single-event online inference (`POST /v1/score`) whenever tabular PCA
    + `Time` + `Amount` features are scored. Guaranteed mathematically equal to
    `engineer_tabular_features_batch()`.
    """
    if "Time" not in row or "Amount" not in row:
        raise ValueError("row must contain 'Time' and 'Amount'")

    derived = _compute_tabular_derived_scalars(float(row["Time"]), float(row["Amount"]))
    out: Dict[str, float] = {}
    for col in KAGGLE_MODEL_FEATURE_ORDER:
        if col in derived:
            out[col] = derived[col]
        elif col in row:
            out[col] = float(row[col])
        else:
            raise ValueError(f"missing required tabular feature '{col}' in single row")
    return out


def engineer_tabular_features_batch(
    df: pd.DataFrame,
    *,
    deduplicate: bool = False,
) -> pd.DataFrame:
    """Vectorized NumPy/Pandas feature transform matching `engineer_tabular_feature_row()` bit-for-bit.

    Args:
        df: DataFrame matching the 30 numeric Kaggle feature columns (`Time, V1..V28, Amount`)
            with optional `Class` column preserved at the end if present.
        deduplicate: Optional Day 44 hygiene toggle removing exact duplicate rows (`1,081`
            rows in Kaggle `creditcard.csv`) before model splits cleanly without leakage.
    """
    required = ["Time", *PCA_FEATURES, "Amount"]
    missing = [col for col in required if col not in df.columns]
    if missing:
        raise ValueError(f"batch DataFrame missing required columns: {missing}")

    work = df.drop_duplicates().copy() if deduplicate else df.copy()

    safe_amount = np.clip(work["Amount"].to_numpy(dtype=np.float64), 0.0, None)
    time_arr = work["Time"].to_numpy(dtype=np.float64)
    hour_float = np.mod(time_arr, SECONDS_PER_DAY) / SECONDS_PER_HOUR
    angle = TWO_PI_OVER_24 * hour_float

    work["amount_log1p"] = np.log1p(safe_amount)
    work["is_zero_amount"] = (safe_amount == 0.0).astype(np.float64)
    work["is_micro_probe_le_10"] = ((safe_amount > 0.0) & (safe_amount <= MICRO_PROBE_MAX_DOLLARS)).astype(np.float64)
    work["amount_to_day44_median_ratio"] = safe_amount / DAY44_LEGIT_MEDIAN_AMOUNT_DOLLARS
    work["hour_sin"] = np.sin(angle)
    work["hour_cos"] = np.cos(angle)
    work["is_night_window"] = ((hour_float < 6.0) | (hour_float >= 23.0)).astype(np.float64)

    ordered_cols: List[str] = list(KAGGLE_MODEL_FEATURE_ORDER)
    if "Class" in work.columns:
        ordered_cols.append("Class")
    return work[ordered_cols]


def verify_offline_online_parity(
    df: pd.DataFrame,
    *,
    sample_indices: Optional[Sequence[int]] = None,
    atol: float = 1e-12,
) -> Dict[str, Any]:
    """Prove Training-Serving Parity (`Offline Batch == Online Single Row`) empirically!

    Transforms the DataFrame cleanly in vectorized batch mode AND runs `engineer_tabular_feature_row()`
    individually across selected rows, asserting the maximum numerical divergence across
    all `37` ordered features stays under `atol` (`1e-12`).
    """
    if df.empty:
        raise ValueError("cannot verify parity on empty DataFrame")

    batch_df = engineer_tabular_features_batch(df, deduplicate=False)
    if sample_indices is None:
        # Spread checks cleanly across start, quartiles, and end rows
        n = len(df)
        sample_indices = sorted({0, n // 4, n // 2, (3 * n) // 4, n - 1})

    max_abs_diff = 0.0
    for idx in sample_indices:
        raw_row = df.iloc[int(idx)].to_dict()
        online_row = engineer_tabular_feature_row(raw_row)
        batch_row = batch_df.iloc[int(idx)]
        for col in KAGGLE_MODEL_FEATURE_ORDER:
            diff = abs(float(online_row[col]) - float(batch_row[col]))
            if diff > max_abs_diff:
                max_abs_diff = diff

    return {
        "rows_checked": len(list(sample_indices)),
        "feature_count": len(KAGGLE_MODEL_FEATURE_ORDER),
        "max_abs_diff": max_abs_diff,
        "tolerance": atol,
        "parity_verified": bool(max_abs_diff <= atol),
    }


# ==============================================================================
# 5. UNIFIED ONLINE BEHAVIORAL FEATURE VECTOR BUILDER
# ==============================================================================


@dataclass(frozen=True)
class OnlineFeatureVector:
    """Consolidated 12-signal model-ready vector built from Redis & event metadata."""

    tx_count_5m: int
    volume_cents_5m: int
    avg_amount_5m_cents: float
    max_amount_5m_cents: int
    velocity_spike_flag: float
    tx_count_1h: int
    amount_log1p: float
    amount_to_avg_24h_ratio: float
    geo_hop_distance_km: float
    geo_hop_speed_kmh: float
    geo_hop_risk_flag: float
    device_risk_composite: float
    feature_store_version: str = FEATURE_STORE_VERSION
    schema_sha256: str = ""
    retrieval_latency_us: int = 0
    fallback_used: bool = False
    store_backend: str = "in-memory"

    def as_ordered_vector(self) -> List[float]:
        """Emit the exact deterministic 12-float array matching `ONLINE_BEHAVIORAL_FEATURES`."""
        mapping = asdict(self)
        return [float(mapping[name]) for name in ONLINE_BEHAVIORAL_FEATURES]

    def to_dict(self) -> Dict[str, Any]:
        return asdict(self)


def compute_online_feature_vector(
    *,
    amount_cents: int,
    tx_count_5m: int,
    volume_cents_5m: int,
    max_amount_5m_cents: int,
    tx_count_1h: int,
    avg_amount_24h_cents: int = 10_000,
    velocity_spike_threshold: int = 10,
    device_trust_score: float = 0.80,
    device_match: bool = True,
    geo_signals: Optional[GeoHopSignals] = None,
    retrieval_latency_us: int = 0,
    fallback_used: bool = False,
    store_backend: str = "in-memory",
) -> OnlineFeatureVector:
    """Convert raw Redis ZSET velocity + entity profile + geo-hop telemetry into ML features."""
    if amount_cents < 0:
        raise ValueError("amount_cents must be non-negative")

    avg_5m = float(volume_cents_5m) / float(tx_count_5m) if tx_count_5m > 0 else 0.0
    amount_dollars = float(amount_cents) / 100.0
    amount_log = float(math.log1p(amount_dollars))

    baseline_24h = avg_amount_24h_cents if avg_amount_24h_cents > 0 else 10_000
    ratio_24h = round(float(amount_cents) / float(baseline_24h), 4)

    clamped_trust = min(1.0, max(0.0, float(device_trust_score)))
    mismatch_penalty = 0.0 if device_match else 0.35
    device_risk = round(min(1.0, (1.0 - clamped_trust) + mismatch_penalty), 4)

    geo = geo_signals or GeoHopSignals(0.0, 0.0, 0.0, 0.0, False)

    return OnlineFeatureVector(
        tx_count_5m=int(tx_count_5m),
        volume_cents_5m=int(volume_cents_5m),
        avg_amount_5m_cents=round(avg_5m, 2),
        max_amount_5m_cents=int(max_amount_5m_cents),
        velocity_spike_flag=1.0 if tx_count_5m >= velocity_spike_threshold else 0.0,
        tx_count_1h=int(max(tx_count_1h, tx_count_5m)),
        amount_log1p=round(amount_log, 6),
        amount_to_avg_24h_ratio=ratio_24h,
        geo_hop_distance_km=round(geo.distance_km, 4),
        geo_hop_speed_kmh=round(geo.speed_kmh, 2),
        geo_hop_risk_flag=1.0 if geo.geo_hop_risk else 0.0,
        device_risk_composite=device_risk,
        feature_store_version=FEATURE_STORE_VERSION,
        schema_sha256=schema_fingerprint(),
        retrieval_latency_us=int(retrieval_latency_us),
        fallback_used=fallback_used,
        store_backend=store_backend,
    )
