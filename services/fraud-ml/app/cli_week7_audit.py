# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 4: FRAUD AI ENGINE (Phase 4, Day 49: Week 7 Buffer, Review & Audit)
# FILE: services/fraud-ml/app/cli_week7_audit.py
# PURPOSE: CLI Certifier Executing All 6 Week 7 Stages (`W7-AUD-01..06`) & Exporting
#          `day49_week7_audit_metrics.json` + `day49_week7_audit_report.md`
# ==============================================================================
#
# 📚 HOW TO RUN (FROM `services/fraud-ml/`):
#   .\.venv\Scripts\python.exe -m app.cli_week7_audit
#   .\.venv\Scripts\python.exe -m app.cli_week7_audit --json
#   .\.venv\Scripts\python.exe -m app.cli_week7_audit --out-dir .\tmp\day49_audit
# ==============================================================================

from __future__ import annotations

import argparse
import json
from pathlib import Path
import sys
from typing import List, Optional

from app.week7_audit import (
    Week7AuditReport,
    run_week7_audit,
    write_week7_audit_artifacts,
)


def _service_root() -> Path:
    """Resolve `services/fraud-ml/` root cleanly regardless of current working directory."""
    return Path(__file__).resolve().parent.parent


def build_arg_parser() -> argparse.ArgumentParser:
    """Construct clean CLI flag parser matching Days 44–48 Fraud AI runner style."""
    parser = argparse.ArgumentParser(
        prog="python -m app.cli_week7_audit",
        description="Run NOVARIS Day 49 Week 7 Stability & ONNX Re-Run Certification Audit.",
    )
    parser.add_argument(
        "--csv",
        type=str,
        default=None,
        help="Optional explicit path to creditcard.csv (auto-detects data/creditcard.csv cleanly).",
    )
    parser.add_argument(
        "--out-dir",
        type=str,
        default=None,
        help="Output folder for JSON + Markdown reports (defaults to services/fraud-ml/reports).",
    )
    parser.add_argument(
        "--requests",
        type=int,
        default=150,
        help="Sequential FastAPI scoring burst count for W7-AUD-06 stability verification.",
    )
    parser.add_argument(
        "--json",
        action="store_true",
        help="Print full machine-readable JSON audit payload to stdout instead of console table.",
    )
    return parser


def _print_console_scorecard(report: Week7AuditReport, json_path: Path, md_path: Path) -> None:
    """Render readable Week 7 audit summary cleanly onto developer terminal."""
    print("========================================================================")
    print(" NOVARIS Phase 4 - Day 49 Week 7 Stability & Spaced Recall Scorecard")
    print("========================================================================")
    print(f" Dataset        : {report.dataset_source}")
    print(f" Feature Schema : {report.feature_store_version} ({report.schema_sha256[:16]}...)")
    print(f" ONNX SHA-256   : {report.onnx_model_sha256[:16]}...")
    print("------------------------------------------------------------------------")
    for st in report.stages:
        badge = "PASS" if st.passed else "FAIL"
        print(f" [{badge}] {st.stage_id} (Day {st.day_ref}): {st.name}")
        print(f"        -> {st.summary}")
    print("------------------------------------------------------------------------")
    print(f" JSON Report    : {json_path}")
    print(f" Markdown Report: {md_path}")
    if report.all_passed:
        print(f" STATUS: DAY_49_WEEK7_AUDIT_VERIFIED ({report.outcome_certified})")
    else:
        print(f" STATUS: DAY_49_WEEK7_AUDIT_FAILED ({report.passed_stages}/{report.total_stages} passed)")
    print("========================================================================")


def main(argv: Optional[List[str]] = None) -> int:
    """CLI entrypoint returning `0` on `6/6` passed audit stages, else `1`."""
    args = build_arg_parser().parse_args(argv)
    service_root = _service_root()
    out_dir = Path(args.out_dir).resolve() if args.out_dir else (service_root / "reports")

    report = run_week7_audit(
        service_root=service_root,
        csv_path=args.csv,
        benchmark_requests=max(10, int(args.requests)),
    )
    json_path, md_path = write_week7_audit_artifacts(report, out_dir)

    if args.json:
        print(json.dumps(report.to_dict(), indent=2))
    else:
        _print_console_scorecard(report, json_path, md_path)

    return 0 if report.all_passed else 1


if __name__ == "__main__":
    sys.exit(main())
