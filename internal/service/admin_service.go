package service

import (
	"context"
	"errors"
	"time"

	"github.com/fauziagst/moodle-api-cms/internal/models"
	"github.com/fauziagst/moodle-api-cms/internal/repository"
	"github.com/fauziagst/moodle-api-cms/internal/utils"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrUsernameExists = errors.New("username already taken")
	ErrEmailExists    = errors.New("email already registered")
)

// AdminDTO is the safe outbound representation (no password hash).
type AdminDTO struct {
	ID          string     `json:"id"`
	Username    string     `json:"username"`
	Email       string     `json:"email"`
	Role        string     `json:"role"`
	IsActive    bool       `json:"is_active"`
	CreatedAt   time.Time  `json:"created_at"`
	LastLoginAt *time.Time `json:"last_login_at,omitempty"`
}

func toAdminDTO(u *models.CmsUser) AdminDTO {
	return AdminDTO{
		ID:          u.ID,
		Username:    u.Username,
		Email:       u.Email,
		Role:        string(u.Role),
		IsActive:    u.IsActive,
		CreatedAt:   u.CreatedAt,
		LastLoginAt: u.LastLoginAt,
	}
}

type AdminService struct {
	repo *repository.AdminRepo
	db   *pgxpool.Pool
}

func NewAdminService(repo *repository.AdminRepo, db *pgxpool.Pool) *AdminService {
	return &AdminService{repo: repo, db: db}
}

// CreateAdmin creates a new admin account.
func (s *AdminService) CreateAdmin(ctx context.Context, username, email, password, actorID, ip string) (*AdminDTO, error) {
	// Uniqueness checks
	if _, err := s.repo.GetByUsername(ctx, username); err == nil {
		return nil, ErrUsernameExists
	} else if err != pgx.ErrNoRows {
		return nil, err
	}

	if _, err := s.repo.GetByEmail(ctx, email); err == nil {
		return nil, ErrEmailExists
	} else if err != pgx.ErrNoRows {
		return nil, err
	}

	hash, err := utils.HashPassword(password)
	if err != nil {
		return nil, err
	}

	user, err := s.repo.Create(ctx, username, email, hash, actorID)
	if err != nil {
		return nil, err
	}

	_ = utils.WriteLog(ctx, s.db, actorID, "create_admin", "cms_user", user.ID, map[string]string{
		"username": username, "email": email,
	}, nil, ip)

	dto := toAdminDTO(user)
	return &dto, nil
}

// ListAdmins returns a paginated list of admin DTOs.
func (s *AdminService) ListAdmins(ctx context.Context, page, limit int) ([]AdminDTO, int, error) {
	users, total, err := s.repo.List(ctx, page, limit)
	if err != nil {
		return nil, 0, err
	}
	dtos := make([]AdminDTO, len(users))
	for i, u := range users {
		dtos[i] = toAdminDTO(u)
	}
	return dtos, total, nil
}

// ToggleActive activates or deactivates an admin account.
func (s *AdminService) ToggleActive(ctx context.Context, adminID, actorID string, active bool, ip string) error {
	if err := s.repo.SetActive(ctx, adminID, active); err != nil {
		return err
	}

	action := "activate_admin"
	if !active {
		action = "deactivate_admin"
	}
	_ = utils.WriteLog(ctx, s.db, actorID, action, "cms_user", adminID, map[string]bool{"is_active": active}, nil, ip)
	return nil
}

// ResetPassword sets a new password for an admin.
func (s *AdminService) ResetPassword(ctx context.Context, adminID, newPassword, actorID, ip string) error {
	hash, err := utils.HashPassword(newPassword)
	if err != nil {
		return err
	}
	if err := s.repo.UpdatePassword(ctx, adminID, hash); err != nil {
		return err
	}
	_ = utils.WriteLog(ctx, s.db, actorID, "reset_password", "cms_user", adminID, nil, nil, ip)
	return nil
}
