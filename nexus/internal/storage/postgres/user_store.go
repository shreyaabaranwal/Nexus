package postgres

import (
	"context"
	"fmt"

	"github.com/shreyaabaranwal/nexus/internal/auth"
	"github.com/shreyaabaranwal/nexus/internal/user"
)

type UserStore struct {
	db *DB
}

func NewUserStore(db *DB) *UserStore {
	return &UserStore{db: db}
}

func (s *UserStore) Create(ctx context.Context, u *user.User) error {
	_, err := s.db.Pool.Exec(ctx, `
		INSERT INTO users (id, organization_id, email, password_hash, role, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`, u.ID, u.OrganizationID, u.Email, u.PasswordHash, string(u.Role), u.CreatedAt)
	if err != nil {
		return fmt.Errorf("failed to create user: %w", err)
	}
	return nil
}

func (s *UserStore) GetByEmail(ctx context.Context, email string) (*user.User, error) {
	row := s.db.Pool.QueryRow(ctx, `
		SELECT id, organization_id, email, password_hash, role, created_at
		FROM users WHERE email = $1
	`, email)

	var u user.User
	var role string
	if err := row.Scan(&u.ID, &u.OrganizationID, &u.Email, &u.PasswordHash, &role, &u.CreatedAt); err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}
	u.Role = auth.Role(role)
	return &u, nil
}

func (s *UserStore) GetByID(ctx context.Context, id string) (*user.User, error) {
	row := s.db.Pool.QueryRow(ctx, `
		SELECT id, organization_id, email, password_hash, role, created_at
		FROM users WHERE id = $1
	`, id)

	var u user.User
	var role string
	if err := row.Scan(&u.ID, &u.OrganizationID, &u.Email, &u.PasswordHash, &role, &u.CreatedAt); err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}
	u.Role = auth.Role(role)
	return &u, nil
}