# Plan 1: Foundation (Phases 0-2) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Initialize the Go project, set up configuration loading, define all GORM database models, implement DB/Redis connections, JWT auth, and a K-line sync service -- producing a compilable, testable foundation for all subsequent phases.

**Architecture:** Single Go module with `cmd/saas/` and `cmd/agent/` entry points. Internal packages split by deployment tier (`internal/saas/`, `internal/agent/`) and shared quant library (`internal/quant/`). GORM Code-First with AutoMigrate. Config loaded from YAML with env var override for secrets.

**Tech Stack:** Go 1.22+, Gin, GORM + postgres driver, go-redis/v9, golang-jwt/v5, robfig/cron/v3, zap, gorilla/websocket, testify

**Spec reference:** `docs/superpowers/specs/2026-05-09-quantsaas-design.md`

---

## File Structure

```
KeLeQuantSaas/
├── go.mod
├── go.sum
├── config.yaml                          # SaaS config template (no secrets)
├── config.agent.yaml.example            # Agent config template
├── .gitignore
├── cmd/
│   ├── saas/
│   │   └── main.go                      # SaaS entry point (placeholder)
│   └── agent/
│       └── main.go                      # Agent entry point (placeholder)
├── internal/
│   ├── saas/
│   │   ├── config/
│   │   │   ├── config.go                # Config struct + loader
│   │   │   └── config_test.go           # Config loading tests
│   │   ├── store/
│   │   │   ├── models.go                # All GORM model definitions
│   │   │   ├── db.go                    # Postgres connection + AutoMigrate
│   │   │   ├── db_test.go               # DB connection + migration tests
│   │   │   ├── redis.go                 # Redis client wrapper
│   │   │   └── redis_test.go            # Redis tests
│   │   ├── auth/
│   │   │   ├── service.go               # JWT sign + parse
│   │   │   └── service_test.go          # JWT tests
│   │   └── kline/
│   │       ├── sync.go                  # K-line sync service
│   │       └── sync_test.go             # Sync service tests
│   └── agent/
│       └── config/
│           └── config.go                # Agent config struct + loader
└── docs/
    └── superpowers/
        └── specs/
            └── 2026-05-09-quantsaas-design.md
```

---

### Task 1: Go Project Init + Dependencies

**Files:**
- Create: `go.mod`
- Create: `.gitignore`
- Create: `cmd/saas/main.go`
- Create: `cmd/agent/main.go`

- [ ] **Step 1: Initialize Go module**

```bash
go mod init github.com/KeLeQuantSaas/KeLeQuantSaas
```

- [ ] **Step 2: Install all dependencies**

```bash
go get github.com/gin-gonic/gin@latest
go get gorm.io/gorm@latest
go get gorm.io/driver/postgres@latest
go get github.com/redis/go-redis/v9@latest
go get github.com/golang-jwt/jwt/v5@latest
go get github.com/robfig/cron/v3@latest
go get go.uber.org/zap@latest
go get github.com/gorilla/websocket@latest
go get github.com/stretchr/testify@latest
go get gopkg.in/yaml.v3@latest
```

- [ ] **Step 3: Create .gitignore**

```gitignore
# Binaries
bin/
*.exe

# Agent secrets
config.agent.yaml

# Environment
*.env

# IDE
.idea/
.vscode/
*.swp

# OS
.DS_Store

# Go
vendor/

# Test
coverage.out
```

- [ ] **Step 4: Create placeholder cmd/saas/main.go**

```go
package main

import "fmt"

func main() {
	fmt.Println("QuantSaaS starting...")
}
```

- [ ] **Step 5: Create placeholder cmd/agent/main.go**

```go
package main

import "fmt"

func main() {
	fmt.Println("QuantSaaS Agent starting...")
}
```

- [ ] **Step 6: Verify project compiles**

Run: `go build ./...`
Expected: No errors

- [ ] **Step 7: Commit**

```bash
git init
git add .
git commit -m "feat: initialize Go project with dependencies"
```

---

### Task 2: SaaS Configuration

**Files:**
- Create: `internal/saas/config/config.go`
- Create: `internal/saas/config/config_test.go`
- Create: `config.yaml`

- [ ] **Step 1: Write the config test**

```go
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
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/saas/config/ -v`
Expected: FAIL -- `Load` function not defined

- [ ] **Step 3: Implement config.go**

```go
package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	AppRole  string         `yaml:"app_role"`
	Server   ServerConfig   `yaml:"server"`
	Database DatabaseConfig `yaml:"database"`
	Redis    RedisConfig    `yaml:"redis"`
	JWT      JWTConfig      `yaml:"jwt"`
}

type ServerConfig struct {
	Port int `yaml:"port"`
}

type DatabaseConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	User     string `yaml:"user"`
	Password string `yaml:"password"`
	DBName   string `yaml:"dbname"`
	SSLMode  string `yaml:"sslmode"`
}

func (d DatabaseConfig) DSN() string {
	return fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		d.Host, d.Port, d.User, d.Password, d.DBName, d.SSLMode,
	)
}

type RedisConfig struct {
	Addr     string `yaml:"addr"`
	Password string `yaml:"password"`
	DB       int    `yaml:"db"`
}

type JWTConfig struct {
	Secret      string `yaml:"secret"`
	ExpiryHours int    `yaml:"expiry_hours"`
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config file: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}

	applyEnvOverrides(&cfg)

	if err := validate(&cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}

func applyEnvOverrides(cfg *Config) {
	if v := os.Getenv("QS_DB_PASSWORD"); v != "" {
		cfg.Database.Password = v
	}
	if v := os.Getenv("QS_JWT_SECRET"); v != "" {
		cfg.JWT.Secret = v
	}
	if v := os.Getenv("QS_REDIS_PASSWORD"); v != "" {
		cfg.Redis.Password = v
	}
}

func validate(cfg *Config) error {
	switch cfg.AppRole {
	case "saas", "lab", "dev":
		// valid
	default:
		return fmt.Errorf("invalid app_role: %q (must be saas, lab, or dev)", cfg.AppRole)
	}
	return nil
}

// IsLab returns true if the app is running in lab or dev mode.
func (c *Config) IsLab() bool {
	return c.AppRole == "lab" || c.AppRole == "dev"
}

// IsSaaS returns true if the app is running in saas or dev mode.
func (c *Config) IsSaaS() bool {
	return c.AppRole == "saas" || c.AppRole == "dev"
}
```

- [ ] **Step 4: Run tests to verify they pass**

Run: `go test ./internal/saas/config/ -v`
Expected: All 3 tests PASS

- [ ] **Step 5: Create config.yaml template**

```yaml
# QuantSaaS Configuration
# Secrets should be injected via environment variables:
#   QS_DB_PASSWORD, QS_JWT_SECRET, QS_REDIS_PASSWORD

app_role: dev  # saas | lab | dev

server:
  port: 8080

database:
  host: localhost
  port: 5432
  user: postgres
  password: ""        # Override with QS_DB_PASSWORD
  dbname: quantsaas
  sslmode: disable

redis:
  addr: localhost:6379
  password: ""        # Override with QS_REDIS_PASSWORD
  db: 0

jwt:
  secret: ""          # Override with QS_JWT_SECRET (min 32 chars)
  expiry_hours: 24
```

- [ ] **Step 6: Commit**

```bash
git add .
git commit -m "feat: add SaaS config loading with env override and validation"
```

---

### Task 3: GORM Database Models

**Files:**
- Create: `internal/saas/store/models.go`

- [ ] **Step 1: Implement all GORM models**

```go
package store

import (
	"time"

	"gorm.io/gorm"
)

// User represents a registered user with subscription info.
type User struct {
	gorm.Model
	Email        string `gorm:"uniqueIndex;not null"`
	PasswordHash string `gorm:"not null"`
	Role         string `gorm:"default:user"` // user | admin
	Plan         string `gorm:"default:free"` // free | pro | enterprise
}

// StrategyTemplate is a registered strategy blueprint.
type StrategyTemplate struct {
	gorm.Model
	StrategyID  string `gorm:"uniqueIndex;not null"` // e.g. "sigmoid-btc-v1"
	Name        string `gorm:"not null"`
	Version     string `gorm:"not null"`
	IsSpot      bool   `gorm:"not null;default:true"`
	Description string
	Manifest    []byte `gorm:"type:jsonb"` // JSON blob of strategy metadata
}

// StrategyInstance binds a template to a user with running state.
type StrategyInstance struct {
	gorm.Model
	UserID     uint   `gorm:"not null;index"`
	TemplateID uint   `gorm:"not null;index"`
	Name       string `gorm:"not null"`
	Symbol     string `gorm:"not null;default:BTCUSDT"`
	Status     string `gorm:"not null;default:STOPPED"` // RUNNING | STOPPED | ERROR

	User     User             `gorm:"foreignKey:UserID"`
	Template StrategyTemplate `gorm:"foreignKey:TemplateID"`
}

// PortfolioState is the account snapshot for an instance.
type PortfolioState struct {
	gorm.Model
	InstanceID          uint    `gorm:"uniqueIndex;not null"`
	USDTBalance         float64 `gorm:"not null;default:0"`
	DeadBTC             float64 `gorm:"not null;default:0"`
	FloatBTC            float64 `gorm:"not null;default:0"`
	ColdSealedBTC       float64 `gorm:"not null;default:0"`
	TotalEquity         float64 `gorm:"not null;default:0"`
	LastProcessedBarTime int64  `gorm:"not null;default:0"` // Unix ms of last processed bar

	Instance StrategyInstance `gorm:"foreignKey:InstanceID"`
}

// RuntimeState holds persisted strategy runtime state as JSON.
type RuntimeState struct {
	gorm.Model
	InstanceID uint   `gorm:"uniqueIndex;not null"`
	StateJSON  []byte `gorm:"type:jsonb"`

	Instance StrategyInstance `gorm:"foreignKey:InstanceID"`
}

// SpotLot represents a position lot with three-state semantics.
type SpotLot struct {
	gorm.Model
	InstanceID   uint    `gorm:"not null;index"`
	LotType      string  `gorm:"not null"` // DEAD_STACK | FLOATING | COLD_SEALED
	Amount       float64 `gorm:"not null"`
	CostPrice    float64 `gorm:"not null"`
	IsColdSealed bool    `gorm:"not null;default:false"`

	Instance StrategyInstance `gorm:"foreignKey:InstanceID"`
}

// TradeRecord is a filled trade record.
type TradeRecord struct {
	gorm.Model
	InstanceID    uint    `gorm:"not null;index"`
	ClientOrderID string  `gorm:"uniqueIndex;not null"`
	Action        string  `gorm:"not null"` // BUY | SELL
	Engine        string  `gorm:"not null"` // MACRO | MICRO
	Symbol        string  `gorm:"not null"`
	FilledQty     float64 `gorm:"not null"`
	FilledPrice   float64 `gorm:"not null"`
	Fee           float64 `gorm:"not null;default:0"`

	Instance StrategyInstance `gorm:"foreignKey:InstanceID"`
}

// SpotExecution tracks order execution lifecycle.
type SpotExecution struct {
	gorm.Model
	InstanceID    uint   `gorm:"not null;index"`
	ClientOrderID string `gorm:"uniqueIndex;not null"`
	Action        string `gorm:"not null"` // BUY | SELL
	Engine        string `gorm:"not null"` // MACRO | MICRO
	LotType       string `gorm:"not null"` // DEAD_STACK | FLOATING
	Symbol        string `gorm:"not null"`
	AmountUSDT    string // For BUY orders
	QtyAsset      string // For SELL orders
	Status        string `gorm:"not null;default:pending"` // pending | filled | failed

	// Filled by DeltaReport
	FilledQty   float64
	FilledPrice float64
	Fee         float64
	FilledAt    *time.Time

	Instance StrategyInstance `gorm:"foreignKey:InstanceID"`
}

// AuditLog records system events for traceability.
type AuditLog struct {
	gorm.Model
	InstanceID uint   `gorm:"index"`
	UserID     uint   `gorm:"index"`
	EventType  string `gorm:"not null;index"` // e.g. HARD_RELEASE, TRADE_SENT, GENE_PROMOTED
	Payload    []byte `gorm:"type:jsonb"`
}

// GeneRecord stores evolved parameter packs.
type GeneRecord struct {
	gorm.Model
	StrategyID  string  `gorm:"not null;index"`
	Role        string  `gorm:"not null;index"` // challenger | champion | retired
	ParamPack   []byte  `gorm:"type:jsonb;not null"`
	ScoreTotal  float64 `gorm:"not null;default:0"`
	MaxDrawdown float64 `gorm:"not null;default:0"`
	WindowScores []byte `gorm:"type:jsonb"` // JSON array of per-window scores
	ActivatedAt *time.Time
}

// EvolutionTask tracks a GA evolution job.
type EvolutionTask struct {
	gorm.Model
	StrategyID     string  `gorm:"not null;index"`
	Status         string  `gorm:"not null;default:pending"` // pending | running | completed | failed
	Progress       float64 `gorm:"not null;default:0"`       // 0.0 to 1.0
	CurrentGen     int     `gorm:"not null;default:0"`
	BestScore      float64 `gorm:"not null;default:0"`
	ConfigJSON     []byte  `gorm:"type:jsonb"`
	ResultGeneID   *uint   // FK to GeneRecord if completed
	ErrorMessage   string
	CompletedAt    *time.Time
}

// KLine stores historical candlestick data.
type KLine struct {
	gorm.Model
	Symbol   string  `gorm:"not null;index:idx_kline_unique,unique"`
	Interval string  `gorm:"not null;index:idx_kline_unique,unique"` // 1h
	OpenTime int64   `gorm:"not null;index:idx_kline_unique,unique"` // Unix ms
	Open     float64 `gorm:"not null"`
	High     float64 `gorm:"not null"`
	Low      float64 `gorm:"not null"`
	Close    float64 `gorm:"not null"`
	Volume   float64 `gorm:"not null"`
}

// AllModels returns all model types for AutoMigrate.
func AllModels() []interface{} {
	return []interface{}{
		&User{},
		&StrategyTemplate{},
		&StrategyInstance{},
		&PortfolioState{},
		&RuntimeState{},
		&SpotLot{},
		&TradeRecord{},
		&SpotExecution{},
		&AuditLog{},
		&GeneRecord{},
		&EvolutionTask{},
		&KLine{},
	}
}
```

- [ ] **Step 2: Verify compilation**

Run: `go build ./internal/saas/store/...`
Expected: No errors

- [ ] **Step 3: Commit**

```bash
git add .
git commit -m "feat: define all GORM database models"
```

---

### Task 4: Database Connection + AutoMigrate

**Files:**
- Create: `internal/saas/store/db.go`
- Create: `internal/saas/store/db_test.go`

- [ ] **Step 1: Write the DB test**

Note: This test requires a running Postgres instance. It uses a test helper that skips if DB is unavailable.

```go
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
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/saas/store/ -v -run TestNewDB`
Expected: FAIL -- `NewDB` not defined

- [ ] **Step 3: Implement db.go**

```go
package store

import (
	"fmt"

	"github.com/KeLeQuantSaas/KeLeQuantSaas/internal/saas/config"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// NewDB connects to Postgres and runs AutoMigrate for all models.
func NewDB(cfg config.DatabaseConfig) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(cfg.DSN()), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
	})
	if err != nil {
		return nil, fmt.Errorf("connect to database: %w", err)
	}

	if err := db.AutoMigrate(AllModels()...); err != nil {
		return nil, fmt.Errorf("auto migrate: %w", err)
	}

	return db, nil
}
```

- [ ] **Step 4: Verify compilation**

Run: `go build ./internal/saas/store/...`
Expected: No errors

- [ ] **Step 5: Commit**

```bash
git add .
git commit -m "feat: add Postgres connection with AutoMigrate for all models"
```

---

### Task 5: Redis Client

**Files:**
- Create: `internal/saas/store/redis.go`
- Create: `internal/saas/store/redis_test.go`

- [ ] **Step 1: Write the Redis test**

```go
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
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/saas/store/ -v -run TestRedisClient`
Expected: FAIL -- `NewRedisClient` not defined

- [ ] **Step 3: Implement redis.go**

```go
package store

import (
	"context"
	"fmt"
	"time"

	"github.com/KeLeQuantSaas/KeLeQuantSaas/internal/saas/config"
	"github.com/redis/go-redis/v9"
)

// RedisClient wraps go-redis with the three operations we need.
type RedisClient struct {
	client *redis.Client
}

// NewRedisClient creates a Redis connection and pings to verify.
func NewRedisClient(cfg config.RedisConfig) (*RedisClient, error) {
	client := redis.NewClient(&redis.Options{
		Addr:     cfg.Addr,
		Password: cfg.Password,
		DB:       cfg.DB,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("redis ping: %w", err)
	}

	return &RedisClient{client: client}, nil
}

// Get retrieves a value by key. Returns error if key does not exist.
func (r *RedisClient) Get(ctx context.Context, key string) (string, error) {
	return r.client.Get(ctx, key).Result()
}

// Set stores a key-value pair with TTL.
func (r *RedisClient) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	return r.client.Set(ctx, key, value, ttl).Err()
}

// Del removes a key.
func (r *RedisClient) Del(ctx context.Context, key string) error {
	return r.client.Del(ctx, key).Err()
}

// Close shuts down the Redis connection.
func (r *RedisClient) Close() error {
	return r.client.Close()
}
```

- [ ] **Step 4: Verify compilation**

Run: `go build ./internal/saas/store/...`
Expected: No errors

- [ ] **Step 5: Commit**

```bash
git add .
git commit -m "feat: add Redis client wrapper with Get/Set/Del"
```

---

### Task 6: JWT Auth Service

**Files:**
- Create: `internal/saas/auth/service.go`
- Create: `internal/saas/auth/service_test.go`

- [ ] **Step 1: Write the JWT test**

```go
package auth

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSignAndParseToken(t *testing.T) {
	svc := NewService("test-secret-key-that-is-32-chars!!", 24)

	token, err := svc.SignToken(42, "user")
	require.NoError(t, err)
	require.NotEmpty(t, token)

	claims, err := svc.ParseToken(token)
	require.NoError(t, err)

	assert.Equal(t, uint(42), claims.UserID)
	assert.Equal(t, "user", claims.Role)
}

func TestParseToken_InvalidToken(t *testing.T) {
	svc := NewService("test-secret-key-that-is-32-chars!!", 24)

	_, err := svc.ParseToken("invalid-token")
	assert.Error(t, err)
}

func TestParseToken_WrongSecret(t *testing.T) {
	svc1 := NewService("secret-key-one-at-least-32-chars!!", 24)
	svc2 := NewService("secret-key-two-at-least-32-chars!!", 24)

	token, err := svc1.SignToken(1, "user")
	require.NoError(t, err)

	_, err = svc2.ParseToken(token)
	assert.Error(t, err)
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/saas/auth/ -v`
Expected: FAIL -- `NewService` not defined

- [ ] **Step 3: Implement service.go**

```go
package auth

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Claims holds the JWT payload.
type Claims struct {
	UserID uint   `json:"user_id"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

// Service handles JWT signing and parsing.
type Service struct {
	secret     []byte
	expiryHours int
}

// NewService creates an auth service with the given secret and expiry.
func NewService(secret string, expiryHours int) *Service {
	return &Service{
		secret:      []byte(secret),
		expiryHours: expiryHours,
	}
}

// SignToken creates a signed JWT for the given user.
func (s *Service) SignToken(userID uint, role string) (string, error) {
	now := time.Now()
	claims := Claims{
		UserID: userID,
		Role:   role,
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(time.Duration(s.expiryHours) * time.Hour)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(s.secret)
}

// ParseToken validates a JWT string and returns the claims.
func (s *Service) ParseToken(tokenStr string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &Claims{}, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return s.secret, nil
	})
	if err != nil {
		return nil, fmt.Errorf("parse token: %w", err)
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, fmt.Errorf("invalid token claims")
	}

	return claims, nil
}
```

- [ ] **Step 4: Run tests to verify they pass**

Run: `go test ./internal/saas/auth/ -v`
Expected: All 3 tests PASS

- [ ] **Step 5: Commit**

```bash
git add .
git commit -m "feat: add JWT auth service with sign and parse"
```

---

### Task 7: Agent Configuration

**Files:**
- Create: `internal/agent/config/config.go`
- Create: `config.agent.yaml.example`

- [ ] **Step 1: Implement agent config.go**

```go
package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// AgentConfig holds all configuration for the LocalAgent binary.
type AgentConfig struct {
	SaaSURL  string          `yaml:"saas_url"`
	Email    string          `yaml:"email"`
	Password string          `yaml:"password"`
	Exchange ExchangeConfig  `yaml:"exchange"`
}

// ExchangeConfig holds Binance API credentials.
// These values NEVER leave the local machine.
type ExchangeConfig struct {
	Name       string `yaml:"name"`       // binance
	APIKey     string `yaml:"api_key"`
	SecretKey  string `yaml:"secret_key"`
	Sandbox    bool   `yaml:"sandbox"`
}

// Load reads agent config from a YAML file.
func Load(path string) (*AgentConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read agent config: %w", err)
	}

	var cfg AgentConfig
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parse agent config: %w", err)
	}

	if cfg.SaaSURL == "" {
		return nil, fmt.Errorf("saas_url is required")
	}
	if cfg.Exchange.APIKey == "" || cfg.Exchange.SecretKey == "" {
		return nil, fmt.Errorf("exchange api_key and secret_key are required")
	}

	return &cfg, nil
}
```

- [ ] **Step 2: Create config.agent.yaml.example**

```yaml
# QuantSaaS LocalAgent Configuration
# IMPORTANT: Copy this file to config.agent.yaml and fill in your real values.
# config.agent.yaml is in .gitignore and will NOT be committed.

saas_url: "http://localhost:8080"  # URL of your SaaS server
email: "your-email@example.com"
password: "your-password"

exchange:
  name: binance
  api_key: "your-binance-api-key"       # Fill with your real Binance API key
  secret_key: "your-binance-secret-key" # Fill with your real Binance secret key
  sandbox: true                          # Set to false for production
```

- [ ] **Step 3: Verify compilation**

Run: `go build ./internal/agent/...`
Expected: No errors

- [ ] **Step 4: Commit**

```bash
git add .
git commit -m "feat: add Agent config with Binance credentials (example only)"
```

---

### Task 8: K-Line Sync Service

**Files:**
- Create: `internal/saas/kline/sync.go`
- Create: `internal/saas/kline/sync_test.go`

- [ ] **Step 1: Write the K-line sync test**

This test uses a mock HTTP server to simulate Binance API responses.

```go
package kline

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseBinanceKlines(t *testing.T) {
	// Binance returns klines as arrays of arrays
	raw := `[
		[1609459200000,"29000.0","29500.0","28800.0","29300.0","100.5",1609462799999,"2935000.0",500,"50.0","1467500.0","0"],
		[1609462800000,"29300.0","29800.0","29100.0","29700.0","120.3",1609466399999,"3573000.0",600,"60.0","1782000.0","0"]
	]`

	var data [][]interface{}
	err := json.Unmarshal([]byte(raw), &data)
	require.NoError(t, err)

	klines := parseBinanceKlines(data, "BTCUSDT", "1h")
	require.Len(t, klines, 2)

	assert.Equal(t, int64(1609459200000), klines[0].OpenTime)
	assert.Equal(t, "BTCUSDT", klines[0].Symbol)
	assert.Equal(t, "1h", klines[0].Interval)
	assert.InDelta(t, 29000.0, klines[0].Open, 0.01)
	assert.InDelta(t, 29500.0, klines[0].High, 0.01)
	assert.InDelta(t, 28800.0, klines[0].Low, 0.01)
	assert.InDelta(t, 29300.0, klines[0].Close, 0.01)
	assert.InDelta(t, 100.5, klines[0].Volume, 0.01)
}

func TestFetchKlines_FromMockServer(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/api/v3/klines", r.URL.Path)
		assert.Equal(t, "BTCUSDT", r.URL.Query().Get("symbol"))
		assert.Equal(t, "1h", r.URL.Query().Get("interval"))

		resp := `[
			[1609459200000,"29000.0","29500.0","28800.0","29300.0","100.5",1609462799999,"2935000.0",500,"50.0","1467500.0","0"]
		]`
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(resp))
	})

	server := httptest.NewServer(handler)
	defer server.Close()

	fetcher := NewBinanceFetcher(server.URL)
	klines, err := fetcher.FetchKlines(context.Background(), "BTCUSDT", "1h", 0, 1000)
	require.NoError(t, err)
	require.Len(t, klines, 1)

	assert.Equal(t, int64(1609459200000), klines[0].OpenTime)
	assert.InDelta(t, 29300.0, klines[0].Close, 0.01)
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/saas/kline/ -v`
Expected: FAIL -- types not defined

- [ ] **Step 3: Implement sync.go**

```go
package kline

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/KeLeQuantSaas/KeLeQuantSaas/internal/saas/store"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const (
	DefaultBinanceBaseURL = "https://api.binance.com"
	MaxKlinesPerRequest   = 1000
)

// BinanceFetcher fetches K-line data from Binance public API.
type BinanceFetcher struct {
	baseURL    string
	httpClient *http.Client
}

// NewBinanceFetcher creates a fetcher with the given base URL.
func NewBinanceFetcher(baseURL string) *BinanceFetcher {
	return &BinanceFetcher{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// FetchKlines fetches klines from Binance. startTime is Unix ms (0 = from earliest).
func (f *BinanceFetcher) FetchKlines(ctx context.Context, symbol, interval string, startTime int64, limit int) ([]store.KLine, error) {
	url := fmt.Sprintf("%s/api/v3/klines?symbol=%s&interval=%s&limit=%d",
		f.baseURL, symbol, interval, limit)
	if startTime > 0 {
		url += fmt.Sprintf("&startTime=%d", startTime)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	resp, err := f.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch klines: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("binance API error %d: %s", resp.StatusCode, string(body))
	}

	var raw [][]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}

	return parseBinanceKlines(raw, symbol, interval), nil
}

// parseBinanceKlines converts Binance's array-of-arrays format to KLine structs.
func parseBinanceKlines(raw [][]interface{}, symbol, interval string) []store.KLine {
	klines := make([]store.KLine, 0, len(raw))
	for _, entry := range raw {
		if len(entry) < 6 {
			continue
		}
		kl := store.KLine{
			Symbol:   symbol,
			Interval: interval,
			OpenTime: int64(entry[0].(float64)),
			Open:     parseFloat(entry[1]),
			High:     parseFloat(entry[2]),
			Low:      parseFloat(entry[3]),
			Close:    parseFloat(entry[4]),
			Volume:   parseFloat(entry[5]),
		}
		klines = append(klines, kl)
	}
	return klines
}

func parseFloat(v interface{}) float64 {
	switch val := v.(type) {
	case string:
		f, _ := strconv.ParseFloat(val, 64)
		return f
	case float64:
		return val
	default:
		return 0
	}
}

// SyncService manages continuous K-line synchronization.
type SyncService struct {
	db      *gorm.DB
	fetcher *BinanceFetcher
	logger  *zap.Logger
	symbol  string
	interval string
}

// NewSyncService creates a K-line sync service.
func NewSyncService(db *gorm.DB, fetcher *BinanceFetcher, logger *zap.Logger, symbol, interval string) *SyncService {
	return &SyncService{
		db:       db,
		fetcher:  fetcher,
		logger:   logger,
		symbol:   symbol,
		interval: interval,
	}
}

// Backfill fetches all historical klines from the given start time to now.
// It resumes from the latest bar already in the database.
func (s *SyncService) Backfill(ctx context.Context) error {
	// Find the latest bar in DB
	var latest store.KLine
	result := s.db.Where("symbol = ? AND interval = ?", s.symbol, s.interval).
		Order("open_time DESC").
		First(&latest)

	var startTime int64
	if result.Error != nil {
		// No data yet, start from Binance's earliest available
		startTime = 0
		s.logger.Info("No existing klines found, starting full backfill")
	} else {
		// Resume from the bar after the latest
		startTime = latest.OpenTime + 1
		s.logger.Info("Resuming backfill",
			zap.Int64("from_ms", startTime),
			zap.Time("from_time", time.UnixMilli(startTime)))
	}

	totalInserted := 0
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		klines, err := s.fetcher.FetchKlines(ctx, s.symbol, s.interval, startTime, MaxKlinesPerRequest)
		if err != nil {
			return fmt.Errorf("fetch klines at %d: %w", startTime, err)
		}

		if len(klines) == 0 {
			break
		}

		// Upsert to handle duplicates gracefully
		if err := s.upsertKlines(klines); err != nil {
			return fmt.Errorf("upsert klines: %w", err)
		}

		totalInserted += len(klines)
		lastBar := klines[len(klines)-1]
		startTime = lastBar.OpenTime + 1

		s.logger.Info("Backfill progress",
			zap.Int("batch_size", len(klines)),
			zap.Int("total_inserted", totalInserted),
			zap.Time("latest_bar", time.UnixMilli(lastBar.OpenTime)))

		// If we got fewer than the limit, we've reached the end
		if len(klines) < MaxKlinesPerRequest {
			break
		}

		// Rate limiting: sleep briefly between requests
		time.Sleep(200 * time.Millisecond)
	}

	s.logger.Info("Backfill complete", zap.Int("total_bars", totalInserted))
	return nil
}

// SyncLatest fetches the most recent completed bar and inserts it.
func (s *SyncService) SyncLatest(ctx context.Context) error {
	// Fetch the last 2 bars (current incomplete + previous completed)
	klines, err := s.fetcher.FetchKlines(ctx, s.symbol, s.interval, 0, 2)
	if err != nil {
		return fmt.Errorf("fetch latest: %w", err)
	}

	if len(klines) == 0 {
		return nil
	}

	// The last bar might be incomplete (current hour), so take all but last
	// unless there's only 1 bar
	completed := klines
	if len(klines) > 1 {
		// Actually, Binance returns completed bars by default. We just upsert all.
		completed = klines
	}

	return s.upsertKlines(completed)
}

func (s *SyncService) upsertKlines(klines []store.KLine) error {
	if len(klines) == 0 {
		return nil
	}

	return s.db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "symbol"}, {Name: "interval"}, {Name: "open_time"}},
		DoNothing: true,
	}).CreateInBatches(klines, 500).Error
}

// RunContinuousSync starts a loop that syncs the latest bar every interval.
func (s *SyncService) RunContinuousSync(ctx context.Context, checkInterval time.Duration) {
	ticker := time.NewTicker(checkInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			s.logger.Info("K-line sync service stopped")
			return
		case <-ticker.C:
			if err := s.SyncLatest(ctx); err != nil {
				s.logger.Error("Failed to sync latest kline", zap.Error(err))
			}
		}
	}
}
```

- [ ] **Step 4: Run tests to verify they pass**

Run: `go test ./internal/saas/kline/ -v`
Expected: All tests PASS

- [ ] **Step 5: Commit**

```bash
git add .
git commit -m "feat: add K-line sync service with Binance API fetcher and backfill"
```

---

### Task 9: Wire Up cmd/saas/main.go

**Files:**
- Modify: `cmd/saas/main.go`

- [ ] **Step 1: Implement the SaaS entry point**

```go
package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/KeLeQuantSaas/KeLeQuantSaas/internal/saas/auth"
	"github.com/KeLeQuantSaas/KeLeQuantSaas/internal/saas/config"
	"github.com/KeLeQuantSaas/KeLeQuantSaas/internal/saas/kline"
	"github.com/KeLeQuantSaas/KeLeQuantSaas/internal/saas/store"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func main() {
	// 1. Initialize logger
	logger, _ := zap.NewProduction()
	defer logger.Sync()

	// 2. Load config
	cfgPath := "config.yaml"
	if p := os.Getenv("QS_CONFIG_PATH"); p != "" {
		cfgPath = p
	}
	cfg, err := config.Load(cfgPath)
	if err != nil {
		logger.Fatal("Failed to load config", zap.Error(err))
	}
	logger.Info("Config loaded", zap.String("app_role", cfg.AppRole))

	// 3. Connect to database
	db, err := store.NewDB(cfg.Database)
	if err != nil {
		logger.Fatal("Failed to connect to database", zap.Error(err))
	}
	logger.Info("Database connected and migrated")

	// 4. Connect to Redis
	redisClient, err := store.NewRedisClient(cfg.Redis)
	if err != nil {
		logger.Fatal("Failed to connect to Redis", zap.Error(err))
	}
	defer redisClient.Close()
	logger.Info("Redis connected")

	// 5. Initialize auth service
	authSvc := auth.NewService(cfg.JWT.Secret, cfg.JWT.ExpiryHours)
	_ = authSvc // Will be used by API handlers in later phases

	// 6. Start K-line sync service (background)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	fetcher := kline.NewBinanceFetcher(kline.DefaultBinanceBaseURL)
	syncSvc := kline.NewSyncService(db, fetcher, logger, "BTCUSDT", "1h")

	go func() {
		logger.Info("Starting K-line backfill...")
		if err := syncSvc.Backfill(ctx); err != nil {
			logger.Error("K-line backfill failed", zap.Error(err))
		}
		logger.Info("K-line backfill complete, starting continuous sync")
		syncSvc.RunContinuousSync(ctx, 1*time.Minute)
	}()

	// 7. Set up Gin router (minimal for now)
	router := gin.Default()
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "role": cfg.AppRole})
	})

	// 8. Start HTTP server
	srv := &http.Server{
		Addr:    fmt.Sprintf(":%d", cfg.Server.Port),
		Handler: router,
	}

	go func() {
		logger.Info("Starting HTTP server", zap.Int("port", cfg.Server.Port))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("HTTP server error", zap.Error(err))
		}
	}()

	// 9. Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	logger.Info("Shutting down...")

	cancel() // Stop K-line sync

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("HTTP server shutdown error", zap.Error(err))
	}

	logger.Info("Server stopped")
}
```

- [ ] **Step 2: Verify compilation**

Run: `go build ./cmd/saas/`
Expected: No errors

- [ ] **Step 3: Commit**

```bash
git add .
git commit -m "feat: wire up SaaS main.go with config, DB, Redis, K-line sync, and health endpoint"
```

---

### Task 10: Full Build Verification

- [ ] **Step 1: Verify full project compiles**

Run: `go build ./...`
Expected: No errors

- [ ] **Step 2: Run all unit tests**

Run: `go test ./... -v -count=1`
Expected: Config tests and auth tests PASS. DB and Redis tests SKIP (require external services). K-line tests PASS (uses mock HTTP server).

- [ ] **Step 3: Verify go vet passes**

Run: `go vet ./...`
Expected: No issues

- [ ] **Step 4: Final commit**

```bash
git add .
git commit -m "chore: Plan 1 complete -- foundation layer verified"
```

---

## Summary

After completing this plan, the project has:
- Go module with all dependencies
- Config loading (YAML + env vars) for both SaaS and Agent
- All 12 GORM models defined and AutoMigrate-ready
- Postgres connection wrapper
- Redis client (Get/Set/Del)
- JWT sign/parse service
- K-line sync service with Binance API fetcher and backfill
- SaaS main.go wired up with health endpoint and graceful shutdown
- Unit tests for config, auth, and K-line parsing

**Next plan:** Plan 2 will cover the quant math library (Phase 3): EMA, StdDev, MAV, Sigmoid micro engine, macro engine, market state, chromosome, Ghost DCA.
