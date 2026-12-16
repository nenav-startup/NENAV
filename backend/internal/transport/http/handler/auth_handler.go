package handler

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/google/uuid"
	"github.com/nenav/nenav/backend/internal/repository"
	"github.com/nenav/nenav/backend/internal/service"
	"github.com/nenav/nenav/backend/internal/transport/http/response"
	"github.com/nenav/nenav/backend/internal/transport/middleware"
)

type AuthHandler struct {
	auth        *service.AuthService
	privacy     *service.PrivacyService
	allowDevOTP bool
}

func NewAuthHandler(auth *service.AuthService, privacy *service.PrivacyService, allowDevOTP ...bool) *AuthHandler {
	devOTP := false
	if len(allowDevOTP) > 0 {
		devOTP = allowDevOTP[0]
	}
	return &AuthHandler{
		auth:        auth,
		privacy:     privacy,
		allowDevOTP: devOTP,
	}
}

type SendOTPRequest struct {
	Phone       string `json:"phone"`
	CountryCode string `json:"country_code"`
	Purpose     string `json:"purpose"`
}

func (h *AuthHandler) HandleSendOTP(w http.ResponseWriter, r *http.Request) {
	var req SendOTPRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid request payload")
		return
	}

	code, err := h.auth.SendOTP(r.Context(), req.CountryCode, req.Phone, req.Purpose)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	resp := map[string]any{
		"message": "OTP sent successfully",
		"phone":   req.CountryCode + req.Phone,
	}
	if h.allowDevOTP {
		resp["code"] = code
		resp["otp"] = code
	}

	response.JSON(w, http.StatusOK, resp)
}

type VerifyOTPRequest struct {
	Phone       string `json:"phone"`
	CountryCode string `json:"country_code"`
	Code        string `json:"code"`
}

func (h *AuthHandler) HandleVerifyOTP(w http.ResponseWriter, r *http.Request) {
	var req VerifyOTPRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid request payload")
		return
	}

	user, session, err := h.auth.VerifyOTP(r.Context(), req.CountryCode, req.Phone, req.Code)
	if err != nil {
		writeJSONError(w, http.StatusUnauthorized, "invalid or expired otp")
		return
	}

	response.JSON(w, http.StatusOK, map[string]any{
		"user":       user,
		"token":      session.Token,
		"expires_at": session.ExpiresAt,
	})
}

type DeleteAccountRequest struct {
	Reason string `json:"reason"`
}

// HandleDeleteAccount performs statutory DPDP Act 2023 account erasure and PII anonymization.
func (h *AuthHandler) HandleDeleteAccount(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(middleware.UserIDKey).(uuid.UUID)
	if !ok || userID == uuid.Nil {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}

	var req DeleteAccountRequest
	if r.Body != nil {
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil && !errors.Is(err, io.EOF) {
			http.Error(w, `{"error":"invalid request payload"}`, http.StatusBadRequest)
			return
		}
	}
	if req.Reason == "" {
		req.Reason = "User requested account deletion under DPDP Act 2023"
	}

	dsr, err := h.privacy.RequestErasure(r.Context(), userID, req.Reason)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			http.Error(w, `{"error":"user not found"}`, http.StatusNotFound)
			return
		}
		http.Error(w, `{"error":"`+err.Error()+`"}`, http.StatusInternalServerError)
		return
	}

	response.JSON(w, http.StatusOK, map[string]any{
		"message":      "Account erased and PII anonymized under DPDP Act 2023.",
		"erased":       true,
		"dsr_id":       dsr.ID,
		"sla_deadline": dsr.SLADeadline,
		"status":       dsr.Status,
	})
}
