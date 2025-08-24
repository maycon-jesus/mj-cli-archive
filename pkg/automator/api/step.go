package api

import (
	"encoding/json"
)

// Step represents a single step in the automation workflow.
// It contains information about the executable to run, its name, type,
// optional data payload, data to be saved after execution, expected
// result, a list of runs, and whether failures should be treated
// as soft failures.
//
// Fields:
//
//	Executable: embedded struct providing execution details.
//	Name: a human‑readable identifier for the step.
//	Type: the category or kind of step (e.g., "http", "shell").
//	Data: optional JSON payload specific to the step type.
//	SaveData: key/value pairs to persist after the step completes.
//	Expected: JSON describing the expected outcome for validation.
//	Runs: slice of StepRun instances representing individual executions.
//	SoftFail: if true, a failure in this step does not abort the entire workflow.
type Step struct {
	Executable
	Name     string            `json:"name"`
	Type     string            `json:"type"`
	Data     json.RawMessage   `json:"data,omitempty"`
	SaveData map[string]string `json:"saveData,omitempty"`
	Expected json.RawMessage   `json:"expected,omitempty"`
	Runs     []*StepRun        `json:"runs,omitempty"`
	SoftFail bool              `json:"softFail,omitempty"`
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

// GetSoftFail returns true if the step is marked as a soft fail,
// indicating that a failure in this step should not abort the entire process.
func (s *Step) GetSoftFail() bool {
	return s.SoftFail
}
