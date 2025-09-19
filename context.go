package main

import (
	"sync"
	"time"
)

// Context global context
type Context struct {
	// Global variables
	GlobalVars map[string]interface{}
	// Connection management
	Connections map[string]interface{}
	// Engine reference
	engine *BDDEngine

	mutex sync.RWMutex
}

// NewContext create new global context
func NewContext() *Context {
	return &Context{
		GlobalVars:  make(map[string]interface{}),
		Connections: make(map[string]interface{}),
	}
}

// SetGlobalVars set global variables (only called during configuration loading)
func (c *Context) SetGlobalVars(vars map[string]interface{}) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.GlobalVars = vars
}

// GetVar get global variable
func (c *Context) GetVar(key string) (interface{}, bool) {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	// First try to get directly from GlobalVars
	if value, exists := c.GlobalVars[key]; exists {
		if c.engine != nil {
			c.engine.debugLog("GetVar(%s): found directly, value=%v", key, value)
		}
		return value, true
	}

	// Then try to get from vars object
	if varsObj, exists := c.GlobalVars["vars"]; exists {
		if varsMap, ok := varsObj.(map[string]interface{}); ok {
			if value, exists := varsMap[key]; exists {
				if c.engine != nil {
					c.engine.debugLog("GetVar(%s): found in vars, value=%v", key, value)
				}
				return value, true
			}
		}
	}
	if c.engine != nil {
		c.engine.debugLog("GetVar(%s): not found", key)
	}
	return nil, false
}

// NewScenarioContext create new scenario context
func (c *Context) NewScenarioContext() *ScenarioContext {
	return &ScenarioContext{
		Vars:        make(map[string]interface{}),
		parent:      c,
		startTime:   time.Now(),
		connections: make(map[string]interface{}),
	}
}

// ScenarioContext scenario execution context
type ScenarioContext struct {
	// Scenario variables
	Vars map[string]interface{}
	// Parent context (global)
	parent *Context
	// Scenario start time
	startTime time.Time
	// Configuration error (if any)
	Error error
	// Connection management
	connections map[string]interface{}

	mutex sync.RWMutex
}

// GetVar get scenario variable
func (sc *ScenarioContext) GetVar(key string) (interface{}, bool) {
	sc.mutex.RLock()
	defer sc.mutex.RUnlock()
	value, exists := sc.Vars[key]
	return value, exists
}

// SetVar set scenario variable
func (sc *ScenarioContext) SetVar(key string, value interface{}) {
	sc.mutex.Lock()
	defer sc.mutex.Unlock()
	sc.Vars[key] = value
}

// SetConnection set connection
func (sc *ScenarioContext) SetConnection(key string, conn interface{}) {
	sc.mutex.Lock()
	defer sc.mutex.Unlock()
	if sc.connections == nil {
		sc.connections = make(map[string]interface{})
	}
	sc.connections[key] = conn
}

// GetConnection get connection
func (sc *ScenarioContext) GetConnection(key string) (interface{}, bool) {
	sc.mutex.RLock()
	defer sc.mutex.RUnlock()
	if sc.connections == nil {
		return nil, false
	}
	conn, exists := sc.connections[key]
	return conn, exists
}

// GetStartTime get scenario start time
func (sc *ScenarioContext) GetStartTime() time.Time {
	return sc.startTime
}

// GetElapsedTime get scenario elapsed time
func (sc *ScenarioContext) GetElapsedTime() time.Duration {
	return time.Since(sc.startTime)
}

// GetError get configuration error
func (sc *ScenarioContext) GetError() error {
	return sc.Error
}

// SetError set configuration error
func (sc *ScenarioContext) SetError(err error) {
	sc.Error = err
}

// CloseConnections close all connections
func (sc *ScenarioContext) CloseConnections() {
	sc.mutex.Lock()
	defer sc.mutex.Unlock()

	if sc.connections == nil {
		return
	}

	for key, conn := range sc.connections {
		if wsConn, ok := conn.(*WebSocketConnection); ok {
			if wsConn.Conn != nil {
				wsConn.Conn.Close()
				wsConn.Connected = false
			}
			if sc.parent != nil && sc.parent.engine != nil {
				sc.parent.engine.debugLog("Closed WebSocket connection: %s", key)
			}
		}
	}
	sc.connections = nil
}

// SetConnection set connection
func (c *Context) SetConnection(key string, conn interface{}) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.Connections[key] = conn
}
