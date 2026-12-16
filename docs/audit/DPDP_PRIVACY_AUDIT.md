# NENAV — Phase 1.11 Privacy & DPDP Act 2023 Audit

**Audit Date:** 2026-12-01  
**Auditor:** QA & Security Lead (NENAV)  
**Scope:** Digital Personal Data Protection (DPDP) Act, 2023 & DPDP Rules readiness across `backend/internal/domain/privacy/`, `backend/internal/service/privacy_service.go`, `backend/internal/repository/postgres/privacy_repo.go`, `backend/internal/transport/http/handler/privacy_handler.go`, `backend/internal/jobs/retention_worker.go`, `backend/migrations/000003`–`000004`, and `repositories/NENAV-USER/` DSR/consent flows.

> **Legal Compliance Disclaimer:** This audit evaluates **technical and architectural controls** in the codebase against DPDP Act 2023 statutory obligations. It does **not** constitute legal advice or certify statutory compliance; formal legal sign-off requires verification of the notified DPDP Rules commencement schedule, published Privacy Notice, DPO appointment & contact publication, and vendor Data Processing Agreements (DPAs).

---

## 1. Executive Summary & Overall Verdict

**Verdict:** **NO-GO for DPDP Compliance** (Strong backend schema/service foundation, but **critical end-to-end gaps** in PII erasure completeness, un-wired mobile DSR/consent UIs, misleading 30-day grace-period copy vs. immediate erasure, and un-enforced consent checks).

NENAV has built an impressive backend DPDP domain model (`consents` immutable ledger, `data_subject_requests` with 72h erasure SLA, `grievances`, `nominees` for Section 14, `data_breaches` for Section 8(6), `RetentionWorker`, and `FuzzGPSCoordinates` / `MaskPhoneNumber`). However, several **P0/P1 implementation gaps** prevent claiming compliance today.

---

## 2. Personal Data Inventory (Observed in Schema & Code)

| Table / Store | PII / Sensitive Fields | Classification (`DATA_CLASSIFICATION.md`) | Scrubbed on Erasure (`privacy_repo.go`)? |
| :--- | :--- | :--- | :--- |
| `users` | `phone`, `phone_country_code`, `email`, `display_name`, `metadata` | Tier 2 (PII) | **Partial** (`phone`, `email`, `display_name` scrubbed; `metadata` untouched) |
| `sessions` | `token_hash`, `device_info`, `ip_address` | Tier 2 (PII) | **Partial** (`revoked_at = NOW()` only; `ip_address` & `device_info` retained) |
| `addresses` | `address_line1`, `address_line2`, `landmark`, `pincode`, `latitude`, `longitude`, `location` | Tier 2 (PII) | **Yes** (`DELETE FROM addresses WHERE user_id = $1`) |
| `prof_profiles` | `kyc_document_type`, `kyc_document_number`, `current_latitude`, `current_longitude`, `location` | Tier 2 (Sensitive KYC / GPS) | **NO** (Not touched in `privacy_repo.go:294-332`) |
| `bookings` | `job_description`, `checkin_otp`, `cancellation_reason` | Tier 2 / Tier 3 | **NO** |
| `disputes` | `description`, `evidence_urls` | Tier 2 / Tier 3 | **NO** |
| `consents` | `ip_address`, `user_agent`, `metadata` | Tier 2 (PII) | **NO** (Audit ledger retained, but IP/UA not pseudonymized) |
| `grievances` | `subject`, `description` | Tier 2 (PII) | **NO** |
| `nominees` | `nominee_name`, `relationship`, `phone`, `email` | Tier 2 (PII) | **NO** |

---

## 3. Detailed DPDP Privacy Findings

### DPDP-001 — `AnonymizeUserPII` Leaves Sensitive KYC, Nominee, Booking, and IP PII Unscrubbed in PostgreSQL
- **Priority / Severity:** **P0 (Blocker)**
- **Affected Functionality:** Right to Erasure (DPDP Act Section 12) — `backend/internal/repository/postgres/privacy_repo.go:294-332`.
- **Evidence:**
  - `privacy_repo.go:301-331` only updates `users` (`phone`, `email`, `display_name`, `status`), revokes `sessions`, and deletes `addresses`.
  - It does **not** scrub `prof_profiles` (`kyc_document_type`, `kyc_document_number`, `current_latitude`, `current_longitude`), `nominees` (`nominee_name`, `phone`, `email`), `users.metadata`, `sessions.ip_address`/`device_info`, or `bookings.job_description` (and in `MemoryStore` at `store.go:971-976`, `m.profs[userID]` is keyed by `userID` even though `prof_profiles` has its own `id` vs `user_id`).
- **Reproduction Steps:**
  1. Create a Professional user with `kyc_document_number` and a Section 14 `nominee`.
  2. Call `POST /api/v1/privacy/dsr/erasure` or `POST /api/v1/auth/account/delete`.
  3. Query `prof_profiles` and `nominees` in PostgreSQL — raw KYC IDs and nominee phone/email remain intact.
- **Recommended Fix:**
  - Extend `AnonymizeUserPII` transaction in `privacy_repo.go` to scrub `prof_profiles` (null/redact `kyc_document_number`, `kyc_document_type`, coordinates, set `is_available = false`), delete/revoke `nominees`, null `users.metadata`, and scrub `sessions.ip_address` / `device_info` while preserving non-PII financial/GST ledger hashes.

---

### DPDP-002 — Customer App Privacy Settings & Data Export Screens Are Mocked Locally (Never Call Backend APIs)
- **Priority / Severity:** **P0 (Blocker)**
- **Affected Functionality:** `NENAV-USER` Consent Management & Right to Access/Portability (DPDP Sections 6 & 11).
- **Evidence:**
  - `repositories/NENAV-USER/apps/mobile/customer-app/lib/features/account_settings/presentation/screens/privacy_settings_screen.dart:24-27,80-113`: Switches (`_serviceMatching`, `_locationTelemetry`, `_personalizedRecommendations`, `_productAnalytics`) only update local widget `setState`; no API call is made to `POST /api/v1/privacy/consents`.
  - `repositories/NENAV-USER/apps/mobile/customer-app/lib/features/account_settings/presentation/screens/download_data_screen.dart:25-29`: `_handleRequest()` only sets `_isRequested = true` locally; no API call is made to `POST /api/v1/privacy/dsr/export`.
- **Reproduction Steps:**
  1. Open Privacy Settings or Download My Data in `customer-app`.
  2. Toggle consent switches or tap request export.
  3. Inspect backend `consents` and `data_subject_requests` tables — zero records are created.
- **Recommended Fix:**
  - Wire `PrivacySettingsScreen` to `GET/POST /api/v1/privacy/consents` and `DownloadDataScreen` to `POST /api/v1/privacy/dsr/export` with real JSON file download/share.

---

### DPDP-003 — UI vs. Backend Erasure Contract Mismatch (30-Day Grace Period Promised vs. Immediate Irreversible Scrubbing)
- **Priority / Severity:** **P1 (High)**
- **Affected Functionality:** Account Deletion / DSR Erasure (`NENAV-USER` vs `PrivacyService.RequestErasure`).
- **Evidence:**
  - `repositories/NENAV-USER/apps/mobile/customer-app/lib/features/account/presentation/screens/account_screen.dart:1213` (and `.worktrees/NENAV-USER-rebuild/.../account_screen.dart:1213`) tells the user: *"Your account will enter a 30-day grace period before permanent erasure. If you log in within 30 days, deletion is cancelled automatically."*
  - `backend/internal/service/privacy_service.go:193` and `auth_handler.go:114` immediately execute `AnonymizeUserPII(ctx, userID)` and deactivate the account permanently; `store.go:953` deletes the phone lookup, making re-login recovery impossible.
  - Additionally, `nenav_repository.dart:215-218` sends `{'reason': reason, 'request_type': 'erasure'}` and `allowMockFallbacks` returns `true` on failure (`line 221`), risking silent erasure failure in dev/demo.
- **Recommended Fix:**
  - Align UI copy and backend behavior: either implement a true `pending` DSR grace-period state (cancelled on login, finalized by `RetentionWorker` after 30 days or 72h) or update the UI copy to state immediate permanent anonymization.

---

### DPDP-004 — `UserDataExport` (Section 11) Returns Only Record Counts & Hardcodes `PaymentsCount: 0`
- **Priority / Severity:** **P1 (High)**
- **Affected Functionality:** Right to Access & Data Portability (`POST /api/v1/privacy/dsr/export`).
- **Evidence:**
  - `backend/internal/domain/privacy/privacy.go:130-139`: `UserDataExport` includes `BookingsCount`, `PaymentsCount`, `DisputesCount` instead of actual booking, address, payment, and dispute records.
  - `backend/internal/service/privacy_service.go:132`: `PaymentsCount: 0, // Extracted from completed bookings` is hardcoded to `0`.
- **Recommended Fix:**
  - Populate actual user-scoped bookings, saved addresses, payment summaries, and disputes in `UserDataExport` and compute `PaymentsCount` from the payments repository.

---

### DPDP-005 — Consent Enforcement & `privacy_access_logs` Auditing Are Not Wired in Request Handlers
- **Priority / Severity:** **P1 (High)**
- **Affected Functionality:** Purpose limitation (Section 4/6) & sensitive PII access logging (`privacy_access_logs`).
- **Evidence:**
  - `middleware.GetDPDPConsents` (`backend/internal/transport/middleware/dpdp.go:45`) is never invoked by any handler/service outside tests.
  - `privacy_access_logs` table (`000003_dpdp_privacy.up.sql:79-88`) has no `INSERT` calls anywhere in `backend/internal/repository/postgres/` or any admin/support handler when staff view customer/prof PII.
- **Recommended Fix:**
  - Enforce DB-backed `GetActiveConsents` checks for optional purposes (`analytics`, `marketing`, `precise_location`, `ai_processing`).
  - Write `privacy_access_logs` entries whenever `admin` or `support` endpoints access customer/prof PII or KYC records.

---

### DPDP-006 — Bundled Consent at Phone Auth & Missing Notice/DPO Metadata Verification
- **Priority / Severity:** **P2 (Medium)**
- **Affected Functionality:** `phone_auth_screen.dart` & statutory DPDP notice / DPO publication.
- **Evidence:**
  - `repositories/NENAV-USER/apps/mobile/customer-app/lib/features/auth/presentation/screens/phone_auth_screen.dart:363,380` bundles acceptance of Terms of Service and Privacy Policy into a single mandatory checkbox (`_agreeToTerms`) to enable the login `Continue` button, without recording granular consent per purpose or `notice_version` in `/api/v1/privacy/consents`.
  - `PrivacyService.FileGrievance` (`privacy_service.go:236`) defaults `DPOName` to `"NENAV Data Protection Officer"` without a published individual DPO name, email, or business address, and no statutory retention schedule for `bookings`/`payments`/`grievances` beyond OTPs and sessions is implemented in `RetentionWorker` (`retention_worker.go:40-92`).
  - **DPDP Act & Rules Commencement Status:** Under the DPDP Act, 2023 (enacted August 2023) and subsequent DPDP Rules notifications, operational obligations (notice, consent manager, 72h breach intimation to DPBI & data principals, erasure, DPO contact publication, and Children's data/Verifiable Parental Consent if applicable) take effect per phased government commencement dates. Because NENAV lacks a published Privacy Notice URL/versioning, DPO contact details, age-gating/parental consent checks, and end-to-end mobile DSR wiring, **legal compliance cannot be claimed**.
- **Recommended Fix:**
  - Decouple mandatory `service_delivery` processing notice from optional `analytics`/`marketing` consents at onboarding, publish DPO contact details + versioned Privacy Notice, and add age-verification / parental-consent guardrails if minors can use the app.
