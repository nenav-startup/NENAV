# ADR 0005: Phase 1 MVP Scope & Separate Client Repositories

## Status
Accepted (Founder Approved: 2026-11-30)

## Context
NENAV serves both individual homeowners/skilled workers and B2B construction stakeholders (contractors, builders, construction companies). Simultaneously, `NENAV-USER` and `NENAV-PROF` exist as separate submodule repositories with diverging dependencies (`NENAV-PROF` still contains legacy `firebase_core` / `cloud_firestore` packages).

## Decision
1. **Phased Market Scope:**
   - **Phase 1 (MVP — Hyderabad Launch):** Homeowner-to-skilled-worker on-demand & scheduled bookings (masons, electricians, plumbers, painters, general labourers, interior designers, etc.).
   - **Phase 2:** B2B managed workforce & multi-site operations for contractors, builders, and construction companies.
2. **Client Repository Topology:** Keep `NENAV-USER` and `NENAV-PROF` as **separate** repositories (per ADR 0001). Remove legacy Firebase/Firestore dependencies from `NENAV-PROF` and align both clients strictly with `contracts/openapi/nenav-api.v1.yaml` and server-side security invariants (no client price authority, secure token storage, server-verified OTP).
3. **Merge Governance:** Production-readiness changes are prepared on dedicated branches and require explicit founder approval before merging to `main` or deploying.

## Consequences
- Focuses immediate engineering effort on shipping a secure, Postgres-backed Phase 1 MVP.
- Eliminates Firebase/Firestore drift in `NENAV-PROF` while keeping customer and professional release cycles independent.
