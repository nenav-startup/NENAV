-- Revert Migration 005: Remove PARTIAL_SPLIT columns from disputes
ALTER TABLE disputes
  DROP COLUMN IF EXISTS worker_release_paise,
  DROP COLUMN IF EXISTS customer_refund_paise,
  DROP COLUMN IF EXISTS resolution_outcome;
