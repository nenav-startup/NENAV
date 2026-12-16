package tests

import (
	"bytes"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/google/uuid"
)

func TestBack101AdminMetricsDisputesAndAccountDelete(t *testing.T) {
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
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		return client.Do(req)
	}

	// 1. Unauthenticated requests should be rejected
	resp, err := client.Get(ts.URL + "/api/v1/admin/metrics")
	if err != nil {
		t.Fatalf("metrics request failed: %v", err)
	}
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 for unauthenticated /admin/metrics, got %d", resp.StatusCode)
	}

	resp, err = client.Post(ts.URL+"/api/v1/auth/account/delete", "application/json", nil)
	if err != nil {
		t.Fatalf("account delete request failed: %v", err)
	}
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 for unauthenticated /auth/account/delete, got %d", resp.StatusCode)
	}

	// 2. Authenticate a user via OTP and an admin via seeded role
	token, _ := authenticatePhone(t, ts, client, "9849011223")
	if token == "" {
		t.Fatal("expected non-empty auth token")
	}
	resp, err = doAuthReq("GET", "/api/v1/admin/metrics", nil, token)
	if err != nil || resp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 for non-admin /admin/metrics, got err=%v resp=%v", err, resp)
	}
	adminToken, _ := seedAdminAndLogin(t, ts, store, client, "9849011229")

	// 3. Create a booking & a dispute, then test GET /disputes/{id} and resolve
	bookingBody, _ := json.Marshal(map[string]any{
		"trade_id":        "10000000-0000-0000-0000-000000000001",
		"duration_type":   "hourly",
		"scheduled_date":  "2026-12-10",
		"time_slot":       "10:00",
		"hours":           2,
		"worker_count":    1,
		"job_description": "Fix kitchen switchboard",
	})
	resp, err = doAuthReq("POST", "/api/v1/bookings/", bookingBody, token)
	if err != nil || resp.StatusCode != http.StatusCreated {
		t.Fatalf("create booking failed: err=%v status=%d", err, resp.StatusCode)
	}
	var bookingResp struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&bookingResp); err != nil {
		t.Fatalf("decode booking response: %v", err)
	}

	disputeBody, _ := json.Marshal(map[string]any{
		"booking_id":  bookingResp.Data.ID,
		"reason":      "service_quality",
		"description": "Work incomplete",
	})
	resp, err = doAuthReq("POST", "/api/v1/disputes/", disputeBody, token)
	if err != nil || resp.StatusCode != http.StatusCreated {
		t.Fatalf("create dispute failed: err=%v status=%d", err, resp.StatusCode)
	}
	var disputeResp struct {
		Data struct {
			ID     string `json:"id"`
			Status string `json:"status"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&disputeResp); err != nil {
		t.Fatalf("decode dispute response: %v", err)
	}
	if disputeResp.Data.ID == "" || disputeResp.Data.Status != "open" {
		t.Fatalf("unexpected dispute payload: %+v", disputeResp.Data)
	}

	// GET /api/v1/disputes/{id}
	resp, err = doAuthReq("GET", "/api/v1/disputes/"+disputeResp.Data.ID, nil, token)
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("get dispute by id failed: err=%v status=%d", err, resp.StatusCode)
	}

	// GET /api/v1/disputes/{unknown} -> 404
	resp, err = doAuthReq("GET", "/api/v1/disputes/"+uuid.NewString(), nil, token)
	if err != nil || resp.StatusCode != http.StatusNotFound {
		t.Fatalf("expected 404 for unknown dispute id, got err=%v status=%d", err, resp.StatusCode)
	}

	// 4. GET /api/v1/admin/metrics (admin role required)
	resp, err = doAuthReq("GET", "/api/v1/admin/metrics", nil, adminToken)
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("get admin metrics failed: err=%v status=%d", err, resp.StatusCode)
	}
	var metricsResp struct {
		Data struct {
			TotalUsers       int `json:"total_users"`
			ActiveUsers      int `json:"active_users"`
			TotalProfs       int `json:"total_profs"`
			TotalBookings    int `json:"total_bookings"`
			DisputedBookings int `json:"disputed_bookings"`
			OpenDisputes     int `json:"open_disputes"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&metricsResp); err != nil {
		t.Fatalf("decode metrics response: %v", err)
	}
	if metricsResp.Data.TotalUsers < 2 || metricsResp.Data.TotalProfs == 0 ||
		metricsResp.Data.TotalBookings < 1 || metricsResp.Data.DisputedBookings < 1 || metricsResp.Data.OpenDisputes < 1 {
		t.Fatalf("unexpected metrics values: %+v", metricsResp.Data)
	}

	// 5. POST /api/v1/auth/account/delete (empty body, matching mobile client)
	resp, err = doAuthReq("POST", "/api/v1/auth/account/delete", nil, token)
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("account delete failed: err=%v status=%d", err, resp.StatusCode)
	}
	var deleteResp struct {
		Data struct {
			Erased bool   `json:"erased"`
			Status string `json:"status"`
			DSRID  string `json:"dsr_id"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&deleteResp); err != nil {
		t.Fatalf("decode delete response: %v", err)
	}
	if !deleteResp.Data.Erased || deleteResp.Data.Status != "completed" || deleteResp.Data.DSRID == "" {
		t.Fatalf("unexpected delete response: %+v", deleteResp.Data)
	}

	// 6. Verify session is revoked after account deletion
	resp, err = doAuthReq("GET", "/api/v1/admin/metrics", nil, token)
	if err != nil {
		t.Fatalf("post-delete request failed: %v", err)
	}
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 after account deletion/session revocation, got %d", resp.StatusCode)
	}
}
