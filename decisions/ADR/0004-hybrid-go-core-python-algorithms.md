# ADR 0004: Hybrid Backend — Go + Chi Core & Python Algorithms Service

## Status
Accepted (Founder Approved: 2026-11-30)

## Context
NENAV's core marketplace infrastructure (`backend/`) is implemented as a Modular Monolith in Go 1.24 + Chi v5 + PostgreSQL 16/PostGIS + Redis 7 (ADR 0002, ADR 0003). At the same time, NENAV requires algorithmic capabilities for worker-job matching optimization, dynamic pricing/scoring, and workforce scheduling.

## Decision
1. **Primary Core Backend:** Retain **Go + Chi** as the authoritative API Gateway, transactional core, booking state machine, auth/DPDP compliance engine, and payment/escrow ledger.
2. **Secondary Algorithms Layer:** Use **Python** (isolated service/module) specifically for algorithmic workloads (matching optimization, scoring, and future ML/forecasting), communicating with the Go core over well-defined internal contracts.

## Consequences
- Preserves existing Go + Chi investment, ACID Postgres guarantees, and low-latency transactional paths.
- Enables rapid iteration on matching/pricing algorithms in Python's data/ML ecosystem without rewriting core CRUD, auth, or payment ledgers.
