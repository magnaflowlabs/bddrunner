package main

import (
	"fmt"
	"path/filepath"
	"strings"
	"sync"
)

// BDDEngine is the core of BDD testing engine
type BDDEngine struct {
	config          *BDDConfig
	registry        *StepRegistry
	macroExpander   *MacroExpander // New macro expander
	context         *Context
	report          *TestReport
	currentScenario string   // Currently executing scenario name
	debugMode       bool     // Debug mode
	scenarioFilter  []string // Scenario name filter
}

// NewBDDEngine create new BDD engine
func NewBDDEngine() *BDDEngine {
	engine := &BDDEngine{
		registry: NewStepRegistry(),
		context:  NewContext(),
		report:   NewTestReport(),
	}
	// Set engine reference
	engine.context.engine = engine

	return engine
}

// SetDebugMode set debug mode
func (e *BDDEngine) SetDebugMode(debug bool) {
	e.debugMode = debug
}

// SetScenarioFilter set scenario filter
func (e *BDDEngine) SetScenarioFilter(filter string) {
	if filter == "" {
		return
	}

	// Parse comma-separated scenario names
	scenarios := strings.Split(filter, ",")
	e.scenarioFilter = make([]string, 0, len(scenarios))
	for _, scenario := range scenarios {
		scenario = strings.TrimSpace(scenario)
		if scenario != "" {
			e.scenarioFilter = append(e.scenarioFilter, scenario)
		}
	}
}

// debugLog debug log output
func (e *BDDEngine) debugLog(format string, args ...interface{}) {
	if e.debugMode {
		fmt.Printf("[DEBUG] "+format+"\n", args...)
	}
}

// infoLog info log output (always display)
func (e *BDDEngine) infoLog(format string, args ...interface{}) {
	fmt.Printf(format+"\n", args...)
}

// errorLog error log output (always display)
func (e *BDDEngine) errorLog(format string, args ...interface{}) {
	fmt.Printf(format+"\n", args...)
}

// LoadConfig load configuration file
func (e *BDDEngine) LoadConfig(configFile string) error {
	config, err := LoadBDDConfig(configFile)
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	e.config = config
	e.debugLog("Loaded config with %d scenarios", len(config.Scenarios))

	// Register all builtin steps
	e.registerBuiltins()
	e.debugLog("Registered builtin steps")

	// Load macro definitions to registry
	if err := e.loadMacrosToRegistry(); err != nil {
		return fmt.Errorf("failed to load macros: %w", err)
	}
	e.debugLog("Loaded macros to registry")

	// Create macro expander
	e.macroExpander = NewMacroExpander(e.registry, e.debugMode)

	// Expand macros in all scenarios
	if err := e.macroExpander.ExpandMacros(e.config.Scenarios); err != nil {
		return fmt.Errorf("failed to expand macros: %w", err)
	}
	e.debugLog("Expanded all macros")

	// Initialize global variables
	// Convert global variable types
	convertedVars, err := ConvertGlobalVars(e.config.Vars)
	if err != nil {
		return fmt.Errorf("failed to convert global variables: %v", err)
	}

	e.context.SetGlobalVars(convertedVars)
	e.debugLog("Initialized global variables: %+v", convertedVars)

	return nil
}

// loadMacrosToRegistry load macro definitions to registry
func (e *BDDEngine) loadMacrosToRegistry() error {
	if e.config.Macros == nil {
		return nil
	}

	for name, macro := range e.config.Macros {
		e.registry.RegisterMacro(name, macro)
		e.debugLog("Registered macro: %s with %d params", name, len(macro.Params))
	}

	return nil
}

// Run execute all test scenarios
func (e *BDDEngine) Run() error {
	// Filter scenarios
	filteredScenarios := e.filterScenarios()

	e.infoLog("🚀 Starting BDD test execution with %d scenarios", len(filteredScenarios))
	if len(e.scenarioFilter) > 0 {
		e.infoLog("📋 Filtered scenarios: %v", e.scenarioFilter)
	}

	// Execute scenarios concurrently
	var wg sync.WaitGroup
	scenarioChan := make(chan *Scenario, len(filteredScenarios))

	// Start scenario executors
	for i := 0; i < 3; i++ { // Limit concurrency to 3
		wg.Add(1)
		go func() {
			defer wg.Done()
			for scenario := range scenarioChan {
				e.executeScenario(scenario)
			}
		}()
	}

	// Send scenarios to channel
	for _, scenario := range filteredScenarios {
		scenarioChan <- scenario
	}
	close(scenarioChan)

	// Wait for all scenarios to complete
	wg.Wait()

	// Generate test report
	return e.generateReport()
}

// filterScenarios filter scenarios based on filter
func (e *BDDEngine) filterScenarios() []*Scenario {
	if len(e.scenarioFilter) == 0 {
		return e.config.Scenarios
	}

	filtered := make([]*Scenario, 0)
	for _, scenario := range e.config.Scenarios {
		for _, filterName := range e.scenarioFilter {
			if scenario.Name == filterName {
				filtered = append(filtered, scenario)
				break
			}
		}
	}

	return filtered
}

// generateReport generate test report
func (e *BDDEngine) generateReport() error {
	// Get report configuration
	reportConfig := e.config.Report
	if reportConfig == nil {
		// Use default configuration
		reportConfig = &ReportConfig{
			OutputDir:     "./",
			Format:        "html",
			IncludeLogs:   true,
			IncludeAsync:  true,
			IncludeTiming: true,
			Template:      "default",
		}
	}

	// Generate report filename
	reportFile := "bdd_test_report.html"
	if reportConfig.OutputDir != "./" {
		reportFile = filepath.Join(reportConfig.OutputDir, "bdd_test_report.html")
	}

	if err := e.report.GenerateHTML(reportFile); err != nil {
		return fmt.Errorf("failed to generate report: %w", err)
	}

	e.infoLog("📊 Test report generated: %s", reportFile)
	e.report.PrintSummary()

	// Check if there are failed scenarios
	if e.report.FailedScenarios > 0 {
		return fmt.Errorf("test execution completed with %d failed scenarios", e.report.FailedScenarios)
	}

	return nil
}
