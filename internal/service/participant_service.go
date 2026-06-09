package service

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/fauziagst/moodle-api-cms/internal/models"
	"github.com/fauziagst/moodle-api-cms/internal/moodle"
	"github.com/fauziagst/moodle-api-cms/internal/repository"
	"github.com/fauziagst/moodle-api-cms/internal/utils"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ─── Request / Response types ─────────────────────────────────────────────────

type RegisterEnrollRequest struct {
	Username           string `json:"username" binding:"required"`
	Password           string `json:"password" binding:"required"`
	Firstname          string `json:"firstname" binding:"required"`
	Lastname           string `json:"lastname" binding:"required"`
	Email              string `json:"email" binding:"required,email"`
	// CategoryIDs is used only by super_admin. For admin role, categories
	// are loaded from admin_category_assignments and this field is ignored.
	CategoryIDs        []int  `json:"category_ids"`
	RoleID             int    `json:"role_id" binding:"required"`
	StartDate          string `json:"start_date" binding:"required"`
	EndDate            string `json:"end_date"` // empty = no expiry
	IDNumber           string `json:"idnumber"`
	ForcePasswordReset bool   `json:"force_password_reset"`
	Suspend            bool   `json:"suspend"`
}

type EnrolledCourseResult struct {
	CourseID     int    `json:"course_id"`
	CourseName   string `json:"course_name"`
	CategoryID   int    `json:"category_id"`
	CategoryName string `json:"category_name"`
}

type RegisterEnrollResponse struct {
	ParticipantID string                 `json:"participant_id"`
	MoodleUserID  int                    `json:"moodle_user_id"`
	Username      string                 `json:"username"`
	Email         string                 `json:"email"`
	CoursesEnrolled int                  `json:"courses_enrolled"`
	Enrollments   []EnrolledCourseResult `json:"enrollments"`
}

type UpdateEnrollmentRequest struct {
	CourseIDs []int  `json:"course_ids"`
	StartDate string `json:"start_date"`
	EndDate   string `json:"end_date"`
	Suspend   bool   `json:"suspend"`
	RoleID    int    `json:"role_id"`
}

type UnenrollRequest struct {
	CourseIDs   []int `json:"course_ids"`
	CategoryIDs []int `json:"category_ids"`
	UnenrollAll bool  `json:"unenroll_all"`
}

// ─── Service ──────────────────────────────────────────────────────────────────

type ParticipantService struct {
	participantRepo   *repository.ParticipantRepo
	enrollmentRepo    *repository.EnrollmentRepo
	moodleSvc         *service_moodle
	moodleConfigSvc   *MoodleConfigService
	adminCategoryRepo *repository.AdminCategoryRepo
	db                *pgxpool.Pool
}

// service_moodle is a thin helper that fetches the Moodle client on demand.
type service_moodle struct {
	configSvc *MoodleConfigService
}

func (sm *service_moodle) get(ctx context.Context) (*moodle.Service, error) {
	token, baseURL, err := sm.configSvc.GetDecryptedToken(ctx)
	if err != nil {
		return nil, fmt.Errorf("moodle not configured: %w", err)
	}
	return moodle.NewService(moodle.NewClient(baseURL, token)), nil
}

func NewParticipantService(
	pRepo *repository.ParticipantRepo,
	eRepo *repository.EnrollmentRepo,
	moodleConfigSvc *MoodleConfigService,
	adminCategoryRepo *repository.AdminCategoryRepo,
	db *pgxpool.Pool,
) *ParticipantService {
	return &ParticipantService{
		participantRepo:   pRepo,
		enrollmentRepo:    eRepo,
		moodleSvc:         &service_moodle{configSvc: moodleConfigSvc},
		moodleConfigSvc:   moodleConfigSvc,
		adminCategoryRepo: adminCategoryRepo,
		db:                db,
	}
}

// RegisterAndEnroll creates a Moodle user and enrolls them in all courses under given categories.
// actorRole must be "admin" or "super_admin":
//   - "admin"       → categories are loaded from admin_category_assignments (req.CategoryIDs ignored)
//   - "super_admin" → categories come from req.CategoryIDs
func (s *ParticipantService) RegisterAndEnroll(ctx context.Context, req RegisterEnrollRequest, actorID, actorRole, ip string) (*RegisterEnrollResponse, error) {
	mSvc, err := s.moodleSvc.get(ctx)
	if err != nil {
		return nil, err
	}

	// Resolve category IDs based on role
	categoryIDs := req.CategoryIDs
	if actorRole == "admin" {
		assigned, err := s.adminCategoryRepo.GetByAdminID(ctx, actorID)
		if err != nil {
			return nil, fmt.Errorf("load admin categories: %w", err)
		}
		if len(assigned) == 0 {
			return nil, fmt.Errorf("no categories assigned to your account — contact the super admin")
		}
		categoryIDs = make([]int, len(assigned))
		for i, c := range assigned {
			categoryIDs[i] = c.CategoryID
		}
	} else if len(categoryIDs) == 0 {
		return nil, fmt.Errorf("category_ids is required")
	}

	// Step A: Create user in Moodle
	moodleUserID, err := mSvc.CreateUser(moodle.CreateUserParams{
		Username:           req.Username,
		Password:           req.Password,
		Firstname:          req.Firstname,
		Lastname:           req.Lastname,
		Email:              req.Email,
		IDNumber:           req.IDNumber,
		ForcePasswordReset: req.ForcePasswordReset,
	})
	if err != nil {
		return nil, fmt.Errorf("create moodle user: %w", err)
	}

	// Step B: Fetch courses for each category in parallel
	type catResult struct {
		courses    []moodle.Course
		categoryID int
		err        error
	}

	results := make([]catResult, len(categoryIDs))
	var wg sync.WaitGroup
	for i, catID := range categoryIDs {
		wg.Add(1)
		go func(idx, cid int) {
			defer wg.Done()
			courses, err := mSvc.GetCoursesByCategory(cid)
			results[idx] = catResult{courses: courses, categoryID: cid, err: err}
		}(i, catID)
	}
	wg.Wait()

	// Collect all courses, abort on first error
	var allCourses []moodle.Course
	for _, res := range results {
		if res.err != nil {
			return nil, fmt.Errorf("fetch courses for category %d: %w", res.categoryID, res.err)
		}
		allCourses = append(allCourses, res.courses...)
	}

	// Step C: Build and execute enrollment batch
	timestart, err := utils.DateToUnix(req.StartDate, false)
	if err != nil {
		return nil, err
	}
	var timeend int64
	if req.EndDate != "" {
		timeend, err = utils.DateToUnix(req.EndDate, true)
		if err != nil {
			return nil, err
		}
	}

	suspend := 0
	if req.Suspend {
		suspend = 1
	}

	enrolments := make([]moodle.Enrolment, len(allCourses))
	for i, c := range allCourses {
		enrolments[i] = moodle.Enrolment{
			RoleID:    req.RoleID,
			UserID:    moodleUserID,
			CourseID:  c.ID,
			Timestart: timestart,
			Timeend:   timeend,
			Suspend:   suspend,
		}
	}

	if len(enrolments) > 0 {
		if err := mSvc.EnrollUsers(enrolments); err != nil {
			return nil, fmt.Errorf("moodle enroll: %w", err)
		}
	}

	// Persist participant
	startParsed, _ := time.Parse("2006-01-02", req.StartDate)
	var endParsed *time.Time
	if req.EndDate != "" {
		t, _ := time.Parse("2006-01-02", req.EndDate)
		endParsed = &t
	}

	idnumPtr := (*string)(nil)
	if req.IDNumber != "" {
		idnumPtr = &req.IDNumber
	}
	actorIDPtr := &actorID

	p := &models.Participant{
		MoodleUserID: moodleUserID,
		Username:     req.Username,
		Firstname:    req.Firstname,
		Lastname:     req.Lastname,
		Email:        req.Email,
		IDNumber:     idnumPtr,
		CreatedBy:    actorIDPtr,
	}
	if err := s.participantRepo.Create(ctx, p); err != nil {
		return nil, fmt.Errorf("save participant: %w", err)
	}

	// Persist enrollments
	status := repository.ComputeStatus(timestart, timeend, req.Suspend)
	dbEnrollments := make([]models.Enrollment, len(allCourses))
	enrolledResults := make([]EnrolledCourseResult, len(allCourses))
	for i, c := range allCourses {
		catName := c.CategoryName // populated by Moodle's core_course_get_courses_by_field
		dbEnrollments[i] = models.Enrollment{
			ParticipantID: p.ID,
			MoodleUserID:  moodleUserID,
			CourseID:      c.ID,
			CourseName:    c.FullName,
			CategoryID:    c.CategoryID,
			CategoryName:  catName,
			RoleID:        req.RoleID,
			StartDate:     startParsed,
			EndDate:       endParsed,
			Timestart:     timestart,
			Timeend:       timeend,
			Status:        status,
			Suspend:       req.Suspend,
			EnrolledBy:    actorIDPtr,
		}
		enrolledResults[i] = EnrolledCourseResult{
			CourseID: c.ID, CourseName: c.FullName,
			CategoryID: c.CategoryID, CategoryName: catName,
		}
	}

	if len(dbEnrollments) > 0 {
		if err := s.enrollmentRepo.CreateBatch(ctx, dbEnrollments); err != nil {
			return nil, fmt.Errorf("save enrollments: %w", err)
		}
	}

	_ = utils.WriteLog(ctx, s.db, actorID, "create_participant", "participant", p.ID, req, nil, ip)

	return &RegisterEnrollResponse{
		ParticipantID:   p.ID,
		MoodleUserID:    moodleUserID,
		Username:        req.Username,
		Email:           req.Email,
		CoursesEnrolled: len(allCourses),
		Enrollments:     enrolledResults,
	}, nil
}

// UpdateEnrollment updates enrollment dates/suspend for specified courses.
func (s *ParticipantService) UpdateEnrollment(ctx context.Context, moodleUserID int, req UpdateEnrollmentRequest, actorID, ip string) error {
	mSvc, err := s.moodleSvc.get(ctx)
	if err != nil {
		return err
	}

	timestart, err := utils.DateToUnix(req.StartDate, false)
	if err != nil {
		return err
	}
	var timeend int64
	if req.EndDate != "" {
		timeend, err = utils.DateToUnix(req.EndDate, true)
		if err != nil {
			return err
		}
	}

	suspend := 0
	if req.Suspend {
		suspend = 1
	}

	enrolments := make([]moodle.Enrolment, len(req.CourseIDs))
	for i, cid := range req.CourseIDs {
		enrolments[i] = moodle.Enrolment{
			RoleID: req.RoleID, UserID: moodleUserID,
			CourseID: cid, Timestart: timestart, Timeend: timeend, Suspend: suspend,
		}
	}
	if err := mSvc.EnrollUsers(enrolments); err != nil {
		return err
	}

	p, err := s.participantRepo.GetByMoodleID(ctx, moodleUserID)
	if err != nil {
		return err
	}

	startParsed, _ := time.Parse("2006-01-02", req.StartDate)
	var endParsed *time.Time
	if req.EndDate != "" {
		t, _ := time.Parse("2006-01-02", req.EndDate)
		endParsed = &t
	}

	status := repository.ComputeStatus(timestart, timeend, req.Suspend)
	if err := s.enrollmentRepo.UpdateBatch(ctx, p.ID, req.CourseIDs, startParsed, endParsed, timestart, timeend, req.Suspend, status); err != nil {
		return err
	}

	_ = utils.WriteLog(ctx, s.db, actorID, "update_enrollment", "enrollment", fmt.Sprintf("%d", moodleUserID), req, nil, ip)
	return nil
}

// Unenroll removes the user from courses in Moodle and marks DB records as 'unenrolled' (soft delete).
// Participants remain visible in the list with status 'unenrolled'.
func (s *ParticipantService) Unenroll(ctx context.Context, moodleUserID int, req UnenrollRequest, actorID, ip string) error {
	mSvc, err := s.moodleSvc.get(ctx)
	if err != nil {
		return err
	}

	p, err := s.participantRepo.GetByMoodleID(ctx, moodleUserID)
	if err != nil {
		return err
	}

	courseIDs := req.CourseIDs

	// Resolve course IDs from unenroll_all or category filter
	if req.UnenrollAll || len(req.CategoryIDs) > 0 {
		enrollments, err := s.enrollmentRepo.GetByParticipantID(ctx, p.ID)
		if err != nil {
			return err
		}
		categorySet := map[int]bool{}
		for _, cid := range req.CategoryIDs {
			categorySet[cid] = true
		}
		for _, e := range enrollments {
			// Only unenroll courses that are currently active/pending/suspended
			if e.Status == models.StatusUnenrolled {
				continue
			}
			if req.UnenrollAll || categorySet[e.CategoryID] {
				courseIDs = append(courseIDs, e.CourseID)
			}
		}
	}

	if len(courseIDs) == 0 {
		return nil
	}

	// Call Moodle API to unenroll
	unenrolments := make([]moodle.Unenrolment, len(courseIDs))
	for i, cid := range courseIDs {
		unenrolments[i] = moodle.Unenrolment{UserID: moodleUserID, CourseID: cid}
	}
	if err := mSvc.UnenrollUsers(unenrolments); err != nil {
		return err
	}

	// Soft delete: mark as 'unenrolled' instead of deleting rows
	if req.UnenrollAll {
		if err := s.enrollmentRepo.SoftUnenrollAll(ctx, p.ID); err != nil {
			return err
		}
	} else {
		if err := s.enrollmentRepo.SoftUnenrollByCourseIDs(ctx, p.ID, courseIDs); err != nil {
			return err
		}
	}

	_ = utils.WriteLog(ctx, s.db, actorID, "unenroll", "enrollment", fmt.Sprintf("%d", moodleUserID), req, nil, ip)
	return nil
}

// GetEnrollmentStatus returns live enrollment data combined with DB status.
func (s *ParticipantService) GetEnrollmentStatus(ctx context.Context, moodleUserID int) (interface{}, error) {
	mSvc, err := s.moodleSvc.get(ctx)
	if err != nil {
		return nil, err
	}

	p, err := s.participantRepo.GetByMoodleID(ctx, moodleUserID)
	if err != nil {
		return nil, err
	}

	dbEnrollments, err := s.enrollmentRepo.GetByParticipantID(ctx, p.ID)
	if err != nil {
		return nil, err
	}

	liveCourses, err := mSvc.GetUserCourses(moodleUserID)
	if err != nil {
		return nil, err
	}

	liveMap := map[int]bool{}
	for _, lc := range liveCourses {
		liveMap[lc.ID] = true
	}

	// Recompute status from current timestamps
	type statusRow struct {
		models.Enrollment
		ComputedStatus models.EnrollmentStatus `json:"computed_status"`
	}
	rows := make([]statusRow, len(dbEnrollments))
	for i, e := range dbEnrollments {
		rows[i] = statusRow{
			Enrollment:     e,
			ComputedStatus: repository.ComputeStatus(e.Timestart, e.Timeend, e.Suspend),
		}
	}

	return map[string]interface{}{
		"participant":  p,
		"enrollments":  rows,
		"live_courses": liveCourses,
	}, nil
}

// ListParticipants returns a paginated list with enrollment summaries.
func (s *ParticipantService) ListParticipants(ctx context.Context, filter repository.ParticipantFilter, page, limit int) ([]*repository.ParticipantWithSummary, int, error) {
	return s.participantRepo.List(ctx, filter, page, limit)
}

// GetCategories fetches Moodle categories live.
func (s *ParticipantService) GetCategories(ctx context.Context) ([]moodle.Category, error) {
	mSvc, err := s.moodleSvc.get(ctx)
	if err != nil {
		return nil, err
	}
	return mSvc.GetCategories()
}
