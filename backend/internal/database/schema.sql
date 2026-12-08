CREATE TABLE IF NOT EXISTS devices (
    device_id VARCHAR(100) PRIMARY KEY,

    latitude DOUBLE PRECISION NOT NULL,
    longitude DOUBLE PRECISION NOT NULL,

    latest_temperature DOUBLE PRECISION,
    latest_humidity DOUBLE PRECISION,

    last_seen TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS telemetry (
    id BIGSERIAL PRIMARY KEY,

    device_id VARCHAR(100) NOT NULL
        REFERENCES devices(device_id),

    temperature_c DOUBLE PRECISION NOT NULL,
    humidity_pct DOUBLE PRECISION NOT NULL,

    latitude DOUBLE PRECISION NOT NULL,
    longitude DOUBLE PRECISION NOT NULL,

    recorded_at TIMESTAMPTZ NOT NULL,
    received_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT unique_device_reading
        UNIQUE (device_id, recorded_at)
);

-- Optimized for individual device history queries.
CREATE INDEX IF NOT EXISTS idx_telemetry_device_time
ON telemetry (device_id, recorded_at DESC);

-- Useful for global time-based queries.
CREATE INDEX IF NOT EXISTS idx_telemetry_recorded_at
ON telemetry (recorded_at DESC);