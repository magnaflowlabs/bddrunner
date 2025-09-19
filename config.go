package main

import (
	"fmt"
	"io/ioutil"
	"path/filepath"

	"gopkg.in/yaml.v2"
)

// ReportConfig report configuration
type ReportConfig struct {
	OutputDir     string `yaml:"output_dir"`
	Format        string `yaml:"format"`
	IncludeLogs   bool   `yaml:"include_logs"`
	IncludeAsync  bool   `yaml:"include_async"`
	IncludeTiming bool   `yaml:"include_timing"`
	Template      string `yaml:"template"`
}

// BDDConfig BDD configuration file structure
type BDDConfig struct {
	Imports   []string                    `yaml:"imports"`
	Vars      map[string]interface{}      `yaml:"vars"`
	Macros    map[string]*MacroDefinition `yaml:"macros"`
	Scenarios []*Scenario                 `yaml:"scenarios"`
	Report    *ReportConfig               `yaml:"report"`
}

// Scenario test scenario
type Scenario struct {
	Name  string  `yaml:"name"`
	Steps []*Step `yaml:"steps"`
}

// Step test step
type Step struct {
	Type   string                 `yaml:"type"`
	Action string                 `yaml:"action"`
	Params map[string]interface{} `yaml:",inline"`
}

// UnmarshalYAML custom YAML parsing, supports given/when/then/call format
func (s *Step) UnmarshalYAML(unmarshal func(interface{}) error) error {
	// Try to parse as map[string]interface{}
	var stepMap map[string]interface{}
	if err := unmarshal(&stepMap); err != nil {
		return err
	}

	// Find given/when/then/call fields
	for stepType := range stepMap {
		if stepType == "given" || stepType == "when" || stepType == "then" || stepType == "call" {
			s.Type = stepType

			// Get action name
			if action, ok := stepMap[stepType].(string); ok {
				s.Action = action
			} else if actionMap, ok := stepMap[stepType].(map[string]interface{}); ok {
				// If it's a map, first key is action name
				for actionName := range actionMap {
					s.Action = actionName
					break
				}
			}

			// Set parameters
			s.Params = make(map[string]interface{})
			for k, v := range stepMap {
				if k != stepType {
					s.Params[k] = v
				}
			}

			// If action is map type, add its parameters
			if actionMap, ok := stepMap[stepType].(map[string]interface{}); ok {
				for k, v := range actionMap {
					if k != s.Action {
						s.Params[k] = v
					}
				}
			}

			break
		}
	}

	return nil
}

// LoadBDDConfig load BDD configuration file
func LoadBDDConfig(filename string) (*BDDConfig, error) {
	data, err := ioutil.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var config BDDConfig
	if err := yaml.Unmarshal(data, &config); err != nil {
		// Provide more detailed YAML error information
		return nil, fmt.Errorf("YAML syntax error in %s: %w\nPlease check your YAML syntax, especially indentation and quotes", filename, err)
	}

	// Process imports first, as imported files may contain additional macro definitions and scenarios
	if err := processImports(&config, filename); err != nil {
		return nil, fmt.Errorf("failed to process imports: %w", err)
	}

	// Validate configuration file structure after processing imports
	if err := validateConfigStructure(&config, filename); err != nil {
		return nil, err
	}

	return &config, nil
}

// LoadBDDConfigWithoutImports load BDD configuration file but don't process imports (avoid recursion)
func LoadBDDConfigWithoutImports(filename string) (*BDDConfig, error) {
	data, err := ioutil.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var config BDDConfig
	if err := yaml.Unmarshal(data, &config); err != nil {
		// Provide more detailed YAML error information
		return nil, fmt.Errorf("YAML syntax error in %s: %w\nPlease check your YAML syntax, especially indentation and quotes", filename, err)
	}

	// Don't process imports, avoid recursion
	// Validate configuration file structure
	if err := validateConfigStructure(&config, filename); err != nil {
		return nil, err
	}

	return &config, nil
}

// validateConfigStructure validate basic structure of configuration file
func validateConfigStructure(config *BDDConfig, filename string) error {
	// For imported macro files, no need to check scenario definitions
	// Allow files with only macros or variables
	if len(config.Scenarios) == 0 && len(config.Macros) == 0 && len(config.Vars) == 0 {
		return fmt.Errorf("configuration error in %s: no scenarios, macros, or variables defined", filename)
	}

	// Check basic structure of each scenario
	for i, scenario := range config.Scenarios {
		if scenario.Name == "" {
			return fmt.Errorf("configuration error in %s: scenario %d has no name", filename, i+1)
		}
		if len(scenario.Steps) == 0 {
			return fmt.Errorf("configuration error in %s: scenario '%s' has no steps", filename, scenario.Name)
		}

		// Check step structure
		for j, step := range scenario.Steps {
			if step.Type == "" {
				return fmt.Errorf("configuration error in %s: scenario '%s' step %d has no type (given/when/then/call)", filename, scenario.Name, j+1)
			}
			if step.Action == "" {
				return fmt.Errorf("configuration error in %s: scenario '%s' step %d has no action", filename, scenario.Name, j+1)
			}
		}
	}

	return nil
}

// processImports process imported configuration files
func processImports(config *BDDConfig, baseFile string) error {
	return processImportsWithVisited(config, baseFile, make(map[string]bool))
}

// processImportsWithVisited process imported configuration files (with cycle detection)
func processImportsWithVisited(config *BDDConfig, baseFile string, visited map[string]bool) error {
	if config.Imports == nil {
		return nil
	}

	baseDir := filepath.Dir(baseFile)

	// Save definitions of this file to override imported definitions at the end
	originalMacros := make(map[string]*MacroDefinition)
	originalVars := make(map[string]interface{})

	// Copy definitions of this file
	for name, macro := range config.Macros {
		originalMacros[name] = macro
	}
	for name, value := range config.Vars {
		originalVars[name] = value
	}

	// Clear current config, prepare to re-merge
	config.Macros = make(map[string]*MacroDefinition)
	config.Vars = make(map[string]interface{})

	for _, importFile := range config.Imports {
		// If it's a relative path, resolve based on current file directory
		if !filepath.IsAbs(importFile) {
			importFile = filepath.Join(baseDir, importFile)
		}

		// Check circular imports
		if visited[importFile] {
			return fmt.Errorf("circular import detected: %s", importFile)
		}

		// Mark as visited
		visited[importFile] = true

		// Recursively load imported file (support deep imports)
		importConfig, err := LoadBDDConfigWithoutImports(importFile)
		if err != nil {
			return fmt.Errorf("failed to load import %s: %w", importFile, err)
		}

		// Recursively process imports of imported file
		if err := processImportsWithVisited(importConfig, importFile, visited); err != nil {
			return fmt.Errorf("failed to process imports in %s: %w", importFile, err)
		}

		// Merge macro definitions (later imports override earlier ones)
		for name, macro := range importConfig.Macros {
			if _, exists := config.Macros[name]; exists {
				fmt.Printf("ℹ️  Macro '%s' from %s overrides previous definition\n", name, importFile)
			}
			config.Macros[name] = macro
		}

		// Merge global variables (later imports override earlier ones)
		for name, value := range importConfig.Vars {
			if _, exists := config.Vars[name]; exists {
				fmt.Printf("ℹ️  Variable '%s' from %s overrides previous definition\n", name, importFile)
			}
			config.Vars[name] = value
		}

		// Merge scenarios
		if importConfig.Scenarios != nil {
			config.Scenarios = append(config.Scenarios, importConfig.Scenarios...)
		}
	}

	// Finally, override imported definitions with definitions of this file
	for name, macro := range originalMacros {
		if _, exists := config.Macros[name]; exists {
			fmt.Printf("ℹ️  Macro '%s' from %s overrides imported definition\n", name, baseFile)
		}
		config.Macros[name] = macro
	}
	for name, value := range originalVars {
		if _, exists := config.Vars[name]; exists {
			fmt.Printf("ℹ️  Variable '%s' from %s overrides imported definition\n", name, baseFile)
		}
		config.Vars[name] = value
	}

	return nil
}
