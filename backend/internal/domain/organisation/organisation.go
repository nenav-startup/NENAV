package organisation

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

var (
	ErrInvalidOrgType = errors.New("invalid organisation type: must be agency, enterprise_customer, or supplier")
	ErrInvalidOrgRole = errors.New("invalid organisation role")
)

type OrgType string

const (
	TypeAgency             OrgType = "agency"
	TypeEnterpriseCustomer OrgType = "enterprise_customer"
	TypeSupplier           OrgType = "supplier"
)

type OrgRole string

const (
	RoleOwner             OrgRole = "agency.owner"
	RoleBranchManager     OrgRole = "agency.branch_manager"
	RoleOperationsManager OrgRole = "agency.operations_manager"
	RoleInventoryManager  OrgRole = "agency.inventory_manager"
	RoleTechnician        OrgRole = "workforce.technician"
)

// Organisation represents an isolated multi-tenant agency, enterprise customer, or supplier.
type Organisation struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	OrgType   OrgType   `json:"org_type"`
	LegalName string    `json:"legal_name,omitempty"`
	GSTIN     string    `json:"gstin,omitempty"`
	KYCStatus string    `json:"kyc_status"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Branch represents a city or operational branch within an Organisation.
type Branch struct {
	ID             uuid.UUID `json:"id"`
	OrganisationID uuid.UUID `json:"organisation_id"`
	Name           string    `json:"name"`
	City           string    `json:"city"`
	AddressLine    string    `json:"address_line,omitempty"`
	Latitude       float64   `json:"latitude"`
	Longitude      float64   `json:"longitude"`
	IsActive       bool      `json:"is_active"`
	CreatedAt      time.Time `json:"created_at"`
}

// Membership links a user identity to an Organisation (and optional Branch) with a scoped role.
type Membership struct {
	ID             uuid.UUID  `json:"id"`
	OrganisationID uuid.UUID  `json:"organisation_id"`
	BranchID       *uuid.UUID `json:"branch_id,omitempty"`
	UserID         uuid.UUID  `json:"user_id"`
	Role           OrgRole    `json:"role"`
	Status         string     `json:"status"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

// IsValidOrgType checks supported organisation types.
func IsValidOrgType(t OrgType) bool {
	return t == TypeAgency || t == TypeEnterpriseCustomer || t == TypeSupplier
}

// IsValidOrgRole checks supported scoped organisation roles.
func IsValidOrgRole(r OrgRole) bool {
	switch r {
	case RoleOwner, RoleBranchManager, RoleOperationsManager, RoleInventoryManager, RoleTechnician:
		return true
	default:
		return false
	}
}
