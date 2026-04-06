-- Función NOTIFY para WebSocket en tiempo real
CREATE OR REPLACE FUNCTION notify_scan_event()
RETURNS TRIGGER AS $$
BEGIN
    PERFORM pg_notify(
        'scan_events',
        json_build_object(
            'id',        NEW.id,
            'device_id', NEW.device_id,
            'asset_id',  NEW.asset_id,
            'type',      NEW.type,
            'epc',       NEW.epc,
            'barcode',   NEW.barcode,
            'status',    NEW.status,
            'created_at',NEW.created_at
        )::text
    );
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_notify_scan
AFTER INSERT ON scan_events
FOR EACH ROW EXECUTE FUNCTION notify_scan_event();

-- Función de rate limiting atómica
CREATE OR REPLACE FUNCTION check_rate_limit(
    p_key VARCHAR,
    p_max_requests INT,
    p_window_seconds INT
) RETURNS BOOLEAN AS $$
DECLARE v_count INT;
BEGIN
    INSERT INTO rate_limits (key, requests, window_start)
    VALUES (p_key, 1, NOW())
    ON CONFLICT (key) DO UPDATE SET
        requests = CASE
            WHEN rate_limits.window_start < NOW() - (p_window_seconds || ' seconds')::INTERVAL
            THEN 1
            ELSE rate_limits.requests + 1
        END,
        window_start = CASE
            WHEN rate_limits.window_start < NOW() - (p_window_seconds || ' seconds')::INTERVAL
            THEN NOW()
            ELSE rate_limits.window_start
        END
    RETURNING requests INTO v_count;
    RETURN v_count <= p_max_requests;
END;
$$ LANGUAGE plpgsql;

-- Función updated_at automático
CREATE OR REPLACE FUNCTION update_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_users_updated_at
BEFORE UPDATE ON users
FOR EACH ROW EXECUTE FUNCTION update_updated_at();

CREATE TRIGGER trg_devices_updated_at
BEFORE UPDATE ON devices
FOR EACH ROW EXECUTE FUNCTION update_updated_at();

CREATE TRIGGER trg_assets_updated_at
BEFORE UPDATE ON assets
FOR EACH ROW EXECUTE FUNCTION update_updated_at();
