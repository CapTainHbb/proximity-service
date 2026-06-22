CREATE EXTENSION IF NOT EXISTS postgis;

CREATE TABLE IF NOT EXISTS businesses (
    id BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMPTZ,
    updated_at TIMESTAMPTZ,
    deleted_at TIMESTAMPTZ,
    name TEXT NOT NULL,
    description TEXT DEFAULT '',
    latitude DOUBLE PRECISION NOT NULL,
    longitude DOUBLE PRECISION NOT NULL,
    location geography(Point, 4326),
    address TEXT DEFAULT '',
    phone TEXT DEFAULT '',
    email TEXT NOT NULL
);

CREATE INDEX idx_businesses_deleted_at ON businesses (deleted_at);
CREATE INDEX idx_businesses_location ON businesses USING GIST (location);

UPDATE businesses SET location = ST_SetSRID(ST_MakePoint(longitude, latitude), 4326)::geography WHERE location IS NULL;
