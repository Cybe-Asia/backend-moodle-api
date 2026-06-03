package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/fauziagst/moodle-api-cms/internal/middleware"
	"github.com/fauziagst/moodle-api-cms/internal/moodle"
	"github.com/fauziagst/moodle-api-cms/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
)

type MoodleConfigHandler struct {
	svc *service.MoodleConfigService
}

func NewMoodleConfigHandler(svc *service.MoodleConfigService) *MoodleConfigHandler {
	return &MoodleConfigHandler{svc: svc}
}

// GET /api/super-admin/moodle-config
func (h *MoodleConfigHandler) GetConfig(c *gin.Context) {
	dto, err := h.svc.GetConfig(context.Background())
	if err != nil {
		if err == pgx.ErrNoRows {
			c.JSON(http.StatusOK, gin.H{"configured": false})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load config"})
		return
	}
	c.JSON(http.StatusOK, dto)
}

// PUT /api/super-admin/moodle-config
func (h *MoodleConfigHandler) UpdateConfig(c *gin.Context) {
	var req struct {
		BaseURL  string `json:"base_url" binding:"required,url"`
		WsToken  string `json:"ws_token" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Validate token by calling Moodle
	client := moodle.NewClient(req.BaseURL, req.WsToken)
	body, err := client.Post("core_course_get_categories", map[string]string{})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("moodle connection test failed: %s", err.Error())})
		return
	}

	var categories []interface{}
	if jsonErr := json.Unmarshal(body, &categories); jsonErr != nil {
		var moodleErr struct {
			Exception string `json:"exception"`
			Message   string `json:"message"`
			ErrorCode string `json:"errorcode"`
		}
		if err := json.Unmarshal(body, &moodleErr); err == nil && moodleErr.Exception != "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("Moodle error: %s (%s)", moodleErr.Message, moodleErr.ErrorCode)})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": "moodle returned unexpected response"})
		return
	}

	actorID := middleware.GetUserID(c)
	if err := h.svc.UpdateConfig(context.Background(), req.BaseURL, req.WsToken, actorID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save config"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success":          true,
		"base_url":         req.BaseURL,
		"ws_token_masked":  maskToken(req.WsToken),
		"categories_found": len(categories),
	})
}

// POST /api/super-admin/moodle-config/test
func (h *MoodleConfigHandler) TestConfig(c *gin.Context) {
	token, baseURL, err := h.svc.GetDecryptedToken(context.Background())
	if err != nil {
		if err == pgx.ErrNoRows {
			c.JSON(http.StatusBadRequest, gin.H{"error": "no Moodle config found — please configure first"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load config"})
		return
	}

	client := moodle.NewClient(baseURL, token)
	body, err := client.Post("core_course_get_categories", map[string]string{})
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{
			"success": false,
			"error":   err.Error(),
		})
		return
	}

	var categories []interface{}
	if jsonErr := json.Unmarshal(body, &categories); jsonErr != nil {
		var moodleErr struct {
			Exception string `json:"exception"`
			Message   string `json:"message"`
			ErrorCode string `json:"errorcode"`
		}
		if err := json.Unmarshal(body, &moodleErr); err == nil && moodleErr.Exception != "" {
			c.JSON(http.StatusBadGateway, gin.H{"success": false, "error": fmt.Sprintf("Moodle error: %s (%s)", moodleErr.Message, moodleErr.ErrorCode)})
			return
		}
		c.JSON(http.StatusBadGateway, gin.H{"success": false, "error": "unexpected response from Moodle"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success":          true,
		"moodle_base_url":  baseURL,
		"categories_found": len(categories),
	})
}

func maskToken(t string) string {
	if len(t) < 6 {
		return "***"
	}
	return t[:3] + "..." + t[len(t)-3:]
}
