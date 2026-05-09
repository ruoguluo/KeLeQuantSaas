package store

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/KeLeQuantSaas/KeLeQuantSaas/internal/saas/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRedisClient_GetSetDel(t *testing.T) {
	if os.Getenv("TEST_REDIS") == "" {
		t.Skip("Skipping Redis test: set TEST_REDIS=1 to enable")
	}

	cfg := config.RedisConfig{
		Addr:     "localhost:6379",
		Password: "",
		DB:       1, // Use DB 1 for tests
	}

	rc, err := NewRedisClient(cfg)
	require.NoError(t, err)

	ctx := context.Background()
	key := "test:quantsaas:" + time.Now().Format("20060102150405")

	// Set
	err = rc.Set(ctx, key, "hello", 10*time.Second)
	require.NoError(t, err)

	// Get
	val, err := rc.Get(ctx, key)
	require.NoError(t, err)
	assert.Equal(t, "hello", val)

	// Del
	err = rc.Del(ctx, key)
	require.NoError(t, err)

	// Get after Del
	val, err = rc.Get(ctx, key)
	assert.Error(t, err) // key not found
	assert.Empty(t, val)
}
