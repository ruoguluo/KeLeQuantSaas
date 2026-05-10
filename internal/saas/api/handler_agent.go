package api

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/KeLeQuantSaas/KeLeQuantSaas/internal/saas/ws"
)

// AgentHandler handles agent status endpoints.
type AgentHandler struct {
	hub *ws.Hub
}

// NewAgentHandler creates a new AgentHandler.
func NewAgentHandler(hub *ws.Hub) *AgentHandler {
	return &AgentHandler{hub: hub}
}

// Status handles GET /api/v1/agents/status.
func (h *AgentHandler) Status(c *gin.Context) {
	userID := GetUserID(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"connected":      h.hub.IsConnected(userID),
		"api_configured": true,
	})
}
