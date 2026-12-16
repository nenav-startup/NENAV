# NENAV — Broken User Journeys (`BROKEN_USER_JOURNEYS.md`)

**Date:** 2026-12-01  
**Author:** Product Manager (synthesized from Phase 1.1–1.11 Audits)  
**Scope:** End-to-end user journeys across all 4 personas (`NENAV-USER` Mobile, `NENAV-USER` Web, `NENAV-PROF` Mobile, `NENAV-ADMIN` & `NENAV-SUPPORT`) that **currently fail, corrupt state, misprice, or mislead users** in the audited codebase.

---

## 1. Customer Mobile Journeys (`NENAV-USER` Mobile)

| Journey ID | User Journey | Expected Behavior | Actual Broken Behavior & Exact Breakpoint | Root Cause IDs | Priority |
| :--- | :--- | :--- | :--- | :--- | :---: |
| **BJ-01** | **Onboarding & DPDP Consent** | User enters phone, affirmatively checks Terms/Privacy (`false` by default), receives real SMS OTP, verifies, and registers. | `phone_auth_screen.dart:33` pre-checks `_agreeToTerms = true` (DPDP violation); `L107-108` simulates OTP with `Future.delayed(600ms)` instead of calling `/auth/otp/send`; `GoRouter` (`app_router.dart:24-206`) has no `redirect` auth guard, allowing deep links to `/home` unauthenticated. | `PROD-002`, `UX-002`, `FRONTEND_MOBILE_AUDIT` #9 | **P0** |
| **BJ-02** | **Release Android Networking** | App makes HTTPS API calls to Go Core on Android release builds. | `AndroidManifest.xml:1-5` omits `<uses-permission android:name="android.permission.INTERNET"/>`—all network calls fail with `SocketException` on release Android. | `FRONTEND_MOBILE_AUDIT` #2 | **P0** |
| **BJ-03** | **Half-Day / Full-Day / Multi-Day Quote** | 4h Half-Day Electrician quotes ₹799 base wage; 8h Full-Day quotes ₹1,399; 3-Day Mason quotes ₹4,347. | `CalculateQuote()` (`booking.go:262`) ignores `BaseHalfDayRate`/`BaseFullDayRate` and multiplies `baseHourlyRate * hours`—overcharging by **+24.7% to +48.5%**. | `BIZ-001` | **P0** |
| **BJ-04** | **Online Escrow Checkout (Razorpay)** | Backend creates Razorpay Order ID; mobile completes SDK payment; webhook/confirm verifies HMAC and transitions booking to `searching`. | `CreateBooking` (`booking_service.go:168-180`) leaves `GatewayOrderID = ""` (never calls `gateway.CreateOrder`). `ConfirmOnlinePayment` fails HMAC verification in live mode; `HandleRazorpayWebhook` (`payment_handler.go:169`) passes `""` signature, discards the error, and returns `200 OK` leaving booking stuck in `pending_payment`. | `BACKEND_AUDIT` #1 | **P0** |
| **BJ-05** | **Worker Discovery & Live Job Tracking** | Customer sees real nearby verified PROFs, live status updates via SSE, and real chat/booking history. | `home_screen.dart`, `worker_selection_view.dart`, `bookings_list_screen.dart` read `WorkerModel.sampleWorkers` / `BookingModel.sampleList`; `active_job_screen.dart` uses hardcoded `_elapsedSeconds = 42*60+18` and mock `_BookingChatSheet`; `inbox_screen.dart` reads `MockNenavData`. | `FRONTEND_MOBILE_AUDIT` #9, #14, `UX-010` | **P1** |
| **BJ-06** | **Mid-Job Additional Work Approval** | Worker proposes labor extension; customer approves; platform fee + 18% GST + incremental escrow capture apply. | In Postgres, `b.AdditionalWork` is never persisted (`bookings_repo.go`), so `ApproveAdditionalWork` (`booking_service.go:365`) always fails (`AdditionalWork == nil`). In MemoryStore, it adds 0% fee and 0% GST (`BIZ-004`). Also `bookings.status` CHECK constraint rejects `additional_work_pending` (`23514`). | `DATABASE_AUDIT` #1, `BACKEND_AUDIT` #3, `BIZ-004` | **P0** |
| **BJ-07** | **Dispute Filing & Emergency SOS** | Tapping "Submit Dispute" freezes escrow on server (`POST /api/v1/disputes`); tapping "SOS" triggers backend alert + Ops phone outreach (<15m). | `dispute_modal.dart:171,242-248` toggles a fake photo string and closes locally without API call. `home_screen.dart:1276-1302` & `active_job_screen.dart:479-507` only show a local `SnackBar` for SOS. | `PROD-003`, `UX-001` | **P0** |
| **BJ-08** | **Privacy Consent, Data Export & Account Deletion** | Consent toggles persist to DB; Data Export downloads user's records; Account Deletion honors stated 30-day grace period (or states immediate erasure). | `privacy_settings_screen.dart` & `download_data_screen.dart` update local `setState` only. `account_screen.dart:1213` promises a 30-day grace period, but backend immediately scrubs `users` (while leaving KYC/nominees/IPs unscrubbed in `prof_profiles`/`nominees`). | `DPDP-001`–`DPDP-004` | **P0** |

---

## 2. Customer Web Journeys (`NENAV-USER` Web)

| Journey ID | User Journey | Expected Behavior | Actual Broken Behavior & Exact Breakpoint | Root Cause IDs | Priority |
| :--- | :--- | :--- | :--- | :--- | :---: |
| **BJ-09** | **Web Login, Booking, Payment & Dispute** | Customer logs in via OTP, creates a real booking, pays or selects COD, and files disputes if needed. | `customer-web/src/api/apiClient.js` has **0 imports** across `src/`. `AppContext.jsx` initializes from `src/data/*.js`; all booking, payment (`handlePayJob`), safety, support, and dispute (`DisputeModal.jsx:24`) actions are local state + `alert()`. | `PROD-004`, `FRONTEND_MOBILE_AUDIT` #3 | **P0** |

---

## 3. Skilled Worker Journeys (`NENAV-PROF` Mobile)

| Journey ID | User Journey | Expected Behavior | Actual Broken Behavior & Exact Breakpoint | Root Cause IDs | Priority |
| :--- | :--- | :--- | :--- | :--- | :---: |
| **BJ-10** | **Worker Login, Auth Guard & Availability** | Unauthenticated worker lands on login, verifies OTP via `/auth/otp/verify`, and toggles Online/Offline via backend. | `AuthStateNotifier` (`auth_repository.dart:104`) defaults to `true`; `app_router.dart:150` starts at `/home` and exempts `/setup`, `/kyc`, `/job-discovery`; `verifyOtp` (`L20-26`) calls non-existent `/auth/login`; `goOnline/goOffline` (`job_repository.dart:12-28`) are commented out and use `MockDataStore`. | `FRONTEND_MOBILE_AUDIT` #1, #4 | **P0** |
| **BJ-11** | **Job Discovery, Matching & Post-Job Re-Availability** | Worker receives real dispatched jobs ranked by Python Algorithms, completes a job, and becomes available for the next job. | Go `AlgorithmsClient` (`algorithms_client.go:33-51`) sends mismatched JSON causing HTTP `422` on every FastAPI call; `MatchWorker` (`matching_service.go:86`) sets `IsAvailable = false` on match, and **no code anywhere** sets `IsAvailable = true` after completion/cancellation—locking workers out after 1 job. | `BACKEND_AUDIT` #2, #6 | **P0** |
| **BJ-12** | **Arrival Check-In (4-Digit OTP) & Evidence** | Worker enters customer's 4-digit OTP (`POST /bookings/{id}/checkin`) and uploads real site photos. | `arrival_checkin_screen.dart:55-63` hardcodes `if (_otpValue == '1234')` and displays `'Invalid Check-in Code. (Use 1234)'`. In Postgres, `CheckinAttempts` always reloads as `0`, bypassing the 5-attempt lockout. `work_evidence_screen.dart:29` appends mock filenames. | `UX-003`, `BACKEND_AUDIT` #3, `FRONTEND_MOBILE_AUDIT` #12 | **P0** |
| **BJ-13** | **Worker Dispute, Support & Vernacular UI** | Worker reads UI in Telugu/Hindi, files a dispute with photos, or taps Support categories. | **0** `AppLocalizations` string tables exist (`PROD-005`). `job_dispute_screen.dart:115,132` has dead `() {}` photo button and local `SnackBar` submit. `support_screen.dart:51-77` has dead `onTap: () {}` on all 4 categories. | `PROD-003`, `PROD-005`, `UX-005` | **P0** |
| **BJ-14** | **Worker Payouts & COD Ledger Settlement** | Worker sees real earnings, T+1/48h hold status, and `-₹500` COD cap warnings. | `payout_screen.dart` uses `MockDataStore`. Backend `000009` ledger, `payouts`, and `-₹500` COD cap are completely unwired (`BIZ-002`). | `BIZ-002`, `PROD-004` | **P0** |

---

## 4. Ops, Admin & Support Journeys (`NENAV-ADMIN` & `NENAV-SUPPORT`)

| Journey ID | User Journey | Expected Behavior | Actual Broken Behavior & Exact Breakpoint | Root Cause IDs | Priority |
| :--- | :--- | :--- | :--- | :--- | :---: |
| **BJ-15** | **Admin KYC Approval & Auth Hardening** | Admin logs in (with `HttpOnly` cookie, no URL token leakage) and approves/rejects worker KYC. | `admin-web` stores token in `localStorage` and leaks it in SSE `?token=` (`client.js:199`); `client.js:100-107` notes `/admin/profs/:id/kyc` route mismatch/404 in `App.jsx:293-305` (stubbed). | `SEC-002`, `FRONTEND_MOBILE_AUDIT` #6, #7 | **P0** |
| **BJ-16** | **Admin Dispute Resolution (`PARTIAL_SPLIT` & > ₹5,000)** | Admin enters ₹ amounts, confirms action in modal, and refunds > ₹5,000 require a second supervisor's approval. | `App.jsx:817-875` has **zero confirmation dialogs** and requires **paise** inputs (100x typo risk). Backend (`support_service.go:90-181`) allows a single user to refund > ₹5,000 without dual approval (`SEC-003`). | `UX-004`, `SEC-003` | **P0** |
| **BJ-17** | **Support Portal Login & Dispute Queue** | Support agent logs in with role verification, views open dispute queue, and links users to Help Center. | `support-portal/src/App.jsx` sends `{ code }` (vs `admin-web` `{ otp }`), leaks dev OTP in DOM (`L131-133`), has no role guard, and requires manual UUID paste (`lookupId`) with no queue or Help Center link. | `FRONTEND_MOBILE_AUDIT` #5, #8, `UX-008` | **P1** |
