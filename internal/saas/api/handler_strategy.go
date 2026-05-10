package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/KeLeQuantSaas/KeLeQuantSaas/internal/saas/store"
)

// StrategyHandler handles strategy template endpoints.
type StrategyHandler struct {
	db *gorm.DB
}

// NewStrategyHandler creates a new StrategyHandler.
func NewStrategyHandler(db *gorm.DB) *StrategyHandler {
	return &StrategyHandler{db: db}
}

// List handles GET /api/v1/strategies.
func (h *StrategyHandler) List(c *gin.Context) {
	var templates []store.StrategyTemplate
	if err := h.db.Find(&templates).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, templates)
}

// Get handles GET /api/v1/strategies/:id.
func (h *StrategyHandler) Get(c *gin.Context) {
	id := c.Param("id")

	var tmpl store.StrategyTemplate
	if err := h.db.First(&tmpl, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "strategy template not found"})
		return
	}

	c.JSON(http.StatusOK, tmpl)
}
