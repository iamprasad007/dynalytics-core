package repositories

import (
	"dynalytics-core/internal/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// RolePermissionRepository handles database operations for RolePermission (role-permission assignment)
type RolePermissionRepository struct {
	db *gorm.DB
}

// NewRolePermissionRepository creates a new RolePermissionRepository
func NewRolePermissionRepository(db *gorm.DB) *RolePermissionRepository {
	return &RolePermissionRepository{db: db}
}

// Assign assigns a permission to a role
func (r *RolePermissionRepository) Assign(roleID, permissionID uuid.UUID) error {
	return r.db.FirstOrCreate(&models.RolePermission{
		RoleID:       roleID,
		PermissionID: permissionID,
	}).Error
}

// Unassign removes a permission from a role
func (r *RolePermissionRepository) Unassign(roleID, permissionID uuid.UUID) error {
	return r.db.Delete(&models.RolePermission{}, "role_id = ? AND permission_id = ?", roleID, permissionID).Error
}

// GetRolePermissions retrieves all permissions assigned to a role
func (r *RolePermissionRepository) GetRolePermissions(roleID uuid.UUID) ([]models.Permission, error) {
	var perms []models.Permission
	if err := r.db.Joins("INNER JOIN role_permissions ON permissions.id = role_permissions.permission_id").
		Where("role_permissions.role_id = ?", roleID).
		Find(&perms).Error; err != nil {
		return nil, err
	}
	return perms, nil
}

// GetPermissionRoles retrieves all roles with a specific permission
func (r *RolePermissionRepository) GetPermissionRoles(permissionID uuid.UUID) ([]models.Role, error) {
	var roles []models.Role
	if err := r.db.Joins("INNER JOIN role_permissions ON roles.id = role_permissions.role_id").
		Where("role_permissions.permission_id = ?", permissionID).
		Find(&roles).Error; err != nil {
		return nil, err
	}
	return roles, nil
}
