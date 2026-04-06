CREATE TABLE scan_events (
    id         UUID NOT NULL DEFAULT gen_random_uuid(),
    device_id  UUID NOT NULL REFERENCES devices(id),
    asset_id   UUID REFERENCES assets(id),
    type       VARCHAR(10) NOT NULL CHECK (type IN ('RFID','BARCODE')),
    epc        VARCHAR(100),
    barcode    VARCHAR(200),
    rssi       DOUBLE PRECISION DEFAULT 0,
    latitude   DOUBLE PRECISION,
    longitude  DOUBLE PRECISION,
    status     VARCHAR(20) NOT NULL DEFAULT 'pending'
                   CHECK (status IN ('pending','processed','duplicate','unknown_tag')),
    batch_id   UUID,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (id, created_at)
);

-- Convertir en hypertable de TimescaleDB
SELECT create_hypertable('scan_events', 'created_at');

CREATE INDEX idx_scan_device_id  ON scan_events(device_id, created_at DESC);
CREATE INDEX idx_scan_asset_id   ON scan_events(asset_id,  created_at DESC);
CREATE INDEX idx_scan_epc        ON scan_events(epc)       WHERE epc IS NOT NULL;
CREATE INDEX idx_scan_barcode    ON scan_events(barcode)   WHERE barcode IS NOT NULL;
CREATE INDEX idx_scan_status     ON scan_events(status,    created_at DESC);
CREATE INDEX idx_scan_batch_id   ON scan_events(batch_id)  WHERE batch_id IS NOT NULL;
