package models

import (
	"time"

	"github.com/google/uuid"
)

// User represents an internal user mapped from Keycloak
type User struct {
	ID              uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	KeycloakUserID  string    `gorm:"uniqueIndex;not null" json:"keycloak_user_id"`
	Email           string    `json:"email"`
	Username        string    `json:"username"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
	UserRoles       []UserRole `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE" json:"-"`
}

// TableName specifies the table name for GORM
func (User) TableName() string {
	return "users"
}
