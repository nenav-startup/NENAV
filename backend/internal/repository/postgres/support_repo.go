package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/nenav/nenav/backend/internal/domain/support"
	"github.com/nenav/nenav/backend/internal/repository"
)

const selectDisputeFields = `
	SELECT id, booking_id, raised_by, reason, description, evidence_urls,
	       status, resolution_notes, resolution_outcome, customer_refund_paise,
	       worker_release_paise, resolved_by, resolved_at, created_at
	FROM disputes
`

func scanDispute(row pgx.Row) (*support.Dispute, error) {
	d := &support.Dispute{}
	var evidenceJSON []byte
	var reason string
	var status string
	var resolutionOutcome *string

	err := row.Scan(
		&d.ID,
		&d.BookingID,
		&d.RaisedBy,
		&reason,
		&d.Description,
		&evidenceJSON,
		&status,
		&d.ResolutionNotes,
		&resolutionOutcome,
		&d.CustomerRefundPaise,
		&d.WorkerReleasePaise,
		&d.ResolvedBy,
		&d.ResolvedAt,
		&d.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, repository.ErrNotFound
		}
		return nil, err
	}
	d.Reason = support.DisputeReason(reason)
	d.Status = support.DisputeStatus(status)
	if resolutionOutcome != nil {
		outcome := support.ResolutionOutcome(*resolutionOutcome)
		d.ResolutionOutcome = &outcome
	}
	if len(evidenceJSON) > 0 {
		if err := json.Unmarshal(evidenceJSON, &d.EvidenceURLs); err != nil {
			return nil, fmt.Errorf("unmarshal dispute evidence_urls: %w", err)
		}
	}
	return d, nil
}

// CreateDispute logs a contested service case.
func (db *DB) CreateDispute(ctx context.Context, d *support.Dispute) error {
	if d.ID == uuid.Nil {
		d.ID = uuid.New()
	}
	if d.CreatedAt.IsZero() {
		d.CreatedAt = time.Now()
	}
	if d.Status == "" {
		d.Status = support.StatusOpen
	}

	evidenceJSON, err := json.Marshal(d.EvidenceURLs)
	if err != nil {
		evidenceJSON = []byte("[]")
	}

	var resolutionOutcome *string
	if d.ResolutionOutcome != nil {
		val := string(*d.ResolutionOutcome)
		resolutionOutcome = &val
	}

	query := `
		INSERT INTO disputes (
			id, booking_id, raised_by, reason, description,
			evidence_urls, status, resolution_notes, resolution_outcome,
			customer_refund_paise, worker_release_paise, resolved_by, resolved_at, created_at
		) VALUES (
			$1, $2, $3, $4, $5,
			$6, $7, $8, $9,
			$10, $11, $12, $13, $14
		)
	`
	_, err = db.Pool.Exec(ctx, query,
		d.ID,
		d.BookingID,
		d.RaisedBy,
		d.Reason,
		d.Description,
		evidenceJSON,
		d.Status,
		d.ResolutionNotes,
		resolutionOutcome,
		d.CustomerRefundPaise,
		d.WorkerReleasePaise,
		d.ResolvedBy,
		d.ResolvedAt,
		d.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("create dispute: %w", err)
	}
	return nil
}

// GetDisputeByID fetches a dispute case by ID.
func (db *DB) GetDisputeByID(ctx context.Context, id uuid.UUID) (*support.Dispute, error) {
	query := selectDisputeFields + ` WHERE id = $1`
	d, err := scanDispute(db.Pool.QueryRow(ctx, query, id))
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, repository.ErrNotFound
		}
		return nil, fmt.Errorf("get dispute by id: %w", err)
	}
	return d, nil
}

// ListDisputes returns all active or historical disputes.
func (db *DB) ListDisputes(ctx context.Context) ([]support.Dispute, error) {
	query := selectDisputeFields + ` ORDER BY created_at DESC`
	rows, err := db.Pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list disputes: %w", err)
	}
	defer rows.Close()

	var list []support.Dispute
	for rows.Next() {
		d, err := scanDispute(rows)
		if err != nil {
			return nil, fmt.Errorf("scan dispute: %w", err)
		}
		list = append(list, *d)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list disputes rows: %w", err)
	}
	return list, nil
}

// UpdateDispute modifies dispute resolution details and status.
func (db *DB) UpdateDispute(ctx context.Context, d *support.Dispute) error {
	evidenceJSON, err := json.Marshal(d.EvidenceURLs)
	if err != nil {
		evidenceJSON = []byte("[]")
	}

	var resolutionOutcome *string
	if d.ResolutionOutcome != nil {
		val := string(*d.ResolutionOutcome)
		resolutionOutcome = &val
	}

	query := `
		UPDATE disputes
		SET reason = $1, description = $2, evidence_urls = $3, status = $4,
		    resolution_notes = $5, resolution_outcome = $6,
		    customer_refund_paise = $7, worker_release_paise = $8,
		    resolved_by = $9, resolved_at = $10
		WHERE id = $11
	`
	res, err := db.Pool.Exec(ctx, query,
		d.Reason,
		d.Description,
		evidenceJSON,
		d.Status,
		d.ResolutionNotes,
		resolutionOutcome,
		d.CustomerRefundPaise,
		d.WorkerReleasePaise,
		d.ResolvedBy,
		d.ResolvedAt,
		d.ID,
	)
	if err != nil {
		return fmt.Errorf("update dispute: %w", err)
	}
	if res.RowsAffected() == 0 {
		return repository.ErrNotFound
	}
	return nil
}
