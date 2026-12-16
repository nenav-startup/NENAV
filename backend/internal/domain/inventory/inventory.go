package inventory

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

var (
	ErrInvalidOwnerType    = errors.New("invalid owner_type: must be nenav or agency")
	ErrInvalidMovementType = errors.New("invalid movement_type: must be receipt, issue, consume, return, or adjustment")
	ErrInsufficientStock   = errors.New("insufficient inventory quantity")
)

const (
	OwnerNENAV  = "nenav"
	OwnerAgency = "agency"

	MoveReceipt    = "receipt"
	MoveIssue      = "issue"
	MoveConsume    = "consume"
	MoveReturn     = "return"
	MoveAdjustment = "adjustment"
)

// Item represents stock with explicit legal ownership (NENAV-owned vs agency-owned).
type Item struct {
	ID         uuid.UUID  `json:"id"`
	SKU        string     `json:"sku"`
	Name       string     `json:"name"`
	OwnerType  string     `json:"owner_type"`
	OwnerOrgID *uuid.UUID `json:"owner_org_id,omitempty"`
	Location   string     `json:"location"`
	Quantity   int        `json:"quantity"`
	Unit       string     `json:"unit"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
}

// Movement records an auditable stock transfer, issue, consumption, or return.
type Movement struct {
	ID           uuid.UUID  `json:"id"`
	ItemID       uuid.UUID  `json:"item_id"`
	OwnerType    string     `json:"owner_type"`
	OwnerOrgID   *uuid.UUID `json:"owner_org_id,omitempty"`
	MovementType string     `json:"movement_type"`
	Quantity     int        `json:"quantity"`
	FromLocation string     `json:"from_location,omitempty"`
	ToLocation   string     `json:"to_location,omitempty"`
	CustodianID  *uuid.UUID `json:"custodian_id,omitempty"`
	BookingID    *uuid.UUID `json:"booking_id,omitempty"`
	ActorID      *uuid.UUID `json:"actor_id,omitempty"`
	Reason       string     `json:"reason,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
}
