# NENAV — Mandatory Release Gate Checklist (§22)

| Gate | Requirement | Current Status | Evidence / Blocker |
|---|---|---|---|
| **Gate 1 — Functional** | Critical journeys & core UI controls work | **FAIL** | Backend APIs pass (`36/36`), `NENAV-PROF` `MockDataStore` UI screens (`BUG-003`) & Chrome DOM (`BUG-005`) remain. |
| **Gate 2 — Security** | No unresolved critical/high security findings; auth/RBAC/PII verified | **PARTIAL / FAIL** | Backend RBAC/IDOR/OTP/HMAC pass live (`36/36`); client KYC/KMS/external OTP blocked (`BUG-002`). |
| **Gate 3 — Transaction** | State machine, duplicate prevention, sandbox payment/refund, reconciliation | **PARTIAL / FAIL** | Unit/race ledger & payout tests pass (`go test -race`); live Razorpay sandbox & Postgres TX untested (`BUG-001`, `BUG-002`). |
| **Gate 4 — Operational** | Monitoring, logging, alerting, backups, recovery, admin controls | **PARTIAL / FAIL** | `/metrics`, Prometheus/alerts, runbooks & Admin UI built; backup/restore drill & live staging ops blocked (`BUG-001`). |
| **Gate 5 — Platform** | iOS, Android, Web, responsive & accessibility acceptance | **FAIL** | `NENAV-PROF` `112/112` & `NENAV-USER` `248/249` (`BUG-006`, `BUG-007`); Chrome DOM (`BUG-005`), signing (`BUG-002`), and VoiceOver/TalkBack untested. |
| **Gate 6 — Regression** | Release-critical fixes retested cleanly | **PARTIAL** | Go (`-race`), `pytest`, Vite builds & `NENAV-PROF` pass; `NENAV-USER` `mvp_gap #5` & 17 goldens fail. |

**Release Decision:** **NOT READY FOR RELEASE**
