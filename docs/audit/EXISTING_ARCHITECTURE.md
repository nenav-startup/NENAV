# NENAV — Existing Architecture Summary (Phase 0)

**Date:** 2026-12-01

## 1. System Topology
- **Primary Core Backend (`backend/`):** Go + Chi modular monolith (`cmd/api`, `internal/app`, `internal/domain/*`, `internal/service/*`, `internal/repository/postgres/*`, `internal/transport/http/*`, `migrations/000001`–`000008`). Non-local environments fail fast if Postgres is unavailable.
- **Secondary Algorithmic Service (`services/algorithms/`):** Python FastAPI service handling candidate ranking (`haversine_km`, trust-badge scoring) and dynamic pricing estimates per `contracts/openapi/algorithms-internal.v1.yaml`.
- **Client Surfaces:**
  - `NENAV-USER`: Flutter mobile app (`customer-app`) + Vite React web app (`customer-web`). Active production-readiness rebuild is in `.worktrees/NENAV-USER-rebuild` (`rebuild/production-readiness`).
  - `NENAV-PROF`: Flutter mobile app (`professional-app`, Firebase/Firestore purged on `feat/remove-firestore-openapi-alignment`). `professional-web` is intentionally dormant for Phase 1.
  - `NENAV-ADMIN`: Vite React SPA (`admin-web`) wired to `/admin/metrics`, `/realtime/stream?channel=admin:marketplace` (SSE), KYC review, dispatch ops, and `PARTIAL_SPLIT` dispute resolution.
  - `NENAV-SUPPORT`: Vite React SPA (`support-portal`) with OTP auth and dispute intake/lookup.
