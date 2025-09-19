package main

import (
	"fmt"

	"github.com/expr-lang/expr"
)

// ConvertToMapStringInterface uniformly convert map[interface{}]interface{} to map[string]interface{}
func ConvertToMapStringInterface(value interface{}) (map[string]interface{}, error) {
	switch v := value.(type) {
	case map[string]interface{}:
		return v, nil
	case map[interface{}]interface{}:
		result := make(map[string]interface{})
		for k, val := range v {
			if keyStr, ok := k.(string); ok {
				result[keyStr] = val
			} else {
				return nil, fmt.Errorf("map key must be string, got %T", k)
			}
		}
		return result, nil
	default:
		return nil, fmt.Errorf("cannot convert %T to map[string]interface{}", value)
	}
}

// SimpleExprWrapper concise expr library wrapper
type SimpleExprWrapper struct {
	context *ScenarioContext
}

// NewSimpleExprWrapper create concise expr wrapper
func NewSimpleExprWrapper(ctx *ScenarioContext) *SimpleExprWrapper {
	return &SimpleExprWrapper{context: ctx}
}

// Evaluate use expr library to evaluate expression (supports all scenarios)
func (w *SimpleExprWrapper) Evaluate(expression string, tag string) (interface{}, error) {
	// Handle empty string
	if expression == "" {
		return "", nil
	}

	// Build environment variables
	env := w.buildEnvironment()

	// ========== Detailed debug log ==========
	engine := w.context.parent.engine
	engine.debugLog("%s expression: %s all variables:", tag, expression)
	for k, v := range env {
		// Skip inline functions, only print variables
		if _, isFunc := v.(InlineFunc); !isFunc {
			engine.debugLog("   %s = %v (%T)", k, v, v)
		}
	}

	// Compile expression
	program, err := expr.Compile(expression, expr.Env(env))
	if err != nil {
		return nil, fmt.Errorf("%s expr compilation failed: %v", tag, err)
	}

	// Execute expression
	result, err := expr.Run(program, env)
	if err != nil {
		return nil, fmt.Errorf("%s expr evaluation failed: %v", tag, err)
	}

	engine.debugLog("%s expression %s evaluation result: %v", tag, expression, result)
	return result, nil
}

// buildEnvironment build environment variables
func (w *SimpleExprWrapper) buildEnvironment() map[string]interface{} {
	env := make(map[string]interface{})

	// First add global variables (read-only)
	if w.context.parent != nil {
		for k, v := range w.context.parent.GlobalVars {
			env[k] = v
		}
	}

	// Then add local variables (local variables override global variables)
	for k, v := range w.context.Vars {
		env[k] = v
	}

	// Add inline functions
	inlineFunctions := getAllInlineFunctions()
	for funcName, inlineFunc := range inlineFunctions {
		env[funcName] = inlineFunc
	}

	return env
}

// expandValue expand value - use SimpleExprWrapper instead of ExpandVariables
func expandValue(ctx *ScenarioContext, input interface{}) interface{} {
	switch v := input.(type) {
	case string:
		// Use SimpleExprWrapper to expand string
		wrapper := NewSimpleExprWrapper(ctx)
		result, err := wrapper.Evaluate(v, "expand")
		if err != nil {
			ctx.parent.engine.errorLog("Expand value expression evaluation failed: %v", err)
			// Stop scenario execution when expr compilation fails
			ctx.SetError(fmt.Errorf("expression evaluation failed: %v", err))
			return v // Return original string
		}
		return result
	case map[string]interface{}:
		// Expand map
		result := make(map[string]interface{})
		for k, val := range v {
			expandedVal := expandValue(ctx, val)
			// Ensure expanded value is correct type
			if mapVal, ok := expandedVal.(map[interface{}]interface{}); ok {
				// Convert map[interface{}]interface{} to map[string]interface{}
				convertedMap, err := ConvertToMapStringInterface(mapVal)
				if err != nil {
					result[k] = expandedVal
				} else {
					result[k] = convertedMap
				}
			} else {
				result[k] = expandedVal
			}
		}
		return result
	case map[interface{}]interface{}:
		// Expand map[interface{}]interface{}
		result := make(map[string]interface{})
		for k, val := range v {
			if keyStr, ok := k.(string); ok {
				expandedVal := expandValue(ctx, val)
				// Ensure expanded value is correct type
				if mapVal, ok := expandedVal.(map[interface{}]interface{}); ok {
					// Convert map[interface{}]interface{} to map[string]interface{}
					convertedMap, err := ConvertToMapStringInterface(mapVal)
					if err != nil {
						result[keyStr] = expandedVal
					} else {
						result[keyStr] = convertedMap
					}
				} else {
					result[keyStr] = expandedVal
				}
			}
		}
		return result
	case []interface{}:
		// Expand slice
		result := make([]interface{}, len(v))
		for i, val := range v {
			expandedVal := expandValue(ctx, val)
			// Ensure expanded value is correct type
			if mapVal, ok := expandedVal.(map[interface{}]interface{}); ok {
				// Convert map[interface{}]interface{} to map[string]interface{}
				convertedMap, err := ConvertToMapStringInterface(mapVal)
				if err != nil {
					result[i] = expandedVal
				} else {
					result[i] = convertedMap
				}
			} else {
				result[i] = expandedVal
			}
		}
		return result
	default:
		// Other types return directly
		return v
	}
}

// ConvertGlobalVars convert global variable types, ensure all nested structures are correct types
func ConvertGlobalVars(vars map[string]interface{}) (map[string]interface{}, error) {
	result := make(map[string]interface{})
	for k, v := range vars {
		converted, err := convertValue(v)
		if err != nil {
			return nil, fmt.Errorf("failed to convert variable %s: %v", k, err)
		}
		result[k] = converted
	}
	return result, nil
}

// convertValue recursively convert value types
func convertValue(value interface{}) (interface{}, error) {
	switch v := value.(type) {
	case map[string]interface{}:
		result := make(map[string]interface{})
		for k, val := range v {
			converted, err := convertValue(val)
			if err != nil {
				return nil, err
			}
			result[k] = converted
		}
		return result, nil
	case map[interface{}]interface{}:
		result := make(map[string]interface{})
		for k, val := range v {
			keyStr, ok := k.(string)
			if !ok {
				return nil, fmt.Errorf("map key must be string, got %T", k)
			}
			converted, err := convertValue(val)
			if err != nil {
				return nil, err
			}
			result[keyStr] = converted
		}
		return result, nil
	case []interface{}:
		result := make([]interface{}, len(v))
		for i, val := range v {
			converted, err := convertValue(val)
			if err != nil {
				return nil, err
			}
			result[i] = converted
		}
		return result, nil
	default:
		return v, nil
	}
}
