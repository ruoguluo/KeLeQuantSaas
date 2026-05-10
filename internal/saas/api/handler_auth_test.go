package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"github.com/KeLeQuantSaas/KeLeQuantSaas/internal/saas/auth"
	"github.com/KeLeQuantSaas/KeLeQuantSaas/internal/saas/store"
)

func setupTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	dsn := os.Getenv("TEST_DB")
	if dsn == "" {
		t.Skip("TEST_DB not set, skipping database test")
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	require.NoError(t, err)

	err = db.AutoMigrate(store.AllModels()...)
	require.NoError(t, err)

	return db
}

func TestRegisterHandler_Success(t *testing.T) {
	db := setupTestDB(t)

	// Clean up test user after test
	t.Cleanup(func() {
		db.Where("email = ?", "test-register@example.com").Unscoped().Delete(&store.User{})
	})

	authSvc := auth.NewService("test-secret-key-that-is-32-chars!!", 24, db)
	handler := NewAuthHandler(authSvc, db)

	r := gin.New()
	r.POST("/api/v1/auth/register", handler.Register)

	body, _ := json.Marshal(map[string]string{
		"email":    "test-register@example.com",
		"password": "securepassword123",
	})

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)

	var resp map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)

	user, ok := resp["user"].(map[string]interface{})
	require.True(t, ok)
	assert.Equal(t, "test-register@example.com", user["email"])
	assert.NotZero(t, user["id"])
}

func TestLoginHandler_Success(t *testing.T) {
	db := setupTestDB(t)

	// Clean up test user after test
	t.Cleanup(func() {
		db.Where("email = ?", "test-login@example.com").Unscoped().Delete(&store.User{})
	})

	authSvc := auth.NewService("test-secret-key-that-is-32-chars!!", 24, db)
	handler := NewAuthHandler(authSvc, db)

	// Register first
	_, err := authSvc.RegisterUser("test-login@example.com", "securepassword123")
	require.NoError(t, err)

	r := gin.New()
	r.POST("/api/v1/auth/login", handler.Login)

	body, _ := json.Marshal(map[string]string{
		"email":    "test-login@example.com",
		"password": "securepassword123",
	})

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp map[string]interface{}
	err = json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)

	assert.NotEmpty(t, resp["token"])

	user, ok := resp["user"].(map[string]interface{})
	require.True(t, ok)
	assert.Equal(t, "test-login@example.com", user["email"])
	assert.Equal(t, "user", user["role"])
	assert.Equal(t, "free", user["plan"])
}
