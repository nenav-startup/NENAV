# NENAV Release Readiness & Launch Decision

**Current Verdict:** **HOLD — NOT YET READY FOR COMMERCIAL PRODUCTION LAUNCH** (significantly hardened for Staging / Controlled Internal Alpha).

## Readiness Scorecard (Evidence-Based)
| Domain | Readiness | Summary Evidence |
|---|---|---|
| **Security & Auth** | **70%** | Backend RBAC, IDOR guards, rate limiting, HMAC webhooks, cryptographic OTPs, `audit_log` persistence, `FlutterSecureStorage`, and removal of client `'1234'` arrival OTP & non-debug sandbox banners implemented and tested (`go test -race` passes). Blocked on live SMS OTP gateway and remaining `NENAV-PROF` mock UI screens. |
| **Backend & Financial** | **72%** | Go Core compiles cleanly, 9 SQL migrations validate, race & lifecycle/ledger/WorkPass/T+1 payout tests pass, runtime double-entry ledger, T+1 `PayoutWorker`, dispute payout freeze/release, cancellation fees, WorkPass waivers, and Razorpay HMAC gateway/webhook are wired. Blocked on live Razorpay credentials and live Postgres/Redis integration test run (`docker daemon` not running). |
| **Mobile & Web Clients** | **52%** | Both iOS Flutter apps build (`flutter analyze` 0 issues); `NENAV-PROF` (112 tests), `NENAV-USER` security slice (8 tests), and all 4 Vite builds (`admin-web`, `support-portal`, `help-center`, `customer-web`) pass; checkout/GST hardcodes removed and `JobRepository` / `ArrivalCheckinScreen` / `Support Queue` / `Admin Payouts` wired. Blocked on migrating remaining `NENAV-PROF` `mock_data_store.dart` views, real camera KYC upload, FCM/APNs push, `l10n`, `NENAV-USER` `test/failures/` goldens, and release signing keys. |
| **Infrastructure & Ops** | **62%** | Multi-arch Dockerfiles, dev/staging/prod Compose + Prometheus/alerts, CI workflow, deployment/incident runbooks, and `NENAV-ADMIN` `All Bookings` + `Payouts & Settlement` + `Audit Logs` + `second_approver_id` dual-supervisor guard implemented and OpenAPI YAML validated. Blocked on cloud IaC provisioning, KMS secrets, and live Postgres/Redis staging verification. |

## Required Before Commercial Launch
1. Provision live PostgreSQL (PostGIS) + Redis in staging and run full DB-backed integration tests + backup/restore drill.
2. Supply live SMS/WhatsApp OTP provider, Razorpay live keys/webhook secret, and Firebase/APNs credentials.
3. Complete `NENAV-PROF` UI migration off `mock_data_store.dart` and wire live `customer-app` quote/payment gateway SDK.
4. Resolve canonical design-system palette conflict (`#131313-#F3F3F3` grayscale vs `#FFC300`/`#C7A15A` gold & semantic colors).
5. Supply Apple Developer Team/provisioning profiles and Android release keystore (`key.properties`).
