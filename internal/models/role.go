package models

import (
	"github.com/google/uuid"
)

// Role represents a user role
type Role struct {
	ID              uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	Name            string    `gorm:"uniqueIndex;not null" json:"name"`
	RolePermissions []RolePermission `gorm:"foreignKey:RoleID;constraint:OnDelete:CASCADE" json:"-"`
}

// TableName specifies the table name for GORM
func (Role) TableName() string {
	return "roles"
}
