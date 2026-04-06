CREATE TABLE devices (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    serial       VARCHAR(100) UNIQUE NOT NULL,
    model        VARCHAR(10)  NOT NULL CHECK (model IN ('C72','P80','R3')),
    name         VARCHAR(255),
    location_id  UUID,
    last_seen_at TIMESTAMPTZ,
    is_active    BOOLEAN NOT NULL DEFAULT true,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_devices_serial    ON devices(serial);
CREATE INDEX idx_devices_is_active ON devices(is_active);
