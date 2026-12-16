# NENAV — Phase 1.6 Backend Engineering Audit

**Date:** 2026-12-01  
**Auditor:** Engineering Lead  
**Mode:** Read-only code & contract inspection (zero source modifications)  
**Targets Inspected:**
1. `backend/` (Go + Chi modular monolith: `cmd/`, `internal/`, `tests/`)
2. `services/algorithms/` (Python FastAPI matching & pricing service)
3. `contracts/openapi/nenav-api.v1.yaml` & `contracts/openapi/algorithms-internal.v1.yaml`

---

## 1. Executive Summary: Implemented vs. Mock/Stubbed vs. Missing

| Area | Implemented | Mock / Stubbed | Missing |
| :--- | :--- | :--- | :--- |
| **Go Entrypoint & Lifecycle** | `cmd/api/main.go`, `internal/app/app.go` (graceful shutdown, migration CLI flags, retention worker ticker) | Local/dev fallback to `MemoryStore` (`app.go:63-65`), `MockDispatcher` (`router.go:99-101`), `MockRazorpayGateway` (`router.go:113`) | — |
| **Auth & RBAC** | OTP challenge/verify + SHA-256 opaque session tokens (`service/auth_service.go`, `middleware/auth.go`), RBAC (`RequireAuth`, `RequireStreamAuth`, `RequireRoles`, `RequireAdmin`) | Dev OTP returned in response when `allowDevOTP` (`auth_handler.go:57-60`); no SMS provider integration | JWT issuance (despite `JWTSecret` config), refresh/logout/session-revoke endpoints, SMS gateway |
| **Booking & Job Lifecycle** | Quote calculation, booking creation, claim, en-route, arrived, 4-digit OTP check-in, additional work, location, complete, cancel, worker payout graduation | — | Postgres persistence for `AdditionalWork`, `LocationLat/Lng/UpdatedAt`, `CheckinAttempts`, `AddressLine`; PROF availability release |
| **Payments & Refunds** | Online confirm, bilateral cash confirm, Razorpay REST + HMAC client (`platform/payment/razorpay_gateway.go`), dispute partial split & refunds | `MockRazorpayGateway` (`platform/payment/mock_gateway.go`) used whenever `RAZORPAY_KEY_SECRET == ""` | `gateway.CreateOrder` is never called; `RazorpayWebhook` fails verification in live mode; no payout disbursement/ledger writes |
| **SSE / Realtime** | `RealtimeHandler` (`handler/realtime_handler.go`) with channel auth (`admin:marketplace`, `booking:*`, `customer:*`, `prof:*`), 15s keepalive, `WriteTimeout` clearing | In-process `events.Bus` (`events/bus.go`) only — single-instance | Redis/distributed pub-sub fanout for SSE across replicas |
| **DPDP Privacy** | Consent ledger, data export, PII anonymization/erasure, grievances, Section 14 nominee, Section 8(6) breach logging, retention worker | `DPDPMiddleware` trusts raw client headers (`X-Nenav-*-Consent`) | Enforcement of consent flags in downstream services |
| **FastAPI Algorithms** | `/health`, `/ready`, `/internal/v1/matching/rank`, `/internal/v1/pricing/estimate` (`services/algorithms/app/main.py`, `scoring.py`) | In-memory stateless scoring only | Service-to-service auth; `/internal/v1/pricing/estimate` is never called by Go; Go→FastAPI schema mismatch breaks ranking |
| **OpenAPI Contract** | `contracts/openapi/algorithms-internal.v1.yaml` matches FastAPI | — | `contracts/openapi/nenav-api.v1.yaml` is severely drifted from Go routes, auth, and schemas |
| **Legacy Firebase/Firestore** | **Clean** (`grep` across `backend/` and `services/algorithms/` returned 0 matches) | — | — |
| **Empty/Placeholder Dirs** | — | — | `backend/internal/security`, `internal/policy`, `internal/domain/common`, `internal/domain/job`, `internal/domain/user`, `backend/tests/integration` are empty |

---

## 2. Prioritized Findings (P0–P4)

### P0 — Critical / Broken Core Flows

1. **Live Razorpay Payment Confirmation & Webhook Processing Always Fail**
   - **Evidence:**
     - `backend/internal/service/booking_service.go:168-180`: `CreateBooking` creates a `payment.Payment` with `GatewayOrderID: ""` and never calls `gateway.CreateOrder`.
     - `backend/internal/service/payment_service.go:56-60`: `ConfirmOnlinePayment` calls `s.gateway.VerifySignature(ctx, p.GatewayOrderID, gatewayTxnID, signature)`.
     - `backend/internal/platform/payment/razorpay_gateway.go:85-91`: `RazorpayGateway.VerifySignature` rejects empty `orderID` or `signature` (`"missing order_id, payment_id, or signature"`).
     - `backend/internal/transport/http/handler/payment_handler.go:169`: `HandleRazorpayWebhook` calls `_, _ = h.paymentService.ConfirmOnlinePayment(r.Context(), bID, evt.Payload.Payment.Entity.ID, "")` with an empty `signature` and silently discards the error.
     - `backend/tests/enterprise_hardening_test.go:115-128`: Test comments claim `"Valid HMAC-SHA256 webhook signature -> 200 and booking escrowed/assigned"`, but never assert booking/payment state—masking the failure.
   - **Impact:** In production (`RAZORPAY_KEY_SECRET` set), both `/api/v1/payments/online-confirm` and `/api/v1/payments/webhook` fail signature verification; webhook returns `200 OK` while leaving the booking stuck in `pending_payment`.

2. **Go `AlgorithmsClient` Contract Mismatch Causes HTTP 422 on Every FastAPI Call**
   - **Evidence:**
     - `backend/internal/service/algorithms_client.go:33-51`: `algoRankRequest` omits required `booking_id` and `trade_id`; `algoCandidate` sends `prof_id` (instead of `id`) and `kyc_verified` (instead of `kyc_status`), and omits `trade_id`, `total_reviews`, `total_jobs`.
     - `services/algorithms/app/schemas.py:26-48`: `RankRequest` requires `booking_id`, `trade_id`, and `CandidateProf` requires `id`, `trade_id`, `kyc_status`, `total_reviews`, `total_jobs`.
     - `backend/internal/service/matching_service.go:66-70`: Silently swallows `algo.RankCandidates` errors and falls back to `store.SearchPROFs`.
   - **Impact:** The Python matching service is effectively dead in production; every call returns HTTP 422 and falls back silently.

3. **MemoryStore vs. PostgreSQL Persistence Gaps Break Lifecycle & OTP Lockout**
   - **Evidence:**
     - `backend/internal/domain/booking/booking.go:123,126-129`: `Booking` defines `CheckinAttempts`, `AdditionalWork`, `LocationLat`, `LocationLng`, `LocationUpdatedAt`.
     - `backend/internal/repository/postgres/bookings_repo.go:16-28,121-163,310-343`: None of these fields are selected, inserted, or updated in PostgreSQL (and no migration columns exist for them).
     - `backend/internal/service/booking_service.go:225-233`: `AdvanceLifecycle` checks `b.CheckinAttempts >= 5`, but in Postgres `CheckinAttempts` always reloads as `0`, allowing unlimited brute-force attempts against the 4-digit check-in OTP.
     - `backend/internal/service/booking_service.go:365-367`: `ApproveAdditionalWork` requires `b.AdditionalWork != nil`, which is always `nil` when loaded from Postgres—breaking `/bookings/{id}/additional-work/approve`.
     - `backend/internal/repository/postgres/bookings_repo.go:20,148`: `CreateBooking` stores `AddressID` (always `nil` from `BookingService.CreateBooking` at `booking_service.go:141-161`), never `AddressLine`.

---

### P1 — High Security & Operational Risks

4. **Rate Limiter Bypassable via `X-Forwarded-For` Spoofing & Not Distributed**
   - **Evidence:**
     - `backend/internal/transport/http/router.go:51`: `r.Use(chimw.RealIP)` unconditionally overwrites `r.RemoteAddr` from `X-Forwarded-For` / `X-Real-IP` / `True-Client-IP` without trusted-proxy filtering.
     - `backend/internal/transport/middleware/ratelimit.go:17-22,43-46`: `RateLimiter` keys on `clientIPKey(r)` (`r.RemoteAddr`) in a process-local `map`.
   - **Impact:** Attackers can spoof `X-Forwarded-For` to bypass OTP rate limits (`30/min`) and API rate limits (`300/min`).

5. **FastAPI Algorithms Service Has Zero Authentication**
   - **Evidence:** `services/algorithms/app/main.py:54-78` exposes `/internal/v1/matching/rank` and `/internal/v1/pricing/estimate` with no API key, HMAC, or bearer auth middleware, and `/docs` is enabled (`main.py:20`).

6. **Workers Become Permanently Unavailable After First Match**
   - **Evidence:** `backend/internal/service/matching_service.go:86-88` sets `chosen.IsAvailable = false` on match. `grep` for `IsAvailable` across `backend/internal/` confirms no code in `CompleteBooking` (`postgres/bookings_repo.go:355-423`), `CancelBooking` (`booking_service.go:457-513`), or any handler ever sets `IsAvailable = true`.

7. **Missing HTTP Idempotency Middleware (`X-Idempotency-Key`)**
   - **Evidence:** `router.go:62` whitelists `X-Idempotency-Key` in CORS and `errs/errors.go:30` defines `CodeIdempotencyHit`, but no middleware or handler implements idempotency key deduplication for `POST /bookings` or other mutating endpoints.

---

### P2 — Medium Correctness, Reliability & Architecture Issues

8. **OpenAPI Contract `contracts/openapi/nenav-api.v1.yaml` Completely Drifted from Go Implementation**
   - **Evidence:**
     - Server base path: OpenAPI `nenav-api.v1.yaml:11` specifies `/v1` vs. Go `router.go:150` `/api/v1`.
     - Auth endpoints: OpenAPI defines `/auth/register` (`:27`) and `/auth/login` (`:50`); Go implements `/api/v1/auth/otp/send` and `/api/v1/auth/otp/verify` (`router.go:170-171`).
     - Auth scheme: OpenAPI defines `bearerFormat: JWT` (`:174`); Go issues opaque 32-byte hex session tokens hashed with SHA-256 (`identity.go:97-106`, `middleware/auth.go:29-33`). `config.Auth.JWTSecret` is only used as an OTP hashing salt (`router.go:122`, `auth_service.go:25-28`).
     - Marketplace & Bookings: OpenAPI defines `GET /services/nearby` (`:71`) and `PATCH /bookings/{id}/status` (`:137`); neither exists in Go. Over 30 Go routes (`/realtime/stream`, `/bookings/{id}/claim`, `/payments/*`, `/disputes/*`, `/privacy/*`, `/admin/*`, `/ops/*`) are absent from `nenav-api.v1.yaml`.
     - Response/Error schemas: Go wraps success in `Envelope{Data, Meta}` (`response.go:19-22`); OpenAPI expects unwrapped objects.

9. **Redis Pub/Sub Dispatch Drops Jobs When No Subscriber or Transient Failure Occurs**
   - **Evidence:** `backend/internal/platform/dispatch/redis_dispatcher.go:32` uses `REDIS.Publish` (fire-and-forget pub/sub, not Redis Streams/Lists), and `redis_subscriber.go:41-43` only logs a warning on `MatchWorker` failure with no retry or DLQ. `BookingService.CreateBooking` (`booking_service.go:192`) and `PaymentService.ConfirmOnlinePayment` (`payment_service.go:80`) also discard `QueueBooking` errors (`_ = ...`).

10. **In-Memory SSE & EventBus Not Horizontally Scalable; Unbounded Event Goroutines & Actor Channel Gap**
    - **Evidence:**
      - `backend/internal/events/bus.go:54-59` spawns an unbounded `go sub(event)` per subscriber per event.
      - `backend/internal/transport/http/handler/realtime_handler.go:25-34` holds SSE clients in process-local memory; events on replica A will not reach SSE clients on replica B.
      - `realtime_handler.go:162-165` publishes to `customer:<ActorID>` and `prof:<ActorID>`, but `BookingService.AdvanceLifecycle` (`booking_service.go:269`) and `ClaimBooking` (`booking_service.go:304`) pass `b.CustomerID.String()` or `profID.String()` as `ActorID`—meaning the counterparty subscribed only to `customer:<uid>` or `prof:<pid>` (rather than `booking:<id>`) will not receive lifecycle events.

---

### P3 / P4 — Low / Consistency & Hygiene

11. **Inconsistent Error Response Formats Across Handlers**
    - **Evidence:** `response.Err` (`response/response.go:63-104`) and `writeJSONError` (`handler/helpers.go:15-24`) emit `{"error":{"code":...,"message":...}}`, whereas `middleware/auth.go:23-27`, `auth_handler.go:99-120`, `admin_handler.go:38-102`, `sre_handler.go:31-91`, and `privacy_handler.go:38-347` use `http.Error` / raw JSON `{"error":"..."}` (and in several places concatenate `err.Error()` directly into JSON without escaping, e.g., `privacy_handler.go:59`, `auth_handler.go:120`).

12. **Unused/Dead Code & Empty Packages**
    - **Evidence:** `backend/internal/errs/errors.go` and `response.Err` are largely unused by handlers (which call `writeJSONError` or `http.Error`). `backend/internal/security`, `internal/policy`, `internal/domain/common`, `internal/domain/job`, `internal/domain/user`, and `backend/tests/integration` contain no files.

---

## 3. Test Coverage Summary

- **Go (`backend/tests/`, `internal/config/`, `internal/repository/postgres/`):**
  - **Covered:** Domain pricing/quote/commission/cancellation math (`domain_test.go`, `enterprise_hardening_test.go`), config prod validation (`config_test.go`), DPDP privacy flows (`privacy_e2e_test.go`), happy-path E2E booking/payment/dispute/SSE flows against `MemoryStore` + `MockRazorpayGateway` (`api_e2e_test.go`, `back101_endpoints_test.go`, `step3_admin_dispute_test.go`, `realtime_lifecycle_test.go`).
  - **Missing:** Zero integration tests executing HTTP handlers/services against real PostgreSQL (`tests/integration/` is empty; `postgres/store_test.go` only checks interface satisfaction), zero tests for `AlgorithmsClient` against FastAPI, and `TestReadyMetricsAndRazorpayWebhook` does not assert post-webhook booking/payment state.
- **Python (`services/algorithms/tests/test_api.py`):**
  - **Covered:** 5 unit/API tests covering `/health`, `/ready`, `/internal/v1/matching/rank` filtering/scoring/validation, `/internal/v1/pricing/estimate` standard/urgent, and antipodal haversine.
  - **Missing:** Cross-service contract test with Go `AlgorithmsClient`, auth tests (none exists).
