package service

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/nenav/nenav/backend/internal/domain/booking"
	"github.com/nenav/nenav/backend/internal/domain/dispatch"
	"github.com/nenav/nenav/backend/internal/domain/payment"
	"github.com/nenav/nenav/backend/internal/events"
	"github.com/nenav/nenav/backend/internal/repository"
)

type PaymentService struct {
	store      repository.Store
	dispatcher dispatch.Dispatcher
	gateway    payment.Gateway
	publisher  events.Publisher
	mu         sync.Mutex
}

func NewPaymentService(store repository.Store, dispatcher dispatch.Dispatcher, gateway payment.Gateway, publisher events.Publisher) *PaymentService {
	return &PaymentService{
		store:      store,
		dispatcher: dispatcher,
		gateway:    gateway,
		publisher:  publisher,
	}
}

// Store returns the underlying repository store.
func (s *PaymentService) Store() repository.Store {
	return s.store
}

// ConfirmOnlinePayment verifies gateway callback (UPI, NetBanking, Card) idempotently.
func (s *PaymentService) ConfirmOnlinePayment(ctx context.Context, bookingID uuid.UUID, gatewayTxnID, signature string) (*payment.Payment, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	p, err := s.store.GetPaymentByBookingID(ctx, bookingID)
	if err != nil {
		return nil, fmt.Errorf("payment not found for booking: %w", err)
	}
	if p.Status == payment.StatusCaptured && p.GatewayPaymentID == gatewayTxnID {
		return p, nil
	}
	if p.Status == payment.StatusCaptured || p.Status == payment.StatusRefunded {
		return nil, payment.ErrPaymentAlreadySettled
	}

	if s.gateway != nil {
		if err := s.gateway.VerifySignature(ctx, p.GatewayOrderID, gatewayTxnID, signature); err != nil {
			return nil, fmt.Errorf("invalid payment signature: %w", err)
		}
	}

	p.Status = payment.StatusCaptured
	p.GatewayPaymentID = gatewayTxnID
	p.UpdatedAt = time.Now()

	if err := s.store.UpdatePayment(ctx, p); err != nil {
		return nil, err
	}

	bID := p.BookingID
	_ = s.store.PostDoubleEntry(
		ctx,
		&bID,
		"capture:"+p.ID.String(),
		payment.OwnerCustomer,
		&p.UserID,
		payment.OwnerEscrow,
		nil,
		int64(p.Amount)*100,
		"Customer payment captured into escrow",
	)

	// Advance booking from pending_payment to searching and trigger worker match
	b, err := s.store.GetBookingByID(ctx, bookingID)
	if err == nil && b.Status == booking.StatusPendingPayment {
		b.Status = booking.StatusSearching
		b.PaymentStatus = "escrowed"
		if updErr := s.store.UpdateBooking(ctx, b); updErr != nil {
			return nil, fmt.Errorf("update booking escrow status: %w", updErr)
		}

		if s.dispatcher != nil {
			_ = s.dispatcher.QueueBooking(context.Background(), b.ID)
		}
	}

	if s.publisher != nil {
		_ = s.publisher.Publish(events.New(events.PaymentCompleted, p.UserID.String(), "payment", p.ID.String(), map[string]any{
			"booking_id": bookingID.String(),
			"amount":     p.Amount,
		}))
	}

	return p, nil
}

// ConfirmCashPayment records bilateral confirmation. Advances to completed when both confirm.
func (s *PaymentService) ConfirmCashPayment(ctx context.Context, bookingID uuid.UUID, isCustomer bool) (*payment.Payment, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	p, err := s.store.GetPaymentByBookingID(ctx, bookingID)
	if err != nil {
		return nil, false, fmt.Errorf("payment not found: %w", err)
	}

	bothConfirmed := p.ConfirmCash(isCustomer)
	if err := s.store.UpdatePayment(ctx, p); err != nil {
		return nil, false, err
	}

	if bothConfirmed {
		// Both parties confirmed cash handover — atomically advance booking to completed
		b, _, err := s.store.CompleteBooking(ctx, bookingID, time.Now())
		if err != nil {
			return nil, false, fmt.Errorf("complete cash booking: %w", err)
		}
		_ = s.RecordJobCompletionSettlement(ctx, b)
		if s.publisher != nil {
			_ = s.publisher.Publish(events.New(events.JobCompleted, b.CustomerID.String(), "booking", b.ID.String(), map[string]string{
				"settlement": "cash_bilateral",
			}))
		}
	}

	return p, bothConfirmed, nil
}

// CalculateWorkerPayout computes the worker payout breakdown for a booking using the assigned PROF's completed_jobs_count.
func (s *PaymentService) CalculateWorkerPayout(ctx context.Context, bookingID uuid.UUID) (*booking.WorkerPayoutBreakdown, error) {
	b, err := s.store.GetBookingByID(ctx, bookingID)
	if err != nil {
		return nil, fmt.Errorf("booking not found: %w", err)
	}
	if b.WorkerPayout != nil {
		return b.WorkerPayout, nil
	}
	completedJobs := 0
	if b.AssignedProfID != nil {
		if profProfile, profErr := s.store.GetPROFByID(ctx, *b.AssignedProfID); profErr == nil {
			completedJobs = profProfile.CompletedJobsCount
		}
	}
	payout := booking.CalculateWorkerPayout(b.Quote.BaseWage, b.DurationType, b.Hours, completedJobs)
	return &payout, nil
}

// ProcessRefund initiates a full refund and records reversal ledger.
func (s *PaymentService) ProcessRefund(ctx context.Context, bookingID uuid.UUID, reason string) (*payment.Refund, error) {
	return s.processRefundAmount(ctx, bookingID, -1, reason)
}

// ProcessPartialRefund initiates a partial refund of amountINR and records reversal ledger.
func (s *PaymentService) ProcessPartialRefund(ctx context.Context, bookingID uuid.UUID, amountINR int, reason string) (*payment.Refund, error) {
	if amountINR <= 0 {
		return nil, errors.New("partial refund amount must be positive")
	}
	return s.processRefundAmount(ctx, bookingID, amountINR, reason)
}

func (s *PaymentService) processRefundAmount(ctx context.Context, bookingID uuid.UUID, amountINR int, reason string) (*payment.Refund, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	p, err := s.store.GetPaymentByBookingID(ctx, bookingID)
	if err != nil {
		return nil, errors.New("payment not found")
	}
	if p.Status == payment.StatusRefunded {
		return nil, errors.New("payment already refunded")
	}

	refundAmount := p.Amount
	if amountINR >= 0 && amountINR < p.Amount {
		refundAmount = amountINR
	}

	var gatewayRefundID string
	var status = "processed"

	if s.gateway != nil && p.GatewayPaymentID != "" {
		gRefund, gwErr := s.gateway.ProcessRefund(ctx, p.GatewayPaymentID, refundAmount)
		if gwErr != nil {
			return nil, fmt.Errorf("gateway refund failed: %w", gwErr)
		}
		gatewayRefundID = gRefund.RefundID
		status = gRefund.Status
	} else {
		gatewayRefundID = fmt.Sprintf("rfnd-%s", uuid.New().String()[:8])
	}

	p.Status = payment.StatusRefunded
	p.UpdatedAt = time.Now()
	if err := s.store.UpdatePayment(ctx, p); err != nil {
		return nil, fmt.Errorf("update refunded payment: %w", err)
	}

	ref := &payment.Refund{
		ID:              uuid.New(),
		PaymentID:       p.ID,
		BookingID:       bookingID,
		Amount:          refundAmount,
		Reason:          reason,
		Status:          status,
		GatewayRefundID: gatewayRefundID,
		CreatedAt:       time.Now(),
	}
	if err := s.store.CreateRefund(ctx, ref); err != nil {
		return nil, fmt.Errorf("persist refund: %w", err)
	}
	bID := bookingID
	_ = s.store.PostDoubleEntry(
		ctx,
		&bID,
		"refund:"+p.ID.String(),
		payment.OwnerEscrow,
		nil,
		payment.OwnerCustomer,
		&p.UserID,
		int64(refundAmount)*100,
		"Booking refund: "+reason,
	)

	if s.publisher != nil {
		_ = s.publisher.Publish(events.New(events.RefundCreated, p.UserID.String(), "refund", ref.ID.String(), map[string]any{
			"amount": ref.Amount,
			"reason": reason,
		}))
	}

	return ref, nil
}

// RecordJobCompletionSettlement posts double-entry ledger splits and schedules a T+1 payout on completion.
func (s *PaymentService) RecordJobCompletionSettlement(ctx context.Context, b *booking.Booking) error {
	if b == nil {
		return nil
	}
	bID := b.ID

	if b.Quote.PlatformFee+b.Quote.SafetyPlatformMargin+b.Quote.GST > 0 && b.PaymentMethod != "cash" {
		platformPaise := int64(b.Quote.PlatformFee+b.Quote.SafetyPlatformMargin+b.Quote.GST) * 100
		_ = s.store.PostDoubleEntry(ctx, &bID, "settle-platform:"+b.ID.String(), payment.OwnerEscrow, nil, payment.OwnerPlatform, nil, platformPaise, "Platform facilitation fee and GST recognized")
	}
	if b.Quote.SafetyUnderwritingPayable > 0 && b.PaymentMethod != "cash" {
		underwritingPaise := int64(b.Quote.SafetyUnderwritingPayable) * 100
		_ = s.store.PostDoubleEntry(ctx, &bID, "settle-underwriting:"+b.ID.String(), payment.OwnerEscrow, nil, payment.OwnerUnderwriting, nil, underwritingPaise, "Safety underwriting payable allocated")
	}

	if b.AssignedProfID == nil || b.WorkerPayout == nil {
		return nil
	}

	grossPaise := int64(b.WorkerPayout.BaseWage) * 100
	commPaise := int64(b.WorkerPayout.WorkerCommission) * 100
	netPaise := int64(b.WorkerPayout.WorkerNetPayout) * 100

	if b.PaymentMethod == "cash" {
		if commPaise > 0 {
			_ = s.store.PostDoubleEntry(ctx, &bID, "cash-comm:"+b.ID.String(), payment.OwnerWorker, b.AssignedProfID, payment.OwnerPlatform, nil, commPaise, "Commission payable on cash-settled job")
		}
		return nil
	}

	if netPaise > 0 {
		_ = s.store.PostDoubleEntry(ctx, &bID, "settle-worker:"+b.ID.String(), payment.OwnerEscrow, nil, payment.OwnerWorker, b.AssignedProfID, netPaise, "Worker net payout accrued from escrow")
	}
	if commPaise > 0 {
		_ = s.store.PostDoubleEntry(ctx, &bID, "settle-comm:"+b.ID.String(), payment.OwnerEscrow, nil, payment.OwnerPlatform, nil, commPaise, "Worker commission recognized")
	}

	if _, err := s.store.GetPayoutByBookingID(ctx, b.ID); err == nil {
		return nil
	}

	completedAt := time.Now()
	if b.CompletedAt != nil {
		completedAt = *b.CompletedAt
	}
	return s.store.CreatePayout(ctx, &payment.Payout{
		ID:              uuid.New(),
		BookingID:       b.ID,
		ProfID:          *b.AssignedProfID,
		GrossWagePaise:  grossPaise,
		CommissionPaise: commPaise,
		NetPayoutPaise:  netPaise,
		Status:          payment.PayoutScheduled,
		ReleaseAfter:    completedAt.Add(24 * time.Hour),
		CreatedAt:       completedAt,
		UpdatedAt:       completedAt,
	})
}
