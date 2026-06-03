package repository

import (
	"context"
	"time"

	"github.com/fauziagst/moodle-api-cms/internal/models"
	"github.com/jackc/pgx/v5/pgxpool"
)

type AuthRepo struct {
	db *pgxpool.Pool
}

func NewAuthRepo(db *pgxpool.Pool) *AuthRepo {
	return &AuthRepo{db: db}
}

// GetByUsername fetches a CMS user by username for login.
func (r *AuthRepo) GetByUsername(ctx context.Context, username string) (*models.CmsUser, error) {
	const q = `
		SELECT id, username, email, password_hash, role, is_active, created_by,
		       created_at, updated_at, last_login_at
		FROM cms_users
		WHERE username = $1
	`
	row := r.db.QueryRow(ctx, q, username)
	u := &models.CmsUser{}
	err := row.Scan(
		&u.ID, &u.Username, &u.Email, &u.PasswordHash, &u.Role,
		&u.IsActive, &u.CreatedBy, &u.CreatedAt, &u.UpdatedAt, &u.LastLoginAt,
	)
	if err != nil {
		return nil, err
	}
	return u, nil
}

// GetByID fetches a CMS user by ID.
func (r *AuthRepo) GetByID(ctx context.Context, id string) (*models.CmsUser, error) {
	const q = `
		SELECT id, username, email, password_hash, role, is_active, created_by,
		       created_at, updated_at, last_login_at
		FROM cms_users
		WHERE id = $1
	`
	row := r.db.QueryRow(ctx, q, id)
	u := &models.CmsUser{}
	err := row.Scan(
		&u.ID, &u.Username, &u.Email, &u.PasswordHash, &u.Role,
		&u.IsActive, &u.CreatedBy, &u.CreatedAt, &u.UpdatedAt, &u.LastLoginAt,
	)
	if err != nil {
		return nil, err
	}
	return u, nil
}

// UpdateLastLogin sets the last_login_at timestamp for a user.
func (r *AuthRepo) UpdateLastLogin(ctx context.Context, id string) error {
	_, err := r.db.Exec(ctx,
		`UPDATE cms_users SET last_login_at = $1 WHERE id = $2`,
		time.Now(), id,
	)
	return err
}
