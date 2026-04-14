package models

import (
	"github.com/google/uuid"
)

// Permission represents a permission that can be assigned to roles
type Permission struct {
	ID              uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	Name            string    `gorm:"uniqueIndex;not null" json:"name"`
	RolePermissions []RolePermission `gorm:"foreignKey:PermissionID;constraint:OnDelete:CASCADE" json:"-"`
}

// TableName specifies the table name for GORM
func (Permission) TableName() string {
	return "permissions"
}
