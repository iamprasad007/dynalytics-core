package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// MeHandler handles requests for current user information
type MeHandler struct{}

// NewMeHandler creates a new MeHandler
func NewMeHandler() *MeHandler {
	return &MeHandler{}
}

type MeResponse struct {
	Success bool   `json:"success"`
	Data    MeData `json:"data"`
}

type MeData struct {
	KeycloakSub string `json:"keycloak_sub"`
	Email       string `json:"email"`
	Username    string `json:"username"`
	InternalID  string `json:"internal_id"`
}

// Me returns information about the current authenticated user
func (h *MeHandler) Me(c *gin.Context) {
	c.JSON(http.StatusOK, MeResponse{
		Success: true,
		Data: MeData{
			KeycloakSub: c.GetString("kc_sub"),
			Email:       c.GetString("kc_email"),
			Username:    c.GetString("kc_username"),
			InternalID:  c.GetString("internal_user_id"),
		},
	})
}
