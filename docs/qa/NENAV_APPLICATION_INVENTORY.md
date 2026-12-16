# NENAV — Application, Screen, API & Database Inventory

## 1. Applications
1. **Go Core API (`backend/`)** — Go Chi REST + SSE server (`:8080`), 31 OpenAPI paths, 9 SQL migrations, `MemoryStore` + `postgres.DB` (`pgxpool`), `PayoutWorker` & `RetentionWorker`.
2. **Algorithms Service (`services/algorithms/`)** — FastAPI (`:8001`), 4 endpoints (`/health`, `/ready`, `/internal/v1/matching/rank`, `/internal/v1/pricing/estimate`).
3. **Customer Mobile (`repositories/NENAV-USER/apps/mobile/customer-app/`)** — Flutter iOS/Android app, 282 Dart files, 33 `GoRoute` entries, 20 Dart test files, 17 golden targets.
4. **Customer Web (`repositories/NENAV-USER/apps/web/customer-web/`)** — React + Vite SPA (`:5176`), 5 primary tabs + 24 modal/sheet views, `apiClient.js`.
5. **Professional Mobile (`repositories/NENAV-PROF/apps/mobile/professional-app/`)** — Flutter iOS/Android app, 225 Dart files, 122 routed screens + 37 shell/pushed screens, 23 shared components, 8 Dart test files.
6. **Professional Web (`repositories/NENAV-PROF/apps/web/professional-web/`)** — Empty placeholder (`.gitkeep` only).
7. **Admin Web (`repositories/NENAV-ADMIN/apps/admin-web/`)** — React + Vite SPA (`:5173`), 8 operational tabs (`overview`, `control-room`, `bookings`, `kyc`, `dispatch`, `disputes`, `payouts`, `audit`), Sign-In modal, SSE `EventSource`.
8. **Support Portal (`repositories/NENAV-SUPPORT/apps/support-portal/`)** — React + Vite SPA (`:5174`), Phone OTP login + 3 tabs (`intake`, `status`, `queue`).
9. **Help Center (`repositories/NENAV-SUPPORT/apps/help-center/`)** — React + Vite static SPA (`:5175`), 5 category tabs, 12 static markdown articles.

## 2. Database Tables (`backend/migrations/000001`–`000009`)
`users`, `otp_requests`, `sessions`, `audit_log`, `categories`, `trades`, `addresses`, `prof_profiles`, `bookings`, `job_events`, `payments`, `refunds`, `disputes`, `ratings`, `workpasses`, `consents`, `data_subject_requests`, `grievances`, `privacy_access_logs`, `nominees`, `data_breaches`, `ledger_accounts`, `ledger_entries`, `payouts`, `cancellation_fees`.
