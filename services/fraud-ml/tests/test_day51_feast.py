# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 4: FRAUD AI ENGINE (Phase 4, Day 51: Feast Feature Store Tests)
# FILE: services/fraud-ml/tests/test_day51_feast.py
# PURPOSE: Automated Proof of Zero Train/Serve Skew Across Feast Offline
#          Parquet (`get_historical_features`), Online SQLite (`get_online_features`),
#          Shared `@on_demand_feature_view`, Point-in-Time Anti-Leakage, ORT +
#          TreeSHAP Identity & Live FastAPI `< 12 ms` SLA Compliance
# ==============================================================================
#
# 📚 HOW TO RUN JUST THIS DAY 51 TEST SUITE:
#   cd services/fraud-ml
#   .\.venv\Scripts\python.exe -m pytest tests/test_day51_feast.py -v
# ==============================================================================

from __future__ import annotations

import json
from pathlib import Path

from fastapi.testclient import TestClient

from app.cli_feast import (
    run_day51_feast_certification,
    write_day51_feast_artifacts,
)
from app.config import Settings
from app.feast_store import (
    ensure_feast_runtime_ready,
    sync_and_materialize_feast_repo,
    verify_feast_offline_online_consistency,
)
from app.main import create_app
from app.week7_audit import audit_serving_ast_excludes_training_imports


def _service_root() -> Path:
    """Resolve `services/fraud-ml/` root directory deterministically."""
    return Path(__file__).resolve().parent.parent


def _day51_test_settings() -> Settings:
    """Construct isolated Settings activating ONNX + TreeSHAP + Feast Online Store."""
    root = _service_root()
    return Settings(
        environment="test",
        model_mode="onnx-runtime",
        onnx_model_path=str(root / "models" / "xgb_fraud_baseline_v1.onnx"),
        onnx_meta_path=str(root / "models" / "xgb_fraud_baseline_v1.onnx.meta.json"),
        shap_enabled=True,
        shap_model_path=str(root / "models" / "xgb_fraud_baseline_v1.json"),
        shap_top_k_factors=5,
        shap_warmup_iterations=2,
        feast_enabled=True,
        feast_repo_path="feature_repo",
        feast_feature_service_name="novaris_fraud_v1",
        feast_materialize_rows=300,
    )


def test_day51_ast_isolation_remains_clean_with_feast_wired() -> None:
    """Live serving AST (`main.py`, `onnx_serving.py`, `shap_explainer.py`) stays trainer-free.

    Even after wiring Day 51 Feast Online Store lookups into `/v1/score` and `/v1/explain`,
    our static AST audit guarantees zero heavyweight ML/DF training imports (`pandas`,
    `xgboost`, `sklearn`, `scipy`, `shap`) inside the live FastAPI request handlers.
    """
    leaked = audit_serving_ast_excludes_training_imports(
        _service_root() / "app",
        target_files=("main.py", "onnx_serving.py", "shap_explainer.py"),
    )
    assert leaked == [], f"Forbidden heavy libraries leaked into serving modules: {leaked}"


def test_day51_feast_apply_materialize_and_point_in_time_anti_leakage() -> None:
    """Verify Parquet snapshots, `feast apply`, `materialize`, and `0` future leakage."""
    root = _service_root()
    cfg = _day51_test_settings()

    # Sync Parquet -> SQLite Registry (`apply`) -> SQLite Online Store (`materialize`)
    sync_info = sync_and_materialize_feast_repo(
        repo_path=root / "feature_repo",
        sample_rows=200,
    )
    assert sync_info["feast_project"] == "novaris_fraud"
    assert sync_info["kaggle_rows_written"] == 200
    assert sync_info["payer_rows_written"] == 3
    assert "novaris_fraud_v1" in sync_info["feature_services_registered"]
    assert "novaris_fraud_ondemand_v1" in sync_info["feature_services_registered"]

    # Confirm Feast runtime handle loads cleanly & caches both FeatureServices
    runtime = ensure_feast_runtime_ready(cfg, auto_bootstrap=False)
    assert runtime.registry_exists is True
    assert runtime.online_db_exists is True
    assert runtime.fraud_service is not None
    assert runtime.payer_service is not None

    # Confirm Point-in-Time historical lookup rejects timestamps strictly before event emission
    audit = verify_feast_offline_online_consistency(runtime, audit_limit=24)
    assert audit.point_in_time_anti_leakage_passed is True
    assert audit.audited_transactions == 24
    assert audit.audited_payers == 3


def test_day51_offline_historical_equals_online_serving_and_onnx_shap() -> None:
    """Mathematical proof: Training Path == Serving Path with exact 0.0 feature & model skew."""
    cfg = _day51_test_settings()
    runtime = ensure_feast_runtime_ready(cfg, auto_bootstrap=True)
    audit = verify_feast_offline_online_consistency(runtime, audit_limit=40)

    # Zero feature skew across 37D Kaggle features, 12D Go Phase 2 Payer features, & On-Demand UDF
    assert audit.max_skew_37d_train_vs_serve <= 1e-12
    assert audit.max_skew_12d_payer_vs_serve <= 1e-12
    assert audit.max_skew_ondemand_udf <= 1e-12

    # Zero downstream model probability drift, 0 decision flips, and 0 SHAP attribution drift
    assert audit.max_model_prob_drift_train_vs_serve <= 1e-7
    assert audit.decision_flips_train_vs_serve == 0
    assert audit.max_shap_drift_train_vs_serve <= 1e-7
    assert audit.zero_skew_certified is True

    # Online SQLite lookup latency stays strictly sub-5ms mean / sub-8ms P99 under CI jitter
    assert audit.online_lookup_mean_ms < 5.0
    assert audit.online_lookup_p99_ms < 8.0


def test_day51_live_fastapi_feast_routes_and_score_via_online_store() -> None:
    """Confirm `/ready`, `/v1/feast/*`, and `/v1/score (use_feast_online=True)` hit < 12ms SLA."""
    cfg = _day51_test_settings()
    app = create_app(custom_settings=cfg)

    with TestClient(app) as client:
        # 1. Fail-closed readiness check reports feast_loaded=True
        ready = client.get("/ready")
        assert ready.status_code == 200
        ready_json = ready.json()
        assert ready_json["onnx_loaded"] is True
        assert ready_json["shap_loaded"] is True
        assert ready_json["feast_loaded"] is True

        # 2. `/v1/feast/status` exposes canonical project, stores & FeatureServices
        status_resp = client.get("/v1/feast/status")
        assert status_resp.status_code == 200
        st = status_resp.json()
        assert st["feast_loaded"] is True
        assert st["feast_project"] == "novaris_fraud"
        assert st["offline_store_type"] == "file"
        assert st["online_store_type"] == "sqlite"
        assert "novaris_fraud_v1" in st["feature_services"]

        # 3. `/v1/feast/online-features` fetches BOTH 37D Kaggle row, 12D Payer row & @on_demand UDF
        lookup_resp = client.post(
            "/v1/feast/online-features",
            json={
                "transaction_id": "tx-kaggle-fraud541",
                "payer_id": "acct-impossible-travel",
                "time_seconds": 406.0,
                "amount_dollars": 0.0,
            },
        )
        assert lookup_resp.status_code == 200
        lj = lookup_resp.json()
        assert lj["found_in_kaggle_online_store"] is True
        assert lj["found_in_payer_online_store"] is True
        v14_idx = lj["kaggle_feature_names"].index("V14")
        assert abs(float(lj["kaggle_37d_vector"][v14_idx]) - (-4.289254)) < 1e-4
        assert float(lj["payer_12d_features"]["geo_hop_risk_flag"]) == 1.0
        assert float(lj["ondemand_7d_features"]["is_zero_amount"]) == 1.0

        # 4. Score real transactions using `use_feast_online=True` -> exact risk & top SHAP factors
        legit_score = client.post(
            "/v1/score",
            json={
                "transaction_id": "tx-kaggle-row0",
                "account_id": "acct-alice-001",
                "amount_cents": 14962,
                "use_feast_online": True,
            },
        ).json()
        fraud_score = client.post(
            "/v1/score",
            json={
                "transaction_id": "tx-kaggle-fraud541",
                "account_id": "acct-impossible-travel",
                "amount_cents": 1,
                "use_feast_online": True,
            },
        ).json()
        assert legit_score["decision"] == "CLEARED"
        assert legit_score["risk_score"] < 1.0
        assert fraud_score["decision"] == "DECLINED"
        assert fraud_score["risk_score"] > 95.0
        assert fraud_score["explanation_factors"][0]["feature"] == "V14"

        # 5. Verify `/v1/explain` also resolves `input_fidelity="feast-online-37d"` cleanly
        explain_resp = client.post(
            "/v1/explain",
            json={
                "payload": {
                    "transaction_id": "tx-kaggle-fraud541",
                    "account_id": "acct-impossible-travel",
                    "amount_cents": 1,
                    "use_feast_online": True,
                },
                "top_k": 5,
            },
        )
        assert explain_resp.status_code == 200
        exj = explain_resp.json()
        assert exj["input_fidelity"] == "feast-online-37d"
        assert exj["shap_additivity_error"] <= 1e-5


def test_day51_cli_feast_certifier_and_report_generation(tmp_path: Path) -> None:
    """Confirm 4-stage `cli_feast` runner passes all gates & writes valid JSON + styled MD."""
    report = run_day51_feast_certification(
        sample_rows=180,
        audit_limit=24,
        http_requests=40,
    )
    assert report.all_passed is True
    assert len(report.stages) == 4
    assert all(stage.passed for stage in report.stages)
    assert float(report.http_serving_metrics["server_e2e_p99_ms"]) < 12.0
    assert float(report.http_serving_metrics["sla_compliance_rate"]) == 1.0

    # Write isolated temp artifacts so test suite never clobbers main `reports/` telemetry
    json_path, md_path = write_day51_feast_artifacts(report, out_dir=tmp_path)
    loaded = json.loads(json_path.read_text(encoding="utf-8"))
    md_text = md_path.read_text(encoding="utf-8")

    assert loaded["all_passed"] is True
    assert loaded["consistency_audit"]["zero_skew_certified"] is True
    assert "Same features used in train & serve." in md_text
    assert "banner.svg" in md_text
    assert "footer.svg" in md_text
    assert "D51-REPO-01" in md_text
    assert "D51-HTTP-04" in md_text
