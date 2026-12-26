<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# 📓 NOVARIS Fraud AI Notebooks (`/services/fraud-ml/notebooks`)
### Interactive Human-Readable Jupyter Notebooks Accompanying Production Pipeline Modules (Day 44+)

<p align="center">
  <img src="https://img.shields.io/badge/Phase_1_Capstone-COMPLETED_(100%25_Verified)-00C853?style=flat-square&logo=checkbox&logoColor=white" alt="Phase 1 Capstone" />
  <img src="https://img.shields.io/badge/Phase_2_Capstone-COMPLETED_(100%25_Verified)-00E676?style=flat-square&logo=apachekafka&logoColor=white" alt="Phase 2 Capstone" />
  <img src="https://img.shields.io/badge/Phase_3_Capstone-COMPLETED_(10x_Zero_Race)-00E676?style=flat-square&logo=shield&logoColor=white" alt="Phase 3 Capstone" />
  <img src="https://img.shields.io/badge/Phase_5-Day_61_SHAP_Triage_Visualized_(162_PNGs)-00E5FF?style=flat-square&logo=jupyter&logoColor=white" alt="Day 61 Notebook" />
  <img src="https://img.shields.io/badge/Dataset-Kaggle_creditcard.csv_(284%2C807_Txns)-FF6D00?style=flat-square&logo=kaggle&logoColor=white" alt="Kaggle Dataset" />
</p>

---

</div>

## 📌 Directory Overview

This folder holds clean, plain-Python **Jupyter Notebooks (`.ipynb`)** with simple **line-by-line beginner `#` comments**, **162 multi-panel Matplotlib/Seaborn PNG visualizations**, and live executed cell outputs mirroring our modular production ML pipeline (`../app/`) for step-by-step interactive walkthroughs, beginner exploration, and visual verification against [`../data/creditcard.csv`](../data/README.md).

### Notebook Index

| Notebook | Curriculum Day | What It Walks Through Step-by-Step | Embedded Visuals | Link |
| :--- | :---: | :--- | :---: | :---: |
| **`day44_fraud_eda.ipynb`** | **Day 44** | Clean human-style Python textbook walkthrough (`23` cells / `11` code cells) covering `creditcard.csv` (`284,807` rows), missing/duplicate checks (`1,081` duplicates), `< 1%` class imbalance (`577.9:1`), `Amount`/`Time` skew, parametric vs. rank statistics (`Cohen's d`, `Welch's t`, `Pearson r`, `Spearman rho`, `Single-Feature ROC-AUC`, `Cliff's delta`, `KS`), and the Accuracy Paradox proof (`DummyClassifier` vs. balanced `LogisticRegression`) | **3 Multi-Panel PNGs** (`Visual 4A`, `6A`, `7A`) | [`day44_fraud_eda.ipynb`](./day44_fraud_eda.ipynb) |
| **`day45_feature_engineering.ipynb`** | **Day 45** | Human-readable walkthrough (`13` cells / `6` code cells) of Kaggle deduplication (`283,726` rows), `amount_log1p` skew compression (`16.98 -> 0.16`), cyclical `23:59 <-> 00:01` cosine continuity (`0.9999`), zero training-serving skew parity (`max_abs_diff = 0.0`), Haversine NYC $\to$ Tokyo geo-hops, and Phase 2 Redis ZSET velocity windows | **2 Multi-Panel PNGs** (`Visual 1A`, `3A`) | [`day45_feature_engineering.ipynb`](./day45_feature_engineering.ipynb) |
| **`day46_xgboost_baseline.ipynb`** | **Day 46** | End-to-end XGBoost baseline notebook (`13` cells / `6` code cells) benchmarking `Dummy`, `Balanced Logistic`, `XGBoost Default` (`P=0.9339`, `R=0.7958`, `PR-AUC=0.8452`), & `XGBoost Weighted`, `ADR-0011` threshold sweeps, and Top-10 Split Gain features | **2 Multi-Panel PNGs** (`Visual 2A`, `3A`) | [`day46_xgboost_baseline.ipynb`](./day46_xgboost_baseline.ipynb) |
| **`day47_onnx_export_parity.ipynb`** | **Day 47** | Step-by-step `.onnx` compilation (`13` cells / `6` code cells), `onnx.checker` inspection, standalone `onnxruntime` C++ scoring (`<= 1e-5` parity, `0` flips across `85,118` holdout rows), `~2.2x` `.onnx` compression, and single-row C++ speedup vs Python XGBoost | **2 Multi-Panel PNGs** (`Visual 3A`, `3B`) | [`day47_onnx_export_parity.ipynb`](./day47_onnx_export_parity.ipynb) |
| **`day48_onnx_http_serving.ipynb`** | **Day 48** | Pre-warmed FastAPI `_lifespan` SHA-256 boot gate (`13` cells / `6` code cells, `/ready` `503 -> 200`), Go Gateway & real Kaggle HTTP scoring with `xgboost` unloaded (`0 MB`), live `X-Inference-Time-Ms` telemetry, and `ADR-0011` policy band plot | **2 Multi-Panel PNGs** (`Visual 3A`, `3B`) | [`day48_onnx_http_serving.ipynb`](./day48_onnx_http_serving.ipynb) |
| **`day49_week7_review_stability.ipynb`** | **Day 49** | Interactive 6-stage Week 7 Stability & Spaced Recall review (`15` cells / `7` code cells): AST zero-training check (`xgboost=0`), Accuracy Paradox + FP collapse (`2,255 -> 8`), `85,118`-row `0.50/0.70/0.90` ONNX parity scatter + ECDF, 37D Feast/ZSET/Haversine physics, `.onnx` compression (`2.24x`) & Day 50 Go Circuit-Breaker SLA headroom | **5 Multi-Panel PNGs** (`Visual 1A`–`5A`) | [`day49_week7_review_stability.ipynb`](./day49_week7_review_stability.ipynb) |
| **`day50_shap_explainability.ipynb`** | **Day 50** | Exact Lundberg TreeSHAP notebook (`23` cells / `10` code cells): Fraud `row541` vs Legit `row0` Waterfalls, Global Mean `\|SHAP\|` vs Gain, `18,500`-element parity scatter (`2.75e-6`), `250`-req HTTP ECDF (`<12ms`), SHAP Beeswarm + `V14 × V17` dependence, Sigmoid `dp/dz` + Axiom 4 Grouping, 3-mode API attribution residuals, cumulative log-odds decision paths + concentration violin & SHAP co-firing correlation heatmap | **9 Multi-Panel PNGs** (`Figures 1–9`) | [`day50_shap_explainability.ipynb`](./day50_shap_explainability.ipynb) |
| **`day51_feast_feature_store.ipynb`** | **Day 51** | Canonical Feast Feature Store walkthrough (`23` cells / `10` code cells): `apply`/`materialize`, `37D` offline=online identity (`0.0e+00` skew), Point-in-Time AS-OF anti-leakage, `@on_demand_feature_view` UDF + Go Payer Heatmap, downstream ONNX+TreeSHAP parity, `14.34ms -> 0.86ms` SLA caching, class-conditional KS boxplots, $S^1$ diurnal circle & `40`-row decision confusion matrix | **9 Multi-Panel PNGs** (`Figures 1–9`) | [`day51_feast_feature_store.ipynb`](./day51_feast_feature_store.ipynb) |
| **`day52_kafka_integration.ipynb`** | **Day 52** | Event-driven Kafka <-> ONNX+TreeSHAP walkthrough (`22` cells / `10` code cells): `novaris.tx.enriched -> fraud_cleared / fraud_reviews / declined` cuts, Murmur2 `1,500`-account partition balance + zero-split heatmap, `<12ms` latency ECDF, TreeSHAP attribution waterfalls, 503 CircuitBreaker drill, Little's Law scaling, poison-pill anti-HoL queue, Bayes threshold EV & Welford+PSI drift monitors | **9 Multi-Panel PNGs** (`Figures 1–9`) | [`day52_kafka_integration.ipynb`](./day52_kafka_integration.ipynb) |
| **`day53_circuit_breaker_wiring.ipynb`** | **Day 53** | Interactive Circuit Breaker & Rule Fallback walkthrough (`31` cells / `15` code cells): 60-step `CLOSED -> OPEN -> HALF_OPEN -> CLOSED` trace, C++ ONNX vs OPEN fail-fast ECDF, 2D Trusted vs Untrusted rule surface, Little's Law concurrency shield, live `/v1/fault/mode` chaos test + $p^k$ recovery, outage economics, Go 5-layer waterfall, Go<->Python parity matrix, 150-tx signal split, Pollaczek-Khinchine $M/G/1$ variance clipping, real ONNX+Feast sigmoid vs surrogate rules, gray-failure circular ring buffer, adversarial smurfing caps & `500 -> 25k TPS` scaling | **14 Multi-Panel PNGs** (`Figures 1–14`) | [`day53_circuit_breaker_wiring.ipynb`](./day53_circuit_breaker_wiring.ipynb) |
| **`day54_threshold_tuning.ipynb`** | **Day 54** | Model Tuning & Blueprint Threshold Calibration walkthrough (`49` cells / `21` code cells): `sklearn` PR-AUC (`0.8452`) vs ROC skew illusion, threshold sweep (`1..99`), `0-30/30-70/70-100` operational funnel vs Legacy `70/90`, log score histograms, Brier (`0.000373`) reliability + Murphy BSS (`77.58%`), 4-cutoff confusion matrices, `$EV$` + Chow (1970) optimal loss surface, analyst queue sizing, `0` XGB vs ONNX flips, TreeSHAP band anatomy, Day 46–47 Spaced Recall latency benchmark, `scale_pos_weight=599` logit distortion, live `/v1/thresholds/*` ECDF, `544x` Lift, SQL transition matrix, `KS` CDF + Log-Odds geometry, `500`-resample Bootstrap `PR-AUC` CI + `Beta(7.5,5.5)` Review posterior, USD Amount anatomy, & Day 53 Circuit Breaker + Visa `VAMP` ceiling | **20 Multi-Panel PNGs** (`Figures 1–20`) | [`day54_threshold_tuning.ipynb`](./day54_threshold_tuning.ipynb) |
| **`day55_load_latency_benchmark.ipynb`** | **Day 55** | Load & Latency Inference Benchmarking walkthrough (`43` cells / `20` code cells, `novaris-fraud-ml` kernel): real Grafana `k6` multi-layer quantile bar & mix (`n=2,551`, `HTTP P99=9.2388ms`), 5-stage Windows optimization waterfall (`238.70ms -> 5.3984ms / 9.2388ms`), live in-process ASGI sweep (`c=1, 4, 8, 16`: `Max ASGI P99=1.6441ms`), ECDF + log-CCDF tail survival, Kingman's VUT hockey-stick & Little's Law heat grid ($\rho=29.65\%$), `P50..P99.9` percentile ladder, 3-path payload fidelity (`gateway`/`raw-tabular`/`37D`), ONNX `intra_op=1 vs 2 vs 4` contention, cold-start vs warm `_lifespan`, cross-route P99, CPython `gc.freeze()` Gen-2 spikes (`152.90ms -> 1.19ms`), `40x` concurrent band determinism (`std=0.0`), `cli_load_bench` cross-tool proof (`c=16: 356.4 req/s`, `c=32: 283.8 req/s`), cumulative Phase 4 trajectory, Universal Scalability Law (`USL`) fit & multi-pod `10k TPS` sizing, Coordinated Omission simulation + Wilson 95% CI, Prometheus `histogram_quantile` error & Apdex (`T=6ms`), ML timeout recall decay + KS canary bootstrap gate, fan-out amplifier `1-(1-p)^N` & SPC trace, & `TIME_WAIT` exhaustion vs Keep-Alive budget | **20 Multi-Panel PNGs** (`Visuals 1–20`) | [`day55_load_latency_benchmark.ipynb`](./day55_load_latency_benchmark.ipynb) |
| **`day56_phase4_capstone.ipynb`** | **Day 56** | Unified Phase 4 Capstone Sign-Off visual notebook (`42` cells, `novaris-fraud-ml` kernel): `P4-CAP-01..06` certification matrix, `From Memory` live `CLEARED` vs `DECLINED` TreeSHAP log-odds comparison (`1.51e-14`), `Explain` `cutoff 5..99` Precision/Recall/Queue curve, Feast `0.00e+00` 37D skew identity, Kafka `Murmur2` partition split & topic routing, live `/v1/fault/mode` 503->200 breaker drill, `Do` live `k6` (`9.5443ms`) P99 ladder, `c=1,8,16` ASGI sweep (`3.7388ms`) + `40x` determinism (`std=0.0`), `2.24x` `.onnx` compression & Little/Kingman health, `71` tests & `117` PNG progression, additive Weeks 7–8 stack `<12ms`, Weeks 9–10 Observability blueprint readiness, Chow 3-zone Bayes dollar cost & Brier skill, SHAP $dp/dz = p(1-p)$ Jacobian + `/v1/explain` `37D` top-8 waterfall, Feast `AS-OF` anti-leakage timeline + diurnal $S^1$ circle, `evaluate_fallback_rules` lattice heatmap & recall preservation, Coordinated Omission shockwave + Binomial power curve (`n=50 vs 2,538`), Kingman VUT hockey-stick ($\rho=20.3\%$) + 12-hop amplifier, K8s HPA sizing (`1k..15k TPS`) + `2,000`-Boot 95% P99 CI, & 6-Axis Phase 4 Maturity Hexagon | **20 Multi-Panel PNGs** (`Visuals 1–20`) | [`day56_phase4_capstone.ipynb`](./day56_phase4_capstone.ipynb) |
| **`day60_ops_telemetry_visualization.ipynb`** | **Day 60** | Phase 5 Ops Dashboard EDA & Telemetry Encyclopedia (`44` cells, `20` Visuals matching Days 55–56): 30s burst TPS stacked bars + spline, nearest-rank `P50/P95/P99` vs `12.0ms` SLA, histogram + Gaussian KDE, EWMA `alpha=0.10/0.25/0.50`, verdict donut + USD exposure, bounded 100-row ring safety, ECDF + tail survival CCDF, `O(1)` ring vs `copy(s[1:])` (`3.7k->11.2k msgs/s`), Vite `echarts/core` `-49%` tree-shake audit, DOM SVG vs `1`-node Canvas `16.67ms` budget, trimodal latency mixture (`Fallback+ONNX+Redis`), Poisson PMF & quiet-second padding, Kingman $G/G/1$ utilization knee, Gaussian `3-sigma` vs heavy-tail `P99` failure, early Verdict `PSI` drift, `O(1)` Page-Hinkley jump detector, hysteresis `SlaBreachDetector`, `rAF` 60Hz coalescing, HiDPI `DPR` RAM + Stevens' Power Law, & verified scorecard | **20 Multi-Panel PNGs** (`Visuals 1–20`) | [`day60_ops_telemetry_visualization.ipynb`](./day60_ops_telemetry_visualization.ipynb) |
| **`day61_analyst_triage_shap_ui.ipynb`** | **Day 61** | Phase 5 Analyst SHAP Triage & Spaced Recall (`52` cells, `25` Visuals, `novaris-fraud-ml` kernel): real Lundberg exact TreeSHAP `phi_0 + sum(phi_j) == z` waterfall (`V14`, `amount_to_day44_median_ratio`, `V17`), Sigmoid Jacobian `dp/dz = p(1-p)` non-linearity (`1.63% -> 54.6%`), Days 50–51 Feast offline=online `0.0e+00` skew + Point-in-Time anti-leakage, `REVIEW [30, 70)` vs `DECLINED [70, 100]` band density & Chow Bayes analyst capacity sizing, Apache ECharts diverging horizontal bar layout vs table fidelity, `fraud_reviews` human-in-the-loop label yield (`CONFIRMED_FRAUD`/`FALSE_POSITIVE`), Shannon Mutual Information `I(X_j;Y)`, XGBoost Taylor `h = p(1-p)` leaf scores `w*`, hand-traced 2-split `EXTEND/UNWIND` proof, `M/M/c` `5,000 TPS` analyst staffing knee, HiDPI ZRender footprint, & Day 61 Go/Vite/Vitest scorecard | **25 Multi-Panel PNGs** (`Visuals 1–25`) | [`day61_analyst_triage_shap_ui.ipynb`](./day61_analyst_triage_shap_ui.ipynb) |

```powershell
# Open directly in VS Code / Jupyter (ensure optional plotting deps matplotlib & seaborn are installed in .venv)
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"
.\.venv\Scripts\pip.exe install matplotlib seaborn
code .\notebooks\day44_fraud_eda.ipynb
```

---

<div align="center">

<!-- Bottom Banner -->
<p align="center">
  <img src="../../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

<p align="center">
  <strong>NOVARIS Fraud AI Interactive Notebooks • Maintained by <a href="https://github.com/charan21042005">Tokachichu Sri Charan</a></strong>
</p>

</div>
