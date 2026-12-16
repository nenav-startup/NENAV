# NENAV — Phase 1.5 Frontend & Mobile Engineering Audit

**Date:** 2026-12-01  
**Auditor:** Engineering Lead  
**Mode:** Read-only code inspection (zero source modifications)  
**Targets Inspected:**
1. `.worktrees/NENAV-USER-rebuild/apps/mobile/customer-app/` (Flutter Customer App)
2. `repositories/NENAV-USER/apps/web/customer-web/` (React/Vite Customer Web)
3. `repositories/NENAV-PROF/apps/mobile/professional-app/` (Flutter Professional App)
4. `repositories/NENAV-ADMIN/apps/admin-web/` (React/Vite Admin Portal)
5. `repositories/NENAV-SUPPORT/apps/support-portal/` (React/Vite Support Portal)

---

## 1. Executive Summary: Implemented vs. Mock/Stubbed vs. Missing

| Capability / Flow | `customer-app` (Flutter) | `customer-web` (React/Vite) | `professional-app` (Flutter) | `admin-web` (React/Vite) | `support-portal` (React/Vite) |
| :--- | :--- | :--- | :--- | :--- | :--- |
| **API Client & Config** | **Implemented** (`dart:io` `HttpClient`, env-driven `AppConfig`) | **Stubbed / Dead Code** (`apiClient.js` exists, 0 imports) | **Partial** (`Dio` + `AuthInterceptor`, prod URL default) | **Implemented** (`fetch` + `EventSource` SSE) | **Implemented** (`fetch` w/ Vite `/api` proxy) |
| **Auth / OTP & Session** | **Implemented** (OTP send/verify + `FlutterSecureStorage`; demo fallback gated) | **Missing** (no login/auth UI; `apiClient` unused) | **Broken / Bypassed** (`AuthStateNotifier` defaults `true`, `/auth/login` mismatch, `MockDataStore` fallback) | **Implemented** (OTP + manual token paste; `localStorage`; payload mismatch `otp` vs `code`) | **Implemented** (OTP login; `localStorage`; leaks dev OTP in UI) |
| **Route / Role Guards** | **Missing** (`GoRouter` has no `redirect` auth guard) | **Missing** (tab/modal state only, no router) | **Broken** (`initialLocation: '/home'`, `/setup/*`, `/kyc/*`, `/job-discovery/*` exempted) | **Partial** (401 triggers modal, no client role check, manual token paste allowed) | **Missing** (any phone OTP user can log in; no role check) |
| **Booking / Quote / Rebook / Cancel** | **Partial** (`calculateQuote`, `createBooking`, `cancelBooking` wired; `getBookings` & `reschedule` mock/stubbed) | **Mock/Stubbed** (`AppContext` + `INITIAL_BOOKINGS` + local math) | **Mock/Stubbed** (all jobs from `kMockJobs` in `MockDataStore`) | **Implemented** (Stuck bookings, force-assign, cancel) | **N/A** (accepts raw Booking UUID input) |
| **Worker Discovery & Matching** | **Mock/Stubbed** (`getWorkers()` unused; UI reads `WorkerModel.sampleWorkers`) | **Mock/Stubbed** (`WORKERS` static array + 700ms timer animation) | **Mock/Stubbed** (`JobRepository.goOnline/goOffline` commented out; `kMockJobs`) | **Implemented** (`GET /profs` + `computeClusterSupply` 15km geo) | **Missing** |
| **Live Tracking / SSE / Chat** | **Mock/Stubbed** (no SSE/WebSocket; local `Timer.periodic`, `_BookingChatSheet` mock) | **Mock/Stubbed** (`MapSimulation`, `VoiceInputSimulator`, `alert()`) | **Mock/Stubbed** (mock map, `// TODO` for safety/maps/contact, hardcoded OTP `1234`) | **Implemented** (`EventSource` on `/realtime/stream?channel=admin:marketplace`) | **Missing** |
| **Payments / Pricing / Wallet** | **Partial** (`confirmOnlinePayment` + polling + `Idempotency-Key`; demo bypass) | **Mock/Stubbed** (local state `handlePayJob` + `alert()`) | **Mock/Stubbed** (static earnings/payout UI) | **Implemented** (`customer_refund_paise` / `worker_release_paise` in dispute resolution) | **Implemented** (read-only paise display on dispute lookup) |
| **KYC / Disputes / Support / Privacy** | **Partial** (DSR erasure wired; FAQ/Notifications use `MockNenavData`; rating support `// TODO`) | **Mock/Stubbed** (`alert()` stubs for Safety/Support/Dispute) | **Partial** (`PrivacyRepository` wired; KYC/doc uploads use `MockDataStore`) | **Partial** (Dispute resolve **Implemented**; KYC Approve/Reject **Stubbed/404**) | **Partial** (Dispute create & lookup by ID **Implemented**; no list/queue/SOS) |
| **Firebase / Firestore Remnants** | **Clean** (0 references) | **Clean** (0 references) | **Clean** (0 references) | **Clean** (0 references) | **Clean** (0 references) |
| **Automated Tests** | **Mixed** (real unit/repo tests + widget/golden tests with `test/failures/` diffs) | **Missing** (0 test files, no test runner) | **Mixed** (1 real API error test + UI smoke tests against `MockDataStore`) | **Missing** (0 test files, no test runner) | **Missing** (0 test files, no test runner) |

---

## 2. Prioritized Findings (P0–P4)

### P0 — Blocker / Critical

1. **`professional-app`: Auth state initializes as `true` and `MockDataStore` bypasses authentication**
   - **Evidence:**
     - `repositories/NENAV-PROF/apps/mobile/professional-app/lib/features/auth/data/auth_repository.dart#L104-L106`: `AuthStateNotifier(this.repository) : super(true)` initializes authenticated state to `true` before async `_checkStatus()` completes.
     - `repositories/NENAV-PROF/apps/mobile/professional-app/lib/features/auth/data/auth_repository.dart#L86-L89`: `isAuthenticated()` returns `(token != null && token.isNotEmpty) || _fallbackMockStore.isAuthenticated`.
     - `repositories/NENAV-PROF/apps/mobile/professional-app/lib/core/router/app_router.dart#L150-L170`: `initialLocation: '/home'` and `redirect` explicitly exempts `/setup`, `/kyc`, `/profile`, `/skills`, `/availability`, `/job-discovery`, and `/job-evaluation` from auth checks (`!isAuth && !isPublicRoute && !isSetupRoute`).
   - **Impact:** Unauthenticated users land directly on `/home` and can access protected onboarding, KYC, and job-discovery routes.

2. **`customer-app`: Missing Android `INTERNET` permission**
   - **Evidence:** `.worktrees/NENAV-USER-rebuild/apps/mobile/customer-app/android/app/src/main/AndroidManifest.xml#L1-L5` omits `<uses-permission android:name="android.permission.INTERNET"/>` (which is present in `repositories/NENAV-PROF/apps/mobile/professional-app/android/app/src/main/AndroidManifest.xml#L2`).
   - **Impact:** Release Android builds will fail all network requests with `SocketException`.

3. **`customer-web`: Entire application is a static mock prototype; `apiClient.js` is dead code**
   - **Evidence:**
     - `repositories/NENAV-USER/apps/web/customer-web/src/api/apiClient.js#L1-L105`: Implements `ApiClient` for `/auth/otp/*`, `/bookings/*`, `/profs`, `/payments/cash-confirm`, but has **0 imports** anywhere in `src/`.
     - `repositories/NENAV-USER/apps/web/customer-web/src/context/AppContext.jsx#L8-L38, L70-L82, L124-L268`: All bookings, workers, wallet, notifications, and active job timers run purely in local React state initialized from `src/data/*.js`, with `alert()` calls across `WalletView.jsx`, `AccountView.jsx`, `SafetyModal.jsx`, `SupportModal.jsx`, `ReceiptModal.jsx`, and `BookingFlowModal.jsx`.
   - **Impact:** Customer web portal has zero live backend connectivity, no login flow, and no real persistence.

4. **`professional-app`: Auth & Job endpoints mismatched or commented out**
   - **Evidence:**
     - `repositories/NENAV-PROF/apps/mobile/professional-app/lib/features/auth/data/auth_repository.dart#L20-L26`: `verifyOtp` posts `{ phone_number, otp }` to `/auth/login`, whereas `requestOtp` (`L49-L55`) posts `{ phone, country_code, purpose }` to `/auth/otp/send`, and all other NENAV apps + Go backend use `/auth/otp/verify`.
     - `repositories/NENAV-PROF/apps/mobile/professional-app/lib/features/auth/presentation/screens/otp_verification_screen.dart#L88-L90`: UI reads `authStateProvider` (from `mock_data_store.dart`), not `newAuthStateProvider` / `AuthRepository`.
     - `repositories/NENAV-PROF/apps/mobile/professional-app/lib/features/job_discovery/data/job_repository.dart#L12-L28`: `goOnline()` and `goOffline()` have `// PROD CODE: await dio.post(...)` commented out and call `_fallbackMockStore.toggleStatus()`.
   - **Impact:** Professional OTP verification targets a non-existent `/auth/login` endpoint, and worker availability toggling never hits the backend.

---

### P1 — High

5. **`admin-web` vs `support-portal`: OTP verification request/response contract mismatch**
   - **Evidence:**
     - `repositories/NENAV-ADMIN/apps/admin-web/src/api/client.js#L83-L88`: Sends `{ phone, country_code, otp: code }` and `App.jsx#L247` reads `res?.access_token || res?.token`.
     - `repositories/NENAV-SUPPORT/apps/support-portal/src/App.jsx#L146-L162`: Sends `{ phone, country_code, code: otpCode }` and only accepts `data?.token` (fails if backend returns `access_token` without `token`).
   - **Impact:** One of the two portals is misaligned with the backend OTP verify payload (`code` vs `otp`), and `support-portal` is brittle to `access_token` responses.

6. **`admin-web`: Bearer token leaked in SSE URL query string & stored in `localStorage` without role check**
   - **Evidence:**
     - `repositories/NENAV-ADMIN/apps/admin-web/src/api/client.js#L195-L202`: Passes admin token in URL query string `?channel=admin:marketplace&token=...` (exposed in browser history, proxy logs, and server access logs).
     - `repositories/NENAV-ADMIN/apps/admin-web/src/api/client.js#L3-L23` & `App.jsx#L260-L267`: Stores admin token in `localStorage` (`nenav_admin_token`) and allows arbitrary manual token paste without client-side role verification.
   - **Impact:** Elevated XSS token theft risk and credential leakage via URL query parameters.

7. **`admin-web`: KYC Approve/Reject action is stubbed against non-existent backend route**
   - **Evidence:** `repositories/NENAV-ADMIN/apps/admin-web/src/api/client.js#L100-L107` & `App.jsx#L293-L305`: Code comment notes backend `router.go` lacks `/admin/profs/:id/kyc`; clicking Approve/Reject surfaces a 404/405 error banner.
   - **Impact:** Admins cannot approve or reject worker KYC from the Admin Portal.

8. **`support-portal`: Leaks dev OTP in UI & lacks role guard / ticket queue / SOS**
   - **Evidence:**
     - `repositories/NENAV-SUPPORT/apps/support-portal/src/App.jsx#L131-L133, L291-L295`: Renders `data.code || data.otp` as `Dev verification code` directly in the DOM if returned by API.
     - `repositories/NENAV-SUPPORT/apps/support-portal/src/App.jsx#L49-L67, L280-L534`: Stores token in `localStorage` (`nenav_support_token`), has no role guard, and only supports creating a dispute or looking up a single dispute by UUID (no ticket queue, no SLA dashboard, no SOS handling).

9. **`customer-app`: Missing `GoRouter` auth guard & incomplete API wiring**
   - **Evidence:**
     - `.worktrees/NENAV-USER-rebuild/apps/mobile/customer-app/lib/core/router/app_router.dart#L24-L206`: No `redirect` callback; deep-linking to `/home`, `/booking/new`, `/checkout/:id`, or `/active-job/:id` bypasses authentication.
     - `NenavRepository.getWorkers()` (`nenav_repository.dart#L128-L144`) and `getBookings()` (`L147-L163`) are never invoked by `home_screen.dart`, `bookings_list_screen.dart`, or `worker_selection_view.dart`, which read `WorkerModel.sampleWorkers` and `BookingModel.sampleList` directly.
     - `active_job_screen.dart#L20-L92` has no SSE/realtime subscription (uses hardcoded `_elapsedSeconds = 42 * 60 + 18`, `BookingModel.sampleActive`, and local mock `_BookingChatSheet`).
     - `reschedule_booking_screen.dart#L53-L90` uses hardcoded `'Oct ${12 + index}'` dates with no backend API call.

10. **`professional-app`: Network errors silently swallowed in `AuthRepository` & `PrivacyRepository`**
    - **Evidence:**
      - `repositories/NENAV-PROF/apps/mobile/professional-app/lib/features/auth/data/auth_repository.dart#L57-L60, L69-L73`: `requestOtp` and `deleteAccount` catch `(_)` and return `true` even on network/4xx/5xx failures.
      - `repositories/NENAV-PROF/apps/mobile/professional-app/lib/features/account/data/privacy_repository.dart#L36-L40, L51-L54`: `syncConsent` and `fetchActiveConsents` silently fall back to local defaults on error.

---

### P2 — Medium

11. **`professional-app`: `assets:` section commented out in `pubspec.yaml`**
    - **Evidence:** `repositories/NENAV-PROF/apps/mobile/professional-app/pubspec.yaml#L66-L69`: `# assets:` is commented out despite `assets/brand/nenav_symbol_gold.png` existing on disk.

12. **`professional-app`: Active job navigation, check-in, and evidence are mocked**
    - **Evidence:**
      - `repositories/NENAV-PROF/apps/mobile/professional-app/lib/features/active_job/presentation/screens/navigate_to_customer_screen.dart#L21-L28, L71, L118, L149, L155`: Uses `kMockJobs` and has 4 `// TODO`s for Safety Sheet, external maps, and customer contact.
      - `arrival_checkin_screen.dart#L55, L71`: Hardcoded mock OTP `1234` and `kMockJobs`.
      - `work_evidence_screen.dart#L29-L31`: Appends `'mock_photo_${_photos.length}.jpg'`.

13. **`support-portal`: Production `API_BASE` defaults to empty string**
    - **Evidence:** `repositories/NENAV-SUPPORT/apps/support-portal/src/App.jsx#L4` & `vite.config.js#L8-L13`: `VITE_API_BASE_URL || ''` relies on Vite's dev proxy for `/api`; production static builds without `VITE_API_BASE_URL` will fail unless served behind a same-origin reverse proxy.

14. **`customer-app`: `rating_review_screen.dart` & `inbox_screen.dart` incomplete/mocked**
    - **Evidence:**
      - `.worktrees/NENAV-USER-rebuild/apps/mobile/customer-app/lib/features/rating/presentation/screens/rating_review_screen.dart#L414`: `// TODO: Navigate to support`.
      - `.worktrees/NENAV-USER-rebuild/apps/mobile/customer-app/lib/features/inbox/presentation/screens/inbox_screen.dart#L268-L270`: Renders `MockFaqItem.items` and `MockNotificationItem.feed`.

---

### P3 / P4 — Low / Info & Test Quality

15. **Web apps (`customer-web`, `admin-web`, `support-portal`) have zero automated tests**
    - None of the three `package.json` files include `vitest`, `jest`, or `@testing-library/react`; only `customer-web` has `oxlint` (`package.json#L9`).

16. **`customer-app` test suite has unresolved golden failure diffs committed**
    - `.worktrees/NENAV-USER-rebuild/apps/mobile/customer-app/test/phase_1_rebuild_slice_test.dart`: Real unit tests verifying `AppConfig.allowMockFallbacks`, `Idempotency-Key` attachment, and error propagation via `_FakeApiClient`.
    - `.worktrees/NENAV-USER-rebuild/apps/mobile/customer-app/test/widget_test.dart`: UI smoke tests in demo mode (`AppConfig.isDemoMode` auto-enables when `Platform.environment.containsKey('FLUTTER_TEST')` in `app_config.dart#L31`).
    - `.worktrees/NENAV-USER-rebuild/apps/mobile/customer-app/test/failures/`: Contains golden image diff PNGs (`journey2_*`, `journey3_*`), indicating unresolved golden test failures.

17. **`professional-app` test suite relies heavily on `MockDataStore`**
    - `repositories/NENAV-PROF/apps/mobile/professional-app/test/auth_security_alignment_test.dart#L28-L63`: Real unit tests for `defaultApiBaseUrl`, `BookingModel` JSON roundtrip, and `AuthRepository.verifyOtp` error propagation.
    - `test/widget_test.dart` & `test/flow2_kyc_verification_test.dart`–`test/flow7_job_evaluation_test.dart`: Widget/UI smoke tests rendering screens against `MockDataStore`.

18. **Dead/unused export in `admin-web`**
    - `repositories/NENAV-ADMIN/apps/admin-web/src/api/client.js#L110-L112`: `fetchAllBookings` (`/admin/bookings`) is exported but never imported or used in `App.jsx`.
