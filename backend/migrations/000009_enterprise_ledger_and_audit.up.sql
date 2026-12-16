-- Migration 000009: Enterprise Double-Entry Ledger, Worker Payouts, Cancellation Fees & Audit Indexes

CREATE TABLE IF NOT EXISTS ledger_accounts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    owner_type VARCHAR(30) NOT NULL CHECK (owner_type IN ('platform', 'escrow', 'worker', 'customer', 'underwriting', 'dispute_reserve')),
    owner_id UUID,
    currency VARCHAR(3) NOT NULL DEFAULT 'INR',
    balance_paise BIGINT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (owner_type, owner_id, currency)
);

CREATE TABLE IF NOT EXISTS ledger_entries (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    transaction_group_id UUID NOT NULL,
    account_id UUID NOT NULL REFERENCES ledger_accounts(id),
    booking_id UUID REFERENCES bookings(id),
    entry_type VARCHAR(10) NOT NULL CHECK (entry_type IN ('debit', 'credit')),
    amount_paise BIGINT NOT NULL CHECK (amount_paise > 0),
    description TEXT NOT NULL,
    idempotency_key VARCHAR(120) UNIQUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_ledger_entries_booking ON ledger_entries(booking_id);
CREATE INDEX IF NOT EXISTS idx_ledger_entries_account ON ledger_entries(account_id, created_at DESC);

CREATE TABLE IF NOT EXISTS payouts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    booking_id UUID NOT NULL REFERENCES bookings(id),
    prof_id UUID NOT NULL REFERENCES prof_profiles(id),
    gross_wage_paise BIGINT NOT NULL,
    commission_paise BIGINT NOT NULL DEFAULT 0,
    net_payout_paise BIGINT NOT NULL,
    status VARCHAR(30) NOT NULL DEFAULT 'scheduled' CHECK (status IN ('scheduled', 'held_48h', 'frozen_dispute', 'processing', 'settled', 'failed')),
    hold_reason VARCHAR(60),
    release_after TIMESTAMPTZ NOT NULL,
    upi_vpa VARCHAR(120),
    gateway_payout_id VARCHAR(120),
    settled_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_payouts_status_release ON payouts(status, release_after);
CREATE INDEX IF NOT EXISTS idx_payouts_prof ON payouts(prof_id, created_at DESC);

ALTER TABLE prof_profiles
    ADD COLUMN IF NOT EXISTS ledger_balance_paise BIGINT NOT NULL DEFAULT 0;

CREATE TABLE IF NOT EXISTS cancellation_fees (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    booking_id UUID NOT NULL REFERENCES bookings(id),
    customer_id UUID NOT NULL REFERENCES users(id),
    fee_inr INTEGER NOT NULL CHECK (fee_inr >= 0),
    waived_by_workpass BOOLEAN NOT NULL DEFAULT FALSE,
    reason VARCHAR(120) NOT NULL,
    settled BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_audit_log_entity ON audit_log(entity_type, entity_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_audit_log_actor ON audit_log(actor_id, created_at DESC);
