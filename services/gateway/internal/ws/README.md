<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# 🔌 NOVARIS • Pure-Go RFC 6455 Full-Duplex WebSocket Hub (`/services/gateway/internal/ws`)
### Zero-Dependency Persistent Event Streaming & Non-Blocking Multi-Client Broadcast Engine

<p align="center">
  <img src="https://img.shields.io/badge/Phase-5_Day_60:_WS_%2B_Ops_Metrics-00E5FF?style=flat-square&logo=socketdotio&logoColor=white" alt="Day 60" />
  <img src="https://img.shields.io/badge/Protocol-RFC_6455_Full--Duplex-00ADD8?style=flat-square&logo=go&logoColor=white" alt="RFC 6455" />
  <img src="https://img.shields.io/badge/Dependencies-Pure_Go_Stdlib-00C853?style=flat-square&logo=go&logoColor=white" alt="Zero Deps" />
  <img src="https://img.shields.io/badge/Tests-6%2F6_PASSED-00E676?style=flat-square&logo=checkmarx&logoColor=white" alt="Tests Passed" />
</p>

---

</div>

## 📌 Package Overview

`internal/ws` turns NOVARIS's Go API Gateway into a real-time full-duplex WebSocket server at `GET /ws` with **zero third-party WebSocket dependencies**, implementing the wire protocol directly atop Go's standard library (`net/http.Hijacker`, `crypto/sha1`, `encoding/base64`, `encoding/binary`).

### Core Architecture
1. **[`frame.go`](./frame.go) — RFC 6455 Wire Protocol Codec:**
   - Validates `Upgrade: websocket`, `Connection: Upgrade`, `Sec-WebSocket-Version: 13`, and computes `Sec-WebSocket-Accept` (`SHA-1(key + "258EAFA5-E914-47DA-95CA-C5AB0DC85B11")`).
   - Hijacks the TCP connection (`http.Hijacker`), clears Go `http.Server` read/write deadlines, and flushes `HTTP/1.1 101 Switching Protocols`.
   - Enforces client-side frame masking, XOR-unmasks payloads, handles 7-bit / 16-bit / 64-bit payload lengths, and supports control frames (`Ping`, `Pong`, `Close`) + fragmented continuation frames.
2. **[`hub.go`](./hub.go) — Non-Blocking Subscriber Broadcast Hub:**
   - Coordinates concurrent browser tabs using bounded `send chan outboundMessage` channels (`cap=64`), evicting wedged consumers safely so `/v1/payments` settlement latency stays protected.
   - Emits immediate `ws.hello` handshake control frames, answers client `client.ping` -> `server.pong` RTT checks, handles explicit `client.emit_probe` operator broadcasts, and exposes `BroadcastEvent(LiveTelemetryEvent)` + `Stats()`.
3. **[`hub_test.go`](./hub_test.go) — Verification Suite:**
   - Proves RFC 6455 Section 1.3 golden key derivation, multi-client fan-out broadcast, full-duplex ping/pong & probe dispatch, and HTTP `426 Upgrade Required` rejection.
4. **[`metrics.go`](./metrics.go) & [`metrics_test.go`](./metrics_test.go) — Day 60 Sliding Telemetry Aggregator (`GET /v1/ops/metrics`):**
   - Computes exact nearest-rank `P50`, `P95`, `P99`, `12.0 ms` SLA compliance %, and 30-second rolling TPS buckets across a bounded 256-sample ring buffer with `0` heap growth.

## 🧪 Verification Commands

```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\gateway"
go test -v ./internal/ws
```

---

<div align="center">

<!-- Bottom Banner -->
<p align="center">
  <img src="../../../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

<p align="center">
  <strong>NOVARIS Pure-Go RFC 6455 WebSocket Hub • Maintained by <a href="https://github.com/charan21042005">Tokachichu Sri Charan</a></strong>
</p>

</div>
