package models

import (
	"github.com/google/uuid"
)

// UserRole represents the many-to-many relationship between User and Role
type UserRole struct {
	UserID uuid.UUID `gorm:"type:uuid;primaryKey;constraint:OnDelete:CASCADE" json:"user_id"`
	RoleID uuid.UUID `gorm:"type:uuid;primaryKey;constraint:OnDelete:CASCADE" json:"role_id"`
	User   *User     `gorm:"foreignKey:UserID"`
	Role   *Role     `gorm:"foreignKey:RoleID"`
}

// TableName specifies the table name for GORM
func (UserRole) TableName() string {
	return "user_roles"
}
