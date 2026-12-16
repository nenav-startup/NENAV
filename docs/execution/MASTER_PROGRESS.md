# NENAV — Master 17-Application Execution Progress

**Last Updated:** 2026-12-16  
**Architecture Reference:** [NENAV_ENTERPRISE_ARCHITECTURE_BLUEPRINT.md](file:///Volumes/NAYAK/NENAV%20PRICIPAL/docs/architecture/NENAV_ENTERPRISE_ARCHITECTURE_BLUEPRINT.md)

| # | Application | Current Repo Location | Status | Notes / Blockers |
|---|---|---|---|---|
| 01 | Customer App | `repositories/NENAV-USER/apps/mobile/customer-app` | PARTIALLY IMPLEMENTED | `248/249` tests pass; `17` stale goldens; live Razorpay/SMS/FCM blocked |
| 02 | Customer Website | `repositories/NENAV-USER/apps/web/customer-web` | PARTIALLY IMPLEMENTED | Vite build passes; `AppContext.jsx` wired to `/profs`, `/bookings`, `/workpasses` |
| 03 | Professional Partner App | `repositories/NENAV-PROF/apps/mobile/professional-app` | PARTIALLY IMPLEMENTED | `112/112` tests pass; `JobRepository` & `ArrivalCheckinScreen` wired; KYC/earnings UI still `MockDataStore` |
| 04 | Service Agency Panel | `backend` (`/api/v1/organisations`) + `NENAV-ADMIN` | PARTIALLY IMPLEMENTED | Multi-tenant orgs, branches, scoped RBAC & isolation tests pass; dedicated web UI pending |
| 05 | Technician App | Merged in `NENAV-PROF` | PARTIALLY IMPLEMENTED | `StartServiceChecklistSheet` & `ArrivalCheckinScreen` wired; trade-specific checklists pending |
| 06 | Partner Onboarding | `NENAV-PROF` Flow 2 + `NENAV-ADMIN` KYC tab | PARTIALLY IMPLEMENTED | Admin KYC review API live; mobile KYC photo upload uses mock assets |
| 07 | Training Portal | — | MISSING | Phase 2 (in-app module + Admin CMS) |
| 08 | Super Admin Panel | `repositories/NENAV-ADMIN/apps/admin-web` | PARTIALLY IMPLEMENTED | Metrics, Bookings, KYC, Disputes (dual-supervisor), Payouts, Audit Logs live |
| 09 | Operations Dashboard | `repositories/NENAV-ADMIN/apps/admin-web` | PARTIALLY IMPLEMENTED | Stuck bookings, force-assign, 15km cluster mesh live; 7:45 AM pulse pending |
| 10 | Quality Control Dashboard | — | MISSING | Phase 2 |
| 11 | Inventory Management | `backend` (`/api/v1/inventory`) | IN_PROGRESS | Migration `000011`, domain, repo, handler & ownership isolation tests |
| 12 | Customer Support | `repositories/NENAV-SUPPORT/apps/support-portal` | PARTIALLY IMPLEMENTED | OTP login, dispute intake, status lookup, `My Disputes Queue` live |
| 13 | Partner Support | `repositories/NENAV-PROF` + `NENAV-ADMIN` | PARTIALLY IMPLEMENTED | Backend dispute endpoints support profs; dedicated queue UI pending |
| 14 | Finance Dashboard | `NENAV-ADMIN` (`T+1 Payouts` tab) + `backend` | PARTIALLY IMPLEMENTED | Double-entry ledger, T+1 `PayoutWorker`, dispute freeze/release live |
| 15 | Marketing Dashboard | — | MISSING | Phase 2 |
| 16 | Sales CRM | External (Frappe / HubSpot / Notion) | NOT STARTED | Plug-in per blueprint |
| 17 | Analytics Dashboard | External (Metabase / Superset + PostHog) | NOT STARTED | Plug-in per blueprint |
