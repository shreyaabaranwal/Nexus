package postgres

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/shreyaabaranwal/nexus/internal/audit"
)

type AuditStore struct {
	db *DB
}

func NewAuditStore(db *DB) *AuditStore {
	return &AuditStore{db: db}
}

func (s *AuditStore) Record(ctx context.Context, event audit.Event) error {
	metadataJSON, err := json.Marshal(event.Metadata)
	if err != nil {
		return fmt.Errorf("failed to marshal audit metadata: %w", err)
	}

	_, err = s.db.Pool.Exec(ctx, `
		INSERT INTO audit_logs (id, tenant_id, actor_key_id, action, resource_type, resource_id, metadata, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`, event.ID, event.TenantID, event.ActorKeyID, event.Action, event.ResourceType, event.ResourceID, metadataJSON, event.CreatedAt)
	if err != nil {
		return fmt.Errorf("failed to record audit event: %w", err)
	}
	return nil
}