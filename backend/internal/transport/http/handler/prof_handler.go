package handler

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/nenav/nenav/backend/internal/domain/payment"
	"github.com/nenav/nenav/backend/internal/domain/privacy"
	"github.com/nenav/nenav/backend/internal/domain/prof"
	"github.com/nenav/nenav/backend/internal/repository"
	"github.com/nenav/nenav/backend/internal/transport/http/response"
)

type ProfHandler struct {
	store repository.Store
}

func NewProfHandler(s repository.Store) *ProfHandler {
	return &ProfHandler{store: s}
}

func sanitizePublicProf(p prof.ProfProfile) prof.ProfProfile {
	p.Phone = privacy.MaskPhoneNumber(p.Phone)
	p.Latitude, p.Longitude = privacy.FuzzGPSCoordinates(p.Latitude, p.Longitude)
	return p
}

func (h *ProfHandler) HandleListPROFs(w http.ResponseWriter, r *http.Request) {
	profs, err := h.store.ListPROFs(r.Context())
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "failed to list professionals")
		return
	}
	sanitized := make([]prof.ProfProfile, len(profs))
	for i, p := range profs {
		sanitized[i] = sanitizePublicProf(p)
	}
	response.JSON(w, http.StatusOK, sanitized)
}

func (h *ProfHandler) HandleGetPROF(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid prof id")
		return
	}

	p, err := h.store.GetPROFByID(r.Context(), id)
	if err != nil {
		writeJSONError(w, http.StatusNotFound, "professional not found")
		return
	}

	response.JSON(w, http.StatusOK, sanitizePublicProf(*p))
}

// HandleGetMyPROF returns the authenticated professional's own full profile and ledger balance.
func (h *ProfHandler) HandleGetMyPROF(w http.ResponseWriter, r *http.Request) {
	uid, _, ok := callerContext(r)
	if !ok {
		writeJSONError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	p, err := h.store.GetPROFByUserID(r.Context(), uid)
	if err != nil {
		writeJSONError(w, http.StatusNotFound, "professional profile not found")
		return
	}
	_, balancePaise, _ := h.store.ListLedgerEntriesByOwner(r.Context(), payment.OwnerWorker, &p.ID)
	response.JSON(w, http.StatusOK, map[string]any{
		"prof":                 p,
		"ledger_balance_paise": balancePaise,
	})
}

type updateAvailabilityRequest struct {
	IsAvailable bool     `json:"is_available"`
	Latitude    *float64 `json:"latitude,omitempty"`
	Longitude   *float64 `json:"longitude,omitempty"`
}

// HandleUpdateAvailability toggles a verified professional's availability and optional location.
func (h *ProfHandler) HandleUpdateAvailability(w http.ResponseWriter, r *http.Request) {
	uid, _, ok := callerContext(r)
	if !ok {
		writeJSONError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	p, err := h.store.GetPROFByUserID(r.Context(), uid)
	if err != nil {
		writeJSONError(w, http.StatusNotFound, "professional profile not found")
		return
	}
	var req updateAvailabilityRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid request payload")
		return
	}
	if req.IsAvailable && p.KYCStatus != prof.KYCVerified {
		writeJSONError(w, http.StatusForbidden, "cannot go online before kyc verification")
		return
	}
	p.IsAvailable = req.IsAvailable
	if req.Latitude != nil {
		p.Latitude = *req.Latitude
	}
	if req.Longitude != nil {
		p.Longitude = *req.Longitude
	}
	p.UpdatedAt = time.Now()
	if err := h.store.UpdatePROF(r.Context(), p); err != nil {
		writeJSONError(w, http.StatusInternalServerError, "failed to update availability")
		return
	}
	response.JSON(w, http.StatusOK, p)
}

// HandleListMyPayouts returns payouts and immutable ledger entries for the authenticated professional.
func (h *ProfHandler) HandleListMyPayouts(w http.ResponseWriter, r *http.Request) {
	uid, _, ok := callerContext(r)
	if !ok {
		writeJSONError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	p, err := h.store.GetPROFByUserID(r.Context(), uid)
	if err != nil {
		writeJSONError(w, http.StatusNotFound, "professional profile not found")
		return
	}
	payouts, err := h.store.ListPayoutsByProf(r.Context(), p.ID)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "failed to list payouts")
		return
	}
	entries, balancePaise, err := h.store.ListLedgerEntriesByOwner(r.Context(), payment.OwnerWorker, &p.ID)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "failed to list ledger entries")
		return
	}
	response.JSON(w, http.StatusOK, map[string]any{
		"prof_id":        p.ID,
		"balance_paise":  balancePaise,
		"payouts":        payouts,
		"ledger_entries": entries,
	})
}
