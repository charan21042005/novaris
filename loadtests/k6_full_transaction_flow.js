// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// DAY 33 DELIVERABLE: Repeatable Full-Transaction-Flow k6 Load Script (Lab L2 + L3)
// FILE: loadtests/k6_full_transaction_flow.js
// ==============================================================================
//
// 📚 BEGINNER COMPUTER SCIENCE GUIDE — MOVING FROM AD-HOC SCRIPTS TO REPEATABLE BASELINES:
//
// 1. WHAT MAKES THIS SCRIPT DIFFERENT FROM EARLIER AD-HOC SCRIPTS?
//    Earlier scripts (`k6_hotwallet_load.js`, `k6_concurrent_settlement.js`) fired isolated
//    POST `/v1/payments` calls inside simple VU sleep loops without saving reproducible
//    artifacts. Day 33 upgrades NOVARIS into an enterprise-grade load setup:
//      a) Lifecycle Setup/Teardown Gates (`setup()` / `teardown()`): Verifies `/healthz`
//         and service metadata cleanly before launching virtual users.
//      b) Full Multi-Step Transaction Journey (`group()` telemetry isolation):
//           - Step 01 (`01_Initiate_Payment`): Signed JWT + HMAC-SHA256 + Idempotency POST `/v1/payments`
//           - Step 02 (`02_Verify_Idempotent_Replay`): Replays 10% of settlements with the SAME
//             Idempotency-Key, proving Layer-4 returns `Idempotent-Replayed: true` + identical
//             `transaction_id` with zero double-charging!
//           - Step 03 (`03_Query_Velocity_Features`): Polls `GET /v1/features/velocity` proving
//             Day 20/25 sliding-window velocity tracking keeps pace under concurrent traffic!
//      c) Open-Loop Profiles (`-e PROFILE=smoke|baseline|stress|soak`): Parameterized arrival
//         rates preventing Coordinated Omission so P95/P99 latency numbers remain strictly honest.
//      d) Automated Baseline Snapshot Saving (`handleSummary(data)`): Emits deterministic JSON
//         and Markdown baseline reports to disk so every subsequent Day 34-42 change is
//         scientifically compared against today's captured Day 33 baseline!
//
// 2. USAGE EXAMPLES:
//      k6 run loadtests/k6_full_transaction_flow.js
//      k6 run -e PROFILE=baseline -e GATEWAY_URL=http://127.0.0.1:8080 loadtests/k6_full_transaction_flow.js
//      k6 run -e PROFILE=stress -e HOT_WALLET=true loadtests/k6_full_transaction_flow.js
// ==============================================================================

import http from 'k6/http';
import { check, group, fail } from 'k6';
import { Counter, Rate, Trend } from 'k6/metrics';
import {
  selectProfileConfig,
  generateUUIDv4,
  pickAccountId,
  buildSignedPaymentHeaders,
} from './lib/novaris_auth.js';

// ==============================================================================
// RUNTIME ENVIRONMENT CONFIGURATION
// ==============================================================================
const BASE_URL = __ENV.GATEWAY_URL || 'http://127.0.0.1:8080';
const PROFILE_NAME = __ENV.PROFILE || 'baseline';
const PROCESSING_MODE = __ENV.PROCESSING_MODE || 'event-driven'; // 'event-driven' or 'direct-call'
const HOT_WALLET = (__ENV.HOT_WALLET || 'false').toLowerCase() === 'true';
const ACCOUNT_POOL = parseInt(__ENV.ACCOUNT_POOL || '100', 10);
const REPLAY_SAMPLE_RATE = parseFloat(__ENV.REPLAY_SAMPLE_RATE || '0.10'); // 10% verify replay deduplication
const HMAC_SECRET = __ENV.HMAC_SECRET || 'novaris_insecure_dev_hmac_secret_change_in_production_2026';
const JWT_SECRET = __ENV.JWT_SECRET || 'novaris_dev_super_secret_signing_key_2026_do_not_use_in_prod';

const SUMMARY_JSON_PATH = __ENV.SUMMARY_JSON || 'loadtests/baselines/k6_baseline_latest.json';
const SUMMARY_MD_PATH = __ENV.SUMMARY_MD || 'loadtests/baselines/k6_baseline_summary.md';

const activeProfile = selectProfileConfig(PROFILE_NAME);

// ==============================================================================
// CUSTOM DISTRIBUTED PAYMENT TELEMETRY METRICS
// ==============================================================================
const fullFlowDurationMs = new Trend('novaris_full_flow_duration_ms', true);
const paymentPostMs = new Trend('novaris_payment_post_ms', true);
const idempotentReplayMs = new Trend('novaris_idempotent_replay_ms', true);
const velocityQueryMs = new Trend('novaris_velocity_query_ms', true);

const paymentsSucceeded = new Counter('novaris_payments_succeeded_total');
const idempotentReplaysVerified = new Counter('novaris_idempotent_replays_verified_total');
const velocityQueriesVerified = new Counter('novaris_velocity_queries_verified_total');
const rateLimited429 = new Counter('novaris_rate_limited_429_total');
const unexpected5xxErrors = new Rate('novaris_http_5xx_error_rate');

// Tell k6 to classify both 200 OK (settled/initiated) and 429 (defensive burst shedding)
// OR 409 (hot-wallet OCC conflict) appropriately while strictly zero-tolerancing 5xx crashes.
http.setResponseCallback(http.expectedStatuses(200, 202, 409, 429));

function buildScenarioDefinition(profile) {
  if (profile.executor === 'ramping-arrival-rate') {
    return {
      executor: 'ramping-arrival-rate',
      startRate: profile.startRate,
      timeUnit: '1s',
      preAllocatedVUs: profile.preAllocatedVUs,
      maxVUs: profile.maxVUs,
      stages: profile.stages,
    };
  }
  return {
    executor: 'constant-arrival-rate',
    rate: profile.rate,
    timeUnit: '1s',
    duration: profile.duration,
    preAllocatedVUs: profile.preAllocatedVUs,
    maxVUs: profile.maxVUs,
  };
}

// ==============================================================================
// k6 TEST OPTIONS & SLA QUALITY GATES
// ==============================================================================
export const options = {
  scenarios: {
    novaris_full_transaction_flow: buildScenarioDefinition(activeProfile),
  },
  thresholds: {
    // End-to-end multi-step transaction workflow latency bounds:
    'novaris_full_flow_duration_ms': [
      `p(95)<${activeProfile.p95MsLimit}`,
      `p(99)<${activeProfile.p99MsLimit}`,
    ],
    // Strict zero-tolerance for HTTP 5xx Internal Server Errors:
    'novaris_http_5xx_error_rate': ['rate==0'],
    // >99% contract assertions must succeed cleanly:
    'checks': [`rate>${activeProfile.minCheckRate}`],
    // Ensure real payments & velocity queries actually executed (prevents silent empty runs):
    'novaris_payments_succeeded_total': ['count>=10'],
    'novaris_velocity_queries_verified_total': ['count>=10'],
  },
  summaryTrendStats: ['min', 'avg', 'med', 'p(90)', 'p(95)', 'p(99)', 'max'],
};

// ==============================================================================
// LIFECYCLE STAGE 1: SETUP (Pre-Flight Readiness Verification)
// ==============================================================================
export function setup() {
  const healthRes = http.get(`${BASE_URL}/healthz`, {
    tags: { endpoint: 'healthz', phase: 'setup' },
  });

  const healthy = check(healthRes, {
    'setup /healthz status is 200': (r) => r.status === 200,
    'setup /healthz body status healthy': (r) => {
      try {
        const body = JSON.parse(r.body);
        return body.status === 'ok' || body.status === 'healthy';
      } catch (_) {
        return false;
      }
    },
  });

  if (!healthy) {
    fail(
      `Pre-flight /healthz readiness check failed against ${BASE_URL} (status=${healthRes.status}). Aborting load run cleanly.`
    );
  }

  return {
    startedAtUTC: new Date().toISOString(),
    profile: activeProfile.name,
    description: activeProfile.description,
    gatewayUrl: BASE_URL,
    processingMode: PROCESSING_MODE,
    hotWallet: HOT_WALLET,
  };
}

// ==============================================================================
// VIRTUAL USER WORKFLOW: FULL END-TO-END TRANSACTION FLOW
// ==============================================================================
export default function () {
  const flowStartMs = Date.now();

  const senderAccountID = pickAccountId(__VU, __ITER, HOT_WALLET, ACCOUNT_POOL);
  const recipientID = 'c0000000-0000-0000-0000-000000000002';
  const idempotencyKey = generateUUIDv4();

  const rawBody = JSON.stringify({
    amount_cents: 1500 + ((__ITER % 25) * 100), // $15.00 - $39.00 deterministic spread
    recipient: recipientID,
    currency: 'USD',
  });

  let primaryRes = null;
  let settledTxID = '';

  // ----------------------------------------------------------------------------
  // STEP 1: Initiate Payment Through 5-Layer Gateway Defense Perimeter
  // ----------------------------------------------------------------------------
  group('01_Initiate_Payment', function () {
    const headers = buildSignedPaymentHeaders({
      merchantId: senderAccountID,
      role: 'merchant_admin',
      jwtSecret: JWT_SECRET,
      hmacSecret: HMAC_SECRET,
      rawBody: rawBody,
      idempotencyKey: idempotencyKey,
      processingMode: PROCESSING_MODE,
    });

    primaryRes = http.post(`${BASE_URL}/v1/payments`, rawBody, {
      headers: headers,
      tags: { endpoint: 'payments_initiate' },
    });

    paymentPostMs.add(primaryRes.timings.duration);
    unexpected5xxErrors.add(primaryRes.status >= 500 ? 1 : 0);

    const initOK = check(primaryRes, {
      'payment status valid (200/409/429)': (r) =>
        r.status === 200 || r.status === 409 || r.status === 429,
      'payment has no 5xx crash': (r) => r.status < 500,
    });

    if (initOK && primaryRes.status === 200) {
      paymentsSucceeded.add(1);
      try {
        const parsed = JSON.parse(primaryRes.body);
        settledTxID = parsed.transaction_id || '';
      } catch (_) {
        settledTxID = '';
      }
    } else if (primaryRes && primaryRes.status === 429) {
      rateLimited429.add(1);
    }
  });

  // ----------------------------------------------------------------------------
  // STEP 2: Verify Idempotent Network-Retry Deduplication (10% sampled on 200 OK)
  // ----------------------------------------------------------------------------
  // Proves Layer-4 Idempotency returns identical transaction_id & Idempotent-Replayed: true
  // even under concurrent load bursts, without creating duplicate ledger debits!
  if (primaryRes && primaryRes.status === 200 && settledTxID !== '' && Math.random() < REPLAY_SAMPLE_RATE) {
    group('02_Verify_Idempotent_Replay', function () {
      const replayHeaders = buildSignedPaymentHeaders({
        merchantId: senderAccountID,
        role: 'merchant_admin',
        jwtSecret: JWT_SECRET,
        hmacSecret: HMAC_SECRET,
        rawBody: rawBody,
        idempotencyKey: idempotencyKey, // Intentionally reuse exact same Idempotency-Key!
        processingMode: PROCESSING_MODE,
      });

      const replayRes = http.post(`${BASE_URL}/v1/payments`, rawBody, {
        headers: replayHeaders,
        tags: { endpoint: 'payments_replay' },
      });

      idempotentReplayMs.add(replayRes.timings.duration);
      unexpected5xxErrors.add(replayRes.status >= 500 ? 1 : 0);

      const replayOK = check(replayRes, {
        'replay status is 200 or 429': (r) => r.status === 200 || r.status === 429,
        'replay preserves identical transaction_id': (r) => {
          if (r.status === 429) return true;
          try {
            const parsed = JSON.parse(r.body);
            return parsed.transaction_id === settledTxID;
          } catch (_) {
            return false;
          }
        },
        'replay attaches Idempotent-Replayed header': (r) => {
          if (r.status === 429) return true;
          return r.headers['Idempotent-Replayed'] === 'true';
        },
      });

      if (replayOK && replayRes.status === 200) {
        idempotentReplaysVerified.add(1);
      }
    });
  }

  // ----------------------------------------------------------------------------
  // STEP 3: Query Real-Time Sliding-Window Fraud Velocity Store
  // ----------------------------------------------------------------------------
  // Connects Day 20/25 Redis velocity state with live gateway traffic so Day 33 benchmarks
  // reflect read+write cache pressure across the full transaction path.
  if (primaryRes && primaryRes.status === 200) {
    group('03_Query_Velocity_Features', function () {
      const velRes = http.get(
        `${BASE_URL}/v1/features/velocity?account_id=${encodeURIComponent(senderAccountID)}&window=5m`,
        { tags: { endpoint: 'features_velocity' } }
      );

      velocityQueryMs.add(velRes.timings.duration);
      unexpected5xxErrors.add(velRes.status >= 500 ? 1 : 0);

      const velOK = check(velRes, {
        'velocity status is 200': (r) => r.status === 200,
        'velocity payload contains count': (r) => {
          try {
            const parsed = JSON.parse(r.body);
            return typeof parsed.count === 'number' && parsed.count >= 1;
          } catch (_) {
            return false;
          }
        },
      });

      if (velOK) {
        velocityQueriesVerified.add(1);
      }
    });
  }

  fullFlowDurationMs.add(Date.now() - flowStartMs);
}

// ==============================================================================
// LIFECYCLE STAGE 3: HANDLE SUMMARY (Capture & Save Baseline Artifacts!)
// ==============================================================================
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
  const totalHTTPReqs = metricCount(data, 'http_reqs');
  const httpRPS = metricVal(data, 'http_reqs', 'rate');
  const iterRPS = metricVal(data, 'iterations', 'rate');
  const checkPassRate = metricVal(data, 'checks', 'rate');
  const testRunDurationMs =
    data.state && typeof data.state.testRunDurationMs === 'number'
      ? Number(data.state.testRunDurationMs.toFixed(2))
      : 0;

  let allThresholdsPassed = true;
  const thresholdSummary = {};
  if (data.metrics) {
    for (const name of Object.keys(data.metrics)) {
      const m = data.metrics[name];
      if (m && m.thresholds) {
        thresholdSummary[name] = {};
        for (const expr of Object.keys(m.thresholds)) {
          const ok = Boolean(m.thresholds[expr].ok);
          thresholdSummary[name][expr] = ok;
          if (!ok) {
            allThresholdsPassed = false;
          }
        }
      }
    }
  }

  const baselineRecord = {
    schema_version: 'novaris_day33_k6_baseline_v1',
    captured_at_utc: capturedAt,
    outcome: 'Baseline latency/throughput captured.',
    profile: activeProfile.name,
    profile_description: activeProfile.description,
    target_gateway_url: BASE_URL,
    processing_mode: PROCESSING_MODE,
    hot_wallet_mode: HOT_WALLET,
    duration_ms: testRunDurationMs,
    throughput: {
      total_http_requests: totalHTTPReqs,
      http_requests_per_sec: httpRPS,
      full_flow_iterations_total: metricCount(data, 'iterations'),
      full_flow_iterations_per_sec: iterRPS,
      payments_succeeded_total: metricCount(data, 'novaris_payments_succeeded_total'),
      idempotent_replays_verified: metricCount(data, 'novaris_idempotent_replays_verified_total'),
      velocity_queries_verified: metricCount(data, 'novaris_velocity_queries_verified_total'),
      rate_limited_429_total: metricCount(data, 'novaris_rate_limited_429_total'),
    },
    latency_ms: {
      http_req_duration: {
        min: metricVal(data, 'http_req_duration', 'min'),
        avg: metricVal(data, 'http_req_duration', 'avg'),
        p50: metricVal(data, 'http_req_duration', 'med'),
        p90: metricVal(data, 'http_req_duration', 'p(90)'),
        p95: metricVal(data, 'http_req_duration', 'p(95)'),
        p99: metricVal(data, 'http_req_duration', 'p(99)'),
        max: metricVal(data, 'http_req_duration', 'max'),
      },
      payment_post_ms: {
        avg: metricVal(data, 'novaris_payment_post_ms', 'avg'),
        p50: metricVal(data, 'novaris_payment_post_ms', 'med'),
        p95: metricVal(data, 'novaris_payment_post_ms', 'p(95)'),
        p99: metricVal(data, 'novaris_payment_post_ms', 'p(99)'),
      },
      velocity_query_ms: {
        avg: metricVal(data, 'novaris_velocity_query_ms', 'avg'),
        p50: metricVal(data, 'novaris_velocity_query_ms', 'med'),
        p95: metricVal(data, 'novaris_velocity_query_ms', 'p(95)'),
        p99: metricVal(data, 'novaris_velocity_query_ms', 'p(99)'),
      },
      full_flow_duration_ms: {
        avg: metricVal(data, 'novaris_full_flow_duration_ms', 'avg'),
        p50: metricVal(data, 'novaris_full_flow_duration_ms', 'med'),
        p95: metricVal(data, 'novaris_full_flow_duration_ms', 'p(95)'),
        p99: metricVal(data, 'novaris_full_flow_duration_ms', 'p(99)'),
      },
    },
    quality: {
      checks_pass_rate: checkPassRate,
      thresholds_passed: allThresholdsPassed,
      thresholds: thresholdSummary,
    },
  };

  const mdLines = [
    `# NOVARIS Day 33 — Captured Grafana k6 Load Baseline Report`,
    ``,
    `- **Captured At (UTC):** \`${capturedAt}\``,
    `- **Profile:** \`${activeProfile.name}\` (${activeProfile.description})`,
    `- **Target Gateway:** \`${BASE_URL}\` (Mode: \`${PROCESSING_MODE}\` | Hot-Wallet: \`${HOT_WALLET}\`)`,
    `- **Outcome Status:** ${allThresholdsPassed ? '**PASSED — Baseline latency/throughput captured.**' : '**THRESHOLD BREACH DETECTED**'}`,
    ``,
    `## Throughput Summary`,
    `| Metric | Observed Value |`,
    `| :--- | :---: |`,
    `| Total HTTP Requests | \`${totalHTTPReqs}\` |`,
    `| HTTP Throughput (RPS) | \`${httpRPS} req/s\` |`,
    `| Full-Flow Throughput | \`${iterRPS} flows/s\` |`,
    `| Payments Succeeded | \`${baselineRecord.throughput.payments_succeeded_total}\` |`,
    `| Idempotent Replays Verified | \`${baselineRecord.throughput.idempotent_replays_verified}\` |`,
    `| Velocity Queries Verified | \`${baselineRecord.throughput.velocity_queries_verified}\` |`,
    `| Checks Pass Rate | \`${(checkPassRate * 100).toFixed(2)}%\` |`,
    ``,
    `## Latency Percentiles (Milliseconds)`,
    `| Stage / Metric | Avg | P50 (Median) | P90 | P95 | P99 | Max |`,
    `| :--- | :---: | :---: | :---: | :---: | :---: | :---: |`,
    `| **All HTTP Requests (\`http_req_duration\`)** | ${baselineRecord.latency_ms.http_req_duration.avg} | ${baselineRecord.latency_ms.http_req_duration.p50} | ${baselineRecord.latency_ms.http_req_duration.p90} | **${baselineRecord.latency_ms.http_req_duration.p95}** | **${baselineRecord.latency_ms.http_req_duration.p99}** | ${baselineRecord.latency_ms.http_req_duration.max} |`,
    `| **\`POST /v1/payments\`** | ${baselineRecord.latency_ms.payment_post_ms.avg} | ${baselineRecord.latency_ms.payment_post_ms.p50} | - | **${baselineRecord.latency_ms.payment_post_ms.p95}** | ${baselineRecord.latency_ms.payment_post_ms.p99} | - |`,
    `| **\`GET /v1/features/velocity\`** | ${baselineRecord.latency_ms.velocity_query_ms.avg} | ${baselineRecord.latency_ms.velocity_query_ms.p50} | - | **${baselineRecord.latency_ms.velocity_query_ms.p95}** | ${baselineRecord.latency_ms.velocity_query_ms.p99} | - |`,
    `| **Full Multi-Step Flow** | ${baselineRecord.latency_ms.full_flow_duration_ms.avg} | ${baselineRecord.latency_ms.full_flow_duration_ms.p50} | - | **${baselineRecord.latency_ms.full_flow_duration_ms.p95}** | ${baselineRecord.latency_ms.full_flow_duration_ms.p99} | - |`,
    ``,
  ];

  const stdoutBanner =
    `\n================================================================================\n` +
    `  NOVARIS • DAY 33 GRAFANA k6 FULL-FLOW BASELINE CAPTURED\n` +
    `================================================================================\n` +
    `  Profile:              ${activeProfile.name}\n` +
    `  Duration:             ${(testRunDurationMs / 1000).toFixed(2)}s\n` +
    `  HTTP Throughput:      ${httpRPS} req/s (${totalHTTPReqs} total HTTP calls)\n` +
    `  Full-Flow Throughput: ${iterRPS} flows/s\n` +
    `  HTTP Latency (ms):    P50=${baselineRecord.latency_ms.http_req_duration.p50} | P95=${baselineRecord.latency_ms.http_req_duration.p95} | P99=${baselineRecord.latency_ms.http_req_duration.p99}\n` +
    `  Saved JSON Artifact:  ${SUMMARY_JSON_PATH}\n` +
    `  Saved MD Artifact:    ${SUMMARY_MD_PATH}\n` +
    `  SLA Gates Passed:     ${allThresholdsPassed}\n` +
    `================================================================================\n`;

  return {
    stdout: stdoutBanner,
    [SUMMARY_JSON_PATH]: JSON.stringify(baselineRecord, null, 2),
    [SUMMARY_MD_PATH]: mdLines.join('\n'),
  };
}
