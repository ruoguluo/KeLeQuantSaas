package ws

import (
	"encoding/json"
	"errors"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/KeLeQuantSaas/KeLeQuantSaas/internal/saas/auth"
	"github.com/KeLeQuantSaas/KeLeQuantSaas/internal/saas/store"
)

// ErrNotConnected is returned when trying to send to an agent that has no
// active WebSocket connection.
var ErrNotConnected = errors.New("agent not connected")

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

// AgentConn represents an authenticated agent WebSocket connection.
type AgentConn struct {
	UserID uint
	Conn   *websocket.Conn
	mu     sync.Mutex
}

// writeJSON marshals v as JSON and writes it to the connection, holding the
// mutex to protect against concurrent writes.
func (ac *AgentConn) writeJSON(v interface{}) error {
	ac.mu.Lock()
	defer ac.mu.Unlock()
	return ac.Conn.WriteJSON(v)
}

// Hub manages WebSocket connections from trading agents.
type Hub struct {
	connections sync.Map // userID (uint) -> *AgentConn
	authSvc     *auth.Service
	db          *gorm.DB
	logger      *zap.Logger
	authTimeout time.Duration
}

// NewHub creates a new WebSocket hub.
func NewHub(authSvc *auth.Service, db *gorm.DB, logger *zap.Logger) *Hub {
	return &Hub{
		authSvc:     authSvc,
		db:          db,
		logger:      logger,
		authTimeout: 10 * time.Second,
	}
}

// HandleConnection is the Gin handler for GET /ws/agent.
func (h *Hub) HandleConnection(c *gin.Context) {
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		h.logger.Error("websocket upgrade failed", zap.Error(err))
		return
	}
	defer conn.Close()

	// --- Phase 1: Authentication ---
	_ = conn.SetReadDeadline(time.Now().Add(h.authTimeout))

	var env Envelope
	if err := conn.ReadJSON(&env); err != nil {
		h.logger.Warn("failed to read auth message", zap.Error(err))
		return
	}

	if env.Type != TypeAuth {
		h.sendAuthResult(conn, false, 0, "expected auth message")
		return
	}

	var authPayload AuthPayload
	if err := json.Unmarshal(env.Payload, &authPayload); err != nil {
		h.sendAuthResult(conn, false, 0, "invalid auth payload")
		return
	}

	claims, err := h.authSvc.ParseToken(authPayload.Token)
	if err != nil {
		h.sendAuthResult(conn, false, 0, "authentication failed: "+err.Error())
		return
	}

	// Auth succeeded
	h.sendAuthResult(conn, true, claims.UserID, "")

	ac := &AgentConn{
		UserID: claims.UserID,
		Conn:   conn,
	}
	h.connections.Store(claims.UserID, ac)
	defer h.connections.Delete(claims.UserID)

	h.logger.Info("agent connected", zap.Uint("user_id", claims.UserID))

	// --- Phase 2: Message loop ---
	// Remove read deadline for normal operation.
	_ = conn.SetReadDeadline(time.Time{})

	for {
		var msg Envelope
		if err := conn.ReadJSON(&msg); err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseNormalClosure) {
				h.logger.Warn("unexpected close", zap.Uint("user_id", claims.UserID), zap.Error(err))
			}
			h.logger.Info("agent disconnected", zap.Uint("user_id", claims.UserID))
			return
		}

		switch msg.Type {
		case TypeHeartbeat:
			ack := Envelope{Type: TypeHeartbeatAck}
			if err := ac.writeJSON(ack); err != nil {
				h.logger.Error("failed to send heartbeat_ack", zap.Error(err))
				return
			}

		case TypeDeltaReport:
			var report DeltaReportPayload
			if err := json.Unmarshal(msg.Payload, &report); err != nil {
				h.logger.Error("invalid delta_report payload", zap.Error(err))
				continue
			}
			h.processDeltaReport(claims.UserID, report)

		case TypeCommandAck:
			var ack CommandAckPayload
			if err := json.Unmarshal(msg.Payload, &ack); err != nil {
				h.logger.Error("invalid command_ack payload", zap.Error(err))
				continue
			}
			h.logger.Info("command_ack received",
				zap.Uint("user_id", claims.UserID),
				zap.String("client_order_id", ack.ClientOrderID),
				zap.Bool("received", ack.Received),
			)

		default:
			h.logger.Warn("unknown message type", zap.String("type", msg.Type))
		}
	}
}

// SendToAgent sends a TradeCommand to the agent identified by userID.
func (h *Hub) SendToAgent(userID uint, cmd TradeCommand) error {
	val, ok := h.connections.Load(userID)
	if !ok {
		return ErrNotConnected
	}
	ac := val.(*AgentConn)

	payload, err := json.Marshal(cmd)
	if err != nil {
		return err
	}

	env := Envelope{
		Type:    TypeCommand,
		Payload: payload,
	}
	return ac.writeJSON(env)
}

// IsConnected returns true if the agent for userID has an active connection.
func (h *Hub) IsConnected(userID uint) bool {
	_, ok := h.connections.Load(userID)
	return ok
}

// sendAuthResult is a helper that writes an auth_result envelope to a raw connection.
func (h *Hub) sendAuthResult(conn *websocket.Conn, success bool, userID uint, errMsg string) {
	payload, _ := json.Marshal(AuthResultPayload{
		Success: success,
		UserID:  userID,
		Error:   errMsg,
	})
	_ = conn.WriteJSON(Envelope{
		Type:    TypeAuthResult,
		Payload: payload,
	})
}

// processDeltaReport handles an incoming DeltaReportPayload from an agent.
func (h *Hub) processDeltaReport(userID uint, report DeltaReportPayload) {
	logger := h.logger.With(zap.Uint("user_id", userID))

	if report.ClientOrderID != "" && report.Execution != nil && h.db != nil {
		// Find the pending SpotExecution
		var exec store.SpotExecution
		if err := h.db.Where("client_order_id = ? AND status = ?", report.ClientOrderID, "pending").First(&exec).Error; err != nil {
			logger.Error("failed to find pending execution",
				zap.String("client_order_id", report.ClientOrderID),
				zap.Error(err),
			)
		} else {
			now := time.Now()
			exec.Status = "filled"
			exec.FilledQty = report.Execution.FilledQty
			exec.FilledPrice = report.Execution.FilledPrice
			exec.Fee = report.Execution.Fee
			exec.FilledAt = &now

			if err := h.db.Save(&exec).Error; err != nil {
				logger.Error("failed to update execution", zap.Error(err))
			}

			// Create TradeRecord
			trade := store.TradeRecord{
				InstanceID:    exec.InstanceID,
				ClientOrderID: exec.ClientOrderID,
				Action:        exec.Action,
				Engine:        exec.Engine,
				Symbol:        exec.Symbol,
				FilledQty:     report.Execution.FilledQty,
				FilledPrice:   report.Execution.FilledPrice,
				Fee:           report.Execution.Fee,
			}
			if err := h.db.Create(&trade).Error; err != nil {
				logger.Error("failed to create trade record", zap.Error(err))
			}

			// Update PortfolioState balances if provided
			h.updateBalances(exec.InstanceID, report.Balances)
		}
	} else if report.ClientOrderID == "" && h.db != nil {
		// Reconnect snapshot: just update balances for all user instances
		// We'd need to resolve instanceID from userID, but for a snapshot
		// we log it and update if we can identify the instance.
		logger.Info("received reconnect balance snapshot",
			zap.Int("balance_count", len(report.Balances)),
		)
	}

	// Always write AuditLog
	if h.db != nil {
		auditPayload, _ := json.Marshal(report)
		audit := store.AuditLog{
			UserID:    userID,
			EventType: "DELTA_REPORT",
			Payload:   auditPayload,
		}
		if err := h.db.Create(&audit).Error; err != nil {
			logger.Error("failed to write audit log", zap.Error(err))
		}
	}

	// Send ReportAck
	h.sendReportAck(userID, report.ClientOrderID, true)
}

// updateBalances updates the PortfolioState for the given instance with balance info.
func (h *Hub) updateBalances(instanceID uint, balances []BalanceInfo) {
	if h.db == nil || len(balances) == 0 {
		return
	}

	var ps store.PortfolioState
	if err := h.db.Where("instance_id = ?", instanceID).First(&ps).Error; err != nil {
		h.logger.Warn("portfolio state not found for balance update",
			zap.Uint("instance_id", instanceID),
			zap.Error(err),
		)
		return
	}

	for _, b := range balances {
		if b.Asset == "USDT" {
			// Parse and update USDT balance
			var avail float64
			if _, err := json.Marshal(b.Available); err == nil {
				// Simple string-to-float via json round-trip
				_ = json.Unmarshal([]byte(b.Available), &avail)
				ps.USDTBalance = avail
			}
		}
	}

	if err := h.db.Save(&ps).Error; err != nil {
		h.logger.Error("failed to update portfolio state", zap.Error(err))
	}
}

// sendReportAck sends a report_ack envelope to the connected agent.
func (h *Hub) sendReportAck(userID uint, clientOrderID string, success bool) {
	val, ok := h.connections.Load(userID)
	if !ok {
		return
	}
	ac := val.(*AgentConn)

	payload, _ := json.Marshal(ReportAckPayload{
		ClientOrderID: clientOrderID,
		Success:       success,
	})
	_ = ac.writeJSON(Envelope{
		Type:    TypeReportAck,
		Payload: payload,
	})
}
