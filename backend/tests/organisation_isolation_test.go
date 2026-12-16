package tests

import (
	"bytes"
	"encoding/json"
	"net/http"
	"testing"
)

func TestMultiTenantOrganisationIsolationAndScopedRBAC(t *testing.T) {
	ts, _ := setupTestEnv()
	defer ts.Close()
	client := ts.Client()

	orgATok, _ := authenticatePhone(t, ts, client, "9555111222")
	orgBTok, orgBUserID := authenticatePhone(t, ts, client, "9555333444")

	// 1. User A creates Agency A
	orgBody, _ := json.Marshal(map[string]string{
		"name":     "Hyderabad Skilled Workforce Pvt Ltd",
		"org_type": "agency",
		"gstin":    "36AABCU9603R1ZM",
	})
	req, _ := http.NewRequest("POST", ts.URL+"/api/v1/organisations", bytes.NewReader(orgBody))
	req.Header.Set("Authorization", "Bearer "+orgATok)
	resp, err := client.Do(req)
	if err != nil || resp.StatusCode != http.StatusCreated {
		t.Fatalf("create org failed: err=%v resp=%v", err, resp)
	}
	var orgRes struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&orgRes)
	resp.Body.Close()
	orgAID := orgRes.Data.ID

	// 2. Owner A creates a branch
	brBody, _ := json.Marshal(map[string]string{"name": "Madhapur Hub", "city": "Hyderabad"})
	req, _ = http.NewRequest("POST", ts.URL+"/api/v1/organisations/"+orgAID+"/branches", bytes.NewReader(brBody))
	req.Header.Set("Authorization", "Bearer "+orgATok)
	resp, err = client.Do(req)
	if err != nil || resp.StatusCode != http.StatusCreated {
		t.Fatalf("create branch failed: err=%v resp=%v", err, resp)
	}
	resp.Body.Close()

	// 3. Cross-tenant isolation: User B cannot read Org A, its branches, or add members
	for _, tc := range []struct {
		method string
		path   string
		body   []byte
	}{
		{"GET", "/api/v1/organisations/" + orgAID, nil},
		{"GET", "/api/v1/organisations/" + orgAID + "/branches", nil},
		{"GET", "/api/v1/organisations/" + orgAID + "/members", nil},
		{"POST", "/api/v1/organisations/" + orgAID + "/branches", brBody},
	} {
		rq, _ := http.NewRequest(tc.method, ts.URL+tc.path, bytes.NewReader(tc.body))
		rq.Header.Set("Authorization", "Bearer "+orgBTok)
		rp, rqErr := client.Do(rq)
		if rqErr != nil || rp.StatusCode != http.StatusForbidden {
			t.Fatalf("expected 403 for cross-tenant %s %s, got err=%v status=%v", tc.method, tc.path, rqErr, rp.StatusCode)
		}
		rp.Body.Close()
	}

	// 4. Owner A adds User B as a technician; User B can now read Org A but still cannot add members (role-scoped)
	memBody, _ := json.Marshal(map[string]string{"user_id": orgBUserID, "role": "workforce.technician"})
	req, _ = http.NewRequest("POST", ts.URL+"/api/v1/organisations/"+orgAID+"/members", bytes.NewReader(memBody))
	req.Header.Set("Authorization", "Bearer "+orgATok)
	resp, err = client.Do(req)
	if err != nil || resp.StatusCode != http.StatusCreated {
		t.Fatalf("add member failed: err=%v resp=%v", err, resp)
	}
	resp.Body.Close()

	req, _ = http.NewRequest("GET", ts.URL+"/api/v1/organisations/"+orgAID, nil)
	req.Header.Set("Authorization", "Bearer "+orgBTok)
	resp, err = client.Do(req)
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("expected member User B to read Org A, got err=%v status=%v", err, resp.StatusCode)
	}
	resp.Body.Close()

	req, _ = http.NewRequest("POST", ts.URL+"/api/v1/organisations/"+orgAID+"/members", bytes.NewReader(memBody))
	req.Header.Set("Authorization", "Bearer "+orgBTok)
	resp, err = client.Do(req)
	if err != nil || resp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 when technician tries to add member, got err=%v status=%v", err, resp.StatusCode)
	}
	resp.Body.Close()
}
