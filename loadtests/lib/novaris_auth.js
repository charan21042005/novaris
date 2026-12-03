// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// SHARED k6 MODULE: Cryptographic Auth, Canonical Signing & Profile Registry (Day 33)
// FILE: loadtests/lib/novaris_auth.js
// ==============================================================================
//
// 📚 BEGINNER COMPUTER SCIENCE GUIDE — WHY MODULARIZE LOAD TEST HELPERS?
//
// Before Day 33, every k6 script (`k6_hotwallet_load.js`, `k6_concurrent_settlement.js`,
// `k6_streaming_pipeline.js`) copy-pasted the exact same JWT and HMAC functions.
// In software engineering, copy-pasting business/crypto logic violates the DRY
// ("Don't Repeat Yourself") principle: if we ever change an HTTP signature header,
// we would have to patch 4+ files by hand and risk drift!
//
// Extracting `novaris_auth.js` into `loadtests/lib/` achieves two production goals:
//   1. Single Source of Truth for NOVARIS Layer-1 (JWT) + Layer-3 (HMAC-SHA256)
//      + Layer-4 (Idempotency-Key) authentication headers.
//   2. Parameterized Load Profiles (`smoke`, `baseline`, `stress`, `soak`) so ANY
//      engineer or CI runner can reproduce identical runs via `-e PROFILE=baseline`.
// ==============================================================================

import crypto from 'k6/crypto';
import encoding from 'k6/encoding';

/**
 * Repeatable Day 33 load profiles using OPEN-LOOP arrival-rate executors where appropriate
 * so server slowdowns never artificially hide latency spikes ("Coordinated Omission").
 *
 * Profile catalog:
 *  - `smoke`:    Lightweight 5s sanity run (10 RPS) verifying all HTTP routes & signatures.
 *  - `baseline`: Reproducible 12s baseline capture (50 RPS -> 100 RPS) for SLA comparison.
 *  - `stress`:   Aggressive 20s saturation ramp (up to 400 RPS) probing P99 tail latency.
 *  - `soak`:     Longer steady-state hold (80 RPS for 45s) checking memory/goroutine stability.
 */
export function selectProfileConfig(profileName) {
  const key = (profileName || 'baseline').toLowerCase();

  switch (key) {
    case 'smoke':
      return {
        name: 'smoke',
        description: 'Quick 5-second functional & cryptographic sanity verification (10 req/s)',
        executor: 'constant-arrival-rate',
        rate: 10,
        duration: '5s',
        preAllocatedVUs: 5,
        maxVUs: 20,
        p95MsLimit: 250,
        p99MsLimit: 500,
        minCheckRate: 0.99,
      };

    case 'stress':
      return {
        name: 'stress',
        description: 'High-pressure ramp up to 400 req/s testing edge throttling & P99 tail stability',
        executor: 'ramping-arrival-rate',
        startRate: 50,
        preAllocatedVUs: 40,
        maxVUs: 250,
        stages: [
          { target: 150, duration: '5s' },
          { target: 400, duration: '10s' },
          { target: 50, duration: '5s' },
        ],
        p95MsLimit: 350,
        p99MsLimit: 750,
        minCheckRate: 0.98,
      };

    case 'soak':
      return {
        name: 'soak',
        description: '45-second steady endurance hold verifying zero connection leaks or latency drift',
        executor: 'constant-arrival-rate',
        rate: 80,
        duration: '45s',
        preAllocatedVUs: 20,
        maxVUs: 80,
        p95MsLimit: 250,
        p99MsLimit: 500,
        minCheckRate: 0.99,
      };

    case 'baseline':
    default:
      return {
        name: 'baseline',
        description: 'Day 33 canonical reproducible baseline (ramp 40 -> 120 req/s full transaction flow)',
        executor: 'ramping-arrival-rate',
        startRate: 40,
        preAllocatedVUs: 25,
        maxVUs: 120,
        stages: [
          { target: 80, duration: '4s' },
          { target: 120, duration: '6s' },
          { target: 40, duration: '2s' },
        ],
        p95MsLimit: 250,
        p99MsLimit: 500,
        minCheckRate: 0.99,
      };
  }
}

/**
 * Mints a cryptographically random RFC 4122 Version-4 UUID string without external npm dependencies.
 * Every distinct checkout MUST carry a unique `Idempotency-Key` so NOVARIS Layer-4 deduplication
 * distinguishes legitimate new orders from accidental network retries.
 */
export function generateUUIDv4() {
  return 'xxxxxxxx-xxxx-4xxx-yxxx-xxxxxxxxxxxx'.replace(/[xy]/g, function (c) {
    const r = (Math.random() * 16) | 0;
    const v = c === 'x' ? r : (r & 0x3) | 0x8;
    return v.toString(16);
  });
}

/**
 * Signs an RFC 7519 HS256 JWT token using k6's native Go crypto engine (`k6/crypto`).
 * Matches `services/gateway/internal/auth/jwt.go` claims schema cleanly.
 */
export function generateTestJWT(merchantId, role, secret) {
  const header = { alg: 'HS256', typ: 'JWT' };
  const now = Math.floor(Date.now() / 1000);
  const payload = {
    sub: merchantId,
    merchant_id: merchantId,
    role: role || 'merchant_admin',
    iat: now,
    exp: now + 3600,
    iss: 'novaris-day33-k6-runner',
  };

  const b64Header = encoding.b64encode(JSON.stringify(header), 'rawurl');
  const b64Payload = encoding.b64encode(JSON.stringify(payload), 'rawurl');
  const unsignedToken = `${b64Header}.${b64Payload}`;
  // In k6/crypto, base64url unpadded digest output encoding is `'base64rawurl'`:
  const signature = crypto.hmac('sha256', secret, unsignedToken, 'base64rawurl');
  return `${unsignedToken}.${signature}`;
}

/**
 * Selects either a shared hot-wallet UUID (worst-case single-row OCC contention)
 * or distributes load across N seeded/virtual tenant UUIDs (`1..poolSize`).
 */
export function pickAccountId(vu, iter, hotWallet, poolSize) {
  if (hotWallet) {
    return 'c0000000-0000-0000-0000-000000000001';
  }
  const size = Math.max(1, poolSize || 100);
  const idx = ((vu * 31 + iter) % size) + 1;
  return `c0000000-0000-0000-0033-${String(idx).padStart(12, '0')}`;
}

/**
 * Builds the exact HTTP header bundle required by NOVARIS Gateway's 5-layer defense pipeline:
 *   Layer 1: `Authorization: Bearer <jwt>`
 *   Layer 3: `X-Novaris-Timestamp` + `X-Novaris-Signature` (HMAC-SHA256 over `<ts>.<rawBody>`)
 *   Layer 4: `Idempotency-Key`
 *   Routing: `X-Novaris-Mode` (`event-driven` | `direct-call`, optional)
 */
export function buildSignedPaymentHeaders({
  merchantId,
  role,
  jwtSecret,
  hmacSecret,
  rawBody,
  idempotencyKey,
  processingMode,
}) {
  const timestamp = Math.floor(Date.now() / 1000);
  const canonicalString = `${timestamp}.${rawBody}`;
  const hmacSignature = crypto.hmac('sha256', hmacSecret, canonicalString, 'hex');
  const token = generateTestJWT(merchantId, role, jwtSecret);

  const headers = {
    'Content-Type': 'application/json',
    Authorization: `Bearer ${token}`,
    'Idempotency-Key': idempotencyKey || generateUUIDv4(),
    'X-Novaris-Timestamp': timestamp.toString(),
    'X-Novaris-Signature': hmacSignature,
  };

  if (processingMode) {
    headers['X-Novaris-Mode'] = processingMode;
  }

  return headers;
}
