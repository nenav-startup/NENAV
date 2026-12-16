# NENAV — Prioritised Engineering Backlog

| ID | Priority | Workstream | Task | Status / Blocker |
|---|---|---|---|---|
| ENG-001 | **P0** | WS-A | Boot PostgreSQL (PostGIS) + Redis & run `000001`–`000011` migrations + live DB integration suite | **BLOCKED** (Docker daemon stopped) |
| ENG-002 | **P0** | WS-A/B/C | Integrate live SMS OTP provider, Razorpay merchant keys/SDK, FCM/APNs, Maps & signing certs | **BLOCKED** (External credentials) |
| ENG-003 | **P1** | WS-C | Enforce `200m` geo-fenced arrival/check-in in `BookingService` + offline queue in `NENAV-PROF` | **PLANNED** |
| ENG-004 | **P1** | WS-C | Migrate remaining `NENAV-PROF` `MockDataStore` screens (KYC, earnings, portfolio) to live APIs | **PLANNED** |
| ENG-005 | **P1** | WS-B | Fix `mvp_gap_verification_test.dart #5` async deletion test & refresh 17 stale golden PNGs | **PLANNED** |
| ENG-006 | **P1** | WS-D/E | Build React UI modules for Agency Panel (`/organisations`) & Inventory (`/inventory`) | **PLANNED** |
| ENG-007 | **P2** | WS-C | Add TE/HI/EN `.arb` localization & category-flagged Technician checklists in `NENAV-PROF` | **PLANNED** |
| ENG-008 | **P2** | WS-E | Build Quality Control, Training Portal & Partner Support triage workflows | **PLANNED** |
| ENG-009 | **P3** | WS-A/B | Standardize `#131313`–`#F3F3F3` palette tokens across mobile/web & migrate portals to TypeScript | **PLANNED** |
| ENG-010 | **P4** | WS-F | Connect Marketing promos, Sales CRM (Frappe/HubSpot) & Analytics (Metabase/PostHog) | **PLANNED** |
