package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/nenav/nenav/backend/internal/domain/privacy"
	"github.com/nenav/nenav/backend/internal/repository"
)

// RecordConsent inserts an immutable record into the consents table.
func (db *DB) RecordConsent(ctx context.Context, record *privacy.ConsentRecord) error {
	if record.ID == uuid.Nil {
		record.ID = uuid.New()
	}
	if record.CreatedAt.IsZero() {
		record.CreatedAt = time.Now()
	}
	metaJSON, err := json.Marshal(record.Metadata)
	if err != nil {
		metaJSON = []byte("{}")
	}

	query := `
		INSERT INTO consents (id, user_id, purpose, status, notice_version, ip_address, user_agent, metadata, created_at)
		VALUES ($1, $2, $3, $4, $5, NULLIF($6, '')::inet, $7, $8, $9)
	`
	_, err = db.Pool.Exec(ctx, query,
		record.ID,
		record.UserID,
		record.Purpose,
		record.Status,
		record.NoticeVersion,
		record.IPAddress,
		record.UserAgent,
		metaJSON,
		record.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("record consent: %w", err)
	}
	return nil
}

// GetActiveConsents retrieves the latest status for each purpose for the user.
func (db *DB) GetActiveConsents(ctx context.Context, userID uuid.UUID) (map[privacy.ConsentPurpose]bool, error) {
	query := `
		SELECT DISTINCT ON (purpose) purpose, status
		FROM consents
		WHERE user_id = $1
		ORDER BY purpose, created_at DESC
	`
	rows, err := db.Pool.Query(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("get active consents: %w", err)
	}
	defer rows.Close()

	active := make(map[privacy.ConsentPurpose]bool)
	for rows.Next() {
		var purpose string
		var status string
		if err := rows.Scan(&purpose, &status); err != nil {
			return nil, fmt.Errorf("scan active consent: %w", err)
		}
		active[privacy.ConsentPurpose(purpose)] = (status == string(privacy.StatusGranted))
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("get active consents rows: %w", err)
	}
	return active, nil
}

// GetConsentHistory returns all consent history entries for an audit subject.
func (db *DB) GetConsentHistory(ctx context.Context, userID uuid.UUID) ([]privacy.ConsentRecord, error) {
	query := `
		SELECT id, user_id, purpose, status, notice_version, COALESCE(ip_address::text, ''), COALESCE(user_agent, ''), metadata, created_at
		FROM consents
		WHERE user_id = $1
		ORDER BY created_at ASC
	`
	rows, err := db.Pool.Query(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("get consent history: %w", err)
	}
	defer rows.Close()

	var history []privacy.ConsentRecord
	for rows.Next() {
		var c privacy.ConsentRecord
		var metaJSON []byte
		var purpose, status string
		if err := rows.Scan(
			&c.ID,
			&c.UserID,
			&purpose,
			&status,
			&c.NoticeVersion,
			&c.IPAddress,
			&c.UserAgent,
			&metaJSON,
			&c.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan consent record: %w", err)
		}
		c.Purpose = privacy.ConsentPurpose(purpose)
		c.Status = privacy.ConsentStatus(status)
		if len(metaJSON) > 0 {
			if err := json.Unmarshal(metaJSON, &c.Metadata); err != nil {
				return nil, fmt.Errorf("unmarshal consent metadata: %w", err)
			}
		}
		history = append(history, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("get consent history rows: %w", err)
	}
	return history, nil
}

const selectDSRFields = `
	SELECT id, user_id, request_type, status, details, sla_deadline,
	       completed_at, rejection_reason, export_file_url, created_at, updated_at
	FROM data_subject_requests
`

func scanDSR(row pgx.Row) (*privacy.DataSubjectRequest, error) {
	d := &privacy.DataSubjectRequest{}
	var detailsJSON []byte
	var reqType, status string
	err := row.Scan(
		&d.ID,
		&d.UserID,
		&reqType,
		&status,
		&detailsJSON,
		&d.SLADeadline,
		&d.CompletedAt,
		&d.RejectionReason,
		&d.ExportFileURL,
		&d.CreatedAt,
		&d.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, repository.ErrNotFound
		}
		return nil, err
	}
	d.RequestType = privacy.DSRType(reqType)
	d.Status = privacy.DSRStatus(status)
	if len(detailsJSON) > 0 {
		if err := json.Unmarshal(detailsJSON, &d.Details); err != nil {
			return nil, fmt.Errorf("unmarshal dsr details: %w", err)
		}
	}
	return d, nil
}

// CreateDSR creates a new statutory data subject request.
func (db *DB) CreateDSR(ctx context.Context, dsr *privacy.DataSubjectRequest) error {
	if dsr.ID == uuid.Nil {
		dsr.ID = uuid.New()
	}
	now := time.Now()
	if dsr.CreatedAt.IsZero() {
		dsr.CreatedAt = now
	}
	dsr.UpdatedAt = now

	detailsJSON, err := json.Marshal(dsr.Details)
	if err != nil {
		detailsJSON = []byte("{}")
	}

	query := `
		INSERT INTO data_subject_requests (
			id, user_id, request_type, status, details, sla_deadline, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`
	_, err = db.Pool.Exec(ctx, query,
		dsr.ID,
		dsr.UserID,
		dsr.RequestType,
		dsr.Status,
		detailsJSON,
		dsr.SLADeadline,
		dsr.CreatedAt,
		dsr.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("create dsr: %w", err)
	}
	return nil
}

// GetDSRByID fetches a DSR by ID.
func (db *DB) GetDSRByID(ctx context.Context, id uuid.UUID) (*privacy.DataSubjectRequest, error) {
	query := selectDSRFields + ` WHERE id = $1`
	d, err := scanDSR(db.Pool.QueryRow(ctx, query, id))
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, repository.ErrNotFound
		}
		return nil, fmt.Errorf("get dsr by id: %w", err)
	}
	return d, nil
}

// ListDSRsByUser retrieves all DSRs for a specific user.
func (db *DB) ListDSRsByUser(ctx context.Context, userID uuid.UUID) ([]privacy.DataSubjectRequest, error) {
	query := selectDSRFields + ` WHERE user_id = $1 ORDER BY created_at DESC`
	rows, err := db.Pool.Query(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("list dsrs by user: %w", err)
	}
	defer rows.Close()

	var list []privacy.DataSubjectRequest
	for rows.Next() {
		d, err := scanDSR(rows)
		if err != nil {
			return nil, fmt.Errorf("scan dsr: %w", err)
		}
		list = append(list, *d)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list dsrs rows: %w", err)
	}
	return list, nil
}

// ListPendingDSRs retrieves all incomplete DSRs sorted by SLA urgency.
func (db *DB) ListPendingDSRs(ctx context.Context) ([]privacy.DataSubjectRequest, error) {
	query := selectDSRFields + ` WHERE status IN ('pending', 'processing') ORDER BY sla_deadline ASC`
	rows, err := db.Pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list pending dsrs: %w", err)
	}
	defer rows.Close()

	var list []privacy.DataSubjectRequest
	for rows.Next() {
		d, err := scanDSR(rows)
		if err != nil {
			return nil, fmt.Errorf("scan dsr: %w", err)
		}
		list = append(list, *d)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list dsrs rows: %w", err)
	}
	return list, nil
}

// UpdateDSR updates request status, rejection reason, or exported file URL.
func (db *DB) UpdateDSR(ctx context.Context, dsr *privacy.DataSubjectRequest) error {
	dsr.UpdatedAt = time.Now()
	detailsJSON, err := json.Marshal(dsr.Details)
	if err != nil {
		detailsJSON = []byte("{}")
	}

	query := `
		UPDATE data_subject_requests
		SET status = $1, details = $2, completed_at = $3, rejection_reason = $4,
		    export_file_url = $5, updated_at = $6
		WHERE id = $7
	`
	res, err := db.Pool.Exec(ctx, query,
		dsr.Status,
		detailsJSON,
		dsr.CompletedAt,
		dsr.RejectionReason,
		dsr.ExportFileURL,
		dsr.UpdatedAt,
		dsr.ID,
	)
	if err != nil {
		return fmt.Errorf("update dsr: %w", err)
	}
	if res.RowsAffected() == 0 {
		return repository.ErrNotFound
	}
	return nil
}

// AnonymizeUserPII executes permanent PII scrubbing under DPDP Section 12 while maintaining financial integrity.
func (db *DB) AnonymizeUserPII(ctx context.Context, userID uuid.UUID) error {
	tx, err := db.Pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin anonymize tx: %w", err)
	}
	defer tx.Rollback(ctx)

	// Anonymize user table
	userQuery := `
		UPDATE users
		SET phone = 'anon-' || left(id::text, 10),
		    email = NULL,
		    display_name = 'Anonymized Data Subject',
		    status = 'deactivated',
		    updated_at = NOW()
		WHERE id = $1
	`
	if _, err := tx.Exec(ctx, userQuery, userID); err != nil {
		return fmt.Errorf("anonymize user: %w", err)
	}

	// Revoke sessions
	sessionQuery := `
		UPDATE sessions
		SET revoked_at = NOW()
		WHERE user_id = $1 AND revoked_at IS NULL
	`
	if _, err := tx.Exec(ctx, sessionQuery, userID); err != nil {
		return fmt.Errorf("revoke sessions: %w", err)
	}

	// Remove saved customer addresses (PII)
	addrQuery := `DELETE FROM addresses WHERE user_id = $1`
	if _, err := tx.Exec(ctx, addrQuery, userID); err != nil {
		return fmt.Errorf("delete addresses: %w", err)
	}

	return tx.Commit(ctx)
}

const selectGrievanceFields = `
	SELECT id, ticket_number, user_id, subject, description, dpo_name, status,
	       resolution_notes, resolved_at, created_at, updated_at
	FROM grievances
`

func scanGrievance(row pgx.Row) (*privacy.Grievance, error) {
	g := &privacy.Grievance{}
	var status string
	err := row.Scan(
		&g.ID,
		&g.TicketNumber,
		&g.UserID,
		&g.Subject,
		&g.Description,
		&g.DPOName,
		&status,
		&g.ResolutionNotes,
		&g.ResolvedAt,
		&g.CreatedAt,
		&g.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, repository.ErrNotFound
		}
		return nil, err
	}
	g.Status = privacy.GrievanceStatus(status)
	return g, nil
}

// CreateGrievance records a formal DPO complaint.
func (db *DB) CreateGrievance(ctx context.Context, g *privacy.Grievance) error {
	if g.ID == uuid.Nil {
		g.ID = uuid.New()
	}
	now := time.Now()
	if g.CreatedAt.IsZero() {
		g.CreatedAt = now
	}
	g.UpdatedAt = now

	query := `
		INSERT INTO grievances (
			id, ticket_number, user_id, subject, description, dpo_name, status, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`
	_, err := db.Pool.Exec(ctx, query,
		g.ID,
		g.TicketNumber,
		g.UserID,
		g.Subject,
		g.Description,
		g.DPOName,
		g.Status,
		g.CreatedAt,
		g.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("create grievance: %w", err)
	}
	return nil
}

// GetGrievanceByID fetches a grievance by primary key.
func (db *DB) GetGrievanceByID(ctx context.Context, id uuid.UUID) (*privacy.Grievance, error) {
	query := selectGrievanceFields + ` WHERE id = $1`
	g, err := scanGrievance(db.Pool.QueryRow(ctx, query, id))
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, repository.ErrNotFound
		}
		return nil, fmt.Errorf("get grievance by id: %w", err)
	}
	return g, nil
}

// ListGrievancesByUser lists all complaints filed by a user.
func (db *DB) ListGrievancesByUser(ctx context.Context, userID uuid.UUID) ([]privacy.Grievance, error) {
	query := selectGrievanceFields + ` WHERE user_id = $1 ORDER BY created_at DESC`
	rows, err := db.Pool.Query(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("list grievances by user: %w", err)
	}
	defer rows.Close()

	var list []privacy.Grievance
	for rows.Next() {
		g, err := scanGrievance(rows)
		if err != nil {
			return nil, fmt.Errorf("scan grievance: %w", err)
		}
		list = append(list, *g)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list grievances by user rows: %w", err)
	}
	return list, nil
}

// UpdateGrievance updates grievance resolution status and notes.
func (db *DB) UpdateGrievance(ctx context.Context, g *privacy.Grievance) error {
	g.UpdatedAt = time.Now()
	query := `
		UPDATE grievances
		SET status = $1, resolution_notes = $2, resolved_at = $3, updated_at = $4
		WHERE id = $5
	`
	res, err := db.Pool.Exec(ctx, query,
		g.Status,
		g.ResolutionNotes,
		g.ResolvedAt,
		g.UpdatedAt,
		g.ID,
	)
	if err != nil {
		return fmt.Errorf("update grievance: %w", err)
	}
	if res.RowsAffected() == 0 {
		return repository.ErrNotFound
	}
	return nil
}

// PurgeExpiredOTPs permanently deletes expired challenges.
func (db *DB) PurgeExpiredOTPs(ctx context.Context) (int64, error) {
	query := `DELETE FROM otp_requests WHERE expires_at < NOW()`
	res, err := db.Pool.Exec(ctx, query)
	if err != nil {
		return 0, fmt.Errorf("purge expired otps: %w", err)
	}
	return res.RowsAffected(), nil
}

// PurgeExpiredSessions marks expired sessions as revoked.
func (db *DB) PurgeExpiredSessions(ctx context.Context) (int64, error) {
	query := `UPDATE sessions SET revoked_at = NOW() WHERE expires_at < NOW() AND revoked_at IS NULL`
	res, err := db.Pool.Exec(ctx, query)
	if err != nil {
		return 0, fmt.Errorf("purge expired sessions: %w", err)
	}
	return res.RowsAffected(), nil
}

// SaveNominee creates or updates a nominee under Section 14.
func (db *DB) SaveNominee(ctx context.Context, n *privacy.Nominee) error {
	if n.ID == uuid.Nil {
		n.ID = uuid.New()
	}
	now := time.Now()
	if n.CreatedAt.IsZero() {
		n.CreatedAt = now
	}
	n.UpdatedAt = now
	if n.Status == "" {
		n.Status = privacy.NomineeStatusActive
	}

	query := `
		INSERT INTO nominees (id, user_id, nominee_name, relationship, phone, email, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		ON CONFLICT (user_id) DO UPDATE
		SET nominee_name = EXCLUDED.nominee_name,
		    relationship = EXCLUDED.relationship,
		    phone = EXCLUDED.phone,
		    email = EXCLUDED.email,
		    status = EXCLUDED.status,
		    updated_at = EXCLUDED.updated_at
	`
	_, err := db.Pool.Exec(ctx, query,
		n.ID,
		n.UserID,
		n.NomineeName,
		n.Relationship,
		n.Phone,
		n.Email,
		n.Status,
		n.CreatedAt,
		n.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("save nominee: %w", err)
	}
	return nil
}

// GetNomineeByUserID fetches an active nominee designation.
func (db *DB) GetNomineeByUserID(ctx context.Context, userID uuid.UUID) (*privacy.Nominee, error) {
	query := `
		SELECT id, user_id, nominee_name, relationship, phone, email, status, created_at, updated_at
		FROM nominees
		WHERE user_id = $1 AND status = 'active'
	`
	n := &privacy.Nominee{}
	var status string
	err := db.Pool.QueryRow(ctx, query, userID).Scan(
		&n.ID,
		&n.UserID,
		&n.NomineeName,
		&n.Relationship,
		&n.Phone,
		&n.Email,
		&status,
		&n.CreatedAt,
		&n.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, repository.ErrNotFound
		}
		return nil, fmt.Errorf("get nominee by user id: %w", err)
	}
	n.Status = privacy.NomineeStatus(status)
	return n, nil
}

// RevokeNominee revokes a user's active nominee.
func (db *DB) RevokeNominee(ctx context.Context, userID uuid.UUID) error {
	query := `
		UPDATE nominees
		SET status = 'revoked', updated_at = NOW()
		WHERE user_id = $1 AND status = 'active'
	`
	res, err := db.Pool.Exec(ctx, query, userID)
	if err != nil {
		return fmt.Errorf("revoke nominee: %w", err)
	}
	if res.RowsAffected() == 0 {
		return repository.ErrNotFound
	}
	return nil
}

// RecordBreach records a personal data breach under Section 8(6).
func (db *DB) RecordBreach(ctx context.Context, b *privacy.DataBreach) error {
	if b.ID == uuid.Nil {
		b.ID = uuid.New()
	}
	now := time.Now()
	if b.CreatedAt.IsZero() {
		b.CreatedAt = now
	}
	b.UpdatedAt = now
	if b.Status == "" {
		b.Status = privacy.BreachStatusInvestigating
	}
	if b.Severity == "" {
		b.Severity = privacy.BreachSeverityMedium
	}

	query := `
		INSERT INTO data_breaches (
			id, incident_reference, nature_of_breach, affected_count, severity,
			mitigation_taken, reported_to_dpbi_at, notified_principals_at, status, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5,
			$6, $7, $8, $9, $10, $11
		)
	`
	_, err := db.Pool.Exec(ctx, query,
		b.ID,
		b.IncidentReference,
		b.NatureOfBreach,
		b.AffectedCount,
		b.Severity,
		b.MitigationTaken,
		b.ReportedToDPBIAt,
		b.NotifiedPrincipalsAt,
		b.Status,
		b.CreatedAt,
		b.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("record breach: %w", err)
	}
	return nil
}

// ListBreaches returns all security and privacy breach incidents.
func (db *DB) ListBreaches(ctx context.Context) ([]privacy.DataBreach, error) {
	query := `
		SELECT id, incident_reference, nature_of_breach, affected_count, severity,
		       mitigation_taken, reported_to_dpbi_at, notified_principals_at, status, created_at, updated_at
		FROM data_breaches
		ORDER BY created_at DESC
	`
	rows, err := db.Pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list breaches: %w", err)
	}
	defer rows.Close()

	var list []privacy.DataBreach
	for rows.Next() {
		var b privacy.DataBreach
		var severity, status string
		if err := rows.Scan(
			&b.ID,
			&b.IncidentReference,
			&b.NatureOfBreach,
			&b.AffectedCount,
			&severity,
			&b.MitigationTaken,
			&b.ReportedToDPBIAt,
			&b.NotifiedPrincipalsAt,
			&status,
			&b.CreatedAt,
			&b.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan breach: %w", err)
		}
		b.Severity = privacy.BreachSeverity(severity)
		b.Status = privacy.BreachStatus(status)
		list = append(list, b)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list breaches rows: %w", err)
	}
	return list, nil
}

// UpdateBreach updates incident details and reporting milestones.
func (db *DB) UpdateBreach(ctx context.Context, b *privacy.DataBreach) error {
	b.UpdatedAt = time.Now()
	query := `
		UPDATE data_breaches
		SET nature_of_breach = $1, affected_count = $2, severity = $3, mitigation_taken = $4,
		    reported_to_dpbi_at = $5, notified_principals_at = $6, status = $7, updated_at = $8
		WHERE id = $9
	`
	res, err := db.Pool.Exec(ctx, query,
		b.NatureOfBreach,
		b.AffectedCount,
		b.Severity,
		b.MitigationTaken,
		b.ReportedToDPBIAt,
		b.NotifiedPrincipalsAt,
		b.Status,
		b.UpdatedAt,
		b.ID,
	)
	if err != nil {
		return fmt.Errorf("update breach: %w", err)
	}
	if res.RowsAffected() == 0 {
		return repository.ErrNotFound
	}
	return nil
}
