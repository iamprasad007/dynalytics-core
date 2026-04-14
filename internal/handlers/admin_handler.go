package handlers

import (
	"net/http"

	"dynalytics-core/internal/services"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// AdminHandler handles admin operations like role and permission management
type AdminHandler struct {
	rbacService *services.RBACService
}

// NewAdminHandler creates a new AdminHandler
func NewAdminHandler(rbacService *services.RBACService) *AdminHandler {
	return &AdminHandler{rbacService: rbacService}
}

// Request/Response types

type AssignRoleRequest struct {
	UserID string `json:"user_id" binding:"required,uuid"`
	Role   string `json:"role" binding:"required"`
}

type AddPermissionRequest struct {
	Role       string `json:"role" binding:"required"`
	Permission string `json:"permission" binding:"required"`
}

type GenericResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

// AssignRole assigns a role to a user
func (h *AdminHandler) AssignRole(c *gin.Context) {
	var req AssignRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, GenericResponse{
			Success: false,
			Error:   "invalid request: " + err.Error(),
		})
		return
	}

	userID, err := uuid.Parse(req.UserID)
	if err != nil {
		c.JSON(http.StatusBadRequest, GenericResponse{
			Success: false,
			Error:   "invalid user_id format",
		})
		return
	}

	if err := h.rbacService.AssignRoleToUser(userID, req.Role); err != nil {
		c.JSON(http.StatusBadRequest, GenericResponse{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, GenericResponse{
		Success: true,
		Data:    "role assigned",
	})
}

// AddPermission adds a permission to a role
func (h *AdminHandler) AddPermission(c *gin.Context) {
	var req AddPermissionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, GenericResponse{
			Success: false,
			Error:   "invalid request: " + err.Error(),
		})
		return
	}

	if err := h.rbacService.AddPermissionToRole(req.Role, req.Permission); err != nil {
		c.JSON(http.StatusBadRequest, GenericResponse{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, GenericResponse{
		Success: true,
		Data:    "permission added",
	})
}
