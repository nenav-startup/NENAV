package service

import (
	"context"
	"crypto/subtle"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/nenav/nenav/backend/internal/domain/identity"
	"github.com/nenav/nenav/backend/internal/domain/privacy"
	"github.com/nenav/nenav/backend/internal/events"
	"github.com/nenav/nenav/backend/internal/repository"
)

type AuthService struct {
	store      repository.Store
	publisher  events.Publisher
	salt       string
	otpExpiry  time.Duration
	sessionTTL time.Duration
}

func NewAuthService(store repository.Store, publisher events.Publisher, salt string) *AuthService {
	if salt == "" {
		salt = "nenav-otp-secret-salt-hyderabad"
	}
	return &AuthService{
		store:      store,
		publisher:  publisher,
		salt:       salt,
		otpExpiry:  10 * time.Minute,
		sessionTTL: 7 * 24 * time.Hour,
	}
}

// NewAuthServiceWithTTL configures custom OTP and session lifetimes.
func NewAuthServiceWithTTL(store repository.Store, publisher events.Publisher, salt string, otpExpiry, sessionTTL time.Duration) *AuthService {
	svc := NewAuthService(store, publisher, salt)
	if otpExpiry > 0 {
		svc.otpExpiry = otpExpiry
	}
	if sessionTTL > 0 {
		svc.sessionTTL = sessionTTL
	}
	return svc
}

// SendOTP generates and records a cryptographically random 6-digit challenge.
func (s *AuthService) SendOTP(ctx context.Context, countryCode, phone, purpose string) (string, error) {
	if len(phone) < 10 {
		return "", identity.ErrInvalidPhone
	}
	if countryCode == "" {
		countryCode = "+91"
	}
	if purpose == "" {
		purpose = "login"
	}

	code, err := identity.GenerateOTP()
	if err != nil {
		return "", err
	}

	otpHash := identity.HashOTP(phone, code, s.salt)
	otp := &identity.OTPRequest{
		ID:               uuid.New(),
		Phone:            phone,
		PhoneCountryCode: countryCode,
		OTPHash:          otpHash,
		Purpose:          purpose,
		Attempts:         0,
		MaxAttempts:      3,
		Verified:         false,
		ExpiresAt:        time.Now().Add(s.otpExpiry),
		CreatedAt:        time.Now(),
	}

	if err := s.store.CreateOTP(ctx, otp); err != nil {
		return "", fmt.Errorf("store otp: %w", err)
	}

	if s.publisher != nil {
		_ = s.publisher.Publish(events.New(events.OTPSent, "", "otp", otp.ID.String(), map[string]string{
			"phone": privacy.MaskPhoneNumber(countryCode + phone),
		}))
	}

	return code, nil
}

// VerifyOTP checks the challenge against the stored hash and creates/returns session tokens.
func (s *AuthService) VerifyOTP(ctx context.Context, countryCode, phone, code string) (*identity.User, *identity.Session, error) {
	if countryCode == "" {
		countryCode = "+91"
	}

	otp, err := s.store.GetLatestOTP(ctx, countryCode, phone)
	if err != nil {
		return nil, nil, identity.ErrOTPInvalid
	}

	if otp.Verified {
		return nil, nil, identity.ErrOTPInvalid
	}

	if time.Now().After(otp.ExpiresAt) {
		return nil, nil, identity.ErrOTPExpired
	}

	if otp.Attempts >= otp.MaxAttempts {
		return nil, nil, identity.ErrMaxAttemptsExceeded
	}

	expectedHash := identity.HashOTP(phone, code, s.salt)
	if subtle.ConstantTimeCompare([]byte(otp.OTPHash), []byte(expectedHash)) != 1 {
		otp.Attempts++
		_ = s.store.UpdateOTP(ctx, otp)
		return nil, nil, identity.ErrOTPInvalid
	}

	otp.Verified = true
	if err := s.store.UpdateOTP(ctx, otp); err != nil {
		return nil, nil, fmt.Errorf("update otp: %w", err)
	}

	// Fetch or create user
	user, err := s.store.GetUserByPhone(ctx, countryCode, phone)
	if errors.Is(err, repository.ErrNotFound) {
		user = &identity.User{
			ID:               uuid.New(),
			Phone:            phone,
			PhoneCountryCode: countryCode,
			DisplayName:      "Customer " + phone[len(phone)-4:],
			Role:             identity.RoleUser,
			Status:           identity.StatusActive,
			Locale:           "en-IN",
			CreatedAt:        time.Now(),
			UpdatedAt:        time.Now(),
		}
		if err := s.store.CreateUser(ctx, user); err != nil {
			return nil, nil, fmt.Errorf("create user: %w", err)
		}
	} else if err != nil {
		return nil, nil, err
	}

	if user.Status == identity.StatusSuspended || user.Status == identity.StatusDeactivated {
		return nil, nil, errors.New("account is suspended or deactivated")
	}

	// Create Session
	rawToken, tokenHash, err := identity.GenerateSessionToken()
	if err != nil {
		return nil, nil, err
	}

	session := &identity.Session{
		ID:        uuid.New(),
		UserID:    user.ID,
		TokenHash: tokenHash,
		Token:     rawToken,
		ExpiresAt: time.Now().Add(s.sessionTTL),
		CreatedAt: time.Now(),
	}

	if err := s.store.CreateSession(ctx, session); err != nil {
		return nil, nil, fmt.Errorf("create session: %w", err)
	}

	if s.publisher != nil {
		_ = s.publisher.Publish(events.New(events.LoginSucceeded, user.ID.String(), "user", user.ID.String(), map[string]string{
			"phone": privacy.MaskPhoneNumber(countryCode + phone),
		}))
	}

	return user, session, nil
}
