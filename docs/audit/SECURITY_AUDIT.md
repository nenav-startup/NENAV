# NENAV — Phase 1.8 Security & DevSecOps Audit

**Audit Date:** 2026-12-01  
**Auditor:** QA & Security Lead (NENAV)  
**Scope:** Threat Model & Data Classification alignment, Go Core Backend (`backend/`), Python Algorithms Service (`services/algorithms/`), CI/CD (`.github/workflows/`), Web Portals (`NENAV-ADMIN`, `NENAV-SUPPORT`, `NENAV-USER/apps/web`), Mobile Apps (`NENAV-USER`, `NENAV-PROF`).  
**Standard:** OWASP ASVS v4.0 / API Security Top 10 (2023) / MASVS.

---

## 1. Executive Summary & Overall Verdict

**Verdict:** **NO-GO for Production** (Multiple `P0` / `P1` security gaps and architecture-to-implementation drift).

While the Go backend implements solid baseline protections (SHA-256 hashed opaque session tokens, `hmac.Equal` Razorpay webhook verification, `http.MaxBytesReader` 1 MB body limit, `SecurityHeaders` middleware, and production `config.go` startup guards), there are **critical control gaps** between `security/THREAT_MODEL.md` and the actual implementation, plus unauthenticated internal services, XSS-exposed web token storage, and missing DevSecOps CI gates.

| Priority | Count | Summary |
| :--- | :---: | :--- |
| **P0 (Blocker)** | 3 | Unauthenticated internal Algorithms API; `localStorage` Bearer tokens in all 3 web portals + SSE query-token leakage; single-admin bypass of ₹5,000 dual-approval refund control. |
| **P1 (High)** | 4 | In-memory rate limiter + spoofable `RealIP` bypass; `THREAT_MODEL.md` JWT RS256/rotation drift; unvalidated `DPDPMiddleware` client-asserted headers; DevSecOps CI lacks SAST, secret scanning, dependency/container scanning, and backend/frontend test gates. |
| **P2 (Medium)** | 3 | `customer-app` `package_config.json` missing `flutter_secure_storage` resolution; `admin-web`/`support-portal` lack CSP/auth hardening & `VITE_API_BASE` HTTP fallback; Swagger `/docs` exposed in `algorithms` service. |
| **P3 (Low)** | 1 | `Health` / `Metrics` endpoints unauthenticated on public router without IP allowlist or scrape token. |

---

## 2. Detailed Security & DevSecOps Findings

### SEC-001 — Unauthenticated Internal Algorithms Service & Exposed `/docs`
- **Priority / Severity:** **P0 (Critical)**
- **Affected Functionality:** `services/algorithms` matching & dynamic pricing endpoints (`POST /internal/v1/matching/rank`, `POST /internal/v1/pricing/estimate`, `GET /docs`).
- **Evidence:**
  - `services/algorithms/app/main.py:17-22`: `FastAPI(..., docs_url="/docs")` enables Swagger UI unconditionally.
  - `services/algorithms/app/main.py:25-78`: Only `request_id_middleware` is registered; there is **no** API key, HMAC signature, JWT, or mTLS verification middleware on `/internal/v1/matching/rank` or `/internal/v1/pricing/estimate`.
- **Reproduction Steps:**
  1. Start `services/algorithms` on its configured port.
  2. Send `POST /internal/v1/pricing/estimate` or `GET /docs` without any `Authorization` or internal service header.
  3. Observe `200 OK` response with pricing/ranking output or interactive OpenAPI docs.
- **Recommended Fix:**
  - Require a shared HMAC or `X-Internal-Service-Token` (or mTLS at ingress/mesh) on all `/internal/v1/*` routes, rejecting unauthenticated requests with `401 Unauthorized`.
  - Disable `docs_url` (`docs_url=None`) when `ENVIRONMENT=production`.

---

### SEC-002 — Web Portals Store Session Tokens in `localStorage` & Leak Tokens in SSE Query Strings
- **Priority / Severity:** **P0 (Critical)**
- **Affected Functionality:** `NENAV-ADMIN` (`admin-web`), `NENAV-SUPPORT` (`support-portal`), `NENAV-USER` (`customer-web`), and Go SSE endpoint `GET /api/v1/realtime/stream`.
- **Evidence:**
  - `repositories/NENAV-ADMIN/apps/admin-web/src/api/client.js:3,7,16`: Stores `nenav_admin_token` in `localStorage`.
  - `repositories/NENAV-SUPPORT/apps/support-portal/src/App.jsx:5,51,60`: Stores `nenav_support_token` in `localStorage`.
  - `repositories/NENAV-USER/apps/web/customer-web/src/api/apiClient.js:6,11`: Stores `nenav_token` in `localStorage`.
  - `repositories/NENAV-ADMIN/apps/admin-web/src/api/client.js:199`: Appends `params.set('token', authToken)` to the SSE URL.
  - `backend/internal/transport/middleware/auth.go:88-101`: `RequireStreamAuth` accepts `?token=` in the URL query parameter.
- **Reproduction Steps:**
  1. Log in via `admin-web`, `support-portal`, or `customer-web`.
  2. Inspect `window.localStorage` in DevTools — full Bearer session token is readable by any JS script (XSS).
  3. Open the SSE stream in `admin-web` — the admin Bearer token appears in browser history, server access logs (`r.URL.Path` / proxy logs), and `Referer` headers.
- **Recommended Fix:**
  - Migrate web portal authentication to `HttpOnly; Secure; SameSite=Strict` session cookies issued by the Go backend.
  - Replace `?token=` query-parameter SSE auth with cookie-based auth or short-lived, single-use SSE stream tickets (`POST /api/v1/realtime/ticket` valid for 30s).

---

### SEC-003 — Missing Dual-Supervisor Approval ("Multi-Eye Principle") for Refunds > ₹5,000
- **Priority / Severity:** **P0 (Critical)**
- **Affected Functionality:** Dispute resolution & refund disbursement (`POST /api/v1/disputes/{id}/resolve`, `SupportService.ResolveDisputeWithOutcome`).
- **Evidence:**
  - `security/THREAT_MODEL.md:17` explicitly mandates: *"Multi-eye principle: refunds exceeding ₹5,000 require dual-supervisor approval in `NENAV-ADMIN`."*
  - `backend/internal/transport/http/handler/support_handler.go:162-191` and `backend/internal/service/support_service.go:90-181`: A single `admin` or `support` user can resolve a dispute with `FULL_REFUND` or `PARTIAL_SPLIT` for any amount (e.g., > 500,000 paise / ₹5,000) and immediately trigger `s.payments.ProcessRefund` / `ProcessPartialRefund` without a second approver.
- **Reproduction Steps:**
  1. Authenticate as a single `support` role user.
  2. Call `POST /api/v1/disputes/{id}/resolve` with `resolution_outcome: "FULL_REFUND"` on a booking > ₹5,000.
  3. Observe `200 OK` and immediate refund execution without a pending dual-approval state.
- **Recommended Fix:**
  - Enforce a `pending_second_approval` state in `SupportService.ResolveDisputeWithOutcome` whenever `customerRefundPaise > 500000` (₹5,000), requiring a distinct `admin` user ID (`approver_id != resolver_id`) before invoking `PaymentService.ProcessRefund` / `ProcessPartialRefund`.

---

### SEC-004 — In-Memory Rate Limiter & Spoofable `X-Forwarded-For` Bypass
- **Priority / Severity:** **P1 (High)**
- **Affected Functionality:** API & OTP rate limiting (`POST /api/v1/auth/otp/send`, `POST /api/v1/auth/otp/verify`, all `/api/v1/*` routes).
- **Evidence:**
  - `security/THREAT_MODEL.md:16` specifies: *"Distributed Redis token bucket rate limiting (10 req/min for OTP, 100 req/min for search)"*.
  - `backend/internal/transport/middleware/ratelimit.go:17-22,34-40`: Uses a per-process in-memory `map[string]*rateBucket` (not Redis), keyed by `clientIPKey(r)` (`r.RemoteAddr`).
  - `backend/internal/transport/http/router.go:46-47,51`: Limits are `300/min` (API) and `30/min` (OTP — 3x higher than Threat Model's `10/min`), and `chimw.RealIP` is applied globally **without** trusted-proxy filtering, overwriting `r.RemoteAddr` from client-supplied `X-Forwarded-For` / `X-Real-IP`.
- **Reproduction Steps:**
  1. Send 31 requests to `POST /api/v1/auth/otp/send` while rotating `X-Forwarded-For: 10.0.0.1`, `10.0.0.2`, etc.
  2. Observe `RateLimiter` creates a fresh bucket per spoofed header and never returns `429 Too Many Requests`.
- **Recommended Fix:**
  - Implement distributed Redis-backed rate limiting (matching `THREAT_MODEL.md`: `10 req/min` for OTP, per-phone + per-IP keys).
  - Strip/ignore `X-Forwarded-For` unless `r.RemoteAddr` is a trusted ingress/Cloudflare CIDR.

---

### SEC-005 — Threat Model Drift: Opaque 7-Day Tokens vs. RS256/EdDSA 1h JWT + Rotation
- **Priority / Severity:** **P1 (High)**
- **Affected Functionality:** Authentication & session lifecycle (`backend/internal/service/auth_service.go`, `backend/internal/transport/middleware/auth.go`).
- **Evidence:**
  - `security/THREAT_MODEL.md:12`: Claims *"Strong JWT with RS256/EdDSA signing, short-lived tokens (1h), and secure refresh tokens with rotation."*
  - `backend/internal/config/config.go:132-134`: Configures `JWTSecret` (symmetric), `AccessTokenTTL = 15m`, `RefreshTokenTTL = 7*24h`.
  - `backend/internal/service/auth_service.go:154-167`: Issues a single opaque random token (`GenerateSessionToken`) valid for `sessionTTL` (7 days) with no refresh token rotation and no JWT RS256/EdDSA signing.
- **Reproduction Steps:**
  1. Call `POST /api/v1/auth/otp/verify`.
  2. Inspect response (`auth_handler.go:84-88`): returns a single `token` with `expires_at` 7 days in the future and no `refresh_token`.
- **Recommended Fix:**
  - Either implement short-lived (15m–1h) access tokens + rotating refresh tokens (recommended for mobile/web) or update `THREAT_MODEL.md` to accurately document the SHA-256 opaque session model and reduce idle/absolute TTLs.

---

### SEC-006 — Client-Asserted `DPDPMiddleware` Headers Are Unverified & Unenforced
- **Priority / Severity:** **P1 (High)**
- **Affected Functionality:** Privacy consent enforcement (`backend/internal/transport/middleware/dpdp.go`).
- **Evidence:**
  - `backend/internal/transport/middleware/dpdp.go:31-41`: Reads `X-Nenav-Analytics-Consent`, `X-Nenav-Location-Consent`, `X-Nenav-Marketing-Consent` directly from HTTP request headers without checking the `consents` ledger in PostgreSQL.
  - Furthermore, grep across `backend/` shows `middleware.GetDPDPConsents` is **only** called in `backend/tests/privacy_e2e_test.go:292` and never in any production handler/service.
- **Reproduction Steps:**
  1. Revoke `precise_location` consent in `POST /api/v1/privacy/consents`.
  2. Send a request with `X-Nenav-Location-Consent: true` — middleware trusts the header, and handlers do not consult either the header or DB consent state.
- **Recommended Fix:**
  - Resolve authoritative consent flags from `store.GetActiveConsents(ctx, userID)` rather than trusting client-supplied HTTP headers, and enforce them in location/analytics/matching paths.

---

### SEC-007 — CI/CD Pipeline Lacks Security & Test Gates (SAST, Secret Scan, Dependency Audit, Tests)
- **Priority / Severity:** **P1 (High)**
- **Affected Functionality:** `.github/workflows/ecosystem-ci.yml`.
- **Evidence:**
  - `.github/workflows/ecosystem-ci.yml:1-29` only runs `./scripts/validate-ecosystem.sh` and `char0n/swagger-editor-validate@v1` on `contracts/openapi/nenav-api.v1.yaml`.
  - There are **no** CI jobs for: Go `go test -race`, `govulncheck`, `gosec`, Python `pytest`/`bandit`/`pip-audit`, `npm audit` / `vite build`, `flutter test`, or secret scanning (`gitleaks`/`trufflehog`).
- **Recommended Fix:**
  - Add mandatory CI workflows for `gitleaks`, `govulncheck` + `gosec`, `pip-audit`, `npm audit`, `go test -race ./...`, `pytest`, and `flutter test` on all PRs to `main`.

---

### SEC-008 — Mobile `flutter_secure_storage` Dependency Missing from `package_config.json` in `NENAV-USER`
- **Priority / Severity:** **P2 (Medium)**
- **Affected Functionality:** `repositories/NENAV-USER/apps/mobile/customer-app` secure token storage & test/build reproducibility.
- **Evidence:**
  - `pubspec.yaml:39` declares `flutter_secure_storage: ^9.2.2`, and `lib/core/session/session_manager.dart:2` imports it, but `.dart_tool/package_config.json` does not contain `flutter_secure_storage`. Running `flutter test --no-pub test/screenshot_generator_test.dart` fails with `Error: Not found: 'package:flutter_secure_storage/flutter_secure_storage.dart'`.
- **Recommended Fix:**
  - Run `flutter pub get` and commit/verify lockfile (`pubspec.lock`) consistency in CI so offline/deterministic builds (`--no-pub`) resolve `flutter_secure_storage`.

---

### SEC-009 — Web Portals Default to Insecure `http://localhost:8080` & Lack Runtime Origin/CSP Hardening
- **Priority / Severity:** **P2 (Medium)**
- **Affected Functionality:** `admin-web` (`src/api/client.js:1`), `customer-web` (`src/api/apiClient.js:2`), `support-portal` (`src/App.jsx:4`).
- **Evidence:**
  - `admin-web/src/api/client.js:1`: `export const API_BASE = import.meta.env.VITE_API_BASE || 'http://localhost:8080/api/v1';`
  - `customer-web/src/api/apiClient.js:2`: `const BASE_URL = import.meta.env.VITE_API_URL || 'http://localhost:8080/api/v1';`
  - No `Content-Security-Policy` meta/header configuration exists in the Vite web apps' `index.html` or hosting config.
- **Recommended Fix:**
  - Fail build or warn if `VITE_API_BASE` / `VITE_API_URL` is unset in production builds (`import.meta.env.PROD`), and configure strict CSP headers at CDN/reverse proxy.

---

### SEC-010 — Unauthenticated `/metrics` Endpoint Exposes Operational Telemetry
- **Priority / Severity:** **P3 (Low)**
- **Affected Functionality:** `GET /metrics` (`backend/internal/transport/http/router.go:73`).
- **Evidence:**
  - `router.go:73` mounts `metrics.HandleMetrics` outside `RequireAuth` and outside IP/network restrictions, exposing uptime, total request counts, and 5xx error counts publicly.
- **Recommended Fix:**
  - Restrict `/metrics` to an internal/scrape port, VPC CIDR allowlist, or Prometheus bearer token.
