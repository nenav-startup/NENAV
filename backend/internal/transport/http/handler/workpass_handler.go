package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/nenav/nenav/backend/internal/domain/booking"
	"github.com/nenav/nenav/backend/internal/domain/payment"
	"github.com/nenav/nenav/backend/internal/repository"
	"github.com/nenav/nenav/backend/internal/transport/http/response"
)

// WorkPassHandler manages customer WorkPass recurring plans.
type WorkPassHandler struct {
	store repository.Store
}

// NewWorkPassHandler creates a new WorkPassHandler.
func NewWorkPassHandler(store repository.Store) *WorkPassHandler {
	return &WorkPassHandler{store: store}
}

type createWorkPassRequest struct {
	PlanType string `json:"plan_type"`
	TradeID  string `json:"trade_id,omitempty"`
	ProfID   string `json:"prof_id,omitempty"`
}

// HandleCreateWorkPass activates a weekly or monthly WorkPass subscription for the caller.
func (h *WorkPassHandler) HandleCreateWorkPass(w http.ResponseWriter, r *http.Request) {
	uid, _, ok := callerContext(r)
	if !ok {
		writeJSONError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req createWorkPassRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid request payload")
		return
	}

	plan := strings.ToLower(strings.TrimSpace(req.PlanType))
	priceINR, dur, err := booking.WorkPassPriceINR(plan)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	if existing, err := h.store.GetActiveWorkPassByUser(r.Context(), uid); err == nil && existing != nil {
		writeJSONError(w, http.StatusConflict, "active workpass subscription already exists")
		return
	}

	var tradeID, profID *uuid.UUID
	if req.TradeID != "" {
		if parsed, err := uuid.Parse(req.TradeID); err == nil {
			tradeID = &parsed
		}
	}
	if req.ProfID != "" {
		if parsed, err := uuid.Parse(req.ProfID); err == nil {
			profID = &parsed
		}
	}

	now := time.Now()
	wp := &booking.WorkPass{
		ID:        uuid.New(),
		UserID:    uid,
		TradeID:   tradeID,
		ProfID:    profID,
		PlanType:  plan,
		Status:    booking.WorkPassStatusActive,
		StartsAt:  now,
		ExpiresAt: now.Add(dur),
		CreatedAt: now,
	}
	if err := h.store.CreateWorkPass(r.Context(), wp); err != nil {
		writeJSONError(w, http.StatusInternalServerError, "failed to activate workpass")
		return
	}

	_ = h.store.PostDoubleEntry(
		r.Context(),
		nil,
		"workpass:"+wp.ID.String(),
		payment.OwnerCustomer,
		&uid,
		payment.OwnerPlatform,
		nil,
		int64(priceINR)*100,
		"WorkPass subscription fee ("+plan+")",
	)

	response.Created(w, map[string]any{
		"workpass":  wp,
		"price_inr": priceINR,
	})
}

// HandleListWorkPasses returns all WorkPass subscriptions belonging to the caller.
func (h *WorkPassHandler) HandleListWorkPasses(w http.ResponseWriter, r *http.Request) {
	uid, _, ok := callerContext(r)
	if !ok {
		writeJSONError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	list, err := h.store.ListWorkPassesByUser(r.Context(), uid)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "failed to list workpasses")
		return
	}
	if list == nil {
		list = []booking.WorkPass{}
	}
	response.JSON(w, http.StatusOK, list)
}

// HandleCancelWorkPass cancels a caller-owned WorkPass subscription.
func (h *WorkPassHandler) HandleCancelWorkPass(w http.ResponseWriter, r *http.Request) {
	uid, _, ok := callerContext(r)
	if !ok {
		writeJSONError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid workpass id")
		return
	}

	list, err := h.store.ListWorkPassesByUser(r.Context(), uid)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "failed to load workpasses")
		return
	}

	var target *booking.WorkPass
	for i := range list {
		if list[i].ID == id {
			target = &list[i]
			break
		}
	}
	if target == nil {
		writeJSONError(w, http.StatusNotFound, "workpass not found")
		return
	}

	target.Status = booking.WorkPassStatusCancelled
	if err := h.store.UpdateWorkPass(r.Context(), target); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			writeJSONError(w, http.StatusNotFound, "workpass not found")
			return
		}
		writeJSONError(w, http.StatusInternalServerError, "failed to cancel workpass")
		return
	}
	response.JSON(w, http.StatusOK, target)
}
