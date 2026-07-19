package postgres

import (
	"context"
	"fmt"

	"github.com/shreyaabaranwal/nexus/internal/workspace"
)

type SessionStore struct {
	db *DB
}

func NewSessionStore(db *DB) *SessionStore {
	return &SessionStore{db: db}
}

func (s *SessionStore) CreateSession(ctx context.Context, sess *workspace.Session) error {
	_, err := s.db.Pool.Exec(ctx, `
		INSERT INTO sessions (id, tenant_id, workspace_id, state, container_id, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`, sess.ID, sess.TenantID, sess.WorkspaceID, string(sess.State), sess.ContainerID, sess.CreatedAt, sess.UpdatedAt)
	if err != nil {
		return fmt.Errorf("failed to create session: %w", err)
	}
	return nil
}

func (s *SessionStore) GetSession(ctx context.Context, id string) (*workspace.Session, error) {
	row := s.db.Pool.QueryRow(ctx, `
		SELECT id, tenant_id, workspace_id, state, container_id, created_at, updated_at
		FROM sessions
		WHERE id = $1
	`, id)

	var sess workspace.Session
	var state string
	if err := row.Scan(&sess.ID, &sess.TenantID, &sess.WorkspaceID, &state, &sess.ContainerID, &sess.CreatedAt, &sess.UpdatedAt); err != nil {
		return nil, fmt.Errorf("session not found: %w", err)
	}
	sess.State = workspace.State(state)

	return &sess, nil
}

func (s *SessionStore) UpdateSession(ctx context.Context, sess *workspace.Session) error {
	_, err := s.db.Pool.Exec(ctx, `
		UPDATE sessions
		SET state = $1, container_id = $2, updated_at = $3
		WHERE id = $4
	`, string(sess.State), sess.ContainerID, sess.UpdatedAt, sess.ID)
	if err != nil {
		return fmt.Errorf("failed to update session: %w", err)
	}
	return nil
}

func (s *SessionStore) DeleteSession(ctx context.Context, id string) error {
	_, err := s.db.Pool.Exec(ctx, `DELETE FROM sessions WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("failed to delete session: %w", err)
	}
	return nil
}