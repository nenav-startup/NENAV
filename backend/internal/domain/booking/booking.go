package booking

import (
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/google/uuid"
)

var (
	ErrInvalidStatusTransition = errors.New("invalid booking status transition")
	ErrBookingNotFound          = errors.New("booking not found")
	ErrInvalidOTPCheckin        = errors.New("invalid 4-digit check-in otp")
	ErrCheckinAttemptsLocked    = errors.New("maximum check-in otp attempts exceeded")
	ErrAlreadyCompleted         = errors.New("booking is already completed")
	ErrCannotCancel             = errors.New("booking cannot be cancelled in current status")
	ErrAlreadyClaimed           = errors.New("this job was just accepted by another professional")
	ErrInvalidAdditionalWork    = errors.New("cannot request additional work in current status")
)

// GenerateCheckinOTP generates a cryptographically random 4-digit check-in OTP.
func GenerateCheckinOTP() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(9000))
	if err != nil {
		return "", fmt.Errorf("generate checkin otp: %w", err)
	}
	return fmt.Sprintf("%04d", n.Int64()+1000), nil
}

type BookingStatus string

const (
	StatusDraft          BookingStatus = "draft"
	StatusPendingPayment BookingStatus = "pending_payment"
	StatusSearching      BookingStatus = "searching"
	StatusAssigned       BookingStatus = "assigned"
	StatusEnRoute        BookingStatus = "en_route"
	StatusArrived        BookingStatus = "arrived"
	StatusInProgress             BookingStatus = "in_progress"
	StatusAdditionalWorkPending  BookingStatus = "additional_work_pending"
	StatusCompleted              BookingStatus = "completed"
	StatusCancelled              BookingStatus = "cancelled"
	StatusDisputed               BookingStatus = "disputed"
)

type DurationType string

const (
	DurationHourly    DurationType = "hourly"
	DurationHalfDay   DurationType = "half_day"
	DurationFullDay   DurationType = "full_day"
	DurationMultiDay  DurationType = "multi_day"
	DurationRecurring DurationType = "recurring"
)

// AdditionalWorkQuote represents an on-site scope change requiring customer authorization.
type AdditionalWorkQuote struct {
	ID           string     `json:"id"`
	LaborCost    int        `json:"labor_cost"`
	MaterialCost int        `json:"material_cost"`
	TotalAmount  int        `json:"total_amount"`
	Description  string     `json:"description"`
	Status       string     `json:"status"` // "pending", "approved", "declined"
	RequestedAt  time.Time  `json:"requested_at"`
	RespondedAt  *time.Time `json:"responded_at,omitempty"`
}

const (
	SafetyCoverPerWorker               = 39
	SafetyUnderwritingPayablePerWorker = 18
	SafetyPlatformMarginPerWorker      = 21
)

// QuoteBreakdown represents dynamic itemized pricing before confirmation.
type QuoteBreakdown struct {
	BaseWagePerUnit           int    `json:"base_wage_per_unit"`
	Hours                     int    `json:"hours"`
	WorkerCount               int    `json:"worker_count"`
	BaseWage                  int    `json:"base_wage"`
	PlatformFee               int    `json:"platform_fee"`                // Duration-tiered: 14% hourly, 12% half-day, 10% full-day, 8% multi-day
	SafetyCover               int    `json:"safety_cover"`                // ₹39 per worker
	SafetyUnderwritingPayable int    `json:"safety_underwriting_payable"` // ₹18 per worker allocated to underwriting AP
	SafetyPlatformMargin      int    `json:"safety_platform_margin"`      // ₹21 per worker allocated to gross platform margin
	Subtotal                  int    `json:"subtotal"`
	GST                       int    `json:"gst"` // 18% solely on facilitation & safety fee subtotal (platform_fee + safety_cover)
	TotalAmount               int    `json:"total_amount"`
	Currency                  string `json:"currency"`
}

// WorkerPayoutBreakdown represents the worker payout after 10-job commission graduation.
// Jobs 1-10 (completed_jobs_count < 10) incur 0% deduction; Job #11+ incurs 5% (4% Multi-Day, 0% WorkPass).
type WorkerPayoutBreakdown struct {
	BaseWage             int     `json:"base_wage"`
	CompletedJobsCount   int     `json:"completed_jobs_count"`
	WorkerCommissionRate float64 `json:"worker_commission_rate"`
	WorkerCommission     int     `json:"worker_commission"`
	WorkerNetPayout      int     `json:"worker_net_payout"`
	Currency             string  `json:"currency"`
}

// Booking represents the authoritative marketplace transaction.
type Booking struct {
	ID                          uuid.UUID            `json:"id"`
	BookingReference            string               `json:"booking_reference"`
	CustomerID                  uuid.UUID            `json:"customer_id"`
	TradeID                     uuid.UUID            `json:"trade_id"`
	TradeName                   string               `json:"trade_name,omitempty"`
	AssignedProfID              *uuid.UUID           `json:"assigned_prof_id,omitempty"`
	Status                      BookingStatus        `json:"status"`
	DurationType                DurationType         `json:"duration_type"`
	ScheduledDate               string               `json:"scheduled_date"`
	TimeSlot                    string               `json:"time_slot"`
	Hours                       int                  `json:"hours"`
	WorkerCount                 int                  `json:"worker_count"`
	AddressID                   *uuid.UUID           `json:"address_id,omitempty"`
	AddressLine                 string               `json:"address_line,omitempty"`
	JobDescription              string               `json:"job_description"`
	CheckinOTP                  string                 `json:"checkin_otp"` // 4-digit code
	CheckinAttempts             int                    `json:"-"`
	Quote                       QuoteBreakdown         `json:"quote"`
	WorkerPayout                *WorkerPayoutBreakdown `json:"worker_payout,omitempty"`
	AdditionalWork              *AdditionalWorkQuote   `json:"additional_work,omitempty"`
	LocationLat                 *float64             `json:"location_lat,omitempty"`
	LocationLng                 *float64             `json:"location_lng,omitempty"`
	LocationUpdatedAt           *time.Time           `json:"location_updated_at,omitempty"`
	PaymentStatus               string               `json:"payment_status"`
	PaymentMethod               string               `json:"payment_method"`
	CustomerConfirmedCompletion bool                 `json:"customer_confirmed_completion"`
	ProfConfirmedCompletion     bool                 `json:"prof_confirmed_completion"`
	CancelledAt                 *time.Time           `json:"cancelled_at,omitempty"`
	CancellationReason          *string              `json:"cancellation_reason,omitempty"`
	StartedAt                   *time.Time           `json:"started_at,omitempty"`
	CompletedAt                 *time.Time           `json:"completed_at,omitempty"`
	CreatedAt                   time.Time            `json:"created_at"`
	UpdatedAt                   time.Time            `json:"updated_at"`
}

// ValidTransitions maps allowed state progressions.
var ValidTransitions = map[BookingStatus][]BookingStatus{
	StatusDraft:                 {StatusPendingPayment, StatusCancelled},
	StatusPendingPayment:        {StatusSearching, StatusCancelled},
	StatusSearching:             {StatusAssigned, StatusCancelled},
	StatusAssigned:              {StatusEnRoute, StatusSearching, StatusCancelled},
	StatusEnRoute:               {StatusArrived, StatusCancelled},
	StatusArrived:               {StatusInProgress, StatusDisputed},
	StatusInProgress:            {StatusCompleted, StatusAdditionalWorkPending, StatusDisputed},
	StatusAdditionalWorkPending: {StatusInProgress, StatusDisputed, StatusCancelled},
	StatusCompleted:             {StatusDisputed},
	StatusCancelled:             {},
	StatusDisputed:              {StatusCompleted, StatusCancelled},
}

// CanTransition validates whether a state transition is legal.
func CanTransition(from, to BookingStatus) bool {
	allowed, ok := ValidTransitions[from]
	if !ok {
		return false
	}
	for _, s := range allowed {
		if s == to {
			return true
		}
	}
	return false
}

// resolveDurationType normalizes durationType or infers it from hours for backward compatibility.
func resolveDurationType(durationType DurationType, hours int) DurationType {
	dt := DurationType(strings.ToLower(strings.TrimSpace(string(durationType))))
	if dt != "" {
		return dt
	}
	switch {
	case hours >= 16:
		return DurationMultiDay
	case hours >= 8:
		return DurationFullDay
	case hours >= 4:
		return DurationHalfDay
	default:
		return DurationHourly
	}
}

// platformFeeRate returns the duration-tiered platform dispatch fee percentage.
func platformFeeRate(durationType DurationType, hours int) float64 {
	switch resolveDurationType(durationType, hours) {
	case DurationHourly:
		return 0.14
	case DurationHalfDay:
		return 0.12
	case DurationFullDay:
		return 0.10
	case DurationMultiDay:
		return 0.08
	case DurationRecurring:
		return 0.05
	default:
		return 0.14
	}
}

// WorkerCommissionRate returns the worker commission deduction rate based on 10-job graduation:
// Jobs 1-10 (completedJobsCount < 10) = 0.0%; Job #11+ = 5.0% (Hourly/Half-Day/Full-Day),
// 4.0% (Multi-Day), 0.0% (WorkPass / recurring).
func WorkerCommissionRate(durationType DurationType, hours int, completedJobsCount int) float64 {
	if completedJobsCount < 10 {
		return 0.0
	}
	switch resolveDurationType(durationType, hours) {
	case DurationMultiDay:
		return 0.04
	case DurationRecurring:
		return 0.0
	default:
		return 0.05
	}
}

// CalculateWorkerPayout computes the worker's commission deduction and net payout for a job.
func CalculateWorkerPayout(baseWage int, durationType DurationType, hours int, completedJobsCount int) WorkerPayoutBreakdown {
	if baseWage < 0 {
		baseWage = 0
	}
	if completedJobsCount < 0 {
		completedJobsCount = 0
	}
	rate := WorkerCommissionRate(durationType, hours, completedJobsCount)
	commission := int(float64(baseWage) * rate)
	return WorkerPayoutBreakdown{
		BaseWage:             baseWage,
		CompletedJobsCount:   completedJobsCount,
		WorkerCommissionRate: rate,
		WorkerCommission:     commission,
		WorkerNetPayout:      baseWage - commission,
		Currency:             "INR",
	}
}

// CalculateQuote computes the authoritative itemized price using duration-tiered
// platform fees and facilitation-only 18% GST (worker base wages remain pass-through).
func CalculateQuote(baseHourlyRate, hours, workerCount int, durationTypes ...DurationType) QuoteBreakdown {
	if baseHourlyRate < 0 {
		baseHourlyRate = 0
	}
	if hours < 2 {
		hours = 2 // Minimum 2 hours
	}
	if workerCount < 1 {
		workerCount = 1
	}

	var dt DurationType
	if len(durationTypes) > 0 {
		dt = durationTypes[0]
	}

	baseWage := baseHourlyRate * hours * workerCount
	platformFee := int(float64(baseWage) * platformFeeRate(dt, hours))
	safetyCover := SafetyCoverPerWorker * workerCount // Flat ₹39 per worker
	safetyUnderwritingPayable := SafetyUnderwritingPayablePerWorker * workerCount
	safetyPlatformMargin := SafetyPlatformMarginPerWorker * workerCount
	facilitationSubtotal := platformFee + safetyCover
	gst := int(float64(facilitationSubtotal) * 0.18) // 18% GST solely on facilitation & safety fees
	subtotal := baseWage + facilitationSubtotal
	total := subtotal + gst

	return QuoteBreakdown{
		BaseWagePerUnit:           baseHourlyRate,
		Hours:                     hours,
		WorkerCount:               workerCount,
		BaseWage:                  baseWage,
		PlatformFee:               platformFee,
		SafetyCover:               safetyCover,
		SafetyUnderwritingPayable: safetyUnderwritingPayable,
		SafetyPlatformMargin:      safetyPlatformMargin,
		Subtotal:                  subtotal,
		GST:                       gst,
		TotalAmount:               total,
		Currency:                  "INR",
	}
}

// GenerateBookingReference creates human-readable reference, e.g. NV-2026-8842
func GenerateBookingReference(sequence int) string {
	return fmt.Sprintf("NV-2026-%04d", sequence%10000)
}

// CalculateCancellationFee returns the ADR-0006 cancellation fee in INR:
// ₹0 within 5 minutes of dispatch or pre-assignment; ₹149 en-route (>5 min);
// ₹249 on-site no-show; ₹0 when covered by a WorkPass waiver.
func CalculateCancellationFee(status BookingStatus, elapsed time.Duration, isWorkPass bool) int {
	if isWorkPass {
		return 0
	}
	switch status {
	case StatusDraft, StatusPendingPayment, StatusSearching:
		return 0
	case StatusAssigned, StatusEnRoute:
		if elapsed <= 5*time.Minute {
			return 0
		}
		return 149
	case StatusArrived:
		return 249
	default:
		return 0
	}
}
