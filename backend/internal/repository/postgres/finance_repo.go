package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/nenav/nenav/backend/internal/domain/payment"
	"github.com/nenav/nenav/backend/internal/repository"
)

// CreateRefund persists a refund record into PostgreSQL.
func (db *DB) CreateRefund(ctx context.Context, r *payment.Refund) error {
	if r.ID == uuid.Nil {
		r.ID = uuid.New()
	}
	if r.CreatedAt.IsZero() {
		r.CreatedAt = time.Now()
	}
	_, err := db.Pool.Exec(ctx, `
		INSERT INTO refunds (id, payment_id, booking_id, amount, reason, status, gateway_refund_id, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, NULLIF($7, ''), $8)
	`, r.ID, r.PaymentID, r.BookingID, r.Amount, r.Reason, r.Status, r.GatewayRefundID, r.CreatedAt)
	if err != nil {
		return fmt.Errorf("create refund: %w", err)
	}
	return nil
}

// ListRefundsByBooking returns all refund records associated with a booking.
func (db *DB) ListRefundsByBooking(ctx context.Context, bookingID uuid.UUID) ([]payment.Refund, error) {
	rows, err := db.Pool.Query(ctx, `
		SELECT id, payment_id, booking_id, amount, reason, status, COALESCE(gateway_refund_id, ''), created_at
		FROM refunds
		WHERE booking_id = $1
		ORDER BY created_at DESC
	`, bookingID)
	if err != nil {
		return nil, fmt.Errorf("list refunds: %w", err)
	}
	defer rows.Close()

	var list []payment.Refund
	for rows.Next() {
		var r payment.Refund
		if err := rows.Scan(&r.ID, &r.PaymentID, &r.BookingID, &r.Amount, &r.Reason, &r.Status, &r.GatewayRefundID, &r.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan refund: %w", err)
		}
		list = append(list, r)
	}
	return list, rows.Err()
}

func (db *DB) ensureLedgerAccountTx(ctx context.Context, tx pgx.Tx, ownerType string, ownerID *uuid.UUID) (uuid.UUID, error) {
	var acctID uuid.UUID
	err := tx.QueryRow(ctx, `
		SELECT id
		FROM ledger_accounts
		WHERE owner_type = $1 AND currency = 'INR' AND ((owner_id IS NULL AND $2::uuid IS NULL) OR owner_id = $2::uuid)
		FOR UPDATE
	`, ownerType, ownerID).Scan(&acctID)
	if err == nil {
		return acctID, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, fmt.Errorf("lookup ledger account: %w", err)
	}

	acctID = uuid.New()
	now := time.Now()
	_, err = tx.Exec(ctx, `
		INSERT INTO ledger_accounts (id, owner_type, owner_id, currency, balance_paise, created_at, updated_at)
		VALUES ($1, $2, $3, 'INR', 0, $4, $4)
	`, acctID, ownerType, ownerID, now)
	if err != nil {
		return uuid.Nil, fmt.Errorf("create ledger account: %w", err)
	}
	return acctID, nil
}

// PostDoubleEntry records balanced debit and credit ledger lines atomically in PostgreSQL.
func (db *DB) PostDoubleEntry(ctx context.Context, bookingID *uuid.UUID, idempotencyKey string, debitOwnerType string, debitOwnerID *uuid.UUID, creditOwnerType string, creditOwnerID *uuid.UUID, amountPaise int64, description string) error {
	if amountPaise <= 0 {
		return nil
	}

	tx, err := db.Pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin ledger tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if idempotencyKey != "" {
		var exists bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM ledger_entries WHERE idempotency_key = $1)`, idempotencyKey+"-dr").Scan(&exists); err != nil {
			return fmt.Errorf("check ledger idempotency: %w", err)
		}
		if exists {
			return tx.Commit(ctx)
		}
	}

	debitAcctID, err := db.ensureLedgerAccountTx(ctx, tx, debitOwnerType, debitOwnerID)
	if err != nil {
		return err
	}
	creditAcctID, err := db.ensureLedgerAccountTx(ctx, tx, creditOwnerType, creditOwnerID)
	if err != nil {
		return err
	}

	groupID := uuid.New()
	now := time.Now()
	var drKey, crKey *string
	if idempotencyKey != "" {
		d, c := idempotencyKey+"-dr", idempotencyKey+"-cr"
		drKey, crKey = &d, &c
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO ledger_entries (id, transaction_group_id, account_id, booking_id, entry_type, amount_paise, description, idempotency_key, created_at)
		VALUES ($1, $2, $3, $4, 'debit', $5, $6, $7, $8),
		       ($9, $2, $10, $4, 'credit', $5, $6, $11, $8)
	`, uuid.New(), groupID, debitAcctID, bookingID, amountPaise, description, drKey, now, uuid.New(), creditAcctID, crKey); err != nil {
		return fmt.Errorf("insert ledger entries: %w", err)
	}

	if _, err := tx.Exec(ctx, `UPDATE ledger_accounts SET balance_paise = balance_paise - $1, updated_at = $2 WHERE id = $3`, amountPaise, now, debitAcctID); err != nil {
		return fmt.Errorf("debit ledger account: %w", err)
	}
	if _, err := tx.Exec(ctx, `UPDATE ledger_accounts SET balance_paise = balance_paise + $1, updated_at = $2 WHERE id = $3`, amountPaise, now, creditAcctID); err != nil {
		return fmt.Errorf("credit ledger account: %w", err)
	}

	return tx.Commit(ctx)
}

// ListLedgerEntriesByOwner retrieves an owner's ledger entries and current balance in paise.
func (db *DB) ListLedgerEntriesByOwner(ctx context.Context, ownerType string, ownerID *uuid.UUID) ([]payment.LedgerEntry, int64, error) {
	var acctID uuid.UUID
	var balance int64
	err := db.Pool.QueryRow(ctx, `
		SELECT id, balance_paise
		FROM ledger_accounts
		WHERE owner_type = $1 AND currency = 'INR' AND ((owner_id IS NULL AND $2::uuid IS NULL) OR owner_id = $2::uuid)
	`, ownerType, ownerID).Scan(&acctID, &balance)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return []payment.LedgerEntry{}, 0, nil
		}
		return nil, 0, fmt.Errorf("query ledger account: %w", err)
	}

	rows, err := db.Pool.Query(ctx, `
		SELECT id, transaction_group_id, account_id, booking_id, entry_type, amount_paise, description, COALESCE(idempotency_key, ''), created_at
		FROM ledger_entries
		WHERE account_id = $1
		ORDER BY created_at DESC
		LIMIT 200
	`, acctID)
	if err != nil {
		return nil, 0, fmt.Errorf("list ledger entries: %w", err)
	}
	defer rows.Close()

	entries := make([]payment.LedgerEntry, 0)
	for rows.Next() {
		var e payment.LedgerEntry
		if err := rows.Scan(&e.ID, &e.TransactionGroupID, &e.AccountID, &e.BookingID, &e.EntryType, &e.AmountPaise, &e.Description, &e.IdempotencyKey, &e.CreatedAt); err != nil {
			return nil, 0, fmt.Errorf("scan ledger entry: %w", err)
		}
		entries = append(entries, e)
	}
	return entries, balance, rows.Err()
}

// CreatePayout inserts a worker payout record.
func (db *DB) CreatePayout(ctx context.Context, p *payment.Payout) error {
	if p.ID == uuid.Nil {
		p.ID = uuid.New()
	}
	now := time.Now()
	if p.CreatedAt.IsZero() {
		p.CreatedAt = now
	}
	p.UpdatedAt = now
	_, err := db.Pool.Exec(ctx, `
		INSERT INTO payouts (id, booking_id, prof_id, gross_wage_paise, commission_paise, net_payout_paise, status, hold_reason, release_after, upi_vpa, gateway_payout_id, settled_at, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, NULLIF($8, ''), $9, NULLIF($10, ''), NULLIF($11, ''), $12, $13, $14)
	`, p.ID, p.BookingID, p.ProfID, p.GrossWagePaise, p.CommissionPaise, p.NetPayoutPaise, p.Status, p.HoldReason, p.ReleaseAfter, p.UPIVPA, p.GatewayPayoutID, p.SettledAt, p.CreatedAt, p.UpdatedAt)
	if err != nil {
		return fmt.Errorf("create payout: %w", err)
	}
	return nil
}

func scanPayout(row pgx.Row) (*payment.Payout, error) {
	var p payment.Payout
	err := row.Scan(
		&p.ID, &p.BookingID, &p.ProfID, &p.GrossWagePaise, &p.CommissionPaise,
		&p.NetPayoutPaise, &p.Status, &p.HoldReason, &p.ReleaseAfter,
		&p.UPIVPA, &p.GatewayPayoutID, &p.SettledAt, &p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, repository.ErrNotFound
		}
		return nil, err
	}
	return &p, nil
}

const selectPayoutFields = `
	SELECT id, booking_id, prof_id, gross_wage_paise, commission_paise,
	       net_payout_paise, status, COALESCE(hold_reason, ''), release_after,
	       COALESCE(upi_vpa, ''), COALESCE(gateway_payout_id, ''), settled_at, created_at, updated_at
	FROM payouts
`

// GetPayoutByBookingID fetches the payout record for a booking.
func (db *DB) GetPayoutByBookingID(ctx context.Context, bookingID uuid.UUID) (*payment.Payout, error) {
	p, err := scanPayout(db.Pool.QueryRow(ctx, selectPayoutFields+` WHERE booking_id = $1 ORDER BY created_at DESC LIMIT 1`, bookingID))
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, repository.ErrNotFound
		}
		return nil, fmt.Errorf("get payout by booking id: %w", err)
	}
	return p, nil
}

func (db *DB) queryPayouts(ctx context.Context, query string, args ...any) ([]payment.Payout, error) {
	rows, err := db.Pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list payouts: %w", err)
	}
	defer rows.Close()
	list := make([]payment.Payout, 0)
	for rows.Next() {
		p, err := scanPayout(rows)
		if err != nil {
			return nil, fmt.Errorf("scan payout: %w", err)
		}
		list = append(list, *p)
	}
	return list, rows.Err()
}

// ListPayouts returns all payouts ordered newest first.
func (db *DB) ListPayouts(ctx context.Context) ([]payment.Payout, error) {
	return db.queryPayouts(ctx, selectPayoutFields+` ORDER BY created_at DESC LIMIT 500`)
}

// ListPayoutsByProf returns payouts for a given professional.
func (db *DB) ListPayoutsByProf(ctx context.Context, profID uuid.UUID) ([]payment.Payout, error) {
	return db.queryPayouts(ctx, selectPayoutFields+` WHERE prof_id = $1 ORDER BY created_at DESC`, profID)
}

// ListDuePayouts lists payouts ready for T+1 settlement.
func (db *DB) ListDuePayouts(ctx context.Context, asOf time.Time) ([]payment.Payout, error) {
	return db.queryPayouts(ctx, selectPayoutFields+` WHERE status = 'scheduled' AND release_after <= $1 ORDER BY release_after ASC`, asOf)
}

// UpdatePayout persists payout status transitions.
func (db *DB) UpdatePayout(ctx context.Context, p *payment.Payout) error {
	p.UpdatedAt = time.Now()
	res, err := db.Pool.Exec(ctx, `
		UPDATE payouts
		SET status = $1, hold_reason = NULLIF($2, ''), upi_vpa = NULLIF($3, ''),
		    gateway_payout_id = NULLIF($4, ''), settled_at = $5, updated_at = $6
		WHERE id = $7
	`, p.Status, p.HoldReason, p.UPIVPA, p.GatewayPayoutID, p.SettledAt, p.UpdatedAt, p.ID)
	if err != nil {
		return fmt.Errorf("update payout: %w", err)
	}
	if res.RowsAffected() == 0 {
		return repository.ErrNotFound
	}
	return nil
}

// RecordCancellationFee inserts a cancellation fee or WorkPass waiver record.
func (db *DB) RecordCancellationFee(ctx context.Context, fee *payment.CancellationFee) error {
	if fee.ID == uuid.Nil {
		fee.ID = uuid.New()
	}
	if fee.CreatedAt.IsZero() {
		fee.CreatedAt = time.Now()
	}
	_, err := db.Pool.Exec(ctx, `
		INSERT INTO cancellation_fees (id, booking_id, customer_id, fee_inr, waived_by_workpass, reason, settled, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`, fee.ID, fee.BookingID, fee.CustomerID, fee.FeeINR, fee.WaivedByWorkPass, fee.Reason, fee.Settled, fee.CreatedAt)
	if err != nil {
		return fmt.Errorf("record cancellation fee: %w", err)
	}
	return nil
}
