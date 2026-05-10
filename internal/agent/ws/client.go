// Package ws implements the Agent-side WebSocket client that connects to the
// SaaS server, authenticates, receives trade commands, and reports back.
package ws

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/gorilla/websocket"
	"go.uber.org/zap"

	"github.com/KeLeQuantSaas/KeLeQuantSaas/internal/agent/exchange"
	ws "github.com/KeLeQuantSaas/KeLeQuantSaas/internal/saas/ws"
)

const (
	heartbeatInterval = 30 * time.Second
	maxBackoff        = 5 * time.Minute
	initialBackoff    = 1 * time.Second
)

// AgentClientConfig holds everything the AgentClient needs to run.
type AgentClientConfig struct {
	SaaSURL  string
	Email    string
	Password string
	Exchange *exchange.BinanceClient
	Logger   *zap.Logger
}

// AgentClient maintains a persistent WebSocket connection to the SaaS server.
type AgentClient struct {
	cfg    AgentClientConfig
	conn   *websocket.Conn
	token  string
	logger *zap.Logger
}

// NewAgentClient creates a new AgentClient.
func NewAgentClient(cfg AgentClientConfig) *AgentClient {
	return &AgentClient{
		cfg:    cfg,
		logger: cfg.Logger.Named("agent-ws"),
	}
}

// Run implements the auto-reconnect loop. It blocks until ctx is cancelled.
func (c *AgentClient) Run(ctx context.Context) {
	backoff := initialBackoff

	for {
		select {
		case <-ctx.Done():
			c.logger.Info("Context cancelled, stopping agent client")
			return
		default:
		}

		err := c.connectAndServe(ctx)
		if err != nil {
			c.logger.Error("Connection lost", zap.Error(err))
		}

		// Clean up any existing connection.
		if c.conn != nil {
			c.conn.Close()
			c.conn = nil
		}

		// Check context before sleeping.
		select {
		case <-ctx.Done():
			return
		case <-time.After(backoff):
		}

		// Exponential backoff.
		backoff *= 2
		if backoff > maxBackoff {
			backoff = maxBackoff
		}
	}
}

// connectAndServe runs a single connection lifecycle: login, connect, auth,
// send initial report, then read loop. Returns an error when the connection
// is lost or an unrecoverable error occurs.
func (c *AgentClient) connectAndServe(ctx context.Context) error {
	// Step 1: Login via REST to get JWT.
	c.logger.Info("Logging in to SaaS", zap.String("url", c.cfg.SaaSURL))
	token, err := c.login()
	if err != nil {
		return fmt.Errorf("login: %w", err)
	}
	c.token = token
	c.logger.Info("Login successful")

	// Step 2: Connect WebSocket.
	wsURL, err := c.buildWSURL()
	if err != nil {
		return fmt.Errorf("build ws url: %w", err)
	}
	c.logger.Info("Connecting WebSocket", zap.String("url", wsURL))

	conn, _, err := websocket.DefaultDialer.DialContext(ctx, wsURL, nil)
	if err != nil {
		return fmt.Errorf("websocket dial: %w", err)
	}
	c.conn = conn

	// Step 3: Send auth message.
	authPayload, _ := json.Marshal(ws.AuthPayload{Token: c.token})
	if err := c.sendEnvelope(ws.TypeAuth, authPayload); err != nil {
		return fmt.Errorf("send auth: %w", err)
	}

	// Step 4: Read auth_result.
	var authEnv ws.Envelope
	if err := c.conn.ReadJSON(&authEnv); err != nil {
		return fmt.Errorf("read auth result: %w", err)
	}
	if authEnv.Type != ws.TypeAuthResult {
		return fmt.Errorf("expected auth_result, got %q", authEnv.Type)
	}
	var authResult ws.AuthResultPayload
	if err := json.Unmarshal(authEnv.Payload, &authResult); err != nil {
		return fmt.Errorf("parse auth result: %w", err)
	}
	if !authResult.Success {
		return fmt.Errorf("auth failed: %s", authResult.Error)
	}
	c.logger.Info("Authenticated", zap.Uint("user_id", authResult.UserID))

	// Step 5: Send initial delta report with current balances.
	if err := c.sendBalanceReport(""); err != nil {
		c.logger.Warn("Failed to send initial balance report", zap.Error(err))
	}

	// Step 6: Start heartbeat goroutine.
	heartCtx, heartCancel := context.WithCancel(ctx)
	defer heartCancel()
	go c.heartbeatLoop(heartCtx)

	// Step 7: Read loop.
	// Reset backoff on successful connection.
	return c.readLoop(ctx)
}

// login performs a REST login and returns the JWT token.
func (c *AgentClient) login() (string, error) {
	loginURL := strings.TrimRight(c.cfg.SaaSURL, "/") + "/api/v1/auth/login"

	body, err := json.Marshal(map[string]string{
		"email":    c.cfg.Email,
		"password": c.cfg.Password,
	})
	if err != nil {
		return "", fmt.Errorf("marshal login body: %w", err)
	}

	resp, err := http.Post(loginURL, "application/json", bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("POST login: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("read login response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("login HTTP %d: %s", resp.StatusCode, string(respBody))
	}

	var result struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(respBody, &result); err != nil {
		return "", fmt.Errorf("parse login response: %w", err)
	}
	if result.Token == "" {
		return "", fmt.Errorf("empty token in login response")
	}
	return result.Token, nil
}

// buildWSURL converts the SaaS HTTP URL to a WebSocket URL.
func (c *AgentClient) buildWSURL() (string, error) {
	u, err := url.Parse(strings.TrimRight(c.cfg.SaaSURL, "/"))
	if err != nil {
		return "", err
	}
	switch u.Scheme {
	case "https":
		u.Scheme = "wss"
	default:
		u.Scheme = "ws"
	}
	u.Path = "/ws/agent"
	return u.String(), nil
}

// readLoop processes incoming messages until the connection drops.
func (c *AgentClient) readLoop(ctx context.Context) error {
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		var env ws.Envelope
		if err := c.conn.ReadJSON(&env); err != nil {
			return fmt.Errorf("read message: %w", err)
		}

		switch env.Type {
		case ws.TypeCommand:
			var cmd ws.TradeCommand
			if err := json.Unmarshal(env.Payload, &cmd); err != nil {
				c.logger.Error("Failed to parse trade command", zap.Error(err))
				continue
			}

			// Send command_ack immediately.
			ackPayload, _ := json.Marshal(ws.CommandAckPayload{
				ClientOrderID: cmd.ClientOrderID,
				Received:      true,
			})
			if err := c.sendEnvelope(ws.TypeCommandAck, ackPayload); err != nil {
				c.logger.Error("Failed to send command_ack", zap.Error(err))
			}

			// Execute the trade asynchronously.
			go c.executeCommand(cmd)

		case ws.TypeHeartbeatAck:
			// Expected response to our heartbeats; nothing to do.

		case ws.TypeReportAck:
			var ack ws.ReportAckPayload
			if err := json.Unmarshal(env.Payload, &ack); err != nil {
				c.logger.Warn("Failed to parse report_ack", zap.Error(err))
				continue
			}
			c.logger.Debug("Report acknowledged",
				zap.String("client_order_id", ack.ClientOrderID),
				zap.Bool("success", ack.Success),
			)

		default:
			c.logger.Warn("Unknown message type", zap.String("type", env.Type))
		}
	}
}

// heartbeatLoop sends heartbeat messages at a regular interval.
func (c *AgentClient) heartbeatLoop(ctx context.Context) {
	ticker := time.NewTicker(heartbeatInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			payload, _ := json.Marshal(map[string]int64{
				"timestamp": time.Now().Unix(),
			})
			if err := c.sendEnvelope(ws.TypeHeartbeat, payload); err != nil {
				c.logger.Warn("Failed to send heartbeat", zap.Error(err))
				return
			}
		}
	}
}

// executeCommand converts a TradeCommand to an exchange order, executes it,
// and sends a delta_report back to the SaaS server.
func (c *AgentClient) executeCommand(cmd ws.TradeCommand) {
	c.logger.Info("Executing trade command",
		zap.String("client_order_id", cmd.ClientOrderID),
		zap.String("action", cmd.Action),
		zap.String("symbol", cmd.Symbol),
	)

	// Convert TradeCommand to OrderRequest.
	var side exchange.OrderSide
	switch strings.ToUpper(cmd.Action) {
	case "BUY":
		side = exchange.SideBuy
	case "SELL":
		side = exchange.SideSell
	default:
		c.logger.Error("Unknown trade action", zap.String("action", cmd.Action))
		return
	}

	req := exchange.OrderRequest{
		Symbol:        cmd.Symbol,
		Side:          side,
		AmountUSDT:    cmd.AmountUSDT,
		QuantityAsset: cmd.QtyAsset,
	}

	result, err := c.cfg.Exchange.PlaceOrder(req)
	if err != nil {
		c.logger.Error("Order execution failed",
			zap.String("client_order_id", cmd.ClientOrderID),
			zap.Error(err),
		)
		// Send a failure delta_report.
		report := ws.DeltaReportPayload{
			ClientOrderID: cmd.ClientOrderID,
			Execution: &ws.ExecutionInfo{
				ClientOrderID: cmd.ClientOrderID,
				Status:        "FAILED",
			},
		}
		payload, _ := json.Marshal(report)
		if sendErr := c.sendEnvelope(ws.TypeDeltaReport, payload); sendErr != nil {
			c.logger.Error("Failed to send failure report", zap.Error(sendErr))
		}
		return
	}

	c.logger.Info("Order executed",
		zap.String("client_order_id", cmd.ClientOrderID),
		zap.String("status", result.Status),
		zap.Float64("filled_qty", result.FilledQty),
		zap.Float64("filled_price", result.FilledPrice),
	)

	// Fetch current balances.
	balances, err := c.cfg.Exchange.GetBalances()
	if err != nil {
		c.logger.Warn("Failed to get balances after order", zap.Error(err))
	}

	report := ws.DeltaReportPayload{
		ClientOrderID: cmd.ClientOrderID,
		Execution: &ws.ExecutionInfo{
			ClientOrderID: cmd.ClientOrderID,
			FilledQty:     result.FilledQty,
			FilledPrice:   result.FilledPrice,
			Fee:           result.Fee,
			Status:        result.Status,
		},
		Balances: convertBalances(balances),
	}

	payload, _ := json.Marshal(report)
	if err := c.sendEnvelope(ws.TypeDeltaReport, payload); err != nil {
		c.logger.Error("Failed to send delta_report", zap.Error(err))
	}
}

// sendBalanceReport sends a delta_report with just the current balances.
func (c *AgentClient) sendBalanceReport(clientOrderID string) error {
	balances, err := c.cfg.Exchange.GetBalances()
	if err != nil {
		return fmt.Errorf("get balances: %w", err)
	}

	report := ws.DeltaReportPayload{
		ClientOrderID: clientOrderID,
		Balances:      convertBalances(balances),
	}
	payload, _ := json.Marshal(report)
	return c.sendEnvelope(ws.TypeDeltaReport, payload)
}

// sendEnvelope writes a typed envelope to the WebSocket connection.
func (c *AgentClient) sendEnvelope(msgType string, payload json.RawMessage) error {
	env := ws.Envelope{
		Type:    msgType,
		Payload: payload,
	}
	return c.conn.WriteJSON(env)
}

// convertBalances converts exchange balances to the shared WS BalanceInfo type.
func convertBalances(balances []exchange.Balance) []ws.BalanceInfo {
	out := make([]ws.BalanceInfo, 0, len(balances))
	for _, b := range balances {
		out = append(out, ws.BalanceInfo{
			Asset:     b.Asset,
			Available: b.Available,
			Locked:    b.Locked,
		})
	}
	return out
}
