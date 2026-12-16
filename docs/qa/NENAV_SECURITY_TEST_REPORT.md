# NENAV — Security & Privacy Test Report

## Executed Security Tests (`PASS`)
- **OTP Bypass Rejection (`SEC-OTP-01`):** Live `POST /api/v1/auth/otp/verify` with hardcoded `"123456"` returned `401 Unauthorized`.
- **Unauthenticated Rejection (`SEC-AUTH-01..02`):** Protected routes (`/bookings`, `/admin/metrics`) return `401`.
- **RBAC Isolation (`SEC-RBAC-01..06`):** Customer JWT calling `/admin/metrics`, `/admin/bookings`, `/admin/payouts`, `/admin/audit-logs`, `/ops/bookings/stuck`, and `/disputes/:id/resolve` returned `403 Forbidden`.
- **IDOR / BOLA (`SEC-IDOR-01..03`):** Cross-customer booking read, booking cancel, and dispute read all returned `403 Forbidden`.
- **Webhook Integrity (`SEC-PAY-01`):** Tampered `X-Razorpay-Signature` on `/payments/webhook` returned `401`.
- **PII Masking (`SEC-PRIV-01`):** `GET /api/v1/profs` returned masked phone (`98*** **352`) and fuzzed GPS.
- **DPDP Consent & Audit (`API-PRIV-01..04`, `go test -race`):** Consent grant/list, DSR/grievance listing, and append-only `audit_log` writes verified.

## Security & Privacy Gaps / Blockers
- Client-side `NENAV-PROF` KYC/earnings views remain mock-backed (`BUG-003`).
- Live KMS secrets, TLS termination, and DPDP legal commencement review remain external dependencies (`BUG-002`).
