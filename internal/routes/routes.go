package routes

import (
	"dynalytics-core/internal/handlers"
	"dynalytics-core/internal/middlewares"
	"dynalytics-core/internal/services"

	"github.com/gin-gonic/gin"
)

// RegisterRoutes registers all routes for the application
func RegisterRoutes(
	router *gin.Engine,
	healthHandler *handlers.HealthHandler,
	meHandler *handlers.MeHandler,
	adminHandler *handlers.AdminHandler,
	jwksCache *middlewares.JWKSCache,
	rbacService *services.RBACService,
	issuer string,
) {
	// Public routes
	router.GET("/health", healthHandler.Health)

	// API routes - grouped under /api
	api := router.Group("/api")
	api.Use(middlewares.KeycloakJWTAuth(jwksCache, issuer))
	api.Use(middlewares.EnsureInternalUser(rbacService))
	{
		// User routes
		api.GET("/me", meHandler.Me)

		// Admin routes
		admin := api.Group("/admin")
		admin.Use(middlewares.RequirePermission(rbacService, "admin.manage_rbac"))
		{
			admin.POST("/assign-role", adminHandler.AssignRole)
			admin.POST("/add-permission", adminHandler.AddPermission)
		}
	}
}
