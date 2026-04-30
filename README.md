# Fraud Detection API

[![CI/CD](https://github.com/phuochungdn1999/fraud-detection-api/actions/workflows/ci.yml/badge.svg)](https://github.com/phuochungdn1999/fraud-detection-api/actions/workflows/ci.yml)


Real-time card-transaction fraud scoring. A Go gateway accepts transactions, calls a Python ML sidecar running an isolation-forest model, persists scored results, and pushes high-risk alerts over Server-Sent Events.

## Architecture
```
client ──HTTP──▶  Go gateway  ──HTTP──▶  Python ML (FastAPI + sklearn)
                      │
                      ├─▶ Postgres (transactions + scores)
                      └─▶ SSE   (live alerts feed)
```

Splitting Go and Python is the realistic shape: Go owns the I/O hot path (low-latency intake, fan-out, persistence) and Python owns the model, where the data-science iteration loop lives.

## Features
- **Isolation Forest** scores each transaction in <5ms. Trained at startup on a synthetic but realistic distribution (amount, hour-of-day, merchant category, distance from typical location).
- **Risk threshold** is configurable; transactions above it stream to the alerts feed in real time.
- **Idempotent ingest** via `transaction_id` unique constraint.
- **Drift counter** — gateway tracks model latency p50/p99 and exposes `/metrics`.

## Stack
Go 1.22 (chi, pgx) · Python 3.11 (FastAPI, scikit-learn, NumPy) · Postgres

## Run
```bash
docker compose up -d postgres
# ML sidecar
cd ml && pip install -r requirements.txt && uvicorn app.main:app --port 9000
# Gateway
cd gateway && go run ./cmd/api    # :8080
```

## Endpoints (gateway)
| Method | Path                  | Notes                                   |
|--------|-----------------------|-----------------------------------------|
| POST   | /v1/transactions      | Ingest one transaction; returns score   |
| GET    | /v1/transactions/:id  | Lookup with score + decision            |
| GET    | /v1/alerts/stream     | SSE feed of fraud-flagged transactions  |
| GET    | /metrics              | Prometheus-style latency counters       |
