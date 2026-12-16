# NENAV — Project Discovery (Phase 0)

**Date:** 2026-12-01  
**Workspace Root:** `/Volumes/NAYAK/NENAV PRICIPAL`  
**Active Root Branch:** `feature/fastapi-algorithms-scaffold` (HEAD `d44b39b`)

## 1. Repository & Monorepo Structure
| Component | Path | Branch / State | Tech Stack |
| :--- | :--- | :--- | :--- |
| **Orchestrator Root** | `.` | `feature/fastapi-algorithms-scaffold` | Docs, Contracts, Infra, Go Backend, Python Algorithms |
| **Core Backend** | `backend/` | Uncommitted Wave 5/6 changes | Go 1.24 + Chi + PostgreSQL/PostGIS |
| **Algorithms Service** | `services/algorithms/` | Untracked in root (`services/`) | Python 3.14 (`.venv`) + FastAPI |
| **Customer App & Web** | `repositories/NENAV-USER/` | Submodule on `main` (active rebuild in `.worktrees/NENAV-USER-rebuild` on `rebuild/production-readiness`) | Flutter 3.47.1 / Dart 3.13.1 (`customer-app`), Vite + React (`customer-web`) |
| **Professional App & Web** | `repositories/NENAV-PROF/` | `feat/remove-firestore-openapi-alignment` | Flutter 3.47.1 (`professional-app`), Dormant scaffold (`professional-web` `.gitkeep` only) |
| **Admin Portal** | `repositories/NENAV-ADMIN/` | `main` (Wave 6 fixes applied) | Vite 8.2.2 + React (`admin-web`) |
| **Support Portal** | `repositories/NENAV-SUPPORT/` | `main` (Wave 6 fixes applied) | Vite 8.4.0 + React (`support-portal`) |
| **Product & Ops Docs** | `repositories/NENAV-PRODUCT-MANAGEMENT/` | `main` | Markdown PRDs, SOPs, Financial Models, Backlog |
| **Legacy Reference** | `nenav 1st copy/` | Static reference folder | Historical docs/specs (do not confuse with active code) |

## 2. Key Contracts & Governance
- **API Contracts:** `contracts/openapi/nenav-api.v1.yaml`, `contracts/openapi/algorithms-internal.v1.yaml`, `contracts/error-codes/ERROR_CODES.md`
- **ADRs:** `decisions/ADR/0002` through `0006` (Modular Go monolith, PostGIS spatial engine, Hybrid Go+Python, Phase 1 MVP scope, Hyderabad ops/finance policies)
- **Ecosystem CI:** `.github/workflows/ecosystem-ci.yml` runs `scripts/validate-ecosystem.sh` and OpenAPI validation.
