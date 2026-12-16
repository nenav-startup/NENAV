package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/nenav/nenav/backend/internal/domain/identity"
	"github.com/nenav/nenav/backend/internal/repository"
)

// CreateUser inserts a new user record.
func (db *DB) CreateUser(ctx context.Context, u *identity.User) error {
	if u.ID == uuid.Nil {
		u.ID = uuid.New()
	}
	now := time.Now()
	if u.CreatedAt.IsZero() {
		u.CreatedAt = now
	}
	u.UpdatedAt = now
	if u.PhoneCountryCode == "" {
		u.PhoneCountryCode = "+91"
	}
	if u.Locale == "" {
		u.Locale = "en-IN"
	}
	if u.Role == "" {
		u.Role = identity.RoleUser
	}
	if u.Status == "" {
		u.Status = identity.StatusActive
	}

	query := `
		INSERT INTO users (id, phone, phone_country_code, email, display_name, role, status, locale, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`
	_, err := db.Pool.Exec(ctx, query,
		u.ID,
		u.Phone,
		u.PhoneCountryCode,
		u.Email,
		u.DisplayName,
		u.Role,
		u.Status,
		u.Locale,
		u.CreatedAt,
		u.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("create user: %w", err)
	}
	return nil
}

// GetUserByID fetches a user by UUID.
func (db *DB) GetUserByID(ctx context.Context, id uuid.UUID) (*identity.User, error) {
	query := `
		SELECT id, phone, phone_country_code, email, display_name, role, status, locale, created_at, updated_at
		FROM users
		WHERE id = $1
	`
	u := &identity.User{}
	err := db.Pool.QueryRow(ctx, query, id).Scan(
		&u.ID,
		&u.Phone,
		&u.PhoneCountryCode,
		&u.Email,
		&u.DisplayName,
		&u.Role,
		&u.Status,
		&u.Locale,
		&u.CreatedAt,
		&u.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, repository.ErrNotFound
		}
		return nil, fmt.Errorf("get user by id: %w", err)
	}
	return u, nil
}

// GetUserByPhone fetches a user by country code and phone number.
func (db *DB) GetUserByPhone(ctx context.Context, countryCode, phone string) (*identity.User, error) {
	query := `
		SELECT id, phone, phone_country_code, email, display_name, role, status, locale, created_at, updated_at
		FROM users
		WHERE phone_country_code = $1 AND phone = $2
	`
	u := &identity.User{}
	err := db.Pool.QueryRow(ctx, query, countryCode, phone).Scan(
		&u.ID,
		&u.Phone,
		&u.PhoneCountryCode,
		&u.Email,
		&u.DisplayName,
		&u.Role,
		&u.Status,
		&u.Locale,
		&u.CreatedAt,
		&u.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, repository.ErrNotFound
		}
		return nil, fmt.Errorf("get user by phone: %w", err)
	}
	return u, nil
}

// CreateOTP stores an authentication challenge.
func (db *DB) CreateOTP(ctx context.Context, otp *identity.OTPRequest) error {
	if otp.ID == uuid.Nil {
		otp.ID = uuid.New()
	}
	now := time.Now()
	if otp.CreatedAt.IsZero() {
		otp.CreatedAt = now
	}
	if otp.PhoneCountryCode == "" {
		otp.PhoneCountryCode = "+91"
	}
	if otp.Purpose == "" {
		otp.Purpose = "login"
	}
	if otp.MaxAttempts == 0 {
		otp.MaxAttempts = 3
	}

	query := `
		INSERT INTO otp_requests (id, phone, phone_country_code, otp_hash, purpose, attempts, max_attempts, verified, expires_at, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`
	_, err := db.Pool.Exec(ctx, query,
		otp.ID,
		otp.Phone,
		otp.PhoneCountryCode,
		otp.OTPHash,
		otp.Purpose,
		otp.Attempts,
		otp.MaxAttempts,
		otp.Verified,
		otp.ExpiresAt,
		otp.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("create otp: %w", err)
	}
	return nil
}

// GetLatestOTP retrieves the most recently issued challenge for a phone.
func (db *DB) GetLatestOTP(ctx context.Context, countryCode, phone string) (*identity.OTPRequest, error) {
	query := `
		SELECT id, phone, phone_country_code, otp_hash, purpose, attempts, max_attempts, verified, expires_at, created_at
		FROM otp_requests
		WHERE phone_country_code = $1 AND phone = $2
		ORDER BY created_at DESC
		LIMIT 1
	`
	otp := &identity.OTPRequest{}
	err := db.Pool.QueryRow(ctx, query, countryCode, phone).Scan(
		&otp.ID,
		&otp.Phone,
		&otp.PhoneCountryCode,
		&otp.OTPHash,
		&otp.Purpose,
		&otp.Attempts,
		&otp.MaxAttempts,
		&otp.Verified,
		&otp.ExpiresAt,
		&otp.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, repository.ErrNotFound
		}
		return nil, fmt.Errorf("get latest otp: %w", err)
	}
	return otp, nil
}

// UpdateOTP modifies verification state or attempt counts.
func (db *DB) UpdateOTP(ctx context.Context, otp *identity.OTPRequest) error {
	query := `
		UPDATE otp_requests
		SET attempts = $1, verified = $2, otp_hash = $3, expires_at = $4
		WHERE id = $5
	`
	res, err := db.Pool.Exec(ctx, query,
		otp.Attempts,
		otp.Verified,
		otp.OTPHash,
		otp.ExpiresAt,
		otp.ID,
	)
	if err != nil {
		return fmt.Errorf("update otp: %w", err)
	}
	if res.RowsAffected() == 0 {
		return repository.ErrNotFound
	}
	return nil
}

// CreateSession persists a new session token.
func (db *DB) CreateSession(ctx context.Context, s *identity.Session) error {
	if s.ID == uuid.Nil {
		s.ID = uuid.New()
	}
	if s.CreatedAt.IsZero() {
		s.CreatedAt = time.Now()
	}

	query := `
		INSERT INTO sessions (id, user_id, token_hash, expires_at, revoked_at, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`
	_, err := db.Pool.Exec(ctx, query,
		s.ID,
		s.UserID,
		s.TokenHash,
		s.ExpiresAt,
		s.RevokedAt,
		s.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("create session: %w", err)
	}
	return nil
}

// GetSessionByTokenHash retrieves an active session by SHA-256 token hash.
func (db *DB) GetSessionByTokenHash(ctx context.Context, tokenHash string) (*identity.Session, error) {
	query := `
		SELECT id, user_id, token_hash, expires_at, revoked_at, created_at
		FROM sessions
		WHERE token_hash = $1
	`
	s := &identity.Session{}
	err := db.Pool.QueryRow(ctx, query, tokenHash).Scan(
		&s.ID,
		&s.UserID,
		&s.TokenHash,
		&s.ExpiresAt,
		&s.RevokedAt,
		&s.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, repository.ErrNotFound
		}
		return nil, fmt.Errorf("get session by token hash: %w", err)
	}
	return s, nil
}

// RevokeSession revokes a session by ID.
func (db *DB) RevokeSession(ctx context.Context, id uuid.UUID) error {
	query := `
		UPDATE sessions
		SET revoked_at = NOW()
		WHERE id = $1 AND revoked_at IS NULL
	`
	res, err := db.Pool.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("revoke session: %w", err)
	}
	if res.RowsAffected() == 0 {
		return repository.ErrNotFound
	}
	return nil
}
