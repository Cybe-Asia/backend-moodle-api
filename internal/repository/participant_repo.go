package repository

import (
	"context"
	"strconv"
	"strings"

	"github.com/fauziagst/moodle-api-cms/internal/models"
	"github.com/jackc/pgx/v5/pgxpool"
)

// EnrollmentSummary is attached to each participant in list responses.
type EnrollmentSummary struct {
	Total      int    `json:"total"`
	Active     int    `json:"active"`
	Pending    int    `json:"pending"`
	Expired    int    `json:"expired"`
	Suspended  int    `json:"suspended"`
	Unenrolled int    `json:"unenrolled"`
	Overall    string `json:"overall"` // dominant status label
}

// ParticipantWithSummary is a participant + their enrollment summary.
type ParticipantWithSummary struct {
	models.Participant
	Summary EnrollmentSummary `json:"enrollment_summary"`
}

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
	Status string // enrollment status filter
}

// List returns participants with enrollment summary. Optionally filters by enrollment status.
func (r *ParticipantRepo) List(ctx context.Context, filter ParticipantFilter, page, limit int) ([]*ParticipantWithSummary, int, error) {
	offset := (page - 1) * limit

	var conditions []string
	args := []interface{}{}
	argIdx := 1

	if filter.Search != "" {
		conditions = append(conditions, "(p.username ILIKE $"+itoa(argIdx)+" OR p.email ILIKE $"+itoa(argIdx)+
			" OR p.firstname ILIKE $"+itoa(argIdx)+" OR p.lastname ILIKE $"+itoa(argIdx)+")")
		args = append(args, "%"+filter.Search+"%")
		argIdx++
	}

	// Status filter: only participants who have at least one enrollment with this status
	havingClause := ""
	if filter.Status != "" {
		conditions = append(conditions,
			"EXISTS (SELECT 1 FROM enrollments e2 WHERE e2.participant_id = p.id AND e2.status = $"+itoa(argIdx)+")")
		args = append(args, filter.Status)
		argIdx++
		_ = havingClause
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
	limitArg := argIdx
	offsetArg := argIdx + 1
	args = append(args, limit, offset)

	const q = `
		SELECT
			p.id, p.moodle_user_id, p.username, p.firstname, p.lastname, p.email,
			p.idnumber, p.moodle_login_url, p.created_by, p.created_at,
			-- enrollment summary
			COUNT(e.id)                                             AS total,
			COUNT(e.id) FILTER (WHERE e.status = 'active')         AS active,
			COUNT(e.id) FILTER (WHERE e.status = 'pending')        AS pending,
			COUNT(e.id) FILTER (WHERE e.status = 'expired')        AS expired,
			COUNT(e.id) FILTER (WHERE e.status = 'suspended')      AS suspended,
			COUNT(e.id) FILTER (WHERE e.status = 'unenrolled')     AS unenrolled
		FROM participants p
		LEFT JOIN enrollments e ON e.participant_id = p.id
		`

	rows, err := r.db.Query(ctx, q+where+`
		GROUP BY p.id
		ORDER BY p.created_at DESC
		LIMIT $`+itoa(limitArg)+` OFFSET $`+itoa(offsetArg), args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var results []*ParticipantWithSummary
	for rows.Next() {
		pw := &ParticipantWithSummary{}
		p := &pw.Participant
		s := &pw.Summary
		if err := rows.Scan(
			&p.ID, &p.MoodleUserID, &p.Username, &p.Firstname, &p.Lastname, &p.Email,
			&p.IDNumber, &p.MoodleLoginURL, &p.CreatedBy, &p.CreatedAt,
			&s.Total, &s.Active, &s.Pending, &s.Expired, &s.Suspended, &s.Unenrolled,
		); err != nil {
			return nil, 0, err
		}
		s.Overall = overallStatus(s)
		results = append(results, pw)
	}
	return results, total, rows.Err()
}

// overallStatus picks the most relevant status from the summary.
func overallStatus(s *EnrollmentSummary) string {
	if s.Total == 0 {
		return "no enrollments"
	}
	if s.Active > 0 {
		return "active"
	}
	if s.Pending > 0 {
		return "pending"
	}
	if s.Suspended > 0 {
		return "suspended"
	}
	if s.Expired > 0 {
		return "expired"
	}
	return "unenrolled"
}

func itoa(i int) string {
	return strconv.Itoa(i)
}
