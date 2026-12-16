package payment

import (
	"time"

	"github.com/google/uuid"
)

const (
	OwnerPlatform       = "platform"
	OwnerEscrow         = "escrow"
	OwnerWorker         = "worker"
	OwnerCustomer       = "customer"
	OwnerUnderwriting   = "underwriting"
	OwnerDisputeReserve = "dispute_reserve"

	EntryDebit  = "debit"
	EntryCredit = "credit"

	PayoutScheduled     = "scheduled"
	PayoutHeld48h       = "held_48h"
	PayoutFrozenDispute = "frozen_dispute"
	PayoutProcessing    = "processing"
	PayoutSettled       = "settled"
	PayoutFailed        = "failed"
)

// LedgerAccount tracks balance in paise for a platform, escrow, customer, or worker account.
type LedgerAccount struct {
	ID           uuid.UUID  `json:"id"`
	OwnerType    string     `json:"owner_type"`
	OwnerID      *uuid.UUID `json:"owner_id,omitempty"`
	Currency     string     `json:"currency"`
	BalancePaise int64      `json:"balance_paise"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

// LedgerEntry records an immutable debit or credit line inside a balanced transaction group.
type LedgerEntry struct {
	ID                 uuid.UUID  `json:"id"`
	TransactionGroupID uuid.UUID  `json:"transaction_group_id"`
	AccountID          uuid.UUID  `json:"account_id"`
	BookingID          *uuid.UUID `json:"booking_id,omitempty"`
	EntryType          string     `json:"entry_type"`
	AmountPaise        int64      `json:"amount_paise"`
	Description        string     `json:"description"`
	IdempotencyKey     string     `json:"idempotency_key,omitempty"`
	CreatedAt          time.Time  `json:"created_at"`
}

// Payout represents a worker net payout scheduled for T+1 settlement.
type Payout struct {
	ID              uuid.UUID  `json:"id"`
	BookingID       uuid.UUID  `json:"booking_id"`
	ProfID          uuid.UUID  `json:"prof_id"`
	GrossWagePaise  int64      `json:"gross_wage_paise"`
	CommissionPaise int64      `json:"commission_paise"`
	NetPayoutPaise  int64      `json:"net_payout_paise"`
	Status          string     `json:"status"`
	HoldReason      string     `json:"hold_reason,omitempty"`
	ReleaseAfter    time.Time  `json:"release_after"`
	UPIVPA          string     `json:"upi_vpa,omitempty"`
	GatewayPayoutID string     `json:"gateway_payout_id,omitempty"`
	SettledAt       *time.Time `json:"settled_at,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

// CancellationFee records an ADR-0006 cancellation fee assessment or WorkPass waiver.
type CancellationFee struct {
	ID               uuid.UUID `json:"id"`
	BookingID        uuid.UUID `json:"booking_id"`
	CustomerID       uuid.UUID `json:"customer_id"`
	FeeINR           int       `json:"fee_inr"`
	WaivedByWorkPass bool      `json:"waived_by_workpass"`
	Reason           string    `json:"reason"`
	Settled          bool      `json:"settled"`
	CreatedAt        time.Time `json:"created_at"`
}
