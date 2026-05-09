package store

import (
	"os"
	"testing"

	"github.com/KeLeQuantSaas/KeLeQuantSaas/internal/saas/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func testDBConfig() config.DatabaseConfig {
	host := os.Getenv("TEST_DB_HOST")
	if host == "" {
		host = "localhost"
	}
	return config.DatabaseConfig{
		Host:     host,
		Port:     5432,
		User:     "postgres",
		Password: "postgres",
		DBName:   "quantsaas_test",
		SSLMode:  "disable",
	}
}

func TestNewDB_ConnectsAndMigrates(t *testing.T) {
	if os.Getenv("TEST_DB") == "" {
		t.Skip("Skipping DB test: set TEST_DB=1 to enable")
	}

	cfg := testDBConfig()
	db, err := NewDB(cfg)
	require.NoError(t, err)
	require.NotNil(t, db)

	// Verify tables exist by checking one model
	assert.True(t, db.Migrator().HasTable(&User{}))
	assert.True(t, db.Migrator().HasTable(&KLine{}))
	assert.True(t, db.Migrator().HasTable(&StrategyInstance{}))
	assert.True(t, db.Migrator().HasTable(&GeneRecord{}))
}
