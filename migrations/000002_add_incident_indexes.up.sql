-- GIST index for geospatial queries (ST_Contains, ST_DWithin)
CREATE INDEX IF NOT EXISTS idx_incidents_geog ON incidents USING GIST (geog);

-- B-tree index for active status (used in WHERE active = true)
CREATE INDEX IF NOT EXISTS idx_incidents_active ON incidents (active) WHERE active = true;

-- Indexes for location_checks
CREATE INDEX IF NOT EXISTS idx_location_checks_user_id ON location_checks (user_id);
CREATE INDEX IF NOT EXISTS idx_location_checks_created_at ON location_checks (created_at);
CREATE INDEX IF NOT EXISTS idx_location_checks_point ON location_checks USING GIST (point);