package handler

import (
	"context"
	"net/http"
	"strconv"

	"github.com/fauziagst/moodle-api-cms/internal/middleware"
	"github.com/fauziagst/moodle-api-cms/internal/repository"
	"github.com/fauziagst/moodle-api-cms/internal/service"
	"github.com/gin-gonic/gin"
)

type ParticipantHandler struct {
	svc *service.ParticipantService
}

func NewParticipantHandler(svc *service.ParticipantService) *ParticipantHandler {
	return &ParticipantHandler{svc: svc}
}

// POST /api/participants/register-enroll
func (h *ParticipantHandler) RegisterEnroll(c *gin.Context) {
	var req service.RegisterEnrollRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	actorID := middleware.GetUserID(c)
	actorRole := middleware.GetRole(c)
	resp, err := h.svc.RegisterAndEnroll(context.Background(), req, actorID, actorRole, c.ClientIP())
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, resp)
}

// PUT /api/participants/:moodle_user_id/enrollment
func (h *ParticipantHandler) UpdateEnrollment(c *gin.Context) {
	moodleUserID, err := strconv.Atoi(c.Param("moodle_user_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid moodle_user_id"})
		return
	}

	var req service.UpdateEnrollmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	actorID := middleware.GetUserID(c)
	if err := h.svc.UpdateEnrollment(context.Background(), moodleUserID, req, actorID, c.ClientIP()); err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true, "moodle_user_id": moodleUserID})
}

// DELETE /api/participants/:moodle_user_id/enrollment
func (h *ParticipantHandler) Unenroll(c *gin.Context) {
	moodleUserID, err := strconv.Atoi(c.Param("moodle_user_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid moodle_user_id"})
		return
	}

	var req service.UnenrollRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	actorID := middleware.GetUserID(c)
	if err := h.svc.Unenroll(context.Background(), moodleUserID, req, actorID, c.ClientIP()); err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true, "moodle_user_id": moodleUserID})
}

// GET /api/participants/:moodle_user_id/enrollment
func (h *ParticipantHandler) GetEnrollmentStatus(c *gin.Context) {
	moodleUserID, err := strconv.Atoi(c.Param("moodle_user_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid moodle_user_id"})
		return
	}

	result, err := h.svc.GetEnrollmentStatus(context.Background(), moodleUserID)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}

// GET /api/participants
func (h *ParticipantHandler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}

	filter := repository.ParticipantFilter{
		Search: c.Query("search"),
		Status: c.Query("status"),
	}

	participants, total, err := h.svc.ListParticipants(context.Background(), filter, page, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list participants"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  participants,
		"total": total,
		"page":  page,
		"limit": limit,
	})
}

// GET /api/categories
func (h *ParticipantHandler) GetCategories(c *gin.Context) {
	cats, err := h.svc.GetCategories(context.Background())
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, cats)
}
