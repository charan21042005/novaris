# ==============================================================================
# NOVARIS: Distributed Payment Settlement & Adaptive Fraud Intelligence Platform
# MODULE 4: FRAUD AI ENGINE (Phase 4, Day 43: Python Service Setup)
# FILE: services/fraud-ml/Dockerfile
# PURPOSE: Hardened Minimal Container Recipe for FastAPI + Uvicorn Fraud Service
# ==============================================================================
#
# 📚 CONTAINERIZATION PRIMER FOR BEGINNERS:
#   - `python:3.11-slim` keeps image bloat tiny compared to full OS images while
#     providing clean binary wheels for Pydantic Core, Uvicorn, and future ONNX.
#   - Running as an unprivileged user (`novaris`) follows Kubernetes least-privilege
#     security policies — matching our Alpine Go service containers in Phases 1–3.
#   - Built-in `HEALTHCHECK` probes `GET /healthz` directly without adding heavy curl.
# ==============================================================================

FROM python:3.11-slim AS runtime

ENV PYTHONDONTWRITEBYTECODE=1 \
    PYTHONUNBUFFERED=1 \
    NOVARIS_FRAUD_ML_HOST=0.0.0.0 \
    NOVARIS_FRAUD_ML_PORT=8090

WORKDIR /app

# Create isolated unprivileged system user for container runtime hardening
RUN addgroup --system novaris && adduser --system --ingroup novaris novaris

COPY requirements.txt .
RUN pip install --no-cache-dir -r requirements.txt

COPY app ./app
COPY models ./models
COPY pyproject.toml .

USER novaris

EXPOSE 8090

HEALTHCHECK --interval=10s --timeout=3s --start-period=5s --retries=3 \
    CMD python -c "import urllib.request; urllib.request.urlopen('http://127.0.0.1:8090/healthz')" || exit 1

CMD ["uvicorn", "app.main:app", "--host", "0.0.0.0", "--port", "8090"]
