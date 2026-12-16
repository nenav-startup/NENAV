// Package config loads application configuration from environment variables
// with sensible defaults for local development. Configuration is validated
// at startup — the server fails fast on invalid required values.
//
// Reference: Master Prompt §41 — Configuration
package config

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config holds all application configuration.
type Config struct {
	App        App
	DB         Database
	Redis      Redis
	Auth       Auth
	CORS       CORS
	Payment    Payment
	Algorithms Algorithms
}

type App struct {
	Env             string
	Port            string
	LogLevel        string
	ShutdownTimeout time.Duration
}

type Database struct {
	Host            string
	Port            string
	User            string
	Password        string
	Name            string
	SSLMode         string
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
}

type Redis struct {
	Host     string
	Port     string
	Password string
	DB       int
}

type Auth struct {
	JWTSecret       string
	AccessTokenTTL  time.Duration
	RefreshTokenTTL time.Duration
	OTPExpiry       time.Duration
	OTPLength       int
	AllowDevOTP     bool
}

type CORS struct {
	AllowedOrigins []string
}

type Payment struct {
	RazorpayKeyID         string
	RazorpayKeySecret     string
	RazorpayWebhookSecret string
}

type Algorithms struct {
	URL string
}

// DSN returns the PostgreSQL connection string with URL-escaped credentials.
func (d Database) DSN() string {
	userInfo := url.UserPassword(d.User, d.Password).String()
	return fmt.Sprintf(
		"postgres://%s@%s:%s/%s?sslmode=%s",
		userInfo, d.Host, d.Port, d.Name, d.SSLMode,
	)
}

// Addr returns the Redis address in host:port format.
func (r Redis) Addr() string {
	return fmt.Sprintf("%s:%s", r.Host, r.Port)
}

// IsProd returns true if running in production.
func (c *Config) IsProd() bool {
	return strings.EqualFold(c.App.Env, "production")
}

// IsDev returns true if running in local, development, or test environments.
func (c *Config) IsDev() bool {
	envLower := strings.ToLower(strings.TrimSpace(c.App.Env))
	return envLower == "" || envLower == "local" || envLower == "development" || envLower == "dev" || envLower == "test"
}

// Load reads configuration from environment variables and validates required values.
func Load() (*Config, error) {
	appEnv := env("APP_ENV", "local")
	isDevDefault := strings.EqualFold(appEnv, "local") || strings.EqualFold(appEnv, "development") || strings.EqualFold(appEnv, "dev") || strings.EqualFold(appEnv, "test")

	cfg := &Config{
		App: App{
			Env:             appEnv,
			Port:            env("APP_PORT", "8080"),
			LogLevel:        env("APP_LOG_LEVEL", "debug"),
			ShutdownTimeout: duration("APP_SHUTDOWN_TIMEOUT", 30*time.Second),
		},
		DB: Database{
			Host:            env("DB_HOST", "localhost"),
			Port:            env("DB_PORT", "5432"),
			User:            env("DB_USER", "nenav"),
			Password:        env("DB_PASSWORD", "nenav_local_dev"),
			Name:            env("DB_NAME", "nenav"),
			SSLMode:         env("DB_SSL_MODE", "disable"),
			MaxOpenConns:    integer("DB_MAX_OPEN_CONNS", 25),
			MaxIdleConns:    integer("DB_MAX_IDLE_CONNS", 5),
			ConnMaxLifetime: duration("DB_CONN_MAX_LIFETIME", 5*time.Minute),
		},
		Redis: Redis{
			Host:     env("REDIS_HOST", "localhost"),
			Port:     env("REDIS_PORT", "6379"),
			Password: env("REDIS_PASSWORD", ""),
			DB:       integer("REDIS_DB", 0),
		},
		Auth: Auth{
			JWTSecret:       env("JWT_SECRET", "change-me-in-production"),
			AccessTokenTTL:  duration("ACCESS_TOKEN_TTL", 15*time.Minute),
			RefreshTokenTTL: duration("REFRESH_TOKEN_TTL", 7*24*time.Hour),
			OTPExpiry:       duration("OTP_EXPIRY", 5*time.Minute),
			OTPLength:       integer("OTP_LENGTH", 6),
			AllowDevOTP:     envBool("AUTH_ALLOW_DEV_OTP", isDevDefault),
		},
		CORS: CORS{
			AllowedOrigins: envSlice("CORS_ALLOWED_ORIGINS", []string{"http://localhost:3000"}),
		},
		Payment: Payment{
			RazorpayKeyID:         env("RAZORPAY_KEY_ID", ""),
			RazorpayKeySecret:     env("RAZORPAY_KEY_SECRET", ""),
			RazorpayWebhookSecret: env("RAZORPAY_WEBHOOK_SECRET", ""),
		},
		Algorithms: Algorithms{
			URL: env("ALGORITHMS_URL", ""),
		},
	}

	if err := cfg.validate(); err != nil {
		return nil, fmt.Errorf("invalid configuration: %w", err)
	}

	return cfg, nil
}

// validate checks that critical configuration values are safe.
func (c *Config) validate() error {
	if c.IsProd() {
		if c.Auth.JWTSecret == "change-me-in-production" || len(c.Auth.JWTSecret) < 32 {
			return fmt.Errorf("JWT_SECRET must be set to at least 32 characters in production")
		}
		if c.Auth.AllowDevOTP {
			return fmt.Errorf("AUTH_ALLOW_DEV_OTP must be false in production")
		}
		if c.DB.Password == "nenav_local_dev" || c.DB.Password == "" {
			return fmt.Errorf("DB_PASSWORD must be changed in production")
		}
		if strings.EqualFold(c.DB.SSLMode, "disable") {
			return fmt.Errorf("DB_SSL_MODE must not be 'disable' in production")
		}
		if c.Redis.Host != "" && c.Redis.Password == "" {
			return fmt.Errorf("REDIS_PASSWORD must be set in production")
		}
		for _, origin := range c.CORS.AllowedOrigins {
			if origin == "*" || strings.Contains(origin, "localhost") {
				return fmt.Errorf("CORS_ALLOWED_ORIGINS must not allow %q in production", origin)
			}
		}
	}
	if c.DB.MaxOpenConns < 1 {
		return fmt.Errorf("DB_MAX_OPEN_CONNS must be >= 1")
	}
	port, err := strconv.Atoi(c.App.Port)
	if err != nil || port < 1 || port > 65535 {
		return fmt.Errorf("APP_PORT must be a valid port number, got %q", c.App.Port)
	}
	return nil
}

// --- helpers ---

func envBool(key string, fallback bool) bool {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		if b, err := strconv.ParseBool(v); err == nil {
			return b
		}
	}
	return fallback
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func integer(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if i, err := strconv.Atoi(v); err == nil {
			return i
		}
	}
	return fallback
}

func duration(key string, fallback time.Duration) time.Duration {
	if v := os.Getenv(key); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
	}
	return fallback
}

func envSlice(key string, fallback []string) []string {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	parts := strings.Split(v, ",")
	result := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			result = append(result, p)
		}
	}
	if len(result) == 0 {
		return fallback
	}
	return result
}
