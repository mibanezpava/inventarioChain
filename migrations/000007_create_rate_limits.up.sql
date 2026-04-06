CREATE TABLE rate_limits (
    key          VARCHAR(150) PRIMARY KEY,
    requests     INT NOT NULL DEFAULT 1,
    window_start TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_rate_limits_window ON rate_limits(window_start);
