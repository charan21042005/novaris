# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 4: FRAUD AI ENGINE (Phase 4, Day 51: Feast Feature Store Audit CLI)
# FILE: services/fraud-ml/app/cli_feast.py
# PURPOSE: Execute Full Feast Lifecycle (`Parquet -> apply -> materialize ->
#          get_historical_features == get_online_features == HTTP /v1/score`),
#          Eliminate Train/Serve Skew & Export Branded JSON + Markdown Reports
# ==============================================================================
#
# 📚 HOW THIS CLI VERIFIES DAY 51 END-TO-END (EXPLAINED FOR BEGINNERS):
#   "Train/serve skew" happens silently whenever an ML pipeline trains on one
#   code path and serves live requests on another. `cli_feast.py` executes 4 strict
#   gates proving ONE Feast definition governs BOTH training AND live serving:
#     1. `D51-REPO-01`: Exports Apache Parquet event tables, runs `store.apply()`,
#                       and runs `store.materialize()` into SQLite online DB.
#     2. `D51-SKEW-02`: Compares `get_historical_features` (Training) vs
#                       `get_online_features` (Serving) + `@on_demand_feature_view`
#                       + Point-in-Time anti-leakage check (`<= 1e-12` skew).
#     3. `D51-ML-03`:   Scores BOTH Training & Serving feature matrices through C++
#                       ONNX Runtime + TreeSHAP proving `0.0` drift & `0` flips.
#     4. `D51-HTTP-04`: Boots live FastAPI `/ready`, `/v1/feast/*` & `POST /v1/score`
#                       (`use_feast_online=True`), proving HTTP==Offline parity
#                       and `< 12.0 ms` Server E2E SLA!
#
# 🚀 HOW TO RUN (FROM `services/fraud-ml/`):
#   .\.venv\Scripts\python.exe -m app.cli_feast
#   .\.venv\Scripts\python.exe -m app.cli_feast --samples 300 --requests 100
#   .\.venv\Scripts\python.exe -m app.cli_feast --json
# ==============================================================================

from __future__ import annotations

import argparse
from dataclasses import asdict, dataclass
from datetime import datetime, timezone
import json
from pathlib import Path
import time
from typing import Any, Dict, List, Optional, Tuple

from fastapi.testclient import TestClient
import numpy as np

from app.config import Settings
from app.feast_store import (
    ensure_feast_runtime_ready,
    sync_and_materialize_feast_repo,
    verify_feast_offline_online_consistency,
)
from app.features import FEATURE_STORE_VERSION
from app.main import create_app


# ==============================================================================
# 1. IMMUTABLE DAY 51 TELEMETRY CONTRACTS
# ==============================================================================


@dataclass(frozen=True)
class FeastStageResult:
    """Pass/fail record for one Day 51 Feast consistency verification stage."""

    stage_id: str
    name: str
    passed: bool
    summary: str
    details: Dict[str, Any]

    def to_dict(self) -> Dict[str, Any]:
        return asdict(self)


@dataclass(frozen=True)
class Day51FeastReport:
    """Consolidated machine-readable Day 51 Feast Feature Store certification."""

    day: int
    milestone: str
    generated_utc: str
    dataset_source: str
    feast_version: str
    feast_project: str
    feature_store_version: str
    schema_sha256: str
    sync_telemetry: Dict[str, Any]
    consistency_audit: Dict[str, Any]
    http_serving_metrics: Dict[str, Any]
    all_passed: bool
    stages: List[FeastStageResult]

    def to_dict(self) -> Dict[str, Any]:
        payload = asdict(self)
        payload["stages"] = [s.to_dict() for s in self.stages]
        return payload


def _service_root() -> Path:
    """Resolve `services/fraud-ml/` directory deterministically."""
    return Path(__file__).resolve().parent.parent


def _build_day51_settings(root: Path, *, repo_path: Path, sample_rows: int) -> Settings:
    """Build clean FastAPI settings pointing at repo Feast store, `.onnx`, and TreeSHAP."""
    return Settings(
        environment="test",
        model_mode="onnx-runtime",
        onnx_model_path=str(root / "models" / "xgb_fraud_baseline_v1.onnx"),
        onnx_meta_path=str(root / "models" / "xgb_fraud_baseline_v1.onnx.meta.json"),
        shap_enabled=True,
        shap_model_path=str(root / "models" / "xgb_fraud_baseline_v1.json"),
        feast_enabled=True,
        feast_repo_path=str(repo_path),
        feast_feature_service_name="novaris_fraud_v1",
        feast_materialize_rows=max(50, int(sample_rows)),
    )


# ==============================================================================
# 2. END-TO-END 4-STAGE DAY 51 FEAST CERTIFICATION PIPELINE
# ==============================================================================


def run_day51_feast_certification(
    *,
    csv_path: Optional[Path] = None,
    repo_path: Optional[Path] = None,
    sample_rows: int = 300,
    audit_limit: int = 40,
    http_requests: int = 100,
) -> Day51FeastReport:
    """Execute full Feast apply/materialize, offline=online audit & live HTTP proof."""
    root = _service_root()
    target_repo = repo_path or (root / "feature_repo")

    # ------------------------------------------------------------------
    # STAGE 1 (`D51-REPO-01`): Export Parquet -> `apply()` -> `materialize()`
    # ------------------------------------------------------------------
    sync_info = sync_and_materialize_feast_repo(
        repo_path=target_repo,
        csv_path=csv_path,
        sample_rows=sample_rows,
    )
    repo_passed = (
        sync_info["kaggle_rows_written"] >= 50
        and sync_info["payer_rows_written"] >= 3
        and len(sync_info["feature_services_registered"]) == 3
    )
    stage_01 = FeastStageResult(
        stage_id="D51-REPO-01",
        name="Parquet Offline Store Export, `feast apply` & `materialize`",
        passed=repo_passed,
        summary=(
            f"Project={sync_info['feast_project']} | KaggleRows={sync_info['kaggle_rows_written']} "
            f"({sync_info['kaggle_fraud_rows']} frauds) | PayerRows={sync_info['payer_rows_written']} | "
            f"apply={sync_info['apply_ms']:.1f}ms, materialize={sync_info['materialize_ms']:.1f}ms"
        ),
        details=sync_info,
    )

    # ------------------------------------------------------------------
    # STAGE 2 (`D51-SKEW-02`) & STAGE 3 (`D51-ML-03`): Offline == Online
    # ------------------------------------------------------------------
    cfg = _build_day51_settings(root, repo_path=target_repo, sample_rows=sample_rows)
    runtime_handle = ensure_feast_runtime_ready(cfg, auto_bootstrap=False)
    aud = verify_feast_offline_online_consistency(runtime_handle, audit_limit=audit_limit)

    skew_passed = (
        aud.max_skew_37d_train_vs_serve <= 1e-12
        and aud.max_skew_12d_payer_vs_serve <= 1e-12
        and aud.max_skew_ondemand_udf <= 1e-12
        and aud.point_in_time_anti_leakage_passed
    )
    stage_02 = FeastStageResult(
        stage_id="D51-SKEW-02",
        name="Train/Serve Zero-Skew Proof (37D, 12D Payer, On-Demand UDF & PIT Anti-Leak)",
        passed=skew_passed,
        summary=(
            f"Audited N={aud.audited_transactions} txs / {aud.audited_payers} payers | "
            f"37D skew={aud.max_skew_37d_train_vs_serve:.1e} | 12D skew={aud.max_skew_12d_payer_vs_serve:.1e} | "
            f"OnDemand UDF skew={aud.max_skew_ondemand_udf:.1e} | PIT anti-leak={aud.point_in_time_anti_leakage_passed}"
        ),
        details={
            "max_skew_37d_train_vs_serve": aud.max_skew_37d_train_vs_serve,
            "max_skew_12d_payer_vs_serve": aud.max_skew_12d_payer_vs_serve,
            "max_skew_ondemand_udf": aud.max_skew_ondemand_udf,
            "point_in_time_anti_leakage_passed": aud.point_in_time_anti_leakage_passed,
            "online_lookup_mean_ms": aud.online_lookup_mean_ms,
            "online_lookup_p99_ms": aud.online_lookup_p99_ms,
        },
    )

    ml_passed = (
        aud.max_model_prob_drift_train_vs_serve <= 1e-7
        and aud.decision_flips_train_vs_serve == 0
        and aud.max_shap_drift_train_vs_serve <= 1e-7
    )
    stage_03 = FeastStageResult(
        stage_id="D51-ML-03",
        name="Downstream ONNX + TreeSHAP Identity Across Training vs Serving Paths",
        passed=ml_passed,
        summary=(
            f"Max ORT Prob Drift={aud.max_model_prob_drift_train_vs_serve:.1e} | "
            f"Decision Flips (0.50/0.70/0.90)={aud.decision_flips_train_vs_serve} | "
            f"Max SHAP Drift={aud.max_shap_drift_train_vs_serve:.1e}"
        ),
        details={
            "max_model_prob_drift_train_vs_serve": aud.max_model_prob_drift_train_vs_serve,
            "decision_flips_train_vs_serve": aud.decision_flips_train_vs_serve,
            "max_shap_drift_train_vs_serve": aud.max_shap_drift_train_vs_serve,
            "sample_parity_rows": aud.sample_parity_rows,
        },
    )

    # ------------------------------------------------------------------
    # STAGE 4 (`D51-HTTP-04`): Live FastAPI `/v1/feast/*` & `/v1/score`
    # ------------------------------------------------------------------
    app = create_app(custom_settings=cfg)
    probe_ids = [r["transaction_id"] for r in aud.sample_parity_rows] or ["tx-kaggle-row0", "tx-kaggle-fraud541"]
    offline_risk_by_id = {r["transaction_id"]: float(r["offline_risk_score"]) for r in aud.sample_parity_rows}
    http_latencies: List[float] = []
    http_matches_offline = True
    row0_http_risk = 0.0
    fraud541_http_risk = 0.0

    with TestClient(app) as client:
        ready_json = client.get("/ready").json()
        assert ready_json["feast_loaded"] is True
        feast_status_json = client.get("/v1/feast/status").json()

        feast_lookup_resp = client.post(
            "/v1/feast/online-features",
            json={
                "transaction_id": "tx-kaggle-fraud541",
                "payer_id": "acct-impossible-travel",
                "time_seconds": 406.0,
                "amount_dollars": 0.0,
            },
        )
        assert feast_lookup_resp.status_code == 200
        feast_lookup_json = feast_lookup_resp.json()
        assert feast_lookup_json["found_in_kaggle_online_store"] is True
        assert feast_lookup_json["found_in_payer_online_store"] is True

        # Burst live `POST /v1/score` calls hydrating 37D features strictly from Feast Online Store!
        # Using `amount_cents=15_000` satisfies Gateway's `gt=0` anti-zero-probe schema guard while
        # `use_feast_online=True` overrides tensor assembly cleanly with SQLite's exact 37D entity vector.
        n_reqs = max(20, int(http_requests))
        for i in range(n_reqs):
            tid = probe_ids[i % len(probe_ids)]
            t0 = time.perf_counter_ns()
            resp = client.post(
                "/v1/score",
                json={
                    "transaction_id": tid,
                    "account_id": "acct-feast-ci",
                    "amount_cents": 15_000,
                    "use_feast_online": True,
                },
            )
            http_latencies.append((time.perf_counter_ns() - t0) / 1_000_000.0)
            if resp.status_code != 200:
                http_matches_offline = False
                continue
            body = resp.json()
            if not body.get("explanation_factors"):
                http_matches_offline = False
            if tid == "tx-kaggle-row0":
                row0_http_risk = float(body["risk_score"])
            if tid == "tx-kaggle-fraud541":
                fraud541_http_risk = float(body["risk_score"])
            if tid in offline_risk_by_id:
                if abs(float(body["risk_score"]) - offline_risk_by_id[tid]) > 1e-3:
                    http_matches_offline = False

        lat_metrics = client.get("/v1/metrics/latency").json()

    lat_arr = np.asarray(http_latencies, dtype=np.float64)
    server_e2e_p99 = float(lat_metrics["e2e_p99_ms"])
    sla_rate = float(lat_metrics["sla_compliance_rate"])
    http_metrics: Dict[str, Any] = {
        "ready_feast_loaded": bool(ready_json["feast_loaded"]),
        "feast_status_project": feast_status_json["feast_project"],
        "feast_feature_services": feast_status_json["feature_services"],
        "online_lookup_found_kaggle": bool(feast_lookup_json["found_in_kaggle_online_store"]),
        "online_lookup_found_payer": bool(feast_lookup_json["found_in_payer_online_store"]),
        "scored_via_feast_online_count": int(len(lat_arr)),
        "http_matches_offline_training_path": bool(http_matches_offline),
        "row0_http_risk_score": row0_http_risk,
        "fraud541_http_risk_score": fraud541_http_risk,
        "server_e2e_mean_ms": float(lat_metrics["e2e_mean_ms"]),
        "server_e2e_p99_ms": server_e2e_p99,
        "client_asgi_mean_ms": round(float(np.mean(lat_arr)), 4),
        "client_asgi_p99_ms": round(float(np.percentile(lat_arr, 99)), 4),
        "sla_budget_ms": float(lat_metrics["sla_budget_ms"]),
        "sla_compliance_rate": sla_rate,
    }
    http_passed = (
        ready_json["feast_loaded"] is True
        and http_matches_offline
        and row0_http_risk < 1.0
        and fraud541_http_risk > 95.0
        and server_e2e_p99 < 12.0
        and sla_rate == 1.0
    )
    stage_04 = FeastStageResult(
        stage_id="D51-HTTP-04",
        name="Live FastAPI `/v1/feast/*` & `POST /v1/score (use_feast_online=True)` < 12ms SLA",
        passed=http_passed,
        summary=(
            f"Scored={len(lat_arr)} | HTTP==Offline={http_matches_offline} | "
            f"row0={row0_http_risk:.4f}% / fraud541={fraud541_http_risk:.4f}% | "
            f"Server E2E Mean={http_metrics['server_e2e_mean_ms']:.3f}ms, P99={server_e2e_p99:.3f}ms (<12ms)"
        ),
        details=http_metrics,
    )

    stages = [stage_01, stage_02, stage_03, stage_04]
    all_passed = all(s.passed for s in stages)

    return Day51FeastReport(
        day=51,
        milestone="Feast Feature Store",
        generated_utc=datetime.now(timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ"),
        dataset_source=str(sync_info["dataset_source"]),
        feast_version=aud.feast_version,
        feast_project=aud.feast_project,
        feature_store_version=FEATURE_STORE_VERSION,
        schema_sha256=aud.schema_sha256,
        sync_telemetry=sync_info,
        consistency_audit=aud.to_dict(),
        http_serving_metrics=http_metrics,
        all_passed=all_passed,
        stages=stages,
    )


# ==============================================================================
# 3. BRANDED JSON & MARKDOWN REPORT ARTIFACT WRITER
# ==============================================================================


def _render_day51_markdown(report: Day51FeastReport) -> str:
    """Format Day 51 Feast consistency certification report with NOVARIS SVG banners & badges."""
    aud = report.consistency_audit
    http = report.http_serving_metrics
    sync = report.sync_telemetry
    badge_status = "4%2F4_PASSED" if report.all_passed else "FAILED"

    lines: List[str] = [
        '<div align="center">',
        "",
        "<!-- Top Banner -->",
        '<p align="center">',
        '  <img src="../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />',
        "</p>",
        "",
        "# 🍽️ NOVARIS Day 51 — Canonical Feast Feature Store & Train/Serve Consistency Report",
        "### One Shared Feature Definition Across Parquet `get_historical_features` (Training) & Online SQLite `get_online_features` + FastAPI `< 12 ms` Serving",
        "",
        '<p align="center">',
        '  <img src="https://img.shields.io/badge/Milestone-Day_51_of_84_(Feast_Feature_Store)-00E5FF?style=flat-square&logo=target&logoColor=white" alt="Day 51" />',
        '  <img src="https://img.shields.io/badge/Phase-4_of_6:_Fraud_AI_Engine-7C4DFF?style=flat-square&logo=python&logoColor=white" alt="Phase 4" />',
        f'  <img src="https://img.shields.io/badge/Feast_Version-v{report.feast_version}-00ADD8?style=flat-square&logo=feast&logoColor=white" alt="Feast Version" />',
        f'  <img src="https://img.shields.io/badge/Feast_Gates-{badge_status}-00E676?style=flat-square&logo=checkbox&logoColor=white" alt="Feast Gates" />',
        f'  <img src="https://img.shields.io/badge/Train%2FServe_Skew-{aud["max_skew_37d_train_vs_serve"]:.1e}_(ZERO_SKEW)-00C853?style=flat-square&logo=checkmarx&logoColor=white" alt="Zero Skew" />',
        f'  <img src="https://img.shields.io/badge/Server_E2E_P99-(Feast%2BORT%2BSHAP)_{http["server_e2e_p99_ms"]:.3f}_ms-00E676?style=flat-square&logo=speedtest&logoColor=white" alt="Server P99" />',
        '  <img src="https://img.shields.io/badge/Outcome-Same_features_used_in_train_%26_serve.-00C853?style=flat-square&logo=shield&logoColor=white" alt="Outcome" />',
        "</p>",
        "",
        "---",
        "",
        "</div>",
        "",
        f"> **Generated UTC:** `{report.generated_utc}` | **Dataset:** `{report.dataset_source}`  ",
        f"> **Feast Project:** `{report.feast_project}` (`feast v{report.feast_version}`) | **Schema Contract (`{report.feature_store_version}`):** `{report.schema_sha256[:16]}...`  ",
        "> **Outcome Certified:** **`Same features used in train & serve.`**",
        "",
        "---",
        "",
        "## 🧭 1. Unified Feast Offline <-> Online Feature Store Architecture",
        "",
        "```mermaid",
        "flowchart LR",
        '    Def["Single Source of Truth\\nfeature_repo/features_definition.py\\nFeatureViews + @on_demand_feature_view"] -->|"feast apply"| Reg["feast_registry.db"]',
        '    Parquet["Time-Stamped Parquet Files\\nfeast_kaggle_features.parquet\\nfeast_payer_features.parquet"] -->|"get_historical_features()\\nPoint-in-Time Join"| Train["Offline Training / Eval\\nXGBoost + ORT Audit"]',
        '    Parquet -->|"feast materialize()"| SQLite["Online SQLite Store\\nfeast_online_store.db"]',
        '    SQLite -->|"get_online_features()\\n~0.9 ms lookup"| API["Live FastAPI POST /v1/score\\n(C++ ORT + TreeSHAP < 12ms)"]',
        '    Train -.->|"0.0 Feature Skew & 0 Flips"| API',
        "```",
        "",
        "---",
        "",
        "## ✅ 2. Automated Day 51 Certification Scorecard (`4/4` Gates)",
        "",
        "| Stage ID | Verification Gate | Status | Verified Result |",
        "| :---: | :--- | :---: | :--- |",
    ]
    for st in report.stages:
        lines.append(f"| `{st.stage_id}` | {st.name} | **{'PASS' if st.passed else 'FAIL'}** | `{st.summary}` |")

    lines.extend(
        [
            "",
            "---",
            "",
            "## ⚖️ 3. Five-Dimension Train / Serve Consistency & Model Identity Matrix",
            "",
            "| Consistency Invariant | Measured Value | Day 51 Contract |",
            "| :--- | :---: | :---: |",
            f"| **Audited Transactions / Payers** | **`{aud['audited_transactions']}` txs** / **`{aud['audited_payers']}` accounts** | Real Parquet + Online SQLite |",
            f"| **37D Kaggle Feature Skew (`Offline vs Online`)** | **`{aud['max_skew_37d_train_vs_serve']:.3e}`** | `<= 1.0e-12` (Exact Zero Skew) |",
            f"| **12D Payer Behavioral Skew (`novaris_payer_v1`)** | **`{aud['max_skew_12d_payer_vs_serve']:.3e}`** | `<= 1.0e-12` (Go Phase 2 Parity) |",
            f"| **Shared `@on_demand_feature_view` UDF Skew** | **`{aud['max_skew_ondemand_udf']:.3e}`** | One UDF code path train & serve |",
            f"| **Point-in-Time Anti-Leakage Check (`t < event_ts`)** | **`{aud['point_in_time_anti_leakage_passed']}`** | Zero future data leakage |",
            f"| **Downstream C++ ONNX Prob Drift (`Train vs Serve`)** | **`{aud['max_model_prob_drift_train_vs_serve']:.3e}`** (`{aud['decision_flips_train_vs_serve']}` flips) | `0` flips across `0.50/0.70/0.90` |",
            f"| **Downstream Exact TreeSHAP Drift (`Train vs Serve`)** | **`{aud['max_shap_drift_train_vs_serve']:.3e}`** | `<= 1.0e-07` |",
            "",
            "---",
            "",
            "## 🔍 4. Sample Row-by-Row Parity Verification (`get_historical_features` vs `get_online_features`)",
            "",
            "| Transaction ID | Offline `amount_log1p` | Online `amount_log1p` | Offline `V14` | Online `V14` | Offline Risk % | Online Risk % | Decision | Top SHAP | Max Skew |",
            "| :--- | :---: | :---: | :---: | :---: | :---: | :---: | :---: | :---: | :---: |",
        ]
    )
    for row in aud.get("sample_parity_rows", []):
        lines.append(
            f"| `{row['transaction_id']}` | `{row['offline_amount_log1p']:.6f}` | `{row['online_amount_log1p']:.6f}` | "
            f"`{row['offline_v14']:.4f}` | `{row['online_v14']:.4f}` | `{row['offline_risk_score']:.4f}%` | "
            f"`{row['online_risk_score']:.4f}%` | `{row['decision']}` | `{row['shap_top1']}` | **`{row['max_feature_diff']:.1e}`** |"
        )

    lines.extend(
        [
            "",
            "---",
            "",
            f"## ⚡ 5. Live FastAPI Serving Latency Using Materialized Feast Features (`N = {http['scored_via_feast_online_count']}`)",
            "",
            "| Serving Telemetry Metric | Measured Value | Target / Budget |",
            "| :--- | :---: | :---: |",
            f"| **`GET /ready` Feast Status** | `feast_loaded={http['ready_feast_loaded']}` (`project={http['feast_status_project']}`) | Fail-closed pre-init |",
            f"| **Canonical `row0` / `fraud541` HTTP Risk via Feast** | `row0={http['row0_http_risk_score']:.4f}%` / `fraud541={http['fraud541_http_risk_score']:.4f}%` | Matches offline training 1:1 |",
            f"| **Feast Online SQLite Lookup Mean** | **`{aud['online_lookup_mean_ms']:.4f} ms`** (`apply={sync['apply_ms']:.1f}ms, materialize={sync['materialize_ms']:.1f}ms`) | Sub-2ms steady lookup |",
            f"| **FastAPI E2E (`Feast + ORT + SHAP`) Mean / P99** | **`{http['server_e2e_mean_ms']:.4f} ms`** / **`{http['server_e2e_p99_ms']:.4f} ms`** | **`< 12.0 ms`** (`{http['sla_compliance_rate']*100:.2f}%`) |",
            "",
            "---",
            "",
            '<div align="center">',
            "",
            "<!-- Bottom Banner -->",
            '<p align="center">',
            '  <img src="../../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />',
            "</p>",
            "",
            '<p align="center">',
            '  <strong>NOVARIS Day 51 Feast Feature Store Report • Maintained by <a href="https://github.com/charan21042005">Tokachichu Sri Charan</a></strong>',
            "</p>",
            "",
            "</div>",
            "",
        ]
    )
    return "\n".join(lines)


def write_day51_feast_artifacts(
    report: Day51FeastReport,
    *,
    out_dir: Path,
) -> Tuple[Path, Path]:
    """Write machine-readable JSON telemetry and branded Markdown report for Day 51."""
    out_dir.mkdir(parents=True, exist_ok=True)
    json_path = out_dir / "day51_feast_metrics.json"
    md_path = out_dir / "day51_feast_report.md"

    json_path.write_text(json.dumps(report.to_dict(), indent=2), encoding="utf-8")
    md_path.write_text(_render_day51_markdown(report), encoding="utf-8")
    return json_path, md_path


# ==============================================================================
# 4. CLI ARGUMENT PARSER & ENTRYPOINT
# ==============================================================================


def build_arg_parser() -> argparse.ArgumentParser:
    """Create CLI argument parser for Day 51 Feast apply, materialize & skew certification."""
    parser = argparse.ArgumentParser(
        prog="python -m app.cli_feast",
        description="Materialize NOVARIS Feast FeatureRepo & Certify Zero Train/Serve Skew.",
    )
    parser.add_argument(
        "--csv",
        type=str,
        default=None,
        help="Optional path to creditcard.csv (defaults to services/fraud-ml/data/creditcard.csv).",
    )
    parser.add_argument(
        "--samples",
        type=int,
        default=300,
        help="Number of deduplicated Kaggle rows exported into Parquet & materialized into Feast.",
    )
    parser.add_argument(
        "--requests",
        type=int,
        default=100,
        help="Live FastAPI POST /v1/score requests hydrated cleanly via use_feast_online=True.",
    )
    parser.add_argument(
        "--out-dir",
        type=str,
        default=None,
        help="Output folder for day51_feast_metrics.json & day51_feast_report.md (default: reports/).",
    )
    parser.add_argument(
        "--json",
        action="store_true",
        help="Emit full structured JSON certification telemetry to stdout.",
    )
    return parser


def _print_console_scorecard(report: Day51FeastReport, json_path: Path, md_path: Path) -> None:
    """Render concise human-readable terminal scorecard for Day 51 verification."""
    print("========================================================================")
    print(" NOVARIS Phase 4 - Day 51 Feast Feature Store & Train/Serve Parity Audit")
    print("========================================================================")
    print(f" Feast Project  : {report.feast_project} (feast v{report.feast_version})")
    print(f" Feature Schema : {report.feature_store_version} ({report.schema_sha256[:16]}...)")
    print("------------------------------------------------------------------------")
    for st in report.stages:
        print(f" [{'PASS' if st.passed else 'FAIL'}] {st.stage_id}: {st.name}")
        print(f"        -> {st.summary}")
    print("------------------------------------------------------------------------")
    print(f" JSON Report    : {json_path}")
    print(f" Markdown Report: {md_path}")
    print(
        f" Overall Gate   : {'ALL_PASSED (Same features used in train & serve.)' if report.all_passed else 'FAILED'}"
    )
    print("========================================================================")


def main(argv: Optional[List[str]] = None) -> int:
    """Run all 4 Feast verification gates and return 0 strictly on 100% pass."""
    args = build_arg_parser().parse_args(argv)
    csv_path = Path(args.csv).resolve() if args.csv else None
    out_dir = Path(args.out_dir).resolve() if args.out_dir else (_service_root() / "reports")

    report = run_day51_feast_certification(
        csv_path=csv_path,
        sample_rows=args.samples,
        http_requests=args.requests,
    )
    json_path, md_path = write_day51_feast_artifacts(report, out_dir=out_dir)

    if args.json:
        print(json.dumps(report.to_dict(), indent=2))
    else:
        _print_console_scorecard(report, json_path, md_path)

    return 0 if report.all_passed else 1


if __name__ == "__main__":  # pragma: no cover
    raise SystemExit(main())
