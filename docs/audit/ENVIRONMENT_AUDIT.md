# NENAV — Environment Audit (Phase 0)

**Date:** 2026-12-01  
**Host OS:** macOS 27.2.1 (Build `26B131`, arm64)

## 1. Installed Toolchains & Runtimes
| Tool | Status | Version |
| :--- | :--- | :--- |
| Go | Installed | `go1.24.0 darwin/arm64` |
| Python (system) | Installed | `Python 3.9.6` |
| Python (algorithms `.venv`) | Installed | `Python 3.14.7` |
| Node.js / npm | Installed | `v24.19.0` / `npm 11.17.0` |
| Flutter / Dart | Installed | `Flutter 3.47.1` / `Dart 3.13.1` |
| Docker | Installed (daemon stopped) | `Docker 29.7.2` (`docker daemon not running`) |
| Git / GitHub CLI | Installed | `git 2.54.0` / `gh 2.100.0` |
| `psql` / `redis-cli` | **Missing locally** | Must run via Docker containers when daemon is up |

## 2. Local Infrastructure Definitions
- `infrastructure/development/docker-compose.yml` defines:
  - `nenav-postgres` (`postgis/postgis:16-3.4`, port `5432`, DB `nenav_core`)
  - `nenav-redis` (`redis:7-alpine`, port `6379`)
- `infrastructure/staging` and `infrastructure/production` exist as directories (contents to be audited by SRE/Ops).
