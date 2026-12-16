-- Migration 000010: Multi-Tenant Organisations, Branches & Scoped RBAC Memberships

CREATE TABLE IF NOT EXISTS organisations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(150) NOT NULL,
    org_type VARCHAR(30) NOT NULL CHECK (org_type IN ('agency', 'enterprise_customer', 'supplier')),
    legal_name VARCHAR(200),
    gstin VARCHAR(20),
    kyc_status VARCHAR(20) NOT NULL DEFAULT 'pending' CHECK (kyc_status IN ('pending', 'verified', 'rejected')),
    status VARCHAR(20) NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'suspended', 'deactivated')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS organisation_branches (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organisation_id UUID NOT NULL REFERENCES organisations(id) ON DELETE CASCADE,
    name VARCHAR(120) NOT NULL,
    city VARCHAR(100) NOT NULL DEFAULT 'Hyderabad',
    address_line TEXT,
    latitude NUMERIC(10,7) DEFAULT 17.385044,
    longitude NUMERIC(10,7) DEFAULT 78.486671,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_org_branches_org ON organisation_branches(organisation_id);

CREATE TABLE IF NOT EXISTS organisation_memberships (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organisation_id UUID NOT NULL REFERENCES organisations(id) ON DELETE CASCADE,
    branch_id UUID REFERENCES organisation_branches(id) ON DELETE SET NULL,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    role VARCHAR(50) NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'suspended', 'revoked')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (organisation_id, user_id)
);

CREATE INDEX IF NOT EXISTS idx_org_memberships_user ON organisation_memberships(user_id);
CREATE INDEX IF NOT EXISTS idx_org_memberships_org ON organisation_memberships(organisation_id);
