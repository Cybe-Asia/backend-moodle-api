package repository

import (
	"context"
	"time"

	"github.com/fauziagst/moodle-api-cms/internal/models"
	"github.com/jackc/pgx/v5/pgxpool"
)

type EnrollmentRepo struct {
	db *pgxpool.Pool
}

func NewEnrollmentRepo(db *pgxpool.Pool) *EnrollmentRepo {
	return &EnrollmentRepo{db: db}
}

// CreateBatch inserts multiple enrollment records in a transaction.
func (r *EnrollmentRepo) CreateBatch(ctx context.Context, enrollments []models.Enrollment) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	for _, e := range enrollments {
		_, err := tx.Exec(ctx, `
			INSERT INTO enrollments
			  (participant_id, moodle_user_id, course_id, course_name, category_id, category_name,
			   role_id, start_date, end_date, timestart, timeend, status, suspend, enrolled_by)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14)`,
			e.ParticipantID, e.MoodleUserID, e.CourseID, e.CourseName,
			e.CategoryID, e.CategoryName, e.RoleID,
			e.StartDate, e.EndDate, e.Timestart, e.Timeend,
			e.Status, e.Suspend, e.EnrolledBy,
		)
		if err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

// GetByParticipantID returns all enrollments for a given participant.
func (r *EnrollmentRepo) GetByParticipantID(ctx context.Context, participantID string) ([]models.Enrollment, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, participant_id, moodle_user_id, course_id, course_name,
		       category_id, category_name, role_id, start_date, end_date,
		       timestart, timeend, status, suspend, enrolled_by, created_at, updated_at
		FROM enrollments
		WHERE participant_id = $1
		ORDER BY created_at DESC`, participantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []models.Enrollment
	for rows.Next() {
		var e models.Enrollment
		if err := rows.Scan(
			&e.ID, &e.ParticipantID, &e.MoodleUserID, &e.CourseID, &e.CourseName,
			&e.CategoryID, &e.CategoryName, &e.RoleID, &e.StartDate, &e.EndDate,
			&e.Timestart, &e.Timeend, &e.Status, &e.Suspend, &e.EnrolledBy,
			&e.CreatedAt, &e.UpdatedAt,
		); err != nil {
			return nil, err
		}
		result = append(result, e)
	}
	return result, rows.Err()
}

// UpdateBatch updates enrollment fields for the given course IDs of a participant.
func (r *EnrollmentRepo) UpdateBatch(ctx context.Context, participantID string, courseIDs []int,
	startDate time.Time, endDate *time.Time, timestart, timeend int64, suspend bool, status models.EnrollmentStatus) error {

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	for _, cid := range courseIDs {
		_, err := tx.Exec(ctx, `
			UPDATE enrollments
			SET start_date=$1, end_date=$2, timestart=$3, timeend=$4,
			    suspend=$5, status=$6, updated_at=NOW()
			WHERE participant_id=$7 AND course_id=$8`,
			startDate, endDate, timestart, timeend, suspend, status, participantID, cid,
		)
		if err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

// SoftUnenrollByCourseIDs marks enrollments as 'unenrolled' (soft delete).
// The rows are kept so the participant's history remains visible.
func (r *EnrollmentRepo) SoftUnenrollByCourseIDs(ctx context.Context, participantID string, courseIDs []int) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	for _, cid := range courseIDs {
		if _, err := tx.Exec(ctx, `
			UPDATE enrollments
			SET status = 'unenrolled', suspend = FALSE, updated_at = NOW()
			WHERE participant_id = $1 AND course_id = $2`,
			participantID, cid,
		); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

// SoftUnenrollAll marks ALL enrollments of a participant as 'unenrolled'.
func (r *EnrollmentRepo) SoftUnenrollAll(ctx context.Context, participantID string) error {
	_, err := r.db.Exec(ctx, `
		UPDATE enrollments
		SET status = 'unenrolled', suspend = FALSE, updated_at = NOW()
		WHERE participant_id = $1 AND status != 'unenrolled'`,
		participantID,
	)
	return err
}

// ComputeStatus derives the enrollment status from timestamps and suspend flag.
func ComputeStatus(timestart, timeend int64, suspend bool) models.EnrollmentStatus {
	if suspend {
		return models.StatusSuspended
	}
	now := time.Now().Unix()
	if timestart > now {
		return models.StatusPending
	}
	if timeend > 0 && timeend < now {
		return models.StatusExpired
	}
	return models.StatusActive
}
