package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/nenav/nenav/backend/internal/domain/prof"
	"github.com/nenav/nenav/backend/internal/repository"
)

const selectTradeFields = `
	SELECT id, code, name_en, base_hourly_rate, base_half_day_rate, base_full_day_rate, is_active
	FROM trades
`

func scanTrade(row pgx.Row) (*prof.Trade, error) {
	t := &prof.Trade{}
	err := row.Scan(
		&t.ID,
		&t.Code,
		&t.Name,
		&t.BaseHourlyRate,
		&t.BaseHalfDayRate,
		&t.BaseFullDayRate,
		&t.IsActive,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, repository.ErrNotFound
		}
		return nil, err
	}
	return t, nil
}

// GetTradeByID retrieves a trade discipline rate card by UUID.
func (db *DB) GetTradeByID(ctx context.Context, id uuid.UUID) (*prof.Trade, error) {
	query := selectTradeFields + ` WHERE id = $1 AND is_active = TRUE`
	t, err := scanTrade(db.Pool.QueryRow(ctx, query, id))
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, repository.ErrNotFound
		}
		return nil, fmt.Errorf("get trade by id: %w", err)
	}
	return t, nil
}

// GetTradeByCodeOrName retrieves a trade discipline rate card by code or English name.
func (db *DB) GetTradeByCodeOrName(ctx context.Context, codeOrName string) (*prof.Trade, error) {
	trimmed := strings.TrimSpace(codeOrName)
	if trimmed == "" {
		return nil, repository.ErrNotFound
	}
	query := selectTradeFields + ` WHERE is_active = TRUE AND (UPPER(code) = UPPER($1) OR LOWER(name_en) = LOWER($1)) LIMIT 1`
	t, err := scanTrade(db.Pool.QueryRow(ctx, query, trimmed))
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, repository.ErrNotFound
		}
		return nil, fmt.Errorf("get trade by code or name: %w", err)
	}
	return t, nil
}
