# NENAV — Phase 0 Initial Repository Audit

**Audit Date:** 2026-12-16  
**Scope:** Full read-only inspection of `/Volumes/NAYAK/NENAV PRICIPAL` (root, `backend/`, `services/algorithms/`, `contracts/`, `infrastructure/`, `packages/`, `decisions/`, and `repositories/*`). No existing code was modified during this audit.

---

## 1. Repository & Monorepo Topology
- **Root Orchestrator:** `backend/` (Go Core modular monolith), `services/algorithms/` (Python FastAPI), `contracts/`, `infrastructure/`, `decisions/ADR/` (6 ADRs: `0001`–`0006`), `packages/` (`config/.gitkeep`, `types/.gitkeep` — placeholders), `scripts/`, `docs/`.
- **Submodules (`repositories/`):** `NENAV-USER`, `NENAV-PROF`, `NENAV-ADMIN`, `NENAV-SUPPORT`, `NENAV-PRODUCT-MANAGEMENT`.
- **Untracked Legacy Snapshot:** `nenav 1st copy/` (gitignored monolith copy at root).

---

## 2. Actual Status of All 17 Applications

| # | Application | Repo Path | Status | Evidence |
|---|---|---|---|---|
| 01 | Customer App | `repositories/NENAV-USER/apps/mobile/customer-app` | **PARTIALLY IMPLEMENTED** | 282 `.dart` files, 33 `GoRoute` routes; `flutter analyze` clean; `248/249` tests pass (`mvp_gap #5` fails on async deletion; 17 golden PNG diffs in `test/failures/`). |
| 02 | Customer Website | `repositories/NENAV-USER/apps/web/customer-web` | **PARTIALLY IMPLEMENTED** | 54 files (React + Vite, 5 tabs + 24 modals); Vite build passes; `AppContext.jsx` wired to `/profs`, `/bookings`, `/workpasses`; lacks Next.js SSR/SEO pages and TypeScript migration. |
| 03 | Professional Partner App | `repositories/NENAV-PROF/apps/mobile/professional-app` | **PARTIALLY IMPLEMENTED** | 225 `.dart` files, 159 screens, `112/112` tests pass; auth & `JobRepository`/`ArrivalCheckinScreen` wired; KYC/portfolio/earnings UI screens still read `MockDataStore`. |
| 04 | Service Agency Panel | `backend` (`/api/v1/organisations`) | **INCOMPLETE** | Backend `organisations`, `organisation_branches`, `organisation_memberships` & isolation tests implemented; dedicated React agency web portal **MISSING**. |
| 05 | Technician App | Merged in `NENAV-PROF` | **PARTIALLY IMPLEMENTED** | Active-job & check-in screens exist inside `NENAV-PROF`; trade-specific checklists & material consumption UI **MISSING**. |
| 06 | Partner Onboarding | `NENAV-PROF` Flow 2 + `NENAV-ADMIN` KYC | **PARTIALLY IMPLEMENTED** | 14 KYC screens in `NENAV-PROF` + `POST /admin/profs/{id}/kyc`; real camera upload (`image_picker`) **MISSING**. |
| 07 | Training Portal | — | **MISSING** | No web/mobile training module, courses, or assessments implemented. |
| 08 | Super Admin Panel | `repositories/NENAV-ADMIN/apps/admin-web` | **PARTIALLY IMPLEMENTED** | Vite build passes; metrics, bookings, KYC, disputes (dual-supervisor >₹5k), payouts, audit logs live; lacks MFA, role/config/flag UIs. |
| 09 | Operations Dashboard | `repositories/NENAV-ADMIN/apps/admin-web` | **PARTIALLY IMPLEMENTED** | Stuck bookings, force-assign, 15km cluster mesh & SSE stream live; 7:45 AM pulse & swap workflows **MISSING**. |
| 10 | Quality Control Dashboard | — | **MISSING** | No QC inspection or corrective action module implemented. |
| 11 | Inventory Management | `backend` (`/api/v1/inventory`) | **INCOMPLETE** | Migration `000011`, `inventory_items`/`inventory_movements`, `owner_type` isolation & tests implemented; React UI **MISSING**. |
| 12 | Customer Support | `repositories/NENAV-SUPPORT/apps/support-portal` + `help-center` | **PARTIALLY IMPLEMENTED** | OTP login, dispute intake, status lookup, `My Disputes Queue`, 12 static help articles; ticket triage/Chatwoot **MISSING**. |
| 13 | Partner Support | `NENAV-PROF` + `NENAV-SUPPORT` | **PARTIALLY IMPLEMENTED** | Backend disputes accept partner callers; dedicated partner support queue UI **MISSING**. |
| 14 | Finance Dashboard | `NENAV-ADMIN` (`T+1 Payouts`) + `backend` | **PARTIALLY IMPLEMENTED** | Double-entry ledger, `PayoutWorker`, dispute freeze/release & Admin payout sweep live; GST invoicing & ledger viewer UI **MISSING**. |
| 15 | Marketing Dashboard | — | **MISSING** | No promo/referral/campaign dashboard implemented. |
| 16 | Sales CRM | External (Frappe / HubSpot / Notion) | **MISSING** | External tool integration not yet connected. |
| 17 | Analytics Dashboard | External (Metabase / Superset + PostHog) | **MISSING** | External BI read-only pipeline & mobile PostHog events not yet wired. |

---

## 3. Backend, Database, Contracts & Infrastructure Audit
- **Go Core (`backend/`):** Modular monolith (`cmd/api`, `internal/domain/*`, `internal/service/*`, `internal/repository/*`, `internal/transport/http/*`, `internal/jobs/*`). `go vet ./...` & `go test -race ./...` pass against `MemoryStore`.
- **Database (`backend/migrations/`):** **11 versioned migration pairs** (`000001`–`000011`) covering foundation, marketplace, DPDP privacy/nominee/breach, dispute partial split, graduated commission, Hyderabad rate card, worker payout, double-entry ledger/payouts/cancellation fees, organisations/branches/memberships, and inventory ownership. Live PostgreSQL/PostGIS & Redis execution is **BLOCKED** locally (`docker daemon not running`).
- **Contracts (`contracts/`):** `nenav-api.v1.yaml` (31 paths, valid YAML), `algorithms-internal.v1.yaml`, `domain-events.v1.json`, `error-response.v1.json`, `ERROR_CODES.md`.
- **Infrastructure (`.github/workflows/ecosystem-ci.yml`, `infrastructure/`):** Multi-arch `backend/Dockerfile`, `services/algorithms/Dockerfile`, dev/staging/prod Compose, Prometheus & alert rules.

---

## 4. Technical Debt, Security & Architecture Conflicts
1. **Design System Conflict (`NEEDS REFACTORING`):** `nenav_colors.dart` declares strict `#131313`–`#F3F3F3` monochrome yet exports `gold`/`partnerGold`/`success`/`warning`/`error`.
2. **External Provider Blockers (`BLOCKED`):** No live SMS/OTP gateway, Razorpay merchant keys, FCM/APNs certs, Google Maps API keys, or Apple/Android release signing keys.
3. **Web Stack Consistency (`NEEDS REFACTORING`):** Web portals currently use `.jsx` (JavaScript) instead of TypeScript, and `packages/config` & `packages/types` are empty `.gitkeep` placeholders.
4. **Live Web E2E Blocked (`BLOCKED`):** Chrome remote debugging (`DevToolsActivePort`) unavailable for automated browser clicks.
