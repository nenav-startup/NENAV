package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/nenav/nenav/backend/internal/repository"
)

// GetAdminMetrics aggregates marketplace KPIs directly from PostgreSQL tables.
func (db *DB) GetAdminMetrics(ctx context.Context) (*repository.AdminMetrics, error) {
	metrics := &repository.AdminMetrics{
		GeneratedAt: time.Now().UTC(),
	}

	userQuery := `
		SELECT
			COUNT(*)::int,
			COUNT(*) FILTER (WHERE status = 'active')::int
		FROM users
	`
	if err := db.Pool.QueryRow(ctx, userQuery).Scan(&metrics.TotalUsers, &metrics.ActiveUsers); err != nil {
		return nil, fmt.Errorf("admin metrics users: %w", err)
	}

	profQuery := `
		SELECT
			COUNT(*)::int,
			COUNT(*) FILTER (WHERE kyc_status = 'verified')::int,
			COUNT(*) FILTER (WHERE is_available = TRUE)::int
		FROM prof_profiles
	`
	if err := db.Pool.QueryRow(ctx, profQuery).Scan(&metrics.TotalProfs, &metrics.VerifiedProfs, &metrics.AvailableProfs); err != nil {
		return nil, fmt.Errorf("admin metrics profs: %w", err)
	}

	bookingQuery := `
		SELECT
			COUNT(*)::int,
			COUNT(*) FILTER (WHERE status IN ('searching', 'assigned', 'en_route', 'arrived', 'in_progress', 'additional_work_pending'))::int,
			COUNT(*) FILTER (WHERE status = 'completed')::int,
			COUNT(*) FILTER (WHERE status = 'cancelled')::int,
			COUNT(*) FILTER (WHERE status = 'disputed')::int
		FROM bookings
	`
	if err := db.Pool.QueryRow(ctx, bookingQuery).Scan(
		&metrics.TotalBookings,
		&metrics.ActiveBookings,
		&metrics.CompletedBookings,
		&metrics.CancelledBookings,
		&metrics.DisputedBookings,
	); err != nil {
		return nil, fmt.Errorf("admin metrics bookings: %w", err)
	}

	paymentQuery := `
		SELECT COALESCE(SUM(amount), 0)::bigint
		FROM payments
		WHERE status IN ('captured', 'escrowed')
	`
	if err := db.Pool.QueryRow(ctx, paymentQuery).Scan(&metrics.TotalRevenueINR); err != nil {
		return nil, fmt.Errorf("admin metrics payments: %w", err)
	}

	disputeQuery := `
		SELECT
			COUNT(*) FILTER (WHERE status IN ('open', 'under_review'))::int,
			COUNT(*) FILTER (WHERE status IN ('resolved', 'dismissed'))::int
		FROM disputes
	`
	if err := db.Pool.QueryRow(ctx, disputeQuery).Scan(&metrics.OpenDisputes, &metrics.ResolvedDisputes); err != nil {
		return nil, fmt.Errorf("admin metrics disputes: %w", err)
	}

	return metrics, nil
}
