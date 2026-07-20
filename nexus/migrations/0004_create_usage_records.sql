CREATE TABLE IF NOT EXISTS usage_records (
    id              TEXT PRIMARY KEY,
    tenant_id       TEXT NOT NULL,
    workspace_id    TEXT NOT NULL,
    job_id          TEXT NOT NULL,
    duration_ms     BIGINT NOT NULL,
    exit_code       INT NOT NULL,
    recorded_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Billing queries will mostly be "sum usage for this tenant in a date
-- range" — index both dimensions since either could be the primary
-- filter depending on the report.
CREATE INDEX IF NOT EXISTS idx_usage_records_tenant_id ON usage_records (tenant_id);
CREATE INDEX IF NOT EXISTS idx_usage_records_recorded_at ON usage_records (recorded_at);