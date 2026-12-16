package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/nenav/nenav/backend/internal/domain/booking"
	"github.com/nenav/nenav/backend/internal/repository"
)

const selectBookingFields = `
	SELECT b.id, b.booking_reference, b.customer_id, b.trade_id,
	       COALESCE(t.name_en, ''), b.assigned_prof_id, b.status, b.duration_type,
	       to_char(b.scheduled_date, 'YYYY-MM-DD'), b.time_slot, b.hours, b.worker_count,
	       b.address_id, COALESCE(a.address_line1, ''), b.job_description, b.checkin_otp,
	       b.quote_breakdown, b.worker_payout, b.payment_status, b.payment_method,
	       b.customer_confirmed_completion, b.prof_confirmed_completion,
	       b.cancelled_at, COALESCE(b.cancellation_reason, ''),
	       b.started_at, b.completed_at, b.created_at, b.updated_at
	FROM bookings b
	LEFT JOIN trades t ON b.trade_id = t.id
	LEFT JOIN addresses a ON b.address_id = a.id
`

func scanBooking(row pgx.Row) (*booking.Booking, error) {
	b := &booking.Booking{}
	var quoteJSON []byte
	var workerPayoutJSON []byte
	var status string
	var durationType string

	err := row.Scan(
		&b.ID,
		&b.BookingReference,
		&b.CustomerID,
		&b.TradeID,
		&b.TradeName,
		&b.AssignedProfID,
		&status,
		&durationType,
		&b.ScheduledDate,
		&b.TimeSlot,
		&b.Hours,
		&b.WorkerCount,
		&b.AddressID,
		&b.AddressLine,
		&b.JobDescription,
		&b.CheckinOTP,
		&quoteJSON,
		&workerPayoutJSON,
		&b.PaymentStatus,
		&b.PaymentMethod,
		&b.CustomerConfirmedCompletion,
		&b.ProfConfirmedCompletion,
		&b.CancelledAt,
		&b.CancellationReason,
		&b.StartedAt,
		&b.CompletedAt,
		&b.CreatedAt,
		&b.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, repository.ErrNotFound
		}
		return nil, err
	}

	b.Status = booking.BookingStatus(status)
	b.DurationType = booking.DurationType(durationType)

	if len(quoteJSON) > 0 {
		if err := json.Unmarshal(quoteJSON, &b.Quote); err != nil {
			return nil, fmt.Errorf("unmarshal booking quote_breakdown: %w", err)
		}
	}
	if len(workerPayoutJSON) > 0 && string(workerPayoutJSON) != "null" {
		var wp booking.WorkerPayoutBreakdown
		if err := json.Unmarshal(workerPayoutJSON, &wp); err != nil {
			return nil, fmt.Errorf("unmarshal booking worker_payout: %w", err)
		}
		b.WorkerPayout = &wp
	}

	return b, nil
}

// CreateBooking inserts a new booking record into PostgreSQL.
func (db *DB) CreateBooking(ctx context.Context, b *booking.Booking) error {
	if b.ID == uuid.Nil {
		b.ID = uuid.New()
	}
	now := time.Now()
	if b.CreatedAt.IsZero() {
		b.CreatedAt = now
	}
	b.UpdatedAt = now

	quoteJSON, err := json.Marshal(b.Quote)
	if err != nil {
		quoteJSON = []byte("{}")
	}

	var workerPayoutJSON []byte
	if b.WorkerPayout != nil {
		if wpBytes, wpErr := json.Marshal(b.WorkerPayout); wpErr == nil {
			workerPayoutJSON = wpBytes
		}
	}

	scheduledDate := b.ScheduledDate
	if scheduledDate == "" {
		scheduledDate = now.Format("2006-01-02")
	}

	query := `
		INSERT INTO bookings (
			id, booking_reference, customer_id, trade_id, assigned_prof_id,
			status, duration_type, scheduled_date, time_slot, hours, worker_count,
			address_id, job_description, checkin_otp, quote_breakdown, worker_payout, payment_status,
			payment_method, customer_confirmed_completion, prof_confirmed_completion,
			cancelled_at, cancellation_reason, started_at, completed_at, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5,
			$6, $7, $8::date, $9, $10, $11,
			$12, $13, $14, $15, $16, $17,
			$18, $19, $20,
			$21, NULLIF($22, ''), $23, $24, $25, $26
		)
	`
	_, err = db.Pool.Exec(ctx, query,
		b.ID,
		b.BookingReference,
		b.CustomerID,
		b.TradeID,
		b.AssignedProfID,
		b.Status,
		b.DurationType,
		scheduledDate,
		b.TimeSlot,
		b.Hours,
		b.WorkerCount,
		b.AddressID,
		b.JobDescription,
		b.CheckinOTP,
		quoteJSON,
		workerPayoutJSON,
		b.PaymentStatus,
		b.PaymentMethod,
		b.CustomerConfirmedCompletion,
		b.ProfConfirmedCompletion,
		b.CancelledAt,
		b.CancellationReason,
		b.StartedAt,
		b.CompletedAt,
		b.CreatedAt,
		b.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("create booking: %w", err)
	}
	return nil
}

// GetBookingByID retrieves a single booking by primary key.
func (db *DB) GetBookingByID(ctx context.Context, id uuid.UUID) (*booking.Booking, error) {
	query := selectBookingFields + ` WHERE b.id = $1`
	b, err := scanBooking(db.Pool.QueryRow(ctx, query, id))
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, repository.ErrNotFound
		}
		return nil, fmt.Errorf("get booking by id: %w", err)
	}
	return b, nil
}

// GetBookingByReference retrieves a booking by its public human reference code.
func (db *DB) GetBookingByReference(ctx context.Context, ref string) (*booking.Booking, error) {
	query := selectBookingFields + ` WHERE b.booking_reference = $1`
	b, err := scanBooking(db.Pool.QueryRow(ctx, query, ref))
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, repository.ErrNotFound
		}
		return nil, fmt.Errorf("get booking by ref: %w", err)
	}
	return b, nil
}

// ListBookingsByCustomer returns all bookings created by a given customer.
func (db *DB) ListBookingsByCustomer(ctx context.Context, customerID uuid.UUID) ([]booking.Booking, error) {
	query := selectBookingFields + ` WHERE b.customer_id = $1 ORDER BY b.created_at DESC`
	rows, err := db.Pool.Query(ctx, query, customerID)
	if err != nil {
		return nil, fmt.Errorf("list bookings by customer: %w", err)
	}
	defer rows.Close()

	var list []booking.Booking
	for rows.Next() {
		b, err := scanBooking(rows)
		if err != nil {
			return nil, fmt.Errorf("scan booking: %w", err)
		}
		list = append(list, *b)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list bookings by customer rows: %w", err)
	}
	return list, nil
}

// ListStuckBookings returns searching bookings older than threshold.
func (db *DB) ListStuckBookings(ctx context.Context, threshold time.Duration) ([]booking.Booking, error) {
	cutoff := time.Now().Add(-threshold)
	query := selectBookingFields + ` WHERE b.status = 'searching' AND b.created_at < $1 ORDER BY b.created_at ASC`
	rows, err := db.Pool.Query(ctx, query, cutoff)
	if err != nil {
		return nil, fmt.Errorf("list stuck bookings: %w", err)
	}
	defer rows.Close()

	var list []booking.Booking
	for rows.Next() {
		b, err := scanBooking(rows)
		if err != nil {
			return nil, fmt.Errorf("scan booking: %w", err)
		}
		list = append(list, *b)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list bookings by customer rows: %w", err)
	}
	return list, nil
}

// ListBookingsByProf returns all bookings assigned to a professional.
func (db *DB) ListBookingsByProf(ctx context.Context, profID uuid.UUID) ([]booking.Booking, error) {
	query := selectBookingFields + ` WHERE b.assigned_prof_id = $1 ORDER BY b.created_at DESC`
	rows, err := db.Pool.Query(ctx, query, profID)
	if err != nil {
		return nil, fmt.Errorf("list bookings by prof: %w", err)
	}
	defer rows.Close()

	var list []booking.Booking
	for rows.Next() {
		b, err := scanBooking(rows)
		if err != nil {
			return nil, fmt.Errorf("scan booking: %w", err)
		}
		list = append(list, *b)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list bookings by customer rows: %w", err)
	}
	return list, nil
}

// ListAllBookings returns all platform bookings ordered by creation date.
func (db *DB) ListAllBookings(ctx context.Context) ([]booking.Booking, error) {
	query := selectBookingFields + ` ORDER BY b.created_at DESC`
	rows, err := db.Pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list all bookings: %w", err)
	}
	defer rows.Close()

	var list []booking.Booking
	for rows.Next() {
		b, err := scanBooking(rows)
		if err != nil {
			return nil, fmt.Errorf("scan booking: %w", err)
		}
		list = append(list, *b)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list bookings by customer rows: %w", err)
	}
	return list, nil
}

// UpdateBooking updates booking mutable state in PostgreSQL.
func (db *DB) UpdateBooking(ctx context.Context, b *booking.Booking) error {
	b.UpdatedAt = time.Now()

	quoteJSON, err := json.Marshal(b.Quote)
	if err != nil {
		quoteJSON = []byte("{}")
	}

	var workerPayoutJSON []byte
	if b.WorkerPayout != nil {
		if wpBytes, wpErr := json.Marshal(b.WorkerPayout); wpErr == nil {
			workerPayoutJSON = wpBytes
		}
	}

	scheduledDate := b.ScheduledDate
	if scheduledDate == "" {
		scheduledDate = time.Now().Format("2006-01-02")
	}

	query := `
		UPDATE bookings
		SET assigned_prof_id = $1, status = $2, duration_type = $3, scheduled_date = $4::date,
		    time_slot = $5, hours = $6, worker_count = $7, address_id = $8,
		    job_description = $9, checkin_otp = $10, quote_breakdown = $11, worker_payout = $12, payment_status = $13,
		    payment_method = $14, customer_confirmed_completion = $15, prof_confirmed_completion = $16,
		    cancelled_at = $17, cancellation_reason = NULLIF($18, ''), started_at = $19,
		    completed_at = $20, updated_at = $21
		WHERE id = $22
	`
	res, err := db.Pool.Exec(ctx, query,
		b.AssignedProfID,
		b.Status,
		b.DurationType,
		scheduledDate,
		b.TimeSlot,
		b.Hours,
		b.WorkerCount,
		b.AddressID,
		b.JobDescription,
		b.CheckinOTP,
		quoteJSON,
		workerPayoutJSON,
		b.PaymentStatus,
		b.PaymentMethod,
		b.CustomerConfirmedCompletion,
		b.ProfConfirmedCompletion,
		b.CancelledAt,
		b.CancellationReason,
		b.StartedAt,
		b.CompletedAt,
		b.UpdatedAt,
		b.ID,
	)
	if err != nil {
		return fmt.Errorf("update booking: %w", err)
	}
	if res.RowsAffected() == 0 {
		return repository.ErrNotFound
	}
	return nil
}

// CompleteBooking atomically marks a booking completed on first completion, computes WorkerPayout,
// and increments the assigned PROF's completed_jobs_count exactly once.
func (db *DB) CompleteBooking(ctx context.Context, bookingID uuid.UUID, completedAt time.Time) (*booking.Booking, bool, error) {
	tx, err := db.Pool.Begin(ctx)
	if err != nil {
		return nil, false, fmt.Errorf("begin complete booking tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	query := selectBookingFields + ` WHERE b.id = $1 FOR UPDATE OF b`
	b, err := scanBooking(tx.QueryRow(ctx, query, bookingID))
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, false, repository.ErrNotFound
		}
		return nil, false, fmt.Errorf("lock booking for completion: %w", err)
	}

	firstCompletion := b.CompletedAt == nil && b.Status != booking.StatusCompleted
	if !firstCompletion {
		if err := tx.Commit(ctx); err != nil {
			return nil, false, fmt.Errorf("commit idempotent complete booking: %w", err)
		}
		return b, false, nil
	}
	if !booking.CanTransition(b.Status, booking.StatusCompleted) {
		return nil, false, fmt.Errorf("%w: cannot complete booking from status %s", booking.ErrInvalidStatusTransition, b.Status)
	}

	if b.AssignedProfID != nil {
		var priorCount int
		err := tx.QueryRow(ctx, `
			UPDATE prof_profiles
			SET completed_jobs_count = completed_jobs_count + 1, updated_at = $1
			WHERE id = $2
			RETURNING completed_jobs_count - 1
		`, completedAt, *b.AssignedProfID).Scan(&priorCount)
		if err == nil {
			payout := booking.CalculateWorkerPayout(b.Quote.BaseWage, b.DurationType, b.Hours, priorCount)
			b.WorkerPayout = &payout
		} else if !errors.Is(err, pgx.ErrNoRows) {
			return nil, false, fmt.Errorf("increment prof completed jobs: %w", err)
		}
	}

	var workerPayoutJSON []byte
	if b.WorkerPayout != nil {
		if wpBytes, wpErr := json.Marshal(b.WorkerPayout); wpErr == nil {
			workerPayoutJSON = wpBytes
		}
	}

	b.Status = booking.StatusCompleted
	b.PaymentStatus = "completed"
	b.CompletedAt = &completedAt
	b.UpdatedAt = completedAt

	_, err = tx.Exec(ctx, `
		UPDATE bookings
		SET status = $1, payment_status = $2, completed_at = $3, worker_payout = $4, updated_at = $5
		WHERE id = $6
	`, b.Status, b.PaymentStatus, b.CompletedAt, workerPayoutJSON, b.UpdatedAt, b.ID)
	if err != nil {
		return nil, false, fmt.Errorf("update completed booking: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, false, fmt.Errorf("commit complete booking: %w", err)
	}
	return b, true, nil
}
