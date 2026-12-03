# NOVARIS Day 34 — Live Grafana k6 Adversarial Attack Defense Report

- **Captured At (UTC):** `2026-12-03T12:26:30.815Z`
- **Target Gateway:** `http://127.0.0.1:18081`
- **Outcome Status:** **PASSED — Double-spend impossible under load.**

| Attack Vector | HTTP Defense | Blocked Attacks | Double-Spend Breaches |
| :--- | :---: | :---: | :---: |
| Identical `Idempotency-Key` Storm | Cached Replay / `409` | **401** | **0** |
| Inflated `$99,999` Payload Hijack | `HTTP 422` | **126** | **0** |
| Stale (`-600s`) / Forged HMAC Replay | `HTTP 401` | **126** | **0** |
| Circular Self-Transfer Exploit | `HTTP 400` | **126** | **0** |

- **Total Attack Calls:** `781` | **Check Pass Rate:** `100.00%` | **Double-Spend Breaches:** `0`
