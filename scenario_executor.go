package main

import (
	"fmt"
	"time"
)

// executeScenario execute single scenario
func (e *BDDEngine) executeScenario(scenario *Scenario) {
	e.currentScenario = scenario.Name
	e.infoLog("📋 Executing scenario: %s", scenario.Name)

	startTime := time.Now()
	scenarioContext := e.context.NewScenarioContext()

	// Validate BDD structure
	if err := e.validateBDDStructure(scenario); err != nil {
		e.errorLog("❌ Scenario %s BDD validation failed: %v", scenario.Name, err)
		e.report.AddFailedScenario(scenario.Name, err, time.Since(startTime))
		return
	}

	// Execute steps
	for _, step := range scenario.Steps {
		if err := e.executeStep(step, scenarioContext); err != nil {
			e.errorLog("❌ Scenario %s failed at step %s.%s: %v", scenario.Name, step.Type, step.Action, err)
			e.report.AddFailedScenario(scenario.Name, err, time.Since(startTime))
			return
		}
	}

	// Scenario execution successful
	e.infoLog("✅ Scenario %s completed successfully", scenario.Name)
	e.report.AddPassedScenario(scenario.Name, time.Since(startTime))
}

// validateBDDStructure validate BDD structure: 0~n given, 1 when, 1~n then
func (e *BDDEngine) validateBDDStructure(scenario *Scenario) error {
	// Macros already expanded during config loading, directly validate step sequence
	var givenCount, whenCount, thenCount int
	var whenIndex, firstThenIndex int = -1, -1

	e.debugLog("Validating scenario %s with %d steps", scenario.Name, len(scenario.Steps))
	for i, step := range scenario.Steps {
		e.debugLog("Step %d: Type=%s, Action=%s", i, step.Type, step.Action)
		switch step.Type {
		case "given":
			givenCount++
			// when cannot be before given
			if whenIndex != -1 {
				return fmt.Errorf("BDD violation: 'when' step cannot appear before 'given' steps")
			}
		case "when":
			whenCount++
			whenIndex = i
			// then cannot be before when
			if firstThenIndex != -1 {
				return fmt.Errorf("BDD violation: 'then' step cannot appear before 'when' step")
			}
		case "then":
			thenCount++
			if firstThenIndex == -1 {
				firstThenIndex = i
			}
		}
	}

	// BDD principle: must have exactly one when step
	if whenCount != 1 {
		return fmt.Errorf("BDD violation: scenario must have exactly one 'when' step, found %d", whenCount)
	}

	// BDD principle: must have at least one then step
	if thenCount == 0 {
		return fmt.Errorf("BDD violation: scenario must have at least one 'then' step, found 0")
	}

	return nil
}

// executeStep execute single step
func (e *BDDEngine) executeStep(step *Step, context *ScenarioContext) error {
	startTime := time.Now()

	e.debugLog("Executing step: %s.%s with params: %+v", step.Type, step.Action, step.Params)

	// Check for configuration errors
	if context.Error != nil {
		err := fmt.Errorf("configuration error before executing step: %v", context.Error)
		e.recordStepResult(step, startTime, err)
		return err
	}

	// Find step definition
	definition := e.registry.GetStep(step.Type, step.Action)
	if definition == nil {
		availableSteps := e.getAvailableSteps(step.Type)
		err := fmt.Errorf("configuration error: step '%s.%s' not found. Available %s steps: %v",
			step.Type, step.Action, step.Type, availableSteps)
		e.recordStepResult(step, startTime, err)
		return err
	}

	// Expand parameters
	expandedParams, err := e.expandStepParams(step, context)
	if err != nil {
		e.recordStepResult(step, startTime, err)
		return err
	}

	// Execute step
	err = definition.Function(context, expandedParams)
	if err == nil && context.Error != nil {
		err = context.Error
	}

	e.recordStepResult(step, startTime, err)
	return err
}

// expandStepParams expand step parameters
func (e *BDDEngine) expandStepParams(step *Step, context *ScenarioContext) (map[string]interface{}, error) {
	// All steps use unified parameter expansion logic
	return e.expandNormalStepParams(step, context)
}

// expandNormalStepParams expand normal step parameters
func (e *BDDEngine) expandNormalStepParams(step *Step, context *ScenarioContext) (map[string]interface{}, error) {
	expandedParams := make(map[string]interface{})

	// Reserved fields: these fields don't perform expression evaluation
	reservedFields := map[string]bool{
		"given":   true,
		"when":    true,
		"then":    true,
		"key":     true,
		"out_var": true,
	}

	// Expand parameters
	for k, v := range step.Params {
		if reservedFields[k] {
			// Reserved fields use original values directly, no expression evaluation
			expandedParams[k] = v
		} else {
			// Other fields perform expression evaluation
			expandedParams[k] = expandValue(context, v)
		}
	}

	return expandedParams, nil
}

// getAvailableSteps get all available step names of specified type
func (e *BDDEngine) getAvailableSteps(stepType string) []string {
	if e.registry != nil {
		return e.registry.GetAvailableSteps(stepType)
	}
	return []string{}
}

// recordStepResult record step execution result
func (e *BDDEngine) recordStepResult(step *Step, startTime time.Time, err error) {
	duration := time.Since(startTime)
	status := "passed"
	if err != nil {
		status = "failed"
	}

	stepResult := &StepResult{
		Type:      step.Type,
		Action:    step.Action,
		Status:    status,
		Duration:  duration,
		StartTime: startTime,
		EndTime:   time.Now(),
		Error:     err,
		Params:    step.Params,
	}

	e.report.AddStepResult(e.currentScenario, stepResult)
}

// registerBuiltins register all built-in steps
func (e *BDDEngine) registerBuiltins() {
	// Given steps: preconditions and setup
	e.registry.RegisterStep("given", "http_server", httpServerStep)
	e.registry.RegisterStep("given", "ws_connect", wsConnectStep)

	// Common steps: given, when, then all support
	stepTypes := []string{"given", "when", "then"}
	for _, stepType := range stepTypes {
		e.registry.RegisterStep(stepType, "set_var", setVarStep)
		e.registry.RegisterStep(stepType, "sleep_ms", sleepMsStep)
	}

	// Operation steps: given and when both support
	operationTypes := []string{"given", "when"}
	for _, stepType := range operationTypes {
		e.registry.RegisterStep(stepType, "wait_push", givenWaitPushStep)
		e.registry.RegisterStep(stepType, "wait_callback", givenWaitCallbackStep)
		e.registry.RegisterStep(stepType, "ws_api", wsApiStep)
		e.registry.RegisterStep(stepType, "http_api", httpApiStep)
	}

	// Then specific steps: assertions, control flow, actions
	e.registry.RegisterStep("then", "expect", expectStep)
	e.registry.RegisterStep("then", "log", logStep)
	e.registry.RegisterStep("then", "if", ifStep)
	e.registry.RegisterStep("then", "fail", failStep)
	e.registry.RegisterStep("then", "skip", skipStep)
}
