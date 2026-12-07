<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# 🔐 NOVARIS Shared `k6` Auth & Signing Library (`/loadtests/lib`)
### Reusable RFC 7519 HS256 JWT, Canonical HMAC-SHA256 Signing & Profile Registry (`novaris_auth.js`)

<p align="center">
  <img src="https://img.shields.io/badge/Phase_1_Capstone-COMPLETED_(100%25_Verified)-00C853?style=flat-square&logo=checkbox&logoColor=white" alt="Phase 1 Capstone" />
  <img src="https://img.shields.io/badge/Phase_2_Capstone-COMPLETED_(100%25_Verified)-00E676?style=flat-square&logo=apachekafka&logoColor=white" alt="Phase 2 Capstone" />
  <img src="https://img.shields.io/badge/Phase_3_Capstone-COMPLETED_(10x_Zero_Race)-00E676?style=flat-square&logo=shield&logoColor=white" alt="Phase 3 Capstone" />
  <img src="https://img.shields.io/badge/Runtime-Grafana_k6_ES6_%2B_Crypto-7C4DFF?style=flat-square&logo=k6&logoColor=white" alt="k6 ES6" />
</p>

---

</div>

## 📌 Purpose of This Directory

`loadtests/lib/` eliminates cryptographic boilerplate duplication (DRY principle) across all NOVARIS Grafana `k6` suites (`k6_baseline.js`, `k6_adversarial_doublespend.js`, `k6_integrated_regression.js`, `k6_phase3_capstone_10x.js`). Every security header matches `services/gateway/internal/auth/` bit-for-bit.

## 🛠️ Exported Module Symbols ([`novaris_auth.js`](./novaris_auth.js))

| Exported Helper | Role & Exact Behavior |
| :--- | :--- |
| **`selectProfileConfig(name)`** | Returns open-loop / ramping `k6` profiles (`smoke`, `baseline`, `stress`, `soak`) preventing Coordinated Omission |
| **`generateUUIDv4()`** | Mints RFC 4122 Version-4 `Idempotency-Key` strings without external npm dependencies |
| **`generateTestJWT(merchantId, role, secret)`** | Signs HS256 JWT passports matching `services/gateway/internal/auth/jwt.go` |
| **`pickAccountId(vu, iter, hotWallet, poolSize)`** | Switches between `N`-account tenant sharding vs single hot-wallet UUID `c0000000-...001` collision mode |
| **`buildSignedPaymentHeaders({...})`** | Produces exact `Authorization`, `Idempotency-Key`, `X-Novaris-Timestamp`, and HMAC-SHA256 `X-Novaris-Signature` bundle |

```javascript
import { generateUUIDv4, pickAccountId, buildSignedPaymentHeaders } from './lib/novaris_auth.js';
```

---

<div align="center">

<p align="center">
  <img src="../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

</div>
