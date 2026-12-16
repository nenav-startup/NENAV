package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/nenav/nenav/backend/internal/config"
	"github.com/nenav/nenav/backend/internal/domain/identity"
	"github.com/nenav/nenav/backend/internal/domain/prof"
	"github.com/nenav/nenav/backend/internal/observability"
	"github.com/nenav/nenav/backend/internal/repository"
	router "github.com/nenav/nenav/backend/internal/transport/http"
)

func setupTestEnv() (*httptest.Server, *repository.MemoryStore) {
	cfg := &config.Config{}
	cfg.App.Env = "test"
	cfg.App.Port = "8080"
	cfg.App.ShutdownTimeout = 15 * time.Second
	cfg.CORS.AllowedOrigins = []string{"*"}
	cfg.Auth.JWTSecret = "test-secret-key-at-least-32-characters-long"
	cfg.Auth.OTPExpiry = 5 * time.Minute
	cfg.Auth.RefreshTokenTTL = 24 * time.Hour
	cfg.Auth.AllowDevOTP = true

	logger := observability.NewLogger("error", nil)
	store := repository.NewMemoryStore()

	handler := router.New(router.Deps{
		Config: cfg,
		Logger: logger,
		DB:     nil,
		Cache:  nil,
		Store:  store,
	})

	return httptest.NewServer(handler), store
}

func authenticatePhone(t *testing.T, ts *httptest.Server, client *http.Client, phone string) (string, string) {
	t.Helper()
	otpReqBody, _ := json.Marshal(map[string]string{
		"phone":        phone,
		"country_code": "+91",
		"purpose":      "login",
	})
	resp, err := client.Post(ts.URL+"/api/v1/auth/otp/send", "application/json", bytes.NewReader(otpReqBody))
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("send otp failed for %s: err=%v resp=%v", phone, err, resp)
	}
	var sendResp struct {
		Data struct {
			Code string `json:"code"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&sendResp); err != nil {
		t.Fatalf("decode send otp failed: %v", err)
	}
	resp.Body.Close()
	if len(sendResp.Data.Code) != 6 {
		t.Fatalf("expected 6-digit dev otp, got %q", sendResp.Data.Code)
	}

	verifyReqBody, _ := json.Marshal(map[string]string{
		"phone":        phone,
		"country_code": "+91",
		"code":         sendResp.Data.Code,
	})
	resp, err = client.Post(ts.URL+"/api/v1/auth/otp/verify", "application/json", bytes.NewReader(verifyReqBody))
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("verify otp failed for %s: err=%v status=%v", phone, err, resp)
	}
	var authResp struct {
		Data struct {
			Token string `json:"token"`
			User  struct {
				ID string `json:"id"`
			} `json:"user"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&authResp); err != nil {
		t.Fatalf("decode verify otp failed: %v", err)
	}
	resp.Body.Close()
	return authResp.Data.Token, authResp.Data.User.ID
}

func seedAdminAndLogin(t *testing.T, ts *httptest.Server, store *repository.MemoryStore, client *http.Client, phone string) (string, string) {
	t.Helper()
	adminID := uuid.New()
	if err := store.CreateUser(context.Background(), &identity.User{
		ID:               adminID,
		Phone:            phone,
		PhoneCountryCode: "+91",
		DisplayName:      "Admin Ops",
		Role:             identity.RoleAdmin,
		Status:           identity.StatusActive,
		Locale:           "en-IN",
		CreatedAt:        time.Now(),
		UpdatedAt:        time.Now(),
	}); err != nil {
		t.Fatalf("seed admin user failed: %v", err)
	}
	return authenticatePhone(t, ts, client, phone)
}

func seedProfAndLogin(t *testing.T, ts *httptest.Server, store *repository.MemoryStore, client *http.Client, phone string, tradeID uuid.UUID) (string, string, uuid.UUID) {
	t.Helper()
	userID := uuid.New()
	if err := store.CreateUser(context.Background(), &identity.User{
		ID:               userID,
		Phone:            phone,
		PhoneCountryCode: "+91",
		DisplayName:      "Verified Prof",
		Role:             identity.RoleProf,
		Status:           identity.StatusActive,
		Locale:           "en-IN",
		CreatedAt:        time.Now(),
		UpdatedAt:        time.Now(),
	}); err != nil {
		t.Fatalf("seed prof user failed: %v", err)
	}
	profID := uuid.New()
	if err := store.CreatePROF(context.Background(), &prof.ProfProfile{
		ID:          profID,
		UserID:      userID,
		Name:        "Verified Prof",
		Phone:       phone,
		TradeID:     tradeID,
		TradeName:   "Electrician",
		KYCStatus:   prof.KYCVerified,
		IsAvailable: true,
		Rating:      4.9,
		Latitude:    17.385044,
		Longitude:   78.486671,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}); err != nil {
		t.Fatalf("seed prof profile failed: %v", err)
	}
	token, uid := authenticatePhone(t, ts, client, phone)
	return token, uid, profID
}
