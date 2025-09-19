package main

import (
	"fmt"
	"html/template"
	"os"
	"sync"
	"time"
)

// TestReport test report
type TestReport struct {
	StartTime       time.Time
	EndTime         time.Time
	Duration        time.Duration
	TotalScenarios  int
	PassedScenarios int
	FailedScenarios int
	Scenarios       []*ScenarioResult
	mutex           sync.RWMutex
}

// ScenarioResult scenario execution result
type ScenarioResult struct {
	Name        string
	Status      string // "passed" | "failed"
	Duration    time.Duration
	Error       error
	Steps       []*StepResult
	AsyncEvents []*AsyncEventResult // New async event record
	StartTime   time.Time
	EndTime     time.Time
}

// AsyncEventResult async event result
type AsyncEventResult struct {
	HandlerName string
	EventType   string // "push" | "callback"
	Status      string // "passed" | "failed"
	Duration    time.Duration
	StartTime   time.Time
	EndTime     time.Time
	DataSummary string // Data summary
	Error       error
}

// StepResult step execution result
type StepResult struct {
	Type      string
	Action    string
	Status    string // "passed" | "failed"
	Duration  time.Duration
	StartTime time.Time
	EndTime   time.Time
	Error     error
	Params    map[string]interface{} // Step parameters
	Output    interface{}            // Step output
}

// NewTestReport create new test report
func NewTestReport() *TestReport {
	return &TestReport{
		StartTime: time.Now(),
		Scenarios: make([]*ScenarioResult, 0),
	}
}

// AddScenario add scenario (created before step execution)
func (r *TestReport) AddScenario(name string, startTime time.Time) {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	r.Scenarios = append(r.Scenarios, &ScenarioResult{
		Name:        name,
		Status:      "running",
		Steps:       make([]*StepResult, 0),
		AsyncEvents: make([]*AsyncEventResult, 0),
		StartTime:   startTime,
	})
}

// UpdateScenarioStatus update scenario status
func (r *TestReport) UpdateScenarioStatus(name string, status string, err error, duration time.Duration) {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	// Find corresponding scenario
	for _, scenario := range r.Scenarios {
		if scenario.Name == name {
			scenario.Status = status
			scenario.Duration = duration
			scenario.EndTime = time.Now()
			if err != nil {
				scenario.Error = err
			}

			// Update statistics
			switch status {
			case "passed":
				r.PassedScenarios++
			case "failed":
				r.FailedScenarios++
			}
			r.TotalScenarios++
			break
		}
	}
}

// AddStepResult add step execution result
func (r *TestReport) AddStepResult(scenarioName string, stepResult *StepResult) {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	// Find corresponding scenario
	for _, scenario := range r.Scenarios {
		if scenario.Name == scenarioName {
			scenario.Steps = append(scenario.Steps, stepResult)
			break
		}
	}
}

// AddPassedScenario add passed scenario
func (r *TestReport) AddPassedScenario(name string, duration time.Duration) {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	r.Scenarios = append(r.Scenarios, &ScenarioResult{
		Name:        name,
		Status:      "passed",
		Duration:    duration,
		Steps:       make([]*StepResult, 0),
		AsyncEvents: make([]*AsyncEventResult, 0),
		StartTime:   time.Now().Add(-duration),
		EndTime:     time.Now(),
	})
	r.PassedScenarios++
	r.TotalScenarios++
}

// AddFailedScenario add failed scenario
func (r *TestReport) AddFailedScenario(name string, err error, duration time.Duration) {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	r.Scenarios = append(r.Scenarios, &ScenarioResult{
		Name:        name,
		Status:      "failed",
		Duration:    duration,
		Error:       err,
		Steps:       make([]*StepResult, 0),
		AsyncEvents: make([]*AsyncEventResult, 0),
		StartTime:   time.Now().Add(-duration),
		EndTime:     time.Now(),
	})
	r.FailedScenarios++
	r.TotalScenarios++
}

// GenerateHTML generate HTML report
func (r *TestReport) GenerateHTML(filename string) error {
	r.EndTime = time.Now()
	r.Duration = r.EndTime.Sub(r.StartTime)

	tmpl := `
<!DOCTYPE html>
<html>
<head>
    <title>BDD Test Report</title>
    <style>
        body { font-family: Arial, sans-serif; margin: 20px; }
        .header { background: #f5f5f5; padding: 20px; border-radius: 5px; }
        .summary { display: flex; gap: 20px; margin: 20px 0; }
        .summary-item { padding: 15px; border-radius: 5px; text-align: center; }
        .passed { background: #d4edda; color: #155724; }
        .failed { background: #f8d7da; color: #721c24; }
        .total { background: #d1ecf1; color: #0c5460; }
        .scenario { margin: 10px 0; padding: 15px; border: 1px solid #ddd; border-radius: 5px; }
        .scenario.passed { border-left: 5px solid #28a745; }
        .scenario.failed { border-left: 5px solid #dc3545; }
        .error { color: #dc3545; font-weight: bold; }
        .duration { color: #6c757d; font-size: 0.9em; }
        .async-events { margin-top: 10px; padding: 10px; background: #f8f9fa; border-radius: 3px; }
        .async-event { margin: 5px 0; padding: 5px; border-left: 3px solid #007bff; }
        .async-event.passed { border-left-color: #28a745; }
        .async-event.failed { border-left-color: #dc3545; }
        .steps { margin-top: 10px; }
        .step { margin: 3px 0; padding: 5px; border-left: 2px solid #6c757d; }
        .step.passed { border-left-color: #28a745; }
        .step.failed { border-left-color: #dc3545; }
        .step-details { font-size: 0.9em; color: #6c757d; }
    </style>
</head>
<body>
    <div class="header">
        <h1>BDD Test Report</h1>
        <p>Generated at: {{.EndTime.Format "2006-01-02 15:04:05"}}</p>
        <p>Duration: {{.Duration}}</p>
    </div>
    
    <div class="summary">
        <div class="summary-item total">
            <h3>{{.TotalScenarios}}</h3>
            <p>Total Scenarios</p>
        </div>
        <div class="summary-item passed">
            <h3>{{.PassedScenarios}}</h3>
            <p>Passed</p>
        </div>
        <div class="summary-item failed">
            <h3>{{.FailedScenarios}}</h3>
            <p>Failed</p>
        </div>
    </div>
    
    <h2>Scenario Details</h2>
    {{range .Scenarios}}
    <div class="scenario {{.Status}}">
        <h3>{{.Name}} <span class="duration">({{.Duration}})</span></h3>
        {{if .Error}}
        <div class="error">Error: {{.Error}}</div>
        {{end}}
        {{if .Steps}}
        <div class="steps">
            <h4>Steps ({{len .Steps}})</h4>
            {{range .Steps}}
            <div class="step {{.Status}}">
                <strong>{{.Type}}.{{.Action}}</strong> - {{.Duration}}
                <div class="step-details">
                    {{if .Params}}Params: {{.Params}}{{end}}
                    {{if .Error}}<br>Error: {{.Error}}{{end}}
                </div>
            </div>
            {{end}}
        </div>
        {{end}}
        {{if .AsyncEvents}}
        <div class="async-events">
            <h4>Async Events ({{len .AsyncEvents}})</h4>
            {{range .AsyncEvents}}
            <div class="async-event {{.Status}}">
                <strong>{{.HandlerName}}</strong> ({{.EventType}}) - {{.Duration}}
                {{if .DataSummary}}<br><small>{{.DataSummary}}</small>{{end}}
                {{if .Error}}<br><span class="error">{{.Error}}</span>{{end}}
            </div>
            {{end}}
        </div>
        {{end}}
    </div>
    {{end}}
</body>
</html>
`

	t, err := template.New("report").Parse(tmpl)
	if err != nil {
		return fmt.Errorf("failed to parse template: %w", err)
	}

	file, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("failed to create report file: %w", err)
	}
	defer file.Close()

	return t.Execute(file, r)
}

// PrintSummary print test summary
func (r *TestReport) PrintSummary() {
	fmt.Printf("\n📊 Test Summary:\n")
	fmt.Printf("   Total Scenarios: %d\n", r.TotalScenarios)
	fmt.Printf("   Passed: %d\n", r.PassedScenarios)
	fmt.Printf("   Failed: %d\n", r.FailedScenarios)
	fmt.Printf("   Success Rate: %.1f%%\n", float64(r.PassedScenarios)/float64(r.TotalScenarios)*100)
	fmt.Printf("   Duration: %v\n", r.EndTime.Sub(r.StartTime))
}
