# NENAV Incident Response Runbook

## Severity SLAs (Aligned with `PHASE_1_SUPPORT_AND_DISPUTE_PLAYBOOK.md`)
- **P0 (SOS / Active Safety / Payment Outage / Auth Bypass / Data Breach):** < 15 min initial response
- **P1 (Stuck Booking / Active Job Blocker / Elevated 5xx):** < 30 min response
- **P2 (Dispute Arbitration / Non-blocking UI Defect):** < 24 hr response

## Incident Playbooks
1. **API Outage / High 5xx (`NenavBackendDown` / `NenavHigh5xxRate`):**
   - Check `GET /ready` and container logs (`json` structured logs include `request_id`, `trace_id`, `user_id`).
   - Verify PostgreSQL & Redis connectivity; inspect `nenav_http_5xx_errors_total` on `/metrics`.
   - Roll back recent deployment if 5xx spike correlates with release.
2. **Stuck Bookings / Matching Failure:**
   - Verify `algorithms` service `/health` (`:8090`) and Redis Pub/Sub `nenav:dispatch:queue`.
   - Use `NENAV-ADMIN` (`Stuck Bookings` tab) to force-assign verified available professionals (`/api/v1/ops/bookings/{id}/force-assign`, requires `admin`/`support` role).
3. **Payment Webhook / Refund Failure:**
   - Verify `X-Razorpay-Signature` and `RAZORPAY_WEBHOOK_SECRET` match Razorpay Dashboard.
   - Check `payments` status (`pending`, `captured`, `refunded`) before manual reconciliation; never issue unverified refunds.
   - Refunds > ₹5,000 (500,000 paise) require a second Supervisor ID in `NENAV-ADMIN`.
4. **DPDP Data Breach:**
   - Record incident via `POST /api/v1/ops/privacy/breaches` (Admin/DPO role required).
   - Revoke compromised sessions and notify Data Protection Board of India via `POST /api/v1/ops/privacy/breaches/{id}/report-dpbi` within statutory timelines.
