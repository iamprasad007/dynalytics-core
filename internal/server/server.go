package server

import (
	"log"

	"dynalytics-core/internal/handlers"
	"dynalytics-core/internal/middlewares"
	"dynalytics-core/internal/routes"
	"dynalytics-core/internal/services"

	"github.com/gin-gonic/gin"
)

// Server contains all dependencies and serves HTTP requests
type Server struct {
	router      *gin.Engine
	port        string
	rbacService *services.RBACService
}

// NewServer creates a new Server instance
func NewServer(
	port string,
	healthHandler *handlers.HealthHandler,
	meHandler *handlers.MeHandler,
	adminHandler *handlers.AdminHandler,
	jwksCache *middlewares.JWKSCache,
	rbacService *services.RBACService,
	issuer string,
) *Server {
	router := gin.Default()

	// Register all routes
	routes.RegisterRoutes(
		router,
		healthHandler,
		meHandler,
		adminHandler,
		jwksCache,
		rbacService,
		issuer,
	)

	return &Server{
		router:      router,
		port:        port,
		rbacService: rbacService,
	}
}

// Start starts the HTTP server
func (s *Server) Start() error {
	log.Printf("dynalytics-core running on :%s\n", s.port)
	return s.router.Run(":" + s.port)
}

// GetRouter returns the Gin router instance
func (s *Server) GetRouter() *gin.Engine {
	return s.router
}

// GetRBACService returns the RBAC service instance
func (s *Server) GetRBACService() *services.RBACService {
	return s.rbacService
}
