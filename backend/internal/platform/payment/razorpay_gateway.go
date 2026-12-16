package payment

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/nenav/nenav/backend/internal/domain/payment"
)

// RazorpayGateway implements payment.Gateway using Razorpay REST API and HMAC-SHA256 verification.
type RazorpayGateway struct {
	keyID         string
	keySecret     string
	webhookSecret string
	httpClient    *http.Client
	baseURL       string
}

// NewRazorpayGateway creates a live Razorpay gateway client.
func NewRazorpayGateway(keyID, keySecret, webhookSecret string) *RazorpayGateway {
	return &RazorpayGateway{
		keyID:         keyID,
		keySecret:     keySecret,
		webhookSecret: webhookSecret,
		httpClient:    &http.Client{Timeout: 10 * time.Second},
		baseURL:       "https://api.razorpay.com/v1",
	}
}

func (g *RazorpayGateway) CreateOrder(ctx context.Context, amount int, currency, receipt string) (*payment.GatewayOrder, error) {
	if g.keyID == "" || g.keySecret == "" {
		return nil, errors.New("razorpay credentials not configured")
	}
	if currency == "" {
		currency = "INR"
	}
	payload, _ := json.Marshal(map[string]any{
		"amount":   amount * 100, // Razorpay expects paise
		"currency": currency,
		"receipt":  receipt,
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, g.baseURL+"/orders", bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	req.SetBasicAuth(g.keyID, g.keySecret)
	req.Header.Set("Content-Type", "application/json")

	resp, err := g.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("razorpay create order: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("razorpay create order status %d: %s", resp.StatusCode, string(body))
	}

	var out struct {
		ID      string `json:"id"`
		Amount  int    `json:"amount"`
		Receipt string `json:"receipt"`
	}
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, fmt.Errorf("decode razorpay order: %w", err)
	}
	return &payment.GatewayOrder{
		OrderID: out.ID,
		Amount:  out.Amount / 100,
		Receipt: out.Receipt,
	}, nil
}

// VerifySignature validates Razorpay's HMAC-SHA256 payment signature: HMAC(orderID + "|" + paymentID, keySecret).
func (g *RazorpayGateway) VerifySignature(_ context.Context, orderID, paymentID, signature string) error {
	if g.keySecret == "" {
		return errors.New("razorpay key secret not configured")
	}
	if orderID == "" || paymentID == "" || signature == "" {
		return errors.New("missing order_id, payment_id, or signature")
	}
	mac := hmac.New(sha256.New, []byte(g.keySecret))
	_, _ = mac.Write([]byte(orderID + "|" + paymentID))
	expected := hex.EncodeToString(mac.Sum(nil))
	if !hmac.Equal([]byte(expected), []byte(signature)) {
		return errors.New("invalid razorpay payment signature")
	}
	return nil
}

// VerifyWebhookSignature validates X-Razorpay-Signature against the raw webhook request body.
func VerifyWebhookSignature(rawBody []byte, signature, webhookSecret string) error {
	if webhookSecret == "" {
		return errors.New("webhook secret not configured")
	}
	if signature == "" {
		return errors.New("missing X-Razorpay-Signature header")
	}
	mac := hmac.New(sha256.New, []byte(webhookSecret))
	_, _ = mac.Write(rawBody)
	expected := hex.EncodeToString(mac.Sum(nil))
	if !hmac.Equal([]byte(expected), []byte(signature)) {
		return errors.New("invalid webhook signature")
	}
	return nil
}

func (g *RazorpayGateway) ProcessRefund(ctx context.Context, paymentID string, amount int) (*payment.GatewayRefund, error) {
	if g.keyID == "" || g.keySecret == "" {
		return nil, errors.New("razorpay credentials not configured")
	}
	payload, _ := json.Marshal(map[string]any{
		"amount": amount * 100,
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, fmt.Sprintf("%s/payments/%s/refund", g.baseURL, paymentID), bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	req.SetBasicAuth(g.keyID, g.keySecret)
	req.Header.Set("Content-Type", "application/json")

	resp, err := g.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("razorpay refund: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("razorpay refund status %d: %s", resp.StatusCode, string(body))
	}

	var out struct {
		ID     string `json:"id"`
		Status string `json:"status"`
	}
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, fmt.Errorf("decode razorpay refund: %w", err)
	}
	return &payment.GatewayRefund{
		RefundID: out.ID,
		Status:   out.Status,
	}, nil
}
