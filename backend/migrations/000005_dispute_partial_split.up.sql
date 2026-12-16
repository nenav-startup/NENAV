-- ==========================================
-- NENAV Migration 005: Dispute PARTIAL_SPLIT Resolution Columns
-- ADR-0006: Supports FULL_REFUND, FULL_RELEASE, and PARTIAL_SPLIT
-- ==========================================

ALTER TABLE disputes
  ADD COLUMN IF NOT EXISTS resolution_outcome VARCHAR(30)
    CHECK (resolution_outcome IN ('FULL_REFUND', 'FULL_RELEASE', 'PARTIAL_SPLIT')),
  ADD COLUMN IF NOT EXISTS customer_refund_paise INT
    CHECK (customer_refund_paise >= 0),
  ADD COLUMN IF NOT EXISTS worker_release_paise INT
    CHECK (worker_release_paise >= 0);
