package models

import (
	"encoding/json"
	"time"
)

// ─── CMS Users ────────────────────────────────────────────────────────────────

type UserRole string

const (
	RoleAdmin      UserRole = "admin"
	RoleSuperAdmin UserRole = "super_admin"
)

type CmsUser struct {
	ID           string     `db:"id" json:"id"`
	Username     string     `db:"username" json:"username"`
	Email        string     `db:"email" json:"email"`
	PasswordHash string     `db:"password_hash" json:"-"`
	Role         UserRole   `db:"role" json:"role"`
	IsActive     bool       `db:"is_active" json:"is_active"`
	CreatedBy    *string    `db:"created_by" json:"created_by,omitempty"`
	CreatedAt    time.Time  `db:"created_at" json:"created_at"`
	UpdatedAt    time.Time  `db:"updated_at" json:"updated_at"`
	LastLoginAt  *time.Time `db:"last_login_at" json:"last_login_at,omitempty"`
}

// ─── Moodle Config ────────────────────────────────────────────────────────────

type MoodleConfig struct {
	ID        string    `db:"id" json:"id"`
	BaseURL   string    `db:"base_url" json:"base_url"`
	WsToken   string    `db:"ws_token" json:"-"` // encrypted at rest
	IsActive  bool      `db:"is_active" json:"is_active"`
	UpdatedBy *string   `db:"updated_by" json:"updated_by,omitempty"`
	UpdatedAt time.Time `db:"updated_at" json:"updated_at"`
}

// ─── Participants ─────────────────────────────────────────────────────────────

type Participant struct {
	ID            string    `db:"id" json:"id"`
	MoodleUserID  int       `db:"moodle_user_id" json:"moodle_user_id"`
	Username      string    `db:"username" json:"username"`
	Firstname     string    `db:"firstname" json:"firstname"`
	Lastname      string    `db:"lastname" json:"lastname"`
	Email         string    `db:"email" json:"email"`
	IDNumber      *string   `db:"idnumber" json:"idnumber,omitempty"`
	MoodleLoginURL *string  `db:"moodle_login_url" json:"moodle_login_url,omitempty"`
	CreatedBy     *string   `db:"created_by" json:"created_by,omitempty"`
	CreatedAt     time.Time `db:"created_at" json:"created_at"`
}

// ─── Enrollments ──────────────────────────────────────────────────────────────

type EnrollmentStatus string

const (
	StatusPending    EnrollmentStatus = "pending"
	StatusActive     EnrollmentStatus = "active"
	StatusExpired    EnrollmentStatus = "expired"
	StatusSuspended  EnrollmentStatus = "suspended"
	StatusUnenrolled EnrollmentStatus = "unenrolled"
)

type Enrollment struct {
	ID           string           `db:"id" json:"id"`
	ParticipantID string          `db:"participant_id" json:"participant_id"`
	MoodleUserID int              `db:"moodle_user_id" json:"moodle_user_id"`
	CourseID     int              `db:"course_id" json:"course_id"`
	CourseName   string           `db:"course_name" json:"course_name"`
	CategoryID   int              `db:"category_id" json:"category_id"`
	CategoryName string           `db:"category_name" json:"category_name"`
	RoleID       int              `db:"role_id" json:"role_id"`
	StartDate    time.Time        `db:"start_date" json:"start_date"`
	EndDate      *time.Time       `db:"end_date" json:"end_date,omitempty"`
	Timestart    int64            `db:"timestart" json:"timestart"`
	Timeend      int64            `db:"timeend" json:"timeend"`
	Status       EnrollmentStatus `db:"status" json:"status"`
	Suspend      bool             `db:"suspend" json:"suspend"`
	EnrolledBy   *string          `db:"enrolled_by" json:"enrolled_by,omitempty"`
	CreatedAt    time.Time        `db:"created_at" json:"created_at"`
	UpdatedAt    time.Time        `db:"updated_at" json:"updated_at"`
}

// ─── Audit Log ────────────────────────────────────────────────────────────────

type AuditLog struct {
	ID             string          `db:"id" json:"id"`
	ActorID        *string         `db:"actor_id" json:"actor_id,omitempty"`
	Action         string          `db:"action" json:"action"`
	TargetType     *string         `db:"target_type" json:"target_type,omitempty"`
	TargetID       *string         `db:"target_id" json:"target_id,omitempty"`
	Payload        json.RawMessage `db:"payload" json:"payload,omitempty"`
	MoodleResponse json.RawMessage `db:"moodle_response" json:"moodle_response,omitempty"`
	IPAddress      *string         `db:"ip_address" json:"ip_address,omitempty"`
	CreatedAt      time.Time       `db:"created_at" json:"created_at"`
}
