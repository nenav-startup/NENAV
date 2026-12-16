# NENAV — Phase 1.10: SRE & Operations Audit

**Audit Date:** 2026-12-01  
**Auditor:** Operations Manager  
**Scope:** Infrastructure, Deployment Reliability, Observability, Incident Management, Backup/Restore (RTO/RPO), Capacity & Cost, Environment Separation, Release Rollback, Support Escalation, Operational Dashboards, and Hyderabad Pilot Ops Readiness.  
**Reference:** Phase 1.10 Master Audit (`SRE_OPERATIONS_AUDIT.md`). No application source code was modified during this audit.

---

## Executive Summary

NENAV has a solid **single-node application foundation** in its Go Core (`backend/internal/app/app.go`, `backend/Dockerfile`, structured `slog` JSON logging, `/health` + `/ready` + `/live` + `/metrics` endpoints, graceful `SIGTERM`/`SIGINT` shutdown, and `pgxpool` connection pooling) and well-defined **Hyderabad Pilot Operational SOPs** (`HYDERABAD_PILOT_OPERATIONS_AND_WORKER_ONBOARDING_SOP.md`, `PHASE_1_SUPPORT_AND_DISPUTE_PLAYBOOK.md`).

However, **production infrastructure, automated deployment, external observability, backup/DR, and several operational automation pipelines are not yet provisioned or wired**. Specifically:
- `infrastructure/staging/`, `infrastructure/production/`, `docs/deployment/`, `docs/development/`, and `docs/onboarding/` are **completely empty**.
- CI (`.github/workflows/ecosystem-ci.yml`) only validates submodule presence and the OpenAPI YAML—it does **not** build, test, lint, or deploy the Go backend, Python algorithms service, or React/Flutter apps.
- Several runtime components (`RateLimiter`, `events.Bus`, `RealtimeHandler` SSE) store state **in-memory per process**, blocking horizontal scaling without Redis-backed coordination.
- Automated **T+1 (10:00 AM IST) UPI payout batching**, **SMS/WhatsApp/Push notification delivery** (`NENAV-SUPPORT/integrations/*` are `.gitkeep` only), and **database backup/restore automation** do not exist in code or infra.

**Launch Readiness Verdict:** **NOT READY FOR PRODUCTION** (6 × P0 blockers, 9 × P1 high-priority gaps, 6 × P2, 3 × P3, 2 × P4).

---

## Priority Summary

| Priority | Count | Definition |
| :--- | :---: | :--- |
| **P0 (Blocker)** | 6 | Must be resolved before any live Hyderabad pilot traffic or real-money escrow transactions. |
| **P1 (Critical)** | 9 | Required for reliable pilot operations, SLA compliance (<15m SOS / <30m blocker), and safe recovery. |
| **P2 (High)** | 6 | Needed for scale, multi-instance resilience, and operational efficiency. |
| **P3 (Medium)** | 3 | Documentation, SOP-to-code alignment, and developer onboarding hygiene. |
| **P4 (Low)** | 2 | Nice-to-have optimizations and long-term hygiene. |

---

## Detailed Findings & Evidence

### 1. Infrastructure & Environment Separation

| ID | Priority | Finding | Evidence / File Path | Recommendation |
| :--- | :---: | :--- | :--- | :--- |
| **INFRA-01** | **P0** | **Staging & Production IaC Missing:** `infrastructure/staging/` and `infrastructure/production/` are completely empty directories. No Terraform, Kubernetes, ECS, or cloud provisioning manifests exist. | `infrastructure/staging/`, `infrastructure/production/`, `docs/audit/ENVIRONMENT_AUDIT.md` | Provision IaC (Terraform/OpenTofu + managed Postgres/PostGIS, managed Redis, container runtime, TLS/ALB) for `staging` and `production` in `ap-south-1` (Mumbai) or Hyderabad region. |
| **INFRA-02** | **P0** | **No Deployment / Runbook Documentation:** `docs/deployment/`, `docs/development/`, and `docs/onboarding/` are completely empty. | `docs/deployment/`, `docs/development/`, `docs/onboarding/` | Author deployment runbooks, rollback procedures, local dev setup guide, and on-call onboarding docs before pilot launch. |
| **INFRA-03** | **P1** | **Local Compose Drift & Credential Mismatch:** Two separate local compose files define conflicting Postgres credentials and DB names (`nenav_core`/`nenav_admin`/`nenav_dev_password` vs `nenav`/`nenav`/`nenav_local_dev`), both claiming container names `nenav-postgres` and `nenav-redis` on ports `5432`/`6379`. | `infrastructure/development/docker-compose.yml` (L6–L9), `backend/compose.yaml` (L11–L14), `backend/internal/config/config.go` (L114–L120) | Consolidate to a single canonical dev compose file matching `config.go` defaults (`nenav` / `nenav_local_dev`), or align `infrastructure/development/docker-compose.yml` and remove `backend/compose.yaml`. |
| **INFRA-04** | **P1** | **Python Algorithms Service Uncontainerized & Excluded from Compose:** `services/algorithms/` (`FastAPI` + `uvicorn`) has no `Dockerfile` and is not included in either `docker-compose.yml` or `compose.yaml`. | `services/algorithms/pyproject.toml`, `services/algorithms/app/main.py` | Add a `Dockerfile` for `services/algorithms` and wire it into `infrastructure/development/docker-compose.yml` + staging/prod manifests. |
| **INFRA-05** | **P2** | **Frontend Ops Portals Lack Container/Hosting Config:** `NENAV-ADMIN` (`apps/admin-web`) and `NENAV-SUPPORT` (`apps/help-center`, `apps/support-portal`) have Vite builds (`dist/`) but `repositories/NENAV-ADMIN/infrastructure/` only contains `.gitkeep`. | `repositories/NENAV-ADMIN/infrastructure/.gitkeep`, `repositories/NENAV-SUPPORT/apps/support-portal/` | Add static hosting / Nginx / CDN deployment configs with strict CSP and `VITE_API_BASE` / `VITE_API_BASE_URL` environment injection. |

---

### 2. Deployment Reliability, CI/CD & Release Rollback

| ID | Priority | Finding | Evidence / File Path | Recommendation |
| :--- | :---: | :--- | :--- | :--- |
| **CICD-01** | **P0** | **CI Does Not Build or Test Application Code:** `.github/workflows/ecosystem-ci.yml` only runs `scripts/validate-ecosystem.sh` (file/submodule existence) and `swagger-editor-validate` on `contracts/openapi/nenav-api.v1.yaml`. Go tests (`make check`), Python `pytest`, and JS/Flutter builds are not run in CI. | `.github/workflows/ecosystem-ci.yml` (L10–L29), `scripts/validate-ecosystem.sh`, `backend/Makefile` (L23–L81) | Add CI jobs for `backend` (`go test -race ./...`, `go vet`, `golangci-lint`), `services/algorithms` (`pytest`), and frontend/mobile builds. |
| **CICD-02** | **P1** | **Dockerfile Architecture Comment vs Build Drift:** `backend/Dockerfile` states `# Build static binary for ARM64` but omits `GOARCH=arm64`, building for the runner's host architecture instead. Also uses `COPY backend/...` requiring repo-root context (`..`). | `backend/Dockerfile` (L16–L26), `backend/Makefile` (L76–L77) | Parameterize `TARGETOS`/`TARGETARCH` via Docker Buildx `--platform` or set explicit `GOARCH` matching the target cloud runtime. |
| **CICD-03** | **P1** | **No Automated Release Tagging or Rollback Pipeline:** `backend/Makefile` tags images as `:latest` (`docker build -f Dockerfile -t $(BINARY):latest ..`). No immutable SHA/semver image tagging, blue-green/canary deploy, or automated rollback workflow exists. | `backend/Makefile` (L77), `.github/workflows/ecosystem-ci.yml` | Tag all container images with Git SHA + semver; implement automated deploy + smoke check (`/ready`) + rollback-on-failure. |
| **CICD-04** | **P2** | **Submodule Pointer Drift Risk:** `scripts/update-submodules.sh` requires manual `--apply` and commit; `CURRENT_RISKS.md` already notes active worktree/branch divergence (`NENAV-USER`, `NENAV-PROF`). | `scripts/update-submodules.sh`, `docs/audit/CURRENT_RISKS.md` (L5) | Enforce PR checks verifying pinned submodule commits are reachable and tested before merge to `main`. |

---

### 3. Availability, Graceful Shutdown & Resilience

| ID | Priority | Finding | Evidence / File Path | Recommendation |
| :--- | :---: | :--- | :--- | :--- |
| **REL-01** | **P0** | **In-Memory Fallback Risk Outside `prod`:** In `backend/internal/app/app.go`, if `APP_ENV` is `local` or `development`, Postgres and Redis connection failures silently fall back to `MemoryStore` and `MockDispatcher`. Staging or misconfigured environments could silently run without persistence. | `backend/internal/app/app.go` (L61–L95), `backend/internal/config/config.go` (L91–L100) | Ensure `staging` and `production` fail fast (`IsProd()` or explicit `ALLOW_IN_MEMORY_FALLBACK=false` default) and surface `in_memory` as `503` on `/ready` outside local dev. |
| **REL-02** | **P1** | **Single-Instance In-Memory State Blocks Horizontal Scaling:** Three critical subsystems are process-local in-memory only: (1) `RateLimiter` (`buckets` map per IP, `router.go` L46–L47, `ratelimit.go` L17–L22); (2) `events.Bus` (`bus.go` L9–L14); (3) `RealtimeHandler` SSE client registry (`realtime_handler.go` L25–L34). Multi-replica deployment will split rate limits and drop SSE events across instances. | `backend/internal/transport/middleware/ratelimit.go`, `backend/internal/events/bus.go`, `backend/internal/transport/http/handler/realtime_handler.go` | Back `RateLimiter` and `events.Bus` -> SSE fanout with Redis (`INCR`/`EXPIRE` + Redis Pub/Sub) before scaling beyond 1 API replica. |
| **REL-03** | **P1** | **No Retry / Circuit Breaker on Razorpay or Algorithms Calls:** `RazorpayGateway` uses a 10s `http.Client` timeout with zero retries or idempotency-key propagation on `CreateOrder` / `ProcessRefund`. `AlgorithmsClient` uses a 2.5s timeout with no circuit breaker (though `MatchingService` falls back to PostGIS distance sorting). | `backend/internal/platform/payment/razorpay_gateway.go` (L34, L39–L82, L118), `backend/internal/service/algorithms_client.go` (L29) | Add bounded exponential-backoff retries (for transient 5xx/network errors) and Razorpay idempotency/receipt deduplication; add a lightweight circuit breaker for `AlgorithmsClient`. |
| **REL-04** | **P2** | **SSE Broadcast Channel Backpressure:** `RealtimeHandler.broadcast` is a buffered channel of size `256` (`realtime_handler.go` L48), and per-client `send` drops messages silently when full (`L104–L107`). Under bursty Hyderabad dispatch traffic, `NENAV-ADMIN` could silently miss `safety.alert_triggered` or `dispute.opened` events. | `backend/internal/transport/http/handler/realtime_handler.go` (L48, L103–L108) | Log/increment a metric on dropped SSE messages, increase buffer size, and add periodic state reconciliation polling in `NENAV-ADMIN` for P0/P1 queues. |
| **REL-05** | **P3** | **Graceful Shutdown Coverage:** `app.go` cleanly handles `SIGINT`/`SIGTERM`, cancels `workerCtx`, shuts down `realtimeHandler`, and calls `server.Shutdown` with `APP_SHUTDOWN_TIMEOUT` (default `30s`). However, `RetentionWorker.RunSweep` runs with `workerCtx` which cancels immediately on signal without waiting for an active PII anonymization batch to finish. | `backend/internal/app/app.go` (L101–L169), `backend/internal/jobs/retention_worker.go` (L41–L92) | Use a `sync.WaitGroup` to await in-flight `RetentionWorker.RunSweep` completion before closing `pgDB` on shutdown. |

---

### 4. Monitoring, Alerting, Logging & Tracing

| ID | Priority | Finding | Evidence / File Path | Recommendation |
| :--- | :---: | :--- | :--- | :--- |
| **OBS-01** | **P0** | **No Alerting or External Metrics/Log Aggregation:** While the Go API exposes `/metrics` (Prometheus text format) and structured `slog` JSON logs to `stdout`, there is **no** Prometheus scraper, Grafana dashboard, Alertmanager/PagerDuty/Slack alerting, or centralized log shipping (Loki/CloudWatch/Datadog) configured anywhere. | `backend/internal/observability/logger.go`, `backend/internal/transport/middleware/metrics.go` (L66–L99), `infrastructure/` | Deploy Prometheus + Alertmanager + Grafana (or managed equivalent) with alerts on 5xx rate, `/ready` failure, DB pool exhaustion, `safety.alert_triggered`, and stuck bookings (>10m). |
| **OBS-02** | **P1** | **Metrics Lack Route Normalization & Latency Histograms:** `MetricsCollector` only tracks `nenav_http_requests_total`, `nenav_http_5xx_errors_total`, `nenav_http_request_duration_seconds_sum` (cumulative sum only—no p50/p95/p99 histogram buckets), and `nenav_http_requests_by_status_total{method,status}`. No DB pool stats (`pgxpool.Stat`), Redis latency, or Go runtime metrics are exported. | `backend/internal/transport/middleware/metrics.go` (L13–L99), `backend/internal/repository/postgres/db.go` (L73–L76) | Migrate to `prometheus/client_golang` with route-templated latency histograms (`chi.RouteContext`), `pgxpool` connection gauges, and business SLA gauges (active stuck bookings, open SOS alerts). |
| **OBS-03** | **P1** | **No Distributed Tracing (OpenTelemetry):** `RequestID` middleware generates/propagates `X-Request-ID` and `X-Trace-ID` headers, and `algorithms/app/main.py` propagates `X-Request-ID`, but there is no OpenTelemetry SDK, span export, or `X-Trace-ID` forwarding in `AlgorithmsClient` or `RazorpayGateway`. | `backend/internal/transport/middleware/requestid.go` (L27–L45), `backend/internal/service/algorithms_client.go` (L92–L97), `services/algorithms/app/main.py` (L25–L31) | Propagate `X-Request-ID` / `X-Trace-ID` on all outbound HTTP calls (`AlgorithmsClient`, `RazorpayGateway`) immediately; add OpenTelemetry tracing in Phase 2. |
| **OBS-04** | **P2** | **Python Algorithms Service Has No `/metrics` or Structured JSON Logging:** `services/algorithms/app/main.py` exposes `/health` and `/ready` (static `ok`), but lacks `/metrics` and structured JSON access/error logging. | `services/algorithms/app/main.py` (L34–L51) | Add `prometheus-fastapi-instrumentator` and structured JSON logging to `services/algorithms`. |
| **OBS-05** | **P2** | **Admin/Support Token Passed in SSE Query String:** `subscribeAdminStream` passes the JWT bearer token in the URL query string (`?channel=admin:marketplace&token=...`), which `middleware.Logger` logs or proxies may record in access logs. | `repositories/NENAV-ADMIN/apps/admin-web/src/api/client.js` (L197–L201), `backend/internal/transport/middleware/logger.go` (L37) | Ensure `r.URL.Path` (not `RawQuery`) continues to be logged, and configure reverse proxies/ALBs not to log query strings on `/api/v1/realtime/stream`, or use short-lived single-use SSE stream tickets. |

---

### 5. Backup & Restore, RTO/RPO & Database Migrations

| ID | Priority | Finding | Evidence / File Path | Recommendation |
| :--- | :---: | :--- | :--- | :--- |
| **DR-01** | **P0** | **No Database Backup, PITR, or Restore Verification:** Neither `infrastructure/` nor `scripts/` nor `backend/Makefile` contains any PostgreSQL backup, WAL archiving, S3 snapshot, or restore-test automation. `RTO` and `RPO` targets are undefined. | `infrastructure/`, `scripts/`, `backend/Makefile` | Define Phase 1 targets (**RPO ≤ 5 min** via managed Postgres PITR + daily snapshots; **RTO ≤ 30 min**), automate daily backup + monthly restore drill in staging, and document in `docs/deployment/`. |
| **DR-02** | **P1** | **Redis Persistence Not Configured in Root Dev Compose:** `backend/compose.yaml` enables `--appendonly yes` (`L34`), but `infrastructure/development/docker-compose.yml` runs bare `redis:7-alpine` without AOF/RDB persistence. Production Redis eviction/persistence policy for OTPs and dispatch pub/sub must be explicit. | `infrastructure/development/docker-compose.yml` (L20–L32), `backend/compose.yaml` (L30–L35) | Configure AOF persistence for Redis in staging/prod (or separate ephemeral cache vs OTP/session store) so restarts do not invalidate active check-in OTPs/sessions. |
| **DR-03** | **P2** | **Migration Rollback Safety:** `backend/cmd/api/main.go` and `backend/internal/platform/migrate/migrate.go` support `-validate-migrations`, `-migrate-up`, and `-migrate-down` (all 9 `.up.sql`/`.down.sql` pairs exist). However, CI does not run `-validate-migrations` or test `up -> down -> up` idempotency. | `backend/cmd/api/main.go` (L23–L26), `backend/internal/platform/migrate/migrate.go` (L40–L95), `backend/migrations/` | Add `-validate-migrations` and a live Postgres `up -> down -> up` migration test to CI. |

---

### 6. Capacity, Cost & Performance

| ID | Priority | Finding | Evidence / File Path | Recommendation |
| :--- | :---: | :--- | :--- | :--- |
| **CAP-01** | **P2** | **Unbounded `RateLimiter` Map Growth Between Prunes:** `RateLimiter` only prunes expired IP buckets when `len(rl.buckets) > 4096` (`ratelimit.go` L64–L70), holding a global mutex during full-map iteration. Under a distributed spike, this causes brief lock contention. | `backend/internal/transport/middleware/ratelimit.go` (L49–L71) | Replace with Redis-backed sliding window or periodic background sweep when moving to production. |
| **CAP-02** | **P4** | **No Capacity/Cost Sizing Baseline for Hyderabad Pilot:** `backend/compose.yaml` sets `512M` for Postgres and `256M` for Redis, and `config.go` defaults `DB_MAX_OPEN_CONNS=25`, `DB_MAX_IDLE_CONNS=5`. No load-test baseline or cloud cost budget (compute + DB + Razorpay + SMS/WhatsApp) is documented. | `backend/compose.yaml` (L25–L48), `backend/internal/config/config.go` (L121–L123) | Run a `k6`/`vegeta` load test against staging (target: 500 concurrent users, 50 req/s) and document monthly `ap-south-1` pilot cost envelope. |

---

### 7. Incident Management, Operational Dashboards & Hyderabad Pilot Ops

| ID | Priority | Finding | Evidence / File Path | Recommendation |
| :--- | :---: | :--- | :--- | :--- |
| **OPS-01** | **P0** | **Missing Notification & T+1 Payout Automation:** `HYDERABAD_PILOT_OPERATIONS_AND_WORKER_ONBOARDING_SOP.md` requires: (a) **T+1 (10:00 AM IST) daily UPI payout batch** with instant `DISPUTED` freeze; (b) **T-60m / T-30m scheduled job reminders**; (c) **SMS/WhatsApp server-total receipts** for COD jobs. Currently, `RetentionWorker` (`retention_worker.go`) is the **only** background job in `backend/internal/jobs/`, and `repositories/NENAV-SUPPORT/integrations/notifications/` and `email/` contain only `.gitkeep`. | `backend/internal/jobs/retention_worker.go`, `repositories/NENAV-SUPPORT/integrations/notifications/.gitkeep`, `repositories/NENAV-SUPPORT/integrations/email/.gitkeep`, `HYDERABAD_PILOT_OPERATIONS_AND_WORKER_ONBOARDING_SOP.md` (L97–L99, L154–L160) | Implement SMS/WhatsApp/Push notification adapter and T+1 UPI payout batch worker (or documented manual RazorpayX payout runbook for Week 1 pilot) before launch. |
| **OPS-02** | **P1** | **P0 SOS Alerting Relies Solely on Open Browser Tab:** `PHASE_1_SUPPORT_AND_DISPUTE_PLAYBOOK.md` mandates **< 15 min** live phone outreach for P0 SOS (`safety.alert_triggered`). Currently, `safety.alert_triggered` only broadcasts over SSE to `NENAV-ADMIN` (`admin-web/src/App.jsx` L88, `client.js` L192). If no Ops Lead has `admin-web` open, the SOS alert is unseen. | `repositories/NENAV-ADMIN/apps/admin-web/src/App.jsx` (L77–L91), `PHASE_1_SUPPORT_AND_DISPUTE_PLAYBOOK.md` (L65, L73–L85) | Wire `safety.alert_triggered` to out-of-band paging (SMS/WhatsApp/Voice call/PagerDuty to on-call Ops Lead phone) in addition to `NENAV-ADMIN` SSE. |
| **OPS-03** | **P1** | **On-Call Roster & Restricted Pilot Hours Not Formalized:** The Support Playbook notes that <15m SOS requires human coverage during all active booking hours and recommends restricting Instant Dispatch hours if 24/7 staffing is not available, but no on-call schedule or backend operating-hours gate exists. | `PHASE_1_SUPPORT_AND_DISPUTE_PLAYBOOK.md` (L146) | Define the Hyderabad pilot on-call roster (e.g., 07:00–22:00 IST) and enforce/communicate active Instant Dispatch hours. |
| **OPS-04** | **P3** | **SOP-to-Backend Route Drift:** Both Ops SOPs reference legacy/planned endpoint paths that differ from the implemented Go Core `router.go` routes: | `HYDERABAD_PILOT_OPERATIONS_AND_WORKER_ONBOARDING_SOP.md` (L74, L99, L115), `PHASE_1_SUPPORT_AND_DISPUTE_PLAYBOOK.md` (L98, L118), `backend/internal/transport/http/router.go` (L202, L218, L243, L250) | Update both Ops SOPs to cite the exact implemented routes (`/api/v1/ops/bookings/{id}/force-assign`, `/api/v1/admin/profs/{id}/kyc`, `/api/v1/disputes`, `/api/v1/bookings/{id}/checkin`). |
| **OPS-05** | **P3** | **Outdated Risk Table in Support Playbook:** `PHASE_1_SUPPORT_AND_DISPUTE_PLAYBOOK.md` §4 still lists `NENAV-SUPPORT` scaffolds as empty (`.gitkeep`) and `BACK-101` dispute endpoints as pending, whereas `NENAV-SUPPORT/apps/help-center/articles/` now has all 12 English markdown articles, `support-portal/` has a React UI, and `router.go` exposes `/api/v1/disputes`. | `PHASE_1_SUPPORT_AND_DISPUTE_PLAYBOOK.md` (L143–L144), `repositories/NENAV-SUPPORT/apps/help-center/articles/`, `repositories/NENAV-SUPPORT/apps/support-portal/src/App.jsx` | Refresh §4 of `PHASE_1_SUPPORT_AND_DISPUTE_PLAYBOOK.md` to reflect implemented endpoints/UI and track remaining Telugu/Hindi translation + in-app mobile wiring. |
| **OPS-06** | **P4** | **Help Center Localization Incomplete:** The 12 `SUPP-101` articles in `NENAV-SUPPORT/apps/help-center/articles/` are currently English-only; Telugu, Hindi, and Hinglish translations required by the SOP are not yet present. | `repositories/NENAV-SUPPORT/apps/help-center/articles/`, `PHASE_1_SUPPORT_AND_DISPUTE_PLAYBOOK.md` (L23, L147) | Translate the 12 articles into Telugu and Hindi before public Hyderabad pilot marketing. |

---

## Route Drift Reference (`SOP` vs `backend/internal/transport/http/router.go`)

| Operational Action | Path Cited in Ops SOPs | Actual Implemented Route in `router.go` |
| :--- | :--- | :--- |
| Admin KYC Review | `POST /api/v1/admin/kyc/{id}/approve` / `reject` | `POST /api/v1/admin/profs/{id}/kyc` |
| Manual Reassign / Force Assign | `POST /api/v1/admin/bookings/{id}/reassign` | `POST /api/v1/ops/bookings/{id}/force-assign` |
| Check-in 4-Digit OTP | `POST /bookings/{id}/verify-otp` | `POST /api/v1/bookings/{id}/checkin` |
| Customer Dispute Intake | `POST /api/v1/bookings/{id}/dispute` | `POST /api/v1/disputes` |

---

## Immediate Pre-Pilot Action Plan (P0 Gate)

1. **Provision Staging & Production Infra (`INFRA-01`, `INFRA-02`):** Populate `infrastructure/staging/` and `infrastructure/production/` with managed Postgres+PostGIS, Redis (AOF enabled), Go API, and Python Algorithms containers, plus deployment/rollback docs in `docs/deployment/`.
2. **Enforce CI Build/Test Gates (`CICD-01`):** Update `.github/workflows/ecosystem-ci.yml` to run `go test -race ./...`, `migrate -validate-migrations`, Python `pytest`, and frontend builds.
3. **Wire Observability & P0 SOS Paging (`OBS-01`, `OPS-02`):** Deploy Prometheus/Alertmanager/Grafana + log aggregation, and add out-of-band SMS/phone paging for `safety.alert_triggered` (<15m SLA).
4. **Automate Backups & Define RTO/RPO (`DR-01`):** Enable PITR (RPO ≤ 5 min) + daily snapshots, and verify a staging restore drill (RTO ≤ 30 min).
5. **Lock Production Startup Guards (`REL-01`):** Ensure non-local environments cannot silently fall back to `MemoryStore` or `MockDispatcher`.
6. **Close Notification & T+1 Payout Gaps (`OPS-01`):** Implement SMS/WhatsApp notification integration and T+1 (10:00 AM IST) UPI payout batching (or formal RazorpayX manual batch SOP for Week 1).
