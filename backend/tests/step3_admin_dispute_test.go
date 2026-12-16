package tests

import (
	"bytes"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/google/uuid"
)

func TestStep3AdminKYCBookingsAndDisputePartialSplit(t *testing.T) {
	ts, store := setupTestEnv()
	defer ts.Close()
	client := ts.Client()

	doAuthReq := func(method, path string, body any, token string) (*http.Response, error) {
		var bodyReader *bytes.Reader
		if body != nil {
			raw, err := json.Marshal(body)
			if err != nil {
				return nil, err
			}
			bodyReader = bytes.NewReader(raw)
		} else {
			bodyReader = bytes.NewReader(nil)
		}
		req, err := http.NewRequest(method, ts.URL+path, bodyReader)
		if err != nil {
			return nil, err
		}
		if body != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		return client.Do(req)
	}

	// 1. Unauthenticated requests to new admin endpoints must be rejected
	resp, err := client.Get(ts.URL + "/api/v1/admin/bookings")
	if err != nil {
		t.Fatalf("unauth /admin/bookings failed: %v", err)
	}
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 for unauthenticated /admin/bookings, got %d", resp.StatusCode)
	}

	resp, err = doAuthReq("POST", "/api/v1/admin/profs/"+uuid.NewString()+"/kyc", map[string]string{"status": "approved"}, "")
	if err != nil {
		t.Fatalf("unauth /admin/profs/{id}/kyc failed: %v", err)
	}
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 for unauthenticated /admin/profs/{id}/kyc, got %d", resp.StatusCode)
	}

	// 2. Authenticate customer & admin; verify non-admin gets 403 on admin endpoints
	customerToken, _ := authenticatePhone(t, ts, client, "9849011224")
	resp, err = doAuthReq("GET", "/api/v1/admin/bookings", nil, customerToken)
	if err != nil || resp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 for non-admin /admin/bookings, got err=%v status=%v", err, resp)
	}
	token, _ := seedAdminAndLogin(t, ts, store, client, "9849011220")

	// 3. List PROFs and test POST /api/v1/admin/profs/{id}/kyc
	resp, err = doAuthReq("GET", "/api/v1/profs/", nil, token)
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("list profs failed: err=%v status=%d", err, resp.StatusCode)
	}
	var profsResp struct {
		Data []struct {
			ID        string `json:"id"`
			KYCStatus string `json:"kyc_status"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&profsResp); err != nil {
		t.Fatalf("decode profs response: %v", err)
	}
	if len(profsResp.Data) == 0 {
		t.Fatal("expected seeded professionals")
	}
	profID := profsResp.Data[0].ID

	// Invalid status -> 400
	resp, err = doAuthReq("POST", "/api/v1/admin/profs/"+profID+"/kyc", map[string]string{"status": "pending"}, token)
	if err != nil || resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid kyc status, got err=%v status=%d", err, resp.StatusCode)
	}

	// Unknown prof ID -> 404
	resp, err = doAuthReq("POST", "/api/v1/admin/profs/"+uuid.NewString()+"/kyc", map[string]string{"status": "approved"}, token)
	if err != nil || resp.StatusCode != http.StatusNotFound {
		t.Fatalf("expected 404 for unknown prof id, got err=%v status=%d", err, resp.StatusCode)
	}

	// Reject with reason -> 200 (kyc_status = rejected)
	resp, err = doAuthReq("POST", "/api/v1/admin/profs/"+profID+"/kyc", map[string]string{
		"status": "rejected",
		"reason": "Blurry Aadhaar photo",
	}, token)
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("kyc reject failed: err=%v status=%d", err, resp.StatusCode)
	}
	var kycResp struct {
		Data struct {
			ID        string `json:"id"`
			KYCStatus string `json:"kyc_status"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&kycResp); err != nil {
		t.Fatalf("decode kyc reject response: %v", err)
	}
	if kycResp.Data.KYCStatus != "rejected" {
		t.Fatalf("expected kyc_status=rejected, got %s", kycResp.Data.KYCStatus)
	}

	// Approve ("approved" alias) -> 200 (kyc_status = verified)
	resp, err = doAuthReq("POST", "/api/v1/admin/profs/"+profID+"/kyc", map[string]string{
		"status": "approved",
		"notes":  "Documents verified",
	}, token)
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("kyc approve failed: err=%v status=%d", err, resp.StatusCode)
	}
	if err := json.NewDecoder(resp.Body).Decode(&kycResp); err != nil {
		t.Fatalf("decode kyc approve response: %v", err)
	}
	if kycResp.Data.KYCStatus != "verified" {
		t.Fatalf("expected kyc_status=verified, got %s", kycResp.Data.KYCStatus)
	}

	// 4. Customer creates a booking and admin verifies GET /api/v1/admin/bookings
	resp, err = doAuthReq("POST", "/api/v1/bookings/", map[string]any{
		"trade_id":        "10000000-0000-0000-0000-000000000001",
		"duration_type":   "hourly",
		"scheduled_date":  "2026-12-10",
		"time_slot":       "10:00",
		"hours":           2,
		"worker_count":    1,
		"job_description": "Ceiling fan wiring",
	}, customerToken)
	if err != nil || resp.StatusCode != http.StatusCreated {
		t.Fatalf("create booking failed: err=%v status=%d", err, resp.StatusCode)
	}
	var bookingResp struct {
		Data struct {
			ID    string `json:"id"`
			Quote struct {
				TotalAmount int `json:"total_amount"`
			} `json:"quote"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&bookingResp); err != nil {
		t.Fatalf("decode booking response: %v", err)
	}
	bookingID := bookingResp.Data.ID
	escrowPaise := bookingResp.Data.Quote.TotalAmount * 100
	if escrowPaise <= 0 {
		t.Fatalf("expected positive escrowPaise, got %d", escrowPaise)
	}

	resp, err = doAuthReq("GET", "/api/v1/admin/bookings", nil, token)
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /admin/bookings failed: err=%v status=%d", err, resp.StatusCode)
	}
	var bookingsListResp struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&bookingsListResp); err != nil {
		t.Fatalf("decode /admin/bookings response: %v", err)
	}
	found := false
	for _, b := range bookingsListResp.Data {
		if b.ID == bookingID {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected booking %s in /admin/bookings list", bookingID)
	}

	// 5. Customer opens a dispute and verifies non-admin cannot resolve it (403)
	resp, err = doAuthReq("POST", "/api/v1/disputes/", map[string]any{
		"booking_id":  bookingID,
		"reason":      "incomplete",
		"description": "Fan regulator left unmounted",
	}, customerToken)
	if err != nil || resp.StatusCode != http.StatusCreated {
		t.Fatalf("create dispute failed: err=%v status=%d", err, resp.StatusCode)
	}
	var disputeResp struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&disputeResp); err != nil {
		t.Fatalf("decode dispute response: %v", err)
	}
	disputeID := disputeResp.Data.ID

	resp, err = doAuthReq("POST", "/api/v1/disputes/"+disputeID+"/resolve", map[string]any{
		"resolution_outcome": "FULL_RELEASE",
		"notes":              "customer self-resolve attempt",
	}, customerToken)
	if err != nil || resp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 for non-admin dispute resolve, got err=%v resp=%v", err, resp)
	}

	// Invalid: negative split -> 400
	resp, err = doAuthReq("POST", "/api/v1/disputes/"+disputeID+"/resolve", map[string]any{
		"resolution_outcome":    "PARTIAL_SPLIT",
		"customer_refund_paise": -100,
		"worker_release_paise":  1000,
		"notes":                 "negative test",
	}, token)
	if err != nil || resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 for negative split, got err=%v status=%d", err, resp.StatusCode)
	}

	// Invalid: sum > escrow_amount -> 400
	resp, err = doAuthReq("POST", "/api/v1/disputes/"+disputeID+"/resolve", map[string]any{
		"resolution_outcome":    "PARTIAL_SPLIT",
		"customer_refund_paise": escrowPaise,
		"worker_release_paise":  100,
		"notes":                 "exceeds escrow",
	}, token)
	if err != nil || resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 when split exceeds escrow, got err=%v status=%d", err, resp.StatusCode)
	}

	// Invalid: missing worker_release_paise -> 400
	resp, err = doAuthReq("POST", "/api/v1/disputes/"+disputeID+"/resolve", map[string]any{
		"resolution_outcome":    "PARTIAL_SPLIT",
		"customer_refund_paise": 5000,
		"notes":                 "missing worker release",
	}, token)
	if err != nil || resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 when worker_release_paise missing, got err=%v status=%d", err, resp.StatusCode)
	}

	// Valid PARTIAL_SPLIT -> 200
	custRefund := escrowPaise / 2
	workerRelease := escrowPaise - custRefund
	resp, err = doAuthReq("POST", "/api/v1/disputes/"+disputeID+"/resolve", map[string]any{
		"resolution_outcome":    "PARTIAL_SPLIT",
		"customer_refund_paise": custRefund,
		"worker_release_paise":  workerRelease,
		"notes":                 "50/50 mediation split",
	}, token)
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("valid PARTIAL_SPLIT failed: err=%v status=%d", err, resp.StatusCode)
	}
	var resolvedResp struct {
		Data struct {
			Status              string `json:"status"`
			ResolutionOutcome   string `json:"resolution_outcome"`
			CustomerRefundPaise *int   `json:"customer_refund_paise"`
			WorkerReleasePaise  *int   `json:"worker_release_paise"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&resolvedResp); err != nil {
		t.Fatalf("decode resolved dispute response: %v", err)
	}
	if resolvedResp.Data.Status != "resolved" ||
		resolvedResp.Data.ResolutionOutcome != "PARTIAL_SPLIT" ||
		resolvedResp.Data.CustomerRefundPaise == nil || *resolvedResp.Data.CustomerRefundPaise != custRefund ||
		resolvedResp.Data.WorkerReleasePaise == nil || *resolvedResp.Data.WorkerReleasePaise != workerRelease {
		t.Fatalf("unexpected resolved dispute payload: %+v", resolvedResp.Data)
	}

	// Re-resolving already resolved dispute -> 400
	resp, err = doAuthReq("POST", "/api/v1/disputes/"+disputeID+"/resolve", map[string]any{
		"resolution_outcome": "FULL_RELEASE",
		"notes":              "duplicate resolve",
	}, token)
	if err != nil || resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 for already resolved dispute, got err=%v status=%d", err, resp.StatusCode)
	}
}
