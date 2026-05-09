package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoadConfig_FromFile(t *testing.T) {
	content := `
app_role: dev
server:
  port: 8080
database:
  host: localhost
  port: 5432
  user: postgres
  password: testpass
  dbname: quantsaas
  sslmode: disable
redis:
  addr: localhost:6379
  password: ""
  db: 0
jwt:
  secret: test-secret-key-at-least-32-chars!!
  expiry_hours: 24
`
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	err := os.WriteFile(path, []byte(content), 0644)
	require.NoError(t, err)

	cfg, err := Load(path)
	require.NoError(t, err)

	assert.Equal(t, "dev", cfg.AppRole)
	assert.Equal(t, 8080, cfg.Server.Port)
	assert.Equal(t, "localhost", cfg.Database.Host)
	assert.Equal(t, 5432, cfg.Database.Port)
	assert.Equal(t, "postgres", cfg.Database.User)
	assert.Equal(t, "testpass", cfg.Database.Password)
	assert.Equal(t, "quantsaas", cfg.Database.DBName)
	assert.Equal(t, "localhost:6379", cfg.Redis.Addr)
	assert.Equal(t, "test-secret-key-at-least-32-chars!!", cfg.JWT.Secret)
	assert.Equal(t, 24, cfg.JWT.ExpiryHours)
}

func TestLoadConfig_EnvOverride(t *testing.T) {
	content := `
app_role: saas
server:
  port: 8080
database:
  host: localhost
  port: 5432
  user: postgres
  password: ""
  dbname: quantsaas
  sslmode: disable
redis:
  addr: localhost:6379
  password: ""
  db: 0
jwt:
  secret: ""
  expiry_hours: 24
`
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	err := os.WriteFile(path, []byte(content), 0644)
	require.NoError(t, err)

	t.Setenv("QS_DB_PASSWORD", "env-password")
	t.Setenv("QS_JWT_SECRET", "env-secret-key-at-least-32-chars!!")

	cfg, err := Load(path)
	require.NoError(t, err)

	assert.Equal(t, "env-password", cfg.Database.Password)
	assert.Equal(t, "env-secret-key-at-least-32-chars!!", cfg.JWT.Secret)
}

func TestLoadConfig_InvalidAppRole(t *testing.T) {
	content := `
app_role: invalid
server:
  port: 8080
database:
  host: localhost
  port: 5432
  user: postgres
  password: test
  dbname: quantsaas
  sslmode: disable
redis:
  addr: localhost:6379
  password: ""
  db: 0
jwt:
  secret: test-secret-key-at-least-32-chars!!
  expiry_hours: 24
`
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	err := os.WriteFile(path, []byte(content), 0644)
	require.NoError(t, err)

	_, err = Load(path)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid app_role")
}
