package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"strings"
	"time"
)

// HTTPServer HTTP server
type HTTPServer struct {
	Listen       string
	Running      bool
	Mux          *http.ServeMux
	CallbackChan chan map[string]interface{}
}

// httpApiStep HTTP API call step
func httpApiStep(ctx *ScenarioContext, params map[string]interface{}) error {
	// Get URL
	apiURL, ok := params["url"].(string)
	if !ok {
		return fmt.Errorf("url parameter is required")
	}

	// Get method
	method := "POST"
	if m, ok := params["method"].(string); ok {
		method = strings.ToUpper(m)
	}

	// Build request parameters (parameters already expanded during scenario execution)
	requestParams := make(map[string]interface{})
	if bodyObj, ok := params["body_obj"].(map[string]interface{}); ok {
		requestParams = bodyObj
	} else if params, ok := params["params"].(map[string]interface{}); ok {
		requestParams = params
	}

	// Build request body
	requestBody, err := json.Marshal(requestParams)
	if err != nil {
		return fmt.Errorf("failed to marshal request body: %w", err)
	}

	// Create HTTP request
	req, err := http.NewRequest(method, apiURL, bytes.NewBuffer(requestBody))
	if err != nil {
		return fmt.Errorf("failed to create HTTP request: %w", err)
	}

	// Set request headers
	req.Header.Set("Content-Type", "application/json")
	if headers, ok := params["headers"].(map[string]interface{}); ok {
		for key, value := range headers {
			if strValue, ok := value.(string); ok {
				req.Header.Set(key, strValue)
			}
		}
	}

	// Internal signature processing (optional)
	if signCfg, ok := params["sign"].(map[string]interface{}); ok {
		if err := applyAPISignature(req, signCfg, requestBody); err != nil {
			return fmt.Errorf("failed to apply signature: %w", err)
		}
	}

	// Record detailed information before sending request
	ctx.parent.engine.debugLog("📤 Sending HTTP Request:")
	ctx.parent.engine.debugLog("  URL: %s", req.URL.String())
	ctx.parent.engine.debugLog("  Method: %s", req.Method)
	ctx.parent.engine.debugLog("  Headers: %v", req.Header)
	ctx.parent.engine.debugLog("  Body: %s", string(requestBody))

	// Send request
	client := &http.Client{
		Timeout: 30 * time.Second,
	}
	if timeout, ok := params["timeout"].(string); ok {
		if duration, err := time.ParseDuration(timeout); err == nil {
			client.Timeout = duration
		}
	}

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send HTTP request: %w", err)
	}
	defer resp.Body.Close()

	// Record response information
	ctx.parent.engine.debugLog("📥 Received HTTP Response:")
	ctx.parent.engine.debugLog("  Status: %d", resp.StatusCode)
	ctx.parent.engine.debugLog("  Headers: %v", resp.Header)

	// Read response body
	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read response body: %w", err)
	}

	// Parse response
	var responseData map[string]interface{}
	var bodyRaw string = string(body)

	if len(body) > 0 {
		if err := json.Unmarshal(body, &responseData); err != nil {
			// If JSON parsing fails, body is nil, body_raw retains original string
			responseData = nil
		}
	}

	// Convert Headers format
	headers := make(map[string]string)
	for key, values := range resp.Header {
		if len(values) > 0 {
			headers[key] = values[0]
		}
	}

	// Build response object (universal HTTP response format)
	response := map[string]interface{}{
		"status":   resp.StatusCode,
		"headers":  headers,
		"body":     responseData, // Parsed JSON object
		"body_raw": bodyRaw,      // Original response body string
	}

	// Store response
	outVar := "response"
	if v, ok := params["out_var"].(string); ok {
		outVar = v
	}
	ctx.SetVar(outVar, response)

	ctx.parent.engine.debugLog("📤 Sent HTTP request: %s %s (status: %d)", method, apiURL, resp.StatusCode)

	return nil
}

// httpServerStep HTTP server step
func httpServerStep(ctx *ScenarioContext, params map[string]interface{}) error {
	// Get listen address
	listen, ok := params["listen"].(string)
	if !ok {
		return fmt.Errorf("listen parameter is required")
	}

	// Create HTTP server object
	server := &HTTPServer{
		Listen:       listen,
		Running:      false,
		Mux:          http.NewServeMux(),
		CallbackChan: make(chan map[string]interface{}, 100),
	}

	// Register universal handler, push all requests to callback channel
	server.Mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// Read request body
		body, err := ioutil.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "Failed to read request body", http.StatusBadRequest)
			return
		}

		// Parse request body as JSON
		var bodyData map[string]interface{}
		if len(body) > 0 {
			if err := json.Unmarshal(body, &bodyData); err != nil {
				// If JSON parsing fails, store original string
				bodyData = map[string]interface{}{
					"raw": string(body),
				}
			}
		}

		// Build callback data
		callback := map[string]interface{}{
			"method": r.Method,
			"path":   r.URL.Path,
			"query":  r.URL.Query(),
			"headers": func() map[string]string {
				headers := make(map[string]string)
				for key, values := range r.Header {
					if len(values) > 0 {
						headers[key] = values[0]
					}
				}
				return headers
			}(),
			"body": bodyData,
		}

		// Push callback data to channel
		select {
		case server.CallbackChan <- callback:
			// Successfully pushed
		default:
			// Channel full, log warning
			fmt.Printf("⚠️ HTTP callback channel full, dropping callback\n")
		}

		// Return success response
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	// Start HTTP server
	go func() {
		server.Running = true
		ctx.parent.engine.debugLog("🌐 Starting HTTP server on %s", listen)

		if err := http.ListenAndServe(listen, server.Mux); err != nil {
			ctx.parent.engine.errorLog("HTTP server error: %v", err)
		}
	}()

	// Store server
	outVar := "http_server"
	if v, ok := params["out_var"].(string); ok {
		outVar = v
	}
	ctx.SetVar(outVar, server)

	// Register to parent context
	if ctx.parent != nil {
		ctx.parent.SetConnection("http_server", server)
	}

	ctx.parent.engine.debugLog("🌐 Created HTTP server: %s", listen)

	return nil
}

// waitForAnyCallback synchronously wait for any HTTP callback
func (s *HTTPServer) waitForAnyCallback(timeout time.Duration) (map[string]interface{}, error) {
	select {
	case callback := <-s.CallbackChan:
		return callback, nil

	case <-time.After(timeout):
		return nil, fmt.Errorf("timeout waiting for callback")
	}
}

// givenWaitCallbackStep wait for HTTP callback step (synchronous wait)
func givenWaitCallbackStep(ctx *ScenarioContext, params map[string]interface{}) error {
	serverParam := params["server"]
	var server *HTTPServer

	if serverName, ok := serverParam.(string); ok {
		if serverObj, exists := ctx.GetVar(serverName); exists {
			if s, ok := serverObj.(*HTTPServer); ok {
				server = s
			} else {
				return fmt.Errorf("server parameter must be HTTPServer")
			}
		} else {
			return fmt.Errorf("server variable %s not found", serverName)
		}
	} else if s, ok := serverParam.(*HTTPServer); ok {
		server = s
	} else {
		return fmt.Errorf("server parameter is required and must be HTTPServer")
	}

	outVar, _ := params["out_var"].(string)
	if outVar == "" {
		outVar = "callback_message"
	}

	timeout := 30 * time.Second
	if t, ok := params["timeout"].(int); ok {
		timeout = time.Duration(t) * time.Millisecond
	}

	// Synchronously wait for HTTP callback
	callback, err := server.waitForAnyCallback(timeout)
	if err != nil {
		return fmt.Errorf("wait for callback failed: %w", err)
	}

	// Store callback data to variable
	ctx.SetVar(outVar, callback)
	return nil
}

// applyAPISignature generate and set signature header based on sign configuration (maintain compatibility with previous behavior)
func applyAPISignature(req *http.Request, signCfg map[string]interface{}, body []byte) error {

	useAlg, _ := signCfg["use"].(string)

	switch useAlg {
	case "api_sign":
		return api_sign(req, signCfg, body)
	default:
		return fmt.Errorf("unsupported sign.use: %s", useAlg)
	}
}
