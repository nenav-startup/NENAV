package service

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/nenav/nenav/backend/internal/domain/audit"
	"github.com/nenav/nenav/backend/internal/domain/booking"
	"github.com/nenav/nenav/backend/internal/domain/payment"
	"github.com/nenav/nenav/backend/internal/domain/support"
	"github.com/nenav/nenav/backend/internal/events"
	"github.com/nenav/nenav/backend/internal/repository"
)

type SupportService struct {
	store     repository.Store
	payments  *PaymentService
	publisher events.Publisher
	mu        sync.Mutex
}

func NewSupportService(store repository.Store, payments *PaymentService, publisher events.Publisher) *SupportService {
	return &SupportService{
		store:     store,
		payments:  payments,
		publisher: publisher,
	}
}

// Store returns the underlying repository store.
func (s *SupportService) Store() repository.Store {
	return s.store
}

// CreateDispute opens a formal dispute on a booking and updates booking status.
func (s *SupportService) CreateDispute(ctx context.Context, bookingID, raisedBy uuid.UUID, reason support.DisputeReason, desc string, evidence []string) (*support.Dispute, error) {
	d := &support.Dispute{
		ID:           uuid.New(),
		BookingID:    bookingID,
		RaisedBy:     raisedBy,
		Reason:       reason,
		Description:  desc,
		EvidenceURLs: evidence,
		Status:       support.StatusOpen,
		CreatedAt:    time.Now(),
	}

	if err := s.store.CreateDispute(ctx, d); err != nil {
		return nil, err
	}

	// Update booking status to disputed
	b, err := s.store.GetBookingByID(ctx, bookingID)
	if err == nil {
		b.Status = booking.StatusDisputed
		b.UpdatedAt = time.Now()
		_ = s.store.UpdateBooking(ctx, b)
	}

	// Freeze any unsettled worker payout pending dispute arbitration
	if payout, pErr := s.store.GetPayoutByBookingID(ctx, bookingID); pErr == nil && payout.Status != payment.PayoutSettled {
		payout.Status = payment.PayoutFrozenDispute
		payout.HoldReason = "dispute_opened"
		_ = s.store.UpdatePayout(ctx, payout)
	}

	_ = s.store.RecordAudit(ctx, &audit.Record{
		ActorID:    &raisedBy,
		Action:     "dispute.opened",
		EntityType: "dispute",
		EntityID:   &d.ID,
		Metadata: map[string]any{
			"booking_id": bookingID.String(),
			"reason":     string(reason),
		},
	})

	if s.publisher != nil {
		_ = s.publisher.Publish(events.New(events.DisputeOpened, raisedBy.String(), "dispute", d.ID.String(), map[string]any{
			"booking_id": bookingID.String(),
			"reason":     reason,
		}))
	}

	return d, nil
}

// ResolveDisputeInput captures dispute arbitration options including ADR-0006 PARTIAL_SPLIT.
type ResolveDisputeInput struct {
	Notes               string
	ShouldRefund        bool
	ResolutionOutcome   string
	CustomerRefundPaise *int
	WorkerReleasePaise  *int
	SecondApproverID    *uuid.UUID
}

// ResolveDispute enables admin mediation and optional refund execution.
func (s *SupportService) ResolveDispute(ctx context.Context, id, adminID uuid.UUID, notes string, shouldRefund bool) (*support.Dispute, error) {
	return s.ResolveDisputeWithOutcome(ctx, id, adminID, ResolveDisputeInput{
		Notes:        notes,
		ShouldRefund: shouldRefund,
	})
}

// ResolveDisputeWithOutcome resolves a dispute with FULL_REFUND, FULL_RELEASE, or PARTIAL_SPLIT.
func (s *SupportService) ResolveDisputeWithOutcome(ctx context.Context, id, adminID uuid.UUID, input ResolveDisputeInput) (*support.Dispute, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	d, err := s.store.GetDisputeByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if d.Status == support.StatusResolved {
		return nil, support.ErrAlreadyResolved
	}

	escrowPaise := s.resolveEscrowPaise(ctx, d.BookingID)

	var outcome support.ResolutionOutcome
	rawOutcome := strings.ToUpper(strings.TrimSpace(input.ResolutionOutcome))
	switch rawOutcome {
	case "":
		if input.CustomerRefundPaise != nil || input.WorkerReleasePaise != nil {
			outcome = support.OutcomePartialSplit
		} else if input.ShouldRefund {
			outcome = support.OutcomeFullRefund
		} else {
			outcome = support.OutcomeFullRelease
		}
	case string(support.OutcomeFullRefund):
		outcome = support.OutcomeFullRefund
	case string(support.OutcomeFullRelease):
		outcome = support.OutcomeFullRelease
	case string(support.OutcomePartialSplit):
		outcome = support.OutcomePartialSplit
	default:
		return nil, fmt.Errorf("%w: unsupported resolution_outcome %q", support.ErrInvalidResolution, input.ResolutionOutcome)
	}

	var customerRefundPaise, workerReleasePaise int
	switch outcome {
	case support.OutcomeFullRefund:
		customerRefundPaise = escrowPaise
		workerReleasePaise = 0
	case support.OutcomeFullRelease:
		customerRefundPaise = 0
		workerReleasePaise = escrowPaise
	case support.OutcomePartialSplit:
		if input.CustomerRefundPaise == nil || input.WorkerReleasePaise == nil {
			return nil, fmt.Errorf("%w: customer_refund_paise and worker_release_paise are required for PARTIAL_SPLIT", support.ErrInvalidResolution)
		}
		customerRefundPaise = *input.CustomerRefundPaise
		workerReleasePaise = *input.WorkerReleasePaise
		if customerRefundPaise < 0 || workerReleasePaise < 0 {
			return nil, fmt.Errorf("%w: customer_refund_paise and worker_release_paise must be >= 0", support.ErrInvalidResolution)
		}
		if customerRefundPaise+workerReleasePaise > escrowPaise {
			return nil, fmt.Errorf("%w: customer_refund_paise (%d) + worker_release_paise (%d) exceeds escrow_amount (%d)",
				support.ErrInvalidResolution, customerRefundPaise, workerReleasePaise, escrowPaise)
		}
	}

	if customerRefundPaise+workerReleasePaise > support.DualApprovalThresholdPaise {
		if input.SecondApproverID == nil || *input.SecondApproverID == uuid.Nil {
			return nil, fmt.Errorf("%w: second_approver_id is required when total refund/split/adjustment (%d paise) exceeds %d paise",
				support.ErrDualApprovalRequired, customerRefundPaise+workerReleasePaise, support.DualApprovalThresholdPaise)
		}
		if *input.SecondApproverID == adminID {
			return nil, fmt.Errorf("%w: second_approver_id must be a distinct supervisor from resolver %s",
				support.ErrDualApprovalRequired, adminID)
		}
		if approver, err := s.store.GetUserByID(ctx, *input.SecondApproverID); err == nil {
			if approver.Role != "admin" && approver.Role != "support" {
				return nil, fmt.Errorf("%w: second_approver_id %s must have admin or support role",
					support.ErrDualApprovalRequired, *input.SecondApproverID)
			}
		}
	}

	now := time.Now()
	d.Status = support.StatusResolved
	d.ResolutionNotes = &input.Notes
	d.ResolutionOutcome = &outcome
	d.CustomerRefundPaise = &customerRefundPaise
	d.WorkerReleasePaise = &workerReleasePaise
	d.ResolvedBy = &adminID
	d.SecondApproverID = input.SecondApproverID
	d.ResolvedAt = &now

	if err := s.store.UpdateDispute(ctx, d); err != nil {
		return nil, err
	}

	if s.payments != nil {
		if outcome == support.OutcomeFullRefund {
			_, _ = s.payments.ProcessRefund(ctx, d.BookingID, "Dispute resolved in customer favor: "+input.Notes)
		} else if outcome == support.OutcomePartialSplit && customerRefundPaise > 0 {
			if refundINR := (customerRefundPaise + 50) / 100; refundINR > 0 {
				_, _ = s.payments.ProcessPartialRefund(ctx, d.BookingID, refundINR, "Dispute resolved via partial split: "+input.Notes)
			}
		}
	}

	if workerReleasePaise > 0 {
		if b, bErr := s.store.GetBookingByID(ctx, d.BookingID); bErr == nil && b.AssignedProfID != nil {
			bID := d.BookingID
			_ = s.store.PostDoubleEntry(ctx, &bID, "dispute-release:"+d.ID.String(), payment.OwnerEscrow, nil, payment.OwnerWorker, b.AssignedProfID, int64(workerReleasePaise), "Dispute worker release: "+input.Notes)
		}
		if payout, pErr := s.store.GetPayoutByBookingID(ctx, d.BookingID); pErr == nil && payout.Status == payment.PayoutFrozenDispute {
			payout.Status = payment.PayoutScheduled
			payout.HoldReason = "dispute_released"
			payout.NetPayoutPaise = int64(workerReleasePaise)
			_ = s.store.UpdatePayout(ctx, payout)
		}
	}

	auditMeta := map[string]any{
		"booking_id":            d.BookingID.String(),
		"resolution_outcome":    string(outcome),
		"customer_refund_paise": customerRefundPaise,
		"worker_release_paise":  workerReleasePaise,
		"notes":                 input.Notes,
	}
	if input.SecondApproverID != nil {
		auditMeta["second_approver_id"] = input.SecondApproverID.String()
	}
	_ = s.store.RecordAudit(ctx, &audit.Record{
		ActorID:    &adminID,
		ActorRole:  "admin",
		Action:     "dispute.resolved",
		EntityType: "dispute",
		EntityID:   &d.ID,
		Metadata:   auditMeta,
	})

	if s.publisher != nil {
		_ = s.publisher.Publish(events.New(events.DisputeResolved, adminID.String(), "dispute", d.ID.String(), map[string]any{
			"notes":                 input.Notes,
			"resolution_outcome":    string(outcome),
			"customer_refund_paise": customerRefundPaise,
			"worker_release_paise":  workerReleasePaise,
		}))
	}

	return d, nil
}

func (s *SupportService) resolveEscrowPaise(ctx context.Context, bookingID uuid.UUID) int {
	if p, err := s.store.GetPaymentByBookingID(ctx, bookingID); err == nil && p.Amount > 0 {
		return p.Amount * 100
	}
	if b, err := s.store.GetBookingByID(ctx, bookingID); err == nil && b.Quote.TotalAmount > 0 {
		return b.Quote.TotalAmount * 100
	}
	return 0
}

// ListDisputes returns all disputes for internal admin review.
func (s *SupportService) ListDisputes(ctx context.Context) ([]support.Dispute, error) {
	return s.store.ListDisputes(ctx)
}

// GetDispute returns a single dispute by ID.
func (s *SupportService) GetDispute(ctx context.Context, id uuid.UUID) (*support.Dispute, error) {
	return s.store.GetDisputeByID(ctx, id)
}
