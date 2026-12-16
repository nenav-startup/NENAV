# NENAV — Phase 1.7 Database Architecture Audit

**Date:** 2026-12-01  
**Auditor:** Engineering Lead  
**Mode:** Read-only schema & repository inspection (zero source modifications)  
**Targets Inspected:**
1. `backend/migrations/000001*` through `000009*` (both `.up.sql` and `.down.sql`)
2. `backend/internal/repository/store.go`
3. `backend/internal/repository/postgres/*.go`
4. Service callers (`backend/internal/service/booking_service.go`, `payment_service.go`)

---

## 1. Executive Summary: Implemented vs. Partial vs. Missing

| Category | Status | Details |
| :--- | :--- | :--- |
| **Implemented (Postgres)** | Active | `users`, `otp_requests`, `sessions` (`users_repo.go`); `trades` (`trades_repo.go`); `prof_profiles` (`profs_repo.go`); `bookings` (`bookings_repo.go`); `payments` (`payments_repo.go`); `disputes` (`support_repo.go`); `consents`, `data_subject_requests`, `grievances`, `nominees`, `data_breaches` (`privacy_repo.go`); `GetAdminMetrics` (`admin_repo.go`). |
| **Partial / Stubbed** | Incomplete | `addresses` (only `LEFT JOIN` in `bookings_repo.go:27` and `DELETE` in `privacy_repo.go:326`; no CRUD in `Store` or `postgres/`); `privacy_access_logs` (present in `MemoryStore.accessLogs` at `store.go:135`, zero Postgres methods). |
| **Missing (Schema-Only)** | Unimplemented | `audit_log` (`000001:70`), `categories` (`000002:10`), `booking_assignments` (`000002:132`), `job_events` (`000002:146`), `refunds` (`000002:179`), `ratings` (`000002:213`), `workpasses` (`000002:228`), and all of Migration `000009` (`ledger_accounts`, `ledger_entries`, `payouts`, `cancellation_fees`, `prof_profiles.ledger_balance_paise`). |

---

## 2. Prioritized Findings (P0–P4)

### P0 — Critical (Runtime Failures, Data Corruption, Race Conditions)

1. **`bookings.status` CHECK constraint rejects `additional_work_pending` & `AdditionalWork` is not persisted**
   - **Evidence:** `backend/migrations/000002_marketplace.up.sql:92-104` defines `CHECK (status IN ('draft','pending_payment','searching','assigned','en_route','arrived','in_progress','completed','cancelled','disputed'))`, omitting `'additional_work_pending'`.
   - Yet `backend/internal/domain/booking/booking.go:44,150-151` defines `StatusAdditionalWorkPending = "additional_work_pending"` as a valid state transition, and `backend/internal/repository/postgres/admin_repo.go:41` filters on `'additional_work_pending'`. Any `UpdateBooking` setting this status will fail with PostgreSQL CHECK violation (`23514`).
   - Additionally, `booking.AdditionalWork` (`booking.go:126`) and `LocationLat`/`LocationLng`/`LocationUpdatedAt` (`booking.go:127-129`) have no columns in `bookings` and are omitted from `selectBookingFields`, `CreateBooking`, and `UpdateBooking` (`bookings_repo.go:16-168,290-351`).

2. **Missing DB-level locking on `ClaimBooking` and `ConfirmOnlinePayment` / `ConfirmCashPayment`**
   - **Evidence:**
     - `backend/internal/service/booking_service.go:280-301` (`ClaimBooking`) uses an in-process `sync.Mutex` (`s.mu.Lock()`) then executes `GetBookingByID` + `UpdateBooking` (`bookings_repo.go:310-319`, `WHERE id = $22` with no `assigned_prof_id IS NULL` guard, no `version` column, and no `SELECT ... FOR UPDATE`). Under multi-instance deployment, two PROFs can claim the same booking concurrently.
     - `backend/internal/service/payment_service.go:41-82` (`ConfirmOnlinePayment`) and `95-123` (`ConfirmCashPayment`) similarly rely on `s.mu.Lock()` and execute `GetPaymentByBookingID` -> `UpdatePayment` (`payments_repo.go:149-155`, `WHERE id = $10` with no status guard or `FOR UPDATE`) -> `UpdateBooking` / `CompleteBooking` outside a single DB transaction. In `ConfirmCashPayment` (`payment_service.go:105-114`), `UpdatePayment` commits before `CompleteBooking` runs; a failure in `CompleteBooking` leaves `payments.status = 'captured'` while the booking is not completed.
   - *(Positive contrast: `CompleteBooking` in `bookings_repo.go:355-423` properly uses `db.Pool.Begin(ctx)` + `FOR UPDATE OF b` + atomic `UPDATE prof_profiles ... RETURNING`.)*

3. **PostGIS GiST index on `prof_profiles.location` is never populated or used by `SearchPROFs`**
   - **Evidence:**
     - `backend/migrations/000002_marketplace.up.sql:75,248` defines `location GEOMETRY(Point, 4326)` and `CREATE INDEX IF NOT EXISTS idx_prof_profiles_location ON prof_profiles USING GIST (location);`.
     - However, `CreatePROF` (`profs_repo.go:172-203`) and `UpdatePROF` (`profs_repo.go:122-146`) only write `current_latitude` and `current_longitude` and never populate `location` (and there is no trigger to sync it).
     - `SearchPROFs` (`profs_repo.go:240-244`) computes `ST_SetSRID(ST_MakePoint(p.current_longitude::float8, p.current_latitude::float8), 4326)::geography` per row instead of querying `p.location::geography` (or a functional GiST index on geography), forcing a sequential scan.

---

### P1 — High (Financial Integrity, Error Mapping, Missing Indexes on Auth Hot Path)

4. **Missing index and UNIQUE constraint on `sessions.token_hash`**
   - **Evidence:** `backend/migrations/000001_foundation.up.sql:56-65,94-95` creates indexes on `sessions(user_id)` and `sessions(expires_at)` only. `GetSessionByTokenHash` (`users_repo.go:241-246`) queries `WHERE token_hash = $1`, causing a full table scan on every authenticated request.

5. **Unique violations (`23505`) and constraint errors are not mapped**
   - **Evidence:** Across all `backend/internal/repository/postgres/*.go` files, only `pgx.ErrNoRows` -> `repository.ErrNotFound` is mapped. `pgconn.PgError` (e.g., `23505` on `users(phone_country_code, phone)`, `payments(idempotency_key)`, `bookings(booking_reference)`) is never inspected. `CreatePayment` (`payments_repo.go:101-103`) returns a raw wrapped `PgError` instead of `payment.ErrDuplicateIdempotency`.

6. **Money unit & type inconsistency across tables**
   - **Evidence:** `trades` (`000002:29-31`), `payments` (`000002:162`), `refunds` (`000002:183`), and `cancellation_fees` (`000009:56`) store whole **INR** as `INT`. `disputes` (`000005:9-11`) stores **paise** as `INT`. `ledger_accounts` (`000009:8`), `ledger_entries` (`000009:20`), `payouts` (`000009:33-35`), and `prof_profiles.ledger_balance_paise` (`000009:50`) store **paise** as `BIGINT`.

7. **Dangerous `ON DELETE CASCADE` on financial tables**
   - **Evidence:** `backend/migrations/000002_marketplace.up.sql:89,160-161,181-182`: `bookings.customer_id`, `payments.booking_id`, `payments.user_id`, `refunds.payment_id`, and `refunds.booking_id` use `ON DELETE CASCADE`. Deleting a user cascades through bookings, payments, and refunds, destroying financial/tax audit trails. (In contrast, `000009:18,31,54` uses default `NO ACTION`.)

8. **Unbounded `List*` queries without `LIMIT`/pagination**
   - **Evidence:** `ListPROFs` (`profs_repo.go:66-86`), `ListAllBookings` (`bookings_repo.go:267-287`), `ListBookingsByCustomer` (`bookings_repo.go:197-217`), `ListBookingsByProf` (`bookings_repo.go:244-264`), `ListDisputes` (`support_repo.go:136-156`), and `ListBreaches` (`privacy_repo.go:614-654`) fetch all rows with no `LIMIT`/`OFFSET`.

---

### P2 — Medium (DPDP Completeness, Migration Safety, Missing Composite Indexes)

9. **`AnonymizeUserPII` (`privacy_repo.go:294-332`) leaves PII in related tables**
   - **Evidence:** Scrubs `users` (`phone`, `email`, `display_name`, `status`), revokes `sessions`, and deletes `addresses`, but does not scrub/revoke `nominees` (`nominee_name`, `phone`, `email`), `otp_requests` (`phone`), `prof_profiles` (`kyc_document_number`, `current_latitude`, `current_longitude`, `location`), or `consents` (`ip_address`, `user_agent`).

10. **Missing composite/partial indexes for hot queries**
    - **Evidence:**
      - `otp_requests`: `GetLatestOTP` (`users_repo.go:161-167`) filters `(phone_country_code, phone)` and orders by `created_at DESC LIMIT 1`; `idx_otp_phone` (`000001:91`) lacks `created_at DESC`.
      - `bookings`: `ListStuckBookings` (`bookings_repo.go:222`) queries `WHERE b.status = 'searching' AND b.created_at < $1 ORDER BY b.created_at ASC`; lacks a partial/composite index on `(status, created_at)`. `ListBookingsByCustomer` and `ListBookingsByProf` order by `created_at DESC` without composite `(customer_id, created_at DESC)` / `(assigned_prof_id, created_at DESC)` indexes.
      - `prof_profiles`: `SearchPROFs` (`profs_repo.go:235-245`) filters `kyc_status = 'verified' AND is_available = TRUE AND trade_id = $1` and sorts by `rating DESC`; lacks a partial composite index.

11. **`ledger_accounts` nullable `owner_id` uniqueness bug**
    - **Evidence:** `backend/migrations/000009_enterprise_ledger_and_audit.up.sql:6,11`: `owner_id UUID` is nullable (for `platform`, `escrow`, `underwriting`, `dispute_reserve`), and `UNIQUE (owner_type, owner_id, currency)` treats `NULL`s as distinct by default in PostgreSQL, allowing duplicate singleton platform/escrow accounts. Needs `NULLS NOT DISTINCT` (PG 15+) or a partial unique index `WHERE owner_id IS NULL`.

12. **Migration safety & trigger gaps**
    - **Evidence:**
      - `000001_foundation.up.sql:13,39,56,70` omits `IF NOT EXISTS` (unlike `000002`-`000004`).
      - `000001_foundation.down.sql:13-14` runs `DROP EXTENSION IF EXISTS "postgis"; DROP EXTENSION IF EXISTS "uuid-ossp";`, which is unsafe in shared databases.
      - `addresses` (`000002:54`), `ledger_accounts` (`000009:10`), and `payouts` (`000009:43`) have `updated_at` columns without `BEFORE UPDATE` `update_updated_at()` triggers.

---

### P3 / P4 — Low (Index Redundancy, Consistency, Pooling)

13. **Duplicate indexes on `UNIQUE` columns**
    - **Evidence:** `000001:33,86` (`uq_users_phone` + `idx_users_phone`), `000002:88,256` (`booking_reference` UNIQUE + `idx_bookings_ref`), `000002:167,259` (`idempotency_key` UNIQUE + `idx_payments_idempotency`), `000003:59,73` (`ticket_number` UNIQUE + `idx_grievances_ticket`), `000004:23,26` (`uq_user_nominee` + `idx_nominees_user`), `000004:34,48` (`incident_reference` UNIQUE + `idx_breaches_ref`), and overlapping `audit_log` indexes (`000001:97-98` vs `000009:63-64`).

14. **UUID generation & `time.Now()` consistency**
    - **Evidence:** `000001`-`000004` use `uuid_generate_v4()` while `000009` uses `gen_random_uuid()`. Postgres repo methods use `time.Now()` instead of `time.Now().UTC()` (unlike `admin_repo.go:14`).

15. **Connection pooling & context timeouts (Positive + Note)**
    - **Evidence:** `backend/internal/repository/postgres/db.go:29-59` configures `pgxpool` cleanly (`MaxConns`, `MinConns`, `MaxConnLifetime`, `MaxConnIdleTime = 5m`, `HealthCheckPeriod = 30s`, startup `Ping`). Repo methods pass caller `ctx` without enforcing per-query timeouts at the repo layer.
