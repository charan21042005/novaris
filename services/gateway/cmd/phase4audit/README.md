<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# NOVARIS Phase 4 Capstone Audit CLI (`cmd/phase4audit`)

<p align="center">
  <img src="https://img.shields.io/badge/Phase_4_Capstone-COMPLETED_(Sub--12ms_P99)-00C853?style=flat-square&logo=onnx&logoColor=white" alt="Phase 4 Capstone" />
  <img src="https://img.shields.io/badge/Milestone-Day_56_Sign--Off-00E5FF?style=flat-square&logo=target&logoColor=white" alt="Day 56" />
  <img src="https://img.shields.io/badge/Outcome-Fraud_AI_engine_complete.-00E676?style=flat-square&logo=checkmarx&logoColor=white" alt="Outcome" />
</p>

</div>

Certifies all **5 official Phase 4 Project Requirements** and the **Day 56 Milestone Target (`Sub-12ms model inference latency under synthetic load`)** across the live polyglot Go Gateway $\leftrightarrow$ Python FastAPI/ONNX/SHAP/Feast/Kafka boundary:

1. **`P4-GO-01`**: FastAPI `/ready` (`onnx=true`, `shap=true`, `feast=true`), SHAP `additivity_error < 1e-4`, & Blueprint `0-30 / 30-70 / 70-100` score bands.
2. **`P4-GO-02`**: Open-loop Keep-Alive Go burst (`600` calls @ `120 req/s`, `4` workers) verifying ORT P99, ASGI P99 & Go TCP P99 strictly `< 12.0 ms`.
3. **`P4-GO-03`**: Kafka `/v1/kafka/score-enriched` routing (`novaris.tx.declined`) & Go `ResilientFraudScorer` CircuitBreaker endurance (`0/60` fallbacks).
4. **`P4-GO-04`**: Sealed Grafana `k6` Day 55/56 HTTP baseline (`loadtests/baselines/k6_day55_fraud_ml_latest.json`, `HTTP P99 < 12ms`, `0% 5xx`).
5. **`P4-GO-05`**: Published [`ADR-0018`](../../../../docs/adr/0018-phase4-capstone-signoff-and-phase5-observability-blueprint.md) locking Phase 4 lessons & Weeks 9–10 Observability blueprint.

```bash
go run ./services/gateway/cmd/phase4audit -ml-url http://127.0.0.1:18090
go run ./services/gateway/cmd/phase4audit -ml-url http://127.0.0.1:18090 -json
go test -v ./services/gateway/cmd/phase4audit/...
```

---

<div align="center">

<!-- Bottom Banner -->
<p align="center">
  <img src="../../../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

<p align="center">
  <strong>NOVARIS Phase 4 Audit CLI • Maintained by <a href="https://github.com/charan21042005">Tokachichu Sri Charan</a></strong>
</p>

</div>
