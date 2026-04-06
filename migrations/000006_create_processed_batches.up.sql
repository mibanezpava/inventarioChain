CREATE TABLE processed_batches (
    batch_id    UUID PRIMARY KEY,
    device_id   UUID NOT NULL REFERENCES devices(id),
    processed   INT NOT NULL DEFAULT 0,
    duplicates  INT NOT NULL DEFAULT 0,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    expires_at  TIMESTAMPTZ NOT NULL DEFAULT NOW() + INTERVAL '24 hours'
);

CREATE INDEX idx_batches_expires_at ON processed_batches(expires_at);
CREATE INDEX idx_batches_device_id  ON processed_batches(device_id);
