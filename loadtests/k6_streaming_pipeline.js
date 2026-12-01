// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// LOAD TESTING ENGINE: Full-Flow Streaming Pipeline Load Test (Day 27)
// FILE: loadtests/k6_streaming_pipeline.js
// ==============================================================================
//
// 🎓 COMPUTER SCIENCE & STREAMING LOAD TESTING FOR BEGINNERS:
//
// 1. WHY TEST THE FULL FLOW ("Gateway -> Kafka -> Settlement") UNDER REAL THROUGHPUT?
//    Microbenchmarks on isolated functions often hide real-world bottlenecks:
//      - HTTP serialization & HMAC-SHA256 verification overhead at the Gateway.
//      - Murmur2 partition key hashing & Kafka Record Accumulator batching.
//      - Consumer group polling, Redis Redlock locking, and idempotent settlement.
//    Day 27 proves the ENTIRE end-to-end streaming pipeline sustains >5,000 msgs/sec!
//
// 2. AVOIDING "COORDINATED OMISSION" WITH CONSTANT ARRIVAL RATE:
//    In closed-loop load testing (calling `sleep(0.05)` after every HTTP request),
//    when the server slows down, Virtual Users naturally send fewer requests—hiding
//    latency spikes! k6's `constant-arrival-rate` executor dispatches requests on an
//    open-loop wall-clock metronome (6,000 req/sec regardless of response time),
//    proving honest SLA endurance above 5,000 messages per second!
//
// 3. EXECUTING THIS SCRIPT LOCALLY OR IN CI/CD:
//      k6 run loadtests/k6_streaming_pipeline.js
//      k6 run -e TARGET_RATE=8000 -e DURATION=30s loadtests/k6_streaming_pipeline.js
// ==============================================================================

import http from 'k6/http';
import { check } from 'k6';
import crypto from 'k6/crypto';
import { Counter, Rate, Trend } from 'k6/metrics';

// Custom Prometheus-exportable k6 metrics for streaming SLA certification:
const streamingEnqueued = new Counter('novaris_streaming_events_enqueued_total');
const ingestLatencyMs   = new Trend('novaris_streaming_ingest_latency_ms');
const streamErrorRate   = new Rate('novaris_streaming_error_rate');

// Open-loop arrival-rate tuning via Little's Law (L = λ × W):
// If λ = 6,000 req/s and average round-trip W <= 25ms (0.025s), k6 needs L = 150 VUs.
// Pre-allocating 150 VUs eliminates runtime thread creation latency, while maxVUs = 500
// reserves burst headroom to continue firing at 6,000 req/s even during 80ms P99 spikes!
const TARGET_RATE = parseInt(__ENV.TARGET_RATE || '6000', 10); // > 5,000 msgs/sec Day 27 SLA
const HOLD_DURATION = __ENV.DURATION || '15s';

export const options = {
  scenarios: {
    // Open-loop constant-arrival-rate scenario dispatching >5,000 msgs/sec sustained:
    sustained_streaming_throughput: {
      executor: 'constant-arrival-rate',
      rate: TARGET_RATE,
      timeUnit: '1s',
      duration: HOLD_DURATION,
      preAllocatedVUs: 150,
      maxVUs: 500,
    },
  },

  thresholds: {
    // Day 27 SLA Certification Gates (non-zero CLI exit code if any gate fails):
    'iterations': [`rate>=5000`],                      // Outcome: >5,000 msgs/sec sustained!
    'http_req_duration{status:200}': ['p(95)<50'],    // Sub-50ms P95 non-blocking ingress
    'novaris_streaming_error_rate': ['rate<0.01'],    // <1% transport failures (excluding intentional 429)
    'checks': ['rate>0.99'],                          // >99% event-driven contract conformance
  },
};

const BASE_URL       = __ENV.GATEWAY_URL || 'http://localhost:8080';
const HMAC_SECRET    = __ENV.HMAC_SECRET || 'novaris_dev_hmac_secret_key_2026_super_secure';
const DEV_JWT_SECRET = __ENV.JWT_SECRET  || 'novaris_dev_super_secret_signing_key_2026_do_not_use_in_prod';

// generateUUIDv4 mints a fresh RFC 4122 Version-4 Idempotency-Key per attempt so Layer 4
// deduplication treats each iteration as a genuinely new financial payment request.
function generateUUIDv4() {
  return 'xxxxxxxx-xxxx-4xxx-yxxx-xxxxxxxxxxxx'.replace(/[xy]/g, function (c) {
    const r = (Math.random() * 16) | 0;
    const v = c === 'x' ? r : (r & 0x3) | 0x8;
    return v.toString(16);
  });
}

// generateTestJWT builds an RFC 7519 HS256 Bearer token natively via k6/crypto (zero npm deps)
// so requests authenticate cleanly through Layer 1 (JWTMiddleware) at full load speed.
function generateTestJWT(merchantId, role, secret) {
  const header = { alg: 'HS256', typ: 'JWT' };
  const now = Math.floor(Date.now() / 1000);
  const payload = {
    sub: merchantId,
    merchant_id: merchantId,
    role: role,
    iat: now,
    exp: now + 3600,
    iss: 'novaris-day27-loadgen',
  };

  const b64Header = crypto.b64encode(JSON.stringify(header), 'rawurl');
  const b64Payload = crypto.b64encode(JSON.stringify(payload), 'rawurl');
  const unsignedToken = `${b64Header}.${b64Payload}`;
  const signature = crypto.hmac('sha256', secret, unsignedToken, 'rawurl');
  return `${unsignedToken}.${signature}`;
}

export default function () {
  // Cycle deterministically across 100 distinct merchant accounts to match 12 Kafka partitions:
  const acctIdx = (__VU * 100 + __ITER) % 100;
  const senderAccountID = `c0000000-0000-0000-0001-${String(acctIdx + 1).padStart(12, '0')}`;
  const recipientID = 'c0000000-0000-0000-0000-000000000002';

  const rawBody = JSON.stringify({
    amount_cents: 1500, // $15.00
    recipient: recipientID,
    currency: 'USD',
  });

  const timestamp = Math.floor(Date.now() / 1000);
  const idempotencyKey = generateUUIDv4();
  const canonicalString = `${timestamp}.${rawBody}`;
  const hmacSignature = crypto.hmac('sha256', HMAC_SECRET, canonicalString, 'hex');
  const authToken = generateTestJWT(senderAccountID, 'merchant', DEV_JWT_SECRET);

  const headers = {
    'Content-Type': 'application/json',
    Authorization: `Bearer ${authToken}`,
    'Idempotency-Key': idempotencyKey,
    'X-Novaris-Timestamp': timestamp.toString(),
    'X-Novaris-Signature': hmacSignature,
    'X-Novaris-Mode': 'event-driven', // Explicitly engage Day 24+ Gateway -> Kafka -> Settlement path
  };

  const res = http.post(`${BASE_URL}/v1/payments`, rawBody, { headers: headers });
  ingestLatencyMs.add(res.timings.duration);

  const ok = check(res, {
    'status is 200 or 202': (r) => r.status === 200 || r.status === 202,
    'direct_call_bypassed is true': (r) => {
      try {
        return JSON.parse(r.body).direct_call_bypassed === true;
      } catch (_) {
        return false;
      }
    },
    'processing_mode is EVENT_DRIVEN': (r) => {
      try {
        return JSON.parse(r.body).processing_mode === 'EVENT_DRIVEN';
      } catch (_) {
        return false;
      }
    },
  });

  if (ok) {
    streamingEnqueued.add(1);
    streamErrorRate.add(0);
  } else if (res.status === 429) {
    // Token-bucket burst protection cleanly shed excess without server error:
    streamErrorRate.add(0);
  } else {
    streamErrorRate.add(1);
  }
}
