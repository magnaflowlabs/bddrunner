package main

import (
	"fmt"
	"time"
)

// sleepMsStep sleep milliseconds step (for rhythm and placeholder when)
func sleepMsStep(ctx *ScenarioContext, params map[string]interface{}) error {
	ms, ok := params["ms"].(int)
	if !ok {
		return fmt.Errorf("ms parameter is required")
	}
	time.Sleep(time.Duration(ms) * time.Millisecond)
	return nil
}

// logStep simple log (supports secondary variable expansion)
func logStep(ctx *ScenarioContext, params map[string]interface{}) error {
	msgVal, exists := params["message"]
	if !exists {
		return nil
	}
	// Parameters already expanded before call, use directly
	msg := fmt.Sprintf("%v", msgVal)
	ctx.parent.engine.infoLog("📝 %s", msg)
	return nil
}

// setVarStep set variable step (compatible with name/key two ways)
func setVarStep(ctx *ScenarioContext, params map[string]interface{}) error {
	name, _ := params["name"].(string)
	if name == "" {
		name, _ = params["key"].(string)
	}
	if name == "" {
		return fmt.Errorf("name (or key) parameter is required")
	}

	value, ok := params["value"]
	if !ok {
		return fmt.Errorf("value parameter is required")
	}

	// Parameters already expanded before call, use directly
	ctx.parent.engine.debugLog("Setting variable %s = %+v", name, value)
	ctx.SetVar(name, value)
	return nil
}
