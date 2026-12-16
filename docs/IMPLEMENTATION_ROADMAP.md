# NENAV — Implementation Roadmap & Dependency Map

```mermaid
flowchart LR
  WS_A["WS-A: Platform, DB, Auth, Orgs, Outbox"] --> WS_B["WS-B: Customer App & Web"]
  WS_A --> WS_C["WS-C: Prof & Technician App"]
  WS_A --> WS_D["WS-D: Agency Panel, Ops & Super Admin"]
  WS_A --> WS_E["WS-E: Inventory, QC, Training, Support"]
  WS_B --> WS_F["WS-F: Finance, Marketing, CRM, Analytics"]
  WS_C --> WS_F
  WS_D --> WS_F
```

## Phased Delivery Gates
1. **Phase 0 (Complete):** Repository audit, 17-app status matrix, OpenAPI contracts (`31` paths), 11 SQL migrations.
2. **Phase 1 (MVP Core):** Live Postgres/Redis verification, SMS/Razorpay/FCM integration, `NENAV-PROF` `MockDataStore` removal, `200m` geo-fenced check-in, TE/HI/EN `l10n`, Agency branch/member APIs.
3. **Phase 2 (Pilot Ops & Quality):** Service Agency Panel UI, Inventory UI, Quality Control Dashboard, Training Portal, Operations 7:45 AM pulse, Marketing promos/referrals.
4. **Phase 3 (Scale & BI):** TypeScript migration across React portals, shared `packages/*` libraries, Sales CRM & Metabase/PostHog connectors, full Chrome/iOS/Android E2E release gates.
