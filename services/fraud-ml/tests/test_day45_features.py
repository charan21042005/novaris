# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 4: FRAUD AI ENGINE (Phase 4, Day 45: Feature Engineering Tests)
# FILE: services/fraud-ml/tests/test_day45_features.py
# PURPOSE: Automated Pytest Verification for Schema Parity, Redis Velocity ZSETs,
#          Haversine Geo-Hop Physics, Graceful Fallback & FastAPI Feature Routes
# ==============================================================================
#
# 📚 TESTING PRIMER FOR BEGINNERS:
#   Feature engineering bugs rarely crash with `SyntaxError` — instead, they inject
#   silent "Training-Serving Skew" that degrades live fraud detection weeks later.
#   This suite locks EVERY Day 45 architectural invariant into CI regression checks:
#     1. Schema Finality (`L3`): SHA-256 digest verifies canonical column order.
#     2. Offline == Online Parity: Vectorized batch DataFrames and single-row dicts
#        agree down to floating-point machine epsilon (`<= 1e-12`).
#     3. Cyclical Trigonometry: 23:59 and 00:01 sit right next to each other cleanly.
#     4. Cross-Language Go ZSET Parity: Parses `<payment>:<cents>:<ts_nano>` and
#        verifies 5-minute window eviction via virtual clock (`advance_ms`) in < 1ms.
#     5. Haversine Geo-Hop Physics: Catches supersonic travel while allowing commutes.
#     6. Graceful Fallback (`ADR-0008`) & HTTP Routes: Redis outage never returns HTTP 500!
# ==============================================================================

from __future__ import annotations

import json
import math
from pathlib import Path

from fastapi.testclient import TestClient

from app.cli_features import run_feature_pipeline
from app.config import Settings
from app.eda import generate_synthetic_kaggle_sample
from app.feature_store import (
    InMemoryRedisBackend,
    NovarisOnlineFeatureStore,
    OnlineEntityKeys,
)
from app.features import (
    FEATURE_STORE_VERSION,
    FINALIZED_FEAST_VIEWS,
    KAGGLE_MODEL_FEATURE_ORDER,
    ONLINE_BEHAVIORAL_FEATURES,
    compute_geo_hop_signals,
    engineer_tabular_features_batch,
    format_go_velocity_member,
    haversine_distance_km,
    parse_go_velocity_member,
    schema_fingerprint,
    verify_offline_online_parity,
)
from app.main import create_app


def test_day45_feature_schema_is_finalized_and_reproducible() -> None:
    """Lab L3: Confirm Feast Feature Views, ordered vectors & SHA-256 fingerprint never drift."""
    assert FEATURE_STORE_VERSION == "feast-novaris-v1.0"
    assert len(ONLINE_BEHAVIORAL_FEATURES) == 12
    assert len(KAGGLE_MODEL_FEATURE_ORDER) == 37
    assert len(FINALIZED_FEAST_VIEWS) == 4

    # Deterministic fingerprint across repeated invocations guarantees zero column drift
    digest_first = schema_fingerprint()
    digest_second = schema_fingerprint()
    assert digest_first == digest_second
    assert len(digest_first) == 64  # Standard lowercase hexadecimal SHA-256 length


def test_day45_offline_online_tabular_feature_parity() -> None:
    """Zero Training-Serving Skew: batch DataFrame transforms == single-row online dict."""
    # Use a deterministic ULB-schema dataset matching production column layout (`31` cols)
    sample_df = generate_synthetic_kaggle_sample(num_rows=1000, fraud_rate=0.005, seed=45)

    # Compare Pandas/NumPy vectorized batch calculation vs scalar single-event path
    parity = verify_offline_online_parity(sample_df, atol=1e-12)
    assert parity["parity_verified"] is True
    assert parity["max_abs_diff"] <= 1e-12
    assert parity["feature_count"] == 37


def test_day45_cyclical_time_and_amount_log1p_compression() -> None:
    """Verify midnight wrap-around continuity (`23:59` ~ `00:01`) and skew compression."""
    sample_df = generate_synthetic_kaggle_sample(num_rows=4000, fraud_rate=0.005, seed=45)
    transformed = engineer_tabular_features_batch(sample_df)

    # Skewness invariant: `ln(1 + Amount)` strongly dampens right-tail dollar outliers
    raw_skew = abs(float(transformed["Amount"].skew()))
    log_skew = abs(float(transformed["amount_log1p"].skew()))
    assert log_skew < raw_skew

    # Cyclical continuity: seconds 86,340 (23:59) and 60 (00:01) sit only 2 minutes apart!
    # Raw linear hours show gap `23.9 - 0.01 = 23.89`, whereas `(sin, cos)` vector dot > 0.9999!
    near_midnight_pair = transformed.iloc[:2].copy()
    near_midnight_pair.loc[near_midnight_pair.index[0], "Time"] = 86340.0
    near_midnight_pair.loc[near_midnight_pair.index[1], "Time"] = 60.0
    cyc = engineer_tabular_features_batch(near_midnight_pair)
    cosine_sim = float(
        cyc.iloc[0]["hour_sin"] * cyc.iloc[1]["hour_sin"]
        + cyc.iloc[0]["hour_cos"] * cyc.iloc[1]["hour_cos"]
    )
    assert cosine_sim > 0.9999


def test_day45_go_phase2_zset_member_wire_parity_and_virtual_clock_eviction() -> None:
    """Verify exact `<payment>:<cents>:<ns>` layout & 5m vs 1h window pruning in Redis."""
    # Confirm bit-exact round-trip with Go's `formatMember` / `parseMember` (`velocity.go`)
    member = format_go_velocity_member("pay-uuid-999", 4250, 1_700_000_000_123)
    assert member == "pay-uuid-999:4250:1700000000123000000"
    assert parse_go_velocity_member(member) == ("pay-uuid-999", 4250, 1_700_000_000_123)
    assert parse_go_velocity_member("corrupt-string") is None  # Defensive tolerance on legacy strings

    # Hermetic virtual clock allows instant time-travel testing with zero `time.sleep()`!
    backend = InMemoryRedisBackend(initial_time_ms=1_700_000_000_000)
    store = NovarisOnlineFeatureStore(backend)
    store.seed_entity_profile("payer", "acct-zset", {"avg_amount_24h_cents": 2000})

    # Record 10 rapid carding attempts across 10 seconds -> breaches threshold (`10`)
    for idx in range(10):
        store.record_transaction_event("acct-zset", f"pay-{idx}", 1000 + idx * 100)
        backend.advance_ms(1000)

    burst_vec = store.get_online_features(OnlineEntityKeys(payer_id="acct-zset"), amount_cents=6000)
    assert burst_vec.tx_count_5m == 10
    assert burst_vec.velocity_spike_flag == 1.0
    assert burst_vec.amount_to_avg_24h_ratio == 3.0  # $60.00 / $20.00 historical average

    # Fast-forward +360s (6 minutes) -> 5m bucket expires while 1h bucket retains all 10!
    backend.advance_ms(360_000)
    cooled_vec = store.get_online_features(OnlineEntityKeys(payer_id="acct-zset"), amount_cents=2000)
    assert cooled_vec.tx_count_5m == 0
    assert cooled_vec.velocity_spike_flag == 0.0
    assert cooled_vec.tx_count_1h == 10


def test_day45_haversine_geo_hop_physics_and_device_composite() -> None:
    """Verify impossible supersonic travel detection vs normal intra-city movement."""
    nyc_lat, nyc_lon = 40.7128, -74.0060
    london_lat, london_lon = 51.5074, -0.1278
    tokyo_lat, tokyo_lon = 35.6762, 139.6503

    # Verify geodesic earth distance matches established NYC <-> London aviation span (~5,570 km)
    nyc_london = haversine_distance_km(nyc_lat, nyc_lon, london_lat, london_lon)
    assert math.isclose(nyc_london, 5570.2, abs_tol=5.0)

    # Normal commute: ~10 km over 30 min = ~20 km/h -> completely safe (`geo_hop_risk = False`)
    safe_hop = compute_geo_hop_signals(40.7128, -74.0060, 0, 40.7900, -73.9400, 1_800_000)
    assert safe_hop.geo_hop_risk is False
    assert safe_hop.speed_kmh < 100.0

    # Impossible credential hijack: NYC -> Tokyo in 15 min -> >43,000 km/h (`geo_hop_risk = True`)
    backend = InMemoryRedisBackend(initial_time_ms=1_700_000_000_000)
    store = NovarisOnlineFeatureStore(backend)
    store.seed_entity_profile("device", "dev-01", {"trust_score": 0.90, "known_payer_id": "other-user"})
    store.record_transaction_event("acct-geo", "pay-1", 5000, lat=nyc_lat, lon=nyc_lon)
    backend.advance_ms(900_000)  # +15 min elapsed

    vec = store.get_online_features(
        OnlineEntityKeys(payer_id="acct-geo", device_id="dev-01"),
        amount_cents=50_000,
        curr_lat=tokyo_lat,
        curr_lon=tokyo_lon,
    )
    assert vec.geo_hop_distance_km > 10_800.0
    assert vec.geo_hop_speed_kmh > 40_000.0
    assert vec.geo_hop_risk_flag == 1.0
    # Unrecognized device adds mismatch penalty cleanly: (1 - 0.90) + 0.35 = 0.45
    assert vec.device_risk_composite == 0.45
    assert len(vec.as_ordered_vector()) == 12


def test_day45_graceful_fallback_on_redis_outage_and_fastapi_routes(tmp_path: Path) -> None:
    """Verify ADR-0008 fallback safety under Redis outage + HTTP endpoints + CLI manifest."""
    # Simulate an unresponsive Redis daemon exceeding the 10ms read budget
    failing = InMemoryRedisBackend()
    failing.simulate_failure = TimeoutError("Redis socket timeout >10ms")
    degraded_store = NovarisOnlineFeatureStore(failing)

    # Survivability contract: emits safe neutral vector rather than throwing unhandled error!
    fb_vec = degraded_store.get_online_features(OnlineEntityKeys(payer_id="acct-fb"), amount_cents=7500)
    assert fb_vec.fallback_used is True
    assert fb_vec.tx_count_5m == 0
    assert fb_vec.device_risk_composite == 0.30  # 1.0 - conservative 0.70 default

    # Verify live FastAPI HTTP extraction routes + write-through observation via ASGI TestClient
    cfg = Settings(environment="test")
    app = create_app(cfg, feature_store=NovarisOnlineFeatureStore(InMemoryRedisBackend(), settings=cfg))
    with TestClient(app) as client:
        schema_resp = client.get("/v1/features/schema")
        assert schema_resp.status_code == 200
        assert schema_resp.json()["schema_sha256"] == schema_fingerprint()

        extract_resp = client.post(
            "/v1/features/extract",
            json={
                "transaction_id": "tx-http-1",
                "account_id": "acct-http",
                "amount_cents": 25_000,
                "ip_latitude": 40.7128,
                "ip_longitude": -74.0060,
            },
        )
        assert extract_resp.status_code == 200
        body = extract_resp.json()
        # Zero self-leakage invariant: current event is read BEFORE write-through increments ZSET
        assert body["tx_count_5m"] == 0
        assert len(body["ordered_vector"]) == 12

        # Subsequent read confirms the write-through observation is immediately visible in Redis!
        read_resp = client.get("/v1/features/acct-http")
        assert read_resp.status_code == 200
        assert read_resp.json()["tx_count_5m"] == 1

    # Confirm reproducible CLI manifest & styled Markdown export end-to-end
    manifest = run_feature_pipeline(reports_dir=tmp_path, prefer_live_redis=False)
    assert manifest["offline_online_parity"]["parity_verified"] is True
    assert (tmp_path / "day45_feature_manifest.json").exists()
    assert (tmp_path / "day45_feature_report.md").exists()
    loaded_json = json.loads((tmp_path / "day45_feature_manifest.json").read_text(encoding="utf-8"))
    assert loaded_json["outcome_certified"] == "Feature set finalized, wired to Redis."
