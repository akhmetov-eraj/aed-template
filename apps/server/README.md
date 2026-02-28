# server

Go 1.22+, Fiber v3 backend.

## Run (local)

- Start deps:
  - docker compose -f deployments/docker-compose.yml up -d
- Run API:
  - make run

## Health

- GET /health/live
- GET /health/ready

## Auth

- POST /api/v1/auth/login

Set env:
- AUTH_ACCESS_SECRET
- AUTH_REFRESH_SECRET
