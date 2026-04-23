CREATE TABLE IF NOT EXISTS geolocations (
    id BIGSERIAL PRIMARY KEY,
    ip_address BIGINT NOT NULL UNIQUE,
    country_code VARCHAR(2),
    country_name VARCHAR(100),
    city_name VARCHAR(100),
    latitude DOUBLE PRECISION NOT NULL,
    longitude DOUBLE PRECISION NOT NULL,
    mystery_value TEXT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    CONSTRAINT chk_ipv4_range CHECK (ip_address >= 0 AND ip_address <= 4294967295)
);

CREATE INDEX IF NOT EXISTS idx_geolocations_ip_address ON geolocations(ip_address);
