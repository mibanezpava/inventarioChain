CREATE TABLE assets (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    code        VARCHAR(100) UNIQUE NOT NULL,
    name        VARCHAR(255) NOT NULL,
    description TEXT,
    category_id UUID,
    location_id UUID,
    epc         VARCHAR(100) UNIQUE,
    barcode     VARCHAR(200) UNIQUE,
    metadata    JSONB DEFAULT '{}',
    status      VARCHAR(20) NOT NULL DEFAULT 'active'
                    CHECK (status IN ('active','inactive','lost')),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at  TIMESTAMPTZ
);

CREATE INDEX idx_assets_epc         ON assets(epc) WHERE epc IS NOT NULL;
CREATE INDEX idx_assets_barcode     ON assets(barcode) WHERE barcode IS NOT NULL;
CREATE INDEX idx_assets_status      ON assets(status);
CREATE INDEX idx_assets_deleted_at  ON assets(deleted_at);
CREATE INDEX idx_assets_name_trgm   ON assets USING gin(name gin_trgm_ops);
CREATE INDEX idx_assets_code_trgm   ON assets USING gin(code gin_trgm_ops);
