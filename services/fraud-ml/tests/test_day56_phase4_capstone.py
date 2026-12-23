# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 4: FRAUD AI ENGINE (Phase 4 Capstone Review & Sign-Off - Day 56)
# FILE: services/fraud-ml/tests/test_day56_phase4_capstone.py
# RUN:  .\.venv\Scripts\python.exe -m pytest tests/test_day56_phase4_capstone.py -v
# ==============================================================================
#
# 📚 TESTING PHILOSOPHY FOR BEGINNERS (DAY 56 CAPSTONE TESTS):
#   Verifies cumulatively across Days 43-56 that:
#     1. `Settings` reflects `"0.3.0-day56"` milestone without breaking Days 43-55.
#     2. Static AST isolation catches zero heavy ML trainer imports cleanly.
#     3. All 6 formal Phase 4 Capstone gates (`P4-CAP-01..06`) pass in one sweep.
#     4. Markdown report renders SVG top/bottom banners & status badges cleanly.
#     5. CLI runner exports valid JSON/MD capstone artifacts to `tmp_path` cleanly.
# ==============================================================================

from __future__ import annotations

import json
from pathlib import Path

from app import __version__ as pkg_version
from app.cli_phase4_capstone import main as capstone_cli_main
from app.config import Settings
from app.phase4_capstone import (
    render_phase4_capstone_markdown,
    run_phase4_capstone_audit,
)


def test_day56_service_version_and_blueprint_settings() -> None:
    """Default service settings reflect Day 56 Capstone milestone and valid bands."""
    cfg = Settings()
    assert pkg_version == "0.3.0-day56"
    assert cfg.service_version == "0.3.0-day56"
    assert cfg.approve_upper_threshold == 30.0
    assert cfg.decline_lower_threshold == 70.0
    assert cfg.load_bench_sla_p99_ms == 12.0


def test_day56_full_6_gate_capstone_audit_passes() -> None:
    """All 6 formal Phase 4 Capstone pillars (`P4-CAP-01..06`) pass end-to-end."""
    report = run_phase4_capstone_audit(settings=Settings(environment="test"))
    assert report.day == 56
    assert report.total_gates == 6
    assert report.passed_gates == 6
    assert report.all_passed is True
    assert report.outcome_certified == "Fraud AI engine complete."
    assert all(g.passed for g in report.gates)


def test_day56_curriculum_retro_notes_present_in_capstone_report() -> None:
    """Capstone snapshot embeds From Memory (SHAP), Explain (Thresholds) & Do proofs."""
    report = run_phase4_capstone_audit(settings=Settings(environment="test"))
    notes = report.curriculum_retro_notes
    assert "log-odds" in notes["from_memory_shap"]
    assert "REVIEW" in notes["explain_lower_approval_threshold"]
    assert "P99" in notes["do_load_test_verification"]


def test_day56_markdown_report_contains_banners_badges_and_mermaid() -> None:
    """Capstone report Markdown contains NOVARIS SVG banners, shields.io badges & 6 gates."""
    report = run_phase4_capstone_audit(settings=Settings(environment="test"))
    md = render_phase4_capstone_markdown(report)
    assert "../../../assets/banner.svg" in md
    assert "../../../assets/footer.svg" in md
    assert "shields.io/badge" in md
    assert "P4-CAP-01" in md and "P4-CAP-06" in md
    assert "Fraud AI engine complete." in md


def test_day56_capstone_cli_writes_verified_json_and_markdown(tmp_path: Path) -> None:
    """Running `app.cli_phase4_capstone` writes machine-readable JSON & styled MD cleanly."""
    exit_code = capstone_cli_main(["--out-dir", str(tmp_path)])
    assert exit_code == 0

    json_file = tmp_path / "phase4_capstone_metrics.json"
    md_file = tmp_path / "phase4_capstone_report.md"
    assert json_file.exists() and md_file.exists()

    parsed = json.loads(json_file.read_text(encoding="utf-8"))
    assert parsed["all_passed"] is True
    assert parsed["passed_gates"] == 6
    assert parsed["outcome_certified"] == "Fraud AI engine complete."
