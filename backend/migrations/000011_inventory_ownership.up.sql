-- Migration 000011: Inventory Ownership (NENAV-owned vs Agency-owned) & Movement Ledger

CREATE TABLE IF NOT EXISTS inventory_items (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    sku VARCHAR(80) NOT NULL,
    name VARCHAR(150) NOT NULL,
    owner_type VARCHAR(20) NOT NULL CHECK (owner_type IN ('nenav', 'agency')),
    owner_org_id UUID REFERENCES organisations(id) ON DELETE CASCADE,
    location VARCHAR(150) NOT NULL,
    quantity INT NOT NULL DEFAULT 0 CHECK (quantity >= 0),
    unit VARCHAR(30) NOT NULL DEFAULT 'unit',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (sku, owner_type, owner_org_id, location)
);

CREATE INDEX IF NOT EXISTS idx_inventory_items_org ON inventory_items(owner_org_id);

CREATE TABLE IF NOT EXISTS inventory_movements (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    item_id UUID NOT NULL REFERENCES inventory_items(id) ON DELETE CASCADE,
    owner_type VARCHAR(20) NOT NULL CHECK (owner_type IN ('nenav', 'agency')),
    owner_org_id UUID REFERENCES organisations(id) ON DELETE CASCADE,
    movement_type VARCHAR(30) NOT NULL CHECK (movement_type IN ('receipt', 'issue', 'consume', 'return', 'adjustment')),
    quantity INT NOT NULL CHECK (quantity > 0),
    from_location VARCHAR(150),
    to_location VARCHAR(150),
    custodian_id UUID REFERENCES users(id) ON DELETE SET NULL,
    booking_id UUID REFERENCES bookings(id) ON DELETE SET NULL,
    actor_id UUID REFERENCES users(id) ON DELETE SET NULL,
    reason TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_inventory_movements_item ON inventory_movements(item_id, created_at DESC);
