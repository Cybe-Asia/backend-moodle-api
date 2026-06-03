package middleware

import (
	"net/http"

	"github.com/fauziagst/moodle-api-cms/internal/models"
	"github.com/gin-gonic/gin"
)

// RequireRole returns a middleware that aborts with 403 if the caller's role doesn't match.
func RequireRole(allowedRoles ...models.UserRole) gin.HandlerFunc {
	return func(c *gin.Context) {
		role := c.GetString(ContextKeyRole)
		for _, r := range allowedRoles {
			if string(r) == role {
				c.Next()
				return
			}
		}
		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "forbidden: insufficient permissions"})
	}
}

// RequireSuperAdmin is a convenience wrapper for RequireRole("super_admin").
func RequireSuperAdmin() gin.HandlerFunc {
	return RequireRole(models.RoleSuperAdmin)
}
