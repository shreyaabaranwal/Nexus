CREATE TABLE IF NOT EXISTS audit_logs (
    id              TEXT PRIMARY KEY,
    tenant_id       TEXT NOT NULL,
    actor_key_id    TEXT NOT NULL,      -- which API key performed the action
    action          TEXT NOT NULL,      -- e.g. "workspace.create", "job.execute", "policy.deny"
    resource_type   TEXT NOT NULL,      -- e.g. "workspace", "job", "api_key"
    resource_id     TEXT NOT NULL,
    metadata        JSONB NOT NULL DEFAULT '{}',
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_audit_logs_tenant_id ON audit_logs (tenant_id);
CREATE INDEX IF NOT EXISTS idx_audit_logs_created_at ON audit_logs (created_at);
CREATE INDEX IF NOT EXISTS idx_audit_logs_action ON audit_logs (action);