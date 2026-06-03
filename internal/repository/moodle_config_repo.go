package repository

import (
	"context"
	"time"

	"github.com/fauziagst/moodle-api-cms/internal/models"
	"github.com/jackc/pgx/v5/pgxpool"
)

type MoodleConfigRepo struct {
	db *pgxpool.Pool
}

func NewMoodleConfigRepo(db *pgxpool.Pool) *MoodleConfigRepo {
	return &MoodleConfigRepo{db: db}
}

// GetActive returns the current active Moodle config row.
func (r *MoodleConfigRepo) GetActive(ctx context.Context) (*models.MoodleConfig, error) {
	const q = `
		SELECT id, base_url, ws_token, is_active, updated_by, updated_at
		FROM moodle_config
		WHERE is_active = TRUE
		LIMIT 1
	`
	row := r.db.QueryRow(ctx, q)
	cfg := &models.MoodleConfig{}
	err := row.Scan(&cfg.ID, &cfg.BaseURL, &cfg.WsToken, &cfg.IsActive, &cfg.UpdatedBy, &cfg.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return cfg, nil
}

// Upsert inserts or replaces the active Moodle config.
// The wsTokenEncrypted should already be AES-256-GCM encrypted.
func (r *MoodleConfigRepo) Upsert(ctx context.Context, baseURL, wsTokenEncrypted, updatedBy string) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	// Deactivate all existing rows
	_, err = tx.Exec(ctx, `UPDATE moodle_config SET is_active = FALSE`)
	if err != nil {
		return err
	}

	// Insert new active row
	_, err = tx.Exec(ctx,
		`INSERT INTO moodle_config (base_url, ws_token, is_active, updated_by, updated_at)
		 VALUES ($1, $2, TRUE, $3, $4)`,
		baseURL, wsTokenEncrypted, updatedBy, time.Now(),
	)
	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}
