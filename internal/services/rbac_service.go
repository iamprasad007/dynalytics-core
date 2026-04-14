package services

import (
	"errors"

	"dynalytics-core/internal/repositories"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// RBACService handles role-based access control business logic
type RBACService struct {
	userRepo           *repositories.UserRepository
	roleRepo           *repositories.RoleRepository
	permRepo           *repositories.PermissionRepository
	userRoleRepo       *repositories.UserRoleRepository
	rolePermRepo       *repositories.RolePermissionRepository
}

// NewRBACService creates a new RBACService
func NewRBACService(
	userRepo *repositories.UserRepository,
	roleRepo *repositories.RoleRepository,
	permRepo *repositories.PermissionRepository,
	userRoleRepo *repositories.UserRoleRepository,
	rolePermRepo *repositories.RolePermissionRepository,
) *RBACService {
	return &RBACService{
		userRepo:     userRepo,
		roleRepo:     roleRepo,
		permRepo:     permRepo,
		userRoleRepo: userRoleRepo,
		rolePermRepo: rolePermRepo,
	}
}

// EnsureUser creates or updates an internal user based on Keycloak data
func (s *RBACService) EnsureUser(keycloakID, email, username string) (uuid.UUID, error) {
	user, err := s.userRepo.CreateOrUpdate(keycloakID, email, username)
	if err != nil {
		return uuid.Nil, err
	}
	return user.ID, nil
}

// AssignRoleToUser assigns a role to a user
func (s *RBACService) AssignRoleToUser(userID uuid.UUID, roleName string) error {
	// Ensure user exists
	_, err := s.userRepo.GetByID(userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("user not found")
		}
		return err
	}

	// Get or create role
	role, err := s.roleRepo.CreateOrUpdate(roleName)
	if err != nil {
		return err
	}

	// Assign role to user
	return s.userRoleRepo.Assign(userID, role.ID)
}

// AddPermissionToRole adds a permission to a role
func (s *RBACService) AddPermissionToRole(roleName, permissionName string) error {
	// Get role
	role, err := s.roleRepo.GetByName(roleName)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("role not found")
		}
		return err
	}

	// Get or create permission
	perm, err := s.permRepo.CreateOrUpdate(permissionName)
	if err != nil {
		return err
	}

	// Assign permission to role
	return s.rolePermRepo.Assign(role.ID, perm.ID)
}

// UserHasPermission checks if a user has a specific permission
func (s *RBACService) UserHasPermission(userID uuid.UUID, permissionName string) (bool, error) {
	// Get user roles
	roles, err := s.userRoleRepo.GetUserRoles(userID)
	if err != nil {
		return false, err
	}

	// Check if any role has the permission
	for _, role := range roles {
		perms, err := s.rolePermRepo.GetRolePermissions(role.ID)
		if err != nil {
			return false, err
		}

		for _, perm := range perms {
			if perm.Name == permissionName {
				return true, nil
			}
		}
	}

	return false, nil
}

// GetUserRoles returns all roles assigned to a user
func (s *RBACService) GetUserRoles(userID uuid.UUID) ([]string, error) {
	roles, err := s.userRoleRepo.GetUserRoles(userID)
	if err != nil {
		return nil, err
	}

	roleNames := make([]string, len(roles))
	for i, role := range roles {
		roleNames[i] = role.Name
	}
	return roleNames, nil
}

// GetUserPermissions returns all permissions granted to a user through their roles
func (s *RBACService) GetUserPermissions(userID uuid.UUID) ([]string, error) {
	roles, err := s.userRoleRepo.GetUserRoles(userID)
	if err != nil {
		return nil, err
	}

	permissionMap := make(map[string]bool)

	for _, role := range roles {
		perms, err := s.rolePermRepo.GetRolePermissions(role.ID)
		if err != nil {
			return nil, err
		}

		for _, perm := range perms {
			permissionMap[perm.Name] = true
		}
	}

	permissions := make([]string, 0, len(permissionMap))
	for perm := range permissionMap {
		permissions = append(permissions, perm)
	}

	return permissions, nil
}
