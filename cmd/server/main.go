package main

import (
	"fmt"
	"log"

	"dynalytics-core/internal/config"
	"dynalytics-core/internal/database"
	"dynalytics-core/internal/handlers"
	"dynalytics-core/internal/middlewares"
	"dynalytics-core/internal/repositories"
	"dynalytics-core/internal/server"
	"dynalytics-core/internal/services"
)

func main() {
	// Load configuration
	cfg := config.Load()

	// Initialize database connection
	db, err := database.Connect(cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPassword, cfg.DBName)
	if err != nil {
		log.Fatalf("database connection failed: %v", err)
	}

	// Run migrations
	if err := database.Migrate(db); err != nil {
		log.Fatalf("migration failed: %v", err)
	}

	// Initialize repositories
	userRepo := repositories.NewUserRepository(db)
	roleRepo := repositories.NewRoleRepository(db)
	permRepo := repositories.NewPermissionRepository(db)
	userRoleRepo := repositories.NewUserRoleRepository(db)
	rolePermRepo := repositories.NewRolePermissionRepository(db)

	// Initialize services
	rbacService := services.NewRBACService(userRepo, roleRepo, permRepo, userRoleRepo, rolePermRepo)

	// Initialize handlers
	healthHandler := handlers.NewHealthHandler()
	meHandler := handlers.NewMeHandler()
	adminHandler := handlers.NewAdminHandler(rbacService)

	// Initialize Keycloak configuration
	jwksURL := fmt.Sprintf("%s/realms/%s/protocol/openid-connect/certs", cfg.KeycloakURL, cfg.KeycloakRealm)
	issuer := fmt.Sprintf("%s/realms/%s", cfg.KeycloakURL, cfg.KeycloakRealm)
	jwksCache := middlewares.NewJWKSCache(jwksURL)

	// Initialize and start server
	srv := server.NewServer(
		"8080",
		healthHandler,
		meHandler,
		adminHandler,
		jwksCache,
		rbacService,
		issuer,
	)

	if err := srv.Start(); err != nil {
		log.Fatalf("server failed to start: %v", err)
	}
}
