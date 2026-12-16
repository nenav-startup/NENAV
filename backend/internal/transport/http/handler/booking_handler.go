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

type BookingHandler struct {
	bookingService *service.BookingService
}

func NewBookingHandler(b *service.BookingService) *BookingHandler {
	return &BookingHandler{bookingService: b}
}

type QuoteRequest struct {
	TradeID      string `json:"trade_id"`
	TradeCode    string `json:"trade_code,omitempty"`
	TradeName    string `json:"trade_name,omitempty"`
	DurationType string `json:"duration_type"`
	Hours        int    `json:"hours"`
	WorkerCount  int    `json:"worker_count"`
}

func (h *BookingHandler) HandleQuote(w http.ResponseWriter, r *http.Request) {
	var req QuoteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid request payload")
		return
	}

	tradeUUID, err := uuid.Parse(req.TradeID)
	tradeCode := req.TradeCode
	if err != nil && tradeCode == "" && req.TradeID != "" {
		// Allow passing a trade code (e.g. "TRADE_CARP") in trade_id if not a UUID.
		tradeCode = req.TradeID
	}
	quote, err := h.bookingService.GetQuoteForTrade(r.Context(), tradeUUID, tradeCode, req.TradeName, req.Hours, req.WorkerCount, booking.DurationType(req.DurationType))
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "failed to compute quote")
		return
	}

	response.JSON(w, http.StatusOK, quote)
}

type CreateBookingRequest struct {
	CustomerID     string `json:"customer_id"`
	TradeID        string `json:"trade_id"`
	TradeCode      string `json:"trade_code,omitempty"`
	TradeName      string `json:"trade_name"`
	ScheduledDate  string `json:"scheduled_date"`
	TimeSlot       string `json:"time_slot"`
	DurationType   string `json:"duration_type"`
	Hours          int    `json:"hours"`
	WorkerCount    int    `json:"worker_count"`
	AddressLine    string `json:"address_line"`
	JobDescription string `json:"job_description"`
	PaymentMethod  string `json:"payment_method"`
}

func (h *BookingHandler) HandleCreateBooking(w http.ResponseWriter, r *http.Request) {
	var req CreateBookingRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid request payload")
		return
	}

	custID, _, ok := callerContext(r)
	if !ok {
		writeJSONError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	tradeID, err := uuid.Parse(req.TradeID)
	tradeCode := req.TradeCode
	if err != nil && tradeCode == "" && req.TradeID != "" {
		tradeCode = req.TradeID
	}

	b, err := h.bookingService.CreateBooking(r.Context(), service.CreateBookingInput{
		CustomerID:     custID,
		TradeID:        tradeID,
		TradeCode:      tradeCode,
		TradeName:      req.TradeName,
		ScheduledDate:  req.ScheduledDate,
		TimeSlot:       req.TimeSlot,
		DurationType:   booking.DurationType(req.DurationType),
		Hours:          req.Hours,
		WorkerCount:    req.WorkerCount,
		AddressLine:    req.AddressLine,
		JobDescription: req.JobDescription,
		PaymentMethod:  req.PaymentMethod,
	})

	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	response.Created(w, b)
}

func (h *BookingHandler) HandleGetBooking(w http.ResponseWriter, r *http.Request) {
	uid, role, ok := callerContext(r)
	if !ok {
		writeJSONError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid booking id")
		return
	}

	b, err := h.bookingService.GetBooking(r.Context(), id)
	if err != nil {
		writeJSONError(w, http.StatusNotFound, "booking not found")
		return
	}

	access := resolveBookingAccess(r.Context(), h.bookingService.Store(), b, uid, role)
	if !access.isCustomer && !access.isAssignedProf && !access.isAdmin {
		writeJSONError(w, http.StatusForbidden, "forbidden: you do not have access to this booking")
		return
	}

	response.JSON(w, http.StatusOK, b)
}

func (h *BookingHandler) HandleListBookings(w http.ResponseWriter, r *http.Request) {
	uid, role, ok := callerContext(r)
	if !ok {
		writeJSONError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	if role == "prof" {
		p, err := h.bookingService.Store().GetPROFByUserID(r.Context(), uid)
		if err != nil {
			response.JSON(w, http.StatusOK, []booking.Booking{})
			return
		}
		list, err := h.bookingService.Store().ListBookingsByProf(r.Context(), p.ID)
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "failed to list bookings")
			return
		}
		if list == nil {
			list = []booking.Booking{}
		}
		response.JSON(w, http.StatusOK, list)
		return
	}

	list, err := h.bookingService.ListBookings(r.Context(), uid)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "failed to list bookings")
		return
	}
	if list == nil {
		list = []booking.Booking{}
	}

	response.JSON(w, http.StatusOK, list)
}

// HandleListAvailableBookings returns claimable searching bookings matching the verified caller's trade.
func (h *BookingHandler) HandleListAvailableBookings(w http.ResponseWriter, r *http.Request) {
	uid, _, ok := callerContext(r)
	if !ok {
		writeJSONError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	p, err := h.bookingService.Store().GetPROFByUserID(r.Context(), uid)
	if err != nil {
		writeJSONError(w, http.StatusForbidden, "professional profile required")
		return
	}
	if p.KYCStatus != prof.KYCVerified || !p.IsAvailable {
		response.JSON(w, http.StatusOK, []booking.Booking{})
		return
	}
	all, err := h.bookingService.Store().ListAllBookings(r.Context())
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "failed to list available jobs")
		return
	}
	available := make([]booking.Booking, 0)
	for _, b := range all {
		if b.AssignedProfID == nil && b.Status == booking.StatusSearching && b.TradeID == p.TradeID {
			available = append(available, b)
		}
	}
	response.JSON(w, http.StatusOK, available)
}

type CancelRequest struct {
	Reason string `json:"reason"`
}

func (h *BookingHandler) HandleCancelBooking(w http.ResponseWriter, r *http.Request) {
	uid, role, ok := callerContext(r)
	if !ok {
		writeJSONError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid booking id")
		return
	}

	existing, err := h.bookingService.GetBooking(r.Context(), id)
	if err != nil {
		writeJSONError(w, http.StatusNotFound, "booking not found")
		return
	}
	access := resolveBookingAccess(r.Context(), h.bookingService.Store(), existing, uid, role)
	if !access.isCustomer && !access.isAdmin {
		writeJSONError(w, http.StatusForbidden, "forbidden: only booking owner or admin can cancel")
		return
	}

	var req CancelRequest
	_ = json.NewDecoder(r.Body).Decode(&req)
	if req.Reason == "" {
		req.Reason = "Customer requested cancellation"
	}

	b, err := h.bookingService.CancelBooking(r.Context(), id, req.Reason)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	response.JSON(w, http.StatusOK, b)
}
