package jobs

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/nenav/nenav/backend/internal/domain/audit"
	"github.com/nenav/nenav/backend/internal/domain/payment"
	"github.com/nenav/nenav/backend/internal/domain/support"
	"github.com/nenav/nenav/backend/internal/repository"
)

// PayoutSettlementReport summarizes one T+1 settlement sweep execution.
type PayoutSettlementReport struct {
	SettledCount int       `json:"settled_count"`
	FrozenCount  int       `json:"frozen_count"`
	TotalPaise   int64     `json:"total_paise"`
	ExecutedAt   time.Time `json:"executed_at"`
}

// PayoutWorker processes due T+1 worker payouts while guarding open disputes.
type PayoutWorker struct {
	store  repository.Store
	logger *slog.Logger
}

// NewPayoutWorker creates a T+1 settlement processor.
func NewPayoutWorker(store repository.Store, logger *slog.Logger) *PayoutWorker {
	return &PayoutWorker{
		store:  store,
		logger: logger,
	}
}

// RunSettlementSweep settles due scheduled payouts if no active dispute exists on the booking.
func (w *PayoutWorker) RunSettlementSweep(ctx context.Context) (*PayoutSettlementReport, error) {
	now := time.Now()
	report := &PayoutSettlementReport{ExecutedAt: now}

	due, err := w.store.ListDuePayouts(ctx, now)
	if err != nil {
		return nil, err
	}
	if len(due) == 0 {
		return report, nil
	}

	disputes, _ := w.store.ListDisputes(ctx)
	openDisputedBookings := make(map[uuid.UUID]bool)
	for _, d := range disputes {
		if d.Status == support.StatusOpen || d.Status == support.StatusUnderReview {
			openDisputedBookings[d.BookingID] = true
		}
	}

	for i := range due {
		p := due[i]
		if openDisputedBookings[p.BookingID] {
			p.Status = payment.PayoutFrozenDispute
			p.HoldReason = "active_dispute"
			_ = w.store.UpdatePayout(ctx, &p)
			report.FrozenCount++
			continue
		}
		if p.NetPayoutPaise <= 0 {
			continue
		}

		settledAt := time.Now()
		p.Status = payment.PayoutSettled
		p.HoldReason = ""
		p.GatewayPayoutID = fmt.Sprintf("pout_%s", uuid.New().String()[:10])
		p.SettledAt = &settledAt
		if err := w.store.UpdatePayout(ctx, &p); err != nil {
			if w.logger != nil {
				w.logger.Error("payout_settlement_update_failed", "payout_id", p.ID.String(), "error", err.Error())
			}
			continue
		}

		bID := p.BookingID
		_ = w.store.PostDoubleEntry(
			ctx,
			&bID,
			"payout-settled:"+p.ID.String(),
			payment.OwnerWorker,
			&p.ProfID,
			payment.OwnerPlatform,
			nil,
			p.NetPayoutPaise,
			"Worker T+1 bank/UPI payout settled: "+p.GatewayPayoutID,
		)

		_ = w.store.RecordAudit(ctx, &audit.Record{
			ActorRole:  "system",
			Action:     "payout.settled",
			EntityType: "payout",
			EntityID:   &p.ID,
			Metadata: map[string]any{
				"booking_id":        p.BookingID.String(),
				"prof_id":           p.ProfID.String(),
				"net_payout_paise":  p.NetPayoutPaise,
				"gateway_payout_id": p.GatewayPayoutID,
			},
		})

		report.SettledCount++
		report.TotalPaise += p.NetPayoutPaise
	}

	if w.logger != nil && (report.SettledCount > 0 || report.FrozenCount > 0) {
		w.logger.Info("payout_settlement_completed",
			"settled_count", report.SettledCount,
			"frozen_count", report.FrozenCount,
			"total_paise", report.TotalPaise,
		)
	}

	return report, nil
}
