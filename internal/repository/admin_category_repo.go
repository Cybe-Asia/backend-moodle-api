package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

// AdminCategory represents one category assignment row.
type AdminCategory struct {
	ID           string `db:"id" json:"id"`
	AdminID      string `db:"admin_id" json:"admin_id"`
	CategoryID   int    `db:"category_id" json:"category_id"`
	CategoryName string `db:"category_name" json:"category_name"`
	AssignedBy   string `db:"assigned_by" json:"assigned_by,omitempty"`
}

type AdminCategoryRepo struct {
	db *pgxpool.Pool
}

func NewAdminCategoryRepo(db *pgxpool.Pool) *AdminCategoryRepo {
	return &AdminCategoryRepo{db: db}
}

// GetByAdminID returns all category assignments for a given admin.
func (r *AdminCategoryRepo) GetByAdminID(ctx context.Context, adminID string) ([]AdminCategory, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, admin_id, category_id, category_name, COALESCE(assigned_by::text, '') AS assigned_by
		FROM admin_category_assignments
		WHERE admin_id = $1
		ORDER BY category_name`, adminID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []AdminCategory
	for rows.Next() {
		var c AdminCategory
		if err := rows.Scan(&c.ID, &c.AdminID, &c.CategoryID, &c.CategoryName, &c.AssignedBy); err != nil {
			return nil, err
		}
		result = append(result, c)
	}
	return result, rows.Err()
}

// ReplaceAll replaces all category assignments for an admin in one transaction.
func (r *AdminCategoryRepo) ReplaceAll(ctx context.Context, adminID, assignedBy string, categories []AdminCategory) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	// Delete existing
	if _, err := tx.Exec(ctx, `DELETE FROM admin_category_assignments WHERE admin_id = $1`, adminID); err != nil {
		return err
	}

	// Insert new
	for _, c := range categories {
		if _, err := tx.Exec(ctx, `
			INSERT INTO admin_category_assignments (admin_id, category_id, category_name, assigned_by)
			VALUES ($1, $2, $3, $4)
			ON CONFLICT (admin_id, category_id) DO UPDATE SET category_name = EXCLUDED.category_name`,
			adminID, c.CategoryID, c.CategoryName, assignedBy,
		); err != nil {
			return err
		}
	}

	return tx.Commit(ctx)
}
