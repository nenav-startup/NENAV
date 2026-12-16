-- Revert Migration 008: Remove worker_payout from bookings
ALTER TABLE bookings
  DROP COLUMN IF EXISTS worker_payout;
