# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 4: FRAUD AI ENGINE (Phase 4, Day 51: Feast Feature Definitions)
# FILE: services/fraud-ml/feature_repo/features_definition.py
# PURPOSE: Single Source of Truth (`Entities`, `FileSources`, `FeatureViews`,
#          `OnDemandFeatureView` & `FeatureServices`) Used by BOTH Offline Training
#          (`get_historical_features`) AND Live Serving (`get_online_features`)
# ==============================================================================
#
# 📚 COMPUTER SCIENCE & FEAST ARCHITECTURE PRIMER FOR BEGINNERS:
#
# Why does a naive ML team suffer "Train/Serve Skew"?
#   Team A writes Pandas transformation logic inside a Jupyter notebook to train an
#   XGBoost model. Months later, Team B rewrites those formulas in backend service code
#   for HTTP inference — introducing subtle timezone, division, or column-order bugs!
#
# How Feast solves this ONCE inside `features_definition.py`:
#   1. **`Entity` (`payer_id`, `transaction_id`):** Primary join keys tying offline Parquet
#      history cleanly to fast online key-value tables.
#   2. **`FileSource` (Apache Parquet + `event_timestamp`):** Time-stamped event tables supporting
#      strict Point-in-Time ("as-of") joins during training so future transactions NEVER leak!
#   3. **`FeatureView` (`kaggle_transaction_features`, `payer_behavioral_features`):**
#      Declarative schemas stamped with `schema_sha256` + `ttl` boundaries.
#   4. **`@on_demand_feature_view` (`novaris_tabular_on_demand`):** Executes ONE shared
#      function across BOTH `get_historical_features()` (batch training) AND
#      `get_online_features()` (live API scoring) — mathematically zero divergence!
#   5. **`FeatureService` (`novaris_fraud_v1`, `novaris_payer_v1`):** Versioned bundle names
#      used identically by training pipelines and live FastAPI pods!
# ==============================================================================

from __future__ import annotations

from datetime import timedelta
from pathlib import Path
import sys

import numpy as np
import pandas as pd
from feast import Entity, FeatureService, FeatureView, Field, FileSource, RequestSource, ValueType
from feast.on_demand_feature_view import on_demand_feature_view
from feast.types import Float64, Int64

# Ensure `services/fraud-ml` is importable even when `feast apply` executes inside `feature_repo/`
_SERVICE_ROOT = Path(__file__).resolve().parent.parent
if str(_SERVICE_ROOT) not in sys.path:
    sys.path.insert(0, str(_SERVICE_ROOT))

from app.eda import PCA_FEATURES
from app.features import (
    DAY44_LEGIT_MEDIAN_AMOUNT_DOLLARS,
    FEATURE_STORE_VERSION,
    KAGGLE_MODEL_FEATURE_ORDER,
    MICRO_PROBE_MAX_DOLLARS,
    ONLINE_BEHAVIORAL_FEATURES,
    SECONDS_PER_DAY,
    SECONDS_PER_HOUR,
    TABULAR_ENGINEERED_FEATURES,
    TWO_PI_OVER_24,
    schema_fingerprint,
)

# ==============================================================================
# 1. CANONICAL FEAST ENTITIES (`transaction_id` & `payer_id`)
# ==============================================================================

transaction_entity = Entity(
    name="transaction_id",
    join_keys=["transaction_id"],
    value_type=ValueType.STRING,
    description="Unique NOVARIS payment transaction identifier for 37D scoring vectors.",
)

payer_entity = Entity(
    name="payer_id",
    join_keys=["payer_id"],
    value_type=ValueType.STRING,
    description="Canonical NOVARIS payer account identifier aligning Go Phase 2 Redis keys.",
)

# ==============================================================================
# 2. OFFLINE APACHE PARQUET SOURCES (POINT-IN-TIME EVENT LOGS)
# ==============================================================================

_REPO_DATA_DIR = Path(__file__).resolve().parent / "data"

kaggle_parquet_source = FileSource(
    name="novaris_kaggle_parquet_source",
    path=str((_REPO_DATA_DIR / "feast_kaggle_features.parquet").as_posix()),
    timestamp_field="event_timestamp",
    created_timestamp_column="created",
    description="Deduplicated Kaggle 37D fraud feature table with event timestamps.",
)

payer_parquet_source = FileSource(
    name="novaris_payer_parquet_source",
    path=str((_REPO_DATA_DIR / "feast_payer_features.parquet").as_posix()),
    timestamp_field="event_timestamp",
    created_timestamp_column="created",
    description="Phase 2 / Day 45 12-signal Redis behavioral feature snapshots in Parquet.",
)

# ==============================================================================
# 3. DECLARED FEAST FEATURE VIEWS (SAME DEFINITION FOR TRAIN & SERVE)
# ==============================================================================

_SHARED_TAGS = {
    "platform": "novaris",
    "phase": "phase-4-day51",
    "contract_version": FEATURE_STORE_VERSION,
    "schema_sha256": schema_fingerprint()[:16],
}

# All 37 canonical model columns matching Day 46/47/48 XGBoost & `.onnx` input order!
kaggle_transaction_features = FeatureView(
    name="kaggle_transaction_features",
    entities=[transaction_entity],
    ttl=timedelta(days=365),
    schema=[Field(name=col, dtype=Float64) for col in KAGGLE_MODEL_FEATURE_ORDER],
    online=True,
    source=kaggle_parquet_source,
    tags=_SHARED_TAGS,
    description="37D canonical fraud scoring vector (Time, V1..V28, Amount & 7 derived transforms).",
)

# All 12 online behavioral Redis signals aligned with Go `FeatureVector` (`ADR-0008`).
_INT_BEHAVIORAL = {"tx_count_5m", "volume_cents_5m", "max_amount_5m_cents", "tx_count_1h"}
payer_behavioral_features = FeatureView(
    name="payer_behavioral_features",
    entities=[payer_entity],
    ttl=timedelta(hours=24),
    schema=[
        Field(name=col, dtype=Int64 if col in _INT_BEHAVIORAL else Float64)
        for col in ONLINE_BEHAVIORAL_FEATURES
    ],
    online=True,
    source=payer_parquet_source,
    tags=_SHARED_TAGS,
    description="12-signal real-time velocity, dollar log1p, geo-hop & device trust vector.",
)

# ==============================================================================
# 4. ON-DEMAND FEATURE VIEW (ONE TRANSFORM FUNCTION FOR BATCH & LIVE REQUESTS)
# ==============================================================================

# Real-time RequestSource allowing callers to send raw `(Time, Amount)` without pre-computing math!
transaction_request_source = RequestSource(
    name="transaction_request_source",
    schema=[
        Field(name="Time", dtype=Float64),
        Field(name="Amount", dtype=Float64),
    ],
)


@on_demand_feature_view(
    sources=[transaction_request_source],
    schema=[Field(name=col, dtype=Float64) for col in TABULAR_ENGINEERED_FEATURES],
)
def novaris_tabular_on_demand(inputs: pd.DataFrame) -> pd.DataFrame:
    """Compute the exact 7 Day 45 tabular transforms identically during training & live serving!

    NOTE (Feast `dill` UDF Serialization Rule): Imports & constants sit cleanly INSIDE
    the UDF body so `feast_registry.db` can deserialize & run this transform inside ANY worker
    process without needing external module-global closure state!
    """
    import math
    import numpy as np
    import pandas as pd

    # Keep numeric domain constants & stdlib/NumPy/Pandas imports INSIDE the UDF body:
    # `feast apply` serializes this Python function bytecode with `dill` into SQLite
    # `feast_registry.db`. Scoping dependencies inside the function guarantees clean
    # deserialization in ANY FastAPI worker thread without needing external globals!
    sec_per_day = 86400.0
    sec_per_hour = 3600.0
    two_pi_24 = (2.0 * math.pi) / 24.0
    micro_probe_max = 10.0
    day44_median = 22.00

    out = pd.DataFrame(index=inputs.index)
    # Clamp negative amounts to 0.0 so `np.log1p` never produces `NaN` on adversarial inputs.
    safe_amount = np.clip(inputs["Amount"].to_numpy(dtype=np.float64), 0.0, None)
    time_arr = inputs["Time"].to_numpy(dtype=np.float64)
    # Wrap elapsed stream clock (`Time` seconds) cleanly into [0.0, 24.0) fractional UTC hour.
    hour_float = np.mod(time_arr, sec_per_day) / sec_per_hour
    # Map 24h linear hour onto the unit circle S^1 (`2*pi/24 * h`) so 23:59 <-> 00:01 stay adjacent.
    angle = two_pi_24 * hour_float

    # Concave log1p compresses Pareto heavy-tail spend skewness (`16.98 -> 0.16`) while keeping `$0.00 -> 0.0`.
    out["amount_log1p"] = np.log1p(safe_amount)
    out["is_zero_amount"] = (safe_amount == 0.0).astype(np.float64)
    out["is_micro_probe_le_10"] = (
        (safe_amount > 0.0) & (safe_amount <= micro_probe_max)
    ).astype(np.float64)
    out["amount_to_day44_median_ratio"] = safe_amount / day44_median
    out["hour_sin"] = np.sin(angle)
    out["hour_cos"] = np.cos(angle)
    out["is_night_window"] = ((hour_float < 6.0) | (hour_float >= 23.0)).astype(np.float64)
    return out


# ==============================================================================
# 5. VERSIONED FEAST FEATURE SERVICES (`novaris_fraud_v1` & `novaris_payer_v1`)
# ==============================================================================

novaris_fraud_v1 = FeatureService(
    name="novaris_fraud_v1",
    features=[kaggle_transaction_features],
    tags=_SHARED_TAGS,
    description="Production 37D scoring feature contract unifying offline training & online ORT serving.",
)

novaris_payer_v1 = FeatureService(
    name="novaris_payer_v1",
    features=[payer_behavioral_features],
    tags=_SHARED_TAGS,
    description="Real-time 12-signal account velocity & geo-hop feature contract.",
)

# Unified Base + On-Demand FeatureService: fetches V1..V28 from materialized FeatureView +
# executes `novaris_tabular_on_demand` cleanly over RequestSource `(Time, Amount)` without collision!
novaris_fraud_ondemand_v1 = FeatureService(
    name="novaris_fraud_ondemand_v1",
    features=[
        kaggle_transaction_features[list(PCA_FEATURES)],
        novaris_tabular_on_demand,
    ],
    tags=_SHARED_TAGS,
    description="Zero-skew hybrid FeatureService executing shared On-Demand UDF over raw columns.",
)
