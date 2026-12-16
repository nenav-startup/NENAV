package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/nenav/nenav/backend/internal/domain/audit"
	"github.com/nenav/nenav/backend/internal/domain/organisation"
	"github.com/nenav/nenav/backend/internal/repository"
	"github.com/nenav/nenav/backend/internal/transport/http/response"
)

// OrganisationHandler enforces multi-tenant isolation and scoped RBAC for agencies and enterprises.
type OrganisationHandler struct {
	store repository.Store
}

// NewOrganisationHandler creates a new OrganisationHandler.
func NewOrganisationHandler(store repository.Store) *OrganisationHandler {
	return &OrganisationHandler{store: store}
}

type createOrgRequest struct {
	Name      string `json:"name"`
	OrgType   string `json:"org_type"`
	LegalName string `json:"legal_name,omitempty"`
	GSTIN     string `json:"gstin,omitempty"`
}

func (h *OrganisationHandler) HandleCreateOrganisation(w http.ResponseWriter, r *http.Request) {
	uid, role, ok := callerContext(r)
	if !ok {
		writeJSONError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req createOrgRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid request payload")
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" {
		writeJSONError(w, http.StatusBadRequest, "organisation name is required")
		return
	}
	orgType := organisation.OrgType(strings.ToLower(strings.TrimSpace(req.OrgType)))
	if !organisation.IsValidOrgType(orgType) {
		writeJSONError(w, http.StatusBadRequest, organisation.ErrInvalidOrgType.Error())
		return
	}

	org := &organisation.Organisation{
		ID:        uuid.New(),
		Name:      req.Name,
		OrgType:   orgType,
		LegalName: strings.TrimSpace(req.LegalName),
		GSTIN:     strings.TrimSpace(req.GSTIN),
		KYCStatus: "pending",
		Status:    "active",
	}
	if err := h.store.CreateOrganisation(r.Context(), org); err != nil {
		writeJSONError(w, http.StatusInternalServerError, "failed to create organisation")
		return
	}
	_ = h.store.AddMembership(r.Context(), &organisation.Membership{
		OrganisationID: org.ID,
		UserID:         uid,
		Role:           organisation.RoleOwner,
		Status:         "active",
	})
	_ = h.store.RecordAudit(r.Context(), &audit.Record{
		ActorID:    &uid,
		ActorRole:  string(role),
		Action:     "organisation.created",
		EntityType: "organisation",
		EntityID:   &org.ID,
		IPAddress:  r.RemoteAddr,
		Metadata:   map[string]any{"name": org.Name, "org_type": string(org.OrgType)},
	})

	response.Created(w, org)
}

func (h *OrganisationHandler) HandleListOrganisations(w http.ResponseWriter, r *http.Request) {
	uid, role, ok := callerContext(r)
	if !ok {
		writeJSONError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var list []organisation.Organisation
	var err error
	if isAdminOrSupportRole(role) {
		list, err = h.store.ListAllOrganisations(r.Context())
	} else {
		list, err = h.store.ListOrganisationsByUser(r.Context(), uid)
	}
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "failed to list organisations")
		return
	}
	response.JSON(w, http.StatusOK, list)
}

func (h *OrganisationHandler) authorizeOrgAccess(w http.ResponseWriter, r *http.Request, allowedRoles ...organisation.OrgRole) (uuid.UUID, uuid.UUID, bool) {
	uid, role, ok := callerContext(r)
	if !ok {
		writeJSONError(w, http.StatusUnauthorized, "unauthorized")
		return uuid.Nil, uuid.Nil, false
	}
	orgID, err := uuid.Parse(chi.URLParam(r, "orgId"))
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid organisation id")
		return uuid.Nil, uuid.Nil, false
	}
	if isAdminOrSupportRole(role) {
		return orgID, uid, true
	}
	mem, err := h.store.GetMembership(r.Context(), orgID, uid)
	if err != nil {
		writeJSONError(w, http.StatusForbidden, "forbidden: organisation membership required")
		return uuid.Nil, uuid.Nil, false
	}
	if len(allowedRoles) > 0 {
		allowed := false
		for _, ar := range allowedRoles {
			if mem.Role == ar {
				allowed = true
				break
			}
		}
		if !allowed {
			writeJSONError(w, http.StatusForbidden, "forbidden: insufficient organisation role")
			return uuid.Nil, uuid.Nil, false
		}
	}
	return orgID, uid, true
}

func (h *OrganisationHandler) HandleGetOrganisation(w http.ResponseWriter, r *http.Request) {
	orgID, _, ok := h.authorizeOrgAccess(w, r)
	if !ok {
		return
	}
	org, err := h.store.GetOrganisationByID(r.Context(), orgID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			writeJSONError(w, http.StatusNotFound, "organisation not found")
			return
		}
		writeJSONError(w, http.StatusInternalServerError, "failed to load organisation")
		return
	}
	response.JSON(w, http.StatusOK, org)
}

type createBranchRequest struct {
	Name        string  `json:"name"`
	City        string  `json:"city,omitempty"`
	AddressLine string  `json:"address_line,omitempty"`
	Latitude    float64 `json:"latitude,omitempty"`
	Longitude   float64 `json:"longitude,omitempty"`
}

func (h *OrganisationHandler) HandleCreateBranch(w http.ResponseWriter, r *http.Request) {
	orgID, _, ok := h.authorizeOrgAccess(w, r, organisation.RoleOwner, organisation.RoleBranchManager)
	if !ok {
		return
	}
	var req createBranchRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Name) == "" {
		writeJSONError(w, http.StatusBadRequest, "branch name is required")
		return
	}
	br := &organisation.Branch{
		ID:             uuid.New(),
		OrganisationID: orgID,
		Name:           strings.TrimSpace(req.Name),
		City:           strings.TrimSpace(req.City),
		AddressLine:    strings.TrimSpace(req.AddressLine),
		Latitude:       req.Latitude,
		Longitude:      req.Longitude,
		IsActive:       true,
	}
	if err := h.store.CreateBranch(r.Context(), br); err != nil {
		writeJSONError(w, http.StatusInternalServerError, "failed to create branch")
		return
	}
	response.Created(w, br)
}

func (h *OrganisationHandler) HandleListBranches(w http.ResponseWriter, r *http.Request) {
	orgID, _, ok := h.authorizeOrgAccess(w, r)
	if !ok {
		return
	}
	list, err := h.store.ListBranchesByOrg(r.Context(), orgID)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "failed to list branches")
		return
	}
	response.JSON(w, http.StatusOK, list)
}

type addMemberRequest struct {
	UserID   string  `json:"user_id"`
	BranchID *string `json:"branch_id,omitempty"`
	Role     string  `json:"role"`
}

func (h *OrganisationHandler) HandleAddMember(w http.ResponseWriter, r *http.Request) {
	orgID, actorID, ok := h.authorizeOrgAccess(w, r, organisation.RoleOwner)
	if !ok {
		return
	}
	var req addMemberRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid request payload")
		return
	}
	targetUserID, err := uuid.Parse(strings.TrimSpace(req.UserID))
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid user_id")
		return
	}
	orgRole := organisation.OrgRole(strings.TrimSpace(req.Role))
	if !organisation.IsValidOrgRole(orgRole) {
		writeJSONError(w, http.StatusBadRequest, organisation.ErrInvalidOrgRole.Error())
		return
	}
	var branchID *uuid.UUID
	if req.BranchID != nil && strings.TrimSpace(*req.BranchID) != "" {
		parsed, err := uuid.Parse(strings.TrimSpace(*req.BranchID))
		if err != nil {
			writeJSONError(w, http.StatusBadRequest, "invalid branch_id")
			return
		}
		branchID = &parsed
	}
	mem := &organisation.Membership{
		ID:             uuid.New(),
		OrganisationID: orgID,
		BranchID:       branchID,
		UserID:         targetUserID,
		Role:           orgRole,
		Status:         "active",
	}
	if err := h.store.AddMembership(r.Context(), mem); err != nil {
		writeJSONError(w, http.StatusInternalServerError, "failed to add organisation member")
		return
	}
	_ = h.store.RecordAudit(r.Context(), &audit.Record{
		ActorID:    &actorID,
		Action:     "organisation.member_added",
		EntityType: "organisation",
		EntityID:   &orgID,
		IPAddress:  r.RemoteAddr,
		Metadata:   map[string]any{"user_id": targetUserID.String(), "role": string(orgRole)},
	})
	response.Created(w, mem)
}

func (h *OrganisationHandler) HandleListMembers(w http.ResponseWriter, r *http.Request) {
	orgID, _, ok := h.authorizeOrgAccess(w, r)
	if !ok {
		return
	}
	list, err := h.store.ListMembershipsByOrg(r.Context(), orgID)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "failed to list members")
		return
	}
	response.JSON(w, http.StatusOK, list)
}
