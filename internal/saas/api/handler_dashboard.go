package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/KeLeQuantSaas/KeLeQuantSaas/internal/saas/store"
)

// DashboardHandler handles dashboard endpoints.
type DashboardHandler struct {
	db *gorm.DB
}

// NewDashboardHandler creates a new DashboardHandler.
func NewDashboardHandler(db *gorm.DB) *DashboardHandler {
	return &DashboardHandler{db: db}
}

type instanceSummary struct {
	ID     uint    `json:"id"`
	Name   string  `json:"name"`
	Status string  `json:"status"`
	Equity float64 `json:"equity"`
}

// Overview handles GET /api/v1/dashboard.
func (h *DashboardHandler) Overview(c *gin.Context) {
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

	var totalEquity float64
	summaries := make([]instanceSummary, 0, len(instances))

	for _, inst := range instances {
		var ps store.PortfolioState
		equity := 0.0
		if err := h.db.Where("instance_id = ?", inst.ID).First(&ps).Error; err == nil {
			equity = ps.TotalEquity
		}
		totalEquity += equity
		summaries = append(summaries, instanceSummary{
			ID:     inst.ID,
			Name:   inst.Name,
			Status: inst.Status,
			Equity: equity,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"total_equity":   totalEquity,
		"instance_count": len(instances),
		"instances":      summaries,
	})
}
