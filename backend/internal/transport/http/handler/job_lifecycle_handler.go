package handler

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/nenav/nenav/backend/internal/domain/booking"
	"github.com/nenav/nenav/backend/internal/domain/prof"
	"github.com/nenav/nenav/backend/internal/service"
	"github.com/nenav/nenav/backend/internal/transport/http/response"
)

type JobLifecycleHandler struct {
	bookingService *service.BookingService
}

func NewJobLifecycleHandler(b *service.BookingService) *JobLifecycleHandler {
	return &JobLifecycleHandler{bookingService: b}
}

func (h *JobLifecycleHandler) requireAssignedProfOrAdmin(w http.ResponseWriter, r *http.Request) (uuid.UUID, bool) {
	uid, role, ok := callerContext(r)
	if !ok {
		writeJSONError(w, http.StatusUnauthorized, "unauthorized")
		return uuid.Nil, false
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid booking id")
		return uuid.Nil, false
	}
	b, err := h.bookingService.GetBooking(r.Context(), id)
	if err != nil {
		writeJSONError(w, http.StatusNotFound, "booking not found")
		return uuid.Nil, false
	}
	access := resolveBookingAccess(r.Context(), h.bookingService.Store(), b, uid, role)
	if !access.isAssignedProf && !access.isAdmin {
		writeJSONError(w, http.StatusForbidden, "forbidden: only assigned professional or admin can perform this action")
		return uuid.Nil, false
	}
	return id, true
}

func (h *JobLifecycleHandler) requireCustomerOrAdmin(w http.ResponseWriter, r *http.Request) (uuid.UUID, bool) {
	uid, role, ok := callerContext(r)
	if !ok {
		writeJSONError(w, http.StatusUnauthorized, "unauthorized")
		return uuid.Nil, false
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid booking id")
		return uuid.Nil, false
	}
	b, err := h.bookingService.GetBooking(r.Context(), id)
	if err != nil {
		writeJSONError(w, http.StatusNotFound, "booking not found")
		return uuid.Nil, false
	}
	access := resolveBookingAccess(r.Context(), h.bookingService.Store(), b, uid, role)
	if !access.isCustomer && !access.isAdmin {
		writeJSONError(w, http.StatusForbidden, "forbidden: only booking customer or admin can perform this action")
		return uuid.Nil, false
	}
	return id, true
}

func (h *JobLifecycleHandler) HandleEnRoute(w http.ResponseWriter, r *http.Request) {
	id, ok := h.requireAssignedProfOrAdmin(w, r)
	if !ok {
		return
	}

	b, err := h.bookingService.AdvanceLifecycle(r.Context(), id, booking.StatusEnRoute, "")
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	response.JSON(w, http.StatusOK, b)
}

func (h *JobLifecycleHandler) HandleArrived(w http.ResponseWriter, r *http.Request) {
	id, ok := h.requireAssignedProfOrAdmin(w, r)
	if !ok {
		return
	}

	b, err := h.bookingService.AdvanceLifecycle(r.Context(), id, booking.StatusArrived, "")
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	response.JSON(w, http.StatusOK, b)
}

type CheckinRequest struct {
	OTP string `json:"otp"`
}

func (h *JobLifecycleHandler) HandleCheckin(w http.ResponseWriter, r *http.Request) {
	id, ok := h.requireAssignedProfOrAdmin(w, r)
	if !ok {
		return
	}

	var req CheckinRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid request payload")
		return
	}

	b, err := h.bookingService.AdvanceLifecycle(r.Context(), id, booking.StatusInProgress, req.OTP)
	if err != nil {
		status := http.StatusUnauthorized
		if err == booking.ErrCheckinAttemptsLocked {
			status = http.StatusTooManyRequests
		}
		writeJSONError(w, status, err.Error())
		return
	}

	response.JSON(w, http.StatusOK, b)
}

func (h *JobLifecycleHandler) HandleComplete(w http.ResponseWriter, r *http.Request) {
	id, ok := h.requireAssignedProfOrAdmin(w, r)
	if !ok {
		return
	}

	b, err := h.bookingService.AdvanceLifecycle(r.Context(), id, booking.StatusCompleted, "")
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	response.JSON(w, http.StatusOK, b)
}

type ClaimRequest struct {
	ProfID uuid.UUID `json:"prof_id"`
}

func (h *JobLifecycleHandler) HandleClaim(w http.ResponseWriter, r *http.Request) {
	uid, role, ok := callerContext(r)
	if !ok {
		writeJSONError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid booking id")
		return
	}

	var req ClaimRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid request payload")
		return
	}

	store := h.bookingService.Store()
	var targetProfID uuid.UUID
	if isAdminOrSupportRole(role) {
		if req.ProfID == uuid.Nil {
			writeJSONError(w, http.StatusBadRequest, "prof_id is required")
			return
		}
		p, err := store.GetPROFByID(r.Context(), req.ProfID)
		if err != nil {
			writeJSONError(w, http.StatusNotFound, "professional not found")
			return
		}
		if p.KYCStatus != prof.KYCVerified {
			writeJSONError(w, http.StatusForbidden, "professional KYC is not verified")
			return
		}
		targetProfID = p.ID
	} else {
		p, err := store.GetPROFByUserID(r.Context(), uid)
		if err != nil {
			writeJSONError(w, http.StatusForbidden, "forbidden: only verified professionals can claim bookings")
			return
		}
		if req.ProfID != uuid.Nil && req.ProfID != p.ID {
			writeJSONError(w, http.StatusForbidden, "forbidden: cannot claim on behalf of another professional")
			return
		}
		if p.KYCStatus != prof.KYCVerified {
			writeJSONError(w, http.StatusForbidden, "forbidden: professional KYC must be verified")
			return
		}
		if !p.IsAvailable {
			writeJSONError(w, http.StatusConflict, "professional must be online/available to claim")
			return
		}
		targetProfID = p.ID
	}

	b, err := h.bookingService.ClaimBooking(r.Context(), id, targetProfID)
	if err != nil {
		if err == booking.ErrAlreadyClaimed {
			writeJSONError(w, http.StatusConflict, "This job was just accepted by another professional")
			return
		}
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	response.JSON(w, http.StatusOK, b)
}

type AdditionalWorkRequest struct {
	LaborCost    int    `json:"labor_cost"`
	MaterialCost int    `json:"material_cost"`
	Description  string `json:"description"`
}

func (h *JobLifecycleHandler) HandleAdditionalWork(w http.ResponseWriter, r *http.Request) {
	id, ok := h.requireAssignedProfOrAdmin(w, r)
	if !ok {
		return
	}

	var req AdditionalWorkRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid request payload")
		return
	}
	if req.LaborCost < 0 || req.MaterialCost < 0 || (req.LaborCost+req.MaterialCost) <= 0 {
		writeJSONError(w, http.StatusBadRequest, "labor_cost and material_cost must be non-negative and total > 0")
		return
	}

	quote := booking.AdditionalWorkQuote{
		LaborCost:    req.LaborCost,
		MaterialCost: req.MaterialCost,
		Description:  req.Description,
	}

	b, err := h.bookingService.RequestAdditionalWork(r.Context(), id, quote)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	response.JSON(w, http.StatusOK, b)
}

func (h *JobLifecycleHandler) HandleApproveAdditionalWork(w http.ResponseWriter, r *http.Request) {
	id, ok := h.requireCustomerOrAdmin(w, r)
	if !ok {
		return
	}

	b, err := h.bookingService.ApproveAdditionalWork(r.Context(), id)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	response.JSON(w, http.StatusOK, b)
}

func (h *JobLifecycleHandler) HandleDeclineAdditionalWork(w http.ResponseWriter, r *http.Request) {
	id, ok := h.requireCustomerOrAdmin(w, r)
	if !ok {
		return
	}

	b, err := h.bookingService.DeclineAdditionalWork(r.Context(), id)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	response.JSON(w, http.StatusOK, b)
}

type LocationUpdateRequest struct {
	Lat float64 `json:"lat"`
	Lng float64 `json:"lng"`
}

func (h *JobLifecycleHandler) HandleLocation(w http.ResponseWriter, r *http.Request) {
	id, ok := h.requireAssignedProfOrAdmin(w, r)
	if !ok {
		return
	}

	var req LocationUpdateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid request payload")
		return
	}

	b, err := h.bookingService.UpdateLocation(r.Context(), id, req.Lat, req.Lng)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	response.JSON(w, http.StatusOK, b)
}
