package models

import (
	"fmt"
	"time"

	"github.com/maycon-jesus/mj-cli/pkg/automator/api/core"
	"github.com/maycon-jesus/mj-cli/pkg/automator/api/interfaces"
	"github.com/maycon-jesus/mj-cli/pkg/automator/utils"
)

// Scenario represents a collection of steps that form a logical unit of work
type Scenario struct {
	context   core.ExecutionContext
	variables *core.VariableManager

	Name  string  `json:"name"`
	Steps []*Step `json:"steps"`

	Runs []*ScenarioRun `json:"runs,omitempty"`
}

// ScenarioRun represents a single execution attempt of a scenario
type ScenarioRun struct {
	context   core.ExecutionContext
	variables *core.VariableManager

	StepsToRun  []*Step `json:"stepsToRun,omitempty"`
	StepsRunned []*Step `json:"stepsRunned,omitempty"`
}

// NewScenario creates a new scenario instance
func NewScenario() *Scenario {
	return &Scenario{
		context:   core.NewExecutionContext(),
		variables: core.NewVariableManager(),
		Steps:     make([]*Step, 0),
		Runs:      make([]*ScenarioRun, 0),
	}
}

// Setup initializes the scenario with default values
func (s *Scenario) Setup() error {
	if err := s.context.Validate(); err != nil {
		return fmt.Errorf("invalid scenario configuration: %w", err)
	}

	if s.Steps == nil {
		s.Steps = make([]*Step, 0)
	}

	for _, step := range s.Steps {
		if err := step.Setup(); err != nil {
			return fmt.Errorf("failed to setup step %s: %w", step.Name, err)
		}
	}

	return nil
}

// AddStep adds a step to the scenario
func (s *Scenario) AddStep(step *Step) {
	s.Steps = append(s.Steps, step)
}

// CreateRun creates a new run for this scenario
func (s *Scenario) CreateRun() (*ScenarioRun, error) {
	s.context.IncrementRetries()
	run := &ScenarioRun{
		context:     core.NewExecutionContext(),
		variables:   core.NewVariableManager(),
		StepsToRun:  make([]*Step, 0),
		StepsRunned: make([]*Step, 0),
	}

	err := run.initializeFromScenario(s)
	if err != nil {
		return nil, err
	}

	s.Runs = append(s.Runs, run)
	return run, nil
}

// GetRuns returns all runs for this scenario
func (s *Scenario) GetRuns() []*ScenarioRun {
	return s.Runs
}

// GetLastRun returns the most recent run
func (s *Scenario) GetLastRun() *ScenarioRun {
	if len(s.Runs) == 0 {
		return nil
	}
	return s.Runs[len(s.Runs)-1]
}

// Implementation of interfaces.ScenarioDefinition
func (s *Scenario) GetName() string { return s.Name }
func (s *Scenario) GetSteps() []interfaces.StepDefinition {
	steps := make([]interfaces.StepDefinition, len(s.Steps))
	for i, step := range s.Steps {
		steps[i] = step
	}
	return steps
}

// Implementation of interfaces.VariableAccessor
func (s *Scenario) GetVariable(name string) (string, bool)   { return s.variables.Get(name) }
func (s *Scenario) SetVariable(name, value string)           { s.variables.Set(name, value) }
func (s *Scenario) GetVariables() map[string]string          { return s.variables.GetAll() }
func (s *Scenario) SetVariables(variables map[string]string) { s.variables.SetAll(variables) }

// Implementation of interfaces.Executable
func (s *Scenario) Start()                                 { s.context.Start() }
func (s *Scenario) Succeed()                               { s.context.Succeed() }
func (s *Scenario) Fail(err error)                         { s.context.Fail(err) }
func (s *Scenario) GetStatus() core.ExecutionStatus        { return s.context.Status }
func (s *Scenario) GetLogger() *core.Logger                { return s.context.Logger }
func (s *Scenario) CanRetry() bool                         { return s.context.CanRetry() }
func (s *Scenario) IncrementRetries()                      { s.context.IncrementRetries() }
func (s *Scenario) HasTimeout() bool                       { return s.context.HasTimeout() }
func (s *Scenario) CreateTimeoutChannel() <-chan time.Time { return s.context.CreateTimeoutChannel() }
func (s *Scenario) GetRetryInterval() time.Duration        { return s.context.GetRetryInterval() }

// ScenarioRun methods

// initializeFromScenario copies data from the scenario to the run
func (sr *ScenarioRun) initializeFromScenario(s *Scenario) error {
	// Copy variables
	sr.variables.SetAll(s.GetVariables())
	sr.variables.SaveSnapshot()

	// Copy steps
	if len(s.Steps) > 0 {
		steps := make([]*Step, len(s.Steps))
		err := utils.DeepCloneSlice(s.Steps, &steps)
		if err != nil {
			return fmt.Errorf("failed to clone steps: %w", err)
		}
		sr.StepsToRun = append(sr.StepsToRun, steps...)
	}

	return nil
}

// HasStepsToRun returns true if there are steps pending execution
func (sr *ScenarioRun) HasStepsToRun() bool {
	return len(sr.StepsToRun) > 0
}

// PopStepToRun removes and returns the next step to run
func (sr *ScenarioRun) PopStepToRun() *Step {
	if !sr.HasStepsToRun() {
		return nil
	}
	step := sr.StepsToRun[0]
	sr.StepsToRun = sr.StepsToRun[1:]
	sr.StepsRunned = append(sr.StepsRunned, step)
	return step
}

// AddStepToRun adds a step to the beginning of the execution queue
func (sr *ScenarioRun) AddStepToRun(step *Step) {
	sr.StepsToRun = append([]*Step{step}, sr.StepsToRun...)
}

// AddStepsToRun adds multiple steps to the beginning of the execution queue
func (sr *ScenarioRun) AddStepsToRun(steps []*Step) {
	for i := len(steps) - 1; i >= 0; i-- {
		sr.AddStepToRun(steps[i])
	}
}

// Rollback moves the last executed step back to the execution queue
func (sr *ScenarioRun) Rollback() {
	if len(sr.StepsRunned) == 0 {
		return
	}
	step := sr.StepsRunned[len(sr.StepsRunned)-1]
	sr.StepsRunned = sr.StepsRunned[:len(sr.StepsRunned)-1]
	sr.AddStepToRun(step)
	sr.variables.RestoreSnapshot()
}

// Implementation of ScenarioRun interfaces.VariableAccessor
func (sr *ScenarioRun) GetVariable(name string) (string, bool)   { return sr.variables.Get(name) }
func (sr *ScenarioRun) SetVariable(name, value string)           { sr.variables.Set(name, value) }
func (sr *ScenarioRun) GetVariables() map[string]string          { return sr.variables.GetAll() }
func (sr *ScenarioRun) SetVariables(variables map[string]string) { sr.variables.SetAll(variables) }

// Implementation of ScenarioRun interfaces.Executable
func (sr *ScenarioRun) Start()                          { sr.context.Start() }
func (sr *ScenarioRun) Succeed()                        { sr.context.Succeed() }
func (sr *ScenarioRun) Fail(err error)                  { sr.context.Fail(err) }
func (sr *ScenarioRun) GetStatus() core.ExecutionStatus { return sr.context.Status }
func (sr *ScenarioRun) GetLogger() *core.Logger         { return sr.context.Logger }
func (sr *ScenarioRun) CanRetry() bool                  { return sr.context.CanRetry() }
func (sr *ScenarioRun) IncrementRetries()               { sr.context.IncrementRetries() }
func (sr *ScenarioRun) HasTimeout() bool                { return sr.context.HasTimeout() }
func (sr *ScenarioRun) CreateTimeoutChannel() <-chan time.Time {
	return sr.context.CreateTimeoutChannel()
}

// SaveVariablesSnapshot saves current variable state
func (sr *ScenarioRun) SaveVariablesSnapshot() {
	sr.variables.SaveSnapshot()
}

// RestoreVariablesSnapshot restores variables from snapshot
func (sr *ScenarioRun) RestoreVariablesSnapshot() {
	sr.variables.RestoreSnapshot()
}

// Ensure Scenario implements the required interfaces
var _ interfaces.ScenarioDefinition = (*Scenario)(nil)
var _ interfaces.VariableAccessor = (*Scenario)(nil)
var _ interfaces.Executable = (*Scenario)(nil)
