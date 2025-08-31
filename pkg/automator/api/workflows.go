package api

import (
	"encoding/json"
)

// Workflow represents the top-level executable automation that orchestrates scenarios.
// It manages scenario execution, variable state, reusable blocks, and step runner registration.
type Workflow struct {
	Executable[WorkflowRun]
	variableManager

	// Scenarios contains the ordered list of scenarios to execute
	Scenarios []*Scenario `json:"scenarios"`

	// Blocks contains reusable step collections that can be referenced by name
	Blocks map[string][]*Step `json:"blocks"`

	// Runners maps step type identifiers to their execution factories
	Runners map[string]StepRunnerFactory `json:"-"`
}

// NewWorkflow creates a new Workflow with default values and initialized collections
func NewWorkflow() *Workflow {
	w := &Workflow{
		Executable:      NewExecutable[WorkflowRun](),
		variableManager: newVariableManager(),
		Scenarios:       make([]*Scenario, 0),
		Blocks:          make(map[string][]*Step),
		Runners:         make(map[string]StepRunnerFactory),
	}
	return w
}

// RegisterStepRunner adds a step runner factory to the workflow's execution registry
func (w *Workflow) RegisterStepRunner(factory StepRunnerFactory) {
	if w.Runners == nil {
		w.Runners = make(map[string]StepRunnerFactory)
	}
	w.Runners[factory.Type] = factory
}

// ReadFromJson unmarshals workflow configuration from JSON data and initializes the workflow
func (w *Workflow) ReadFromJson(data []byte) error {
	err := json.Unmarshal(data, w)
	if err != nil {
		return err
	}
	w.setup()
	return nil
}

// setup initializes default values and prepares all components for execution
func (w *Workflow) setup() {
	w.setupExecutable()
	w.setupVariables()
	w.saveVariablesSnapshot()

	if w.Scenarios == nil {
		w.Scenarios = make([]*Scenario, 0)
	}
	if w.Blocks == nil {
		w.Blocks = make(map[string][]*Step)
	}
	if w.Runners == nil {
		w.Runners = make(map[string]StepRunnerFactory)
	}

	for _, scenario := range w.Scenarios {
		scenario.setup()
	}
	for _, steps := range w.Blocks {
		for _, step := range steps {
			step.setup()
		}
	}
}

// newRun creates a new workflow execution run
func (w *Workflow) newRun() (*WorkflowRun, error) {
	w.IncrementRetryCount()
	run := NewWorkflowRun()
	err := run.initData(w)
	if err != nil {
		return nil, err
	}
	w.AddRun(run)
	return run, nil
}