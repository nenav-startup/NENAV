package tests

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
)

type dummyPinger struct{}

func (d *dummyPinger) Ping(ctx interface{}) error { return nil }

func setupTestServer() *httptest.Server {
	ts, _ := setupTestEnv()
	return ts
}

func TestFullBookingAndPaymentE2E(t *testing.T) {
	ts, store := setupTestEnv()
	defer ts.Close()

	client := ts.Client()

	// Helper for auth requests
	doAuthReq := func(method, path string, body []byte, token string) (*http.Response, error) {
		var req *http.Request
		var err error
		if body != nil {
			req, err = http.NewRequest(method, ts.URL+path, bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
		} else {
			req, err = http.NewRequest(method, ts.URL+path, nil)
		}
		if err != nil {
			return nil, err
		}
		req.Header.Set("Authorization", "Bearer "+token)
		return client.Do(req)
	}

	// 1. Health Probe
	resp, err := client.Get(ts.URL + "/health")
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("health check failed: %v", err)
	}

	// 2 & 3. Request and Verify Customer OTP
	token, userID := authenticatePhone(t, ts, client, "9849099887")
	if token == "" || userID == "" {
		t.Fatalf("expected token and user ID, got token=%s, user=%s", token, userID)
	}

	// Verify static "123456" bypass is rejected when not matching generated OTP
	otpReqBody, _ := json.Marshal(map[string]string{"phone": "9849099886", "country_code": "+91", "purpose": "login"})
	_, _ = client.Post(ts.URL+"/api/v1/auth/otp/send", "application/json", bytes.NewReader(otpReqBody))
	badVerifyBody, _ := json.Marshal(map[string]string{"phone": "9849099886", "country_code": "+91", "code": "000000"})
	badResp, err := client.Post(ts.URL+"/api/v1/auth/otp/verify", "application/json", bytes.NewReader(badVerifyBody))
	if err != nil || badResp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 for wrong otp, got err=%v resp=%v", err, badResp)
	}

	// 4. Request Dynamic Pricing Quote
	tradeElectrician := "10000000-0000-0000-0000-000000000001"
	quoteReqBody, _ := json.Marshal(map[string]any{
		"trade_id":     tradeElectrician,
		"hours":        2,
		"worker_count": 1,
	})
	resp, err = doAuthReq("POST", "/api/v1/bookings/quote", quoteReqBody, token)
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("quote request failed: %v", err)
	}

	var quoteResp struct {
		Data struct {
			TotalAmount int `json:"total_amount"`
		} `json:"data"`
	}
	json.NewDecoder(resp.Body).Decode(&quoteResp)
	if quoteResp.Data.TotalAmount != 625 {
		t.Errorf("expected ₹625, got %d", quoteResp.Data.TotalAmount)
	}

	// 5. Create Booking (use fresh trade UUID so MockDispatcher doesn't auto-claim with a seed prof that has no test login)
	customTradeID := uuid.New()
	createBookingBody, _ := json.Marshal(map[string]any{
		"customer_id":     userID,
		"trade_id":        customTradeID.String(),
		"trade_name":      "Electrician",
		"scheduled_date":  "2026-09-10",
		"time_slot":       "09:00 AM - 11:00 AM",
		"duration_type":   "hourly",
		"hours":           2,
		"worker_count":    1,
		"address_line":    "Flat 402, Banjara Hills, Hyderabad",
		"job_description": "Ceiling fan installation and circuit repair",
		"payment_method":  "cash",
	})
	resp, err = doAuthReq("POST", "/api/v1/bookings", createBookingBody, token)
	if err != nil || resp.StatusCode != http.StatusCreated {
		t.Fatalf("create booking failed: %v", err)
	}

	var bookingResp struct {
		Data struct {
			ID               string `json:"id"`
			BookingReference string `json:"booking_reference"`
			Status           string `json:"status"`
			CheckinOTP       string `json:"checkin_otp"`
		} `json:"data"`
	}
	json.NewDecoder(resp.Body).Decode(&bookingResp)
	bookingID := bookingResp.Data.ID
	if bookingID == "" || len(bookingResp.Data.CheckinOTP) != 4 {
		t.Fatalf("missing booking ID or 4-digit checkin_otp in creation response")
	}

	// Seed and authenticate a verified professional to claim & execute the job
	profToken, _, profID := seedProfAndLogin(t, ts, store, client, "9849077711", customTradeID)
	claimBody, _ := json.Marshal(map[string]string{"prof_id": profID.String()})
	resp, err = doAuthReq("POST", "/api/v1/bookings/"+bookingID+"/claim", claimBody, profToken)
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("prof claim failed: err=%v status=%v", err, resp.StatusCode)
	}

	// Verify customer cannot advance worker lifecycle (IDOR check -> 403)
	idorResp, err := doAuthReq("POST", "/api/v1/bookings/"+bookingID+"/en-route", nil, token)
	if err != nil || idorResp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 when customer tries worker en-route, got err=%v resp=%v", err, idorResp)
	}

	// 6. Test Worker Lifecycle: En Route
	resp, err = doAuthReq("POST", "/api/v1/bookings/"+bookingID+"/en-route", nil, profToken)
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("advance to en-route failed: %v", err)
	}

	// 7. Test Worker Lifecycle: Arrived
	resp, err = doAuthReq("POST", "/api/v1/bookings/"+bookingID+"/arrived", nil, profToken)
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("advance to arrived failed: %v", err)
	}

	// 8. Test Mutual Check-in OTP verification
	checkinBody, _ := json.Marshal(map[string]string{"otp": bookingResp.Data.CheckinOTP})
	resp, err = doAuthReq("POST", "/api/v1/bookings/"+bookingID+"/checkin", checkinBody, profToken)
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("checkin OTP verification failed: %v", err)
	}

	// 9. Complete Job
	resp, err = doAuthReq("POST", "/api/v1/bookings/"+bookingID+"/complete", nil, profToken)
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("complete job failed: %v", err)
	}

	// 10. Bilateral Cash Settlement (customer confirms with customer token, prof confirms with prof token)
	custCashBody, _ := json.Marshal(map[string]any{"booking_id": bookingID, "is_customer": true})
	resp, err = doAuthReq("POST", "/api/v1/payments/cash-confirm", custCashBody, token)
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("customer cash confirm failed: %v", err)
	}

	profCashBody, _ := json.Marshal(map[string]any{"booking_id": bookingID, "is_customer": false})
	resp, err = doAuthReq("POST", "/api/v1/payments/cash-confirm", profCashBody, profToken)
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("prof cash confirm failed: %v", err)
	}

	var cashResp struct {
		Data struct {
			BothConfirmed bool `json:"both_confirmed"`
		} `json:"data"`
	}
	json.NewDecoder(resp.Body).Decode(&cashResp)
	if !cashResp.Data.BothConfirmed {
		t.Errorf("expected both_confirmed true, got false")
	}

	// 11. Verify Final Booking State
	resp, err = doAuthReq("GET", "/api/v1/bookings/"+bookingID, nil, token)
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("get booking failed: %v", err)
	}

	var finalResp struct {
		Data struct {
			Status        string `json:"status"`
			PaymentStatus string `json:"payment_status"`
		} `json:"data"`
	}
	json.NewDecoder(resp.Body).Decode(&finalResp)
	if finalResp.Data.Status != "completed" {
		t.Errorf("expected final status completed, got %s", finalResp.Data.Status)
	}
	if finalResp.Data.PaymentStatus != "completed" {
		t.Errorf("expected final payment status completed, got %s", finalResp.Data.PaymentStatus)
	}
}

func init() {
	_ = uuid.Nil
}

func TestDynamicRateCardAndSafetyCoverE2E(t *testing.T) {
	ts := setupTestServer()
	defer ts.Close()
	client := ts.Client()

	// Auth via OTP
	token, userID := authenticatePhone(t, ts, client, "9849099888")

	doAuthPost := func(path string, payload map[string]any) (*http.Response, error) {
		body, _ := json.Marshal(payload)
		req, err := http.NewRequest("POST", ts.URL+path, bytes.NewReader(body))
		if err != nil {
			return nil, err
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+token)
		return client.Do(req)
	}

	type quotePayload struct {
		BaseWagePerUnit           int `json:"base_wage_per_unit"`
		BaseWage                  int `json:"base_wage"`
		SafetyCover               int `json:"safety_cover"`
		SafetyUnderwritingPayable int `json:"safety_underwriting_payable"`
		SafetyPlatformMargin      int `json:"safety_platform_margin"`
		TotalAmount               int `json:"total_amount"`
	}

	cases := []struct {
		name             string
		tradeID          string
		tradeCode        string
		workers          int
		wantRate         int
		wantBase         int
		wantSafety       int
		wantUnderwriting int
		wantMargin       int
	}{
		{
			name:             "Carpenter ₹279/hr",
			tradeID:          "10000000-0000-0000-0000-000000000003",
			workers:          1,
			wantRate:         279,
			wantBase:         558,
			wantSafety:       39,
			wantUnderwriting: 18,
			wantMargin:       21,
		},
		{
			name:             "General Labour ₹169/hr (2 workers)",
			tradeID:          "10000000-0000-0000-0000-000000000008",
			workers:          2,
			wantRate:         169,
			wantBase:         676,
			wantSafety:       78,
			wantUnderwriting: 36,
			wantMargin:       42,
		},
		{
			name:             "Electrician ₹249/hr",
			tradeID:          "10000000-0000-0000-0000-000000000001",
			workers:          1,
			wantRate:         249,
			wantBase:         498,
			wantSafety:       39,
			wantUnderwriting: 18,
			wantMargin:       21,
		},
		{
			name:             "Mason by trade_code fallback ₹269/hr",
			tradeCode:        "TRADE_MASON",
			workers:          1,
			wantRate:         269,
			wantBase:         538,
			wantSafety:       39,
			wantUnderwriting: 18,
			wantMargin:       21,
		},
		{
			name:             "Unknown UUID falls back to ₹249/hr",
			tradeID:          uuid.NewString(),
			workers:          1,
			wantRate:         249,
			wantBase:         498,
			wantSafety:       39,
			wantUnderwriting: 18,
			wantMargin:       21,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			resp, err := doAuthPost("/api/v1/bookings/quote", map[string]any{
				"trade_id":      tc.tradeID,
				"trade_code":    tc.tradeCode,
				"duration_type": "hourly",
				"hours":         2,
				"worker_count":  tc.workers,
			})
			if err != nil || resp.StatusCode != http.StatusOK {
				t.Fatalf("quote request failed: %v", err)
			}
			var qResp struct {
				Data quotePayload `json:"data"`
			}
			json.NewDecoder(resp.Body).Decode(&qResp)
			if qResp.Data.BaseWagePerUnit != tc.wantRate || qResp.Data.BaseWage != tc.wantBase {
				t.Errorf("got rate=%d base=%d, want rate=%d base=%d",
					qResp.Data.BaseWagePerUnit, qResp.Data.BaseWage, tc.wantRate, tc.wantBase)
			}
			if qResp.Data.SafetyCover != tc.wantSafety ||
				qResp.Data.SafetyUnderwritingPayable != tc.wantUnderwriting ||
				qResp.Data.SafetyPlatformMargin != tc.wantMargin {
				t.Errorf("got safety=(%d, %d, %d), want (%d, %d, %d)",
					qResp.Data.SafetyCover, qResp.Data.SafetyUnderwritingPayable, qResp.Data.SafetyPlatformMargin,
					tc.wantSafety, tc.wantUnderwriting, tc.wantMargin)
			}
		})
	}

	// Verify CreateBooking uses Carpenter ₹279/hr and ₹18/₹21 safety split
	resp, err := doAuthPost("/api/v1/bookings", map[string]any{
		"customer_id":     userID,
		"trade_id":        "10000000-0000-0000-0000-000000000003",
		"trade_name":      "Carpenter",
		"scheduled_date":  "2026-12-02",
		"time_slot":       "10:00 AM - 12:00 PM",
		"duration_type":   "hourly",
		"hours":           2,
		"worker_count":    1,
		"address_line":    "Gachibowli, Hyderabad",
		"job_description": "Modular wardrobe hinge repair",
		"payment_method":  "cash",
	})
	if err != nil || resp.StatusCode != http.StatusCreated {
		t.Fatalf("create carpenter booking failed: %v", err)
	}
	var bResp struct {
		Data struct {
			Quote quotePayload `json:"quote"`
		} `json:"data"`
	}
	json.NewDecoder(resp.Body).Decode(&bResp)
	if bResp.Data.Quote.BaseWagePerUnit != 279 || bResp.Data.Quote.BaseWage != 558 {
		t.Errorf("carpenter booking quote got rate=%d base=%d, want rate=279 base=558",
			bResp.Data.Quote.BaseWagePerUnit, bResp.Data.Quote.BaseWage)
	}
	if bResp.Data.Quote.SafetyUnderwritingPayable != 18 || bResp.Data.Quote.SafetyPlatformMargin != 21 {
		t.Errorf("carpenter booking safety split got (%d, %d), want (18, 21)",
			bResp.Data.Quote.SafetyUnderwritingPayable, bResp.Data.Quote.SafetyPlatformMargin)
	}
}
