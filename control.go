package main

import (
	"fmt"
	"strings"
)

// ifStep conditional judgment step
func ifStep(ctx *ScenarioContext, params map[string]interface{}) error {
	rawCond, exists := params["condition"]
	if !exists {
		return fmt.Errorf("condition parameter is required")
	}
	condition := fmt.Sprint(rawCond)

	// Don't expand here; directly hand over to control flow parser for processing, and expand on left and right sides within it
	expandedCondition := condition

	// Simple condition evaluation (supports ==, !=, >, <, >=, <=)
	result, err := evaluateConditionForControl(expandedCondition, ctx)
	if err != nil {
		return fmt.Errorf("failed to evaluate condition '%s': %w", condition, err)
	}

	ctx.parent.engine.debugLog("ifStep: condition '%s' evaluated to: %v", expandedCondition, result)

	// Decide whether to execute then_steps based on condition result
	if result {
		// Support then_steps as branch step list key
		thenSteps, ok := params["then_steps"].([]interface{})
		if !ok {
			return fmt.Errorf("then_steps parameter is required for if step")
		}
		for _, stepData := range thenSteps {
			if stepMap, ok := stepData.(map[string]interface{}); ok {
				// Only allow then action keys
				action, ok := stepMap["then"].(string)
				if !ok {
					return fmt.Errorf("invalid embedded step in if.then_steps: only 'then' action is allowed")
				}
				delete(stepMap, "then")
				// Don't expand parameters here, let executeStep handle it
				step := &Step{Type: "then", Action: action, Params: stepMap}
				if err := ctx.parent.engine.executeStep(step, ctx); err != nil {
					return fmt.Errorf("failed to execute then step: %w", err)
				}
			} else if stepMapInterface, ok := stepData.(map[interface{}]interface{}); ok {
				// Handle YAML parsed map[interface{}]interface{} type
				action, ok := stepMapInterface["then"].(string)
				if !ok {
					return fmt.Errorf("invalid embedded step in if.then_steps: only 'then' action is allowed")
				}
				// Convert to map[string]interface{}
				stepMap, err := ConvertToMapStringInterface(stepMapInterface)
				if err != nil {
					return fmt.Errorf("failed to convert step parameters: %w", err)
				}
				delete(stepMap, "then")
				// Don't expand parameters here, let executeStep handle it
				step := &Step{Type: "then", Action: action, Params: stepMap}
				if err := ctx.parent.engine.executeStep(step, ctx); err != nil {
					return fmt.Errorf("failed to execute then step: %w", err)
				}
			} else {
				return fmt.Errorf("invalid step data type in if.then_steps: %T", stepData)
			}
		}
	} else {
		// Support else_steps as branch step list key
		elseSteps, ok := params["else_steps"].([]interface{})
		if !ok {
			// else_steps is optional
			return nil
		}
		for _, stepData := range elseSteps {
			if stepMap, ok := stepData.(map[string]interface{}); ok {
				// Only allow then action key
				action, ok := stepMap["then"].(string)
				if !ok {
					return fmt.Errorf("invalid embedded step in if.else_steps: only 'then' action is allowed")
				}
				delete(stepMap, "then")
				step := &Step{Type: "then", Action: action, Params: stepMap}
				if err := ctx.parent.engine.executeStep(step, ctx); err != nil {
					return fmt.Errorf("failed to execute else step: %w", err)
				}
			} else if stepMapInterface, ok := stepData.(map[interface{}]interface{}); ok {
				// Handle YAML parsed map[interface{}]interface{} type
				action, ok := stepMapInterface["then"].(string)
				if !ok {
					return fmt.Errorf("invalid embedded step in if.else_steps: only 'then' action is allowed")
				}
				// Convert to map[string]interface{}
				stepMap, err := ConvertToMapStringInterface(stepMapInterface)
				if err != nil {
					return fmt.Errorf("failed to convert step parameters: %w", err)
				}
				delete(stepMap, "then")
				step := &Step{Type: "then", Action: action, Params: stepMap}
				if err := ctx.parent.engine.executeStep(step, ctx); err != nil {
					return fmt.Errorf("failed to execute else step: %w", err)
				}
			} else {
				return fmt.Errorf("invalid step data type in if.else_steps: %T", stepData)
			}
		}
	}

	return nil
}

// failStep failure step
func failStep(ctx *ScenarioContext, params map[string]interface{}) error {
	message := "Test failed"
	if msg, ok := params["message"]; ok {
		// Parameters already expanded before call, use directly
		message = fmt.Sprintf("%v", msg)
	}
	return fmt.Errorf("FAIL: %s", message)
}

// skipStep skip step
func skipStep(ctx *ScenarioContext, params map[string]interface{}) error {
	message := "Test skipped"
	if msg, ok := params["message"].(string); ok {
		// Parameters already expanded before call, use directly
		message = msg
	}
	ctx.parent.engine.infoLog("⏭️ SKIP: %s", message)
	return nil
}

// evaluateConditionForControl evaluate condition expression (for control flow)
func evaluateConditionForControl(condition string, ctx *ScenarioContext) (bool, error) {
	condition = strings.TrimSpace(condition)

	// Use concise expr library wrapper
	wrapper := NewSimpleExprWrapper(ctx)

	// Evaluate expression
	result, err := wrapper.Evaluate(condition, "condition")
	if err != nil {
		return false, fmt.Errorf("condition evaluation failed: %v", err)
	}

	// Convert to boolean value
	if boolValue, ok := result.(bool); ok {
		return boolValue, nil
	}

	// Convert non-boolean value to boolean
	if strValue, ok := result.(string); ok {
		return strValue != "", nil
	}
	if numValue, ok := result.(float64); ok {
		return numValue != 0, nil
	}
	if numValue, ok := result.(int); ok {
		return numValue != 0, nil
	}
	if result == nil {
		return false, nil
	}

	return true, nil
}

// expectStep assertion verification step (synchronous judgment, supports message parameter)
func expectStep(ctx *ScenarioContext, params map[string]interface{}) error {
	// Parameters already expanded before call, condition may be string or other type
	var condition string
	if str, ok := params["condition"].(string); ok {
		condition = str
	} else {
		// If not string, convert to string
		condition = fmt.Sprintf("%v", params["condition"])
	}

	ctx.parent.engine.debugLog("Assertion: %s", condition)

	// Use if step's condition evaluation logic
	result, err := evaluateConditionForControl(condition, ctx)
	if err != nil {
		return fmt.Errorf("failed to evaluate condition '%s': %w", condition, err)
	}

	if !result {
		message := fmt.Sprintf("Assertion failed: %s", condition)
		if msg, ok := params["message"].(string); ok {
			// message field already expanded before call, use directly
			message = msg
		}
		return fmt.Errorf("FAIL: %s", message)
	}

	return nil
}
