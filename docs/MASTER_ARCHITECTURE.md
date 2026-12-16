# NENAV — Master Target Architecture & Parallel Workstreams

**Core Principle:** 17 application interfaces sharing one Go modular monolith, one PostgreSQL+PostGIS database, one Redis event/cache layer, and one S3-compatible object store.

## 1. Target Monorepo & Service Boundaries
- **Backend (`backend/`):** Modular monolith organized by domain (`identity`, `organisation`, `prof`, `booking`, `payment`, `inventory`, `support`, `privacy`, `audit`, `jobs`).
- **Algorithms (`services/algorithms/`):** Python FastAPI service for geospatial ranking & surge/distance pricing.
- **Shared Packages (`packages/`):** `design-system`, `api-contracts` (`contracts/`), `shared-types`, `auth-client`, `permissions`, `shared-config`.
- **Mobile (`Flutter`):** `customer-app`, `professional-app` (with feature-flagged Technician workflows).
- **Web (`React + TypeScript + Vite`):** `customer-web`, `agency-panel`, `super-admin`, `operations-dashboard`, `partner-onboarding`, `training-portal`, `quality-dashboard`, `inventory-management`, `customer-support`, `partner-support`, `finance-dashboard`, `marketing-dashboard`, plus external plug-ins (`Sales CRM`, `Metabase/PostHog`).

## 2. Parallel Development Workstreams (Dependency-Ordered)
- **Workstream A — Platform Foundation (Owner: Backend/Platform):** Identity, scoped RBAC (`organisations`), `audit_log`, transactional outbox, S3 uploads, CI/CD, Docker PostgreSQL/Redis verification.
- **Workstream B — Marketplace (Owner: Customer Mobile/Web):** `customer-app` golden/test fixes, Razorpay SDK, `customer-web` TypeScript + B2B enquiry flows.
- **Workstream C — Workforce & Supply (Owner: Prof/Technician):** Migrate `NENAV-PROF` `MockDataStore` screens to `JobRepository`, `200m` geo-fenced check-in, TE/HI/EN `l10n`, category-flagged Technician checklists.
- **Workstream D — Enterprise & Operations (Owner: Admin/Agency):** Extract/expand `admin-web` into dedicated Agency Panel (Branch/Team/Allocation), Operations (7:45 AM pulse), and Super Admin MFA/RBAC.
- **Workstream E — Service Management (Owner: QC/Inventory/Support):** React UIs for `/api/v1/inventory`, Quality Control checklists/inspections, Training Portal, and Customer/Partner Support triage.
- **Workstream F — Finance & Growth (Owner: BI/Finance):** Ledger viewer & GST invoices in Finance Dashboard, Marketing promo/referral engine, Sales CRM & Metabase/PostHog plug-in connectors.
