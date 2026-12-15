# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 4: FRAUD AI ENGINE (Phase 4, Day 53: Circuit Breaker & Fallback Suite)
# FILE: services/fraud-ml/tests/test_day53_circuit_breaker.py
# PURPOSE: Certify Controlled Fault Injection (`/v1/fault/status`, `/v1/fault/mode`),
#          503 & Latency-Timeout Failure Modes, Go<->Python Rule Fallback Parity,
#          Zero-Trainer Serving AST Isolation, and Day 53 Audit CLI Reports
# ==============================================================================

from __future__ import annotations

import json
from pathlib import Path
import time

from fastapi.testclient import TestClient

from app.cli_circuit_breaker import run_day53_circuit_breaker_audit, write_day53_reports
from app.config import Settings
from app.main import create_app
from app.rule_fallback import evaluate_fallback_rules
from app.schemas import FraudDecision, FraudScoreRequest
from app.week7_audit import audit_serving_ast_excludes_training_imports


def test_day53_rule_fallback_ast_zero_trainer_clean() -> None:
    """W7-AUD-01 Guarantee: rule_fallback.py & main.py contain ZERO training imports."""
    app_dir = Path(__file__).resolve().parent.parent / "app"
    violations = audit_serving_ast_excludes_training_imports(
        app_dir,
        target_files=(
            "main.py",
            "onnx_serving.py",
            "shap_explainer.py",
            "kafka_bridge.py",
            "rule_fallback.py",
        ),
    )
    assert violations == [], f"Unexpected forbidden training imports detected: {violations}"


def test_day53_fault_injection_status_and_503_transition() -> None:
    """Confirm /v1/fault/mode toggles cleanly from healthy -> error_503 -> healthy."""
    app = create_app(Settings(environment="test"))
    payload = {
        "transaction_id": "tx-pytest-d53-503",
        "account_id": "acct-pytest-01",
        "amount_cents": 4_500,
        "velocity_5m": 1,
        "velocity_1h": 1,
        "device_trust": "trusted",
    }

    with TestClient(app) as client:
        st0 = client.get("/v1/fault/status")
        assert st0.status_code == 200
        assert st0.json()["mode"] == "healthy"
        assert client.post("/v1/score", json=payload).status_code == 200

        t_err = client.post(
            "/v1/fault/mode",
            json={"mode": "error_503", "delay_ms": 100, "reason": "pytest-503"},
        )
        assert t_err.status_code == 200
        assert t_err.json()["mode"] == "error_503"

        fail_resp = client.post("/v1/score", json=payload)
        assert fail_resp.status_code == 503
        assert fail_resp.headers.get("X-Fault-Mode") == "error_503"

        t_ok = client.post(
            "/v1/fault/mode",
            json={"mode": "healthy", "delay_ms": 0, "reason": "pytest-restored"},
        )
        assert t_ok.status_code == 200
        ok_resp = client.post("/v1/score", json=payload)
        assert ok_resp.status_code == 200
        assert ok_resp.headers.get("X-Fault-Mode") == "healthy"

        snapshot = client.get("/v1/fault/status").json()
        assert snapshot["triggered_503_count"] >= 1
        assert snapshot["healthy_served_count"] >= 2


def test_day53_fault_injection_latency_timeout_stall() -> None:
    """Confirm latency_timeout injects observable asyncio delay for Go context deadline trips."""
    app = create_app(Settings(environment="test"))
    payload = {
        "transaction_id": "tx-pytest-d53-slow",
        "account_id": "acct-pytest-02",
        "amount_cents": 9_900,
        "velocity_5m": 1,
        "velocity_1h": 2,
        "device_trust": "trusted",
    }

    with TestClient(app) as client:
        toggle = client.post(
            "/v1/fault/mode",
            json={"mode": "latency_timeout", "delay_ms": 90, "reason": "pytest-slow"},
        )
        assert toggle.status_code == 200

        t0 = time.perf_counter()
        slow = client.post("/v1/score", json=payload)
        elapsed_ms = (time.perf_counter() - t0) * 1000.0

        assert slow.status_code == 200
        assert elapsed_ms >= 75.0
        assert "latency_timeout" in slow.headers.get("X-Fault-Mode", "")
        assert client.get("/v1/fault/status").json()["triggered_timeout_count"] >= 1


def test_day53_rule_fallback_determinism_matches_go_tiers() -> None:
    """Confirm CLEARED / REVIEW / DECLINED tiers & rule IDs match Go fallback_rules.go 1:1."""
    low = evaluate_fallback_rules(
        FraudScoreRequest(
            transaction_id="tx-rule-low",
            account_id="acct-1",
            amount_cents=4_500,
            velocity_5m=1,
            velocity_1h=1,
            device_trust="trusted",
        )
    )
    assert low.decision == FraudDecision.CLEARED
    assert low.risk_score == 12.0
    assert low.triggered_rules == ["rule_baseline_low_risk_clear"]

    # Day 32 compatibility burst (15 tx/5m, 40 tx/1h)
    burst = evaluate_fallback_rules(
        FraudScoreRequest(
            transaction_id="tx-rule-burst",
            account_id="acct-2",
            amount_cents=12_000,
            velocity_5m=15,
            velocity_1h=40,
            device_trust="trusted",
        )
    )
    assert burst.decision == FraudDecision.REVIEW
    assert burst.risk_score == 75.0
    assert "rule_velocity_5m_burst_ge_10_review" in burst.triggered_rules

    # Cross-border coordinate + untrusted anomaly
    geohop = evaluate_fallback_rules(
        FraudScoreRequest(
            transaction_id="tx-rule-geo",
            account_id="acct-3",
            amount_cents=120_000,
            velocity_5m=1,
            velocity_1h=1,
            device_trust="untrusted",
            ip_latitude=35.6762,
            ip_longitude=139.6503,
        )
    )
    assert geohop.decision == FraudDecision.REVIEW
    assert geohop.risk_score == 82.0
    assert "rule_cross_border_geo_hop_review" in geohop.triggered_rules

    # Critical bot flood (>= 25 tx/5m)
    bot = evaluate_fallback_rules(
        FraudScoreRequest(
            transaction_id="tx-rule-bot",
            account_id="acct-4",
            amount_cents=3_000_000,
            velocity_5m=30,
            velocity_1h=50,
            device_trust="untrusted",
        )
    )
    assert bot.decision == FraudDecision.DECLINED
    assert bot.risk_score == 94.0
    assert "rule_velocity_5m_flood_ge_25_decline" in bot.triggered_rules


def test_day53_cli_audit_and_reports_generation() -> None:
    """Execute full Day 53 audit suite and verify persisted JSON + Markdown artifacts."""
    service_root = Path(__file__).resolve().parent.parent
    report = run_day53_circuit_breaker_audit(sample_requests=30, service_root=service_root)
    assert report.all_passed is True
    assert len(report.stages) == 4
    assert report.latency_metrics["ml_e2e_p99_ms"] < report.sla_budget_ms
    assert report.latency_metrics["self_healed_closed"] is True

    json_path, md_path = write_day53_reports(report, service_root=service_root)
    assert json_path.exists()
    assert md_path.exists()

    parsed = json.loads(json_path.read_text(encoding="utf-8"))
    assert parsed["all_passed"] is True
    md_text = md_path.read_text(encoding="utf-8")
    assert "Fallback to rules on service failure." in md_text
    assert "banner.svg" in md_text and "footer.svg" in md_text
