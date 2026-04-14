package repositories

import (
	"dynalytics-core/internal/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// UserRoleRepository handles database operations for UserRole (user-role assignment)
type UserRoleRepository struct {
	db *gorm.DB
}

// NewUserRoleRepository creates a new UserRoleRepository
func NewUserRoleRepository(db *gorm.DB) *UserRoleRepository {
	return &UserRoleRepository{db: db}
}

// Assign assigns a role to a user
func (r *UserRoleRepository) Assign(userID, roleID uuid.UUID) error {
	return r.db.FirstOrCreate(&models.UserRole{
		UserID: userID,
		RoleID: roleID,
	}).Error
}

// Unassign removes a role from a user
func (r *UserRoleRepository) Unassign(userID, roleID uuid.UUID) error {
	return r.db.Delete(&models.UserRole{}, "user_id = ? AND role_id = ?", userID, roleID).Error
}

// GetUserRoles retrieves all roles assigned to a user
func (r *UserRoleRepository) GetUserRoles(userID uuid.UUID) ([]models.Role, error) {
	var roles []models.Role
	if err := r.db.Joins("INNER JOIN user_roles ON roles.id = user_roles.role_id").
		Where("user_roles.user_id = ?", userID).
		Find(&roles).Error; err != nil {
		return nil, err
	}
	return roles, nil
}

// GetRoleUsers retrieves all users assigned to a role
func (r *UserRoleRepository) GetRoleUsers(roleID uuid.UUID) ([]models.User, error) {
	var users []models.User
	if err := r.db.Joins("INNER JOIN user_roles ON users.id = user_roles.user_id").
		Where("user_roles.role_id = ?", roleID).
		Find(&users).Error; err != nil {
		return nil, err
	}
	return users, nil
}
