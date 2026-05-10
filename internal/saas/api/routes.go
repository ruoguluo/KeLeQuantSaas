package api

import (
	"net/http"
	"os"
	"path/filepath"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/KeLeQuantSaas/KeLeQuantSaas/internal/saas/auth"
	"github.com/KeLeQuantSaas/KeLeQuantSaas/internal/saas/instance"
	"github.com/KeLeQuantSaas/KeLeQuantSaas/internal/saas/ws"
)

// RouterConfig holds the dependencies needed to register all API routes.
type RouterConfig struct {
	AuthSvc *auth.Service
	Manager *instance.Manager
	Hub     *ws.Hub
	DB      *gorm.DB
	AppRole string
}

// SetupRoutes registers all REST and WebSocket routes on the given router.
func SetupRoutes(router *gin.Engine, cfg RouterConfig) {
	authH := NewAuthHandler(cfg.AuthSvc, cfg.DB)
	instH := NewInstanceHandler(cfg.Manager, cfg.DB)
	stratH := NewStrategyHandler(cfg.DB)
	dashH := NewDashboardHandler(cfg.DB)
	agentH := NewAgentHandler(cfg.Hub)
	evoH := NewEvolutionHandler(cfg.DB)

	v1 := router.Group("/api/v1")

	// Public routes
	v1.POST("/auth/register", authH.Register)
	v1.POST("/auth/login", authH.Login)

	// JWT-protected routes
	protected := v1.Group("")
	protected.Use(JWTMiddleware(cfg.AuthSvc))
	{
		protected.GET("/auth/me", authH.Me)

		protected.GET("/strategies", stratH.List)
		protected.GET("/strategies/:id", stratH.Get)

		protected.GET("/instances", instH.List)
		protected.POST("/instances", instH.Create)
		protected.POST("/instances/:id/start", instH.Start)
		protected.POST("/instances/:id/stop", instH.Stop)
		protected.DELETE("/instances/:id", instH.Delete)
		protected.GET("/instances/:id/lots", instH.ListLots)
		protected.GET("/instances/:id/trades", instH.ListTrades)

		protected.GET("/dashboard", dashH.Overview)
		protected.GET("/agents/status", agentH.Status)
	}

	// Lab-only routes (JWT + lab/dev role)
	lab := v1.Group("")
	lab.Use(JWTMiddleware(cfg.AuthSvc))
	lab.Use(RoleGate(cfg.AppRole, "lab", "dev"))
	{
		lab.POST("/evolution/tasks", evoH.CreateTask)
		lab.GET("/evolution/tasks", evoH.ListTasks)
		lab.POST("/evolution/tasks/:id/promote", evoH.Promote)
		lab.GET("/genome/champion", evoH.GetChampion)
		lab.GET("/genome/challengers", evoH.ListChallengers)
	}

	// WebSocket route
	router.GET("/ws/agent", cfg.Hub.HandleConnection)

	// Static file serving for SPA frontend
	// Serves web-frontend/dist/ and falls back to index.html for client-side routing
	setupStaticServing(router)
}

// setupStaticServing serves the React SPA from web-frontend/dist/.
// API routes take precedence since they're registered first.
func setupStaticServing(router *gin.Engine) {
	distPath := "web-frontend/dist"
	if _, err := os.Stat(distPath); os.IsNotExist(err) {
		return // No frontend build available, skip
	}

	// Serve static assets
	router.Static("/assets", filepath.Join(distPath, "assets"))

	// Serve index.html for all non-API, non-asset routes (SPA fallback)
	indexHTML := filepath.Join(distPath, "index.html")
	router.NoRoute(func(c *gin.Context) {
		// Don't serve index.html for API routes
		if len(c.Request.URL.Path) >= 4 && c.Request.URL.Path[:4] == "/api" {
			c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
			return
		}
		if c.Request.URL.Path == "/ws/agent" {
			c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
			return
		}
		c.File(indexHTML)
	})
}
