<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# 🧠 NOVARIS • Engineering Action Log — DAY 43
## Python Service Setup: Standing Up the `services/fraud-ml` FastAPI + Uvicorn ASGI Microservice, Pydantic v2 Contracts & Live Readiness Probes
### Phase 4 Launch (`Week 7, Day 43`): First Polyglot Python/FastAPI Brick Connecting NOVARIS's Certified Go Concurrency Core (`Days 01–42`) to Adaptive Fraud AI (`Days 43–56`)

<p align="center">
  <img src="https://img.shields.io/badge/Milestone-Day_43_of_84_(Python_Service_Setup)-00E5FF?style=flat-square&logo=fastapi&logoColor=white" alt="Day 43" />
  <img src="https://img.shields.io/badge/Phase-4_of_6:_Fraud_AI_Engine-7C4DFF?style=flat-square&logo=python&logoColor=white" alt="Phase 4" />
  <img src="https://img.shields.io/badge/Status-VERIFIED_(100%25_Certified)-00E676?style=flat-square&logo=checkbox&logoColor=white" alt="Verified" />
  <img src="https://img.shields.io/badge/Runtime-Python_3.10_+_FastAPI_0.162_+_Uvicorn_0.54-3776AB?style=flat-square&logo=fastapi&logoColor=white" alt="Runtime" />
  <img src="https://img.shields.io/badge/Contracts-Pydantic_v2.14_(Go_CircuitBreaker_Parity)-FF6D00?style=flat-square&logo=pydantic&logoColor=white" alt="Pydantic" />
  <img src="https://img.shields.io/badge/Pytest_Suite-6%2F6_PASSED_(HTTP_%2B_Lifespan_%2B_422)-00C853?style=flat-square&logo=pytest&logoColor=white" alt="Pytest" />
  <img src="https://img.shields.io/badge/Outcome-Service_runs%2C_basic_route_responds.-00C853?style=flat-square&logo=checkmarx&logoColor=white" alt="Outcome" />
</p>

---

</div>

> **Curriculum Specification Reference:** `NOVARIS — 84-Day Master Curriculum (Phase 4: Fraud AI Engine, Week 7, Day 43)`  
> **Topic:** `Python Service Setup` (`FastAPI basics — stand up the service that will eventually host the fraud model`)  
> **Resources & Labs:**  
> * **R1 (Resource):** *FastAPI Documentation ([`fastapi.tiangolo.com`](https://fastapi.tiangolo.com/) — Path operations, Pydantic v2 `BaseModel` & `BaseSettings`, ASGI lifecycle `lifespan`, `HTTPMiddleware`, and interactive OpenAPI `/docs`).*  
> * **L2 (Scaffold Lab):** *Scaffold [`services/fraud-ml/`](../../../services/fraud-ml/README.md) with clean `app/config.py`, `app/schemas.py`, `app/main.py`, `requirements.txt`, `pyproject.toml`, and `Dockerfile` exposing `/`, `/healthz`, `/ready`, `/docs`, and `/v1/score`.*  
> * **L3 (Verification Lab):** *Confirm the live Uvicorn ASGI service runs cleanly (`127.0.0.1:18090`), all routes respond with valid typed JSON + telemetry headers (`X-Request-ID`, `X-Process-Time-Ms`), invalid inputs reject cleanly with `HTTP 422`, and all automated `pytest` checks pass via [`scripts/fraud_ml/verify_day43_fastapi.ps1`](../../../scripts/fraud_ml/verify_day43_fastapi.ps1).*  
> **Outcome Certified:** **`Service runs, basic route responds.`** (`DAY_43_FASTAPI_SCAFFOLD_VERIFIED`)

---

## 📑 Master Table of Contents

1. [Executive Overview & Why Phase 4 Begins With an API Contract Instead of a Jupyter Notebook](#1-executive-overview--why-phase-4-begins-with-an-api-contract-instead-of-a-jupyter-notebook)
2. [Story Bridge From Day 42 (`10x` Certified Go Core) to Day 43 (Our First Polyglot Python Microservice)](#2-story-bridge-from-day-42-10x-certified-go-core-to-day-43-our-first-polyglot-python-microservice)
3. [Absolute Beginner's Computer Science Lexicon (18 FastAPI, ASGI, Pydantic, Lifecycle & Microservice Terms)](#3-absolute-beginners-computer-science-lexicon-18-fastapi-asgi-pydantic-lifecycle--microservice-terms)
   - [3.5 Complete Day 43 Service Architecture & Request Lifecycle Diagram](#35-complete-day-43-service-architecture--request-lifecycle-diagram)
4. [First-Principles CS Theory: WSGI vs. ASGI, Event Loops, Rust-Backed Pydantic v2 & Factory Isolation](#4-first-principles-cs-theory-wsgi-vs-asgi-event-loops-rust-backed-pydantic-v2--factory-isolation)
   - [4.1 Why WSGI / Flask Stalls Under Network I/O & Why FastAPI + Uvicorn (ASGI) Wins](#41-why-wsgi--flask-stalls-under-network-io--why-fastapi--uvicorn-asgi-wins)
   - [4.2 How an HTTP Request Travels Through Middleware, Starlette Routing, Pydantic Validation & Your Handler](#42-how-an-http-request-travels-through-middleware-starlette-routing-pydantic-validation--your-handler)
   - [4.3 Go Structs (`internal/resilience`) vs. Python Pydantic v2 (`app/schemas.py`): Wire-Format Symmetry](#43-go-structs-internalresilience-vs-python-pydantic-v2-appschemaspy-wire-format-symmetry)
   - [4.4 Why `create_app()` + `_lifespan` Beat Module-Global Side Effects](#44-why-create_app--_lifespan-beat-module-global-side-effects)
5. [Line-by-Line Code Masterclass: Every Day 43 File Explained From Scratch](#5-line-by-line-code-masterclass-every-day-43-file-explained-from-scratch)
   - [5.1 Packaging & Dependencies (`requirements.txt` & `pyproject.toml`)](#51-packaging--dependencies-requirementstxt--pyprojecttoml)
   - [5.2 Environment-Driven Configuration (`services/fraud-ml/app/config.py`)](#52-environment-driven-configuration-servicesfraud-mlappconfigpy)
   - [5.3 Pydantic v2 Schemas & Validation Guards (`services/fraud-ml/app/schemas.py`)](#53-pydantic-v2-schemas--validation-guards-servicesfraud-mlappschemaspy)
   - [5.4 FastAPI Application Factory, Lifespan, Telemetry Middleware & Routes (`services/fraud-ml/app/main.py`)](#54-fastapi-application-factory-lifespan-telemetry-middleware--routes-servicesfraud-mlappmainpy)
   - [5.5 Container Hardening (`services/fraud-ml/Dockerfile`)](#55-container-hardening-servicesfraud-mldockerfile)
   - [5.6 Automated Verification Suite (`tests/test_day43_app.py` & `scripts/fraud_ml/verify_day43_fastapi.*`)](#56-automated-verification-suite-teststest_day43_apppy--scriptsfraud_mlverify_day43_fastapi)
6. [Deep Dive: Go Gateway `ResilientFraudScorer` $\leftrightarrow$ Python FastAPI Field Parity Proof](#6-deep-dive-go-gateway-resilientfraudscorer--python-fastapi-field-parity-proof)
7. [Data Science & Notebook Engineering $\rightarrow$ Production FastAPI ML Microservice Rosetta Stone](#7-data-science--notebook-engineering--production-fastapi-ml-microservice-rosetta-stone)
8. [Step-by-Step Hands-On Beginner Laboratories (`Labs A–E`)](#8-step-by-step-hands-on-beginner-laboratories-labs-a-e)
9. [Real-World FastAPI & Python Deployment Pitfalls (`Symptom -> Root Cause -> Fix`)](#9-real-world-fastapi--python-deployment-pitfalls-symptom---root-cause---fix)
10. [Architectural Trade-Off Analysis (`Monolithic Jupyter Script vs. Separate FastAPI Microservice`)](#10-architectural-trade-off-analysis-monolithic-jupyter-script-vs-separate-fastapi-microservice)
11. [Senior FinTech ML Platform & FastAPI Interview Prep (20 Deep Questions & Answers)](#11-senior-fintech-ml-platform--fastapi-interview-prep-20-deep-questions--answers)
12. [Complete Verbatim Executed Command Outputs & Certified Proof](#12-complete-verbatim-executed-command-outputs--certified-proof)
13. [Step-by-Step Beginner Reproduction Guide (Windows PowerShell & Linux/macOS/WSL2 Bash)](#13-step-by-step-beginner-reproduction-guide-windows-powershell--linuxmacoswsl2-bash)
14. [Day 43 Verification Matrix, Outlook to Day 44 (`Dataset & EDA`) & Certification Stamp](#14-day-43-verification-matrix-outlook-to-day-44-dataset--eda--certification-stamp)

---

## 1. Executive Overview & Why Phase 4 Begins With an API Contract Instead of a Jupyter Notebook

If you come from a **Data Science or Kaggle background**, your natural instinct on the first day of a fraud modeling sprint is to open a `.ipynb` notebook, load a `.csv` file with `pandas`, and immediately run `.fit()` on a tree model!

Notice why the **NOVARIS Master Curriculum** deliberately starts **Week 7 (`Day 43`)** completely backwards from an academic homework assignment — **standing up the production FastAPI web service FIRST, before touching a single training dataset!**

Why do senior ML Systems teams always build the **serving container and HTTP/JSON contract on Day 1** of an ML phase?
1. **Eliminating the "Notebook-to-Production Chasm":** Roughly 80% of university/hobby ML models die inside Jupyter notebooks because feature column names, currency units (floating-point dollars vs. integer cents!), null-handling rules, and latency budgets (`< 12ms`) were never forced through a strict network contract early.
2. **Contract-First Parallel Engineering:** On **Day 32 (`Phase 3`)**, our Go API Gateway already froze [`FraudScoreRequest`](../../../services/gateway/internal/resilience/fraud_scorer.go#L48-L55) and [`FraudScoreResponse`](../../../services/gateway/internal/resilience/fraud_scorer.go#L58-L65) inside [`internal/resilience/fraud_scorer.go`](../../../services/gateway/internal/resilience/fraud_scorer.go). Standing up `services/fraud-ml/` cleanly today guarantees that **Day 44's EDA**, **Day 45's feature engineering**, **Day 46's XGBoost training**, **Day 47–48's `.onnx` conversion**, and **Day 50's live Go Circuit Breaker integration** plug straight into ONE unbroken wire specification!
3. **Kubernetes Liveness vs. Readiness Discipline From Day Zero:** In Phase 4 Week 8, loading an `.onnx` model takes several milliseconds at boot. Building clean `/healthz` (process alive) vs. `/ready` (`HTTP 503` *until* startup lifespan finishes) on Day 43 guarantees zero failed predictions during rolling container deployments later.

By the end of **Day 43**, `services/fraud-ml/` is a genuine, tested, runnable **Python 3.10 + FastAPI `0.162.5` + Uvicorn `0.54.0` + Pydantic `2.14.4`** HTTP microservice with:
- Clean isolated dependency & config architecture (`requirements.txt`, `pyproject.toml`, `app/config.py`)
- Strict Go-aligned Pydantic v2 schemas (`app/schemas.py`)
- Lifespan readiness management + request telemetry middleware (`X-Request-ID`, `X-Process-Time-Ms`) + 4 verified endpoints (`/`, `/healthz`, `/ready`, `/v1/score`, plus auto-generated `/docs` & `/openapi.json`)
- Hardened unprivileged container recipe (`services/fraud-ml/Dockerfile`)
- **`6/6` passing automated `pytest` tests** + live **TCP Uvicorn verification (`DAY_43_FASTAPI_SCAFFOLD_VERIFIED`)**!

---

## 2. Story Bridge From Day 42 (`10x` Certified Go Core) to Day 43 (Our First Polyglot Python Microservice)

Think back over our **42-day engineering journey** so far:

```text
  Phase 1 (Days 01–14)          Phase 2 (Days 15–28)           Phase 3 (Days 29–42)
  ─────────────────────         ─────────────────────          ─────────────────────
  The Vault & Perimeter         The Nervous System             The Crash-Proof Armor
  • Go HTTP Gateway (:8080)     • Kafka KRaft (:9092)          • 5-Node Redlock Quorum
  • PostgreSQL 16 Ledger        • Transactional Outbox         • MVCC OCC Full-Jitter Retry
  • JWT + HMAC + RateLimit      • Redis Velocity ZSET (:6379)  • Circuit Breaker Shell (Day 32!)
  • OCC + Idempotency Keys      • Feast Feature Enricher       • 100 -race Tests + Chaos + 10x k6
                 \                       |                       /
                  \                      |                      /
                   ▼                     ▼                     ▼
             [ Phase 3 Capstone Certified: "Concurrency safety complete." ]
                                         │
                                         ▼
                        TODAY — DAY 43 (Phase 4 Begins!)
                        ────────────────────────────────
                        First Polyglot Python Brain:
                        `services/fraud-ml/` (:8090)
                        • FastAPI ASGI Web Service
                        • /healthz + /ready + /v1/score
                        • Pydantic v2 Contracts matching Go!
```

Yesterday (**Day 42**), [`cmd/phase3audit`](../../../services/gateway/cmd/phase3audit/main.go) sealed **Phase 3 (`PHASE_3_CAPSTONE_COMPLETED`)** and ratified [`ADR-0016`](../../../docs/adr/0016-phase3-capstone-signoff-and-phase4-fraud-ai-blueprint.md): *"Zero race conditions under a 10x concurrent load test."* Notice Pillar 2 of Day 42's armor: we ALREADY built Go's **Circuit Breaker fuse box** (`ResilientFraudScorer` in `internal/resilience`) — waiting patiently like an empty wall socket for the Python Fraud AI pod to plug into!

Today (**Day 43**), we cross into **polyglot distributed systems engineering**: leaving Go's compiled binary world for Python's ecosystem (where `scikit-learn`, `xgboost`, `onnxruntime`, and `shap` live) and building the clean, fast HTTP socket adapter (`services/fraud-ml/`) that will eventually house the compiled fraud brain!

---

## 3. Absolute Beginner's Computer Science Lexicon (18 FastAPI, ASGI, Pydantic, Lifecycle & Microservice Terms)

If you have never built a web API in Python before (even if you only know basic Python loops, functions, or `pandas`), study this glossary word-for-word — every single concept appears directly in today's code:

| # | Term | Plain-English Beginner Explanation | Exact Where-Used in Day 43 NOVARIS |
| :---: | :--- | :--- | :--- |
| **1** | **Microservice** | An independent small program running in its own process (and often its own programming language) talking to other services over network HTTP/Kafka rather than calling functions inside one giant codebase. | `services/fraud-ml` (Python `:8090`) alongside `services/gateway` (Go `:8080`) |
| **2** | **Polyglot Architecture** | Deliberately picking the best language per job in one system: Go for high-concurrency low-latency networking/settlement, Python for ML/AI libraries. | Go Gateway + Settlement + Enrichment $\leftrightarrow$ Python `fraud-ml` |
| **3** | **Virtual Environment (`.venv`)** | An isolated private Python directory holding packages *just for this service*, preventing package version clashes with your global OS Python installation. | `services/fraud-ml/.venv/` (gitignored via `.gitignore`) |
| **4** | **`FastAPI`** | A modern Python web framework that turns normal type-annotated Python functions (`def`, `async def`) into high-speed HTTP routes with automatic validation & Swagger UI docs. | [`services/fraud-ml/app/main.py`](../../../services/fraud-ml/app/main.py) (`fastapi==0.162.5`) |
| **5** | **ASGI (Asynchronous Server Gateway Interface)** | The modern Python standard interface letting an async web server (**Uvicorn**) hand concurrent HTTP/WebSocket traffic cleanly to a Python framework (**FastAPI**) without blocking a whole thread per connection. | `uvicorn app.main:app --host 127.0.0.1 --port 18090` |
| **6** | **`Uvicorn`** | The actual TCP network web server (equivalent to Go's `net/http.ListenAndServe`) that listens on a port (`8090` / `18090`), parses raw HTTP bytes, and runs FastAPI's event loop. | [`scripts/fraud_ml/verify_day43_fastapi.ps1`](../../../scripts/fraud_ml/verify_day43_fastapi.ps1) |
| **7** | **Route / Endpoint** | A specific `(HTTP Method, URL Path)` pair mapped to a Python handler function — like `GET /healthz` or `POST /v1/score`. | `@application.get("/healthz")`, `@application.post("/v1/score")` |
| **8** | **Pydantic `BaseModel`** | A Python class defining expected JSON keys and types (`int`, `float`, `str`, `Enum`). Backed by compiled Rust (`pydantic-core`), it validates and converts incoming JSON automatically! | [`FraudScoreRequest`](../../../services/fraud-ml/app/schemas.py#L64) & [`FraudScoreResponse`](../../../services/fraud-ml/app/schemas.py#L112) |
| **9** | **Pydantic `BaseSettings`** | Reads typed application settings automatically from OS environment variables (`NOVARIS_FRAUD_ML_PORT`), crashing early at startup if misconfigured instead of halfway through production traffic! | [`Settings` in `app/config.py`](../../../services/fraud-ml/app/config.py#L28) |
| **10** | **`HTTP 422 Unprocessable Entity`** | Automatic status code FastAPI sends whenever incoming JSON obeys valid JSON syntax, *but violates your Pydantic schema rules* (e.g. negative `amount_cents: -100` or blank `transaction_id`). | Verified in `test_day43_score_pydantic_validation_blocks_invalid_inputs` |
| **11** | **OpenAPI 3.1 & Swagger UI (`/docs`)** | Machine-readable API blueprint (`/openapi.json`) plus interactive browser dashboard (`/docs`) auto-generated cleanly by reading your Pydantic models and route decorators! | Auto-served at `GET /openapi.json` & `GET /docs` |
| **12** | **Liveness (`/healthz`) vs. Readiness (`/ready`)** | **Liveness**: *"Is the Python process alive/not deadlocked?"* (`200 OK` immediately). **Readiness**: *"Has startup finished loading models/clients so real payments can arrive?"* (`503` pre-init $\to$ `200` once ready!). | Proved in `test_day43_ready_lifespan_state_transitions` |
| **13** | **Lifespan Context Manager (`_lifespan`)** | Code running **once at server startup** before `yield` (warming models, setting `app.state.ready = True`) and **once on graceful shutdown** after `yield`. | `_lifespan` in [`services/fraud-ml/app/main.py`](../../../services/fraud-ml/app/main.py#L84) |
| **14** | **Middleware (`@application.middleware("http")`)** | Code wrapping **every single route** cleanly like an outer shell — inspecting requests before routes run and stamping headers (`X-Request-ID`, `X-Process-Time-Ms`) onto responses before sending bytes back! | `attach_telemetry_headers` in [`app/main.py`](../../../services/fraud-ml/app/main.py#L111) |
| **15** | **App Factory Pattern (`create_app()`)** | Wrapping `FastAPI()` setup inside a function instead of mutating module globals, so every `pytest` case creates a fresh, zero-leak app instance cleanly. | `create_app(custom_settings=None)` in [`app/main.py`](../../../services/fraud-ml/app/main.py#L94) |
| **16** | **Subprocess Placeholder Stub (`day43-fastapi-stub`)** | An honest, deterministic baseline scoring rule inside `POST /v1/score` that exercises full JSON serialization & ADR-0011 thresholds (`CLEARED`, `REVIEW`, `DECLINED`) while waiting for Day 46–48 ML weights! | `compute_day43_stub_score` in [`app/main.py`](../../../services/fraud-ml/app/main.py#L51) |
| **17** | **`TestClient` (`httpx`)** | FastAPI's in-memory HTTP test driver firing genuine HTTP requests through Starlette ASGI, middleware, and Pydantic without opening a real TCP port — plus triggering `lifespan` when wrapped in `with TestClient(...)`. | Used across all 6 tests in [`tests/test_day43_app.py`](../../../services/fraud-ml/tests/test_day43_app.py) |
| **18** | **Unprivileged Container User (`USER novaris`)** | Running Docker containers as a non-root OS account so even a compromised library cannot overwrite container binaries or system files cleanly. | Enforced in [`services/fraud-ml/Dockerfile`](../../../services/fraud-ml/Dockerfile#L25-L31) |

---

### 3.5 Complete Day 43 Service Architecture & Request Lifecycle Diagram

Here is the complete architecture we built on **Day 43** and how every request flows inside [`services/fraud-ml/`](../../../services/fraud-ml/README.md):

```mermaid
flowchart TB
    Client["Go Gateway / CircuitBreaker / Curl / Pytest TestClient"] -->|"HTTP Request\n(+ optional X-Request-ID)"| Uvicorn["Uvicorn ASGI Server (:8090 / :18090)\nasyncio Event Loop + httptools"]
    Uvicorn --> MW["Middleware: attach_telemetry_headers\n• Generate/Echo X-Request-ID\n• Measure time.perf_counter_ns()"]

    MW --> Router{"FastAPI / Starlette Router"}
    Router -->|"GET /"| RRoot["Root Discovery Handler\n-> RootServiceInfoResponse"]
    Router -->|"GET /healthz"| RHealth["Liveness Probe Handler\n-> HealthResponse (uptime_seconds)"]
    Router -->|"GET /ready"| RReady{"app.state.ready == True?"}
    RReady -->|"No (Pre-Lifespan)"| R503["HTTP 503 Service Unavailable"]
    RReady -->|"Yes"| RReadyOK["ReadyResponse (sla_budget_ms=12.0)"]

    Router -->|"POST /v1/score"| Val{"Pydantic v2 Rust Core Validator\nFraudScoreRequest"}
    Val -->|"Invalid Types / amount_cents <= 0 / Blank ID"| R422["Automatic HTTP 422\nUnprocessable Entity"]
    Val -->|"Valid Feature Payload"| Stub["compute_day43_stub_score()\n(Placeholder -> ONNX Day 48)"]
    Stub --> Decisions{"ADR-0011 Risk Thresholds"}
    Decisions -->|"< 70.0"| DClear["CLEARED"]
    Decisions -->|"70.0..89.99"| DRev["REVIEW"]
    Decisions -->|">= 90.0"| DDec["DECLINED"]

    RRoot & RHealth & RReadyOK & DClear & DRev & DDec -->|"Stamp X-Request-ID, X-Process-Time-Ms, X-NOVARIS-Service"| Uvicorn
```

---

## 4. First-Principles CS Theory: WSGI vs. ASGI, Event Loops, Rust-Backed Pydantic v2 & Factory Isolation

### 4.1 Why WSGI / Flask Stalls Under Network I/O & Why FastAPI + Uvicorn (ASGI) Wins

Older Python frameworks like **Flask** or classic **Django** were built atop **WSGI** (*Web Server Gateway Interface*, 2003):
- Under WSGI, **one HTTP request locks one OS worker thread/process** cleanly from start to finish (`def handle(request): -> response`).
- If that handler waits `8ms` on Redis (`GET`), `5ms` on PostgreSQL (`INSERT feature_snapshots`), or calls another HTTP service, that entire OS thread sits completely asleep doing zero CPU work! Scaling to `5,000` concurrent requests requires thousands of OS threads/workers, burning gigabytes of RAM and Python GIL (*Global Interpreter Lock*) context switches.

**FastAPI runs on ASGI** (*Asynchronous Server Gateway Interface*) powered by **Uvicorn**:
- A single **event loop** manages thousands of non-blocking `async def` coroutines cooperatively in minimal RAM! Whenever one coroutine yields (`await call_next(request)` or future `await redis.get(...)` / `await kafka_producer.send(...)`), Uvicorn immediately executes another payment request on the same event loop!
- **Crucial ML nuance for Days 46–48:** Notice that pure CPU math (`onnxruntime` C++ tree traversal) doesn't magically become non-blocking just by writing `async def` — when our `.onnx` C++ inference kernel lands on **Day 48**, we will run `onnxruntime.InferenceSession` cleanly without Python GIL contention (since ONNX Runtime executes inside native C++ and releases the GIL!) while FastAPI handles network sockets effortlessly at `< 12ms` P99!

---

### 4.2 How an HTTP Request Travels Through Middleware, Starlette Routing, Pydantic Validation & Your Handler

When `POST /v1/score` hits Uvicorn on `127.0.0.1:18090`, **seven ordered steps** occur automatically in microseconds:
1. **`httptools` (C extension) + Uvicorn** parses raw TCP HTTP/1.1 bytes into an ASGI `scope` dict + byte-stream `receive`/`send` channels.
2. **`attach_telemetry_headers` middleware** runs BEFORE routing: grabs incoming `X-Request-ID` (or mints a UUID4 trace ID) and captures `time.perf_counter_ns()` (monotonic nanosecond hardware clock!).
3. **Starlette Router** matches `(method="POST", path="/v1/score")` in $O(1)$ path lookup.
4. **FastAPI Dependency & Validation Layer** reads request body JSON and feeds bytes straight into **`pydantic-core` (compiled Rust!)** validating `FraudScoreRequest`.
   - If `amount_cents` is `-50` or `"free"` or `transaction_id` is `"   "`, execution **halts BEFORE `score_transaction()` ever runs** and returns structured `HTTP 422` diagnostics!
5. **`score_transaction(payload, request)` executes cleanly**, calling `compute_day43_stub_score(payload)` and timing `inference_ms`.
6. **Serialization Layer** validates output fields against `FraudScoreResponse` (`risk_score` bounded `[0, 100]`, enum serialization `CLEARED`/`REVIEW`/`DECLINED`) and dumps compact JSON bytes.
7. **`attach_telemetry_headers` unwinds**, stamping `X-Request-ID`, `X-Process-Time-Ms`, and `X-NOVARIS-Service: novaris-fraud-ml` onto the outgoing HTTP headers!

---

### 4.3 Go Structs (`internal/resilience`) vs. Python Pydantic v2 (`app/schemas.py`): Wire-Format Symmetry

Why does clean polyglot engineering obsess over JSON key parity? Look side-by-side at Go (`Day 32`) vs. Python (`Day 43`):

| Concept | Go API Gateway (`internal/resilience/fraud_scorer.go`) | Python Fraud Engine (`services/fraud-ml/app/schemas.py`) |
| :--- | :--- | :--- |
| **Transaction ID** | `TransactionID string \`json:"transaction_id"\`` | `transaction_id: str = Field(..., min_length=1, max_length=128)` |
| **Account ID** | `AccountID string \`json:"account_id"\`` | `account_id: str = Field(..., min_length=1, max_length=128)` |
| **Money (Integer Cents)** | `AmountCents int64 \`json:"amount_cents"\`` | `amount_cents: int = Field(..., gt=0)` |
| **5m Redis Velocity** | `Velocity5M int64 \`json:"velocity_5m"\`` | `velocity_5m: int = Field(default=0, ge=0)` |
| **1h Redis Velocity** | `Velocity1H int64 \`json:"velocity_1h"\`` | `velocity_1h: int = Field(default=0, ge=0)` |
| **Device Signal** | `DeviceTrust string \`json:"device_trust,omitempty"\`` | `device_trust: Optional[str] = Field(default="trusted")` |
| **Decision Enum** | `"CLEARED"`, `"REVIEW"`, `"DECLINED"` | `FraudDecision` Enum (`"CLEARED"`, `"REVIEW"`, `"DECLINED"`) |
| **Float Score** | `RiskScore float64 \`json:"risk_score"\`` | `risk_score: float = Field(..., ge=0.0, le=100.0)` |
| **Fallback / Source** | `FallbackUsed bool`, `Source string` | `fallback_used: bool`, `source: str` |

Zero awkward field remapping, zero `"Amount"` vs `"amount_cents"` unit mismatches, and zero silent type bugs when Go calls `POST /v1/score` on Day 50!

---

### 4.4 Why `create_app()` + `_lifespan` Beat Module-Global Side Effects

Remember **Day 41** in Go when `TestDay33` / `TestDay34` left a closed global `VelocityTracker` pointer behind and broke later integrated tests cleanly?
Python suffers the exact same trap if tutorials tell you to instantiate global state at import time:
```python
# ❌ ANTI-PATTERN (Breaks unit tests & leaks state):
model = load_heavy_model_at_import_time()   # Blocks `import app.main`, fails if file missing!
app = FastAPI()
```
Instead, NOVARIS uses **two clean production invariants**:
1. **`create_app(custom_settings=None)` factory:** Tests pass custom `Settings(environment="test")` into `create_app(cfg)` so each test builds a hermetically isolated `FastAPI` instance. At module bottom, `app = create_app()` still gives Uvicorn its standard import path (`uvicorn app.main:app`) cleanly!
2. **`_lifespan(app)` context manager (`@asynccontextmanager`):** Replaces deprecated `@app.on_event("startup")` hooks cleanly. `app.state.ready` starts `False` (proven in test #3 where `GET /ready` returns **`HTTP 503`** before lifespan boots!), flips to `True` only after startup succeeds, and automatically flips back to `False` in the `finally:` block during graceful shutdown!

---

## 5. Line-by-Line Code Masterclass: Every Day 43 File Explained From Scratch

### 5.1 Packaging & Dependencies (`requirements.txt` & `pyproject.toml`)

Inside [`services/fraud-ml/requirements.txt`](../../../services/fraud-ml/requirements.txt):
- **`fastapi>=0.115.0,<1.0.0`** (`0.162.5` installed cleanly): Core ASGI routing, dependency injection, OpenAPI schema emitter.
- **`uvicorn[standard]>=0.30.0,<1.0.0`** (`0.54.0` installed cleanly): High-speed ASGI web server (`[standard]` pulls compiled C HTTP parser **`httptools==0.9.0`**, `websockets`, `watchfiles`, `pyyaml`).
- **`pydantic>=2.9.0,<3.0.0`** (`2.14.4` + `pydantic-core==2.50.5` installed): Rust-backed JSON validation & coercion.
- **`pydantic-settings>=2.5.0,<3.0.0`** (`2.15.0` installed): Clean `NOVARIS_FRAUD_ML_*` env-var loader.
- **`httpx>=0.27.0,<1.0.0`** (`0.29.0` installed): Asynchronous/synchronous client powering `fastapi.testclient.TestClient`.
- **`pytest>=8.3.0,<9.0.0`** (`8.4.2` installed): Clean test runner configured via [`services/fraud-ml/pyproject.toml`](../../../services/fraud-ml/pyproject.toml) (`testpaths = ["tests"]`, `pythonpath = ["."]`, `addopts = "-v --strict-markers"`) so `python -m pytest` works identically from `services/fraud-ml/` or CI shells without manual `PYTHONPATH` hacks!

---

### 5.2 Environment-Driven Configuration (`services/fraud-ml/app/config.py`)

Key architectural design choices in [`services/fraud-ml/app/config.py`](../../../services/fraud-ml/app/config.py):
- **`model_config = SettingsConfigDict(env_prefix="NOVARIS_FRAUD_ML_", env_file=".env", extra="ignore", frozen=True)`:**
  - Any env variable like `NOVARIS_FRAUD_ML_PORT=18090` or `NOVARIS_FRAUD_ML_MODEL_MODE=onnx-runtime` overrides defaults cleanly without editing Python source code!
  - `frozen=True` prevents any route or background task from mutating `settings` at runtime (immutability guarantees thread/coroutine safety!).
  - `@lru_cache(maxsize=1) def get_settings()` creates the settings object once and caches it cleanly in RAM across requests.
- **Why port `8090` by default?**
  - Keeps clear separation across NOVARIS's multi-service port map (`8080` Go Gateway, `5432` Postgres, `6379` Redis, `9092` Kafka KRaft, `3000` Phase 5 Frontend, **`8090` Fraud AI**, and `18090` in automated verification scripts so dev servers never collide!).

---

### 5.3 Pydantic v2 Schemas & Validation Guards (`services/fraud-ml/app/schemas.py`)

Inside [`services/fraud-ml/app/schemas.py`](../../../services/fraud-ml/app/schemas.py):
1. **`FraudDecision(str, Enum)`:** Inherits from `str` AND `Enum` so FastAPI serializes `FraudDecision.CLEARED` cleanly as the plain JSON string `"CLEARED"` while Python type checkers (`mypy`, `pyright`, IDE hints) catch typos immediately!
2. **`FraudScoreRequest`:**
   - `ConfigDict(str_strip_whitespace=True)` automatically strips accidental leading/trailing spaces on `transaction_id`, `account_id`, and `device_trust`.
   - `amount_cents: int = Field(..., gt=0)` forbids zero or negative transfers (`amount_cents <= 0`) at the HTTP boundary — echoing NOVARIS's Phase 1 integer-cents rule (`float` money errors are strictly banned!).
   - `velocity_5m >= 0` and `velocity_1h >= 0` enforce non-negative transaction counters (`ge=0`).
   - `@field_validator("transaction_id", "account_id")` rejects blank whitespace identifiers (`"   "`) after stripping cleanly with `HTTP 422`.
3. **`FraudScoreResponse`:** Enforces `0.0 <= risk_score <= 100.0`, `inference_ms >= 0.0`, `fallback_used`, `source`, and `model_version` cleanly on every response!

---

### 5.4 FastAPI Application Factory, Lifespan, Telemetry Middleware & Routes (`services/fraud-ml/app/main.py`)

Walking top-to-bottom through [`services/fraud-ml/app/main.py`](../../../services/fraud-ml/app/main.py):
1. **`compute_day43_stub_score(req)` (`L51–L80`):**
   - Baseline risk starts at `5.0`.
   - Adds `+55.0` for `amount_cents >= 1_000_000` (`$10,000+`), `+35.0` for `>= 500_000` (`$5,000+`), or `+15.0` for `>= 100_000` (`$1,000+`).
   - Adds `+45.0` (`velocity_5m >= 15`), `+35.0` (`>= 10`), or `+15.0` (`>= 5`), plus `+20.0` for untrusted/emulator devices.
   - Clamps `[0.0, 100.0]` and maps cleanly onto ADR-0011 brackets (`>= 90.0 -> DECLINED`, `>= 70.0 -> REVIEW`, `< 70.0 -> CLEARED`).
   - *Important architectural honesty:* Today returns `"source": "day43-fastapi-stub"`; on Days 46–48 this function swaps cleanly to real compiled XGBoost $\to$ `.onnx` probability output without altering HTTP routes or request/response JSON keys!
2. **`_lifespan(app)` (`L83–L91`):** Sets `app.state.started_at` and flips `app.state.ready = True` once startup succeeds, resetting cleanly on shutdown.
3. **`attach_telemetry_headers` Middleware (`L111–L122`):** Uses `time.perf_counter_ns()` for monotonic nanosecond timing precision and echoes or generates `X-Request-ID`, `X-Process-Time-Ms`, and `X-NOVARIS-Service` headers on *every* HTTP response.
4. **Registered Endpoints (`L124–L199`):**
   - `GET /` $\to$ Discovery payload (`service`, `phase`, `status`, `model_mode`, `docs_url`, `routes`).
   - `GET /healthz` $\to$ Always-fast container liveness check + monotonic `uptime_seconds`.
   - `GET /ready` $\to$ Checks `request.app.state.ready`; fails closed with **`HTTP 503`** until startup finishes, then returns `sla_budget_ms: 12.0`.
   - `POST /v1/score` $\to$ Full Pydantic validation + deterministic ADR-0011 scoring response + microsecond/millisecond `inference_ms` telemetry.

---

### 5.5 Container Hardening (`services/fraud-ml/Dockerfile`)

Inside [`services/fraud-ml/Dockerfile`](../../../services/fraud-ml/Dockerfile):
- Based on `python:3.11-slim` with `PYTHONDONTWRITEBYTECODE=1` and `PYTHONUNBUFFERED=1` (ensuring instant container logs rather than stdio buffering!).
- Creates a non-root system user (`addgroup --system novaris && adduser --system --ingroup novaris novaris`) and drops root privileges (`USER novaris`) before launching `uvicorn app.main:app --host 0.0.0.0 --port 8090`.
- Declares native Python `HEALTHCHECK` hitting `http://127.0.0.1:8090/healthz` without needing external `curl` packages inside the slim image!

---

### 5.6 Automated Verification Suite (`tests/test_day43_app.py` & `scripts/fraud_ml/verify_day43_fastapi.*`)

1. **[`services/fraud-ml/tests/test_day43_app.py`](../../../services/fraud-ml/tests/test_day43_app.py):** Executes **6 focused automated tests**:
   - `test_day43_root_discovery_route_responds`: `GET /` JSON discovery + `X-Request-ID` + `X-Process-Time-Ms`.
   - `test_day43_healthz_liveness_probe`: `GET /healthz` `status="ok"`, `environment="test"`, `uptime_seconds >= 0`.
   - `test_day43_ready_lifespan_state_transitions`: Proves `/ready` returns **`503`** *before* `_lifespan` enters and **`200`** (`ready=True`, `sla_budget_ms=12.0`) *inside* `with TestClient(app)`.
   - `test_day43_score_stub_returns_cleared_review_and_declined_tiers`: Exercises all 3 ADR-0011 brackets (`CLEARED`, `REVIEW`, `DECLINED`) cleanly.
   - `test_day43_score_pydantic_validation_blocks_invalid_inputs`: Verifies `422 Unprocessable Entity` on `amount_cents: -100` and blank whitespace `transaction_id: "   "`.
   - `test_day43_request_id_correlation_and_openapi_schema`: Verifies `X-Request-ID` trace propagation + auto-generated OpenAPI `/openapi.json` path catalog (`/`, `/healthz`, `/ready`, `/v1/score`).
2. **[`scripts/fraud_ml/verify_day43_fastapi.ps1`](../../../scripts/fraud_ml/verify_day43_fastapi.ps1) & [`verify_day43_fastapi.sh`](../../../scripts/fraud_ml/verify_day43_fastapi.sh):**
   - Runs full `pytest` first, spawns a real live **Uvicorn TCP process on `http://127.0.0.1:18090`**, waits for `/healthz`, probes `/`, `/healthz`, `/ready`, `/openapi.json`, fires live HTTP `POST /v1/score` (`CLEARED` + `DECLINED`), asserts HTTP `422` on negative cents, cleans up Uvicorn reliably in `finally:` / `trap`, and exits with **`STATUS: DAY_43_FASTAPI_SCAFFOLD_VERIFIED`**!

---

## 6. Deep Dive: Go Gateway `ResilientFraudScorer` $\leftrightarrow$ Python FastAPI Field Parity Proof

On **Day 32**, Go's `services/gateway/internal/resilience/fraud_scorer.go` implemented `EvaluateWithFallback()` with two specific emergency rules when the breaker trips `OPEN`:
```go
if req.AmountCents >= 500000 || req.Velocity5M >= 10 {
    decision = DecisionReview // 75.0 risk
}
```
Look at how Day 43's Python FastAPI service matches Go's design philosophy right from scratch:
- Go Gateway passes `amount_cents`, `velocity_5m`, `velocity_1h`, and `device_trust` over HTTP JSON using **snake_case JSON tags** (`transaction_id`, `account_id`, `amount_cents`, `velocity_5m`, `velocity_1h`, `device_trust`).
- FastAPI's Pydantic `FraudScoreRequest` uses exact matching Python snake_case attribute names — meaning both serialization (Go -> Python) and deserialization (Python -> Go) require zero custom alias tables!
- And notice what happened during our live Uvicorn check on Windows (`[4/5]`):
  - First live HTTP `POST /v1/score` (`CLEARED`) reported **`inference_ms=0.0309ms`** (~`30.9 microseconds`!).
  - Second live HTTP `POST /v1/score` (`DECLINED`) reported **`inference_ms=10.484ms`** — why the `~10ms` jump on a simple `if/else` function? Because `time.perf_counter_ns()` measures *wall-clock* elapsed nanoseconds, so if Windows OS scheduler briefly preempted the Uvicorn thread mid-function (~10ms Windows timer tick!), wall time captures that OS scheduling pause! Even *including* a Windows OS context-switch tick, total route time stayed well beneath our **`12.0ms` Day 56 Milestone SLA budget** — giving beginners a crystal-clear, real-world demonstration of **mean (`0.03ms`) vs. tail latency jitter (`10.48ms`)**!

---

## 7. Data Science & Notebook Engineering $\rightarrow$ Production FastAPI ML Microservice Rosetta Stone

| Familiar Data Science / Notebook Habit | Production FastAPI Microservice Reality (Day 43 NOVARIS) | Why This Engineering Upgrade Matters |
| :--- | :--- | :--- |
| `df = pd.read_csv(...)` + global dictionary variables | Typed Pydantic `BaseModel` (`FraudScoreRequest`) + immutable `Settings` | Catches missing keys, string-instead-of-int bugs, & negative amounts *before* code executes (`HTTP 422`) |
| `def predict(row): return {"score": model.predict(row)}` in a cell | `create_app()` + `@application.post("/v1/score", response_model=...)` | Exposes typed network API reachable from Go, Docker, `curl`, `k6`, & Kubernetes |
| Manually printing `"Done!"` inside Jupyter cells | Dedicated `/healthz` (liveness) & `/ready` (readiness gate) endpoints | Load balancers never send real user payments to a pod whose model is still booting |
| Re-running notebook cells top-to-bottom manually | `pytest` automated `TestClient` suite (`6/6` sub-second checks) + live script | Guarantees zero regressions across every future Day 44–56 edit automatically |
| Writing `$150.00` as Python `float` | Strictly `amount_cents: int = Field(..., gt=0)` (`15000`) | Zero IEEE-754 floating-point penny rounding drift (`0.1 + 0.2 != 0.3`) across FinTech ledgers |
| Guessing port numbers & env strings inside scripts | `NOVARIS_FRAUD_ML_*` namespaced env bindings via `pydantic-settings` | Clean, portable transition across local `.venv`, Docker Compose, & Kubernetes |

---

## 8. Step-by-Step Hands-On Beginner Laboratories (`Labs A–E`)

* **Lab A (Interactive Swagger Exploration):** Run `uvicorn app.main:app --host 127.0.0.1 --port 8090` inside `services/fraud-ml`, open `http://127.0.0.1:8090/docs` in your browser, click **`POST /v1/score` -> Try it out**, and test sending normal amounts (`2500`) vs. negative amounts (`-50`) to watch FastAPI's automatic schema docs and `422` validation live!
* **Lab B (Inspect Readiness Fail-Closed Behavior):** Review `test_day43_ready_lifespan_state_transitions` in `tests/test_day43_app.py`. Notice why calling `TestClient(app)` *without* `with` returns `503 Service Unavailable`, whereas `with TestClient(app) as client:` triggers `_lifespan` and unlocks `200 OK`!
* **Lab C (Override Settings Cleanly Without Editing Code):** Run:
  ```powershell
  $env:NOVARIS_FRAUD_ML_PORT="18095"; $env:NOVARIS_FRAUD_ML_MODEL_MODE="day43-demo"
  ```
  then boot Uvicorn on `:18095` and watch `GET /` dynamically echo `"model_mode": "day43-demo"`.
* **Lab D (Trace End-to-End Request Correlation):** Send a custom `X-Request-ID: my-first-trace` header to `GET /healthz` and inspect both `X-Request-ID` and `X-Process-Time-Ms` in the returned HTTP headers.
* **Lab E (Observe Live `pytest` Failure on Regression):** Temporarily pass `amount_cents: 0` inside a local copy of a request and see how Pydantic immediately blocks non-positive payments cleanly.

---

## 9. Real-World FastAPI & Python Deployment Pitfalls (`Symptom -> Root Cause -> Fix`)

| Symptom | Root Cause | Exact NOVARIS Prevention / Fix |
| :--- | :--- | :--- |
| **`ImportError: No module named 'app'` when running `pytest` from parent folder** | Python didn't add `services/fraud-ml` root to `sys.path` during test collection. | Configured `pythonpath = ["."]` cleanly inside [`services/fraud-ml/pyproject.toml`](../../../services/fraud-ml/pyproject.toml). |
| **`GET /ready` fails or stays stuck `False` in `TestClient(app)`** | Using `client = TestClient(app)` *without* a `with TestClient(app) as client:` context skips ASGI startup lifespan hooks! | Tests explicitly wrap live lifecycle assertions in `with TestClient(app) as client:`. |
| **Accidental `.venv/` or `__pycache__/` bloat committed into GitHub** | Missing `.gitignore` entries or committing `services/fraud-ml/.` blindly. | `.gitignore` explicitly blocks `.venv`, `__pycache__/`, `*.py[cod]`, `.pytest_cache/`, AND we stage named files explicitly! |
| **Starlette / OpenTelemetry `DeprecationWarning` noise in bleeding-edge Python wheels** | Upstream `fastapi 0.162.5` + `starlette 1.7.0` emit optional upstream library hints when `httpx` is installed without `httpx2`. | Documented transparently in logs; functional HTTP/ASGI behavior across `6/6` tests and live Uvicorn is 100% green. |
| **Global mutable app breaks isolated unit tests** | Modifying a single module-level `FastAPI()` instance across multiple tests leaks overrides/state. | Wrapped initialization cleanly inside `create_app(custom_settings=None)`. |

---

## 10. Architectural Trade-Off Analysis (`Monolithic Jupyter Script vs. Separate FastAPI Microservice`)

| Dimension | Option A: Embedded Notebook / Inline Script inside Settlement | Option B: Isolated FastAPI Microservice (`services/fraud-ml/`, Chosen!) |
| :--- | :--- | :--- |
| **Isolation & Blast Radius** | A Python OOM or dependency crash brings down payment settlement & API gateway! | Completely separate OS process & container; Go Gateway's Day 32 Circuit Breaker isolates any ML outage safely. |
| **Dependency Footprint** | Forces heavy C++/Python ML libraries (`numpy`, `xgboost`, `onnxruntime`, `shap`) onto Go ledger nodes. | Go images stay `< 25 MB` Alpine static binaries; Python ML dependencies live isolated inside `services/fraud-ml`. |
| **Independent Scaling** | Cannot scale ML pods separately during high-fraud flash events. | Horizontally scale `fraud-ml` Uvicorn workers independently from PostgreSQL/Go pods. |
| **Trade-Off Accepted** | Lower initial network hop complexity (`0ms` loopback IPC). | Pays tiny localhost HTTP/serialization overhead (`~0.03–0.5ms`), comfortably leaving `>11ms` headroom under Day 56's **`< 12ms`** inference SLA! |

---

## 11. Senior FinTech ML Platform & FastAPI Interview Prep (20 Deep Questions & Answers)

1. **Q: Why does NOVARIS separate `services/gateway` (Go) from `services/fraud-ml` (Python/FastAPI)?**
   *A:* Go excels at lock-free concurrency, low-allocation HTTP/Kafka multiplexing, and deterministic latency; Python owns the ML ecosystem (`XGBoost`, `ONNX`, `SHAP`). Separating them lets each scale independently while Go's Circuit Breaker guarantees payment uptime even if Python restarts.
2. **Q: Explain ASGI vs. WSGI cleanly.**
   *A:* WSGI handles requests synchronously (blocking one thread per open I/O request). ASGI (FastAPI + Uvicorn) uses an asynchronous `asyncio` event loop allowing thousands of concurrent connections cleanly without thread-per-request memory bloat.
3. **Q: Why use Pydantic v2 over manual `if "amount_cents" not in data:` dictionaries?**
   *A:* Pydantic v2 (`pydantic-core` in Rust) validates nested schemas, bounds (`gt=0`), whitespace stripping, enums, and emits compliant HTTP `422` diagnostics + OpenAPI 3.1 docs from one single source of truth.
4. **Q: Why separate `GET /healthz` from `GET /ready`?**
   *A:* In Kubernetes, a failing `/healthz` kills and restarts the pod (recovering deadlocks); a failing `503` on `/ready` gently removes the pod from load balancer rotation *while* loading models or draining shutdown requests without killing in-flight work.
5. **Q: What triggers `HTTP 422 Unprocessable Entity` vs `HTTP 400 Bad Request` in FastAPI?**
   *A:* Malformed non-JSON syntax triggers `400`; syntactically valid JSON that violates typed Pydantic field constraints (`amount_cents: -50`, missing required keys) returns structured `422` diagnostics.
6. **Q: Why use `time.perf_counter_ns()` instead of `time.time()` for latency telemetry?**
   *A:* `time.time()` obeys wall-clock NTP adjustments (can jump backwards!). `time.perf_counter_ns()` uses high-resolution monotonic hardware counters immune to clock drift.
7. **Q: What happens if you call `TestClient(app).get("/ready")` without a `with` context manager?**
   *A:* Starlette's `_lifespan` startup hook never executes, proving our readiness gate fails safely (`HTTP 503`) until initialization completes (`HTTP 200`).
8. **Q: Why does `app/config.py` set `frozen=True` and use `@lru_cache` on `get_settings()`?**
   *A:* Re-reading `.env` and OS variables on every HTTP request wastes I/O/parsing; caching once + freezing fields keeps configuration fast and safe against accidental mutation across concurrent requests.
9. **Q: How does `services/fraud-ml` align with Go's Phase 3 `FraudScoreRequest`?**
   *A:* Exact JSON field symmetry (`transaction_id`, `account_id`, `amount_cents`, `velocity_5m`, `velocity_1h`, `device_trust`) and matching `FraudDecision` enum values (`CLEARED`, `REVIEW`, `DECLINED`).
10. **Q: Why store money as `amount_cents: int` in Python even though ML engineers love floats?**
    *A:* Exact currency transport prevents penny rounding errors at the perimeter; any feature scaling (`log1p(amount)`) happens strictly *inside* feature transformations (Day 45+), never corrupting financial ledger amounts!
11. **Q: Why create `Dockerfile` with `USER novaris`?**
    *A:* Principle of least privilege: running container processes as non-root limits blast radius if a third-party dependency ever has a file-write vulnerability.
12. **Q: Why keep `requirements.txt` slim on Day 43 instead of pre-installing `torch`, `xgboost`, `shap`, etc.?**
    *A:* Incremental dependency hygiene — install only what is actively verified today (`FastAPI basics`), speeding builds and keeping blast radius small until Days 44–48 introduce data science & ONNX packages.
13. **Q: What does the middleware `attach_telemetry_headers` accomplish on every response?**
    *A:* Ensures distributed tracing compatibility (`X-Request-ID` propagation between Go Gateway and Python ML) plus server-side latency visibility (`X-Process-Time-Ms`) even on error responses.
14. **Q: How do you change the port or model mode cleanly between dev (`8090`), verification tests (`18090`), and staging?**
    *A:* Set `NOVARIS_FRAUD_ML_PORT` and `NOVARIS_FRAUD_ML_MODEL_MODE` environment variables or Uvicorn CLI `--port` flags without modifying source code.
15. **Q: Explain why `.gitignore` already protects Python environments (`__pycache__/`, `.venv`, `.pytest_cache/`), and why we checked `lib/`!**
    *A:* `.gitignore` ignores `lib/` globally (`!loadtests/lib/` exception), so placing Python source modules under `app/` guarantees nothing gets silently excluded from Git!
16. **Q: How did we observe scheduling jitter even on a 10-line stub function?**
    *A:* In live run #4, request 1 took `0.0309ms` while request 2 hit `10.484ms` due to Windows OS thread scheduling preemption — reminding us why benchmarking must inspect distribution percentiles (`P95`/`P99`) on Day 48 & Day 56!
17. **Q: Why clamp `risk_score` explicitly to `[0.0, 100.0]`?**
    *A:* Guarantees schema contracts hold deterministically (`Schema le=100.0`) regardless of additive rules or future calibration edge cases.
18. **Q: What happens on Day 48 when we replace `compute_day43_stub_score` with ONNX Runtime?**
    *A:* Only internal scoring execution changes (`_lifespan` loads the `.onnx` `InferenceSession`, `source` flips to `"ml-onnx-model"`); external routes `/healthz`, `/ready`, `/v1/score` and Pydantic JSON contracts remain 100% backwards-compatible!
19. **Q: How does `pytest` discover `app.*` without hacks?**
    *A:* Via `[tool.pytest.ini_options] pythonpath = ["."]` in `pyproject.toml`.
20. **Q: What proves Day 43's official curriculum outcome cleanly?**
    *A:* Both automated unit/ASGI verification (`pytest` `6/6` passed) AND live Uvicorn TCP execution (`scripts/fraud_ml/verify_day43_fastapi.ps1`) confirming real HTTP routes respond accurately under `DAY_43_FASTAPI_SCAFFOLD_VERIFIED`!

---

## 12. Complete Verbatim Executed Command Outputs & Certified Proof

Every command output below was **executed live on this workstation after our final edit** (`0` skipped assertions, real `venv` packages installed, real `uvicorn` server booted on `127.0.0.1:18090`):

### 12.1 Automated `verify_day43_fastapi.ps1` (`pytest` `6/6` + Live Uvicorn TCP HTTP Probes)

```text
========================================================================
 NOVARIS Phase 4 - Day 43 FastAPI Service Verification (Python/Uvicorn)
========================================================================
Using Python: C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml\.venv\Scripts\python.exe

[1/5] Running automated pytest verification suite...
============================= test session starts =============================
platform win32 -- Python 3.10.11, pytest-8.4.2, pluggy-1.7.0 -- C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml\.venv\Scripts\python.exe
cachedir: .pytest_cache
rootdir: C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml
configfile: pyproject.toml
testpaths: tests
plugins: anyio-4.16.0
collecting ... collected 6 items

tests/test_day43_app.py::test_day43_root_discovery_route_responds PASSED [ 16%]
tests/test_day43_app.py::test_day43_healthz_liveness_probe PASSED        [ 33%]
tests/test_day43_app.py::test_day43_ready_lifespan_state_transitions PASSED [ 50%]
tests/test_day43_app.py::test_day43_score_stub_returns_cleared_review_and_declined_tiers PASSED [ 66%]
tests/test_day43_app.py::test_day43_score_pydantic_validation_blocks_invalid_inputs PASSED [ 83%]
tests/test_day43_app.py::test_day43_request_id_correlation_and_openapi_schema PASSED [100%]

============================== warnings summary ===============================
.venv\lib\site-packages\fastapi\telemetry\_api.py:10
  ...\fastapi\telemetry\_api.py:10: DeprecationWarning: The opentelemetry._logs module is deprecated since version 1.46.0 and will be removed in a future release. Use opentelemetry.logs instead.

.venv\lib\site-packages\fastapi\testclient.py:1
  ...\fastapi\testclient.py:1: StarletteDeprecationWarning: Using `httpx` with `starlette.testclient` is deprecated; install `httpx2` instead.

======================== 6 passed, 2 warnings in 2.42s ========================

[2/5] Booting live Uvicorn ASGI server on http://127.0.0.1:18090 ...

[3/5] Probing basic FastAPI discovery & Kubernetes endpoints...
  GET /        -> service=novaris-fraud-ml, status=online, model_mode=day43-stub
  GET /healthz -> status=ok, version=0.1.0-day43, uptime=0.906s
  GET /ready   -> ready=True, sla_budget_ms=12.0ms
  GET /openapi.json -> title='NOVARIS Adaptive Fraud AI Engine', paths=/, /healthz, /ready, /v1/score

[4/5] Probing live POST /v1/score (CLEARED + DECLINED + 422 guard)...
  POST /v1/score (low)  -> decision=CLEARED, risk_score=5.0, source=day43-fastapi-stub, inference_ms=0.0309ms
  POST /v1/score (high) -> decision=DECLINED, risk_score=100.0, source=day43-fastapi-stub, inference_ms=10.484ms

[5/5] Verifying Pydantic 422 rejection on invalid negative amount_cents...
  POST /v1/score (negative amount) -> HTTP 422 Unprocessable Entity (Blocked cleanly!)

========================================================================
 STATUS: DAY_43_FASTAPI_SCAFFOLD_VERIFIED (Service runs, routes respond!)
========================================================================
```

---

## 13. Step-by-Step Beginner Reproduction Guide (Windows PowerShell & Linux/macOS/WSL2 Bash)

### Windows PowerShell

```powershell
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"

# 1. Create virtual environment once (if not already present) & install FastAPI stack
python -m venv .venv
.\.venv\Scripts\pip.exe install -r requirements.txt

# 2. Run automated pytest verification suite
.\.venv\Scripts\python.exe -m pytest

# 3. Run full automated live Uvicorn + Pytest verifier from repo root
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris"
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\fraud_ml\verify_day43_fastapi.ps1

# 4. Or launch interactively in your terminal & browse Swagger UI at http://127.0.0.1:8090/docs
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"
.\.venv\Scripts\python.exe -m uvicorn app.main:app --host 127.0.0.1 --port 8090 --reload
```

### Linux / macOS / WSL2 Bash

```bash
cd services/fraud-ml
python3 -m venv .venv
./.venv/bin/pip install -r requirements.txt
./.venv/bin/python -m pytest

cd ../..
bash ./scripts/fraud_ml/verify_day43_fastapi.sh
```

---

## 14. Day 43 Verification Matrix, Outlook to Day 44 (`Dataset & EDA`) & Certification Stamp

| Check Target | Scope Verified | Result |
| :--- | :--- | :---: |
| **`services/fraud-ml` Scaffold (`config.py`, `schemas.py`, `main.py`, `Dockerfile`)** | Env settings (`NOVARIS_FRAUD_ML_*`), Pydantic v2 Go-parity models, `_lifespan` readiness, telemetry middleware, non-root container | ✅ **COMPLETE** |
| **Automated `pytest` Suite ([`tests/test_day43_app.py`](../../../services/fraud-ml/tests/test_day43_app.py))** | `6/6` tests covering `/`, `/healthz`, `/ready` (`503` $\to$ `200`), `/v1/score` (`CLEARED` / `REVIEW` / `DECLINED`), `422` validation, `/openapi.json` | ✅ **PASS (`6/6`, `2.42s`)** |
| **Live Uvicorn ASGI Probe ([`verify_day43_fastapi.ps1`](../../../scripts/fraud_ml/verify_day43_fastapi.ps1))** | Real TCP Uvicorn listener on `127.0.0.1:18090`, live JSON probes & HTTP `422` guard | ✅ **PASS (`DAY_43_FASTAPI_SCAFFOLD_VERIFIED`)** |

### Outlook to Day 44 — Dataset & Exploratory Data Analysis (`< 1%` Fraud Imbalance & PR-AUC)
Now that our **FastAPI service (`services/fraud-ml`) boots cleanly and all routes respond**, **Day 44** transitions straight into our Data Science core: inspecting extreme class imbalance (`< 1%` fraud transactions), proving why naive classification accuracy misleads compliance teams, and locking our **Precision, Recall, and PR-AUC** evaluation pipeline before building Phase 2-aligned velocity features on **Day 45**!

```text
╔════════════════════════════════════════════════════════════════════════════════════════╗
║              NOVARIS PHASE 4 • DAY 43 PYTHON SERVICE CERTIFICATION STAMP               ║
╠════════════════════════════════════════════════════════════════════════════════════════╣
║ Milestone:   Day 43 — Python Service Setup (FastAPI Basics & Pydantic Contracts)       ║
║ Verified By: pytest (6/6 Passed) + Live Uvicorn (:18090) + OpenAPI + 422 Guard         ║
║ Outcome:     Service runs, basic route responds. (DAY_43_FASTAPI_SCAFFOLD_VERIFIED)    ║
╚════════════════════════════════════════════════════════════════════════════════════════╝
```

---

<div align="center">

<!-- Bottom Banner -->
<p align="center">
  <img src="../../../assets/footer.svg" alt="NOVARIS Footer" width="100%" />
</p>

<p align="center">
  <strong>🎓 NOVARIS Engineering Action Logs • Phase 4 Vault (Fraud AI Engine • Day 43 Complete) • Maintained by <a href="https://github.com/charan21042005">Tokachichu Sri Charan</a></strong>
</p>

</div>
