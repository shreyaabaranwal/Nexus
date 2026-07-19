CREATE TABLE IF NOT EXISTS api_keys (
    id              TEXT PRIMARY KEY,
    tenant_id       TEXT NOT NULL,
    key_hash        TEXT NOT NULL UNIQUE,
    role            TEXT NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    last_used_at    TIMESTAMPTZ,
    revoked         BOOLEAN NOT NULL DEFAULT false
);

-- key_hash already has an implicit index from UNIQUE, but making it
-- explicit documents *why* it matters: every authenticated request
-- does a lookup by hash, so this must stay fast as the table grows.
CREATE INDEX IF NOT EXISTS idx_api_keys_key_hash ON api_keys (key_hash);