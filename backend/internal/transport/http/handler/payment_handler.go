package handler

import (
	"encoding/json"
	"io"
	"net/http"

	"github.com/google/uuid"
	platformpay "github.com/nenav/nenav/backend/internal/platform/payment"
	"github.com/nenav/nenav/backend/internal/service"
	"github.com/nenav/nenav/backend/internal/transport/http/response"
)

type PaymentHandler struct {
	paymentService *service.PaymentService
	webhookSecret  string
}

func NewPaymentHandler(p *service.PaymentService, webhookSecret ...string) *PaymentHandler {
	secret := ""
	if len(webhookSecret) > 0 {
		secret = webhookSecret[0]
	}
	return &PaymentHandler{paymentService: p, webhookSecret: secret}
}

type OnlineConfirmRequest struct {
	BookingID        string `json:"booking_id"`
	GatewayPaymentID string `json:"gateway_payment_id"`
	Signature        string `json:"signature"`
}

func (h *PaymentHandler) HandleOnlineConfirm(w http.ResponseWriter, r *http.Request) {
	uid, role, ok := callerContext(r)
	if !ok {
		writeJSONError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req OnlineConfirmRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid request payload")
		return
	}

	bID, err := uuid.Parse(req.BookingID)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid booking id")
		return
	}

	b, err := h.paymentService.Store().GetBookingByID(r.Context(), bID)
	if err != nil {
		writeJSONError(w, http.StatusNotFound, "booking not found")
		return
	}
	access := resolveBookingAccess(r.Context(), h.paymentService.Store(), b, uid, role)
	if !access.isCustomer && !access.isAdmin {
		writeJSONError(w, http.StatusForbidden, "forbidden: only booking owner can confirm payment")
		return
	}

	p, err := h.paymentService.ConfirmOnlinePayment(r.Context(), bID, req.GatewayPaymentID, req.Signature)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	response.JSON(w, http.StatusOK, map[string]any{
		"message": "Payment captured, searching for nearest verified professional",
		"payment": p,
	})
}

type CashConfirmRequest struct {
	BookingID  string `json:"booking_id"`
	IsCustomer bool   `json:"is_customer"` // derived from caller identity unless admin
}

func (h *PaymentHandler) HandleCashConfirm(w http.ResponseWriter, r *http.Request) {
	uid, role, ok := callerContext(r)
	if !ok {
		writeJSONError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req CashConfirmRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid request payload")
		return
	}

	bID, err := uuid.Parse(req.BookingID)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid booking id")
		return
	}

	b, err := h.paymentService.Store().GetBookingByID(r.Context(), bID)
	if err != nil {
		writeJSONError(w, http.StatusNotFound, "booking not found")
		return
	}
	access := resolveBookingAccess(r.Context(), h.paymentService.Store(), b, uid, role)
	if !access.isCustomer && !access.isAssignedProf && !access.isAdmin {
		writeJSONError(w, http.StatusForbidden, "forbidden: not a booking participant")
		return
	}

	isCustomer := access.isCustomer
	if access.isAdmin && !access.isCustomer && !access.isAssignedProf {
		isCustomer = req.IsCustomer
	} else if access.isAssignedProf && !access.isCustomer {
		isCustomer = false
	}

	p, bothConfirmed, err := h.paymentService.ConfirmCashPayment(r.Context(), bID, isCustomer)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	msg := "Cash confirmation recorded. Awaiting confirmation from other party."
	if bothConfirmed {
		msg = "Bilateral cash confirmation verified. Job settled and completed."
	}

	response.JSON(w, http.StatusOK, map[string]any{
		"message":        msg,
		"both_confirmed": bothConfirmed,
		"payment":        p,
	})
}

// HandleRazorpayWebhook verifies X-Razorpay-Signature and processes payment.captured events idempotently.
func (h *PaymentHandler) HandleRazorpayWebhook(w http.ResponseWriter, r *http.Request) {
	rawBody, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "failed to read webhook body")
		return
	}

	sig := r.Header.Get("X-Razorpay-Signature")
	if err := platformpay.VerifyWebhookSignature(rawBody, sig, h.webhookSecret); err != nil {
		writeJSONError(w, http.StatusUnauthorized, "invalid webhook signature")
		return
	}

	var evt struct {
		Event   string `json:"event"`
		Payload struct {
			Payment struct {
				Entity struct {
					ID      string            `json:"id"`
					OrderID string            `json:"order_id"`
					Notes   map[string]string `json:"notes"`
				} `json:"entity"`
			} `json:"payment"`
		} `json:"payload"`
	}
	if err := json.Unmarshal(rawBody, &evt); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid webhook json")
		return
	}

	if evt.Event == "payment.captured" {
		if bIDStr := evt.Payload.Payment.Entity.Notes["booking_id"]; bIDStr != "" {
			if bID, parseErr := uuid.Parse(bIDStr); parseErr == nil {
				_, _ = h.paymentService.ConfirmOnlinePayment(r.Context(), bID, evt.Payload.Payment.Entity.ID, "")
			}
		}
	}

	response.JSON(w, http.StatusOK, map[string]string{"status": "received"})
}
