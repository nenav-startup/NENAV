# NENAV — Live API, Security & Performance Test Report

**Live Targets:** Go Core (`http://127.0.0.1:8080`, `ALLOW_DEV_OTP=true`, `MemoryStore`), FastAPI (`http://127.0.0.1:8001`).  
**Evidence:** [live_api_qa_results.json](file:///Volumes/NAYAK/NENAV%20PRICIPAL/docs/qa/NENAV_QA_TEST_EVIDENCE/live_api_qa_results.json)  
**Result:** **36 / 36 PASSED (100% of executed live API suite)** + `go test -race ./...` PASSED + `uv run pytest -q` (5/5 PASSED).

| Test ID | Category | Endpoint | HTTP | Status | Latency (ms) |
|---|---|---|---|---|---|
| API-INF-01 | Infra | `GET /health` | 200 | PASS | 9.29 |
| API-INF-02 | Infra | `GET /live` | 200 | PASS | 0.48 |
| API-INF-03 | Infra | `GET /ready` | 200 | PASS | 0.49 |
| API-INF-04 | Infra | `GET /metrics` | 200 | PASS | 0.43 |
| API-INF-05 | Infra | `GET /api/v1/` | 200 | PASS | 0.53 |
| ALGO-01..03 | Algorithms | `GET /health`, `/ready`, `POST /pricing/estimate` | 200 | PASS | 0.90–1.10 |
| SEC-OTP-01 | Auth Security | `POST /auth/otp/verify` (`123456`) | 401 | PASS | 0.66 |
| SEC-AUTH-01..02 | Auth | `GET /bookings`, `/admin/metrics` (unauth) | 401 | PASS | 0.43–0.44 |
| API-AUTH-01 | Auth | OTP send + verify | 200 | PASS | 0.97 |
| SEC-RBAC-01..06 | RBAC | Customer calling `/admin/*`, `/ops/*`, `/disputes/:id/resolve` | 403 | PASS | 0.47–0.90 |
| SEC-PRIV-01 | Privacy | `GET /profs` (`98*** **352`) | 200 | PASS | 0.50 |
| API-BOOK-01..03 | Bookings | Quote, Create (`201`), Cancel (`200`) | 200/201 | PASS | 0.47–0.55 |
| SEC-IDOR-01..03 | IDOR/BOLA | Cross-customer booking read/cancel & dispute read | 403 | PASS | 0.46–0.47 |
| SEC-PAY-01 | Payments | `POST /payments/webhook` (bad HMAC) | 401 | PASS | 0.47 |
| API-WP-01..03 | WorkPass | Create, List, Cancel | 200/201 | PASS | 0.43–0.48 |
| API-PRIV-01..04 | DPDP | Record/Get consents, List DSR, List Grievances | 200/201 | PASS | 0.43–0.52 |
| PERF-01 | Performance | 60 concurrent `GET /profs` (`c=12`) | 200 | PASS | **P50: 3.36, P95: 6.20, P99: 6.50, 2223.5 RPS, 0 err** |
