# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 5: MLOPS & FRONTEND CONSOLE (Phase 5, Day 69: MLOps Integration)
# FILE: services/fraud-ml/tests/test_day69_mlops_integration.py
# PURPOSE: Zero-Downtime Hot-Reload, Fail-Closed SHA-256 Guardrails & Full E2E
#          Drift -> Retrain -> MLflow Promote -> Live Score Integration Suite
# ==============================================================================
#
# 📚 TESTING STRATEGY FOR BEGINNERS (`4 Critical Deployment Invariants`):
#    1. Header & Active Route Provenance (`test_day69_active_model_status_and_score_headers`):
#       Proves every `/v1/score` reply stamps `X-Model-SHA256` matching `GET /v1/models/active`
#       so clients can cryptographically verify which weights evaluated each transaction.
#    2. Fail-Closed Reload Guardrails (`test_day69_reload_fails_closed_preserving_active_session`):
#       Injects empty (`422`), missing-file (`404`), and mismatched-SHA256 (`409`) payloads
#       to prove malformed promotions NEVER crash or replace the active production engine!
#    3. Real MLflow Alias Resolution (`test_day69_mlflow_alias_hot_reload_updates_live_service`):
#       Registers a genuine `.onnx` binary under MLflow `@production` in `tmp_path` and verifies
#       `POST /v1/models/reload` resolves `models:/novaris-unit-model@production` cleanly.
#    4. End-to-End Closed Loop (`test_day69_end_to_end_closed_loop_reaches_live_scoring`):
#       Executes ALL 5 stages live (Evidently Drift -> Retrain -> MLflow -> Reload -> Rollback)
#       and asserts `new_model_reached_scoring_service == True` with `< 12 ms` probe latency!
# ==============================================================================

from __future__ import annotations

import hashlib
import json
from pathlib import Path
import shutil

from fastapi.testclient import TestClient

from app.config import Settings
from app.main import create_app
from app.mlflow_registry import log_and_register_onnx_run
from app.mlops_loop import run_day69_full_mlops_loop


# Anchor paths strictly relative to repository root so tests pass regardless of CWD:
REPO_ROOT = Path(__file__).resolve().parents[3]
BASELINE_ONNX = REPO_ROOT / "services" / "fraud-ml" / "models" / "xgb_fraud_baseline_v1.onnx"


def _sample_score_payload(tx_id: str = "tx-d69-test-01") -> dict:
    """Build deterministic 37-dimensional Day 69 probe payload without Redis/Kafka I/O."""
    # Inject canonical Day 44 high-signal PCA coordinates (`V4, V10, V12, V14, V17`):
    vec = [0.0] * 37
    vec[4] = 4.100098
    vec[10] = -4.466284
    vec[12] = -5.437354
    vec[14] = -6.590550
    vec[17] = -5.157596
    vec[29] = 499.0  # Canonical USD Amount ($499.00) matching `amount_cents=49900`
    return {
        "transaction_id": tx_id,
        "account_id": "acc-d69-test-01",
        "amount_cents": 49900,
        "currency": "USD",
        "velocity_5m": 4,
        "velocity_1h": 9,
        "device_trust": "unknown",
        "features": vec,
    }


def test_day69_active_model_status_and_score_headers() -> None:
    """Verify baseline boot exposes `/v1/models/active` and SHA-256 headers on `/v1/score`."""
    # Disable TreeSHAP & Feast to isolate pure C++ ORT engine hot-reload latency cleanly:
    app = create_app(custom_settings=Settings(shap_enabled=False, feast_enabled=False))
    with TestClient(app) as client:
        # Step 1: Confirm orchestrator readiness gate reports zero hot-reloads initially:
        r_ready = client.get("/ready")
        assert r_ready.status_code == 200
        assert r_ready.json()["reload_count"] == 0

        # Step 2: Query active model provenance & verify full 64-char hex SHA-256 digest:
        r_active = client.get("/v1/models/active")
        assert r_active.status_code == 200
        active = r_active.json()
        assert active["ready"] is True
        assert active["reload_count"] == 0
        assert len(active["onnx_sha256"]) == 64

        # Step 3: Execute live `/v1/score` and prove HTTP response headers match `/v1/models/active`:
        r_score = client.post("/v1/score", json=_sample_score_payload())
        assert r_score.status_code == 200
        assert r_score.headers["x-model-sha256"] == active["onnx_sha256_prefix"]
        assert r_score.headers["x-model-version"] == r_score.json()["model_version"]


def test_day69_reload_fails_closed_preserving_active_session(tmp_path: Path) -> None:
    """Corrupt SHA-256 or missing path must abort cleanly with 404/409 without downtime."""
    app = create_app(custom_settings=Settings(shap_enabled=False, feast_enabled=False))
    with TestClient(app) as client:
        # Snapshot initial SHA-256 so we prove bad reloads NEVER mutate live state:
        baseline_sha = client.get("/v1/models/active").json()["onnx_sha256"]

        # 1. Missing both `onnx_path` and `mlflow_tracking_uri` -> Pydantic/route validation 422:
        r_empty = client.post("/v1/models/reload", json={})
        assert r_empty.status_code == 422

        # 2. Non-existent ONNX artifact path -> deterministic 404 Not Found:
        r_missing = client.post(
            "/v1/models/reload",
            json={"onnx_path": str(tmp_path / "does_not_exist.onnx")},
        )
        assert r_missing.status_code == 404

        # 3. Mismatched `expected_sha256` -> 409 Conflict, active production session stays healthy:
        r_bad_sha = client.post(
            "/v1/models/reload",
            json={
                "onnx_path": str(BASELINE_ONNX),
                "expected_sha256": "0" * 64,
                "verify_sha256": True,
            },
        )
        assert r_bad_sha.status_code == 409

        # Confirm zero downtime (`/ready` stays 200, SHA-256 unchanged, `reload_count` still 0):
        assert client.get("/ready").status_code == 200
        assert client.get("/v1/models/active").json()["onnx_sha256"] == baseline_sha
        assert client.get("/v1/models/active").json()["reload_count"] == 0


def test_day69_mlflow_alias_hot_reload_updates_live_service(tmp_path: Path) -> None:
    """Hot-reload directly from isolated MLflow `@production` alias into live FastAPI app."""
    # Provision an isolated ephemeral SQLite MLflow backend inside pytest `tmp_path`:
    mlflow_db = tmp_path / "mlflow.db"
    tracking_uri = f"sqlite:///{mlflow_db.resolve().as_posix()}"
    artifacts_dir = tmp_path / "artifacts"

    # Copy baseline `.onnx` into temp storage so registry logs an independent URI cleanly:
    staged_onnx = tmp_path / "candidate_v2.onnx"
    shutil.copy2(BASELINE_ONNX, staged_onnx)
    baseline_sha = hashlib.sha256(staged_onnx.read_bytes()).hexdigest()

    # Log & register model version inside MLflow with canonical `@production` alias:
    _, ver = log_and_register_onnx_run(
        tracking_uri=tracking_uri,
        artifacts_dir=artifacts_dir,
        experiment_name="novaris-day69-unit",
        registered_model_name="novaris-unit-model",
        run_name="unit_candidate",
        onnx_path=staged_onnx,
        params={"test": "1"},
        metrics={"pr_auc": 0.85, "expected_calibration_error": 0.0002},
        tags={"day": "69", "parity_passed": "true"},
        extra_artifact_paths=[],
        alias="production",
        version_description="Day 69 unit hot-reload check",
    )

    app = create_app(custom_settings=Settings(shap_enabled=False, feast_enabled=False))
    with TestClient(app) as client:
        # Trigger live hot-reload pointing purely at MLflow Registry alias `@production`:
        r_rel = client.post(
            "/v1/models/reload",
            json={
                "mlflow_tracking_uri": tracking_uri,
                "registered_model_name": "novaris-unit-model",
                "alias": "production",
                "verify_sha256": True,
            },
        )
        assert r_rel.status_code == 200
        body = r_rel.json()
        assert body["status"] == "RELOADED"
        assert body["active_model_version"] == f"v{ver}"
        assert body["active_onnx_sha256"] == baseline_sha
        assert body["reload_count"] == 1

        # Verify subsequent `/v1/score` traffic adopts newly promoted MLflow version immediately:
        r_score = client.post("/v1/score", json=_sample_score_payload("tx-d69-unit-reloaded"))
        assert r_score.status_code == 200
        assert r_score.json()["model_version"] == f"v{ver}"
        assert r_score.headers["x-model-version"] == f"v{ver}"


def test_day69_end_to_end_closed_loop_reaches_live_scoring(tmp_path: Path) -> None:
    """Prove Drift -> Retrain -> MLflow Promote -> Hot-Reload -> Score -> Rollback E2E."""
    receipt_path = tmp_path / "day69_mlops_integration_report.json"
    # Execute complete 5-stage Day 69 orchestrator inside isolated temp sandbox:
    rep = run_day69_full_mlops_loop(
        repo_root=REPO_ROOT,
        dag_id="novaris_day69_pytest_e2e",
        run_id="manual__pytest_day69",
        sample_size=2500,
        n_estimators=60,
        work_dir=tmp_path / "sandbox",
        report_out_path=receipt_path,
    )

    # Assert every MLOps certification flag & distinct binary hash switch:
    assert rep.status == "MLOPS_INTEGRATION_VERIFIED"
    assert rep.new_model_reached_scoring_service is True
    assert rep.zero_downtime_verified is True
    assert rep.rollback_restore_verified is True
    assert rep.drift_retraining_recommended is True
    assert rep.mlflow_promoted_version > rep.mlflow_champion_version
    assert rep.baseline_onnx_sha256 != rep.promoted_onnx_sha256
    assert rep.live_after_version == f"v{rep.mlflow_promoted_version}"
    assert rep.live_after_sha256_prefix == rep.promoted_onnx_sha256[:16]
    # Prove all 3 behavioral `/v1/score` probes observed new weights & answered under 12ms SLA:
    assert len(rep.scoring_probes) == 3
    assert all(p.sha256_switched and p.within_sla_12ms for p in rep.scoring_probes)
    # Confirm atomic JSON receipt was persisted cleanly to disk:
    assert receipt_path.is_file()
    persisted = json.loads(receipt_path.read_text(encoding="utf-8"))
    assert persisted["outcome_certified"] == "New model version reaches scoring service."
