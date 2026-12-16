# NENAV — Performance & Load Test Report

**Environment:** Local macOS host, Go Core (`http://127.0.0.1:8080`, `MemoryStore`), Python FastAPI (`http://127.0.0.1:8001`).  
**Target SLA:** Undefined in repo config (measured results reported without invented pass thresholds).

## Measured HTTP Benchmark (`PERF-01` — `GET /api/v1/profs`)
- **Requests:** 60 (`concurrency = 12`)
- **Errors:** `0` (`0.0%`)
- **Average Latency:** `3.53 ms`
- **P50:** `3.36 ms`
- **P90:** `5.06 ms`
- **P95:** `6.20 ms`
- **P99:** `6.50 ms`
- **Throughput:** `2,223.5 RPS`

## Notes
- Staging PostgreSQL/Redis query latency (`PostGIS ST_DWithin`), sustained soak tests, and mobile cold-start/memory profiling on physical devices are **NOT TESTED / BLOCKED** until staging containers and physical devices are provisioned.
