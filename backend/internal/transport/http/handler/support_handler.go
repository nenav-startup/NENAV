package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/nenav/nenav/backend/internal/domain/support"
	"github.com/nenav/nenav/backend/internal/repository"
	"github.com/nenav/nenav/backend/internal/service"
	"github.com/nenav/nenav/backend/internal/transport/http/response"
)

type SupportHandler struct {
	supportService *service.SupportService
}

func NewSupportHandler(s *service.SupportService) *SupportHandler {
	return &SupportHandler{supportService: s}
}

type CreateDisputeRequest struct {
	BookingID   string   `json:"booking_id"`
	RaisedBy    string   `json:"raised_by"`
	Reason      string   `json:"reason"`
	Description string   `json:"description"`
	Evidence    []string `json:"evidence"`
}

func (h *SupportHandler) HandleCreateDispute(w http.ResponseWriter, r *http.Request) {
	uid, role, ok := callerContext(r)
	if !ok {
		writeJSONError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req CreateDisputeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid request payload")
		return
	}

	bID, err := uuid.Parse(req.BookingID)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid booking id")
		return
	}

	store := h.supportService.Store()
	b, err := store.GetBookingByID(r.Context(), bID)
	if err != nil {
		writeJSONError(w, http.StatusNotFound, "booking not found")
		return
	}
	access := resolveBookingAccess(r.Context(), store, b, uid, role)
	if !access.isCustomer && !access.isAssignedProf && !access.isAdmin {
		writeJSONError(w, http.StatusForbidden, "forbidden: only booking participants or admin can open a dispute")
		return
	}

	raisedBy := uid
	if access.isAdmin && req.RaisedBy != "" {
		if parsed, parseErr := uuid.Parse(req.RaisedBy); parseErr == nil && parsed != uuid.Nil {
			raisedBy = parsed
		}
	}

	d, err := h.supportService.CreateDispute(r.Context(), bID, raisedBy, support.DisputeReason(req.Reason), req.Description, req.Evidence)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	response.Created(w, d)
}

func (h *SupportHandler) HandleListDisputes(w http.ResponseWriter, r *http.Request) {
	uid, role, ok := callerContext(r)
	if !ok {
		writeJSONError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	list, err := h.supportService.ListDisputes(r.Context())
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "failed to list disputes")
		return
	}
	if isAdminOrSupportRole(role) {
		response.JSON(w, http.StatusOK, list)
		return
	}

	store := h.supportService.Store()
	filtered := make([]support.Dispute, 0)
	for _, d := range list {
		if d.RaisedBy == uid {
			filtered = append(filtered, d)
			continue
		}
		if b, bErr := store.GetBookingByID(r.Context(), d.BookingID); bErr == nil {
			access := resolveBookingAccess(r.Context(), store, b, uid, role)
			if access.isCustomer || access.isAssignedProf {
				filtered = append(filtered, d)
			}
		}
	}
	response.JSON(w, http.StatusOK, filtered)
}

func (h *SupportHandler) HandleGetDispute(w http.ResponseWriter, r *http.Request) {
	uid, role, ok := callerContext(r)
	if !ok {
		writeJSONError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid dispute id")
		return
	}

	d, err := h.supportService.GetDispute(r.Context(), id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			writeJSONError(w, http.StatusNotFound, "dispute not found")
			return
		}
		writeJSONError(w, http.StatusInternalServerError, "failed to get dispute")
		return
	}

	if !isAdminOrSupportRole(role) && d.RaisedBy != uid {
		store := h.supportService.Store()
		b, bErr := store.GetBookingByID(r.Context(), d.BookingID)
		if bErr != nil {
			writeJSONError(w, http.StatusForbidden, "forbidden")
			return
		}
		access := resolveBookingAccess(r.Context(), store, b, uid, role)
		if !access.isCustomer && !access.isAssignedProf {
			writeJSONError(w, http.StatusForbidden, "forbidden")
			return
		}
	}

	response.JSON(w, http.StatusOK, d)
}

type ResolveDisputeRequest struct {
	AdminID             string  `json:"admin_id"`
	Notes               string  `json:"notes"`
	ShouldRefund        bool    `json:"should_refund"`
	ResolutionOutcome   string  `json:"resolution_outcome"`
	CustomerRefundPaise *int    `json:"customer_refund_paise,omitempty"`
	WorkerReleasePaise  *int    `json:"worker_release_paise,omitempty"`
	SecondApproverID    *string `json:"second_approver_id,omitempty"`
}

func (h *SupportHandler) HandleResolveDispute(w http.ResponseWriter, r *http.Request) {
	uid, role, ok := callerContext(r)
	if !ok {
		writeJSONError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	if !isAdminOrSupportRole(role) {
		writeJSONError(w, http.StatusForbidden, "forbidden: admin or support role required")
		return
	}

	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid dispute id")
		return
	}

	var req ResolveDisputeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid request payload")
		return
	}

	var secondApproverID *uuid.UUID
	if req.SecondApproverID != nil && strings.TrimSpace(*req.SecondApproverID) != "" {
		parsed, err := uuid.Parse(strings.TrimSpace(*req.SecondApproverID))
		if err != nil {
			writeJSONError(w, http.StatusBadRequest, "invalid second_approver_id")
			return
		}
		secondApproverID = &parsed
	}

	d, err := h.supportService.ResolveDisputeWithOutcome(r.Context(), id, uid, service.ResolveDisputeInput{
		Notes:               req.Notes,
		ShouldRefund:        req.ShouldRefund,
		ResolutionOutcome:   req.ResolutionOutcome,
		CustomerRefundPaise: req.CustomerRefundPaise,
		WorkerReleasePaise:  req.WorkerReleasePaise,
		SecondApproverID:    secondApproverID,
	})
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			writeJSONError(w, http.StatusNotFound, "dispute not found")
			return
		}
		if errors.Is(err, support.ErrDualApprovalRequired) {
			writeJSONError(w, http.StatusForbidden, err.Error())
			return
		}
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	response.JSON(w, http.StatusOK, d)
}
