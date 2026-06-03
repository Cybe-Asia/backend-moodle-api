package service

import (
	"context"

	"github.com/fauziagst/moodle-api-cms/internal/models"
	"github.com/fauziagst/moodle-api-cms/internal/repository"
	"github.com/fauziagst/moodle-api-cms/internal/utils"
)

// MoodleConfigDTO is what the API returns (token masked, never plaintext).
type MoodleConfigDTO struct {
	BaseURL      string `json:"base_url"`
	WsTokenMasked string `json:"ws_token_masked"`
	IsActive     bool   `json:"is_active"`
	UpdatedBy    *string `json:"updated_by,omitempty"`
	UpdatedAt    string  `json:"updated_at"`
}

type MoodleConfigService struct {
	repo          *repository.MoodleConfigRepo
	encryptionKey string
}

func NewMoodleConfigService(repo *repository.MoodleConfigRepo, encryptionKey string) *MoodleConfigService {
	return &MoodleConfigService{repo: repo, encryptionKey: encryptionKey}
}

// GetConfig returns the active Moodle config with a masked token (safe for frontend).
func (s *MoodleConfigService) GetConfig(ctx context.Context) (*MoodleConfigDTO, error) {
	cfg, err := s.repo.GetActive(ctx)
	if err != nil {
		return nil, err
	}

	plain, err := utils.Decrypt(cfg.WsToken, s.encryptionKey)
	if err != nil {
		return nil, err
	}

	return &MoodleConfigDTO{
		BaseURL:       cfg.BaseURL,
		WsTokenMasked: utils.MaskToken(plain),
		IsActive:      cfg.IsActive,
		UpdatedBy:     cfg.UpdatedBy,
		UpdatedAt:     cfg.UpdatedAt.Format("2006-01-02T15:04:05Z"),
	}, nil
}

// UpdateConfig encrypts the token and persists the new config.
func (s *MoodleConfigService) UpdateConfig(ctx context.Context, baseURL, plainToken, actorID string) error {
	encrypted, err := utils.Encrypt(plainToken, s.encryptionKey)
	if err != nil {
		return err
	}
	return s.repo.Upsert(ctx, baseURL, encrypted, actorID)
}

// GetDecryptedToken returns the decrypted token and base URL for internal Moodle API calls.
// This is NEVER called from a request handler directly — only from service layer.
func (s *MoodleConfigService) GetDecryptedToken(ctx context.Context) (token, baseURL string, err error) {
	cfg, err := s.repo.GetActive(ctx)
	if err != nil {
		return "", "", err
	}
	plain, err := utils.Decrypt(cfg.WsToken, s.encryptionKey)
	if err != nil {
		return "", "", err
	}
	return plain, cfg.BaseURL, nil
}

// GetRawConfig returns the raw DB model (internal use only).
func (s *MoodleConfigService) GetRawConfig(ctx context.Context) (*models.MoodleConfig, error) {
	return s.repo.GetActive(ctx)
}
