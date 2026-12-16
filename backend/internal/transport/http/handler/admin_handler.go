package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/nenav/nenav/backend/internal/domain/audit"
	"github.com/nenav/nenav/backend/internal/domain/booking"
	"github.com/nenav/nenav/backend/internal/domain/payment"
	"github.com/nenav/nenav/backend/internal/domain/prof"
	"github.com/nenav/nenav/backend/internal/events"
	"github.com/nenav/nenav/backend/internal/jobs"
	"github.com/nenav/nenav/backend/internal/repository"
	"github.com/nenav/nenav/backend/internal/transport/http/response"
	"github.com/nenav/nenav/backend/internal/transport/middleware"
)

// AdminHandler serves administrative marketplace endpoints.
type AdminHandler struct {
	store     repository.Store
	publisher events.Publisher
}

// NewAdminHandler creates a new AdminHandler.
func NewAdminHandler(store repository.Store, publisher events.Publisher) *AdminHandler {
	return &AdminHandler{
		store:     store,
		publisher: publisher,
	}
}

// HandleGetMetrics returns aggregated marketplace metrics from the configured store.
func (h *AdminHandler) HandleGetMetrics(w http.ResponseWriter, r *http.Request) {
	metrics, err := h.store.GetAdminMetrics(r.Context())
	if err != nil {
		http.Error(w, `{"error":"failed to aggregate admin metrics"}`, http.StatusInternalServerError)
		return
	}
	response.JSON(w, http.StatusOK, metrics)
}

// HandleListBookings returns all bookings on the platform for administrative review.
func (h *AdminHandler) HandleListBookings(w http.ResponseWriter, r *http.Request) {
	bookings, err := h.store.ListAllBookings(r.Context())
	if err != nil {
		http.Error(w, `{"error":"failed to list bookings"}`, http.StatusInternalServerError)
		return
	}
	if bookings == nil {
		bookings = []booking.Booking{}
	}
	response.JSON(w, http.StatusOK, bookings)
}

// ReviewProfKYCRequest represents the admin KYC decision payload.
type ReviewProfKYCRequest struct {
	Status string `json:"status"`
	Reason string `json:"reason,omitempty"`
	Notes  string `json:"notes,omitempty"`
}

// HandleReviewProfKYC transitions a professional's KYC status (approved/verified or rejected).
func (h *AdminHandler) HandleReviewProfKYC(w http.ResponseWriter, r *http.Request) {
	profID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		http.Error(w, `{"error":"invalid prof id"}`, http.StatusBadRequest)
		return
	}

	var req ReviewProfKYCRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid request payload"}`, http.StatusBadRequest)
		return
	}

	var targetStatus prof.KYCStatus
	switch strings.ToLower(strings.TrimSpace(req.Status)) {
	case "approved", "verified":
		targetStatus = prof.KYCVerified
	case "rejected":
		targetStatus = prof.KYCRejected
	default:
		http.Error(w, `{"error":"invalid kyc status: must be approved, verified, or rejected"}`, http.StatusBadRequest)
		return
	}

	p, err := h.store.GetPROFByID(r.Context(), profID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			http.Error(w, `{"error":"professional not found"}`, http.StatusNotFound)
			return
		}
		http.Error(w, `{"error":"failed to load professional"}`, http.StatusInternalServerError)
		return
	}

	p.KYCStatus = targetStatus
	p.UpdatedAt = time.Now()
	if err := h.store.UpdatePROF(r.Context(), p); err != nil {
		http.Error(w, `{"error":"failed to update professional kyc status"}`, http.StatusInternalServerError)
		return
	}

	var actorUUID *uuid.UUID
	actorID := "admin"
	if uid, ok := r.Context().Value(middleware.UserIDKey).(uuid.UUID); ok && uid != uuid.Nil {
		actorID = uid.String()
		actorUUID = &uid
	}
	_ = h.store.RecordAudit(r.Context(), &audit.Record{
		ActorID:    actorUUID,
		ActorRole:  "admin",
		Action:     "prof.kyc_reviewed",
		EntityType: "prof",
		EntityID:   &p.ID,
		IPAddress:  r.RemoteAddr,
		Metadata: map[string]any{
			"kyc_status": string(targetStatus),
			"reason":     req.Reason,
			"notes":      req.Notes,
		},
	})

	if h.publisher != nil {
		eventType := events.ProfVerified
		if targetStatus == prof.KYCRejected {
			eventType = events.ProfSuspended
		}
		_ = h.publisher.Publish(events.New(eventType, actorID, "prof", p.ID.String(), map[string]any{
			"kyc_status": string(targetStatus),
			"reason":     req.Reason,
			"notes":      req.Notes,
		}))
	}

	response.JSON(w, http.StatusOK, p)
}

// HandleListPayouts returns all scheduled, frozen, and settled payouts for finance reconciliation.
func (h *AdminHandler) HandleListPayouts(w http.ResponseWriter, r *http.Request) {
	payouts, err := h.store.ListPayouts(r.Context())
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "failed to list payouts")
		return
	}
	if payouts == nil {
		payouts = []payment.Payout{}
	}
	response.JSON(w, http.StatusOK, payouts)
}

// HandleRunPayoutSettlement triggers a T+1 settlement pass and records an audit entry.
func (h *AdminHandler) HandleRunPayoutSettlement(w http.ResponseWriter, r *http.Request) {
	worker := jobs.NewPayoutWorker(h.store, nil)
	report, err := worker.RunSettlementSweep(r.Context())
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "failed to run payout settlement")
		return
	}
	uid, role, ok := callerContext(r)
	if ok {
		_ = h.store.RecordAudit(r.Context(), &audit.Record{
			ActorID:   &uid,
			ActorRole: string(role),
			Action:    "payout.batch_triggered",
			IPAddress: r.RemoteAddr,
			Metadata: map[string]any{
				"settled_count": report.SettledCount,
				"frozen_count":  report.FrozenCount,
				"total_paise":   report.TotalPaise,
			},
		})
	}
	response.JSON(w, http.StatusOK, report)
}

// HandleListAuditLogs returns recent immutable operational & security audit logs.
func (h *AdminHandler) HandleListAuditLogs(w http.ResponseWriter, r *http.Request) {
	logs, err := h.store.ListAuditLogs(r.Context(), 100)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "failed to list audit logs")
		return
	}
	if logs == nil {
		logs = []audit.Record{}
	}
	response.JSON(w, http.StatusOK, logs)
}
