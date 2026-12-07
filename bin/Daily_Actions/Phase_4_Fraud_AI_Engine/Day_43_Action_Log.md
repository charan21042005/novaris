<div align="center">

<!-- Top Banner -->
<p align="center">
  <img src="../../../assets/banner.svg" alt="NOVARIS Banner" width="100%" />
</p>

# 🧠 NOVARIS • Engineering Action Log — DAY 43
## Python Service Setup: Standing Up the `services/fraud-ml` FastAPI + Uvicorn ASGI Microservice, Rust-Backed Pydantic v2 Contracts, Lifespan Readiness Probes & Live Verification
### Phase 4 Launch (`Week 7, Day 43`): Building NOVARIS's First Polyglot Python Microservice Socket-Compatible With Go's Certified Phase 3 Circuit Breaker Core (`Days 01–42`)

<p align="center">
  <img src="https://img.shields.io/badge/Milestone-Day_43_of_84_(Python_Service_Setup)-00E5FF?style=flat-square&logo=fastapi&logoColor=white" alt="Day 43" />
  <img src="https://img.shields.io/badge/Phase-4_of_6:_Fraud_AI_Engine-7C4DFF?style=flat-square&logo=python&logoColor=white" alt="Phase 4" />
  <img src="https://img.shields.io/badge/Level-Zero_to_Production_(Beginner_Friendly)-FFA000?style=flat-square&logo=academia&logoColor=white" alt="Level" />
  <img src="https://img.shields.io/badge/Status-VERIFIED_(100%25_Certified)-00E676?style=flat-square&logo=checkbox&logoColor=white" alt="Verified" />
  <img src="https://img.shields.io/badge/Runtime-Python_3.10.11_%2B_FastAPI_0.162.5_%2B_Uvicorn_0.54.0-3776AB?style=flat-square&logo=fastapi&logoColor=white" alt="Runtime" />
  <img src="https://img.shields.io/badge/Contracts-Pydantic_v2.14.4_(Go_CircuitBreaker_Parity)-FF6D00?style=flat-square&logo=pydantic&logoColor=white" alt="Pydantic" />
  <img src="https://img.shields.io/badge/Pytest_Suite-6%2F6_PASSED_(0.76s)-00C853?style=flat-square&logo=pytest&logoColor=white" alt="Pytest" />
  <img src="https://img.shields.io/badge/Live_Stub_Latency-0.0092ms_(CLEARED)_%2F_0.0089ms_(DECLINED)-00E676?style=flat-square&logo=speedtest&logoColor=white" alt="Latency" />
  <img src="https://img.shields.io/badge/Outcome-Service_runs%2C_basic_route_responds.-00C853?style=flat-square&logo=checkmarx&logoColor=white" alt="Outcome" />
</p>

---

</div>

> **Curriculum Specification Reference:** `NOVARIS — 84-Day Master Curriculum (Phase 4: Fraud AI Engine, Week 7, Day 43)`  
> **Topic:** `Python Service Setup` (`FastAPI basics — stand up the service that will eventually host the fraud model`)  
> **Resources & Labs:**  
> * **R1 (Resource):** *FastAPI Documentation ([`fastapi.tiangolo.com`](https://fastapi.tiangolo.com/) — Path operations, ASGI `lifespan`, Pydantic v2 `BaseModel` & `BaseSettings`, Starlette `HTTPMiddleware`, OpenAPI 3.1 `/docs`).*  
> * **L2 (Scaffold Lab):** *Scaffold [`services/fraud-ml/`](../../../services/fraud-ml/README.md) cleanly across [`app/config.py`](../../../services/fraud-ml/app/config.py), [`app/schemas.py`](../../../services/fraud-ml/app/schemas.py), [`app/main.py`](../../../services/fraud-ml/app/main.py), [`requirements.txt`](../../../services/fraud-ml/requirements.txt), [`pyproject.toml`](../../../services/fraud-ml/pyproject.toml), and [`Dockerfile`](../../../services/fraud-ml/Dockerfile) exposing `GET /`, `GET /healthz`, `GET /ready`, `GET /docs`, and `POST /v1/score`.*  
> * **L3 (Verification Lab):** *Execute the automated `pytest` suite (`tests/test_day43_app.py`) and live Uvicorn TCP verification runner ([`scripts/fraud_ml/verify_day43_fastapi.ps1`](../../../scripts/fraud_ml/verify_day43_fastapi.ps1) / [`.sh`](../../../scripts/fraud_ml/verify_day43_fastapi.sh)) proving live startup, typed JSON route responses, `HTTP 503 -> 200` lifespan transitions, telemetry headers, and `HTTP 422` validation blocking.*  
> **Outcome Certified:** **`Service runs, basic route responds.`** (`DAY_43_FASTAPI_SCAFFOLD_VERIFIED`)

---

## 📑 Master Table of Contents

1. [Preface & Executive Summary: Why Phase 4 Starts With a Production HTTP Contract Instead of a Jupyter Notebook](#1-preface--executive-summary-why-phase-4-starts-with-a-production-http-contract-instead-of-a-jupyter-notebook)
2. [From Scratch Story Bridge From Day 42 (`10x` Zero-Race Go Core) to Day 43 (Our First Polyglot Python Microservice)](#2-from-scratch-story-bridge-from-day-42-10x-zero-race-go-core-to-day-43-our-first-polyglot-python-microservice)
3. [Absolute Beginner's Computer Science Lexicon (22 Python, ASGI, FastAPI, Pydantic, HTTP & Container Terms)](#3-absolute-beginners-computer-science-lexicon-22-python-asgi-fastapi-pydantic-http--container-terms)
   - [3.5 Software Components, Verified Python Wheels & Standards Directory](#35-software-components-verified-python-wheels--standards-directory)
   - [3.6 Complete Day 43 Architecture Topology & Request Lifecycle Visuals (Mermaid)](#36-complete-day-43-architecture-topology--request-lifecycle-visuals-mermaid)
4. [First-Principles CS Theory: WSGI vs. ASGI, Async Event Loops, Rust-Compiled Pydantic v2 & Factory Isolation](#4-first-principles-cs-theory-wsgi-vs-asgi-event-loops-rust-compiled-pydantic-v2--factory-isolation)
   - [4.1 Monolithic Script vs. Networked Microservice: Why HTTP Sockets Matter](#41-monolithic-script-vs-networked-microservice-why-http-sockets-matter)
   - [4.2 WSGI (Flask/Django) Blocking Threads vs. ASGI (Uvicorn/FastAPI) Event Loops](#42-wsgi-flaskdjango-blocking-threads-vs-asgi-uvicornfastapi-event-loops)
   - [4.3 Inside Starlette + `pydantic-core`: How a Request Travels in 7 Ordered Stages](#43-inside-starlette--pydantic-core-how-a-request-travels-in-7-ordered-stages)
   - [4.4 Raw HTTP Wire Dissection (`TCP Bytes -> JSON Schema -> Telemetry Response`)](#44-raw-http-wire-dissection-tcp-bytes---json-schema---telemetry-response)
   - [4.5 Liveness (`/healthz`) vs. Readiness (`/ready`) & Why Models Must Warm Before Traffic](#45-liveness-healthz-vs-readiness-ready--why-models-must-warm-before-traffic)
   - [4.6 App Factory Isolation (`create_app()`) & Defeating Global Mutable State](#46-app-factory-isolation-create_app--defeating-global-mutable-state)
5. [Polyglot Wire Symmetry: Proving Day 32 Go `ResilientFraudScorer` Matches Day 43 FastAPI Field-for-Field](#5-polyglot-wire-symmetry-proving-day-32-go-resilientfraudscorer-matches-day-43-fastapi-field-for-field)
6. [Complete Line-by-Line Code Masterclass: Dissecting Every Day 43 File From Scratch](#6-complete-line-by-line-code-masterclass-dissecting-every-day-43-file-from-scratch)
   - [6.1 Dependency Pinning & Project Metadata (`requirements.txt` & `pyproject.toml`)](#61-dependency-pinning--project-metadata-requirementstxt--pyprojecttoml)
   - [6.2 Environment Configuration Loader (`services/fraud-ml/app/config.py`)](#62-environment-configuration-loader-servicesfraud-mlappconfigpy)
   - [6.3 Pydantic v2 Schemas & Security Guards (`services/fraud-ml/app/schemas.py`)](#63-pydantic-v2-schemas--security-guards-servicesfraud-mlappschemaspy)
   - [6.4 FastAPI Application Factory, Lifespan, Middleware & Routes (`services/fraud-ml/app/main.py`)](#64-fastapi-application-factory-lifespan-middleware--routes-servicesfraud-mlappmainpy)
   - [6.5 Hardened Container Recipe (`services/fraud-ml/Dockerfile`)](#65-hardened-container-recipe-servicesfraud-mldockerfile)
   - [6.6 Automated `pytest` Suite (`services/fraud-ml/tests/test_day43_app.py`)](#66-automated-pytest-suite-servicesfraud-mlteststest_day43_apppy)
   - [6.7 Cross-Platform Live Uvicorn Runners (`scripts/fraud_ml/verify_day43_fastapi.{ps1,sh}`)](#67-cross-platform-live-uvicorn-runners-scriptsfraud_mlverify_day43_fastapips1sh)
   - [6.8 How FastAPI Auto-Generates OpenAPI 3.1, `/docs` Swagger UI & `/redoc` From Type Hints](#68-how-fastapi-auto-generates-openapi-31-docs-swagger-ui--redoc-from-type-hints)
   - [6.9 Annotated Execution Mechanics (`main.py` Middleware, `score_transaction`, & `test_day43_app.py`)](#69-annotated-execution-mechanics-mainpy-middleware-score_transaction--test_day43_apppy)
7. [Worked End-to-End Wire & Calculation Traces (3 Risk Brackets + 2 Validation Attacks)](#7-worked-end-to-end-wire--calculation-traces-3-risk-brackets--2-validation-attacks)
   - [7.2 Memory & Latency Budget Allocation Breakdown (`0.0092ms` Today $\to$ `< 12ms` ONNX Target)](#72-memory--latency-budget-allocation-breakdown-00092ms-today---12ms-onnx-target)
8. [Data Science & Notebook Engineering $\rightarrow$ Production FastAPI Service Rosetta Stone](#8-data-science--notebook-engineering--production-fastapi-service-rosetta-stone)
   - [8.2 From Zero CS Knowledge: 15-Line Toy FastAPI Script vs. Production NOVARIS Scaffold](#82-from-zero-cs-knowledge-15-line-toy-fastapi-script-vs-production-novaris-scaffold)
9. [Architectural Trade-Off Analysis ("Why Separate FastAPI Pod & App Factory Instead of Alternatives?")](#9-architectural-trade-off-analysis-why-separate-fastapi-pod--app-factory-instead-of-alternatives)
10. [Step-by-Step Hands-On Beginner Laboratories (`Labs A–F`)](#10-step-by-step-hands-on-beginner-laboratories-labs-af)
11. [Real-World FastAPI & Python Microservice Troubleshooting Playbook (`Symptom -> Cause -> Fix`)](#11-real-world-fastapi--python-microservice-troubleshooting-playbook-symptom---cause---fix)
12. [Senior FinTech ML Platform & FastAPI Interview Defense Compendium (25 Deep Q&As)](#12-senior-fintech-ml-platform--fastapi-interview-defense-compendium-25-deep-qas)
    - [12.2 Complete 43-Day Cross-Phase Architectural Continuity Matrix (`Phases 1 -> 2 -> 3 -> Day 43`)](#122-complete-43-day-cross-phase-architectural-continuity-matrix-phases-1---2---3---day-43)
13. [Complete Verbatim Executed Command Outputs & Certified Proof](#13-complete-verbatim-executed-command-outputs--certified-proof)
14. [Step-by-Step Beginner Reproduction Commands (Windows PowerShell & Linux/macOS/WSL2 Bash)](#14-step-by-step-beginner-reproduction-commands-windows-powershell--linuxmacoswsl2-bash)
15. [Day 43 Verification Matrix, Outlook to Day 44 (`Dataset & EDA`) & Certification Stamp](#15-day-43-verification-matrix-outlook-to-day-44-dataset--eda--certification-stamp)

---

## 1. Preface & Executive Summary: Why Phase 4 Starts With a Production HTTP Contract Instead of a Jupyter Notebook

Pause and notice how unusual — and how *disciplined* — today's engineering milestone is.

If you ask a typical beginner data scientist to start building a real-time fraud detection project (**Phase 4: Weeks 7–8**), their immediate reflex is to double-click Jupyter Lab, download a Kaggle CSV dataset into `pandas.read_csv()`, plot a bar chart, and call `XGBClassifier().fit()`. Three weeks later, they have a `.pkl` model file trapped on their laptop whose column names don't match Go's gateway JSON, whose amount expects floating-point dollars (`150.00`) while the ledger speaks integer cents (`15000`), and whose `predict_proba()` call blocks an entire Python web thread for `65 milliseconds`.

**NOVARIS builds engineering systems in exact production order.** Look back at our Phase 4 Day 43 roadmap mandate:
> *"Objective: FastAPI basics — stand up the service that will eventually host the fraud model."*  
> *"Lab L2: Scaffold the fraud-ml FastAPI service with a basic route."*  
> *"Lab L3: Verify: confirm the service runs and the route responds."*  
> *"Outcome: Service runs, basic route responds."*

By standing up [`services/fraud-ml/`](../../../services/fraud-ml/README.md) **first — before training a single decision tree** — we lock down four massive engineering wins immediately on Day 43:
1. **Zero Notebook-to-Production Translation Chasm:** [`FraudScoreRequest`](../../../services/fraud-ml/app/schemas.py#L96) and [`FraudScoreResponse`](../../../services/fraud-ml/app/schemas.py#L148) already match Go's Phase 3 [`FraudScoreRequest`](../../../services/gateway/internal/resilience/fraud_scorer.go#L48-L55) character-for-character on the wire (`transaction_id`, `account_id`, `amount_cents`, `velocity_5m`, `velocity_1h`, `device_trust`, `risk_score`, `decision`, `fallback_used`, `source`).
2. **Production Lifespan & Readiness Semantics From Hour Zero:** `GET /healthz` checks whether Python's `asyncio` loop is alive; `GET /ready` refuses live payment traffic cleanly (`HTTP 503 Service Unavailable`) until ASGI `_lifespan` startup initialization flips `app.state.ready = True` (`HTTP 200 OK`)!
3. **Sub-Millisecond Request Telemetry & Trace Propagation:** Every response — success, validation rejection, or readiness block — carries `X-Request-ID`, monotonic `X-Process-Time-Ms`, and `X-NOVARIS-Service` headers injected uniformly by our Starlette middleware.
4. **End-to-End Live Verification:** Not just passing unit mocks, our [`verify_day43_fastapi.ps1`](../../../scripts/fraud_ml/verify_day43_fastapi.ps1) script installs pinned packages inside an isolated virtual environment, passes **`6/6` `pytest` tests (`0.76s`)**, boots a live **Uvicorn TCP server (`http://127.0.0.1:18090`)**, fires real HTTP calls across `/`, `/healthz`, `/ready`, `/openapi.json`, and `/v1/score` (`0.0092ms` CLEARED / `0.0089ms` DECLINED), confirms Pydantic blocks negative money with `HTTP 422`, and certifies **`DAY_43_FASTAPI_SCAFFOLD_VERIFIED`**!

---

## 2. From Scratch Story Bridge From Day 42 (`10x` Zero-Race Go Core) to Day 43 (Our First Polyglot Python Microservice)

Let's connect the complete **43-day story** so anyone picking up this repo understands how today's Python service plugs into what Go already built:

```text
  DAYS 01–14 (PHASE 1)           DAYS 15–28 (PHASE 2)           DAYS 29–42 (PHASE 3)
  ══════════════════════         ══════════════════════         ══════════════════════
  Financial Core & Perimeter     Event Spine & Cache            Concurrency Armor & 10x Proof
  • Go HTTP Gateway (:8080)      • Apache Kafka KRaft (:9092)   • CAP & PACELC Classification
  • JWT + HMAC + RateLimit       • Transactional Outbox Relay   • 5-Node Redlock + Lua CAS
  • PostgreSQL 16 Vault (:5432)  • Redis ZSET Velocity (:6379)  • MVCC OCC Full-Jitter Retries
  • Double-Entry OCC + Idemp     • Feast FeatureEnricher        • Circuit Breaker Shell (Day 32)
                                                                • 100 -race Tests + Chaos + k6 10x
                 │                         │                         │
                 └─────────────────────────┼─────────────────────────┘
                                           ▼
              [ Phase 3 Capstone Sealed on Day 42: "Concurrency safety complete." ]
              [ ADR-0016 freezes the Phase 4 FastAPI + XGBoost + ONNX + SHAP Spec ]
                                           │
                                           ▼
                         DAY 43 — PHASE 4 KICKOFF (TODAY!)
                         ════════════════════════════════════════
                         Standing Up `services/fraud-ml/` (:8090)
                         • Isolated `.venv` (Python 3.10.11 + FastAPI 0.162.5)
                         • Uvicorn ASGI TCP Server (`uvicorn app.main:app`)
                         • Pydantic v2 Contracts matching Go's `fraud_scorer.go`
                         • Live `/`, `/healthz`, `/ready`, `/docs`, & `/v1/score`
```

Look closely at what happened on **Day 32** vs. **Day 43**:
- On **Day 32**, we installed a "wall outlet and circuit breaker fuse box" inside Go (`services/gateway/internal/resilience/fraud_scorer.go` + `circuit_breaker.go`) expecting an external Fraud AI service to answer within `15ms`, or trip `OPEN` and fall back safely to rule-based protection (`CLEARED` vs `REVIEW >= $5,000`).
- Between **Days 33–42**, we battle-tested that Go fuse box under `10x` load, double-spend attacks, mid-transaction container kills, Delve race debugging, `100` concurrent `-race` tests, and `go tool pprof` flame graphs — intentionally leaving the external AI pod unattached until concurrency safety reached `100%` certainty.
- **Today (Day 43)**, we cross from compiled **Go binaries** into **Python** for the very first time in NOVARIS — constructing the clean HTTP service vessel (`services/fraud-ml`) where Days 44–56 will train XGBoost, export `.onnx`, run TreeSHAP explainability, and connect live to Go's fuse box!

---

## 3. Absolute Beginner's Computer Science Lexicon (22 Python, ASGI, FastAPI, Pydantic, HTTP & Container Terms)

Never touched FastAPI, ASGI, or microservices before? Read every single term here slowly — it turns "magic framework syntax" into transparent mechanics:

| # | Term | Plain-English Beginner Meaning | Exact Role & File in Day 43 NOVARIS |
| :---: | :--- | :--- | :--- |
| **1** | **Polyglot System** | Using *more than one* programming language intentionally in one architecture — Go for ultra-fast concurrent HTTP/locking, Python for machine learning libraries. | Go (`services/gateway`, `settlement`, `enrichment`) + Python (`services/fraud-ml`) |
| **2** | **Microservice Process Isolation** | Running the fraud scorer as its own independent server on port `:8090` rather than linking Python libraries inside Go. If ML crashes or restarts, Go keeps running! | [`services/fraud-ml/`](../../../services/fraud-ml/README.md) (`TCP :8090` / `:18090`) |
| **3** | **Virtual Environment (`.venv`)** | A private folder holding Python interpreter symlinks + libraries dedicated *only* to this folder so installing `fastapi 0.162.5` never breaks other projects on your PC. | `services/fraud-ml/.venv/` (excluded cleanly by `.gitignore`) |
| **4** | **`pip` & `requirements.txt`** | Python's package downloader (`pip`) reading pinned version constraints (`fastapi>=0.115.0,<1.0.0`) from `requirements.txt` — analogous to `go.mod` dependencies. | [`services/fraud-ml/requirements.txt`](../../../services/fraud-ml/requirements.txt) |
| **5** | **`pyproject.toml` (PEP 518)** | Standardized configuration file telling `pytest` where tests live (`tests/`) and automatically adding `.` to Python's import search path (`pythonpath = ["."]`). | [`services/fraud-ml/pyproject.toml`](../../../services/fraud-ml/pyproject.toml) |
| **6** | **ASGI (Async Server Gateway Interface)** | Standard protocol separating the network server (**Uvicorn**, handles raw TCP/HTTP sockets) from your Python web app (**FastAPI**, handles routing & business logic). | Handshake between `uvicorn` and `app = create_app()` |
| **7** | **`asyncio` Event Loop** | A cooperative single-threaded scheduler running many async tasks (`async def`) concurrently by switching cleanly whenever one awaits network/timer work. | Runs inside `uvicorn app.main:app` |
| **8** | **Decorator (`@application.get("/healthz")`)** | Python shorthand syntax `@foo` that wraps the function below it and registers its URL path, HTTP verb, response schema, and OpenAPI docs automatically! | [`services/fraud-ml/app/main.py`](../../../services/fraud-ml/app/main.py#L140-L246) |
| **9** | **Route / Path Operation** | A pairing of HTTP method (`GET` or `POST`) + URL path (`/healthz`, `/v1/score`) handled by an async Python function. | `root`, `healthz`, `ready`, `score_transaction` in `main.py` |
| **10** | **Middleware (`@application.middleware("http")`)** | An outer wrapper function executed *around every single route* (`before` -> `await call_next(request)` -> `after`), perfect for request IDs and latency timers! | [`attach_telemetry_headers`](../../../services/fraud-ml/app/main.py#L121-L135) |
| **11** | **Pydantic v2 (`BaseModel`)** | A class whose Python type hints (`amount_cents: int`) enforce strict runtime parsing & bounds checking using Rust (`pydantic-core`), rejecting invalid JSON before your function runs. | [`FraudScoreRequest`](../../../services/fraud-ml/app/schemas.py#L96) & [`FraudScoreResponse`](../../../services/fraud-ml/app/schemas.py#L148) |
| **12** | **Pydantic `BaseSettings`** | Reads configuration automatically from OS environment variables (`NOVARIS_FRAUD_ML_PORT=18090`), validating types at startup (`Fail-Fast`). | [`Settings` in `app/config.py`](../../../services/fraud-ml/app/config.py#L46) |
| **13** | **Immutable Settings (`frozen=True`)** | Locks every configuration attribute read-only after creation so routes or background workers can never accidentally mutate runtime ports or SLAs. | [`Settings.model_config`](../../../services/fraud-ml/app/config.py#L118-L124) |
| **14** | **`@lru_cache(maxsize=1)` Singleton** | Remembers the return value of `get_settings()` in RAM so subsequent HTTP calls pay zero `.env` disk reads. | [`get_settings()`](../../../services/fraud-ml/app/config.py#L128-L131) |
| **15** | **`HTTP 422 Unprocessable Entity`** | Automatic status code FastAPI returns when JSON syntax is valid, *but* violates business constraints like `amount_cents <= 0` or whitespace-only `transaction_id`. | Tested in `test_day43_score_pydantic_validation_blocks_invalid_inputs` |
| **16** | **Liveness (`/healthz`) vs. Readiness (`/ready`)** | **Liveness** checks if the OS process is stuck/deadlocked (`200` immediately). **Readiness** gates live payments (`503` until `_lifespan` completes startup initialization -> `200`). | [`healthz`](../../../services/fraud-ml/app/main.py#L159) & [`ready`](../../../services/fraud-ml/app/main.py#L179) |
| **17** | **ASGI `_lifespan` (`@asynccontextmanager`)** | Startup code before `yield` (warming future `.onnx` runtime models) and shutdown cleanup after `yield` inside `finally:`. | [`_lifespan` in `app/main.py`](../../../services/fraud-ml/app/main.py#L85-L100) |
| **18** | **App Factory (`create_app()`)** | A function creating fresh isolated `FastAPI` objects per call instead of relying on module-wide global mutation — essential for clean unit tests! | [`create_app`](../../../services/fraud-ml/app/main.py#L103-L250) |
| **19** | **Monotonic Nanosecond Clock (`perf_counter_ns()`)** | Hardware high-resolution timer that ONLY ticks forward (never jumps backwards if NTP syncs system time!), giving sub-microsecond route timing. | `start_ns = time.perf_counter_ns()` (`0.0089ms` observed!) |
| **20** | **OpenAPI 3.1 + Swagger UI (`/docs`)** | Industry-standard JSON API contract (`/openapi.json`) + interactive browser testing UI (`/docs`) generated automatically from FastAPI schemas. | Probed live via `GET /openapi.json` |
| **21** | **`TestClient` (`httpx` + ASGI Transport)** | FastAPI testing tool invoking Starlette routes/middleware directly in memory (and running `_lifespan` when wrapped in `with TestClient(app):`). | [`services/fraud-ml/tests/test_day43_app.py`](../../../services/fraud-ml/tests/test_day43_app.py) |
| **22** | **Non-Root Container User (`USER novaris`)** | Running Docker containers without root privileges (`adduser --system novaris`), limiting blast radius inside Linux containers. | [`services/fraud-ml/Dockerfile`](../../../services/fraud-ml/Dockerfile#L24-L32) |

---

### 3.5 Software Components, Verified Python Wheels & Standards Directory

Every exact package version installed and verified inside `services/fraud-ml/.venv` during this session:

| Package / Standard | Installed Version | Architectural Layer & Exact Responsibility in `services/fraud-ml` |
| :--- | :---: | :--- |
| **`Python`** | **`3.10.11`** | Core runtime interpreter running typed FastAPI async endpoints & tests (`win32` / portable Python `>=3.10`) |
| **`fastapi`** | **`0.162.5`** | Web framework mapping HTTP routes, dependencies, OpenAPI `/docs`, & Pydantic schemas |
| **`uvicorn`** | **`0.54.0`** | ASGI TCP HTTP server listening on socket `:8090` / `:18090` |
| **`httptools`** | **`0.9.0`** | High-speed C parser pulled by `uvicorn[standard]` parsing raw HTTP/1.1 bytes cleanly |
| **`starlette`** | **`1.7.0`** | Underlying ASGI router, middleware, `Request`/`Response`, & `TestClient` engine powering FastAPI |
| **`pydantic`** | **`2.14.4`** | Type-annotated Python data validation & JSON contract generator |
| **`pydantic-core`** | **`2.50.5`** | Compiled **Rust** validation engine executing `FraudScoreRequest` checks at native speed |
| **`pydantic-settings`** | **`2.15.0`** | `12-Factor` typed environment variable loader (`NOVARIS_FRAUD_ML_*` + `.env`) |
| **`httpx`** | **`0.29.0`** | Modern async/sync HTTP client backing `TestClient` & future Day 50 inter-service tests |
| **`pytest`** | **`8.4.2`** | Automated Python test runner (`anyio-4.16.0` plugin loaded cleanly) |
| **`OpenAPI 3.1 / ASGI 3.0`** | Standard | Cross-language machine API spec (`/openapi.json`) + async server protocol |

---

### 3.6 Complete Day 43 Architecture Topology & Request Lifecycle Visuals (Mermaid)

#### Diagram A — NOVARIS Polyglot Port & Microservice Topology (Connecting Phases 1–3 $\to$ Day 43)

```mermaid
flowchart LR
    Client["Merchant / k6 Client"] -->|"HTTPS / HMAC / JWT (:8080)"| GW["Go API Gateway\n(Phase 1–3 Certified Core)"]
    GW <-->|"SQL OCC (:5432)"| PG[("PostgreSQL 16\nLedger + feature_snapshots")]
    GW <-->|"Redlock / ZSET (:6379)"| REDIS[("Redis 7.2\n5-Node Quorum + Velocity")]
    GW -->|"Outbox Relay (:9092)"| KAFKA["Apache Kafka KRaft\n(tx.initiated / enriched)"]

    GW -->|"Day 32 ResilientFraudScorer\nCircuit Breaker (<15ms Budget)\n(Live Wire: Day 50)"| PY["services/fraud-ml (:8090 / :18090)\nPython 3.10 + Uvicorn + FastAPI\n• GET / , /healthz , /ready , /docs\n• POST /v1/score (Pydantic v2)"]
    PY -->|"Day 43 Stub -> Day 48 ONNX"| DEC{"Risk Bracket\nCLEARED / REVIEW / DECLINED"}
```

#### Diagram B — Complete Request Sequence Inside FastAPI (`Client -> Middleware -> Pydantic -> Handler -> Lifespan`)

```mermaid
sequenceDiagram
    autonumber
    participant U as Uvicorn ASGI (:18090)
    participant L as _lifespan Hook
    participant M as attach_telemetry_headers
    participant R as Starlette Router
    participant P as pydantic-core (Rust)
    participant H as Handler (main.py)

    Note over U,L: Boot Phase: app.state.ready starts False
    L->>L: Startup: app.state.started_at = time.monotonic()
    L-->>U: app.state.ready = True (Ready for HTTP 200 on /ready)

    U->>M: Inbound HTTP POST /v1/score
    M->>M: Mint/Echo X-Request-ID & capture time.perf_counter_ns()
    M->>R: await call_next(request)
    R->>P: Parse & validate JSON bytes into FraudScoreRequest
    alt Invalid JSON / amount_cents <= 0 / blank ID
        P-->>M: Abort early -> HTTP 422 Unprocessable Entity
    else Valid FraudScoreRequest
        P->>H: Deliver validated payload object
        H->>H: compute_day43_stub_score(payload) + measure inference_ms
        H-->>M: FraudScoreResponse (CLEARED / REVIEW / DECLINED)
    end
    M->>M: Stamp X-Request-ID, X-Process-Time-Ms, X-NOVARIS-Service
    M-->>U: Emit HTTP JSON bytes + telemetry headers
```

---

## 4. First-Principles CS Theory: WSGI vs. ASGI, Async Event Loops, Rust-Compiled Pydantic v2 & Factory Isolation

### 4.1 Monolithic Script vs. Networked Microservice: Why HTTP Sockets Matter

When Python beginners learn machine learning, everything runs inside ONE Python file calling a Python function:
```python
result = predict_fraud(tx)
```
Why can't NOVARIS call `predict_fraud(tx)` like that from Go?
1. Go (`services/gateway`) compiles directly into a static native machine binary — it has no Python interpreter inside it!
2. Even if both were written in Python, coupling ML inference (`numpy`, `xgboost`, `onnxruntime`, gigabytes of dependencies and memory allocations) directly inside the financial settlement process means an out-of-memory spike in ML kills active ledger commits!

Turning `services/fraud-ml/` into a dedicated **HTTP microservice listening on TCP `:8090`** solves BOTH cleanly:
- **Language Independence:** Go speaks JSON over TCP sockets to Python without caring whether Python runs XGBoost, ONNX Runtime, or LightGBM under the hood!
- **Independent Fault Isolation:** If `services/fraud-ml` ever crashes or restarts, Day 32's Go `CircuitBreaker` fails open/review in microseconds without ever dropping a single Go payment worker!

---

### 4.2 WSGI (Flask/Django) Blocking Threads vs. ASGI (Uvicorn/FastAPI) Event Loops

Why choose **FastAPI + Uvicorn (ASGI)** instead of Flask (**WSGI**)?

```text
  FLASK / WSGI (1 OS Thread Per Concurrent Request — Synchronous Blocking)
  ════════════════════════════════════════════════════════════════════════
  Thread #1: [Parse HTTP]──[████ AWAIT REDIS/SQL (8ms asleep!) ████]──[Reply]
  Thread #2: [Parse HTTP]──[████ AWAIT REDIS/SQL (8ms asleep!) ████]──[Reply]
  Thread #3: ... runs out of worker threads quickly under 10x concurrent load!

  FASTAPI / ASGI (Cooperative Single-Process Event Loop + Non-Blocking Coroutines)
  ════════════════════════════════════════════════════════════════════════
  Event Loop: [Req1 Parse]─[Req1 await] ──► immediately handles [Req2 Parse]─[Req3 Parse]
                            ▲                                         │
                            └─────── resumes Req1 in microseconds ◄───┘
```

1. **Non-Blocking I/O:** Using `async def`, routes cleanly yield control whenever awaiting downstream sockets (like Day 50+ Kafka/Redis/telemetry hooks), serving thousands of concurrent connections inside minimal RAM.
2. **Threadpool Protection:** Remember a classic beginner Python trap: if you write a *blocking* `time.sleep(1)` or synchronous DB driver inside `async def`, you freeze the whole event loop! FastAPI handles regular `def` endpoints automatically on an AnyIO worker threadpool while `async def` executes zero-overhead directly on the main `asyncio` loop. And on **Day 48**, calling C++ **`onnxruntime.InferenceSession.run()`** executes in single-digit milliseconds natively in C++ outside the Python interpreter!

---

### 4.3 Inside Starlette + `pydantic-core`: How a Request Travels in 7 Ordered Stages

Tracing a single `POST /v1/score` invocation step-by-step explains *why* FastAPI feels like Go's type safety inside Python:
1. **TCP Socket Accept (`Uvicorn`):** Uvicorn accepts the incoming TCP connection on `127.0.0.1:18090` and hands raw bytes to `httptools` (C HTTP parser).
2. **Outer Middleware (`attach_telemetry_headers`):** Captures caller's `X-Request-ID` header (or generates a fresh UUID v4) and records `start_ns = time.perf_counter_ns()`.
3. **Router Dispatch (`Starlette`):** Matches `(POST, "/v1/score")` to `score_transaction`.
4. **Input Validation Gate (`pydantic-core` Rust Kernel):** Checks types (`int`, `str`), constraints (`gt=0`, `min_length=1`, `max_length=128`), strips accidental leading/trailing whitespace (`str_strip_whitespace=True`), and invokes custom `@field_validator("transaction_id", "account_id")`. Failure stops immediately with **`HTTP 422`**!
5. **Business Handler (`score_transaction`):** Executes `compute_day43_stub_score(payload)` and timestamps pure compute duration (`inference_ms` — measured live at **`0.0089ms`–`0.0092ms`**!).
6. **Output Response Model Filtering (`FraudScoreResponse`):** Validates every returned field (`0.0 <= risk_score <= 100.0`, valid `FraudDecision` enum) and serializes compact JSON bytes.
7. **Middleware Unwind:** Computes total `elapsed_ms`, writes `X-Request-ID`, `X-Process-Time-Ms`, and `X-NOVARIS-Service: novaris-fraud-ml`, and flushes HTTP bytes over TCP!

---

### 4.4 Raw HTTP Wire Dissection (`TCP Bytes -> JSON Schema -> Telemetry Response`)

Look at what *actually* crosses the network wire between a client (`Go` / `PowerShell` / `curl`) and Uvicorn on Day 43:

```http
> POST /v1/score HTTP/1.1
> Host: 127.0.0.1:18090
> Content-Type: application/json
> X-Request-ID: novaris-day43-trace
>
> {"transaction_id":"tx-low-001","account_id":"c0000000-0000-0000-0000-000000000001","amount_cents":2500,"velocity_5m":1,"velocity_1h":3,"device_trust":"trusted"}

< HTTP/1.1 200 OK
< server: uvicorn
< content-type: application/json
< x-request-id: novaris-day43-trace
< x-process-time-ms: 0.412
< x-novaris-service: novaris-fraud-ml
<
< {"transaction_id":"tx-low-001","risk_score":5.0,"decision":"CLEARED","fallback_used":false,"source":"day43-fastapi-stub","model_version":"0.1.0-day43","inference_ms":0.0092}
```

And if an attacker or buggy upstream passes `"amount_cents": -50`, Pydantic fires **before `score_transaction` even runs**:
```http
< HTTP/1.1 422 Unprocessable Entity
< content-type: application/json
< x-novaris-service: novaris-fraud-ml
<
< {"detail":[{"type":"greater_than","loc":["body","amount_cents"],"msg":"Input should be greater than 0","input":-50,"ctx":{"gt":0}}]}
```
Every caller immediately learns *which exact field failed* (`body.amount_cents`), *why* (`greater_than 0`), and *what input triggered it* (`-50`)!

---

### 4.5 Liveness (`/healthz`) vs. Readiness (`/ready`) & Why Models Must Warm Before Traffic

Beginners often make a single `/health` route returning `{"ok": true}` — causing mysterious outages in Kubernetes! Here is why NOVARIS cleanly separates the two probes from Day 43 forward:

| Probe | Question Asked by Kubernetes / Docker | Behavior Before Startup Completes | Behavior When Healthy | Consequence of Failure |
| :--- | :--- | :--- | :--- | :--- |
| **`GET /healthz`** | *"Is Python's event loop alive, or deadlocked?"* | Returns **`200 OK`** (`status="ok"`) immediately once Uvicorn accepts sockets. | Returns **`200 OK`** + monotonic `uptime_seconds`. | Orchestrator **restarts** the dead container! |
| **`GET /ready`** | *"Has `_lifespan` finished loading models & warming caches so live payments can arrive?"* | Returns **`503 Service Unavailable`** (`ready == False`)! | Returns **`200 OK`** (`ready=True`, `sla_budget_ms=12.0`). | Load balancer **stops sending payments** to this pod until ready (no crash loop!). |

Look at [`test_day43_ready_lifespan_state_transitions`](../../../services/fraud-ml/tests/test_day43_app.py#L75-L90): we explicitly test BOTH the pre-lifespan `503` rejection *and* the post-lifespan `200 OK` unlock!

---

### 4.6 App Factory Isolation (`create_app()`) & Defeating Global Mutable State

Remember **Day 41** in Go (`regression_day41_test.go`), where global shared pointers polluted later integration tests?
By exposing **`create_app(custom_settings=None) -> FastAPI`**, **Day 43** enforces identical isolation in Python:
- Production Uvicorn imports the canonical module instance **`app = create_app()`** cleanly (`uvicorn app.main:app`).
- Automated `pytest` functions invoke **`create_app(Settings(environment="test"))`**, guaranteeing every test spins up its own `app.state` (`settings`, `started_at`, `ready`) with **zero cross-test state contamination**!

---

## 5. Polyglot Wire Symmetry: Proving Day 32 Go `ResilientFraudScorer` Matches Day 43 FastAPI Field-for-Field

Compare [`services/gateway/internal/resilience/fraud_scorer.go#L38-L65`](../../../services/gateway/internal/resilience/fraud_scorer.go#L38-L65) side-by-side against [`services/fraud-ml/app/schemas.py`](../../../services/fraud-ml/app/schemas.py):

| Wire Key / Enum Value | Go Struct Tag (`internal/resilience/fraud_scorer.go`) | Python Schema Field (`app/schemas.py`) | Invariant Enforced on Python Ingress |
| :--- | :--- | :--- | :--- |
| **`transaction_id`** | `TransactionID string \`json:"transaction_id"\`` | `transaction_id: str` | `min_length=1`, `max_length=128`, stripped, non-blank |
| **`account_id`** | `AccountID string \`json:"account_id"\`` | `account_id: str` | `min_length=1`, `max_length=128`, stripped, non-blank |
| **`amount_cents`** | `AmountCents int64 \`json:"amount_cents"\`` | `amount_cents: int` | `gt=0` (strictly positive integer cents — bans floats & `$0`/negative!) |
| **`velocity_5m`** | `Velocity5M int64 \`json:"velocity_5m"\`` | `velocity_5m: int = 0` | `ge=0` (matches Day 20/25 Redis 5m sliding-window count) |
| **`velocity_1h`** | `Velocity1H int64 \`json:"velocity_1h"\`` | `velocity_1h: int = 0` | `ge=0` (matches Day 20/25 Redis 1h sliding-window count) |
| **`device_trust`** | `DeviceTrust string \`json:"device_trust,omitempty"\`` | `device_trust: Optional[str] = "trusted"` | `max_length=64` |
| **`risk_score`** | `RiskScore float64 \`json:"risk_score"\`` | `risk_score: float` | `0.0 <= risk_score <= 100.0` |
| **`decision`** | `Decision FraudDecision \`json:"decision"\`` | `decision: FraudDecision` | Enum strictly limited to `"CLEARED"`, `"REVIEW"`, `"DECLINED"` |
| **`fallback_used`** | `FallbackUsed bool \`json:"fallback_used"\`` | `fallback_used: bool = False` | Boolean provenance flag |
| **`source`** | `Source string \`json:"source"\`` | `source: str` | `"day43-fastapi-stub"` today $\to$ `"ml-onnx-model"` Day 48+ |

Notice there is ZERO translation mismatch when Go's Circuit Breaker starts issuing real HTTP `POST /v1/score` calls on **Day 50**!

---

## 6. Complete Line-by-Line Code Masterclass: Dissecting Every Day 43 File From Scratch

### 6.1 Dependency Pinning & Project Metadata (`requirements.txt` & `pyproject.toml`)

Inside [`services/fraud-ml/requirements.txt`](../../../services/fraud-ml/requirements.txt) & [`pyproject.toml`](../../../services/fraud-ml/pyproject.toml):
- **`requirements.txt`** locks minimal Day 43 runtime & test dependencies cleanly without bloating the repo with untrained ML binaries prematurely:
  ```text
  fastapi>=0.115.0,<1.0.0
  uvicorn[standard]>=0.30.0,<1.0.0
  pydantic>=2.9.0,<3.0.0
  pydantic-settings>=2.5.0,<3.0.0
  httpx>=0.27.0,<1.0.0
  pytest>=8.3.0,<9.0.0
  ```
- **`pyproject.toml`** registers PEP 518 package metadata (`novaris-fraud-ml`, `requires-python = ">=3.10"`) and configures `pytest` deterministically:
  ```toml
  [tool.pytest.ini_options]
  testpaths = ["tests"]
  pythonpath = ["."]
  addopts = "-v --strict-markers"
  ```
  Adding `pythonpath = ["."]` ensures `from app.main import create_app` resolves cleanly even if a CI runner executes `pytest` from outside `app/`.

---

### 6.2 Environment Configuration Loader (`services/fraud-ml/app/config.py`)

Walk through [`services/fraud-ml/app/config.py`](../../../services/fraud-ml/app/config.py) (`132` lines):

```python
class Settings(BaseSettings):
    # Identity metadata exposed on `/`, `/healthz`, `/docs`, & headers
    service_name: str = Field(default="novaris-fraud-ml", ...)
    service_version: str = Field(default="0.1.0-day43", ...)
    environment: str = Field(default="development", ...)

    # Uvicorn listener configuration (Port 8090 avoids Go :8080 & Next.js :3000)
    host: str = Field(default="0.0.0.0", ...)
    port: int = Field(default=8090, ge=1, le=65535, ...)
    log_level: str = Field(default="info", ...)

    # Phase 4 inference governance aligned with ADR-0016 `<12ms` target
    model_mode: str = Field(default="day43-stub", ...)
    inference_sla_ms: float = Field(default=12.0, gt=0.0, ...)

    model_config = SettingsConfigDict(
        env_prefix="NOVARIS_FRAUD_ML_",  # e.g. NOVARIS_FRAUD_ML_PORT=18090
        env_file=".env",
        env_file_encoding="utf-8",
        extra="ignore",
        frozen=True,                     # Immutable config once constructed!
    )

@lru_cache(maxsize=1)
def get_settings() -> Settings:
    return Settings()
```

**Why each line matters for beginners:**
- `ge=1, le=65535` validates TCP port range at startup so invalid config crashes immediately (`Fail-Fast`) rather than deep inside socket binding.
- `env_prefix="NOVARIS_FRAUD_ML_"` guarantees Python configuration never collides with Go's `NOVARIS_*` variables or Postgres/Redis env vars in the same shell.
- `@lru_cache(maxsize=1)` guarantees `Settings()` runs once per process rather than re-reading `.env` on every HTTP payment!

---

### 6.3 Pydantic v2 Schemas & Security Guards (`services/fraud-ml/app/schemas.py`)

Walk through [`services/fraud-ml/app/schemas.py`](../../../services/fraud-ml/app/schemas.py) (`187` lines):
1. **`FraudDecision(str, Enum)` (`L43–L56`):** Locks verdicts strictly to `"CLEARED"`, `"REVIEW"`, and `"DECLINED"` matching Go's `internal/resilience/fraud_scorer.go`.
2. **`RootServiceInfoResponse`, `HealthResponse`, `ReadyResponse` (`L59–L93`):** Typed responses for `/`, `/healthz`, and `/ready` ensuring observability consumers parse deterministic schemas (`uptime_seconds >= 0.0`, `sla_budget_ms > 0.0`).
3. **`FraudScoreRequest` (`L96–L145`):**
   - `model_config = ConfigDict(str_strip_whitespace=True)` silently cleans accidental spaces around IDs (`" tx-1 "` $\to$ `"tx-1"`) — and triggers our custom `@field_validator` cleanly when whitespace collapses to `""` (`"   "` $\to$ `HTTP 422`)!
   - `amount_cents: int = Field(..., gt=0)` enforces NOVARIS's Phase 1 financial invariant: money MUST be strictly positive whole cents (`> 0`). Zero-dollar or negative overdraft transfer exploits reject automatically at the border!
   - `velocity_5m` & `velocity_1h` enforce `ge=0` (counts cannot go below zero).
4. **`FraudScoreResponse` (`L148–L186`):** Enforces `0.0 <= risk_score <= 100.0`, `inference_ms >= 0.0`, `fallback_used`, `source`, and `model_version`.

---

### 6.4 FastAPI Application Factory, Lifespan, Middleware & Routes (`services/fraud-ml/app/main.py`)

Walk through [`services/fraud-ml/app/main.py`](../../../services/fraud-ml/app/main.py) (`276` lines):
1. **`compute_day43_stub_score(req)` (`L56–L92`):**
   - Starts at baseline risk `5.0`.
   - Escalates risk across integer-cent brackets (`>= $10,000` adds `+55.0`, `>= $5,000` adds `+35.0`, `>= $1,000` adds `+15.0`), 5-minute burst velocity (`>= 15` adds `+45.0`, `>= 10` adds `+35.0`, `>= 5` adds `+15.0`), and untrusted devices (`{"untrusted", "unknown", "emulator"}` adds `+20.0`).
   - Clamps `[0.0, 100.0]` and maps cleanly onto ADR-0011 verdicts (`>= 90.0 -> DECLINED`, `>= 70.0 -> REVIEW`, else `CLEARED`).
   - Why build this clean stub today? So every downstream component (`POST /v1/score`, Pydantic checks, Go contract tests, Swagger `/docs`, and live Uvicorn probes) tests **real multi-branch decision JSON** immediately on Day 43 before Day 46 trains XGBoost!
2. **`_lifespan(app)` (`L95–L110`):**
   - Sets `app.state.started_at = time.monotonic()` and flips `app.state.ready = True` upon startup, resetting `app.state.ready = False` in `finally:` upon exit.
   - Placeholder slot ready for Day 48's `onnxruntime.InferenceSession` warm-up!
3. **`create_app(custom_settings=None)` (`L113–L271`):**
   - Instantiates `FastAPI(...)` wired to `lifespan=_lifespan`, attaches app-scoped `application.state` (`settings`, `started_at`, `ready = False`).
   - Registers **`attach_telemetry_headers`** HTTP middleware capturing/generating `X-Request-ID`, timing execution via `time.perf_counter_ns()`, and stamping `X-Request-ID`, `X-Process-Time-Ms`, and `X-NOVARIS-Service` onto *every* outbound response!
   - Exposes `GET /`, `GET /healthz`, `GET /ready` (`503` when not ready, `200` when initialized), and `POST /v1/score`.
4. **Module Export (`L275`):** `app = create_app()` exposes the default ASGI server target for `uvicorn app.main:app`.

---

### 6.5 Hardened Container Recipe (`services/fraud-ml/Dockerfile`)

Inside [`services/fraud-ml/Dockerfile`](../../../services/fraud-ml/Dockerfile) (`41` lines):
- `FROM python:3.11-slim AS runtime` minimizes container footprint while supporting native C++/Rust wheels cleanly.
- `PYTHONDONTWRITEBYTECODE=1` avoids unnecessary `.pyc` writes; `PYTHONUNBUFFERED=1` streams logs straight to `docker logs` / Kubernetes immediately without stdout buffering.
- `RUN addgroup --system novaris && adduser --system --ingroup novaris novaris` + `USER novaris` enforces non-root container execution.
- Native Python `HEALTHCHECK` probes `http://127.0.0.1:8090/healthz` every 10s without installing `curl` into production images!

---

### 6.6 Automated `pytest` Suite (`services/fraud-ml/tests/test_day43_app.py`)

Inside [`services/fraud-ml/tests/test_day43_app.py`](../../../services/fraud-ml/tests/test_day43_app.py) (`184` lines):
- Uses helper `_build_test_client()` passing fresh `Settings(environment="test")` into `create_app(cfg)` for 100% isolated state per test.
- Verifies all **6 critical Day 43 behaviors**:
  1. `test_day43_root_discovery_route_responds` $\to$ `GET /` JSON keys + `X-Request-ID` & `X-Process-Time-Ms` headers.
  2. `test_day43_healthz_liveness_probe` $\to$ `GET /healthz` `status="ok"`, `environment="test"`, `uptime_seconds >= 0`.
  3. `test_day43_ready_lifespan_state_transitions` $\to$ `503` before lifespan $\to$ `200` (`ready=True, sla_budget_ms=12.0`) inside `with TestClient(app):`.
  4. `test_day43_score_stub_returns_cleared_review_and_declined_tiers` $\to$ Exercises `$25.00 CLEARED`, `$6,000.00 + 10 burst REVIEW`, and `$15,000.00 + 20 burst + emulator DECLINED`.
  5. `test_day43_score_pydantic_validation_blocks_invalid_inputs` $\to$ Asserts HTTP `422` on negative `amount_cents: -100` and blank `transaction_id: "   "`.
  6. `test_day43_request_id_correlation_and_openapi_schema` $\to$ Asserts `X-Request-ID` trace echo + `/openapi.json` exports `/`, `/healthz`, `/ready`, `/v1/score`.

---

### 6.7 Cross-Platform Live Uvicorn Runners (`scripts/fraud_ml/verify_day43_fastapi.{ps1,sh}`)

Inside [`scripts/fraud_ml/verify_day43_fastapi.ps1`](../../../scripts/fraud_ml/verify_day43_fastapi.ps1) (`119` lines) & [`verify_day43_fastapi.sh`](../../../scripts/fraud_ml/verify_day43_fastapi.sh):
1. Resolves `.venv\Scripts\python.exe` cleanly automatically (falling back safely to system `python` if already active globally).
2. Runs full `pytest` first (`[1/5]`).
3. Spawns a real Uvicorn TCP process on `127.0.0.1:18090` (`[2/5]`) and polls `/healthz` until live.
4. Probes `GET /`, `/healthz`, `/ready`, `/openapi.json` (`[3/5]`), `POST /v1/score` CLEARED & DECLINED (`[4/5]`), and verifies HTTP `422` rejection on negative cents (`[5/5]`).
5. Terminates Uvicorn deterministically inside `finally:` (`Stop-Process` on Windows / `trap kill` on Bash) — leaving zero orphan background processes and printing **`STATUS: DAY_43_FASTAPI_SCAFFOLD_VERIFIED`**!

---

### 6.8 How FastAPI Auto-Generates OpenAPI 3.1, `/docs` Swagger UI & `/redoc` From Type Hints

Remember **Day 12 (`Phase 1`)** when we wrote `api/openapi.yaml` manually in Go and built an OpenAPI validator CLI to verify Go handlers matched our documentation?

Watch what **FastAPI** gives NOVARIS completely for free out of the Python type system:
1. When you write:
   ```python
   @application.post(
       "/v1/score",
       response_model=FraudScoreResponse,
       tags=["Fraud Scoring"],
       summary="Score a payment transaction...",
   )
   async def score_transaction(payload: FraudScoreRequest, request: Request) -> FraudScoreResponse:
   ```
   FastAPI inspects BOTH `payload: FraudScoreRequest` and `response_model=FraudScoreResponse` at boot time cleanly.
2. It translates every Pydantic field (`amount_cents: int > 0`), enum (`FraudDecision = CLEARED | REVIEW | DECLINED`), regex/length constraint (`min_length=1`, `max_length=128`), description, and `examples=[...]` straight into a valid **OpenAPI 3.1 JSON Schema document** served automatically at **`GET /openapi.json`**.
3. Immediately atop `/openapi.json`, FastAPI renders two interactive browser UIs automatically:
   - **`GET /docs` (Swagger UI):** Lets engineers, QA analysts, and compliance officers fire live `POST /v1/score` requests straight from their browser with pre-filled JSON payloads!
   - **`GET /redoc` (ReDoc):** Renders clean three-column FinTech API reference documentation for partner integrations!
4. **Why documentation can NEVER rot here:** Because the exact *same* Python `BaseModel` classes (`app/schemas.py`) generate both runtime Rust validation AND `/openapi.json` documentation, adding a Day 51 `top_shap_factors` field updates the validator, HTTP parser, tests, AND `/docs` in ONE atomic edit!

---

### 6.9 Annotated Execution Mechanics (`main.py` Middleware, `score_transaction`, & `test_day43_app.py`)

Look closely at the exact production mechanics inside [`services/fraud-ml/app/main.py`](../../../services/fraud-ml/app/main.py#L121-L270):

```python
    @application.middleware("http")
    async def attach_telemetry_headers(request: Request, call_next) -> Response:
        """Stamp every HTTP response with request correlation ID & sub-ms timing."""
        request_id = request.headers.get("X-Request-ID") or str(uuid.uuid4())
        start_ns = time.perf_counter_ns()

        response = await call_next(request)

        elapsed_ms = (time.perf_counter_ns() - start_ns) / 1_000_000.0
        response.headers["X-Request-ID"] = request_id
        response.headers["X-Process-Time-Ms"] = f"{elapsed_ms:.3f}"
        response.headers["X-NOVARIS-Service"] = settings.service_name
        return response
```

**Beginner Line-by-Line Breakdown:**
1. **`request.headers.get("X-Request-ID") or str(uuid.uuid4())`:** Starlette normalizes HTTP header lookup case-insensitively! If Go's Gateway passes `x-request-id: req-99`, Python echoes `"req-99"` back; if a manual `curl` client omits it, Python mints a fresh trace UUID automatically so distributed log lines always stay searchable.
2. **`start_ns = time.perf_counter_ns()`:** Captures nanosecond-resolution monotonic ticks (`1 millisecond = 1,000,000 nanoseconds`).
3. **`response = await call_next(request)`:** Hands control down to whichever FastAPI route matched (or FastAPI's built-in `422` / `404` / `503` handler!). Even validation errors pass back through this line on unwind!
4. **`response.headers[...]`:** Formats `elapsed_ms` to 3 decimal places (`f"{elapsed_ms:.3f}"`) alongside `X-NOVARIS-Service` so callers immediately distinguish edge network time vs. Python ASGI server time!

Now inspect [`score_transaction`](../../../services/fraud-ml/app/main.py#L220-L248) and [`test_day43_ready_lifespan_state_transitions`](../../../services/fraud-ml/tests/test_day43_app.py#L75-L90):

```python
    @application.post("/v1/score", response_model=FraudScoreResponse, ...)
    async def score_transaction(payload: FraudScoreRequest, request: Request) -> FraudScoreResponse:
        cfg: Settings = request.app.state.settings
        start_ns = time.perf_counter_ns()
        risk_score, decision = compute_day43_stub_score(payload)
        inference_ms = round((time.perf_counter_ns() - start_ns) / 1_000_000.0, 4)
        return FraudScoreResponse(...)
```

Notice how **clean** FastAPI dependency scoping is here:
- Configuration comes from **`request.app.state.settings`** (`create_app` instance scope) rather than reading module globals (`get_settings()`), guaranteeing custom test configurations propagate end-to-end cleanly!
- Returning a Pydantic **`FraudScoreResponse`** triggers `pydantic-core` output validation AND strips any accidental extra attributes cleanly before sending HTTP JSON bytes!

And in [`test_day43_app.py`](../../../services/fraud-ml/tests/test_day43_app.py#L75-L90), compare the two assertions side-by-side:
- `unstarted_client = TestClient(app); pre_resp = unstarted_client.get("/ready"); assert pre_resp.status_code == 503` $\longrightarrow$ Proves a container whose model warm-up hasn't completed NEVER receives live customer payments (`Fail-Closed Readiness Gate`).
- `with TestClient(app) as live_client: ready_resp = live_client.get("/ready"); assert ready_resp.status_code == 200` $\longrightarrow$ Proves `_lifespan` activates `app.state.ready = True` cleanly at boot and returns `sla_budget_ms == 12.0`!

---

## 7. Worked End-to-End Wire & Calculation Traces (3 Risk Brackets + 2 Validation Attacks)

Trace all 5 cases mathematically step-by-step through [`compute_day43_stub_score`](../../../services/fraud-ml/app/main.py#L56) and Pydantic validation:

| Case | Input Payload (`amount_cents`, `velocity_5m`, `device_trust`) | Step-by-Step Formula Evaluation | Returned Verdict & Live Proof |
| :---: | :--- | :--- | :--- |
| **1. Normal Purchase** | `2500` (`$25.00`), `v5m=1`, `"trusted"` | Baseline `5.0` + `0` (amt `< $1k`) + `0` (`v5m < 5`) + `0` (trusted) = **`5.0`** | **`CLEARED`** (`< 70.0`) — Live Uvicorn: **`0.0092ms`** |
| **2. Suspicious Burst** | `600000` (`$6,000.00`), `v5m=10`, `"trusted"` | Baseline `5.0` + `35.0` (`>= $5k`) + `35.0` (`v5m >= 10`) + `0` = **`75.0`** | **`REVIEW`** (`70.0 <= 75.0 < 90.0`) |
| **3. Fraud Bot Spike** | `1500000` (`$15,000.00`), `v5m=20`, `"emulator"` | Baseline `5.0` + `55.0` + `45.0` + `20.0` = `125.0` $\xrightarrow{\text{clamp }[0,100]}$ **`100.0`** | **`DECLINED`** (`>= 90.0`) — Live Uvicorn: **`0.0089ms`** |
| **4. Negative Transfer Exploit** | `amount_cents=-50` (or `-100`) | Rejected in Rust (`pydantic-core`: `gt=0`) **before** handler executes! | **`HTTP 422 Unprocessable Entity`** (Live verified!) |
| **5. Whitespace ID Spoof** | `transaction_id="   "` | `str_strip_whitespace=True` $\to$ `""` $\to$ `@field_validator` rejects blank ID! | **`HTTP 422 Unprocessable Entity`** (`pytest` verified!) |

---

### 7.2 Memory & Latency Budget Allocation Breakdown (`0.0092ms` Today $\to$ `< 12ms` ONNX Target)

Remember our official **Day 56 Milestone Target**: **`Sub-12ms model inference latency under synthetic load.`** Even today on Day 43, we already design around every millisecond in our latency budget:

```text
  TOTAL END-TO-END PHASE 4 BUDGET INSIDE `services/fraud-ml` (< 12.0 ms Target)
  ├──────────────────────────────────────────────────────────────────────────┤
  │ [0.05 – 0.25 ms] Uvicorn TCP + httptools Parse + Middleware Telemetry    │ (Day 43 Built!)
  │ [0.02 – 0.15 ms] pydantic-core Rust JSON Validation (FraudScoreRequest)  │ (Day 43 Built!)
  │ [0.009 ms Today -> 1.5 – 4.0 ms Day 48] Inference Kernel (.onnx C++)     │ (Stub Day 43 -> ONNX Day 48!)
  │ [0.00 ms Today  -> 2.0 – 5.0 ms Day 51] TreeSHAP Top-K Attributions      │ (Day 51!)
  │ [0.05 – 0.20 ms] FraudScoreResponse JSON Serialization & TCP Flush       │ (Day 43 Built!)
  └──────────────────────────────────────────────────────────────────────────┘
    Observed Day 43 Route Compute Time: 0.0092 ms (CLEARED) / 0.0089 ms (DECLINED)
    Remaining Headroom Reserve for ML & SHAP (Days 46–51): > 11.4 ms untouched!
```

Look how smart our Go Circuit Breaker budget alignment already is:
- Go's Phase 3 `ResilientFraudScorer` defaults to a **`15ms` HTTP deadline (`callTimeout`)** (`fraud_scorer.go#L90`).
- Python's internal SLA budget (`settings.inference_sla_ms`) enforces **`< 12ms`**, reserving `~3ms` safety margin for loopback TCP + Go JSON unmarshaling so healthy ML responses never spuriously trip the Day 32 Circuit Breaker `OPEN`!

---

## 8. Data Science & Notebook Engineering $\rightarrow$ Production FastAPI Service Rosetta Stone

| Notebook / Academic ML Pattern | Production FastAPI Engineering (Day 43 NOVARIS) | Why This Engineering Discipline Scales |
| :--- | :--- | :--- |
| Loading globals & models on notebook cell #1 import | `create_app()` + `_lifespan` startup hook + `/ready` `503 -> 200` gate | Kubernetes never routes user payments before `.onnx` weights finish warming in RAM! |
| Passing untyped Python `dict` payloads between cells | Strict Pydantic v2 `BaseModel` (`FraudScoreRequest` / `FraudScoreResponse`) | Guarantees zero runtime `KeyError` crashes and zero Go-to-Python wire mismatches! |
| Representing card payments as `float` dollars (`19.99`) | Strictly `amount_cents: int = Field(..., gt=0)` (`1999`) | Eliminates IEEE-754 floating-point penny drift across Go settlement & Python scoring! |
| Hardcoding `port = 8000` or keys inside `.py` scripts | `Settings(BaseSettings)` (`NOVARIS_FRAUD_ML_*`, `frozen=True`, `@lru_cache`) | Portable zero-code-change config across local `.venv`, Docker Compose, & Kubernetes! |
| Printing debug checks manually (`print("works!")`) | Automated `TestClient` `pytest` suite (`6/6`) + live Uvicorn script | Machine-verifies `/`, `/healthz`, `/ready`, `/v1/score`, `/openapi.json`, and `422` in `< 2s`! |

---

### 8.2 From Zero CS Knowledge: 15-Line Toy FastAPI Script vs. Production NOVARIS Scaffold

If you are brand new to FastAPI, notice how a **beginner tutorial** shrinks everything into 15 lines — and why NOVARIS cleanly separates those concerns across 4 focused files (`config.py`, `schemas.py`, `main.py`, `tests/`):

```python
# --- TOY TUTORIAL VERSION (15 lines — fine for homework, risky in FinTech!) ---
from fastapi import FastAPI
app = FastAPI()

@app.post("/score")
def score(data: dict):                 # ❌ Accepts negative amounts or missing keys silently!
    return {"score": 10}               # ❌ No readiness probe, no X-Request-ID, no timing, hardcoded globals!
```

Now compare the **clean production progression** we built today in [`services/fraud-ml/`](../../../services/fraud-ml/README.md):
1. `data: dict` $\longrightarrow$ **`FraudScoreRequest`** (`app/schemas.py`): Enforces positive integer `amount_cents`, stripped non-blank IDs, and Go field parity in Rust (`pydantic-core`).
2. Raw hardcoded settings $\longrightarrow$ **`Settings(BaseSettings)`** (`app/config.py`): Typed, immutable config driven by `NOVARIS_FRAUD_ML_*` env vars.
3. Single bare route $\longrightarrow$ **`create_app()` + `_lifespan` + `attach_telemetry_headers` + `/`, `/healthz`, `/ready`, `/v1/score`** (`app/main.py`): Gives Kubernetes true liveness/readiness separation, isolated unit test factories, microsecond latency headers, and interactive `/docs`.
4. Manual clicking $\longrightarrow$ **`tests/test_day43_app.py` + `verify_day43_fastapi.ps1`**: Proves all behaviors reproducibly on every commit!

---

## 9. Architectural Trade-Off Analysis ("Why Separate FastAPI Pod & App Factory Instead of Alternatives?")

1. **Trade-Off #1 — Separate FastAPI Service (`:8090`) vs. In-Process CGO / FFI Python Embedding inside Go:**
   - Embedding CPython inside Go via `cgo` mixes Go's garbage collector and Python's GIL inside one OS address space — a recipe for deadlocks, fragile builds, and zero independent autoscaling. Running `services/fraud-ml` over clean HTTP/JSON (`~0.009ms` stub compute + `< 0.5ms` loopback HTTP) preserves complete process isolation, lets Kubernetes autoscale ML CPU pods independently, and snaps cleanly into Day 32's Go `CircuitBreaker`!
2. **Trade-Off #2 — Slim Day 43 `requirements.txt` vs. Installing All ML Libraries Up Front:**
   - Pre-installing `scikit-learn`, `xgboost`, `onnxruntime`, and `shap` on Day 43 wastes build time before a single line of EDA or training code exists. Keeping `requirements.txt` laser-focused (`fastapi`, `uvicorn[standard]`, `pydantic`, `pydantic-settings`, `httpx`, `pytest`) gives instant repeatable builds today while leaving clean room to layer Kaggle EDA (`Day 44`), feature parity (`Day 45`), XGBoost (`Day 46`), and `.onnx` (`Days 47–48`).
3. **Trade-Off #3 — App Factory (`create_app()`) vs. Global `app = FastAPI()` Directly:**
   - A tiny 4-line factory function prevents any future Day 44–56 test override from bleeding into subsequent tests, while exporting `app = create_app()` at module bottom keeps CLI ergonomics (`uvicorn app.main:app`) effortless.

---

## 10. Step-by-Step Hands-On Beginner Laboratories (`Labs A–F`)

* **Lab A (Interactive OpenAPI Swagger UI Exploration):** Boot `.\.venv\Scripts\python.exe -m uvicorn app.main:app --host 127.0.0.1 --port 8090 --reload` inside `services/fraud-ml`, open `http://127.0.0.1:8090/docs` in your browser, expand **`POST /v1/score` -> Try it out**, and test sending both valid payloads and `-100` amounts live in the UI!
* **Lab B (Observe Pre-Lifespan Fail-Closed Behavior in 3 Seconds):** Run inside `services/fraud-ml`:
  ```powershell
  .\.venv\Scripts\python.exe -c "from fastapi.testclient import TestClient; from app.main import create_app; app = create_app(); print('No with:', TestClient(app).get('/ready').status_code); client = TestClient(app); client.__enter__(); print('With lifespan:', client.get('/ready').status_code); client.__exit__(None, None, None)"
  ```
  Watch it print `No with: 503` then `With lifespan: 200`!
* **Lab C (Verify 12-Factor Environment Overrides Without Editing Code):** Run:
  ```powershell
  $env:NOVARIS_FRAUD_ML_MODEL_MODE="lab-demo"; .\.venv\Scripts\python.exe -c "from app.config import Settings; print(Settings().model_mode)"
  ```
  Notice `"lab-demo"` binds cleanly (`Remove-Item Env:NOVARIS_FRAUD_ML_MODEL_MODE` after!).
* **Lab D (Inspect Monotonic Timing & Correlation Headers Live):** Hit `Invoke-WebRequest http://127.0.0.1:8090/healthz -Headers @{"X-Request-ID"="lab-d-001"}` while Uvicorn runs and inspect returned `X-Request-ID`, `X-Process-Time-Ms`, and `X-NOVARIS-Service` response headers.
* **Lab E (Prove Automatic Whitespace Sanitization):** Pass `"transaction_id": "  tx-padded-01  "` to `POST /v1/score` and watch Pydantic return `"transaction_id": "tx-padded-01"` cleanly stripped!
* **Lab F (Explore Why `pyproject.toml` Solves Path Errors):** Inspect `pyproject.toml` line `[tool.pytest.ini_options] pythonpath = ["."]` — understand why `pytest` imports `app.main` cleanly without ugly `sys.path.insert(...)` hacks inside test files!

---

## 11. Real-World FastAPI & Python Microservice Troubleshooting Playbook (`Symptom -> Cause -> Fix`)

| Symptom | Root Cause | Exact Diagnosis & Fix |
| :--- | :--- | :--- |
| **`ModuleNotFoundError: No module named 'app'`** | Running `pytest` or `uvicorn` outside `services/fraud-ml` or missing `pythonpath = ["."]`. | Run from `services/fraud-ml/` where `pyproject.toml` automatically sets `pythonpath = ["."]`, or use `--app-dir services/fraud-ml`. |
| **`GET /ready` unexpectedly returns `HTTP 503` inside tests** | Calling `TestClient(app)` directly without `with TestClient(app) as client:` skips ASGI `_lifespan` startup hooks! | Always open `TestClient` with a `with` context manager whenever testing started service routes. |
| **Third-party `StarletteDeprecationWarning` (`httpx2`) or `opentelemetry._logs` warning in `pytest`** | Bleeding-edge `fastapi 0.162.5` + `starlette 1.7.0` emit optional upstream library hints when paired with standard `httpx 0.29.0`. | Safe & functional (`6/6 PASSED` in `0.76s`). Documented transparently rather than muting warnings blindly. |
| **`WinError 10048: Address already in use` on `:8090` / `:18090`** | An earlier manual Uvicorn terminal was left open on the same TCP port. | Locate & stop via `Get-NetTCPConnection -LocalPort 8090,18090` or pass `--port 8091`. |
| **Accidental `.venv/` or `__pycache__/` showing in `git status`** | Root `.gitignore` wasn't checked or force-added with `git add -f`. | Root `.gitignore` ignores `.venv`, `__pycache__/`, `.pytest_cache/`, `*.py[cod]` automatically — always confirm clean `git status --short`! |
| **PowerShell passes raw JSON quotes awkwardly to `curl.exe`** | PowerShell parses single/double quotes differently than Bash! | Use `Invoke-RestMethod -Uri ... -ContentType "application/json" -Body (@{...} | ConvertTo-Json)` in PowerShell or `curl` inside Bash. |

---

## 12. Senior FinTech ML Platform & FastAPI Interview Defense Compendium (25 Deep Q&As)

1. **Q: Why start Phase 4 by scaffolding FastAPI before training an XGBoost fraud model?**
   *A:* Contract-first API design prevents "notebook drift" — aligning integer-cent JSON keys (`amount_cents`), HTTP validation (`422`), health/readiness probes (`503 -> 200`), and latency headers with Go's Phase 3 Circuit Breaker from Day 43.
2. **Q: Explain how ASGI differs from WSGI cleanly.**
   *A:* WSGI handles HTTP synchronously (blocking one thread/worker per I/O call). ASGI (Uvicorn + Starlette + FastAPI) drives a cooperative `asyncio` event loop handling thousands of concurrent network coroutines cleanly in small memory footprints.
3. **Q: What happens inside `TestClient(app)` with vs. without a Python `with` block?**
   *A:* Without `with`, Starlette's `_lifespan` never enters (`app.state.ready` remains `False` $\to$ `/ready` returns `503`). Entering `with TestClient(app)` runs startup before `yield` (`ready = True` $\to$ `200`) and teardown after exit!
4. **Q: Why does `pydantic-core` make Pydantic v2 vastly faster than pure-Python validators?**
   *A:* `pydantic-core` (`2.50.5` installed here) is compiled native **Rust** machine code executing JSON parsing, coercion, regex/numeric range validation (`gt=0`), and serialization outside interpreted Python loops.
5. **Q: Why do Kubernetes clusters differentiate `/healthz` from `/ready`?**
   *A:* `/healthz` detects hung/deadlocked processes (triggers pod restart). `/ready` controls load-balancer routing (`503` prevents premature payment traffic while large `.onnx` models load into memory!).
6. **Q: Why did we put `amount_cents: int = Field(..., gt=0)` instead of `float` dollars?**
   *A:* FinTech binary `float` values introduce rounding anomalies (`0.1 + 0.2 != 0.3`). Keeping `int` cents across HTTP & Kafka guarantees lossless symmetry with Go (`int64`) and PostgreSQL (`BIGINT`).
7. **Q: What does `ConfigDict(str_strip_whitespace=True)` + `@field_validator` stop?**
   *A:* Prevents `"   "` (blank whitespace strings) from bypassing `min_length=1` cleanly — stripping first yields `""`, failing validation cleanly with HTTP `422`.
8. **Q: Why use `time.perf_counter_ns()` instead of `time.time()`?**
   *A:* `time.time()` follows wall clock (can jump backwards during NTP drift or DST corrections). `perf_counter_ns()` is strictly monotonic nanosecond precision designed explicitly for latency benchmarking.
9. **Q: Why wrap `FastAPI(...)` inside `create_app()` instead of mutating a module global?**
   *A:* Isolated factory construction lets `pytest` build fresh `app.state` and `Settings` per test without leaking state across sibling tests (echoing Day 41's Go lesson!).
10. **Q: Explain why `Settings` uses `frozen=True` and `@lru_cache(maxsize=1)`.**
    *A:* `@lru_cache` loads OS env/` .env` once at boot; `frozen=True` prevents any async request handler from mutating shared runtime configuration mid-flight.
11. **Q: Why namespace every environment variable with `NOVARIS_FRAUD_ML_`?**
    *A:* Multi-service developer shells & Docker hosts share dozens of `PORT`, `HOST`, and `LOG_LEVEL` variables across Go, Postgres, Redis, and Kafka; prefixing guarantees zero accidental overrides.
12. **Q: How does `attach_telemetry_headers` support distributed tracing?**
    *A:* Preserves any caller-supplied `X-Request-ID` header (or generates UUID4 when absent), attaches `X-Process-Time-Ms` + `X-NOVARIS-Service`, and returns them cleanly even when routes emit errors (`422` / `503`).
13. **Q: What happens on `GET /openapi.json` and `GET /docs`?**
    *A:* FastAPI introspects every route signature and Pydantic model (`examples`, `description`, `Enum` values) to serve machine-readable OpenAPI 3.1 JSON and interactive Swagger UI documentation with zero extra doc maintenance!
14. **Q: Why did we verify live `uvicorn` over TCP in `verify_day43_fastapi.ps1` alongside `pytest`?**
    *A:* `TestClient` validates in-memory ASGI wiring; spawning real `uvicorn app.main:app` on `:18090` proves real port binding, C `httptools` TCP socket parsing, signal teardown, and client HTTP headers work in production process mode!
15. **Q: Why keep `.gitignore` free of `.venv/` and `.pytest_cache/` (and why avoid naming code folders `lib/`)?**
    *A:* Committing gigabytes of OS-specific `.venv` wheels breaks Linux/Windows portability; avoiding `lib/` prevents `.gitignore`'s `lib/` rule from silently swallowing source files (`app/` is clean!).
16. **Q: Why run the Docker container as `USER novaris`?**
    *A:* Defense in depth: dropping root privileges inside `python:3.11-slim` minimizes container escape or arbitrary filesystem overwrite risk if a dependency vulnerability is ever exploited.
17. **Q: How will Day 48's `.onnx` model plug into Day 43 without breaking Go clients?**
    *A:* `_lifespan` will load `onnxruntime.InferenceSession` once before setting `ready=True`; `score_transaction` replaces `compute_day43_stub_score()` while preserving `POST /v1/score` URL and exact JSON schema keys!
18. **Q: How did we observe subtle OS timing variance live during Day 43 verification?**
    *A:* Across two live runs (`2.42s` initial warm vs. `0.76s` cached pytest), our live stub ran at **`0.0089ms`–`0.0092ms`**, yet an earlier Windows OS context-switch tick paused one stub call cleanly at `10.484ms` — underscoring why Day 48 & Day 56 benchmark tail latency percentiles (`P95`/`P99`) rather than single samples!
19. **Q: Why return `HTTP 422` vs `HTTP 400` vs `HTTP 503`?**
    *A:* `400` = corrupted syntax; `422` = valid JSON failing semantic Pydantic field rules (`amount_cents <= 0`); `503` = temporary dependency/service unavailability (`/ready` before boot!).
20. **Q: How does `FraudDecision(str, Enum)` differ from plain `Enum`?**
    *A:* Inheriting from `str` + `Enum` serializes values cleanly into plain JSON strings (`"CLEARED"`) without needing custom JSON encoders.
21. **Q: What does `pytest` `-k` do when iterating fast locally?**
    *A:* Filters test execution cleanly by substring expression (`pytest -k "lifespan"`) while preserving `pyproject.toml`'s `-v` clarity.
22. **Q: How does Go's Day 32 `ResilientFraudScorer` protect against Python FastAPI timeouts?**
    *A:* Go enforces a strict `15ms` `context.WithTimeout`; if `fraud-ml` stalls or dies, Go trips `CLOSED -> OPEN` and runs deterministic `EvaluateWithFallback()` rules cleanly!
23. **Q: Why install `httpx` cleanly inside `requirements.txt`?**
    *A:* FastAPI's `TestClient` relies on `httpx` under the hood, and Day 50+ async integration probes reuse `httpx.AsyncClient` natively.
24. **Q: What ensures cross-platform parity between Windows developers and Linux CI?**
    *A:* Shipping matching [`verify_day43_fastapi.ps1`](../../../scripts/fraud_ml/verify_day43_fastapi.ps1) (PowerShell) and [`verify_day43_fastapi.sh`](../../../scripts/fraud_ml/verify_day43_fastapi.sh) (Bash) plus portable `Dockerfile` + `requirements.txt`.
25. **Q: How do we know Day 43 satisfies the NOVARIS 84-Day Curriculum Outcome verbatim?**
    *A:* Every artifact, `pytest` assertion (`6/6 PASSED`), and live Uvicorn TCP endpoint response confirms: **`Service runs, basic route responds.`** (`DAY_43_FASTAPI_SCAFFOLD_VERIFIED`)!

---

### 12.2 Complete 43-Day Cross-Phase Architectural Continuity Matrix (`Phases 1 -> 2 -> 3 -> Day 43`)

For any developer or reviewer jumping into **Phase 4 (`Day 43`)**, here is how every earlier phase feeds directly into `services/fraud-ml`:

| Phase & Milestone Days | Subsystems Built | How They Connect Directly to Phase 4 (`services/fraud-ml`) |
| :---: | :--- | :--- |
| **Phase 1 (Days 01–14)** | PostgreSQL 16 ledger, `fraud_reviews`, `feature_snapshots` (`Day 5`), JWT/HMAC perimeter, OCC & Idempotency | Supplies `fraud_reviews` compliance table (`70 <= Score < 90`) and `feature_snapshots` (`JSONB` SHAP audit logs) plus integer-cent money discipline! |
| **Phase 2 (Days 15–28)** | Kafka KRaft (`novaris.tx.initiated` $\to$ `novaris.tx.enriched`), Transactional Outbox, Redis `ZSET` velocity (`VelocityTracker`), 5-Node Redlock | Pre-computes `velocity_5m` & `velocity_1h` online features in Go (`FeatureEnricher` / `ADR-0008`) so Python never blocks scoring on SQL queries! |
| **Phase 3 (Days 29–42)** | CAP/PACELC matrix, `ResilientFraudScorer` Circuit Breaker (`Day 32`), `100` `-race` tests (`Day 38`), `pprof` (`Day 39`), `10x` Capstone (`Day 42`) | Wraps Python HTTP calls inside a `< 15ms` fail-fast Go Circuit Breaker (`CLEARED` / `REVIEW >= $5k` fallback whenever ML pods reboot!). |
| **Phase 4 — Day 43 (TODAY)** | [`services/fraud-ml`](../../../services/fraud-ml/README.md) (`FastAPI` + `Uvicorn` + `Pydantic v2` + `/healthz` + `/ready` + `/v1/score` + `Dockerfile`) | Establishes the live ASGI service & Go-parity JSON wire contract ready for Kaggle EDA (`Day 44`), Feature Engineering (`Day 45`), XGBoost (`Day 46`), and `.onnx` (`Days 47–48`)! |

---

## 13. Complete Verbatim Executed Command Outputs & Certified Proof

Every line below was **captured verbatim on this workstation AFTER our final edits** (`0` skipped assertions, real isolated `.venv`, live TCP Uvicorn listener on `127.0.0.1:18090`):

### 13.1 Full Live Day 43 Verification Run (`scripts/fraud_ml/verify_day43_fastapi.ps1`)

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
  C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml\.venv\lib\site-packages\fastapi\telemetry\_api.py:10: DeprecationWarning: The opentelemetry._logs module is deprecated since version 1.46.0 and will be removed in a future release. Use opentelemetry.logs instead.
    from opentelemetry._logs import Logger, LoggerProvider, SeverityNumber

.venv\lib\site-packages\fastapi\testclient.py:1
  C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml\.venv\lib\site-packages\fastapi\testclient.py:1: StarletteDeprecationWarning: Using `httpx` with `starlette.testclient` is deprecated; install `httpx2` instead.
    from starlette.testclient import TestClient as TestClient  # noqa

-- Docs: https://docs.pytest.org/en/stable/how-to/capture-warnings.html
======================== 6 passed, 2 warnings in 0.76s ========================

[2/5] Booting live Uvicorn ASGI server on http://127.0.0.1:18090 ...

[3/5] Probing basic FastAPI discovery & Kubernetes endpoints...
  GET /        -> service=novaris-fraud-ml, status=online, model_mode=day43-stub
  GET /healthz -> status=ok, version=0.1.0-day43, uptime=0.297s
  GET /ready   -> ready=True, sla_budget_ms=12.0ms
  GET /openapi.json -> title='NOVARIS Adaptive Fraud AI Engine', paths=/, /healthz, /ready, /v1/score

[4/5] Probing live POST /v1/score (CLEARED + DECLINED + 422 guard)...
  POST /v1/score (low)  -> decision=CLEARED, risk_score=5.0, source=day43-fastapi-stub, inference_ms=0.0092ms
  POST /v1/score (high) -> decision=DECLINED, risk_score=100.0, source=day43-fastapi-stub, inference_ms=0.0089ms

[5/5] Verifying Pydantic 422 rejection on invalid negative amount_cents...
  POST /v1/score (negative amount) -> HTTP 422 Unprocessable Entity (Blocked cleanly!)

========================================================================
 STATUS: DAY_43_FASTAPI_SCAFFOLD_VERIFIED (Service runs, routes respond!)
========================================================================
```

---

## 14. Step-by-Step Beginner Reproduction Commands (Windows PowerShell & Linux/macOS/WSL2 Bash)

### Windows PowerShell

```powershell
# 1. Create isolated venv & install Day 43 FastAPI stack
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"
python -m venv .venv
.\.venv\Scripts\python.exe -m pip install --upgrade pip
.\.venv\Scripts\pip.exe install -r requirements.txt

# 2. Run automated pytest verification suite
.\.venv\Scripts\python.exe -m pytest

# 3. Run full live Uvicorn + Pytest verification runner from repo root
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris"
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\fraud_ml\verify_day43_fastapi.ps1

# 4. Boot interactive local dev server & open Swagger UI at http://127.0.0.1:8090/docs
Set-Location "C:\Users\Tokachichu SriCharan\OneDrive\Documents\GitHub\novaris\services\fraud-ml"
.\.venv\Scripts\python.exe -m uvicorn app.main:app --host 127.0.0.1 --port 8090 --reload
```

### Linux / macOS / WSL2 Bash

```bash
cd services/fraud-ml
python3 -m venv .venv
./.venv/bin/python -m pip install --upgrade pip
./.venv/bin/pip install -r requirements.txt
./.venv/bin/python -m pytest

cd ../..
bash ./scripts/fraud_ml/verify_day43_fastapi.sh
```

### Quick HTTP Status Code Reference Card (Day 43 Behavior)

| HTTP Code | Meaning Inside `services/fraud-ml` | Concrete Day 43 Trigger |
| :---: | :--- | :--- |
| **`200 OK`** | Request parsed cleanly & fulfilled | `/`, `/healthz`, `/ready` (post-lifespan), valid `/v1/score`, `/openapi.json` |
| **`404 Not Found`** | Unknown route path | Requesting typo URLs like `/v1/unknown` |
| **`422 Unprocessable Entity`** | Valid JSON syntax violated typed Pydantic constraint | `amount_cents <= 0`, negative velocity, or whitespace-only `transaction_id` |
| **`503 Service Unavailable`** | Pod not ready for payment traffic | `GET /ready` prior to `_lifespan` completing startup (`app.state.ready == False`) |

---

## 15. Day 43 Verification Matrix, Outlook to Day 44 (`Dataset & EDA`) & Certification Stamp

| Check Target | Scope Verified | Exact Result |
| :--- | :--- | :---: |
| **[`services/fraud-ml/app/`](../../../services/fraud-ml/app/main.py) (`config.py`, `schemas.py`, `main.py`, `Dockerfile`)** | Typed `BaseSettings`, Rust-validated Pydantic v2 Go-parity schemas, `_lifespan` `503->200` readiness, telemetry middleware, non-root slim Docker recipe | ✅ **COMPLETE** |
| **Automated `pytest` Suite ([`test_day43_app.py`](../../../services/fraud-ml/tests/test_day43_app.py))** | `6/6` tests covering `/`, `/healthz`, `/ready`, `CLEARED`/`REVIEW`/`DECLINED`, `422` guards, `X-Request-ID`, `/openapi.json` | ✅ **PASS (`6 passed in 0.76s`)** |
| **Live Uvicorn HTTP Verification ([`verify_day43_fastapi.ps1`](../../../scripts/fraud_ml/verify_day43_fastapi.ps1))** | Real TCP Uvicorn listener `:18090`, live discovery & health probes, `0.0092ms`/`0.0089ms` scoring stubs, & `HTTP 422` guard | ✅ **PASS (`DAY_43_FASTAPI_SCAFFOLD_VERIFIED`)** |
| **Documentation & Runbook Alignment** | Full textbook log + [`COMMANDS_RUNBOOK.md`](COMMANDS_RUNBOOK.md) + [`Phase_4_Fraud_AI_Engine/README.md`](README.md) + `0` broken links | ✅ **VERIFIED (`100%`)** |

### Outlook to Day 44 — Fraud Dataset & Exploratory Data Analysis (`< 1%` Class Imbalance & PR-AUC)
Now that our **FastAPI microservice (`services/fraud-ml`) boots cleanly and responds reliably over HTTP**, **Day 44** launches directly into **Data Science & Statistical Fraud Analysis**: loading imbalanced fraud transaction datasets (`< 1%` positive fraud cases), demonstrating mathematically why accuracy fails (`99.8%` constant-zero trap!), and establishing strict **Precision, Recall, Precision-Recall AUC (`PR-AUC`), and F1** evaluation gates before building Phase 2-aligned velocity features on **Day 45**!

```text
╔════════════════════════════════════════════════════════════════════════════════════════╗
║              NOVARIS PHASE 4 • DAY 43 PYTHON SERVICE CERTIFICATION STAMP               ║
╠════════════════════════════════════════════════════════════════════════════════════════╣
║ Milestone:   Day 43 — Python Service Setup (FastAPI Basics & Pydantic v2 Contracts)    ║
║ Verified By: pytest (6/6 in 0.76s) + Live Uvicorn (:18090) + OpenAPI + 422 Guard       ║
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
