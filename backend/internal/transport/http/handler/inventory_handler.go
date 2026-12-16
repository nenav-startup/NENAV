package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/nenav/nenav/backend/internal/domain/audit"
	"github.com/nenav/nenav/backend/internal/domain/inventory"
	"github.com/nenav/nenav/backend/internal/repository"
	"github.com/nenav/nenav/backend/internal/transport/http/response"
)

// InventoryHandler enforces strict NENAV-owned vs agency-owned stock separation.
type InventoryHandler struct {
	store repository.Store
}

// NewInventoryHandler creates an InventoryHandler.
func NewInventoryHandler(store repository.Store) *InventoryHandler {
	return &InventoryHandler{store: store}
}

type createItemRequest struct {
	SKU        string  `json:"sku"`
	Name       string  `json:"name"`
	OwnerType  string  `json:"owner_type"`
	OwnerOrgID *string `json:"owner_org_id,omitempty"`
	Location   string  `json:"location"`
	Quantity   int     `json:"quantity"`
	Unit       string  `json:"unit,omitempty"`
}

func (h *InventoryHandler) HandleCreateItem(w http.ResponseWriter, r *http.Request) {
	uid, role, ok := callerContext(r)
	if !ok {
		writeJSONError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	var req createItemRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid request payload")
		return
	}
	ownerType := strings.ToLower(strings.TrimSpace(req.OwnerType))
	if ownerType != inventory.OwnerNENAV && ownerType != inventory.OwnerAgency {
		writeJSONError(w, http.StatusBadRequest, inventory.ErrInvalidOwnerType.Error())
		return
	}
	var orgID *uuid.UUID
	if ownerType == inventory.OwnerNENAV {
		if !isAdminOrSupportRole(role) {
			writeJSONError(w, http.StatusForbidden, "forbidden: only admin can create nenav-owned inventory")
			return
		}
	} else {
		if req.OwnerOrgID == nil || strings.TrimSpace(*req.OwnerOrgID) == "" {
			writeJSONError(w, http.StatusBadRequest, "owner_org_id is required for agency inventory")
			return
		}
		parsed, err := uuid.Parse(strings.TrimSpace(*req.OwnerOrgID))
		if err != nil {
			writeJSONError(w, http.StatusBadRequest, "invalid owner_org_id")
			return
		}
		if !isAdminOrSupportRole(role) {
			if _, memErr := h.store.GetMembership(r.Context(), parsed, uid); memErr != nil {
				writeJSONError(w, http.StatusForbidden, "forbidden: agency membership required")
				return
			}
		}
		orgID = &parsed
	}

	item := &inventory.Item{
		ID:         uuid.New(),
		SKU:        strings.TrimSpace(req.SKU),
		Name:       strings.TrimSpace(req.Name),
		OwnerType:  ownerType,
		OwnerOrgID: orgID,
		Location:   strings.TrimSpace(req.Location),
		Quantity:   req.Quantity,
		Unit:       strings.TrimSpace(req.Unit),
	}
	if err := h.store.CreateInventoryItem(r.Context(), item); err != nil {
		writeJSONError(w, http.StatusInternalServerError, "failed to create inventory item")
		return
	}
	response.Created(w, item)
}

func (h *InventoryHandler) HandleListItems(w http.ResponseWriter, r *http.Request) {
	uid, role, ok := callerContext(r)
	if !ok {
		writeJSONError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	ownerType := strings.TrimSpace(r.URL.Query().Get("owner_type"))
	var orgID *uuid.UUID
	if rawOrg := strings.TrimSpace(r.URL.Query().Get("owner_org_id")); rawOrg != "" {
		parsed, err := uuid.Parse(rawOrg)
		if err != nil {
			writeJSONError(w, http.StatusBadRequest, "invalid owner_org_id")
			return
		}
		if !isAdminOrSupportRole(role) {
			if _, memErr := h.store.GetMembership(r.Context(), parsed, uid); memErr != nil {
				writeJSONError(w, http.StatusForbidden, "forbidden: agency membership required")
				return
			}
		}
		orgID = &parsed
	} else if !isAdminOrSupportRole(role) {
		writeJSONError(w, http.StatusForbidden, "forbidden: owner_org_id required for non-admin")
		return
	}

	list, err := h.store.ListInventoryItems(r.Context(), ownerType, orgID)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "failed to list inventory items")
		return
	}
	response.JSON(w, http.StatusOK, list)
}

type recordMovementRequest struct {
	MovementType string  `json:"movement_type"`
	Quantity     int     `json:"quantity"`
	FromLocation string  `json:"from_location,omitempty"`
	ToLocation   string  `json:"to_location,omitempty"`
	CustodianID  *string `json:"custodian_id,omitempty"`
	BookingID    *string `json:"booking_id,omitempty"`
	Reason       string  `json:"reason,omitempty"`
}

func (h *InventoryHandler) HandleRecordMovement(w http.ResponseWriter, r *http.Request) {
	uid, role, ok := callerContext(r)
	if !ok {
		writeJSONError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	itemID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid item id")
		return
	}
	item, err := h.store.GetInventoryItemByID(r.Context(), itemID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			writeJSONError(w, http.StatusNotFound, "inventory item not found")
			return
		}
		writeJSONError(w, http.StatusInternalServerError, "failed to load item")
		return
	}
	if !isAdminOrSupportRole(role) {
		if item.OwnerType != inventory.OwnerAgency || item.OwnerOrgID == nil {
			writeJSONError(w, http.StatusForbidden, "forbidden: nenav-owned inventory requires admin")
			return
		}
		if _, memErr := h.store.GetMembership(r.Context(), *item.OwnerOrgID, uid); memErr != nil {
			writeJSONError(w, http.StatusForbidden, "forbidden: agency membership required")
			return
		}
	}

	var req recordMovementRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid request payload")
		return
	}
	if req.Quantity <= 0 {
		writeJSONError(w, http.StatusBadRequest, "quantity must be positive")
		return
	}
	mv := &inventory.Movement{
		ItemID:       itemID,
		MovementType: strings.ToLower(strings.TrimSpace(req.MovementType)),
		Quantity:     req.Quantity,
		FromLocation: req.FromLocation,
		ToLocation:   req.ToLocation,
		ActorID:      &uid,
		Reason:       req.Reason,
	}
	updated, err := h.store.RecordInventoryMovement(r.Context(), mv)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}
	_ = h.store.RecordAudit(r.Context(), &audit.Record{
		ActorID:    &uid,
		ActorRole:  string(role),
		Action:     "inventory." + mv.MovementType,
		EntityType: "inventory_item",
		EntityID:   &itemID,
		IPAddress:  r.RemoteAddr,
		Metadata:   map[string]any{"quantity": req.Quantity, "owner_type": updated.OwnerType},
	})
	response.JSON(w, http.StatusOK, map[string]any{"item": updated, "movement": mv})
}
