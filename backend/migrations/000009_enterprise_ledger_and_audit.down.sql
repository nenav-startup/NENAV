DROP INDEX IF EXISTS idx_audit_log_actor;
DROP INDEX IF EXISTS idx_audit_log_entity;
DROP TABLE IF EXISTS cancellation_fees;
ALTER TABLE prof_profiles DROP COLUMN IF EXISTS ledger_balance_paise;
DROP TABLE IF EXISTS payouts;
DROP TABLE IF EXISTS ledger_entries;
DROP TABLE IF EXISTS ledger_accounts;
