# Plan 4: Live Trading (Phases 6-8) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Implement instance lifecycle management, cron tick driver (calling Step()), WebSocket hub for Agent communication, and the LocalAgent binary that executes trades on Binance.

**Architecture:** Instance manager handles CRUD + state machine. Cron scheduler invokes Tick() per RUNNING instance. Tick() builds StrategyInput, calls Step(), translates output to TradeCommands, dispatches via WebSocket Hub. Agent receives commands, executes on Binance, reports back.

**Tech Stack:** Go, Gin, GORM, gorilla/websocket, robfig/cron, zap, Binance REST API

**Spec reference:** `docs/superpowers/specs/2026-05-09-quantsaas-design.md` sections 8-9

---

## File Structure

```
internal/
├── saas/
│   ├── instance/
│   │   ├── manager.go          # Instance CRUD + Tick() logic
│   │   └── manager_test.go     # Tick logic tests (mock DB)
│   ├── ws/
│   │   ├── types.go            # Message types (auth, command, delta_report, etc.)
│   │   ├── hub.go              # WebSocket hub (connection registry, send/receive)
│   │   └── hub_test.go         # Hub tests
│   └── cron/
│       └── scheduler.go        # Cron scheduler (scans RUNNING instances)
├── agent/
│   ├── exchange/
│   │   └── binance.go          # Binance REST API client (PlaceOrder, GetBalances)
│   └── ws/
│       └── client.go           # Agent WebSocket client (connect, auth, message loop)
└── cmd/
    └── agent/
        └── main.go             # Agent entry point (updated from placeholder)
```

---

### Task 1: WebSocket Message Types

**Files:**
- Create: `internal/saas/ws/types.go`

Define all message types for the WebSocket protocol between SaaS and Agent.

- [ ] **Step 1: Create types.go**

```go
package ws

import "encoding/json"

// Message type constants
const (
	MsgTypeAuth         = "auth"
	MsgTypeAuthResult   = "auth_result"
	MsgTypeHeartbeat    = "heartbeat"
	MsgTypeHeartbeatAck = "heartbeat_ack"
	MsgTypeCommand      = "command"
	MsgTypeCommandAck   = "command_ack"
	MsgTypeDeltaReport  = "delta_report"
	MsgTypeReportAck    = "report_ack"
)

// Envelope is the top-level WebSocket message structure.
type Envelope struct {
	Type    string          `json:"type"`
	Payload json.RawMessage `json:"payload,omitempty"`
}

// AuthPayload is sent by Agent immediately after connection.
type AuthPayload struct {
	Token string `json:"token"`
}

// AuthResultPayload is sent by SaaS after JWT verification.
type AuthResultPayload struct {
	Success bool   `json:"success"`
	UserID  uint   `json:"user_id,omitempty"`
	Error   string `json:"error,omitempty"`
}

// TradeCommand is sent from SaaS to Agent to execute a trade.
type TradeCommand struct {
	ClientOrderID string `json:"client_order_id"`
	Action        string `json:"action"`      // BUY | SELL
	Engine        string `json:"engine"`       // MACRO | MICRO
	Symbol        string `json:"symbol"`
	AmountUSDT    string `json:"amount_usdt"`  // For BUY
	QtyAsset      string `json:"qty_asset"`    // For SELL
	LotType       string `json:"lot_type"`     // DEAD_STACK | FLOATING
}

// CommandAckPayload is sent by Agent immediately upon receiving a command.
type CommandAckPayload struct {
	ClientOrderID string `json:"client_order_id"`
	Received      bool   `json:"received"`
}

// BalanceInfo holds one asset's balance as reported by the exchange.
type BalanceInfo struct {
	Asset     string `json:"asset"`
	Available string `json:"available"`
	Locked    string `json:"locked"`
}

// ExecutionInfo holds trade execution details from the exchange.
type ExecutionInfo struct {
	ClientOrderID string  `json:"client_order_id"`
	FilledQty     float64 `json:"filled_qty"`
	FilledPrice   float64 `json:"filled_price"`
	Fee           float64 `json:"fee"`
	Status        string  `json:"status"` // filled | failed
}

// DeltaReportPayload is sent by Agent after trade execution or on reconnect.
type DeltaReportPayload struct {
	ClientOrderID string        `json:"client_order_id,omitempty"` // Empty on reconnect snapshot
	Execution     *ExecutionInfo `json:"execution,omitempty"`
	Balances      []BalanceInfo  `json:"balances"`
}

// ReportAckPayload is sent by SaaS after processing a DeltaReport.
type ReportAckPayload struct {
	ClientOrderID string `json:"client_order_id,omitempty"`
	Success       bool   `json:"success"`
}
```

- [ ] **Step 2: Verify compilation**

Run: `go build ./internal/saas/ws/...`

- [ ] **Step 3: Commit**

```bash
git add . && git commit -m "feat(ws): add WebSocket message types for SaaS-Agent protocol"
```

---

### Task 2: WebSocket Hub

**Files:**
- Create: `internal/saas/ws/hub.go`
- Create: `internal/saas/ws/hub_test.go`

The Hub manages Agent connections, dispatches commands, and processes reports.

- [ ] **Step 1: Write hub_test.go**

Test the Hub's core logic (connection registration, send, auth timeout). Use gorilla/websocket's test helpers.

Tests:
- TestHub_RegisterAndSend: Register a mock connection, send a command, verify it's received
- TestHub_UnregisterOnDisconnect: Register then unregister, verify IsConnected returns false
- TestHub_AuthTimeout: Connect without sending auth within timeout, connection should be closed

- [ ] **Step 2: Implement hub.go**

Hub struct holds: sync.Map of userID -> *AgentConn, auth service reference, logger, DB reference.

Key methods:
- `NewHub(authSvc, db, logger)` constructor
- `HandleConnection(c *gin.Context)` -- WebSocket upgrade, 10s auth timeout, message loop
- `SendToAgent(userID uint, cmd TradeCommand) error` -- send command to connected agent
- `IsConnected(userID uint) bool` -- check if agent is online
- `processMessage(conn, envelope)` -- route by message type
- `processDeltaReport(userID, report)` -- update SpotExecution, PortfolioState, write TradeRecord and AuditLog

The Hub must:
- Upgrade HTTP to WebSocket via gorilla/websocket
- Wait 10s for auth message, close if timeout
- Verify JWT via auth.Service
- Register connection in sync.Map
- Handle heartbeat (respond with heartbeat_ack)
- Handle delta_report (process and respond with report_ack)
- Clean up on disconnect

- [ ] **Step 3: Run tests**

Run: `go test ./internal/saas/ws/ -v -count=1`

- [ ] **Step 4: Commit**

```bash
git add . && git commit -m "feat(ws): add WebSocket hub with auth, heartbeat, and delta report handling"
```

---

### Task 3: Instance Manager + Tick

**Files:**
- Create: `internal/saas/instance/manager.go`
- Create: `internal/saas/instance/manager_test.go`

- [ ] **Step 1: Write manager_test.go**

Tests (using a mock or in-memory approach -- no real DB needed):
- TestTick_SkipsSameBar: If LastProcessedBarTime equals the latest bar's time, Tick should be a no-op
- TestTick_BuildsCorrectInput: Verify StrategyInput is constructed properly from DB state

- [ ] **Step 2: Implement manager.go**

Manager struct holds: db, wsHub, logger, kline fetcher reference.

Key methods:
- `NewManager(db, hub, logger)` constructor
- `CreateInstance(userID, templateID, name, symbol, initialUSDT)` -- create instance + PortfolioState + RuntimeState records
- `StartInstance(instanceID)` -- set status RUNNING
- `StopInstance(instanceID)` -- set status STOPPED
- `DeleteInstance(instanceID)` -- soft delete
- `Tick(ctx, instance)` -- the core live trading loop for one instance:
  1. Fetch latest K-lines from DB (not from exchange -- kline sync service handles that)
  2. Get latest completed bar's OpenTime. If <= PortfolioState.LastProcessedBarTime, skip (idempotent)
  3. Load PortfolioState and RuntimeState from DB
  4. Load champion params (from GeneRecord where Role=champion, or default)
  5. Build StrategyInput from closes + portfolio
  6. Call sigmoid_btc.Step()
  7. Persist RuntimeState
  8. Process release intents (update lot types in DB, write AuditLog)
  9. Translate MacroOrder/MicroOrder to TradeCommands
  10. Write pending SpotExecution records
  11. Send TradeCommands via WebSocket Hub
  12. Update LastProcessedBarTime

- [ ] **Step 3: Run tests**

Run: `go test ./internal/saas/instance/ -v -count=1`

- [ ] **Step 4: Commit**

```bash
git add . && git commit -m "feat(instance): add instance manager with Tick() live trading loop"
```

---

### Task 4: Cron Scheduler

**Files:**
- Create: `internal/saas/cron/scheduler.go`

- [ ] **Step 1: Implement scheduler.go**

```go
package cron

import (
	"context"
	"sync"

	"github.com/KeLeQuantSaas/KeLeQuantSaas/internal/saas/instance"
	"github.com/KeLeQuantSaas/KeLeQuantSaas/internal/saas/store"
	"github.com/robfig/cron/v3"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// Scheduler drives periodic instance ticks.
type Scheduler struct {
	cron    *cron.Cron
	db      *gorm.DB
	manager *instance.Manager
	logger  *zap.Logger
}

// NewScheduler creates a cron scheduler.
func NewScheduler(db *gorm.DB, manager *instance.Manager, logger *zap.Logger) *Scheduler {
	return &Scheduler{
		cron:    cron.New(),
		db:      db,
		manager: manager,
		logger:  logger,
	}
}

// Start begins the cron job (every minute).
func (s *Scheduler) Start() {
	s.cron.AddFunc("@every 1m", func() {
		s.scanAndTick()
	})
	s.cron.Start()
	s.logger.Info("Cron scheduler started (every 1m)")
}

// Stop gracefully stops the cron scheduler.
func (s *Scheduler) Stop() context.Context {
	return s.cron.Stop()
}

func (s *Scheduler) scanAndTick() {
	var instances []store.StrategyInstance
	if err := s.db.Where("status = ?", "RUNNING").Find(&instances).Error; err != nil {
		s.logger.Error("Failed to scan running instances", zap.Error(err))
		return
	}

	if len(instances) == 0 {
		return
	}

	ctx := context.Background()
	var wg sync.WaitGroup

	for _, inst := range instances {
		wg.Add(1)
		go func(i store.StrategyInstance) {
			defer wg.Done()
			if err := s.manager.Tick(ctx, &i); err != nil {
				s.logger.Error("Instance tick failed",
					zap.Uint("instance_id", i.ID),
					zap.Error(err))
			}
		}(inst)
	}

	wg.Wait()
}
```

- [ ] **Step 2: Verify compilation**

Run: `go build ./internal/saas/cron/...`

- [ ] **Step 3: Commit**

```bash
git add . && git commit -m "feat(cron): add scheduler that scans RUNNING instances every minute"
```

---

### Task 5: Binance Exchange Client

**Files:**
- Create: `internal/agent/exchange/binance.go`

- [ ] **Step 1: Implement binance.go**

A minimal Binance REST API client for spot trading. Only two operations needed:

```go
package exchange

// BinanceClient handles Binance spot trading API calls.
type BinanceClient struct { ... }

// NewBinanceClient creates a client with API credentials.
func NewBinanceClient(apiKey, secretKey string, sandbox bool) *BinanceClient

// PlaceOrder executes a market order on Binance.
// For BUY: uses quoteOrderQty (spend X USDT)
// For SELL: uses quantity (sell X BTC)
func (c *BinanceClient) PlaceOrder(cmd TradeCommand) (*ExecutionResult, error)

// GetBalances returns all asset balances.
func (c *BinanceClient) GetBalances() ([]Balance, error)
```

The client must:
- Sign requests with HMAC-SHA256 (Binance v3 API requires signature)
- Use `POST /api/v3/order` for placing orders
- Use `GET /api/v3/account` for balances
- Support sandbox mode (testnet.binance.vision)
- Handle error responses gracefully

Define types: TradeCommand (mirrors ws.TradeCommand), ExecutionResult, Balance.

- [ ] **Step 2: Verify compilation**

Run: `go build ./internal/agent/...`

- [ ] **Step 3: Commit**

```bash
git add . && git commit -m "feat(agent): add Binance REST API client for spot order execution"
```

---

### Task 6: Agent WebSocket Client

**Files:**
- Create: `internal/agent/ws/client.go`

- [ ] **Step 1: Implement client.go**

The Agent client manages the WebSocket connection lifecycle:

```go
package ws

// AgentClient manages the WebSocket connection to SaaS.
type AgentClient struct { ... }

// NewAgentClient creates an agent client.
func NewAgentClient(cfg AgentClientConfig) *AgentClient

// Run starts the main connection loop with auto-reconnect.
func (c *AgentClient) Run(ctx context.Context)
```

Connection flow:
1. Login via REST `POST /api/v1/auth/login` to get JWT
2. Connect WebSocket to `ws://saas_url/ws/agent`
3. Send auth message with JWT
4. Wait for auth_result
5. Send initial DeltaReport (current balances, no client_order_id)
6. Enter message loop:
   - Received `command`: send command_ack immediately, then async execute via BinanceClient, send delta_report on completion
   - Received `heartbeat_ack`: ignore
   - Send heartbeat every 30s

Reconnect: exponential backoff (1s, 2s, 4s, ... max 5min).

- [ ] **Step 2: Verify compilation**

Run: `go build ./internal/agent/...`

- [ ] **Step 3: Commit**

```bash
git add . && git commit -m "feat(agent): add WebSocket client with auto-reconnect and trade execution"
```

---

### Task 7: Update cmd/agent/main.go

**Files:**
- Modify: `cmd/agent/main.go`

- [ ] **Step 1: Wire up the Agent entry point**

```go
package main

// Agent main:
// 1. Load config.agent.yaml
// 2. Initialize Binance client
// 3. Initialize WebSocket AgentClient
// 4. Run with graceful shutdown (SIGINT/SIGTERM)
```

- [ ] **Step 2: Verify compilation**

Run: `go build ./cmd/agent/`

- [ ] **Step 3: Commit**

```bash
git add . && git commit -m "feat(agent): wire up Agent main.go with config, Binance client, and WebSocket"
```

---

### Task 8: Full Build Verification

- [ ] **Step 1: Build entire project**

Run: `go build ./...`

- [ ] **Step 2: Run all tests**

Run: `go test ./... -count=1 -timeout 120s`

- [ ] **Step 3: Run go vet**

Run: `go vet ./...`

- [ ] **Step 4: Commit**

```bash
git add . && git commit -m "chore: Plan 4 complete -- live trading infrastructure verified"
```

---

## Summary

After completing this plan:
- **WebSocket types** -- Full message protocol (auth, heartbeat, command, delta_report)
- **WebSocket Hub** -- Connection management, auth, message routing, delta report processing
- **Instance Manager** -- CRUD + Tick() that calls Step() and dispatches TradeCommands
- **Cron Scheduler** -- Scans RUNNING instances every minute
- **Binance Client** -- HMAC-signed REST API for spot orders and balances
- **Agent WS Client** -- Auto-reconnecting WebSocket client with trade execution
- **Agent main.go** -- Wired up entry point

**Next plan:** Plan 5 covers REST API routes and the React frontend.
