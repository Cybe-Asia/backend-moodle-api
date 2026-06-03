package moodle

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// ─── Domain types returned by Moodle ─────────────────────────────────────────

type MoodleUser struct {
	ID       int    `json:"id"`
	Username string `json:"username"`
}

type Course struct {
	ID           int    `json:"id"`
	ShortName    string `json:"shortname"`
	FullName     string `json:"fullname"`
	CategoryID   int    `json:"categoryid"`
	CategoryName string `json:"categoryname,omitempty"`
}

type Category struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Parent      int    `json:"parent"`
	CourseCount int    `json:"coursecount"`
}

type EnrolledCourse struct {
	ID       int    `json:"id"`
	FullName string `json:"fullname"`
}

// ─── Request param structs ────────────────────────────────────────────────────

type CreateUserParams struct {
	Username           string
	Password           string
	Firstname          string
	Lastname           string
	Email              string
	IDNumber           string
	ForcePasswordReset bool
}

type Enrolment struct {
	RoleID    int
	UserID    int
	CourseID  int
	Timestart int64
	Timeend   int64
	Suspend   int // 0 or 1
}

type Unenrolment struct {
	UserID   int
	CourseID int
}

// ─── Service ──────────────────────────────────────────────────────────────────

type Service struct {
	client *Client
}

func NewService(client *Client) *Service {
	return &Service{client: client}
}

// CreateUser calls core_user_create_users and returns the new Moodle user ID.
// If the user already exists in Moodle (duplicate username/email), it looks up
// and returns the existing user's ID instead of failing.
func (s *Service) CreateUser(params CreateUserParams) (int, error) {
	p := map[string]string{
		"users[0][username]":  params.Username,
		"users[0][password]":  params.Password,
		"users[0][firstname]": params.Firstname,
		"users[0][lastname]":  params.Lastname,
		"users[0][email]":     params.Email,
		"users[0][auth]":      "manual",
		// NOTE: auth_forcepasswordchange via preferences causes "invalidparameter"
		// in some Moodle versions — use core_user_update_users after creation instead.
	}
	if params.IDNumber != "" {
		p["users[0][idnumber]"] = params.IDNumber
	}

	body, err := s.client.Post("core_user_create_users", p)
	if err != nil {
		mErr, ok := err.(*MoodleError)
		if ok && isDuplicateUserError(mErr.ErrorCode, mErr.Message) {
			// User already exists — look up by username and return their ID
			return s.GetUserIDByUsername(params.Username)
		}
		return 0, fmt.Errorf("create moodle user: %w", err)
	}

	var users []MoodleUser
	if err := json.Unmarshal(body, &users); err != nil || len(users) == 0 {
		return 0, fmt.Errorf("parsing create_users response: %w", err)
	}

	id := users[0].ID

	// Apply force password reset separately if requested (avoids invalidparameter)
	if params.ForcePasswordReset {
		_ = s.setForcePasswordChange(id)
	}

	return id, nil
}

// isDuplicateUserError returns true for Moodle errors indicating a user already exists.
func isDuplicateUserError(code, message string) bool {
	code = strings.ToLower(code)
	msg := strings.ToLower(message)
	return code == "usernameexists" ||
		code == "emailexists" ||
		code == "invalidparameter" ||
		strings.Contains(msg, "username already exists") ||
		strings.Contains(msg, "email address is already registered")
}

// setForcePasswordChange updates the user's password-change preference after creation.
func (s *Service) setForcePasswordChange(userID int) error {
	_, err := s.client.Post("core_user_update_users", map[string]string{
		"users[0][id]":                         strconv.Itoa(userID),
		"users[0][preferences][0][type]":        "auth_forcepasswordchange",
		"users[0][preferences][0][value]":       "1",
	})
	return err
}

// GetUserIDByUsername fetches an existing Moodle user's ID by username.
func (s *Service) GetUserIDByUsername(username string) (int, error) {
	body, err := s.client.Post("core_user_get_users_by_field", map[string]string{
		"field":     "username",
		"values[0]": username,
	})
	if err != nil {
		return 0, fmt.Errorf("lookup user %q: %w", username, err)
	}
	var users []MoodleUser
	if err := json.Unmarshal(body, &users); err != nil || len(users) == 0 {
		return 0, fmt.Errorf("user %q not found in Moodle after duplicate error", username)
	}
	return users[0].ID, nil
}

// GetCoursesByCategory returns courses in a given category (skips id=1 root).
func (s *Service) GetCoursesByCategory(categoryID int) ([]Course, error) {
	if categoryID == 1 {
		return nil, nil
	}
	body, err := s.client.Post("core_course_get_courses_by_field", map[string]string{
		"field": "category",
		"value": strconv.Itoa(categoryID),
	})
	if err != nil {
		return nil, err
	}

	var result struct {
		Courses []Course `json:"courses"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("parsing courses response: %w", err)
	}
	return result.Courses, nil
}

// EnrollUsers calls enrol_manual_enrol_users in a single batch.
// Email-related Moodle errors ("Message was not sent") are treated as warnings —
// the enrollment itself succeeds even if SMTP is not configured.
func (s *Service) EnrollUsers(enrolments []Enrolment) error {
	p := map[string]string{}
	for i, e := range enrolments {
		prefix := fmt.Sprintf("enrolments[%d]", i)
		p[prefix+"[roleid]"]    = strconv.Itoa(e.RoleID)
		p[prefix+"[userid]"]    = strconv.Itoa(e.UserID)
		p[prefix+"[courseid]"]  = strconv.Itoa(e.CourseID)
		p[prefix+"[timestart]"] = strconv.FormatInt(e.Timestart, 10)
		p[prefix+"[timeend]"]   = strconv.FormatInt(e.Timeend, 10)
		p[prefix+"[suspend]"]   = strconv.Itoa(e.Suspend)
	}
	_, err := s.client.Post("enrol_manual_enrol_users", p)
	if err != nil {
		// Ignore email-sending failures — enrollment succeeded in Moodle,
		// email just wasn't delivered because SMTP is not configured.
		if isEmailError(err) {
			return nil
		}
		return err
	}
	return nil
}

// isEmailError returns true for Moodle errors that are purely about email delivery.
func isEmailError(err error) bool {
	mErr, ok := err.(*MoodleError)
	if !ok {
		return false
	}
	msg := strings.ToLower(mErr.Message)
	code := strings.ToLower(mErr.ErrorCode)
	return strings.Contains(msg, "message was not sent") ||
		strings.Contains(msg, "could not send email") ||
		strings.Contains(code, "messagenotsent") ||
		strings.Contains(code, "emailnotset")
}

// UnenrollUsers calls enrol_manual_unenrol_users in a batch.
func (s *Service) UnenrollUsers(unenrolments []Unenrolment) error {
	p := map[string]string{}
	for i, u := range unenrolments {
		prefix := fmt.Sprintf("enrolments[%d]", i)
		p[prefix+"[userid]"]   = strconv.Itoa(u.UserID)
		p[prefix+"[courseid]"] = strconv.Itoa(u.CourseID)
	}
	_, err := s.client.Post("enrol_manual_unenrol_users", p)
	return err
}

// GetUserCourses returns enrolled courses for a Moodle user.
func (s *Service) GetUserCourses(moodleUserID int) ([]EnrolledCourse, error) {
	body, err := s.client.Post("core_enrol_get_users_courses", map[string]string{
		"userid": strconv.Itoa(moodleUserID),
	})
	if err != nil {
		return nil, err
	}
	var courses []EnrolledCourse
	if err := json.Unmarshal(body, &courses); err != nil {
		return nil, fmt.Errorf("parsing enrolled courses: %w", err)
	}
	return courses, nil
}

// GetCategories returns all Moodle categories.
func (s *Service) GetCategories() ([]Category, error) {
	body, err := s.client.Post("core_course_get_categories", map[string]string{})
	if err != nil {
		return nil, err
	}
	var cats []Category
	if err := json.Unmarshal(body, &cats); err != nil {
		return nil, fmt.Errorf("parsing categories: %w", err)
	}
	return cats, nil
}
