package tests

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/nenav/nenav/backend/internal/config"
	"github.com/nenav/nenav/backend/internal/domain/booking"
	"github.com/nenav/nenav/backend/internal/observability"
	platformpay "github.com/nenav/nenav/backend/internal/platform/payment"
	"github.com/nenav/nenav/backend/internal/repository"
	router "github.com/nenav/nenav/backend/internal/transport/http"
)

func TestReadyMetricsAndRazorpayWebhook(t *testing.T) {
	cfg := &config.Config{}
	cfg.App.Env = "test"
	cfg.App.Port = "8080"
	cfg.App.ShutdownTimeout = 15 * time.Second
	cfg.CORS.AllowedOrigins = []string{"*"}
	cfg.Auth.JWTSecret = "test-secret-key-at-least-32-characters-long"
	cfg.Auth.OTPExpiry = 5 * time.Minute
	cfg.Auth.RefreshTokenTTL = 24 * time.Hour
	cfg.Auth.AllowDevOTP = true
	cfg.Payment.RazorpayKeySecret = "rzp_test_secret_123456"
	cfg.Payment.RazorpayWebhookSecret = "whsec_test_123456"

	store := repository.NewMemoryStore()
	h := router.New(router.Deps{
		Config: cfg,
		Logger: observability.NewLogger("error", nil),
		Store:  store,
	})
	ts := httptest.NewServer(h)
	defer ts.Close()
	client := ts.Client()

	// 1. /ready must not panic when DB and Cache are nil (in-memory fallback)
	resp, err := client.Get(ts.URL + "/ready")
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 on /ready in fallback mode, got err=%v resp=%v", err, resp)
	}
	resp.Body.Close()

	// 2. /metrics exposes Prometheus text format
	resp, err = client.Get(ts.URL + "/metrics")
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 on /metrics, got err=%v resp=%v", err, resp)
	}
	var metricsBuf bytes.Buffer
	_, _ = metricsBuf.ReadFrom(resp.Body)
	resp.Body.Close()
	if !strings.Contains(metricsBuf.String(), "nenav_http_requests_total") {
		t.Fatalf("expected nenav_http_requests_total in /metrics output")
	}

	// 3. Create an online booking and confirm via signed Razorpay webhook
	token, _ := authenticatePhone(t, ts, client, "9849088800")
	createBody, _ := json.Marshal(map[string]any{
		"trade_id":        "10000000-0000-0000-0000-000000000001",
		"duration_type":   "hourly",
		"scheduled_date":  "2026-12-10",
		"time_slot":       "10:00",
		"hours":           2,
		"worker_count":    1,
		"job_description": "Panel check",
		"payment_method":  "upi",
	})
	req, _ := http.NewRequest("POST", ts.URL+"/api/v1/bookings", bytes.NewReader(createBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err = client.Do(req)
	if err != nil || resp.StatusCode != http.StatusCreated {
		t.Fatalf("create booking failed: err=%v resp=%v", err, resp)
	}
	var bResp struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&bResp)
	resp.Body.Close()

	// Bad webhook signature -> 401
	whPayload, _ := json.Marshal(map[string]any{
		"event": "payment.captured",
		"payload": map[string]any{
			"payment": map[string]any{
				"entity": map[string]any{
					"id":       "pay_live_001",
					"order_id": "order_001",
					"notes":    map[string]string{"booking_id": bResp.Data.ID},
				},
			},
		},
	})
	badReq, _ := http.NewRequest("POST", ts.URL+"/api/v1/payments/webhook", bytes.NewReader(whPayload))
	badReq.Header.Set("Content-Type", "application/json")
	badReq.Header.Set("X-Razorpay-Signature", "forged")
	badResp, err := client.Do(badReq)
	if err != nil || badResp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 for forged webhook signature, got err=%v resp=%v", err, badResp)
	}
	badResp.Body.Close()

	// Valid HMAC-SHA256 webhook signature -> 200 and booking escrowed/assigned
	mac := hmac.New(sha256.New, []byte("whsec_test_123456"))
	_, _ = mac.Write(whPayload)
	validSig := hex.EncodeToString(mac.Sum(nil))

	goodReq, _ := http.NewRequest("POST", ts.URL+"/api/v1/payments/webhook", bytes.NewReader(whPayload))
	goodReq.Header.Set("Content-Type", "application/json")
	goodReq.Header.Set("X-Razorpay-Signature", validSig)
	goodResp, err := client.Do(goodReq)
	if err != nil || goodResp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 for valid webhook signature, got err=%v resp=%v", err, goodResp)
	}
	goodResp.Body.Close()

	// Verify RazorpayGateway HMAC payment verification directly
	gw := platformpay.NewRazorpayGateway("id", "rzp_test_secret_123456", "whsec_test_123456")
	pmac := hmac.New(sha256.New, []byte("rzp_test_secret_123456"))
	_, _ = pmac.Write([]byte("order_123|pay_456"))
	paySig := hex.EncodeToString(pmac.Sum(nil))
	if err := gw.VerifySignature(context.Background(), "order_123", "pay_456", paySig); err != nil {
		t.Fatalf("expected valid razorpay payment signature, got %v", err)
	}
	if err := gw.VerifySignature(context.Background(), "order_123", "pay_456", "bad"); err == nil {
		t.Fatal("expected invalid razorpay signature error")
	}
}

func TestADR0006CancellationFees(t *testing.T) {
	if got := booking.CalculateCancellationFee(booking.StatusSearching, 10*time.Minute, false); got != 0 {
		t.Fatalf("expected 0 pre-assign, got %d", got)
	}
	if got := booking.CalculateCancellationFee(booking.StatusAssigned, 3*time.Minute, false); got != 0 {
		t.Fatalf("expected 0 within 5m grace, got %d", got)
	}
	if got := booking.CalculateCancellationFee(booking.StatusEnRoute, 8*time.Minute, false); got != 149 {
		t.Fatalf("expected 149 en-route >5m, got %d", got)
	}
	if got := booking.CalculateCancellationFee(booking.StatusArrived, 15*time.Minute, false); got != 249 {
		t.Fatalf("expected 249 arrived no-show, got %d", got)
	}
	if got := booking.CalculateCancellationFee(booking.StatusArrived, 15*time.Minute, true); got != 0 {
		t.Fatalf("expected 0 with WorkPass waiver, got %d", got)
	}
}
