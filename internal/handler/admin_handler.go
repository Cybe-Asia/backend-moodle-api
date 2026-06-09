package handler

import (
	"context"
	"errors"
	"net/http"
	"strconv"

	"github.com/fauziagst/moodle-api-cms/internal/middleware"
	"github.com/fauziagst/moodle-api-cms/internal/repository"
	"github.com/fauziagst/moodle-api-cms/internal/service"
	"github.com/gin-gonic/gin"
)

type AdminHandler struct {
	svc         *service.AdminService
	categoryRepo *repository.AdminCategoryRepo
}

func NewAdminHandler(svc *service.AdminService, categoryRepo *repository.AdminCategoryRepo) *AdminHandler {
	return &AdminHandler{svc: svc, categoryRepo: categoryRepo}
}

// POST /api/super-admin/admins
func (h *AdminHandler) Create(c *gin.Context) {
	var req struct {
		Username string `json:"username" binding:"required,min=3"`
		Email    string `json:"email" binding:"required,email"`
		Password string `json:"password" binding:"required,min=8"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	actorID := middleware.GetUserID(c)
	dto, err := h.svc.CreateAdmin(context.Background(), req.Username, req.Email, req.Password, actorID, c.ClientIP())
	if err != nil {
		switch {
		case errors.Is(err, service.ErrUsernameExists):
			c.JSON(http.StatusConflict, gin.H{"error": "username already taken"})
		case errors.Is(err, service.ErrEmailExists):
			c.JSON(http.StatusConflict, gin.H{"error": "email already registered"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create admin"})
		}
		return
	}

	c.JSON(http.StatusCreated, dto)
}

// GET /api/super-admin/admins
func (h *AdminHandler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}

	dtos, total, err := h.svc.ListAdmins(context.Background(), page, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list admins"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  dtos,
		"total": total,
		"page":  page,
		"limit": limit,
	})
}

// PATCH /api/super-admin/admins/:id/status
func (h *AdminHandler) SetStatus(c *gin.Context) {
	id := c.Param("id")
	var req struct {
		IsActive bool `json:"is_active"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	actorID := middleware.GetUserID(c)
	if err := h.svc.ToggleActive(context.Background(), id, actorID, req.IsActive, c.ClientIP()); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update status"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true, "id": id, "is_active": req.IsActive})
}

// PATCH /api/super-admin/admins/:id/reset-password
func (h *AdminHandler) ResetPassword(c *gin.Context) {
	id := c.Param("id")
	var req struct {
		NewPassword string `json:"new_password" binding:"required,min=8"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	actorID := middleware.GetUserID(c)
	if err := h.svc.ResetPassword(context.Background(), id, req.NewPassword, actorID, c.ClientIP()); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to reset password"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true})
}

// GET /api/super-admin/admins/:id/categories
// Returns the Moodle categories assigned to an admin.
func (h *AdminHandler) GetCategories(c *gin.Context) {
	adminID := c.Param("id")
	cats, err := h.categoryRepo.GetByAdminID(context.Background(), adminID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get categories"})
		return
	}
	if cats == nil {
		cats = []repository.AdminCategory{}
	}
	c.JSON(http.StatusOK, gin.H{"data": cats})
}

// PUT /api/super-admin/admins/:id/categories
// Replaces ALL category assignments for an admin.
// Body: { "categories": [{ "category_id": 2, "category_name": "Training" }] }
func (h *AdminHandler) SetCategories(c *gin.Context) {
	adminID := c.Param("id")

	var req struct {
		Categories []struct {
			CategoryID   int    `json:"category_id" binding:"required"`
			CategoryName string `json:"category_name"`
		} `json:"categories" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	actorID := middleware.GetUserID(c)

	cats := make([]repository.AdminCategory, len(req.Categories))
	for i, rc := range req.Categories {
		cats[i] = repository.AdminCategory{
			CategoryID:   rc.CategoryID,
			CategoryName: rc.CategoryName,
		}
	}

	if err := h.categoryRepo.ReplaceAll(context.Background(), adminID, actorID, cats); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save categories"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true, "admin_id": adminID, "categories_assigned": len(cats)})
}

// GET /api/my-categories
// Returns the Moodle categories assigned to the currently-logged-in admin.
func (h *AdminHandler) MyCategories(c *gin.Context) {
	userID := middleware.GetUserID(c)
	cats, err := h.categoryRepo.GetByAdminID(context.Background(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get categories"})
		return
	}
	if cats == nil {
		cats = []repository.AdminCategory{}
	}
	c.JSON(http.StatusOK, cats)
}
