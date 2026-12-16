package postgres

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/nenav/nenav/backend/internal/domain/audit"
)

// RecordAudit appends an immutable security or administrative audit entry to PostgreSQL.
func (db *DB) RecordAudit(ctx context.Context, rec *audit.Record) error {
	if rec.ID == uuid.Nil {
		rec.ID = uuid.New()
	}
	if rec.CreatedAt.IsZero() {
		rec.CreatedAt = time.Now()
	}
	metaJSON := []byte("{}")
	if rec.Metadata != nil {
		if raw, err := json.Marshal(rec.Metadata); err == nil {
			metaJSON = raw
		}
	}
	_, err := db.Pool.Exec(ctx, `
		INSERT INTO audit_log (id, actor_id, actor_role, action, entity_type, entity_id, metadata, ip_address, request_id, created_at)
		VALUES ($1, $2, NULLIF($3, ''), $4, NULLIF($5, ''), $6, $7, NULLIF($8, '')::inet, NULLIF($9, ''), $10)
	`, rec.ID, rec.ActorID, rec.ActorRole, rec.Action, rec.EntityType, rec.EntityID, metaJSON, rec.IPAddress, rec.RequestID, rec.CreatedAt)
	if err != nil {
		return fmt.Errorf("record audit: %w", err)
	}
	return nil
}

// ListAuditLogs retrieves recent append-only audit events ordered newest first.
func (db *DB) ListAuditLogs(ctx context.Context, limit int) ([]audit.Record, error) {
	if limit <= 0 {
		limit = 100
	}
	rows, err := db.Pool.Query(ctx, `
		SELECT id, actor_id, COALESCE(actor_role, ''), action, COALESCE(entity_type, ''),
		       entity_id, metadata, COALESCE(host(ip_address), ''), COALESCE(request_id, ''), created_at
		FROM audit_log
		ORDER BY created_at DESC
		LIMIT $1
	`, limit)
	if err != nil {
		return nil, fmt.Errorf("list audit logs: %w", err)
	}
	defer rows.Close()

	list := make([]audit.Record, 0)
	for rows.Next() {
		var rec audit.Record
		var metaBytes []byte
		if err := rows.Scan(&rec.ID, &rec.ActorID, &rec.ActorRole, &rec.Action, &rec.EntityType, &rec.EntityID, &metaBytes, &rec.IPAddress, &rec.RequestID, &rec.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan audit log: %w", err)
		}
		if len(metaBytes) > 0 {
			_ = json.Unmarshal(metaBytes, &rec.Metadata)
		}
		list = append(list, rec)
	}
	return list, rows.Err()
}
