package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/nenav/nenav/backend/internal/domain/inventory"
	"github.com/nenav/nenav/backend/internal/repository"
)

func (db *DB) CreateInventoryItem(ctx context.Context, item *inventory.Item) error {
	if item.ID == uuid.Nil {
		item.ID = uuid.New()
	}
	now := time.Now()
	if item.CreatedAt.IsZero() {
		item.CreatedAt = now
	}
	item.UpdatedAt = now
	if item.Unit == "" {
		item.Unit = "unit"
	}
	_, err := db.Pool.Exec(ctx, `
		INSERT INTO inventory_items (id, sku, name, owner_type, owner_org_id, location, quantity, unit, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`, item.ID, item.SKU, item.Name, item.OwnerType, item.OwnerOrgID, item.Location, item.Quantity, item.Unit, item.CreatedAt, item.UpdatedAt)
	if err != nil {
		return fmt.Errorf("create inventory item: %w", err)
	}
	return nil
}

func (db *DB) GetInventoryItemByID(ctx context.Context, id uuid.UUID) (*inventory.Item, error) {
	var it inventory.Item
	err := db.Pool.QueryRow(ctx, `
		SELECT id, sku, name, owner_type, owner_org_id, location, quantity, unit, created_at, updated_at
		FROM inventory_items WHERE id = $1
	`, id).Scan(&it.ID, &it.SKU, &it.Name, &it.OwnerType, &it.OwnerOrgID, &it.Location, &it.Quantity, &it.Unit, &it.CreatedAt, &it.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, repository.ErrNotFound
		}
		return nil, fmt.Errorf("get inventory item: %w", err)
	}
	return &it, nil
}

func (db *DB) ListInventoryItems(ctx context.Context, ownerType string, ownerOrgID *uuid.UUID) ([]inventory.Item, error) {
	rows, err := db.Pool.Query(ctx, `
		SELECT id, sku, name, owner_type, owner_org_id, location, quantity, unit, created_at, updated_at
		FROM inventory_items
		WHERE ($1 = '' OR owner_type = $1)
		  AND ($2::uuid IS NULL OR owner_org_id = $2::uuid)
		ORDER BY created_at DESC
	`, ownerType, ownerOrgID)
	if err != nil {
		return nil, fmt.Errorf("list inventory items: %w", err)
	}
	defer rows.Close()
	list := make([]inventory.Item, 0)
	for rows.Next() {
		var it inventory.Item
		if err := rows.Scan(&it.ID, &it.SKU, &it.Name, &it.OwnerType, &it.OwnerOrgID, &it.Location, &it.Quantity, &it.Unit, &it.CreatedAt, &it.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan inventory item: %w", err)
		}
		list = append(list, it)
	}
	return list, rows.Err()
}

func (db *DB) RecordInventoryMovement(ctx context.Context, mv *inventory.Movement) (*inventory.Item, error) {
	if mv.ID == uuid.Nil {
		mv.ID = uuid.New()
	}
	if mv.CreatedAt.IsZero() {
		mv.CreatedAt = time.Now()
	}
	tx, err := db.Pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin inventory tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var it inventory.Item
	err = tx.QueryRow(ctx, `
		SELECT id, sku, name, owner_type, owner_org_id, location, quantity, unit, created_at, updated_at
		FROM inventory_items WHERE id = $1 FOR UPDATE
	`, mv.ItemID).Scan(&it.ID, &it.SKU, &it.Name, &it.OwnerType, &it.OwnerOrgID, &it.Location, &it.Quantity, &it.Unit, &it.CreatedAt, &it.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, repository.ErrNotFound
		}
		return nil, fmt.Errorf("lock inventory item: %w", err)
	}

	switch mv.MovementType {
	case inventory.MoveReceipt, inventory.MoveReturn:
		it.Quantity += mv.Quantity
	case inventory.MoveIssue, inventory.MoveConsume:
		if it.Quantity < mv.Quantity {
			return nil, inventory.ErrInsufficientStock
		}
		it.Quantity -= mv.Quantity
	case inventory.MoveAdjustment:
		it.Quantity += mv.Quantity
	default:
		return nil, inventory.ErrInvalidMovementType
	}
	it.UpdatedAt = time.Now()

	if _, err := tx.Exec(ctx, `UPDATE inventory_items SET quantity = $1, updated_at = $2 WHERE id = $3`, it.Quantity, it.UpdatedAt, it.ID); err != nil {
		return nil, fmt.Errorf("update inventory quantity: %w", err)
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO inventory_movements (id, item_id, owner_type, owner_org_id, movement_type, quantity, from_location, to_location, custodian_id, booking_id, actor_id, reason, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, NULLIF($7, ''), NULLIF($8, ''), $9, $10, $11, NULLIF($12, ''), $13)
	`, mv.ID, mv.ItemID, it.OwnerType, it.OwnerOrgID, mv.MovementType, mv.Quantity, mv.FromLocation, mv.ToLocation, mv.CustodianID, mv.BookingID, mv.ActorID, mv.Reason, mv.CreatedAt); err != nil {
		return nil, fmt.Errorf("insert inventory movement: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit inventory tx: %w", err)
	}
	return &it, nil
}
