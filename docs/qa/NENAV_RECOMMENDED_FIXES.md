# NENAV — Recommended Fixes

1. **`BUG-001` (P0):** Start Docker / staging PostgreSQL (PostGIS) + Redis, run `000001`–`000009` migrations, and execute `go test ./...` against live DB containers + backup/restore drill.
2. **`BUG-002` (P0):** Provision sandbox/live SMS OTP provider, Razorpay merchant keys/webhook secret, FCM/APNs push certs, Google Maps API keys, and Apple/Android release signing credentials.
3. **`BUG-003` (P1):** Migrate remaining `NENAV-PROF` UI screens (KYC upload, portfolio, earnings/withdrawals, active-job photos) off `mock_data_store.dart` onto `JobRepository` and `ProfRepository`.
4. **`BUG-005` (P1):** Enable Chrome remote debugging or Playwright in CI to execute interactive DOM/button assertions across `:5173`–`:5176`.
5. **`BUG-006` & `BUG-007` (P2/P3):** Update `mvp_gap_verification_test.dart #5` with a mocked repository for async account deletion, and refresh the 17 stale golden baselines in `customer-app/test/goldens/`.
6. **`BUG-008`, `BUG-009`, `BUG-010` (P2/P3):** Reconcile canonical grayscale palette vs semantic/partner accents, align `ServiceScopeDraftModel` GST helper to facilitation-only fees, and add `en`/`te`/`hi` `.arb` localization bundles.
