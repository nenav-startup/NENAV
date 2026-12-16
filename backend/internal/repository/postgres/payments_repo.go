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

const selectPaymentFields = `
	SELECT id, booking_id, user_id, amount, currency, method, status,
	       COALESCE(idempotency_key, ''), COALESCE(gateway_order_id, ''),
	       COALESCE(gateway_payment_id, ''), cash_customer_confirmed,
	       cash_prof_confirmed, created_at, updated_at
	FROM payments
`

func scanPayment(row pgx.Row) (*payment.Payment, error) {
	p := &payment.Payment{}
	var method string
	var status string
	err := row.Scan(
		&p.ID,
		&p.BookingID,
		&p.UserID,
		&p.Amount,
		&p.Currency,
		&method,
		&status,
		&p.IdempotencyKey,
		&p.GatewayOrderID,
		&p.GatewayPaymentID,
		&p.CashCustomerConfirmed,
		&p.CashProfConfirmed,
		&p.CreatedAt,
		&p.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, repository.ErrNotFound
		}
		return nil, err
	}
	p.Method = payment.PaymentMethod(method)
	p.Status = payment.PaymentStatus(status)
	return p, nil
}

// CreatePayment stores an initialized or escrowed payment intent.
func (db *DB) CreatePayment(ctx context.Context, p *payment.Payment) error {
	if p.ID == uuid.Nil {
		p.ID = uuid.New()
	}
	now := time.Now()
	if p.CreatedAt.IsZero() {
		p.CreatedAt = now
	}
	p.UpdatedAt = now
	if p.Currency == "" {
		p.Currency = "INR"
	}
	if p.Method == "" {
		p.Method = payment.MethodUPI
	}
	if p.Status == "" {
		p.Status = payment.StatusPending
	}

	query := `
		INSERT INTO payments (
			id, booking_id, user_id, amount, currency, method, status,
			idempotency_key, gateway_order_id, gateway_payment_id,
			cash_customer_confirmed, cash_prof_confirmed, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7,
			NULLIF($8, ''), NULLIF($9, ''), NULLIF($10, ''),
			$11, $12, $13, $14
		)
	`
	_, err := db.Pool.Exec(ctx, query,
		p.ID,
		p.BookingID,
		p.UserID,
		p.Amount,
		p.Currency,
		p.Method,
		p.Status,
		p.IdempotencyKey,
		p.GatewayOrderID,
		p.GatewayPaymentID,
		p.CashCustomerConfirmed,
		p.CashProfConfirmed,
		p.CreatedAt,
		p.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("create payment: %w", err)
	}
	return nil
}

// GetPaymentByID fetches a payment transaction by primary UUID.
func (db *DB) GetPaymentByID(ctx context.Context, id uuid.UUID) (*payment.Payment, error) {
	query := selectPaymentFields + ` WHERE id = $1`
	p, err := scanPayment(db.Pool.QueryRow(ctx, query, id))
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, repository.ErrNotFound
		}
		return nil, fmt.Errorf("get payment by id: %w", err)
	}
	return p, nil
}

// GetPaymentByBookingID retrieves the payment record associated with a booking.
func (db *DB) GetPaymentByBookingID(ctx context.Context, bookingID uuid.UUID) (*payment.Payment, error) {
	query := selectPaymentFields + ` WHERE booking_id = $1 ORDER BY created_at DESC LIMIT 1`
	p, err := scanPayment(db.Pool.QueryRow(ctx, query, bookingID))
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, repository.ErrNotFound
		}
		return nil, fmt.Errorf("get payment by booking id: %w", err)
	}
	return p, nil
}

// GetPaymentByIdempotency checks for an existing payment with the same idempotency key.
func (db *DB) GetPaymentByIdempotency(ctx context.Context, key string) (*payment.Payment, error) {
	query := selectPaymentFields + ` WHERE idempotency_key = $1`
	p, err := scanPayment(db.Pool.QueryRow(ctx, query, key))
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, repository.ErrNotFound
		}
		return nil, fmt.Errorf("get payment by idempotency key: %w", err)
	}
	return p, nil
}

// UpdatePayment modifies transaction status, gateway IDs, or cash confirmations.
func (db *DB) UpdatePayment(ctx context.Context, p *payment.Payment) error {
	p.UpdatedAt = time.Now()
	query := `
		UPDATE payments
		SET amount = $1, currency = $2, method = $3, status = $4,
		    gateway_order_id = NULLIF($5, ''), gateway_payment_id = NULLIF($6, ''),
		    cash_customer_confirmed = $7, cash_prof_confirmed = $8, updated_at = $9
		WHERE id = $10
	`
	res, err := db.Pool.Exec(ctx, query,
		p.Amount,
		p.Currency,
		p.Method,
		p.Status,
		p.GatewayOrderID,
		p.GatewayPaymentID,
		p.CashCustomerConfirmed,
		p.CashProfConfirmed,
		p.UpdatedAt,
		p.ID,
	)
	if err != nil {
		return fmt.Errorf("update payment: %w", err)
	}
	if res.RowsAffected() == 0 {
		return repository.ErrNotFound
	}
	return nil
}
