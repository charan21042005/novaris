# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 4: FRAUD AI ENGINE (Phase 4, Day 49: Week 7 Buffer, Review & Audit)
# FILE: services/fraud-ml/app/cli_week7_audit.py
# PURPOSE: CLI Certifier Executing All 6 Week 7 Stages (`W7-AUD-01..06`) & Exporting
#          `day49_week7_audit_metrics.json` + `day49_week7_audit_report.md`
# ==============================================================================
#
# 📚 HOW THIS CLI WORKS (EXPLAINED FOR BEGINNERS):
#   Instead of testing Days 43–48 one command at a time and hoping nothing drifted,
#   `cli_week7_audit.py` ties every Week 7 invariant into one reproducible CLI:
#     - Stage 1 (W7-AUD-01, Day 43): AST-scans `main.py` & `onnx_serving.py` for
#       leaked training deps (`xgboost`, `pandas`, `sklearn`) + verifies `/ready`.
#     - Stage 2 (W7-AUD-02, Day 44): Confirms `< 1%` fraud skew & Accuracy Paradox.
#     - Stage 3 (W7-AUD-03, Day 45): Confirms `schema_sha256` & `0.0` batch=row skew.
#     - Stage 4 (W7-AUD-04, Day 46): Reloads `xgb_fraud_baseline_v1.json` holdout.
#     - Stage 5 (W7-AUD-05, Day 47/49): Re-runs ONNX vs XGBoost (`0.50/0.70/0.90`).
#     - Stage 6 (W7-AUD-06, Day 48): Proves HTTP `/v1/score` == offline `.onnx` SLA.
#
# 🚀 HOW TO RUN (FROM `services/fraud-ml/`):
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
    # Stepping up two parents (`app/cli_week7_audit.py` -> `app/` -> `fraud-ml/`) ensures
    # default model and report paths resolve identically from CI scripts or IDE terminals.
    return Path(__file__).resolve().parent.parent


def build_arg_parser() -> argparse.ArgumentParser:
    """Construct clean CLI flag parser matching Days 44–48 Fraud AI runner style."""
    parser = argparse.ArgumentParser(
        prog="python -m app.cli_week7_audit",
        description="Run NOVARIS Day 49 Week 7 Stability & ONNX Re-Run Certification Audit.",
    )
    # Optional CSV override lets tests or air-gapped CI pass custom fraud datasets cleanly.
    parser.add_argument(
        "--csv",
        type=str,
        default=None,
        help="Optional explicit path to creditcard.csv (auto-detects data/creditcard.csv cleanly).",
    )
    # `--out-dir` redirects JSON/Markdown reports into staging folders (`tmp/`) safely.
    parser.add_argument(
        "--out-dir",
        type=str,
        default=None,
        help="Output folder for JSON + Markdown reports (defaults to services/fraud-ml/reports).",
    )
    # Burst request count lets operators scale W7-AUD-06 ASGI percentile profiling dynamically.
    parser.add_argument(
        "--requests",
        type=int,
        default=150,
        help="Sequential FastAPI scoring burst count for W7-AUD-06 stability verification.",
    )
    # `--json` emits raw structured telemetry cleanly for automated jq/PowerShell parsing.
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
    # Stamp cryptographic schema & binary prefixes so human logs tie straight to `ADR-0017`.
    print(f" Dataset        : {report.dataset_source}")
    print(f" Feature Schema : {report.feature_store_version} ({report.schema_sha256[:16]}...)")
    print(f" ONNX SHA-256   : {report.onnx_model_sha256[:16]}...")
    print("------------------------------------------------------------------------")
    # Print each stage's PASS/FAIL verdict and concise quantitative summary line.
    for st in report.stages:
        badge = "PASS" if st.passed else "FAIL"
        print(f" [{badge}] {st.stage_id} (Day {st.day_ref}): {st.name}")
        print(f"        -> {st.summary}")
    print("------------------------------------------------------------------------")
    print(f" JSON Report    : {json_path}")
    print(f" Markdown Report: {md_path}")
    # Emit the exact curriculum outcome phrase required on Day 49 ("Model + serving path stable").
    if report.all_passed:
        print(f" STATUS: DAY_49_WEEK7_AUDIT_VERIFIED ({report.outcome_certified})")
    else:
        print(f" STATUS: DAY_49_WEEK7_AUDIT_FAILED ({report.passed_stages}/{report.total_stages} passed)")
    print("========================================================================")


def main(argv: Optional[List[str]] = None) -> int:
    """CLI entrypoint returning `0` on `6/6` passed audit stages, else `1`."""
    # Parse flags explicitly from `argv` (making pytest invocations deterministic & isolated).
    args = build_arg_parser().parse_args(argv)
    service_root = _service_root()
    out_dir = Path(args.out_dir).resolve() if args.out_dir else (service_root / "reports")

    # Clamp burst size >= 10 so percentile estimators (`P50/P99`) always receive valid samples.
    report = run_week7_audit(
        service_root=service_root,
        csv_path=args.csv,
        benchmark_requests=max(10, int(args.requests)),
    )
    # Write both JSON metrics and styled Markdown report atomically before returning status code.
    json_path, md_path = write_week7_audit_artifacts(report, out_dir)

    if args.json:
        print(json.dumps(report.to_dict(), indent=2))
    else:
        _print_console_scorecard(report, json_path, md_path)

    # Non-zero exit (`1`) blocks CI pipelines immediately if even 1 of the 6 stages regressed!
    return 0 if report.all_passed else 1


if __name__ == "__main__":
    sys.exit(main())
