package repositories

import (
	"dynalytics-core/internal/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// PermissionRepository handles database operations for Permission model
type PermissionRepository struct {
	db *gorm.DB
}

// NewPermissionRepository creates a new PermissionRepository
func NewPermissionRepository(db *gorm.DB) *PermissionRepository {
	return &PermissionRepository{db: db}
}

// GetByID retrieves a permission by ID
func (r *PermissionRepository) GetByID(id uuid.UUID) (*models.Permission, error) {
	var perm models.Permission
	if err := r.db.First(&perm, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &perm, nil
}

// GetByName retrieves a permission by name
func (r *PermissionRepository) GetByName(name string) (*models.Permission, error) {
	var perm models.Permission
	if err := r.db.First(&perm, "name = ?", name).Error; err != nil {
		return nil, err
	}
	return &perm, nil
}

// CreateOrUpdate creates a new permission or updates an existing one
func (r *PermissionRepository) CreateOrUpdate(name string) (*models.Permission, error) {
	perm := &models.Permission{Name: name}

	if err := r.db.Where(models.Permission{Name: name}).
		FirstOrCreate(perm).Error; err != nil {
		return nil, err
	}

	return perm, nil
}

// GetAll retrieves all permissions
func (r *PermissionRepository) GetAll() ([]models.Permission, error) {
	var perms []models.Permission
	if err := r.db.Find(&perms).Error; err != nil {
		return nil, err
	}
	return perms, nil
}
