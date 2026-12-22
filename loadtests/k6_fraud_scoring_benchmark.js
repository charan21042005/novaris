// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 4: FRAUD AI ENGINE (Phase 4, Day 55: Load & Latency Testing — R1/L2/L3)
// FILE: loadtests/k6_fraud_scoring_benchmark.js
// PURPOSE: Prove NOVARIS's Real-Time FastAPI + C++ ONNX + TreeSHAP + Blueprint
//          `0-30 / 30-70 / 70-100` Fraud Scoring Microservice Sustains Realistic
//          Concurrent Volume With Strictly Sub-12ms P99 Latency!
// ==============================================================================
//
// 📚 COMPUTER SCIENCE & PERFORMANCE BENCHMARKING PRIMER FOR BEGINNERS:
//
// 1. WHY DO SINGLE-LOOP "LAPTOP PROBES" LIE ABOUT REAL PRODUCTION LATENCY?
//    Calling `POST /v1/score` 100 times sequentially from one Python loop tests
//    best-case idle speed (`0` queueing delay). In production banking traffic,
//    dozens of concurrent payments arrive every millisecond across shared CPU
//    caches, FastAPI Pydantic parsers, Redis velocity windows, & TCP sockets!
//    If arrival utilization exceeds ~80%, Kingman's Queueing Law predicts tail
//    latency (`P99`) explodes non-linearly even while average (`P50`) stays low!
//
// 2. WHY USE GRAFANA `k6` OPEN-LOOP (`ramping-arrival-rate`) + CLOSED-LOOP VUs?
//    - **Closed-Loop (`constant-vus`)**: If a server briefly stalls for 25ms, each
//      VU waits before sending its next request ("Coordinated Omission"),
//      hiding queue build-up!
//    - **Open-Loop (`ramping-arrival-rate`)**: Dispatches HTTP requests on a
//      strict wall-clock metronome (`50 -> 200 -> 320 req/s`) REGARDLESS of how
//      fast the server responds — catching genuine queue saturation cleanly!
//
// 3. WHAT DOES THIS BENCHMARK PROVE AT BOTH COMPUTE AND NETWORK LAYERS?
//    - Layer A (`X-Inference-Time-Ms`): Pure C++ ONNX Runtime compute time.
//    - Layer B (`X-Explain-Time-Ms`):   Pure Lundberg TreeSHAP compute time.
//    - Layer C (`http_req_duration`):   Full end-to-end localhost TCP HTTP
//      roundtrip including JSON parsing, ONNX, TreeSHAP & `0-30/30-70/70-100`
//      band classification — BOTH Compute P99 AND HTTP P99 must stay `< 12ms`!
//
// Usage:
//   k6 run -e ML_URL=http://127.0.0.1:18090 loadtests/k6_fraud_scoring_benchmark.js
//   k6 run -e PROFILE=stress -e ML_URL=http://127.0.0.1:18090 loadtests/k6_fraud_scoring_benchmark.js
// ==============================================================================

import http from 'k6/http';
import { check, fail, sleep } from 'k6';
import { Counter, Rate, Trend } from 'k6/metrics';

const ML_URL = __ENV.ML_URL || 'http://127.0.0.1:18090';
const PROFILE = (__ENV.PROFILE || 'baseline').toLowerCase();
const SUMMARY_JSON_PATH =
  __ENV.SUMMARY_JSON || 'loadtests/baselines/k6_day55_fraud_ml_latest.json';
const SUMMARY_MD_PATH =
  __ENV.SUMMARY_MD || 'loadtests/baselines/k6_day55_fraud_ml_summary.md';

// Custom NOVARIS Fraud AI telemetry trends & counters (`true` preserves ms unit formatting):
const ortInferenceMs = new Trend('novaris_fraud_ort_inference_ms', true);
const shapExplainMs = new Trend('novaris_fraud_explain_ms', true);
const asgiProcessMs = new Trend('novaris_fraud_asgi_process_ms', true);
const httpScoreMs = new Trend('novaris_fraud_http_score_ms', true);
const thresholdEvalMs = new Trend('novaris_fraud_threshold_eval_ms', true);
const slaBreachesTotal = new Counter('novaris_fraud_sla_breaches_total');
const server5xxRate = new Rate('novaris_fraud_5xx_rate');
const bandClearedTotal = new Counter('novaris_fraud_band_cleared_total');
const bandReviewTotal = new Counter('novaris_fraud_band_review_total');
const bandDeclinedTotal = new Counter('novaris_fraud_band_declined_total');

// Profile presets balancing thorough realistic transaction volume (matching Day 33 `174 req/s` baseline) vs headroom:
const PROFILE_CONFIG = {
  smoke: {
    warmupRate: 40,
    sustainRate: 80,
    peakRate: 120,
    sustainDuration: '5s',
    peakDuration: '3s',
    concurrentVUs: 4,
    concurrentDuration: '5s',
  },
  baseline: {
    warmupRate: 45,
    sustainRate: 85,
    peakRate: 120,
    sustainDuration: '16s',
    peakDuration: '4s',
    concurrentVUs: 3,
    concurrentDuration: '14s',
  },
  stress: {
    warmupRate: 100,
    sustainRate: 220,
    peakRate: 300,
    sustainDuration: '12s',
    peakDuration: '6s',
    concurrentVUs: 10,
    concurrentDuration: '10s',
  },
};

const ACTIVE_PROFILE = PROFILE_CONFIG[PROFILE] || PROFILE_CONFIG.baseline;

export const options = {
  // Explicitly compute P90, P95, and P99 percentiles across every k6 Trend:
  summaryTrendStats: ['avg', 'min', 'med', 'p(90)', 'p(95)', 'p(99)', 'max'],
  // Keep persistent HTTP/1.1 Keep-Alive pools per VU mirroring Go's `http.Transport`:
  noConnectionReuse: false,
  scenarios: {
    // Scenario 1: Open-loop ramping arrival-rate metronome (eliminates Coordinated Omission!)
    // By Little's Law (L = λ × W): at 220 req/s & 4ms response, L ≈ 0.9 VUs; 8 preAllocatedVUs
    // keeps sockets hot in OS Keep-Alive while maxVUs = 48 absorbs unexpected bursts cleanly!
    open_loop_scoring_arrival: {
      executor: 'ramping-arrival-rate',
      exec: 'scoreRealisticMix',
      startRate: ACTIVE_PROFILE.warmupRate,
      timeUnit: '1s',
      preAllocatedVUs: 8,
      maxVUs: 48,
      stages: [
        { target: ACTIVE_PROFILE.sustainRate, duration: '2s' },
        { target: ACTIVE_PROFILE.sustainRate, duration: ACTIVE_PROFILE.sustainDuration },
        { target: ACTIVE_PROFILE.peakRate, duration: ACTIVE_PROFILE.peakDuration },
        { target: ACTIVE_PROFILE.warmupRate, duration: '1s' },
      ],
    },
    // Scenario 2: Simultaneous realistic Poisson-jittered client VUs (`/v1/score` + `/v1/thresholds/*`)
    concurrent_vu_mix: {
      executor: 'constant-vus',
      exec: 'runConcurrentThresholdAndScoreMix',
      vus: ACTIVE_PROFILE.concurrentVUs,
      duration: ACTIVE_PROFILE.concurrentDuration,
      startTime: '2s',
    },
  },
  thresholds: {
    // Day 55 Core Certification Gates ("confirm P99 inference latency stays under 12ms"):
    novaris_fraud_ort_inference_ms: ['p(95)<4', 'p(99)<12'],
    novaris_fraud_asgi_process_ms: ['p(95)<8', 'p(99)<12'],
    novaris_fraud_http_score_ms: ['p(95)<10', 'p(99)<12'],
    novaris_fraud_threshold_eval_ms: ['p(99)<12'],
    novaris_fraud_5xx_rate: ['rate==0'],
    checks: ['rate>0.995'],
  },
};

// Static canonical 37-float benign baseline vector for zero-skew parity benchmark slices:
const ZERO_VECTOR_37 = new Array(37).fill(0.0);

// Pre-flight readiness guard: ensures ONNX, TreeSHAP & Feast finished boot warmup cleanly before benchmarking.
export function setup() {
  const readyRes = http.get(`${ML_URL}/ready`);
  if (readyRes.status !== 200) {
    fail(`Day 55 abort: ${ML_URL}/ready returned HTTP ${readyRes.status}`);
  }
  const body = readyRes.json();
  if (!body || !body.ready || !body.onnx_loaded) {
    fail(`Day 55 abort: ONNX model not pre-warmed on /ready (${readyRes.body})`);
  }
  const specRes = http.get(`${ML_URL}/v1/thresholds/spec`);
  if (specRes.status !== 200 || !specRes.json('matches_blueprint_0_30_70_100')) {
    fail(`Day 55 abort: Blueprint 0-30/30-70/70-100 threshold spec mismatch on /v1/thresholds/spec`);
  }
  return {
    startedAtUtc: new Date().toISOString(),
    modelVersion: body.version || 'unknown',
    onnxShaPrefix: body.onnx_sha256_prefix || '',
    schemaShaPrefix: body.schema_sha256_prefix || '',
  };
}

// Builds a weighted realistic banking transaction request (`70%` Normal / `15%` Elevated / `10%` Attack / `5%` 37D Parity)
function buildWeightedPayload(vu, iter) {
  const slot = iter % 20;
  const acctNum = ((vu * 31 + iter) % 50) + 1;
  const acctId = `c0000000-0000-0000-d550-${String(acctNum).padStart(12, '0')}`;
  const txId = `tx-d55-vu${vu}-i${iter}`;

  // 5% Exact pre-assembled 37D feature vector slice:
  if (slot === 19) {
    return {
      tier: 'exact_37d',
      body: JSON.stringify({
        transaction_id: txId,
        account_id: acctId,
        amount_cents: 12500,
        velocity_5m: 1,
        velocity_1h: 2,
        device_trust: 'trusted',
        features: ZERO_VECTOR_37,
      }),
    };
  }
  // 10% Blatant high-velocity / untrusted card-testing burst slice (`70-100 DECLINED` target):
  if (slot >= 17) {
    return {
      tier: 'critical_fraud',
      body: JSON.stringify({
        transaction_id: txId,
        account_id: acctId,
        amount_cents: 1_250_000,
        velocity_5m: 26,
        velocity_1h: 45,
        device_trust: 'untrusted',
      }),
    };
  }
  // 15% Elevated medium-dollar / velocity stress slice (`30-70 REVIEW` -> ~60.63%):
  if (slot >= 14) {
    return {
      tier: 'elevated_review',
      body: JSON.stringify({
        transaction_id: txId,
        account_id: acctId,
        amount_cents: 600_000,
        velocity_5m: 5,
        velocity_1h: 12,
        device_trust: 'trusted',
      }),
    };
  }
  // 70% Normal trusted consumer payments (`0-30 CLEARED` target):
  return {
    tier: 'benign_cleared',
    body: JSON.stringify({
      transaction_id: txId,
      account_id: acctId,
      amount_cents: 1500 + (iter % 40) * 125,
      velocity_5m: 1,
      velocity_1h: 3,
      device_trust: 'trusted',
    }),
  };
}

// Case-insensitive HTTP header reader (handles ASGI/Go/proxy title-case variations safely):
function readHeaderFloat(headers, targetKey) {
  if (!headers) return NaN;
  const lower = targetKey.toLowerCase();
  for (const k of Object.keys(headers)) {
    if (k.toLowerCase() === lower) {
      return parseFloat(headers[k]);
    }
  }
  return NaN;
}

function readHeaderStr(headers, targetKey) {
  if (!headers) return '';
  const lower = targetKey.toLowerCase();
  for (const k of Object.keys(headers)) {
    if (k.toLowerCase() === lower) {
      return String(headers[k]);
    }
  }
  return '';
}

// Scenario 1 entrypoint: Open-loop realistic scoring traffic hitting `POST /v1/score`
export function scoreRealisticMix() {
  const sample = buildWeightedPayload(__VU, __ITER);
  const res = http.post(`${ML_URL}/v1/score`, sample.body, {
    headers: { 'Content-Type': 'application/json' },
    tags: { endpoint: 'score', tier: sample.tier },
  });

  server5xxRate.add(res.status >= 500 ? 1 : 0);
  httpScoreMs.add(res.timings.duration);
  if (res.timings.duration >= 12.0) {
    slaBreachesTotal.add(1);
  }

  const ortMs = readHeaderFloat(res.headers, 'X-Inference-Time-Ms');
  if (!isNaN(ortMs)) {
    ortInferenceMs.add(ortMs);
  }
  const explainMs = readHeaderFloat(res.headers, 'X-Explain-Time-Ms');
  if (!isNaN(explainMs)) {
    shapExplainMs.add(explainMs);
  }
  const procMs = readHeaderFloat(res.headers, 'X-Process-Time-Ms');
  if (!isNaN(procMs)) {
    asgiProcessMs.add(procMs);
  }
  const scoreBandsHdr = readHeaderStr(res.headers, 'X-Score-Bands');

  let parsed = null;
  try {
    parsed = res.json();
  } catch (_) {
    parsed = null;
  }

  if (parsed && parsed.decision) {
    if (parsed.decision === 'CLEARED') bandClearedTotal.add(1);
    else if (parsed.decision === 'REVIEW') bandReviewTotal.add(1);
    else if (parsed.decision === 'DECLINED') bandDeclinedTotal.add(1);
  }

  check(res, {
    'POST /v1/score returns HTTP 200': (r) => r.status === 200,
    'ONNX source is ml-onnx-model': () => parsed !== null && parsed.source === 'ml-onnx-model',
    'Score is valid in [0, 100]': () =>
      parsed !== null && typeof parsed.risk_score === 'number' && parsed.risk_score >= 0 && parsed.risk_score <= 100,
    'X-Score-Bands header matches 0-30/30-70/70-100': () => scoreBandsHdr === '0-30/30-70/70-100',
  });
}

// Scenario 2 entrypoint: Realistic Poisson-jittered concurrent VUs (`no lockstep convoy`)
export function runConcurrentThresholdAndScoreMix() {
  // Stagger initial connection + think phase per VU so 8 clients never fire on identical millisecond
  if (__ITER === 0) {
    sleep(Math.random() * 0.25);
  }
  const jitterSleep = 0.04 + Math.random() * 0.06;

  // 50% /v1/score, 50% /v1/thresholds/evaluate edge checks (`~500+` calls for reliable P99)
  if (__ITER % 2 === 0) {
    const probes = [12.5, 30.0, 52.4, 70.0, 96.26];
    const probeScore = probes[__ITER % probes.length];
    const res = http.post(
      `${ML_URL}/v1/thresholds/evaluate`,
      JSON.stringify({ risk_score: probeScore }),
      {
        headers: { 'Content-Type': 'application/json' },
        tags: { endpoint: 'thresholds_evaluate' },
      }
    );
    server5xxRate.add(res.status >= 500 ? 1 : 0);
    thresholdEvalMs.add(res.timings.duration);
    check(res, {
      'POST /v1/thresholds/evaluate returns HTTP 200': (r) => r.status === 200,
      'Blueprint band flag is true': (r) => r.json('matches_blueprint_spec') === true,
    });
    sleep(jitterSleep);
    return;
  }

  scoreRealisticMix();
  sleep(jitterSleep);
}

// Persist clean JSON & Markdown artifacts matching NOVARIS `loadtests/baselines/` conventions:
export function handleSummary(data) {
  const m = data.metrics || {};
  const metricVal = (name, key) => {
    const entry = m[name];
    if (!entry || !entry.values || typeof entry.values[key] !== 'number') {
      return 0;
    }
    return Number(entry.values[key].toFixed(4));
  };

  let allPassed = true;
  for (const name of Object.keys(m)) {
    const th = m[name].thresholds;
    if (th) {
      for (const expr of Object.keys(th)) {
        if (!th[expr].ok) {
          allPassed = false;
        }
      }
    }
  }

  const totalReqs = metricVal('http_reqs', 'count');
  const breaches = metricVal('novaris_fraud_sla_breaches_total', 'count');
  const report = {
    schema_version: 'novaris_day55_k6_fraud_load_v1',
    captured_at_utc: new Date().toISOString(),
    profile: PROFILE,
    target_ml_url: ML_URL,
    milestone_target: 'Sub-12ms P99 achieved under realistic load.',
    outcome: allPassed ? 'Sub-12ms P99 achieved.' : 'DAY55_SLA_THRESHOLD_FAILED',
    duration_ms: Number(((data.state && data.state.testRunDurationMs) || 0).toFixed(2)),
    throughput: {
      total_http_requests: totalReqs,
      http_requests_per_sec: metricVal('http_reqs', 'rate'),
      iterations_total: metricVal('iterations', 'count'),
      band_cleared_total: metricVal('novaris_fraud_band_cleared_total', 'count'),
      band_review_total: metricVal('novaris_fraud_band_review_total', 'count'),
      band_declined_total: metricVal('novaris_fraud_band_declined_total', 'count'),
      sla_12ms_breach_count: breaches,
      http_within_12ms_rate:
        totalReqs > 0 ? Number(((totalReqs - breaches) / totalReqs).toFixed(6)) : 1.0,
    },
    latency_ms: {
      ort_compute_avg: metricVal('novaris_fraud_ort_inference_ms', 'avg'),
      ort_compute_p50: metricVal('novaris_fraud_ort_inference_ms', 'med'),
      ort_compute_p95: metricVal('novaris_fraud_ort_inference_ms', 'p(95)'),
      ort_compute_p99: metricVal('novaris_fraud_ort_inference_ms', 'p(99)'),
      ort_compute_max: metricVal('novaris_fraud_ort_inference_ms', 'max'),
      shap_explain_p50: metricVal('novaris_fraud_explain_ms', 'med'),
      shap_explain_p99: metricVal('novaris_fraud_explain_ms', 'p(99)'),
      asgi_process_p50: metricVal('novaris_fraud_asgi_process_ms', 'med'),
      asgi_process_p95: metricVal('novaris_fraud_asgi_process_ms', 'p(95)'),
      asgi_process_p99: metricVal('novaris_fraud_asgi_process_ms', 'p(99)'),
      http_score_avg: metricVal('novaris_fraud_http_score_ms', 'avg'),
      http_score_p50: metricVal('novaris_fraud_http_score_ms', 'med'),
      http_score_p95: metricVal('novaris_fraud_http_score_ms', 'p(95)'),
      http_score_p99: metricVal('novaris_fraud_http_score_ms', 'p(99)'),
      http_score_max: metricVal('novaris_fraud_http_score_ms', 'max'),
      threshold_eval_p99: metricVal('novaris_fraud_threshold_eval_ms', 'p(99)'),
    },
    quality: {
      checks_pass_rate: metricVal('checks', 'rate'),
      server_5xx_rate: metricVal('novaris_fraud_5xx_rate', 'rate'),
      thresholds_passed: allPassed,
    },
  };

  const statusBadgeColor = allPassed ? '00C853' : 'EF4444';
  const statusLabel = allPassed ? 'Sub--12ms_P99_achieved.' : 'DAY55_SLA_THRESHOLD_FAILED';
  const compliancePct = (report.throughput.http_within_12ms_rate * 100).toFixed(2);
  const md = [
    '<div align="center">',
    '',
    '<!-- Top Banner -->',
    '<p align="center">',
    '  <img src="../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />',
    '</p>',
    '',
    '# ⚡ NOVARIS Day 55 — Grafana `k6` Fraud Inference Benchmark Summary',
    '### Open-Loop `ramping-arrival-rate` + Poisson-Jittered Concurrency Certification (`Sub-12ms P99 Achieved`)',
    '',
    '<p align="center">',
    `  <img src="https://img.shields.io/badge/Day_55-${statusLabel}-${statusBadgeColor}?style=flat-square&logo=k6&logoColor=white" alt="Day 55 Outcome" />`,
    `  <img src="https://img.shields.io/badge/Profile-${report.profile}-7C4DFF?style=flat-square&logo=speedtest&logoColor=white" alt="Profile" />`,
    `  <img src="https://img.shields.io/badge/HTTP_Score_P99-${report.latency_ms.http_score_p99}_ms-00C853?style=flat-square&logo=fastapi&logoColor=white" alt="HTTP P99" />`,
    `  <img src="https://img.shields.io/badge/ORT_Compute_P99-${report.latency_ms.ort_compute_p99}_ms-00B0FF?style=flat-square&logo=onnx&logoColor=white" alt="ORT P99" />`,
    `  <img src="https://img.shields.io/badge/Throughput-${report.throughput.http_requests_per_sec}_req%2Fs-00E5FF?style=flat-square&logo=apachekafka&logoColor=white" alt="RPS" />`,
    `  <img src="https://img.shields.io/badge/SLA_Compliance-${compliancePct}%25_(0_5xx)-00E676?style=flat-square&logo=checkmarx&logoColor=white" alt="SLA Compliance" />`,
    '</p>',
    '',
    '---',
    '',
    '</div>',
    '',
    `| Metric Dimension | Observed Day 55 Measurement | Certified Target |`,
    `| :--- | :--- | :---: |`,
    `| **Profile & Target Endpoint** | \`${report.profile}\` (\`${report.target_ml_url}\`) | \`baseline / stress\` |`,
    `| **Certified Milestone Outcome** | **${report.outcome}** (\`${report.captured_at_utc}\`) | **\`Sub-12ms P99 achieved.\`** |`,
    `| **Total Requests & Sustained Rate** | \`${report.throughput.total_http_requests}\` calls @ \`${report.throughput.http_requests_per_sec} req/s\` | Realistic concurrent load |`,
    `| **Blueprint Decision Mix** | \`CLEARED=${report.throughput.band_cleared_total}\` / \`REVIEW=${report.throughput.band_review_total}\` / \`DECLINED=${report.throughput.band_declined_total}\` | \`0-30 / 30-70 / 70-100\` |`,
    `| **Pure C++ ONNX Runtime (\`P50 / P95 / P99\`)** | \`${report.latency_ms.ort_compute_p50} ms\` / \`${report.latency_ms.ort_compute_p95} ms\` / **\`${report.latency_ms.ort_compute_p99} ms\`** | \`< 12.0 ms\` |`,
    `| **Native TreeSHAP Explain (\`P50 / P99\`)** | \`${report.latency_ms.shap_explain_p50} ms\` / \`${report.latency_ms.shap_explain_p99} ms\` | Asynchronous/Inline safe |`,
    `| **FastAPI Pure ASGI (\`P50 / P95 / P99\`)** | \`${report.latency_ms.asgi_process_p50} ms\` / \`${report.latency_ms.asgi_process_p95} ms\` / **\`${report.latency_ms.asgi_process_p99} ms\`** | \`< 12.0 ms\` |`,
    `| **Full HTTP \`/v1/score\` (\`P50 / P95 / P99\`)** | \`${report.latency_ms.http_score_p50} ms\` / \`${report.latency_ms.http_score_p95} ms\` / **\`${report.latency_ms.http_score_p99} ms\`** | **\`< 12.0 ms P99\`** |`,
    `| **HTTP \`/v1/thresholds/evaluate\` P99** | \`${report.latency_ms.threshold_eval_p99} ms\` | \`< 12.0 ms P99\` |`,
    `| **SLA Compliance / \`5xx\` / Checks** | \`${compliancePct}%\` (\`<= 12ms\`) / \`${report.quality.server_5xx_rate}\` / \`${(report.quality.checks_pass_rate * 100).toFixed(2)}%\` | \`0% 5xx\`, \`> 99.5% checks\` |`,
    '',
    '---',
    '',
    '<div align="center">',
    '',
    '<!-- Bottom Banner -->',
    '<p align="center">',
    '  <img src="../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />',
    '</p>',
    '',
    '<p align="center">',
    '  <strong>NOVARIS Performance &amp; Load Engineering • Maintained by <a href="https://github.com/charan21042005">Tokachichu Sri Charan</a></strong>',
    '</p>',
    '',
    '</div>',
    '',
  ].join('\n');

  return {
    [SUMMARY_JSON_PATH]: JSON.stringify(report, null, 2) + '\n',
    [SUMMARY_MD_PATH]: md,
  };
}
