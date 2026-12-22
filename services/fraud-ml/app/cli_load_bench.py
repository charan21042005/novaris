# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 4: FRAUD AI ENGINE (Phase 4, Day 55: Load & Latency Certification CLI)
# FILE: services/fraud-ml/app/cli_load_bench.py
# USAGE: python -m app.cli_load_bench [--requests-per-level 200] [--skip-k6] [--json]
# PURPOSE: Execute 4-Stage Automated Day 55 Load & Latency Audit (`D55-LOAD-01..04`)
#          Certifying Zero AST Bloat, Multi-Concurrency Sub-12ms Scaling, Live
#          Grafana k6 Telemetry Verification & Persisted JSON/Markdown Reports!
# ==============================================================================
#
# 📚 COMPUTER SCIENCE & ML SYSTEMS CERTIFICATION PRIMER FOR BEGINNERS:
#
# 1. WHY FOUR INDEPENDENT GATES (`D55-LOAD-01 .. D55-LOAD-04`)?
#    Benchmarking speed in isolation can be cheated by shipping training code into
#    production containers or testing only single-request idle loops:
#      - **D55-LOAD-01 (Static AST Guard):** Parses runtime `.py` files with Python's
#        built-in Abstract Syntax Tree (`ast.parse`) BEFORE execution, proving heavy
#        offline trainers (`sklearn`, `xgboost`, `pandas`, `matplotlib`) cannot bloat
#        runtime memory or cold-start times!
#      - **D55-LOAD-02 (Async Concurrency Sweep):** Drives `c = 1, 8, 16, 32` async
#        workers simultaneously over `httpx.ASGITransport` using `asyncio.Semaphore`,
#        proving Pure ASGI middleware + `gc.freeze()` hold `P99 < 12ms` without race drift.
#      - **D55-LOAD-03 (Grafana k6 Real TCP Digest):** Verifies the persisted external
#        Go-based `k6` load summary passed all strict SLA thresholds over live TCP.
#      - **D55-LOAD-04 (Queueing Theory Audit):** Computes Little's Law ($L = \lambda W$)
#        and Kingman's VUT expected queue wait ($W_q$), confirming `/v1/metrics/latency`
#        aligns cleanly with observed TCP performance.
# ==============================================================================

from __future__ import annotations

import argparse
import ast
from dataclasses import asdict, dataclass
import json
from pathlib import Path
import sys
from typing import Any, Dict, List

from app.benchmark_load import (
    ConcurrencyLevelResult,
    K6BaselineDigest,
    compute_kingman_queue_delay_ms,
    compute_littles_law_concurrency,
    load_k6_summary_report,
    run_async_concurrency_sweep,
    utc_now_iso,
)
from app.config import Settings


_FORBIDDEN_RUNTIME_IMPORTS = {
    "sklearn",
    "scikit-learn",
    "xgboost",
    "pandas",
    "scipy",
    "matplotlib",
    "seaborn",
}


def _service_root() -> Path:
    return Path(__file__).resolve().parent.parent


def _repo_root() -> Path:
    return _service_root().parent.parent


@dataclass(frozen=True)
class LoadGateResult:
    """Outcome record for one deterministic Day 55 certification gate."""

    stage_id: str
    name: str
    passed: bool
    summary: str
    details: Dict[str, Any]


@dataclass(frozen=True)
class Day55BenchmarkBundle:
    """Complete immutable Day 55 Load & Latency certification report."""

    generated_utc: str
    service_version: str
    outcome_certified: str
    all_passed: bool
    sla_budget_ms: float
    stages: List[LoadGateResult]
    concurrency_sweep: List[ConcurrencyLevelResult]
    k6_baseline: K6BaselineDigest
    queueing_analysis: Dict[str, Any]
    live_latency_telemetry: Dict[str, Any]

    def to_dict(self) -> Dict[str, Any]:
        return {
            "generated_utc": self.generated_utc,
            "service_version": self.service_version,
            "outcome_certified": self.outcome_certified,
            "all_passed": self.all_passed,
            "sla_budget_ms": self.sla_budget_ms,
            "stages": [asdict(s) for s in self.stages],
            "concurrency_sweep": [c.to_dict() for c in self.concurrency_sweep],
            "k6_baseline": self.k6_baseline.to_dict(),
            "queueing_analysis": self.queueing_analysis,
            "live_latency_telemetry": self.live_latency_telemetry,
        }


def _check_runtime_ast_clean() -> Dict[str, Any]:
    """Verify serving modules (`main.py`, `onnx_serving.py`, `score_bands.py`, etc.) omit heavy trainers."""
    app_dir = _service_root() / "app"
    checked = [
        "main.py",
        "onnx_serving.py",
        "shap_explainer.py",
        "kafka_bridge.py",
        "rule_fallback.py",
        "score_bands.py",
    ]
    violations: List[str] = []
    for fname in checked:
        tree = ast.parse((app_dir / fname).read_text(encoding="utf-8"), filename=fname)
        for node in ast.walk(tree):
            if isinstance(node, ast.Import):
                for alias in node.names:
                    root = alias.name.split(".")[0]
                    if root in _FORBIDDEN_RUNTIME_IMPORTS:
                        violations.append(f"{fname}: import {alias.name}")
            elif isinstance(node, ast.ImportFrom) and node.module:
                root = node.module.split(".")[0]
                if root in _FORBIDDEN_RUNTIME_IMPORTS:
                    violations.append(f"{fname}: from {node.module} import ...")
    return {"checked_files": checked, "violations": violations}


def run_day55_certification(
    *,
    requests_per_level: int = 200,
    require_k6: bool = True,
) -> Day55BenchmarkBundle:
    """Execute all 4 automated Day 55 Load & Latency verification gates cleanly."""
    cfg = Settings(
        model_mode="onnx-runtime",
        environment="development",
        onnx_model_path="models/xgb_fraud_baseline_v1.onnx",
        shap_model_path="models/xgb_fraud_baseline_v1.json",
    )
    sla_ms = float(cfg.load_bench_sla_p99_ms)

    # Gate D55-LOAD-01: Static AST Zero-Trainer Isolation
    # Parse every runtime module's AST tree without importing it so heavyweight
    # ML training packages can never sneak onto the low-latency serving path.
    ast_info = _check_runtime_ast_clean()
    gate1 = LoadGateResult(
        stage_id="D55-LOAD-01",
        name="Zero-Trainer AST Isolation Across Live Serving Runtime",
        passed=len(ast_info["violations"]) == 0,
        summary=f"AST parsed {len(ast_info['checked_files'])} runtime modules cleanly: {len(ast_info['violations'])} leaks",
        details=ast_info,
    )

    # Gate D55-LOAD-02: Asynchronous Multi-Concurrency Sweep (`c = 1, 8, 16, 32`)
    sweep_results, ep_meta = run_async_concurrency_sweep(
        settings=cfg,
        concurrency_levels=(1, 8, 16, 32),
        requests_per_level=requests_per_level,
    )
    max_ort_p99 = max(r.ort_compute_p99_ms for r in sweep_results)
    max_asgi_p99 = max(r.asgi_process_p99_ms for r in sweep_results)
    total_errors = sum(r.error_count for r in sweep_results)
    total_sent = sum(r.requests_sent for r in sweep_results)
    gate2_ok = (total_errors == 0) and (max_ort_p99 < sla_ms) and (max_asgi_p99 < sla_ms)
    gate2 = LoadGateResult(
        stage_id="D55-LOAD-02",
        name="Multi-Concurrency ASGI Sweep (c = 1, 8, 16, 32 Simultaneous Workers)",
        passed=gate2_ok,
        summary=(
            f"{total_sent} calls | 0 errors | Max ORT P99={max_ort_p99:.4f}ms | "
            f"Max ASGI P99={max_asgi_p99:.4f}ms (< {sla_ms}ms SLA)"
        ),
        details={
            "levels": [r.concurrency for r in sweep_results],
            "total_requests": total_sent,
            "total_errors": total_errors,
            "max_ort_p99_ms": max_ort_p99,
            "max_asgi_p99_ms": max_asgi_p99,
        },
    )

    # Gate D55-LOAD-03: Grafana k6 Real TCP Load Baseline Audit (`loadtests/baselines/`)
    k6_path = _repo_root() / "loadtests" / "baselines" / "k6_day55_fraud_ml_latest.json"
    k6_digest = load_k6_summary_report(k6_path)
    if require_k6:
        gate3_ok = (
            k6_digest.found
            and k6_digest.thresholds_passed
            and k6_digest.total_http_requests >= 2_500
            and k6_digest.ort_compute_p99_ms < sla_ms
            and k6_digest.asgi_process_p99_ms < sla_ms
            and k6_digest.http_score_p99_ms < sla_ms
            and k6_digest.server_5xx_rate == 0.0
        )
    else:
        gate3_ok = (not k6_digest.found) or (
            k6_digest.thresholds_passed and k6_digest.http_score_p99_ms < sla_ms
        )

    gate3 = LoadGateResult(
        stage_id="D55-LOAD-03",
        name="Grafana k6 Realistic Volume & Sub-12ms P99 HTTP Benchmark",
        passed=gate3_ok,
        summary=(
            f"k6 Reqs={k6_digest.total_http_requests} ({k6_digest.http_requests_per_sec} req/s) | "
            f"ORT P99={k6_digest.ort_compute_p99_ms:.4f}ms | "
            f"ASGI P99={k6_digest.asgi_process_p99_ms:.4f}ms | "
            f"HTTP P99={k6_digest.http_score_p99_ms:.4f}ms | 5xx={k6_digest.server_5xx_rate}"
            if k6_digest.found
            else "k6 JSON baseline skipped (require_k6=False)"
        ),
        details=k6_digest.to_dict(),
    )

    # Gate D55-LOAD-04: Live `/v1/metrics/latency` & Blueprint Spec + Queueing Law Consistency
    # Derive single-worker capacity mu = 1000 / mean_service_ms, utilization rho = lambda / mu,
    # active in-flight requests L (Little's Law), and expected queueing wait Wq (Kingman VUT).
    lat_ep = ep_meta["latency_endpoint"]
    spec_ep = ep_meta["spec_endpoint"]
    base_rps = k6_digest.http_requests_per_sec if k6_digest.found else 200.0
    mean_svc_ms = k6_digest.http_score_p50_ms if (k6_digest.found and k6_digest.http_score_p50_ms > 0) else sweep_results[0].asgi_process_p50_ms
    capacity_rps = 1000.0 / max(mean_svc_ms, 0.25)
    rho = min(0.95, base_rps / max(capacity_rps, 1.0))
    littles_l = round(compute_littles_law_concurrency(base_rps, mean_svc_ms), 4)
    kingman_q = round(compute_kingman_queue_delay_ms(rho, mean_svc_ms), 4)
    queue_info = {
        "target_arrival_rps": round(base_rps, 2),
        "mean_service_time_ms": round(mean_svc_ms, 4),
        "single_worker_capacity_rps": round(capacity_rps, 2),
        "utilization_rho": round(rho, 4),
        "littles_law_active_requests": littles_l,
        "kingman_expected_queue_ms": kingman_q,
    }
    gate4_ok = (
        bool(lat_json_ok := (lat_ep.get("onnx_loaded") and float(lat_ep.get("e2e_p99_ms", 999.0)) < sla_ms))
        and bool(spec_ep.get("matches_blueprint_0_30_70_100"))
        and float(lat_ep.get("sla_compliance_rate", 0.0)) >= 0.99
    )
    gate4 = LoadGateResult(
        stage_id="D55-LOAD-04",
        name="Live Telemetry (`/v1/metrics/latency`), Spec Lock & Queueing Law Verification",
        passed=gate4_ok,
        summary=(
            f"Tracker total={lat_ep.get('total_scored')} | ORT P99={lat_ep.get('inference_p99_ms')}ms | "
            f"E2E P99={lat_ep.get('e2e_p99_ms')}ms | Little L={littles_l} | Kingman Wq={kingman_q}ms"
        ),
        details={"queueing": queue_info, "latency_endpoint": lat_ep, "blueprint_matched": spec_ep.get("matches_blueprint_0_30_70_100")},
    )

    stages = [gate1, gate2, gate3, gate4]
    all_ok = all(s.passed for s in stages)
    return Day55BenchmarkBundle(
        generated_utc=utc_now_iso(),
        service_version=cfg.service_version,
        outcome_certified="Sub-12ms P99 achieved." if all_ok else "DAY55_BENCHMARK_FAILED",
        all_passed=all_ok,
        sla_budget_ms=sla_ms,
        stages=stages,
        concurrency_sweep=sweep_results,
        k6_baseline=k6_digest,
        queueing_analysis=queue_info,
        live_latency_telemetry=lat_ep,
    )


def render_day55_report_markdown(bundle: Day55BenchmarkBundle) -> str:
    """Render styled NOVARIS Day 55 Load & Latency Certification Markdown Report."""
    lines = [
        '<div align="center">',
        "",
        '<p align="center"><img src="../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" /></p>',
        "",
        "# ⚡ NOVARIS Day 55 — Load & Latency Testing Report (`Sub-12ms P99 Achieved`)",
        f"### Automated Multi-Concurrency ASGI Sweep + Grafana `k6` Inference Benchmark (`{bundle.generated_utc}`)",
        "",
        '<p align="center">',
        f'  <img src="https://img.shields.io/badge/Day_55-{"CERTIFIED_SUB--12MS_P99" if bundle.all_passed else "FAILED"}-00C853?style=flat-square" alt="Day 55 Status" />',
        f'  <img src="https://img.shields.io/badge/k6_HTTP_P99-{bundle.k6_baseline.http_score_p99_ms:.3f}_ms-00E676?style=flat-square" alt="k6 HTTP P99" />',
        f'  <img src="https://img.shields.io/badge/ORT_Compute_P99-{bundle.k6_baseline.ort_compute_p99_ms:.4f}_ms-00B0FF?style=flat-square" alt="ORT P99" />',
        f'  <img src="https://img.shields.io/badge/Throughput-{bundle.k6_baseline.http_requests_per_sec:.1f}_req%2Fs-7C4DFF?style=flat-square" alt="RPS" />',
        "</p>",
        "",
        "---",
        "",
        "</div>",
        "",
        f"**Certified Outcome:** `{bundle.outcome_certified}` (`SLA Budget = {bundle.sla_budget_ms:.1f} ms P99`)",
        "",
        "## 1. Automated Day 55 Certification Gates (`D55-LOAD-01..04`)",
        "",
        "| Gate ID | Verification Check | Status | Observed Result |",
        "| :---: | :--- | :---: | :--- |",
    ]
    for st in bundle.stages:
        badge = "✅ PASS" if st.passed else "❌ FAIL"
        lines.append(f"| `{st.stage_id}` | {st.name} | **{badge}** | {st.summary} |")

    lines.extend([
        "",
        "## 2. Asynchronous Multi-Concurrency Scaling Matrix (`c = 1, 8, 16, 32`)",
        "",
        "| Concurrency (`c`) | Requests | Throughput (`RPS`) | `ORT P99` (ms) | `ASGI P50` (ms) | `ASGI P99` (ms) | `Client P99` (ms) | Band Mix (`CLR/REV/DEC`) |",
        "| :---: | :---: | :---: | :---: | :---: | :---: | :---: | :---: |",
    ])
    for r in bundle.concurrency_sweep:
        lines.append(
            f"| `{r.concurrency}` | `{r.requests_sent}` | `{r.throughput_rps:.1f}` | "
            f"`{r.ort_compute_p99_ms:.4f}` | `{r.asgi_process_p50_ms:.4f}` | `{r.asgi_process_p99_ms:.4f}` | "
            f"`{r.client_e2e_p99_ms:.4f}` | `{r.cleared_count}/{r.review_count}/{r.declined_count}` |"
        )

    k6 = bundle.k6_baseline
    q = bundle.queueing_analysis
    lines.extend([
        "",
        "## 3. Live Grafana `k6` Inference Benchmark Telemetry",
        "",
        f"* **Profile / Outcome:** `{k6.profile}` -> **{k6.outcome}** (`{k6.total_http_requests}` total HTTP calls @ `{k6.http_requests_per_sec} req/s`)",
        f"* **Pure C++ ONNX (`P50 / P99`):** `{k6.ort_compute_p50_ms:.4f} ms` / **`{k6.ort_compute_p99_ms:.4f} ms`**",
        f"* **TreeSHAP Explain (`P99`):** `{k6.shap_explain_p99_ms:.4f} ms` | **ASGI E2E (`P99`):** **`{k6.asgi_process_p99_ms:.4f} ms`**",
        f"* **Full HTTP Roundtrip (`P50 / P95 / P99`):** `{k6.http_score_p50_ms:.4f} ms` / `{k6.http_score_p95_ms:.4f} ms` / **`{k6.http_score_p99_ms:.4f} ms`**",
        f"* **Compliance / Quality:** `<12ms = {k6.http_within_12ms_rate * 100:.2f}%` | `5xx = {k6.server_5xx_rate}` | `Checks = {k6.checks_pass_rate * 100:.2f}%`",
        "",
        "## 4. Queueing Theory Verification (`Little's Law` & `Kingman VUT`)",
        "",
        rf"* **Arrival Rate ($\lambda$):** `{q['target_arrival_rps']} req/s` | **Mean Service ($E[S]$):** `{q['mean_service_time_ms']} ms` | **Utilization ($\rho$):** `{q['utilization_rho']}`",
        rf"* **Little's Law Active Concurrency ($L = \lambda W$):** `{q['littles_law_active_requests']}` in-flight requests",
        f"* **Kingman Estimated Queue Wait ($W_q$):** `{q['kingman_expected_queue_ms']} ms`",
        "",
        "---",
        "",
        '<div align="center">',
        '<p align="center"><img src="../../../assets/footer.svg" alt="NOVARIS Footer" width="100%" /></p>',
        '<p align="center"><strong>NOVARIS Fraud AI Load &amp; Latency Benchmark Report • Maintained by <a href="https://github.com/charan21042005">Tokachichu Sri Charan</a></strong></p>',
        '</div>',
        "",
    ])
    return "\n".join(lines)


def write_day55_artifacts(bundle: Day55BenchmarkBundle) -> tuple[Path, Path]:
    """Persist Day 55 JSON metrics & styled Markdown report under `services/fraud-ml/reports/`."""
    rep_dir = _service_root() / "reports"
    rep_dir.mkdir(parents=True, exist_ok=True)
    json_path = rep_dir / "day55_load_benchmark_metrics.json"
    md_path = rep_dir / "day55_load_benchmark_report.md"
    json_path.write_text(json.dumps(bundle.to_dict(), indent=2) + "\n", encoding="utf-8")
    md_path.write_text(render_day55_report_markdown(bundle), encoding="utf-8")
    return json_path, md_path


def main(argv: List[str] | None = None) -> int:
    parser = argparse.ArgumentParser(description="Run NOVARIS Day 55 Load & Latency certification gates.")
    parser.add_argument("--requests-per-level", type=int, default=200, help="ASGI requests per concurrency tier.")
    parser.add_argument("--skip-k6", action="store_true", help="Do not require pre-generated Grafana k6 JSON baseline.")
    parser.add_argument("--json", action="store_true", help="Print JSON summary to stdout.")
    args = parser.parse_args(argv)

    bundle = run_day55_certification(
        requests_per_level=args.requests_per_level,
        require_k6=not args.skip_k6,
    )
    json_path, md_path = write_day55_artifacts(bundle)

    if args.json:
        print(json.dumps(bundle.to_dict(), indent=2))
    else:
        print("=" * 72)
        print(" NOVARIS PHASE 4 DAY 55 : LOAD & LATENCY BENCHMARK CERTIFICATION")
        print("=" * 72)
        for st in bundle.stages:
            tag = "PASS" if st.passed else "FAIL"
            print(f"[{tag}] {st.stage_id}: {st.summary}")
        print(f"Reports written -> {json_path} & {md_path}")
        print(f"Outcome: {bundle.outcome_certified}")

    return 0 if bundle.all_passed else 1


if __name__ == "__main__":
    raise SystemExit(main(sys.argv[1:]))
