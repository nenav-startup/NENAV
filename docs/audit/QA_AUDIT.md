# NENAV — Phase 1.9 QA & Testing Audit

**Audit Date:** 2026-12-01  
**Auditor:** QA & Security Lead (NENAV)  
**Scope:** Go Backend (`backend/tests/`), Python Algorithms (`services/algorithms/tests/`), Customer App (`repositories/NENAV-USER/apps/mobile/customer-app/test/` & `.worktrees/NENAV-USER-rebuild/apps/mobile/customer-app/test/`), Professional App (`repositories/NENAV-PROF/apps/mobile/professional-app/test/`), Web Portals (`admin-web`, `support-portal`, `customer-web`).

---

## 1. Executive Summary & Test Execution Matrix

**Verdict:** **CONDITIONAL NO-GO** (Failing `screenshot_generator_test.dart` in both `NENAV-USER` and `.worktrees/NENAV-USER-rebuild`, zero tests across all 3 web portals, zero real DB/Redis integration tests, and zero performance/load benchmarks).

### Live Verification Runs (2026-12-01)

| Component | Command Executed | Result | Observed Details |
| :--- | :--- | :--- | :--- |
| **Go Backend** | `go test -count=1 -race ./...` | **PASS** | `internal/config` (1.334s), `internal/repository/postgres` (1.167s), `tests` (1.456s) passed; 22 other packages have `[no test files]`. |
| **Algorithms Service** | `.venv/bin/pytest -v` | **PASS** | `5 passed` in `0.39s` (`tests/test_api.py`). |
| **Customer App (`NENAV-USER` main)** | `flutter test --no-pub test/screenshot_generator_test.dart` | **FAIL** | Compilation failed: `package:flutter_secure_storage/flutter_secure_storage.dart` not found in `.dart_tool/package_config.json`. (Baseline report: 248 passed, 1 failed). |
| **Customer App (`.worktrees/NENAV-USER-rebuild`)** | `flutter test --no-pub` | **FAIL** | `62 passed, 1 failed`: `screenshot_generator_test.dart: Capture screens to PNG` threw `Multiple exceptions (12)`. |
| **Professional App (`NENAV-PROF`)** | Baseline: `flutter analyze --no-pub && flutter test --no-pub` | **PASS** | `112` tests passed, `No issues found!` (verified 8 test files on disk). |
| **Web Portals (`admin-web`, `support-portal`, `customer-web`)** | `package.json` inspection | **NO TESTS** | None of the 3 web portals define a `test` script or any unit/E2E test files. |

---

## 2. Detailed QA & Testing Findings

### QA-001 — `NENAV-USER` (`main`) Fails `screenshot_generator_test.dart` Compilation (`flutter_secure_storage` Unresolved)
- **Priority / Severity:** **P0 (Blocker)**
- **Affected Functionality:** Customer App CI test suite (`repositories/NENAV-USER/apps/mobile/customer-app/test/screenshot_generator_test.dart`).
- **Evidence:**
  - Command `flutter test --no-pub test/screenshot_generator_test.dart` exited non-zero: `Error: Not found: 'package:flutter_secure_storage/flutter_secure_storage.dart'` at `lib/core/session/session_manager.dart:2`.
  - `pubspec.yaml:39` declares `flutter_secure_storage: ^9.2.2`, but `.dart_tool/package_config.json` lacks it.
- **Reproduction Steps:**
  1. `cd repositories/NENAV-USER/apps/mobile/customer-app`
  2. Run `flutter test --no-pub test/screenshot_generator_test.dart`
- **Recommended Fix:**
  - Run `flutter pub get` in `repositories/NENAV-USER/apps/mobile/customer-app`, verify `pubspec.lock`, and ensure CI runs `flutter pub get` before `flutter test`.

---

### QA-002 — `.worktrees/NENAV-USER-rebuild` Fails `screenshot_generator_test.dart` at Runtime (`Multiple exceptions (12)`)
- **Priority / Severity:** **P1 (High)**
- **Affected Functionality:** Customer App rebuild worktree (`test/screenshot_generator_test.dart: Capture screens to PNG`).
- **Evidence:**
  - `flutter test --no-pub` in `.worktrees/NENAV-USER-rebuild/apps/mobile/customer-app` reported `00:14 +62 -1` with `Multiple exceptions (12) were detected during the running of the current test, and at least one was unexpected.`
- **Reproduction Steps:**
  1. `cd .worktrees/NENAV-USER-rebuild/apps/mobile/customer-app`
  2. Run `flutter test --no-pub test/screenshot_generator_test.dart`
- **Recommended Fix:**
  - Inspect the 12 widget/layout/HTTP exceptions in `screenshot_generator_test.dart`, inject a mock `HttpClient` / `AppConfig.setDemoMode(true)` where needed, and fix overflowing/missing provider dependencies.

---

### QA-003 — Zero Automated Tests in All Three Web Portals (`admin-web`, `support-portal`, `customer-web`)
- **Priority / Severity:** **P1 (High)**
- **Affected Functionality:** Admin Portal, Support Portal, and Customer Web UI & API integration.
- **Evidence:**
  - `repositories/NENAV-ADMIN/apps/admin-web/package.json`: scripts are only `dev`, `build`, `preview`.
  - `repositories/NENAV-SUPPORT/apps/support-portal/package.json`: scripts are only `dev`, `build`, `preview`.
  - `repositories/NENAV-USER/apps/web/customer-web/package.json`: scripts are `dev`, `build`, `lint`, `preview`.
  - Zero unit, component, or Playwright/Cypress E2E tests exist for login, KYC review, dispute arbitration (`PARTIAL_SPLIT`), or customer booking flows.
- **Recommended Fix:**
  - Add Vitest + React Testing Library unit/integration tests for API clients and critical flows (KYC approval, dispute resolution, booking checkout) plus Playwright smoke tests.

---

### QA-004 — Zero Live PostgreSQL/PostGIS & Redis Integration Tests (`backend/tests/integration/` Empty)
- **Priority / Severity:** **P1 (High)**
- **Affected Functionality:** SQL queries, migrations `000001`–`000009`, PostGIS spatial matching, atomic `ClaimBooking` row locking, and Redis pub/sub dispatch.
- **Evidence:**
  - `backend/tests/integration/` is an empty directory (`0` files).
  - `backend/internal/repository/postgres/store_test.go` only contains `TestPostgresStoreImplementsInterface` (a compile-time interface check).
  - All 27 test functions in `backend/tests/` run exclusively against `repository.NewMemoryStore()` and `NewMockDispatcher()`.
- **Recommended Fix:**
  - Add Testcontainers / Docker-Compose PostgreSQL+PostGIS+Redis integration tests verifying migrations `000001`–`000009`, `AnonymizeUserPII` SQL, `ClaimBooking` race safety, and `PostGIS` radius queries.

---

### QA-005 — Critical Security & Negative Test Gaps in `backend/tests/`
- **Priority / Severity:** **P1 (High)**
- **Affected Functionality:** IDOR/BOLA, RBAC, rate limiting, OTP brute-force lockout, and payload limits.
- **Evidence:**
  - `grep -rn "^func Test" backend/` confirms 32 tests total, with **no** tests exercising:
    1. Cross-user IDOR (`GET /bookings/{id}`, `POST /bookings/{id}/cancel`, `GET /disputes/{id}`, SSE channel subscription for another user's `booking:{id}`).
    2. RBAC denial (`user` or `prof` calling `/api/v1/admin/*`, `/api/v1/ops/*`, `/api/v1/disputes/{id}/resolve`).
    3. Rate-limit `429` enforcement (`otpLimiter` 30 req/min, `apiLimiter` 300 req/min).
    4. Check-in OTP brute-force lockout (`booking.ErrCheckinAttemptsLocked` -> `429`) and Login OTP `MaxAttempts` lockout.
    5. `BodySizeLimit` (>1 MB) `413` rejection.
- **Recommended Fix:**
  - Add a dedicated `backend/tests/security_negative_test.go` suite covering all 5 negative/security matrices above.

---

### QA-006 — Zero Performance, Load, or Benchmark Tests Across Backend & Algorithms
- **Priority / Severity:** **P2 (Medium)**
- **Affected Functionality:** Go API latency/concurrency, SSE fan-out under load, and Python `/internal/v1/matching/rank` latency with large candidate sets.
- **Evidence:**
  - `grep -rn "^func Benchmark" backend/` returned 0 matches.
  - `services/algorithms/tests/test_api.py` has 5 functional unit tests and no latency/load benchmarks (e.g., 500+ candidates).
- **Recommended Fix:**
  - Add Go `Benchmark*` tests for hot paths (pricing, auth validation, SSE broadcast) and a k6/Locust load test script targeting booking creation, matching, and SSE streams.

---

### QA-007 — `AppConfig.allowMockFallbacks` Masks Real Network Failures in `NENAV-USER` Development/Test Flows
- **Priority / Severity:** **P2 (Medium)**
- **Affected Functionality:** `NENAV-USER` repository calls (`cancelBooking`, `requestAccountDeletion`, etc.).
- **Evidence:**
  - `repositories/NENAV-USER/apps/mobile/customer-app/lib/core/network/nenav_repository.dart:205,221`: On any exception, if `AppConfig.allowMockFallbacks` is `true` (which is true in `development` and `FLUTTER_TEST` per `app_config.dart:81-84`), methods silently return `true` (success).
- **Recommended Fix:**
  - Restrict `allowMockFallbacks` strictly to explicit `NENAV_DEMO_MODE=true` so integration tests and local dev against the Go backend surface real HTTP errors instead of false-positive `true`.
