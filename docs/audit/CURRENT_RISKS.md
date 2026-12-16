# NENAV — Current Risks Register (Phase 0)

**Date:** 2026-12-01

1. **Branch & Worktree Divergence:** Active `NENAV-USER` production-readiness work (`USER-301`–`USER-304`) is in `.worktrees/NENAV-USER-rebuild` (`rebuild/production-readiness`), while `repositories/NENAV-USER` is on `main`. `NENAV-PROF` fixes are on `feat/remove-firestore-openapi-alignment`. Root has extensive uncommitted backend & `services/algorithms` changes.
2. **Customer App Test Failure:** `test/screenshot_generator_test.dart` fails on `repositories/NENAV-USER` (`main`).
3. **Live Runtime Unverified:** Docker daemon is not running locally; live Postgres/PostGIS + Redis + Go API + Python Algorithms + Browser/Mobile E2E flows have not been executed against live containers.
4. **Pending P0 Backlog Items (per `PHASE_1_PRODUCTION_READINESS_BACKLOG.md`):**
   - `USER-301`: Live Razorpay/Stripe payment gateway & webhook polling/SSE wiring.
   - `USER-305`: Production Android keystore & iOS signing configuration.
   - `PROF-102` / `PROF-103`: `AppConfig` environment toggling and replacing `mock_data_store.dart` across 15+ screens with live Go API integration.
