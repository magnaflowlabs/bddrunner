package main

import (
	"sync"
)

// StepDefinition defines the structure of a step
type StepDefinition struct {
	Type     string
	Name     string
	Function func(ctx *ScenarioContext, params map[string]interface{}) error
}

// MacroDefinition defines the structure of a macro
type MacroDefinition struct {
	Params []string `yaml:"params"` // Parameter name list
	Steps  []*Step  `yaml:"steps"`  // Macro steps
}

// StepRegistry step registration center
type StepRegistry struct {
	steps  map[string]map[string]*StepDefinition // type -> name -> definition
	macros map[string]*MacroDefinition           // name -> macro
	mutex  sync.RWMutex
}

// NewStepRegistry create new step registration center
func NewStepRegistry() *StepRegistry {
	return &StepRegistry{
		steps:  make(map[string]map[string]*StepDefinition),
		macros: make(map[string]*MacroDefinition),
	}
}

// RegisterStep register a step
func (r *StepRegistry) RegisterStep(stepType, name string, fn func(ctx *ScenarioContext, params map[string]interface{}) error) {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	if r.steps[stepType] == nil {
		r.steps[stepType] = make(map[string]*StepDefinition)
	}

	r.steps[stepType][name] = &StepDefinition{
		Type:     stepType,
		Name:     name,
		Function: fn,
	}
}

// RegisterMacro register macro definition
func (r *StepRegistry) RegisterMacro(name string, macro *MacroDefinition) {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	r.macros[name] = macro
}

// GetStep get step definition
func (r *StepRegistry) GetStep(stepType, name string) *StepDefinition {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	if steps, exists := r.steps[stepType]; exists {
		if step, exists := steps[name]; exists {
			return step
		}
	}
	return nil
}

// GetMacro get macro definition
func (r *StepRegistry) GetMacro(name string) *MacroDefinition {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	return r.macros[name]
}

// GetAvailableSteps get all available step names of specified type
func (r *StepRegistry) GetAvailableSteps(stepType string) []string {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	var steps []string
	if stepMap, exists := r.steps[stepType]; exists {
		for name := range stepMap {
			steps = append(steps, name)
		}
	}
	return steps
}

// GetAvailableMacros get all available macro names
func (r *StepRegistry) GetAvailableMacros() []string {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	var macros []string
	for name := range r.macros {
		macros = append(macros, name)
	}
	return macros
}
