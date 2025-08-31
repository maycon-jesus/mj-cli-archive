package models

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/maycon-jesus/mj-cli/pkg/automator/api/core"
	"github.com/maycon-jesus/mj-cli/pkg/automator/api/interfaces"
	"github.com/maycon-jesus/mj-cli/pkg/automator/utils"
)

// Workflow represents a complete automation workflow
type Workflow struct {
	context   core.ExecutionContext
	variables *core.VariableManager

	Scenarios []*Scenario                      `json:"scenarios"`
	Blocks    map[string][]*Step               `json:"blocks"`
	Runners   map[string]interfaces.StepRunner `json:"-"`

	Runs []*WorkflowRun `json:"runs,omitempty"`
}

// WorkflowRun represents a single execution attempt of a workflow
type WorkflowRun struct {
	context   core.ExecutionContext
	variables *core.VariableManager

	ScenariosToRun  []*Scenario `json:"scenariosToRun"`
	ScenariosRunned []*Scenario `json:"scenariosRunned"`
}

// NewWorkflow creates a new workflow instance
func NewWorkflow() *Workflow {
	return &Workflow{
		context:   core.NewExecutionContext(),
		variables: core.NewVariableManager(),
		Scenarios: make([]*Scenario, 0),
		Blocks:    make(map[string][]*Step),
		Runners:   make(map[string]interfaces.StepRunner),
		Runs:      make([]*WorkflowRun, 0),
	}
}

// Setup initializes the workflow with default values
func (w *Workflow) Setup() error {
	if err := w.context.Validate(); err != nil {
		return fmt.Errorf("invalid workflow configuration: %w", err)
	}

	w.variables.SaveSnapshot()

	if w.Scenarios == nil {
		w.Scenarios = make([]*Scenario, 0)
	}
	if w.Blocks == nil {
		w.Blocks = make(map[string][]*Step)
	}
	if w.Runners == nil {
		w.Runners = make(map[string]interfaces.StepRunner)
	}

	for _, scenario := range w.Scenarios {
		if err := scenario.Setup(); err != nil {
			return fmt.Errorf("failed to setup scenario %s: %w", scenario.Name, err)
		}
	}

	for blockName, steps := range w.Blocks {
		for i, step := range steps {
			if err := step.Setup(); err != nil {
				return fmt.Errorf("failed to setup step %d in block %s: %w", i, blockName, err)
			}
		}
	}

	return nil
}

// RegisterStepRunner registers a step runner for a specific step type
func (w *Workflow) RegisterStepRunner(runner interfaces.StepRunner) {
	if w.Runners == nil {
		w.Runners = make(map[string]interfaces.StepRunner)
	}
	w.Runners[runner.GetType()] = runner
}

// CreateRun creates a new run for this workflow
func (w *Workflow) CreateRun() (*WorkflowRun, error) {
	w.context.IncrementRetries()
	run := &WorkflowRun{
		context:         core.NewExecutionContext(),
		variables:       core.NewVariableManager(),
		ScenariosToRun:  make([]*Scenario, 0),
		ScenariosRunned: make([]*Scenario, 0),
	}

	err := run.initializeFromWorkflow(w)
	if err != nil {
		return nil, err
	}

	w.Runs = append(w.Runs, run)
	return run, nil
}

// GetRuns returns all runs for this workflow
func (w *Workflow) GetRuns() []*WorkflowRun {
	return w.Runs
}

// GetLastRun returns the most recent run
func (w *Workflow) GetLastRun() *WorkflowRun {
	if len(w.Runs) == 0 {
		return nil
	}
	return w.Runs[len(w.Runs)-1]
}

// ReadFromJSON deserializes a workflow from JSON data
func (w *Workflow) ReadFromJSON(data []byte) error {
	err := json.Unmarshal(data, w)
	if err != nil {
		return fmt.Errorf("failed to unmarshal workflow: %w", err)
	}
	return w.Setup()
}

// Implementation of interfaces.WorkflowDefinition
func (w *Workflow) GetScenarios() []interfaces.ScenarioDefinition {
	scenarios := make([]interfaces.ScenarioDefinition, len(w.Scenarios))
	for i, scenario := range w.Scenarios {
		scenarios[i] = scenario
	}
	return scenarios
}

func (w *Workflow) GetBlocks() map[string][]interfaces.StepDefinition {
	blocks := make(map[string][]interfaces.StepDefinition)
	for name, steps := range w.Blocks {
		stepDefs := make([]interfaces.StepDefinition, len(steps))
		for i, step := range steps {
			stepDefs[i] = step
		}
		blocks[name] = stepDefs
	}
	return blocks
}

func (w *Workflow) GetStepRunner(stepType string) (interfaces.StepRunner, bool) {
	runner, exists := w.Runners[stepType]
	return runner, exists
}

// Implementation of interfaces.VariableAccessor
func (w *Workflow) GetVariable(name string) (string, bool)   { return w.variables.Get(name) }
func (w *Workflow) SetVariable(name, value string)           { w.variables.Set(name, value) }
func (w *Workflow) GetVariables() map[string]string          { return w.variables.GetAll() }
func (w *Workflow) SetVariables(variables map[string]string) { w.variables.SetAll(variables) }

// Implementation of interfaces.Executable
func (w *Workflow) Start()                                 { w.context.Start() }
func (w *Workflow) Succeed()                               { w.context.Succeed() }
func (w *Workflow) Fail(err error)                         { w.context.Fail(err) }
func (w *Workflow) GetStatus() core.ExecutionStatus        { return w.context.Status }
func (w *Workflow) GetLogger() *core.Logger                { return w.context.Logger }
func (w *Workflow) CanRetry() bool                         { return w.context.CanRetry() }
func (w *Workflow) IncrementRetries()                      { w.context.IncrementRetries() }
func (w *Workflow) HasTimeout() bool                       { return w.context.HasTimeout() }
func (w *Workflow) CreateTimeoutChannel() <-chan time.Time { return w.context.CreateTimeoutChannel() }
func (w *Workflow) GetRetryInterval() time.Duration        { return w.context.GetRetryInterval() }

// WorkflowRun methods

// initializeFromWorkflow copies data from the workflow to the run
func (wr *WorkflowRun) initializeFromWorkflow(w *Workflow) error {
	// Copy variables
	wr.variables.SetAll(w.GetVariables())
	wr.variables.SaveSnapshot()

	// Copy scenarios
	if len(w.Scenarios) > 0 {
		scenarios := make([]*Scenario, 0)
		err := utils.DeepCloneSlice(w.Scenarios, &scenarios)
		if err != nil {
			return fmt.Errorf("failed to clone scenarios: %w", err)
		}
		wr.AddScenariosToRun(scenarios)
	}

	return nil
}

// HasScenariosToRun returns true if there are scenarios pending execution
func (wr *WorkflowRun) HasScenariosToRun() bool {
	return len(wr.ScenariosToRun) > 0
}

// PopScenarioToRun removes and returns the next scenario to run
func (wr *WorkflowRun) PopScenarioToRun() *Scenario {
	if !wr.HasScenariosToRun() {
		return nil
	}
	scenario := wr.ScenariosToRun[0]
	wr.ScenariosToRun = wr.ScenariosToRun[1:]
	wr.ScenariosRunned = append(wr.ScenariosRunned, scenario)
	return scenario
}

// AddScenarioToRun adds a scenario to the beginning of the execution queue
func (wr *WorkflowRun) AddScenarioToRun(scenario *Scenario) {
	wr.ScenariosToRun = append([]*Scenario{scenario}, wr.ScenariosToRun...)
}

// AddScenariosToRun adds multiple scenarios to the execution queue
func (wr *WorkflowRun) AddScenariosToRun(scenarios []*Scenario) {
	wr.ScenariosToRun = append(wr.ScenariosToRun, scenarios...)
}

// Rollback moves the last executed scenario back to the execution queue
func (wr *WorkflowRun) Rollback() {
	if len(wr.ScenariosRunned) == 0 {
		return
	}
	scenario := wr.ScenariosRunned[len(wr.ScenariosRunned)-1]
	wr.ScenariosRunned = wr.ScenariosRunned[:len(wr.ScenariosRunned)-1]
	wr.AddScenarioToRun(scenario)
	wr.variables.RestoreSnapshot()
}

// Implementation of WorkflowRun interfaces.VariableAccessor
func (wr *WorkflowRun) GetVariable(name string) (string, bool)   { return wr.variables.Get(name) }
func (wr *WorkflowRun) SetVariable(name, value string)           { wr.variables.Set(name, value) }
func (wr *WorkflowRun) GetVariables() map[string]string          { return wr.variables.GetAll() }
func (wr *WorkflowRun) SetVariables(variables map[string]string) { wr.variables.SetAll(variables) }

// Implementation of WorkflowRun interfaces.Executable
func (wr *WorkflowRun) Start()                          { wr.context.Start() }
func (wr *WorkflowRun) Succeed()                        { wr.context.Succeed() }
func (wr *WorkflowRun) Fail(err error)                  { wr.context.Fail(err) }
func (wr *WorkflowRun) GetStatus() core.ExecutionStatus { return wr.context.Status }
func (wr *WorkflowRun) GetLogger() *core.Logger         { return wr.context.Logger }
func (wr *WorkflowRun) CanRetry() bool                  { return wr.context.CanRetry() }
func (wr *WorkflowRun) IncrementRetries()               { wr.context.IncrementRetries() }
func (wr *WorkflowRun) HasTimeout() bool                { return wr.context.HasTimeout() }
func (wr *WorkflowRun) CreateTimeoutChannel() <-chan time.Time {
	return wr.context.CreateTimeoutChannel()
}

// SaveVariablesSnapshot saves current variable state
func (wr *WorkflowRun) SaveVariablesSnapshot() {
	wr.variables.SaveSnapshot()
}

// RestoreVariablesSnapshot restores variables from snapshot
func (wr *WorkflowRun) RestoreVariablesSnapshot() {
	wr.variables.RestoreSnapshot()
}

// Ensure Workflow implements the required interfaces
var _ interfaces.WorkflowDefinition = (*Workflow)(nil)
var _ interfaces.VariableAccessor = (*Workflow)(nil)
var _ interfaces.Executable = (*Workflow)(nil)
