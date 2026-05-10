package api

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/KeLeQuantSaas/KeLeQuantSaas/internal/saas/auth"
)

func init() {
	gin.SetMode(gin.TestMode)
}

func TestJWTMiddleware_ValidToken(t *testing.T) {
	svc := auth.NewService("test-secret-key-that-is-32-chars!!", 24)

	token, err := svc.SignToken(42, "user")
	require.NoError(t, err)

	var capturedUserID uint
	var capturedRole string

	r := gin.New()
	r.Use(JWTMiddleware(svc))
	r.GET("/test", func(c *gin.Context) {
		capturedUserID = GetUserID(c)
		role, _ := c.Get("userRole")
		capturedRole, _ = role.(string)
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, uint(42), capturedUserID)
	assert.Equal(t, "user", capturedRole)
}

func TestJWTMiddleware_MissingToken(t *testing.T) {
	svc := auth.NewService("test-secret-key-that-is-32-chars!!", 24)

	r := gin.New()
	r.Use(JWTMiddleware(svc))
	r.GET("/test", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestJWTMiddleware_InvalidToken(t *testing.T) {
	svc := auth.NewService("test-secret-key-that-is-32-chars!!", 24)

	r := gin.New()
	r.Use(JWTMiddleware(svc))
	r.GET("/test", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("Authorization", "Bearer invalid-token-here")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestRoleGate_Allowed(t *testing.T) {
	r := gin.New()
	r.Use(RoleGate("dev", "lab", "dev"))
	r.GET("/test", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestRoleGate_Blocked(t *testing.T) {
	r := gin.New()
	r.Use(RoleGate("saas", "lab", "dev"))
	r.GET("/test", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusForbidden, w.Code)
}
