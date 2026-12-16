package handler

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/google/uuid"
	"github.com/nenav/nenav/backend/internal/domain/booking"
	"github.com/nenav/nenav/backend/internal/domain/identity"
	"github.com/nenav/nenav/backend/internal/repository"
	"github.com/nenav/nenav/backend/internal/transport/middleware"
)

func writeJSONError(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"error": map[string]string{
			"code":    http.StatusText(status),
			"message": msg,
		},
	})
}

func callerContext(r *http.Request) (uuid.UUID, identity.UserRole, bool) {
	uid, ok := r.Context().Value(middleware.UserIDKey).(uuid.UUID)
	if !ok || uid == uuid.Nil {
		return uuid.Nil, "", false
	}
	role, _ := r.Context().Value(middleware.UserRoleKey).(identity.UserRole)
	return uid, role, true
}

func isAdminOrSupportRole(role identity.UserRole) bool {
	return role == identity.RoleAdmin || role == identity.RoleSupport
}

type bookingAccess struct {
	booking        *booking.Booking
	isCustomer     bool
	isAssignedProf bool
	isAdmin        bool
}

func resolveBookingAccess(ctx context.Context, store repository.Store, b *booking.Booking, userID uuid.UUID, role identity.UserRole) bookingAccess {
	access := bookingAccess{
		booking:    b,
		isCustomer: b.CustomerID == userID,
		isAdmin:    isAdminOrSupportRole(role),
	}
	if b.AssignedProfID != nil && store != nil {
		if profProfile, err := store.GetPROFByID(ctx, *b.AssignedProfID); err == nil && profProfile.UserID == userID {
			access.isAssignedProf = true
		}
	}
	return access
}
