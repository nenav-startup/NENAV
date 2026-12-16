package tests

import (
	"bufio"
	"bytes"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func TestRealtimeLifecycleAndRaceConditions(t *testing.T) {
	ts, store := setupTestEnv()
	defer ts.Close()

	client := ts.Client()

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

	// 1. Authenticate Customer & Admin
	customerToken, _ := authenticatePhone(t, ts, client, "9849099887")
	adminToken, _ := seedAdminAndLogin(t, ts, store, client, "9849099880")

	// 2. Unauthenticated SSE Stream must return 401
	unauthResp, err := client.Get(ts.URL + "/api/v1/realtime/stream?channel=admin:marketplace")
	if err != nil {
		t.Fatalf("unauthenticated SSE request failed: %v", err)
	}
	unauthResp.Body.Close()
	if unauthResp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 for unauthenticated SSE stream, got %d", unauthResp.StatusCode)
	}

	// 2a. Non-admin customer must get 403 on admin:marketplace SSE channel
	custSSEReq, _ := http.NewRequest("GET", ts.URL+"/api/v1/realtime/stream?channel=admin:marketplace&token="+customerToken, nil)
	custSSEResp, err := client.Do(custSSEReq)
	if err != nil || custSSEResp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 for customer subscribing to admin:marketplace, got err=%v resp=%v", err, custSSEResp)
	}
	custSSEResp.Body.Close()

	// 2b. Connect admin to SSE Stream with ?token= query param (EventSource browser flow)
	sseReq, err := http.NewRequest("GET", ts.URL+"/api/v1/realtime/stream?channel=admin:marketplace&token="+adminToken, nil)
	if err != nil {
		t.Fatalf("failed to create SSE request: %v", err)
	}
	sseResp, err := client.Do(sseReq)
	if err != nil || sseResp.StatusCode != http.StatusOK {
		t.Fatalf("failed to connect to SSE stream: %v", err)
	}
	scanner := bufio.NewScanner(sseResp.Body)
	if !scanner.Scan() {
		sseResp.Body.Close()
		t.Fatalf("failed to read initial SSE stream preamble")
	}
	preamble := scanner.Text()
	sseResp.Body.Close()
	if !strings.Contains(preamble, "connected") {
		t.Errorf("expected connected message, got: %s", preamble)
	}

	// 3. Create a Cash Booking (automatically enters 'searching' status)
	tradeID := uuid.New()
	createReq, _ := json.Marshal(map[string]any{
		"trade_id":        tradeID.String(),
		"trade_name":      "AC Service & Repair",
		"duration_type":   "hourly",
		"scheduled_date":  "2026-09-15",
		"time_slot":       "14:00 - 16:00",
		"hours":           2,
		"worker_count":    1,
		"address_line":    "Hitech City, Madhapur, Hyderabad",
		"job_description": "Cooling issues in master bedroom split AC",
		"payment_method":  "cash",
	})
	bResp, err := doAuthReq("POST", "/api/v1/bookings", createReq, customerToken)
	if err != nil || bResp.StatusCode != http.StatusCreated {
		var errResp map[string]any
		if bResp != nil {
			json.NewDecoder(bResp.Body).Decode(&errResp)
			t.Fatalf("booking creation failed (status %d): %v", bResp.StatusCode, errResp)
		}
		t.Fatalf("booking creation failed: %v", err)
	}
	var newBooking struct {
		Data struct {
			ID         string `json:"id"`
			Status     string `json:"status"`
			CheckinOTP string `json:"checkin_otp"`
		} `json:"data"`
	}
	json.NewDecoder(bResp.Body).Decode(&newBooking)
	bookingID := newBooking.Data.ID

	// 4. Test Race Condition Protection (Master Prompt §12):
	// Professional A claims job -> succeeds.
	// Professional B claims same job -> receives 409 Conflict.
	profAToken, _, profA := seedProfAndLogin(t, ts, store, client, "9849011001", tradeID)
	profBToken, _, profB := seedProfAndLogin(t, ts, store, client, "9849011002", tradeID)

	claimABody, _ := json.Marshal(map[string]string{"prof_id": profA.String()})
	claimRespA, err := doAuthReq("POST", "/api/v1/bookings/"+bookingID+"/claim", claimABody, profAToken)
	if err != nil || claimRespA.StatusCode != http.StatusOK {
		t.Fatalf("prof A claim should succeed: %v, status: %d", err, claimRespA.StatusCode)
	}

	claimBBody, _ := json.Marshal(map[string]string{"prof_id": profB.String()})
	claimRespB, err := doAuthReq("POST", "/api/v1/bookings/"+bookingID+"/claim", claimBBody, profBToken)
	if err != nil {
		t.Fatalf("prof B claim request error: %v", err)
	}
	if claimRespB.StatusCode != http.StatusConflict {
		t.Fatalf("expected 409 Conflict for duplicate claim by Prof B, got: %d", claimRespB.StatusCode)
	}

	// 5. Professional transitions to En Route
	enRouteResp, err := doAuthReq("POST", "/api/v1/bookings/"+bookingID+"/en-route", nil, profAToken)
	if err != nil || enRouteResp.StatusCode != http.StatusOK {
		t.Fatalf("en-route failed: %v", err)
	}

	// 6. Professional streams GPS Location (Master Prompt §14)
	locBody, _ := json.Marshal(map[string]float64{
		"lat": 17.4435,
		"lng": 78.3842,
	})
	locResp, err := doAuthReq("POST", "/api/v1/bookings/"+bookingID+"/location", locBody, profAToken)
	if err != nil || locResp.StatusCode != http.StatusOK {
		t.Fatalf("location update failed: %v", err)
	}

	// 7. Professional Arrives
	arrivedResp, err := doAuthReq("POST", "/api/v1/bookings/"+bookingID+"/arrived", nil, profAToken)
	if err != nil || arrivedResp.StatusCode != http.StatusOK {
		t.Fatalf("arrived transition failed: %v", err)
	}

	// 8. Mutual Check-in using generated 4-digit code
	checkinBody, _ := json.Marshal(map[string]string{"otp": newBooking.Data.CheckinOTP})
	checkinResp, err := doAuthReq("POST", "/api/v1/bookings/"+bookingID+"/checkin", checkinBody, profAToken)
	if err != nil || checkinResp.StatusCode != http.StatusOK {
		t.Fatalf("checkin failed: %v", err)
	}

	// 9. Additional Work Handshake (Master Prompt §18):
	// Professional requests additional ₹350 (₹300 labor + ₹50 materials)
	addWorkBody, _ := json.Marshal(map[string]any{
		"labor_cost":    300,
		"material_cost": 50,
		"description":   "Capacitor replacement and copper brazing",
	})
	awResp, err := doAuthReq("POST", "/api/v1/bookings/"+bookingID+"/additional-work", addWorkBody, profAToken)
	if err != nil || awResp.StatusCode != http.StatusOK {
		t.Fatalf("additional work request failed: %v", err)
	}
	var awBooking struct {
		Data struct {
			Status         string `json:"status"`
			AdditionalWork struct {
				TotalAmount int `json:"total_amount"`
			} `json:"additional_work"`
		} `json:"data"`
	}
	json.NewDecoder(awResp.Body).Decode(&awBooking)
	if awBooking.Data.Status != "additional_work_pending" || awBooking.Data.AdditionalWork.TotalAmount != 350 {
		t.Fatalf("expected additional_work_pending with 350, got status: %s, total: %d",
			awBooking.Data.Status, awBooking.Data.AdditionalWork.TotalAmount)
	}

	// 10. Customer Approves Additional Work
	approveResp, err := doAuthReq("POST", "/api/v1/bookings/"+bookingID+"/additional-work/approve", nil, customerToken)
	if err != nil || approveResp.StatusCode != http.StatusOK {
		t.Fatalf("customer approve additional work failed: %v", err)
	}
	var approvedBooking struct {
		Data struct {
			Status string `json:"status"`
			Quote  struct {
				TotalAmount int `json:"total_amount"`
			} `json:"quote"`
		} `json:"data"`
	}
	json.NewDecoder(approveResp.Body).Decode(&approvedBooking)
	if approvedBooking.Data.Status != "in_progress" {
		t.Fatalf("expected in_progress after approval, got: %s", approvedBooking.Data.Status)
	}

	// 11. Complete Service
	compResp, err := doAuthReq("POST", "/api/v1/bookings/"+bookingID+"/complete", nil, profAToken)
	if err != nil || compResp.StatusCode != http.StatusOK {
		t.Fatalf("job completion failed: %v", err)
	}
}
