package repositories

import (
	"dynalytics-core/internal/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// UserRepository handles database operations for User model
type UserRepository struct {
	db *gorm.DB
}

// NewUserRepository creates a new UserRepository
func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

// GetByID retrieves a user by ID
func (r *UserRepository) GetByID(id uuid.UUID) (*models.User, error) {
	var user models.User
	if err := r.db.First(&user, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

// GetByKeycloakID retrieves a user by Keycloak ID
func (r *UserRepository) GetByKeycloakID(keycloakID string) (*models.User, error) {
	var user models.User
	if err := r.db.First(&user, "keycloak_user_id = ?", keycloakID).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

// CreateOrUpdate creates a new user or updates an existing one
func (r *UserRepository) CreateOrUpdate(keycloakID, email, username string) (*models.User, error) {
	user := &models.User{
		KeycloakUserID: keycloakID,
		Email:          email,
		Username:       username,
	}

	// Use FirstOrCreate to handle upsert
	if err := r.db.Where(models.User{KeycloakUserID: keycloakID}).
		Assign(&models.User{Email: email, Username: username}).
		FirstOrCreate(user).Error; err != nil {
		return nil, err
	}

	return user, nil
}

// GetAll retrieves all users
func (r *UserRepository) GetAll() ([]models.User, error) {
	var users []models.User
	if err := r.db.Find(&users).Error; err != nil {
		return nil, err
	}
	return users, nil
}
