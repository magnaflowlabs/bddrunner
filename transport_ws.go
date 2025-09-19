package main

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/gorilla/websocket"
)

// WebSocketConnection WebSocket connection
type WebSocketConnection struct {
	URL         string
	Connected   bool
	Conn        *websocket.Conn
	MessageChan chan []byte
}

// wsConnectStep WebSocket connection step
func wsConnectStep(ctx *ScenarioContext, params map[string]interface{}) error {
	urlParam, ok := params["url"]
	if !ok {
		return fmt.Errorf("url parameter is required")
	}

	// Parameters already expanded before call, use directly
	wsURL, ok := urlParam.(string)
	if !ok {
		return fmt.Errorf("url parameter must be a string")
	}

	// Parse WebSocket URL
	u, err := url.Parse(wsURL)
	if err != nil {
		return fmt.Errorf("invalid WebSocket URL: %w", err)
	}

	// Establish WebSocket connection
	conn, _, err := websocket.DefaultDialer.Dial(u.String(), nil)
	if err != nil {
		// Check if it's a configuration issue
		if strings.Contains(err.Error(), "no such host") {
			return fmt.Errorf("WebSocket connection failed: unable to connect to server '%s', please check ws_url configuration", wsURL)
		}
		return fmt.Errorf("WebSocket connection failed: %w", err)
	}

	// Create WebSocket connection object
	wsConn := &WebSocketConnection{
		URL:         wsURL,
		Connected:   true,
		Conn:        conn,
		MessageChan: make(chan []byte, 100),
	}

	// Start message listening goroutine
	go wsConn.listenMessages()

	outVar := "ws"
	if v, ok := params["out_var"].(string); ok {
		// Use string value directly, no expression evaluation
		outVar = v
	}

	// Only store in scenario variables, not in global connections
	ctx.SetVar(outVar, wsConn)

	ctx.parent.engine.debugLog("🔌 Connected to WebSocket: %s", wsURL)

	return nil
}

// listenMessages listen for WebSocket messages
func (ws *WebSocketConnection) listenMessages() {
	defer ws.Conn.Close()

	for {
		_, message, err := ws.Conn.ReadMessage()
		if err != nil {
			fmt.Printf("❌ WebSocket read error: %v\n", err)
			break
		}

		// Send message to channel
		select {
		case ws.MessageChan <- message:
		default:
			// Channel full, drop message
			fmt.Printf("⚠️ WebSocket message channel full, dropping message\n")
		}
	}
}

// wsApiStep WebSocket API call step
func wsApiStep(ctx *ScenarioContext, params map[string]interface{}) error {
	// Parameters already expanded before call, use directly
	connParam := params["conn"]
	var conn *WebSocketConnection

	// Use expanded connection object directly
	if connObj, ok := connParam.(*WebSocketConnection); ok {
		conn = connObj
	} else if connObj, ok := connParam.(WebSocketConnection); ok {
		// Handle value type case
		conn = &connObj
	} else {
		return fmt.Errorf("conn parameter must be WebSocketConnection, got %T", connParam)
	}

	// Get method name
	method, ok := params["method"].(string)
	if !ok {
		return fmt.Errorf("method parameter is required")
	}

	// Build request parameters
	requestParams := make(map[string]interface{})
	if params, ok := params["params"].(map[string]interface{}); ok {
		for k, v := range params {
			// Parameters already expanded before call, use directly
			requestParams[k] = v
		}
		ctx.parent.engine.debugLog("🔍 Expanded params: %+v", requestParams)
	}

	// Generate nonce
	nonce := generateNonce()

	// Build request message
	request := map[string]interface{}{
		"method": method,
		"params": requestParams,
		"nonce":  nonce,
	}

	// Send request
	requestBytes, err := json.Marshal(request)
	if err != nil {
		return fmt.Errorf("failed to marshal request: %w", err)
	}

	if err := conn.Conn.WriteMessage(websocket.TextMessage, requestBytes); err != nil {
		return fmt.Errorf("failed to send WebSocket message: %w", err)
	}

	ctx.parent.engine.debugLog("📤 Sent WebSocket request: %s with params: %s", method, string(requestBytes))

	// Wait for response
	timeout := 30 * time.Second
	if t, ok := params["timeout"].(string); ok {
		if duration, err := time.ParseDuration(t); err == nil {
			timeout = duration
		}
	}

	// Wait for response message
	response, err := conn.waitForAnyPushMessage(timeout)
	if err != nil {
		return fmt.Errorf("WebSocket request timeout after %v", timeout)
	}

	ctx.parent.engine.debugLog("📥 Received WebSocket response for method: %s", method)

	// Store response
	outVar := "response"
	if v, ok := params["out_var"].(string); ok {
		outVar = v
	}
	ctx.SetVar(outVar, response)

	return nil
}

// waitForAnyPushMessage synchronously wait for any push message
func (ws *WebSocketConnection) waitForAnyPushMessage(timeout time.Duration) (map[string]interface{}, error) {
	select {
	case message := <-ws.MessageChan:
		var msgData map[string]interface{}
		if err := json.Unmarshal(message, &msgData); err != nil {
			return nil, fmt.Errorf("failed to parse message: %w", err)
		}
		return msgData, nil

	case <-time.After(timeout):
		return nil, fmt.Errorf("timeout waiting for push message")
	}
}

// givenWaitPushStep wait for push message step (synchronous wait)
func givenWaitPushStep(ctx *ScenarioContext, params map[string]interface{}) error {
	// Parameters already expanded before call, use directly
	connParam := params["conn"]
	var conn *WebSocketConnection

	// Get WebSocket connection
	if connObj, ok := connParam.(*WebSocketConnection); ok {
		conn = connObj
	} else if connStr, ok := connParam.(string); ok {
		if connObj, exists := ctx.GetVar(connStr); exists {
			if wsConn, ok := connObj.(*WebSocketConnection); ok {
				conn = wsConn
			}
		}
	}

	if conn == nil {
		return fmt.Errorf("conn parameter not found")
	}

	outVar, _ := params["out_var"].(string)
	if outVar == "" {
		outVar = "push_message"
	}

	timeout := 30 * time.Second
	if t, ok := params["timeout"].(int); ok {
		timeout = time.Duration(t) * time.Millisecond
	}

	// Synchronously wait for push message
	message, err := conn.waitForAnyPushMessage(timeout)
	if err != nil {
		// If timeout error, return nil instead of throwing error
		if strings.Contains(err.Error(), "timeout") {
			ctx.SetVar(outVar, nil)
			return nil
		}
		return fmt.Errorf("wait for push message failed: %w", err)
	}

	// Store message in variable
	ctx.SetVar(outVar, message)
	return nil
}

// generateNonce generate random nonce
func generateNonce() string {
	return fmt.Sprintf("%d", time.Now().UnixNano())
}
