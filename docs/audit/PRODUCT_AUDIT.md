# NENAV Phase 1 — Product Management Audit (`PRODUCT_AUDIT.md`)

**Audit Phase:** Phase 1.2 — Product Management Audit  
**Audit Date:** 2026-12-01  
**Auditor Role:** Product Manager (NENAV)  
**Scope:** PRD completeness, product objectives, MVP boundaries, user stories, acceptance criteria, feature dependencies, user journeys, business rules, product consistency, missing/conflicting requirements, scope creep, and launch criteria.  
**Sources Inspected:**
- `repositories/NENAV-PRODUCT-MANAGEMENT/product/PRD.md` (v3.0.0)
- `repositories/NENAV-PRODUCT-MANAGEMENT/product/RULES.md` (v1.0.0)
- `repositories/NENAV-PRODUCT-MANAGEMENT/product/DECISIONS.md` (ADR-001–ADR-012)
- `repositories/NENAV-PRODUCT-MANAGEMENT/product/DESIGN.md` (v1.0.0)
- `repositories/NENAV-PRODUCT-MANAGEMENT/product/WIREFRAMES.md` (v1.0.0)
- `repositories/NENAV-PRODUCT-MANAGEMENT/product/roadmap/PHASE_1_PRODUCTION_READINESS_BACKLOG.md` (v1.1.0)
- `decisions/ADR/0005-phase1-mvp-scope-and-separate-clients.md` & `0006-hyderabad-phase1-ops-finance-policies.md`
- `contracts/openapi/nenav-api.v1.yaml` (v1.0.0)
- Client implementations across `NENAV-USER` (mobile worktree & web), `NENAV-PROF`, `NENAV-ADMIN`, and `NENAV-SUPPORT`.

---

## 1. Executive Verdict

**Launch Readiness:** **NO-GO (Blocked on P0/P1 Product, Contract, and Client Gaps)**

NENAV has a strong strategic foundation: Phase 1 (Hyderabad D2C homeowner-to-worker MVP) is cleanly separated from Phase 2 (B2B workforce) in `PRD.md` and `decisions/ADR/0005-phase1-mvp-scope-and-separate-clients.md`, and unit economics / ops policies are locked in `decisions/ADR/0006-hyderabad-phase1-ops-finance-policies.md`. However, **product documentation, API contracts, and client implementations have drifted apart** in ways that create immediate commercial, legal (DPDP Act 2023), and operational launch risks.

| Priority | Count | Summary of Findings |
| :--- | :---: | :--- |
| **P0 (Launch Blocker)** | 4 | OpenAPI contract severely out of sync with backend/clients; DPDP consent pre-checked in customer mobile; `NENAV-PROF` still mock-backed (`mock_data_store.dart`) & `NENAV-USER` web 100% disconnected from API; mobile dispute & SOS flows non-functional (mock/snackbar only). |
| **P1 (Core Experience / Integrity)** | 5 | Multilingual promise (Telugu/Hindi/Hinglish) unimplemented in both mobile apps; conflicting 5-atom color tokens & partner gold palette across specs; dispute category taxonomy mismatch across 4 surfaces; ADR numbering collision; stale `RULES.md` invariants (monorepo paths, Riverpod ban). |
| **P2 (Operational / Governance)** | 3 | Backlog status drift (`ADMIN-103`, `USER-301` stale vs actual code); `WIREFRAMES.md` 294-screen scope vs MVP reality; WorkPass Phase 1 vs Phase 2 boundary ambiguity. |
| **P3 (Polish / Hygiene)** | 2 | `PRD.md` wording ("bilingual" for 4 languages) and stale `nenav 1st copy/` / `NENAV/` absolute links in `WIREFRAMES.md`; `Auth` OTP length inconsistency (4 vs 6 digits in OpenAPI example). |
| **P4 (Informational)** | 1 | `professional-web` dormancy cleanly documented (`PROF-104`). |

---

## 2. Priority Findings Register (P0–P4)

### P0 — Commercial, Legal & Contract Blockers

#### [PROD-001] Authoritative OpenAPI Contract (`nenav-api.v1.yaml`) Severely Out of Sync with Phase 1 Scope [P0]
- **Evidence:**
  - `contracts/openapi/nenav-api.v1.yaml` (326 lines) defines **only 5 paths**: `/auth/register`, `/auth/login`, `/services/nearby`, `/bookings`, `/bookings/{id}/status`.
  - `PHASE_1_PRODUCTION_READINESS_BACKLOG.md` (§3.5 `BACK-101`, §3.3 `ADMIN-101`–`103`, §3.1 `USER-301`–`302`) and `NENAV-ADMIN/apps/admin-web/src/api/client.js` / `NENAV-SUPPORT/apps/support-portal/src/App.jsx` rely on **undocumented routes**: `/auth/otp/send`, `/auth/otp/verify`, `/auth/account/delete`, `/privacy/dsr/erasure`, `/admin/metrics`, `/admin/profs/{id}/kyc`, `/ops/bookings/{id}/force-assign`, `/disputes`, `/disputes/{id}`, `/disputes/{id}/resolve`, `/realtime/stream`, `/bookings/quote`, `/payments/cash-confirm`, `/payments/{intent_id}/status`.
  - `nenav-api.v1.yaml` `Booking.status` enum (line 283) only lists `[REQUESTED, CONFIRMED, IN_PROGRESS, COMPLETED, CANCELLED]`, omitting `ACCEPTED`, `ARRIVED`, and `DISPUTED` required by `decisions/ADR/0006` and `NENAV-PROF/lib/core/domain/enums/booking_status.dart`.
- **Impact:** Independent client teams (`NENAV-USER`, `NENAV-PROF`, `NENAV-ADMIN`, `NENAV-SUPPORT`) cannot validate payloads against a single source of truth; contract-first governance in `ADR-012` is broken.

#### [PROD-002] Pre-Checked DPDP / Terms Consent Checkbox in Customer Mobile [P0]
- **Evidence:** `.worktrees/NENAV-USER-rebuild/apps/mobile/customer-app/lib/features/auth/presentation/screens/phone_auth_screen.dart` line 33 initializes `bool _agreeToTerms = true;`.
- **Impact:** Under India's Digital Personal Data Protection (DPDP) Act 2023 (§6), consent must be free, specific, informed, unconditional, and unambiguous via a clear affirmative action. A pre-ticked consent checkbox is a statutory compliance violation and a Play Store / App Store legal risk.
- **Note:** Same screen (line 107–108) also simulates OTP dispatch with `Future.delayed(const Duration(milliseconds: 600))` instead of invoking the backend OTP send endpoint.

#### [PROD-003] End-to-End Mobile Dispute & Emergency SOS Flows Are Non-Functional Stubs [P0]
- **Evidence:**
  - `NENAV-USER` Mobile: `dispute_modal.dart` lines 171–173 (mock photo toggle) and lines 242–248 (`Navigator.of(context).pop(); widget.onDisputeSubmitted();`) never call `POST /api/v1/disputes`.
  - `NENAV-USER` Mobile: `home_screen.dart` lines 1276–1302 and `active_job_screen.dart` lines 479–507 display a local `SnackBar` for Emergency SOS without calling any backend SOS/incident API.
  - `NENAV-PROF` Mobile: `job_dispute_screen.dart` lines 115 (`onPressed: () {}` on Attach Photos) and 132–140 (`Navigator.pop` + `SnackBar`) never call `POST /api/v1/disputes`.
  - `NENAV-USER` Web: `DisputeModal.jsx` line 24 (`setDisputeFiled(true)`) is local state only; `apiClient.js` is not imported anywhere in `customer-web/src/`.
- **Impact:** Violates `PRD.md` §4 (`SUPP-102` 8 acceptance criteria) and `PHASE_1_SUPPORT_AND_DISPUTE_PLAYBOOK.md` (<15 min SOS outreach, <24 hr arbitration). Users believe escrow is frozen ("Escrow Freeze Guarantee") when no dispute was recorded on the server.

#### [PROD-004] Client-to-Backend Wiring Incomplete on Two Primary Surfaces (`NENAV-PROF` Mobile & `NENAV-USER` Web) [P0]
- **Evidence:**
  - `NENAV-PROF` Mobile: `mock_data_store.dart` is still imported in **16 files** including `auth_repository.dart`, `job_repository.dart`, `arrival_checkin_screen.dart` (hardcoded OTP `'1234'` at line 56), `prof_active_job_screen.dart`, and `payout_screen.dart`.
  - `NENAV-USER` Web: `repositories/NENAV-USER/apps/web/customer-web/src/api/apiClient.js` has **0 imports** across the entire `src/` tree; all views run on static `src/data/*.js` mocks.
- **Impact:** Workers cannot receive real bookings from customers or verify real 4-digit check-in OTPs; web customers cannot create real bookings.

---

### P1 — Product Consistency, Business Rules & Core Experience

#### [PROD-005] Multilingual Localization Promised in PRD Is Unimplemented on Mobile [P1]
- **Evidence:**
  - `PRD.md` §1 (line 19) commits to `English, Telugu, Hindi, Hinglish`.
  - `NENAV-USER` Mobile `account_screen.dart` line 970 renders a 4-language picker, but `grep` for `AppLocalizations` / `l10n` across both `NENAV-USER` mobile and `NENAV-PROF` mobile returns **0 localization string tables** (only `intl` date formatting in `schedule_location_step_view.dart`).
  - Only `NENAV-USER` Web has `src/context/i18n.js`.
- **Impact:** Critical usability blocker for Hyderabad blue-collar workers (`NENAV-PROF`) who primarily read Telugu or Hindi, directly threatening worker onboarding and OTP check-in accuracy.

#### [PROD-006] Conflicting Design System & Palette Rules Across Product Docs and Code [P1]
- **Evidence:**
  - **5-Atom Hex Mismatch:** `PRD.md` (line 160) and `RULES.md` (lines 145–149) define the 5-atom grayscale palette as `#131313, #202020, #2B2B2B, #4D4D4D, #F3F3F3`. Meanwhile, `DESIGN.md` (lines 57–61), `WIREFRAMES.md` (lines 26–30), `NENAV-USER` `nenav_colors.dart`, and `NENAV-PROF` `nenav_colors.dart` use `#131313, #3C3C3C, #646464, #B5B5B5, #F3F3F3`.
  - **Chromatic Prohibition vs Reality:** `RULES.md` (line 150, 210) and `DESIGN.md` (line 53) strictly forbid chromatic colors (`no blue, green, red, yellow, orange, purple, cyan, neon, gold`). Yet `NENAV-USER` `nenav_colors.dart` defines `success/warning/error/gold` (62 chromatic references in `lib/`), and `NENAV-PROF` `nenav_colors.dart` (lines 44–48) defines a **Partner Gold palette** (`#FFC300`, `#0B0B0B`, `#F5F5F5`, `#2C2C2C`) with 601 chromatic references in `lib/` — completely undocumented in `PRD.md` or `DESIGN.md`.
- **Impact:** Engineering and QA cannot enforce automated UI compliance when `PRD.md`, `RULES.md`, `DESIGN.md`, and `NENAV-PROF` contradict each other.

#### [PROD-007] Fragmented Dispute Category Taxonomy Across All 4 Surfaces [P1]
- **Evidence:**
  - `NENAV-SUPPORT/apps/support-portal/src/App.jsx` (lines 7–36) defines **7** enum keys (`late_arrival`, `no_show`, `conduct`, `damage`, `incomplete`, `skill_mismatch`, `payment_dispute`), while `PHASE_1_PRODUCTION_READINESS_BACKLOG.md` (line 151) claims "all 5 standard categories".
  - `NENAV-USER` Mobile `dispute_modal.dart` (lines 44–50) defines **5** free-text labels (`Incomplete Work`, `Worker No-Show`, `Billing Discrepancy`, `Property Damage Concern`, `Safety / Unprofessional Behavior`).
  - `NENAV-USER` Web `DisputeModal.jsx` (lines 16–22) defines **5** different free-text strings.
  - `NENAV-PROF` Mobile `job_dispute_screen.dart` (lines 23–29) defines **5** worker-specific strings (`Customer refused to pay`, etc.).
- **Impact:** Breaks structured SLA routing (`PHASE_1_SUPPORT_AND_DISPUTE_PLAYBOOK.md`) and analytics aggregation in `NENAV-ADMIN`.

#### [PROD-008] ADR Numbering & Source-of-Truth Collision [P1]
- **Evidence:**
  - Root `decisions/ADR/` contains `0001` through `0006` (where `0006` is *Hyderabad Phase 1 Operations & Finance Policies*).
  - `repositories/NENAV-PRODUCT-MANAGEMENT/product/DECISIONS.md` contains `ADR-001` through `ADR-012` (where `ADR-006` is *Cloudflare as Network Edge*, `ADR-011` is *Phased Marketplace Scope*, `ADR-012` is *Independent Client Repos*).
- **Impact:** References like "ADR-006" are ambiguous across engineering and product docs without a full path.

#### [PROD-009] `RULES.md` Outdated on Repository Topology, State Management, and Idempotency Header [P1]
- **Evidence:**
  - `RULES.md` (lines 20–24) enforces monorepo paths (`apps/user-mobile/`, `apps/prof-mobile/`, `apps/user-web/`), contradicting `PRD.md` §3 and `DECISIONS.md` `ADR-012` (independent repos `NENAV-USER`, `NENAV-PROF`, `NENAV-ADMIN`, `NENAV-SUPPORT`).
  - `RULES.md` (line 165) bans `Riverpod` ("No complex global state libraries (e.g., MobX, Redux, Riverpod)"), contradicting `PHASE_1_PRODUCTION_READINESS_BACKLOG.md` (`PROF-103`: "Connect Riverpod state providers") and `NENAV-PROF/pubspec.yaml` (`flutter_riverpod: ^2.4.9`).
  - `RULES.md` (line 99) mandates `X-Idempotency-Key`, whereas `NENAV-PROF/lib/core/network/api_client.dart` (line 40) injects `Idempotency-Key`.

---

### P2 — Operational Readiness, Scope & Backlog Governance

#### [PROD-010] Backlog Status Drift Against Actual Codebase [P2]
- **Evidence:**
  - `PHASE_1_PRODUCTION_READINESS_BACKLOG.md` (`ADMIN-103`, lines 39 & 138) states `Complete (Partial-Split UI Pending)`, whereas `NENAV-ADMIN/apps/admin-web/src/App.jsx` (lines 832–875) already implements `PARTIAL_SPLIT` inputs (`customerRefundPaise`, `workerReleasePaise`) and `handleResolveDispute(..., 'PARTIAL_SPLIT')`.
  - `BACK-101` (line 187) notes ADR-0006 worker `ledger_balance` (`-₹500` COD cap) and `₹149`/`₹249` cancellation fees remain unimplemented, yet `ADMIN-103` / `USER-301` do not track the corresponding client UI disclosures (cancellation fee breakdown before confirming cancel; worker COD cap warning).

#### [PROD-011] Scope Creep & MVP Boundary Ambiguity (`WIREFRAMES.md` & `WorkPass`) [P2]
- **Evidence:**
  - `WIREFRAMES.md` (2026-09-08) specifies **294 screens** including B2B/recurring features (`WorkPass Recurring Workforce Subscription Manager`, `RecurringBookingModal.jsx`, `workpass_screen.dart`) and `13-day / multi-week` flows.
  - `PRD.md` §2 explicitly restricts Phase 1 to D2C individual residential/commercial jobs (`On-demand` & `Scheduled`), deferring multi-site managed workforce to Phase 2. However, `WorkPass` is shipped in `NENAV-USER` Mobile (`workpass_screen.dart`) and Web (`WorkPassView.jsx`), and referenced in `decisions/ADR/0006` (WorkPass waives first late cancellation per month) without appearing in `PRD.md` §4's 78 acceptance criteria.
- **Recommendation:** Explicitly classify `WorkPass` in `PRD.md` as either **Phase 1B (Post-Launch Fast Follow)** or add formal acceptance criteria for it; formally mark the non-MVP portion of the 294-screen `WIREFRAMES.md` inventory as Phase 2.

#### [PROD-012] Missing Acceptance Criteria for Worker-Facing Cancellation, No-Show & COD Cap Flows [P2]
- **Evidence:** `decisions/ADR/0006-hyderabad-phase1-ops-finance-policies.md` locks ₹149 en-route cancellation, ₹249 on-site no-show (200m GPS + 15-min wait + Ops call), T+1 payout with 48h risk hold, and `-₹500` COD ledger cap. Neither `PRD.md` §4 nor `PHASE_1_PRODUCTION_READINESS_BACKLOG.md` includes testable acceptance criteria for displaying these rules to customers/workers in-app.

---

### P3 — Documentation Hygiene & Minor Inconsistencies

#### [PROD-013] Terminology & Broken Legacy Links in Product Docs [P3]
- **Evidence:**
  - `PRD.md` line 19 calls 4 languages (`English, Telugu, Hindi, Hinglish`) "bilingual localization".
  - `WIREFRAMES.md` line 9 links to non-existent `/Volumes/NAYAK/NENAV/PRD.md`, `DESIGN.md`, `ARCHITECTURE.md`, `RULES.md`.
  - `nenav-api.v1.yaml` line 199 uses 6-digit OTP example `"123456"` for login, while `PRD.md` §5 uses 4-digit OTP for job check-in — clear in context, but login OTP length (4 vs 6) is not explicitly stated in `PRD.md`.

### P4 — Informational

#### [PROD-014] `professional-web` Dormancy Governance [P4]
- **Evidence:** `PHASE_1_PRODUCTION_READINESS_BACKLOG.md` (`PROF-104`) cleanly formalizes `NENAV-PROF/apps/web/professional-web` (`.gitkeep` only) as dormant for Phase 1.

---

## 3. Phase 1 Launch Gate Assessment

Cross-referencing `PHASE_1_PRODUCTION_READINESS_BACKLOG.md` §4 (7 Gates) against verified codebase state:

| Gate | Backlog Claim | Verified Audit Status | Blocking Gaps |
| :--- | :--- | :--- | :--- |
| **Gate 1: Zero Legacy Firebase** | Complete on branch (needs merge) | **Partial** | `feat/remove-firestore-openapi-alignment` is clean of Firebase, but unmerged to `main` (`NENAV-PROF`). |
| **Gate 2: Contract & Client Alignment** | In Progress | **Blocked (P0)** | `nenav-api.v1.yaml` missing 12+ Phase 1 routes; `NENAV-PROF` has 16 `mock_data_store.dart` imports; `NENAV-USER` Web has 0 `apiClient` callers. |
| **Gate 3: Pricing, Payments & Invariants** | In Progress | **Blocked (P0)** | `PaymentProcessingScreen` has polling logic, but live Razorpay SDK/webhook not verified; ADR-0006 COD `-₹500` cap & ₹149/₹249 cancellation fees pending. |
| **Gate 4: Real Admin Observability** | Complete (Partial-Split UI Pending) | **Near Complete** | `PARTIAL_SPLIT` UI is actually implemented in `App.jsx`, but lacks confirmation dialogs and uses paise inputs instead of ₹. |
| **Gate 5: Minimum Viable Dispute Handling** | In Progress | **Blocked (P0)** | `NENAV-SUPPORT` & `NENAV-ADMIN` wired, but **both** `NENAV-USER` (`dispute_modal.dart`) and `NENAV-PROF` (`job_dispute_screen.dart`) mobile dispute forms are un-wired mocks. |
| **Gate 6: Statutory DPDP Compliance** | In Progress | **Blocked (P0)** | `USER-302` erasure wired, `USER-303` `isNewUser` check present in `otp_verification_screen.dart`, **but** `phone_auth_screen.dart` has pre-checked `_agreeToTerms = true` (DPDP violation). |
| **Gate 7: Production Release Packaging** | Pending | **Blocked (P0)** | Android `key.properties` / iOS signing pending (`USER-305`); golden tests failing on `main` (`CURRENT_RISKS.md`). |
