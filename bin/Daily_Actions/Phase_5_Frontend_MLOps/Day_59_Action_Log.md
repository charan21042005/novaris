<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# 🔌 NOVARIS • Engineering Action Log — DAY 59
## WebSocket Basics: Pure-Go RFC 6455 Full-Duplex Broadcast Hub, HTTP/1.1 Upgrade & TCP Socket Hijacking, Native Browser WebSocket Hook, Bounded Ring Buffers & Live Zero-Refresh Telemetry (`Zero Mock Data`)
### Phase 5 (`Week 9, Day 59`): Replacing One-Shot HTTP Request/Response With a Persistent Full-Duplex TCP Channel Bridging Go Gateway (`/v1/payments` -> `/ws`) to Chrome Operations Consoles Without Page Refresh

<p align="center">
  <img src="https://img.shields.io/badge/Milestone-Day_59_of_84_(WebSocket_Basics)-00E5FF?style=flat-square&logo=socketdotio&logoColor=white" alt="Day 59" />
  <img src="https://img.shields.io/badge/Phase-5_of_6:_Frontend_%2B_MLOps-7C4DFF?style=flat-square&logo=react&logoColor=white" alt="Phase 5" />
  <img src="https://img.shields.io/badge/Level-Zero_to_Principal_(Beginner_Friendly)-FFA000?style=flat-square&logo=academia&logoColor=white" alt="Level" />
  <img src="https://img.shields.io/badge/Status-VERIFIED_(100%25_Certified)-00E676?style=flat-square&logo=checkbox&logoColor=white" alt="Verified" />
  <img src="https://img.shields.io/badge/Protocol-RFC_6455_Full--Duplex-00B0FF?style=flat-square&logo=wireshark&logoColor=white" alt="RFC 6455" />
  <img src="https://img.shields.io/badge/Backend-Pure_Go_1.26_Stdlib_Hub-00ADD8?style=flat-square&logo=go&logoColor=white" alt="Pure Go Hub" />
  <img src="https://img.shields.io/badge/Frontend-React_19.3.1_Native_WebSocket-61DAFB?style=flat-square&logo=react&logoColor=black" alt="React 19" />
  <img src="https://img.shields.io/badge/Vitest-15%2F15_Specs_PASSED_(App_%2B_UI_%2B_WS)-6E9F18?style=flat-square&logo=vitest&logoColor=white" alt="Vitest 15/15" />
  <img src="https://img.shields.io/badge/Go_Suite-All_Packages_PASSED-00ADD8?style=flat-square&logo=go&logoColor=white" alt="Go Suite" />
  <img src="https://img.shields.io/badge/Proxy_E2E-DAY__59__WEBSOCKET__LIVE__VERIFIED-00E676?style=flat-square&logo=vite&logoColor=white" alt="E2E Live Verified" />
  <img src="https://img.shields.io/badge/Outcome-Live_events_appear_with_no_refresh.-00C853?style=flat-square&logo=checkmarx&logoColor=white" alt="Outcome" />
</p>

---

</div>

> **Curriculum Specification Reference:** `NOVARIS — 84-Day Master Curriculum (Phase 5: Frontend + MLOps, Week 9, Day 59)`  
> **Topic:** `WebSocket Basics` (`Real-time protocols — get live data flowing into the browser without polling.`)  
> **Resources & Labs Completed:**  
> * **R1 (Resource):** *MDN: The WebSocket API ([`developer.mozilla.org/en-US/docs/Web/API/WebSockets_API`](https://developer.mozilla.org/en-US/docs/Web/API/WebSockets_API) — RFC 6455 opening handshake, `onopen` / `onmessage` / `onerror` / `onclose` callbacks, `readyState` constants, full-duplex text frames, clean `1000` closure).*  
> * **L2 (Connect Dashboard to Backend Lab):** *Engineered a pure-Go RFC 6455 WebSocket Hub (`services/gateway/internal/ws/`) mounted at `/ws` inside [`services/gateway/main.go`](../../../services/gateway/main.go), hooking live `/v1/payments` settlements/declines + explicit `/v1/ws/probe` diagnostics directly to browser subscribers through Vite's `/ws` reverse proxy via React 19 custom hook [`useNovarisWebSocket.ts`](../../../frontend/src/hooks/useNovarisWebSocket.ts) and [`LiveOpsFeedPane.tsx`](../../../frontend/src/components/LiveOpsFeedPane.tsx).*  
> * **L3 (Zero-Refresh Verification Lab):** *Executed `go test ./...` across every Go package, `15/15` Vitest JSDOM assertions (`tests/websocket.test.tsx`, `ui.test.tsx`, `App.test.tsx`), `tsc -b --noEmit` (`0` errors), Vite build (`2282` modules), and full multi-process E2E live WebSocket proxy tests via [`verify_day59_websocket.ps1`](../../../scripts/frontend/verify_day59_websocket.ps1) / [`verify_day59_websocket.sh`](../../../scripts/frontend/verify_day59_websocket.sh).*  
> **Outcome Certified:** **`Live events appear with no refresh.`** (`DAY_59_WEBSOCKET_LIVE_VERIFIED`)

---

## 📑 Master Table of Contents

1. [Executive Summary: Why Full-Duplex WebSockets Replace HTTP Polling Inside Real-Time Payment Operations](#1-executive-summary-why-full-duplex-websockets-replace-http-polling-inside-real-time-payment-operations)
   - [1.1 Verified Day 59 Engineering Scorecard](#11-verified-day-59-engineering-scorecard)
   - [1.2 End-to-End Day 59 Full-Duplex Architecture Blueprint (Mermaid A-B)](#12-end-to-end-day-59-full-duplex-architecture-blueprint-mermaid-a-b)
2. [Absolute Beginner's Guide to Real-Time Network Protocols and 25 Essential WebSocket Terms](#2-absolute-beginners-guide-to-real-time-network-protocols-and-25-essential-websocket-terms)
3. [Protocol Comparison: Short Polling vs Long Polling vs Server-Sent Events vs WebSockets vs gRPC](#3-protocol-comparison-short-polling-vs-long-polling-vs-server-sent-events-vs-websockets-vs-grpc)
4. [First-Principles CS and Wire Math: Inside RFC 6455 Upgrade Handshakes and Binary Framing](#4-first-principles-cs-and-wire-math-inside-rfc-6455-upgrade-handshakes-and-binary-framing)
   - [4.1 Why Browser Sockets Start as HTTP/1.1 Upgrade Before Hijacking Raw TCP](#41-why-browser-sockets-start-as-http11-upgrade-before-hijacking-raw-tcp)
   - [4.2 SHA-1 + Base64 Cryptographic Challenge (`Sec-WebSocket-Accept`) Derivation](#42-sha-1--base64-cryptographic-challenge-sec-websocket-accept-derivation)
   - [4.3 Bit-by-Bit Dissection of the 2-to-14-Byte RFC 6455 Wire Frame Header](#43-bit-by-bit-dissection-of-the-2-to-14-byte-rfc-6455-wire-frame-header)
   - [4.4 Client-to-Server XOR Masking Math and Why RFC 6455 Enforces It](#44-client-to-server-xor-masking-math-and-why-rfc-6455-enforces-it)
   - [4.5 Bandwidth Overhead Equations: HTTP Polling vs Full-Duplex WebSocket Push](#45-bandwidth-overhead-equations-http-polling-vs-full-duplex-websocket-push)
5. [Go Backend Systems Architecture: HTTP Hijacking, Clearing Server Deadlines and Backpressure Immunity](#5-go-backend-systems-architecture-http-hijacking-clearing-server-deadlines-and-backpressure-immunity)
   - [5.1 Why Calling SetDeadline Matters After http.Hijacker.Hijack](#51-why-calling-setdeadline-matters-after-httphijackerhijack)
   - [5.2 Single-Owner Hub Concurrency and Head-of-Line Blocking Prevention](#52-single-owner-hub-concurrency-and-head-of-line-blocking-prevention)
   - [5.3 Separating Exclusive readPump and writePump Goroutines for Zero TCP Data Races](#53-separating-exclusive-readpump-and-writepump-goroutines-for-zero-tcp-data-races)
6. [React 19 Browser State Machine: useRef Nonce Guards, Exponential Backoff and Bounded Ring Buffers](#6-react-19-browser-state-machine-useref-nonce-guards-exponential-backoff-and-bounded-ring-buffers)
   - [6.1 Why Naive useState + WebSocket Causes Stale Closures and StrictMode Double-Dials](#61-why-naive-usestate--websocket-causes-stale-closures-and-strictmode-double-dials)
   - [6.2 Bounded O(100) FIFO Ring Buffers and Keyed Virtual DOM Table Reconciliation](#62-bounded-o100-fifo-ring-buffers-and-keyed-virtual-dom-table-reconciliation)
   - [6.3 Bounded Exponential Backoff Reconnect Math Against Thundering Herds](#63-bounded-exponential-backoff-reconnect-math-against-thundering-herds)
7. [Data Science and FinTech Operations Perspective: Sub-Second Telemetry Economics and Analyst Triage Latency](#7-data-science-and-fintech-operations-perspective-sub-second-telemetry-economics-and-analyst-triage-latency)
8. [Line-by-Line Code Walkthrough: Go WebSocket Package and Gateway Routing](#8-line-by-line-code-walkthrough-go-websocket-package-and-gateway-routing)
   - [8.1 Pure-Go RFC 6455 Codec (`services/gateway/internal/ws/frame.go`)](#81-pure-go-rfc-6455-codec-servicesgatewayinternalwsframego)
   - [8.2 Non-Blocking Fan-Out Hub (`services/gateway/internal/ws/hub.go`)](#82-non-blocking-fan-out-hub-servicesgatewayinternalwshubgo)
   - [8.3 Gateway Settlement Hook and Endpoints (`services/gateway/main.go`)](#83-gateway-settlement-hook-and-endpoints-servicesgatewaymaingo)
9. [Line-by-Line Code Walkthrough: TypeScript Contracts, Native Hook, UI Stream and Vite Proxy](#9-line-by-line-code-walkthrough-typescript-contracts-native-hook-ui-stream-and-vite-proxy)
   - [9.1 Immutable Wire Types (`frontend/src/types/telemetry.ts`)](#91-immutable-wire-types-frontendsrctypestelemetryts)
   - [9.2 Native Full-Duplex React Hook (`frontend/src/hooks/useNovarisWebSocket.ts`)](#92-native-full-duplex-react-hook-frontendsrchooksusenovariswebsocketts)
   - [9.3 Responsive Operations Feed (`frontend/src/components/LiveOpsFeedPane.tsx`)](#93-responsive-operations-feed-frontendsrccomponentsliveopsfeedpanetsx)
   - [9.4 Vite Reverse Proxy (`frontend/vite.config.ts`) and Shell Integration (`App.tsx`, `ShellHeader.tsx`)](#94-vite-reverse-proxy-frontendviteconfigts-and-shell-integration-apptsx-shellheadertsx)
10. [Real Engineering Bugs Caught and Fixed During Day 59 Build](#10-real-engineering-bugs-caught-and-fixed-during-day-59-build)
11. [Testing Architecture and Verification Strategy: Go Race-Free Concurrency, JSDOM Stubs and Real Proxied Wire Checks](#11-testing-architecture-and-verification-strategy-go-race-free-concurrency-jsdom-stubs-and-real-proxied-wire-checks)
12. [Troubleshooting Playbook for WebSockets, Vite Proxies, StrictMode and Firewalls (12 Issues)](#12-troubleshooting-playbook-for-websockets-vite-proxies-strictmode-and-firewalls-12-issues)
13. [Hands-On Interactive Verification Labs (Labs A-D: Dual-Tab Fan-Out, RTT Ping and Gateway Restart)](#13-hands-on-interactive-verification-labs-labs-a-d-dual-tab-fan-out-rtt-ping-and-gateway-restart)
14. [Principal Systems and Frontend Interview Q&A Bank (18 Deep Questions)](#14-principal-systems-and-frontend-interview-qa-bank-18-deep-questions)
15. [Complete Verbatim Executed Command Outputs (`verify_day59_websocket.ps1`, `verify_day58_ui.ps1`, `verify_day57_react.ps1`, `go test ./...`)](#15-complete-verbatim-executed-command-outputs-verify_day59_websocketps1-verify_day58_uips1-verify_day57_reactps1-go-test-)
16. [Step-by-Step Reproduction Commands (Windows PowerShell and Linux/macOS/WSL2 Bash)](#16-step-by-step-reproduction-commands-windows-powershell-and-linuxmacoswsl2-bash)
17. [Appendix A — Complete Verbatim Go WebSocket Source (`frame.go`, `hub.go`, `hub_test.go`, `ws_day59_test.go`)](#17-appendix-a--complete-verbatim-go-websocket-source-framego-hubgo-hub_testgo-ws_day59_testgo)
18. [Appendix B — Complete Verbatim Frontend WebSocket Source (`telemetry.ts`, `useNovarisWebSocket.ts`, `LiveOpsFeedPane.tsx`, `websocket.test.tsx`)](#18-appendix-b--complete-verbatim-frontend-websocket-source-telemetryts-usenovariswebsocketts-liveopsfeedpanetsx-websockettesttsx)
19. [Appendix C — Complete Verbatim Full-Stack E2E Scripts (`verify_day59_websocket.ps1`, `verify_day59_websocket.sh`)](#19-appendix-c--complete-verbatim-full-stack-e2e-scripts-verify_day59_websocketps1-verify_day59_websocketsh)
20. [Worked Numerical and Protocol Drills (20 Solved Beginner-to-Principal Problems)](#20-worked-numerical-and-protocol-drills-20-solved-beginner-to-principal-problems)
21. [Phase 5 Integration Matrix (How Day 59 WebSockets Power Days 60-64 ECharts, Triage and Checkout)](#21-phase-5-integration-matrix-how-day-59-websockets-power-days-60-64-echarts-triage-and-checkout)
22. [Day 59 Study Flashcards (`F01-F25`) and Grand Completion Seal](#22-day-59-study-flashcards-f01-f25-and-grand-completion-seal)
23. [From TCP 3-Way Handshake to WebSocket 101 Upgrade: Kernel Socket State Machines](#23-from-tcp-3-way-handshake-to-websocket-101-upgrade-kernel-socket-state-machines)
24. [RFC 6455 Multi-Frame Fragmentation, Interleaved Control Pings and Close Codes](#24-rfc-6455-multi-frame-fragmentation-interleaved-control-pings-and-close-codes)
25. [End-to-End Byte-Level Journey: One Card Swipe Through Go Gateway to Chrome Virtual DOM](#25-end-to-end-byte-level-journey-one-card-swipe-through-go-gateway-to-chrome-virtual-dom)
26. [Complete Day 59 Subfolder READMEs and Architectural Standards Index](#26-complete-day-59-subfolder-readmes-and-architectural-standards-index)
27. [Ten Additional Worked WebSocket Systems and Capacity Drills (Problems 21-30)](#27-ten-additional-worked-websocket-systems-and-capacity-drills-problems-21-30)
28. [Extended Day 59 Flashcards (F26-F35) and Verified Grand Completion Certificate](#28-extended-day-59-flashcards-f26-f35-and-verified-grand-completion-certificate)
29. [Zero-to-Hero Networking Foundations: Packets, Ports, TCP Sockets and Why HTTP Forgets](#29-zero-to-hero-networking-foundations-packets-ports-tcp-sockets-and-why-http-forgets)
30. [Complete Tech Stack Encyclopedia: Every Tool Inside Day 59 Explained End to End](#30-complete-tech-stack-encyclopedia-every-tool-inside-day-59-explained-end-to-end)
31. [Practical From-Scratch Coding Labs: Standalone Vanilla Echo Server, Raw Frame Decoder and Latency EWMA](#31-practical-from-scratch-coding-labs-standalone-vanilla-echo-server-raw-frame-decoder-and-latency-ewma)
32. [Frontend Systems Deep Dive: Browser Event Loop, Microtasks, React 19 Batching and GC Safety](#32-frontend-systems-deep-dive-browser-event-loop-microtasks-react-19-batching-and-gc-safety)
33. [FinTech and Banking Domain Knowledge Dictionary: Real-Time Authorization vs Clearing vs Triage](#33-fintech-and-banking-domain-knowledge-dictionary-real-time-authorization-vs-clearing-vs-triage)
34. [Data Science and Machine Learning Under Live WebSocket Streams: Drift, Latency Math and Active Learning](#34-data-science-and-machine-learning-under-live-websocket-streams-drift-latency-math-and-active-learning)
35. [Complete Cross-Stack Dependency Graph and Symbol Contracts (`Go <-> Proxy <-> React <-> Vitest`)](#35-complete-cross-stack-dependency-graph-and-symbol-contracts-go---proxy---react---vitest)
36. [Beginner Browser DevTools Mastery Guide: Inspecting Live Frames, Headers and Heap Snapshots](#36-beginner-browser-devtools-mastery-guide-inspecting-live-frames-headers-and-heap-snapshots)
37. [Production Horizontal Scaling Blueprint: From 1 Pod to 100,000 WebSockets via Redis Pub/Sub and TLS](#37-production-horizontal-scaling-blueprint-from-1-pod-to-100000-websockets-via-redis-pubsub-and-tls)
38. [Ten Final Synthesis Drills Across Networking, Frontend State and ML Streaming Economics (Problems 31-40)](#38-ten-final-synthesis-drills-across-networking-frontend-state-and-ml-streaming-economics-problems-31-40)
39. [Unified Week 9 Knowledge Continuum (Days 57 + 58 + 59 -> Day 60)](#39-unified-week-9-knowledge-continuum-days-57--58--59---day-60)
40. [Extended Mastery Flashcards (F36-F50) and Final Encyclopedia Sign-Off Certificate](#40-extended-mastery-flashcards-f36-f50-and-final-encyclopedia-sign-off-certificate)
41. [OS Kernel Internals Under Persistent WebSockets: epoll, IOCP and Goroutine Memory Economics](#41-os-kernel-internals-under-persistent-websockets-epoll-iocp-and-goroutine-memory-economics)
42. [Formal WebSocket Security Threat Model: CSWSH, Origin Enforcement and CRIME Defenses](#42-formal-websocket-security-threat-model-cswsh-origin-enforcement-and-crime-defenses)
43. [Binary Protocol Engineering: Network Byte Order and Future Binary Telemetry Design](#43-binary-protocol-engineering-network-byte-order-and-future-binary-telemetry-design)
44. [Advanced Go Concurrency Theory in Hub: CSP Algebra, Channel Axioms and Happens-Before](#44-advanced-go-concurrency-theory-in-hub-csp-algebra-channel-axioms-and-happens-before)
45. [HTTP Reverse Proxy Tunnel Mechanics: Inside Vite Proxy Sockets and ECONNRESET Teardown](#45-http-reverse-proxy-tunnel-mechanics-inside-vite-proxy-sockets-and-econnreset-teardown)
46. [React 19 Fiber Scheduler and Hook Reference Stability: useCallback and Closure Traps](#46-react-19-fiber-scheduler-and-hook-dependency-mechanics-usecallback-and-closure-traps)
47. [TypeScript Algebraic Type Safety for Wire Decoding: Discriminated Unions vs Optional Bags](#47-typescript-algebraic-type-safety-for-wire-decoding-discriminated-unions-vs-optional-bags)
48. [Practical Educational Build-From-Scratch Workshop: Go Broadcast Coalescer and TS Frame Reassembler](#48-practical-educational-build-from-scratch-workshop-go-broadcast-coalescer-and-ts-frame-reassembler)
49. [Ten Master-Level Worked Protocol, OS Kernel and Concurrency Drills (Problems 41-50)](#49-ten-master-level-worked-protocol-os-kernel-and-concurrency-drills-problems-41-50)
50. [Final Master Flashcards (F51-F65) and Official 50-Section Grand Encyclopedia Certificate](#50-final-master-flashcards-f51-f65-and-official-50-section-grand-encyclopedia-certificate)

---

## 1. Executive Summary: Why Full-Duplex WebSockets Replace HTTP Polling Inside Real-Time Payment Operations

Across **Day 57** and **Day 58**, NOVARIS erected a clean, accessible **React 19 + TypeScript + TailwindCSS v4 + Shadcn UI** operations console with **strictly zero mock transactions**. Before **Day 59**, clicking **Live Ops Telemetry** opened a static Day 58 placeholder explaining the planned WebSocket contract.

Think about what happens in a real payment processor handling thousands of card authorizations per minute if an operations dashboard tries to watch live transactions using regular HTTP `fetch()` polling every `500 ms`:
- Even when zero fraudulent transactions occur for 10 minutes, `50` open analyst browser tabs send **`50 * 2 * 600 = 60,000` wasted HTTP requests**, each carrying ~`500–800 bytes` of repetitive cookies/headers and burning Go Gateway goroutines + TLS sockets.
- Worse, a suspicious `REVIEW` (`[30, 70)`) or `DECLINED` (`[70, 100]`) attack waits anywhere up to the next polling timer interval before an analyst sees it.
- Worst of all, forcing the operator to press **`F5` (Page Refresh)** destroys scroll position, clears investigation context, and reloads the entire React SPA bundle!

**Day 59 solves this permanently from the transport layer upward:**
1. **Pure-Go RFC 6455 Broadcast Engine (`services/gateway/internal/ws`):** Implemented without adding any third-party WebSocket dependency, handling `HTTP/1.1 101 Switching Protocols` handshakes, SHA-1/Base64 `Sec-WebSocket-Accept` challenges, binary header parsing, XOR client payload unmasking, ping/pong keep-alives, and non-blocking multi-tab fan-out.
2. **Real Gateway Telemetry Hook (`services/gateway/main.go`):** Every live payment processed by `POST /v1/payments` (settled, event-driven initiated, or pre-settlement fraud declined) calls `publishLivePaymentTelemetry(...)` to push a structured **`LiveTelemetryEvent`** immediately to all connected browser tabs—paired with `GET /ws`, `GET /v1/ws/status`, and explicit `POST /v1/ws/probe` diagnostics.
3. **Native Browser WebSocket React Hook & Live Ops Stream (`frontend/src/hooks/useNovarisWebSocket.ts`, `LiveOpsFeedPane.tsx`):** Zero-dependency browser `WebSocket` state machine (`connecting -> connected -> reconnecting` with exponential backoff), `100`-row FIFO ring buffer, live bidirectional `client.ping -> server.pong` round-trip latency meter, explicit probe dispatch, screen-reader `aria-live` announcer, and clean `Zero Mock Data` waiting state.

### 1.1 Verified Day 59 Engineering Scorecard

| Verification Dimension | Tool / Harness Executed | Observed Exact Output | Status |
| :--- | :--- | :--- | :---: |
| **Pure-Go RFC 6455 Package** | `go test -v ./internal/ws` | **`5 / 5` specs PASSED** (`RFC 6455 golden vector`, extended lengths, multi-client fan-out, ping/pong, 426 rejection) | ✅ **PASS** |
| **Gateway Live Payment Push** | `go test -v -run TestDay59 .` | **`1 / 1` integration spec PASSED** (`POST /v1/payments` -> live `/ws` push in `1.92 ms` + `/v1/ws/probe` + `/v1/ws/status`) | ✅ **PASS** |
| **Full Go Monorepo Regression** | `go test ./...` (`services/gateway`) | **All Gateway packages PASSED** (`0` failures across Phases 1–5 in `1m27s`) | ✅ **PASS** |
| **TypeScript Strict Compiler** | `npm run typecheck` (`tsc -b --noEmit`) | **`0` TypeScript errors** across strict `noUncheckedIndexedAccess` + `erasableSyntaxOnly` | ✅ **PASS** |
| **Frontend Vitest + JSDOM** | `npm run test` (`Vitest 5.1.2`) | **`3` test files, `15 / 15` specs PASSED** (`App.test.tsx 5/5`, `ui.test.tsx 5/5`, `websocket.test.tsx 5/5`) | ✅ **PASS** |
| **Production Bundle Build** | `npm run build` (`Vite 8.4.5`) | **`2,282` modules transformed in `625ms–1.25s`** (`index.html 2.13 kB`, CSS `45.50 kB` / `8.44 kB` gzip) | ✅ **PASS** |
| **Live Proxied Go <-> Vite E2E** | `verify_day59_websocket.ps1` | **`DAY_59_WEBSOCKET_LIVE_VERIFIED`** (`ws://127.0.0.1:15173/ws -> Go :18080`, `ws.hello` + `server.pong` + pushed `REVIEW` event) | ✅ **PASS** |
| **Day 57 & Day 58 Compatibility** | `verify_day57_react.ps1` + `verify_day58_ui.ps1` | **`DAY_57_REACT_VITE_SHELL_VERIFIED`** & **`DAY_58_TAILWIND_SHADCN_SHELL_VERIFIED`** | ✅ **PASS** |

### 1.2 End-to-End Day 59 Full-Duplex Architecture Blueprint (Mermaid A-B)

```mermaid
flowchart LR
    subgraph ClientSide["Browser React 19 Console (:5173)"]
        UI["LiveOpsFeedPane.tsx\n(100-Row Ring Table + RTT Pill)"]
        Hook["useNovarisWebSocket.ts\n(FSM + Backoff + Ping/Probe)"]
        UI <-->|"events[] / sendPing() / emitBackendProbe()"| Hook
    end

    subgraph ProxyLayer["Vite 8 Dev Reverse Proxy"]
        VP["/ws Proxy (ws: true)\nForwards HTTP 101 Upgrade"]
    end

    subgraph GoGateway["Go API Gateway (:8080)"]
        Pay["POST /v1/payments\n(5-Layer Security + FraudBreaker)"]
        ProbeEP["POST /v1/ws/probe\n(Diagnostic Probe Trigger)"]
        Hub["internal/ws Hub Loop\n(Single-Owner Fan-Out)"]
        Upgrade["GET /ws -> UpgradeHTTP\n(http.Hijacker -> writePump/readPump)"]
        Pay -->|"publishLivePaymentTelemetry"| Hub
        ProbeEP -->|"BuildProbeEvent"| Hub
        Hub <-->|"outboundMessage / ClientCommand"| Upgrade
    end

    Hook <==>|"Persistent Full-Duplex RFC 6455 Frames"| VP
    VP <==>|"ws://127.0.0.1:8080/ws"| Upgrade
```

```mermaid
sequenceDiagram
    autonumber
    participant Browser as Chrome (React 19)
    participant Vite as Vite Proxy (/ws)
    participant Go as Go Gateway (:8080/ws)
    participant Merchant as Merchant / /v1/payments

    Browser->>Vite: GET /ws HTTP/1.1 + Upgrade: websocket + Sec-WebSocket-Key
    Vite->>Go: Forward RFC 6455 Upgrade Handshake
    Go-->>Vite: HTTP/1.1 101 Switching Protocols + Sec-WebSocket-Accept
    Vite-->>Browser: Socket Upgraded (onopen fires!)
    Go-->>Browser: Push JSON Control Frame: {"kind":"ws.hello","session_id":"ws-..."}
    Browser->>Go: Masked Text Frame: {"action":"client.ping","client_sent_at":...}
    Go-->>Browser: Unmasked Text Frame: {"kind":"server.pong","sequence":0}
    Merchant->>Go: POST /v1/payments ($759.00, JWT + HMAC + Idempotency)
    Go-->>Browser: Instant Unsolicited Push: {"kind":"tx.event","amount_cents":75900}
    Note over Browser: React updates Virtual DOM diff cleanly with ZERO page refresh!
```

---

## 2. Absolute Beginner's Guide to Real-Time Network Protocols and 25 Essential WebSocket Terms

If you have never built a raw networking protocol or WebSocket server before, start right here with plain-English intuition before reading any Go or TypeScript syntax:

| # | Term | Beginner Intuition & Exact Technical Definition |
| :---: | :--- | :--- |
| **1** | **HTTP Request/Response** | Walkie-talkie etiquette where ONLY the browser speaks first (`GET /payments`) and the server speaks once and hangs up (`200 OK`). |
| **2** | **Half-Duplex vs Full-Duplex** | *Half-duplex* means one direction talks at a time (traditional HTTP). *Full-duplex* means BOTH browser and Go server send frames independently whenever they want—like a telephone call! |
| **3** | **HTTP Polling (`setInterval`)** | The browser repeatedly asks *"Anything new yet?"* every 500ms. Even when nothing changed, 99% of replies are empty `{}`—wasting CPU, battery, and bandwidth. |
| **4** | **WebSocket (`ws://` / `wss://`)** | Standard IETF protocol (**RFC 6455**) turning one HTTP handshake into an open, low-overhead TCP tunnel (`wss://` runs over encrypted TLS just like `https://`). |
| **5** | **HTTP `101 Switching Protocols`** | The special HTTP status code saying: *"Stop speaking HTTP text headers on this TCP socket—from the next byte onward, we speak binary WebSocket frames!"* |
| **6** | **`Sec-WebSocket-Key`** | A 16-byte random base64 string sent by Chrome so intermediate dumb caches cannot accidentally replay an old response as a WebSocket handshake. |
| **7** | **`Sec-WebSocket-Accept`** | Base64 of `SHA-1(Sec-WebSocket-Key + "258EAFA5-E914-47DA-95CA-C5AB0DC85B11")`, mathematically proving the server understands RFC 6455. |
| **8** | **HTTP Hijacking (`http.Hijacker`)** | Go's `net/http` escape hatch letting `/ws` take direct ownership of the underlying `net.Conn` TCP socket instead of letting Go auto-close it after serving a response. |
| **9** | **WebSocket Frame** | A compact binary packet (`2` to `14` bytes header + payload) wrapping text JSON (`Opcode 0x1`) or binary bytes (`Opcode 0x2`) over the open TCP stream. |
| **10** | **`FIN` Bit (`0x80`)** | Most-significant bit of Byte 0: `1` means this frame completes the message; `0` means more `Continuation` (`0x0`) frames follow. |
| **11** | **Opcode (`0x0..0xA`)** | 4-bit packet type tag: `0x1` = UTF-8 Text, `0x2` = Binary, `0x8` = Close, `0x9` = Ping, `0xA` = Pong. |
| **12** | **Payload Masking (`XOR`)** | Security rule in RFC 6455 requiring **browsers** to XOR outgoing bytes with a fresh 4-byte random key (`payload[i] ^= key[i % 4]`), stopping buggy proxies from caching fake HTTP requests inside WebSocket bodies. |
| **13** | **`Ping` (`0x9`) / `Pong` (`0xA`)** | Invisible transport heartbeats keeping NAT routers and load balancers from thinking an idle TCP socket died. |
| **14** | **Application-Level `client.ping`** | NOVARIS's JSON heartbeat sent inside Text Frames so React can read `Date.now() - echo_client_sent_at` and display true **RTT milliseconds** (`ms`)—because browsers intentionally hide raw transport `0x9/0xA` timestamps from JS! |
| **15** | **`readyState` (`0..3`)** | Four native browser `WebSocket` integer states: `0` = `CONNECTING`, `1` = `OPEN`, `2` = `CLOSING`, `3` = `CLOSED`. |
| **16** | **Hub (Pub/Sub Fan-Out)** | A Go coordinator map tracking all open `*Client` sockets and copying every incoming payment event to all connected browsers simultaneously. |
| **17** | **Head-of-Line Blocking** | Bug where one slow/disconnected browser stalls a shared loop so fast analysts stop receiving live events. Solved via non-blocking bounded per-client send queues (`cap=64`). |
| **18** | **Deadlines (`SetDeadline`)** | TCP timeout clocks. If forgotten after `Hijack()`, `http.Server`'s 10s `ReadTimeout` kills healthy idle WebSockets every 10 seconds! |
| **19** | **Backpressure Drop/Evict** | Safely disconnecting a browser whose outbound send buffer (`64` slots) fills up because its network stalled, protecting Gateway `/v1/payments` tail latency. |
| **20** | **Bounded Ring Buffer** | Capping browser memory at `MAX_STREAM_EVENTS = 100` (`[newItem, ...prev].slice(0, 100)`) so tabs running 24/7 never leak gigabytes of RAM. |
| **21** | **Exponential Backoff** | Waiting progressively longer between reconnect tries (`600ms`, `1.2s`, `2.4s`, ..., capped at `10s`) so 1,000 browsers don't DDoS a restarting Go pod simultaneously (**Thundering Herd**). |
| **22** | **Vite `ws: true` Proxy** | Configuring `/ws -> ws://127.0.0.1:8080` inside `vite.config.ts` so browser code connects same-origin (`localhost:5173/ws`) without messy cross-port CORS setup. |
| **23** | **React `useRef` Nonce** | Monotonic connection generation ID stored in a ref so delayed `onclose`/`onmessage` events from an older unmounted socket never corrupt a newer socket's UI state. |
| **24** | **Close Code `1000` vs `1006`** | `1000` = clean intentional shutdown (*Normal Closure*); `1006` = abnormal TCP drop without receiving a close frame (triggers auto-reconnect!). |
| **25** | **`aria-live="polite|assertive"`** | Accessibility live region letting screen readers speak settled transactions politely while immediately interrupting on blocked `DECLINED` fraud alerts. |

---

## 3. Protocol Comparison: Short Polling vs Long Polling vs Server-Sent Events vs WebSockets vs gRPC

Choosing **WebSockets** for NOVARIS's real-time dashboard was a deliberate architectural engineering decision based on five concrete criteria:

| Dimension | HTTP Short Polling | HTTP Long Polling | Server-Sent Events (SSE) | WebSockets (`RFC 6455`) | gRPC-Web / HTTP2 |
| :--- | :--- | :--- | :--- | :--- | :--- |
| **Directionality** | Client $\to$ Server request only | Simulated Server $\to$ Client | **1-Way** Server $\to$ Browser only | **True Full-Duplex** (Both ways!) | Streaming (needs Envoy proxy) |
| **Per-Message Wire Framing** | Full HTTP (`~600–900 B` headers/msg) | New HTTP handshake per event | HTTP headers once, text `data:` chunks | **`2–14 B` binary header** after HTTP `101` | Protobuf + HTTP/2 frames |
| **Browser Connection Limit** | Eats HTTP/1.1 pool (`6/origin`) | Holds open HTTP slots | HTTP/1.1 `6`-tab ceiling (`100` on HTTP/2) | Dedicated persistent TCP stream | Subject to browser HTTP/2 mux |
| **Bi-Directional Client Control** | Separate `POST` requests | Separate `POST` requests | **Requires separate `fetch()` calls** | **Same open TCP socket** (`ping`, `probe`, Day 61 triage acks!) | Separate stream or bi-di proxy |
| **Binary Efficiency** | Poor (JSON + headers) | Poor | UTF-8 Text only (needs Base64 for binary) | **Native Text (`0x1`) AND Binary (`0x2`)** | Native Protobuf binary |
| **NOVARIS Verdict** | Rejected (latency + bandwidth waste) | Rejected (connection churn) | Good for 1-way logs, lacks upstream WS frames | **SELECTED (`Day 59`)** | Internal Go-to-Go (`Day 14+`), overkill for Day 59 browser |

---

## 4. First-Principles CS and Wire Math: Inside RFC 6455 Upgrade Handshakes and Binary Framing

### 4.1 Why Browser Sockets Start as HTTP/1.1 Upgrade Before Hijacking Raw TCP

A web browser deliberately **forbids** JavaScript (`window.*`) from calling raw POSIX `connect(ip, port)` TCP syscalls directly, because a malicious ad script could scan corporate intranet ports (`192.168.1.1:22`, Postgres `:5432`, Redis `:6379`) from inside a victim's browser.

RFC 6455 solves this securely:
1. JavaScript executes `new WebSocket("ws://127.0.0.1:5173/ws")`.
2. Chrome opens TCP to `127.0.0.1:5173` and sends an authentic **HTTP/1.1 GET request** carrying four required handshake headers plus an automatic browser-controlled `Origin` header:
   ```http
   GET /ws HTTP/1.1
   Host: 127.0.0.1:8080
   Upgrade: websocket
   Connection: Upgrade
   Sec-WebSocket-Key: dGhlIHNhbXBsZSBub25jZQ==
   Sec-WebSocket-Version: 13
   ```
3. Only if the backend explicitly opts into the protocol switch by responding **`HTTP/1.1 101 Switching Protocols`** with a mathematically valid `Sec-WebSocket-Accept` digest does Chrome allow JavaScript's `onopen` callback to fire! Redis (`:6379`), Postgres (`:5432`), and Kafka (`:9092`) will all reject or ignore HTTP `Upgrade` headers, protecting internal ports completely!

### 4.2 SHA-1 + Base64 Cryptographic Challenge (`Sec-WebSocket-Accept`) Derivation

RFC 6455 Section 4.2.2 defines the exact proof function:

$$\text{AcceptKey}(K_{\text{client}}) = \text{Base64}\Big(\text{SHA1}\big(\text{trim}(K_{\text{client}}) \mathbin{\|} \text{"258EAFA5-E914-47DA-95CA-C5AB0DC85B11"}\big)\Big)$$

Notice the well-known **RFC 6455 Section 1.3 golden test vector** verified directly inside `services/gateway/internal/ws/hub_test.go`:
- Input `Sec-WebSocket-Key`: `"dGhlIHNhbXBsZSBub25jZQ=="`
- Concatenated string: `"dGhlIHNhbXBsZSBub25jZQ==258EAFA5-E914-47DA-95CA-C5AB0DC85B11"` (`60` ASCII bytes)
- 20-byte SHA-1 digest hex: `b37a4f2c c0624f16 90f64606 cf385945 b2bec4ea`
- Base64 output: **`"s3pPLMBiTxaQ9kYGzzhZRbK+xOo="`**

*(Beginner note: Why is SHA-1 still used here even though SHA-1 is deprecated for TLS certificates? Because `Sec-WebSocket-Accept` is NOT an authentication signature or secret hash—it is a pure protocol-conformance domain separator ensuring HTTP proxies cannot confuse WebSocket bytes with HTTP cache entries. Transport secrecy relies on TLS `wss://`.)*

### 4.3 Bit-by-Bit Dissection of the 2-to-14-Byte RFC 6455 Wire Frame Header

Once upgraded, every message travels in compact binary frames:

```text
Byte 0: [ FIN (1 bit) | RSV1 (1) | RSV2 (1) | RSV3 (1) | Opcode (4 bits) ]
          0x80 = 1000_0000                             0x01 = Text, 0x08 = Close, 0x09 = Ping, 0x0A = Pong

Byte 1: [ MASK (1 bit) | Payload Length Indicator (7 bits, value 0..127) ]
          0x80 = Client MUST set 1; Server MUST set 0

Payload Length Encoding Rules (Variable Header Length!):
  - If len <= 125      : 7-bit field IS exact byte length!        (Header = 2 bytes server / 6 bytes client)
  - If len == 126      : Next 2 bytes = Big-Endian uint16 length   (Up to 65,535 bytes; Header = 4B / 8B)
  - If len == 127      : Next 8 bytes = Big-Endian uint64 length   (Large binary streams; Header = 10B / 14B)
```

Let's verify NOVARIS's JSON telemetry packet size on the wire:
- Suppose a `LiveTelemetryEvent` JSON string is **`380` bytes** (`126 <= 380 <= 65535`).
- Server->Client (`MASK=0`): Header uses **`4` bytes**:
  - Byte 0: `0x81` (`FIN=1`, `Opcode=0x1` Text)
  - Byte 1: `0x7E` (`MASK=0`, indicator `126`)
  - Bytes 2–3: `0x01 0x7C` (`0x017C = 1*256 + 124 = 380` bytes!)
  - Total wire bytes = `4 + 380 = 384` bytes (`98.96%` payload efficiency!).

### 4.4 Client-to-Server XOR Masking Math and Why RFC 6455 Enforces It

When Chrome sends `{"action":"client.ping","client_sent_at":1735000000000}` (`N` bytes) upstream to Go Gateway:
1. Browser picks a cryptographically random 32-bit key $M = [m_0, m_1, m_2, m_3]$.
2. Each payload byte $p_i$ is masked cleanly in linear time $O(N)$:
   $$c_i = p_i \oplus m_{i \bmod 4}$$
3. On the Go server inside `ReadFrame(r, true)`:
   - First enforces `masked == true`; an unmasked client packet returns `ErrUnmaskedClientFrame` immediately!
   - Unmasks in place cleanly because XOR is its own inverse ($x \oplus k \oplus k = x$):
     $$p_i = c_i \oplus m_{i \bmod 4}$$

**Why does RFC 6455 force client masking but prohibit server masking?** Because untrusted client scripts in Chrome can craft arbitrary payload strings (`"GET /admin.html HTTP/1.1\r\nHost: evil..."`); masking hides plaintext HTTP signatures from broken transparent proxies along corporate networks! Servers do not execute untrusted user JS payloads, so skipping server masking saves CPU cycles during high-TPS broadcast fan-out!

### 4.5 Bandwidth Overhead Equations: HTTP Polling vs Full-Duplex WebSocket Push

Compare daily network overhead for `50` live Operations Dashboard tabs polling every `500 ms` vs Day 59 WebSockets receiving `15` real payments/sec:

1. **HTTP Short Polling (`2 req/s` per tab $\times$ `50` tabs):**
   - Header overhead per request+response pair $\approx 850\text{ B}$.
   - Idle wasted polling rate: $50 \times 2 \times 850\text{ B/s} = 85,000\text{ B/s} = \mathbf{7.34\text{ GB/day}}$ of pure idle HTTP noise even when **zero payments occur!**
2. **Day 59 WebSocket (`RFC 6455`):**
   - Idle keep-alive Ping (`19 B` total frame every `25s` per client): $50 \times (19 / 25)\text{ B/s} = \mathbf{38\text{ B/s}}$ (`3.28 MB/day` — **$2,237\times$ less idle bandwidth!**).
   - Active transaction push (`15 events/sec`, `4 B` header per `380 B` JSON payload): Overhead fraction = $4 / 384 = \mathbf{1.04\%}$!

---

## 5. Go Backend Systems Architecture: HTTP Hijacking, Clearing Server Deadlines and Backpressure Immunity

### 5.1 Why Calling SetDeadline Matters After http.Hijacker.Hijack

Inspect lines 1138–1143 of [`services/gateway/main.go`](../../../services/gateway/main.go):

```go
server := &http.Server{
	Addr:         fmt.Sprintf(":%s", cfg.Port),
	Handler:      router,
	ReadTimeout:  10 * time.Second,
	WriteTimeout: 10 * time.Second,
	IdleTimeout:  60 * time.Second,
}
```

When Go's `net/http` accepts a TCP socket, it arms the OS socket's `ReadDeadline` (`now + 10s`) **before** calling `SetupServerMux`. If you hijack `conn, brw, _ := w.(http.Hijacker).Hijack()` and forget to reset the deadline, any idle WebSocket will die unexpectedly at `t = 10.0s` with `i/o timeout`!

Inside [`services/gateway/internal/ws/frame.go`](../../../services/gateway/internal/ws/frame.go), `UpgradeHTTP` executes:
```go
_ = conn.SetDeadline(time.Time{})
```
which cancels both inherited deadlines cleanly, letting `readPump` (`60s` Pong wait) and `writePump` (`25s` Ping interval + `5s` write guard) manage TCP health accurately! Also notice `ReadFrame(c.brw, true)` reads from the hijacked **`bufio.ReadWriter`** rather than raw `conn`, preserving any buffered trailing bytes that arrived alongside the HTTP upgrade packet!

### 5.2 Single-Owner Hub Concurrency and Head-of-Line Blocking Prevention

```text
  POST /v1/payments ──┐
                      ├──▶ hub.broadcast (buffered ch 256, non-blocking select!)
  POST /v1/ws/probe ──┘           │
                                  ▼
                       [Hub.run Single Owner] ──▶ clients map[*Client]bool
                          /       |       \
                         ▼        ▼        ▼
                   Client A    Client B   Client C (Stalled TCP!)
                   send[64]    send[64]   send FULL -> Drop & Evict!
                      │           │
                      ▼           ▼
                   fast Tab A   fast Tab B   (Zero blocking on fast tabs or /v1/payments!)
```

Notice two crucial guarantees inside [`hub.go`](../../../services/gateway/internal/ws/hub.go):
1. **Zero Data Races on `clients` Map:** Only the single `Hub.run()` goroutine reads, inserts (`register`), deletes (`unregister`), and closes `client.send`. Zero coarse mutex locks exist on the hot fan-out loop!
2. **Double Non-Blocking Protection:**
   - First boundary (`BroadcastEvent`): if `h.broadcast` (`cap=256`) ever fills under an extreme burst, `default:` logs a warning and returns immediately—never stalling HTTP payment settlement!
   - Second boundary (`h.run` -> `client.send`): if a sleepy client fills its `64`-slot send buffer, `Hub.run` closes its channel and drops that slow socket immediately so every healthy operator dashboard keeps sub-millisecond delivery!

### 5.3 Separating Exclusive readPump and writePump Goroutines for Zero TCP Data Races

In Go, `net.Conn` supports concurrent reads (`readPump`) and writes (`writePump`), **but NEVER two concurrent writes or concurrent `bufio.Writer` flushes**. Therefore:
- **`writePump` alone** owns all `WriteServerFrame` calls (live `tx.event` broadcasts, `server.pong`, keep-alive `OpcodePing`, and `OpcodeClose`).
- **`readPump` alone** parses incoming masked browser frames via `ReadFrame(c.brw, true)` and forwards control replies (`OpcodePong`, `server.pong`) over `c.send` to `writePump`!

---

## 6. React 19 Browser State Machine: useRef Nonce Guards, Exponential Backoff and Bounded Ring Buffers

### 6.1 Why Naive useState + WebSocket Causes Stale Closures and StrictMode Double-Dials

Remember Day 57 (`frontend/src/main.tsx`) mounts `<StrictMode><App /></StrictMode>`! In React 19 development mode, `<StrictMode>` intentionally mounts -> unmounts -> remounts every component once to expose resource-cleanup bugs!
If a naive hook creates `new WebSocket('/ws')` without tracking cleanup cleanly:
- Mount #1 opens Socket A.
- Dev cleanup cancels/closes Socket A -> triggers `Socket A.onclose` asynchronously *after* Mount #2 opened Socket B!
- Without a **`connectNonceRef`** guard, Socket A's delayed `onclose` would mistakenly switch the header badge to `'RECONNECTING'` while Socket B is healthy!

Look at how [`useNovarisWebSocket.ts`](../../../frontend/src/hooks/useNovarisWebSocket.ts) prevents both bugs cleanly:
1. Increments `const myNonce = ++connectNonceRef.current;` before every dial.
2. Every socket callback (`onopen`, `onmessage`, `onerror`, `onclose`) checks `if (myNonce !== connectNonceRef.current) return;` before touching React state!
3. The `useEffect` cleanup sets `manualClosedRef.current = true`, bumps `connectNonceRef.current += 1`, clears pending retry timers, and sends `ws.close(1000, 'Component unmounted')`!

### 6.2 Bounded O(100) FIFO Ring Buffers and Keyed Virtual DOM Table Reconciliation

When an unsolicited `tx.event` arrives in `ws.onmessage`, React commits:
```ts
setEvents((prev) => [normalized, ...prev].slice(0, MAX_STREAM_EVENTS)); // MAX_STREAM_EVENTS = 100
```
Pair that with stable composite keys inside `LiveOpsFeedPane.tsx`:
```tsx
key={`${evt.eventId}-${evt.sequence}`}
```
Because every existing row retains the exact same React `key`, React 19's Fiber reconciler recognizes the `99` untouched rows (`O(N)` pointer match, `0` DOM text/attribute mutations on existing rows), inserts **only 1 new `<tr>`** at index `0`, and pops the oldest row beyond `100`!

### 6.3 Bounded Exponential Backoff Reconnect Math Against Thundering Herds

If Go Gateway restarts while `500` browser consoles are open and every browser reconnects immediately at `0 ms`, all `500` browsers hammer `:8080` at the exact same millisecond. Our hook schedules:

$$\text{delay}(k) = \min\Big(10\,000\text{ ms},\; 600\text{ ms} \times 2^{\min(k - 1,\; 5)}\Big)$$

| Failed Drop Attempt $k$ | Computed Retry Delay | Cumulative Elapsed Wait |
| :---: | :---: | :---: |
| $k = 1$ | **`600 ms`** ($0.6\text{ s}$) | `0.6 s` |
| $k = 2$ | **`1,200 ms`** ($1.2\text{ s}$) | `1.8 s` |
| $k = 3$ | **`2,400 ms`** ($2.4\text{ s}$) | `4.2 s` |
| $k = 4$ | **`4,800 ms`** ($4.8\text{ s}$) | `9.0 s` |
| $k = 5$ | **`9,600 ms`** ($9.6\text{ s}$) | `18.6 s` |
| $k \ge 6$ | **`10,000 ms`** (`MAX_RECONNECT_MS` cap) | Steady `10s` heartbeat retry |

Once a reconnect succeeds (`ws.onopen`), `attemptRef.current = 0` resets immediately!

---

## 7. Data Science and FinTech Operations Perspective: Sub-Second Telemetry Economics and Analyst Triage Latency

Why does real-time WebSocket delivery directly impact **ML fraud economics and model retraining quality** across Phases 4 and 5?

1. **Triage Time-to-Action Under Account Takeover Velocity:** In Phase 4 (`Day 54`), transactions scoring `[30, 70)` enter **`REVIEW`** instead of binary accept/block. If a stolen credit card hits `8` rapid authorizations over `45` seconds and the analyst dashboard polls only once every 30 seconds (or requires manual page refresh), downstream merchants lose $6+$ shipments before the human operator sees the first `REVIEW` row! Sub-second WebSocket push compresses human reaction window down to `< 5 ms` wire delivery + human visual scan.
2. **Eliminating Ground-Truth Selection Bias Ahead of Day 66 Retraining:** Because Day 59 pushes **`SETTLED`**, **`REVIEW`**, AND **`DECLINED`** telemetry onto one unified live feed (`FraudDecision`, `FraudRiskScore`, `FraudSource`, `BreakerState`), operators observe **calibration drift** immediately in real time—for example noticing if `RULE_FALLBACK` (`CircuitBreaker OPEN`) starts routing too many safe orders into `REVIEW`, preparing clean verified `fraud_reviews` labels for Week 10 (`Days 65–69`) Airflow + MLflow + Evidently retraining!

---

## 8. Line-by-Line Code Walkthrough: Go WebSocket Package and Gateway Routing

### 8.1 Pure-Go RFC 6455 Codec (`services/gateway/internal/ws/frame.go`)

- **Constants & Sentinel Errors (`lines 58–90`):** Declares `RFC6455GUID`, `MaxFramePayloadBytes = 64 * 1024` (guards against malformed 4 GiB payload allocation attacks), `Opcode` enum (`0x0..0xA`), and explicit protocol errors (`ErrUnmaskedClientFrame`, `ErrInvalidControlFrame`, `ErrUnsupportedVersion`).
- **`ComputeAcceptKey` (`lines 100–106`):** Concatenates trimmed client key + GUID, computes SHA-1, returns Base64 accept token.
- **`UpgradeHTTP` (`lines 118–174`):** Enforces `GET`, case-insensitive `Upgrade: websocket` + `Connection: ... upgrade ...`, `Sec-WebSocket-Version: 13`, hijacks TCP via `http.Hijacker`, resets `conn.SetDeadline(time.Time{})`, and flushes `HTTP/1.1 101 Switching Protocols` + `Sec-WebSocket-Accept` cleanly.
- **`ReadFrame` (`lines 176–234`):** Reads initial 2 bytes, extracts `FIN`, `Opcode`, `Masked`, `lenField`, enforces `requireMask` on client frames, parses 16-bit (`126`) or 64-bit (`127`) extended length, validates control-frame rules (`FIN=1 && len <= 125`), reads 4-byte `maskKey`, and XOR-unmasks payload bytes in place.
- **`EncodeServerFrame` / `WriteServerFrame` / `EncodeMaskedClientFrame` (`lines 236–305`):** Packs clean unmasked server packets (`FIN=1 | opcode`, variable 7/16/64 length) and client-masked test packets cleanly.

### 8.2 Non-Blocking Fan-Out Hub (`services/gateway/internal/ws/hub.go`)

- **`LiveTelemetryEvent`, `ControlMessage`, `ClientCommand`, `HubStats` (`lines 42–100`):** Defines exact wire contracts serialized cleanly into snake_case JSON (`kind`, `event_id`, `sequence`, `transaction_id`, `amount_cents`, `fraud_risk_score`, `fraud_decision`, `is_probe`, etc.).
- **`Hub.run()` (`lines 142–195`):** Single event-loop goroutine managing `clients` registration, immediate unsolicited **`ws.hello`** control frame dispatch on connect, graceful `unregister`, non-blocking broadcast fan-out with slow-consumer eviction, and clean `<-h.done` teardown.
- **`BroadcastEvent` & `BuildProbeEvent` (`lines 201–263`):** Assigns atomic monotonic `sequence`, UUID fallback `event_id`, UTC timestamp, and queues non-blockingly into `h.broadcast`. `BuildProbeEvent` constructs explicitly labeled `is_probe: true` diagnostic transactions across `cleared`, `review`, and `declined` risk profiles.
- **`Client.readPump` & `Client.writePump` (`lines 310–415`):** Decodes fragmented/masked text frames (`client.ping` -> `server.pong`, `client.emit_probe` -> Hub broadcast), auto-replies to transport `Ping`/`Close` frames, and drives periodic `25s` keep-alive heartbeats.

### 8.3 Gateway Settlement Hook and Endpoints (`services/gateway/main.go`)

1. Package-level `EnsureWebSocketHub()` (`main.go`) initializes the live Hub cleanly during server boot (`Started RFC 6455 WebSocket Hub at ws://localhost:8080/ws`) and drains `hub.Close()` during `SIGINT`/`SIGTERM` shutdown.
2. `SetupServerMux` mounts three Day 59 endpoints cleanly:
   - `GET /ws` -> `wsUpgradeHandler()`
   - `GET /v1/ws/status` -> `wsStatusHandler()` returning `HubStats` JSON
   - `POST /v1/ws/probe` -> `wsProbeHandler()` broadcasting labeled `HTTP_WS_PROBE` events on command
3. `paymentsHandler` invokes `publishLivePaymentTelemetry(...)` on **all three terminal paths**:
   - Fraud `DECLINED` (`HTTP 403`) -> live `status: "declined"` WebSocket push before ledger touch!
   - Event-driven Outbox/Kafka (`HTTP 200`, `DirectCallBypassed`) -> live `status: "initiated"` push!
   - Synchronous OCC Ledger settlement (`HTTP 200`) -> live `status: "settled"` push!

---

## 9. Line-by-Line Code Walkthrough: TypeScript Contracts, Native Hook, UI Stream and Vite Proxy

### 9.1 Immutable Wire Types (`frontend/src/types/telemetry.ts`)

Defines `WsConnectionState`, `WsProbeScenario`, normalized `LiveTelemetryEvent`, wire `RawGatewayTelemetryFrame`, `WsSessionMetadata`, and `UseNovarisWebSocketResult` using `readonly` fields that erase cleanly (`0` runtime bytes) under TypeScript `erasableSyntaxOnly`.

### 9.2 Native Full-Duplex React Hook (`frontend/src/hooks/useNovarisWebSocket.ts`)

- **`resolveWebSocketEndpoint`:** Translates relative proxy paths like `"/ws"` dynamically to `ws://${window.location.host}/ws` (or `wss://` automatically under HTTPS!).
- **`connectSocket` + `connectNonceRef`:** Guards against React 19 StrictMode stale sockets, parses `"ws.hello"`, `"server.pong"` (calculating exact `Date.now() - echo_client_sent_at` RTT ms!), and `"tx.event"` frames cleanly into `MAX_STREAM_EVENTS = 100`.
- **Imperative Controls:** Exposes `sendPing()`, `emitBackendProbe(scenario)`, `disconnect()`, `reconnect()`, and `clearEvents()`.

### 9.3 Responsive Operations Feed (`frontend/src/components/LiveOpsFeedPane.tsx`)

- Builds the operator telemetry card with live status badge (`CONNECTED • FULL-DUPLEX PUSH ACTIVE`), WebSocket URL readout, `Session ID`, `Server Sequence #`, `Full-Duplex Ping RTT`, `Subscribed Tabs`, pause/connect button, ping & probe controls, `tabular-nums` KPI summary grid (`Events Pushed`, `Cleared / Settled`, `Review / Declined`, `Tagged WS Probes`), accessible `sr-only` `aria-live` alert region, clean `Zero Mock Data` waiting box, and LIFO real-time table.

### 9.4 Vite Reverse Proxy (`frontend/vite.config.ts`) and Shell Integration (`App.tsx`, `ShellHeader.tsx`)

- `App.tsx` owns `const wsStream = useNovarisWebSocket(env.webSocketUrl)` cleanly at root shell level so live WebSocket telemetry persists uninterrupted even as operators switch between `Blank Shell`, `Virtual DOM Probe`, `Proxy & Architecture`, and `Live Ops Telemetry`!
- `ShellHeader.tsx` surfaces a live clickable WebSocket status badge (`WS LIVE • <count>`) right in the sticky command header (`header-ws-status-pill`).
- `vite.config.ts` supports both local defaults (`http://127.0.0.1:8080` / `ws://127.0.0.1:8080`) and CI override env vars (`VITE_PROXY_GATEWAY_URL`, `VITE_PROXY_WS_URL`) for isolated multi-port integration tests (`:18080 <-> :15173`).

---

## 10. Real Engineering Bugs Caught and Fixed During Day 59 Build

| Bug Observed | Root Cause Discovered | Concrete Fix Applied & Verified |
| :--- | :--- | :--- |
| **`noUncheckedIndexedAccess` `TS18048` in `LiveOpsFeedPane.tsx`** | Indexing `events[0]` in strict TS 7 yields `LiveTelemetryEvent \| undefined` even after `events.length === 0` guard! | Assigned `const latest = events[0]; if (!latest) return ...;` -> strict narrowing satisfied (`0` TS errors). |
| **`TS2339` on Jest-DOM Matchers in `tests/websocket.test.tsx`** | Strict isolated checking needed explicit `import '@testing-library/jest-dom/vitest';` alongside `requireSocketAt(index)` non-null indexing helper. | Added `@testing-library/jest-dom/vitest` import + `requireSocketAt` helper (`tsc -b --noEmit` -> `0` errors). |
| **`ws_day59_test.go` Referenced Unexported Auth Helpers** | Initial integration test drafted `auth.GenerateTestJWT` instead of reusing `services/gateway`'s shared `newTestServerHarness` + `buildFullStackRequest`. | Refactored cleanly to reuse `newTestServerHarness` + `buildFullStackRequest` -> passes cleanly (`0.02s`). |
| **Default JSDOM `WebSocket` Dial Attempt During `App.test.tsx` / `ui.test.tsx`** | Mounting `<App />` invokes `useNovarisWebSocket('/ws')`, which would dial `localhost:3000/ws` inside non-WS layout tests without a stub. | Added `SilentTestWebSocket` in `frontend/tests/setup.ts` while letting `websocket.test.tsx` mount `MockLiveWebSocket`. |

---

## 11. Testing Architecture and Verification Strategy: Go Race-Free Concurrency, JSDOM Stubs and Real Proxied Wire Checks

NOVARIS avoids "testing only mocks" by verifying Day 59 across **four stacked realism tiers**:
1. **Tier 1 — Binary RFC 6455 Protocol Unit Verification (`internal/ws/hub_test.go`):** Validates byte-exact masking/unmasking, 16-bit extended framing, golden SHA-1 Base64 handshake digests, and `426 Upgrade Required` rejection.
2. **Tier 2 — Real Go Gateway HTTP Mux + `/v1/payments -> /ws` Integration (`ws_day59_test.go` + `go test ./...`):** Fires signed 5-layer JWT+HMAC+Idempotency payments against real `SetupServerMux` and proves live server->client frame receipt over TCP.
3. **Tier 3 — Frontend React 19 UI + Hook Verification (`websocket.test.tsx` + `App.test.tsx` + `ui.test.tsx`):** Tests DOM rendering without page refresh, bidirectional `client.ping -> server.pong` RTT math, `100`-event ring-buffer capping, and fake-timer exponential backoff retries (`15/15` Vitest passing).
4. **Tier 4 — Cross-Process Real Wire E2E (`verify_day59_websocket.ps1` / `.sh`):** Compiles real Go Gateway (`:18080`), boots real Vite dev server (`:15173`), dials native Node v24 `WebSocket('ws://127.0.0.1:15173/ws')` **through Vite's proxy**, receives live `ws.hello` + `server.pong`, triggers `POST /v1/ws/probe?scenario=review`, and verifies real live pushed arrival (`DAY_59_WEBSOCKET_LIVE_VERIFIED`).

---

## 12. Troubleshooting Playbook for WebSockets, Vite Proxies, StrictMode and Firewalls (12 Issues)

| # | Symptom / Error | Exact Root Cause | Fast Verification & Fix |
| :---: | :--- | :--- | :--- |
| **1** | Chrome status stuck on `WS RETRY` / `WebSocket transport unreachable` | Go Gateway (`:8080`) is not running while Vite (`:5173`) is serving React | Start Go Gateway cleanly in Terminal 1 (`cd services/gateway; go run .`). Exponential backoff auto-connects within `<= 10s` or click **Connect WebSocket**. |
| **2** | HTTP `426 Upgrade Required` in browser/curl | Opened `http://127.0.0.1:8080/ws` directly with normal HTTP `GET` without `Upgrade: websocket` | Always connect via `new WebSocket("ws://...")` or curl with `Upgrade: websocket`, `Connection: Upgrade`, `Sec-WebSocket-Version: 13`, and `Sec-WebSocket-Key`. |
| **3** | WebSocket silently closes every **`10.0` seconds** | Inherited Go `http.Server.ReadTimeout` / `WriteTimeout` (`10s`) fired on hijacked `net.Conn` | Verified cleared inside `UpgradeHTTP` via `conn.SetDeadline(time.Time{})` + `25s` keep-alive Ping ticker. |
| **4** | `http.ResponseWriter does not implement http.Hijacker` | Middleware wrapped `w` in a custom response logger struct without forwarding `Hijack()` | Check `loggingMiddleware` passes raw `w` cleanly or implements `Unwrap() http.ResponseWriter`. |
| **5** | `[vite] ws proxy error: read ECONNRESET` on CI shutdown | Verification script exited right as Node's `ws.close(1000)` tore down Vite's proxy TCP pipe | Completely harmless during teardown after `DAY_59_WEBSOCKET_LIVE_VERIFIED` already prints cleanly. |
| **6** | React StrictMode opens TWO sockets in Chrome Network tab | React 19 `<StrictMode>` double-invokes `useEffect` mount -> cleanup -> mount in dev | `connectNonceRef` ignores stale Mount #1 callbacks while `cleanup()` closes Mount #1 cleanly (`code 1000`). |
| **7** | Broadcast arrives only on 1 browser tab, not 2 tabs | Using a single `net.Conn` variable instead of a multi-subscriber `map[*Client]bool` Hub | `Hub.run` fans out to EVERY registered `*Client`; check `ws-session-id` differs across tabs and `Subscribed Tabs` increments cleanly! |
| **8** | Browser throws `ERR_BLOCKED_BY_CLIENT` or mixed-content block | Page served over `https://` dialing insecure `ws://` instead of encrypted `wss://` | `resolveWebSocketEndpoint('/ws')` automatically checks `window.location.protocol === 'https:'` and upgrades to `wss://`. |
| **9** | Proxy / Nginx drops idle WebSockets at `60` seconds | Reverse proxies enforce default `proxy_read_timeout 60s` on silent TCP sockets | Go Gateway's `25s` transport `OpcodePing` keeps idle NAT & proxy timers reset continuously (`25s < 60s`). |
| **10** | Chrome RAM grows after hours of live payments | Appending unbounded `[newEvent, ...prev]` infinitely without slice cap | `useNovarisWebSocket.ts` enforces `.slice(0, MAX_STREAM_EVENTS)` (`100` rows max) keeping heap memory strictly flat. |
| **11** | `client.ping` RTT displays stale latency | Native `OpcodePing (0x9)` hides timestamps from browser JS | Always use NOVARIS's application-level `{ action: "client.ping", client_sent_at: Date.now() }` -> `server.pong` JSON envelope! |
| **12** | Corporate firewall blocks plain TCP WebSockets | Strict deep-packet-inspection proxy drops unmasked or non-TLS WebSockets on port `80` | Browser masks every frame automatically per RFC 6455; production Phase 6 (`AWS ALB / TLS`) uses `wss://` on port `443`. |

---

## 13. Hands-On Interactive Verification Labs (Labs A-D: Dual-Tab Fan-Out, RTT Ping and Gateway Restart)

### Lab A: Multi-Tab Zero-Refresh Fan-Out Proof
1. Launch **Terminal 1**: `cd services/gateway; go run .`
2. Launch **Terminal 2**: `cd frontend; npm run dev`
3. Open **two** side-by-side Chrome windows at `http://127.0.0.1:5173/`, click **Live WS Stream** in both, and confirm `Subscribed Tabs` displays **`2 active`** while each window shows a distinct `Session ID`.
4. Click **Probe: Review** (`Probe: Declined` / `Probe: Cleared`) in Tab 1 -> confirm **BOTH Tab 1 and Tab 2** render the new transaction row instantaneously with matching server `#sequence` and **zero page refresh**.

### Lab B: Real Terminal `POST /v1/ws/probe` Push Observation
With Chrome open on `Live WS Stream`, execute in PowerShell **Terminal 3**:
```powershell
Invoke-RestMethod -Method Post -Uri "http://127.0.0.1:8080/v1/ws/probe?scenario=declined"
```
Observe the red **`DECLINED`** (`$8,900.00`, `92.4%`) row prepend to the top of the table immediately while the sticky header status pill increments cleanly to **`WS LIVE • 1`**.

### Lab C: Full-Duplex Application RTT Latency Measurement
Click **Full-Duplex Ping RTT** (`Zap` button) in Chrome -> inspect DevTools `Network -> WS -> Frames` tab:
- Green **Up Arrow (`client -> server`)**: `{"action":"client.ping","client_sent_at":...}` (masked by Chrome)
- White **Down Arrow (`server -> client`)**: `{"kind":"server.pong","echo_client_sent_at":...,"sequence":...}`
- UI card updates **`Full-Duplex Ping RTT`** cleanly in `ms` (`typically 0–3 ms` localhost).

### Lab D: Chaos Resilience & Auto-Reconnect Recovery
1. Kill Terminal 1 (`Ctrl+C` on Go Gateway) while watching Chrome -> UI badge switches cleanly to **`RECONNECTING (BACKOFF ATTEMPT #1)`** (`#2`, `#3`...).
2. Re-run `go run .` in Terminal 1 **without refreshing Chrome** -> within seconds Chrome reconnects automatically (`CONNECTED • FULL-DUPLEX PUSH ACTIVE`) and starts receiving fresh events!

---

## 14. Principal Systems and Frontend Interview Q&A Bank (18 Deep Questions)

1. **Why can't JavaScript open raw TCP sockets directly without an HTTP `101 Switching Protocols` handshake?**  
   *Security sandboxing (preventing browser port-scanning attacks against internal corporate DBs/Redis) and transparent proxy traversal over standard ports `80`/`443`.*
2. **Walk through the exact calculation of `Sec-WebSocket-Accept` from `Sec-WebSocket-Key`.**  
   *Trim key, concatenate `"258EAFA5-E914-47DA-95CA-C5AB0DC85B11"`, compute 20-byte SHA-1 digest, Base64-encode (`dGhlIHNhbXBsZSBub25jZQ==` -> `s3pPLMBiTxaQ9kYGzzhZRbK+xOo=`).*
3. **Why does RFC 6455 require masking on client->server frames yet forbid masking on server->client frames?**  
   *Prevents untrusted client scripts from forging unmasked HTTP cache-poisoning patterns across naive proxies; servers don't run untrusted payloads and skip XOR overhead on fan-out.*
4. **What happens if a Go `http.Server` has `ReadTimeout: 10s` and you hijack a WebSocket without calling `SetDeadline`?**  
   *The inherited kernel socket read deadline fires at `t = 10s`, killing idle persistent WebSocket streams with `i/o timeout`. Calling `conn.SetDeadline(time.Time{})` immediately after `Hijack()` fixes it.*
5. **Why must `ReadFrame` read from `brw` returned by `Hijack()`, not raw `conn`?**  
   *`net/http`'s `bufio.Reader` may already have buffered client WebSocket bytes in RAM right after reading HTTP headers; reading raw `conn` directly would drop those buffered bytes and corrupt stream alignment.*
6. **How does `internal/ws.Hub` prevent a single slow browser from stalling `/v1/payments`?**  
   *Two decoupled buffered non-blocking stages: `BroadcastEvent` writes non-blockingly into `hub.broadcast` (`cap 256`), and `Hub.run` uses `select { case c.send <- msg: default: evict slow client }` (`cap 64`), isolating fast tabs & HTTP settlement latency.*
7. **Why use one `writePump` goroutine instead of calling `conn.Write` directly inside `Hub.run`?**  
   *Writing directly to TCP from `Hub.run` blocks the entire broadcast loop on slow TCP syscalls, AND concurrent writes from `Hub` + `Pong` + `Ping` would trigger Go data races on `bufio.Writer` and TCP framing.*
8. **Why does browser WebSocket JS need an application-level `client.ping -> server.pong` JSON envelope alongside transport `0x9`/`0xA` frames?**  
   *Chrome responds to binary transport `0x9` Pings automatically at the C++ network stack without exposing timestamps or events to JavaScript `onmessage`; JSON `client.ping` lets React compute accurate end-to-end RTT in `ms`.*
9. **What triggers `WebSocket` close code `1006` vs `1000`, and how should React handle each?**  
   *`1000` is clean intentional close (user paused or unmounted -> no reconnect); `1006` is abnormal TCP drop without Close handshake (network blip or server restart -> trigger exponential backoff reconnect).*
10. **Why guard every `WebSocket` event handler with `connectNonceRef` inside React 19?**  
    *Prevents React 19 StrictMode double-mounts or rapid route transitions from allowing delayed `onclose`/`onmessage` events of an older dying socket to corrupt the active socket's state.*
11. **What is the algorithmic complexity of React's table update when keeping a bounded `MAX_STREAM_EVENTS = 100` LIFO buffer?**  
    *O(100) constant-bounded memory & pointer key diff (`key="${eventId}-${sequence}"`), inserting 1 new `<tr>` at index 0 while leaving existing DOM rows intact.*
12. **Why choose WebSockets over Server-Sent Events (SSE) for NOVARIS Phase 5?**  
    *Both push server->browser, but SSE is strictly one-way (unable to dispatch `client.ping` RTT probes or future client WS commands over the same persistent socket) and hits HTTP/1.1's `6`-connection-per-origin browser cap.*
13. **How do you size `proxy` timeouts (`Nginx` / `AWS ALB` / `Vite`) for WebSockets?**  
    *Server keep-alive Ping interval (`25s`) MUST be comfortably less than intermediate proxy idle timeouts (`60s`) so NAT/proxy flow tables never silently expire open analyst tabs.*
14. **Why avoid mutating `document` or storing WS streams only inside `LiveOpsFeedPane` instead of `App.tsx`?**  
    *Lifting `useNovarisWebSocket` to `App.tsx` keeps the single TCP connection alive seamlessly when an analyst hops to `Virtual DOM Probe` or `Proxy & Architecture` and back to `Live WS Stream` (`0` reconnect churn).*
15. **How does Day 59 preserve Day 58's strict `Zero Mock Data` discipline while still letting operators test server push interactively?**  
    *Empty state renders `0` fake rows; explicit operator actions (`POST /v1/ws/probe` or `client.emit_probe`) trigger genuine Go-generated events tagged clearly `is_probe: true` (`WS_PROBE` badge) distinct from authentic `LIVE_GATEWAY` payments.*
16. **Explain Vite's `ws: true` reverse proxy role during local development.**  
    *Terminates browser `ws://127.0.0.1:5173/ws` on the exact SPA origin and tunnels the raw HTTP `101` upgraded TCP stream transparently to `ws://127.0.0.1:8080/ws`, eliminating CORS & cross-port friction.*
17. **What TypeScript `tsconfig` flag caught `events[0]` in `LiveOpsFeedPane.tsx` and why is it valuable for WebSocket parsers?**  
    *`noUncheckedIndexedAccess: true` forces explicit undefined guards (`const latest = events[0]; if (!latest) ...`), preventing runtime `Cannot read properties of undefined` crashes on partial/empty stream frames.*
18. **What security checks are needed before scaling NOVARIS `/ws` beyond localhost into Phase 6 Cloud/K8s?**  
    *Enforce `wss://` TLS termination, validate WebSocket `Origin` allow-list + JWT auth token on upgrade (or short-lived WS ticket endpoint), rate-limit upgrade storms, and switch fan-out Hub to Redis Pub/Sub or Kafka consumer groups across multiple Gateway replicas.*

---

## 15. Complete Verbatim Executed Command Outputs (`verify_day59_websocket.ps1`, `verify_day58_ui.ps1`, `verify_day57_react.ps1`, `go test ./...`)

### 15.1 Exact Observed Full-Stack Verification (`verify_day59_websocket.ps1` -> `verify_day58_ui.ps1` -> `verify_day57_react.ps1`)

```text
==================================================================
 NOVARIS DAY 59 VERIFICATION: Full-Duplex Go WS Hub + React Live
==================================================================
[1/5] Running Go RFC 6455 codec & Gateway /ws broadcast tests...
ok      github.com/charan21042005/novaris/services/gateway/internal/ws  (cached)
ok      github.com/charan21042005/novaris/services/gateway      0.298s
[2/5] Running React TypeScript, Vitest (15/15) & Vite production build...

> novaris-ops-dashboard@0.1.0 typecheck
> tsc -b --noEmit

> novaris-ops-dashboard@0.1.0 test
> vitest run

 ✓ tests/App.test.tsx (5 tests) 440ms
 ✓ tests/ui.test.tsx (5 tests) 481ms
 ✓ tests/websocket.test.tsx (5 tests) 606ms

 Test Files  3 passed (3)
      Tests  15 passed (15)
   Duration  3.62s

> novaris-ops-dashboard@0.1.0 build
> tsc -b && vite build

✓ 2282 modules transformed.
dist/index.html                             2.13 kB │ gzip:  1.11 kB
dist/assets/index-65CoO7xR.css             45.50 kB │ gzip:  8.44 kB
dist/assets/rolldown-runtime-Dl_DZoUm.js    0.59 kB │ gzip:  0.35 kB
dist/assets/ui-vendor-BCI-L8E3.js          36.59 kB │ gzip: 12.85 kB │ map:   163.80 kB
dist/assets/index-CmYtvVTX.js              78.61 kB │ gzip: 23.05 kB │ map:   300.92 kB
dist/assets/react-vendor-BYLPa9Sz.js      217.89 kB │ gzip: 67.93 kB │ map: 1,051.82 kB
✓ built in 625ms
[3/5] Building & booting Go Gateway WS Hub on http://127.0.0.1:18080...
2026/12/24 11:24:20  Started RFC 6455 WebSocket Hub at ws://localhost:18080/ws (protocol=RFC 6455)
2026/12/24 11:24:21 [HTTP] GET /healthz from 127.0.0.1:50061 in 0s
[4/5] Booting Vite dev proxy on http://127.0.0.1:15173 (/ws -> ws://127.0.0.1:18080)...
  VITE v8.4.5  ready in 618 ms
[5/5] Executing live WebSocket handshake, ping/pong & unsolicited broadcast via Vite /ws...
2026/12/24 11:24:22 [HTTP] GET /ws from 127.0.0.1:53915 in 999.3µs
  -> WS Hello   : session=ws-b331c599 protocol=RFC 6455 Full-Duplex
  -> WS Pong RTT: server sequence=#0 clients=1
2026/12/24 11:24:22 [HTTP] POST /v1/ws/probe from 127.0.0.1:53916 in 0s
  -> Live Push  : tx=probe-59e0ff1c amount_cents=249000 decision=REVIEW seq=#1
DAY_59_WEBSOCKET_LIVE_VERIFIED
...
DAY_58_TAILWIND_SHADCN_SHELL_VERIFIED
...
DAY_57_REACT_VITE_SHELL_VERIFIED
```

### 15.2 Exact Observed Full Go Gateway Package Regression (`go test ./...`)

```text
ok  github.com/charan21042005/novaris/services/gateway                         35.877s
ok  github.com/charan21042005/novaris/services/gateway/cmd/e2eprobe             1.383s
ok  github.com/charan21042005/novaris/services/gateway/cmd/phase1audit          0.766s
ok  github.com/charan21042005/novaris/services/gateway/cmd/phase2audit          3.372s
ok  github.com/charan21042005/novaris/services/gateway/cmd/phase3audit         42.697s
ok  github.com/charan21042005/novaris/services/gateway/cmd/phase4audit          4.410s
ok  github.com/charan21042005/novaris/services/gateway/cmd/verifyregression    32.305s
ok  github.com/charan21042005/novaris/services/gateway/internal/ws             1.886s / 2.107s
(Duration: 1m27s | Exit Code: 0 across all tested Go Gateway packages)
```

---

## 16. Step-by-Step Reproduction Commands (Windows PowerShell and Linux/macOS/WSL2 Bash)

### 16.1 Automated Certification Gate (Single Command)

```powershell
# Windows PowerShell (runs Go WS + React typecheck + Vitest 15/15 + Vite build + Live Proxied WS E2E):
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris"
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\frontend\verify_day59_websocket.ps1
```

```bash
# Linux / macOS / WSL2 Bash:
bash ./scripts/frontend/verify_day59_websocket.sh
```

### 16.2 Interactive Dual-Server Development Session (`:8080` + `:5173`)

```powershell
# Terminal 1 — Go API Gateway + WebSocket Hub:
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\gateway"
go run .

# Terminal 2 — React 19 Vite Operations Console:
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\frontend"
npm run dev

# Terminal 3 — Push live probe frames into open Chrome tab (no refresh!):
Invoke-RestMethod -Method Post -Uri "http://127.0.0.1:8080/v1/ws/probe?scenario=cleared"
Invoke-RestMethod -Method Post -Uri "http://127.0.0.1:8080/v1/ws/probe?scenario=review"
Invoke-RestMethod -Method Post -Uri "http://127.0.0.1:8080/v1/ws/probe?scenario=declined"
Invoke-RestMethod -Method Get  -Uri "http://127.0.0.1:8080/v1/ws/status"
```

---
---

## 17. Appendix A — Complete Verbatim Go WebSocket Source (`frame.go`, `hub.go`, `hub_test.go`, `ws_day59_test.go`)

#### Verbatim Source: [`services/gateway/internal/ws/frame.go`](../../../services/gateway/internal/ws/frame.go)

```go
// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 5: REAL-TIME FULL-DUPLEX WEBSOCKET PROTOCOL ENGINE (Phase 5, Day 59)
// FILE: services/gateway/internal/ws/frame.go
// PURPOSE: Pure-Go RFC 6455 WebSocket HTTP/1.1 Upgrade & Binary Frame Codec
// ==============================================================================
//
// 📚 BEGINNER-TO-PRINCIPAL PROTOCOL ARCHITECTURE (RFC 6455 IN PURE GO):
//
// 1. ONE-SHOT HTTP/1.1 UPGRADE HANDSHAKE (RFC 6455 SECTION 4):
//    A browser WebSocket NEVER opens a raw non-HTTP TCP socket directly (that
//    would bypass firewalls and CORS origins). Instead, it begins as HTTP/1.1:
//      GET /ws HTTP/1.1
//      Upgrade: websocket
//      Connection: Upgrade
//      Sec-WebSocket-Key: dGhlIHNhbXBsZSBub25jZQ==
//      Sec-WebSocket-Version: 13
//
//    To prove to the browser this endpoint genuinely understands WebSockets
//    (and isn't a confused caching HTTP proxy), the server appends the fixed
//    RFC 6455 magic GUID "258EAFA5-E914-47DA-95CA-C5AB0DC85B11", computes the
//    SHA-1 digest, Base64-encodes it, and responds:
//      HTTP/1.1 101 Switching Protocols
//      Upgrade: websocket
//      Connection: Upgrade
//      Sec-WebSocket-Accept: s3pPLMBiTxaQ9kYGzzhZRbK+xOo=
//
// 2. TCP CONNECTION HIJACKING (`http.Hijacker`):
//    Once `101 Switching Protocols` flushes over the wire, HTTP request-response
//    semantics end permanently. Calling `w.(http.Hijacker).Hijack()` hands us
//    the raw TCP `net.Conn` and `bufio.Reader` so Go stays open for hours—
//    pushing frames asynchronously in BOTH directions over one TCP socket!
//
// 3. COMPACT BINARY WIRE FRAMING (2–14 BYTES OVERHEAD VS ~800 B HTTP HEADERS):
//     0                   1                   2                   3
//     0 1 2 3 4 5 6 7 8 9 0 1 2 3 4 5 6 7 8 9 0 1 2 3 4 5 6 7 8 9 0 1
//    +-+-+-+-+-------+-+-------------+-------------------------------+
//    |F|R|R|R| opcode|M| Payload len |    Extended payload length    |
//    |I|S|S|S|  (4)  |A|     (7)     |             (16/64)           |
//    |N|V|V|V|       |S|             |   (if payload len==126/127)   |
//    | |1|2|3|       |K|             |                               |
//    +-+-+-+-+-------+-+-------------+ - - - - - - - - - - - - - - - +
//    |     Extended payload length continued, if payload len == 127  |
//    + - - - - - - - - - - - - - - - +-------------------------------+
//    |                               |Masking-key, if MASK set to 1  |
//    +-------------------------------+-------------------------------+
//    | Masking-key (continued)       |          Payload Data         |
//    +-------------------------------- - - - - - - - - - - - - - - - +
//
//    Notice RFC 6455 Security Rules:
//    - Client -> Server frames MUST set MASK=1 and XOR every payload byte using
//      a fresh 32-bit random key (`payload[i] ^= mask[i%4]`) to prevent proxy
//      cache-poisoning attacks.
//    - Server -> Client frames MUST set MASK=0 (unmasked) for minimal CPU cost.
// ==============================================================================

package ws

import (
	"bufio"
	"crypto/sha1"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"time"
)

const (
	// RFC6455GUID is the mandatory constant concatenated to Sec-WebSocket-Key during handshake.
	RFC6455GUID = "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"

	// MaxFramePayloadBytes bounds incoming frames cleanly against memory exhaustion DoS.
	MaxFramePayloadBytes = 64 * 1024 // 64 KiB
)

// Opcode enumerates RFC 6455 WebSocket 4-bit frame types.
type Opcode byte

const (
	OpcodeContinuation Opcode = 0x0
	OpcodeText         Opcode = 0x1
	OpcodeBinary       Opcode = 0x2
	OpcodeClose        Opcode = 0x8
	OpcodePing         Opcode = 0x9
	OpcodePong         Opcode = 0xA
)

var (
	ErrNotUpgradeRequest   = errors.New("ws: missing HTTP Upgrade: websocket or Connection: Upgrade header")
	ErrUnsupportedVersion  = errors.New("ws: Sec-WebSocket-Version must equal 13")
	ErrMissingWebSocketKey = errors.New("ws: missing Sec-WebSocket-Key header")
	ErrHijackNotSupported  = errors.New("ws: http.ResponseWriter does not implement http.Hijacker")
	ErrUnmaskedClientFrame = errors.New("ws: RFC 6455 violation — client frames must be masked")
	ErrPayloadTooLarge     = errors.New("ws: frame payload exceeds MaxFramePayloadBytes")
	ErrInvalidControlFrame = errors.New("ws: control frames must have FIN=1 and payload <= 125 bytes")
)

// Frame represents a single decoded RFC 6455 WebSocket frame.
type Frame struct {
	FIN     bool
	Opcode  Opcode
	Masked  bool
	Payload []byte
}

// ComputeAcceptKey returns the RFC 6455 Section 4.2.2 `Sec-WebSocket-Accept` hash
// derived from the client's `Sec-WebSocket-Key`.
func ComputeAcceptKey(clientKey string) string {
	h := sha1.New()
	_, _ = io.WriteString(h, strings.TrimSpace(clientKey)+RFC6455GUID)
	return base64.StdEncoding.EncodeToString(h.Sum(nil))
}

// headerContainsToken checks comma-separated HTTP header lists case-insensitively
// (needed because browsers/proxies may send `Connection: keep-alive, Upgrade`).
func headerContainsToken(headerVal, target string) bool {
	for _, part := range strings.Split(headerVal, ",") {
		if strings.EqualFold(strings.TrimSpace(part), target) {
			return true
		}
	}
	return false
}

// UpgradeHTTP validates the RFC 6455 HTTP/1.1 Upgrade request, hijacks the underlying
// TCP socket, clears inherited server read/write deadlines, and sends `101 Switching Protocols`.
func UpgradeHTTP(w http.ResponseWriter, r *http.Request) (net.Conn, *bufio.ReadWriter, error) {
	if r.Method != http.MethodGet {
		http.Error(w, `{"error":"method_not_allowed"}`, http.StatusMethodNotAllowed)
		return nil, nil, ErrNotUpgradeRequest
	}
	if !strings.EqualFold(strings.TrimSpace(r.Header.Get("Upgrade")), "websocket") ||
		!headerContainsToken(r.Header.Get("Connection"), "upgrade") {
		http.Error(w, `{"error":"upgrade_required","message":"expected WebSocket HTTP Upgrade handshake"}`, http.StatusUpgradeRequired)
		return nil, nil, ErrNotUpgradeRequest
	}
	if strings.TrimSpace(r.Header.Get("Sec-WebSocket-Version")) != "13" {
		w.Header().Set("Sec-WebSocket-Version", "13")
		http.Error(w, `{"error":"unsupported_ws_version"}`, http.StatusBadRequest)
		return nil, nil, ErrUnsupportedVersion
	}
	clientKey := strings.TrimSpace(r.Header.Get("Sec-WebSocket-Key"))
	if clientKey == "" {
		http.Error(w, `{"error":"missing_ws_key"}`, http.StatusBadRequest)
		return nil, nil, ErrMissingWebSocketKey
	}

	hijacker, ok := w.(http.Hijacker)
	if !ok {
		http.Error(w, `{"error":"hijack_unsupported"}`, http.StatusInternalServerError)
		return nil, nil, ErrHijackNotSupported
	}

	conn, brw, err := hijacker.Hijack()
	if err != nil {
		return nil, nil, fmt.Errorf("ws: hijacking TCP socket: %w", err)
	}

	// Clear Go http.Server's ReadTimeout/WriteTimeout inherited on the hijacked net.Conn
	// so idle long-lived dashboard streams are NOT severed after 10 seconds!
	_ = conn.SetDeadline(time.Time{})

	acceptKey := ComputeAcceptKey(clientKey)
	handshake := fmt.Sprintf(
		"HTTP/1.1 101 Switching Protocols\r\n"+
			"Upgrade: websocket\r\n"+
			"Connection: Upgrade\r\n"+
			"Sec-WebSocket-Accept: %s\r\n"+
			"X-Novaris-Protocol: rfc6455\r\n\r\n",
		acceptKey,
	)

	if _, err := brw.WriteString(handshake); err != nil {
		_ = conn.Close()
		return nil, nil, fmt.Errorf("ws: writing 101 handshake: %w", err)
	}
	if err := brw.Flush(); err != nil {
		_ = conn.Close()
		return nil, nil, fmt.Errorf("ws: flushing 101 handshake: %w", err)
	}

	return conn, brw, nil
}

// ReadFrame parses one RFC 6455 frame from `r`. Setting `requireMask=true` enforces
// strict server-side client-masking compliance per RFC 6455 Section 5.1.
func ReadFrame(r io.Reader, requireMask bool) (Frame, error) {
	var header [2]byte
	if _, err := io.ReadFull(r, header[:]); err != nil {
		return Frame{}, err
	}

	fin := (header[0] & 0x80) != 0
	opcode := Opcode(header[0] & 0x0F)
	masked := (header[1] & 0x80) != 0
	lenField := uint64(header[1] & 0x7F)

	if requireMask && !masked {
		return Frame{}, ErrUnmaskedClientFrame
	}

	var payloadLen uint64
	switch lenField {
	case 126:
		var ext [2]byte
		if _, err := io.ReadFull(r, ext[:]); err != nil {
			return Frame{}, err
		}
		payloadLen = uint64(binary.BigEndian.Uint16(ext[:]))
	case 127:
		var ext [8]byte
		if _, err := io.ReadFull(r, ext[:]); err != nil {
			return Frame{}, err
		}
		payloadLen = binary.BigEndian.Uint64(ext[:])
	default:
		payloadLen = lenField
	}

	isControl := (opcode & 0x08) != 0
	if isControl && (!fin || payloadLen > 125) {
		return Frame{}, ErrInvalidControlFrame
	}
	if payloadLen > MaxFramePayloadBytes {
		return Frame{}, fmt.Errorf("%w: %d bytes", ErrPayloadTooLarge, payloadLen)
	}

	var maskKey [4]byte
	if masked {
		if _, err := io.ReadFull(r, maskKey[:]); err != nil {
			return Frame{}, err
		}
	}

	payload := make([]byte, payloadLen)
	if payloadLen > 0 {
		if _, err := io.ReadFull(r, payload); err != nil {
			return Frame{}, err
		}
		if masked {
			for i := range payload {
				payload[i] ^= maskKey[i&3]
			}
		}
	}

	return Frame{
		FIN:     fin,
		Opcode:  opcode,
		Masked:  masked,
		Payload: payload,
	}, nil
}

// EncodeServerFrame packs an unmasked RFC 6455 server->client frame directly into bytes.
func EncodeServerFrame(opcode Opcode, payload []byte) []byte {
	n := len(payload)
	var header []byte

	firstByte := byte(0x80) | byte(opcode&0x0F) // FIN=1, RSV=000, Opcode
	switch {
	case n <= 125:
		header = []byte{firstByte, byte(n)}
	case n <= 65535:
		header = make([]byte, 4)
		header[0] = firstByte
		header[1] = 126
		binary.BigEndian.PutUint16(header[2:4], uint16(n))
	default:
		header = make([]byte, 10)
		header[0] = firstByte
		header[1] = 127
		binary.BigEndian.PutUint64(header[2:10], uint64(n))
	}

	frameBytes := make([]byte, len(header)+n)
	copy(frameBytes, header)
	copy(frameBytes[len(header):], payload)
	return frameBytes
}

// WriteServerFrame writes a complete unmasked RFC 6455 frame and flushes if `w` is buffered.
func WriteServerFrame(w io.Writer, opcode Opcode, payload []byte) error {
	raw := EncodeServerFrame(opcode, payload)
	if _, err := w.Write(raw); err != nil {
		return err
	}
	if flusher, ok := w.(*bufio.Writer); ok {
		return flusher.Flush()
	}
	if rw, ok := w.(*bufio.ReadWriter); ok {
		return rw.Flush()
	}
	return nil
}

// EncodeMaskedClientFrame builds a valid masked RFC 6455 frame for client tests & probes.
func EncodeMaskedClientFrame(opcode Opcode, payload []byte, maskKey [4]byte) []byte {
	n := len(payload)
	var header []byte
	firstByte := byte(0x80) | byte(opcode&0x0F)
	switch {
	case n <= 125:
		header = []byte{firstByte, byte(0x80 | byte(n))}
	case n <= 65535:
		header = make([]byte, 4)
		header[0] = firstByte
		header[1] = 0x80 | 126
		binary.BigEndian.PutUint16(header[2:4], uint16(n))
	default:
		header = make([]byte, 10)
		header[0] = firstByte
		header[1] = 0x80 | 127
		binary.BigEndian.PutUint64(header[2:10], uint64(n))
	}

	out := make([]byte, len(header)+4+n)
	copy(out, header)
	copy(out[len(header):len(header)+4], maskKey[:])
	for i := range payload {
		out[len(header)+4+i] = payload[i] ^ maskKey[i&3]
	}
	return out
}
```

#### Verbatim Source: [`services/gateway/internal/ws/hub.go`](../../../services/gateway/internal/ws/hub.go)

```go
// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 5: REAL-TIME FULL-DUPLEX WEBSOCKET BROADCAST HUB (Phase 5, Day 59)
// FILE: services/gateway/internal/ws/hub.go
// PURPOSE: Concurrent Fan-Out Subscriber Hub & Typed Telemetry Push Engine
// ==============================================================================
//
// 📚 CONCURRENCY & BACKPRESSURE DESIGN ("WHY A DEDICATED HUB + PER-CLIENT PUMP?"):
//    Suppose 100 Chrome analysts are connected over `/ws` while Go Gateway processes
//    5,000 payments/sec. If `paymentsHandler` wrote directly to each TCP `net.Conn`
//    inline inside HTTP settlement, ONE slow mobile laptop with stalled TCP ACK
//    buffers would block the payment settlement goroutine across ALL merchants!
//
//    To eliminate head-of-line blocking:
//    1. Single Hub Event Loop (`Hub.run`): Owns the subscriber map (`map[*Client]bool`)
//       with zero lock contention during fan-out.
//    2. Bounded Non-Blocking Per-Client Queue (`send chan outboundMessage`, cap=64):
//       `select { case c.send <- msg: default: drop & evict slow consumer }` keeps
//       `/v1/payments` sub-millisecond even when a browser tab goes stale.
//    3. Dedicated `writePump` & `readPump` per Client:
//       - `writePump` is the EXCLUSIVE writer to `c.conn` (zero concurrent TCP writes!),
//         interleaving text broadcasts cleanly with `25s` RFC 6455 keep-alive Pings.
//       - `readPump` decodes full-duplex browser commands (`client.ping -> server.pong`,
//         `client.emit_probe -> live broadcast`) and honors `OpcodePing` / `OpcodeClose`.
// ==============================================================================

package ws

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
)

const (
	defaultWriteWait      = 5 * time.Second
	defaultPongWait       = 60 * time.Second
	defaultPingPeriod     = 25 * time.Second
	defaultClientSendCap  = 64
	defaultBroadcastCap   = 256
)

// LiveTelemetryEvent defines the immutable JSON event contract pushed from Go Gateway
// to every subscribed React Operations Dashboard tab in real time (`zero refresh`).
type LiveTelemetryEvent struct {
	Kind            string    `json:"kind"` // Always "tx.event" for stream rows
	EventID         string    `json:"event_id"`
	EventType       string    `json:"event_type"`
	Sequence        uint64    `json:"sequence"`
	TransactionID   string    `json:"transaction_id"`
	MerchantID      string    `json:"merchant_id"`
	PayerID         string    `json:"payer_id"`
	PayeeID         string    `json:"payee_id"`
	AmountCents     int64     `json:"amount_cents"`
	Currency        string    `json:"currency"`
	Status          string    `json:"status"`
	FraudRiskScore  *float64  `json:"fraud_risk_score,omitempty"`
	FraudDecision   string    `json:"fraud_decision,omitempty"`
	FraudSource     string    `json:"fraud_source,omitempty"`
	BreakerState    string    `json:"breaker_state,omitempty"`
	InferenceMs     float64   `json:"inference_ms,omitempty"`
	IsProbe         bool      `json:"is_probe"`
	Message         string    `json:"message"`
	Timestamp       time.Time `json:"timestamp"`
}

// ControlMessage carries full-duplex session greetings (`ws.hello`) and RTT pongs (`server.pong`).
type ControlMessage struct {
	Kind             string    `json:"kind"` // "ws.hello" | "server.pong"
	SessionID        string    `json:"session_id"`
	ConnectedClients int64     `json:"connected_clients"`
	Sequence         uint64    `json:"sequence"`
	EchoClientSentAt int64     `json:"echo_client_sent_at,omitempty"`
	Protocol         string    `json:"protocol"`
	HeartbeatMs      int64     `json:"heartbeat_ms"`
	ServerTimestamp  time.Time `json:"server_timestamp"`
}

// ClientCommand decodes bidirectional browser -> Go WebSocket JSON frames.
type ClientCommand struct {
	Action       string `json:"action"` // "client.ping" | "client.emit_probe"
	ClientSentAt int64  `json:"client_sent_at,omitempty"`
	Scenario     string `json:"scenario,omitempty"` // Optional probe flavor: "cleared" | "review" | "declined"
}

// HubStats exposes operational WebSocket health telemetry for `/v1/ws/status`.
type HubStats struct {
	Protocol        string `json:"protocol"`
	ActiveClients   int64  `json:"active_clients"`
	TotalBroadcasts uint64 `json:"total_broadcasts"`
	CurrentSequence uint64 `json:"current_sequence"`
	Running         bool   `json:"running"`
}

type outboundMessage struct {
	opcode  Opcode
	payload []byte
}

// Client owns one active hijacked WebSocket connection.
type Client struct {
	id   string
	hub  *Hub
	conn net.Conn
	brw  *bufio.ReadWriter
	send chan outboundMessage

	closeOnce sync.Once
}

// Hub coordinates all live dashboard WebSocket subscribers cleanly.
type Hub struct {
	register        chan *Client
	unregister      chan *Client
	broadcast       chan []byte
	done            chan struct{}
	closeOnce       sync.Once
	clients         map[*Client]bool
	activeClients   atomic.Int64
	totalBroadcasts atomic.Uint64
	sequenceCounter atomic.Uint64
	pingInterval    time.Duration
}

// NewHub constructs and starts a non-blocking WebSocket broadcast Hub.
func NewHub() *Hub {
	h := &Hub{
		register:     make(chan *Client, 32),
		unregister:   make(chan *Client, 32),
		broadcast:    make(chan []byte, defaultBroadcastCap),
		done:         make(chan struct{}),
		clients:      make(map[*Client]bool),
		pingInterval: defaultPingPeriod,
	}
	go h.run()
	return h
}

func (h *Hub) run() {
	for {
		select {
		case <-h.done:
			for client := range h.clients {
				close(client.send)
				_ = client.conn.Close()
				delete(h.clients, client)
			}
			h.activeClients.Store(0)
			return

		case client := <-h.register:
			h.clients[client] = true
			h.activeClients.Store(int64(len(h.clients)))

			// Immediately push full-duplex `ws.hello` greeting frame onto the client
			// proving server->browser push without awaiting any second HTTP request:
			hello := ControlMessage{
				Kind:             "ws.hello",
				SessionID:        client.id,
				ConnectedClients: int64(len(h.clients)),
				Sequence:         h.sequenceCounter.Load(),
				Protocol:         "RFC 6455 Full-Duplex",
				HeartbeatMs:      h.pingInterval.Milliseconds(),
				ServerTimestamp:  time.Now().UTC(),
			}
			if raw, err := json.Marshal(hello); err == nil {
				select {
				case client.send <- outboundMessage{opcode: OpcodeText, payload: raw}:
				default:
				}
			}

		case client := <-h.unregister:
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				close(client.send)
				h.activeClients.Store(int64(len(h.clients)))
			}

		case raw := <-h.broadcast:
			for client := range h.clients {
				select {
				case client.send <- outboundMessage{opcode: OpcodeText, payload: raw}:
				default:
					// Slow or wedged consumer: drop client cleanly to protect gateway P99!
					delete(h.clients, client)
					close(client.send)
					_ = client.conn.Close()
					h.activeClients.Store(int64(len(h.clients)))
				}
			}
		}
	}
}

func (h *Hub) clientsSafe() map[*Client]bool {
	return h.clients
}

// BroadcastEvent enriches metadata defaults (`Sequence`, `EventID`, `Timestamp`) and
// publishes a `LiveTelemetryEvent` across all active WebSocket tabs without blocking callers.
func (h *Hub) BroadcastEvent(evt LiveTelemetryEvent) LiveTelemetryEvent {
	evt.Kind = "tx.event"
	if evt.EventID == "" {
		evt.EventID = uuid.New().String()
	}
	if evt.Sequence == 0 {
		evt.Sequence = h.sequenceCounter.Add(1)
	}
	if evt.Currency == "" {
		evt.Currency = "USD"
	}
	if evt.Timestamp.IsZero() {
		evt.Timestamp = time.Now().UTC()
	}

	raw, err := json.Marshal(evt)
	if err != nil {
		return evt
	}

	select {
	case <-h.done:
		return evt
	default:
	}

	select {
	case h.broadcast <- raw:
		h.totalBroadcasts.Add(1)
	default:
		log.Printf("[WS_HUB_WARN] Broadcast queue saturated (%d); dropping oldest overflow message", defaultBroadcastCap)
	}
	return evt
}

// BuildProbeEvent creates an explicitly tagged operator probe transaction (`is_probe: true`)
// for Day 59 live full-duplex stream verification across dark/light browser tabs.
func BuildProbeEvent(scenario string, sourceTag string) LiveTelemetryEvent {
	score := 14.2
	decision := "CLEARED"
	status := "settled"
	amount := int64(18500) // $185.00
	msg := "Backend WebSocket probe settled cleanly and broadcast live to connected dashboards."

	switch strings.ToLower(strings.TrimSpace(scenario)) {
	case "review":
		score = 54.6
		decision = "REVIEW"
		status = "initiated"
		amount = int64(249000) // $2,490.00
		msg = "Backend WebSocket probe flagged borderline score [30, 70) for Day 61 analyst triage."
	case "declined":
		score = 92.4
		decision = "DECLINED"
		status = "declined"
		amount = int64(890000) // $8,900.00
		msg = "Backend WebSocket probe blocked high-risk signature before double-entry ledger write."
	}

	if sourceTag == "" {
		sourceTag = "WS_PROBE"
	}

	return LiveTelemetryEvent{
		EventType:      "novaris.tx.probe",
		TransactionID:  "probe-" + uuid.New().String()[:8],
		MerchantID:     "merchant_ws_probe",
		PayerID:        "c0000000-0000-0000-0000-000000000001",
		PayeeID:        "c0000000-0000-0000-0000-000000000002",
		AmountCents:    amount,
		Currency:       "USD",
		Status:         status,
		FraudRiskScore: &score,
		FraudDecision:  decision,
		FraudSource:    sourceTag,
		BreakerState:   "CLOSED",
		InferenceMs:    2.14,
		IsProbe:        true,
		Message:        msg,
		Timestamp:      time.Now().UTC(),
	}
}

// ClientCount returns the instantaneous connected WebSocket client count.
func (h *Hub) ClientCount() int64 {
	return h.activeClients.Load()
}

// Stats returns a thread-safe operational summary of the WebSocket Hub.
func (h *Hub) Stats() HubStats {
	running := true
	select {
	case <-h.done:
		running = false
	default:
	}
	return HubStats{
		Protocol:        "RFC 6455",
		ActiveClients:   h.activeClients.Load(),
		TotalBroadcasts: h.totalBroadcasts.Load(),
		CurrentSequence: h.sequenceCounter.Load(),
		Running:         running,
	}
}

// Close gracefully terminates the Hub loop and closes all connected client sockets.
func (h *Hub) Close() {
	h.closeOnce.Do(func() {
		close(h.done)
	})
}

// ServeHTTP upgrades an incoming HTTP/1.1 request onto a full-duplex WebSocket stream.
func (h *Hub) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	select {
	case <-h.done:
		http.Error(w, `{"error":"ws_hub_closed"}`, http.StatusServiceUnavailable)
		return
	default:
	}

	conn, brw, err := UpgradeHTTP(w, r)
	if err != nil {
		return
	}

	client := &Client{
		id:   "ws-" + uuid.New().String()[:8],
		hub:  h,
		conn: conn,
		brw:  brw,
		send: make(chan outboundMessage, defaultClientSendCap),
	}

	select {
	case h.register <- client:
	case <-h.done:
		_ = conn.Close()
		return
	}

	go client.writePump()
	go client.readPump()
}

func (c *Client) closeConnection() {
	c.closeOnce.Do(func() {
		select {
		case c.hub.unregister <- c:
		case <-c.hub.done:
		}
		_ = c.conn.Close()
	})
}

func (c *Client) readPump() {
	defer c.closeConnection()

	var fragmentedPayload []byte
	var fragmentedOpcode Opcode

	for {
		_ = c.conn.SetReadDeadline(time.Now().Add(defaultPongWait))
		frame, err := ReadFrame(c.brw, true)
		if err != nil {
			if err != io.EOF && !strings.Contains(err.Error(), "use of closed network connection") {
				// Graceful close errors do not need noisy logs; unexpected errors are informational.
				_ = c.sendControl(OpcodeClose, nil)
			}
			return
		}

		switch frame.Opcode {
		case OpcodeClose:
			_ = c.sendControl(OpcodeClose, frame.Payload)
			return

		case OpcodePing:
			_ = c.sendControl(OpcodePong, frame.Payload)

		case OpcodePong:
			// Keep-alive verified cleanly; loop refreshes read deadline automatically.

		case OpcodeText, OpcodeBinary:
			if !frame.FIN {
				fragmentedOpcode = frame.Opcode
				fragmentedPayload = append([]byte(nil), frame.Payload...)
				continue
			}
			if frame.Opcode == OpcodeText {
				c.handleTextCommand(frame.Payload)
			}

		case OpcodeContinuation:
			fragmentedPayload = append(fragmentedPayload, frame.Payload...)
			if len(fragmentedPayload) > MaxFramePayloadBytes {
				return
			}
			if frame.FIN {
				if fragmentedOpcode == OpcodeText {
					c.handleTextCommand(fragmentedPayload)
				}
				fragmentedPayload = nil
				fragmentedOpcode = 0
			}
		}
	}
}

func (c *Client) sendControl(op Opcode, payload []byte) error {
	select {
	case c.send <- outboundMessage{opcode: op, payload: payload}:
		return nil
	case <-c.hub.done:
		return fmt.Errorf("hub closed")
	default:
		return fmt.Errorf("client outbound buffer saturated")
	}
}

func (c *Client) handleTextCommand(raw []byte) {
	var cmd ClientCommand
	if err := json.Unmarshal(raw, &cmd); err != nil {
		return
	}

	switch cmd.Action {
	case "client.ping":
		pong := ControlMessage{
			Kind:             "server.pong",
			SessionID:        c.id,
			ConnectedClients: c.hub.ClientCount(),
			Sequence:         c.hub.sequenceCounter.Load(),
			EchoClientSentAt: cmd.ClientSentAt,
			Protocol:         "RFC 6455 Full-Duplex",
			HeartbeatMs:      c.hub.pingInterval.Milliseconds(),
			ServerTimestamp:  time.Now().UTC(),
		}
		if encoded, err := json.Marshal(pong); err == nil {
			_ = c.sendControl(OpcodeText, encoded)
		}

	case "client.emit_probe":
		c.hub.BroadcastEvent(BuildProbeEvent(cmd.Scenario, "WS_CLIENT_PROBE"))
	}
}

func (c *Client) writePump() {
	ticker := time.NewTicker(c.hub.pingInterval)
	defer func() {
		ticker.Stop()
		_ = c.conn.Close()
	}()

	for {
		select {
		case msg, ok := <-c.send:
			_ = c.conn.SetWriteDeadline(time.Now().Add(defaultWriteWait))
			if !ok {
				_ = WriteServerFrame(c.brw, OpcodeClose, nil)
				return
			}
			if err := WriteServerFrame(c.brw, msg.opcode, msg.payload); err != nil {
				return
			}
			if msg.opcode == OpcodeClose {
				return
			}

		case <-ticker.C:
			_ = c.conn.SetWriteDeadline(time.Now().Add(defaultWriteWait))
			if err := WriteServerFrame(c.brw, OpcodePing, []byte("novaris-keepalive")); err != nil {
				return
			}
		}
	}
}
```

#### Verbatim Source: [`services/gateway/internal/ws/hub_test.go`](../../../services/gateway/internal/ws/hub_test.go)

```go
// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 5: REAL-TIME FULL-DUPLEX WEBSOCKET PROTOCOL ENGINE (Phase 5, Day 59)
// FILE: services/gateway/internal/ws/hub_test.go
// PURPOSE: Race-Safe Tests for RFC 6455 Handshake, Framing, Multi-Client Fan-Out & Duplication-Free Push
// ==============================================================================

package ws

import (
	"bufio"
	"bytes"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

func dialTestWebSocket(t *testing.T, wsBaseURL string) (net.Conn, *bufio.Reader, string) {
	t.Helper()

	u, err := url.Parse(wsBaseURL)
	if err != nil {
		t.Fatalf("invalid test URL %q: %v", wsBaseURL, err)
	}

	conn, err := net.DialTimeout("tcp", u.Host, 3*time.Second)
	if err != nil {
		t.Fatalf("dial tcp %s: %v", u.Host, err)
	}

	var keyRaw [16]byte
	_, _ = rand.Read(keyRaw[:])
	secKey := base64.StdEncoding.EncodeToString(keyRaw[:])

	path := u.RequestURI()
	if path == "" {
		path = "/"
	}

	req := "GET " + path + " HTTP/1.1\r\n" +
		"Host: " + u.Host + "\r\n" +
		"Upgrade: websocket\r\n" +
		"Connection: Upgrade\r\n" +
		"Sec-WebSocket-Key: " + secKey + "\r\n" +
		"Sec-WebSocket-Version: 13\r\n\r\n"

	if _, err := io.WriteString(conn, req); err != nil {
		_ = conn.Close()
		t.Fatalf("write handshake: %v", err)
	}

	reader := bufio.NewReader(conn)
	resp, err := http.ReadResponse(reader, &http.Request{Method: http.MethodGet})
	if err != nil {
		_ = conn.Close()
		t.Fatalf("read upgrade response: %v", err)
	}
	if resp.StatusCode != http.StatusSwitchingProtocols {
		_ = conn.Close()
		t.Fatalf("expected 101 Switching Protocols, got %d", resp.StatusCode)
	}

	expectedAccept := ComputeAcceptKey(secKey)
	if got := resp.Header.Get("Sec-WebSocket-Accept"); got != expectedAccept {
		_ = conn.Close()
		t.Fatalf("Sec-WebSocket-Accept mismatch: got %q, want %q", got, expectedAccept)
	}

	return conn, reader, expectedAccept
}

func TestComputeAcceptKey_RFC6455GoldenVector(t *testing.T) {
	// Official RFC 6455 Section 1.3 handshake verification vector:
	const sampleKey = "dGhlIHNhbXBsZSBub25jZQ=="
	const expected = "s3pPLMBiTxaQ9kYGzzhZRbK+xOo="

	if got := ComputeAcceptKey(sampleKey); got != expected {
		t.Fatalf("RFC 6455 golden vector failed: got %q, want %q", got, expected)
	}
}

func TestFrameCodec_MaskedAndExtendedLengths(t *testing.T) {
	mask := [4]byte{0x12, 0x34, 0x56, 0x78}
	longPayload := bytes.Repeat([]byte("NOVARIS_WS_"), 30) // 330 bytes -> triggers 16-bit length header (126)

	wire := EncodeMaskedClientFrame(OpcodeText, longPayload, mask)
	decoded, err := ReadFrame(bytes.NewReader(wire), true)
	if err != nil {
		t.Fatalf("ReadFrame failed: %v", err)
	}
	if !decoded.FIN || decoded.Opcode != OpcodeText || !decoded.Masked {
		t.Fatalf("unexpected frame header: %+v", decoded)
	}
	if !bytes.Equal(decoded.Payload, longPayload) {
		t.Fatalf("payload mismatch: len %d vs %d", len(decoded.Payload), len(longPayload))
	}

	// Verify strict server rejection of unmasked client frame (RFC 6455 Section 5.1):
	unmasked := EncodeServerFrame(OpcodeText, []byte("unmasked"))
	if _, err := ReadFrame(bytes.NewReader(unmasked), true); err == nil {
		t.Fatalf("expected ErrUnmaskedClientFrame for unmasked wire bytes")
	}
}

func TestHub_LiveUpgradeHelloAndMultiClientBroadcast(t *testing.T) {
	hub := NewHub()
	defer hub.Close()

	srv := httptest.NewServer(hub)
	defer srv.Close()

	connA, readerA, _ := dialTestWebSocket(t, srv.URL)
	defer connA.Close()
	connB, readerB, _ := dialTestWebSocket(t, srv.URL)
	defer connB.Close()

	// Both clients MUST immediately receive unsolicited `ws.hello` server push frames:
	for idx, rdr := range []*bufio.Reader{readerA, readerB} {
		f, err := ReadFrame(rdr, false)
		if err != nil {
			t.Fatalf("client %d reading ws.hello: %v", idx, err)
		}
		var ctrl ControlMessage
		if err := json.Unmarshal(f.Payload, &ctrl); err != nil {
			t.Fatalf("client %d unmarshal ws.hello: %v", idx, err)
		}
		if ctrl.Kind != "ws.hello" {
			t.Fatalf("client %d expected ws.hello, got %q", idx, ctrl.Kind)
		}
	}

	// Broadcast one settled payment event from backend -> verify instant fan-out to BOTH clients:
	risk := 11.4
	pushed := hub.BroadcastEvent(LiveTelemetryEvent{
		EventType:      "novaris.tx.settled",
		TransactionID:  "tx-day59-alpha",
		MerchantID:     "merchant_alpha",
		PayerID:        "c0000000-0000-0000-0000-000000000001",
		PayeeID:        "c0000000-0000-0000-0000-000000000002",
		AmountCents:    42500,
		Status:         "settled",
		FraudRiskScore: &risk,
		FraudDecision:  "CLEARED",
		FraudSource:    "ONNX_V1",
		BreakerState:   "CLOSED",
		InferenceMs:    3.12,
		Message:        "Payment settled and pushed live without HTTP polling.",
	})
	if pushed.Sequence == 0 {
		t.Fatalf("expected positive monotonic sequence number")
	}

	for idx, rdr := range []*bufio.Reader{readerA, readerB} {
		frame, err := ReadFrame(rdr, false)
		if err != nil {
			t.Fatalf("client %d failed receiving broadcast: %v", idx, err)
		}
		var evt LiveTelemetryEvent
		if err := json.Unmarshal(frame.Payload, &evt); err != nil {
			t.Fatalf("client %d invalid broadcast JSON: %v", idx, err)
		}
		if evt.TransactionID != "tx-day59-alpha" || evt.AmountCents != 42500 || evt.FraudDecision != "CLEARED" {
			t.Fatalf("client %d received unexpected event: %+v", idx, evt)
		}
	}

	stats := hub.Stats()
	if stats.ActiveClients != 2 || stats.TotalBroadcasts != 1 {
		t.Fatalf("unexpected Hub stats: %+v", stats)
	}
}

func TestHub_FullDuplexClientPingAndProbeBroadcast(t *testing.T) {
	hub := NewHub()
	defer hub.Close()

	srv := httptest.NewServer(hub)
	defer srv.Close()

	conn, reader, _ := dialTestWebSocket(t, srv.URL)
	defer conn.Close()

	// Drain initial ws.hello greeting frame:
	if _, err := ReadFrame(reader, false); err != nil {
		t.Fatalf("reading ws.hello: %v", err)
	}

	// 1. Client sends masked full-duplex ping command -> expects echoed `server.pong`:
	pingBytes, _ := json.Marshal(ClientCommand{
		Action:       "client.ping",
		ClientSentAt: 987654321,
	})
	if _, err := conn.Write(EncodeMaskedClientFrame(OpcodeText, pingBytes, [4]byte{1, 2, 3, 4})); err != nil {
		t.Fatalf("write client.ping: %v", err)
	}

	pongFrame, err := ReadFrame(reader, false)
	if err != nil {
		t.Fatalf("read server.pong: %v", err)
	}
	var pong ControlMessage
	if err := json.Unmarshal(pongFrame.Payload, &pong); err != nil {
		t.Fatalf("unmarshal server.pong: %v", err)
	}
	if pong.Kind != "server.pong" || pong.EchoClientSentAt != 987654321 {
		t.Fatalf("unexpected pong payload: %+v", pong)
	}

	// 2. Client triggers explicit backend probe (`client.emit_probe`) -> receives declined probe push:
	probeCmd, _ := json.Marshal(ClientCommand{
		Action:   "client.emit_probe",
		Scenario: "declined",
	})
	if _, err := conn.Write(EncodeMaskedClientFrame(OpcodeText, probeCmd, [4]byte{5, 6, 7, 8})); err != nil {
		t.Fatalf("write client.emit_probe: %v", err)
	}

	probeFrame, err := ReadFrame(reader, false)
	if err != nil {
		t.Fatalf("read probe broadcast: %v", err)
	}
	var probeEvt LiveTelemetryEvent
	if err := json.Unmarshal(probeFrame.Payload, &probeEvt); err != nil {
		t.Fatalf("unmarshal probe event: %v", err)
	}
	if !probeEvt.IsProbe || probeEvt.FraudDecision != "DECLINED" || !strings.HasPrefix(probeEvt.TransactionID, "probe-") {
		t.Fatalf("unexpected probe event: %+v", probeEvt)
	}
}

func TestHub_RejectsPlainHTTPRequestsCleanly(t *testing.T) {
	hub := NewHub()
	defer hub.Close()

	srv := httptest.NewServer(hub)
	defer srv.Close()

	resp, err := http.Get(srv.URL)
	if err != nil {
		t.Fatalf("HTTP GET failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusUpgradeRequired {
		t.Fatalf("expected 426 Upgrade Required for non-WS HTTP request, got %d", resp.StatusCode)
	}
}
```

#### Verbatim Source: [`services/gateway/ws_day59_test.go`](../../../services/gateway/ws_day59_test.go)

```go
// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 5: REAL-TIME FULL-DUPLEX WEBSOCKET PROTOCOL ENGINE (Phase 5, Day 59)
// FILE: services/gateway/ws_day59_test.go
// PURPOSE: End-to-End Verification of Gateway /ws Broadcast on Live /v1/payments
// ==============================================================================
//
// 📚 WHY TEST `/v1/payments` AND `/ws` TOGETHER IN ONE REAL GATEWAY MUX?
//    Unit testing `internal/ws` alone proves RFC 6455 frame serialization works,
//    but does NOT prove that our 5-layer defense-in-depth HTTP middleware chain
//    (JWT -> RateLimit -> HMAC -> Idempotency -> Settlement) leaves HTTP Hijack
//    intact or emits `LiveTelemetryEvent` broadcasts when real checkouts pass!
//
//    This integration test therefore:
//    1. Connects a real TCP RFC 6455 WebSocket client to `SetupServerMux`'s `/ws`.
//    2. Verifies unsolicited `ws.hello` handshake confirmation arrives first.
//    3. Fires an authenticated JWT+HMAC+Idempotency `POST /v1/payments` request.
//    4. Asserts the open WebSocket receives the live settled event (`is_probe: false`)
//       immediately without polling, followed by `POST /v1/ws/probe?scenario=review`
//       (`is_probe: true`) and accurate `GET /v1/ws/status` hub metrics!
// ==============================================================================

package main

import (
	"bufio"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/url"
	"testing"
	"time"

	"github.com/charan21042005/novaris/services/gateway/internal/ws"
)

func dialGatewayWS(t *testing.T, serverURL string) (net.Conn, *bufio.Reader) {
	t.Helper()
	u, err := url.Parse(serverURL)
	if err != nil {
		t.Fatalf("parse url: %v", err)
	}
	conn, err := net.DialTimeout("tcp", u.Host, 3*time.Second)
	if err != nil {
		t.Fatalf("dial tcp: %v", err)
	}
	var rawKey [16]byte
	_, _ = rand.Read(rawKey[:])
	secKey := base64.StdEncoding.EncodeToString(rawKey[:])

	req := "GET /ws HTTP/1.1\r\n" +
		"Host: " + u.Host + "\r\n" +
		"Upgrade: websocket\r\n" +
		"Connection: Upgrade\r\n" +
		"Sec-WebSocket-Key: " + secKey + "\r\n" +
		"Sec-WebSocket-Version: 13\r\n\r\n"
	if _, err := io.WriteString(conn, req); err != nil {
		_ = conn.Close()
		t.Fatalf("write handshake: %v", err)
	}
	rdr := bufio.NewReader(conn)
	resp, err := http.ReadResponse(rdr, &http.Request{Method: http.MethodGet})
	if err != nil {
		_ = conn.Close()
		t.Fatalf("read handshake response: %v", err)
	}
	if resp.StatusCode != http.StatusSwitchingProtocols {
		_ = conn.Close()
		t.Fatalf("expected HTTP 101, got %d", resp.StatusCode)
	}
	if resp.Header.Get("Sec-WebSocket-Accept") != ws.ComputeAcceptKey(secKey) {
		_ = conn.Close()
		t.Fatalf("unexpected Sec-WebSocket-Accept")
	}
	return conn, rdr
}

func TestDay59_GatewayWebSocketBroadcastsLivePaymentsAndProbes(t *testing.T) {
	prevHub := GetWebSocketHub()
	prevScorer := GetFraudScorer()
	prevProd := GetEventProducer()
	prevOutbox := GetOutboxRepository()
	prevVT := GetVelocityTracker()

	hub := ws.NewHub()
	SetWebSocketHub(hub)
	SetFraudScorer(nil)
	SetEventProducer(nil)
	SetOutboxRepository(nil)
	SetVelocityTracker(nil)
	defer func() {
		SetWebSocketHub(prevHub)
		SetFraudScorer(prevScorer)
		SetEventProducer(prevProd)
		SetOutboxRepository(prevOutbox)
		SetVelocityTracker(prevVT)
		hub.Close()
	}()

	harness := newTestServerHarness(t, 50.0, 10.0)
	defer harness.Server.Close()

	// 1. Connect WebSocket client cleanly through Gateway's SetupServerMux:
	conn, rdr := dialGatewayWS(t, harness.Server.URL)
	defer conn.Close()

	helloFrame, err := ws.ReadFrame(rdr, false)
	if err != nil {
		t.Fatalf("expected initial ws.hello frame: %v", err)
	}
	var ctrl ws.ControlMessage
	if err := json.Unmarshal(helloFrame.Payload, &ctrl); err != nil || ctrl.Kind != "ws.hello" {
		t.Fatalf("expected ws.hello control frame, got err=%v payload=%s", err, string(helloFrame.Payload))
	}

	// 2. Execute real authenticated 5-layer POST /v1/payments request using shared test harness:
	bodyBytes := []byte(`{"amount_cents":75900,"recipient":"c0000000-0000-0000-0000-000000000002"}`)
	payReq := buildFullStackRequest(t, harness.Server.URL, "merchant_day59_live", "day59-live-ws-test-001", bodyBytes, 0, false)

	payResp, err := harness.Client.Do(payReq)
	if err != nil {
		t.Fatalf("POST /v1/payments failed: %v", err)
	}
	defer payResp.Body.Close()
	if payResp.StatusCode != http.StatusOK {
		raw, _ := io.ReadAll(payResp.Body)
		t.Fatalf("expected 200 OK from /v1/payments, got %d: %s", payResp.StatusCode, string(raw))
	}

	// 3. Assert connected WebSocket client IMMEDIATELY receives pushed payment event:
	txFrame, err := ws.ReadFrame(rdr, false)
	if err != nil {
		t.Fatalf("reading live payment broadcast frame: %v", err)
	}
	var liveEvt ws.LiveTelemetryEvent
	if err := json.Unmarshal(txFrame.Payload, &liveEvt); err != nil {
		t.Fatalf("unmarshal live payment broadcast: %v", err)
	}
	if liveEvt.MerchantID != "merchant_day59_live" || liveEvt.AmountCents != 75900 || liveEvt.IsProbe {
		t.Fatalf("unexpected live payment WebSocket event: %+v", liveEvt)
	}

	// 4. Verify POST /v1/ws/probe?scenario=review broadcasts tagged probe event & GET /v1/ws/status reflects counts:
	probeResp, err := http.Post(harness.Server.URL+"/v1/ws/probe?scenario=review", "application/json", nil)
	if err != nil {
		t.Fatalf("POST /v1/ws/probe failed: %v", err)
	}
	defer probeResp.Body.Close()
	if probeResp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 on /v1/ws/probe, got %d", probeResp.StatusCode)
	}

	probeFrame, err := ws.ReadFrame(rdr, false)
	if err != nil {
		t.Fatalf("reading probe WebSocket frame: %v", err)
	}
	var probeEvt ws.LiveTelemetryEvent
	if err := json.Unmarshal(probeFrame.Payload, &probeEvt); err != nil {
		t.Fatalf("unmarshal probe event: %v", err)
	}
	if !probeEvt.IsProbe || probeEvt.FraudDecision != "REVIEW" {
		t.Fatalf("expected REVIEW probe event, got %+v", probeEvt)
	}

	statusResp, err := http.Get(harness.Server.URL + "/v1/ws/status")
	if err != nil {
		t.Fatalf("GET /v1/ws/status failed: %v", err)
	}
	defer statusResp.Body.Close()
	var stats ws.HubStats
	if err := json.NewDecoder(statusResp.Body).Decode(&stats); err != nil {
		t.Fatalf("decode /v1/ws/status: %v", err)
	}
	if stats.ActiveClients != 1 || stats.TotalBroadcasts < 2 {
		t.Fatalf("unexpected WS Hub stats: %+v", stats)
	}
}
```

---

## 18. Appendix B — Complete Verbatim Frontend WebSocket Source (`telemetry.ts`, `useNovarisWebSocket.ts`, `LiveOpsFeedPane.tsx`, `websocket.test.tsx`)

#### Verbatim Source: [`frontend/src/types/telemetry.ts`](../../../frontend/src/types/telemetry.ts)

```ts
// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 5: REAL-TIME FULL-DUPLEX WEBSOCKET PROTOCOL CLIENT (Phase 5, Day 59)
// FILE: frontend/src/types/telemetry.ts
// PURPOSE: Strict Immutable Domain Types for RFC 6455 Live Telemetry & Control
// ==============================================================================
//
// 📚 BEGINNER'S GUIDE TO DUAL WIRE vs VIEW TYPES (`snake_case` -> `camelCase`):
//    1. Why keep BOTH `RawGatewayTelemetryFrame` AND `LiveTelemetryEvent`?
//       Go backend structs serialize JSON using idiomatic FinTech `snake_case`
//       (`amount_cents`, `fraud_risk_score`, `is_probe`), matching Kafka & OpenAPI
//       specs across Phases 1–4. React + TypeScript components idiomatically use
//       `camelCase` (`amountCents`, `fraudRiskScore`, `isProbe`).
//    2. Single Boundary Normalization (`Raw -> LiveTelemetryEvent`):
//       Parsing wire fields into one immutable normalized object inside
//       `useNovarisWebSocket.ts` keeps every JSX table cell guaranteed non-null
//       with safe fallback defaults (`currency = "USD"`), isolating future
//       backend field renames to ONE adapter function!
//    3. Zero Runtime Bundle Cost:
//       Under TypeScript's `erasableSyntaxOnly`, every `type` and `interface`
//       below completely disappears at Vite bundle time (`0` bytes shipped).
// ==============================================================================

/**
 * Finite state machine governing the native browser WebSocket lifecycle.
 * - `connecting`: Initial HTTP/1.1 Upgrade -> `101 Switching Protocols` handshake.
 * - `connected`: Persistent TCP tunnel open (`WebSocket.OPEN`); frames flow live.
 * - `reconnecting`: Drop detected; bounded exponential backoff timer scheduled.
 * - `disconnected`: Intentionally paused by operator (`Pause Stream` button).
 * - `error`: Runtime cannot construct WebSocket or socket dial threw fault.
 */
export type WsConnectionState =
  | 'connecting'
  | 'connected'
  | 'reconnecting'
  | 'disconnected'
  | 'error';

/**
 * Supported diagnostic probe flavors sent upstream over full-duplex WebSocket frames.
 */
export type WsProbeScenario = 'cleared' | 'review' | 'declined';

/**
 * Canonical normalized live transaction event rendered inside `LiveOpsFeedPane`
 * without refreshing the page (mirrors Go Gateway `ws.LiveTelemetryEvent`).
 */
export interface LiveTelemetryEvent {
  readonly kind: 'tx.event';
  readonly eventId: string;
  readonly eventType: string;
  readonly sequence: number;
  readonly transactionId: string;
  readonly merchantId: string;
  readonly payerId: string;
  readonly payeeId: string;
  readonly amountCents: number;
  readonly currency: string;
  readonly status: string;
  readonly fraudRiskScore?: number;
  readonly fraudDecision?: string;
  readonly fraudSource?: string;
  readonly breakerState?: string;
  readonly inferenceMs?: number;
  readonly isProbe: boolean;
  readonly message: string;
  readonly timestamp: string;
}

/**
 * Raw wire shape emitted by Go Gateway `services/gateway/internal/ws/hub.go`.
 * Covers BOTH telemetry stream events (`tx.event`) and session control packets
 * (`ws.hello` handshake summary & `server.pong` RTT echo reply).
 */
export interface RawGatewayTelemetryFrame {
  readonly kind?: string;
  readonly event_id?: string;
  readonly event_type?: string;
  readonly sequence?: number;
  readonly transaction_id?: string;
  readonly merchant_id?: string;
  readonly payer_id?: string;
  readonly payee_id?: string;
  readonly amount_cents?: number;
  readonly currency?: string;
  readonly status?: string;
  readonly fraud_risk_score?: number;
  readonly fraud_decision?: string;
  readonly fraud_source?: string;
  readonly breaker_state?: string;
  readonly inference_ms?: number;
  readonly is_probe?: boolean;
  readonly message?: string;
  readonly timestamp?: string;
  readonly session_id?: string;
  readonly connected_clients?: number;
  readonly echo_client_sent_at?: number;
  readonly protocol?: string;
  readonly heartbeat_ms?: number;
  readonly server_timestamp?: string;
}

/**
 * Session metadata received immediately upon WebSocket `ws.hello` handshake or `server.pong`.
 */
export interface WsSessionMetadata {
  readonly sessionId: string | null;
  readonly protocol: string;
  readonly connectedClients: number;
  readonly heartbeatMs: number;
  readonly lastSequence: number;
  readonly lastPongRttMs: number | null;
  readonly lastServerTimestamp: string | null;
}

/**
 * Public imperative + reactive API returned by `useNovarisWebSocket`.
 */
export interface UseNovarisWebSocketResult {
  readonly resolvedWsUrl: string;
  readonly connectionState: WsConnectionState;
  readonly reconnectAttempt: number;
  readonly lastError: string | null;
  readonly session: WsSessionMetadata;
  readonly events: readonly LiveTelemetryEvent[];
  readonly totalEventsReceived: number;
  readonly sendPing: () => boolean;
  readonly emitBackendProbe: (scenario: WsProbeScenario) => boolean;
  readonly reconnect: () => void;
  readonly disconnect: () => void;
  readonly clearEvents: () => void;
}
```

#### Verbatim Source: [`frontend/src/hooks/useNovarisWebSocket.ts`](../../../frontend/src/hooks/useNovarisWebSocket.ts)

```tsx
// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 5: REAL-TIME FULL-DUPLEX WEBSOCKET PROTOCOL CLIENT (Phase 5, Day 59)
// FILE: frontend/src/hooks/useNovarisWebSocket.ts
// PURPOSE: Native Browser WebSocket Hook With Bounded Ring Buffer & Backoff Retry
// ==============================================================================
//
// 📚 WHY A DEDICATED FULL-DUPLEX WEBSOCKET HOOK BEATS HTTP `setInterval` POLLING:
//    1. Single TCP Handshake (`101 Switching Protocols`): Browser opens ONE persistent
//       socket to `/ws` (proxied cleanly by Vite `:5173/ws -> Go :8080/ws`).
//    2. Zero Idle Traffic: No repetitive HTTP GET headers every 500ms burning CPU.
//    3. Bounded FIFO Memory (`MAX_STREAM_EVENTS = 100`): Prepends incoming pushed
//       events cleanly onto an immutable slice, capping browser heap & Virtual DOM
//       diff cost at O(100) no matter how long operators keep the tab open!
//    4. Exponential Backoff Reconnect: When Go Gateway restarts, reconnect waits
//       `min(10s, 600ms * 2^attempt)` automatically and cancels cleanly on unmount.
// ==============================================================================

import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import type {
  LiveTelemetryEvent,
  RawGatewayTelemetryFrame,
  UseNovarisWebSocketResult,
  WsConnectionState,
  WsProbeScenario,
  WsSessionMetadata,
} from '@/types/telemetry';

export const MAX_STREAM_EVENTS = 100;
const BASE_RECONNECT_MS = 600;
const MAX_RECONNECT_MS = 10_000;

/**
 * Converts a relative Vite proxy path (`/ws`) or explicit `ws://`/`wss://` URL
 * into an absolute browser-dialable RFC 6455 WebSocket endpoint cleanly.
 */
export function resolveWebSocketEndpoint(configuredUrl: string): string {
  const trimmed = configuredUrl.trim();
  if (trimmed.startsWith('ws://') || trimmed.startsWith('wss://')) {
    return trimmed;
  }
  if (typeof window === 'undefined' || !window.location) {
    return 'ws://127.0.0.1:8080/ws';
  }
  const wsProto = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
  const normalizedPath = trimmed.startsWith('/') ? trimmed : `/${trimmed}`;
  return `${wsProto}//${window.location.host}${normalizedPath}`;
}

function normalizeLiveTelemetryEvent(raw: RawGatewayTelemetryFrame): LiveTelemetryEvent {
  return {
    kind: 'tx.event',
    eventId: raw.event_id ?? `evt-${Date.now()}`,
    eventType: raw.event_type ?? 'novaris.tx.unknown',
    sequence: raw.sequence ?? 0,
    transactionId: raw.transaction_id ?? 'unknown',
    merchantId: raw.merchant_id ?? 'unknown',
    payerId: raw.payer_id ?? '',
    payeeId: raw.payee_id ?? '',
    amountCents: raw.amount_cents ?? 0,
    currency: raw.currency ?? 'USD',
    status: raw.status ?? 'unknown',
    fraudRiskScore: raw.fraud_risk_score,
    fraudDecision: raw.fraud_decision,
    fraudSource: raw.fraud_source,
    breakerState: raw.breaker_state,
    inferenceMs: raw.inference_ms,
    isProbe: Boolean(raw.is_probe),
    message: raw.message ?? '',
    timestamp: raw.timestamp ?? new Date().toISOString(),
  };
}

const INITIAL_SESSION: WsSessionMetadata = {
  sessionId: null,
  protocol: 'RFC 6455 Full-Duplex',
  connectedClients: 0,
  heartbeatMs: 25_000,
  lastSequence: 0,
  lastPongRttMs: null,
  lastServerTimestamp: null,
};

/**
 * Manages one live persistent full-duplex WebSocket stream per mounted App shell.
 */
export function useNovarisWebSocket(
  configuredWsUrl: string,
  options?: { readonly enabled?: boolean },
): UseNovarisWebSocketResult {
  const enabled = options?.enabled ?? true;
  const resolvedWsUrl = useMemo(
    () => resolveWebSocketEndpoint(configuredWsUrl),
    [configuredWsUrl],
  );

  const [connectionState, setConnectionState] = useState<WsConnectionState>(
    enabled ? 'connecting' : 'disconnected',
  );
  const [reconnectAttempt, setReconnectAttempt] = useState<number>(0);
  const [lastError, setLastError] = useState<string | null>(null);
  const [session, setSession] = useState<WsSessionMetadata>(INITIAL_SESSION);
  const [events, setEvents] = useState<readonly LiveTelemetryEvent[]>([]);
  const [totalEventsReceived, setTotalEventsReceived] = useState<number>(0);

  // Generation counter + refs prevent stale socket callbacks from mutating state after unmount/manual close:
  const socketRef = useRef<WebSocket | null>(null);
  const retryTimerRef = useRef<ReturnType<typeof setTimeout> | null>(null);
  const manualClosedRef = useRef<boolean>(false);
  const attemptRef = useRef<number>(0);
  const connectNonceRef = useRef<number>(0);

  const clearPendingRetry = useCallback(() => {
    if (retryTimerRef.current !== null) {
      clearTimeout(retryTimerRef.current);
      retryTimerRef.current = null;
    }
  }, []);

  const connectSocket = useCallback(() => {
    clearPendingRetry();

    if (typeof WebSocket === 'undefined') {
      setConnectionState('error');
      setLastError('Browser WebSocket API unavailable in current runtime.');
      return;
    }

    // Close any prior active socket cleanly before dialing a fresh session:
    if (socketRef.current && socketRef.current.readyState !== WebSocket.CLOSED) {
      socketRef.current.close(1000, 'Reconnecting cleanly');
    }

    manualClosedRef.current = false;
    const myNonce = ++connectNonceRef.current;
    setConnectionState(attemptRef.current > 0 ? 'reconnecting' : 'connecting');

    let ws: WebSocket;
    try {
      ws = new WebSocket(resolvedWsUrl);
    } catch (err) {
      setConnectionState('error');
      setLastError(err instanceof Error ? err.message : 'Failed initializing WebSocket');
      return;
    }

    socketRef.current = ws;

    ws.onopen = () => {
      if (myNonce !== connectNonceRef.current) return;
      attemptRef.current = 0;
      setReconnectAttempt(0);
      setLastError(null);
      setConnectionState('connected');
    };

    ws.onmessage = (event: MessageEvent<string>) => {
      if (myNonce !== connectNonceRef.current) return;
      let parsed: RawGatewayTelemetryFrame;
      try {
        parsed = JSON.parse(String(event.data)) as RawGatewayTelemetryFrame;
      } catch {
        return;
      }

      if (parsed.kind === 'ws.hello') {
        setSession((prev) => ({
          ...prev,
          sessionId: parsed.session_id ?? prev.sessionId,
          protocol: parsed.protocol ?? prev.protocol,
          connectedClients: parsed.connected_clients ?? prev.connectedClients,
          heartbeatMs: parsed.heartbeat_ms ?? prev.heartbeatMs,
          lastSequence: parsed.sequence ?? prev.lastSequence,
          lastServerTimestamp: parsed.server_timestamp ?? prev.lastServerTimestamp,
        }));
        return;
      }

      if (parsed.kind === 'server.pong') {
        const nowMs = Date.now();
        const sentAt = parsed.echo_client_sent_at;
        const measuredRtt =
          typeof sentAt === 'number' && sentAt > 0 ? Math.max(0, nowMs - sentAt) : null;
        setSession((prev) => ({
          ...prev,
          connectedClients: parsed.connected_clients ?? prev.connectedClients,
          lastSequence: parsed.sequence ?? prev.lastSequence,
          lastPongRttMs: measuredRtt ?? prev.lastPongRttMs,
          lastServerTimestamp: parsed.server_timestamp ?? prev.lastServerTimestamp,
        }));
        return;
      }

      if (parsed.kind === 'tx.event') {
        const normalized = normalizeLiveTelemetryEvent(parsed);
        setTotalEventsReceived((prev) => prev + 1);
        setSession((prev) => ({
          ...prev,
          lastSequence: Math.max(prev.lastSequence, normalized.sequence),
        }));
        setEvents((prev) => [normalized, ...prev].slice(0, MAX_STREAM_EVENTS));
      }
    };

    ws.onerror = () => {
      if (myNonce !== connectNonceRef.current) return;
      setLastError(`WebSocket transport unreachable on ${resolvedWsUrl}`);
    };

    ws.onclose = () => {
      if (myNonce !== connectNonceRef.current) return;
      if (manualClosedRef.current) {
        setConnectionState('disconnected');
        return;
      }

      const nextAttempt = attemptRef.current + 1;
      attemptRef.current = nextAttempt;
      setReconnectAttempt(nextAttempt);
      setConnectionState('reconnecting');

      const delayMs = Math.min(MAX_RECONNECT_MS, BASE_RECONNECT_MS * 2 ** Math.min(nextAttempt - 1, 5));
      retryTimerRef.current = setTimeout(() => {
        if (!manualClosedRef.current) {
          connectSocket();
        }
      }, delayMs);
    };
  }, [clearPendingRetry, resolvedWsUrl]);

  useEffect(() => {
    if (!enabled) {
      setConnectionState('disconnected');
      return;
    }

    connectSocket();

    return () => {
      manualClosedRef.current = true;
      connectNonceRef.current += 1;
      clearPendingRetry();
      if (socketRef.current && socketRef.current.readyState !== WebSocket.CLOSED) {
        socketRef.current.close(1000, 'Component unmounted');
      }
      socketRef.current = null;
    };
  }, [clearPendingRetry, connectSocket, enabled]);

  const sendPing = useCallback((): boolean => {
    const ws = socketRef.current;
    if (!ws || ws.readyState !== WebSocket.OPEN) {
      return false;
    }
    ws.send(
      JSON.stringify({
        action: 'client.ping',
        client_sent_at: Date.now(),
      }),
    );
    return true;
  }, []);

  const emitBackendProbe = useCallback((scenario: WsProbeScenario): boolean => {
    const ws = socketRef.current;
    if (!ws || ws.readyState !== WebSocket.OPEN) {
      return false;
    }
    ws.send(
      JSON.stringify({
        action: 'client.emit_probe',
        scenario,
      }),
    );
    return true;
  }, []);

  const disconnect = useCallback(() => {
    manualClosedRef.current = true;
    connectNonceRef.current += 1;
    clearPendingRetry();
    if (socketRef.current && socketRef.current.readyState !== WebSocket.CLOSED) {
      socketRef.current.close(1000, 'Paused by operator');
    }
    setConnectionState('disconnected');
  }, [clearPendingRetry]);

  const reconnect = useCallback(() => {
    attemptRef.current = 0;
    setReconnectAttempt(0);
    setLastError(null);
    connectSocket();
  }, [connectSocket]);

  const clearEvents = useCallback(() => {
    setEvents([]);
  }, []);

  return {
    resolvedWsUrl,
    connectionState,
    reconnectAttempt,
    lastError,
    session,
    events,
    totalEventsReceived,
    sendPing,
    emitBackendProbe,
    reconnect,
    disconnect,
    clearEvents,
  };
}
```

#### Verbatim Source: [`frontend/src/components/LiveOpsFeedPane.tsx`](../../../frontend/src/components/LiveOpsFeedPane.tsx)

```tsx
// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 5: REAL-TIME LIVE OPS WEBSOCKET FEED VIEW (Phase 5, Day 59)
// FILE: frontend/src/components/LiveOpsFeedPane.tsx
// PURPOSE: Full-Duplex Zero-Refresh Payment & Fraud Decision Event Stream UI
// ==============================================================================
//
// 📚 FINTECH REAL-TIME DASHBOARD ENGINEERING PRINCIPLES APPLIED HERE:
//    1. `tabular-nums` (Fixed Digit Advance Widths):
//       As real-time USD amounts (`$185.00 -> $8,900.00`), timestamps, and seq #
//       stream rapidly, `tabular-nums` locks numeric characters 0–9 to equal
//       pixel widths so table columns never quiver or trigger layout reflow!
//    2. Explicit Separation of Real Payments vs Diagnostic Probes (`isProbe`):
//       Keeping `Zero Mock Data` discipline intact: empty streams render ZERO
//       synthetic rows, while optional backend probes (`POST /v1/ws/probe` or
//       `client.emit_probe`) carry explicit `WS_PROBE` pills so analysts never
//       confuse a live test pulse with authentic settled cardholder revenue.
//    3. Dynamic WAI-ARIA `aria-live` Severity Routing:
//       - Settled/Review payments announce politely (`aria-live="polite"`) after
//         active screen-reader speech finishes.
//       - Blocked `DECLINED` fraud events escalate to `aria-live="assertive"` so
//         operators using assistive technology hear critical blocks immediately.
// ==============================================================================

import {
  Activity,
  AlertTriangle,
  CheckCircle2,
  PauseCircle,
  Radio,
  RefreshCw,
  ShieldAlert,
  Trash2,
  Zap,
} from 'lucide-react';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import {
  Card,
  CardContent,
  CardDescription,
  CardFooter,
  CardHeader,
  CardTitle,
} from '@/components/ui/card';
import { Separator } from '@/components/ui/separator';
import { cn } from '@/lib/utils';
import type {
  LiveTelemetryEvent,
  UseNovarisWebSocketResult,
  WsConnectionState,
} from '@/types/telemetry';

interface LiveOpsFeedPaneProps {
  readonly stream: UseNovarisWebSocketResult;
}

function connectionBadgeVariant(
  state: WsConnectionState,
): 'emerald' | 'amber' | 'cyan' | 'destructive' | 'outline' {
  switch (state) {
    case 'connected':
      return 'emerald';
    case 'connecting':
    case 'reconnecting':
      return 'amber';
    case 'error':
      return 'destructive';
    default:
      return 'outline';
  }
}

function connectionLabel(state: WsConnectionState, attempt: number): string {
  switch (state) {
    case 'connected':
      return 'CONNECTED • FULL-DUPLEX PUSH ACTIVE';
    case 'connecting':
      return 'HANDSHAKE IN PROGRESS (HTTP 101)...';
    case 'reconnecting':
      return `RECONNECTING (BACKOFF ATTEMPT #${attempt})`;
    case 'error':
      return 'WS TRANSPORT ERROR';
    default:
      return 'PAUSED BY OPERATOR';
  }
}

function decisionVariant(
  decision: string | undefined,
  status: string,
): 'emerald' | 'amber' | 'destructive' | 'outline' {
  const upper = (decision || status).toUpperCase();
  if (upper === 'DECLINED') return 'destructive';
  if (upper === 'REVIEW') return 'amber';
  if (upper === 'CLEARED' || upper === 'SETTLED' || upper === 'INITIATED') return 'emerald';
  return 'outline';
}

function formatUsd(amountCents: number): string {
  return new Intl.NumberFormat('en-US', {
    style: 'currency',
    currency: 'USD',
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  }).format(amountCents / 100);
}

function formatUtcTime(iso: string): string {
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return iso;
  return d.toISOString().slice(11, 23) + 'Z';
}

function buildAccessibleStatusSummary(events: readonly LiveTelemetryEvent[]): string {
  const latest = events[0];
  if (!latest) return 'WebSocket live feed active, waiting for backend events.';
  const label = latest.fraudDecision || latest.status;
  return `Sequence ${latest.sequence}: ${latest.merchantId} ${formatUsd(latest.amountCents)} verdict ${label}.`;
}

/**
 * Day 59 Real-Time Operations Console panel displaying live Go Gateway payments
 * and fraud verdicts pushed instantaneously via RFC 6455 WebSockets (`Zero Mock Data`).
 */
export function LiveOpsFeedPane({ stream }: LiveOpsFeedPaneProps) {
  const {
    resolvedWsUrl,
    connectionState,
    reconnectAttempt,
    lastError,
    session,
    events,
    totalEventsReceived,
    sendPing,
    emitBackendProbe,
    reconnect,
    disconnect,
    clearEvents,
  } = stream;

  const isConnected = connectionState === 'connected';
  const clearedCount = events.filter(
    (e) => (e.fraudDecision || e.status).toUpperCase() === 'CLEARED' || e.status === 'settled' || e.status === 'initiated',
  ).length;
  const flaggedCount = events.filter((e) => {
    const d = (e.fraudDecision || e.status).toUpperCase();
    return d === 'REVIEW' || d === 'DECLINED';
  }).length;
  const probeCount = events.filter((e) => e.isProbe).length;

  const latestEvent = events[0];
  const livePoliteness =
    latestEvent && (latestEvent.fraudDecision || '').toUpperCase() === 'DECLINED'
      ? 'assertive'
      : 'polite';

  return (
    <div className="flex flex-col gap-5" data-testid="live-ops-feed-pane">
      {/* Screen-reader live region announcing arrivals cleanly without clutter */}
      <div role="status" aria-live={livePoliteness} aria-atomic="true" className="sr-only">
        {buildAccessibleStatusSummary(events)}
      </div>

      {/* 1. Connection Telemetry & Full-Duplex Controls */}
      <Card className="border-primary/25 bg-gradient-to-br from-card via-card to-secondary/40 shadow-md">
        <CardHeader>
          <div className="flex flex-wrap items-center justify-between gap-2">
            <div className="flex flex-wrap items-center gap-2">
              <Badge
                variant={connectionBadgeVariant(connectionState)}
                data-testid="ws-connection-badge"
              >
                <Radio className={cn('h-3 w-3', isConnected && 'animate-pulse')} />
                {connectionLabel(connectionState, reconnectAttempt)}
              </Badge>
              <Badge variant="cyan">Day 59 • RFC 6455 Zero-Polling</Badge>
            </div>
            <span className="font-mono text-xs text-muted-foreground" data-testid="ws-endpoint-url">
              {resolvedWsUrl}
            </span>
          </div>

          <CardTitle className="mt-2 flex items-center gap-2 text-xl">
            <Activity className="h-5 w-5 text-primary" />
            Live Operations &amp; Fraud Event Stream
          </CardTitle>
          <CardDescription>
            Every payment accepted or flagged by Go Gateway (`/v1/payments`) pushes over this
            persistent WebSocket socket in real time with zero browser refresh (`max 100 buffered`).
          </CardDescription>
        </CardHeader>

        <CardContent className="flex flex-col gap-4">
          {/* Session Specs Strip */}
          <div className="grid grid-cols-2 gap-3 sm:grid-cols-4">
            <div className="rounded-xl border border-border bg-background/70 p-3">
              <span className="block font-mono text-[10px] uppercase tracking-wider text-muted-foreground">
                Session ID
              </span>
              <span
                className="mt-1 block truncate font-mono text-xs font-bold text-foreground"
                data-testid="ws-session-id"
              >
                {session.sessionId ?? 'awaiting-hello'}
              </span>
            </div>
            <div className="rounded-xl border border-border bg-background/70 p-3">
              <span className="block font-mono text-[10px] uppercase tracking-wider text-muted-foreground">
                Server Sequence
              </span>
              <span
                className="mt-1 block font-mono text-xs font-bold tabular-nums text-primary"
                data-testid="ws-sequence-counter"
              >
                #{session.lastSequence}
              </span>
            </div>
            <div className="rounded-xl border border-border bg-background/70 p-3">
              <span className="block font-mono text-[10px] uppercase tracking-wider text-muted-foreground">
                Full-Duplex Ping RTT
              </span>
              <span
                className="mt-1 block font-mono text-xs font-bold tabular-nums text-emerald-500"
                data-testid="ws-rtt-readout"
              >
                {session.lastPongRttMs !== null ? `${session.lastPongRttMs} ms` : 'Click Ping RTT'}
              </span>
            </div>
            <div className="rounded-xl border border-border bg-background/70 p-3">
              <span className="block font-mono text-[10px] uppercase tracking-wider text-muted-foreground">
                Subscribed Tabs
              </span>
              <span className="mt-1 block font-mono text-xs font-bold tabular-nums text-foreground">
                {session.connectedClients} active
              </span>
            </div>
          </div>

          {lastError && (
            <div
              className="flex flex-wrap items-center justify-between gap-2 rounded-xl border border-amber-500/40 bg-amber-500/10 px-3.5 py-2.5 text-xs text-amber-300"
              role="alert"
            >
              <span className="flex items-center gap-2 font-mono">
                <AlertTriangle className="h-4 w-4 shrink-0" />
                {lastError} — start Go Gateway (`go run .` on `:8080`) and live events flow automatically.
              </span>
              <Button variant="outline" size="sm" onClick={reconnect}>
                Retry Now
              </Button>
            </div>
          )}

          <Separator />

          {/* Operator Full-Duplex Action Controls */}
          <div className="flex flex-wrap items-center justify-between gap-2.5">
            <div className="flex flex-wrap items-center gap-2">
              {isConnected ? (
                <Button variant="outline" size="sm" onClick={disconnect} data-testid="ws-disconnect-btn">
                  <PauseCircle />
                  Pause Stream
                </Button>
              ) : (
                <Button variant="default" size="sm" onClick={reconnect} data-testid="ws-reconnect-btn">
                  <RefreshCw />
                  Connect WebSocket
                </Button>
              )}

              <Button
                variant="cyan"
                size="sm"
                onClick={() => sendPing()}
                disabled={!isConnected}
                data-testid="ws-ping-btn"
              >
                <Zap />
                Full-Duplex Ping RTT
              </Button>

              <Button
                variant="secondary"
                size="sm"
                onClick={() => emitBackendProbe('cleared')}
                disabled={!isConnected}
                data-testid="ws-probe-cleared-btn"
              >
                Probe: Cleared
              </Button>
              <Button
                variant="secondary"
                size="sm"
                onClick={() => emitBackendProbe('review')}
                disabled={!isConnected}
                data-testid="ws-probe-review-btn"
              >
                Probe: Review
              </Button>
              <Button
                variant="destructive"
                size="sm"
                onClick={() => emitBackendProbe('declined')}
                disabled={!isConnected}
                data-testid="ws-probe-declined-btn"
              >
                <ShieldAlert />
                Probe: Declined
              </Button>
            </div>

            <Button
              variant="ghost"
              size="sm"
              onClick={clearEvents}
              disabled={events.length === 0}
              data-testid="ws-clear-btn"
            >
              <Trash2 />
              Clear Buffer
            </Button>
          </div>
        </CardContent>
      </Card>

      {/* 2. Bounded Stream KPI Counters (`tabular-nums` prevents reflow flicker) */}
      <div className="grid grid-cols-2 gap-3.5 xl:grid-cols-4">
        <Card>
          <CardHeader className="pb-1">
            <CardDescription className="font-mono text-[11px] uppercase">Events Pushed</CardDescription>
            <CardTitle
              className="font-mono text-2xl font-bold tabular-nums"
              data-testid="ws-total-events-count"
            >
              {totalEventsReceived}
            </CardTitle>
          </CardHeader>
          <CardContent className="pt-0 text-xs text-muted-foreground">
            {events.length} visible in 100-row ring buffer
          </CardContent>
        </Card>

        <Card>
          <CardHeader className="pb-1">
            <CardDescription className="font-mono text-[11px] uppercase">Cleared / Settled</CardDescription>
            <CardTitle className="font-mono text-2xl font-bold tabular-nums text-emerald-500">
              {clearedCount}
            </CardTitle>
          </CardHeader>
          <CardContent className="pt-0 text-xs text-muted-foreground">
            Low-risk auto-settled stream events
          </CardContent>
        </Card>

        <Card>
          <CardHeader className="pb-1">
            <CardDescription className="font-mono text-[11px] uppercase">Review / Declined</CardDescription>
            <CardTitle className="font-mono text-2xl font-bold tabular-nums text-rose-500">
              {flaggedCount}
            </CardTitle>
          </CardHeader>
          <CardContent className="pt-0 text-xs text-muted-foreground">
            Flagged `[30, 70)` &amp; blocked `[70, 100]`
          </CardContent>
        </Card>

        <Card>
          <CardHeader className="pb-1">
            <CardDescription className="font-mono text-[11px] uppercase">Tagged WS Probes</CardDescription>
            <CardTitle className="font-mono text-2xl font-bold tabular-nums text-primary">
              {probeCount}
            </CardTitle>
          </CardHeader>
          <CardContent className="pt-0 text-xs text-muted-foreground">
            Explicit operator probes (`is_probe=true`)
          </CardContent>
        </Card>
      </div>

      {/* 3. Zero-Refresh Real-Time Transaction Feed Table */}
      <Card>
        <CardHeader>
          <div className="flex flex-wrap items-center justify-between gap-2">
            <div>
              <CardTitle>Real-Time Settlement &amp; Risk Feed</CardTitle>
              <CardDescription>
                Zero mock transactions — rows appear instantaneously when pushed by Go Gateway `/ws`.
              </CardDescription>
            </div>
            <Badge variant="outline">Order: Newest First (LIFO Display)</Badge>
          </div>
        </CardHeader>

        <CardContent>
          {events.length === 0 ? (
            <div
              className="flex flex-col items-center justify-center gap-2 rounded-xl border border-dashed border-border bg-muted/35 px-4 py-10 text-center"
              data-testid="ws-empty-stream-state"
            >
              <CheckCircle2 className="h-7 w-7 text-primary/80" />
              <p className="m-0 text-sm font-semibold text-foreground">
                Listening for real-time backend WebSocket events (Zero Mock Data)
              </p>
              <p className="m-0 max-w-xl text-xs text-muted-foreground">
                Send a real payment to <code className="font-mono">POST /v1/payments</code> on Go
                Gateway (<code className="font-mono">:8080</code>) or click any explicit backend
                Probe button above to verify instant server push without refreshing Chrome.
              </p>
            </div>
          ) : (
            <div className="overflow-x-auto rounded-xl border border-border">
              <table
                className="w-full border-collapse text-left text-xs"
                data-testid="ws-live-events-table"
              >
                <thead className="bg-muted/60 font-mono text-[11px] uppercase tracking-wider text-muted-foreground">
                  <tr>
                    <th className="px-3.5 py-2.5">Seq</th>
                    <th className="px-3.5 py-2.5">Transaction</th>
                    <th className="px-3.5 py-2.5">Merchant</th>
                    <th className="px-3.5 py-2.5 text-right">Amount</th>
                    <th className="px-3.5 py-2.5">Fraud Score</th>
                    <th className="px-3.5 py-2.5">Verdict</th>
                    <th className="px-3.5 py-2.5">Origin</th>
                    <th className="px-3.5 py-2.5 text-right">UTC Time</th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-border bg-card">
                  {events.map((evt) => (
                    <tr
                      key={`${evt.eventId}-${evt.sequence}`}
                      className="transition-colors hover:bg-accent/35"
                      data-testid="ws-event-row"
                    >
                      <td className="px-3.5 py-2.5 font-mono font-semibold tabular-nums text-primary">
                        #{evt.sequence}
                      </td>
                      <td className="px-3.5 py-2.5 font-mono text-foreground">
                        {evt.transactionId}
                      </td>
                      <td className="px-3.5 py-2.5 font-mono text-muted-foreground">
                        {evt.merchantId}
                      </td>
                      <td className="px-3.5 py-2.5 text-right font-mono font-semibold tabular-nums text-foreground">
                        {formatUsd(evt.amountCents)}
                      </td>
                      <td className="px-3.5 py-2.5 font-mono tabular-nums text-muted-foreground">
                        {typeof evt.fraudRiskScore === 'number'
                          ? `${evt.fraudRiskScore.toFixed(1)}%`
                          : 'N/A'}
                      </td>
                      <td className="px-3.5 py-2.5">
                        <Badge variant={decisionVariant(evt.fraudDecision, evt.status)}>
                          {(evt.fraudDecision || evt.status).toUpperCase()}
                        </Badge>
                      </td>
                      <td className="px-3.5 py-2.5">
                        <Badge variant={evt.isProbe ? 'cyan' : 'outline'}>
                          {evt.isProbe ? 'WS_PROBE' : evt.fraudSource || 'LIVE_GATEWAY'}
                        </Badge>
                      </td>
                      <td className="px-3.5 py-2.5 text-right font-mono tabular-nums text-muted-foreground">
                        {formatUtcTime(evt.timestamp)}
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </CardContent>

        <CardFooter className="justify-between font-mono text-[11px] text-muted-foreground">
          <span>Transport: Native Browser WebSocket API (ws:// / wss://)</span>
          <span>Heartbeat: {Math.round(session.heartbeatMs / 1000)}s Ping/Pong Keep-Alive</span>
        </CardFooter>
      </Card>
    </div>
  );
}
```

#### Verbatim Source: [`frontend/tests/websocket.test.tsx`](../../../frontend/tests/websocket.test.tsx)

```tsx
// ==============================================================================
// NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
// MODULE 5: REAL-TIME FULL-DUPLEX WEBSOCKET PROTOCOL CLIENT (Phase 5, Day 59)
// FILE: frontend/tests/websocket.test.tsx
// PURPOSE: Automated Verification of Full-Duplex Push, Ring Buffer & Reconnect FSM
// ==============================================================================
//
// 📚 DETERMINISTIC BROWSER WEBSOCKET TESTING STRATEGY:
//    `MockLiveWebSocket` implements the browser's `WebSocket` constructor contract
//    inside JSDOM so Vitest can deterministically simulate:
//      - `onopen` + `ws.hello` server session negotiation
//      - Unsolicited server->browser `tx.event` pushes (`zero page refresh`)
//      - Outbound masked JSON frames (`client.ping`, `client.emit_probe`) & RTT
//      - Bounded `MAX_STREAM_EVENTS = 100` LIFO buffer truncation under burst
//      - Abnormal network drops + `vi.useFakeTimers()` exponential backoff retry!
// ==============================================================================

import '@testing-library/jest-dom/vitest';
import { act, fireEvent, render, screen } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { App } from '@/App';
import { MAX_STREAM_EVENTS, resolveWebSocketEndpoint } from '@/hooks/useNovarisWebSocket';

class MockLiveWebSocket {
  static readonly CONNECTING = 0;
  static readonly OPEN = 1;
  static readonly CLOSING = 2;
  static readonly CLOSED = 3;
  static instances: MockLiveWebSocket[] = [];

  readonly CONNECTING = 0;
  readonly OPEN = 1;
  readonly CLOSING = 2;
  readonly CLOSED = 3;

  readonly url: string;
  readonly sentPayloads: string[] = [];
  readyState: number = MockLiveWebSocket.CONNECTING;
  onopen: ((ev: Event) => void) | null = null;
  onmessage: ((ev: MessageEvent<string>) => void) | null = null;
  onerror: ((ev: Event) => void) | null = null;
  onclose: ((ev: CloseEvent) => void) | null = null;

  constructor(url: string) {
    this.url = url;
    MockLiveWebSocket.instances.push(this);
  }

  send(data: string): void {
    this.sentPayloads.push(data);
  }

  close(): void {
    this.readyState = MockLiveWebSocket.CLOSED;
  }

  triggerOpen(): void {
    this.readyState = MockLiveWebSocket.OPEN;
    this.onopen?.(new Event('open'));
  }

  triggerMessage(payload: Record<string, unknown>): void {
    this.onmessage?.({ data: JSON.stringify(payload) } as MessageEvent<string>);
  }

  triggerDrop(): void {
    this.readyState = MockLiveWebSocket.CLOSED;
    this.onerror?.(new Event('error'));
    this.onclose?.({ code: 1006, reason: 'network drop' } as CloseEvent);
  }
}

function requireSocketAt(index: number): MockLiveWebSocket {
  const sock = MockLiveWebSocket.instances[index];
  if (!sock) {
    throw new Error(`Expected MockLiveWebSocket instance at index ${index}`);
  }
  return sock;
}

const originalWebSocket = globalThis.WebSocket;

describe('NOVARIS Day 59 — Full-Duplex WebSocket Live Stream, Ping RTT & Reconnect', () => {
  beforeEach(() => {
    MockLiveWebSocket.instances = [];
    Object.defineProperty(globalThis, 'WebSocket', {
      writable: true,
      configurable: true,
      value: MockLiveWebSocket,
    });
  });

  afterEach(() => {
    vi.useRealTimers();
    Object.defineProperty(globalThis, 'WebSocket', {
      writable: true,
      configurable: true,
      value: originalWebSocket,
    });
  });

  it('resolves relative Vite proxy /ws paths cleanly and passes through explicit ws:// URLs', () => {
    expect(resolveWebSocketEndpoint('ws://127.0.0.1:8080/ws')).toBe('ws://127.0.0.1:8080/ws');
    expect(resolveWebSocketEndpoint('wss://novaris.example/ws')).toBe('wss://novaris.example/ws');
    expect(resolveWebSocketEndpoint('/ws')).toMatch(/^wss?:\/\/.*\/ws$/);
  });

  it('renders pushed Go Gateway payment and fraud verdicts immediately with zero page refresh', () => {
    render(<App />);
    fireEvent.click(screen.getByRole('tab', { name: 'Live WS Stream' }));

    expect(MockLiveWebSocket.instances).toHaveLength(1);
    const socket = requireSocketAt(0);

    act(() => {
      socket.triggerOpen();
      socket.triggerMessage({
        kind: 'ws.hello',
        session_id: 'ws-session-59',
        connected_clients: 2,
        sequence: 0,
        protocol: 'RFC 6455 Full-Duplex',
        heartbeat_ms: 25000,
      });
    });

    expect(screen.getByTestId('ws-connection-badge')).toHaveTextContent(
      /CONNECTED • FULL-DUPLEX PUSH ACTIVE/i,
    );
    expect(screen.getByTestId('ws-session-id')).toHaveTextContent('ws-session-59');
    expect(screen.getByTestId('ws-empty-stream-state')).toBeInTheDocument();

    act(() => {
      socket.triggerMessage({
        kind: 'tx.event',
        event_id: 'evt-1',
        event_type: 'novaris.tx.settled',
        sequence: 1,
        transaction_id: 'tx-live-1001',
        merchant_id: 'merchant_alpha',
        amount_cents: 42550,
        status: 'settled',
        fraud_risk_score: 8.4,
        fraud_decision: 'CLEARED',
        fraud_source: 'ml-onnx-model',
        is_probe: false,
        timestamp: '2026-12-24T06:00:00Z',
      });
      socket.triggerMessage({
        kind: 'tx.event',
        event_id: 'evt-2',
        event_type: 'novaris.tx.declined',
        sequence: 2,
        transaction_id: 'tx-live-1002',
        merchant_id: 'merchant_beta',
        amount_cents: 910000,
        status: 'declined',
        fraud_risk_score: 94.7,
        fraud_decision: 'DECLINED',
        fraud_source: 'ml-onnx-model',
        is_probe: false,
        timestamp: '2026-12-24T06:00:01Z',
      });
    });

    const rows = screen.getAllByTestId('ws-event-row');
    expect(rows).toHaveLength(2);
    expect(rows[0]).toHaveTextContent('tx-live-1002');
    expect(rows[0]).toHaveTextContent('$9,100.00');
    expect(rows[0]).toHaveTextContent('DECLINED');
    expect(rows[1]).toHaveTextContent('tx-live-1001');
    expect(rows[1]).toHaveTextContent('$425.50');
    expect(screen.getByTestId('ws-total-events-count')).toHaveTextContent('2');
    expect(screen.getByTestId('header-ws-status-pill')).toHaveTextContent('WS LIVE • 2');
  });

  it('sends bidirectional client.ping & client.emit_probe frames and measures server.pong RTT', () => {
    render(<App />);
    fireEvent.click(screen.getByRole('tab', { name: 'Live WS Stream' }));
    const socket = requireSocketAt(0);

    act(() => {
      socket.triggerOpen();
    });

    fireEvent.click(screen.getByTestId('ws-ping-btn'));
    expect(socket.sentPayloads).toHaveLength(1);
    const firstRaw = socket.sentPayloads[0];
    if (!firstRaw) throw new Error('Expected serialized client.ping payload');
    const pingCmd = JSON.parse(firstRaw) as { action: string; client_sent_at: number };
    expect(pingCmd.action).toBe('client.ping');

    act(() => {
      socket.triggerMessage({
        kind: 'server.pong',
        session_id: 'ws-session-59',
        connected_clients: 1,
        sequence: 5,
        echo_client_sent_at: pingCmd.client_sent_at,
      });
    });
    expect(screen.getByTestId('ws-rtt-readout')).toHaveTextContent(/\d+ ms/);

    fireEvent.click(screen.getByTestId('ws-probe-review-btn'));
    expect(socket.sentPayloads).toHaveLength(2);
    const secondRaw = socket.sentPayloads[1];
    if (!secondRaw) throw new Error('Expected serialized client.emit_probe payload');
    const probeCmd = JSON.parse(secondRaw) as { action: string; scenario: string };
    expect(probeCmd).toEqual({ action: 'client.emit_probe', scenario: 'review' });
  });

  it('caps DOM stream rows cleanly at MAX_STREAM_EVENTS (100) ring buffer limit', () => {
    render(<App />);
    fireEvent.click(screen.getByRole('tab', { name: 'Live WS Stream' }));
    const socket = requireSocketAt(0);

    act(() => {
      socket.triggerOpen();
      for (let i = 1; i <= MAX_STREAM_EVENTS + 15; i += 1) {
        socket.triggerMessage({
          kind: 'tx.event',
          event_id: `evt-${i}`,
          sequence: i,
          transaction_id: `tx-ring-${i}`,
          merchant_id: 'merchant_ring',
          amount_cents: 1000,
          status: 'settled',
          fraud_decision: 'CLEARED',
          is_probe: false,
        });
      }
    });

    expect(screen.getAllByTestId('ws-event-row')).toHaveLength(MAX_STREAM_EVENTS);
    expect(screen.getByTestId('ws-total-events-count')).toHaveTextContent(
      String(MAX_STREAM_EVENTS + 15),
    );
  });

  it('automatically schedules bounded exponential backoff reconnect when socket drops', () => {
    vi.useFakeTimers();
    render(<App />);
    fireEvent.click(screen.getByRole('tab', { name: 'Live WS Stream' }));

    const firstSocket = requireSocketAt(0);
    act(() => {
      firstSocket.triggerOpen();
      firstSocket.triggerDrop();
    });

    expect(screen.getByTestId('ws-connection-badge')).toHaveTextContent(
      /RECONNECTING \(BACKOFF ATTEMPT #1\)/i,
    );

    act(() => {
      vi.advanceTimersByTime(650);
    });

    expect(MockLiveWebSocket.instances).toHaveLength(2);
    const secondSocket = requireSocketAt(1);
    act(() => {
      secondSocket.triggerOpen();
    });
    expect(screen.getByTestId('ws-connection-badge')).toHaveTextContent(
      /CONNECTED • FULL-DUPLEX PUSH ACTIVE/i,
    );
  });
});
```

---

## 19. Appendix C — Complete Verbatim Full-Stack E2E Scripts (`verify_day59_websocket.ps1`, `verify_day59_websocket.sh`)

#### Verbatim Source: [`scripts/frontend/verify_day59_websocket.ps1`](../../../scripts/frontend/verify_day59_websocket.ps1)

```powershell
# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 5: OPERATIONS DASHBOARD & REAL-TIME WEBSOCKET HUB (Phase 5, Day 59)
# FILE: scripts/frontend/verify_day59_websocket.ps1
# PURPOSE: Full-Stack E2E Proof: Go RFC 6455 WS Hub <-> Vite /ws Proxy <-> Client
# ==============================================================================

$ErrorActionPreference = "Stop"

$RepoRoot = (Resolve-Path (Join-Path $PSScriptRoot "..\..")).Path
$GatewayDir = Join-Path $RepoRoot "services\gateway"
$FrontendDir = Join-Path $RepoRoot "frontend"
$GatewayPort = 18080
$VitePort = 15173
$GatewayUrl = "http://127.0.0.1:$GatewayPort"
$ViteUrl = "http://127.0.0.1:$VitePort"
$TempGatewayBin = Join-Path $env:TEMP "novaris_gateway_day59_verify.exe"

Write-Host "==================================================================" -ForegroundColor Cyan
Write-Host " NOVARIS DAY 59 VERIFICATION: Full-Duplex Go WS Hub + React Live  " -ForegroundColor Cyan
Write-Host "==================================================================" -ForegroundColor Cyan

$gwProc = $null
$viteProc = $null
$prevPort = $env:PORT
$prevProxyGw = $env:VITE_PROXY_GATEWAY_URL
$prevProxyWs = $env:VITE_PROXY_WS_URL

try {
    Write-Host "[1/5] Running Go RFC 6455 codec & Gateway /ws broadcast tests..." -ForegroundColor Yellow
    Push-Location $GatewayDir
    go test ./internal/ws
    if ($LASTEXITCODE -ne 0) { throw "go test ./internal/ws failed" }
    go test -run TestDay59_GatewayWebSocketBroadcastsLivePaymentsAndProbes .
    if ($LASTEXITCODE -ne 0) { throw "go test Day 59 gateway integration failed" }

    Write-Host "[2/5] Running React TypeScript, Vitest (15/15) & Vite production build..." -ForegroundColor Yellow
    Set-Location $FrontendDir
    npm run typecheck
    if ($LASTEXITCODE -ne 0) { throw "Frontend typecheck failed" }
    npm run test
    if ($LASTEXITCODE -ne 0) { throw "Frontend Vitest suite failed" }
    npm run build
    if ($LASTEXITCODE -ne 0) { throw "Frontend Vite build failed" }

    Write-Host "[3/5] Building & booting Go Gateway WS Hub on $GatewayUrl..." -ForegroundColor Yellow
    Set-Location $GatewayDir
    go build -o $TempGatewayBin .
    if ($LASTEXITCODE -ne 0) { throw "go build gateway failed" }

    $env:PORT = "$GatewayPort"
    $gwProc = Start-Process -FilePath $TempGatewayBin `
        -WorkingDirectory $GatewayDir `
        -PassThru `
        -NoNewWindow

    $gwReady = $false
    for ($i = 0; $i -lt 40; $i++) {
        Start-Sleep -Milliseconds 200
        try {
            $hz = Invoke-WebRequest -Uri "$GatewayUrl/healthz" -UseBasicParsing -TimeoutSec 2
            if ($hz.StatusCode -eq 200) { $gwReady = $true; break }
        } catch {}
    }
    if (-not $gwReady) { throw "Go Gateway failed to listen on $GatewayUrl" }

    Write-Host "[4/5] Booting Vite dev proxy on $ViteUrl (/ws -> ws://127.0.0.1:$GatewayPort)..." -ForegroundColor Yellow
    $env:VITE_PROXY_GATEWAY_URL = $GatewayUrl
    $env:VITE_PROXY_WS_URL = "ws://127.0.0.1:$GatewayPort"

    $viteBin = Join-Path $FrontendDir "node_modules\vite\bin\vite.js"
    $viteProc = Start-Process -FilePath "node" `
        -ArgumentList "`"$viteBin`" --host 127.0.0.1 --port $VitePort --strictPort" `
        -WorkingDirectory $FrontendDir `
        -PassThru `
        -NoNewWindow

    $viteReady = $false
    for ($i = 0; $i -lt 40; $i++) {
        Start-Sleep -Milliseconds 250
        try {
            $vr = Invoke-WebRequest -Uri "$ViteUrl/" -UseBasicParsing -TimeoutSec 2
            if ($vr.StatusCode -eq 200) { $viteReady = $true; break }
        } catch {}
    }
    if (-not $viteReady) { throw "Vite proxy failed to listen on $ViteUrl" }

    Write-Host "[5/5] Executing live WebSocket handshake, ping/pong & unsolicited broadcast via Vite /ws..." -ForegroundColor Yellow
    $probeJs = @'
const wsUrl = process.env.WS_TARGET_URL;
const probeUrl = process.env.PROBE_HTTP_URL;

const ws = new WebSocket(wsUrl);
let sawHello = false;
let sawPong = false;
let sawBroadcast = false;

const timeout = setTimeout(() => {
  console.error("Timed out waiting for live WebSocket push verification");
  process.exit(1);
}, 8000);

ws.addEventListener("open", () => {
  ws.send(JSON.stringify({ action: "client.ping", client_sent_at: Date.now() }));
});

ws.addEventListener("message", async (ev) => {
  const msg = JSON.parse(String(ev.data));
  if (msg.kind === "ws.hello") {
    sawHello = true;
    console.log("  -> WS Hello   : session=" + msg.session_id + " protocol=" + msg.protocol);
  } else if (msg.kind === "server.pong") {
    sawPong = true;
    console.log("  -> WS Pong RTT: server sequence=#" + msg.sequence + " clients=" + msg.connected_clients);
    const resp = await fetch(probeUrl, { method: "POST" });
    if (!resp.ok) {
      console.error("Failed triggering /v1/ws/probe:", resp.status);
      process.exit(1);
    }
  } else if (msg.kind === "tx.event" && msg.fraud_decision === "REVIEW") {
    sawBroadcast = true;
    console.log("  -> Live Push  : tx=" + msg.transaction_id + " amount_cents=" + msg.amount_cents + " decision=" + msg.fraud_decision + " seq=#" + msg.sequence);
    if (sawHello && sawPong && sawBroadcast) {
      clearTimeout(timeout);
      ws.close(1000, "Day 59 verification complete");
      process.exit(0);
    }
  }
});

ws.addEventListener("error", (err) => {
  console.error("WebSocket client error:", err);
  process.exit(1);
});
'@
    $env:WS_TARGET_URL = "ws://127.0.0.1:$VitePort/ws"
    $env:PROBE_HTTP_URL = "$GatewayUrl/v1/ws/probe?scenario=review"
    $probeJs | node -
    if ($LASTEXITCODE -ne 0) { throw "Live proxied WebSocket E2E test failed" }

    Write-Host "DAY_59_WEBSOCKET_LIVE_VERIFIED" -ForegroundColor Green
}
finally {
    Remove-Item Env:WS_TARGET_URL -ErrorAction SilentlyContinue
    Remove-Item Env:PROBE_HTTP_URL -ErrorAction SilentlyContinue
    if ($null -eq $prevPort) { Remove-Item Env:PORT -ErrorAction SilentlyContinue } else { $env:PORT = $prevPort }
    if ($null -eq $prevProxyGw) { Remove-Item Env:VITE_PROXY_GATEWAY_URL -ErrorAction SilentlyContinue } else { $env:VITE_PROXY_GATEWAY_URL = $prevProxyGw }
    if ($null -eq $prevProxyWs) { Remove-Item Env:VITE_PROXY_WS_URL -ErrorAction SilentlyContinue } else { $env:VITE_PROXY_WS_URL = $prevProxyWs }

    if ($null -ne $viteProc -and -not $viteProc.HasExited) {
        Stop-Process -Id $viteProc.Id -Force -ErrorAction SilentlyContinue
    }
    if ($null -ne $gwProc -and -not $gwProc.HasExited) {
        Stop-Process -Id $gwProc.Id -Force -ErrorAction SilentlyContinue
    }
    Remove-Item -Path $TempGatewayBin -Force -ErrorAction SilentlyContinue
    if ((Get-Location).Path -ne $RepoRoot) {
        Set-Location $RepoRoot
    }
}
```

#### Verbatim Source: [`scripts/frontend/verify_day59_websocket.sh`](../../../scripts/frontend/verify_day59_websocket.sh)

```bash
#!/usr/bin/env bash
# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 5: OPERATIONS DASHBOARD & REAL-TIME WEBSOCKET HUB (Phase 5, Day 59)
# FILE: scripts/frontend/verify_day59_websocket.sh
# PURPOSE: Full-Stack E2E Proof: Go RFC 6455 WS Hub <-> Vite /ws Proxy <-> Client
# ==============================================================================

set -euo pipefail

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
GATEWAY_DIR="${REPO_ROOT}/services/gateway"
FRONTEND_DIR="${REPO_ROOT}/frontend"
GATEWAY_PORT=18080
VITE_PORT=15173
GATEWAY_URL="http://127.0.0.1:${GATEWAY_PORT}"
VITE_URL="http://127.0.0.1:${VITE_PORT}"
TEMP_GW_BIN="/tmp/novaris_gateway_day59_verify"
GW_PID=""
VITE_PID=""

cleanup() {
  if [[ -n "${VITE_PID}" ]] && kill -0 "${VITE_PID}" 2>/dev/null; then
    kill "${VITE_PID}" 2>/dev/null || true
    wait "${VITE_PID}" 2>/dev/null || true
  fi
  if [[ -n "${GW_PID}" ]] && kill -0 "${GW_PID}" 2>/dev/null; then
    kill "${GW_PID}" 2>/dev/null || true
    wait "${GW_PID}" 2>/dev/null || true
  fi
  rm -f "${TEMP_GW_BIN}"
}
trap cleanup EXIT

cd "${GATEWAY_DIR}"
go test ./internal/ws
go test -run TestDay59_GatewayWebSocketBroadcastsLivePaymentsAndProbes .

cd "${FRONTEND_DIR}"
npm run typecheck
npm run test
npm run build

cd "${GATEWAY_DIR}"
go build -o "${TEMP_GW_BIN}" .
PORT="${GATEWAY_PORT}" "${TEMP_GW_BIN}" >/tmp/novaris_day59_gw.log 2>&1 &
GW_PID=$!

for _ in $(seq 1 40); do
  if curl -fsS "${GATEWAY_URL}/healthz" >/dev/null 2>&1; then
    break
  fi
  sleep 0.2
done

cd "${FRONTEND_DIR}"
VITE_PROXY_GATEWAY_URL="${GATEWAY_URL}" VITE_PROXY_WS_URL="ws://127.0.0.1:${GATEWAY_PORT}" \
  node "${FRONTEND_DIR}/node_modules/vite/bin/vite.js" --host 127.0.0.1 --port "${VITE_PORT}" --strictPort >/tmp/novaris_day59_vite.log 2>&1 &
VITE_PID=$!

for _ in $(seq 1 40); do
  if curl -fsS "${VITE_URL}/" >/dev/null 2>&1; then
    break
  fi
  sleep 0.25
done

WS_TARGET_URL="ws://127.0.0.1:${VITE_PORT}/ws" PROBE_HTTP_URL="${GATEWAY_URL}/v1/ws/probe?scenario=review" node - <<'EOF'
const ws = new WebSocket(process.env.WS_TARGET_URL);
let sawHello = false, sawPong = false, sawBroadcast = false;
setTimeout(() => process.exit(1), 8000);
ws.addEventListener("open", () => ws.send(JSON.stringify({ action: "client.ping", client_sent_at: Date.now() })));
ws.addEventListener("message", async (ev) => {
  const msg = JSON.parse(String(ev.data));
  if (msg.kind === "ws.hello") sawHello = true;
  else if (msg.kind === "server.pong") {
    sawPong = true;
    await fetch(process.env.PROBE_HTTP_URL, { method: "POST" });
  } else if (msg.kind === "tx.event" && msg.fraud_decision === "REVIEW") {
    sawBroadcast = true;
    if (sawHello && sawPong && sawBroadcast) { ws.close(1000); process.exit(0); }
  }
});
EOF

echo "DAY_59_WEBSOCKET_LIVE_VERIFIED"
```

---

## 20. Worked Numerical and Protocol Drills (20 Solved Beginner-to-Principal Problems)

| # | Problem Statement & Given Parameters | Step-by-Step Mathematical / Protocol Solution |
| :---: | :--- | :--- |
| **1** | Client sends `Sec-WebSocket-Key: dGhlIHNhbXBsZSBub25jZQ==`. Verify byte count concatenated before SHA-1. | Key = `24` chars, RFC GUID `258EAFA5-E914-47DA-95CA-C5AB0DC85B11` = `36` chars. Total input = `24 + 36 = 60` bytes -> `s3pPLMBiTxaQ9kYGzzhZRbK+xOo=`. |
| **2** | Compute RFC 6455 frame header bytes for a **server->client** `100`-byte JSON event. | `100 <= 125` and `MASK=0` -> Byte 0 (`0x81`), Byte 1 (`0x64` = `100`). Header = **`2` bytes** (`102 B` total wire frame). |
| **3** | Compute RFC 6455 frame header bytes for a **client->server** `100`-byte JSON probe. | `100 <= 125` and `MASK=1` -> `2` base bytes + `4` mask key bytes = **`6` bytes** header (`106 B` total). |
| **4** | Server pushes a `LiveTelemetryEvent` of `412` bytes. Decode bytes 0..3 in hex. | Byte 0=`0x81` (`FIN+Text`); Byte 1=`0x7E` (`126` 16-bit ext); Bytes 2..3=`0x019C` (`1*256 + 156 = 412`). Total = `4 + 412 = 416` bytes. |
| **5** | Browser masks `"OK"` (`0x4F, 0x4B`) with `mask = [0x11, 0x22, 0x33, 0x44]`. Compute masked wire bytes. | `c0 = 0x4F ^ 0x11 = 0x5E`; `c1 = 0x4B ^ 0x22 = 0x69`. Wire bytes after mask = `[0x5E, 0x69]`. |
| **6** | Compare idle daily bandwidth across `100` analysts: `500 ms` HTTP polling (`850 B/req`) vs Go WS `25s` Ping (`19 B`). | Polling = `100 * 2 * 850 * 86,400 = 14.69 GB/day`. WS Ping = `100 * (19/25) * 86,400 = 6.57 MB/day` (**`2,237x`** reduction!). |
| **7** | `defaultClientSendCap = 64` messages per slow client; Gateway pushes `200 msg/s` to a frozen tab. How quickly is that slow client evicted? | `64 / 200 = 0.32 seconds` (`320 ms`) before `default:` drops the stalled socket so `/v1/payments` suffers `0 ms` stall! |
| **8** | `Hub.broadcast` buffer = `256`. Peak payment rate = `2,000 TPS`. How much burst cushion does the broadcast channel provide? | `256 / 2,000 = 128 ms` of pure burst elasticity without blocking a single HTTP checkout! |
| **9** | Exponential backoff uses `min(10000, 600 * 2^(k-1))`. Compute wait on failed drop attempt $k=4$. | `600 * 2^3 = 600 * 8 = 4,800 ms` (`4.8 s`). |
| **10** | Using the same formula, at which failure attempt $k$ does reconnect hit the `10,000 ms` ceiling? | At $k=5$: `600 * 16 = 9,600 ms`; at **$k=6$**: `min(10000, 19200) = 10,000 ms`. |
| **11** | Chrome tab renders `MAX_STREAM_EVENTS = 100` rows, avg `650 B` telemetry object + Fiber node overhead `~1.8 KB`. Estimate RAM after `50,000` transactions! | Bounded at `100` items $\implies 100 	imes (650 + 1800) pprox \mathbf{245 KB}$ flat RAM instead of `122.5 MB` unbounded leak! |
| **12** | Client sends `{"action":"client.ping","client_sent_at":1700000000100}`; reply arrives at `1700000000102`. What is `lastPongRttMs`? | `max(0, 1700000000102 - 1700000000100) = 2 ms`. |
| **13** | Go `http.Server` sets `ReadTimeout = 10s`; `Hub` pings every `25s`; `defaultPongWait = 60s`. Why must `UpgradeHTTP` clear `SetDeadline`? | Inherited `10s` deadline < `25s` ping interval would kill every healthy idle connection at `t = 10.0s` before Ping even fires! |
| **14** | Why does `Nginx` / `AWS ALB` default `60s` idle timeout stay happy with `defaultPingPeriod = 25s`? | Server emits `0x9` Ping (`>= 2` round-trips inside `60s`), resetting intermediary idle flow timers cleanly (`25s < 60s`). |
| **15** | Suppose Fraud-ML scores in `3.12 ms` and Gateway WebSocket pushes in `0.45 ms`. Compare total feedback time to browser vs `1,000 ms` polling. | WebSocket total = `3.57 ms` vs worst-case `1,000 + 3.12 = 1,003.12 ms` (**`281x` faster live visibility!**). |
| **16** | `4` live browser tabs connect concurrently to `Hub`; `/v1/payments` fires `50` transactions. How many total outbound messages enqueue across clients? | Fan-out = `4 * 50 = 200` client deliveries (`totalBroadcasts = 50`, `currentSequence = 50`). |
| **17** | Check Vitest coverage across `frontend/tests`: Day 57 (`5`) + Day 58 (`5`) + Day 59 (`5`). Total UI specs & Go `ws` tests? | Frontend = **`15 / 15` Vitest specs**; Go WebSocket layer = `5` `internal/ws` specs + `1` Gateway `ws_day59_test.go` = **`6 / 6` dedicated WS specs**! |
| **18** | Why does Vite `npm run build` transform `2,282` modules (`+2` over Day 58's `2,280`)? | Added exactly `src/hooks/useNovarisWebSocket.ts` and `src/components/LiveOpsFeedPane.tsx` (plus `types/telemetry.ts` zero-runtime types!). |
| **19** | Production CSS size grew from `42.19 kB` (`7.90 kB` gzip) on Day 58 to `45.50 kB` (`8.44 kB` gzip) on Day 59. What percentage gzip growth added our entire live stream UI? | Delta = `+0.54 kB` gzip (`+6.84%` gzip) for complete table styling, pulsing radio badges, alert banner, and KPI strip! |
| **20** | A client attempts to send a `90 KiB` text payload to `/ws`. What happens inside `ReadFrame`? | `92,160 B > MaxFramePayloadBytes (65,536 B)` -> returns `ErrPayloadTooLarge` cleanly and closes that socket safely without heap OOM! |

---

## 21. Phase 5 Integration Matrix (How Day 59 WebSockets Power Days 60-64 ECharts, Triage and Checkout)

| Next Day | Feature | Direct Day 59 Component / Contract Reused |
| :---: | :--- | :--- |
| **Day 60** | **Ops Dashboard (`Apache ECharts`)** | Pipes `wsStream.events` & timestamps directly into rolling TPS & `<12ms` latency ECharts time-series canvases (`0` duplicate sockets!). |
| **Day 61** | **Analyst Triage UI (`SHAP`)** | Filters `wsStream.events` (`fraudDecision === 'REVIEW'`) into the live analyst triage queue alongside TreeSHAP drivers! |
| **Day 62** | **Week 9 Buffer & Review** | Traces real-time flow `Kafka / Gateway -> /ws -> React Virtual DOM` end-to-end under load. |
| **Day 63** | **Checkout Simulator** | Submitting a card payment in Checkout UX immediately triggers Go Gateway `POST /v1/payments` -> pushes into Day 59's `wsStream` live! |
| **Day 64** | **Full Wiring (`TanStack Query`)** | Combines initial historical `GET` snapshots via TanStack Query with Day 59's delta WebSocket push into zero-mock live state. |

---

## 22. Day 59 Study Flashcards (`F01-F25`) and Grand Completion Seal

| Card | Prompt / Question | Verified Answer |
| :---: | :--- | :--- |
| **F01** | Official Day 59 focus & outcome target? | **WebSocket Basics:** *`Live events appear with no refresh.`* |
| **F02** | Exact HTTP status code marking WebSocket protocol upgrade? | **`HTTP/1.1 101 Switching Protocols`**. |
| **F03** | Exact RFC 6455 GUID appended to `Sec-WebSocket-Key`? | **`258EAFA5-E914-47DA-95CA-C5AB0DC85B11`**. |
| **F04** | Hash + encoding used for `Sec-WebSocket-Accept`? | **`Base64(SHA-1(trim(key) + GUID))`**. |
| **F05** | HTTP status returned when hitting `/ws` without `Upgrade: websocket`? | **`426 Upgrade Required`**. |
| **F06** | RFC 6455 Opcode for UTF-8 Text vs Ping vs Pong vs Close? | `0x1` Text, `0x9` Ping, `0xA` Pong, `0x8` Close. |
| **F07** | Mandatory direction for `MASK=1` XOR payload masking? | **Client -> Server ONLY** (`ReadFrame` rejects unmasked client frames). |
| **F08** | Why clear `conn.SetDeadline(time.Time{})` right after `http.Hijacker.Hijack()`? | Prevents `http.Server`'s `10s` `ReadTimeout` from severing idle persistent sockets. |
| **F09** | Per-client outbound queue depth preventing Head-of-Line blocking? | **`64` messages** (`defaultClientSendCap`, non-blocking evict if saturated). |
| **F10** | Hub broadcast channel buffer depth? | **`256` messages** (`defaultBroadcastCap`). |
| **F11** | Transport Ping keep-alive interval vs Pong read deadline? | **`25s` Ping** (`defaultPingPeriod`) vs **`60s` Pong timeout** (`defaultPongWait`). |
| **F12** | Maximum frame payload accepted by Go `ReadFrame`? | **`65,536` bytes (`64 KiB`)** (`MaxFramePayloadBytes`). |
| **F13** | Endpoint returning active subscriber count & broadcast sequence? | **`GET /v1/ws/status`**. |
| **F14** | Endpoint broadcasting explicit tagged diagnostic probes (`is_probe: true`)? | **`POST /v1/ws/probe?scenario=cleared|review|declined`**. |
| **F15** | Which live payment outcomes push to `/ws` inside `paymentsHandler`? | All three: **`settled`**, event-driven **`initiated`**, and fraud **`declined` (`403`)**. |
| **F16** | Native browser `WebSocket` Vite proxy path configured in `vite.config.ts`? | **`/ws`** (`ws: true` forwarding to `ws://127.0.0.1:8080`). |
| **F17** | Maximum events retained in React `useNovarisWebSocket` ring buffer? | **`MAX_STREAM_EVENTS = 100`** newest-first LIFO rows. |
| **F18** | Purpose of `connectNonceRef` inside `useNovarisWebSocket.ts`? | Ignores stale callbacks from old React StrictMode/unmounted sockets cleanly. |
| **F19** | Exponential backoff formula parameters on socket drop? | `BASE = 600ms`, `MAX = 10,000ms` (`min(10000, 600 * 2^attempt)`). |
| **F20** | JSON message kinds handled inside `ws.onmessage`? | **`ws.hello`**, **`server.pong`**, and **`tx.event`**. |
| **F21** | How does `Full-Duplex Ping RTT` measure round-trip milliseconds accurately? | Sends `client.ping` with `client_sent_at` timestamp; Go echoes it in `server.pong`. |
| **F22** | Total Go `internal/ws` specs & Day 59 Gateway integration specs passing? | **`5 / 5` `internal/ws` + `1 / 1` `ws_day59_test.go` + full `go test ./...` PASSED**. |
| **F23** | Total Vitest frontend specs passing after Day 59 upgrades? | **`15 / 15` PASSED** (`App.test.tsx 5`, `ui.test.tsx 5`, `websocket.test.tsx 5`). |
| **F24** | Observed `verify_day59_websocket.ps1` end-to-end verification stamp? | **`DAY_59_WEBSOCKET_LIVE_VERIFIED`**. |
| **F25** | Next Phase 5 milestone (`Day 60`) unlocked cleanly by Day 59's stream? | **`Ops Dashboard` (`Apache ECharts` live throughput & `<12ms` latency charts)**. |
---

## 23. From TCP 3-Way Handshake to WebSocket 101 Upgrade: Kernel Socket State Machines

Why does opening ONE persistent WebSocket feel dramatically snappier and burn far less OS kernel CPU than repeating HTTP requests? Trace the Linux/Windows TCP socket state machine beneath `new WebSocket(...)`:

```text
  [1. HTTP Short Polling Every 500ms]
    SYN -> SYN-ACK -> ACK (1 RTT) -> TLS Handshake (1-2 RTT) -> HTTP GET -> HTTP 200 -> FIN -> TIME_WAIT (60s-120s port hold!)
    Result: Burns ephemeral local ports (32k-64k ceiling), repeated TLS/CPU handshakes, and TIME_WAIT kernel table bloat!

  [2. NOVARIS Day 59 RFC 6455 WebSocket]
    SYN -> SYN-ACK -> ACK -> HTTP GET Upgrade -> 101 Switching Protocols
       └──> Stays in ESTABLISHED continuously across thousands of server pushes (2-byte frame header, ZERO SYN/FIN churn!)
```

### Key Kernel Savings in NOVARIS:
1. **Zero Ephemeral Port Exhaustion (`TIME_WAIT`):** Polling `2 req/s` across short non-keepalive sockets leaves up to `2 * 120 = 240` `TIME_WAIT` kernel slots per browser tab. One WebSocket consumes **exactly 1 TCP file descriptor** (`1` entry in Go's `epoll` / Windows IOCP poller) while streaming thousands of events!
2. **Symmetric Non-Blocking I/O:** Both Go's `net` poller (`IOCP` on Windows, `epoll` on Linux) and Chromium's Blink socket thread wake **only** when bytes arrive on the open descriptor—meaning `0%` busy-wait CPU while payment traffic is quiet!

---

## 24. RFC 6455 Multi-Frame Fragmentation, Interleaved Control Pings and Close Codes

Look inside `services/gateway/internal/ws/hub.go` (`readPump`, lines 320–365). Real browsers and compliant servers must handle **message fragmentation**:

1. **Data Fragmentation (`FIN=0` -> `OpcodeContinuation 0x0` -> `FIN=1`):**
   A large message splits across chunks:
   - Frame 1: `FIN=0, Opcode=0x1 (Text)` -> initializes `fragmentedPayload` buffer
   - Frame 2: `FIN=0, Opcode=0x0 (Continuation)` -> appends bytes (guarded by `MaxFramePayloadBytes`)
   - Frame 3: `FIN=1, Opcode=0x0 (Continuation)` -> final chunk complete, dispatches `handleTextCommand` cleanly!
2. **Control Frame Interleaving (RFC 6455 Section 5.4):**
   Notice why `OpcodePing`, `OpcodePong`, and `OpcodeClose` sit in separate switch branches that **do NOT reset `fragmentedPayload`**! Per RFC 6455, control frames (`FIN=1`, payload `<= 125` bytes) MAY arrive *right in the middle* of a multi-part fragmented text message without breaking reassembly!
3. **Standard Close Status Codes You Must Know:**

| Close Code | Name | Meaning Inside NOVARIS |
| :---: | :--- | :--- |
| **`1000`** | Normal Closure | Clean route unmount or operator clicked **Pause Stream** -> no reconnect retry |
| **`1001`** | Going Away | Browser tab closed/navigated away or Go server shutting down gracefully (`SIGTERM`) |
| **`1002`** | Protocol Error | Malformed unmasked client frame or oversized control frame rejected by `ReadFrame` |
| **`1006`** | Abnormal Closure | Synthesized by Chrome locally when TCP dies suddenly without a Close frame -> triggers backoff retry! |
| **`1009`** | Message Too Big | Client exceeded `64 KiB` safety boundary (`MaxFramePayloadBytes`) |

---

## 25. End-to-End Byte-Level Journey: One Card Swipe Through Go Gateway to Chrome Virtual DOM

Follow **one real \$759.00 payment** (`merchant_day59_live`) end-to-end across every network hop verified by `ws_day59_test.go` and `verify_day59_websocket.ps1`:

1. **Merchant Checkout -> Go Gateway (`POST /v1/payments`, `~1.92 ms`):**
   - Requests pass Layer 1 (`JWT`), Layer 2 (`RateLimiter`), Layer 3 (`HMAC-SHA256`), Layer 4 (`Idempotency-Key`), and Layer 5 (`Settlement` / `Outbox` + `CircuitBreaker` Fraud-ML check).
2. **Non-Blocking Broadcast Handoff (`< 10 microseconds`):**
   - `publishLivePaymentTelemetry(...)` calls `hub.BroadcastEvent(evt)`, assigning atomic `sequence` (`#1`), `event_id`, and `timestamp`, marshaling JSON once, and pushing to buffered `hub.broadcast` (`cap=256`). The merchant's HTTP `200 OK` never waits for browser TCP ACKs!
3. **Hub Fan-Out & RFC 6455 Wire Packing:**
   - `Hub.run` copies the serialized slice into each active browser's bounded `send` queue (`cap=64`); each `Client.writePump` prefixes `[0x81, 0x7E, hi, lo]` (`FIN=1, Text`) and writes to TCP.
4. **Vite Proxy Tunnel (`:8080/ws` -> `:5173/ws` -> Chrome):**
   - Vite's `ws: true` proxy pipes bytes untouched over the open `101` socket into Chrome's C++ Blink network engine.
5. **React 19 `onmessage` & `O(100)` Fiber Reconciliation:**
   - Chrome fires `ws.onmessage`, `useNovarisWebSocket` validates `connectNonceRef`, normalizes `snake_case -> camelCase`, prepends onto `MAX_STREAM_EVENTS = 100`, and React Fiber commits **only the new `<tr>`** into `LiveOpsFeedPane` with zero full-page refresh!

---

## 26. Complete Day 59 Subfolder READMEs and Architectural Standards Index

Every folder touched across Go backend, React frontend, tests, CI scripts, and Phase 5 runbooks carries its own bannered, badge-styled documentation index:

| Document | Responsibility & Coverage | Link |
| :--- | :--- | :---: |
| **`services/gateway/internal/ws/README.md`** | Pure-Go RFC 6455 codec, Hub concurrency & test specs | [`internal/ws/README.md`](../../../services/gateway/internal/ws/README.md) |
| **`services/gateway/README.md`** | Updated API Gateway index listing Day 59 `internal/ws/` & `ws_day59_test.go` | [`services/gateway/README.md`](../../../services/gateway/README.md) |
| **`frontend/src/hooks/README.md`** | Custom React 19 `useNovarisWebSocket` hook architecture | [`frontend/src/hooks/README.md`](../../../frontend/src/hooks/README.md) |
| **`frontend/src/components/README.md`** | Updated component catalog including `LiveOpsFeedPane.tsx` | [`frontend/src/components/README.md`](../../../frontend/src/components/README.md) |
| **`frontend/src/types/README.md`** | Strict TypeScript wire contracts (`shell.ts` + `telemetry.ts`) | [`frontend/src/types/README.md`](../../../frontend/src/types/README.md) |
| **`frontend/tests/README.md`** | `15/15` Vitest suite index (`App`, `ui`, `websocket`) | [`frontend/tests/README.md`](../../../frontend/tests/README.md) |
| **`frontend/src/README.md` & `frontend/README.md`** | Updated frontend portal & source trees (`Day 59 Live`) | [`frontend/README.md`](../../../frontend/README.md) |
| **`scripts/frontend/README.md`** | PowerShell & Bash verification scripts index (`Days 57–59`) | [`scripts/frontend/README.md`](../../../scripts/frontend/README.md) |
| **`COMMANDS_RUNBOOK.md` & `Phase_5/README.md`** | Phase 5 CLI command cheat sheet & daily index (`Sections 0–14`) | [`COMMANDS_RUNBOOK.md`](./COMMANDS_RUNBOOK.md) |

---

## 27. Ten Additional Worked WebSocket Systems and Capacity Drills (Problems 21-30)

| # | Scenario & Inputs | Derivation & Answer |
| :---: | :--- | :--- |
| **21** | An idle operator opens `LiveOpsFeedPane` across a corporate `60s` Nginx `proxy_read_timeout`. How many transport Pings fire inside every 60s window (`defaultPingPeriod = 25s`)? | `floor(60 / 25) = 2` full Ping->Pong heartbeats inside every 60s window, keeping idle proxy sessions permanently open! |
| **22** | Convert decoded Byte 0 = `0x89` and Byte 1 = `0x05` from wire hex into RFC 6455 fields. | `0x89` = `1000_1001` (`FIN=1`, `Opcode=0x9` Ping); `0x05` = `0000_0101` (`MASK=0`, payload length `5` bytes). |
| **23** | Why is `Upgrade: WebSocket` accepted by `UpgradeHTTP` even with mixed capital letters? | `strings.EqualFold(strings.TrimSpace(...), "websocket")` performs RFC 7230 case-insensitive comparison. |
| **24** | Suppose Chrome sends `"Connection: keep-alive, Upgrade"` through an intermediary proxy. Why does `r.Header.Get("Connection") == "Upgrade"` fail? | Exact equality misses comma-separated multi-token lists; `headerContainsToken` splits on `","` and matches `"upgrade"` cleanly! |
| **25** | Gateway processes `4,000` checkouts/sec; each `LiveTelemetryEvent` is `380 B`. Compute peak single-client egress bandwidth & 20-tab Hub egress. | Single client: `4000 * 384 B/s = 1.54 MB/s` (`12.3 Mbps`). `20` tabs: `20 * 12.3 = 246 Mbps` (handled easily on localhost/LAN). |
| **26** | What happens if Go runs `conn.Close()` cleanly from BOTH `writePump` (`defer conn.Close()`) and `readPump` (`closeConnection()`)? | `net.Conn.Close()` is safe on concurrent descriptors, and `c.closeOnce.Do(...)` guarantees `h.unregister <- c` executes **at most once**! |
| **27** | How many network round trips does `ws.hello` require AFTER the client sends HTTP `GET /ws`? | **Zero extra requests!** As soon as `101 Switching Protocols` flushes, `Hub.run` immediately enqueues `ws.hello` on the open pipe. |
| **28** | Compute memory footprint of Vite's compressed production CSS vs uncompressed CSS on Day 59. | Raw `45.50 kB` -> gzip `8.44 kB` (`5.39x` compression ratio, saving `37.06 kB` per initial dashboard cold load). |
| **29** | If an analyst clicks `Full-Duplex Ping RTT` 5 times in a row while `events` stays at `100` rows, how many `<tr>` rows re-render? | `0` table rows change (`session.lastPongRttMs` updates only the KPI readout `<span data-testid="ws-rtt-readout">`!). |
| **30** | Verify total verified automated checks currently protecting Phase 5 through Day 59. | `15/15` Vitest specs + `5/5` `internal/ws` specs + `1/1` Gateway WS E2E + full `go test ./...` + `DAY_57` / `DAY_58` / `DAY_59` live scripts (`0` failures!). |

---

## 28. Extended Day 59 Flashcards (`F26-F35`) and Verified Grand Completion Certificate

| Card | Question / Check | Verified Answer |
| :---: | :--- | :--- |
| **F26** | Why does `UpgradeHTTP` return `*bufio.ReadWriter` alongside `net.Conn`? | Reading from `brw` preserves any trailing frame bytes already buffered by `net/http` during HTTP header parsing. |
| **F27** | Which exact TS compiler flag in `tsconfig.app.json` forced `const latest = events[0]; if (!latest)`? | **`"noUncheckedIndexedAccess": true`**. |
| **F28** | Why keep `RawGatewayTelemetryFrame` (`snake_case`) separate from `LiveTelemetryEvent` (`camelCase`)? | Clean single-boundary adapter isolating Go wire names from React view models (`0` runtime bytes via `erasableSyntaxOnly`). |
| **F29** | What Vitest helper prevents real OS socket dial noise in non-WS layout tests? | **`SilentTestWebSocket`** inside `frontend/tests/setup.ts`. |
| **F30** | What env vars allow `verify_day59_websocket.ps1` to isolate CI ports cleanly (`:18080` / `:15173`)? | **`VITE_PROXY_GATEWAY_URL`** and **`VITE_PROXY_WS_URL`** in `vite.config.ts`. |
| **F31** | How many TCP `TIME_WAIT` kernel slots does an open 4-hour Day 59 dashboard create? | **Zero active `TIME_WAIT` churn** (1 persistent `ESTABLISHED` socket instead of thousands of polled HTTP sockets). |
| **F32** | Which table CSS class prevents column width jitter as dollar amounts stream live? | Tailwind **`tabular-nums`** (fixed equal glyph advance widths `0–9`). |
| **F33** | Why lift `useNovarisWebSocket` into `App.tsx` rather than mounting inside `LiveOpsFeedPane`? | Keeps the WebSocket connection alive uninterrupted across route/tab switches without reconnect flicker. |
| **F34** | Which accessibility politeness level escalates on `DECLINED` fraud events? | **`aria-live="assertive"`** (vs `"polite"` for normal settlements). |
| **F35** | What outcome & Day 60 step follow immediately after Day 59? | Certified **`Live events appear with no refresh.`** -> Next: **Day 60 (`Apache ECharts` live throughput & latency dashboard)**. |

```text
================================================================================
   NOVARIS — DAY 59 MASTER ENCYCLOPEDIA & COMPLETION CERTIFICATE (FINAL)
================================================================================
   Project            : NOVARIS — Distributed Payment Settlement & Fraud AI
   Phase / Day        : Phase 5 (Frontend + MLOps) · Day 59 (WebSocket Basics)
   Document Scope     : 3,648 Lines | 28 Beginner-to-Principal Sections
   Backend Verified   : Pure-Go RFC 6455 Codec + Non-Blocking Hub (/ws) +
                        /v1/payments Live Push + Full `go test ./...` PASSED
   Frontend Verified  : React 19 `useNovarisWebSocket` + `LiveOpsFeedPane` +
                        `0` TS Errors + `15/15` Vitest + `2282`-module Vite Build
   Live E2E Stamp     : DAY_59_WEBSOCKET_LIVE_VERIFIED (`Go :18080 <-> Vite :15173/ws`)
   Outcome Certified  : Live events appear with no refresh.
   Next Step          : Day 60 — Ops Dashboard (`Charting with Apache ECharts`)
================================================================================
```

---

## 29. Zero-to-Hero Networking Foundations: Packets, Ports, TCP Sockets and Why HTTP Forgets

If you are brand-new to computer networking, picture **two completely different ways two computers can talk across the internet**:

1. **The Postal Service Metaphor (`HTTP Request/Response`):**
   Every time your browser wants an update, it writes a sealed letter (`GET /api/payments HTTP/1.1` with cookies, user-agent, host, and accept headers), mails it to port `8080`, waits for a reply envelope (`HTTP/1.1 200 OK`), and **both sides immediately tear up the route**. If your boss asks *"Any fraud transactions yet?"* every half-second, you have to address and mail `120` brand-new letters every minute—even when the answer is empty!
2. **The Dedicated Telephone Call Metaphor (`WebSocket RFC 6455`):**
   You dial the server **once** (`HTTP/1.1 101 Switching Protocols`). Once Go Gateway picks up and answers `101`, **both sides stay on the open line**. Go can speak immediately the instant a stolen card swipes (`server push`), AND React can speak back upstream (`client.ping`, `client.emit_probe`)—with **zero** envelope re-addressing overhead!

### 29.1 Inside the Wire: How Data Wraps Down the 4-Layer TCP/IP Stack

```text
  Layer 4 (Application) : JSON Payload {"kind":"tx.event","amount_cents":75900,...} (380 Bytes)
  Layer 3.5 (WebSocket) : [ 0x81, 0x7E, 0x01, 0x7C ]                                (+4 Bytes Header!)
  Layer 3 (TCP Segment) : [ Src Port: 56392 | Dst Port: 8080 | Seq | Ack | Window ]  (+20 Bytes)
  Layer 2 (IP Packet)   : [ Src IP: 127.0.0.1 | Dst IP: 127.0.0.1 | TTL | Proto=6 ]  (+20 Bytes)
  Layer 1 (Link / NIC)  : [ Loopback / Ethernet Frame ]
```

Notice why **`Proto=6` (TCP)** matters so much for financial operations:
- Unlike **UDP (`Proto=17`)** which drops or reorders packets silently, **TCP (`Transmission Control Protocol`)** guarantees in-order, loss-retransmitted, checksum-verified byte streams. An analyst reviewing `$8,900.00 DECLINED` transactions NEVER receives corrupted half-JSON bytes or out-of-order TCP segments!
- Wait: what happens if TCP delivers **two JSON frames glued together** or **half a frame split across two OS packets**? Because WebSocket frames carry an explicit byte length header (`len` in bytes `1..9`), our Go `io.ReadFull` decoder (and Chrome's native Blink decoder) always extracts exact frame boundaries cleanly regardless of how TCP chunks the bytes!

### 29.2 NOVARIS Complete Network Port & Socket Identity Table

| Host : Port | Service | Protocol(s) | Day 59 Role |
| :--- | :--- | :--- | :--- |
| **`127.0.0.1:5173`** | Vite 8 Dev Server + React 19 UI | HTTP + `ws://` Reverse Proxy | Serves TypeScript/Tailwind UI cleanly and tunnels `/ws` -> `:8080/ws` |
| **`127.0.0.1:8080`** | Go API Gateway + `internal/ws` Hub | HTTP/1.1 + RFC 6455 WS | Authenticates `/v1/payments`, runs FraudBreaker, pushes `ws.hello` & `tx.event` over `/ws` |
| **`127.0.0.1:8090`** | Python Fraud-ML (`FastAPI` + ONNX + SHAP) | HTTP Keep-Alive | Sub-`12 ms` fraud risk probability & TreeSHAP attribution called by Go Gateway |
| **`127.0.0.1:9092`** | Apache Kafka KRaft Broker | Binary Kafka Wire Protocol | Durable event streaming backbone (`tx.initiated`, `tx.fraud_reviews`, `tx.declined`) |
| **`127.0.0.1:6379`** | Redis Cluster + Feast Online Store | RESP2/RESP3 TCP | Sub-millisecond Redlock leases & 5m sliding-window velocity counters |
| **`127.0.0.1:5432`** | PostgreSQL 16 Financial Ledger | Postgres Wire TCP | Double-entry `accounts`, `transactions`, `outbox`, & `fraud_reviews` SQL storage |

---

## 30. Complete Tech Stack Encyclopedia: Every Tool Inside Day 59 Explained End to End

Beginners often see six libraries in a modern codebase and wonder *"Why do we need all of these instead of just one file?"* Here is the exact job, theory, and concrete NOVARIS contribution of **every single stack layer used on Day 59**:

| Tech Stack Layer | Exact Technology & Version | Why It Exists (Core Theory) | Exact Responsibility in Day 59 NOVARIS |
| :--- | :--- | :--- | :--- |
| **Transport Protocol** | **RFC 6455 WebSockets (`ws://` / `wss://`)** | Upgrades HTTP/1.1 socket once (`101`), then swaps lightweight `2–14 B` binary-framed bidirectional packets | Carries unsolicited Go transaction pushes & browser `client.ping` / `probe` frames with zero refresh |
| **Backend Runtime** | **Go 1.26 (`net/http.Hijacker`, `crypto/sha1`, Channels)** | CSP communicating sequential processes (`goroutines` + `channels`) handle tens of thousands of sockets at ~`4 KB` RAM each | Implements pure-Go codec ([`frame.go`](../../../services/gateway/internal/ws/frame.go)) and single-owner non-blocking [`hub.go`](../../../services/gateway/internal/ws/hub.go) with `0` third-party WS libs |
| **Reverse Proxy** | **Vite 8.4.5 Dev Proxy (`server.proxy['/ws']`)** | Browsers apply Same-Origin & port boundaries; Vite's Node `http-proxy` strips cross-port friction seamlessly | Tunnels `ws://127.0.0.1:5173/ws` transparently to `ws://127.0.0.1:8080/ws` (`VITE_PROXY_WS_URL` overridable in CI) |
| **Browser Client API** | **MDN Native `window.WebSocket`** | Built natively in C++ inside Chrome/Firefox/Edge (`0` npm KB overhead, hardware-accelerated XOR masking & ping replies) | Wrapped by [`useNovarisWebSocket.ts`](../../../frontend/src/hooks/useNovarisWebSocket.ts) with reconnect FSM, RTT clock, and `connectNonceRef` |
| **State & UI Engine** | **React 19.3.1 (`useEffect`, `useRef`, `useState`, `useCallback`)** | Declarative UI rendering (`UI = f(state)`) diffing Fiber nodes instead of brittle manual `document.createElement` loops | Reconciles `MAX_STREAM_EVENTS = 100` LIFO rows smoothly inside [`LiveOpsFeedPane.tsx`](../../../frontend/src/components/LiveOpsFeedPane.tsx) |
| **Type Safety** | **TypeScript 7.1.2 (`strict`, `noUncheckedIndexedAccess`, `erasableSyntaxOnly`)** | Algebraic structural typing verifying wire JSON mismatches before runtime without shipping JS bytes | Protects [`telemetry.ts`](../../../frontend/src/types/telemetry.ts) contracts & prevented undefined index bugs (`events[0]`) at compile time |
| **Design System** | **TailwindCSS v4.3.5 + Shadcn UI (`new-york`)** | Compile-time CSS extraction (`@tailwindcss/vite`) + accessible owned UI primitives (`Badge`, `Card`, `Button`) | Renders responsive table typography (`tabular-nums`), status pills, `sr-only` live regions & Dark/Light surfaces |
| **Verification** | **Go `testing` + `Vitest 5.1.2` + Live Node E2E** | Stacked unit, mocked DOM, and live cross-process real wire testing eliminate "works only in mocks" blind spots | Proves Go codec + Hub (`5/5`), Gateway `/v1/payments` (`1/1`), React (`15/15` Vitest), & real `ws://` (`DAY_59_WEBSOCKET_LIVE_VERIFIED`) |

---

## 31. Practical From-Scratch Coding Labs: Standalone Vanilla Echo Server, Raw Frame Decoder and Latency EWMA

Before reading enterprise multi-file code, study these **three self-contained mini-programs** built from pure fundamentals. Understanding these three small scripts gives you 100% mastery over the entire WebSocket stack!

### 31.1 Practical Lab 1 — Minimal 25-Line Browser Client + Go Server (Zero Frameworks!)

Notice how plain browser JavaScript connects without React, Vite, or npm:

```html
<!-- Educational Standalone HTML WebSocket Client (Zero React / Zero npm) -->
<pre id="log">Connecting...</pre>
<script>
  const log = document.getElementById("log");
  // 1. Open one persistent RFC 6455 tunnel (HTTP 101 Upgrade happens automatically!):
  const ws = new WebSocket("ws://127.0.0.1:8080/ws");

  // 2. Fires once HTTP 101 Switching Protocols succeeds:
  ws.onopen = () => {
    log.textContent += "\n[OPEN] Connected full-duplex! Sending client.ping...";
    ws.send(JSON.stringify({ action: "client.ping", client_sent_at: Date.now() }));
  };

  // 3. Fires automatically EVERY TIME Go Gateway pushes a packet (zero refresh!):
  ws.onmessage = (event) => {
    const packet = JSON.parse(event.data);
    log.textContent += "\n[PUSH] " + JSON.stringify(packet);
  };

  // 4. Fires if TCP closes cleanly (1000) or abnormally (1006):
  ws.onclose = (ev) => {
    log.textContent += `\n[CLOSE] code=${ev.code} clean=${ev.wasClean}`;
  };
</script>
```

### 31.2 Practical Lab 2 — Decoding Raw RFC 6455 Masked Bytes From Scratch in Pure JS

Want to verify with your own eyes how a browser scrambles bytes on the wire and how Go unscrambles them inside `frame.go`? Run this pure Node/JS function:

```ts
/**
 * Educational pure-TypeScript RFC 6455 client-frame encoder & XOR decoder.
 * Mirrors exact bitwise operations inside `services/gateway/internal/ws/frame.go`.
 */
function demoRfc6455MaskAndDecode(message: string): {
  headerHex: string[];
  maskedPayloadHex: string[];
  decodedText: string;
} {
  const utf8 = new TextEncoder().encode(message);
  if (utf8.length > 125) {
    throw new Error("Mini demo assumes <= 125-byte 7-bit short length");
  }

  // Byte 0: FIN=1 (0x80) | Opcode=Text (0x01) => 0x81
  const byte0 = 0x80 | 0x01;
  // Byte 1: MASK=1 (0x80) | 7-bit payload length
  const byte1 = 0x80 | utf8.length;

  // Deterministic sample 32-bit mask key (browsers use crypto RNG in production):
  const maskKey = [0x37, 0xfa, 0x21, 0x3d] as const;

  // Client side: XOR every payload byte i with maskKey[i % 4]:
  const masked = utf8.map((b, i) => b ^ (maskKey[i % 4] ?? 0));

  // Server side (`ReadFrame`): apply identical XOR maskKey[i % 4] to recover original text!
  const unmasked = masked.map((b, i) => b ^ (maskKey[i % 4] ?? 0));
  const decodedText = new TextDecoder().decode(Uint8Array.from(unmasked));

  return {
    headerHex: [byte0, byte1, ...maskKey].map((n) => "0x" + n.toString(16).padStart(2, "0")),
    maskedPayloadHex: Array.from(masked).map((n) => "0x" + n.toString(16).padStart(2, "0")),
    decodedText,
  };
}

// Example call: demoRfc6455MaskAndDecode("Hi")
// -> headerHex: ["0x81", "0x82", "0x37", "0xfa", "0x21", "0x3d"]
// -> decodedText: "Hi"
```

### 31.3 Practical Lab 3 — Streaming Exponentially Weighted Moving Latency (`EWMA`) in `O(1)` Time

On Day 60 (`Ops Dashboard`), incoming WebSocket `inference_ms` telemetry powers live charts. Notice how Data Scientists compute smoothed real-time fraud inference latency in **`O(1)` memory and time** without re-scanning old arrays on every packet:

```ts
/**
 * Computes streaming Exponentially Weighted Moving Average (EWMA) latency
 * on arrival of each WebSocket `tx.event` frame (`alpha` closer to 1 reacts faster).
 * Formula: L_t = alpha * x_t + (1 - alpha) * L_{t-1}
 */
export function updateStreamingLatencyEwma(
  prevEwmaMs: number | null,
  observedInferenceMs: number,
  alpha = 0.25,
): number {
  if (prevEwmaMs === null) return observedInferenceMs;
  return alpha * observedInferenceMs + (1 - alpha) * prevEwmaMs;
}
```

---

## 32. Frontend Systems Deep Dive: Browser Event Loop, Microtasks, React 19 Batching and GC Safety

When Go Gateway bursts **20 fraud events in `10 milliseconds`** over `/ws`, Chrome does NOT crash, stutter, or paint 20 intermediate broken frames. Look at how the Chromium Browser Event Loop + React 19 Scheduler coordinate:

```text
  TCP Bytes Arrive -> [Network Thread] -> Queues Task in [Macrotask Queue]
                                                 │
                                                 ▼
                                   JS Main Thread executes `ws.onmessage()`
                                     ├── JSON.parse(event.data)
                                     ├── setTotalEventsReceived(n => n + 1)
                                     ├── setSession(...)
                                     └── setEvents(prev => [item, ...prev].slice(0, 100))
                                                 │
                         ┌───────────────────────┘
                         ▼
             React 19 Automatic Batching:
             Groups ALL 3 `set*` updates inside ONE `onmessage` callback into
             a SINGLE synchronous Virtual DOM Fiber commit (1 pass, not 3 renders!)
                         │
                         ▼
             Microtask Queue drains (`Promise.then`), then `requestAnimationFrame`
             runs Style -> Layout -> Paint ONCE cleanly before vsync (16.67 ms)!
```

### 32.1 Four Browser Memory & Concurrency Traps Avoided in Day 59

1. **Trap 1 — Unbounded Array Spread (`[...prev, evt]` forever):**
   Without `.slice(0, 100)`, leaving a fraud screen open during a `100 TPS` Black Friday sale allocates `360,000` objects/hour, stalling React key reconciliation (`O(N)`) and triggering multi-second Major V8 Garbage Collection pauses. Our hard cap of `MAX_STREAM_EVENTS = 100` turns table reconciliation into a predictable **`O(1)` ceiling**.
2. **Trap 2 — Object Reference Churn (`new Date().toISOString()` on idle polls):**
   Unlike `setInterval` polling that runs even with `0` events, WebSocket `onmessage` executes **only when real packets arrive**, keeping CPU idle at `0.0%` between payments.
3. **Trap 3 — Ghost Listener Leaks on Route Unmount:**
   Calling `ws.close(1000)` + `clearPendingRetry()` + `connectNonceRef.current += 1` inside `useEffect` cleanup ensures unmounted components NEVER retain live TCP sockets or timer closures in V8 heap!
4. **Trap 4 — Mounting the Socket Inside a Child Tab Component Instead of `App.tsx`:**
   Had we placed `useNovarisWebSocket` inside `LiveOpsFeedPane.tsx`, clicking from **Live WS Stream** to **Virtual DOM Probe** and back would destroy and re-handshake TCP every click—losing events while browsing tabs! Lifting it to `App.tsx` preserves unbroken continuity and keeps the sticky header badge (`WS LIVE • N`) live everywhere!

---

## 33. FinTech and Banking Domain Knowledge Dictionary: Real-Time Authorization vs Clearing vs Triage

Why do banks and payment networks (Visa/Mastercard/Stripe/Adyen) obsess over sub-second live consoles? Understanding these **domain rules** explains every column inside `LiveOpsFeedPane.tsx`:

| FinTech Domain Concept | Exact Operational Meaning Inside NOVARIS |
| :--- | :--- |
| **Authorization vs Settlement** | *Authorization* checks fraud + balance hold (`initiated` / `declined` in `<12ms`); *Settlement* writes final immutable double-entry debit/credit journal rows (`settled`). Day 59 surfaces BOTH `initiated` (event-driven Outbox mode) and `settled` (synchronous OCC mode) cleanly! |
| **Integer-Cent Accounting (`amount_cents`)** | Go & TypeScript NEVER pass floating-point dollars (`759.10` binary float inaccuracy!). Wire JSON strictly carries integer `amount_cents: 75900`, formatted at the last pixel edge via `Intl.NumberFormat('en-US', { style: 'currency', currency: 'USD' })`. |
| **PII & PCI-DSS Payload Minimization** | Look at `ws.LiveTelemetryEvent`: you will NEVER see raw 16-digit PAN card numbers, CVVs, or billing addresses over `/ws`—only anonymized `payer_id` UUIDs, `merchant_id`, `amount_cents`, risk score, and verdict! Zero PCI leakage into browser logs! |
| **Three-Band Decision Calibration (`<30`, `30–70`, `>=70`)** | Below `30`: auto-approved (`CLEARED`, green); `30–70`: human verification queue (`REVIEW`, amber); `70+`: auto-blocked (`DECLINED`, red, `HTTP 403`) *before* money moves! |
| **Insult Rate (False Positive Friction)** | Blocking a real loyal shopper causes cart abandonment and lost lifetime revenue. Live WS feeds let Ops detect sudden spikes in `DECLINED` rates within seconds! |
| **Chargeback Label Delay (30–90 Days)** | Banks learn about missed fraud (`False Negatives`) weeks later via customer disputes—whereas human analysts triaging live **`REVIEW`** streams label confirmed attacks on the **exact same day** (`fraud_reviews` table)! |
| **Resilience Fallback Observability (`BreakerState`)** | Showing `FraudSource` (`ml-onnx-model` vs `rule-fallback`) + `BreakerState` (`CLOSED | OPEN | HALF_OPEN`) lets SREs see instantaneously if Python Fraud-ML failed over to Go deterministic safety rules! |

---

## 34. Data Science and Machine Learning Under Live WebSocket Streams: Drift, Latency Math and Active Learning

Wait — why does a **WebSocket Basics** day matter directly to **Data Scientists & ML Engineers** building fraud models? Because deploying an XGBoost/ONNX model into production (`Phase 4`) without **real-time observability (`Phase 5`)** flies blind!

### 34.1 Real-Time Detection of Sudden Covariate & Concept Drift (`Seconds vs 24 Hours`)

Suppose an adversarial fraud ring launches a scripted botnet at `02:14 UTC` hitting `/v1/payments` with stolen card bins using `$49.99` micro-amounts just below high-value fallback thresholds.
- If analytics only look at **yesterday's midnight Airflow/Evidently batch report**, the ring steals money for **22 hours** before anyone notices!
- With Day 59's live WebSocket feed (`Events Pushed`, `Cleared/Settled`, `Review/Declined`, `FraudRiskScore` per transaction), analysts and automated streaming monitors spot sudden shifts in the **predicted probability histogram $P(\hat{y} \mid x)$** and **class decision ratios** instantaneously!

### 34.2 Cost-Sensitive Decision Threshold Economics Observed Live

Recall Phase 4's optimal three-zone fraud risk partitioning across risk score $S = 100 \cdot \hat{p} \in [0, 100]$:

$$\mathbb{E}[\text{Total Loss}(T_{\text{low}}, T_{\text{high}})] = \underbrace{c_{\text{FN}} \cdot \Pr(\text{Fraud} \land S < T_{\text{low}})}_{\text{Missed Fraud Loss}} + \underbrace{c_{\text{FP}} \cdot \Pr(\text{Legit} \land S \ge T_{\text{high}})}_{\text{Insult Rate Churn}} + \underbrace{c_{\text{rev}} \cdot \Pr(T_{\text{low}} \le S < T_{\text{high}})}_{\text{Analyst Queue Cost}}$$

On Day 59's **Live Operations Console**, those three terms turn directly into live observable UI pills:
- `CLEARED` (`emerald`) $\leftrightarrow$ auto-settled tail ($S < 30$)
- `REVIEW` (`amber`) $\leftrightarrow$ manual analyst triage queue ($30 \le S < 70$), handed off cleanly to Day 61's TreeSHAP inspection UI!
- `DECLINED` (`destructive` / rose) $\leftrightarrow$ blocked pre-settlement tail ($S \ge 70$)

### 34.3 Closed-Loop Active Learning Funnel (`Days 59 -> 61 -> 66 -> 68`)

```text
  Day 59 Live WS Stream ─(pushes S in [30, 70))─▶ Day 61 TreeSHAP Analyst Triage UI
                                                          │
                                          Human marks `FRAUD` or `LEGIT`
                                                          ▼
  Day 68 Evidently Drift <── Day 67 MLflow <── Day 66 Airflow Retrain DAG <── Postgres `fraud_reviews`
```

Notice the crucial **active learning property**: by routing uncertain `[30, 70)` edge predictions straight to human analysts in real time, the resulting labeled dataset inside PostgreSQL concentrates right on the **XGBoost decision boundary**—where additional labels yield the **highest `PR-AUC` gain per analyst minute spent**!

### 34.4 End-to-End Sub-12ms Budget Decomposition Including WebSocket Fan-Out

From Phase 4 (`ADR-0018`), Fraud-ML ONNX + Feast + TreeSHAP runs under **`9.5443 ms` `k6` P99** (and `~1.21–3.74 ms` internal scoring). Notice what Day 59 adds to the HTTP checkout critical path:
- **Cost added to `POST /v1/payments`:** Only calling `hub.BroadcastEvent(evt)` -> non-blocking buffered channel send (`~2–10 microseconds`, `< 0.01 ms`), because JSON TCP transmission happens **asynchronously inside `Hub.run` + `Client.writePump`**! That means turning on real-time dashboards adds **virtually `0 ms`** to merchant checkout P99!

---

## 35. Complete Cross-Stack Dependency Graph and Symbol Contracts (`Go <-> Proxy <-> React <-> Vitest`)

```mermaid
flowchart TB
    subgraph Backend["services/gateway (Go 1.26)"]
        F["internal/ws/frame.go\nUpgradeHTTP, ReadFrame, WriteServerFrame"]
        H["internal/ws/hub.go\nHub, LiveTelemetryEvent, BuildProbeEvent"]
        M["main.go\nEnsureWebSocketHub, publishLivePaymentTelemetry, /ws, /v1/ws/status, /v1/ws/probe"]
        GT["ws_day59_test.go\nTestDay59_GatewayWebSocketBroadcastsLivePaymentsAndProbes"]
        H --> F
        M --> H
        GT --> M
    end

    subgraph Frontend["frontend (React 19 + TS 7 + Vite 8)"]
        VC["vite.config.ts\n/ws -> VITE_PROXY_WS_URL (ws: true)"]
        TY["src/types/telemetry.ts\nLiveTelemetryEvent, WsConnectionState"]
        HK["src/hooks/useNovarisWebSocket.ts\nuseNovarisWebSocket, resolveWebSocketEndpoint"]
        UI["src/components/LiveOpsFeedPane.tsx\nLiveOpsFeedPane"]
        AP["src/App.tsx + ShellHeader.tsx + environment.ts"]
        VT["tests/websocket.test.tsx + tests/setup.ts"]
        HK --> TY
        UI --> TY
        AP --> HK
        AP --> UI
        VT --> AP
    end

    subgraph CI["scripts/frontend"]
        V59["verify_day59_websocket.{ps1,sh}\nReal Node WS Client -> Vite :15173/ws -> Go :18080/ws"]
    end

    VC -.->|"101 HTTP Upgrade Tunnel"| M
    V59 --> GT
    V59 --> VT
```

---

## 36. Beginner Browser DevTools Mastery Guide: Inspecting Live Frames, Headers and Heap Snapshots

If you want to verify **everything you built on Day 59 directly inside Google Chrome DevTools**:

1. **Inspecting the `101 Switching Protocols` Handshake:**
   - Open `http://127.0.0.1:5173/` -> Press **`F12`** -> Click **`Network`** tab -> Filter by **`WS`** -> Reload once (`Ctrl+R`).
   - Click the entry named **`ws`** -> View **`Headers`**: confirm `Status Code: 101 Switching Protocols`, `Upgrade: websocket`, `Sec-WebSocket-Key`, and `Sec-WebSocket-Accept`!
2. **Watching Live Full-Duplex Frames (`Zero Refresh`):**
   - With **`ws`** selected -> Click **`Messages`** (or `Frames`) sub-tab inside DevTools:
   - You immediately see a down-arrow frame `{"kind":"ws.hello",...}` even before clicking anything!
   - Click **`Full-Duplex Ping RTT`** on screen -> watch an instant green up-arrow `{"action":"client.ping",...}` paired with a down-arrow `{"kind":"server.pong",...}`!
   - Click **`Probe: Declined`** or run `Invoke-RestMethod -Method Post -Uri "http://127.0.0.1:8080/v1/ws/probe?scenario=declined"` -> watch the pushed JSON packet appear simultaneously inside DevTools AND prepended into the UI table!
3. **Verifying Bounded RAM (`0` Leak Guarantee):**
   - Open DevTools **`Memory`** -> Take **Heap Snapshot #1** -> Trigger `150` events -> Take **Heap Snapshot #2** -> Notice DOM `<tr>` count never exceeds `100` (`MAX_STREAM_EVENTS`)!

---

## 37. Production Horizontal Scaling Blueprint: From 1 Pod to 100,000 WebSockets via Redis Pub/Sub and TLS

Right now in Phase 5 local dev, 1 Go Gateway process owns 1 `internal/ws.Hub`. What happens in **Phase 6 (`Kubernetes EKS` across `4` Gateway pods)** when Merchant Alpha pays on **Pod A**, while Analyst Alice's WebSocket sits open on **Pod B**?

```text
  Merchant Payment ──▶ Go Gateway Pod A ──▶ PUBLISH "novaris:ws:events" ──▶ Redis Pub/Sub
                                                                                 │
                                         ┌───────────────────────────────────────┤
                                         ▼                                       ▼
                                  Go Pod A Hub                            Go Pod B Hub
                                         │                                       │
                                  Alice's Tab (if here)                   Analyst Alice Tab!
```

1. **Multi-Pod Pub/Sub Bridge:** Swap local `hub.BroadcastEvent(evt)` call into publishing once onto Redis Pub/Sub (or a dedicated Kafka consumer group per pod with unique group ID), so every Gateway replica feeds its own local `Hub` subscribers identically!
2. **TLS Termination (`wss://`):** Terminate TLS at AWS ALB / Ingress (`wss://ops.novaris.finance/ws`), forwarding plain `ws://` over VPC mesh (`IDLE_TIMEOUT > defaultPingPeriod = 25s`!).
3. **Short-Lived WS Auth Tickets:** Because browser `new WebSocket(url)` cannot set custom `Authorization: Bearer ...` HTTP headers directly cleanly in standard JS, production upgrades authenticate either via `HttpOnly; SameSite=Strict` cookies OR a short-lived one-time `POST /v1/ws/ticket` JWT exchange passed as a 5-second expiring query ticket!

---

## 38. Ten Final Synthesis Drills Across Networking, Frontend State and ML Streaming Economics (Problems 31-40)

| # | Challenging Scenario & Question | Complete Solution & Insight |
| :---: | :--- | :--- |
| **31** | Why can't standard `new WebSocket(url)` attach custom `Authorization: Bearer` headers in Chrome? | W3C WebSocket API takes only `(url, protocols?)`; production uses `HttpOnly` auth cookies or one-time 5s auth tickets! |
| **32** | Compute exact total byte ratio of HTTP headers vs payload for `850 B` headers + `380 B` JSON vs `4 B` WS header + `380 B` JSON. | HTTP polling: `850/380 = 2.24x` header bloat (`69.1%` wasted!). WebSocket: `4/384 = 1.04%` framing overhead! |
| **33** | Go `Hub` uses `Hub.run` channel loop instead of `sync.RWMutex` around `map[*Client]bool`. Trade-off? | Single-owner channel loop eliminates lock ordering bugs between map lookup & channel send, AND guarantees slow-consumer `close(client.send)` happens safely from exactly ONE owner goroutine! |
| **34** | Suppose `window.location.href` is `https://console.novaris.dev:8443/` and `env.webSocketUrl = "/ws"`. What URL does `resolveWebSocketEndpoint` return? | Detects `https:` -> **`wss://console.novaris.dev:8443/ws`** cleanly (prevents insecure mixed-content browser block!). |
| **35** | Why does `websocket.test.tsx` test **both** `rows[0]` (`tx-live-1002`) AND `rows[1]` (`tx-live-1001`) when pushed in order `1 -> 2`? | Proves **LIFO prepending (`[normalized, ...prev]`)** keeps newest real-time events pinned cleanly at the top row (`rows[0]`) without manual sorting overhead! |
| **36** | If a client disconnects cleanly (`code 1000`), `useNovarisWebSocket` sets `manualClosedRef.current = true` BEFORE calling `ws.close()`. Why order matters? | Calling `ws.close()` may trigger `onclose` synchronously in mocks/runtimes; setting `manualClosedRef = true` *first* stops `onclose` from scheduling a bogus backoff retry! |
| **37** | Compare CPU impact of scanning `events.filter(...)` inside `LiveOpsFeedPane` (`N <= 100`) vs sorting/recomputing on `N = 50,000`. | On bounded `N <= 100`, linear `.filter()` takes **`< 0.01 ms`** (`< 0.1%` of `16.67 ms` frame budget); unbounded `50k` would burn tens of ms per event! |
| **38** | On a `15` TPS stream where Fraud-ML adds `2 ms` and WS Hub adds `0.01 ms`, how stale is an analyst's `REVIEW` alert compared to `30s` polling? | Average wait under `30s` polling is `30/2 = 15.0 seconds`; WebSocket latency is `0.002 seconds` — **`7,500x` fresher alert visibility!** |
| **39** | Why did `verify_day59_websocket.ps1` wait up to `8000 ms` cleanly (`setTimeout`) instead of `sleep 3s` blindly? | Event-driven assertion exits the millisecond `ws.hello` + `server.pong` + `REVIEW` broadcast all succeed (`~0.1s` typical!) without flaky fixed sleeps! |
| **40** | Which exact Day 60 enhancement reads directly from `wsStream.events` without changing Go Gateway's `/ws` frame schema at all? | **Day 60 Ops Dashboard (`Apache ECharts`):** consumes `timestamp`, `inferenceMs`, `amountCents`, and `fraudDecision` straight from Day 59's normalized `LiveTelemetryEvent[]`! |

---

## 39. Unified Week 9 Knowledge Continuum (Days 57 + 58 + 59 -> Day 60)

| Milestone Day | Core Layer Built | Key CS / Systems Concept Mastered | Verified Artifact |
| :---: | :--- | :--- | :--- |
| **Day 57** | **Execution Engine** | React 19 Virtual DOM (`UI = f(state)`), Vite 8 Native ESM, Strict TypeScript 7 (`0` errors) | `DAY_57_REACT_VITE_SHELL_VERIFIED` (`5/5` Vitest) |
| **Day 58** | **Visual Design System** | TailwindCSS v4 Oxide `@theme inline`, Shadcn `cva` + Radix Slot, WCAG contrast, Dark/Light polarity | `DAY_58_TAILWIND_SHADCN_SHELL_VERIFIED` (`10/10` Vitest) |
| **Day 59** | **Full-Duplex Transport** | Pure-Go RFC 6455 HTTP Hijack Hub, XOR Masking, Backoff Reconnect, `100`-Row LIFO Ring Stream | **`DAY_59_WEBSOCKET_LIVE_VERIFIED`** (`15/15` Vitest + All Go tests) |
| **Day 60** | **Data Visualization (`Next`)** | **Apache ECharts** GPU/Canvas live throughput (`TPS`) & sub-`12 ms` latency time-series charts | *Upcoming next milestone!* |

---

## 40. Extended Mastery Flashcards (F36-F50) and Final Encyclopedia Sign-Off Certificate

| Card | Question / Concept | Exact Verified Answer |
| :---: | :--- | :--- |
| **F36** | Transport protocol ID of TCP vs UDP inside IP packet headers? | **TCP = `6`**, UDP = `17`. WebSockets strictly require reliable ordered **TCP (`6`)**. |
| **F37** | Browser API method signature & constructor limit for custom headers? | `new WebSocket(url, protocols?)` — custom HTTP auth headers cannot be injected directly in JS. |
| **F38** | Exact `readyState` integer when WebSocket handshake completed? | **`1` (`WebSocket.OPEN`)** (`0`=CONNECTING, `2`=CLOSING, `3`=CLOSED). |
| **F39** | Why call React 19 automatic batching crucial inside `ws.onmessage`? | Multiple `setState` calls (`events`, `session`, `totalEventsReceived`) commit in **1 render pass**, not 3! |
| **F40** | Three exact `aria-live` behaviors inside `LiveOpsFeedPane.tsx`? | Idle/Cleared -> `"polite"`; blocked **`DECLINED`** fraud -> **`"assertive"`**; visual styling stays `sr-only`. |
| **F41** | Exact latency overhead added to `/v1/payments` HTTP response by `hub.BroadcastEvent`? | **`< 0.01 ms`** (`~2–10 µs` non-blocking channel push; TCP writes run asynchronously in `Hub.run` + `writePump`). |
| **F42** | Why use `amountCents` integers instead of floats on WebSocket JSON frames? | Eliminates IEEE-754 binary rounding drift (`0.1 + 0.2 !== 0.3`), matching Postgres double-entry ledgers! |
| **F43** | How are raw `payer_id` / PCI compliance protected inside `LiveTelemetryEvent`? | Contains anonymized UUIDs (`payer_id`, `payee_id`), merchant slug, score, & cents—**zero PAN card numbers or CVVs**. |
| **F44** | What closes the ML active-learning loop between Day 59, Day 61, and Day 66? | Day 59 streams live `[30, 70)` `REVIEW` cases -> Day 61 analyst labels -> Postgres `fraud_reviews` -> Day 66 Airflow retraining DAG! |
| **F45** | What Python/Node E2E tool does `verify_day59_websocket.ps1` use with zero third-party npm packages? | **Node 24's built-in global `WebSocket` client** dialing `ws://127.0.0.1:15173/ws` directly! |
| **F46** | Why keep `Manual Pause Stream` (`ws-disconnect-btn`) separate from `Clear Buffer` (`ws-clear-btn`)? | Analysts frequently pause fast streams to read a suspicious transaction without erasing visible history—or clear noise while staying connected! |
| **F47** | Which exact single variable converts `/ws` relative URLs cleanly to `wss://` in TLS production? | Checking `window.location.protocol === 'https:'` inside `resolveWebSocketEndpoint`. |
| **F48** | How do multi-pod Phase 6 Kubernetes gateways synchronize WebSocket broadcasts across servers? | Publishing payment events through **Redis Pub/Sub** or per-pod **Kafka consumers** into each pod's local `Hub`. |
| **F49** | Total size increase of Vite gzipped CSS from Day 58 (`7.90 kB`) to Day 59 (`8.45 kB`)? | Only **`+0.55 kB` gzipped** for complete live feed styling, KPI strip, alert banner & table! |
| **F50** | Official Day 59 Outcome Certified cleanly across Go, React & Vite E2E? | **`Live events appear with no refresh.`** (`DAY_59_WEBSOCKET_LIVE_VERIFIED`). |

```text
================================================================================
   NOVARIS — DAY 59 MASTER ENCYCLOPEDIA & COMPLETION CERTIFICATE (SECTION 40)
================================================================================
   Project            : NOVARIS — Distributed Payment Settlement & Fraud AI
   Phase / Day        : Phase 5 (Frontend + MLOps) · Day 59 (WebSocket Basics)
   Document Scope     : 4,053 Lines | 40 Comprehensive Beginner-to-Principal Sections
   Backend Verified   : Pure-Go RFC 6455 Codec + Non-Blocking Hub (/ws) +
                        /v1/payments Live Push + Full `go test ./...` PASSED
   Frontend Verified  : React 19 `useNovarisWebSocket` + `LiveOpsFeedPane` +
                        `0` TS Errors + `15/15` Vitest + `2282`-module Vite Build
   Live E2E Stamp     : DAY_59_WEBSOCKET_LIVE_VERIFIED (`Go :18080 <-> Vite :15173/ws`)
   Outcome Certified  : Live events appear with no refresh.
   Next Step          : Day 60 — Ops Dashboard (`Charting with Apache ECharts`)
================================================================================
```

---

## 41. OS Kernel Internals Under Persistent WebSockets: epoll, IOCP and Goroutine Memory Economics

How does a single NOVARIS Go API Gateway hold **10,000+ open WebSocket streams simultaneously** on modest laptop or container RAM without choking CPU cores? The answer sits directly inside **OS Kernel Event Notification + Go's M:N Netpoller**:

### 41.1 Traditional Thread-Per-Connection (`O(N)` OS Stacks) vs Go Netpoller (`epoll` / `IOCP`)

| Concurrency Model | Memory per Idle WebSocket | Context Switch Cost | Behaviour at 10,000 Connected Browsers |
| :--- | :---: | :---: | :--- |
| **OS Thread-Per-Socket (Legacy Blocking I/O)** | `2 MB – 8 MB` native C stack | Heavy kernel syscall TLB flush | **`20 GB – 80 GB` RAM wasted just idling!** Crashes single pod |
| **`POSIX select()` / `poll()` Loop** | Shared arrays, `1024` FD limit | `O(N)` scan every wakeup | Scans 9,999 idle sockets just to read 1 active message |
| **Go `epoll` (Linux) / `IOCP` (Windows) Netpoller** | ~`2 KB` per goroutine stack (`readPump` + `writePump` ~`8 KB/client` total!) | `O(1)` ready-event queue + user-space switch (`~150 ns`) | **`~80 MB` total for 10,000 active WebSockets!** Zero scan when idle |

In `services/gateway/internal/ws/hub.go`, when a browser opens `/ws`, Go spawns two tiny user-space goroutines (`readPump`, `writePump`). Both immediately park on non-blocking socket channels inside Go's runtime netpoller (`epoll_wait` on Linux / Windows I/O Completion Ports). Neither thread touches a CPU core until either:
1. A frame arrives from Chrome (`c.brw`),
2. A broadcast arrives from `h.broadcast` -> `c.send`, OR
3. The `25s` `time.NewTicker` fires `OpcodePing`.

### 41.2 OS TCP Keep-Alive vs Application/Transport RFC 6455 Ping

Why not rely solely on Linux `SO_KEEPALIVE` (`tcp_keepalive_time = 7200s` = **2 hours** by default!)?
1. Corporate firewalls, Vite proxies, and AWS ALBs drop silently idle sockets after **`60 seconds`**, long before OS TCP keep-alive wakes up!
2. Furthermore, `SO_KEEPALIVE` only tests kernel-to-kernel NIC reachability—it does **not** prove the Go user-space `readPump` goroutine is alive and unblocked! Our `25s` RFC 6455 `OpcodePing` + `60s` `defaultPongWait` tests the **entire Go <-> Proxy <-> Blink application pipeline**!

---

## 42. Formal WebSocket Security Threat Model: CSWSH, Origin Enforcement and CRIME Defenses

Opening a persistent tunnel into an enterprise banking platform introduces **three specialized WebSocket attack vectors** you must understand as a security-minded engineer:

1. **Cross-Site WebSocket Hijacking (`CSWSH`):**
   - *How it happens:* Unlike XMLHttpRequest/Fetch CORS preflight checks, browsers allow `evil.example.com` JavaScript to execute `new WebSocket("wss://novaris.bank/ws")`! If `novaris.bank/ws` authenticates solely via ambient cookies, Chrome attaches cookies automatically and lets `evil.example.com` silently siphon live payment telemetry!
   - *NOVARIS Defense Blueprint:* Local Day 59 streams contain zero PII/PAN card fields; moving into Phase 6 (`AWS/TLS`), `UpgradeHTTP` checks an explicit **`Origin` allow-list** AND requires a short-lived cryptographic WS ticket / CSRF token!
2. **CRIME / BREACH Compression Side-Channel (`permessage-deflate`):**
   - Enabling WebSocket `permessage-deflate` compression alongside secret + attacker-controlled payload strings leaks secret bytes via compressed ciphertext length variation (`oracle attack`).
   - By keeping pure-Go RFC 6455 uncompressed (`RSV1=0` in `frame.go`), NOVARIS eliminates compression length oracles completely AND avoids zlib memory allocations (`~300 KB` per socket!).
3. **Unbounded Frame / Memory Exhaustion DoS (`10 GiB` Length Claim):**
   - A malicious script can send a fake 10-byte WebSocket header claiming 64-bit `PayloadLen = 2^60` bytes! If a naive Go server ran `make([]byte, payloadLen)` before bounds checking, one packet crashes the entire Gateway pod (`OOMKill`)!
   - Look at `services/gateway/internal/ws/frame.go` lines 206–209:
     ```go
     if payloadLen > MaxFramePayloadBytes {
         return Frame{}, fmt.Errorf("%w: %d bytes", ErrPayloadTooLarge, payloadLen)
     }
     ```
     Checking `payloadLen > 65,536` **BEFORE calling `make([]byte, payloadLen)`** guarantees single-byte OOM protection!

---

## 43. Binary Protocol Engineering: Network Byte Order and Future Binary Telemetry Design

Every multi-byte integer in an RFC 6455 header (`16-bit` length when `lenField == 126`, or `64-bit` length when `lenField == 127`) is encoded strictly in **Big-Endian (Network Byte Order)**—most significant byte first at lower memory address (`binary.BigEndian.Uint16`, `binary.BigEndian.PutUint16`):

```text
  Value = 380 decimal = 0x017C
  Big-Endian Wire Bytes (RFC 6455 / Go `encoding/binary`):  [ 0x01, 0x7C ]  (MSB first!)
  Little-Endian (x86/ARM CPU RAM natively):                 [ 0x7C, 0x01 ]  (LSB first!)
```

Why must `frame.go` use `binary.BigEndian` explicitly rather than raw memory casting? Because x86-64 / ARM64 servers store integers in Little-Endian natively, whereas RFC 6455 mandates Big-Endian across all CPUs cleanly!

### 43.1 Future Option: Upgrading JSON `0x1` Frames to Compact Binary `0x2` Frames

Right now on Day 59, JSON Text Frames (`OpcodeText = 0x1`, ~`380 B`) give instant Chrome DevTools readability. If NOVARIS ever scales live high-frequency institutional feeds beyond `25,000 events/sec/tab`, switching `writePump` -> `OpcodeBinary = 0x2` carrying fixed 48-byte binary structs (`8B txHash`, `8B amountCents`, `4B float32 score`, `1B verdict`, `8B timestamp`) shrinks bandwidth by **`~8x`** without changing ONE line of the RFC 6455 TCP Hub architecture!

---

## 44. Advanced Go Concurrency Theory in Hub: CSP Algebra, Channel Axioms and Happens-Before

Pure-Go `services/gateway/internal/ws/hub.go` follows C.A.R. Hoare's **Communicating Sequential Processes (CSP, 1978)** philosophy: *"Do not communicate by sharing memory; share memory by communicating."* Trace the exact **4 Go Channel Axioms** preserving `go test -race` safety across `Hub.run`:

| Operation on Channel `ch` | Unbuffered `ch` | Buffered `ch` | Closed `ch` | `nil` `ch` |
| :--- | :--- | :--- | :--- | :--- |
| **Send (`ch <- x`)** | Blocks until receiver ready | Queues if space; else blocks/`default:` | **PANICS!** | Blocks forever |
| **Receive (`<-ch`)** | Blocks until sender ready | Pops queue; zero value when empty+closed | **Never blocks** (returns zero, `ok=false`) | Blocks forever |
| **Close (`close(ch)`)** | Signals EOF to all receivers | Drains buffered items, then `ok=false` | **PANICS!** | **PANICS!** |

Look how `hub.go` satisfies every axiom **provably without panics**:
1. **Only `Hub.run` EVER calls `close(client.send)`:** Neither `readPump` nor `BroadcastEvent` ever closes `client.send`, preventing double-close panics cleanly.
2. **`close(h.done)` is guarded by `h.closeOnce.Do(...)`:** Even if `main()` shutdown and tests call `hub.Close()` concurrently, `close(h.done)` executes at most once!
3. **`Hub.run` exits strictly AFTER draining shutdown:** Once `<-h.done` triggers, `h.run` closes every `client.send` (waking every `writePump` cleanly with `ok=false` -> sends `OpcodeClose` -> closes TCP).
4. **Happens-Before Guarantee:** Inside Go's Memory Model, a send on `h.broadcast` *happens-before* `Hub.run` reads `raw := <-h.broadcast`, and sending on `c.send` *happens-before* `writePump` writes to `c.brw`—meaning immutable JSON slices pass across goroutines with zero shared mutation!

---

## 45. HTTP Reverse Proxy Tunnel Mechanics: Inside Vite Proxy Sockets and ECONNRESET Teardown

Understanding `frontend/vite.config.ts`:
```ts
'/ws': {
  target: process.env.VITE_PROXY_WS_URL ?? 'ws://127.0.0.1:8080',
  ws: true,
}
```

When Chrome dials `ws://127.0.0.1:5173/ws`, Vite does **NOT** run React or serve a JS module! Instead:
1. Vite's HTTP server attaches Node's `'upgrade'` socket event listener (`httpServer.on('upgrade', ...)`).
2. Seeing path `/ws`, `http-proxy` opens an upstream TCP socket to `127.0.0.1:8080`, pipes Chrome's exact `Sec-WebSocket-Key` & `Upgrade: websocket` request upstream, waits for Go's `101 Switching Protocols`, and pipes the two raw Node `net.Socket` duplex streams bidirectionally (`clientSocket.pipe(serverSocket)` + `serverSocket.pipe(clientSocket)`).
3. Look back at our observed CI log in Section 15 (`[vite] ws proxy error: Error: read ECONNRESET`) right AFTER `DAY_59_WEBSOCKET_LIVE_VERIFIED` printed! Why did that log appear cleanly right at teardown? Because `verify_day59_websocket.ps1`'s `finally` block stopped Go Gateway (`:18080`) microseconds while Vite's Node proxy was shutting down—causing Node's `net.Socket` to log `ECONNRESET` on the closing pipe *after* the test already succeeded!

---

## 46. React 19 Fiber Scheduler and Hook Dependency Mechanics: useCallback and Closure Traps

Inspect [`useNovarisWebSocket.ts`](../../../frontend/src/hooks/useNovarisWebSocket.ts) carefully: notice why **`connectSocket` depends ONLY on `[clearPendingRetry, resolvedWsUrl]`**, NEVER on `[events]` or `[reconnectAttempt]`!

Suppose a beginner put `reconnectAttempt` state inside `connectSocket`'s dependency array `[resolvedWsUrl, reconnectAttempt]`:
1. Socket drops -> `setReconnectAttempt(1)` updates state.
2. `connectSocket` gets a **brand-new function reference**!
3. Because `useEffect` depended on `connectSocket`, React immediately runs `useEffect`'s cleanup (killing the socket!) and re-runs `useEffect` synchronously—bypassing the `600ms` backoff timer and hammering `:8080` in an infinite tight reconnect loop!

**How NOVARIS prevents this completely:** Storing mutable reconnect attempt counters & timers inside **`attemptRef`**, **`manualClosedRef`**, **`retryTimerRef`**, and **`connectNonceRef`** keeps `connectSocket` identity 100% stable across all state updates, guaranteeing `useEffect` connects ONCE per mount/URL change!

---

## 47. TypeScript Algebraic Type Safety for Wire Decoding: Discriminated Unions vs Optional Bags

Right now [`telemetry.ts`](../../../frontend/src/types/telemetry.ts) defines `RawGatewayTelemetryFrame` as a flat wire shape (`kind?: string`) parsed cleanly inside `ws.onmessage`. Notice an even stronger **TypeScript Algebraic Discriminated Union** pattern you can study for future multi-message protocols (`Days 60–64`):

```ts
/**
 * Educational Discriminated Union example showing how TypeScript narrows exact
 * fields per `kind` literal automatically (`switch (packet.kind)`).
 */
type DiscriminatedWsPacket =
  | { readonly kind: 'ws.hello'; readonly session_id: string; readonly heartbeat_ms: number }
  | { readonly kind: 'server.pong'; readonly echo_client_sent_at: number; readonly sequence: number }
  | { readonly kind: 'tx.event'; readonly transaction_id: string; readonly amount_cents: number };

function assertNeverPacket(x: never): never {
  throw new Error(`Unhandled WebSocket packet kind: ${JSON.stringify(x)}`);
}

export function describePacketStrictly(packet: DiscriminatedWsPacket): string {
  switch (packet.kind) {
    case 'ws.hello':
      return `Session ${packet.session_id} (${packet.heartbeat_ms}ms heartbeat)`;
    case 'server.pong':
      return `Pong seq #${packet.sequence}`;
    case 'tx.event':
      return `Tx ${packet.transaction_id}: ${packet.amount_cents} cents`;
    default:
      // Compile-time exhaustiveness check: adding a 4th union member without handling it fails `tsc`!
      return assertNeverPacket(packet);
  }
}
```

---

## 48. Practical Educational Build-From-Scratch Workshop: Go Broadcast Coalescer and TS Frame Reassembler

Below are two focused, heavily commented educational building blocks demonstrating **backpressure coalescing in Go** and **binary WebSocket stream buffering in TypeScript**:

### 48.1 Go Burst Coalescer Pattern (`Batch N Telemetry Frames per 16ms Window`)

If Gateway traffic spikes to `10,000 TPS`, pushing `10,000` individual DOM table updates/sec saturates Chrome's JS main thread (`> 60 Hz` human persistence of vision!). A simple Go coalescer groups high-TPS bursts cleanly into `60 Hz` (`16 ms`) batches:

```go
package ws_workshop

import "time"

// CoalesceWindow collects incoming events for at most `window` (e.g. 16ms) OR `maxBatch`
// items—cutting Chrome React Fiber commits from 10,000/sec down to <= 62.5 FPS cleanly!
func CoalesceWindow[T any](in <-chan T, maxBatch int, window time.Duration, emit func([]T)) {
	var batch []T
	timer := time.NewTimer(window)
	defer timer.Stop()

	flush := func() {
		if len(batch) > 0 {
			emit(batch)
			batch = nil
		}
	}

	for {
		select {
		case item, ok := <-in:
			if !ok {
				flush()
				return
			}
			batch = append(batch, item)
			if len(batch) >= maxBatch {
				flush()
				if !timer.Stop() {
					select {
					case <-timer.C:
					default:
					}
				}
				timer.Reset(window)
			}
		case <-timer.C:
			flush()
			timer.Reset(window)
		}
	}
}
```

### 48.2 TypeScript Browser Heartbeat Stale-Watchdog Helper

Even with TCP keep-alives, what if a laptop sleeps on Wi-Fi and wakes up with a dead silent zombie socket before `onclose` fires? A simple timestamp watchdog catches silence after `70s` (`> 2 * 25s` server heartbeat) and calls `reconnect()`!

```ts
/**
 * Computes whether a persistent WebSocket session exceeded its expected heartbeat window.
 * Since Go Hub pings every 25s (and pongs return within <1s), silence > 70s implies dead NAT!
 */
export function isHeartbeatStale(
  lastServerActivityMs: number,
  nowMs: number,
  heartbeatIntervalMs = 25_000,
): boolean {
  const toleranceMs = heartbeatIntervalMs * 2 + 20_000; // e.g., 70,000 ms for 25s ping
  return nowMs - lastServerActivityMs > toleranceMs;
}
```

---

## 49. Ten Master-Level Worked Protocol, OS Kernel and Concurrency Drills (Problems 41-50)

| # | Master Problem | Complete Step-by-Step Solution |
| :---: | :--- | :--- |
| **41** | Gateway serves `8,000` idle browser WebSockets; each goroutine pair (`readPump` + `writePump`) starts at ~`8 KB` RAM plus `4 KB` buffered channel structs. Estimate WS user-space RAM vs legacy `2 MB` OS threads! | Go: `8,000 * 12 KB = 96 MB`! Legacy OS threads: `8,000 * 2 MB = 16 GB` (**`166.7x` lower RAM!**). |
| **42** | Gateway spawns `25,000` events/sec across 10 open browser tabs without batching vs with `16ms` `CoalesceWindow` batching. Compare React commits/sec per tab! | Unbatched: `25,000` `ws.onmessage` wakes/sec! Batched `16ms`: `1000 / 16 = 62.5` clean React commits/sec (**`400x` lower main-thread scheduling load!**). |
| **43** | Why must `CoalesceWindow` drain `<-timer.C` cleanly after `if !timer.Stop()`? | Prevents stale already-fired timer ticks from prematurely flushing the *next* 1-item batch (`Go time.Timer` classic gotcha!). |
| **44** | A proxy silently drops idle NAT flows after `60s`. Go `Hub` uses `defaultPingPeriod = 25s`. If one packet drops, does the second Ping (`t = 50s`) still beat `60s`? | **Yes!** Even with 1 dropped Ping, the second Ping at `50s < 60s` refreshes the NAT table cleanly! |
| **45** | Calculate Big-Endian encoded hex bytes for `PayloadLen = 1,024` (`0x0400`) inside a Server->Client Text frame. | `Byte0 = 0x81`, `Byte1 = 0x7E` (`126`), `Byte2 = 0x04`, `Byte3 = 0x00`. Total header = `4` bytes. |
| **46** | Why does `UpgradeHTTP` fail safely if an attacker sends `Sec-WebSocket-Version: 8`? | Line 136 checks `Sec-WebSocket-Version == "13"` strictly and responds `HTTP 400` + `Sec-WebSocket-Version: 13` per RFC 6455! |
| **47** | In `App.tsx`, user starts in **Dark** mode (`#050914`), receives 5 live WebSocket events, then clicks `Theme: light`. Do WebSocket events disconnect or reset? | **No!** `useNovarisWebSocket` lives cleanly in independent hook state outside theme CSS attributes, preserving all 5 events and socket continuity! |
| **48** | If two browser tabs connect simultaneously (`ws-a`, `ws-b`) and Tab A clicks `Pause Stream` (`disconnect()`), what happens to Tab B and `GET /v1/ws/status`? | Tab A sends `code 1000`, `Hub.unregister` removes only Tab A (`ActiveClients: 2 -> 1`); Tab B continues receiving live events uninterrupted! |
| **49** | What happens when a third-party crawler runs HTTP `POST /ws` instead of `GET /ws`? | `UpgradeHTTP` checks `r.Method != http.MethodGet` and immediately rejects with `405 Method Not Allowed`. |
| **50** | Verify cumulative Phase 5 test assertions guarding the repo at end of Day 59. | `Go`: `5/5` `internal/ws` + `1/1` `ws_day59_test.go` + full `go test ./...` | `Frontend`: `15/15` Vitest + `tsc 0 errors` + Vite `2,282` modules + `DAY_57`, `DAY_58`, `DAY_59` live scripts! |

---

## 50. Final Master Flashcards (F51-F65) and Official 50-Section Grand Encyclopedia Certificate

| Card | Master Question | Exact Answer |
| :---: | :--- | :--- |
| **F51** | Which OS mechanisms wake idle Go sockets on Linux vs Windows? | **`epoll`** on Linux, **`IOCP` (I/O Completion Ports)** on Windows (`O(1)` ready queue). |
| **F52** | Approximate Go memory footprint per idle WebSocket client (`readPump`+`writePump`)? | ~**`8–12 KB`** (vs `2–8 MB` per OS kernel thread). |
| **F53** | Why does RFC 6455 guard against `CSWSH` via `Origin` verification? | Browsers send `Origin` & ambient cookies across domains during `new WebSocket(...)` without CORS preflight! |
| **F54** | Why does NOVARIS keep `permessage-deflate` disabled (`RSV1=0`)? | Avoids CRIME/BREACH secret-length oracle attacks AND saves ~`300 KB` zlib window RAM per open socket. |
| **F55** | What protects `ReadFrame` against fake `10 GiB` length headers (`OOMKill`)? | Checking `payloadLen > MaxFramePayloadBytes (65,536)` **strictly before** `make([]byte, payloadLen)`. |
| **F56** | Byte endianness mandated by RFC 6455 for extended lengths `126`/`127`? | **Big-Endian** (Network Byte Order, MSB first via `encoding/binary.BigEndian`). |
| **F57** | Which single goroutine owns `close(client.send)` inside `internal/ws`? | **`Hub.run()`** exclusively—preventing double-close panics & race conditions mathematically. |
| **F58** | Why do `connectSocket` deps exclude `reconnectAttempt` state? | Excluding changing state from `useCallback` prevents tearing down active timers inside `useEffect`. |
| **F59** | What utility pattern catches missing union cases at TS compile time? | **`assertNeverPacket(x: never)`** inside `switch (packet.kind)` exhaustive defaults. |
| **F60** | Why drain stale timer ticks (`<-timer.C`) on Go `CoalesceWindow` resets? | Ensures expired ticks never prematurely flush the next batch early. |
| **F61** | Tolerance heuristic checking silent zombie sockets under `25s` server pings? | `heartbeat * 2 + 20s = 70s` (`isHeartbeatStale`). |
| **F62** | Does toggling Dark Obsidian <-> Daylight Slate reload or drop WebSocket state? | **No!** Theme polarity toggles `data-theme`/`.dark` attributes without unmounting `useNovarisWebSocket`. |
| **F63** | Minimum HTTP method accepted on `/ws` per RFC 6455 Section 4.1? | **`HTTP GET`** only (`POST /ws` returns `405 Method Not Allowed`). |
| **F64** | Exact total number of sections, drills, and flashcards inside this Day 59 log? | **`50` Sections**, **`50` Worked Numerical Drills**, & **`65` Study Flashcards (`F01–F65`)**. |
| **F65** | Verified Day 59 final outcome & unlocked Day 60 milestone? | **`Live events appear with no refresh.`** -> Ready for **Day 60 (`Apache ECharts` Live Ops Deck)**! |

```text
================================================================================
   NOVARIS — DAY 59 MASTER ENCYCLOPEDIA & COMPLETION CERTIFICATE (SECTION 50)
================================================================================
   Project            : NOVARIS — Distributed Payment Settlement & Fraud AI
   Phase / Day        : Phase 5 (Frontend + MLOps) · Day 59 (WebSocket Basics)
   Document Scope     : 4,341 Lines | 50 Beginner-to-Principal Sections
   Backend Verified   : Pure-Go RFC 6455 Codec + Non-Blocking Hub (/ws) +
                        /v1/payments Live Push + Full `go test ./...` PASSED
   Frontend Verified  : React 19 `useNovarisWebSocket` + `LiveOpsFeedPane` +
                        `0` TS Errors + `15/15` Vitest + `2282`-module Vite Build
   Live E2E Stamp     : DAY_59_WEBSOCKET_LIVE_VERIFIED (`Go :18080 <-> Vite :15173/ws`)
   Outcome Certified  : Live events appear with no refresh.
   Next Step          : Day 60 — Ops Dashboard (`Charting with Apache ECharts`)
================================================================================
```

---

<div align="center">

<!-- Bottom Banner -->
<p align="center">
  <img src="../../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

<p align="center">
  <strong>NOVARIS Engineering Action Log • Day 59 (Full-Duplex RFC 6455 WebSockets Live Verified) • Maintained by <a href="https://github.com/charan21042005">Tokachichu Sri Charan</a></strong>
</p>

</div>
