# NENAV Deployment & Rollback Runbook

## 1. Prerequisites & Required Environment Variables (Production)
`backend/internal/config/config.go` fails fast on startup if any of the following production invariants are violated (`APP_ENV=production`):
- `JWT_SECRET`: >= 32 characters (high-entropy random string)
- `AUTH_ALLOW_DEV_OTP=false` (mandatory; hardcoded `"123456"` OTP bypass is disabled)
- `DB_PASSWORD`: non-default strong secret; `DB_SSL_MODE` != `disable` (`require` or `verify-full`)
- `REDIS_PASSWORD`: non-empty when `REDIS_HOST` is set
- `CORS_ALLOWED_ORIGINS`: explicit HTTPS origins only (no `*` or `localhost`)
- `RAZORPAY_KEY_ID`, `RAZORPAY_KEY_SECRET`, `RAZORPAY_WEBHOOK_SECRET`
- `ALGORITHMS_URL` (e.g. `http://algorithms:8090`)

See templates in [infrastructure/staging/.env.staging.example](../../infrastructure/staging/.env.staging.example) and [infrastructure/production/.env.production.example](../../infrastructure/production/.env.production.example).

## 2. Database Migration Procedure
1. Validate SQL pairs offline before deploying:
   ```bash
   cd backend && go run ./cmd/api -validate-migrations
   ```
2. Take a PostgreSQL snapshot before applying migrations.
3. Apply forward migrations:
   ```bash
   cd backend && go run ./cmd/api -migrate-up
   ```
4. Verify `/ready` returns HTTP 200 with `postgres: healthy` and `redis: healthy`.

## 3. Service Deployment & Health Verification
- Local full stack: `docker compose -f infrastructure/development/docker-compose.yml up --build`
- Staging stack: `docker compose -f infrastructure/staging/docker-compose.staging.yml up -d --build`
- Production stack: `docker compose -f infrastructure/production/docker-compose.prod.yml up -d --build`
- Health endpoints:
  - `GET /live` — process liveness
  - `GET /health` — basic uptime
  - `GET /ready` — PostgreSQL & Redis readiness (returns 503 if degraded)
  - `GET /metrics` — Prometheus exposition metrics

## 4. Rollback Procedure
1. Stop incoming traffic / drain via load balancer.
2. Re-deploy previous known-good container image tag (`backend` + `algorithms`).
3. Only if the release included a backward-incompatible schema migration, roll back one step:
   ```bash
   cd backend && go run ./cmd/api -migrate-down
   ```
4. Confirm `/ready` returns 200 and monitor `nenav_http_5xx_errors_total` in Prometheus.
