# NENAV Phase 1 — UX Architecture Audit (`UX_AUDIT.md`)

**Audit Phase:** Phase 1.3 — UX Architecture Audit  
**Audit Date:** 2026-12-01  
**Auditor Role:** Product Manager / UX Architect (NENAV)  
**Scope:** Screens, modals, forms, navigation, inputs, tabs, filters, empty/loading/error/confirmation/permission states, discoverability, IA, accessibility, error prevention/recovery, and touch targets across all 4 client surfaces.  
**Sources Inspected:**
- `NENAV-USER` Mobile: `.worktrees/NENAV-USER-rebuild/apps/mobile/customer-app/lib/`
- `NENAV-USER` Web: `repositories/NENAV-USER/apps/web/customer-web/src/`
- `NENAV-PROF` Mobile: `repositories/NENAV-PROF/apps/mobile/professional-app/lib/`
- `NENAV-ADMIN` Web: `repositories/NENAV-ADMIN/apps/admin-web/src/`
- `NENAV-SUPPORT` Web: `repositories/NENAV-SUPPORT/apps/support-portal/src/`
- Design Authority: `repositories/NENAV-PRODUCT-MANAGEMENT/product/DESIGN.md` & `WIREFRAMES.md`

---

## 1. Executive Summary & Surface Matrix

| Client Surface | Architecture & Navigation | States (Empty/Load/Err) | Accessibility (`Semantics`/ARIA) | Design System Compliance | Critical UX Blockers |
| :--- | :--- | :--- | :--- | :--- | :--- |
| **1A. `NENAV-USER` Mobile (Flutter)** | `GoRouter` (20+ routes) + 5-tab `MainShellScreen` | Good shared `NenavEmptyState` / `NenavErrorState`; OTP has 6 explicit states | **Poor:** Only **3** `Semantics(` calls across `lib/`; `GestureDetector` used without semantic roles | **Violated:** **62** chromatic color refs (`#C7A15A`, `Colors.red/green`); dark muted `#646464` fails WCAG AA on `#131313` | Pre-checked DPDP consent (`phone_auth_screen.dart`); mock dispute & SOS; cosmetic-only language switcher; `rootNavigatorKey` unused |
| **1B. `NENAV-USER` Web (React)** | `AppShell` + `BottomNav` + modal stack | Static mock data only (`data/*.js`); no real async loading/error states | **Minimal:** `BottomNav` has `aria-label` & `aria-current`, but modals lack `role="dialog"` / `aria-modal` / close `aria-label` | Follows Navy/Saffron tokens (`tokens.css`) | `apiClient.js` has **0** imports; `32x32px` icon buttons below 44px touch target; `DisputeModal.jsx` is local-only |
| **2. `NENAV-PROF` Mobile (Flutter)** | `GoRouter` (128 routes!) + `ProfShellScreen` | Good shared states (`nenav_empty_state.dart`, `nenav_error_state.dart`) | **Moderate:** **76** `Semantics(` calls; fixed dark muted `#808080` (4.5:1 WCAG AA) | **Diverged:** Uses undocumented **Partner Gold** (`#FFC300`) 4-color palette (**601** chromatic refs) | 16 files still use `mock_data_store.dart`; hardcoded `'1234'` check-in OTP; dead `onTap: () {}` in `SupportScreen` & `JobDisputeScreen`; no Telugu/Hindi l10n |
| **3. `NENAV-ADMIN` Web (React)** | Single-page tabbed console (`overview`, etc.) + Auth modal | Live REST + SSE status pill (`live`/`connecting`/`offline`); error banner | **Partial:** `PARTIAL_SPLIT` inputs have `aria-label`; lacks modal focus trap | Dark ops theme (`App.css`) | **Zero confirmation dialogs** before irreversible `Resolve & Refund`, `Partial Split`, `Force Assign`, or `KYC` actions; `PARTIAL_SPLIT` inputs in **paise** instead of `₹` |
| **4. `NENAV-SUPPORT` Web (React)** | 2-tab portal (`intake`, `lookup`) + inline OTP auth | Explicit loading, error, and created-dispute states | **Basic:** Standard form labels; minimal ARIA landmarks | Dark ops theme (`index.css`) | No list of user's own disputes (requires manual UUID paste in `lookupId`); 7 categories vs 5 in mobile; no direct link to `help-center` |

---

## 2. Cross-Surface UX Findings (P0–P4)

### P0 — Critical UX, Safety & Trust Blockers

#### [UX-001] False Safety & Dispute Feedback ("Placebo Modals & SOS") [P0]
- **Evidence:**
  - `NENAV-USER` Mobile (`dispute_modal.dart:242-248`): Tapping **"Submit Dispute & Freeze Escrow"** closes the sheet and fires a local callback without persisting to `/api/v1/disputes`. Photo attachment (`line 171`) toggles a hardcoded string `'1 Photo attached (site_condition.jpg)'`.
  - `NENAV-USER` Mobile (`home_screen.dart:1276-1302`, `active_job_screen.dart:479-507`): Tapping **"Dispatch SOS"** / **"CALL POLICE & SOS"** only shows a local `SnackBar` without calling a backend incident endpoint or `tel:` dialer.
  - `NENAV-PROF` Mobile (`job_dispute_screen.dart:115, 132-140`): **"Attach Photos"** is a dead `() {}` callback; **"Submit Dispute"** only pops the screen and shows a `SnackBar`.
- **UX Risk:** Catastrophic trust and physical safety failure. Users in distress believe Ops/Police have been alerted or escrow is frozen when nothing left the device.

#### [UX-002] Pre-Checked Consent & Simulated OTP Dispatch in Customer Onboarding [P0]
- **Evidence:** `.worktrees/NENAV-USER-rebuild/apps/mobile/customer-app/lib/features/auth/presentation/screens/phone_auth_screen.dart` lines 33 (`bool _agreeToTerms = true;`) & 107–108 (`Future.delayed(600ms)`).
- **UX & Compliance Impact:** Violates DPDP affirmative consent and misleads users into thinking an SMS was sent when no API call occurred.

#### [UX-003] Hardcoded `'1234'` Check-In OTP & Mock Job Data in Worker App [P0]
- **Evidence:** `repositories/NENAV-PROF/apps/mobile/professional-app/lib/features/active_job/presentation/screens/arrival_checkin_screen.dart` lines 55–63 (`if (_otpValue == '1234')` else `'Invalid Check-in Code. (Use 1234)'`).
- **UX Impact:** Real workers arriving at customer sites cannot verify customer check-in OTPs; screen literally leaks `'Use 1234'` in its error message.

---

### P1 — Accessibility, Irreversible Actions & Localization

#### [UX-004] No Confirmation Guardrails & Paise Entry Risk on Irreversible Admin Financial Actions [P1]
- **Evidence:** `repositories/NENAV-ADMIN/apps/admin-web/src/App.jsx` lines 817–875.
  - Clicking **Resolve**, **Resolve & Refund**, or **Partial Split** immediately calls `handleResolveDispute()` with **no confirmation modal**.
  - `PARTIAL_SPLIT` inputs (`lines 837, 855`) require Ops agents to type amounts in **paise** (`placeholder="Refund (paise)"`, `Release (paise)`).
- **UX Risk:** Single misclick triggers an irreversible escrow refund/release; entering `500` intending `₹500` refunds `₹5.00` (100x error).
- **Recommendation:** Add a confirmation modal summarizing `₹` amounts and escrow impact; accept Rupees (`₹`) in UI inputs with live `paise` preview conversion.

#### [UX-005] Dead Interactions in Professional Support Screen & No Vernacular UI [P1]
- **Evidence:**
  - `NENAV-PROF/apps/mobile/professional-app/lib/features/support/presentation/screens/support_screen.dart` lines 51–77: All 4 category tiles (`Payment or Payout Issue`, `Customer Dispute`, `Account or Profile`, `App or Technical Issue`) have `onTap: () {}` (zero feedback). Lines 82–87 hardcode `'No active support tickets.'`.
  - Both `NENAV-USER` and `NENAV-PROF` mobile apps lack `AppLocalizations` / `l10n` files despite `PRD.md` requiring Telugu, Hindi, and Hinglish.

#### [UX-006] Accessibility & Touch Target Deficits [P1]
- **Evidence:**
  - **Screen Reader Support (`Semantics`):** `NENAV-USER` Mobile has only **3** `Semantics(` widgets across the entire `lib/` directory (vs 76 in `NENAV-PROF`). Interactive `GestureDetector` elements (e.g., `dispute_modal.dart:88, 170`) lack semantic button roles and labels.
  - **Contrast (WCAG AA):** `NENAV-USER` `nenav_colors.dart` line 94 sets `textMuted: c3` (`#646464`) on `surfacePrimary: c1` (`#131313`), yielding ~3.1:1 contrast (fails WCAG AA 4.5:1). Notably, `NENAV-PROF` `nenav_colors.dart` line 42 fixed this with `_darkMuted = Color(0xFF808080)`.
  - **Touch Targets:** `NENAV-USER` Web `DisputeModal.jsx` line 41 renders a `32px × 32px` close button (`<button onClick={closeModal} className="btn-icon" style={{ width: '32px', height: '32px' }}>`) without `aria-label`, below the 44×44px minimum touch target.

---

### P2 — Information Architecture, Navigation & State Hygiene

#### [UX-007] Router Key & Navigation Architecture Bugs [P2]
- **Evidence:**
  - `NENAV-USER` Mobile `app_router.dart` line 22 defines `final GlobalKey<NavigatorState> rootNavigatorKey = GlobalKey<NavigatorState>();`, but line 25 passes a **new** `GlobalKey<NavigatorState>()` to `GoRouter(...)`, leaving `rootNavigatorKey` detached.
  - `NENAV-USER` Mobile `booking_flow_screen.dart` displays `'Step ${_currentStep + 1} of 6'` (6-step progress indicator), diverging from `WIREFRAMES.md` §2's 7-Step Progressive Booking Wizard.
  - `NENAV-PROF` Mobile `app_router.dart` registers **128 `GoRoute`s** — disproportionately heavy for an MVP worker app, increasing onboarding drop-off risk for entry-level Android users.

#### [UX-008] Support Portal Discoverability & Lookup Friction [P2]
- **Evidence:** `NENAV-SUPPORT/apps/support-portal/src/App.jsx` lines 95–99 & `tab === 'lookup'`.
  - Users cannot browse their own submitted disputes; they must copy-paste an exact RFC-4122 UUID (`lookupId`) to check status.
  - No navigation link connects `support-portal` to the 12 Help Center articles in `apps/help-center/`.

#### [UX-009] Customer Web & Mobile Design Language Divergence Without Shared Tokens [P2]
- **Evidence:** `NENAV-USER` Mobile uses dark Cleymorphic grayscale (`#131313` + undocumented `#C7A15A` gold), `NENAV-PROF` Mobile uses light/dark Partner Gold (`#FFC300`), and `NENAV-USER` Web uses Navy/Saffron (`#0F2844` / `#FF7A00`). While `DESIGN.md` permits web vs mobile divergence, `NENAV-PROF`'s Partner Gold vs `NENAV-USER`'s grayscale + gold is undocumented and inconsistent.

---

### P3 — Polish & Micro-UX

#### [UX-010] `NENAV-USER` Mobile `inbox_screen.dart` Still Imports `mock_nenav_data.dart` [P3]
- **Evidence:** `.worktrees/NENAV-USER-rebuild/apps/mobile/customer-app/lib/features/inbox/presentation/screens/inbox_screen.dart` line 9.
- **Impact:** Messages/notifications tab displays static mock threads instead of live booking updates or SSE notifications.

#### [UX-011] Missing `aria-modal` & Focus Management in Web Modals [P3]
- **Evidence:** `NENAV-USER/apps/web/customer-web/src/views/DisputeModal.jsx` (line 29 `<div className="modal-backdrop">`) and `NENAV-ADMIN/apps/admin-web/src/App.jsx` auth modal lack `role="dialog"`, `aria-modal="true"`, and `Escape`-key dismissal.

---

## 3. Recommended Remediation Order (Aligned to Launch Gates)

1. **Immediate (P0):**
   - Uncheck `_agreeToTerms = false` by default in `phone_auth_screen.dart` and wire OTP send to backend.
   - Wire `dispute_modal.dart` (`NENAV-USER`) and `job_dispute_screen.dart` (`NENAV-PROF`) to `POST /api/v1/disputes` with real image upload; wire SOS buttons to backend incident endpoint + `tel:` emergency fallback.
   - Complete `PROF-103` (`mock_data_store.dart` removal, real 4-digit check-in OTP verification in `arrival_checkin_screen.dart`).
   - Decide `NENAV-USER` Web Phase 1 launch status (either wire `apiClient.js` or gate web booking behind "Download App" for Hyderabad MVP).
2. **Pre-Beta (P1):**
   - Add confirmation modal + `₹` input formatting for `NENAV-ADMIN` dispute resolution (`PARTIAL_SPLIT`).
   - Implement Telugu/Hindi/Hinglish `l10n` string tables in `NENAV-PROF` and `NENAV-USER` mobile.
   - Backport `_darkMuted = #808080` from `NENAV-PROF` to `NENAV-USER` `nenav_colors.dart` for WCAG AA compliance, and add `Semantics` labels to custom `GestureDetector`s.
   - Wire `NENAV-PROF` `support_screen.dart` category tiles or remove dead tiles.
3. **Post-Beta Polish (P2–P3):**
   - Fix `rootNavigatorKey` attachment in `NENAV-USER` `app_router.dart`.
   - Add "My Disputes" list and Help Center link in `NENAV-SUPPORT`.
   - Standardize modal ARIA attributes and 44×44px touch targets in `customer-web`.
