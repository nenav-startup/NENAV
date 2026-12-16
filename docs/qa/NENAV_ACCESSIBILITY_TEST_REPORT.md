# NENAV — Accessibility Test Report

- **Status:** **PARTIAL / NOT TESTED ON LIVE SCREEN READERS**
- **Static Observations:**
  - `NENAV-PROF` includes `Semantics(header: true)` on key headers (`otp_verification_screen.dart`), `TabBar` roles, and standard Material `BackButton`/`CheckboxListTile` widgets.
  - `NENAV-SUPPORT` (`support-portal`, `help-center`) uses `<label htmlFor=...>`, `role="tablist"`, and `aria-label="Help categories"`.
- **Untested / Gaps:**
  - VoiceOver (iOS) and TalkBack (Android) screen-reader sweeps, 200% dynamic text-scaling overflow checks, and WCAG contrast verification against `#131313`–`#F3F3F3` vs `#FFC300` partner gold (`BUG-008`) were not executed on live devices.
