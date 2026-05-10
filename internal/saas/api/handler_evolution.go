package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/KeLeQuantSaas/KeLeQuantSaas/internal/saas/store"
)

// EvolutionHandler handles evolution and genome endpoints.
type EvolutionHandler struct {
	db *gorm.DB
}

// NewEvolutionHandler creates a new EvolutionHandler.
func NewEvolutionHandler(db *gorm.DB) *EvolutionHandler {
	return &EvolutionHandler{db: db}
}

type createEvolutionTaskRequest struct {
	StrategyID string `json:"strategy_id" binding:"required"`
	ConfigJSON []byte `json:"config_json"`
}

// CreateTask handles POST /api/v1/evolution/tasks.
func (h *EvolutionHandler) CreateTask(c *gin.Context) {
	var req createEvolutionTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	task := store.EvolutionTask{
		StrategyID: req.StrategyID,
		Status:     "pending",
		ConfigJSON: req.ConfigJSON,
	}

	if err := h.db.Create(&task).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, task)
}

// ListTasks handles GET /api/v1/evolution/tasks.
func (h *EvolutionHandler) ListTasks(c *gin.Context) {
	var tasks []store.EvolutionTask
	if err := h.db.Order("created_at DESC").Find(&tasks).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, tasks)
}

type promoteRequest struct {
	GeneID uint `json:"gene_id" binding:"required"`
}

// Promote handles POST /api/v1/evolution/tasks/:id/promote.
func (h *EvolutionHandler) Promote(c *gin.Context) {
	taskID := c.Param("id")

	var req promoteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Verify the task exists
	var task store.EvolutionTask
	if err := h.db.First(&task, taskID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "evolution task not found"})
		return
	}

	err := h.db.Transaction(func(tx *gorm.DB) error {
		// Retire current champion(s) for this strategy
		if err := tx.Model(&store.GeneRecord{}).
			Where("strategy_id = ? AND role = ?", task.StrategyID, "champion").
			Update("role", "retired").Error; err != nil {
			return err
		}

		// Promote the selected challenger to champion
		if err := tx.Model(&store.GeneRecord{}).
			Where("id = ?", req.GeneID).
			Update("role", "champion").Error; err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Note: Redis champion cache deletion would go here if a RedisClient were injected.
	// For now, the caller or a background job handles cache invalidation.

	c.JSON(http.StatusOK, gin.H{"status": "promoted", "gene_id": req.GeneID})
}

// GetChampion handles GET /api/v1/genome/champion.
func (h *EvolutionHandler) GetChampion(c *gin.Context) {
	var gene store.GeneRecord
	if err := h.db.Where("role = ?", "champion").Order("created_at DESC").First(&gene).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "no champion found"})
		return
	}

	c.JSON(http.StatusOK, gene)
}

// ListChallengers handles GET /api/v1/genome/challengers.
func (h *EvolutionHandler) ListChallengers(c *gin.Context) {
	var genes []store.GeneRecord
	if err := h.db.Where("role = ?", "challenger").Order("created_at DESC").Find(&genes).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, genes)
}
