package middleware

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/nenav/nenav/backend/internal/domain/identity"
	"github.com/nenav/nenav/backend/internal/repository"
)

type authContextKey string

const (
	UserIDKey   authContextKey = "user_id"
	UserRoleKey authContextKey = "user_role"
)

func writeAuthError(w http.ResponseWriter, status int, body string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write([]byte(body))
}

func validateSessionToken(ctx context.Context, store repository.Store, rawToken string) (uuid.UUID, identity.UserRole, string) {
	h := sha256.Sum256([]byte(rawToken))
	tokenHash := hex.EncodeToString(h[:])

	session, err := store.GetSessionByTokenHash(ctx, tokenHash)
	if err != nil {
		return uuid.Nil, "", `{"error":"unauthorized"}`
	}

	if time.Now().After(session.ExpiresAt) {
		return uuid.Nil, "", `{"error":"session expired"}`
	}

	if session.RevokedAt != nil {
		return uuid.Nil, "", `{"error":"session revoked"}`
	}

	user, err := store.GetUserByID(ctx, session.UserID)
	if err != nil {
		return uuid.Nil, "", `{"error":"unauthorized"}`
	}
	if user.Status == identity.StatusSuspended || user.Status == identity.StatusDeactivated {
		return uuid.Nil, "", `{"error":"account suspended or deactivated"}`
	}

	return session.UserID, user.Role, ""
}

// RequireAuth creates a middleware that validates the Bearer token against the Store.
func RequireAuth(store repository.Store) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				writeAuthError(w, http.StatusUnauthorized, `{"error":"unauthorized"}`)
				return
			}

			parts := strings.SplitN(authHeader, " ", 2)
			if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" || strings.TrimSpace(parts[1]) == "" {
				writeAuthError(w, http.StatusUnauthorized, `{"error":"invalid authorization header"}`)
				return
			}

			userID, role, errJSON := validateSessionToken(r.Context(), store, strings.TrimSpace(parts[1]))
			if errJSON != "" {
				writeAuthError(w, http.StatusUnauthorized, errJSON)
				return
			}

			ctx := context.WithValue(r.Context(), UserIDKey, userID)
			ctx = context.WithValue(ctx, UserRoleKey, role)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// RequireStreamAuth validates either an Authorization Bearer header or a ?token= query parameter
// (required for browser EventSource connections that cannot set custom headers).
func RequireStreamAuth(store repository.Store) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var rawToken string
			if authHeader := r.Header.Get("Authorization"); authHeader != "" {
				parts := strings.SplitN(authHeader, " ", 2)
				if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" || strings.TrimSpace(parts[1]) == "" {
					writeAuthError(w, http.StatusUnauthorized, `{"error":"invalid authorization header"}`)
					return
				}
				rawToken = strings.TrimSpace(parts[1])
			} else {
				rawToken = strings.TrimSpace(r.URL.Query().Get("token"))
			}

			if rawToken == "" {
				writeAuthError(w, http.StatusUnauthorized, `{"error":"unauthorized"}`)
				return
			}

			userID, role, errJSON := validateSessionToken(r.Context(), store, rawToken)
			if errJSON != "" {
				writeAuthError(w, http.StatusUnauthorized, errJSON)
				return
			}

			ctx := context.WithValue(r.Context(), UserIDKey, userID)
			ctx = context.WithValue(ctx, UserRoleKey, role)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// RequireRoles creates a middleware ensuring the authenticated user has one of the allowed roles.
func RequireRoles(store repository.Store, allowed ...identity.UserRole) func(http.Handler) http.Handler {
	allowedSet := make(map[identity.UserRole]bool, len(allowed))
	for _, r := range allowed {
		allowedSet[r] = true
	}

	return func(next http.Handler) http.Handler {
		authMw := RequireAuth(store)
		return authMw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			role, _ := r.Context().Value(UserRoleKey).(identity.UserRole)
			if !allowedSet[role] {
				writeAuthError(w, http.StatusForbidden, `{"error":"forbidden: insufficient permissions"}`)
				return
			}
			next.ServeHTTP(w, r)
		}))
	}
}

// RequireAdmin creates a middleware that ensures the user has admin or support privileges.
func RequireAdmin(store repository.Store) func(http.Handler) http.Handler {
	return RequireRoles(store, identity.RoleAdmin, identity.RoleSupport)
}

// IsAdminOrSupport returns true if the request context carries an admin or support role.
func IsAdminOrSupport(ctx context.Context) bool {
	role, _ := ctx.Value(UserRoleKey).(identity.UserRole)
	return role == identity.RoleAdmin || role == identity.RoleSupport
}
