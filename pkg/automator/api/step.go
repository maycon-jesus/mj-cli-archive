package api

import (
	"encoding/json"
)

// Step represents a single executable step in an automation workflow.
// It contains metadata about the step, its execution data, expected outcomes,
// and a history of previous runs. The step can be of various types (e.g., HTTP request,
// database query, etc.) with type-specific data stored in the Data field.
//
// Fields:
//   - Name: Human-readable identifier for the step
//   - Type: The type of step (e.g., "http", "db", "script")
//   - Data: Raw JSON data containing step-specific configuration
//   - SaveData: Key-value pairs to persist data between steps in a workflow
//   - Expected: Raw JSON data defining expected results for validation
//   - Runs: History of previous executions of this step
type Step struct {
	Executable
	Name     string            `json:"name"`
	Type     string            `json:"type"`
	Data     json.RawMessage   `json:"data,omitempty"`
	SaveData map[string]string `json:"saveData,omitempty"`
	Expected json.RawMessage   `json:"expected,omitempty"`
	Runs     []*StepRun        `json:"runs,omitempty"`
}

// GetName returns the name of the step.
func (s *Step) GetName() string {
	return s.Name
}

// GetType returns the type of the step as a string.
func (s *Step) GetType() string {
	return s.Type
}

// GetData returns the raw JSON data associated with the Step.
// This method provides access to the unprocessed JSON payload that was
// originally provided when the Step was created or configured.
func (s *Step) GetData() json.RawMessage {
	return s.Data
}

// GetSaveData returns the SaveData map containing key-value pairs
// that should be persisted between step executions. This data is typically
// used to store intermediate results or state information that needs to be
// passed to subsequent steps in the automation workflow.
func (s *Step) GetSaveData() map[string]string {
	return s.SaveData
}

// GetExpected returns the raw JSON message that represents the expected outcome
// or result for this step. This can be used for validation or comparison
// purposes during step execution.
func (s *Step) GetExpected() json.RawMessage {
	return s.Expected
}

// NewRun creates a new StepRun instance, increments the step's retry count,
// appends the new run to the step's Runs collection, and returns the created run.
// This method is typically called when starting a new execution of the step.
func (s *Step) NewRun() *StepRun {
	s.IncrementRetryCount()
	run := newStepRun()
	s.Runs = append(s.Runs, run)
	return run
}

// GetRuns returns the slice of StepRun instances associated with the Step.
// This provides access to the execution history and results of the step.
func (s *Step) GetRuns() []*StepRun {
	return s.Runs
}

// GetLastRun returns the most recent StepRun from the Runs slice.
// Returns nil if there are no runs recorded.
func (s *Step) GetLastRun() *StepRun {
	if len(s.Runs) == 0 {
		return nil
	}
	return s.Runs[len(s.Runs)-1]
}
