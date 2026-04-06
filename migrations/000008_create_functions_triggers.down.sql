DROP TRIGGER IF EXISTS trg_assets_updated_at ON assets;
DROP TRIGGER IF EXISTS trg_devices_updated_at ON devices;
DROP TRIGGER IF EXISTS trg_users_updated_at ON users;
DROP FUNCTION IF EXISTS update_updated_at();

DROP FUNCTION IF EXISTS check_rate_limit(VARCHAR, INT, INT);

DROP TRIGGER IF EXISTS trg_notify_scan ON scan_events;
DROP FUNCTION IF EXISTS notify_scan_event();
