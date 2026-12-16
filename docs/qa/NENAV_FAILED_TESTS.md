# NENAV — Bug Register & Failed Tests

## Failed Tests Observed
1. **`NENAV-USER` (`mvp_gap_verification_test.dart #5`):** `NenavAppState manages saved addresses and DPDP account deletion grace period` — **FAIL** (`Expected: true, Actual: <false>`). Root cause: Test calls `state.requestAccountDeletion()` synchronously expecting offline mutation, whereas production hardening properly awaits `/api/v1/auth/account/delete` before setting deletion state.
2. **`NENAV-USER` (`test/failures/`):** **17 golden snapshots (68 PNG diff files)** out of sync with UI layout updates (`device1_home_screen_dark`, `flow2_*`, `journey2_*`, `journey3_*`).

## Master Defect Register (`NENAV_BUG_REGISTER.csv` Summary)
- **BUG-001 (S0 — Blocker):** Live PostgreSQL + Redis DB integration tests unexecuted (`docker daemon not running`).
- **BUG-002 (S0 — Blocker):** External SMS OTP, live Razorpay merchant credentials, FCM/APNs push, and Google Maps keys unavailable.
- **BUG-003 (S0 — High):** `NENAV-PROF` non-auth UI screens (KYC, portfolio, active-job photos, earnings/payout dashboard) still read `MockDataStore`.
- **BUG-004 (S0 — High):** `NENAV-PROF/apps/web/professional-web` is an empty `.gitkeep` placeholder.
- **BUG-005 (S1 — High):** Live Chrome DevTools DOM/button testing across `:5173–:5176` blocked (`DevToolsActivePort` missing).
- **BUG-006 (S1 — Medium):** `mvp_gap_verification_test.dart #5` out of sync with async server-authoritative account deletion.
- **BUG-007 (S1 — Medium):** 17 golden PNG baselines stale in `NENAV-USER/test/failures/`.
- **BUG-008 (S2 — Medium):** Palette specification conflict (`#131313`–`#F3F3F3` vs `gold`/`partnerGold` & semantic tokens).
- **BUG-009 (S2 — Medium):** `ServiceScopeDraftModel` calculates provisional GST on base+fees instead of facilitation-only fees.
- **BUG-010 (S2 — Medium):** Flutter `l10n` `.arb` localization files (`te`, `hi`, `en`) not implemented.
