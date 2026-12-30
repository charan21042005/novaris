# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 6: DAY 67 MLFLOW EXPERIMENT TRACKING & MODEL REGISTRY TEST SUITE
# FILE: services/fraud-ml/tests/test_day67_mlflow_registry.py
# PURPOSE: Certifies SQLite Registry Tracking, Version Aliases (`@production`,
#          `@staging`), Run Idempotency, Safety-Gate Blocking on Regression /
#          ONNX Parity Failure, Atomic Promotion & Receipt Generation!
# ==============================================================================
#
# 📚 TESTING STRATEGY FOR BEGINNERS (`4 Critical Registry Safety Invariants`):
#    1. Hermetic SQLite Isolation (`tmp_path`):
#       Never mutates host `services/mlops/mlflow/mlflow.db` during unit tests;
#       provisions a clean disposable SQLite + artifact directory per test case.
#    2. Real Artifact Logging (`v1 @production`, `v2 @staging`, `v3 @challenger`):
#       Feeds genuine Day 46 and Day 66 `.onnx` binaries through `mlflow.onnx`,
#       confirming `novaris_run_key` deduplication stops version number bloat.
#    3. Authorized Promotion & Archived History Preservation:
#       Promotes healthy `@staging -> @production` and verifies prior `@production`
#       receives `lifecycle_stage="archived"` rather than deleting its binary!
#    4. Quantitative Regression Refusal (`ValueError` Guardrail):
#       Submits a synthetic `PR-AUC=0.6100` degraded model and asserts the gate
#       refuses transition atomically, leaving live `@production` untouched!
# ==============================================================================

from __future__ import annotations

from pathlib import Path
import pytest

from mlflow.tracking import MlflowClient

from app.mlflow_registry import (
    DEFAULT_EXPERIMENT_NAME,
    DEFAULT_REGISTERED_MODEL_NAME,
    compare_registered_versions,
    log_and_register_onnx_run,
    promote_model_version_to_production,
    resolve_mlflow_paths,
    sync_novaris_mlflow_registry,
)


def _repo_root() -> Path:
    """Resolve NOVARIS workspace root upward from `services/fraud-ml/tests/`."""
    return Path(__file__).resolve().parents[3]


def test_mlflow_registry_logs_and_compares_versions_cleanly(tmp_path: Path):
    """Prove real Day 46 + Day 66 ONNX runs register as @production & @staging versions."""
    mlflow_dir = tmp_path / "mlflow"
    report_out = tmp_path / "day67_mlflow_registry_report.json"

    # Pass 1: Seed clean isolated SQLite store from live host Champion + Candidate `.onnx` builds:
    report = sync_novaris_mlflow_registry(
        repo_root=_repo_root(),
        mlflow_dir=mlflow_dir,
        report_out_path=report_out,
        run_id="manual__pytest_day67",
        include_challenger_tuning_run=True,
    )

    assert report.status == "MLFLOW_REGISTRY_VERIFIED"
    assert report.experiment_name == DEFAULT_EXPERIMENT_NAME
    assert report.registered_model_name == DEFAULT_REGISTERED_MODEL_NAME
    assert report.production_version == 1
    assert report.staging_version == 2
    assert report.total_versions == 3
    assert report.comparison is not None
    assert report.comparison.promotion_gate_passed is True
    assert report.outcome_certified == "Model versions tracked and comparable."
    assert report_out.is_file()

    # Pass 2: Verify `novaris_run_key` idempotency — re-running sync with identical ONNX digests
    # MUST reuse existing versions cleanly instead of minting duplicate v4/v5/v6 clutter:
    report2 = sync_novaris_mlflow_registry(
        repo_root=_repo_root(),
        mlflow_dir=mlflow_dir,
        report_out_path=report_out,
        run_id="manual__pytest_day67_repeat",
        include_challenger_tuning_run=True,
    )
    assert report2.total_versions == 3


def test_promotion_gate_promotes_healthy_staging_and_blocks_regression(tmp_path: Path):
    """Prove safety gates promote healthy candidates AND block regressed models cleanly."""
    root = _repo_root()
    champ_onnx = root / "services" / "fraud-ml" / "models" / "xgb_fraud_baseline_v1.onnx"
    cand_onnx = root / "services" / "fraud-ml" / "models" / "xgb_fraud_candidate_day66.onnx"

    tracking_uri, _, artifacts_dir = resolve_mlflow_paths(mlflow_dir=tmp_path / "mlflow")

    # Seed v1 Champion (`@production`):
    _, v1 = log_and_register_onnx_run(
        tracking_uri=tracking_uri,
        artifacts_dir=artifacts_dir,
        experiment_name="novaris-gate-test",
        registered_model_name="novaris-gate-model",
        run_name="v1_prod",
        onnx_path=champ_onnx,
        params={"n_estimators": 100},
        metrics={"pr_auc": 0.8452, "roc_auc": 0.9825, "f1": 0.8593, "expected_calibration_error": 0.0002},
        tags={"day": "46", "parity_passed": "true"},
        alias="production",
    )
    # Seed v2 healthy improvement (`@staging`):
    _, v2 = log_and_register_onnx_run(
        tracking_uri=tracking_uri,
        artifacts_dir=artifacts_dir,
        experiment_name="novaris-gate-test",
        registered_model_name="novaris-gate-model",
        run_name="v2_good_staging",
        onnx_path=cand_onnx,
        params={"n_estimators": 120},
        metrics={"pr_auc": 0.8480, "roc_auc": 0.9830, "f1": 0.8610, "expected_calibration_error": 0.00018},
        tags={"day": "66", "parity_passed": "true"},
        alias="staging",
    )
    # Seed v3 deliberately broken regression (`allow_duplicate=True` forces distinct new version):
    _, v3_bad = log_and_register_onnx_run(
        tracking_uri=tracking_uri,
        artifacts_dir=artifacts_dir,
        experiment_name="novaris-gate-test",
        registered_model_name="novaris-gate-model",
        run_name="v3_regressed",
        onnx_path=cand_onnx,
        params={"n_estimators": 10},
        metrics={"pr_auc": 0.6100, "roc_auc": 0.8200, "f1": 0.5900, "expected_calibration_error": 0.005},
        tags={"day": "67", "parity_passed": "true"},
        allow_duplicate=True,
    )

    # Assertion A: Healthy v2 promotion passes gate, moves `@production -> v2` & archives `v1`:
    comp_ok = promote_model_version_to_production(
        tracking_uri=tracking_uri,
        registered_model_name="novaris-gate-model",
        candidate_version=v2,
    )
    assert comp_ok.promotion_gate_passed is True
    client = MlflowClient(tracking_uri=tracking_uri)
    rm = client.get_registered_model("novaris-gate-model")
    assert int(rm.aliases["production"]) == v2
    assert client.get_model_version("novaris-gate-model", str(v1)).tags["lifecycle_stage"] == "archived"

    # Assertion B: Regressed v3 MUST raise `ValueError` & leave `@production` pinned to `v2`:
    comp_bad = compare_registered_versions(
        tracking_uri=tracking_uri,
        registered_model_name="novaris-gate-model",
        champion_version=v2,
        candidate_version=v3_bad,
    )
    assert comp_bad.promotion_gate_passed is False
    assert "BLOCKED_PR_AUC_REGRESSION" in comp_bad.gate_reason
    with pytest.raises(ValueError, match="Promotion refused"):
        promote_model_version_to_production(
            tracking_uri=tracking_uri,
            registered_model_name="novaris-gate-model",
            candidate_version=v3_bad,
        )
    assert int(client.get_registered_model("novaris-gate-model").aliases["production"]) == v2
