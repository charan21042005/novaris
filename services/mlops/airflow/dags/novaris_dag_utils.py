# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 6: CLOSED-LOOP MLOPS & ORCHESTRATION (Phase 5, Day 65: Airflow Setup)
# FILE: services/mlops/airflow/dags/novaris_dag_utils.py
# PURPOSE: Pure-Python DAG Helpers, Cycle Verification, Honest Service Probes &
#          Deterministic Schedule Receipt Writer (Shared Across Days 65–69 DAGs)
# ==============================================================================
#
# 📚 DAY 65 CS FUNDAMENTALS — WHY ISOLATE TASK LOGIC OUTSIDE DAG DEFINITIONS?
#    1. Airflow's Scheduler parses every `.py` file inside `dags/` every ~15–30
#       seconds to build the Directed Acyclic Graph topology (`DagBag`). Heavy top-
#       level imports or network I/O at module scope freeze scheduler loops!
#    2. Putting pure Python validators, Kahn's topological cycle verification,
#       service health probes, and atomic JSON report writers inside clean helper
#       functions makes EVERY task unit-testable under `pytest` in milliseconds
#       without booting a full Airflow database!
#    3. Honest Zero-Mock Telemetry: HTTP probes catch offline services explicitly
#       as `reachable: False` (`OFFLINE / UNREACHABLE`), never fabricating green!
# ==============================================================================

from __future__ import annotations

from collections import deque
from datetime import datetime, timedelta, timezone
import json
import os
import pathlib
import sys
from typing import Any, Mapping, Sequence
import urllib.error
import urllib.request


def resolve_repo_root() -> pathlib.Path:
    """Resolve NOVARIS root cleanly across Windows host, WSL2 `/mnt/c/...`, and Docker."""
    env_root = os.environ.get("NOVARIS_REPO_ROOT", "").strip()
    if env_root:
        candidate = pathlib.Path(env_root)
        if candidate.exists():
            return candidate
    # File resides at <repo>/services/mlops/airflow/dags/novaris_dag_utils.py (5 parents up):
    here = pathlib.Path(__file__).resolve()
    for idx in (4, 3, 2, 1):
        if idx < len(here.parents):
            cand = here.parents[idx]
            if (cand / "services").exists() and (cand / "frontend").exists():
                return cand
    return here.parents[min(4, len(here.parents) - 1)]


def resolve_mlops_reports_dir(repo_root: pathlib.Path | None = None) -> pathlib.Path:
    """Return canonical directory holding Airflow execution schedule manifests."""
    root = repo_root or resolve_repo_root()
    reports_dir = root / "services" / "mlops" / "reports"
    reports_dir.mkdir(parents=True, exist_ok=True)
    return reports_dir


def build_novaris_default_args(
    *,
    owner: str = "novaris-mlops",
    retries: int = 2,
    retry_delay_seconds: int = 15,
) -> dict[str, Any]:
    """
    Construct standard Day 65 Airflow task defaults applied uniformly to DAG nodes:
      - `depends_on_past=False`: independent scheduled ticks don't deadlock on one hiccup.
      - `retries=2` + `retry_delay`: automatic resilience against brief local blips.
      - `email_on_failure=False`: keeps local dev workstations SMTP-dependency free.
    """
    return {
        "owner": owner,
        "depends_on_past": False,
        "email_on_failure": False,
        "email_on_retry": False,
        "retries": retries,
        "retry_delay": timedelta(seconds=retry_delay_seconds),
    }


def verify_dag_is_acyclic(edges: Sequence[tuple[str, str]], nodes: Sequence[str]) -> list[str]:
    """
    Prove formally via Kahn's Algorithm (`O(V + E)`) that a task dependency graph
    forms a valid **Directed Acyclic Graph (DAG)** with zero circular feedback loops.

    Why this matters mathematically:
      If `Task A -> Task B -> Task A` existed, Airflow's scheduler could never choose
      an initial runnable node and workflows would deadlock forever!
    Returns exact topological execution order or raises `ValueError` on any cycle.
    """
    in_degree: dict[str, int] = {node: 0 for node in nodes}
    adj: dict[str, list[str]] = {node: [] for node in nodes}

    for src, dst in edges:
        if src not in in_degree or dst not in in_degree:
            raise ValueError(f"Unknown DAG edge node in ({src!r} -> {dst!r})")
        adj[src].append(dst)
        in_degree[dst] += 1

    queue = deque([n for n, deg in in_degree.items() if deg == 0])
    topo_order: list[str] = []

    while queue:
        cur = queue.popleft()
        topo_order.append(cur)
        for nxt in adj[cur]:
            in_degree[nxt] -= 1
            if in_degree[nxt] == 0:
                queue.append(nxt)

    if len(topo_order) != len(nodes):
        remaining = sorted(set(nodes) - set(topo_order))
        raise ValueError(f"Cycle detected! Tasks {remaining} form an illegal Airflow loop.")

    return topo_order


def check_storage_and_model_contracts(repo_root: pathlib.Path | None = None) -> dict[str, Any]:
    """
    Audit downstream ML & Ledger paths needed by future Day 66 nightly retraining:
      1. Canonical ONNX artifact & Feast repository exist inside `services/fraud-ml`.
      2. PostgreSQL SQL migrations (`001..004`, including `fraud_reviews`) are intact.
      3. Go Gateway binary source (`services/gateway/main.go`) exists cleanly.
    """
    root = repo_root or resolve_repo_root()
    checks = {
        "fraud_ml_app_present": (root / "services" / "fraud-ml" / "app" / "main.py").is_file(),
        "feast_repo_present": (root / "services" / "fraud-ml" / "feature_repo" / "feature_store.yaml").is_file(),
        "onnx_model_present": (root / "services" / "fraud-ml" / "models" / "xgb_fraud_baseline_v1.onnx").is_file(),
        "migrations_present": len(list((root / "migrations").glob("*.sql"))) > 0 if (root / "migrations").exists() else False,
        "gateway_present": (root / "services" / "gateway" / "main.go").is_file(),
    }
    return {
        "repo_root": str(root),
        "all_contracts_ok": all(checks.values()),
        "checks": checks,
        "checked_at_utc": datetime.now(timezone.utc).isoformat(),
    }


def probe_http_endpoint_honest(name: str, url: str, timeout_sec: float = 1.5) -> dict[str, Any]:
    """
    Execute an honest HTTP GET check (`Zero Mock Data`) used inside Airflow sensor/probe tasks.
    If Go Gateway (`:8080`) or Fraud-ML (`:8090`) is stopped during an offline scheduler tick,
    this helper cleanly logs `reachable: False` rather than crashing or mocking `200 OK`!
    """
    start = datetime.now(timezone.utc)
    try:
        req = urllib.request.Request(url, method="GET")
        with urllib.request.urlopen(req, timeout=timeout_sec) as resp:
            raw_body = resp.read().decode("utf-8", errors="replace")
            elapsed_ms = round((datetime.now(timezone.utc) - start).total_seconds() * 1000.0, 2)
            parsed: Any
            try:
                parsed = json.loads(raw_body)
            except json.JSONDecodeError:
                parsed = raw_body[:200]
            return {
                "service": name,
                "url": url,
                "reachable": 200 <= resp.status < 300,
                "http_status": int(resp.status),
                "latency_ms": elapsed_ms,
                "payload": parsed,
            }
    except (urllib.error.URLError, TimeoutError, OSError) as exc:
        elapsed_ms = round((datetime.now(timezone.utc) - start).total_seconds() * 1000.0, 2)
        return {
            "service": name,
            "url": url,
            "reachable": False,
            "http_status": 0,
            "latency_ms": elapsed_ms,
            "error": str(exc),
        }


def write_schedule_heartbeat_report(
    *,
    dag_id: str,
    run_id: str,
    logical_date: str,
    schedule: str,
    topo_order: Sequence[str],
    contract_audit: Mapping[str, Any],
    gateway_probe: Mapping[str, Any],
    fraud_ml_probe: Mapping[str, Any],
    repo_root: pathlib.Path | None = None,
) -> pathlib.Path:
    """
    Persist an idempotent JSON schedule receipt (`day65_airflow_schedule_report.json`)
    read both by automated verification scripts (`verify_day65_airflow`) and NOVARIS
    Go Gateway `/v1/mlops/airflow/status` so real Airflow scheduler ticks become
    visible inside the live React 19 MLOps pane cleanly!
    """
    reports_dir = resolve_mlops_reports_dir(repo_root)
    report_path = reports_dir / "day65_airflow_schedule_report.json"

    previous_history: list[dict[str, Any]] = []
    if report_path.exists():
        try:
            existing = json.loads(report_path.read_text(encoding="utf-8"))
            if isinstance(existing.get("recent_runs"), list):
                previous_history = existing["recent_runs"][:19]
        except Exception:
            previous_history = []

    run_entry = {
        "run_id": run_id,
        "run_type": "scheduled" if run_id.startswith("scheduled__") else ("manual" if run_id.startswith("manual__") else "backfill"),
        "logical_date": logical_date,
        "completed_at_utc": datetime.now(timezone.utc).isoformat(),
        "all_contracts_ok": bool(contract_audit.get("all_contracts_ok", False)),
        "gateway_reachable": bool(gateway_probe.get("reachable", False)),
        "fraud_ml_reachable": bool(fraud_ml_probe.get("reachable", False)),
    }

    # Deduplicate same `run_id` cleanly preserving Airflow re-run idempotency:
    merged_runs = [run_entry] + [r for r in previous_history if r.get("run_id") != run_id]
    scheduled_count = sum(1 for r in merged_runs if r.get("run_type") == "scheduled")

    document = {
        "dag_id": dag_id,
        "schedule": schedule,
        "status": "HEALTHY_SCHEDULED" if scheduled_count > 0 else "VALIDATED",
        "latest_run_id": run_id,
        "latest_logical_date": logical_date,
        "updated_at_utc": datetime.now(timezone.utc).isoformat(),
        "total_recorded_runs": len(merged_runs),
        "scheduled_runs_count": scheduled_count,
        "topo_order": list(topo_order),
        "tasks": [
            {"task_id": "validate_environment", "stage": "1-bootstrap"},
            {"task_id": "check_storage_contracts", "stage": "2-contracts"},
            {"task_id": "probe_gateway_status", "stage": "3-fanout-a"},
            {"task_id": "probe_fraud_ml_status", "stage": "3-fanout-b"},
            {"task_id": "emit_schedule_heartbeat_report", "stage": "4-fanin-seal"},
        ],
        "edges": [
            ["validate_environment", "check_storage_contracts"],
            ["check_storage_contracts", "probe_gateway_status"],
            ["check_storage_contracts", "probe_fraud_ml_status"],
            ["probe_gateway_status", "emit_schedule_heartbeat_report"],
            ["probe_fraud_ml_status", "emit_schedule_heartbeat_report"],
        ],
        "contract_audit": dict(contract_audit),
        "service_probes": {
            "gateway": dict(gateway_probe),
            "fraud_ml": dict(fraud_ml_probe),
        },
        "recent_runs": merged_runs[:20],
    }

    # Atomic write via temporary file swap prevents torn JSON reads by Go Gateway:
    tmp_path = reports_dir / "day65_airflow_schedule_report.json.tmp"
    tmp_path.write_text(json.dumps(document, indent=2) + "\n", encoding="utf-8")
    tmp_path.replace(report_path)
    return report_path


def resolve_fraud_ml_python(repo_root: pathlib.Path | None = None) -> pathlib.Path:
    """
    Resolve the `services/fraud-ml` Python runtime carrying XGBoost + scikit-learn + ONNX Runtime.
    Works seamlessly across native Windows, WSL2 Ubuntu (`/mnt/<drive>/...`), Linux & Docker!
    """
    env_py = os.environ.get("NOVARIS_FRAUD_ML_PYTHON", "").strip()
    if env_py:
        cand = pathlib.Path(env_py)
        if cand.exists():
            return cand

    root = repo_root or resolve_repo_root()
    candidates = [
        root / "services" / "fraud-ml" / ".venv" / "Scripts" / "python.exe",
        root / "services" / "fraud-ml" / ".venv" / "bin" / "python",
        pathlib.Path(sys.executable),
    ]
    for cand in candidates:
        if cand.exists():
            return cand
    raise FileNotFoundError(f"Unable to locate Python runtime under {root / 'services' / 'fraud-ml'}")


def inspect_verified_reviews_count(
    repo_root: pathlib.Path | None = None,
    gateway_url: str | None = None,
) -> dict[str, Any]:
    """
    Lightweight pure-Python verified-label counter callable inside slim Airflow containers.
    Counts distinct `CONFIRMED_FRAUD` & `FALSE_POSITIVE` entries across JSONL + live Gateway.
    """
    root = repo_root or resolve_repo_root()
    jsonl_path = root / "services" / "mlops" / "data" / "verified_fraud_reviews.jsonl"
    dedup: dict[str, str] = {}

    if jsonl_path.exists():
        for raw_line in jsonl_path.read_text(encoding="utf-8").splitlines():
            s = raw_line.strip()
            if not s:
                continue
            try:
                obj = json.loads(s)
            except json.JSONDecodeError:
                continue
            tx_id = str(obj.get("tx_id", "")).strip()
            verdict = str(obj.get("verdict", "")).upper().strip()
            if tx_id and verdict in ("CONFIRMED_FRAUD", "FALSE_POSITIVE"):
                dedup[tx_id] = verdict

    gw_rows = 0
    if gateway_url:
        probe = probe_http_endpoint_honest("novaris-triage", f"{gateway_url.rstrip('/')}/v1/triage/queue", timeout_sec=1.5)
        if probe.get("reachable") and isinstance(probe.get("payload"), dict):
            for case in probe["payload"].get("cases", []):
                if isinstance(case, dict):
                    tx_id = str(case.get("transaction_id", "")).strip()
                    verdict = str(case.get("status", "")).upper().strip()
                    if tx_id and verdict in ("CONFIRMED_FRAUD", "FALSE_POSITIVE"):
                        dedup[tx_id] = verdict
                        gw_rows += 1

    confirmed = sum(1 for v in dedup.values() if v == "CONFIRMED_FRAUD")
    false_pos = sum(1 for v in dedup.values() if v == "FALSE_POSITIVE")
    return {
        "jsonl_path": str(jsonl_path),
        "jsonl_exists": jsonl_path.exists(),
        "gateway_live_verdicts": gw_rows,
        "total_verified_rows": len(dedup),
        "confirmed_fraud_count": confirmed,
        "false_positive_count": false_pos,
    }


def verify_onnx_sha256_sidecar(repo_root: pathlib.Path | None = None) -> dict[str, Any]:
    """Independently hash serialized candidate `.onnx` weights against `.onnx.meta.json`."""
    import hashlib

    root = repo_root or resolve_repo_root()
    onnx_path = root / "services" / "fraud-ml" / "models" / "xgb_fraud_candidate_day66.onnx"
    meta_path = root / "services" / "fraud-ml" / "models" / "xgb_fraud_candidate_day66.onnx.meta.json"
    if not onnx_path.is_file() or not meta_path.is_file():
        return {"verified": False, "reason": "candidate_onnx_or_meta_missing"}

    meta = json.loads(meta_path.read_text(encoding="utf-8"))
    actual_sha = hashlib.sha256(onnx_path.read_bytes()).hexdigest()
    expected_sha = str(meta.get("onnx_model_sha256", ""))
    return {
        "verified": bool(expected_sha and actual_sha == expected_sha),
        "onnx_path": str(onnx_path),
        "actual_sha256": actual_sha,
        "expected_sha256": expected_sha,
        "onnx_bytes": onnx_path.stat().st_size,
    }
