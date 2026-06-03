package repository

import (
	"context"

	"github.com/fauziagst/moodle-api-cms/internal/models"
	"github.com/jackc/pgx/v5/pgxpool"
)

type AdminRepo struct {
	db *pgxpool.Pool
}

func NewAdminRepo(db *pgxpool.Pool) *AdminRepo {
	return &AdminRepo{db: db}
}

// Create inserts a new admin account. Returns the created user.
func (r *AdminRepo) Create(ctx context.Context, username, email, passwordHash, createdBy string) (*models.CmsUser, error) {
	const q = `
		INSERT INTO cms_users (username, email, password_hash, role, is_active, created_by)
		VALUES ($1, $2, $3, 'admin', TRUE, $4)
		RETURNING id, username, email, password_hash, role, is_active,
		          created_by, created_at, updated_at, last_login_at
	`
	row := r.db.QueryRow(ctx, q, username, email, passwordHash, createdBy)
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

// GetByID fetches a single admin by ID.
func (r *AdminRepo) GetByID(ctx context.Context, id string) (*models.CmsUser, error) {
	const q = `
		SELECT id, username, email, password_hash, role, is_active,
		       created_by, created_at, updated_at, last_login_at
		FROM cms_users WHERE id = $1 AND role = 'admin'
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

// GetByUsername fetches a CMS user (any role) by username — used for uniqueness checks.
func (r *AdminRepo) GetByUsername(ctx context.Context, username string) (*models.CmsUser, error) {
	const q = `SELECT id FROM cms_users WHERE username = $1`
	row := r.db.QueryRow(ctx, q, username)
	u := &models.CmsUser{}
	return u, row.Scan(&u.ID)
}

// GetByEmail fetches a CMS user (any role) by email — used for uniqueness checks.
func (r *AdminRepo) GetByEmail(ctx context.Context, email string) (*models.CmsUser, error) {
	const q = `SELECT id FROM cms_users WHERE email = $1`
	row := r.db.QueryRow(ctx, q, email)
	u := &models.CmsUser{}
	return u, row.Scan(&u.ID)
}

// List returns a paginated list of admin users (excludes super_admins).
func (r *AdminRepo) List(ctx context.Context, page, limit int) ([]*models.CmsUser, int, error) {
	offset := (page - 1) * limit

	var total int
	if err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM cms_users WHERE role = 'admin'`).Scan(&total); err != nil {
		return nil, 0, err
	}

	const q = `
		SELECT id, username, email, password_hash, role, is_active,
		       created_by, created_at, updated_at, last_login_at
		FROM cms_users
		WHERE role = 'admin'
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`
	rows, err := r.db.Query(ctx, q, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var users []*models.CmsUser
	for rows.Next() {
		u := &models.CmsUser{}
		if err := rows.Scan(
			&u.ID, &u.Username, &u.Email, &u.PasswordHash, &u.Role,
			&u.IsActive, &u.CreatedBy, &u.CreatedAt, &u.UpdatedAt, &u.LastLoginAt,
		); err != nil {
			return nil, 0, err
		}
		users = append(users, u)
	}
	return users, total, rows.Err()
}

// SetActive activates or deactivates an admin.
func (r *AdminRepo) SetActive(ctx context.Context, id string, isActive bool) error {
	_, err := r.db.Exec(ctx,
		`UPDATE cms_users SET is_active = $1 WHERE id = $2 AND role = 'admin'`,
		isActive, id,
	)
	return err
}

// UpdatePassword sets a new bcrypt hash for a user.
func (r *AdminRepo) UpdatePassword(ctx context.Context, id, newHash string) error {
	_, err := r.db.Exec(ctx,
		`UPDATE cms_users SET password_hash = $1 WHERE id = $2`,
		newHash, id,
	)
	return err
}
