package models

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/maycon-jesus/mj-cli/pkg/automator/api/core"
	"github.com/maycon-jesus/mj-cli/pkg/automator/api/interfaces"
)

// Step represents a single step in a workflow scenario
type Step struct {
	context   core.ExecutionContext
	variables *core.VariableManager

	Name     string            `json:"name"`
	Type     string            `json:"type"`
	Data     json.RawMessage   `json:"data,omitempty"`
	SaveData map[string]string `json:"saveData,omitempty"`
	Expected json.RawMessage   `json:"expected,omitempty"`
	SoftFail bool              `json:"softFail"`

	Runs []*StepRun `json:"runs,omitempty"`
}

// StepRun represents a single execution attempt of a step
type StepRun struct {
	context core.ExecutionContext
}

// NewStep creates a new step instance
func NewStep() *Step {
	return &Step{
		context:   core.NewExecutionContext(),
		variables: core.NewVariableManager(),
		SaveData:  make(map[string]string),
		Runs:      make([]*StepRun, 0),
	}
}

// Setup initializes the step with default values
func (s *Step) Setup() error {
	if err := s.context.Validate(); err != nil {
		return fmt.Errorf("invalid step configuration: %w", err)
	}

	if s.Data == nil {
		s.Data = json.RawMessage([]byte("{}"))
	}
	if s.SaveData == nil {
		s.SaveData = make(map[string]string)
	}
	if s.Expected == nil {
		s.Expected = json.RawMessage([]byte("{}"))
	}

	return nil
}

// CreateRun creates a new run for this step
func (s *Step) CreateRun() *StepRun {
	s.context.IncrementRetries()
	run := &StepRun{
		context: core.NewExecutionContext(),
	}
	s.Runs = append(s.Runs, run)
	return run
}

// GetRuns returns all runs for this step
func (s *Step) GetRuns() []*StepRun {
	return s.Runs
}

// GetLastRun returns the most recent run
func (s *Step) GetLastRun() *StepRun {
	if len(s.Runs) == 0 {
		return nil
	}
	return s.Runs[len(s.Runs)-1]
}

// Implementation of interfaces.StepAccessor
func (s *Step) GetName() string                { return s.Name }
func (s *Step) GetType() string                { return s.Type }
func (s *Step) GetData() json.RawMessage       { return s.Data }
func (s *Step) GetSaveData() map[string]string { return s.SaveData }
func (s *Step) GetExpected() json.RawMessage   { return s.Expected }
func (s *Step) GetSoftFail() bool              { return s.SoftFail }

// Implementation of interfaces.Executable
func (s *Step) Start()                                 { s.context.Start() }
func (s *Step) Succeed()                               { s.context.Succeed() }
func (s *Step) Fail(err error)                         { s.context.Fail(err) }
func (s *Step) GetStatus() core.ExecutionStatus        { return s.context.Status }
func (s *Step) GetLogger() *core.Logger                { return s.context.Logger }
func (s *Step) CanRetry() bool                         { return s.context.CanRetry() }
func (s *Step) IncrementRetries()                      { s.context.IncrementRetries() }
func (s *Step) HasTimeout() bool                       { return s.context.HasTimeout() }
func (s *Step) CreateTimeoutChannel() <-chan time.Time { return s.context.CreateTimeoutChannel() }
func (s *Step) GetRetryInterval() time.Duration        { return s.context.GetRetryInterval() }

// Implementation of StepRun methods
func (sr *StepRun) Start()                          { sr.context.Start() }
func (sr *StepRun) Succeed()                        { sr.context.Succeed() }
func (sr *StepRun) Fail(err error)                  { sr.context.Fail(err) }
func (sr *StepRun) GetStatus() core.ExecutionStatus { return sr.context.Status }
func (sr *StepRun) GetLogger() *core.Logger         { return sr.context.Logger }

// Ensure Step implements the required interfaces
var _ interfaces.StepDefinition = (*Step)(nil)
var _ interfaces.StepAccessor = (*Step)(nil)
var _ interfaces.Executable = (*Step)(nil)
