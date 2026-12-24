# Sentinel

Infrastructure monitoring platform built with Go, PostgreSQL 16, JavaScript and Docker Compose.

## Features
- Concurrent HTTP/HTTPS endpoint checks, latency and uptime tracking
- TLS certificate inventory and expiration countdowns
- Configurable intervals, pause/resume and incident transitions
- Historical charts, CSV exports and Prometheus metrics
- Administrator HTTP Basic authentication and URL validation

## Architecture
```mermaid
flowchart LR
  Browser --> API[Go HTTP API]
  API --> DB[(PostgreSQL JSONB)]
  API --> Workers[Concurrent monitoring workers]
  Workers --> Endpoints[HTTP endpoints]
  Workers --> DB
```

## Run locally
Copy `.env.example` to `.env`, set a unique administrator password of at least 12 characters and a random hexadecimal PostgreSQL password. Run `docker compose up --build -d` and visit http://localhost:8080. Sign in as `admin`.

## Verification
Run `docker compose ps -a`, then `docker compose exec db psql -U sentinel -d sentinel -c "SELECT jsonb_object_keys(payload) FROM sentinel_state;"`. Run `docker run --rm -v "${PWD}:/src" -w /src golang:1.23-alpine go test -mod=mod -v ./...` from PowerShell. Unauthenticated dashboard requests should return 401.

## Upgrade from v0.4
Back up source and database first. Extract the patch over the existing project. Keep `.env`, Compose project name and volumes. Run `docker compose up --build -d`. Never use `docker compose down -v` for upgrades.

## Limitations
Local development only. Single application replica, HTTP Basic authentication, JSONB state storage and up to 500 historical checks per monitor. No distributed queue, multi-user access or production security certification. Do not publish credentials or database backups. Rotate exposed credentials; changing POSTGRES_PASSWORD alone does not rotate an existing database role.
