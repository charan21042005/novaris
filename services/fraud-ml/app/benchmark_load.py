# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 4: FRAUD AI ENGINE (Phase 4, Day 55: Load & Latency Benchmarking Engine)
# FILE: services/fraud-ml/app/benchmark_load.py
# PURPOSE: Asynchronous Multi-Concurrency ASGI Sweep, Queueing-Theory Calculator
#          (`Little's Law` & `Kingman VUT`), & Grafana `k6` Baseline Analyzer Proving
#          NOVARIS Holds Strictly `< 12ms` P99 Inference Under Realistic Load!
# ==============================================================================
#
# 📚 COMPUTER SCIENCE & PERFORMANCE QUEUEING PRIMER FOR BEGINNERS:
#
# 1. WHY AVERAGE LATENCY HIDES PRODUCTION FAILURES (`The Tail Latency Trap`):
#    Suppose 99 payment checks finish in `1.5 ms`, and 1 check hits a Stop-The-World
#    Garbage Collector or socket stall taking `180 ms`. The **average** looks great
#    (`3.28 ms`!), yet **1 in every 100 paying customers waits 180 ms** — triggering
#    Go CircuitBreaker timeouts (`Day 53`) at peak holiday sales! That is why
#    payment gateways certify strict **P99 (`99th percentile < 12.0 ms`)** SLAs!
#
# 2. LITTLE'S LAW ($L = \lambda \cdot W$) & KINGMAN'S VUT APPROXIMATION:
#    - **Little's Law:** Average active concurrent requests $L$ equals arrival rate
#      $\lambda$ (`req/sec`) times mean sojourn time $W$ (`seconds`):
#        Example: at $\lambda = 205\text{ req/s}$ & $W = 0.00193\text{s}$ (`1.93 ms`),
#        only $L \approx 0.40$ requests occupy the engine at once!
#    - **Kingman's Equation ($G/G/1$):** When utilization $\rho = \lambda / \mu \to 1$:
#        $$W_q \approx \left(\frac{\rho}{1 - \rho}\right) \cdot \left(\frac{C_a^2 + C_s^2}{2}\right) \cdot E[S]$$
#      As $\rho$ climbs from `0.50 -> 0.95`, queueing delay explodes `19x`!
#      Removing `BaseHTTPMiddleware`, freezing `Gen-2` GC objects (`gc.freeze()`),
#      using Rust `.model_dump_json()`, & selecting `SelectorEventLoop` keep service
#      time $E[S]$ around `~0.9–1.9 ms`, maintaining comfortable headroom!
#
# 3. ISOLATION ARCHITECTURE:
#    Just like `threshold_tuning.py` (Day 54), `benchmark_load.py` lives cleanly
#    outside the live HTTP router (`main.py`), preserving zero AST bloat (`D54-CAL-01`)!
# ==============================================================================

from __future__ import annotations

import asyncio
from dataclasses import asdict, dataclass
from datetime import datetime, timezone
import json
import math
from pathlib import Path
import time
from typing import Any, Dict, List, Optional, Sequence, Tuple

import httpx
import numpy as np

from app.config import Settings
from app.main import create_app


# ==============================================================================
# 1. IMMUTABLE DATA CONTRACTS FOR DAY 55 BENCHMARK REPORTS
# ==============================================================================


@dataclass(frozen=True)
class LatencyPercentileSummary:
    """Exact distributional summary over sorted millisecond samples."""

    count: int
    mean_ms: float
    std_ms: float
    min_ms: float
    p50_ms: float
    p90_ms: float
    p95_ms: float
    p99_ms: float
    max_ms: float
    cv_squared: float  # Squared Coefficient of Variation (Var / Mean^2) for Kingman's VUT

    def to_dict(self) -> Dict[str, Any]:
        return asdict(self)


@dataclass(frozen=True)
class ConcurrencyLevelResult:
    """Measured throughput, latency percentiles & band fidelity at `c` concurrent workers."""

    concurrency: int
    requests_sent: int
    success_200_count: int
    error_count: int
    wall_duration_s: float
    throughput_rps: float
    ort_compute_p50_ms: float
    ort_compute_p99_ms: float
    asgi_process_p50_ms: float
    asgi_process_p99_ms: float
    client_e2e_p50_ms: float
    client_e2e_p95_ms: float
    client_e2e_p99_ms: float
    within_12ms_sla_rate: float
    cleared_count: int
    review_count: int
    declined_count: int

    def to_dict(self) -> Dict[str, Any]:
        return asdict(self)


@dataclass(frozen=True)
class K6BaselineDigest:
    """Parsed empirical scorecard emitted by Grafana `k6_fraud_scoring_benchmark.js`."""

    found: bool
    source_path: str
    profile: str
    captured_at_utc: str
    outcome: str
    total_http_requests: int
    http_requests_per_sec: float
    band_cleared_total: int
    band_review_total: int
    band_declined_total: int
    ort_compute_p50_ms: float
    ort_compute_p99_ms: float
    shap_explain_p99_ms: float
    asgi_process_p99_ms: float
    http_score_p50_ms: float
    http_score_p95_ms: float
    http_score_p99_ms: float
    threshold_eval_p99_ms: float
    http_within_12ms_rate: float
    server_5xx_rate: float
    checks_pass_rate: float
    thresholds_passed: bool

    def to_dict(self) -> Dict[str, Any]:
        return asdict(self)


# ==============================================================================
# 2. PURE QUEUEING-THEORY & TAIL-PERCENTILE STATISTICAL KERNELS
# ==============================================================================


def compute_latency_percentiles(samples_ms: Sequence[float]) -> LatencyPercentileSummary:
    """Compute exact P50/P90/P95/P99 & squared variation CV^2 cleanly from ms samples."""
    if not samples_ms:
        return LatencyPercentileSummary(
            count=0,
            mean_ms=0.0,
            std_ms=0.0,
            min_ms=0.0,
            p50_ms=0.0,
            p90_ms=0.0,
            p95_ms=0.0,
            p99_ms=0.0,
            max_ms=0.0,
            cv_squared=0.0,
        )

    arr = np.asarray(samples_ms, dtype=np.float64)
    mean_v = float(np.mean(arr))
    std_v = float(np.std(arr))
    cv_sq = (std_v / max(mean_v, 1e-9)) ** 2
    return LatencyPercentileSummary(
        count=int(arr.size),
        mean_ms=round(mean_v, 4),
        std_ms=round(std_v, 4),
        min_ms=round(float(np.min(arr)), 4),
        p50_ms=round(float(np.percentile(arr, 50)), 4),
        p90_ms=round(float(np.percentile(arr, 90)), 4),
        p95_ms=round(float(np.percentile(arr, 95)), 4),
        p99_ms=round(float(np.percentile(arr, 99)), 4),
        max_ms=round(float(np.max(arr)), 4),
        cv_squared=round(float(cv_sq), 4),
    )


def compute_littles_law_concurrency(arrival_rps: float, mean_latency_ms: float) -> float:
    """Compute expected in-flight concurrent requests L = lambda * W via Little's Law."""
    if arrival_rps < 0.0 or mean_latency_ms < 0.0:
        raise ValueError("arrival_rps and mean_latency_ms must be non-negative")
    return float(arrival_rps) * (float(mean_latency_ms) / 1000.0)


def compute_kingman_queue_delay_ms(
    utilization_rho: float,
    mean_service_ms: float,
    *,
    cv_arrival_sq: float = 1.0,
    cv_service_sq: float = 0.5,
) -> float:
    """Evaluate Kingman's VUT G/G/1 expected queue wait (ms) for utilization rho in [0, 1)."""
    if not (0.0 <= utilization_rho < 1.0):
        raise ValueError(f"utilization_rho must satisfy 0 <= rho < 1 (got {utilization_rho})")
    if mean_service_ms < 0.0:
        raise ValueError("mean_service_ms must be non-negative")
    # V * U * T product: variability factor * utilization growth * mean service time
    variability = 0.5 * (float(cv_arrival_sq) + float(cv_service_sq))
    utilization_term = utilization_rho / (1.0 - utilization_rho)
    return float(variability * utilization_term * mean_service_ms)


# ==============================================================================
# 3. REALISTIC TRAFFIC GENERATOR & ASYNC MULTI-CONCURRENCY BENCHMARK SWEEP
# ==============================================================================


_ZERO_VECTOR_37: List[float] = [0.0] * 37


def build_realistic_transaction_payload(index: int, *, tag: str = "d55") -> Dict[str, Any]:
    """Generate weighted payment payloads spanning CLEARED, REVIEW, DECLINED & 37D exact parity.

    Traffic weights mirror production NOVARIS scoring proportions cleanly:
      - 70% Everyday trusted consumer payments (`CLEARED`, `0–30`)
      - 15% Medium-dollar velocity stress (`REVIEW`, `30–70` -> `~60.63%`)
      - 10% High-velocity untrusted attack burst (`DECLINED`, `70–100` -> `~98.29%`)
      -  5% Pre-computed exact 37-element Kaggle tensor (`exact-vector-37d`)
    """
    slot = index % 20
    acct = f"c0000000-0000-0000-d551-{(index % 50) + 1:012d}"
    tx_id = f"tx-{tag}-{index:06d}"

    if slot == 19:
        return {
            "transaction_id": tx_id,
            "account_id": acct,
            "amount_cents": 12_500,
            "velocity_5m": 1,
            "velocity_1h": 2,
            "device_trust": "trusted",
            "features": _ZERO_VECTOR_37,
        }
    if slot >= 17:
        return {
            "transaction_id": tx_id,
            "account_id": acct,
            "amount_cents": 1_250_000,
            "velocity_5m": 26,
            "velocity_1h": 45,
            "device_trust": "untrusted",
        }
    if slot >= 14:
        return {
            "transaction_id": tx_id,
            "account_id": acct,
            "amount_cents": 600_000,
            "velocity_5m": 5,
            "velocity_1h": 12,
            "device_trust": "trusted",
        }
    return {
        "transaction_id": tx_id,
        "account_id": acct,
        "amount_cents": 1_500 + (index % 40) * 125,
        "velocity_5m": 1,
        "velocity_1h": 3,
        "device_trust": "trusted",
    }


async def _run_single_concurrency_level_async(
    app: Any,
    *,
    concurrency: int,
    requests_count: int,
    sla_budget_ms: float = 12.0,
) -> ConcurrencyLevelResult:
    """Drive `requests_count` asynchronous HTTP `POST /v1/score` calls across `concurrency` workers."""
    ort_samples: List[float] = []
    asgi_samples: List[float] = []
    e2e_samples: List[float] = []
    status_200 = 0
    errors = 0
    cleared = 0
    review = 0
    declined = 0

    sem = asyncio.Semaphore(max(1, int(concurrency)))
    transport = httpx.ASGITransport(app=app)
    async with httpx.AsyncClient(transport=transport, base_url="http://novaris-day55-asgi") as client:
        # Collect prior test residue and warm up handler, Feast caches & memory pools cleanly
        import gc
        gc.collect()
        for w in range(15):
            await client.post("/v1/score", json=build_realistic_transaction_payload(w, tag="warm"))

        async def _worker(idx: int) -> None:
            nonlocal status_200, errors, cleared, review, declined
            payload = build_realistic_transaction_payload(idx, tag=f"c{concurrency}")
            async with sem:
                t0 = time.perf_counter_ns()
                resp = await client.post("/v1/score", json=payload)
                dt_ms = (time.perf_counter_ns() - t0) / 1_000_000.0
                e2e_samples.append(dt_ms)

                if resp.status_code == 200:
                    status_200 += 1
                    ort_hdr = resp.headers.get("x-inference-time-ms")
                    if ort_hdr is not None:
                        ort_samples.append(float(ort_hdr))
                    proc_hdr = resp.headers.get("x-process-time-ms")
                    if proc_hdr is not None:
                        asgi_samples.append(float(proc_hdr))
                    dec = resp.json().get("decision")
                    if dec == "CLEARED":
                        cleared += 1
                    elif dec == "REVIEW":
                        review += 1
                    elif dec == "DECLINED":
                        declined += 1
                else:
                    errors += 1

        wall_t0 = time.perf_counter()
        await asyncio.gather(*[_worker(i) for i in range(requests_count)])
        wall_s = max(time.perf_counter() - wall_t0, 1e-6)

    ort_stats = compute_latency_percentiles(ort_samples)
    asgi_stats = compute_latency_percentiles(asgi_samples)
    e2e_stats = compute_latency_percentiles(e2e_samples)
    within = sum(1 for x in asgi_samples if x <= sla_budget_ms)
    within_rate = float(within) / float(max(len(asgi_samples), 1))

    return ConcurrencyLevelResult(
        concurrency=int(concurrency),
        requests_sent=int(requests_count),
        success_200_count=int(status_200),
        error_count=int(errors),
        wall_duration_s=round(wall_s, 4),
        throughput_rps=round(float(requests_count) / wall_s, 2),
        ort_compute_p50_ms=ort_stats.p50_ms,
        ort_compute_p99_ms=ort_stats.p99_ms,
        asgi_process_p50_ms=asgi_stats.p50_ms,
        asgi_process_p99_ms=asgi_stats.p99_ms,
        client_e2e_p50_ms=e2e_stats.p50_ms,
        client_e2e_p95_ms=e2e_stats.p95_ms,
        client_e2e_p99_ms=e2e_stats.p99_ms,
        within_12ms_sla_rate=round(within_rate, 6),
        cleared_count=int(cleared),
        review_count=int(review),
        declined_count=int(declined),
    )


def run_async_concurrency_sweep(
    *,
    settings: Optional[Settings] = None,
    concurrency_levels: Sequence[int] = (1, 8, 16, 32),
    requests_per_level: int = 160,
) -> Tuple[List[ConcurrencyLevelResult], Dict[str, Any]]:
    """Boot FastAPI lifespan ONCE cleanly and sweep concurrent async load across worker tiers."""
    cfg = settings or Settings(
        model_mode="onnx-runtime",
        environment="development",
        onnx_model_path="models/xgb_fraud_baseline_v1.onnx",
        shap_model_path="models/xgb_fraud_baseline_v1.json",
    )
    app = create_app(cfg)

    async def _driver() -> Tuple[List[ConcurrencyLevelResult], Dict[str, Any]]:
        results: List[ConcurrencyLevelResult] = []
        async with app.router.lifespan_context(app):
            for level in concurrency_levels:
                res = await _run_single_concurrency_level_async(
                    app,
                    concurrency=int(level),
                    requests_count=int(requests_per_level),
                    sla_budget_ms=cfg.load_bench_sla_p99_ms,
                )
                results.append(res)

            # Query live bounded tracker right after completing the full multi-level sweep:
            transport = httpx.ASGITransport(app=app)
            async with httpx.AsyncClient(transport=transport, base_url="http://novaris-day55-asgi") as c:
                lat_json = (await c.get("/v1/metrics/latency")).json()
                spec_json = (await c.get("/v1/thresholds/spec")).json()
        return results, {"latency_endpoint": lat_json, "spec_endpoint": spec_json}

    return asyncio.run(_driver())


def load_k6_summary_report(k6_json_path: Path) -> K6BaselineDigest:
    """Parse Grafana k6 `handleSummary()` JSON output into a strongly typed Day 55 digest."""
    resolved = k6_json_path.resolve()
    if not resolved.exists():
        return K6BaselineDigest(
            found=False,
            source_path=str(resolved),
            profile="missing",
            captured_at_utc="",
            outcome="NOT_FOUND",
            total_http_requests=0,
            http_requests_per_sec=0.0,
            band_cleared_total=0,
            band_review_total=0,
            band_declined_total=0,
            ort_compute_p50_ms=0.0,
            ort_compute_p99_ms=0.0,
            shap_explain_p99_ms=0.0,
            asgi_process_p99_ms=0.0,
            http_score_p50_ms=0.0,
            http_score_p95_ms=0.0,
            http_score_p99_ms=0.0,
            threshold_eval_p99_ms=0.0,
            http_within_12ms_rate=0.0,
            server_5xx_rate=1.0,
            checks_pass_rate=0.0,
            thresholds_passed=False,
        )

    raw = json.loads(resolved.read_text(encoding="utf-8"))
    tp = raw.get("throughput", {})
    lat = raw.get("latency_ms", {})
    ql = raw.get("quality", {})
    return K6BaselineDigest(
        found=True,
        source_path=str(resolved),
        profile=str(raw.get("profile", "baseline")),
        captured_at_utc=str(raw.get("captured_at_utc", "")),
        outcome=str(raw.get("outcome", "")),
        total_http_requests=int(tp.get("total_http_requests", 0)),
        http_requests_per_sec=float(tp.get("http_requests_per_sec", 0.0)),
        band_cleared_total=int(tp.get("band_cleared_total", 0)),
        band_review_total=int(tp.get("band_review_total", 0)),
        band_declined_total=int(tp.get("band_declined_total", 0)),
        ort_compute_p50_ms=float(lat.get("ort_compute_p50", 0.0)),
        ort_compute_p99_ms=float(lat.get("ort_compute_p99", 0.0)),
        shap_explain_p99_ms=float(lat.get("shap_explain_p99", 0.0)),
        asgi_process_p99_ms=float(lat.get("asgi_process_p99", 0.0)),
        http_score_p50_ms=float(lat.get("http_score_p50", 0.0)),
        http_score_p95_ms=float(lat.get("http_score_p95", 0.0)),
        http_score_p99_ms=float(lat.get("http_score_p99", 0.0)),
        threshold_eval_p99_ms=float(lat.get("threshold_eval_p99", 0.0)),
        http_within_12ms_rate=float(tp.get("http_within_12ms_rate", 0.0)),
        server_5xx_rate=float(ql.get("server_5xx_rate", 0.0)),
        checks_pass_rate=float(ql.get("checks_pass_rate", 0.0)),
        thresholds_passed=bool(ql.get("thresholds_passed", False)),
    )


def utc_now_iso() -> str:
    """Return canonical ISO-8601 UTC timestamp string cleanly."""
    return datetime.now(timezone.utc).isoformat()
