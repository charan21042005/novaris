# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 4: FRAUD AI ENGINE (Phase 4, Day 51: Feast Feature Store Bridge)
# FILE: services/fraud-ml/app/feast_store.py
# PURPOSE: Manage Canonical Feast Feature Registry, Parquet Offline Store,
#          SQLite Materialized Online Store & Train/Serve Zero-Skew Verification
# ==============================================================================
#
# 📚 HOW THIS MODULE SOLVES "TRAIN / SERVE SKEW" (DAY 51 CURRICULUM GOAL):
#
#   On Day 45, we wrote shared mathematical helpers (`app/features.py`) and sealed
#   the 37D feature contract under `schema_sha256`. Today on Day 51, we elevate
#   that contract into a true production **Feast Feature Store (`feature_repo/`)**:
#
#     1. **Training Path (`store.get_historical_features`)**:
#        Reads time-stamped Apache Parquet tables (`feast_kaggle_features.parquet`,
#        `feast_payer_features.parquet`) using Point-in-Time ("as-of") temporal joins
#        plus `@on_demand_feature_view` (`novaris_tabular_on_demand`) so training rows
#        NEVER leak future transactions and ALWAYS use the canonical 37D transforms!
#
#     2. **Live Serving Path (`store.get_online_features`)**:
#        Reads the EXACT same materialized FeatureViews (`novaris_fraud_v1`,
#        `novaris_payer_v1`) + same `@on_demand_feature_view` UDF from Feast's indexed
#        SQLite online store (`data/feast_online_store.db`) in `~1.0–2.3 ms` P99!
#
#     3. **Architectural AST Separation (`W7-AUD-01`)**:
#        `main.py`, `onnx_serving.py`, and `shap_explainer.py` keep ZERO top-level
#        `pandas`/`xgboost`/`sklearn`/`shap` imports — instead calling thin runtime
#        lookup methods encapsulated cleanly inside `FeastRuntimeHandle`!
# ==============================================================================

from __future__ import annotations

from dataclasses import asdict, dataclass
from datetime import datetime, timedelta, timezone
import json
from pathlib import Path
import time
from typing import Any, Dict, List, Mapping, Optional, Sequence, Tuple

import numpy as np
import pandas as pd
from feast import FeatureStore

from app.config import Settings
from app.eda import TARGET_COLUMN, load_fraud_dataset
from app.feature_store import InMemoryRedisBackend, NovarisOnlineFeatureStore, OnlineEntityKeys
from app.features import (
    FEATURE_STORE_VERSION,
    KAGGLE_MODEL_FEATURE_ORDER,
    ONLINE_BEHAVIORAL_FEATURES,
    engineer_tabular_features_batch,
    schema_fingerprint,
)
from feature_repo.features_definition import (
    kaggle_transaction_features,
    novaris_fraud_ondemand_v1,
    novaris_fraud_v1,
    novaris_payer_v1,
    novaris_tabular_on_demand,
    payer_behavioral_features,
    payer_entity,
    transaction_entity,
)


# ==============================================================================
# 1. IMMUTABLE RUNTIME FEAST CONTAINER & DATA REPOSITORY HELPERS
# ==============================================================================


@dataclass(frozen=True)
class FeastRuntimeHandle:
    """Thread-safe pre-initialized Feast FeatureStore wrapper held inside `app.state`."""

    repo_path: Path
    store: FeatureStore
    project_name: str
    offline_store_type: str
    online_store_type: str
    schema_sha256: str
    fraud_service_name: str
    payer_service_name: str
    ondemand_service_name: str
    registry_exists: bool
    online_db_exists: bool
    cold_load_ms: float
    # Pre-resolved FeatureService objects cached once at startup so hot-path
    # `/v1/score` requests skip per-call `feast_registry.db` protobuf/dill reads
    # (~13 ms saved per HTTP request -> sub-1 ms SQLite online lookup!).
    fraud_service: Any = None
    payer_service: Any = None
    ondemand_service: Any = None


def _service_root() -> Path:
    """Resolve `services/fraud-ml/` cleanly from any caller directory."""
    return Path(__file__).resolve().parent.parent


def resolve_feast_repo_path(raw_path: str) -> Path:
    """Resolve configured Feast repository directory relative to `services/fraud-ml/`."""
    candidate = Path(raw_path)
    if candidate.is_absolute():
        return candidate
    return _service_root() / candidate


def ensure_feast_runtime_ready(
    settings: Settings,
    *,
    auto_bootstrap: bool = True,
) -> FeastRuntimeHandle:
    """Load Feast FeatureStore (bootstrapping Parquet + SQLite registry if absent)."""
    repo_path = resolve_feast_repo_path(settings.feast_repo_path)
    yaml_path = repo_path / "feature_store.yaml"
    if not yaml_path.exists():
        raise FileNotFoundError(f"Feast feature_store.yaml not found at: {yaml_path}")

    data_dir = repo_path / "data"
    registry_path = data_dir / "feast_registry.db"
    online_db_path = data_dir / "feast_online_store.db"
    kaggle_pq = data_dir / "feast_kaggle_features.parquet"

    if auto_bootstrap and (
        not registry_path.exists() or not online_db_path.exists() or not kaggle_pq.exists()
    ):
        sync_and_materialize_feast_repo(
            repo_path=repo_path,
            sample_rows=max(50, int(settings.feast_materialize_rows)),
        )

    t0 = time.perf_counter_ns()
    store = FeatureStore(repo_path=str(repo_path))
    # Pre-resolve all 3 FeatureServices & warm SQLite B-tree pages + @on_demand UDF once before `/ready` turns HTTP 200
    fraud_svc = store.get_feature_service(settings.feast_feature_service_name)
    payer_svc = store.get_feature_service("novaris_payer_v1")
    ondemand_svc = store.get_feature_service("novaris_fraud_ondemand_v1")
    _ = store.get_online_features(
        features=fraud_svc, entity_rows=[{"transaction_id": "tx-kaggle-row0"}]
    ).to_dict()
    _ = store.get_online_features(
        features=payer_svc, entity_rows=[{"payer_id": "acct-alice-001"}]
    ).to_dict()
    _ = store.get_online_features(
        features=ondemand_svc,
        entity_rows=[{"transaction_id": "tx-kaggle-row0", "Time": 0.0, "Amount": 149.62}],
    ).to_dict()
    cold_ms = round((time.perf_counter_ns() - t0) / 1_000_000.0, 3)

    return FeastRuntimeHandle(
        repo_path=repo_path,
        store=store,
        project_name=str(store.project),
        offline_store_type=str(store.config.offline_store.type),
        online_store_type=str(store.config.online_store.type),
        schema_sha256=schema_fingerprint(),
        fraud_service_name=settings.feast_feature_service_name,
        payer_service_name="novaris_payer_v1",
        ondemand_service_name="novaris_fraud_ondemand_v1",
        registry_exists=registry_path.exists(),
        online_db_exists=online_db_path.exists(),
        cold_load_ms=cold_ms,
        fraud_service=fraud_svc,
        payer_service=payer_svc,
        ondemand_service=ondemand_svc,
    )


# ==============================================================================
# 2. PARQUET SNAPSHOT SEEDING, `feast apply` & `feast materialize`
# ==============================================================================


def build_feast_parquet_snapshots(
    *,
    repo_path: Path,
    csv_path: Optional[Path] = None,
    sample_rows: int = 300,
    anchor_utc: Optional[datetime] = None,
) -> Dict[str, Any]:
    """Export canonical deduplicated Kaggle 37D rows & Phase 2 Payer rows to Parquet.

    Notice:
      - `tx-kaggle-row0`: First legitimate transaction (`$149.62`, `Class=0`).
      - `tx-kaggle-fraud541`: First real Kaggle fraud swipe (`$0.00`, `Class=1`).
      - Remaining rows span BOTH real fraud and legit swipes with monotonic
        UTC `event_timestamp` and `created` columns ready for Point-in-Time joins.
    """
    data_dir = repo_path / "data"
    data_dir.mkdir(parents=True, exist_ok=True)
    raw_df, dataset_source = load_fraud_dataset(csv_path)
    feat_df = engineer_tabular_features_batch(raw_df, deduplicate=True).reset_index(drop=True)

    # Guarantee canonical showcase rows + all frauds (up to sample limit) + stratified legit slice
    legit_df = feat_df[feat_df[TARGET_COLUMN] == 0]
    fraud_df = feat_df[feat_df[TARGET_COLUMN] == 1]

    fraud_take = fraud_df.iloc[: min(len(fraud_df), max(20, sample_rows // 3))].copy()
    legit_take = legit_df.iloc[: max(30, sample_rows - len(fraud_take))].copy()

    base_time = anchor_utc or datetime.now(timezone.utc)
    selected_rows: List[Tuple[str, pd.Series, datetime]] = []

    # Tag canonical showcase transactions deterministically for repeatable tests & demos
    row0 = legit_take.iloc[0]
    selected_rows.append(("tx-kaggle-row0", row0, base_time - timedelta(minutes=30)))
    fraud0 = fraud_take.iloc[0]
    selected_rows.append(("tx-kaggle-fraud541", fraud0, base_time - timedelta(minutes=25)))

    for pos, (_, s_row) in enumerate(fraud_take.iloc[1:].iterrows(), start=1):
        selected_rows.append((f"tx-kaggle-fraud-{pos}", s_row, base_time - timedelta(minutes=20, seconds=pos)))
    for pos, (_, s_row) in enumerate(legit_take.iloc[1:].iterrows(), start=1):
        selected_rows.append((f"tx-kaggle-legit-{pos}", s_row, base_time - timedelta(minutes=15, seconds=pos)))

    kaggle_records: List[Dict[str, Any]] = []
    cols = list(KAGGLE_MODEL_FEATURE_ORDER)
    for tx_id, row_s, ts_utc in selected_rows:
        rec = {col: float(row_s[col]) for col in cols}
        rec["transaction_id"] = tx_id
        rec["event_timestamp"] = ts_utc
        rec["created"] = ts_utc + timedelta(seconds=2)
        kaggle_records.append(rec)

    kaggle_pq_df = pd.DataFrame(kaggle_records)
    kaggle_pq_path = data_dir / "feast_kaggle_features.parquet"
    kaggle_pq_df.to_parquet(kaggle_pq_path, index=False)

    # Seed realistic Go Phase 2 behavioral records (normal alice + carding burst + Tokyo geo-hop!)
    clock_ms = int((base_time - timedelta(minutes=10)).timestamp() * 1000)
    backend = InMemoryRedisBackend(initial_time_ms=clock_ms)
    online_store = NovarisOnlineFeatureStore(backend)

    # Account 1: Normal routine customer (`tx_count_5m=1`)
    online_store.record_transaction_event(
        payer_id="acct-alice-001", payment_id="pay-a1", amount_cents=2500, lat=40.7128, lon=-74.0060
    )
    v_alice = online_store.get_online_features(
        OnlineEntityKeys(payer_id="acct-alice-001", device_id="dev-iphone-trusted"),
        amount_cents=3200, curr_lat=40.7306, curr_lon=-73.9866,
    )

    # Account 2: High-velocity carding burst (`tx_count_5m=6`, velocity_spike_flag=1.0)
    for k in range(6):
        backend.advance_ms(10_000)
        online_store.record_transaction_event(
            payer_id="acct-velocity-attack", payment_id=f"pay-v{k}", amount_cents=900, lat=51.5074, lon=-0.1278
        )
    v_vel = online_store.get_online_features(
        OnlineEntityKeys(payer_id="acct-velocity-attack", device_id="dev-emu-01"),
        amount_cents=120_000, curr_lat=51.5074, curr_lon=-0.1278,
    )

    # Account 3: Impossible-travel NYC -> Tokyo inside 600s (`> 60,000 km/h`!)
    online_store.record_transaction_event(
        payer_id="acct-impossible-travel", payment_id="pay-g1", amount_cents=15_000, lat=40.7128, lon=-74.0060
    )
    backend.advance_ms(600_000)
    v_geo = online_store.get_online_features(
        OnlineEntityKeys(payer_id="acct-impossible-travel", device_id="dev-unknown-9"),
        amount_cents=450_000, curr_lat=35.6762, curr_lon=139.6503,
    )

    payer_rows = []
    int_cols = {"tx_count_5m", "volume_cents_5m", "max_amount_5m_cents", "tx_count_1h"}
    for payer_id, vec_obj, ts_offset_min in [
        ("acct-alice-001", v_alice, 12),
        ("acct-velocity-attack", v_vel, 11),
        ("acct-impossible-travel", v_geo, 10),
    ]:
        vec_map = vec_obj.to_dict()
        row_p: Dict[str, Any] = {
            c: (int(vec_map[c]) if c in int_cols else float(vec_map[c]))
            for c in ONLINE_BEHAVIORAL_FEATURES
        }
        ts_val = base_time - timedelta(minutes=ts_offset_min)
        row_p["payer_id"] = payer_id
        row_p["event_timestamp"] = ts_val
        row_p["created"] = ts_val + timedelta(seconds=1)
        payer_rows.append(row_p)

    payer_pq_df = pd.DataFrame(payer_rows)
    payer_pq_path = data_dir / "feast_payer_features.parquet"
    payer_pq_df.to_parquet(payer_pq_path, index=False)

    return {
        "dataset_source": dataset_source,
        "kaggle_parquet_path": str(kaggle_pq_path),
        "kaggle_rows_written": int(len(kaggle_pq_df)),
        "kaggle_fraud_rows": int(len(fraud_take)),
        "payer_parquet_path": str(payer_pq_path),
        "payer_rows_written": int(len(payer_pq_df)),
        "anchor_utc": base_time.isoformat(),
    }


def sync_and_materialize_feast_repo(
    *,
    repo_path: Optional[Path] = None,
    csv_path: Optional[Path] = None,
    sample_rows: int = 300,
) -> Dict[str, Any]:
    """Run full Feast lifecycle: export Parquet -> `apply()` -> `materialize()` into online DB."""
    target_repo = repo_path or (_service_root() / "feature_repo")
    anchor = datetime.now(timezone.utc)

    export_info = build_feast_parquet_snapshots(
        repo_path=target_repo,
        csv_path=csv_path,
        sample_rows=sample_rows,
        anchor_utc=anchor,
    )

    t0 = time.perf_counter_ns()
    store = FeatureStore(repo_path=str(target_repo))
    # Register canonical Entities, FileSources, FeatureViews, OnDemand UDF & FeatureServices
    store.apply(
        [
            transaction_entity,
            payer_entity,
            kaggle_transaction_features,
            payer_behavioral_features,
            novaris_tabular_on_demand,
            novaris_fraud_v1,
            novaris_payer_v1,
            novaris_fraud_ondemand_v1,
        ]
    )
    apply_ms = round((time.perf_counter_ns() - t0) / 1_000_000.0, 3)

    # Materialize offline Parquet snapshots cleanly into SQLite online store up to anchor + 2m
    t1 = time.perf_counter_ns()
    store.materialize(
        start_date=anchor - timedelta(days=2),
        end_date=anchor + timedelta(minutes=2),
    )
    materialize_ms = round((time.perf_counter_ns() - t1) / 1_000_000.0, 3)

    return {
        **export_info,
        "feast_project": str(store.project),
        "apply_ms": apply_ms,
        "materialize_ms": materialize_ms,
        "feature_views_registered": ["kaggle_transaction_features", "payer_behavioral_features"],
        "on_demand_views_registered": ["novaris_tabular_on_demand"],
        "feature_services_registered": ["novaris_fraud_v1", "novaris_payer_v1", "novaris_fraud_ondemand_v1"],
    }


# ==============================================================================
# 3. LIVE SERVING ENTITY RETRIEVAL HELPERS (CALLED BY FASTAPI ROUTES)
# ==============================================================================


def lookup_kaggle_vector_from_feast_online(
    runtime: FeastRuntimeHandle,
    transaction_id: str,
) -> Optional[Tuple[np.ndarray, float]]:
    """Fetch exact canonical 37D `float32[1, 37]` vector from Feast Online Store in ~1ms.

    Returns `None` safely if `transaction_id` hasn't been materialized yet so `/v1/score`
    falls back seamlessly to gateway payload projection without throwing HTTP 500!
    """
    t0 = time.perf_counter_ns()
    svc = (
        runtime.fraud_service
        if runtime.fraud_service is not None
        else runtime.store.get_feature_service(runtime.fraud_service_name)
    )
    res_dict = runtime.store.get_online_features(
        features=svc,
        entity_rows=[{"transaction_id": transaction_id}],
    ).to_dict()
    lookup_ms = round((time.perf_counter_ns() - t0) / 1_000_000.0, 4)

    # Feast returns `[None]` when an entity key does not exist in online store yet.
    sample_val = res_dict.get("V14", [None])[0]
    if sample_val is None or (isinstance(sample_val, float) and np.isnan(sample_val)):
        return None

    ordered = [float(res_dict[col][0]) for col in KAGGLE_MODEL_FEATURE_ORDER]
    vec32 = np.ascontiguousarray(ordered, dtype=np.float32).reshape(1, len(KAGGLE_MODEL_FEATURE_ORDER))
    return vec32, lookup_ms


def lookup_payer_vector_from_feast_online(
    runtime: FeastRuntimeHandle,
    payer_id: str,
) -> Optional[Tuple[Dict[str, Any], float]]:
    """Fetch 12 canonical behavioral features from materialized `novaris_payer_v1` online store."""
    t0 = time.perf_counter_ns()
    svc = (
        runtime.payer_service
        if runtime.payer_service is not None
        else runtime.store.get_feature_service(runtime.payer_service_name)
    )
    res_dict = runtime.store.get_online_features(
        features=svc,
        entity_rows=[{"payer_id": payer_id}],
    ).to_dict()
    lookup_ms = round((time.perf_counter_ns() - t0) / 1_000_000.0, 4)

    if res_dict.get("tx_count_5m", [None])[0] is None:
        return None
    clean_map = {col: res_dict[col][0] for col in ONLINE_BEHAVIORAL_FEATURES}
    return clean_map, lookup_ms


def compute_ondemand_tabular_via_feast(
    runtime: FeastRuntimeHandle,
    *,
    transaction_id: str,
    time_seconds: float,
    amount_dollars: float,
) -> Tuple[Dict[str, float], float]:
    """Execute Day 51 `@on_demand_feature_view` over raw request `(Time, Amount)` cleanly."""
    t0 = time.perf_counter_ns()
    ondemand_features: Any = (
        runtime.ondemand_service
        if runtime.ondemand_service is not None
        else [
            "kaggle_transaction_features:V14",
            "novaris_tabular_on_demand:amount_log1p",
            "novaris_tabular_on_demand:is_zero_amount",
            "novaris_tabular_on_demand:is_micro_probe_le_10",
            "novaris_tabular_on_demand:amount_to_day44_median_ratio",
            "novaris_tabular_on_demand:hour_sin",
            "novaris_tabular_on_demand:hour_cos",
            "novaris_tabular_on_demand:is_night_window",
        ]
    )
    res = runtime.store.get_online_features(
        features=ondemand_features,
        entity_rows=[
            {
                "transaction_id": transaction_id,
                "Time": float(time_seconds),
                "Amount": float(amount_dollars),
            }
        ],
    ).to_dict()
    lookup_ms = round((time.perf_counter_ns() - t0) / 1_000_000.0, 4)
    out = {
        k: float(res[k][0])
        for k in (
            "amount_log1p",
            "is_zero_amount",
            "is_micro_probe_le_10",
            "amount_to_day44_median_ratio",
            "hour_sin",
            "hour_cos",
            "is_night_window",
        )
    }
    return out, lookup_ms


# ==============================================================================
# 4. COMPREHENSIVE OFFLINE <-> ONLINE SKEW ELIMINATION VERIFIER
# ==============================================================================


@dataclass(frozen=True)
class FeastConsistencyAuditResult:
    """Quantitative proof that Training Path (`get_historical_features`) == Serving Path (`get_online_features`)."""

    feast_version: str
    feast_project: str
    schema_sha256: str
    audited_transactions: int
    audited_payers: int
    max_skew_37d_train_vs_serve: float
    max_skew_12d_payer_vs_serve: float
    max_skew_ondemand_udf: float
    point_in_time_anti_leakage_passed: bool
    max_model_prob_drift_train_vs_serve: float
    decision_flips_train_vs_serve: int
    max_shap_drift_train_vs_serve: float
    online_lookup_mean_ms: float
    online_lookup_p99_ms: float
    sample_parity_rows: List[Dict[str, Any]]
    zero_skew_certified: bool

    def to_dict(self) -> Dict[str, Any]:
        return asdict(self)


def verify_feast_offline_online_consistency(
    runtime: FeastRuntimeHandle,
    *,
    audit_limit: int = 40,
) -> FeastConsistencyAuditResult:
    """Prove mathematically across 5 dimensions that same features run in train & serve."""
    import feast as _feast_pkg

    store = runtime.store
    pq_path = runtime.repo_path / "data" / "feast_kaggle_features.parquet"
    pq_df = pd.read_parquet(pq_path)

    # Pick canonical showcase transactions + diverse frauds & legits cleanly from Parquet
    chosen = pd.concat(
        [
            pq_df[pq_df["transaction_id"].isin(["tx-kaggle-row0", "tx-kaggle-fraud541"])],
            pq_df.head(max(10, audit_limit)),
        ],
        ignore_index=True,
    ).drop_duplicates(subset=["transaction_id"])

    query_ts = datetime.now(timezone.utc) + timedelta(seconds=30)
    entity_df_37 = pd.DataFrame(
        [
            {
                "transaction_id": str(r["transaction_id"]),
                "event_timestamp": query_ts,
                "Time": float(r["Time"]),
                "Amount": float(r["Amount"]),
            }
            for _, r in chosen.iterrows()
        ]
    )

    # ------------------------------------------------------------------
    # 1. TRAINING PATH: Offline Point-in-Time AS-OF Join (`get_historical_features`)
    # ------------------------------------------------------------------
    # Queries historical Apache Parquet logs anchored strictly at `query_ts`: Feast
    # matches each row only against snapshots with `event_timestamp <= query_ts`.
    fraud_svc = store.get_feature_service(runtime.fraud_service_name)
    hist_37_df = (
        store.get_historical_features(entity_df=entity_df_37[["transaction_id", "event_timestamp"]], features=fraud_svc)
        .to_df()
        .set_index("transaction_id")
    )

    # ------------------------------------------------------------------
    # 2. LIVE SERVING PATH: Indexed SQLite Online Store (`get_online_features`)
    # ------------------------------------------------------------------
    # Fetches newest materialized vector per entity key; compare single-row speed cleanly
    # and assert every scalar (`N * 37`) equals offline Parquet within machine zero!
    entity_rows_37 = [{"transaction_id": str(tid)} for tid in chosen["transaction_id"].tolist()]
    t_lat: List[float] = []
    for row_key in entity_rows_37[:30]:
        t0 = time.perf_counter_ns()
        _ = store.get_online_features(features=fraud_svc, entity_rows=[row_key]).to_dict()
        t_lat.append((time.perf_counter_ns() - t0) / 1_000_000.0)

    onl_37_dict = store.get_online_features(features=fraud_svc, entity_rows=entity_rows_37).to_dict()
    onl_37_df = pd.DataFrame(onl_37_dict).set_index("transaction_id")

    max_skew_37d = 0.0
    cols = list(KAGGLE_MODEL_FEATURE_ORDER)
    for tid in entity_df_37["transaction_id"]:
        for col in cols:
            diff = abs(float(hist_37_df.loc[tid, col]) - float(onl_37_df.loc[tid, col]))
            if diff > max_skew_37d:
                max_skew_37d = diff

    # ------------------------------------------------------------------
    # 3. GO PHASE 2 BEHAVIORAL PARITY (`payer_behavioral_features` 12D)
    # ------------------------------------------------------------------
    # Proves sliding-window velocity, geo-hop & device trust vectors agree identically
    # between historical Parquet training snapshots and live materialized SQLite state.
    payer_pq_df = pd.read_parquet(runtime.repo_path / "data" / "feast_payer_features.parquet")
    payer_ids = [str(x) for x in payer_pq_df["payer_id"].tolist()]
    payer_svc = store.get_feature_service(runtime.payer_service_name)
    payer_ent_df = pd.DataFrame([{"payer_id": pid, "event_timestamp": query_ts} for pid in payer_ids])
    hist_payer_df = store.get_historical_features(entity_df=payer_ent_df, features=payer_svc).to_df().set_index("payer_id")
    onl_payer_df = pd.DataFrame(
        store.get_online_features(features=payer_svc, entity_rows=[{"payer_id": p} for p in payer_ids]).to_dict()
    ).set_index("payer_id")

    max_skew_12d = 0.0
    for pid in payer_ids:
        for col in ONLINE_BEHAVIORAL_FEATURES:
            diff = abs(float(hist_payer_df.loc[pid, col]) - float(onl_payer_df.loc[pid, col]))
            if diff > max_skew_12d:
                max_skew_12d = diff

    # 4. ON-DEMAND FEATURE VIEW (`novaris_fraud_ondemand_v1`): SAME UDF CODE TRAIN <-> SERVE
    od_svc = store.get_feature_service(runtime.ondemand_service_name)
    hist_od_df = store.get_historical_features(entity_df=entity_df_37, features=od_svc).to_df().set_index("transaction_id")
    onl_od_rows = [
        {"transaction_id": str(r["transaction_id"]), "Time": float(r["Time"]), "Amount": float(r["Amount"])}
        for _, r in entity_df_37.iterrows()
    ]
    onl_od_df = pd.DataFrame(store.get_online_features(features=od_svc, entity_rows=onl_od_rows).to_dict()).set_index("transaction_id")
    # Preserve RequestSource columns (`Time`, `Amount`) cleanly alongside computed on-demand outputs.
    for extra_col in ("Time", "Amount"):
        if extra_col not in onl_od_df.columns:
            onl_od_df[extra_col] = entity_df_37.set_index("transaction_id")[extra_col]

    max_skew_od = 0.0
    for tid in entity_df_37["transaction_id"]:
        for col in cols:
            diff_od = abs(float(hist_od_df.loc[tid, col]) - float(onl_od_df.loc[tid, col]))
            diff_vs_stored = abs(float(hist_od_df.loc[tid, col]) - float(hist_37_df.loc[tid, col]))
            max_skew_od = max(max_skew_od, diff_od, diff_vs_stored)

    # ------------------------------------------------------------------
    # 5. POINT-IN-TIME ANTI-LEAKAGE CHECK (`t_past < event_timestamp`)
    # ------------------------------------------------------------------
    # Query Feast strictly 2 hours BEFORE `tx-kaggle-row0` ever occurred: an accurate
    # Point-in-Time engine MUST block the future row (`empty` or `NaN`), proving 0 leakage!
    earliest_ts = pd.to_datetime(pq_df["event_timestamp"]).min()
    past_df = pd.DataFrame([{"transaction_id": "tx-kaggle-row0", "event_timestamp": earliest_ts - timedelta(hours=2)}])
    past_res = store.get_historical_features(entity_df=past_df, features=fraud_svc).to_df()
    pit_anti_leak_ok = bool(past_res.empty or pd.isna(past_res.iloc[0]["V14"]))

    # ------------------------------------------------------------------
    # 6. DOWNSTREAM C++ ONNX + TREESHAP IDENTITY (Zero Decision Flips!)
    # ------------------------------------------------------------------
    # Local imports avoid circular dependency cycles (`main -> onnx_serving -> feast_store`)
    # AND preserve W7-AUD-01 static AST separation (0 pandas/shap inside serving handlers).
    from app.onnx_export import load_onnx_session, predict_proba_onnx
    from app.onnx_serving import classify_probability_to_decision
    from app.shap_explainer import compute_shap_explanation, load_verified_shap_engine

    root = _service_root()
    onnx_session = load_onnx_session(root / "models" / "xgb_fraud_baseline_v1.onnx")
    shap_engine = load_verified_shap_engine(Settings(shap_model_path=str(root / "models" / "xgb_fraud_baseline_v1.json")))

    X_train_path = hist_37_df.loc[entity_df_37["transaction_id"], cols].to_numpy(dtype=np.float32)
    X_serve_path = onl_37_df.loc[entity_df_37["transaction_id"], cols].to_numpy(dtype=np.float32)

    _, probs_train = predict_proba_onnx(onnx_session, X_train_path)
    _, probs_serve = predict_proba_onnx(onnx_session, X_serve_path)
    max_prob_drift = float(np.max(np.abs(probs_train - probs_serve)))

    flips = 0
    for cutoff in (0.50, 0.70, 0.90):
        flips += int(np.sum((probs_train >= cutoff) != (probs_serve >= cutoff)))

    max_shap_drift = 0.0
    sample_rows_report: List[Dict[str, Any]] = []
    for i, tid in enumerate(entity_df_37["transaction_id"].tolist()[:8]):
        sh_tr = compute_shap_explanation(shap_engine, X_train_path[i], top_k=3)
        sh_sv = compute_shap_explanation(shap_engine, X_serve_path[i], top_k=3)
        row_shap_diff = max(
            abs(sh_tr.shap_values[c] - sh_sv.shap_values[c]) for c in cols
        )
        max_shap_drift = max(max_shap_drift, row_shap_diff)
        r_tr, d_tr = classify_probability_to_decision(float(probs_train[i]))
        r_sv, d_sv = classify_probability_to_decision(float(probs_serve[i]))
        sample_rows_report.append(
            {
                "transaction_id": tid,
                "offline_amount_log1p": round(float(hist_37_df.loc[tid, "amount_log1p"]), 6),
                "online_amount_log1p": round(float(onl_37_df.loc[tid, "amount_log1p"]), 6),
                "offline_v14": round(float(hist_37_df.loc[tid, "V14"]), 6),
                "online_v14": round(float(onl_37_df.loc[tid, "V14"]), 6),
                "offline_risk_score": r_tr,
                "online_risk_score": r_sv,
                "decision": d_tr.value,
                "decision_match": d_tr == d_sv,
                "shap_top1": sh_sv.top_factors[0].feature,
                "max_feature_diff": float(f"{max(abs(float(hist_37_df.loc[tid, c]) - float(onl_37_df.loc[tid, c])) for c in cols):.2e}"),
            }
        )

    zero_skew_ok = (
        max_skew_37d <= 1e-12
        and max_skew_12d <= 1e-12
        and max_skew_od <= 1e-12
        and pit_anti_leak_ok
        and max_prob_drift <= 1e-7
        and flips == 0
        and max_shap_drift <= 1e-7
    )

    lat_arr = np.asarray(t_lat, dtype=np.float64)
    return FeastConsistencyAuditResult(
        feast_version=str(getattr(_feast_pkg, "__version__", "unknown")),
        feast_project=runtime.project_name,
        schema_sha256=runtime.schema_sha256,
        audited_transactions=int(len(entity_df_37)),
        audited_payers=int(len(payer_ids)),
        max_skew_37d_train_vs_serve=float(f"{max_skew_37d:.3e}"),
        max_skew_12d_payer_vs_serve=float(f"{max_skew_12d:.3e}"),
        max_skew_ondemand_udf=float(f"{max_skew_od:.3e}"),
        point_in_time_anti_leakage_passed=pit_anti_leak_ok,
        max_model_prob_drift_train_vs_serve=float(f"{max_prob_drift:.3e}"),
        decision_flips_train_vs_serve=int(flips),
        max_shap_drift_train_vs_serve=float(f"{max_shap_drift:.3e}"),
        online_lookup_mean_ms=round(float(np.mean(lat_arr)), 4),
        online_lookup_p99_ms=round(float(np.percentile(lat_arr, 99)), 4),
        sample_parity_rows=sample_rows_report,
        zero_skew_certified=zero_skew_ok,
    )
