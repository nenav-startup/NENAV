package booking

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

var (
	ErrInvalidWorkPassPlan = errors.New("invalid workpass plan: must be weekly or monthly")
	ErrWorkPassNotActive   = errors.New("workpass is not active")
)

const (
	WorkPassWeekly  = "weekly"
	WorkPassMonthly = "monthly"

	WorkPassStatusActive    = "active"
	WorkPassStatusPaused    = "paused"
	WorkPassStatusExpired   = "expired"
	WorkPassStatusCancelled = "cancelled"
)

// WorkPass represents a recurring subscription granting priority dispatch and cancellation fee waivers.
type WorkPass struct {
	ID        uuid.UUID  `json:"id"`
	UserID    uuid.UUID  `json:"user_id"`
	ProfID    *uuid.UUID `json:"prof_id,omitempty"`
	TradeID   *uuid.UUID `json:"trade_id,omitempty"`
	PlanType  string     `json:"plan_type"`
	Status    string     `json:"status"`
	StartsAt  time.Time  `json:"starts_at"`
	ExpiresAt time.Time  `json:"expires_at"`
	CreatedAt time.Time  `json:"created_at"`
}

// WorkPassPriceINR returns the authoritative subscription fee for a WorkPass plan.
func WorkPassPriceINR(planType string) (int, time.Duration, error) {
	switch planType {
	case WorkPassWeekly:
		return 199, 7 * 24 * time.Hour, nil
	case WorkPassMonthly:
		return 599, 30 * 24 * time.Hour, nil
	default:
		return 0, 0, ErrInvalidWorkPassPlan
	}
}
