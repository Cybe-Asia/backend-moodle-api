package repository

import (
	"context"
	"strconv"
	"strings"

	"github.com/fauziagst/moodle-api-cms/internal/models"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ParticipantRepo struct {
	db *pgxpool.Pool
}

func NewParticipantRepo(db *pgxpool.Pool) *ParticipantRepo {
	return &ParticipantRepo{db: db}
}

func (r *ParticipantRepo) Create(ctx context.Context, p *models.Participant) error {
	return r.db.QueryRow(ctx, `
		INSERT INTO participants (moodle_user_id, username, firstname, lastname, email, idnumber, moodle_login_url, created_by)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, created_at`,
		p.MoodleUserID, p.Username, p.Firstname, p.Lastname, p.Email,
		p.IDNumber, p.MoodleLoginURL, p.CreatedBy,
	).Scan(&p.ID, &p.CreatedAt)
}

func (r *ParticipantRepo) GetByID(ctx context.Context, id string) (*models.Participant, error) {
	p := &models.Participant{}
	return p, r.db.QueryRow(ctx, `
		SELECT id, moodle_user_id, username, firstname, lastname, email,
		       idnumber, moodle_login_url, created_by, created_at
		FROM participants WHERE id = $1`, id).Scan(
		&p.ID, &p.MoodleUserID, &p.Username, &p.Firstname, &p.Lastname, &p.Email,
		&p.IDNumber, &p.MoodleLoginURL, &p.CreatedBy, &p.CreatedAt,
	)
}

func (r *ParticipantRepo) GetByMoodleID(ctx context.Context, moodleUserID int) (*models.Participant, error) {
	p := &models.Participant{}
	return p, r.db.QueryRow(ctx, `
		SELECT id, moodle_user_id, username, firstname, lastname, email,
		       idnumber, moodle_login_url, created_by, created_at
		FROM participants WHERE moodle_user_id = $1`, moodleUserID).Scan(
		&p.ID, &p.MoodleUserID, &p.Username, &p.Firstname, &p.Lastname, &p.Email,
		&p.IDNumber, &p.MoodleLoginURL, &p.CreatedBy, &p.CreatedAt,
	)
}

// ParticipantFilter defines list query filters.
type ParticipantFilter struct {
	Search string
	Status string // enrollment status
}

// List returns participants with optional search/status filter.
func (r *ParticipantRepo) List(ctx context.Context, filter ParticipantFilter, page, limit int) ([]*models.Participant, int, error) {
	offset := (page - 1) * limit

	var conditions []string
	args := []interface{}{}
	argIdx := 1

	if filter.Search != "" {
		conditions = append(conditions, "(p.username ILIKE $"+itoa(argIdx)+" OR p.email ILIKE $"+itoa(argIdx)+" OR p.firstname ILIKE $"+itoa(argIdx)+" OR p.lastname ILIKE $"+itoa(argIdx)+")")
		args = append(args, "%"+filter.Search+"%")
		argIdx++
	}

	where := ""
	if len(conditions) > 0 {
		where = "WHERE " + strings.Join(conditions, " AND ")
	}

	var total int
	if err := r.db.QueryRow(ctx, "SELECT COUNT(*) FROM participants p "+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	// Add pagination args
	args = append(args, limit, offset)
	rows, err := r.db.Query(ctx, `
		SELECT p.id, p.moodle_user_id, p.username, p.firstname, p.lastname, p.email,
		       p.idnumber, p.moodle_login_url, p.created_by, p.created_at
		FROM participants p `+where+`
		ORDER BY p.created_at DESC
		LIMIT $`+itoa(argIdx)+` OFFSET $`+itoa(argIdx+1), args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var results []*models.Participant
	for rows.Next() {
		p := &models.Participant{}
		if err := rows.Scan(
			&p.ID, &p.MoodleUserID, &p.Username, &p.Firstname, &p.Lastname, &p.Email,
			&p.IDNumber, &p.MoodleLoginURL, &p.CreatedBy, &p.CreatedAt,
		); err != nil {
			return nil, 0, err
		}
		results = append(results, p)
	}
	return results, total, rows.Err()
}

func itoa(i int) string {
	return strconv.Itoa(i)
}
