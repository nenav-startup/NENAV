# NENAV — Integration Test Report

| Integration Boundary | Status | Evidence / Blocker |
|---|---|---|
| **Go Core ↔ Python Algorithms (`:8080` ↔ `:8001`)** | **PASS (Health/Pricing)** | Both services booted; `/health`, `/ready`, `/internal/v1/pricing/estimate` (`200`) verified. |
| **Go Core ↔ PostgreSQL (PostGIS)** | **BLOCKED (`BUG-001`)** | `127.0.0.1:5432` refused connection; Docker daemon stopped; fallback to `MemoryStore` verified. |
| **Go Core ↔ Redis** | **BLOCKED (`BUG-001`)** | `127.0.0.1:6379` refused connection; fallback to `MockDispatcher` verified. |
| **Go Core ↔ SMS / WhatsApp OTP** | **BLOCKED (`BUG-002`)** | Local `ALLOW_DEV_OTP=true` only; no production SMS gateway wired. |
| **Go Core ↔ Razorpay** | **PARTIAL / BLOCKED (`BUG-002`)** | Live HMAC signature verification (`SEC-PAY-01`) & `RazorpayGateway` tested; merchant keys unavailable. |
| **Mobile / Web ↔ FCM / APNs / Google Maps** | **BLOCKED (`BUG-002`)** | No Firebase/APNs certs or Maps API keys provisioned. |
