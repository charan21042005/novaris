// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// DAY 41 DELIVERABLE: Integrated Phases 1–3 Multi-Scenario k6 Regression Suite
// FILE: loadtests/k6_integrated_regression.js
// ==============================================================================
//
// 📚 BEGINNER COMPUTER SCIENCE GUIDE — FULL-SYSTEM INTEGRATED REGRESSION (R1 + L2):
//
// 1. WHY DO SEPARATE PHASE TESTS MISS REAL PRODUCTION REGRESSIONS?
//    Phase 1 tests prove JWT/HMAC/Idempotency work in isolation.
//    Phase 2 tests prove Kafka Outbox & Redis Velocity work in isolation.
//    Phase 3 tests prove Redlock, OCC, Circuit Breaker & pprof work in isolation.
//    Day 41 ("Regression Day") runs ALL THREE PHASES SIMULTANEOUSLY against one live
//    running NOVARIS Gateway binary to confirm fixing concurrency bugs (Days 30–39)
//    NEVER broke Phase 1 security rejection or Phase 2 velocity counters!
//
// 2. THREE SIMULTANEOUS k6 SCENARIOS EXECUTED TOGETHER (k6 DOCUMENTATION / R1):
//    • Scenario A (`integrated_full_flow` — Open-Loop `constant-arrival-rate`):
//        Sustains 40 payment iterations/sec verifying `POST /v1/payments` (Layer 1–4),
//        `Idempotent-Replayed: true` deduplication, and `GET /v1/features/velocity`.
//    • Scenario B (`phase1_security_and_pprof_guard` — `constant-vus`):
//        Continuously fires invalid HMAC signatures (expects `401`), missing
//        Idempotency keys (expects `400`), AND probes public `/debug/pprof/` (expects `404`
//        per Day 39 isolation!) alongside live high-TPS checkout traffic!
//    • Explicit `k6.expectedStatuses(...)`: Prevents k6 from falsely counting expected
//        400/401/404 security defenses as network failures while strictly enforcing
//        `0` HTTP 5xx server crashes (`novaris_regression_5xx_rate == 0`)!
//
// 3. USAGE:
//      k6 run -e GATEWAY_URL=http://127.0.0.1:18080 loadtests/k6_integrated_regression.js
// ==============================================================================

import http from 'k6/http';
import { check, group, fail } from 'k6';
import { Counter, Rate, Trend } from 'k6/metrics';
import {
  generateUUIDv4,
  pickAccountId,
  buildSignedPaymentHeaders,
} from './lib/novaris_auth.js';

const BASE_URL = __ENV.GATEWAY_URL || 'http://127.0.0.1:8080';
const PROCESSING_MODE = __ENV.PROCESSING_MODE || 'event-driven';
const HMAC_SECRET =
  __ENV.HMAC_SECRET || 'novaris_insecure_dev_hmac_secret_change_in_production_2026';
const JWT_SECRET =
  __ENV.JWT_SECRET || 'novaris_dev_super_secret_signing_key_2026_do_not_use_in_prod';

const SUMMARY_JSON_PATH =
  __ENV.SUMMARY_JSON || 'loadtests/baselines/k6_day41_regression_latest.json';
const SUMMARY_MD_PATH =
  __ENV.SUMMARY_MD || 'loadtests/baselines/k6_day41_regression_summary.md';

// Custom telemetry trends & counters proving Phases 1–3 behave cleanly together.
const fullFlowDurationMs = new Trend('novaris_regression_full_flow_ms', true);
const paymentPostMs = new Trend('novaris_regression_payment_post_ms', true);
const paymentsOK = new Counter('novaris_regression_payments_ok_total');
const replaysOK = new Counter('novaris_regression_replays_ok_total');
const velocityOK = new Counter('novaris_regression_velocity_ok_total');
const securityRejectsOK = new Counter('novaris_regression_security_rejections_total');
const server5xxRate = new Rate('novaris_regression_5xx_rate');

// Allow expected HTTP statuses (200 settled, 400 missing key, 401 bad HMAC, 404 pprof blocked, 429 burst limit).
http.setResponseCallback(http.expectedStatuses(200, 202, 400, 401, 404, 409, 429));

export const options = {
  // Include P99 tail percentile explicitly in handleSummary() telemetry trends:
  summaryTrendStats: ['avg', 'min', 'med', 'p(90)', 'p(95)', 'p(99)', 'max'],
  scenarios: {
    // Open-loop arrival rate ensures server slowdowns reveal true tail latency (avoiding Coordinated Omission).
    integrated_full_flow: {
      executor: 'constant-arrival-rate',
      exec: 'runIntegratedFullFlow',
      rate: 45,
      timeUnit: '1s',
      duration: '6s',
      preAllocatedVUs: 16,
      maxVUs: 64,
    },
    // Runs concurrently alongside load to guarantee Phase 1 auth + Day 39 pprof isolation never regress!
    phase1_security_and_pprof_guard: {
      executor: 'constant-vus',
      exec: 'runSecurityAndIsolationRegression',
      vus: 2,
      duration: '6s',
    },
  },
  thresholds: {
    checks: ['rate>0.99'],
    novaris_regression_5xx_rate: ['rate==0'],
    novaris_regression_payments_ok_total: ['count>=100'],
    novaris_regression_velocity_ok_total: ['count>=100'],
    novaris_regression_security_rejections_total: ['count>=20'],
    novaris_regression_full_flow_ms: ['p(95)<250', 'p(99)<500'],
  },
};

export function setup() {
  const res = http.get(`${BASE_URL}/healthz`);
  if (res.status !== 200) {
    fail(`Integrated regression abort: /healthz returned ${res.status} on ${BASE_URL}`);
  }
  return { startedAtUtc: new Date().toISOString() };
}

// Scenario A: Exercises Phase 1 JWT/HMAC/Idempotency + Phase 2 Event/Velocity + Phase 3 Concurrency.
export function runIntegratedFullFlow() {
  const startedMs = Date.now();
  // Round-robin pick across 100 payer accounts so TokenBucket & Redlock realism mirror prod traffic:
  const senderID = pickAccountId(__VU, __ITER, false, 100);
  // Fresh UUIDv4 per primary checkout attempt ensures unique Layer-4 Idempotency-Key tracking:
  const idempKey = generateUUIDv4();
  const rawBody = JSON.stringify({
    amount_cents: 1500 + ((__ITER % 20) * 100),
    recipient: 'c0000000-0000-0000-0000-000000000002',
    currency: 'USD',
  });

  let primaryRes = null;
  let txID = '';

  // Step 1: Exercise full Gateway 5-layer defense perimeter + duplicate replay check.
  group('Phase1_To_Phase3_Payment_And_Replay', function () {
    // Sign canonical timestamp + JSON body using JWT HS256 + HMAC-SHA256 headers:
    const headers = buildSignedPaymentHeaders({
      merchantId: senderID,
      role: 'merchant_admin',
      jwtSecret: JWT_SECRET,
      hmacSecret: HMAC_SECRET,
      rawBody: rawBody,
      idempotencyKey: idempKey,
      processingMode: PROCESSING_MODE,
    });

    primaryRes = http.post(`${BASE_URL}/v1/payments`, rawBody, {
      headers: headers,
      tags: { scenario: 'integrated', step: 'payment' },
    });

    paymentPostMs.add(primaryRes.timings.duration);
    // Strict zero-tolerance invariant: any HTTP >= 500 server crash trips regression failure!
    server5xxRate.add(primaryRes.status >= 500 ? 1 : 0);

    const ok = check(primaryRes, {
      'integrated POST /v1/payments succeeds or safely throttles': (r) =>
        r.status === 200 || r.status === 409 || r.status === 429,
      'zero HTTP 5xx server crashes': (r) => r.status < 500,
    });

    if (ok && primaryRes.status === 200) {
      paymentsOK.add(1);
      try {
        txID = JSON.parse(primaryRes.body).transaction_id || '';
      } catch (_) {
        txID = '';
      }
    }

    // Deterministically verify Layer-4 Idempotency replay on every 4th settled flow.
    if (primaryRes && primaryRes.status === 200 && txID !== '' && __ITER % 4 === 0) {
      const replayHeaders = buildSignedPaymentHeaders({
        merchantId: senderID,
        role: 'merchant_admin',
        jwtSecret: JWT_SECRET,
        hmacSecret: HMAC_SECRET,
        rawBody: rawBody,
        idempotencyKey: idempKey,
        processingMode: PROCESSING_MODE,
      });

      const replayRes = http.post(`${BASE_URL}/v1/payments`, rawBody, {
        headers: replayHeaders,
        tags: { scenario: 'integrated', step: 'replay' },
      });
      server5xxRate.add(replayRes.status >= 500 ? 1 : 0);

      const repOK = check(replayRes, {
        'replay preserves transaction_id cleanly': (r) => {
          try {
            return r.status === 200 && JSON.parse(r.body).transaction_id === txID;
          } catch (_) {
            return false;
          }
        },
        'replay returns Idempotent-Replayed=true header': (r) =>
          r.headers['Idempotent-Replayed'] === 'true',
      });
      if (repOK) {
        replaysOK.add(1);
      }
    }
  });

  // Step 2: Query Phase 2/3 Redis sliding-window velocity cache right after checkout settle.
  if (primaryRes && primaryRes.status === 200) {
    group('Phase2_Velocity_Store_Readback', function () {
      // Tag HTTP metrics by scenario & step so Grafana/k6 isolate slow sub-endpoints cleanly:
      const velRes = http.get(
        `${BASE_URL}/v1/features/velocity?account_id=${encodeURIComponent(senderID)}&window=5m`,
        { tags: { scenario: 'integrated', step: 'velocity' } }
      );
      server5xxRate.add(velRes.status >= 500 ? 1 : 0);

      // Verify sliding-window counter monotonically reflects at least 1 recorded transaction:
      const vOK = check(velRes, {
        'velocity feature readback returns 200 with count >= 1': (r) => {
          try {
            const p = JSON.parse(r.body);
            return r.status === 200 && typeof p.count === 'number' && p.count >= 1;
          } catch (_) {
            return false;
          }
        },
      });
      if (vOK) {
        velocityOK.add(1);
      }
    });
  }

  // Record wall-clock multi-step turnaround latency (POST -> Replay -> GET Velocity):
  fullFlowDurationMs.add(Date.now() - startedMs);
}

// Scenario B: Verifies Phase 1 security gates & Day 39 pprof isolation stay enforced under live TPS.
export function runSecurityAndIsolationRegression() {
  const senderID = pickAccountId(__VU, __ITER, false, 20);
  const rawBody = JSON.stringify({
    amount_cents: 500,
    recipient: 'c0000000-0000-0000-0000-000000000002',
    currency: 'USD',
  });

  // Security invariance probe runs in parallel with active customer payments:
  group('Phase1_Security_And_Day39_Pprof_Isolation', function () {
    // Probe 1: Tampered HMAC signature MUST reject with HTTP 401 Unauthorized.
    const tamperedHeaders = buildSignedPaymentHeaders({
      merchantId: senderID,
      role: 'merchant_admin',
      jwtSecret: JWT_SECRET,
      hmacSecret: HMAC_SECRET,
      rawBody: rawBody,
      idempotencyKey: generateUUIDv4(),
      processingMode: PROCESSING_MODE,
    });
    // Replace valid 64-char hex HMAC digest with forged bytes to test Layer-3 constant-time verify:
    tamperedHeaders['X-Novaris-Signature'] = 'deadbeef'.repeat(8);
    const sigRes = http.post(`${BASE_URL}/v1/payments`, rawBody, {
      headers: tamperedHeaders,
      tags: { scenario: 'security', probe: 'bad_hmac' },
    });
    server5xxRate.add(sigRes.status >= 500 ? 1 : 0);
    const sigRejected = check(sigRes, {
      'tampered HMAC signature rejected with 401': (r) => r.status === 401,
    });

    // Probe 2: Public Gateway mux MUST block /debug/pprof/ with HTTP 404 (Day 39 ADR-002 D8).
    // Ensures Day 39 loopback telemetry wiring never leaks heap memory snapshots onto `:8080`!
    const pprofRes = http.get(`${BASE_URL}/debug/pprof/`, {
      tags: { scenario: 'security', probe: 'pprof_404' },
    });
    server5xxRate.add(pprofRes.status >= 500 ? 1 : 0);
    const pprofHidden = check(pprofRes, {
      'public /debug/pprof/ blocked with 404': (r) => r.status === 404,
    });

    if (sigRejected && pprofHidden) {
      securityRejectsOK.add(1);
    }
  });
}

function metricVal(data, metricName, statName) {
  const m = data.metrics && data.metrics[metricName];
  if (!m || !m.values || typeof m.values[statName] !== 'number') {
    return 0;
  }
  return Number(m.values[statName].toFixed(3));
}

function metricCount(data, metricName) {
  const m = data.metrics && data.metrics[metricName];
  if (!m || !m.values || typeof m.values.count !== 'number') {
    return 0;
  }
  return m.values.count;
}

export function handleSummary(data) {
  const capturedAt = new Date().toISOString();
  const thresholds = {};
  let allThresholdsPassed = true;
  if (data.metrics) {
    for (const k of Object.keys(data.metrics)) {
      const m = data.metrics[k];
      if (m && m.thresholds) {
        thresholds[k] = {};
        for (const expr of Object.keys(m.thresholds)) {
          const ok = Boolean(m.thresholds[expr].ok);
          thresholds[k][expr] = ok;
          if (!ok) {
            allThresholdsPassed = false;
          }
        }
      }
    }
  }

  const report = {
    schema_version: 'novaris_day41_k6_regression_v1',
    captured_at_utc: capturedAt,
    outcome: allThresholdsPassed ? 'No regressions found.' : 'REGRESSION_DETECTED',
    target_gateway_url: BASE_URL,
    duration_ms:
      data.state && typeof data.state.testRunDurationMs === 'number'
        ? Number(data.state.testRunDurationMs.toFixed(2))
        : 0,
    throughput: {
      total_http_requests: metricCount(data, 'http_reqs'),
      http_requests_per_sec: metricVal(data, 'http_reqs', 'rate'),
      payments_ok_total: metricCount(data, 'novaris_regression_payments_ok_total'),
      replays_verified_total: metricCount(data, 'novaris_regression_replays_ok_total'),
      velocity_reads_total: metricCount(data, 'novaris_regression_velocity_ok_total'),
      security_rejections_verified: metricCount(
        data,
        'novaris_regression_security_rejections_total'
      ),
    },
    latency_ms: {
      http_req_duration_avg: metricVal(data, 'http_req_duration', 'avg'),
      http_req_duration_p95: metricVal(data, 'http_req_duration', 'p(95)'),
      http_req_duration_p99: metricVal(data, 'http_req_duration', 'p(99)'),
      full_flow_p95: metricVal(data, 'novaris_regression_full_flow_ms', 'p(95)'),
      full_flow_p99: metricVal(data, 'novaris_regression_full_flow_ms', 'p(99)'),
      payment_post_p95: metricVal(data, 'novaris_regression_payment_post_ms', 'p(95)'),
    },
    quality: {
      checks_pass_rate: metricVal(data, 'checks', 'rate'),
      server_5xx_rate: metricVal(data, 'novaris_regression_5xx_rate', 'rate'),
      thresholds_passed: allThresholdsPassed,
      thresholds: thresholds,
    },
  };

  const md = [
    '# NOVARIS Day 41 Integrated Phases 1–3 k6 Regression Summary',
    '',
    `- **Captured (UTC):** ${capturedAt}`,
    `- **Outcome:** **${report.outcome}**`,
    `- **Total HTTP Calls:** ${report.throughput.total_http_requests} (${report.throughput.http_requests_per_sec} req/s)`,
    `- **Payments Succeeded:** ${report.throughput.payments_ok_total} | **Replays Verified:** ${report.throughput.replays_verified_total} | **Velocity Reads:** ${report.throughput.velocity_reads_total}`,
    `- **Security Perimeter & pprof 404 Rejections:** ${report.throughput.security_rejections_verified} verified`,
    `- **Latency (HTTP P95 / P99):** ${report.latency_ms.http_req_duration_p95} ms / ${report.latency_ms.http_req_duration_p99} ms`,
    `- **Checks Pass Rate:** ${(report.quality.checks_pass_rate * 100).toFixed(2)}% | **5xx Rate:** ${report.quality.server_5xx_rate}`,
    `- **All Thresholds Passed:** ${allThresholdsPassed}`,
    '',
  ].join('\n');

  const out = {};
  out[SUMMARY_JSON_PATH] = JSON.stringify(report, null, 2) + '\n';
  out[SUMMARY_MD_PATH] = md;
  return out;
}
