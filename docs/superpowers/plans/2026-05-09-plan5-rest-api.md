# Plan 5: REST API Routes (Phase 9) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Implement all REST API routes, middleware (JWT auth, role gating), and update cmd/saas/main.go to wire everything together with the cron scheduler, WebSocket hub, and instance manager.

**Architecture:** Gin router with middleware chain. Handlers are thin -- they validate input, call service layer (instance.Manager, auth.Service, DB queries), and return JSON. JWT middleware extracts claims and sets them in Gin context. Role middleware checks app_role for lab-only routes.

**Tech Stack:** Gin, GORM, golang-jwt, bcrypt (for password hashing), zap

**Spec reference:** `docs/superpowers/specs/2026-05-09-quantsaas-design.md` section 9

---

## File Structure

```
internal/saas/
├── api/
│   ├── middleware.go          # JWT auth middleware + role gate middleware
│   ├── middleware_test.go     # Middleware tests
│   ├── handler_auth.go        # Register + Login handlers
│   ├── handler_auth_test.go   # Auth handler tests
│   ├── handler_instance.go    # Instance CRUD + start/stop handlers
│   ├── handler_strategy.go    # Strategy template listing
│   ├── handler_dashboard.go   # Dashboard overview data
│   ├── handler_evolution.go   # Evolution task + genome handlers
│   ├── handler_agent.go       # Agent status handler
│   └── routes.go              # Route registration
├── auth/
│   └── service.go             # (existing -- add Register/Login user methods)
cmd/saas/
└── main.go                    # Updated to wire all components
```

---

### Task 1: Password Hashing + User Auth Methods

**Files:**
- Modify: `internal/saas/auth/service.go` (add user registration/login)
- Create: `internal/saas/auth/service_user_test.go`

Add `golang.org/x/crypto/bcrypt` dependency and user management methods.

- [ ] **Step 1: Write tests**

Tests:
- TestHashAndVerifyPassword: hash a password, verify it matches
- TestRegisterUser: register a new user in DB, verify record created
- TestLoginUser: register then login, verify JWT returned
- TestLoginUser_WrongPassword: login with wrong password, expect error
- TestRegisterUser_DuplicateEmail: register same email twice, expect error

These need DB, so gate with TEST_DB env var.

- [ ] **Step 2: Implement user methods on auth.Service**

Add to Service: a `db *gorm.DB` field (update NewService to accept it).
Methods:
- `HashPassword(password string) (string, error)` -- bcrypt hash
- `VerifyPassword(hash, password string) error` -- bcrypt compare
- `RegisterUser(email, password string) (*store.User, error)` -- create user in DB
- `LoginUser(email, password string) (string, *store.User, error)` -- verify creds, return JWT + user

Update NewService signature: `NewService(secret string, expiryHours int, db *gorm.DB)`. The db param is optional (nil for tests that don't need it).

- [ ] **Step 3: Run tests and fix**

Run: `go test ./internal/saas/auth/ -v -count=1`

- [ ] **Step 4: Commit**

```bash
git add . && git commit -m "feat(auth): add user registration and login with bcrypt password hashing"
```

---

### Task 2: JWT Middleware + Role Gate

**Files:**
- Create: `internal/saas/api/middleware.go`
- Create: `internal/saas/api/middleware_test.go`

- [ ] **Step 1: Write tests**

Tests:
- TestJWTMiddleware_ValidToken: request with valid JWT in Authorization header, handler receives userID in context
- TestJWTMiddleware_MissingToken: request without JWT, returns 401
- TestJWTMiddleware_InvalidToken: request with bad JWT, returns 401
- TestRoleGateMiddleware_Allowed: app_role=dev allows lab routes
- TestRoleGateMiddleware_Blocked: app_role=saas blocks lab routes with 403

- [ ] **Step 2: Implement middleware.go**

```go
func JWTMiddleware(authSvc *auth.Service) gin.HandlerFunc
// Extracts Bearer token from Authorization header
// Parses token via authSvc.ParseToken
// Sets "userID" and "userRole" in gin.Context
// Returns 401 on failure

func RoleGate(allowedRoles ...string) gin.HandlerFunc
// Reads app_role from config (passed via closure or context)
// Returns 403 if current role not in allowedRoles

func GetUserID(c *gin.Context) uint
// Helper to extract userID from context
```

- [ ] **Step 3: Run tests**

Run: `go test ./internal/saas/api/ -v -count=1`

- [ ] **Step 4: Commit**

```bash
git add . && git commit -m "feat(api): add JWT auth middleware and role gate"
```

---

### Task 3: Auth Handlers (Register + Login)

**Files:**
- Create: `internal/saas/api/handler_auth.go`
- Create: `internal/saas/api/handler_auth_test.go`

- [ ] **Step 1: Write tests**

Use httptest + gin test mode. Tests:
- TestRegisterHandler_Success: POST /api/v1/auth/register with valid email+password, expect 201 + user data
- TestLoginHandler_Success: register then login, expect 200 + token
- TestLoginHandler_WrongPassword: expect 401

- [ ] **Step 2: Implement handler_auth.go**

```go
type AuthHandler struct {
    authSvc *auth.Service
}

func NewAuthHandler(authSvc *auth.Service) *AuthHandler

// POST /api/v1/auth/register
func (h *AuthHandler) Register(c *gin.Context)
// Input: {"email": "...", "password": "..."}
// Creates user via authSvc.RegisterUser
// Returns 201 + user JSON

// POST /api/v1/auth/login
func (h *AuthHandler) Login(c *gin.Context)
// Input: {"email": "...", "password": "..."}
// Authenticates via authSvc.LoginUser
// Returns 200 + {"token": "...", "user": {...}}

// GET /api/v1/auth/me
func (h *AuthHandler) Me(c *gin.Context)
// Reads userID from context (set by JWT middleware)
// Loads user from DB
// Returns 200 + user JSON
```

- [ ] **Step 3: Run tests**

- [ ] **Step 4: Commit**

```bash
git add . && git commit -m "feat(api): add auth handlers (register, login, me)"
```

---

### Task 4: Instance + Strategy + Dashboard + Agent Handlers

**Files:**
- Create: `internal/saas/api/handler_instance.go`
- Create: `internal/saas/api/handler_strategy.go`
- Create: `internal/saas/api/handler_dashboard.go`
- Create: `internal/saas/api/handler_agent.go`
- Create: `internal/saas/api/handler_evolution.go`

These are thin handlers that call existing service methods.

- [ ] **Step 1: Implement handler_instance.go**

```go
type InstanceHandler struct {
    manager *instance.Manager
    db      *gorm.DB
}

// GET /api/v1/instances -- list user's instances
// POST /api/v1/instances -- create instance
// POST /api/v1/instances/:id/start -- start instance
// POST /api/v1/instances/:id/stop -- stop instance
// DELETE /api/v1/instances/:id -- delete instance
// GET /api/v1/instances/:id/lots -- list instance lots
// GET /api/v1/instances/:id/trades -- list instance trades
```

- [ ] **Step 2: Implement handler_strategy.go**

```go
type StrategyHandler struct {
    db *gorm.DB
}

// GET /api/v1/strategies -- list all strategy templates
// GET /api/v1/strategies/:id -- get strategy template details
```

- [ ] **Step 3: Implement handler_dashboard.go**

```go
type DashboardHandler struct {
    db *gorm.DB
}

// GET /api/v1/dashboard -- account overview (total equity, instance count, etc.)
```

- [ ] **Step 4: Implement handler_agent.go**

```go
type AgentHandler struct {
    hub *ws.Hub
}

// GET /api/v1/agents/status -- returns agent connection status
```

- [ ] **Step 5: Implement handler_evolution.go**

```go
type EvolutionHandler struct {
    db *gorm.DB
}

// POST /api/v1/evolution/tasks -- create evolution task (lab/dev only)
// GET /api/v1/evolution/tasks -- list evolution tasks
// POST /api/v1/evolution/tasks/:id/promote -- promote challenger to champion
// GET /api/v1/genome/champion -- get current champion
// GET /api/v1/genome/challengers -- list challengers
```

- [ ] **Step 6: Verify compilation**

Run: `go build ./internal/saas/api/...`

- [ ] **Step 7: Commit**

```bash
git add . && git commit -m "feat(api): add instance, strategy, dashboard, agent, and evolution handlers"
```

---

### Task 5: Route Registration

**Files:**
- Create: `internal/saas/api/routes.go`

- [ ] **Step 1: Implement routes.go**

```go
type RouterConfig struct {
    AuthSvc     *auth.Service
    Manager     *instance.Manager
    Hub         *ws.Hub
    DB          *gorm.DB
    AppRole     string
    Logger      *zap.Logger
}

func SetupRoutes(router *gin.Engine, cfg RouterConfig)
```

Route structure:
```
Public:
  POST /api/v1/auth/register
  POST /api/v1/auth/login

JWT-protected:
  GET  /api/v1/auth/me
  GET  /api/v1/strategies
  GET  /api/v1/strategies/:id
  GET  /api/v1/instances
  POST /api/v1/instances
  POST /api/v1/instances/:id/start
  POST /api/v1/instances/:id/stop
  DELETE /api/v1/instances/:id
  GET  /api/v1/instances/:id/lots
  GET  /api/v1/instances/:id/trades
  GET  /api/v1/dashboard
  GET  /api/v1/agents/status

JWT + lab/dev role:
  POST /api/v1/evolution/tasks
  GET  /api/v1/evolution/tasks
  POST /api/v1/evolution/tasks/:id/promote
  GET  /api/v1/genome/champion
  GET  /api/v1/genome/challengers

WebSocket:
  GET /ws/agent  (handled by Hub.HandleConnection)
```

- [ ] **Step 2: Verify compilation**

Run: `go build ./internal/saas/api/...`

- [ ] **Step 3: Commit**

```bash
git add . && git commit -m "feat(api): add route registration with middleware chain"
```

---

### Task 6: Update cmd/saas/main.go

**Files:**
- Modify: `cmd/saas/main.go`

Wire everything together: config -> DB -> Redis -> auth -> Hub -> Manager -> Cron -> API routes -> server.

- [ ] **Step 1: Update main.go**

Add to the existing main.go:
- Initialize Hub with auth service and DB
- Initialize Instance Manager with DB, Hub, logger
- Initialize Cron Scheduler and start it
- Call api.SetupRoutes with all dependencies
- In shutdown: stop cron, close WS hub

- [ ] **Step 2: Verify compilation**

Run: `go build ./cmd/saas/`

- [ ] **Step 3: Commit**

```bash
git add . && git commit -m "feat: wire up all components in SaaS main.go (API, WS, cron, instance manager)"
```

---

### Task 7: Full Build Verification

- [ ] **Step 1: Build**

Run: `go build ./...`

- [ ] **Step 2: Test**

Run: `go test ./... -count=1 -timeout 120s`

- [ ] **Step 3: Vet**

Run: `go vet ./...`

- [ ] **Step 4: Commit**

```bash
git add . && git commit -m "chore: Plan 5 complete -- REST API routes verified"
```

---

## Summary

After completing this plan:
- Full REST API with 20+ endpoints
- JWT authentication middleware + role gating
- User registration/login with bcrypt
- Instance CRUD + start/stop
- Strategy template listing
- Dashboard overview
- Evolution task management + gene promotion
- Agent connection status
- WebSocket route for Agent
- Everything wired in main.go with graceful shutdown

**Next plan:** Plan 6 covers the React frontend (Phase 12).
