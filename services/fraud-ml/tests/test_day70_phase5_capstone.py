# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 5: DAY 70 PHASE 5 CAPSTONE SIGN-OFF TEST SUITE
# FILE: services/fraud-ml/tests/test_day70_phase5_capstone.py
# ==============================================================================
#
# 📚 BEGINNER'S TEST COVERAGE GUIDE:
#    Validates that all 6 Phase 5 Python/MLOps Capstone Gates (`P5-ML-01..06`),
#    Day 70 Curriculum Retrospective Q&A (`From Memory`, `Explain`, `Do`),
#    live E2E loop re-run assertions, styled Markdown banners, and CLI JSON/MD
#    artifact emission succeed cleanly end-to-end.
# ==============================================================================

from __future__ import annotations

import json
from pathlib import Path

import pytest

from app.cli_phase5_capstone import main as cli_main
from app.phase5_capstone import (
    Phase5CapstoneReport,
    render_phase5_capstone_markdown,
    run_phase5_capstone_audit,
)


@pytest.fixture(scope="module")
def capstone_report() -> Phase5CapstoneReport:
    """Execute the full 6-gate Phase 5 certification pass once for assertion suite."""
    return run_phase5_capstone_audit()


def test_day70_phase5_capstone_all_six_gates_pass(
    capstone_report: Phase5CapstoneReport,
) -> None:
    """Certify P5-ML-01..06, Feast parity, TreeSHAP, Airflow, MLflow, Drift & E2E loop re-run."""
    assert capstone_report.day == 70
    assert capstone_report.total_gates == 6
    assert capstone_report.passed_gates == 6, [
        g for g in capstone_report.gates if not g.passed
    ]
    assert capstone_report.all_passed is True
    assert capstone_report.status == "PHASE_5_CAPSTONE_VERIFIED"
    assert capstone_report.outcome_certified == "Frontend + MLOps complete"
    assert (
        capstone_report.milestone_target
        == "Real-time bi-directional push verified end-to-end."
    )

    gate_map = {g.gate_id: g for g in capstone_report.gates}
    assert set(gate_map.keys()) == {
        "P5-ML-01",
        "P5-ML-02",
        "P5-ML-03",
        "P5-ML-04",
        "P5-ML-05",
        "P5-ML-06",
    }

    # Verify Gate 1 (Serving + SHAP + Feast parity):
    assert gate_map["P5-ML-01"].details["feast_max_skew"] <= 1e-6
    assert gate_map["P5-ML-01"].details["shap_additivity_error"] <= 1e-4

    # Verify Gate 2 (All 5 scheduled Airflow DAGs verified):
    assert len(gate_map["P5-ML-02"].details["dag_schedules"]) == 5

    # Verify Gate 5 (Day 70 Do: full retrain-to-deploy loop actually re-executed cleanly):
    g5 = gate_map["P5-ML-05"].details
    assert g5["new_model_reached_scoring_service"] is True
    assert g5["zero_downtime_verified"] is True
    assert g5["rollback_restore_verified"] is True
    assert g5["baseline_sha256_prefix"] != g5["promoted_sha256_prefix"]


def test_day70_curriculum_retro_notes_and_styled_markdown(
    capstone_report: Phase5CapstoneReport,
) -> None:
    """Ensure Day 70 From Memory / Explain / Do notes & NOVARIS banners render cleanly."""
    notes = capstone_report.curriculum_retro_notes
    assert "DAG" in notes["from_memory_dag_and_schedule"]
    assert "scheduled" in notes["from_memory_dag_and_schedule"].lower()
    assert "MLflow" in notes["explain_mlflow_compare_versions"]
    assert "retrain" in notes["do_e2e_loop_rerun"].lower()

    md = render_phase5_capstone_markdown(capstone_report)
    assert "../../../assets/banner.svg" in md
    assert "../../../assets/footer.svg" in md
    assert "img.shields.io/badge/" in md
    assert "Frontend + MLOps complete" in md


def test_day70_cli_generates_json_and_canonical_reports(tmp_path: Path) -> None:
    """Run CLI entrypoint cleanly writing metrics JSON, report MD & canonical JSON."""
    out_dir = tmp_path / "day70_out"
    canonical = tmp_path / "day70_canonical.json"

    rc = cli_main(["--out-dir", str(out_dir), "--canonical-report", str(canonical)])
    assert rc == 0

    metrics_file = out_dir / "phase5_capstone_metrics.json"
    md_file = out_dir / "phase5_capstone_report.md"
    assert metrics_file.is_file()
    assert md_file.is_file()
    assert canonical.is_file()

    parsed = json.loads(metrics_file.read_text(encoding="utf-8"))
    assert parsed["status"] == "PHASE_5_CAPSTONE_VERIFIED"
    assert parsed["passed_gates"] == 6
