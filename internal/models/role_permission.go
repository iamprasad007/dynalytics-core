package models

import (
	"github.com/google/uuid"
)

// RolePermission represents the many-to-many relationship between Role and Permission
type RolePermission struct {
	RoleID       uuid.UUID `gorm:"type:uuid;primaryKey;constraint:OnDelete:CASCADE" json:"role_id"`
	PermissionID uuid.UUID `gorm:"type:uuid;primaryKey;constraint:OnDelete:CASCADE" json:"permission_id"`
	Role         *Role     `gorm:"foreignKey:RoleID"`
	Permission   *Permission `gorm:"foreignKey:PermissionID"`
}

// TableName specifies the table name for GORM
func (RolePermission) TableName() string {
	return "role_permissions"
}
