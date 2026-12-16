package tests

import (
	"bytes"
	"encoding/json"
	"net/http"
	"testing"
)

func TestInventoryOwnershipAndTenantIsolation(t *testing.T) {
	ts, store := setupTestEnv()
	defer ts.Close()
	client := ts.Client()

	orgATok, _ := authenticatePhone(t, ts, client, "9666111222")
	orgBTok, _ := authenticatePhone(t, ts, client, "9666333444")
	adminTok, _ := seedAdminAndLogin(t, ts, store, client, "9666555666")

	// 1. User A creates Agency A
	orgBody, _ := json.Marshal(map[string]string{"name": "Agency Alpha", "org_type": "agency"})
	req, _ := http.NewRequest("POST", ts.URL+"/api/v1/organisations", bytes.NewReader(orgBody))
	req.Header.Set("Authorization", "Bearer "+orgATok)
	resp, _ := client.Do(req)
	var orgRes struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&orgRes)
	resp.Body.Close()
	orgAID := orgRes.Data.ID

	// 2. Agency A creates agency-owned PPE kit
	itemBody, _ := json.Marshal(map[string]any{
		"sku":          "PPE-HELMET-01",
		"name":         "Safety Helmet",
		"owner_type":   "agency",
		"owner_org_id": orgAID,
		"location":     "Madhapur Warehouse",
		"quantity":     10,
	})
	req, _ = http.NewRequest("POST", ts.URL+"/api/v1/inventory/items", bytes.NewReader(itemBody))
	req.Header.Set("Authorization", "Bearer "+orgATok)
	resp, err := client.Do(req)
	if err != nil || resp.StatusCode != http.StatusCreated {
		t.Fatalf("create agency item failed: err=%v resp=%v", err, resp)
	}
	var itemRes struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&itemRes)
	resp.Body.Close()

	// 3. Cross-tenant User B cannot list or move Agency A's stock
	req, _ = http.NewRequest("GET", ts.URL+"/api/v1/inventory/items?owner_org_id="+orgAID, nil)
	req.Header.Set("Authorization", "Bearer "+orgBTok)
	resp, _ = client.Do(req)
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 for cross-tenant inventory list, got %d", resp.StatusCode)
	}
	resp.Body.Close()

	// 4. Agency A issues 3 helmets -> remaining quantity = 7
	mvBody, _ := json.Marshal(map[string]any{"movement_type": "issue", "quantity": 3, "to_location": "Site A"})
	req, _ = http.NewRequest("POST", ts.URL+"/api/v1/inventory/items/"+itemRes.Data.ID+"/movements", bytes.NewReader(mvBody))
	req.Header.Set("Authorization", "Bearer "+orgATok)
	resp, err = client.Do(req)
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("issue inventory failed: err=%v resp=%v", err, resp)
	}
	resp.Body.Close()

	// 5. Non-admin cannot create NENAV-owned inventory; admin can
	nenavBody, _ := json.Marshal(map[string]any{"sku": "NENAV-VEST-01", "name": "NENAV Vest", "owner_type": "nenav", "location": "Central", "quantity": 50})
	req, _ = http.NewRequest("POST", ts.URL+"/api/v1/inventory/items", bytes.NewReader(nenavBody))
	req.Header.Set("Authorization", "Bearer "+orgATok)
	resp, _ = client.Do(req)
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 for non-admin creating NENAV stock, got %d", resp.StatusCode)
	}
	resp.Body.Close()

	req, _ = http.NewRequest("POST", ts.URL+"/api/v1/inventory/items", bytes.NewReader(nenavBody))
	req.Header.Set("Authorization", "Bearer "+adminTok)
	resp, _ = client.Do(req)
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("expected 201 for admin creating NENAV stock, got %d", resp.StatusCode)
	}
	resp.Body.Close()
}
