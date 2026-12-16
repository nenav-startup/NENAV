# NENAV — Enterprise System Architecture, Application Specifications & Implementation Blueprint (v1.0)

**Product Model:** Hybrid labour marketplace + managed workforce + enterprise service operations  
**Initial Market:** Hyderabad, India  
**Workforce Model:** Independent professionals + agency-managed workforce (Organisation → Branch → Department → Team → Workforce member)  
**Inventory Ownership:** NENAV-owned + agency-owned (strictly separated)  
**Core Principle:** 17 application interfaces. One shared platform. One source of truth.

---

## 1. Confirmed Architecture Decisions
| Decision | Confirmed Architecture |
|---|---|
| Mobile applications | Flutter (`NENAV-USER`, `NENAV-PROF`, Technician module) |
| Web applications | React + Vite (`customer-web`, `admin-web`, `support-portal`, `help-center`, future division portals) |
| Backend | Go modular monolith (`backend/`) |
| Database | PostgreSQL + PostGIS (single primary DB, tenant-aware schemas) |
| Cache & queues | Redis + durable outbox event processing |
| File storage | S3-compatible object storage |
| Infrastructure | Docker, Cloudflare DNS/CDN/WAF, automated CI/CD |

## 2. 17-Application Ecosystem (5 Divisions)
- **Division A — Marketplace:** `01. Customer App`, `02. Customer Website`
- **Division B — Workforce & Supply Network:** `03. Professional Partner App`, `04. Service Agency Panel`, `05. Technician App`, `06. Partner Onboarding`, `07. Training Portal`
- **Division C — Operations & Governance:** `08. Super Admin Panel`, `09. Operations Dashboard`, `10. Quality Control Dashboard`, `11. Inventory Management`
- **Division D — Customer & Partner Experience:** `12. Customer Support`, `13. Partner Support`
- **Division E — Business Intelligence & Growth:** `14. Finance Dashboard`, `15. Marketing Dashboard`, `16. Sales CRM`, `17. Analytics Dashboard`

## 3. Non-Negotiable Architectural Rules
1. Do not create separate databases or duplicate identities for every application.
2. Do not allow frontends to decide prices, commissions, payment status, or permissions.
3. Enforce strict organisation/branch/team isolation (`organisation_id` + `branch_id` + scoped RBAC).
4. Never mix NENAV-owned and agency-owned inventory in the ledger.
5. Support staff cannot directly edit financial ledgers; analytics is read-oriented.
6. Use append-only double-entry financial ledgers and immutable audit logs.
7. Maintain the canonical NENAV palette (`#131313`, `#3C3C3C`, `#646464`, `#B5B5B5`, `#F3F3F3`) with 60-30-10 hierarchy.
8. Keep the Go backend as a modular monolith until scaling/team boundaries justify extraction.
