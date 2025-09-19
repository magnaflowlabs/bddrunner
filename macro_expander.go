package main

import (
	"fmt"
	"strings"
)

// MacroExpander macro expander
type MacroExpander struct {
	registry  *StepRegistry
	debugMode bool
}

// NewMacroExpander create new macro expander
func NewMacroExpander(registry *StepRegistry, debugMode bool) *MacroExpander {
	return &MacroExpander{
		registry:  registry,
		debugMode: debugMode,
	}
}

// debugLog debug log output
func (me *MacroExpander) debugLog(format string, args ...interface{}) {
	if me.debugMode {
		fmt.Printf("[MACRO] "+format+"\n", args...)
	}
}

// ExpandMacros expand all macros in scenarios
func (me *MacroExpander) ExpandMacros(scenarios []*Scenario) error {
	for _, scenario := range scenarios {
		me.debugLog("Expanding macros in scenario: %s", scenario.Name)
		expandedSteps, err := me.expandSteps(scenario.Steps)
		if err != nil {
			return fmt.Errorf("failed to expand macros in scenario %s: %w", scenario.Name, err)
		}
		scenario.Steps = expandedSteps
		me.debugLog("Scenario %s expanded to %d steps", scenario.Name, len(expandedSteps))
	}
	return nil
}

// expandSteps recursively expand steps (unified handling of macro calls and normal steps)
func (me *MacroExpander) expandSteps(steps []*Step) ([]*Step, error) {
	var result []*Step

	for _, step := range steps {
		if step.Type == "call" {
			// Handle macro call: expand sub-steps first, then replace parameters
			expandedSteps, err := me.processMacroCall(step)
			if err != nil {
				return nil, err
			}
			result = append(result, expandedSteps...)
		} else {
			// Normal step directly add
			result = append(result, step)
		}
	}

	return result, nil
}

// processMacroCall handle macro call: expand sub-steps first, then replace parameters
func (me *MacroExpander) processMacroCall(callStep *Step) ([]*Step, error) {
	macroName := callStep.Action

	// Get parameters, use empty array if no args parameter
	var args []interface{}
	if argsValue, exists := callStep.Params["args"]; exists && argsValue != nil {
		if argsSlice, ok := argsValue.([]interface{}); ok {
			args = argsSlice
		}
	}

	me.debugLog("Processing macro call: %s with %d args", macroName, len(args))

	macro := me.registry.GetMacro(macroName)
	if macro == nil {
		available := me.registry.GetAvailableMacros()
		return nil, fmt.Errorf("macro '%s' not found. Available: %v", macroName, available)
	}

	// Validate parameter count
	if len(args) != len(macro.Params) {
		return nil, fmt.Errorf("macro '%s' parameter count mismatch: expected %d, got %d",
			macroName, len(macro.Params), len(args))
	}

	me.debugLog("Macro %s has %d steps, expanding recursively", macroName, len(macro.Steps))

	// 1. First recursively expand sub-steps
	expandedSteps, err := me.expandSteps(macro.Steps)
	if err != nil {
		return nil, fmt.Errorf("failed to expand macro %s: %w", macroName, err)
	}

	me.debugLog("Macro %s expanded to %d steps, now substituting parameters", macroName, len(expandedSteps))

	// 2. Then replace current layer parameters
	var finalSteps []*Step
	for i, step := range expandedSteps {
		newStep, err := me.substituteCurrentLayerParams(step, macro.Params, args)
		if err != nil {
			return nil, fmt.Errorf("failed to substitute parameters in macro %s step %d: %w", macroName, i+1, err)
		}
		finalSteps = append(finalSteps, newStep)
	}

	me.debugLog("Macro %s processing completed, final %d steps", macroName, len(finalSteps))
	return finalSteps, nil
}

// substituteCurrentLayerParams replace current layer macro parameters
func (me *MacroExpander) substituteCurrentLayerParams(step *Step, paramNames []string, args []interface{}) (*Step, error) {
	newStep := &Step{
		Type:   step.Type,
		Action: step.Action,
		Params: make(map[string]interface{}),
	}

	// Only replace current layer declared parameters
	for key, value := range step.Params {
		newValue := me.substituteParamsInValue(value, paramNames, args)
		newStep.Params[key] = newValue
	}

	return newStep, nil
}

// substituteParamsInValue substitute parameters in value (only handle current layer parameters)
func (me *MacroExpander) substituteParamsInValue(value interface{}, paramNames []string, args []interface{}) interface{} {
	switch v := value.(type) {
	case string:
		// Only replace current layer declared parameters
		result := v
		for i, paramName := range paramNames {
			placeholder := fmt.Sprintf("${%s}", paramName)
			if strings.Contains(result, placeholder) {
				me.debugLog("Replacing %s with %v", placeholder, args[i])
				// Direct replacement, regardless of parameter type
				replacement := fmt.Sprintf("%v", args[i])
				result = strings.ReplaceAll(result, placeholder, replacement)
			}
		}
		return result

	case map[string]interface{}:
		// Recursively handle map
		result := make(map[string]interface{})
		for k, val := range v {
			result[k] = me.substituteParamsInValue(val, paramNames, args)
		}
		return result

	case map[interface{}]interface{}:
		// Recursively handle YAML parsed map (map[interface{}]interface{})
		result := make(map[interface{}]interface{})
		for k, val := range v {
			result[k] = me.substituteParamsInValue(val, paramNames, args)
		}
		return result

	case []interface{}:
		// Recursively handle slice
		result := make([]interface{}, len(v))
		for i, val := range v {
			result[i] = me.substituteParamsInValue(val, paramNames, args)
		}
		return result

	default:
		return value
	}
}
