package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/nenav/nenav/backend/internal/domain/prof"
	"github.com/nenav/nenav/backend/internal/repository"
)

const selectProfFields = `
	SELECT p.id, p.user_id, COALESCE(u.display_name, ''), COALESCE(u.phone, ''),
	       COALESCE(p.trade_id, '00000000-0000-0000-0000-000000000000'::uuid),
	       COALESCE(t.name_en, ''), p.kyc_status, p.experience_years,
	       p.rating::float8, p.total_reviews, p.total_jobs, p.completed_jobs_count, p.is_available,
	       COALESCE(p.current_latitude::float8, 0.0), COALESCE(p.current_longitude::float8, 0.0),
	       p.badge_police_verified, p.badge_skill_certified, p.badge_nenav_pro,
	       p.created_at, p.updated_at
	FROM prof_profiles p
	LEFT JOIN users u ON p.user_id = u.id
	LEFT JOIN trades t ON p.trade_id = t.id
`

func scanProf(row pgx.Row) (*prof.ProfProfile, error) {
	p := &prof.ProfProfile{}
	var tradeID uuid.UUID
	var kycStatus string
	err := row.Scan(
		&p.ID,
		&p.UserID,
		&p.Name,
		&p.Phone,
		&tradeID,
		&p.TradeName,
		&kycStatus,
		&p.ExperienceYears,
		&p.Rating,
		&p.TotalReviews,
		&p.TotalJobs,
		&p.CompletedJobsCount,
		&p.IsAvailable,
		&p.Latitude,
		&p.Longitude,
		&p.BadgePoliceVerified,
		&p.BadgeSkillCertified,
		&p.BadgeNenavPro,
		&p.CreatedAt,
		&p.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, repository.ErrNotFound
		}
		return nil, err
	}
	p.TradeID = tradeID
	p.KYCStatus = prof.KYCStatus(kycStatus)
	return p, nil
}

// ListPROFs returns all registered professional profiles.
func (db *DB) ListPROFs(ctx context.Context) ([]prof.ProfProfile, error) {
	query := selectProfFields + ` ORDER BY p.rating DESC`
	rows, err := db.Pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list profs: %w", err)
	}
	defer rows.Close()

	var list []prof.ProfProfile
	for rows.Next() {
		p, err := scanProf(rows)
		if err != nil {
			return nil, fmt.Errorf("scan prof: %w", err)
		}
		list = append(list, *p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list profs rows: %w", err)
	}
	return list, nil
}

// GetPROFByID fetches a professional by their profile UUID.
func (db *DB) GetPROFByID(ctx context.Context, id uuid.UUID) (*prof.ProfProfile, error) {
	query := selectProfFields + ` WHERE p.id = $1`
	p, err := scanProf(db.Pool.QueryRow(ctx, query, id))
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, repository.ErrNotFound
		}
		return nil, fmt.Errorf("get prof by id: %w", err)
	}
	return p, nil
}

// GetPROFByUserID fetches a professional profile by user UUID.
func (db *DB) GetPROFByUserID(ctx context.Context, userID uuid.UUID) (*prof.ProfProfile, error) {
	query := selectProfFields + ` WHERE p.user_id = $1`
	p, err := scanProf(db.Pool.QueryRow(ctx, query, userID))
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, repository.ErrNotFound
		}
		return nil, fmt.Errorf("get prof by user id: %w", err)
	}
	return p, nil
}

// UpdatePROF updates professional details and state.
func (db *DB) UpdatePROF(ctx context.Context, p *prof.ProfProfile) error {
	p.UpdatedAt = time.Now()
	var tradeID *uuid.UUID
	if p.TradeID != uuid.Nil {
		tradeID = &p.TradeID
	}

	query := `
		UPDATE prof_profiles
		SET trade_id = $1, kyc_status = $2, experience_years = $3, rating = $4,
		    total_reviews = $5, total_jobs = $6, completed_jobs_count = $7, is_available = $8,
		    current_latitude = $9, current_longitude = $10, badge_police_verified = $11,
		    badge_skill_certified = $12, badge_nenav_pro = $13, updated_at = $14
		WHERE id = $15
	`
	res, err := db.Pool.Exec(ctx, query,
		tradeID,
		p.KYCStatus,
		p.ExperienceYears,
		p.Rating,
		p.TotalReviews,
		p.TotalJobs,
		p.CompletedJobsCount,
		p.IsAvailable,
		p.Latitude,
		p.Longitude,
		p.BadgePoliceVerified,
		p.BadgeSkillCertified,
		p.BadgeNenavPro,
		p.UpdatedAt,
		p.ID,
	)
	if err != nil {
		return fmt.Errorf("update prof: %w", err)
	}
	if res.RowsAffected() == 0 {
		return repository.ErrNotFound
	}
	return nil
}

// CreatePROF registers a new professional profile.
func (db *DB) CreatePROF(ctx context.Context, p *prof.ProfProfile) error {
	if p.ID == uuid.Nil {
		p.ID = uuid.New()
	}
	now := time.Now()
	if p.CreatedAt.IsZero() {
		p.CreatedAt = now
	}
	p.UpdatedAt = now

	var tradeID *uuid.UUID
	if p.TradeID != uuid.Nil {
		tradeID = &p.TradeID
	}

	query := `
		INSERT INTO prof_profiles (
			id, user_id, trade_id, kyc_status, experience_years, rating,
			total_reviews, total_jobs, completed_jobs_count, is_available,
			current_latitude, current_longitude, badge_police_verified,
			badge_skill_certified, badge_nenav_pro, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6,
			$7, $8, $9, $10,
			$11, $12, $13,
			$14, $15, $16, $17
		)
	`
	_, err := db.Pool.Exec(ctx, query,
		p.ID,
		p.UserID,
		tradeID,
		p.KYCStatus,
		p.ExperienceYears,
		p.Rating,
		p.TotalReviews,
		p.TotalJobs,
		p.CompletedJobsCount,
		p.IsAvailable,
		p.Latitude,
		p.Longitude,
		p.BadgePoliceVerified,
		p.BadgeSkillCertified,
		p.BadgeNenavPro,
		p.CreatedAt,
		p.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("create prof: %w", err)
	}
	return nil
}

// IncrementPROFCompletedJobs atomically increments completed_jobs_count for a PROF and returns the updated count.
func (db *DB) IncrementPROFCompletedJobs(ctx context.Context, profID uuid.UUID) (int, error) {
	var count int
	err := db.Pool.QueryRow(ctx, `
		UPDATE prof_profiles
		SET completed_jobs_count = completed_jobs_count + 1,
		    updated_at = NOW()
		WHERE id = $1
		RETURNING completed_jobs_count
	`, profID).Scan(&count)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, repository.ErrNotFound
		}
		return 0, fmt.Errorf("increment prof completed jobs: %w", err)
	}
	return count, nil
}

// SearchPROFs ranks available verified professionals within radiusKm using PostGIS spatial filtering.
func (db *DB) SearchPROFs(ctx context.Context, lat, lon, radiusKm float64, tradeID uuid.UUID) ([]prof.ProfProfile, error) {
	if radiusKm <= 0 {
		radiusKm = 15.0
	}
	query := selectProfFields + `
		WHERE p.kyc_status = 'verified'
		  AND p.is_available = TRUE
		  AND p.trade_id = $1
		  AND p.current_latitude IS NOT NULL
		  AND p.current_longitude IS NOT NULL
		  AND ST_DWithin(
		        ST_SetSRID(ST_MakePoint(p.current_longitude::float8, p.current_latitude::float8), 4326)::geography,
		        ST_SetSRID(ST_MakePoint($2, $3), 4326)::geography,
		        $4
		      )
		ORDER BY p.rating DESC
	`
	rows, err := db.Pool.Query(ctx, query, tradeID, lon, lat, radiusKm*1000.0)
	if err != nil {
		return nil, fmt.Errorf("search profs postgis: %w", err)
	}
	defer rows.Close()

	var list []prof.ProfProfile
	for rows.Next() {
		p, scanErr := scanProf(rows)
		if scanErr != nil {
			return nil, fmt.Errorf("scan searched prof: %w", scanErr)
		}
		list = append(list, *p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("search profs rows: %w", err)
	}
	return prof.RankPROFs(list, tradeID, lat, lon, radiusKm), nil
}
