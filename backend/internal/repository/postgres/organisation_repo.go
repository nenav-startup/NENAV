package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/nenav/nenav/backend/internal/domain/organisation"
	"github.com/nenav/nenav/backend/internal/repository"
)

func (db *DB) CreateOrganisation(ctx context.Context, org *organisation.Organisation) error {
	if org.ID == uuid.Nil {
		org.ID = uuid.New()
	}
	now := time.Now()
	if org.CreatedAt.IsZero() {
		org.CreatedAt = now
	}
	org.UpdatedAt = now
	if org.KYCStatus == "" {
		org.KYCStatus = "pending"
	}
	if org.Status == "" {
		org.Status = "active"
	}
	_, err := db.Pool.Exec(ctx, `
		INSERT INTO organisations (id, name, org_type, legal_name, gstin, kyc_status, status, created_at, updated_at)
		VALUES ($1, $2, $3, NULLIF($4, ''), NULLIF($5, ''), $6, $7, $8, $9)
	`, org.ID, org.Name, org.OrgType, org.LegalName, org.GSTIN, org.KYCStatus, org.Status, org.CreatedAt, org.UpdatedAt)
	if err != nil {
		return fmt.Errorf("create organisation: %w", err)
	}
	return nil
}

func (db *DB) GetOrganisationByID(ctx context.Context, id uuid.UUID) (*organisation.Organisation, error) {
	var o organisation.Organisation
	var orgType string
	err := db.Pool.QueryRow(ctx, `
		SELECT id, name, org_type, COALESCE(legal_name, ''), COALESCE(gstin, ''), kyc_status, status, created_at, updated_at
		FROM organisations WHERE id = $1
	`, id).Scan(&o.ID, &o.Name, &orgType, &o.LegalName, &o.GSTIN, &o.KYCStatus, &o.Status, &o.CreatedAt, &o.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, repository.ErrNotFound
		}
		return nil, fmt.Errorf("get organisation: %w", err)
	}
	o.OrgType = organisation.OrgType(orgType)
	return &o, nil
}

func (db *DB) queryOrganisations(ctx context.Context, query string, args ...any) ([]organisation.Organisation, error) {
	rows, err := db.Pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list organisations: %w", err)
	}
	defer rows.Close()
	list := make([]organisation.Organisation, 0)
	for rows.Next() {
		var o organisation.Organisation
		var orgType string
		if err := rows.Scan(&o.ID, &o.Name, &orgType, &o.LegalName, &o.GSTIN, &o.KYCStatus, &o.Status, &o.CreatedAt, &o.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan organisation: %w", err)
		}
		o.OrgType = organisation.OrgType(orgType)
		list = append(list, o)
	}
	return list, rows.Err()
}

func (db *DB) ListOrganisationsByUser(ctx context.Context, userID uuid.UUID) ([]organisation.Organisation, error) {
	return db.queryOrganisations(ctx, `
		SELECT o.id, o.name, o.org_type, COALESCE(o.legal_name, ''), COALESCE(o.gstin, ''), o.kyc_status, o.status, o.created_at, o.updated_at
		FROM organisations o
		INNER JOIN organisation_memberships m ON m.organisation_id = o.id
		WHERE m.user_id = $1 AND m.status = 'active'
		ORDER BY o.created_at DESC
	`, userID)
}

func (db *DB) ListAllOrganisations(ctx context.Context) ([]organisation.Organisation, error) {
	return db.queryOrganisations(ctx, `
		SELECT id, name, org_type, COALESCE(legal_name, ''), COALESCE(gstin, ''), kyc_status, status, created_at, updated_at
		FROM organisations ORDER BY created_at DESC
	`)
}

func (db *DB) CreateBranch(ctx context.Context, br *organisation.Branch) error {
	if br.ID == uuid.Nil {
		br.ID = uuid.New()
	}
	if br.CreatedAt.IsZero() {
		br.CreatedAt = time.Now()
	}
	if br.City == "" {
		br.City = "Hyderabad"
	}
	_, err := db.Pool.Exec(ctx, `
		INSERT INTO organisation_branches (id, organisation_id, name, city, address_line, latitude, longitude, is_active, created_at)
		VALUES ($1, $2, $3, $4, NULLIF($5, ''), $6, $7, $8, $9)
	`, br.ID, br.OrganisationID, br.Name, br.City, br.AddressLine, br.Latitude, br.Longitude, br.IsActive, br.CreatedAt)
	if err != nil {
		return fmt.Errorf("create branch: %w", err)
	}
	return nil
}

func (db *DB) ListBranchesByOrg(ctx context.Context, orgID uuid.UUID) ([]organisation.Branch, error) {
	rows, err := db.Pool.Query(ctx, `
		SELECT id, organisation_id, name, city, COALESCE(address_line, ''), latitude, longitude, is_active, created_at
		FROM organisation_branches WHERE organisation_id = $1 ORDER BY created_at ASC
	`, orgID)
	if err != nil {
		return nil, fmt.Errorf("list branches: %w", err)
	}
	defer rows.Close()
	list := make([]organisation.Branch, 0)
	for rows.Next() {
		var b organisation.Branch
		if err := rows.Scan(&b.ID, &b.OrganisationID, &b.Name, &b.City, &b.AddressLine, &b.Latitude, &b.Longitude, &b.IsActive, &b.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan branch: %w", err)
		}
		list = append(list, b)
	}
	return list, rows.Err()
}

func (db *DB) AddMembership(ctx context.Context, mem *organisation.Membership) error {
	if mem.ID == uuid.Nil {
		mem.ID = uuid.New()
	}
	now := time.Now()
	if mem.CreatedAt.IsZero() {
		mem.CreatedAt = now
	}
	mem.UpdatedAt = now
	if mem.Status == "" {
		mem.Status = "active"
	}
	_, err := db.Pool.Exec(ctx, `
		INSERT INTO organisation_memberships (id, organisation_id, branch_id, user_id, role, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		ON CONFLICT (organisation_id, user_id) DO UPDATE SET branch_id = EXCLUDED.branch_id, role = EXCLUDED.role, status = EXCLUDED.status, updated_at = EXCLUDED.updated_at
	`, mem.ID, mem.OrganisationID, mem.BranchID, mem.UserID, mem.Role, mem.Status, mem.CreatedAt, mem.UpdatedAt)
	if err != nil {
		return fmt.Errorf("add membership: %w", err)
	}
	return nil
}

func (db *DB) GetMembership(ctx context.Context, orgID, userID uuid.UUID) (*organisation.Membership, error) {
	var m organisation.Membership
	var role string
	err := db.Pool.QueryRow(ctx, `
		SELECT id, organisation_id, branch_id, user_id, role, status, created_at, updated_at
		FROM organisation_memberships WHERE organisation_id = $1 AND user_id = $2 AND status = 'active'
	`, orgID, userID).Scan(&m.ID, &m.OrganisationID, &m.BranchID, &m.UserID, &role, &m.Status, &m.CreatedAt, &m.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, repository.ErrNotFound
		}
		return nil, fmt.Errorf("get membership: %w", err)
	}
	m.Role = organisation.OrgRole(role)
	return &m, nil
}

func (db *DB) ListMembershipsByOrg(ctx context.Context, orgID uuid.UUID) ([]organisation.Membership, error) {
	rows, err := db.Pool.Query(ctx, `
		SELECT id, organisation_id, branch_id, user_id, role, status, created_at, updated_at
		FROM organisation_memberships WHERE organisation_id = $1 ORDER BY created_at ASC
	`, orgID)
	if err != nil {
		return nil, fmt.Errorf("list memberships: %w", err)
	}
	defer rows.Close()
	list := make([]organisation.Membership, 0)
	for rows.Next() {
		var m organisation.Membership
		var role string
		if err := rows.Scan(&m.ID, &m.OrganisationID, &m.BranchID, &m.UserID, &role, &m.Status, &m.CreatedAt, &m.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan membership: %w", err)
		}
		m.Role = organisation.OrgRole(role)
		list = append(list, m)
	}
	return list, rows.Err()
}
