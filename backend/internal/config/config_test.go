package config_test

import (
	"testing"

	"github.com/nenav/nenav/backend/internal/config"
)

func TestLoadRejectsDisabledSSLModeInProduction(t *testing.T) {
	t.Setenv("APP_ENV", "production")
	t.Setenv("JWT_SECRET", "super-secret-prod-jwt-key-1234567890")
	t.Setenv("DB_PASSWORD", "prod-strong-password")
	t.Setenv("REDIS_PASSWORD", "prod-redis-password")
	t.Setenv("CORS_ALLOWED_ORIGINS", "https://app.nenav.com")
	t.Setenv("DB_SSL_MODE", "disable")

	if _, err := config.Load(); err == nil {
		t.Fatal("expected config.Load() to fail when APP_ENV=production and DB_SSL_MODE=disable")
	}
}

func TestLoadAllowsRequiredSSLModeInProduction(t *testing.T) {
	t.Setenv("APP_ENV", "production")
	t.Setenv("JWT_SECRET", "super-secret-prod-jwt-key-1234567890")
	t.Setenv("DB_PASSWORD", "prod-strong-password")
	t.Setenv("REDIS_PASSWORD", "prod-redis-password")
	t.Setenv("CORS_ALLOWED_ORIGINS", "https://app.nenav.com")
	t.Setenv("DB_SSL_MODE", "require")

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("expected config.Load() to succeed with DB_SSL_MODE=require, got %v", err)
	}
	if cfg.DB.SSLMode != "require" {
		t.Fatalf("expected SSLMode=require, got %q", cfg.DB.SSLMode)
	}
}

func TestLoadRejectsWeakSecretsAndWildcardCORSInProduction(t *testing.T) {
	t.Setenv("APP_ENV", "production")
	t.Setenv("JWT_SECRET", "short-key")
	t.Setenv("DB_PASSWORD", "prod-strong-password")
	t.Setenv("REDIS_PASSWORD", "prod-redis-password")
	t.Setenv("CORS_ALLOWED_ORIGINS", "https://app.nenav.com")
	t.Setenv("DB_SSL_MODE", "require")

	if _, err := config.Load(); err == nil {
		t.Fatal("expected config.Load() to reject short JWT_SECRET in production")
	}

	t.Setenv("JWT_SECRET", "super-secret-prod-jwt-key-1234567890")
	t.Setenv("CORS_ALLOWED_ORIGINS", "*")
	if _, err := config.Load(); err == nil {
		t.Fatal("expected config.Load() to reject wildcard CORS in production")
	}
}

func TestLoadAllowsDisabledSSLModeInLocal(t *testing.T) {
	t.Setenv("APP_ENV", "local")
	t.Setenv("DB_SSL_MODE", "disable")

	if _, err := config.Load(); err != nil {
		t.Fatalf("expected config.Load() to succeed in local env, got %v", err)
	}
}
