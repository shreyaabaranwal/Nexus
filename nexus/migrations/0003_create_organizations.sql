CREATE TABLE IF NOT EXISTS organizations (
    id          TEXT PRIMARY KEY,
    name        TEXT NOT NULL,
    plan_tier   TEXT NOT NULL DEFAULT 'free',  -- free | pro | enterprise
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- api_keys currently has tenant_id as a free-standing string with no
-- referential integrity. This links it to a real organization so
-- tenant_id can no longer point at an org that doesn't exist.
ALTER TABLE api_keys
    ADD COLUMN IF NOT EXISTS organization_id TEXT REFERENCES organizations(id);