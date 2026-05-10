// Package ws defines the WebSocket message protocol between SaaS and Agent.
package ws

import "encoding/json"

// Message type constants used in Envelope.Type.
const (
	TypeAuth         = "auth"
	TypeAuthResult   = "auth_result"
	TypeHeartbeat    = "heartbeat"
	TypeHeartbeatAck = "heartbeat_ack"
	TypeCommand      = "command"
	TypeCommandAck   = "command_ack"
	TypeDeltaReport  = "delta_report"
	TypeReportAck    = "report_ack"
)

// Envelope is the top-level wire format for every WebSocket message.
type Envelope struct {
	Type    string          `json:"type"`
	Payload json.RawMessage `json:"payload"`
}

// AuthPayload is sent by the Agent to authenticate with the SaaS server.
type AuthPayload struct {
	Token string `json:"token"`
}

// AuthResultPayload is the server's response to an auth request.
type AuthResultPayload struct {
	Success bool   `json:"success"`
	UserID  uint   `json:"user_id"`
	Error   string `json:"error,omitempty"`
}

// TradeCommand describes a single trading instruction sent from SaaS to Agent.
type TradeCommand struct {
	ClientOrderID string `json:"client_order_id"`
	Action        string `json:"action"`
	Engine        string `json:"engine"`
	Symbol        string `json:"symbol"`
	AmountUSDT    string `json:"amount_usdt"`
	QtyAsset      string `json:"qty_asset"`
	LotType       string `json:"lot_type"`
}

// CommandAckPayload acknowledges receipt of a TradeCommand.
type CommandAckPayload struct {
	ClientOrderID string `json:"client_order_id"`
	Received      bool   `json:"received"`
}

// BalanceInfo reports a single asset's balance snapshot.
type BalanceInfo struct {
	Asset     string `json:"asset"`
	Available string `json:"available"`
	Locked    string `json:"locked"`
}

// ExecutionInfo reports the execution details of a trade.
type ExecutionInfo struct {
	ClientOrderID string  `json:"client_order_id"`
	FilledQty     float64 `json:"filled_qty"`
	FilledPrice   float64 `json:"filled_price"`
	Fee           float64 `json:"fee"`
	Status        string  `json:"status"`
}

// DeltaReportPayload is sent by the Agent to report execution results and
// balance changes back to the SaaS server.
type DeltaReportPayload struct {
	ClientOrderID string         `json:"client_order_id,omitempty"`
	Execution     *ExecutionInfo `json:"execution,omitempty"`
	Balances      []BalanceInfo  `json:"balances,omitempty"`
}

// ReportAckPayload acknowledges receipt of a DeltaReportPayload.
type ReportAckPayload struct {
	ClientOrderID string `json:"client_order_id,omitempty"`
	Success       bool   `json:"success"`
}
