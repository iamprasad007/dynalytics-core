package middlewares

import (
	"net/http"

	"dynalytics-core/internal/services"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// EnsureInternalUser maps a Keycloak user to an internal user
func EnsureInternalUser(rbacService *services.RBACService) gin.HandlerFunc {
	return func(c *gin.Context) {
		kcSub := c.GetString("kc_sub")
		email := c.GetString("kc_email")
		username := c.GetString("kc_username")

		id, err := rbacService.EnsureUser(kcSub, email, username)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": "failed to map user"})
			c.Abort()
			return
		}

		// Store UUID as string in context for consistent retrieval
		c.Set("internal_user_id", id.String())
		c.Next()
	}
}

// RequirePermission checks if a user has a specific permission
func RequirePermission(rbacService *services.RBACService, perm string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userIDStr := c.GetString("internal_user_id")
		if userIDStr == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"success": false, "error": "user not mapped"})
			c.Abort()
			return
		}

		userID, err := uuid.Parse(userIDStr)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"success": false, "error": "invalid user id"})
			c.Abort()
			return
		}

		ok, err := rbacService.UserHasPermission(userID, perm)
		if err != nil || !ok {
			c.JSON(http.StatusForbidden, gin.H{"success": false, "error": "forbidden"})
			c.Abort()
			return
		}

		c.Next()
	}
}
