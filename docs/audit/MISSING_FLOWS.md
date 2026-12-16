# NENAV — Missing Flows Register (`MISSING_FLOWS.md`)

**Date:** 2026-12-01  
**Author:** Product Manager (synthesized from Phase 1.1–1.11 Audits)  
**Scope:** End-to-end product, financial, operational, privacy, and infrastructure flows that are specified in `PRD.md`, `decisions/ADR/0006`, `THREAT_MODEL.md`, or Ops SOPs—or have schema-only tables—but have **zero or stubbed implementation** in the live codebase.

---

## 1. Executive Summary

| Domain | Missing Flows (Count) | P0 Blockers | Primary Audit Sources |
| :--- | :---: | :---: | :--- |
| **Financial, Ledger & WorkPass** | 5 | 3 | `BIZ-002`, `BIZ-003`, `BIZ-004`, `OPS-01`, `SEC-003` |
| **Dispatch, Active Job & Safety (SOS)** | 6 | 3 | `PROD-003`, `PROD-004`, `BACKEND_AUDIT`, `OPS-02`, `OPS-03` |
| **Auth, Session & Admin/Support** | 5 | 2 | `FRONTEND_MOBILE_AUDIT`, `BACKEND_AUDIT`, `SEC-001`, `SEC-002`, `UX-008` |
| **DPDP Privacy & Compliance** | 5 | 2 | `DPDP-001`–`DPDP-006`, `BIZ-011` |
| **Localization & Content** | 2 | 0 | `PROD-005`, `OPS-06` |
| **SRE, CI/CD, Observability & DR** | 6 | 5 | `INFRA-01`, `INFRA-02`, `CICD-01`, `OBS-01`, `DR-01`, `OPS-01` |

---

## 2. Financial, Ledger & WorkPass Flows

| ID | Missing Flow | Specified Authority | Current Codebase State | Audit Ref | Priority |
| :--- | :--- | :--- | :--- | :--- | :---: |
| **MF-01** | **Double-Entry Ledger & `-₹500` COD Cap Enforcement** | `000009_enterprise_ledger_and_audit.up.sql`, `ADR-0006` Decisions 1–3 | `ledger_accounts`, `ledger_entries`, `payouts`, `cancellation_fees`, and `prof_profiles.ledger_balance_paise` have **zero** Go service/repo references. `SearchPROFs` does not filter `ledger_balance_paise <= -50000`. | `BIZ-002`, `DATABASE_AUDIT` | **P0** |
| **MF-02** | **Automated T+1 (10:00 AM IST) & 48h Hold UPI Payout Batching** | `ADR-0006` Decision 2, `HYDERABAD_PILOT_OPERATIONS_AND_WORKER_ONBOARDING_SOP.md` | `RetentionWorker` is the only background job in `backend/internal/jobs/`. No payout batch worker or RazorpayX disbursement adapter exists. | `OPS-01`, `BIZ-002`, `BIZ-009` | **P0** |
| **MF-03** | **WorkPass Subscription Checkout, Mandate & Recurring Scheduler** | `000002_marketplace.up.sql` (`workpasses`), `HYDERABAD_UNIT_ECONOMICS_AND_PRICING_MODEL.md` §5 | Schema-only table; zero Go repository/service, UPI AutoPay mandate, or 1-waiver/month counter. `NENAV-USER` `workpass_screen.dart` / `WorkPassView.jsx` are UI-only. | `BIZ-003`, `PROD-011` | **P0** *(or formal Phase 1.5 descope)* |
| **MF-04** | **Dual-Supervisor ("Multi-Eye") Approval for Refunds > ₹5,000** | `security/THREAT_MODEL.md:17` | Single `support` or `admin` user can immediately execute `FULL_REFUND` or `PARTIAL_SPLIT` > 500,000 paise via `POST /api/v1/disputes/{id}/resolve`. | `SEC-003` | **P0** |
| **MF-05** | **COD Cancellation Fee Recovery & Dispute Reserve Credit** | `ADR-0006` Decision 3 | `CancelBooking()` calculates ₹149/₹249 fee and emits event, but never writes `cancellation_fees` or credits worker from Dispute Reserve for COD bookings. | `BIZ-002`, `BIZ-012` | **P1** |

---

## 3. Dispatch, Active Job & Safety (SOS) Flows

| ID | Missing Flow | Specified Authority | Current Codebase State | Audit Ref | Priority |
| :--- | :--- | :--- | :--- | :--- | :---: |
| **MF-06** | **Mobile Dispute Submission & Evidence Upload (`NENAV-USER` & `NENAV-PROF`)** | `PRD.md` §4 (`SUPP-102`), `router.go` (`POST /api/v1/disputes`) | `dispute_modal.dart` (User) and `job_dispute_screen.dart` (Prof) only toggle local mock strings and show `SnackBar`s; neither calls `POST /api/v1/disputes` or uploads photos. | `PROD-003`, `UX-001` | **P0** |
| **MF-07** | **End-to-End Emergency SOS Alerting & Out-of-Band Paging** | `PHASE_1_SUPPORT_AND_DISPUTE_PLAYBOOK.md` (<15m SOS SLA) | `NENAV-USER` (`home_screen.dart`, `active_job_screen.dart`) shows a local `SnackBar` only; `NENAV-PROF` (`navigate_to_customer_screen.dart`) has `// TODO` for Safety Sheet. Backend SSE `safety.alert_triggered` only reaches an open `admin-web` tab—no SMS/phone/PagerDuty paging. | `PROD-003`, `UX-001`, `OPS-02` | **P0** |
| **MF-08** | **SMS / WhatsApp / Push Notification Delivery** | `HYDERABAD_PILOT_OPERATIONS_AND_WORKER_ONBOARDING_SOP.md` (OTPs, T-60m/T-30m reminders, COD receipts) | `auth_handler.go` has no SMS gateway (uses `allowDevOTP`); `NENAV-SUPPORT/integrations/notifications/` and `email/` contain only `.gitkeep`. | `BACKEND_AUDIT`, `OPS-01` | **P0** |
| **MF-09** | **Live `NENAV-USER` Web Booking, Auth & Payment Flows** | `PRD.md` §3 (`NENAV-USER` Web) | `customer-web/src/api/apiClient.js` has **0 imports**; all views run on static `src/data/*.js` mocks and `alert()` stubs. | `PROD-004`, `FRONTEND_MOBILE_AUDIT` | **P0** *(or gate Web to "Download App")* |
| **MF-10** | **Customer Address Book CRUD & Reschedule Flow** | `000002_marketplace.up.sql` (`addresses`), `NENAV-USER` | `addresses` table has no CRUD in `Store`/`postgres/` (`AddressID` always `nil`). `reschedule_booking_screen.dart` uses hardcoded `'Oct ${12 + index}'` dates with no API call. | `DATABASE_AUDIT`, `FRONTEND_MOBILE_AUDIT` | **P1** |
| **MF-11** | **In-App Booking Chat, Ratings Submission & Operating-Hours Gate** | `000002_marketplace.up.sql` (`ratings`), `PHASE_1_SUPPORT_AND_DISPUTE_PLAYBOOK.md` | `_BookingChatSheet` is mock-only; `ratings` table is schema-only; no backend operating-hours gate (e.g., 07:00–22:00 IST) for Instant Dispatch when 24/7 Ops is unstaffed. | `FRONTEND_MOBILE_AUDIT`, `DATABASE_AUDIT`, `OPS-03` | **P1** |

---

## 4. Auth, Session & Admin/Support Flows

| ID | Missing Flow | Specified Authority | Current Codebase State | Audit Ref | Priority |
| :--- | :--- | :--- | :--- | :--- | :---: |
| **MF-12** | **Session Refresh, Logout & Revocation Endpoints** | `THREAT_MODEL.md:12`, `config.go` (`AccessTokenTTL`, `RefreshTokenTTL`) | Backend issues 7-day opaque tokens only; no `/auth/refresh`, `/auth/logout`, or session revocation endpoints exist. | `BACKEND_AUDIT`, `SEC-005` | **P1** |
| **MF-13** | **Service-to-Service Auth on Python Algorithms API** | `THREAT_MODEL.md`, `SEC-001` | `services/algorithms/app/main.py` has zero auth on `/internal/v1/matching/rank` and `/internal/v1/pricing/estimate`, and `/docs` is publicly exposed. | `SEC-001`, `BACKEND_AUDIT` | **P0** |
| **MF-14** | **HTTP Idempotency Key Middleware** | `RULES.md:99`, `errs/errors.go` (`CodeIdempotencyHit`) | CORS whitelists `X-Idempotency-Key`, but no middleware or handler enforces deduplication on `POST /bookings` or mutating endpoints. | `BACKEND_AUDIT` | **P1** |
| **MF-15** | **Distributed Redis Rate Limiting & SSE Fanout** | `THREAT_MODEL.md:16`, `REL-02` | `RateLimiter`, `events.Bus`, and `RealtimeHandler` are process-local maps/channels; multi-replica deployment breaks rate limits and drops SSE events. | `SEC-004`, `REL-02` | **P1** |
| **MF-16** | **Support Portal Ticket Queue & "My Disputes" List** | `PHASE_1_SUPPORT_AND_DISPUTE_PLAYBOOK.md`, `UX-008` | `support-portal` only supports creating a dispute or looking up a single UUID; no queue, no SLA timer view, no link to `help-center`. | `UX-008`, `FRONTEND_MOBILE_AUDIT` | **P2** |

---

## 5. DPDP Privacy & Compliance Flows

| ID | Missing Flow | Specified Authority | Current Codebase State | Audit Ref | Priority |
| :--- | :--- | :--- | :--- | :--- | :---: |
| **MF-17** | **Live Mobile Consent & Data Export Wiring (`NENAV-USER`)** | DPDP Act 2023 §§6, 11 | `privacy_settings_screen.dart` and `download_data_screen.dart` only update local widget state; never call `/api/v1/privacy/consents` or `/dsr/export`. | `DPDP-002` | **P0** |
| **MF-18** | **Complete PII Scrubbing Across KYC, Nominees, Sessions & Bookings** | DPDP Act 2023 §12 | `AnonymizeUserPII` (`privacy_repo.go`) skips `prof_profiles` KYC/GPS, `nominees`, `users.metadata`, `sessions.ip_address`/`device_info`, `otp_requests`, and `bookings.job_description`. | `DPDP-001`, `DATABASE_AUDIT` | **P0** |
| **MF-19** | **DB-Backed Consent Enforcement & `privacy_access_logs` Auditing** | DPDP Act 2023 §§4, 6; `000003_dpdp_privacy.up.sql` | `DPDPMiddleware` trusts raw HTTP headers without DB lookup and is unused by handlers; `privacy_access_logs` has zero `INSERT`s. | `SEC-006`, `DPDP-005` | **P1** |
| **MF-20** | **Full Record Payload in Section 11 Data Export** | DPDP Act 2023 §11 | `UserDataExport` returns counts only and hardcodes `PaymentsCount: 0`. | `DPDP-004` | **P1** |
| **MF-21** | **Published DPDP Notice, DPO Contact, ToS & Worker Agreement** | DPDP Act 2023 §§5, 8; `BIZ-011` | `legal/compliance/` contains only `.gitkeep`; no versioned Privacy Notice URL or named DPO contact. | `BIZ-011`, `DPDP-006` | **P2** |

---

## 6. Localization & Content Flows

| ID | Missing Flow | Specified Authority | Current Codebase State | Audit Ref | Priority |
| :--- | :--- | :--- | :--- | :--- | :---: |
| **MF-22** | **Telugu, Hindi & Hinglish Mobile Localization (`AppLocalizations`)** | `PRD.md` §1 (`English, Telugu, Hindi, Hinglish`) | `NENAV-USER` & `NENAV-PROF` mobile apps have **0** `l10n` string tables; `account_screen.dart` language picker is cosmetic only. | `PROD-005`, `UX-005` | **P1** |
| **MF-23** | **Telugu & Hindi Help Center Articles** | `PHASE_1_SUPPORT_AND_DISPUTE_PLAYBOOK.md` | All 12 articles in `NENAV-SUPPORT/apps/help-center/articles/` are English-only. | `OPS-06` | **P4** |

---

## 7. SRE, CI/CD, Observability & DR Flows

| ID | Missing Flow | Specified Authority | Current Codebase State | Audit Ref | Priority |
| :--- | :--- | :--- | :--- | :--- | :---: |
| **MF-24** | **Staging & Production IaC Provisioning** | `SRE_OPERATIONS_AUDIT.md` | `infrastructure/staging/` and `infrastructure/production/` are empty. | `INFRA-01` | **P0** |
| **MF-25** | **Deployment, Rollback & On-Call Runbooks** | `SRE_OPERATIONS_AUDIT.md` | `docs/deployment/`, `docs/development/`, `docs/onboarding/` are empty. | `INFRA-02` | **P0** |
| **MF-26** | **Automated CI Build, Test & Security Gates** | `SEC-007`, `CICD-01` | `.github/workflows/ecosystem-ci.yml` only runs `validate-ecosystem.sh` and OpenAPI YAML syntax check. | `CICD-01`, `SEC-007` | **P0** |
| **MF-27** | **External Metrics, Alerting & Log Aggregation** | `OBS-01`, `OBS-02` | Go `/metrics` exists, but no Prometheus, Alertmanager, Grafana, or log shipping is deployed. | `OBS-01` | **P0** |
| **MF-28** | **Database Backup, PITR & Restore Automation** | `DR-01` | Zero backup scripts, WAL archiving, or restore drills; RTO/RPO undefined in infra. | `DR-01` | **P0** |
| **MF-29** | **Containerized Python Algorithms Service in Compose** | `INFRA-04` | `services/algorithms/` has no `Dockerfile` and is absent from `docker-compose.yml` / `compose.yaml`. | `INFRA-04` | **P1** |
