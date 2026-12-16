package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/nenav/nenav/backend/internal/domain/payment"
	"github.com/nenav/nenav/backend/internal/jobs"
)

func TestLedgerPayoutFreezeAndAuditLifecycle(t *testing.T) {
	ts, store := setupTestEnv()
	defer ts.Close()
	client := ts.Client()

	tradeID := uuid.MustParse("10000000-0000-0000-0000-000000000001")
	if profs, err := store.ListPROFs(context.Background()); err == nil {
		for i := range profs {
			profs[i].IsAvailable = false
			_ = store.UpdatePROF(context.Background(), &profs[i])
		}
	}
	custToken, custIDStr := authenticatePhone(t, ts, client, "9111222333")
	profToken, _, profID := seedProfAndLogin(t, ts, store, client, "9222333444", tradeID)
	adminToken, _ := seedAdminAndLogin(t, ts, store, client, "9333444555")

	// Start prof offline during payment capture so booking stays in 'searching' for manual claim
	availBody, _ := json.Marshal(map[string]any{"is_available": false})
	reqAvail, _ := http.NewRequest("PUT", ts.URL+"/api/v1/profs/me/availability", bytes.NewReader(availBody))
	reqAvail.Header.Set("Authorization", "Bearer "+profToken)
	respAvail, err := client.Do(reqAvail)
	if err != nil || respAvail.StatusCode != http.StatusOK {
		t.Fatalf("set prof offline failed: err=%v resp=%v", err, respAvail)
	}
	respAvail.Body.Close()

	// 1. Create UPI booking (starts in pending_payment)
	createBody, _ := json.Marshal(map[string]any{
		"customer_id":    custIDStr,
		"trade_id":       tradeID.String(),
		"scheduled_date": time.Now().Add(24 * time.Hour).Format("2006-01-02"),
		"time_slot":      "10:00",
		"duration_type":  "hourly",
		"hours":          2,
		"worker_count":   1,
		"address_line":   "Madhapur, Hyderabad",
		"payment_method": "upi",
	})
	req, _ := http.NewRequest("POST", ts.URL+"/api/v1/bookings", bytes.NewReader(createBody))
	req.Header.Set("Authorization", "Bearer "+custToken)
	resp, err := client.Do(req)
	if err != nil || resp.StatusCode != http.StatusCreated {
		t.Fatalf("create booking failed: err=%v resp=%v", err, resp)
	}
	var createRes struct {
		Data struct {
			ID         string `json:"id"`
			CheckinOTP string `json:"checkin_otp"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&createRes); err != nil {
		t.Fatalf("decode booking: %v", err)
	}
	resp.Body.Close()
	bookingID := uuid.MustParse(createRes.Data.ID)

	// 2. Confirm online payment (mock signature accepted in test env)
	payBody, _ := json.Marshal(map[string]string{
		"booking_id":     bookingID.String(),
		"gateway_txn_id": "pay_test_12345",
		"signature":      "mock_sig",
	})
	req, _ = http.NewRequest("POST", ts.URL+"/api/v1/payments/online-confirm", bytes.NewReader(payBody))
	req.Header.Set("Authorization", "Bearer "+custToken)
	resp, err = client.Do(req)
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("online confirm failed: err=%v resp=%v", err, resp)
	}
	resp.Body.Close()

	// 3. Prof toggles online, then inspects available jobs
	onBody, _ := json.Marshal(map[string]any{"is_available": true})
	reqOn, _ := http.NewRequest("PUT", ts.URL+"/api/v1/profs/me/availability", bytes.NewReader(onBody))
	reqOn.Header.Set("Authorization", "Bearer "+profToken)
	respOn, err := client.Do(reqOn)
	if err != nil || respOn.StatusCode != http.StatusOK {
		t.Fatalf("set prof online failed: err=%v resp=%v", err, respOn)
	}
	respOn.Body.Close()

	req, _ = http.NewRequest("GET", ts.URL+"/api/v1/bookings/available", nil)
	req.Header.Set("Authorization", "Bearer "+profToken)
	resp, err = client.Do(req)
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("list available bookings failed: err=%v resp=%v", err, resp)
	}
	var availRes struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&availRes)
	resp.Body.Close()
	if len(availRes.Data) == 0 {
		t.Fatalf("expected available job for verified electrician")
	}

	// 4. Claim -> en-route -> arrived -> checkin -> complete
	postProfAction := func(path string, body any) {
		var rdr *bytes.Reader
		if body != nil {
			b, _ := json.Marshal(body)
			rdr = bytes.NewReader(b)
		} else {
			rdr = bytes.NewReader([]byte("{}"))
		}
		rq, _ := http.NewRequest("POST", ts.URL+"/api/v1/bookings/"+bookingID.String()+path, rdr)
		rq.Header.Set("Authorization", "Bearer "+profToken)
		rp, rqErr := client.Do(rq)
		if rqErr != nil || rp.StatusCode != http.StatusOK {
			t.Fatalf("prof action %s failed: err=%v status=%v", path, rqErr, rp)
		}
		rp.Body.Close()
	}
	postProfAction("/claim", nil)
	postProfAction("/en-route", nil)
	postProfAction("/arrived", nil)
	postProfAction("/checkin", map[string]string{"otp": createRes.Data.CheckinOTP})
	postProfAction("/complete", nil)

	// 5. Verify ledger balance + scheduled payout created
	payout, err := store.GetPayoutByBookingID(context.Background(), bookingID)
	if err != nil {
		t.Fatalf("expected payout record on completion: %v", err)
	}
	if payout.Status != payment.PayoutScheduled || payout.NetPayoutPaise <= 0 {
		t.Fatalf("unexpected payout state: %+v", payout)
	}
	_, workerBal, err := store.ListLedgerEntriesByOwner(context.Background(), payment.OwnerWorker, &profID)
	if err != nil || workerBal != payout.NetPayoutPaise {
		t.Fatalf("expected worker balance=%d, got=%d err=%v", payout.NetPayoutPaise, workerBal, err)
	}

	// 6. Opening a dispute freezes the unsettled payout
	dispBody, _ := json.Marshal(map[string]any{
		"booking_id":  bookingID.String(),
		"reason":      "incomplete",
		"description": "Work incomplete check",
	})
	req, _ = http.NewRequest("POST", ts.URL+"/api/v1/disputes", bytes.NewReader(dispBody))
	req.Header.Set("Authorization", "Bearer "+custToken)
	resp, err = client.Do(req)
	if err != nil || resp.StatusCode != http.StatusCreated {
		t.Fatalf("create dispute failed: err=%v resp=%v", err, resp)
	}
	var dispRes struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&dispRes)
	resp.Body.Close()

	payout, _ = store.GetPayoutByBookingID(context.Background(), bookingID)
	if payout.Status != payment.PayoutFrozenDispute {
		t.Fatalf("expected payout frozen on dispute, got %s", payout.Status)
	}

	// 7. Admin resolves dispute with FULL_RELEASE -> unfreezes payout & logs audit record
	resBody, _ := json.Marshal(map[string]any{
		"resolution_outcome": "FULL_RELEASE",
		"notes":              "Verified work completed cleanly",
	})
	req, _ = http.NewRequest("POST", ts.URL+"/api/v1/disputes/"+dispRes.Data.ID+"/resolve", bytes.NewReader(resBody))
	req.Header.Set("Authorization", "Bearer "+adminToken)
	resp, err = client.Do(req)
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("resolve dispute failed: err=%v resp=%v", err, resp)
	}
	resp.Body.Close()

	payout, _ = store.GetPayoutByBookingID(context.Background(), bookingID)
	payout.ReleaseAfter = time.Now().Add(-1 * time.Hour) // simulate T+1 elapsed
	_ = store.UpdatePayout(context.Background(), payout)

	worker := jobs.NewPayoutWorker(store, nil)
	report, err := worker.RunSettlementSweep(context.Background())
	if err != nil || report.SettledCount != 1 {
		t.Fatalf("expected 1 settled payout, got %+v err=%v", report, err)
	}

	// 8. Prof sees settled payout; admin sees audit trail
	req, _ = http.NewRequest("GET", ts.URL+"/api/v1/profs/me/payouts", nil)
	req.Header.Set("Authorization", "Bearer "+profToken)
	resp, err = client.Do(req)
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("prof payouts failed: err=%v resp=%v", err, resp)
	}
	resp.Body.Close()

	req, _ = http.NewRequest("GET", ts.URL+"/api/v1/admin/audit-logs", nil)
	req.Header.Set("Authorization", "Bearer "+adminToken)
	resp, err = client.Do(req)
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("admin audit-logs failed: err=%v resp=%v", err, resp)
	}
	var auditRes struct {
		Data []struct {
			Action string `json:"action"`
		} `json:"data"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&auditRes)
	resp.Body.Close()
	if len(auditRes.Data) < 3 {
		t.Fatalf("expected >= 3 audit entries (dispute opened, resolved, payout settled), got %d", len(auditRes.Data))
	}
}

func TestWorkPassSubscriptionAndCancellationWaiver(t *testing.T) {
	ts, _ := setupTestEnv()
	defer ts.Close()
	client := ts.Client()

	custToken, custIDStr := authenticatePhone(t, ts, client, "9444555666")
	tradeID := uuid.MustParse("10000000-0000-0000-0000-000000000001")

	// Subscribe to weekly WorkPass
	wpBody, _ := json.Marshal(map[string]string{"plan_type": "weekly"})
	req, _ := http.NewRequest("POST", ts.URL+"/api/v1/workpasses", bytes.NewReader(wpBody))
	req.Header.Set("Authorization", "Bearer "+custToken)
	resp, err := client.Do(req)
	if err != nil || resp.StatusCode != http.StatusCreated {
		t.Fatalf("create workpass failed: err=%v resp=%v", err, resp)
	}
	resp.Body.Close()

	// Create booking & cancel -> verify no cancellation fee blocks refund / event succeeds
	createBody, _ := json.Marshal(map[string]any{
		"customer_id":    custIDStr,
		"trade_id":       tradeID.String(),
		"scheduled_date": time.Now().Add(24 * time.Hour).Format("2006-01-02"),
		"time_slot":      "11:00",
		"duration_type":  "hourly",
		"hours":          2,
		"worker_count":   1,
		"address_line":   "Gachibowli, Hyderabad",
		"payment_method": "cash",
	})
	req, _ = http.NewRequest("POST", ts.URL+"/api/v1/bookings", bytes.NewReader(createBody))
	req.Header.Set("Authorization", "Bearer "+custToken)
	resp, err = client.Do(req)
	if err != nil || resp.StatusCode != http.StatusCreated {
		t.Fatalf("create booking failed: err=%v resp=%v", err, resp)
	}
	var createRes struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&createRes)
	resp.Body.Close()

	cancelBody, _ := json.Marshal(map[string]string{"reason": "Schedule changed"})
	req, _ = http.NewRequest("POST", ts.URL+"/api/v1/bookings/"+createRes.Data.ID+"/cancel", bytes.NewReader(cancelBody))
	req.Header.Set("Authorization", "Bearer "+custToken)
	resp, err = client.Do(req)
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("cancel with workpass failed: err=%v resp=%v", err, resp)
	}
	resp.Body.Close()
}
