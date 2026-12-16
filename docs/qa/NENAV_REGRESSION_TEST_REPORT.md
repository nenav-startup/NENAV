# NENAV — Regression Test Report

| Defect / Hardening Fix | Original Risk | Retest Method | Retest Result |
|---|---|---|---|
| Hardcoded `"123456"` OTP & `"4829"` check-in bypass | S0 Auth Bypass | `go test -race ./...` + live `SEC-OTP-01` (`401`) | **PASS** |
| Unprotected `/disputes/:id/resolve` & missing RBAC | S0 Privilege Escalation | `go test -race ./...` + live `SEC-RBAC-01..06` (`403`) | **PASS** |
| Cross-customer booking/dispute IDOR | S0 Data Leak | `go test -race ./...` + live `SEC-IDOR-01..03` (`403`) | **PASS** |
| Double-entry ledger, T+1 payout & WorkPass waiver | S0 Financial Integrity | `TestLedgerPayoutFreezeAndAuditLifecycle` + `TestWorkPassSubscriptionAndCancellationWaiver` | **PASS** |
| `NENAV-PROF` client `'1234'` check-in & non-debug OTP banner | S0 Client Bypass | `flutter analyze lib` + `flutter test` (`112/112`) | **PASS** |
| `NENAV-USER` security & payment boundary slice | S0 Payment/Session | `flutter analyze lib` + `phase_1_rebuild_slice_test.dart` (`8/8`) | **PASS** |
| `NENAV-USER` `mvp_gap_verification_test.dart #5` | S1 Test Sync | Full `flutter test` (`248` pass, `1` fail) | **FAIL (`BUG-006`)** |
