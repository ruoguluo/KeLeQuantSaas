package ws

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/KeLeQuantSaas/KeLeQuantSaas/internal/saas/auth"
)

func init() {
	gin.SetMode(gin.TestMode)
}

// newTestHub creates a Hub with nil DB and a nop logger, suitable for
// connection-lifecycle tests that don't exercise database paths.
func newTestHub(authSvc *auth.Service) *Hub {
	logger, _ := zap.NewDevelopment()
	hub := NewHub(authSvc, nil, logger)
	return hub
}

// newTestServer creates an httptest.Server backed by a Gin engine that routes
// GET /ws/agent to the hub's HandleConnection.
func newTestServer(hub *Hub) *httptest.Server {
	r := gin.New()
	r.GET("/ws/agent", hub.HandleConnection)
	return httptest.NewServer(r)
}

// dialWS dials the test server's /ws/agent endpoint, returning the connection.
func dialWS(t *testing.T, server *httptest.Server) *websocket.Conn {
	t.Helper()
	wsURL := "ws" + strings.TrimPrefix(server.URL, "http") + "/ws/agent"
	dialer := websocket.Dialer{}
	conn, resp, err := dialer.Dial(wsURL, nil)
	require.NoError(t, err)
	if resp != nil && resp.Body != nil {
		resp.Body.Close()
	}
	return conn
}

// authenticate performs the auth handshake and returns the AuthResultPayload.
func authenticate(t *testing.T, conn *websocket.Conn, token string) AuthResultPayload {
	t.Helper()
	payload, err := json.Marshal(AuthPayload{Token: token})
	require.NoError(t, err)

	env := Envelope{Type: TypeAuth, Payload: payload}
	require.NoError(t, conn.WriteJSON(env))

	var resp Envelope
	require.NoError(t, conn.ReadJSON(&resp))
	assert.Equal(t, TypeAuthResult, resp.Type)

	var result AuthResultPayload
	require.NoError(t, json.Unmarshal(resp.Payload, &result))
	return result
}

func TestHub_RegisterAndSend(t *testing.T) {
	authSvc := auth.NewService("test-secret-key", 1)
	hub := newTestHub(authSvc)
	server := newTestServer(hub)
	defer server.Close()

	// Sign a token for user 42
	token, err := authSvc.SignToken(42, "user")
	require.NoError(t, err)

	// Connect and authenticate
	conn := dialWS(t, server)
	defer conn.Close()

	result := authenticate(t, conn, token)
	assert.True(t, result.Success)
	assert.Equal(t, uint(42), result.UserID)
	assert.Empty(t, result.Error)

	// Allow the hub goroutine to register the connection
	time.Sleep(50 * time.Millisecond)

	// Verify IsConnected
	assert.True(t, hub.IsConnected(42))

	// SendToAgent should deliver a command envelope to the client
	cmd := TradeCommand{
		ClientOrderID: "order-001",
		Action:        "BUY",
		Engine:        "MACRO",
		Symbol:        "BTCUSDT",
		AmountUSDT:    "100.0",
		LotType:       "DEAD_STACK",
	}
	require.NoError(t, hub.SendToAgent(42, cmd))

	// Read the command envelope on the client side
	var cmdEnv Envelope
	require.NoError(t, conn.ReadJSON(&cmdEnv))
	assert.Equal(t, TypeCommand, cmdEnv.Type)

	var received TradeCommand
	require.NoError(t, json.Unmarshal(cmdEnv.Payload, &received))
	assert.Equal(t, "order-001", received.ClientOrderID)
	assert.Equal(t, "BUY", received.Action)
	assert.Equal(t, "MACRO", received.Engine)
	assert.Equal(t, "BTCUSDT", received.Symbol)
}

func TestHub_AuthTimeout(t *testing.T) {
	authSvc := auth.NewService("test-secret-key", 1)
	hub := newTestHub(authSvc)
	// Use a very short auth timeout for the test
	hub.authTimeout = 500 * time.Millisecond

	server := newTestServer(hub)
	defer server.Close()

	conn := dialWS(t, server)
	defer conn.Close()

	// Don't send auth -- just wait and try to read.
	// The server should close the connection after the timeout.
	_ = conn.SetReadDeadline(time.Now().Add(3 * time.Second))
	_, _, err := conn.ReadMessage()
	assert.Error(t, err, "expected connection to be closed due to auth timeout")
}

func TestHub_IsConnected(t *testing.T) {
	authSvc := auth.NewService("test-secret-key", 1)
	hub := newTestHub(authSvc)
	server := newTestServer(hub)
	defer server.Close()

	// Not connected initially
	assert.False(t, hub.IsConnected(99))

	// Sign a token for user 99
	token, err := authSvc.SignToken(99, "user")
	require.NoError(t, err)

	conn := dialWS(t, server)

	result := authenticate(t, conn, token)
	require.True(t, result.Success)

	// Allow registration
	time.Sleep(50 * time.Millisecond)

	assert.True(t, hub.IsConnected(99))

	// Close the client connection
	conn.Close()

	// Allow server to detect disconnect
	time.Sleep(100 * time.Millisecond)

	assert.False(t, hub.IsConnected(99))
}

func TestHub_SendToAgent_NotConnected(t *testing.T) {
	authSvc := auth.NewService("test-secret-key", 1)
	hub := newTestHub(authSvc)

	err := hub.SendToAgent(999, TradeCommand{ClientOrderID: "x"})
	assert.ErrorIs(t, err, ErrNotConnected)
}

func TestHub_Heartbeat(t *testing.T) {
	authSvc := auth.NewService("test-secret-key", 1)
	hub := newTestHub(authSvc)
	server := newTestServer(hub)
	defer server.Close()

	token, err := authSvc.SignToken(55, "user")
	require.NoError(t, err)

	conn := dialWS(t, server)
	defer conn.Close()

	result := authenticate(t, conn, token)
	require.True(t, result.Success)

	// Allow the hub to enter message loop
	time.Sleep(50 * time.Millisecond)

	// Send heartbeat
	hbEnv := Envelope{Type: TypeHeartbeat}
	require.NoError(t, conn.WriteJSON(hbEnv))

	// Should receive heartbeat_ack
	var ackEnv Envelope
	_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	require.NoError(t, conn.ReadJSON(&ackEnv))
	assert.Equal(t, TypeHeartbeatAck, ackEnv.Type)
}

func TestHub_AuthFailure(t *testing.T) {
	authSvc := auth.NewService("test-secret-key", 1)
	hub := newTestHub(authSvc)
	server := newTestServer(hub)
	defer server.Close()

	conn := dialWS(t, server)
	defer conn.Close()

	// Send an invalid token
	result := authenticate(t, conn, "invalid.jwt.token")
	assert.False(t, result.Success)
	assert.NotEmpty(t, result.Error)

	// Server should close the connection after failed auth
	_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))

	// Give the server time to close after sending auth_result
	time.Sleep(100 * time.Millisecond)

	_, _, err := conn.ReadMessage()
	assert.Error(t, err, "expected connection closed after auth failure")
}

func TestHub_WrongFirstMessage(t *testing.T) {
	authSvc := auth.NewService("test-secret-key", 1)
	hub := newTestHub(authSvc)
	server := newTestServer(hub)
	defer server.Close()

	conn := dialWS(t, server)
	defer conn.Close()

	// Send a non-auth message as first message
	env := Envelope{Type: TypeHeartbeat}
	require.NoError(t, conn.WriteJSON(env))

	// Should get auth_result with failure
	var resp Envelope
	_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	require.NoError(t, conn.ReadJSON(&resp))
	assert.Equal(t, TypeAuthResult, resp.Type)

	var result AuthResultPayload
	require.NoError(t, json.Unmarshal(resp.Payload, &result))
	assert.False(t, result.Success)
	assert.Contains(t, result.Error, "expected auth message")
}

// httpHandler adapts a http.Handler for httptest.NewServer convenience.
// Not needed since gin.Engine implements http.Handler, but kept for reference.
var _ http.Handler = &gin.Engine{}
