package database

import (
	"fmt"
	"log"

	"dynalytics-core/internal/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// Connect initializes a GORM database connection to PostgreSQL
func Connect(host, port, user, password, dbname string) (*gorm.DB, error) {
	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		host, port, user, password, dbname)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	return db, nil
}

// Migrate runs GORM AutoMigrate for all models and creates required extensions
func Migrate(db *gorm.DB) error {
	// Enable pgcrypto extension for UUID generation
	if err := db.Exec("CREATE EXTENSION IF NOT EXISTS pgcrypto;").Error; err != nil {
		return fmt.Errorf("failed to create pgcrypto extension: %w", err)
	}

	if err := db.AutoMigrate(
		&models.User{},
		&models.Role{},
		&models.Permission{},
		&models.UserRole{},
		&models.RolePermission{},
	); err != nil {
		return fmt.Errorf("migration failed: %w", err)
	}

	log.Println("database migrations completed successfully")
	return nil
}
