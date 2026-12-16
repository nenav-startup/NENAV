-- ==========================================
-- NENAV Migration 008: Persist WorkerPayout on Bookings
-- Stores 10-job graduation payout breakdown as JSONB on bookings.
-- ==========================================

ALTER TABLE bookings
  ADD COLUMN IF NOT EXISTS worker_payout JSONB;
