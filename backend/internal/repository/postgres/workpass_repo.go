package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/nenav/nenav/backend/internal/domain/booking"
	"github.com/nenav/nenav/backend/internal/repository"
)

// CreateWorkPass stores a customer WorkPass subscription in PostgreSQL.
func (db *DB) CreateWorkPass(ctx context.Context, wp *booking.WorkPass) error {
	if wp.ID == uuid.Nil {
		wp.ID = uuid.New()
	}
	if wp.CreatedAt.IsZero() {
		wp.CreatedAt = time.Now()
	}
	_, err := db.Pool.Exec(ctx, `
		INSERT INTO workpasses (id, user_id, prof_id, trade_id, plan_type, status, starts_at, expires_at, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7::date, $8::date, $9)
	`, wp.ID, wp.UserID, wp.ProfID, wp.TradeID, wp.PlanType, wp.Status, wp.StartsAt.Format("2006-01-02"), wp.ExpiresAt.Format("2006-01-02"), wp.CreatedAt)
	if err != nil {
		return fmt.Errorf("create workpass: %w", err)
	}
	return nil
}

// GetActiveWorkPassByUser fetches an active, unexpired WorkPass for a customer.
func (db *DB) GetActiveWorkPassByUser(ctx context.Context, userID uuid.UUID) (*booking.WorkPass, error) {
	var wp booking.WorkPass
	err := db.Pool.QueryRow(ctx, `
		SELECT id, user_id, prof_id, trade_id, plan_type, status, starts_at, expires_at, created_at
		FROM workpasses
		WHERE user_id = $1 AND status = 'active' AND expires_at >= CURRENT_DATE
		ORDER BY created_at DESC
		LIMIT 1
	`, userID).Scan(&wp.ID, &wp.UserID, &wp.ProfID, &wp.TradeID, &wp.PlanType, &wp.Status, &wp.StartsAt, &wp.ExpiresAt, &wp.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, repository.ErrNotFound
		}
		return nil, fmt.Errorf("get active workpass: %w", err)
	}
	return &wp, nil
}

// ListWorkPassesByUser returns all WorkPasses owned by a user.
func (db *DB) ListWorkPassesByUser(ctx context.Context, userID uuid.UUID) ([]booking.WorkPass, error) {
	rows, err := db.Pool.Query(ctx, `
		SELECT id, user_id, prof_id, trade_id, plan_type, status, starts_at, expires_at, created_at
		FROM workpasses
		WHERE user_id = $1
		ORDER BY created_at DESC
	`, userID)
	if err != nil {
		return nil, fmt.Errorf("list workpasses: %w", err)
	}
	defer rows.Close()

	list := make([]booking.WorkPass, 0)
	for rows.Next() {
		var wp booking.WorkPass
		if err := rows.Scan(&wp.ID, &wp.UserID, &wp.ProfID, &wp.TradeID, &wp.PlanType, &wp.Status, &wp.StartsAt, &wp.ExpiresAt, &wp.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan workpass: %w", err)
		}
		list = append(list, wp)
	}
	return list, rows.Err()
}

// UpdateWorkPass persists WorkPass status changes.
func (db *DB) UpdateWorkPass(ctx context.Context, wp *booking.WorkPass) error {
	res, err := db.Pool.Exec(ctx, `UPDATE workpasses SET status = $1 WHERE id = $2`, wp.Status, wp.ID)
	if err != nil {
		return fmt.Errorf("update workpass: %w", err)
	}
	if res.RowsAffected() == 0 {
		return repository.ErrNotFound
	}
	return nil
}
