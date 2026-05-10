package api

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/KeLeQuantSaas/KeLeQuantSaas/internal/saas/instance"
	"github.com/KeLeQuantSaas/KeLeQuantSaas/internal/saas/store"
)

// InstanceHandler handles strategy instance endpoints.
type InstanceHandler struct {
	manager *instance.Manager
	db      *gorm.DB
}

// NewInstanceHandler creates a new InstanceHandler.
func NewInstanceHandler(manager *instance.Manager, db *gorm.DB) *InstanceHandler {
	return &InstanceHandler{manager: manager, db: db}
}

// parseInstanceID extracts and validates instance ID from URL param,
// verifying ownership by the requesting user. Returns the ID or 0 on failure.
func (h *InstanceHandler) parseInstanceID(c *gin.Context) (uint, bool) {
	userID := GetUserID(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return 0, false
	}

	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid instance id"})
		return 0, false
	}

	var inst store.StrategyInstance
	if err := h.db.Where("id = ? AND user_id = ?", id, userID).First(&inst).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "instance not found"})
		return 0, false
	}

	return uint(id), true
}

// List handles GET /api/v1/instances.
func (h *InstanceHandler) List(c *gin.Context) {
	userID := GetUserID(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	var instances []store.StrategyInstance
	if err := h.db.Where("user_id = ?", userID).Find(&instances).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, instances)
}

type createInstanceRequest struct {
	TemplateID  uint    `json:"template_id" binding:"required"`
	Name        string  `json:"name" binding:"required"`
	Symbol      string  `json:"symbol" binding:"required"`
	InitialUSDT float64 `json:"initial_usdt" binding:"required"`
}

// Create handles POST /api/v1/instances.
func (h *InstanceHandler) Create(c *gin.Context) {
	userID := GetUserID(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	var req createInstanceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	inst, err := h.manager.CreateInstance(userID, req.TemplateID, req.Name, req.Symbol, req.InitialUSDT)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, inst)
}

// Start handles POST /api/v1/instances/:id/start.
func (h *InstanceHandler) Start(c *gin.Context) {
	id, ok := h.parseInstanceID(c)
	if !ok {
		return
	}

	if err := h.manager.StartInstance(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "started"})
}

// Stop handles POST /api/v1/instances/:id/stop.
func (h *InstanceHandler) Stop(c *gin.Context) {
	id, ok := h.parseInstanceID(c)
	if !ok {
		return
	}

	if err := h.manager.StopInstance(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "stopped"})
}

// Delete handles DELETE /api/v1/instances/:id.
func (h *InstanceHandler) Delete(c *gin.Context) {
	id, ok := h.parseInstanceID(c)
	if !ok {
		return
	}

	if err := h.manager.DeleteInstance(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "deleted"})
}

// ListLots handles GET /api/v1/instances/:id/lots.
func (h *InstanceHandler) ListLots(c *gin.Context) {
	id, ok := h.parseInstanceID(c)
	if !ok {
		return
	}

	var lots []store.SpotLot
	if err := h.db.Where("instance_id = ?", id).Find(&lots).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, lots)
}

// ListTrades handles GET /api/v1/instances/:id/trades.
func (h *InstanceHandler) ListTrades(c *gin.Context) {
	id, ok := h.parseInstanceID(c)
	if !ok {
		return
	}

	var trades []store.TradeRecord
	if err := h.db.Where("instance_id = ?", id).Find(&trades).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, trades)
}
